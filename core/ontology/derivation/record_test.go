package derivation_test

import (
	. "github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"testing"
	"time"
)

func TestRecordBoundaries(t *testing.T) {
	amount := Value{Type: "money_fen", Text: "9007199254740993"}
	key := AlignmentKey{OperatorID: "limit", TargetID: "loan-1", ContractIDs: []string{"A", "B"}, Site: "collateral"}
	input := Input{Value: amount, Source: "asset/revision-1"}
	step := DerivationStep{ID: "1", Key: key, Version: "v1", Status: Evaluated, Inputs: map[string]Input{"value": input}, Outputs: map[string]Value{"nominal": amount, "limit": amount}}
	step2 := step
	step2.ID = "2"
	step2.Inputs = map[string]Input{"value": {Value: amount, From: &OutputRef{StepID: "1", Port: "limit"}}}
	now := time.Now()
	r := DerivationRecord{Schema: 1, Host: "test", RunID: "run", Tenant: "t", DataTenant: "t", Org: "o", Actor: "user", Stage: "formal", ScopeDigest: "scope", ModelVersion: "v1", AsOf: now, ExecutedAt: now, Steps: []DerivationStep{step, step2}}
	if err := r.Validate(); err != nil || !step.Key.Equal(step2.Key) {
		t.Fatal(err)
	}
	for _, status := range []string{ShortCircuited, MissingInput, Unevaluated} {
		s := DerivationStep{ID: "3", Key: key, Status: status, Reason: "unavailable"}
		r.Steps = append(r.Steps[:2], s)
		if err := r.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	r.Steps = r.Steps[:2]
	for _, ref := range []OutputRef{{"1", "unknown"}, {"2", "limit"}, {"missing", "nominal"}} {
		r.Steps[1].Inputs["value"] = Input{Value: amount, From: &ref}
		if r.Validate() == nil {
			t.Fatal(ref)
		}
	}
	for _, in := range []Input{
		{Value: amount, Source: "assumption"},
		{Value: Value{"money_fen", "1.5"}, Source: "asset"},
		{Value: Value{"rate_bps", "1"}, From: &OutputRef{"1", "limit"}},
	} {
		r.Steps[1].Inputs["value"] = in
		if r.Validate() == nil {
			t.Fatal(in)
		}
	}
	r.Steps = []DerivationStep{step}
	for _, change := range []func(*DerivationRecord){func(other *DerivationRecord) { other.CaseID = "different" }, func(other *DerivationRecord) { other.DataTenant = "different" }, func(other *DerivationRecord) { other.ScopeDigest = "different" }} {
		other := r
		change(&other)
		if r.SameScope(other) {
			t.Fatal("cross-scope alignment")
		}
	}
	r.Steps = []DerivationStep{step, step}
	if r.Validate() == nil {
		t.Fatal("duplicate step id")
	}
}
