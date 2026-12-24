package supabase

import (
	"context"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
)

func TestSnapshotStorePersistsWatermark(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	store := NewSnapshotStore(db)
	created := &fact.Snapshot{ID: "snap-1", TenantID: "tenant-1", ScopeRef: "contract-review", SourceWatermark: map[string]string{"contracts": "batch-8"}, ObservedAt: time.Now().UTC(), FactDigest: "sha256:f", EvidenceDigest: "sha256:e"}
	if err := store.Create(ctx, created); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, "tenant-1", "snap-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.SourceWatermark["contracts"] != "batch-8" || got.FactDigest != created.FactDigest {
		t.Fatalf("unexpected snapshot: %#v", got)
	}
}
