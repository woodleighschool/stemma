package woodstar

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/woodleighschool/stemma/internal/munki"
	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
	"golang.org/x/text/unicode/norm"
)

// splitReferences separates resource references from the Munki names the shared
// importer parses. A list left with no names stays managed and clears the field.
func splitReferences(values map[string]any, self plugin.ResourceReference) (map[string][]munki.Relationship, error) {
	links := map[string][]munki.Relationship{}
	for _, field := range []string{"requires", "update_for"} {
		items, ok := values[field].([]any)
		if !ok {
			continue
		}
		names := make([]any, 0, len(items))
		for _, item := range items {
			object, ok := item.(map[string]any)
			if !ok {
				names = append(names, item)
				continue
			}
			var reference munki.Relationship
			decoder := json.NewDecoder(bytes.NewReader(raw(object)))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&reference); err != nil || reference.Resource.Validate() != nil {
				return nil, fmt.Errorf("%s reference must be a Munki name or identify a resource by kind and name", field)
			}
			if reference.Resource.Key() == self.Key() {
				return nil, fmt.Errorf("%s reference cannot name the resource itself", field)
			}
			links[field] = append(links[field], reference)
		}
		values[field] = names
	}
	return links, nil
}

// resolveReferences replaces the pkginfo's relationships with the software and
// packages the repository holds for them.
func resolveReferences(ctx context.Context, remote *api.Client, metadata *metadata) error {
	metadata.referenceNames = map[api.Reference]string{}
	for _, field := range []string{"requires", "update_for"} {
		names := metadata.references[field]
		if names == nil {
			continue
		}
		values := make([]api.Reference, 0, len(names)+len(metadata.links[field]))
		for _, reference := range names {
			name, version, _ := strings.Cut(reference, "--")
			found, err := remote.FindSoftware(ctx, name)
			if err != nil {
				return fmt.Errorf("%s: %w", field, err)
			}
			if found == nil {
				return fmt.Errorf("%s: unknown software %q", field, name)
			}
			value, err := found.PackageReference(version)
			if err != nil {
				return fmt.Errorf("%s: %w", field, err)
			}
			metadata.referenceNames[value] = versionedName(found.Name, version)
			values = append(values, value)
		}
		for _, link := range metadata.links[field] {
			found, err := linkedSoftware(ctx, remote, link, metadata.peers)
			if err != nil {
				return fmt.Errorf("%s: %w", field, err)
			}
			value, err := found.PackageReference(link.Version)
			if err != nil {
				return fmt.Errorf("%s: %w", field, err)
			}
			metadata.referenceNames[value] = versionedName(found.Name, link.Version)
			values = append(values, value)
		}
		metadata.pkg[field] = raw(values)
	}
	return nil
}

// linkedSoftware finds the software a catalog resource publishes here. Its
// Munki name is its declared name for this destination, or its resource name.
func linkedSoftware(ctx context.Context, remote *api.Client, link munki.Relationship, peers map[string]json.RawMessage) (*api.SoftwareDetail, error) {
	declared, err := munki.ReferenceName(link.Resource, peers)
	if err != nil {
		return nil, err
	}
	// The peer publishes under the name the importer normalizes, not the one typed.
	name, err := nativeName(declared)
	if err != nil {
		return nil, err
	}
	found, err := remote.FindSoftware(ctx, name)
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, fmt.Errorf("resource %s is not published on this connection as %q", link.Resource.Key(), name)
	}
	return found, nil
}

// pendingPins finds exact package versions that another selected publication
// will need. Relationships still waiting on evaluation defer pruning.
func (m *metadata) pendingPins() (map[string]bool, bool) {
	references, known := munki.PendingReferences(m.pins)
	if !known {
		return nil, false
	}
	pins := map[string]bool{}
	for pin := range references {
		// Resource links and prior field values can contain "--" in the
		// title itself. Match the entire known name before the separator.
		suffix, ok := strings.CutPrefix(norm.NFC.String(strings.TrimSpace(pin)), m.name)
		if !ok {
			continue
		}
		if version, exact := strings.CutPrefix(strings.TrimSpace(suffix), "--"); exact {
			pins[strings.TrimSpace(version)] = true
		}
	}
	return pins, true
}

func versionedName(name, version string) string {
	if version == "" {
		return name
	}
	return name + "--" + version
}
