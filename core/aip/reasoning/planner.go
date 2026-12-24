package reasoning

import (
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Planner struct {
	schema *schema.OntologyModel // 可选；用于推导多跳关系类型
}

func NewPlanner() *Planner { return &Planner{} }

func NewPlannerWithSchema(model *schema.OntologyModel) *Planner {
	return &Planner{schema: model}
}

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
		plan.Steps = p.planTraversal(intent)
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

// planTraversal 规划关系遍历（1 跳及多跳）。
// 1 跳：locate_source → neighborhood（过滤目标类型）
// 多跳（≥3 targets 暗示链式关系）：graph_traverse 声明式遍历
func (p *Planner) planTraversal(intent ReasoningIntent) []ReasoningStep {
	source := intent.TargetObjects[0]

	// 多跳：3+ targets 代表链式路径 A → B → C
	if len(intent.TargetObjects) >= 3 {
		return p.planMultiHopTraverse(intent)
	}

	// 1 跳：定位 + neighborhood
	locateStep := p.objectSearchStep("locate_source", source, intent.Constraints)

	neighborTarget := oag.Target{EntityTypes: []string{source.EntityType}}
	if source.ObjectID != "" {
		neighborTarget = oag.Target{ObjectIDs: []string{source.ObjectID}}
	}
	neighborConstraints := defaultConstraints(intent.Constraints)
	if len(intent.TargetObjects) > 1 {
		neighborConstraints.RelationFilter = intent.TargetObjects[1].EntityType
	}
	neighborStep := ReasoningStep{
		StepID:    "q_traverse",
		Type:      StepOAGQuery,
		DependsOn: []string{"locate_source"},
		OAGQuery:  oag.QueryRequest{QueryType: oag.QueryNeighborhood, Target: neighborTarget, Constraints: neighborConstraints},
	}

	return []ReasoningStep{
		locateStep,
		neighborStep,
		{StepID: "answer_001", Type: StepAnswerAssembly, DependsOn: []string{"q_traverse"}},
	}
}

// planMultiHopTraverse 构建声明式多跳遍历计划。
// intent.TargetObjects 描述链路：[0]=起点类型, [1..n-1]=中间跳, [n]=终点类型
// 从 schema.Relations 中推导每跳的 relation_type。
func (p *Planner) planMultiHopTraverse(intent ReasoningIntent) []ReasoningStep {
	source := intent.TargetObjects[0]

	seeds := []oag.TraversalSeed{{
		EntityType: source.EntityType,
	}}
	if source.ObjectID != "" {
		seeds[0].ObjectIDs = []string{source.ObjectID}
	}

	// 构建遍历步骤: targets[0]→targets[1]→targets[2]... 从 schema 推导 relation_type
	var steps []oag.TraversalStep
	for i := 1; i < len(intent.TargetObjects); i++ {
		prevType := intent.TargetObjects[i-1].EntityType
		target := intent.TargetObjects[i]
		relType := p.findRelationType(prevType, target.EntityType)
		direction := "out"
		if relType == "" {
			// 尝试反向
			relType = p.findRelationType(target.EntityType, prevType)
			if relType != "" {
				direction = "in"
			}
		}
		steps = append(steps, oag.TraversalStep{
			StepID:       fmt.Sprintf("hop_%d", i),
			Direction:    direction,
			RelationType: relType,
			TargetType:   target.EntityType,
		})
	}

	traversePlan := &oag.TraversalPlan{
		Seeds: seeds,
		Steps: steps,
	}

	traverseStep := ReasoningStep{
		StepID: "q_graph_traverse",
		Type:   StepOAGQuery,
		OAGQuery: oag.QueryRequest{
			QueryType:   oag.QueryGraphTraverse,
			Traversal:   traversePlan,
			Constraints: defaultConstraints(intent.Constraints),
		},
	}

	return []ReasoningStep{
		traverseStep,
		{StepID: "answer_001", Type: StepAnswerAssembly, DependsOn: []string{"q_graph_traverse"}},
	}
}

// findRelationType 从 schema 中查找 source→target 的关系类型。
func (p *Planner) findRelationType(sourceType, targetType string) string {
	if p.schema == nil {
		return ""
	}
	for _, rel := range p.schema.Relations {
		if rel.SourceEntity == sourceType && rel.TargetEntity == targetType {
			return rel.Type
		}
	}
	return ""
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
	constraints := oag.Constraints{PermissionScope: oag.ScopeAgentDefault, LifecycleStates: []registry.LifecycleState{registry.LifecycleActive}, Limit: 20}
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
