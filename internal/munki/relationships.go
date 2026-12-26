package munki

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/invopop/jsonschema"
	"github.com/woodleighschool/stemma/plugin"
)

// Relationship identifies a title by its catalog resource and optionally pins a package.
type Relationship struct {
	Resource plugin.ResourceReference `json:"resource" jsonschema:"required"`
	Version  string                   `json:"version,omitempty" jsonschema_description:"Package version to reference instead of the software title."`
}

// ConfigureRelationships lets authors use native names or resource links in either
// relationship list. Retention sees only those lists and their targets' names.
func ConfigureRelationships(pkginfo *jsonschema.Schema) {
	name, _ := pkginfo.Properties.Get("name")
	if name.Extras == nil {
		name.Extras = map[string]any{}
	}
	name.Extras["x-stemma-identity"] = true
	r := jsonschema.Reflector{DoNotReference: true, RequiredFromJSONSchemaTags: true}
	link := r.Reflect(Relationship{})
	link.ID = ""
	for _, field := range []string{"requires", "update_for"} {
		pkginfo.Properties.Set(field, &jsonschema.Schema{
			Extras:      map[string]any{"x-stemma-pin": true},
			Description: "Munki names or catalog resource references. An empty list clears the field.",
			Type:        "array", Items: &jsonschema.Schema{OneOf: []*jsonschema.Schema{{Type: "string"}, link}},
		})
	}
}

// ReferenceName returns the native name a resource publishes on this connection.
func ReferenceName(resource plugin.ResourceReference, peers map[string]json.RawMessage) (string, error) {
	data, ok := peers[resource.Key()]
	if !ok {
		return "", fmt.Errorf("resource %s does not publish to this destination", resource.Key())
	}
	var declared struct {
		Pkginfo struct {
			Name string `json:"name"`
		} `json:"pkginfo"`
	}
	if err := json.Unmarshal(data, &declared); err != nil {
		return "", fmt.Errorf("resource %s: %w", resource.Key(), err)
	}
	return cmp.Or(declared.Pkginfo.Name, resource.Name), nil
}

// PendingReferences returns the native names other publications may need. An unresolved
// expression or missing target makes pruning unsafe for this run.
func PendingReferences(pins []plugin.RetentionPin) (map[string]bool, bool) {
	names := map[string]bool{}
	for _, source := range pins {
		var peer struct {
			Pkginfo struct {
				Requires  []json.RawMessage `json:"requires"`
				UpdateFor []json.RawMessage `json:"update_for"`
			} `json:"pkginfo"`
		}
		if err := json.Unmarshal(source.Metadata, &peer); err != nil {
			return nil, false
		}
		for _, item := range append(peer.Pkginfo.Requires, peer.Pkginfo.UpdateFor...) {
			var pin string
			if item[0] == '{' {
				var link Relationship
				if err := json.Unmarshal(item, &link); err != nil {
					return nil, false
				}
				name, err := ReferenceName(link.Resource, source.Targets)
				if err != nil {
					return nil, false
				}
				pin = name
				if link.Version != "" {
					pin += "--" + link.Version
				}
			} else if err := json.Unmarshal(item, &pin); err != nil {
				return nil, false
			}
			if strings.Contains(pin, "{{") {
				return nil, false
			}
			names[pin] = true
		}
	}
	return names, true
}
