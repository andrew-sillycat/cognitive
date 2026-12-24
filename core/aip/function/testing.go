package function

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var ErrImplementationPending = errors.New("implementation pending: 执行器尚未绑定")

type TestRequest struct {
	Definition functions.Definition `json:"definition"`
	Inputs     map[string]any       `json:"inputs"`
	Expected   map[string]any       `json:"expected,omitempty"`
}
type TestResult struct {
	FunctionID        string         `json:"function_id"`
	Version           string         `json:"version"`
	Revision          int64          `json:"revision"`
	Digest            string         `json:"digest"`
	Inputs            map[string]any `json:"inputs"`
	Outputs           map[string]any `json:"outputs"`
	Passed            *bool          `json:"passed"`
	DurationMS        float64        `json:"duration_ms"`
	ImplementationRef string         `json:"implementation_ref"`
}

func TestDefinition(ctx context.Context, contracts *functions.Service, namespace string, req TestRequest) (*TestResult, error) {
	if err := contracts.Validate(ctx, namespace, &req.Definition); err != nil {
		return nil, err
	}
	f := req.Definition.Spec
	started := time.Now()
	got, err := EvaluateDefinition(ctx, contracts, namespace, req.Definition, req.Inputs)
	if err != nil {
		return nil, err
	}
	if req.Expected != nil {
		if err := contracts.ValidateValues(ctx, namespace, f.Outputs, req.Expected); err != nil {
			return nil, err
		}
	}
	raw, _ := json.Marshal(struct {
		Definition functions.Definition
		Inputs     map[string]any
	}{req.Definition, req.Inputs})
	digest := sha256.Sum256(raw)
	result := &TestResult{FunctionID: f.ID, Version: f.Version, Revision: req.Definition.Revision, Digest: hex.EncodeToString(digest[:]), Inputs: req.Inputs, Outputs: got.Outputs, ImplementationRef: got.ImplementationRef, DurationMS: float64(time.Since(started).Microseconds()) / 1000}
	if req.Expected != nil {
		actual, _ := json.Marshal(got.Outputs)
		expected, _ := json.Marshal(req.Expected)
		passed := string(actual) == string(expected)
		result.Passed = &passed
	}
	return result, nil
}

func EvaluateDefinition(ctx context.Context, contracts *functions.Service, namespace string, definition functions.Definition, inputs map[string]any) (*RunResponse, error) {
	if definition.Spec.Mode == "ontology_query" || definition.Implementation.Kind != "expression" || definition.BindingStatus != "ready" {
		return nil, ErrImplementationPending
	}
	f := definition.Spec
	for _, ports := range [][]schema.FunctionPort{f.Inputs, f.Outputs} {
		for _, p := range ports {
			if p.Type == "decimal" {
				return nil, fmt.Errorf("%w: decimal 精确计算尚未接入表达式执行器", ErrImplementationPending)
			}
		}
	}
	if err := contracts.ValidateValues(ctx, namespace, f.Inputs, inputs); err != nil {
		return nil, err
	}
	got, err := Evaluate(ctx, f, inputs)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", functions.ErrInvalid, err)
	}
	// Validate the output too: an expression cannot silently violate its signature.
	if err = contracts.ValidateValues(ctx, namespace, f.Outputs, got.Outputs); err != nil {
		return nil, err
	}
	return got, nil
}
