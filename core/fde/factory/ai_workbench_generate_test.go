package factory

import (
	"context"
	"strings"
	"testing"

	capabilityruntime "dintal.io/harvest/aip/capability"
	aiplogic "dintal.io/harvest/aip/logic"
	platformcard "dintal.io/harvest/platform/card"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// capDryRunModel 构造一个含 capability + rule_set + 路由规则的最小模型。
// 是 cognitive/capability_dryrun_test.go 中同款模型的语义等价副本，改动需同步。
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

// mockCardRouter 模拟语义匹配:按预设返回 CapabilityID。
type mockCardRouter struct {
	result CardRouteResult
}

func (m *mockCardRouter) Route(query string) CardRouteResult { return m.result }

func newGenerateService(router CardIntentRouter) *AIWorkbenchService {
	model := capDryRunModel() // 含 capability_oa_drafting + rule_set(复用 capability_dryrun_test)
	snap := &mockLogicSnapshot{model: model}
	dryRun := capabilityruntime.NewCapabilityDryRunService(snap, aiplogic.NewLogicDryRunService(snap, nil), nil)
	return NewAIWorkbenchService(snap, NewMemAIWorkbenchStore(), router, dryRun)
}

func TestGenerateCardsMatchesCapability(t *testing.T) {
	router := &mockCardRouter{result: CardRouteResult{
		CapabilityID: "capability_oa_drafting", Confidence: 0.9, ResolvedBy: "rule",
	}}
	svc := newGenerateService(router)

	resp, err := svc.GenerateCards(context.Background(), "default", GenerateCardsRequest{
		Description: "帮我做拟办意见生成",
		Context:     map[string]string{"responsible_unit": "区科技和工业信息化局", "leader": "余枫"},
	})
	if err != nil {
		t.Fatalf("GenerateCards: %v", err)
	}

	if resp.MatchedCapability != "capability_oa_drafting" {
		t.Errorf("matched_capability = %q", resp.MatchedCapability)
	}
	if len(resp.Cards) == 0 {
		t.Fatal("expected generated cards, got none")
	}
	// 应生成 dry_run 卡
	var dryRun *platformcard.Card
	for i := range resp.Cards {
		if resp.Cards[i].Type == "dry_run" {
			dryRun = &resp.Cards[i]
		}
	}
	if dryRun == nil {
		t.Fatal("expected a dry_run card")
	}
	// payload 应含真实投影的 trace(不是写死占位)
	if dryRun.Payload["trace"] == nil {
		t.Error("dry_run card payload should carry real CapabilityTrace under 'trace'")
	}
	// phase 仍为 2（红线 A7）
	if dryRun.Meta.Phase != 2 {
		t.Errorf("dry_run phase = %d, want 2", dryRun.Meta.Phase)
	}
}

func TestGenerateCardsNoMatchReturnsEmpty(t *testing.T) {
	router := &mockCardRouter{result: CardRouteResult{CapabilityID: "", Confidence: 0.1}}
	svc := newGenerateService(router)

	resp, err := svc.GenerateCards(context.Background(), "default", GenerateCardsRequest{
		Description: "今天天气怎么样",
	})
	if err != nil {
		t.Fatalf("GenerateCards: %v", err)
	}
	// 红线:匹配不到能力不凭空造卡
	if len(resp.Cards) != 0 {
		t.Errorf("expected no cards when no capability matched, got %d", len(resp.Cards))
	}
	if resp.MatchReason == "" {
		t.Error("expected a match_reason explaining why no cards generated")
	}
}

func TestGenerateCardsCarriesTraceability(t *testing.T) {
	router := &mockCardRouter{result: CardRouteResult{
		CapabilityID: "capability_oa_drafting", Confidence: 0.85, ResolvedBy: "embedding",
	}}
	svc := newGenerateService(router)

	resp, err := svc.GenerateCards(context.Background(), "default", GenerateCardsRequest{
		Description: "拟办路由",
	})
	if err != nil {
		t.Fatalf("GenerateCards: %v", err)
	}
	if resp.ResolvedBy != "embedding" {
		t.Errorf("resolved_by = %q, want embedding (可追溯)", resp.ResolvedBy)
	}
	if resp.Confidence != 0.85 {
		t.Errorf("confidence = %v, want 0.85", resp.Confidence)
	}
	if !strings.Contains(resp.MatchReason, "capability_oa_drafting") {
		t.Errorf("match_reason should cite matched capability: %q", resp.MatchReason)
	}
}
