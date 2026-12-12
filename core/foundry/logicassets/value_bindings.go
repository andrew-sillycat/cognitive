package logicassets

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/ontology/schema"
)

type ValueBinding struct {
	Namespace  string               `json:"namespace,omitempty"`
	Definition valuetypes.ValueType `json:"definition"`
	Digest     string               `json:"digest"`
}
type ValueBindings struct {
	Inputs map[string]ValueBinding `json:"inputs"`
	Output *ValueBinding           `json:"output,omitempty"`
}

func ValueDigest(value valuetypes.ValueType) string {
	raw, _ := json.Marshal(value)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// ConvertFunctionWithValues captures immutable source type definitions. Missing
// or unsupported bindings remain explicit blockers rather than disappearing.
func ConvertFunctionWithValues(ctx context.Context, namespace, project string, source functions.Definition, values *valuetypes.Service) (Definition, error) {
	d, err := ConvertFunction(namespace, project, source)
	if err != nil {
		return d, err
	}
	if values == nil || len(source.Spec.Outputs) != 1 {
		return d, nil
	}
	bindings := ValueBindings{Inputs: map[string]ValueBinding{}}
	issues := []string{}
	resolve := func(port schema.FunctionPort) *ValueBinding {
		if port.ValueTypeRef == "" {
			return nil
		}
		value, err := values.Get(ctx, namespace, port.ValueTypeRef, port.ValueTypeVersion)
		if err != nil {
			issues = append(issues, "Value Type cannot be resolved: "+port.ValueTypeRef+"@"+port.ValueTypeVersion)
			return nil
		}
		if err = valuetypes.ValidateDefinition(*value); err != nil {
			issues = append(issues, err.Error())
			return nil
		}
		return &ValueBinding{Namespace: namespace, Definition: *value, Digest: ValueDigest(*value)}
	}
	for _, port := range source.Spec.Inputs {
		if b := resolve(port); b != nil {
			bindings.Inputs[port.Name] = *b
		}
	}
	bindings.Output = resolve(source.Spec.Outputs[0])
	var contract map[string]json.RawMessage
	if err = json.Unmarshal(d.Contract, &contract); err != nil {
		return d, err
	}
	contract["value_bindings"], err = json.Marshal(bindings)
	if err != nil {
		return d, err
	}
	d.Contract, err = json.Marshal(contract)
	if err != nil {
		return d, err
	}
	var config map[string]map[string]json.RawMessage
	if err = json.Unmarshal(d.Implementation.Config, &config); err != nil {
		return d, err
	}
	var previous []string
	_ = json.Unmarshal(config["editor"]["migrationIssues"], &previous)
	for _, issue := range previous {
		if !strings.HasPrefix(issue, "Value Type binding requires migration: ") {
			issues = append(issues, issue)
		}
	}
	config["editor"]["migrationIssues"], err = json.Marshal(issues)
	if err != nil {
		return d, err
	}
	d.Implementation.Config, err = json.Marshal(config)
	return d, err
}
