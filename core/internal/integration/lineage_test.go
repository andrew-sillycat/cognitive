package integration

import (
	"context"
	"strings"
	"testing"

	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/foundry/lineage"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 保留旧 cognitive/lineage_prefixes_compat.go 的契约值，不扩大生产 API。
const (
	knowledgeObjectPrefix   = "obj:"
	knowledgeRelationPrefix = "rel:"
	knowledgeLogicPrefix    = "logic:"
)

// lineageTestModel 与 foundry/businessmap/card_service_test.go 中的副本同源，改动需同步。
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

func TestKnowledgeListAssetsCoversThreeTypes(t *testing.T) {
	svc := lineage.NewKnowledgeLineageService(staticSnapshot{model: lineageTestModel()}, nil)
	list, err := svc.ListAssets(context.Background(), lineage.ListKnowledgeAssetsParams{})
	if err != nil {
		t.Fatalf("list assets: %v", err)
	}
	gotTypes := map[string]bool{}
	for _, a := range list.Assets {
		gotTypes[a.Type] = true
	}
	for _, want := range []string{"object", "relation", "logic"} {
		if !gotTypes[want] {
			t.Errorf("missing asset type %q in %+v", want, list.Assets)
		}
	}
	if list.Total != 3 {
		t.Errorf("total = %d, want 3", list.Total)
	}
}

func TestKnowledgeListAssetsTypeFilter(t *testing.T) {
	svc := lineage.NewKnowledgeLineageService(staticSnapshot{model: lineageTestModel()}, nil)
	list, err := svc.ListAssets(context.Background(), lineage.ListKnowledgeAssetsParams{Type: "logic"})
	if err != nil {
		t.Fatalf("list assets: %v", err)
	}
	if list.Total != 1 || list.Assets[0].Type != "logic" {
		t.Fatalf("type filter logic = %+v, want single logic asset", list.Assets)
	}
	if !strings.HasPrefix(list.Assets[0].ID, knowledgeLogicPrefix) {
		t.Errorf("logic asset id %q missing prefix", list.Assets[0].ID)
	}
}

func TestKnowledgeLogicAssetMultiSource(t *testing.T) {
	svc := lineage.NewKnowledgeLineageService(staticSnapshot{model: lineageTestModel()}, nil)
	detail, err := svc.GetAsset(context.Background(), knowledgeLogicPrefix+"rule_responsibility_match")
	if err != nil {
		t.Fatalf("get logic asset: %v", err)
	}
	if detail.LogicProvenance == nil {
		t.Fatal("logic_provenance nil")
	}
	// 红线 R1：逻辑级必须多源
	if len(detail.LogicProvenance.SourceRefs) != 2 {
		t.Fatalf("source_refs = %d, want 2 (multi-source)", len(detail.LogicProvenance.SourceRefs))
	}
	if detail.LogicProvenance.SourceRefs[0].Role != "winner" {
		t.Errorf("first ref role = %q, want winner", detail.LogicProvenance.SourceRefs[0].Role)
	}
	if detail.LogicProvenance.Universality != "通用" {
		t.Errorf("universality = %q, want 通用", detail.LogicProvenance.Universality)
	}
}

func TestKnowledgeObjectFieldProvenance(t *testing.T) {
	svc := lineage.NewKnowledgeLineageService(staticSnapshot{model: lineageTestModel()}, nil)
	detail, err := svc.GetAsset(context.Background(), knowledgeObjectPrefix+"Unit")
	if err != nil {
		t.Fatalf("get object asset: %v", err)
	}
	if len(detail.Fields) != 1 || detail.Fields[0].FieldPath != "Unit.name" {
		t.Fatalf("fields = %+v, want Unit.name", detail.Fields)
	}
	if detail.Projection == "" {
		t.Error("projection empty")
	}
}

func TestKnowledgeUnknownAsset(t *testing.T) {
	svc := lineage.NewKnowledgeLineageService(staticSnapshot{model: lineageTestModel()}, nil)
	if _, err := svc.GetAsset(context.Background(), "bogus:xxx"); err == nil {
		t.Fatal("expected error for unknown asset id")
	}
}

func testReasoningLineage() *trace.ReasoningLineageService {
	store := trace.NewMemReasoningTraceStore()
	store.Record(trace.ReasoningTraceRecord{
		ID: "trace_industry_route", EventSummary: "职责分派", Status: "processed",
		Reads:      []trace.ReasoningRead{{AssetType: "logic", AssetID: knowledgeLogicPrefix + "rule_responsibility_match", FieldPath: "Unit.name", Value: "业务部门"}},
		LogicEvals: []trace.LogicEval{{LogicID: "rule_responsibility_match", Name: "职责匹配", Matched: true, Status: "matched"}},
		Decision:   "分派", Conflict: "无冲突", Routing: "业务部门", Opinion: "复核",
	})
	return trace.NewReasoningLineageService(store)
}

func TestReasoningStartsEmpty(t *testing.T) {
	list, err := trace.NewReasoningLineageService(trace.NewMemReasoningTraceStore()).ListTraces(context.Background())
	if err != nil || list.Total != 0 {
		t.Fatalf("unexpected initial traces %+v, %v", list, err)
	}
}

func TestReasoningListAndDetail(t *testing.T) {
	svc := testReasoningLineage()
	list, err := svc.ListTraces(context.Background())
	if err != nil {
		t.Fatalf("list traces: %v", err)
	}
	if list.Total == 0 {
		t.Fatal("expected recorded traces")
	}
	detail, err := svc.GetTrace(context.Background(), "trace_industry_route")
	if err != nil {
		t.Fatalf("get trace: %v", err)
	}
	// 红线 R3：必须展示 reads + logic eval + decision
	if len(detail.Reads) == 0 || len(detail.LogicEvals) == 0 || detail.Decision == "" {
		t.Fatalf("trace must expose reads/logic_evals/decision, got %+v", detail)
	}
	// 红线 R4：reads 必须能投影成 linked_asset_refs
	if len(detail.LinkedAssetRefs) == 0 {
		t.Fatal("expected linked_asset_refs derived from reads")
	}
}

func TestReasoningTraceNotFound(t *testing.T) {
	svc := testReasoningLineage()
	if _, err := svc.GetTrace(context.Background(), "nope"); err == nil {
		t.Fatal("expected not-found error")
	}
}

// TestLineageBidirectionalCrosslink 验证红线 R4：知识 → 推理与推理 → 知识 id 对齐。
func TestLineageBidirectionalCrosslink(t *testing.T) {
	reasoning := testReasoningLineage()
	knowledge := lineage.NewKnowledgeLineageService(staticSnapshot{model: lineageTestModel()}, nil)
	knowledge.SetReasoningLookup(reasoning)

	// 推理 → 知识：trace 读取了 logic asset
	detail, err := reasoning.GetTrace(context.Background(), "trace_industry_route")
	if err != nil {
		t.Fatalf("get trace: %v", err)
	}
	var logicAssetID string
	for _, ref := range detail.LinkedAssetRefs {
		if strings.HasPrefix(ref.AssetID, knowledgeLogicPrefix) {
			logicAssetID = ref.AssetID
		}
	}
	if logicAssetID == "" {
		t.Fatal("trace did not link to any logic asset")
	}

	// 知识 → 推理：同一 logic asset 必须反查到这条 trace
	assetDetail, err := knowledge.GetAsset(context.Background(), logicAssetID)
	if err != nil {
		t.Fatalf("get asset %q: %v", logicAssetID, err)
	}
	found := false
	for _, ref := range assetDetail.LinkedTraceRefs {
		if ref.TraceID == "trace_industry_route" {
			found = true
		}
	}
	if !found {
		t.Fatalf("asset %q did not link back to trace_industry_route, got %+v", logicAssetID, assetDetail.LinkedTraceRefs)
	}
}
