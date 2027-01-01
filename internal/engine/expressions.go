package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"

	"github.com/woodleighschool/stemma/internal/config"
	"github.com/woodleighschool/stemma/internal/expression"
	"github.com/woodleighschool/stemma/plugin"
)

// resourceDeclaration composes the declaration a resource's kind discovers.
// Its expressions stay as written: discovery describes the resource, and each
// later step evaluates the values it uses.
func resourceDeclaration(resource config.Resource) (map[string]any, error) {
	raw := config.Merge(resource.Spec, nil)
	if err := literalReferences(schedulingReferences(resource, raw)); err != nil {
		return nil, err
	}
	if err := expression.Check(raw, "env", "facts", "evidence", "inputs"); err != nil {
		return nil, err
	}
	settings := maps.Clone(raw)
	delete(settings, "destinations")
	if !evaluatesPreparation(resource) {
		return raw, expression.Check(settings, "env")
	}
	if err := expression.Check(settings["inputs"], "env"); err != nil {
		return nil, fmt.Errorf("inputs: %w", err)
	}
	delete(settings, "inputs")
	return raw, expression.Check(settings, "env", "inputs")
}

// evaluatesPreparation reports a kind whose preparation settings can read its
// acquired inputs, so it evaluates them itself.
func evaluatesPreparation(resource config.Resource) bool {
	return resource.APIVersion == "stemma/v1alpha1" && resource.Kind == "BuildMacPkg"
}

// checkVariables confines what a kind discovered to the environment variables
// its declaration names. What destinations read stays with destinations.
func checkVariables(declaration map[string]any, result plugin.ResourceResult) error {
	settings := maps.Clone(declaration)
	delete(settings, "destinations")
	for _, scope := range []struct{ declared, discovered any }{
		{settings, map[string]any{"inputs": result.Inputs, "config": result.Config, "subjects": result.Subjects}},
		{declaration, result.Destinations},
	} {
		declared, err := expression.Variables(scope.declared)
		if err != nil {
			return err
		}
		data, err := json.Marshal(scope.discovered)
		if err != nil {
			return err
		}
		var discovered any
		if err := json.Unmarshal(data, &discovered); err != nil {
			return err
		}
		names, err := expression.Variables(discovered)
		if err != nil {
			return fmt.Errorf("discovered settings: %w", err)
		}
		for _, name := range names {
			if !slices.Contains(declared, name) {
				return fmt.Errorf("kind reads environment variable %q, which the declaration does not name there", name)
			}
		}
	}
	return nil
}

// evaluated resolves the environment expressions of a value's JSON fields. A
// value without any is returned as it is.
func evaluated[T any](value T) (T, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return value, err
	}
	var written any
	if err := json.Unmarshal(data, &written); err != nil {
		return value, err
	}
	resolved, err := expression.EvalWithEnvironment(written, nil)
	if err != nil || reflect.DeepEqual(resolved, written) {
		return value, err
	}
	if data, err = json.Marshal(resolved); err != nil {
		return value, err
	}
	var result T
	return result, json.Unmarshal(data, &result)
}

// evaluateInput resolves an input for its acquisition and checks the settings
// its expressions supplied.
func (o *operations) evaluateInput(ctx context.Context, input plugin.Input) (plugin.Input, error) {
	resolved, err := evaluated(input)
	if err != nil {
		return input, err
	}
	resolved.Base = input.Base
	if expression.Has(input.Config) {
		err = o.validateInput(ctx, resolved)
	}
	return resolved, err
}

// evaluatePreparation resolves a resource's preparation settings, which must
// then satisfy the kind's schema without the allowance for expressions.
func (o *operations) evaluatePreparation(plan resourcePlan) (resourcePlan, error) {
	if evaluatesPreparation(plan.Resource) {
		var settings any
		if err := json.Unmarshal(plan.Config, &settings); err != nil {
			return plan, err
		}
		var err error
		plan.Environment, err = expression.Environment(settings)
		return plan, err
	}
	settings, err := evaluated(plan.Config)
	if err != nil || bytes.Equal(settings, plan.Config) {
		return plan, err
	}
	declaration, err := resourceDeclaration(plan.Resource)
	if err != nil {
		return plan, err
	}
	destinations, published := declaration["destinations"]
	delete(declaration, "destinations")
	if declaration, err = evaluated(declaration); err != nil {
		return plan, err
	}
	if published {
		declaration["destinations"] = destinations
	}
	data, err := json.Marshal(declaration)
	if err != nil {
		return plan, err
	}
	op, err := o.operation(plan.Operation)
	if err != nil {
		return plan, err
	}
	if err := o.validate(op.ConfigSchema, data, false); err != nil {
		return plan, fmt.Errorf("config: %w", err)
	}
	plan.Config = settings
	return plan, nil
}

// Scheduling references are resolved before acquisition and remain literal.
func literalReferences(references map[string]any) error {
	for _, field := range sortedKeys(references) {
		if expression.Has(references[field]) {
			return fmt.Errorf("%s: reference must be literal", field)
		}
	}
	return nil
}

func schedulingReferences(resource config.Resource, spec map[string]any) map[string]any {
	references := map[string]any{}
	// A value standing where references belong could produce them once
	// evaluated, so it counts as one and must be literal too.
	object := func(value any, location string) map[string]any {
		fields, ok := value.(map[string]any)
		if !ok && value != nil {
			references[location] = value
		}
		return fields
	}
	field := func(value any, key, location string) {
		object, _ := value.(map[string]any)
		if reference, exists := object[key]; exists {
			references[location+"["+strconv.Quote(key)+"]"] = reference
		}
	}
	input := func(value any, location string) {
		fields := object(value, location)
		field(fields, "resource", location)
		field(fields, "resolver", location)
	}
	if resource.APIVersion == "stemma/v1alpha1" {
		switch resource.Kind {
		case "MacSoftware", "WindowsSoftware":
			input(spec["source"], "$[\"source\"]")
			if resource.Kind == "WindowsSoftware" {
				content := object(spec["content"], "$[\"content\"]")
				files := object(content["files"], "$[\"content\"][\"files\"]")
				for name, value := range files {
					input(value, "$[\"content\"][\"files\"]["+strconv.Quote(name)+"]")
				}
			}
		case "BuildMacPkg":
			inputs := object(spec["inputs"], "$[\"inputs\"]")
			for name, value := range inputs {
				input(value, "$[\"inputs\"]["+strconv.Quote(name)+"]")
			}
			for _, area := range []string{"payload", "scripts"} {
				entries, _ := spec[area].(map[string]any)
				for name, value := range entries {
					field(value, "$input", "$["+strconv.Quote(area)+"]["+strconv.Quote(name)+"]")
				}
			}
		}
	}
	// Publication references are reserved inside destination metadata, not inside
	// source settings, file entries, or a plugin's arbitrary configuration.
	var publications func(any, string)
	publications = func(value any, location string) {
		switch value := value.(type) {
		case map[string]any:
			for key, child := range value {
				path := location + "[" + strconv.Quote(key) + "]"
				if key == "resource" {
					references[path] = child
				} else {
					publications(child, path)
				}
			}
		case []any:
			for index, child := range value {
				publications(child, fmt.Sprintf("%s[%d]", location, index))
			}
		}
	}
	destinations, _ := spec["destinations"].(map[string]any)
	for name, value := range destinations {
		location := "$[\"destinations\"][" + strconv.Quote(name) + "]"
		field(value, "installer", location)
		field(value, "inputs", location)
		metadata, _ := value.(map[string]any)
		publications(destinationMetadata(metadata), location)
	}
	return references
}
