package modelcheck

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestJourneyReleaseReferences(t *testing.T) {
	d := schema.JourneyDef{ID: "check", Version: "1.0.0", Objective: "verify", TrackedObjectType: "DDCase",
		ConcurrencyKey: []string{"case_id", "collateral_asset_id"}, InitialStage: "collect",
		GoalStages:      []schema.JourneyGoalStage{{ID: "collect"}},
		Outcome:         &schema.JourneyOutcomeSpec{Success: &schema.ConditionExpr{Evidence: &schema.EvidencePresentPredicate{MaterialCode: "M56"}}},
		ContextBindings: []schema.JourneyContextBinding{{BlockType: "oag_scope", Ref: "oag_scope://case", When: schema.ConditionExpr{StageIn: []string{"collect"}}, OAGScope: &schema.JourneyOAGScope{MaterialCodes: []string{"M56"}}}}}
	m := &schema.OntologyModel{MaterialCatalog: []schema.MaterialSpecDef{{Code: "M56", Name: "report"}}}
	check := func(def schema.JourneyDef, want string) {
		t.Helper()
		m.Journeys = []schema.JourneyDef{def}
		for _, issue := range ValidateModel(m).Issues {
			if issue.Code == want {
				return
			}
			if want == "" && len(issue.Code) >= 8 && issue.Code[:8] == "journey." {
				t.Fatalf("valid release: %+v", issue)
			}
		}
		if want != "" {
			t.Fatalf("missing %s", want)
		}
	}
	check(d, "")
	rule := schema.JourneyContextBinding{BlockType: "policy", Ref: "rule://credit@1.0.0", When: schema.ConditionExpr{StageIn: []string{"collect"}}}
	m.Journeys[0].ContextBindings = append(m.Journeys[0].ContextBindings, rule)
	if ValidateJourneyAssets(m, nil) == nil || ValidateJourneyAssets(m, func(r schema.JourneyRefParts) bool { return r.Version == "2.0.0" }) == nil {
		t.Fatal("accepted missing rule version")
	}
	if err := ValidateJourneyAssets(m, func(r schema.JourneyRefParts) bool { return r.ID == "credit" && r.Version == "1.0.0" }); err != nil {
		t.Fatal(err)
	}
	bad := d
	bad.ConcurrencyKey = []string{"typo"}
	check(bad, "journey.concurrency_key_invalid")
	bad = d
	bad.Stages = []schema.JourneyStageDef{{ID: "collect"}}
	check(bad, "journey.goal_stage_duplicate")
	d.Outcome.Success.Evidence.MaterialCode = "M99"
	check(d, "journey.condition_material_dangling")
	d.Outcome.Success = &schema.ConditionExpr{Fact: &schema.FactComparePredicate{PropertyRef: "invalid", Operator: "exists"}}
	check(d, "journey.condition_property_dangling")
	d.ContextBindings[0].Ref = "function://foo@latest"
	d.ContextBindings[0].BlockType = "tool"
	check(d, "journey.context_binding_invalid")
}
