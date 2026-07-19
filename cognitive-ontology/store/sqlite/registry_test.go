package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/ontology/registry"
)

func TestRegistryStorePersistsGatewayAuditFields(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:"+filepath.Join(t.TempDir(), "registry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	store := NewRegistryStore(db)
	entity := &registry.Entity{
		ID: "org-a", EntityType: "Organization", TenantID: "tenant-a", SourceID: "pipeline:candidate-a",
		IdentityFields: map[string]any{"code": "A"}, Props: map[string]any{"code": "A", "name": "甲单位"},
		ContentHash: "hash-a", Seq: 3, LifecycleState: registry.LifecycleActive, SyncState: registry.SyncSynced,
		SchemaVersion: "0.2.0",
	}
	if err := store.Put(ctx, entity); err != nil {
		t.Fatal(err)
	}
	persisted, err := store.Get(ctx, entity.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.SourceID != entity.SourceID || persisted.ContentHash != entity.ContentHash || persisted.Seq != entity.Seq {
		t.Fatalf("gateway audit fields were not persisted: %#v", persisted)
	}

	relation := &registry.RelationInstance{
		ID: "relation-a", TenantID: "tenant-a", RelationType: "SUPPLIES", FromEntityID: "org-a", ToEntityID: "org-b",
		Props: map[string]any{"role": "primary"}, Confidence: 0.92, RunID: "run-a", ReviewState: registry.ReviewApproved,
		LifecycleState: registry.LifecycleActive, SchemaVersion: "0.2.0", ProvenanceRefs: []int64{7},
	}
	if err := store.PutRelation(ctx, relation); err != nil {
		t.Fatal(err)
	}
	persistedRelation, err := store.GetRelation(ctx, relation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persistedRelation.RunID != relation.RunID || persistedRelation.ReviewState != relation.ReviewState || len(persistedRelation.ProvenanceRefs) != 1 || persistedRelation.ProvenanceRefs[0] != 7 {
		t.Fatalf("relation audit fields were not persisted: %#v", persistedRelation)
	}
}
