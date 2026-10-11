package function

import (
	"context"
	"testing"

	"dintal.io/ontology/schema"
)

type snapshot struct{ model *schema.OntologyModel }

func (s snapshot) CurrentModel() *schema.OntologyModel { return s.model }

func TestRuntimeEvaluatesExpressionFunction(t *testing.T) {
	runtime := NewRuntime(snapshot{model: &schema.OntologyModel{
		Functions: []schema.FunctionSpec{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "budget_rate"},
			Inputs:             []schema.FunctionPort{{Name: "actual", Required: true}, {Name: "budget", Required: true}},
			Outputs:            []schema.FunctionPort{{Name: "rate"}},
			ImplementationRef:  "expr://actual / budget",
			Deterministic:      true,
		}},
	}})
	got, err := runtime.Run(context.Background(), RunRequest{FunctionID: "budget_rate", Inputs: map[string]any{"actual": 25, "budget": 100}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Outputs["rate"] != float64(0.25) {
		t.Fatalf("outputs = %#v, want rate=0.25", got.Outputs)
	}
}
