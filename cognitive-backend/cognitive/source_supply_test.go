package cognitive

import (
	"context"
	"testing"

	"dintal.io/ontology/schema"
)

func coverageTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0", Domain: "d",
		EntityTypes: map[string]schema.EntityTypeDef{
			"SalesOpportunity": {
				Alias:          "销售机会",
				IdentityFields: []string{"external_opportunity_id"},
				Properties: map[string]schema.PropertyDef{
					"external_opportunity_id": {Type: "string", Supply: schema.SupplyDef{Kind: schema.SupplySourced, Descriptor: map[string]string{"source_ref": "crm"}}, DisplayLabel: "机会ID"},
					"intent_level":            {Type: "string", Supply: schema.SupplyDef{Kind: schema.SupplySourced, Descriptor: map[string]string{"source_ref": "crm"}}, DisplayLabel: "意向等级"},
					"quote_status":            {Type: "string", Supply: schema.SupplyDef{Kind: schema.SupplySourced}, DisplayLabel: "报价状态"},
					"sop_health":              {Type: "string", Supply: schema.SupplyDef{Kind: schema.SupplyDerived}, DisplayLabel: "SOP健康"},
				},
			},
		},
		Relations: []schema.RelationDef{
			{Type: "owned_by", SourceEntity: "SalesOpportunity", TargetEntity: "SalesRep"},
		},
	}
}

func newCoverageSvc() (*SourceSupplyService, *memBindingStore) {
	store := newMemStore()
	svc := NewSourceSupplyService(StaticSnapshot{Model: coverageTestModel()}, store)
	return svc, store
}

func findProp(props []PropertyCoverageView, key string) *PropertyCoverageView {
	for i := range props {
		if props[i].Key == key {
			return &props[i]
		}
	}
	return nil
}

func TestSourceCoverage_SourcedWithBindingIsCovered(t *testing.T) {
	svc, store := newCoverageSvc()
	store.data["SalesOpportunity"] = map[string]*schema.SourceBindingDef{
		"crm": {Key: "crm", ProviderType: schema.ProviderSystem, BindsEntity: "SalesOpportunity",
			FieldMap: map[string]string{"lead_id": "external_opportunity_id", "level": "intent_level"}},
	}

	view, err := svc.GetSourceCoverage(context.Background(), "SalesOpportunity")
	if err != nil {
		t.Fatal(err)
	}
	if view.EntityLabel != "销售机会" {
		t.Fatalf("entity_label = %q", view.EntityLabel)
	}

	intent := findProp(view.Properties, "intent_level")
	if intent == nil || intent.CoverageStatus != coverageCovered {
		t.Fatalf("intent_level should be covered, got %+v", intent)
	}
	if len(intent.SourceBindingKeys) != 1 || intent.SourceBindingKeys[0] != "crm" {
		t.Fatalf("intent_level source_binding_keys = %v", intent.SourceBindingKeys)
	}
}

func TestSourceCoverage_SourcedWithoutBindingIsMissingGap(t *testing.T) {
	svc, store := newCoverageSvc()
	store.data["SalesOpportunity"] = map[string]*schema.SourceBindingDef{
		"crm": {Key: "crm", ProviderType: schema.ProviderSystem, BindsEntity: "SalesOpportunity",
			FieldMap: map[string]string{"lead_id": "external_opportunity_id"}},
	}

	view, err := svc.GetSourceCoverage(context.Background(), "SalesOpportunity")
	if err != nil {
		t.Fatal(err)
	}

	quote := findProp(view.Properties, "quote_status")
	if quote == nil || quote.CoverageStatus != coverageMissing {
		t.Fatalf("quote_status should be missing, got %+v", quote)
	}
	// sourced + missing → 一个 source_gap
	var gapForQuote bool
	for _, g := range view.Gaps {
		if g.AffectedProperty == "quote_status" && g.Type == gapSourceGap {
			gapForQuote = true
		}
	}
	if !gapForQuote {
		t.Fatalf("expected source_gap for quote_status, gaps=%+v", view.Gaps)
	}
	if view.Health.Status != "degraded" {
		t.Fatalf("health should be degraded with a gap, got %q", view.Health.Status)
	}
}

func TestSourceCoverage_DerivedIsNotRequired(t *testing.T) {
	svc, _ := newCoverageSvc()
	view, err := svc.GetSourceCoverage(context.Background(), "SalesOpportunity")
	if err != nil {
		t.Fatal(err)
	}
	sop := findProp(view.Properties, "sop_health")
	if sop == nil || sop.CoverageStatus != coverageNotRequired {
		t.Fatalf("derived sop_health should be not_required, got %+v", sop)
	}
}

func TestSourceCoverage_RelationPhase1Placeholder(t *testing.T) {
	svc, _ := newCoverageSvc()
	view, err := svc.GetSourceCoverage(context.Background(), "SalesOpportunity")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Relations) != 1 {
		t.Fatalf("expected 1 relation, got %d", len(view.Relations))
	}
	if view.Relations[0].CoverageStatus != coverageNotRequired {
		t.Fatalf("relation coverage Phase 1 must be not_required placeholder, got %q", view.Relations[0].CoverageStatus)
	}
}

func TestSourceCoverage_UnknownEntity(t *testing.T) {
	svc, _ := newCoverageSvc()
	_, err := svc.GetSourceCoverage(context.Background(), "Ghost")
	if err == nil {
		t.Fatal("expected error for unknown entity_type")
	}
}

// 锁定 contract shape：health.affected_scenarios 必须是非 nil 数组（前端读 .length 安全）、
// sources[].last_success_at 字段存在（Phase 1 为 nil）。回应 GPT review I-001 / I-002。
func TestSourceCoverage_ContractShapeStable(t *testing.T) {
	svc, store := newCoverageSvc()
	store.data["SalesOpportunity"] = map[string]*schema.SourceBindingDef{
		"crm": {Key: "crm", ProviderType: schema.ProviderSystem, BindsEntity: "SalesOpportunity",
			FieldMap: map[string]string{"lead_id": "external_opportunity_id"}},
	}
	view, err := svc.GetSourceCoverage(context.Background(), "SalesOpportunity")
	if err != nil {
		t.Fatal(err)
	}
	if view.Health.AffectedScenarios == nil {
		t.Fatal("health.affected_scenarios must be non-nil array, got nil")
	}
	if len(view.Sources) == 0 {
		t.Fatal("expected at least one source")
	}
	if view.Sources[0].LastSuccessAt != nil {
		t.Fatalf("Phase 1 last_success_at must be nil, got %v", *view.Sources[0].LastSuccessAt)
	}
}
