package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/woodleighschool/stemma/internal/cas"
	"github.com/woodleighschool/stemma/internal/config"
	"github.com/woodleighschool/stemma/internal/expression"
	"github.com/woodleighschool/stemma/plugin"
)

type destinationRef struct {
	Resource    string
	Destination string
}

type destinationPlan struct {
	pins      json.RawMessage
	pinSchema *pinSchema
	targets   map[string]json.RawMessage
	requires  []destinationRef
	peers     map[string]json.RawMessage
	// environment reports whether the metadata, or a peer's, reads env values,
	// which only publication needs.
	environment bool
}

// A plugin can interpolate metadata into both diagnostics and progress.
// Retain the host stage and outcome, which contain only declared names.
func (p destinationPlan) metadataContext(ctx context.Context) context.Context {
	if p.environment {
		return plugin.WithLogger(ctx, slog.New(slog.DiscardHandler))
	}
	return ctx
}

func (p destinationPlan) metadataError(err error) error {
	if err == nil || !p.environment {
		return err
	}
	if missing, ok := errors.AsType[expression.MissingVariableError](err); ok {
		return missing
	}
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded, expression.ErrMissingReference} {
		if errors.Is(err, cause) {
			return cause
		}
	}
	const withheld = "details withheld for environment-derived metadata"
	var response interface{ HTTPStatus() int }
	if errors.As(err, &response) {
		if status := response.HTTPStatus(); status >= 100 && status <= 599 {
			return fmt.Errorf("destination returned HTTP %d (%s)", status, withheld)
		}
	}
	return errors.New("destination failed (" + withheld + ")")
}

// planDestinations checks the publication graph and the selected publications.
// Unselected peers contribute metadata without becoming part of the run.
// Environment evaluates metadata that reads env values now; otherwise its
// provider validation waits for publication, as metadata reading facts does.
func planDestinations(ctx context.Context, project config.Project, plans map[string]resourcePlan, ops *operations, root string, selected []string, environment bool) (map[destinationRef]destinationPlan, error) {
	// Validate the declared graph, even when only some publications are selected.
	graph, err := publicationGraph(plans)
	if err != nil {
		return nil, err
	}
	if err := checkAcyclic(plans, graph); err != nil {
		return nil, err
	}
	result := map[destinationRef]destinationPlan{}
	for _, key := range selected {
		for _, destination := range sortedKeys(plans[key].Destinations) {
			node := destinationRef{key, destination}
			plan, err := checkPublication(ctx, project, plans, ops, root, selected, environment, node, graph[node])
			if err != nil {
				if plan.environment {
					return nil, fmt.Errorf("%s/%s: %w", key, destination, plan.metadataError(err))
				}
				return nil, err
			}
			result[node] = plan
		}
	}
	return result, nil
}

func publicationGraph(plans map[string]resourcePlan) (map[destinationRef]destinationPlan, error) {
	graph := map[destinationRef]destinationPlan{}
	for _, key := range sortedKeys(plans) {
		software := plans[key]
		for _, destination := range sortedKeys(software.Destinations) {
			plan := destinationPlan{peers: map[string]json.RawMessage{}}
			references, err := publicationReferences(destinationMetadata(software.Destinations[destination]))
			if err != nil {
				return nil, fmt.Errorf("%s/%s: %w", key, destination, err)
			}
			for _, reference := range references {
				peer, exists := plans[reference.Key()]
				if !exists {
					return nil, fmt.Errorf("%s/%s: unknown resource %s", key, destination, reference.Key())
				}
				metadata, exists := peer.Destinations[destination]
				if !exists {
					return nil, fmt.Errorf("%s/%s: resource %s does not publish to destination %s", key, destination, reference.Key(), destination)
				}
				plan.peers[reference.Key()], err = json.Marshal(destinationMetadata(metadata))
				if err != nil {
					return nil, err
				}
				ref := destinationRef{reference.Key(), destination}
				if !slices.Contains(plan.requires, ref) {
					plan.requires = append(plan.requires, ref)
				}
			}
			graph[destinationRef{key, destination}] = plan
		}
	}
	return graph, nil
}

