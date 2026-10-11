package cognitive

import (
	"context"
	"testing"

	"dintal.io/ontology/schema"
)

type functionRuntimeSnapshot struct{ model *schema.OntologyModel }

func (s functionRuntimeSnapshot) CurrentModel() *schema.OntologyModel { return s.model }

func TestFunctionRuntimeEvaluatesExprFunction(t *testing.T) {
	runtime := NewFunctionRuntime(functionRuntimeSnapshot{model: &schema.OntologyModel{
		Functions: []schema.FunctionSpec{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "budget_rate"},
			Inputs:             []schema.FunctionPort{{Name: "actual", Required: true}, {Name: "budget", Required: true}},
			Outputs:            []schema.FunctionPort{{Name: "rate"}},
			ImplementationRef:  "expr://actual / budget",
			Deterministic:      true,
		}},
	}})
	got, err := runtime.Run(context.Background(), FunctionRunRequest{FunctionID: "budget_rate", Inputs: map[string]any{"actual": 25, "budget": 100}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Outputs["rate"] != float64(0.25) {
		t.Fatalf("outputs = %#v, want rate=0.25", got.Outputs)
	}
}
