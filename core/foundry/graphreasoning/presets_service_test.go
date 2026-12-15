package graphreasoning

import (
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlite"
)

func industrialModel(declared bool) *schema.OntologyModel {
	model := &schema.OntologyModel{
		Version: "1.0.0", Domain: "industrial_chain", Description: "产业链指标关联",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Industry":  {Alias: "行业", IdentityFields: []string{"code"}},
			"Indicator": {Alias: "指标", IdentityFields: []string{"code"}},
		},
		Relations: []schema.RelationDef{
			{Type: "contributes_to", Alias: "贡献产出", SourceEntity: "Industry", TargetEntity: "Industry", Properties: []schema.RelationPropDef{{Name: "output_share_bps", Type: "rate_bps"}}},
			{Type: "derived_from", Alias: "衍生自", SourceEntity: "Indicator", TargetEntity: "Indicator"},
		},
	}
	if declared {
		model.GraphReasoning = &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{
			{ID: "output_trace", Label: "产出贡献溯源", Algorithm: schema.GraphReasoningAlgorithmPenetrate, Relations: []string{"contributes_to"}, WeightFields: []string{"output_share_bps"}, ThresholdBps: 2500,
				Labels: &schema.GraphReasoningLabels{Title: "产出贡献溯源表", Holder: "上游行业", Direct: "直接贡献", Indirect: "间接贡献", Total: "合计贡献", Paths: "贡献路径"}},
			{ID: "derived_loops", Label: "指标循环论证", Algorithm: schema.GraphReasoningAlgorithmCycles, Relations: []string{"derived_from"}, MaxHops: 4,
				Labels: &schema.GraphReasoningLabels{Title: "指标循环论证检出", Unit: "个循环"}},
		}}
	}
	return model
}

func seedIndustrialModel(t *testing.T, model *schema.OntologyModel) *Service {
	t.Helper()
	ctx := t.Context()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "reasoning.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := sqlite.NewRegistryStore(db)
	const tenant = "synthetic-industrial"
	for _, entity := range []struct{ id, kind, name string }{
		{"IND-A", "Industry", "上游原料"}, {"IND-B", "Industry", "中游加工"}, {"IND-C", "Industry", "下游整机"},
		{"IDX-GDP", "Indicator", "地区生产总值"}, {"IDX-PPI", "Indicator", "工业出厂价格"}, {"IDX-PMI", "Indicator", "制造业采购经理指数"},
	} {
		if err := store.Put(ctx, &registry.Entity{ID: entity.id, EntityType: entity.kind, TenantID: tenant, SourceID: "presets_service_test", IdentityFields: map[string]any{"code": entity.id}, Props: map[string]any{"code": entity.id, "name": entity.name}, LifecycleState: registry.LifecycleActive}); err != nil {
			t.Fatal(err)
		}
	}
	for _, link := range []registry.RelationInstance{
		{ID: "c-ab", RelationType: "contributes_to", FromEntityID: "IND-A", ToEntityID: "IND-B", Props: map[string]any{"output_share_bps": int64(5000)}},
		{ID: "c-bc", RelationType: "contributes_to", FromEntityID: "IND-B", ToEntityID: "IND-C", Props: map[string]any{"output_share_bps": int64(6000)}},
		{ID: "d-1", RelationType: "derived_from", FromEntityID: "IDX-GDP", ToEntityID: "IDX-PPI"},
		{ID: "d-2", RelationType: "derived_from", FromEntityID: "IDX-PPI", ToEntityID: "IDX-PMI"},
		{ID: "d-3", RelationType: "derived_from", FromEntityID: "IDX-PMI", ToEntityID: "IDX-GDP"},
	} {
		link.TenantID, link.RunID, link.ReviewState, link.LifecycleState = tenant, link.ID, registry.ReviewApproved, registry.LifecycleActive
		if err := store.PutRelation(ctx, &link); err != nil {
			t.Fatal(err)
		}
	}
	snap := snapshot.NewLive(model)
	if _, err := sceneview.New(ctx, db, "sqlite", snap); err != nil {
		t.Fatal(err)
	}
	sets, err := objectset.New(ctx, db, snap)
	if err != nil {
		t.Fatal(err)
	}
	return New(db, snap, sets)
}

func TestServiceServesDeclaredPresetsForNonCreditModel(t *testing.T) {
	ctx := t.Context()
	scope := objectset.Scope{Tenant: "synthetic-industrial", Org: "demo", User: "analyst", DataTenant: "synthetic-industrial"}
	svc := seedIndustrialModel(t, industrialModel(true))
	overview, err := svc.Overview(ctx, scope, true)
	if err != nil {
		t.Fatal(err)
	}
	presets := overview.ReasoningPresets
	if len(presets) != 2 || presets[0].ID != "output_trace" || presets[0].Label != "产出贡献溯源" || presets[0].Labels.Title != "产出贡献溯源表" || presets[1].ID != "derived_loops" {
		t.Fatalf("%+v", presets)
	}
	trace, err := svc.Query(ctx, scope, QueryRequest{Mode: schema.GraphReasoningAlgorithmPenetrate, TargetID: "IND-C"})
	if err != nil {
		t.Fatal(err)
	}
	holders := trace.Penetration.Holders
	if len(holders) != 2 || holders[0].HolderID != "IND-A" || holders[0].IndirectBps != 3000 || holders[0].Paths[0].Formula != "50.00% × 60.00% = 30.00%" || holders[1].HolderID != "IND-B" || holders[1].DirectBps != 6000 {
		t.Fatalf("%+v", holders)
	}
	loops, err := svc.Query(ctx, scope, QueryRequest{Mode: schema.GraphReasoningAlgorithmCycles, Preset: "derived_loops"})
	if err != nil {
		t.Fatal(err)
	}
	if len(loops.Cycles) != 1 || len(loops.Cycles[0].NodeIDs) != 4 || len(loops.Graph.Edges) != 3 || trace.Mode != "penetrate" {
		t.Fatalf("%+v", loops)
	}
}

func TestServiceOffersNoPresetToModelWithoutCapability(t *testing.T) {
	ctx := t.Context()
	scope := objectset.Scope{Tenant: "synthetic-industrial", Org: "demo", User: "analyst", DataTenant: "synthetic-industrial"}
	svc := seedIndustrialModel(t, industrialModel(false))
	overview, err := svc.Overview(ctx, scope, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(overview.ReasoningPresets) != 0 {
		t.Fatalf("a model that declares nothing and has no credit relations must offer nothing: %+v", overview.ReasoningPresets)
	}
	for _, req := range []QueryRequest{{Mode: "penetrate", TargetID: "IND-C"}, {Mode: "cycles"}} {
		if _, err := svc.Query(ctx, scope, req); err == nil {
			t.Fatalf("expected %s to be unavailable: %+v", req.Mode, req)
		}
	}
}
