package capability

import "github.com/andrew-sillycat/cognitive/core/ontology/schema"

// These minimal fixtures were migrated from cognitive/logic_test_compat_test.go
// for the capability tests. The original helper file was removed after its
// remaining cognitive consumers migrated; no production API is added.
type mockLogicSnapshot struct {
	model *schema.OntologyModel
}

func (m *mockLogicSnapshot) CurrentModel() *schema.OntologyModel { return m.model }

func logicEngineModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{"Task": {Alias: "任务"}},
		Logic: []schema.LogicDef{
			{
				ID: "rule_keyword_route", Name: "关键词路由规则", Intent: "按业务关键词路由到承办科室",
				LogicType: "inference", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, AppliesTo: "Task",
				Reads: []string{"Task.content"}, Writes: []string{"RoutingPlan.departments"}, Priority: 80, Strength: "firm",
				OnConflict: schema.ConflictHigherPriorityWins, ActionRef: "action_match_responsibility",
				Condition: &schema.LogicConditionDef{All: []schema.LogicPredicateDef{{Fact: "Task.content", Operator: "contains_any", Value: []interface{}{"电子信息产业"}}}},
				Evidence:  &schema.LogicEvidenceDef{Required: true, SourceSpanRequired: true},
			},
			{
				ID: "rule_global_priority", Name: "全局性工作优先规则", Intent: "全局性工作优先于特定业务",
				LogicType: "inference", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, AppliesTo: "Task",
				Reads: []string{"Task.content"}, Writes: []string{"RoutingPlan.departments"}, Priority: 95, Strength: "hard",
				OnConflict: schema.ConflictHigherPriorityWins, ActionRef: "action_plan_route",
				Condition: &schema.LogicConditionDef{All: []schema.LogicPredicateDef{{Fact: "Task.content", Operator: "contains_any", Value: []interface{}{"全区"}}}},
			},
		},
		LegacyScenarioPolicies: []schema.LegacyScenarioPolicyDef{{
			ID: "capability_oa_drafting", Name: "拟办意见生成", Alias: "拟办",
			RuleSet: &schema.RuleSetDef{Version: "2026-06-18", Rules: []string{"rule_keyword_route", "rule_global_priority"}},
		}},
	}
}

func activeRun() *schema.CapabilityRun {
	return &schema.CapabilityRun{ID: "cr_test_1", CapabilityID: "capability_oa_drafting", Status: schema.CapRunActive}
}
