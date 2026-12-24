package reasoning

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
)

func TestPlannerBuildsEligibilityPlanWithOAGQueriesAndRule(t *testing.T) {
	planner := NewPlanner()
	intent := ReasoningIntent{
		IntentID: "intent_001",
		Goal:     GoalEligibilityCheck,
		TargetObjects: []TargetObject{{
			EntityType:  "VehicleTrim",
			Constraints: map[string]any{"brand": "比亚迪", "series": "汉"},
		}},
		Constraints:     map[string]any{"region": "广东"},
		RequestedOutput: RequestedOutput{Fields: []string{"eligible", "amount", "policy_basis"}},
	}

	plan, err := planner.Plan(intent)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(plan.Steps) != 4 {
		t.Fatalf("steps = %d", len(plan.Steps))
	}
	if plan.Steps[0].Type != StepOAGQuery || plan.Steps[0].OAGQuery.QueryType != oag.QueryObjectSearch {
		t.Fatalf("first step = %#v", plan.Steps[0])
	}
	if plan.Steps[1].Type != StepOAGQuery || plan.Steps[1].OAGQuery.Target.EntityTypes[0] != "SubsidyPolicy" {
		t.Fatalf("second step = %#v", plan.Steps[1])
	}
	if plan.Steps[2].Type != StepRuleEval || plan.Steps[2].RuleID != "auto_retail.subsidy_eligibility" {
		t.Fatalf("third step = %#v", plan.Steps[2])
	}
	if plan.Steps[3].Type != StepAnswerAssembly {
		t.Fatalf("fourth step = %#v", plan.Steps[3])
	}
}

func TestPlannerRejectsIllegalStepType(t *testing.T) {
	step := ReasoningStep{Type: StepType("registry_sql")}
	if err := step.Validate(); err == nil {
		t.Fatal("expected illegal step type error")
	}
}
