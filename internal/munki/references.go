package munki

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/woodleighschool/stemma/plugin"
)

// ResolveReferences translates explicit resource relationships into native
// pkginfo strings. Strings supplied by the author pass through unchanged.
func ResolveReferences[C any](request plugin.ReconcileRequest[C]) (plugin.ReconcileRequest[C], error) {
	var metadata map[string]json.RawMessage
	if len(request.Metadata) == 0 {
		return request, nil
	}
	if err := json.Unmarshal(request.Metadata, &metadata); err != nil {
		return request, err
	}
	var pkginfo map[string]json.RawMessage
	if data, exists := metadata["pkginfo"]; exists {
		if err := json.Unmarshal(data, &pkginfo); err != nil {
			return request, err
		}
	}
	for _, field := range []string{"requires", "update_for"} {
		data, exists := pkginfo[field]
		if !exists {
			continue
		}
		var items []json.RawMessage
		if err := json.Unmarshal(data, &items); err != nil {
			return request, fmt.Errorf("%s: %w", field, err)
		}
		for i, item := range items {
			if len(item) == 0 || item[0] != '{' {
				continue
			}
			var link Relationship
			decoder := json.NewDecoder(bytes.NewReader(item))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&link); err != nil {
				return request, fmt.Errorf("%s: %w", field, err)
			}
			if err := link.Resource.Validate(); err != nil {
				return request, fmt.Errorf("%s: %w", field, err)
			}
			name, err := ReferenceName(link.Resource, request.Peers)
			if err != nil {
				return request, fmt.Errorf("%s: %w", field, err)
			}
			if link.Version != "" {
				name += "--" + link.Version
			}
			items[i], _ = json.Marshal(name)
		}
		pkginfo[field], _ = json.Marshal(items)
	}
	if pkginfo != nil {
		metadata["pkginfo"], _ = json.Marshal(pkginfo)
		request.Metadata, _ = json.Marshal(metadata)
	}
	return request, nil
}
