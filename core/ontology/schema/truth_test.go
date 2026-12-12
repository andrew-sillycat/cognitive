package schema

import (
	"encoding/json"
	"testing"
)

func TestCompositeDecisions(t *testing.T) {
	m := &OntologyModel{}
	tp := &TruthPolicyDef{AuthorityOrder: []string{"a", "b"}, ResolutionStrategy: TruthResolutionConservativeMax, DeviationThreshold: "0.05"}
	money := func(n, c string) any { return map[string]any{"currency": c, "amount_fen": json.Number(n)} }
	check := func(typ, ref string, a, b any, want string) {
		t.Helper()
		et := EntityTypeDef{Properties: map[string]PropertyDef{"x": {Type: typ, StructRef: ref, TruthPolicy: tp}}}
		values := map[string]any{"a": a}
		if b != nil {
			values["b"] = b
		}
		d, err := m.ResolveCompositeTruth(et, "x", values)
		if (err == nil) != (want != "") || d.Source != want {
			t.Errorf("%v: %+v %v want %s", values, d, err, want)
		}
	}
	for _, tc := range []struct{ a, b, want string }{{"95", "100", "b"}, {"94", "100", ""}, {"0", "0", "a"}, {"-100", "-95", "b"}, {"-1", "1", ""}, {"9223372036854775806", "9223372036854775807", "b"}} {
		check(ValueTypeStruct, "Money", money(tc.a, "CNY"), money(tc.b, "CNY"), tc.want)
	}
	a, b := money("1", "CNY"), money("2", "CNY")
	check(ValueTypeStruct, "Money", a, money("1", "USD"), "")
	check(ValueTypeStruct, "Money", a, nil, "")
	tp.ResolutionStrategy = TruthResolutionExactConsensus
	tp.DeviationThreshold = ""
	copyA := money("1", "CNY")
	copyA.(map[string]any)["raw_text"] = "原文"
	check(ValueTypeStructArray, "Money", []any{a, b}, []any{copyA, b}, "a")
	check(ValueTypeStructArray, "Money", []any{a, b}, []any{b, a}, "")
	start := map[string]any{"valid_from": "2026-01-01"}
	check(ValueTypeStruct, "DateRange", start, start, "a")
	check(ValueTypeStruct, "DateRange", start, map[string]any{"valid_from": "2026-01-02"}, "")
}
