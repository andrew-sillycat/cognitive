package reasoning

import (
	"fmt"

	"dintal.io/ontology/oag"
	"dintal.io/ontology/registry"
)

type Planner struct{}

func NewPlanner() *Planner { return &Planner{} }

func (p *Planner) Plan(intent ReasoningIntent) (ReasoningPlan, error) {
	plan := ReasoningPlan{PlanID: "plan_" + nonEmpty(intent.IntentID, "001"), IntentID: intent.IntentID}
	if len(intent.UnresolvedSlots) > 0 || len(intent.TargetObjects) == 0 {
		plan.Steps = []ReasoningStep{{StepID: "gap_001", Type: StepGapSignal}}
		return plan, nil
	}

	switch intent.Goal {
	case GoalEligibilityCheck:
		plan.Steps = p.planEligibility(intent)
	case GoalPropertyLookup, GoalLookup:
		plan.Steps = []ReasoningStep{
			p.objectSearchStep("q_001", intent.TargetObjects[0], intent.Constraints),
			{StepID: "answer_001", Type: StepAnswerAssembly, DependsOn: []string{"q_001"}},
		}
	case GoalRelationLookup, GoalTraverse:
		plan.Steps = []ReasoningStep{
			{StepID: "q_001", Type: StepOAGQuery, OAGQuery: oag.QueryRequest{QueryType: oag.QueryNeighborhood, Target: oag.Target{ObjectIDs: []string{intent.TargetObjects[0].ObjectID}}, Constraints: defaultConstraints(intent.Constraints)}},
			{StepID: "answer_001", Type: StepAnswerAssembly, DependsOn: []string{"q_001"}},
		}
	case GoalCompare:
		plan.Steps = p.planCompare(intent)
	default:
		plan.Steps = []ReasoningStep{
			p.objectSearchStep("q_001", intent.TargetObjects[0], intent.Constraints),
			{StepID: "answer_001", Type: StepAnswerAssembly, DependsOn: []string{"q_001"}},
		}
	}
	for _, step := range plan.Steps {
		if err := step.Validate(); err != nil {
			return ReasoningPlan{}, err
		}
	}
	return plan, nil
}

func (p *Planner) planEligibility(intent ReasoningIntent) []ReasoningStep {
	vehicle := p.objectSearchStep("locate_vehicle", intent.TargetObjects[0], intent.Constraints)
	policyTarget := TargetObject{EntityType: "SubsidyPolicy", Constraints: map[string]any{"status": "effective"}}
	if region, ok := intent.Constraints["region"]; ok {
		policyTarget.Constraints["region"] = region
	}
	policy := p.objectSearchStep("find_policy", policyTarget, intent.Constraints)
	return []ReasoningStep{
		vehicle,
		policy,
		{StepID: "eligibility_rule", Type: StepRuleEval, DependsOn: []string{"locate_vehicle", "find_policy"}, RuleID: "auto_retail.subsidy_eligibility"},
		{StepID: "assemble_answer", Type: StepAnswerAssembly, DependsOn: []string{"eligibility_rule"}},
	}
}

func (p *Planner) planCompare(intent ReasoningIntent) []ReasoningStep {
	steps := make([]ReasoningStep, 0, len(intent.TargetObjects)+2)
	var deps []string
	for i, target := range intent.TargetObjects {
		id := fmt.Sprintf("q_%03d", i+1)
		steps = append(steps, p.objectSearchStep(id, target, intent.Constraints))
		deps = append(deps, id)
	}
	steps = append(steps, ReasoningStep{StepID: "compose_001", Type: StepCompose, DependsOn: deps})
	steps = append(steps, ReasoningStep{StepID: "answer_001", Type: StepAnswerAssembly, DependsOn: []string{"compose_001"}})
	return steps
}

func (p *Planner) objectSearchStep(id string, target TargetObject, constraints map[string]any) ReasoningStep {
	queryType := oag.QueryObjectSearch
	oagTarget := oag.Target{EntityTypes: []string{target.EntityType}}
	if target.ObjectID != "" {
		queryType = oag.QueryObjectLookup
		oagTarget = oag.Target{ObjectIDs: []string{target.ObjectID}}
	}
	filters := make(map[string]any)
	for k, v := range target.Constraints {
		filters[k] = v
	}
	return ReasoningStep{StepID: id, Type: StepOAGQuery, OAGQuery: oag.QueryRequest{QueryType: queryType, Target: oagTarget, Query: oag.Query{Filters: filters}, Constraints: defaultConstraints(constraints), Output: oag.Output{Evidence: "summary", IncludeSourceSummary: true}}}
}

func defaultConstraints(values map[string]any) oag.Constraints {
	constraints := oag.Constraints{PermissionScope: oag.ScopeAgentDefault, QualityStates: []registry.QualityState{registry.QualityVerified}, Limit: 20}
	if tenantID, ok := values["tenant_id"].(string); ok {
		constraints.TenantID = tenantID
	}
	return constraints
}

func nonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}
