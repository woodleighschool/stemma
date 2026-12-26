package woodstar

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
)

// targets is the declared form of label targeting: labels by name, with every
// include following the latest package.
type targets struct {
	Include []include `json:"include,omitempty" jsonschema_description:"Labels whose hosts receive these Munki actions. Each assignment follows the latest package."`
	Exclude []exclude `json:"exclude,omitempty" jsonschema_description:"Labels whose hosts are excluded from this software. An empty list removes all exclusions."`
}

type include struct {
	LabelName string   `json:"label_name" jsonschema:"required,minLength=1,description=Exact name of the label whose hosts receive the actions."`
	Actions   []string `json:"actions"    jsonschema:"required,minItems=1,description=Munki manifest sections the software joins for those hosts."`
}

type exclude struct {
	LabelName string `json:"label_name" jsonschema:"required,minLength=1,description=Exact name of a regular label whose hosts are left out. Built-in labels cannot be excluded."`
}

var actions = []any{"managed_installs", "managed_uninstalls", "managed_updates", "optional_installs", "optional_uninstalls", "featured_items", "default_installs"}

// decodeTargets validates declared targeting without contacting the repository.
// Omitted targets are left unchanged; declared empty lists clear them.
func decodeTargets(data json.RawMessage) (*targets, error) {
	if len(data) == 0 {
		return nil, nil
	}
	fields, err := object(data)
	if err != nil {
		return nil, fmt.Errorf("targets: %w", err)
	}
	for name, value := range fields {
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return nil, fmt.Errorf("targets.%s must be a list", name)
		}
	}
	var declared targets
	if err := decode(data, &declared); err != nil {
		return nil, fmt.Errorf("targets: %w", err)
	}
	for _, entry := range declared.Include {
		if strings.TrimSpace(entry.LabelName) == "" || len(entry.Actions) == 0 {
			return nil, errors.New("targets.include entries require label_name and actions")
		}
		for _, action := range entry.Actions {
			if !slices.Contains(actions, any(action)) {
				return nil, fmt.Errorf("targets: unsupported action %q", action)
			}
		}
	}
	for _, entry := range declared.Exclude {
		if strings.TrimSpace(entry.LabelName) == "" {
			return nil, errors.New("targets.exclude entries require label_name")
		}
	}
	return &declared, nil
}

// resolveTargets replaces declared lists, resolving labels to the instance's
// ids, and names the labels in the current lists they replace.
func resolveTargets(ctx context.Context, remote *api.Client, metadata *metadata, current *api.SoftwareDetail) error {
	declared := metadata.controls.targets
	if declared == nil {
		return nil
	}
	var names []string
	for _, entry := range declared.Include {
		names = append(names, entry.LabelName)
	}
	for _, entry := range declared.Exclude {
		names = append(names, entry.LabelName)
	}
	resolved, err := remote.ResolveLabels(ctx, names)
	if err != nil {
		return fmt.Errorf("targets: %w", err)
	}
	metadata.labelNames = make(map[int64]string, len(resolved))
	for name, label := range resolved {
		metadata.labelNames[label.ID] = name
	}
	if current != nil {
		var held []int64
		if declared.Include != nil {
			for _, entry := range current.Targets.Include {
				held = append(held, entry.LabelID)
			}
		}
		if declared.Exclude != nil {
			for _, entry := range current.Targets.Exclude {
				held = append(held, entry.LabelID)
			}
		}
		for _, id := range held {
			if _, named := metadata.labelNames[id]; named {
				continue
			}
			name, err := remote.LabelName(ctx, id)
			if err != nil {
				return fmt.Errorf("targets: %w", err)
			}
			metadata.labelNames[id] = name
		}
	}
	native := map[string]any{}
	if declared.Include != nil {
		entries := make([]api.Include, 0, len(declared.Include))
		for _, entry := range declared.Include {
			entries = append(entries, api.Include{LabelID: resolved[entry.LabelName].ID, Package: api.PackageSelector{Strategy: "latest"}, Actions: entry.Actions})
		}
		native["include"] = entries
	}
	if declared.Exclude != nil {
		entries := make([]api.LabelRef, 0, len(declared.Exclude))
		for _, entry := range declared.Exclude {
			label := resolved[entry.LabelName]
			if label.LabelType == "builtin" {
				return fmt.Errorf("targets: cannot exclude built-in label %q", entry.LabelName)
			}
			entries = append(entries, api.LabelRef{LabelID: label.ID})
		}
		native["exclude"] = entries
	}
	metadata.software["targets"] = raw(native)
	return nil
}

// assignment is an include as a declaration writes it. PackageVersion names
// the package an include pins, which a declaration cannot.
type assignment struct {
	include

	PackageVersion string `json:"package_version,omitempty"`
}

// declaredTargets writes the lists of targets the way a declaration does, by
// label name. versions names the software's packages by id.
func declaredTargets(targets api.Targets, labels, versions map[int64]string) (includes []assignment, excludes []exclude) {
	includes = make([]assignment, len(targets.Include))
	for i, entry := range targets.Include {
		includes[i] = assignment{LabelName: labels[entry.LabelID], Actions: entry.Actions}
		if pinned := entry.Package.PackageID; entry.Package.Strategy == "specific" && pinned != nil {
			includes[i].PackageVersion = versions[*pinned]
		}
	}
	excludes = make([]exclude, len(targets.Exclude))
	for i, entry := range targets.Exclude {
		excludes[i] = exclude{LabelName: labels[entry.LabelID]}
	}
	return includes, excludes
}
