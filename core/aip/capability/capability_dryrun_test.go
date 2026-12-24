package capability

import (
	"context"
	"strings"
	"testing"

	"dintal.io/harvest/aip/logic"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// capDryRunModel 构造一个含 capability + rule_set + 路由规则的最小模型。
func capDryRunModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task":       {Alias: "任务"},
			"Department": {Alias: "科室"},
		},
		Logic: []schema.LogicDef{
			{
				ID:         "rule_keyword_to_department",
				Name:       "业务关键词匹配科室规则",
				Intent:     "通过关键词将来文任务路由到具体承办科室",
				LogicType:  "inference",
				Resolution: schema.ResolutionDef{Kind: "deterministic"},
				AppliesTo:  "Task",
				Reads:      []string{"Task.content"},
				Writes:     []string{"RoutingPlan.departments"},
				Priority:   80,
				Strength:   "firm",
				OnConflict: "merge_outputs",
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "Task.content", Operator: "contains_any", Value: []interface{}{"电子信息产业", "工业投资"}},
					},
				},
				Evidence: &schema.LogicEvidenceDef{Required: true, SourceSpanRequired: true, Fields: []string{"Task.content"}},
			},
			{
				ID:         "rule_global_priority_over_specific",
				Name:       "全局性工作优先判定规则",
				Intent:     "全局性工作优先于特定业务",
				LogicType:  "inference",
				Resolution: schema.ResolutionDef{Kind: "deterministic"},
				AppliesTo:  "Task",
				Reads:      []string{"Task.content"},
				Writes:     []string{"RoutingPlan.departments"},
				Priority:   92,
				Strength:   "firm",
				OnConflict: "higher_priority_wins",
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "Task.content", Operator: "contains_any", Value: []interface{}{"各单位", "全区"}},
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
					Version: "2026-06-16",
					Rules:   []string{"rule_keyword_to_department", "rule_global_priority_over_specific"},
				},
			},
		},
	}
}

func TestDryRunCapabilityHitsRuleSet(t *testing.T) {
	svc := NewCapabilityDryRunService(
		&mockLogicSnapshot{model: capDryRunModel()},
		logic.NewLogicDryRunService(&mockLogicSnapshot{model: capDryRunModel()}, nil),
		nil,
	)

	trace, err := svc.DryRunCapability(context.Background(), CapabilityDryRunRequest{
		CapabilityID: "capability_oa_drafting",
		Input:        "大力发展电子信息产业，加大政策支持和资源投入力度，推动形成更多工业投资新增量。",
		Context:      map[string]string{"responsible_unit": "区科技和工业信息化局", "leader": "余枫"},
	})
	if err != nil {
		t.Fatalf("DryRunCapability: %v", err)
	}

	if !trace.Matched {
		t.Errorf("expected matched, got false")
	}
	// rule_set 两条都被评估
	if len(trace.RuleEvaluations) != 2 {
		t.Errorf("rule_evaluations len = %d, want 2", len(trace.RuleEvaluations))
	}
	// rule_keyword_to_department 命中
	var kw *RuleEvalEntry
	for i := range trace.RuleEvaluations {
		if trace.RuleEvaluations[i].RuleID == "rule_keyword_to_department" {
			kw = &trace.RuleEvaluations[i]
		}
	}
	if kw == nil || !kw.Matched {
		t.Errorf("rule_keyword_to_department should be matched: %+v", kw)
	}
	// kw 是路由类规则,reads 应非空(填实)
	if len(kw.Reads) == 0 {
		t.Error("routing rule should carry reads (填实)")
	}
	if !kw.IsRouting {
		t.Error("rule_keyword_to_department should be marked is_routing")
	}
	// 投递结果含责任单位
	if trace.Routing == nil || len(trace.Routing.Departments) == 0 {
		t.Errorf("expected routing departments, got %+v", trace.Routing)
	}
	// 拟办意见文本非空,且依据应是路由类规则(不是校验/全局规则)
	if trace.Opinion == "" {
		t.Error("expected opinion text")
	}
	if !strings.Contains(trace.Opinion, "投递依据") {
		t.Errorf("opinion should cite 投递依据: %q", trace.Opinion)
	}
	// 标准字段:trace_id / occurred_at
	if trace.TraceID == "" {
		t.Error("expected trace_id")
	}
	if trace.OccurredAt == "" {
		t.Error("expected occurred_at")
	}
	// projected_facts 是带锚点的结构,responsible_unit 应映射到 Unit.name
	if len(trace.ProjectedFacts) == 0 {
		t.Fatal("expected projected_facts")
	}
	var unitFact *ProjectedFact
	for i := range trace.ProjectedFacts {
		if trace.ProjectedFacts[i].FactKey == "responsible_unit" {
			unitFact = &trace.ProjectedFacts[i]
		}
	}
	if unitFact == nil {
		t.Fatal("responsible_unit fact missing")
	}
	if unitFact.Property != "Unit.name" {
		t.Errorf("responsible_unit fact property = %q, want Unit.name (交汇锚点)", unitFact.Property)
	}
	if unitFact.Source != "context" {
		t.Errorf("responsible_unit fact source = %q, want context", unitFact.Source)
	}
}

func TestDryRunCapabilityRecordsUnmatched(t *testing.T) {
	svc := NewCapabilityDryRunService(
		&mockLogicSnapshot{model: capDryRunModel()},
		logic.NewLogicDryRunService(&mockLogicSnapshot{model: capDryRunModel()}, nil),
		nil,
	)

	trace, err := svc.DryRunCapability(context.Background(), CapabilityDryRunRequest{
		CapabilityID: "capability_oa_drafting",
		Input:        "大力发展电子信息产业。", // 命中 keyword,不含"各单位"→global 不命中
		Context:      map[string]string{"responsible_unit": "区科技和工业信息化局"},
	})
	if err != nil {
		t.Fatalf("DryRunCapability: %v", err)
	}

	// global 规则应记录为未命中(带原因),不是被忽略
	var global *RuleEvalEntry
	for i := range trace.RuleEvaluations {
		if trace.RuleEvaluations[i].RuleID == "rule_global_priority_over_specific" {
			global = &trace.RuleEvaluations[i]
		}
	}
	if global == nil {
		t.Fatal("global rule not in evaluations")
	}
	if global.Matched {
		t.Error("global rule should be unmatched")
	}
	if global.Reason == "" {
		t.Error("unmatched rule should carry a reason (为什么没命中)")
	}
}

func TestDryRunCapabilityNotFound(t *testing.T) {
	svc := NewCapabilityDryRunService(
		&mockLogicSnapshot{model: capDryRunModel()},
		logic.NewLogicDryRunService(&mockLogicSnapshot{model: capDryRunModel()}, nil),
		nil,
	)

	_, err := svc.DryRunCapability(context.Background(), CapabilityDryRunRequest{
		CapabilityID: "nonexistent",
		Input:        "x",
	})
	if err == nil {
		t.Fatal("expected error for unknown capability")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %q, want contains 'not found'", err.Error())
	}
}
