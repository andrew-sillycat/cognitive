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

func TestRegistryStorePersistsFederatedFeatureState(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:"+filepath.Join(t.TempDir(), "federated-registry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	confidence := 0.94
	entity := &registry.Entity{
		ID: "sensor-a", EntityType: "Sensor", TenantID: "tenant-a",
		IdentityFields: map[string]any{"id": "sensor-a"},
		Props:          map[string]any{"id": "sensor-a", "status": "stale"},
		InlineValues: map[string]registry.FeatureValue{
			"status": {Value: "online", ProvenanceRefs: []int64{7}, Confidence: &confidence},
		},
		FeatureRefs: map[string][]registry.FeatureRef{
			"temperature": {{BindingRef: "sensor-temperature", Ref: "series:sensor-a", ContentType: "application/vnd.timeseries"}},
		},
		SchemaReleaseRef: "ontology://telemetry@1.0",
		LifecycleState:   registry.LifecycleActive,
		SyncState:        registry.SyncSynced,
	}
	store := NewRegistryStore(db)
	if err := store.Put(ctx, entity); err != nil {
		t.Fatal(err)
	}

	persisted, err := store.Get(ctx, entity.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.SchemaReleaseRef != entity.SchemaReleaseRef {
		t.Fatalf("schema release = %q", persisted.SchemaReleaseRef)
	}
	if got := persisted.Props["status"]; got != "online" {
		t.Fatalf("rich value did not remain authoritative: %#v", got)
	}
	if got := persisted.InlineValues["status"]; got.Confidence == nil || *got.Confidence != confidence || len(got.ProvenanceRefs) != 1 {
		t.Fatalf("feature metadata was not persisted: %#v", got)
	}
	if refs := persisted.FeatureRefs["temperature"]; len(refs) != 1 || refs[0].Ref != "series:sensor-a" || refs[0].BindingRef != "sensor-temperature" {
		t.Fatalf("feature refs were not persisted: %#v", refs)
	}
}

func TestMigrateAddsFederatedColumnsToExistingEntityTable(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:"+filepath.Join(t.TempDir(), "legacy-registry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `CREATE TABLE entity (
		id TEXT PRIMARY KEY,
		entity_type TEXT NOT NULL,
		tenant_id TEXT NOT NULL,
		source_id TEXT,
		identity_fields TEXT NOT NULL,
		props TEXT NOT NULL,
		content_hash TEXT NOT NULL DEFAULT '',
		seq INTEGER NOT NULL DEFAULT 0,
		lifecycle_state TEXT DEFAULT 'experimental',
		sync_state TEXT DEFAULT 'pending',
		business_state TEXT,
		schema_version TEXT NOT NULL DEFAULT '1.0',
		graph_node_id TEXT,
		rag_refs TEXT,
		oss_refs TEXT,
		fetched_at TEXT,
		expires_at TEXT,
		created_at TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`)
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	store := NewRegistryStore(db)
	entity := &registry.Entity{
		ID: "legacy-upgraded", EntityType: "Sensor", TenantID: "tenant-a",
		IdentityFields: map[string]any{"id": "legacy-upgraded"},
		InlineValues:   map[string]registry.FeatureValue{"id": {Value: "legacy-upgraded"}},
		FeatureRefs:    map[string][]registry.FeatureRef{"series": {{BindingRef: "series-binding", Ref: "series:1"}}},
		LifecycleState: registry.LifecycleActive, SyncState: registry.SyncSynced,
	}
	if err := store.Put(ctx, entity); err != nil {
		t.Fatalf("write after additive migration: %v", err)
	}
	if _, err := store.Get(ctx, entity.ID); err != nil {
		t.Fatalf("read after additive migration: %v", err)
	}
}
