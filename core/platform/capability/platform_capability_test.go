package capability

import (
	"context"
	"testing"

	foundryoag "dintal.io/harvest/foundry/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestPlatformCapabilitiesUnprobedWhenNoOAG(t *testing.T) {
	svc := NewPlatformCapabilityService(staticSnapshot{model: newTestModel()}, nil)

	view, err := svc.GetPlatformCapabilities(context.Background(), GetPlatformCapabilitiesRequest{TenantID: "t1"})
	if err != nil {
		t.Fatalf("GetPlatformCapabilities() error = %v", err)
	}

	if view.Probed {
		t.Fatal("Probed should be false when oag is nil")
	}
	if view.TotalDeclared != len(oagCapabilitySpecs) {
		t.Fatalf("TotalDeclared = %d, want %d", view.TotalDeclared, len(oagCapabilitySpecs))
	}
	if view.Source != "oag_query_surface" {
		t.Fatalf("Source = %q, want oag_query_surface", view.Source)
	}
	for _, c := range view.Capabilities {
		if c.Status != PlatformCapabilityUnprobed {
			t.Fatalf("capability %s status = %s, want unprobed when oag is nil", c.ID, c.Status)
		}
		if c.ProbeMeasured {
			t.Fatalf("capability %s ProbeMeasured should be false when unprobed", c.ID)
		}
		if c.ProbeSampleCount != 0 {
			t.Fatalf("capability %s ProbeSampleCount = %d, want 0 (must not fabricate)", c.ID, c.ProbeSampleCount)
		}
	}
}

func TestPlatformCapabilitiesFromApprovedRelation(t *testing.T) {
	ctx := t.Context()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = supabase.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	reg := supabase.NewRegistryStore(db)
	model := newTestModel()
	for id, typ := range map[string]string{"brand": "Brand", "car": "VehicleTrim"} {
		if err = reg.Put(ctx, &registry.Entity{ID: id, TenantID: "t1", EntityType: typ, LifecycleState: registry.LifecycleActive}); err != nil {
			t.Fatal(err)
		}
	}
	p := &provenance.Provenance{EntityID: "r1", Origin: provenance.Origin{SourceID: "catalog", RawItemID: "doc", EvidenceLocator: "p1"}}
	if err = supabase.NewProvenanceStore(db).Record(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err = reg.PutRelation(ctx, &registry.RelationInstance{ID: "r1", TenantID: "t1", FromEntityID: "brand", ToEntityID: "car", RelationType: "produces", LifecycleState: registry.LifecycleActive, ReviewState: registry.ReviewApproved, ProvenanceRefs: []int64{p.ID}}); err != nil {
		t.Fatal(err)
	}
	svc := NewPlatformCapabilityService(staticSnapshot{model: model}, foundryoag.ServiceClient{Service: oag.NewService(model, reg, reg)})
	view, err := svc.GetPlatformCapabilities(context.Background(), GetPlatformCapabilitiesRequest{TenantID: "t1"})
	if err != nil {
		t.Fatalf("GetPlatformCapabilities() error = %v", err)
	}
	if !view.Probed {
		t.Fatal("Probed should be true when oag is wired")
	}

	byID := map[string]PlatformCapabilityView{}
	for _, c := range view.Capabilities {
		byID[c.ID] = c
	}

	for _, id := range []string{string(oag.QueryEvidenceLookup), string(oag.QueryExplain)} {
		if byID[id].Status != PlatformCapabilityAvailable || byID[id].ProbeSampleCount != 1 {
			t.Fatalf("probe %s: %+v", id, byID[id])
		}
	}
	// object_search：实测可用并返回样本。
	search := byID[string(oag.QueryObjectSearch)]
	if search.Status != PlatformCapabilityAvailable {
		t.Fatalf("object_search status = %s, want available", search.Status)
	}
	if !search.ProbeMeasured || search.ProbeSampleCount != 1 {
		t.Fatalf("object_search probe = (%v, %d), want (true, 1)", search.ProbeMeasured, search.ProbeSampleCount)
	}

	// neighborhood：关系类能力实测可用。
	nb := byID[string(oag.QueryNeighborhood)]
	if nb.Status != PlatformCapabilityAvailable || nb.ProbeSampleCount != 1 {
		t.Fatalf("neighborhood probe = (%s, %d), want (available, 1)", nb.Status, nb.ProbeSampleCount)
	}

	if view.TotalAvailable != len(oagCapabilitySpecs) {
		t.Fatalf("unexpected capabilities: %+v", view)
	}
}

func TestPlatformCapabilitiesGrounding(t *testing.T) {
	svc := NewPlatformCapabilityService(staticSnapshot{model: newTestModel()}, nil)
	view, err := svc.GetPlatformCapabilities(context.Background(), GetPlatformCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("GetPlatformCapabilities() error = %v", err)
	}

	byID := map[string]PlatformCapabilityView{}
	for _, c := range view.Capabilities {
		byID[c.ID] = c
	}

	// 对象类能力 grounding 到 EntityType（newTestModel 有 Brand/Dealer/VehicleTrim）。
	search := byID[string(oag.QueryObjectSearch)]
	if len(search.ServesEntityTypes) != 3 {
		t.Fatalf("object_search ServesEntityTypes = %v, want 3 entity types", search.ServesEntityTypes)
	}
	if len(search.ServesRelationTypes) != 0 {
		t.Fatalf("object_search should not carry relation types, got %v", search.ServesRelationTypes)
	}

	// 关系类能力 grounding 到 RelationType（produces/authorizes）。
	nb := byID[string(oag.QueryNeighborhood)]
	if len(nb.ServesRelationTypes) != 2 {
		t.Fatalf("neighborhood ServesRelationTypes = %v, want 2 relation types", nb.ServesRelationTypes)
	}
}
