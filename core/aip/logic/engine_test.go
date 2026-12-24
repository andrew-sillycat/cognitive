package logic

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// logicEngineModel 构造含 capability + rule_set 的最小模型：
// 两条确定性路由规则写同一目标 RoutingPlan.departments，priority 不同 → 触发冲突裁决。
// 各带 action_ref，便于验证命中动作收集。
func logicEngineModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task": {Alias: "任务"},
		},
		Logic: []schema.LogicDef{
			{
				ID:         "rule_keyword_route",
				Name:       "关键词路由规则",
				Intent:     "按业务关键词路由到承办科室",
				LogicType:  "inference",
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic},
				AppliesTo:  "Task",
				Reads:      []string{"Task.content"},
				Writes:     []string{"RoutingPlan.departments"},
				Priority:   80,
				Strength:   "firm",
				OnConflict: schema.ConflictHigherPriorityWins,
				ActionRef:  "action_match_responsibility",
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "Task.content", Operator: "contains_any", Value: []interface{}{"电子信息产业"}},
					},
				},
				Evidence: &schema.LogicEvidenceDef{Required: true, SourceSpanRequired: true},
			},
			{
				ID:         "rule_global_priority",
				Name:       "全局性工作优先规则",
				Intent:     "全局性工作优先于特定业务",
				LogicType:  "inference",
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic},
				AppliesTo:  "Task",
				Reads:      []string{"Task.content"},
				Writes:     []string{"RoutingPlan.departments"},
				Priority:   95,
				Strength:   "hard",
				OnConflict: schema.ConflictHigherPriorityWins,
				ActionRef:  "action_plan_route",
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "Task.content", Operator: "contains_any", Value: []interface{}{"全区"}},
					},
				},
			},
		},
		LegacyScenarioPolicies: []schema.LegacyScenarioPolicyDef{
			{
				ID:    "capability_oa_drafting",
				Name:  "拟办意见生成",
				Alias: "拟办",
				RuleSet: &schema.RuleSetDef{
					Version: "2026-06-18",
					Rules:   []string{"rule_keyword_route", "rule_global_priority"},
				},
			},
		},
	}
}

func newLogicEngine(model *schema.OntologyModel, store RuleTraceStore) *LogicEngine {
	snap := &mockLogicSnapshot{model: model}
	return NewLogicEngine(snap, NewLogicDryRunService(snap, nil), store)
}

func activeRun() *schema.CapabilityRun {
	return &schema.CapabilityRun{
		ID:           "cr_test_1",
		CapabilityID: "capability_oa_drafting",
		Status:       schema.CapRunActive,
	}
}

