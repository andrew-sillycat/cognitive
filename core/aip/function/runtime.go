// Package function provides deterministic execution for ontology FunctionSpec
// definitions. It consumes a published ontology model and has no dependency
// on the service assembly package.
package function

import (
	"context"
	"fmt"
	"strings"

	"dintal.io/harvest/aip/logic"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// ModelProvider is the smallest snapshot dependency required by the runtime.
type ModelProvider interface {
	CurrentModel() *schema.OntologyModel
}

// Runtime executes side-effect-free FunctionSpec definitions.
type Runtime struct {
	snapshot ModelProvider
}

type RunRequest struct {
	FunctionID string         `json:"function_id"`
	Inputs     map[string]any `json:"inputs,omitempty"`
}

type RunResponse struct {
	FunctionID        string           `json:"function_id"`
	Outputs           map[string]any   `json:"outputs"`
	ImplementationRef string           `json:"implementation_ref,omitempty"`
	Deterministic     bool             `json:"deterministic"`
	Steps             []BlockStepTrace `json:"steps,omitempty"`
	Paused            bool             `json:"paused,omitempty"`
}

func NewRuntime(snapshot ModelProvider) *Runtime { return &Runtime{snapshot: snapshot} }

func (r *Runtime) Run(ctx context.Context, req RunRequest) (*RunResponse, error) {
	if r == nil || r.snapshot == nil {
		return nil, fmt.Errorf("function runtime not configured")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	model := r.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("function runtime: ontology snapshot is nil")
	}
	var fn *schema.FunctionSpec
	for i := range model.Functions {
		if model.Functions[i].ID == strings.TrimSpace(req.FunctionID) {
			fn = &model.Functions[i]
			break
		}
	}
	if fn == nil {
		return nil, fmt.Errorf("function %q not found", req.FunctionID)
	}
	return Evaluate(ctx, *fn, req.Inputs)
}

// Evaluate runs an explicit immutable definition without looking up live data.
func Evaluate(ctx context.Context, fn schema.FunctionSpec, inputs map[string]any) (*RunResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if fn.Mode != "" && fn.Mode != "calculation" {
		return nil, fmt.Errorf("function %q requires an ontology query runner", fn.ID)
	}
	for _, input := range fn.Inputs {
		if input.Required {
			if _, ok := inputs[input.Name]; !ok {
				return nil, fmt.Errorf("function %q missing required input %q", fn.ID, input.Name)
			}
		}
	}
	ref := strings.TrimSpace(fn.ImplementationRef)
	if !strings.HasPrefix(ref, "expr://") {
		return nil, fmt.Errorf("function %q implementation %q is not registered", fn.ID, fn.ImplementationRef)
	}
	evaluate := logic.EvalExpression
	for _, ports := range [][]schema.FunctionPort{fn.Inputs, fn.Outputs} {
		for _, p := range ports {
			if p.Type == schema.ValueTypeMoneyFen || p.Type == schema.ValueTypeRateBps {
				evaluate = logic.EvalExactExpression
			}
		}
	}
	value, err := evaluate(strings.TrimPrefix(ref, "expr://"), inputs)
	if err != nil {
		return nil, fmt.Errorf("function %q: %w", fn.ID, err)
	}
	outputs := map[string]any{"result": value}
	if len(fn.Outputs) == 1 {
		outputs = map[string]any{fn.Outputs[0].Name: value}
	} else if len(fn.Outputs) > 1 {
		return nil, fmt.Errorf("function %q has %d outputs but expr implementation returns one value", fn.ID, len(fn.Outputs))
	}
	return &RunResponse{FunctionID: fn.ID, Outputs: outputs, ImplementationRef: fn.ImplementationRef, Deterministic: fn.Deterministic}, nil
}
