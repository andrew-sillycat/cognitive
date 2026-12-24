package businessmap

import (
	"context"
	"testing"

	"dintal.io/harvest/foundry/lineage"
	"dintal.io/harvest/foundry/snapshot"
	platformcard "dintal.io/harvest/platform/card"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// fakeReasoningTraceSource 空推理留痕源：实现 lineage.ReasoningTraceSource，
// 供产卡编排测试装配 LineageViewService。foundry 层测试不得 import aip/trace
// （layer 方向 foundry → aip 非法），故以空实现替代 MemReasoningTraceStore。
type fakeReasoningTraceSource struct{}

func (fakeReasoningTraceSource) ListTraces(ctx context.Context) (*lineage.ReasoningTraceList, error) {
	return &lineage.ReasoningTraceList{Traces: []lineage.ReasoningTraceSummary{}}, nil
}

func (fakeReasoningTraceSource) GetTrace(ctx context.Context, traceID string) (*lineage.ReasoningTraceDetail, error) {
	return nil, nil
}

func (fakeReasoningTraceSource) TracesReadingAsset(ctx context.Context, assetID string) []lineage.LinkedTraceRef {
	return []lineage.LinkedTraceRef{}
}

// lineageTestModel 与 cognitive/lineage_test.go 中的副本同源，改动需同步。
func lineageTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "0.2.0",
		Domain:  "government_oa_drafting",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Unit": {
				Alias:        "单位",
				NLDefinition: "公文拟办的组织主体。",
				BoundMappings: []schema.SourceMappingDef{
					{Key: "org_api", Descriptor: map[string]string{"source": "组织表 API"}, FieldMap: map[string]string{"org_name": "name"}},
				},
				Properties: map[string]schema.PropertyDef{
					"name": {Supply: schema.SupplyDef{Kind: schema.SupplySourced}},
				},
			},
		},
		Relations: []schema.RelationDef{
			{Type: "UNIT_HAS_DEPARTMENT", Alias: "单位包含部门", SourceEntity: "Unit", TargetEntity: "Department", Discovery: schema.RelationDiscovery{Mode: "explicit"}},
		},
		Logic: []schema.LogicDef{
			{ID: "rule_responsibility_match", Name: "职责匹配规则", Intent: "判断任务是否命中职责", LogicType: "inference", Resolution: schema.ResolutionDef{Kind: schema.ResolutionReasoning}, Supply: schema.SupplyDef{Kind: schema.SupplyExpert}},
		},
		Provenance: []schema.ProvenanceEntry{
			{Ref: "PROV-rule_responsibility_match", RuleID: "rule_responsibility_match", SourceFiles: []string{"职责清单.xlsx", "SOP.docx"}, Universality: "通用"},
		},
	}
}

func TestExploreCardsAssembles(t *testing.T) {
	snap := snapshot.Static{Model: lineageTestModel()}
	reasoning := fakeReasoningTraceSource{}
	knowledge := lineage.NewKnowledgeLineageService(snap, nil)
	knowledge.SetReasoningLookup(reasoning)
	lineageView := lineage.NewLineageViewService(knowledge, reasoning, snap)
	businessMap := NewBusinessMapService(snap, nil, nil)

	svc := NewCardService(businessMap, lineageView)
	resp, err := svc.ExploreCards(context.Background())
	if err != nil {
		t.Fatalf("explore cards: %v", err)
	}
	if len(resp.Cards) == 0 {
		t.Fatal("expected at least one card")
	}

	// 每张卡都满足通用规范：有 id/type、不可删。
	seenTypes := map[platformcard.CardType]bool{}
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
	if !seenTypes[platformcard.CardTypeDiagnosis] {
		t.Error("expected a diagnosis card")
	}
	if !seenTypes[platformcard.CardTypeStats] {
		t.Error("expected a stats card")
	}
}

func TestLineageAndTraceCardShape(t *testing.T) {
	// lineage 卡 payload 必须挂 asset；trace 卡必须挂 trace。
	lc := NewLineageCard(lineage.FactAsset{ID: "obj:X", Name: "X", Summary: "s"})
	if lc.Type != platformcard.CardTypeLineage || lc.Payload["asset"] == nil {
		t.Errorf("lineage card malformed: %+v", lc)
	}
	if lc.Meta.Deletable {
		t.Error("lineage card must not be deletable")
	}
	tc := NewTraceCard(lineage.ReasoningTraceView{ID: "t1", Name: "T"})
	if tc.Type != platformcard.CardTypeTrace || tc.Payload["trace"] == nil {
		t.Errorf("trace card malformed: %+v", tc)
	}
}

func TestPrimaryActionAtMostOne(t *testing.T) {
	// PRD §五：每卡至多一个 primary 操作。抽样校验产卡器。
	cards := []platformcard.Card{
		NewErrorCard("e", "boom", nil),
		NewEmptyCard("em", "nothing"),
		NewDiagnosisCard(&BusinessMapSummary{}),
		NewGapCard(&BusinessMapSummary{Attention: []BusinessMapAttention{{Label: "x"}}}),
	}
	for _, c := range cards {
		primaries := 0
		for _, a := range c.Actions {
			if a.Kind == platformcard.ActionPrimary {
				primaries++
			}
		}
		if primaries > 1 {
			t.Errorf("card %q has %d primary actions, want <=1", c.ID, primaries)
		}
	}
}
