package memstore

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

func TestRelationStorePutGetAndQuery(t *testing.T) {
	store := NewRegistryStore()
	relation := &registry.RelationInstance{
		ID:             registry.ComputeRelationID("supplier_of", "company:a", "company:b"),
		TenantID:       "tenant-1",
		RelationType:   "supplier_of",
		FromEntityID:   "company:a",
		ToEntityID:     "company:b",
		RunID:          "",
		LifecycleState: registry.LifecycleActive,
		Confidence:     0.9,
		SchemaVersion:  "1.0",
		ProvenanceRefs: []int64{101},
	}

	if err := store.PutRelation(context.Background(), relation); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetRelation(context.Background(), relation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.RelationType != "supplier_of" || got.FromEntityID != "company:a" || got.ToEntityID != "company:b" {
		t.Fatalf("unexpected relation: %#v", got)
	}

	verified := registry.LifecycleActive
	matches, err := store.QueryRelations(context.Background(), registry.RelationFilter{
		TenantID:       "tenant-1",
		RelationType:   "supplier_of",
		FromEntityID:   "company:a",
		LifecycleState: &verified,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].ID != relation.ID {
		t.Fatalf("expected relation query match, got %#v", matches)
	}

	matches, err = store.QueryRelations(context.Background(), registry.RelationFilter{TenantID: "tenant-2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected tenant filter to exclude relation, got %#v", matches)
	}
}
