package graph

import (
	"context"
	"slices"
	"testing"

	"dintal.io/ontology/internal/memstore"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

func TestSyncerPhysicallyIsolatesOperationalObjectsFromBusinessGraph(t *testing.T) {
	ctx := context.Background()
	reg := memstore.NewRegistryStore()
	graphStore := newRecordingStore()
	// Seed dirty operational node/edge to ensure Syncer actively purges them.
	graphStore.nodes["case-001"] = &Node{EntityID: "case-001", EntityType: schema.OperationalTypeDDCase}
	graphStore.nodes["ticket-001"] = &Node{EntityID: "ticket-001", EntityType: "WorkTicket"}
	graphStore.edges["rel-dirty"] = &Edge{RelationID: "rel-dirty"}

	_ = reg.Put(ctx, &registry.Entity{
		ID:             "org-001",
		EntityType:     "Organization",
		TenantID:       "t1",
		IdentityFields: map[string]any{"credit_code": "91440300MA5D001"},
		LifecycleState: registry.LifecycleActive,
	})
	_ = reg.Put(ctx, &registry.Entity{
		ID:             "case-001",
		EntityType:     schema.OperationalTypeDDCase,
		TenantID:       "t1",
		IdentityFields: map[string]any{"id": "case-001"},
		LifecycleState: registry.LifecycleActive,
	})
	_ = reg.Put(ctx, &registry.Entity{
		ID:             "ticket-001",
		EntityType:     "WorkTicket",
		TenantID:       "t1",
		IdentityFields: map[string]any{"id": "ticket-001"},
		LifecycleState: registry.LifecycleActive,
	})

	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {ObjectKind: schema.ObjectKindEntity},
			"WorkTicket": {
				ObjectKind: schema.ObjectKindOperational,
				Projections: []schema.ProjectionDef{
					{Target: schema.ProjectionGraph, Mode: schema.ProjectionFullFact},
				},
			},
		},
		Relations: []schema.RelationDef{
			{Type: "tracks", SourceEntity: "WorkTicket", TargetEntity: "Organization"},
		},
	}

	syncer := NewSyncer(graphStore, reg, reg, SyncConfig{Ontology: model})

	if err := syncer.SyncEntity(ctx, "org-001"); err != nil {
		t.Fatalf("SyncEntity org-001: %v", err)
	}
	if err := syncer.SyncEntity(ctx, "case-001"); err != nil {
		t.Fatalf("SyncEntity case-001: %v", err)
	}
	if err := syncer.SyncEntity(ctx, "ticket-001"); err != nil {
		t.Fatalf("SyncEntity ticket-001: %v", err)
	}
	if err := syncer.SyncRelation(ctx, &registry.RelationInstance{
		ID:             "rel-dirty",
		RelationType:   "tracks",
		FromEntityID:   "ticket-001",
		ToEntityID:     "org-001",
		LifecycleState: registry.LifecycleActive,
		Confidence:     1.0,
	}); err != nil {
		t.Fatalf("SyncRelation rel-dirty: %v", err)
	}

	if _, ok := graphStore.nodes["org-001"]; !ok {
		t.Fatal("domain Organization must be projected into business graph")
	}
	if _, leaked := graphStore.nodes["case-001"]; leaked {
		t.Fatal("reserved DDCase leaked into business graph")
	}
	if _, leaked := graphStore.nodes["ticket-001"]; leaked {
		t.Fatal("ObjectKindOperational leaked into business graph")
	}
	if !slices.Contains(graphStore.deletedEdges, "rel-dirty") {
		t.Fatal("relation attached to operational endpoint must be purged from business graph")
	}

	// Even when Ontology snapshot is nil (legacy fallback), reserved operational types must stay blocked.
	fallbackSyncer := NewSyncer(graphStore, reg, reg, SyncConfig{Ontology: nil})
	if err := fallbackSyncer.SyncEntity(ctx, "case-001"); err != nil {
		t.Fatal(err)
	}
	if _, leaked := graphStore.nodes["case-001"]; leaked {
		t.Fatal("reserved DDCase leaked into graph when Ontology snapshot is nil")
	}
}