// TestExecuteHitsRuleSetAndPersists：两条规则都命中，trace 全部落库，可按 run 查回。
func TestExecuteHitsRuleSetAndPersists(t *testing.T) {
	store := NewMemRuleTraceStore()
	eng := newLogicEngine(logicEngineModel(), store)

	res, err := eng.Execute(context.Background(), activeRun(), LogicExecuteInput{
		Input: "大力发展电子信息产业，推动全区工业投资。",
		Facts: map[string]string{"Task.content": "大力发展电子信息产业，推动全区工业投资。"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !res.Matched {
		t.Fatal("expected matched=true")
	}
	if len(res.Traces) != 2 {
		t.Fatalf("want 2 traces, got %d", len(res.Traces))
	}
	// 两条都命中
	for _, tr := range res.Traces {
		if tr.Status != RuleTraceMatched {
			t.Errorf("rule %s status=%s, want matched", tr.RuleID, tr.Status)
		}
	}
	// 持久化：按 run 查回。
	persisted, err := store.ListByRun(context.Background(), "cr_test_1")
	if err != nil {
		t.Fatalf("list by run: %v", err)
	}
	if len(persisted) != 2 {
		t.Fatalf("want 2 persisted traces, got %d", len(persisted))
	}
}

// TestConflictResolutionMarksOverridden：高优先级规则覆盖低优先级（同写目标），
// 被覆盖者不贡献 action_ref，胜出者的 action_ref 被收集。
func TestConflictResolutionMarksOverridden(t *testing.T) {
	store := NewMemRuleTraceStore()
	eng := newLogicEngine(logicEngineModel(), store)

	res, err := eng.Execute(context.Background(), activeRun(), LogicExecuteInput{
		Input: "大力发展电子信息产业，推动全区工业投资。",
		Facts: map[string]string{"Task.content": "大力发展电子信息产业，推动全区工业投资。"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	var keyword, global *RuleTrace
	for i := range res.Traces {
		switch res.Traces[i].RuleID {
		case "rule_keyword_route":
			keyword = &res.Traces[i]
		case "rule_global_priority":
			global = &res.Traces[i]
		}
	}
	if keyword == nil || global == nil {
		t.Fatal("missing traces")
	}
	// global(P95) 覆盖 keyword(P80)，因为写同一目标。
	if keyword.OverriddenBy != "rule_global_priority" {
		t.Errorf("keyword.OverriddenBy=%q, want rule_global_priority", keyword.OverriddenBy)
	}
	if global.OverriddenBy != "" {
		t.Errorf("global should not be overridden, got %q", global.OverriddenBy)
	}
	// action_ref：只收集胜出者 action_plan_route，被覆盖的 action_match_responsibility 不收。
	if len(res.ActionRefs) != 1 || res.ActionRefs[0] != "action_plan_route" {
		t.Errorf("ActionRefs=%v, want [action_plan_route]", res.ActionRefs)
	}
}

// TestExecuteRecordsReadValues：trace 留痕实际读到的事实值。
func TestExecuteRecordsReadValues(t *testing.T) {
	store := NewMemRuleTraceStore()
	eng := newLogicEngine(logicEngineModel(), store)

	res, err := eng.Execute(context.Background(), activeRun(), LogicExecuteInput{
		Input: "推动全区工业投资。",
		Facts: map[string]string{"Task.content": "推动全区工业投资。"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	for _, tr := range res.Traces {
		if tr.RuleID == "rule_global_priority" {
			if tr.ReadValues["Task.content"] != "推动全区工业投资。" {
				t.Errorf("ReadValues[Task.content]=%q, want the fact", tr.ReadValues["Task.content"])
			}
		}
	}
}

// TestExecuteNoMatchFlags：无规则命中时 Matched=false 且打 no_rule_matched 标记。
func TestExecuteNoMatchFlags(t *testing.T) {
	store := NewMemRuleTraceStore()
	eng := newLogicEngine(logicEngineModel(), store)

	res, err := eng.Execute(context.Background(), activeRun(), LogicExecuteInput{
		Input: "与任何规则都不相关的内容。",
		Facts: map[string]string{"Task.content": "与任何规则都不相关的内容。"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if res.Matched {
		t.Error("expected matched=false")
	}
	if len(res.ActionRefs) != 0 {
		t.Errorf("ActionRefs=%v, want empty", res.ActionRefs)
	}
	found := false
	for _, f := range res.ReviewFlags {
		if f == "no_rule_matched" {
			found = true
		}
	}
	if !found {
		t.Errorf("ReviewFlags=%v, want no_rule_matched", res.ReviewFlags)
	}
}

// TestExecuteNilRunRejected：run 为 nil 报错，不 panic。
func TestExecuteNilRunRejected(t *testing.T) {
	eng := newLogicEngine(logicEngineModel(), NewMemRuleTraceStore())
	if _, err := eng.Execute(context.Background(), nil, LogicExecuteInput{}); err == nil {
		t.Fatal("expected error for nil run")
	}
}

// TestExecuteNoRuleSetRejected：能力无 rule_set 时报错。
func TestExecuteNoRuleSetRejected(t *testing.T) {
	model := logicEngineModel()
	model.LegacyScenarioPolicies[0].RuleSet = nil
	eng := newLogicEngine(model, NewMemRuleTraceStore())
	if _, err := eng.Execute(context.Background(), activeRun(), LogicExecuteInput{}); err == nil {
		t.Fatal("expected error for capability without rule_set")
	}
}
