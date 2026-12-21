package conflict_test

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/conflict"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

// 时间线故事：
// T1: 厂商官网 API 采集到比亚迪汉 guide_price = 25.98（official, confidence=0.95）
// T2: 汽车之家爬虫采集到 guide_price = 23.98（industry, confidence=0.80）
// T3: 懂车帝 UGC 帖子提到 guide_price = 22.00（ugc, confidence=0.50）
// 冲突！三个来源给出不同价格。

func TestConflictResolution_HighestTrust(t *testing.T) {
	resolver := conflict.NewResolver("highest_trust", nil)

	candidates := []conflict.Candidate{
		{Value: 25.98, SourceID: "src_official", TrustLevel: "official", Confidence: 0.95},
		{Value: 23.98, SourceID: "src_autohome", TrustLevel: "industry", Confidence: 0.80},
		{Value: 22.00, SourceID: "src_social", TrustLevel: "ugc", Confidence: 0.50},
	}

	winner, bs, conflicted := resolver.Resolve(context.Background(), "entity_123", "guide_price", candidates)

	if !conflicted {
		t.Fatal("expected conflict")
	}
	if winner != 25.98 {
		t.Fatalf("highest_trust should pick official source, got %v", winner)
	}
	if len(bs.Beliefs) != 3 {
		t.Fatalf("expected 3 beliefs, got %d", len(bs.Beliefs))
	}
	if bs.Entropy == 0 {
		t.Fatal("entropy should be > 0 for conflicting values")
	}
}

func TestConflictResolution_LatestWins(t *testing.T) {
	resolver := conflict.NewResolver("latest_wins", nil)

	candidates := []conflict.Candidate{
		{Value: 25.98, SourceID: "src_official", TrustLevel: "official", Confidence: 0.95},
		{Value: 23.98, SourceID: "src_autohome", TrustLevel: "industry", Confidence: 0.80},
	}

	winner, bs, conflicted := resolver.Resolve(context.Background(), "entity_123", "guide_price", candidates)

	if !conflicted {
		t.Fatal("expected conflict")
	}
	// latest_wins picks the last candidate
	if winner != 23.98 {
		t.Fatalf("latest_wins should pick last value, got %v", winner)
	}
	if bs.Entropy == 0 {
		t.Fatal("entropy should be > 0")
	}
}

func TestConflictResolution_NoConflict(t *testing.T) {
	resolver := conflict.NewResolver("latest_wins", nil)

	candidates := []conflict.Candidate{
		{Value: 25.98, SourceID: "src_official", TrustLevel: "official", Confidence: 0.95},
		{Value: 25.98, SourceID: "src_autohome", TrustLevel: "industry", Confidence: 0.80},
	}

	winner, bs, conflicted := resolver.Resolve(context.Background(), "entity_123", "guide_price", candidates)

	if conflicted {
		t.Fatal("same values should not conflict")
	}
	if winner != 25.98 {
		t.Fatalf("expected 25.98, got %v", winner)
	}
	if bs.Entropy != 0 {
		t.Fatalf("entropy should be 0 for identical values, got %f", bs.Entropy)
	}
}

func TestConflictResolution_TrustTiebreaker(t *testing.T) {
	// 同 trust level 时按 confidence 决胜
	resolver := conflict.NewResolver("highest_trust", nil)

	candidates := []conflict.Candidate{
		{Value: 25.98, SourceID: "src_a", TrustLevel: "industry", Confidence: 0.70},
		{Value: 23.98, SourceID: "src_b", TrustLevel: "industry", Confidence: 0.90},
	}

	winner, _, _ := resolver.Resolve(context.Background(), "entity_123", "guide_price", candidates)

	if winner != 23.98 {
		t.Fatalf("same trust should pick higher confidence, got %v", winner)
	}
}

func TestBeliefSet_Entropy(t *testing.T) {
	// 完全一致 → entropy=0
	bs := registry.NewBeliefSet(25.98, "src_a", 0.9)
	bs.AddBelief(registry.Belief{Value: 25.98, SourceID: "src_b", Confidence: 0.8})
	if bs.Entropy != 0 {
		t.Fatalf("identical values should have entropy=0, got %f", bs.Entropy)
	}

	// 加入不同值 → entropy>0
	bs.AddBelief(registry.Belief{Value: 23.98, SourceID: "src_c", Confidence: 0.5})
	if bs.Entropy == 0 {
		t.Fatal("different values should have entropy > 0")
	}

	// Collapsed 应该是最高 confidence 的值
	if bs.Collapsed != 25.98 {
		t.Fatalf("collapsed should be highest confidence value, got %v", bs.Collapsed)
	}
}

func TestConflictResolution_FailClosedOnHumanReviewAndUnknownStrategies(t *testing.T) {
	for _, strat := range []string{"", "human_review", "conflict_gap", "no_override", "truth_policy", "unknown_custom"} {
		s := conflict.Get(strat)
		if _, isLatest := s.(*conflict.LatestWins); isLatest {
			t.Fatalf("strategy %q must NOT fall back to LatestWins", strat)
		}
		existing := &registry.Entity{
			ID:    "org_1",
			Props: map[string]any{"legal_name": "甲制造有限公司"},
		}
		merged := s.Resolve(existing, map[string]any{
			"legal_name": "甲制造集团股份有限公司", // conflicts with existing verified value
			"reg_city":   "南京市",         // new non-conflicting field
		})
		if merged["legal_name"] != "甲制造有限公司" {
			t.Fatalf("strategy %q silently overwrote conflicting property: %v", strat, merged["legal_name"])
		}
		if merged["reg_city"] != "南京市" {
			t.Fatalf("strategy %q failed to fill non-conflicting missing property: %v", strat, merged["reg_city"])
		}

		resolver := conflict.NewResolver(strat, nil)
		winner, bs, conflicted := resolver.Resolve(context.Background(), "org_1", "legal_name", []conflict.Candidate{
			{Value: "甲制造有限公司", SourceID: "M01", TrustLevel: "official", Confidence: 0.99},
			{Value: "甲制造集团", SourceID: "M11", TrustLevel: "ugc", Confidence: 0.80},
		})
		if !conflicted || bs == nil {
			t.Fatalf("strategy %q should detect conflict", strat)
		}
		if winner != nil {
			t.Fatalf("strategy %q must not auto-pick a silent winner on conflict, got %v", strat, winner)
		}
	}
}
