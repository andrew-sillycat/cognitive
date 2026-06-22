package cognitive

import (
	"context"
	"testing"
)

func TestExploreCardsAssembles(t *testing.T) {
	snap := staticSnapshot{model: lineageTestModel()}
	reasoning := NewReasoningLineageService(NewMemReasoningTraceStore())
	knowledge := NewKnowledgeLineageService(snap, nil)
	knowledge.SetReasoningLookup(reasoning)
	lineage := NewLineageViewService(knowledge, reasoning, snap)
	businessMap := NewBusinessMapService(snap, nil, nil)

	svc := NewCardService(businessMap, lineage)
	resp, err := svc.ExploreCards(context.Background())
	if err != nil {
		t.Fatalf("explore cards: %v", err)
	}
	if len(resp.Cards) == 0 {
		t.Fatal("expected at least one card")
	}

	// 每张卡都满足通用规范：有 id/type、不可删。
	seenTypes := map[CardType]bool{}
	for _, c := range resp.Cards {
		if c.ID == "" || c.Type == "" {
			t.Errorf("card missing id/type: %+v", c)
		}
		if c.Meta.Deletable {
			t.Errorf("card %q deletable=true, must be false (红线 4)", c.ID)
		}
		seenTypes[c.Type] = true
	}
	// 探索流应含诊断卡 + 统计卡（业务版图 summary 派生）。
	if !seenTypes[CardTypeDiagnosis] {
		t.Error("expected a diagnosis card")
	}
	if !seenTypes[CardTypeStats] {
		t.Error("expected a stats card")
	}
}

func TestLineageAndTraceCardShape(t *testing.T) {
	// lineage 卡 payload 必须挂 asset；trace 卡必须挂 trace。
	lc := NewLineageCard(FactAsset{ID: "obj:X", Name: "X", Summary: "s"})
	if lc.Type != CardTypeLineage || lc.Payload["asset"] == nil {
		t.Errorf("lineage card malformed: %+v", lc)
	}
	if lc.Meta.Deletable {
		t.Error("lineage card must not be deletable")
	}
	tc := NewTraceCard(ReasoningTraceView{ID: "t1", Name: "T"})
	if tc.Type != CardTypeTrace || tc.Payload["trace"] == nil {
		t.Errorf("trace card malformed: %+v", tc)
	}
}

func TestPrimaryActionAtMostOne(t *testing.T) {
	// PRD §五：每卡至多一个 primary 操作。抽样校验产卡器。
	cards := []Card{
		NewErrorCard("e", "boom", nil),
		NewEmptyCard("em", "nothing"),
		NewDiagnosisCard(&BusinessMapSummary{}),
		NewGapCard(&BusinessMapSummary{Attention: []BusinessMapAttention{{Label: "x"}}}),
	}
	for _, c := range cards {
		primaries := 0
		for _, a := range c.Actions {
			if a.Kind == ActionPrimary {
				primaries++
			}
		}
		if primaries > 1 {
			t.Errorf("card %q has %d primary actions, want <=1", c.ID, primaries)
		}
	}
}
