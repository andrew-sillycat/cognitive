package cognitive

import (
	"context"
	"strings"
	"testing"
)

// mockCardRouter 模拟语义匹配:按预设返回 CapabilityID。
type mockCardRouter struct {
	result CardRouteResult
}

func (m *mockCardRouter) Route(query string) CardRouteResult { return m.result }

func newGenerateService(router CardIntentRouter) *AIWorkbenchService {
	model := capDryRunModel() // 含 capability_oa_drafting + rule_set(复用 capability_dryrun_test)
	snap := &mockLogicSnapshot{model: model}
	dryRun := NewCapabilityDryRunService(snap, NewLogicDryRunService(snap, nil), nil)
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
	var dryRun *Card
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
