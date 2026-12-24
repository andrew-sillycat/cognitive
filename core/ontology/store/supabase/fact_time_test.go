package supabase

import (
	"context"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
)

func TestFactStoreReadsFactAtBusinessTime(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	s := NewFactStore(db)
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	for _, f := range []*fact.Assertion{
		{ID: "f-old", TenantID: "t", ObjectRef: "o", PropertyRef: "status", Value: "draft", ValidFrom: t1, Status: "confirmed"},
		{ID: "f-new", TenantID: "t", ObjectRef: "o", PropertyRef: "status", Value: "approved", ValidFrom: t2, SupersedesID: "f-old", Status: "confirmed"},
	} {
		if err := s.Append(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.At(ctx, "t", "o", "status", time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if got.Value != "draft" {
		t.Fatalf("got %v", got.Value)
	}
	if err := s.RecordChange(ctx, &fact.Change{ID: "c-1", FactID: "f-new", PreviousID: "f-old", Actor: "user:u1", Reason: "review"}); err != nil {
		t.Fatal(err)
	}
	changes, err := s.Changes(ctx, "f-new")
	if err != nil || len(changes) != 1 || changes[0].PreviousID != "f-old" {
		t.Fatalf("changes: %#v %v", changes, err)
	}
}
