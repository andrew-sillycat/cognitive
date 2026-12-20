package recall

import (
	"context"
	"testing"

	"dintal.io/harvest/aip/kmclient/kmtest"
)

// stubArbiter L3 仲裁桩：保留第一个候选并标 llm（模拟"在候选中挑一个"）。
type stubArbiter struct{ called bool }

func (a *stubArbiter) Arbitrate(_ context.Context, _ string, cands []RecallCandidate) ([]RecallCandidate, error) {
	a.called = true
	if len(cands) == 0 {
		return cands, nil
	}
	top := cands[0]
	top.ResolvedBy = RecallResolvedLLM
	return []RecallCandidate{top}, nil
}

func TestRecallLexicalSingleHitWins(t *testing.T) {
	svc := NewHybridRecallService(kmtest.NewMockClient(), nil)
	req := RecallRequest{
		Query:      "请处理一网通办平台的审批优化",
		EntityType: "ResponsibilityItem",
		Lexical: []LexicalCandidate{
			{EntityID: "dept-gov", Keywords: []string{"一网通办", "政务大厅"}},
			{EntityID: "dept-other", Keywords: []string{"消防", "安全生产"}},
		},
	}
	out, err := svc.Recall(context.Background(), req)
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(out) != 1 || out[0].EntityID != "dept-gov" {
		t.Fatalf("want single lexical hit dept-gov, got %+v", out)
	}
	if out[0].ResolvedBy != RecallResolvedLexical {
		t.Errorf("ResolvedBy = %q, want lexical", out[0].ResolvedBy)
	}
	if out[0].EvidenceSpan != "一网通办" {
		t.Errorf("EvidenceSpan = %q, want 一网通办", out[0].EvidenceSpan)
	}
}

func TestRecallMultiLexicalGoesToArbiter(t *testing.T) {
	arb := &stubArbiter{}
	svc := NewHybridRecallService(kmtest.NewMockClient(), arb)
	req := RecallRequest{
		Query:      "一网通办 和 政务公开 都要处理",
		EntityType: "ResponsibilityItem",
		Lexical: []LexicalCandidate{
			{EntityID: "dept-a", Keywords: []string{"一网通办"}},
			{EntityID: "dept-b", Keywords: []string{"政务公开"}},
		},
	}
	out, err := svc.Recall(context.Background(), req)
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if !arb.called {
		t.Error("multi lexical candidates should trigger L3 arbiter")
	}
	if len(out) != 1 || out[0].ResolvedBy != RecallResolvedLLM {
		t.Errorf("want single llm-arbitrated candidate, got %+v", out)
	}
}

func TestRecallFallsBackToSemantic(t *testing.T) {
	mock := kmtest.NewMockClient()
	// 预置一篇文档供 Retrieval 命中
	mock.UploadDocument("ResponsibilityItem", "dept-gov.business_content", []byte("数据要素流通与公共数据运营"), "f.txt")
	svc := NewHybridRecallService(mock, nil)

	req := RecallRequest{
		Query:      "数据要素流通", // 无词法候选命中 → 走 L2
		EntityType: "ResponsibilityItem",
		Lexical: []LexicalCandidate{
			{EntityID: "dept-other", Keywords: []string{"消防"}},
		},
	}
	out, err := svc.Recall(context.Background(), req)
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("expected semantic fallback hit")
	}
	if out[0].ResolvedBy != RecallResolvedSemantic {
		t.Errorf("ResolvedBy = %q, want semantic", out[0].ResolvedBy)
	}
}

func TestRecallEmptyWhenNoHits(t *testing.T) {
	svc := NewHybridRecallService(kmtest.NewMockClient(), nil)
	req := RecallRequest{
		Query:      "完全无关的查询内容xyz",
		EntityType: "ResponsibilityItem",
		Lexical:    []LexicalCandidate{{EntityID: "d", Keywords: []string{"消防"}}},
	}
	out, err := svc.Recall(context.Background(), req)
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("want empty recall (L0 miss + L2 miss), got %+v", out)
	}
}

func TestRecallNilKMNoSemantic(t *testing.T) {
	// km 为 nil 时 L2 跳过；L0 无命中 → 空
	svc := NewHybridRecallService(nil, nil)
	req := RecallRequest{
		Query:      "数据要素",
		EntityType: "ResponsibilityItem",
		Lexical:    []LexicalCandidate{{EntityID: "d", Keywords: []string{"消防"}}},
	}
	out, err := svc.Recall(context.Background(), req)
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("nil km + L0 miss should give empty, got %+v", out)
	}
}
