package function

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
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
	// Explicit query contracts cannot bypass the query runner by supplying expr://.
	_, err = Evaluate(context.Background(), schema.FunctionSpec{Mode: "ontology_query", ImplementationRef: "expr://1"}, nil)
	if err == nil {
		t.Fatal("scalar runtime accepted an ontology query")
	}
}

func TestFinancialExpression(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want any
	}{
		{"amount - 9007199254740992", int64(1)},
		{"amount > 9007199254740992", true},
		{"round(amount * 10000 / 10000,0)", int64(9007199254740993)},
		{"round(-5 / 2,0)", int64(-3)},
		{"round(3150000000 * 10000 / max(1,4470600000),0)", int64(7046)},
		{"amount / 2", nil}, {"amount * 10000", nil}, {"1/0", nil},
	} {
		fn := schema.FunctionSpec{Inputs: []schema.FunctionPort{{Name: "amount", Type: "money_fen"}}, ImplementationRef: "expr://" + tc.expr}
		got, err := Evaluate(t.Context(), fn, map[string]any{"amount": int64(9007199254740993)})
		if tc.want == nil {
			if err == nil {
				t.Errorf("accepted %s", tc.expr)
			}
			continue
		}
		if err != nil || got.Outputs["result"] != tc.want {
			t.Errorf("%s: got %+v %v, want %v", tc.expr, got, err, tc.want)
		}
	}
}
