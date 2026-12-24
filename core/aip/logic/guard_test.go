package logic

import (
	"context"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLogicGuardCollectsGoverningLogicAndRanksStrength(t *testing.T) {
	model := &schema.OntologyModel{Logic: []schema.LogicDef{
		{
			ID: "soft-rule", Intent: "soft", LogicType: schema.LogicTypeConstraint, Governs: []string{"submit"}, Strength: schema.StrengthSoft, Priority: 100,
			Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Condition: &schema.LogicConditionDef{All: []schema.LogicPredicateDef{{Fact: "amount", Operator: "contains", Value: []string{"10"}}}},
		},
		{
			ID: "hard-rule", Intent: "hard", LogicType: schema.LogicTypeConstraint, Governs: []string{"ActionDef:submit"}, Strength: schema.StrengthHard, Priority: 10,
			Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Condition: &schema.LogicConditionDef{All: []schema.LogicPredicateDef{{Fact: "amount", Operator: "contains", Value: []string{"10"}}}},
		},
	}}
	guard := NewLogicGuard(StaticSnapshot{Model: model}, NewLogicDryRunService(StaticSnapshot{Model: model}, nil))
	decision, err := guard.Evaluate(context.Background(), GuardInput{ProposalRef: "p1", ActionID: "submit", Facts: map[string]string{"amount": "10"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Decision != "deny" {
		t.Fatalf("decision = %q, want deny: %#v", decision.Decision, decision)
	}
	if len(decision.LogicRefs) != 2 || decision.LogicRefs[0] != "hard-rule" {
		t.Fatalf("logic refs = %#v, want hard-rule first", decision.LogicRefs)
	}
}

func TestLogicGuardSkipsInactiveAndOutOfScopeLogic(t *testing.T) {
	model := &schema.OntologyModel{Logic: []schema.LogicDef{{
		ID: "future", Intent: "future", LogicType: schema.LogicTypeConstraint, Governs: []string{"submit"}, Strength: schema.StrengthHard,
		EffectiveFrom: "2030-01-01", Scope: &schema.LogicScopeDef{Domain: "other"},
	}}}
	guard := NewLogicGuard(StaticSnapshot{Model: model}, NewLogicDryRunService(StaticSnapshot{Model: model}, nil))
	decision, err := guard.Evaluate(context.Background(), GuardInput{ActionID: "submit", Domain: "sales", Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Decision != "allow" {
		t.Fatalf("decision = %q, want allow", decision.Decision)
	}
}
