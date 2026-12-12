package schema

import (
	"encoding/json"
	"testing"
)

func TestMoneyPatchBoundaries(t *testing.T) {
	model := &OntologyModel{}
	et := EntityTypeDef{Properties: map[string]PropertyDef{"capital": {Type: ValueTypeStruct, StructRef: BuiltinStructMoney}}}
	if err := model.ValidateStructPatch(et, map[string]any{"name": "unrelated"}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []any{0, int64(-1), json.Number("-9223372036854775808"), json.Number("9223372036854775807")} {
		if err := model.ValidateStructPatch(et, map[string]any{"capital": map[string]any{"currency": "CNY", "amount_fen": n}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, v := range []any{float64(0), "123", true, json.Number("1.0"), json.Number("1e3"), json.Number("9223372036854775808"), json.Number("+1")} {
		issue := CheckMoney("capital", map[string]any{"currency": "CNY", "amount_fen": v})
		if issue == nil || issue.Path != "capital.amount_fen" {
			t.Fatalf("invalid %v: %v", v, issue)
		}
	}
	for _, v := range []any{"cny", "US", "123", true, nil} {
		if issue := CheckMoney("capital", map[string]any{"currency": v, "amount_fen": 1}); issue == nil || issue.Path != "capital.currency" {
			t.Fatal(v, issue)
		}
	}
}
