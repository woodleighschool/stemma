package engine

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/woodleighschool/stemma/plugin"
)

// A provider marks the fields that can pin other publications. Project only
// those fields into retention requests, without evaluating other resources'
// scripts, credentials or expressions.
type pinSchema struct {
	Pin        bool                  `json:"x-stemma-pin"`
	Identity   bool                  `json:"x-stemma-identity"`
	Properties map[string]*pinSchema `json:"properties"`
}

func retentionSchema(data json.RawMessage) (*pinSchema, error) {
	if !bytes.Contains(data, []byte(`"x-stemma-pin"`)) {
		return nil, nil
	}
	var schema pinSchema
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, fmt.Errorf("retention schema: %w", err)
	}
	if !schema.trim() {
		return nil, nil
	}
	return &schema, nil
}

func (s *pinSchema) trim() bool {
	for key, child := range s.Properties {
		if child == nil || !child.trim() {
			delete(s.Properties, key)
		}
	}
	return s.Pin || s.Identity || len(s.Properties) > 0
}

func (s *pinSchema) project(declaration map[string]any, identity bool, changes []plugin.FieldChange) (json.RawMessage, error) {
	if s == nil {
		return nil, nil
	}
	value := s.references(declaration, "", identity, changes)
	if value == nil && !identity {
		return nil, nil
	}
	if value == nil {
		return json.RawMessage(`{}`), nil
	}
	return json.Marshal(value)
}

func (s *pinSchema) references(value any, path string, identity bool, changes []plugin.FieldChange) any {
	if s.Pin || s.Identity {
		if s.Identity != identity {
			return nil
		}
		// A prior apply already made the new references visible. Keep released
		// pins through this run so scheduling cannot cause an unplanned delete.
		for _, change := range changes {
			if change.Field == path && len(change.Before) > 0 {
				return change.Before
			}
		}
		return value
	}
	if _, expression := value.(string); expression {
		return value
	}
	object, _ := value.(map[string]any)
	var projected map[string]any
	for key, child := range s.Properties {
		field := key
		if path != "" {
			field = path + "." + key
		}
		if v := child.references(object[key], field, identity, changes); v != nil {
			if projected == nil {
				projected = map[string]any{}
			}
			projected[key] = v
		}
	}
	if len(projected) == 0 {
		return nil
	}
	return projected
}

// A consumer can be a forward dependency too. Its resolved metadata describes
// the new state, while its old references must survive until the next run.
func (e *execution) retentionPins(ref destinationRef) []plugin.RetentionPin {
	var pins []plugin.RetentionPin
	connection := e.connections[ref.Destination]
	for _, destination := range sortedKeys(e.connections) {
		if !connection.sameRepository(e.connections[destination]) {
			continue
		}
		for _, key := range e.selected {
			peer := destinationRef{key, destination}
			other := e.destinations[peer]
			if peer == ref || len(other.pins) == 0 {
				continue
			}
			pins = append(pins, plugin.RetentionPin{Metadata: other.pins, Targets: other.targets})
		}
	}
	return pins
}