func checkAcyclic(plans map[string]resourcePlan, graph map[destinationRef]destinationPlan) error {
	visited, visiting := map[destinationRef]bool{}, map[destinationRef]bool{}
	var visit func(destinationRef) error
	visit = func(node destinationRef) error {
		if visiting[node] {
			return fmt.Errorf("publication reference cycle at %s/%s", node.Resource, node.Destination)
		}
		if visited[node] {
			return nil
		}
		visiting[node] = true
		for _, required := range graph[node].requires {
			if err := visit(required); err != nil {
				return err
			}
		}
		delete(visiting, node)
		visited[node] = true
		return nil
	}
	for _, key := range sortedKeys(plans) {
		for _, destination := range sortedKeys(plans[key].Destinations) {
			if err := visit(destinationRef{key, destination}); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkPublication checks one selected publication's metadata against its
// operation's schema and, when nothing defers it, validates it with the
// provider. The returned plan requires only selected publications.
func checkPublication(ctx context.Context, project config.Project, plans map[string]resourcePlan, ops *operations, root string, selected []string, environment bool, node destinationRef, plan destinationPlan) (destinationPlan, error) {
	key, destination := node.Resource, node.Destination
	software := plans[key]
	plan.requires = slices.DeleteFunc(plan.requires, func(ref destinationRef) bool { return !slices.Contains(selected, ref.Resource) })
	connection := project.Destinations[destination]
	native := destinationMetadata(software.Destinations[destination])
	metadata, err := json.Marshal(native)
	if err != nil {
		return plan, err
	}
	op, err := ops.operation(connection.Operation)
	if err != nil {
		return plan, err
	}
	if environment {
		plan.pinSchema, err = retentionSchema(op.MetadataSchema)
		if err != nil {
			return plan, err
		}
		plan.pins, err = plan.pinSchema.project(native, false, nil)
		if err != nil {
			return plan, err
		}
		if plan.pinSchema != nil && len(plan.peers) > 0 {
			plan.targets = make(map[string]json.RawMessage, len(plan.peers))
			for key := range plan.peers {
				target := destinationMetadata(plans[key].Destinations[destination])
				plan.targets[key], err = plan.pinSchema.project(target, true, nil)
				if err != nil {
					return plan, err
				}
			}
		}
	}
	if err := ops.validate(op.MetadataSchema, metadata, true); err != nil {
		return plan, fmt.Errorf("%s/%s metadata: %w", key, destination, err)
	}
	roots, err := expression.Roots(native)
	if err != nil {
		return plan, fmt.Errorf("%s/%s metadata: %w", key, destination, err)
	}
	deferred := slices.Contains(roots, "facts") || slices.Contains(roots, "evidence")
	plan.environment = slices.Contains(roots, "env")
	for _, peer := range sortedKeys(plan.peers) {
		if err := ops.validate(op.MetadataSchema, plan.peers[peer], true); err != nil {
			return plan, fmt.Errorf("%s/%s peer %s metadata: %w", key, destination, peer, err)
		}
		roots, err := expression.Roots(destinationMetadata(plans[peer].Destinations[destination]))
		if err != nil {
			return plan, fmt.Errorf("%s/%s peer %s metadata: %w", key, destination, peer, err)
		}
		if slices.Contains(roots, "facts") || slices.Contains(roots, "evidence") {
			if !slices.Contains(selected, peer) {
				return plan, fmt.Errorf("%s/%s: peer %s metadata requires preparation", key, destination, peer)
			}
			deferred = true
		}
		plan.environment = plan.environment || slices.Contains(roots, "env")
	}
	if deferred || plan.environment && !environment {
		return plan, nil
	}
	ctx = plan.metadataContext(ctx)
	// Provider validation only receives evaluated metadata. Preparation
	// supplies contexts for declarations that depend on artifact evidence.
	resolved, _, err := resolveMetadata(software.ResourceResult, native, plugin.Facts{}, nil)
	if err != nil {
		return plan, fmt.Errorf("%s/%s metadata: %w", key, destination, err)
	}
	if metadata, err = json.Marshal(resolved); err != nil {
		return plan, err
	}
	peers, err := ops.resolvePeerMetadata(ctx, nil, plans, destination, plan.peers, nil, op.MetadataSchema)
	if err != nil {
		return plan, fmt.Errorf("%s/%s: %w", key, destination, err)
	}
	minimum, err := minimumOS(plugin.Artifact{}, software.MinimumOS)
	if err != nil {
		return plan, fmt.Errorf("%s/%s: %w", key, destination, err)
	}
	request := plugin.ReconcileRequest[json.RawMessage]{Method: "validate", Identity: plugin.Identity{Project: project.Project, Resource: software.Resource.Reference(), Destination: destination}, Root: root, Metadata: metadata, MinimumOS: minimum, Peers: peers}
	if err := ops.call(ctx, connection.Operation, "validate", request, nil); err != nil {
		return plan, fmt.Errorf("%s/%s: %w", key, destination, err)
	}
	return plan, nil
}

func (o *operations) resolvePeerMetadata(ctx context.Context, store *cas.Store, plans map[string]resourcePlan, destination string, peers map[string]json.RawMessage, prepared map[string]preparedResource, schema json.RawMessage) (map[string]json.RawMessage, error) {
	result := make(map[string]json.RawMessage, len(peers))
	for _, key := range sortedKeys(peers) {
		plan := plans[key]
		native := destinationMetadata(plan.Destinations[destination])
		roots, err := expression.Roots(native)
		if err != nil {
			return nil, fmt.Errorf("peer %s metadata: %w", key, err)
		}
		resource, available := prepared[key]
		if (!available || !resource.ready) && (slices.Contains(roots, "facts") || slices.Contains(roots, "evidence")) {
			return nil, fmt.Errorf("peer %s metadata requires preparation", key)
		}
		output := "installer"
		reference, explicitOutput := plan.Destinations[destination]["installer"].(string)
		if explicitOutput {
			output = reference
		}
		artifact, present := resource.outputs[output]
		if available && resource.ready && !present && explicitOutput {
			return nil, fmt.Errorf("peer %s references missing output %s", key, output)
		}
		if present && !artifact.SuppliedFacts && slices.Contains(roots, "facts") {
			artifact.Facts, err = inspectPrepared(ctx, store, artifact)
			if err != nil {
				return nil, fmt.Errorf("peer %s required inspection: %w", key, err)
			}
		}
		metadata, _, err := resolveMetadata(plan.ResourceResult, native, artifact.Facts, artifact.Evidence)
		if err != nil {
			return nil, fmt.Errorf("peer %s metadata: %w", key, err)
		}
		data, err := json.Marshal(metadata)
		if err != nil {
			return nil, err
		}
		if err := o.validate(schema, data, false); err != nil {
			return nil, fmt.Errorf("peer %s metadata: %w", key, err)
		}
		result[key] = data
	}
	return result, nil
}

// resource is reserved Stemma syntax within destination metadata.
// Only the reference is decoded here; surrounding native properties stay opaque.
func publicationReferences(value any) ([]plugin.ResourceReference, error) {
	var references []plugin.ResourceReference
	switch value := value.(type) {
	case map[string]any:
		for _, key := range sortedKeys(value) {
			if key == "resource" {
				if expression.Has(value[key]) {
					return nil, fmt.Errorf("resource references must be literal")
				}
				data, err := json.Marshal(value[key])
				if err != nil {
					return nil, err
				}
				var ref plugin.ResourceReference
				decoder := json.NewDecoder(bytes.NewReader(data))
				decoder.DisallowUnknownFields()
				if err := decoder.Decode(&ref); err != nil {
					return nil, fmt.Errorf("resource: %w", err)
				}
				if err := ref.Validate(); err != nil {
					return nil, err
				}
				references = append(references, ref)
				continue
			}
			nested, err := publicationReferences(value[key])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			references = append(references, nested...)
		}
	case []any:
		for i, item := range value {
			nested, err := publicationReferences(item)
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			references = append(references, nested...)
		}
	}
	return references, nil
}

func mergeOrigins(explicit, derived map[string]string) map[string]string {
	result := make(map[string]string)
	maps.Copy(result, derived)
	maps.Copy(result, explicit)
	return result
}

// Schema annotations describe credentials for built-in and executable providers alike.
func connectionIdentity(value any, schemas []map[string]any, root map[string]any) (any, bool) {
	var expanded []map[string]any
	for _, schema := range schemas {
		expanded = append(expanded, schemaAnnotations(schema, root, map[string]bool{})...)
	}
	for _, schema := range expanded {
		if schema["writeOnly"] == true {
			return nil, false
		}
	}
	switch value := value.(type) {
	case map[string]any:
		result := map[string]any{}
		for key, child := range value {
			var fields []map[string]any
			for _, schema := range expanded {
				properties, _ := schema["properties"].(map[string]any)
				field, _ := properties[key].(map[string]any)
				if field == nil {
					field, _ = schema["additionalProperties"].(map[string]any)
				}
				fields = append(fields, field)
			}
			if identity, keep := connectionIdentity(child, fields, root); keep {
				result[key] = identity
			}
		}
		return result, true
	case []any:
		result := make([]any, len(value))
		var items []map[string]any
		for _, schema := range expanded {
			item, _ := schema["items"].(map[string]any)
			items = append(items, item)
		}
		for i, child := range value {
			result[i], _ = connectionIdentity(child, items, root)
		}
		return result, true
	default:
		return value, true
	}
}

func schemaAnnotations(schema, root map[string]any, visited map[string]bool) []map[string]any {
	result := []map[string]any{schema}
	if ref, _ := schema["$ref"].(string); strings.HasPrefix(ref, "#/") && !visited[ref] {
		visited[ref] = true
		target := root
		for part := range strings.SplitSeq(strings.TrimPrefix(ref, "#/"), "/") {
			part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
			target, _ = target[part].(map[string]any)
		}
		result = append(result, schemaAnnotations(target, root, visited)...)
	}
	for _, key := range []string{"allOf", "anyOf", "oneOf"} {
		branches, _ := schema[key].([]any)
		for _, branch := range branches {
			child, _ := branch.(map[string]any)
			result = append(result, schemaAnnotations(child, root, visited)...)
		}
	}
	return result
}
