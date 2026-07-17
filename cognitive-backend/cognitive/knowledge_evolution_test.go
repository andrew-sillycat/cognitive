package cognitive

import (
	"context"
	"testing"
)

func TestKnowledgeEvolutionSeedStats(t *testing.T) {
	svc := NewKnowledgeEvolutionService()
	st, err := svc.PendingStats(context.Background())
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	// 种子：e1(0.93,未裁)→auto, a1(0.91,未裁)→auto, r1(0.87,未裁)→pending, l1(rejected)→rejected
	if st.Total != 4 || st.AutoAccept != 2 || st.Pending != 1 || st.Confirmed != 0 || st.Rejected != 1 {
		t.Fatalf("stats mismatch: %+v", st)
	}
	// 四档互斥、和为 total
	if st.AutoAccept+st.Pending+st.Confirmed+st.Rejected != st.Total {
		t.Errorf("buckets should sum to total: %+v", st)
	}
}

func TestKnowledgeEvolutionListShapes(t *testing.T) {
	svc := NewKnowledgeEvolutionService()
	resp, _ := svc.ListCandidates(context.Background())
	if len(resp.Items) != 4 {
		t.Fatalf("want 4 seeded, got %d", len(resp.Items))
	}
	byID := map[string]*IntoGraphCandidate{}
	for _, c := range resp.Items {
		byID[c.ID] = c
	}
	if byID["e1"].ClaimType != "entity" || byID["e1"].Name == "" || byID["e1"].DetailURL == nil {
		t.Errorf("e1 entity shape: %+v", byID["e1"])
	}
	if byID["r1"].ClaimType != "relation" || byID["r1"].FromLabel == "" || byID["r1"].ToLabel == "" {
		t.Errorf("r1 relation shape: %+v", byID["r1"])
	}
	if byID["a1"].SubjectLabel == "" || byID["a1"].AttrName == "" || byID["a1"].AttrValue == "" {
		t.Errorf("a1 attribute shape: %+v", byID["a1"])
	}
	if byID["l1"].Verdict == nil || *byID["l1"].Verdict != "rejected" {
		t.Errorf("l1 should be pre-rejected: %+v", byID["l1"])
	}
	// 未裁的 verdict 必须是 nil（序列化成 null）
	if byID["e1"].Verdict != nil {
		t.Errorf("e1 verdict should be nil, got %v", *byID["e1"].Verdict)
	}
}

func TestKnowledgeEvolutionDecide(t *testing.T) {
	svc := NewKnowledgeEvolutionService()
	c, err := svc.Decide(context.Background(), "r1", IntoGraphDecideRequest{Verdict: "confirmed"})
	if err != nil {
		t.Fatalf("decide: %v", err)
	}
	if c.Verdict == nil || *c.Verdict != "confirmed" {
		t.Fatalf("r1 verdict not set: %+v", c)
	}
	// 裁决后统计变化：r1 从 pending → confirmed
	st, _ := svc.PendingStats(context.Background())
	if st.Confirmed != 1 || st.Pending != 0 {
		t.Errorf("after decide r1 confirmed: %+v", st)
	}

	if _, err := svc.Decide(context.Background(), "nope", IntoGraphDecideRequest{Verdict: "confirmed"}); err == nil {
		t.Error("decide unknown id should error (→404)")
	}
	if _, err := svc.Decide(context.Background(), "e1", IntoGraphDecideRequest{Verdict: "maybe"}); err == nil {
		t.Error("invalid verdict should error")
	}
}
