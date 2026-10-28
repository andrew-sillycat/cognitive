package integration

import (
	"context"
	"strings"
	"testing"

	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/foundry/lineage"
)

func newLineageView() *lineage.LineageViewService {
	reasoning := trace.NewReasoningLineageService(trace.NewMemReasoningTraceStore())
	knowledge := lineage.NewKnowledgeLineageService(staticSnapshot{model: lineageTestModel()}, nil)
	knowledge.SetReasoningLookup(reasoning)
	return lineage.NewLineageViewService(knowledge, reasoning, staticSnapshot{model: lineageTestModel()})
}

func TestFactAssetsFlattened(t *testing.T) {
	view := newLineageView()
	assets, err := view.FactAssets(context.Background(), lineage.ListKnowledgeAssetsParams{})
	if err != nil {
		t.Fatalf("fact assets: %v", err)
	}
	if len(assets) < 3 {
		t.Fatalf("want >=3 fact assets (object/relation/logic), got %d", len(assets))
	}
	prefixes := []string{knowledgeObjectPrefix, knowledgeRelationPrefix, knowledgeLogicPrefix}
	for _, a := range assets {
		ok := false
		for _, p := range prefixes {
			if strings.HasPrefix(a.ID, p) {
				ok = true
			}
		}
		if !ok {
			t.Errorf("fact asset id %q missing obj:/rel:/logic: prefix", a.ID)
		}
		if a.Type == "logic" {
			if a.Origin == "" {
				t.Errorf("logic fact asset %q origin empty, want multi-source join", a.ID)
			}
			if len(a.Fields) == 0 {
				t.Errorf("logic fact asset %q fields empty", a.ID)
			}
		}
	}
}

// TestDesignAssetsRealFieldsOnly 红线核心：不存在的字段必须为空，不伪造。
func TestDesignAssetsRealFieldsOnly(t *testing.T) {
	view := newLineageView()
	assets, err := view.DesignAssets(context.Background(), "", "", "")
	if err != nil {
		t.Fatalf("design assets: %v", err)
	}
	if len(assets) == 0 {
		t.Fatal("expected at least the logic design asset from test model")
	}
	var sawLogic bool
	for _, a := range assets {
		if a.Origin != "" || a.Contexts != "" || a.Proposal != "" || a.Confirm != "" {
			t.Errorf("asset %q has fabricated field: origin=%q contexts=%q proposal=%q confirm=%q",
				a.ID, a.Origin, a.Contexts, a.Proposal, a.Confirm)
		}
		for _, m := range a.Materials {
			if m.Content != "" {
				t.Errorf("asset %q material %q content must be empty (no source), got %q", a.ID, m.Name, m.Content)
			}
		}
		if a.Type == "logic" {
			sawLogic = true
			if a.UsedBy == "" && len(a.Materials) == 0 {
				t.Errorf("logic design asset %q has neither usedBy nor materials (expected real derived data)", a.ID)
			}
		}
	}
	if !sawLogic {
		t.Error("expected a logic-type design asset")
	}
}

func TestReasoningTracesReshape(t *testing.T) {
	view := newLineageView()
	traces, err := view.ReasoningTraces(context.Background())
	if err != nil {
		t.Fatalf("reasoning traces: %v", err)
	}
	var industry *lineage.ReasoningTraceView
	for i := range traces {
		if traces[i].ID == "trace_industry_route" {
			industry = &traces[i]
		}
	}
	if industry == nil {
		t.Fatal("trace_industry_route not found")
	}
	if len(industry.Facts) == 0 {
		t.Fatal("facts empty")
	}
	for _, f := range industry.Facts {
		if f.Source == "" {
			t.Errorf("fact %q source empty (must carry field_path[+provenance_ref])", f.Name)
		}
	}
	if len(industry.Rules) == 0 {
		t.Fatal("rules empty")
	}
	if industry.Conflict == "" || industry.Routing == "" || industry.Opinion == "" {
		t.Errorf("conflict/routing/opinion must be populated, got conflict=%q routing=%q opinion=%q",
			industry.Conflict, industry.Routing, industry.Opinion)
	}
}

// TestReasoningFactCrossRefToFactAsset 前端约束 #1：facts[].assetId 必须对得上 fact-asset id。
func TestReasoningFactCrossRefToFactAsset(t *testing.T) {
	view := newLineageView()
	facts, err := view.FactAssets(context.Background(), lineage.ListKnowledgeAssetsParams{})
	if err != nil {
		t.Fatalf("fact assets: %v", err)
	}
	factIDs := map[string]bool{}
	for _, a := range facts {
		factIDs[a.ID] = true
	}
	traces, err := view.ReasoningTraces(context.Background())
	if err != nil {
		t.Fatalf("reasoning traces: %v", err)
	}
	// 至少有一条 logic asset 引用能闭环（test model 的 rule_responsibility_match）。
	wantLogicAsset := knowledgeLogicPrefix + "rule_responsibility_match"
	var crossed bool
	for _, tr := range traces {
		for _, f := range tr.Facts {
			if f.AssetID == wantLogicAsset && factIDs[f.AssetID] {
				crossed = true
			}
		}
	}
	if !crossed {
		t.Errorf("no reasoning fact assetId crossed to fact-asset id %q (cross-ref broken)", wantLogicAsset)
	}
}
