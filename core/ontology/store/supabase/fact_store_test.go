package supabase

import (
	"context"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
)

func TestFactStoreAppendsAndReadsHistory(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	store := NewFactStore(db)
	when := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	for _, f := range []*fact.Assertion{
		{ID: "f-1", TenantID: "t-1", ObjectRef: "contract:1", PropertyRef: "amount", Value: 100, ValidFrom: when, Status: "confirmed"},
		{ID: "f-2", TenantID: "t-1", ObjectRef: "contract:1", PropertyRef: "amount", Value: 120, ValidFrom: when, SupersedesID: "f-1", Status: "confirmed"},
	} {
		if err := store.Append(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	history, err := store.History(ctx, "t-1", "contract:1", "amount")
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[1].SupersedesID != "f-1" {
		t.Fatalf("unexpected history: %#v", history)
	}

	if err := store.Append(ctx, &fact.Assertion{
		ID: "tbox-1", TenantID: "t-1", GraphRef: "sales", Layer: fact.LayerTBox,
		ObjectRef: "Customer", PropertyRef: "hasProperty", Value: "CreditLevel",
		ValueKind: fact.ValueRef, ValidFrom: when, Status: "confirmed",
	}); err != nil {
		t.Fatal(err)
	}
	statements, err := store.QueryStatements(ctx, fact.StatementQuery{TenantID: "t-1", GraphRef: "sales", Layer: fact.LayerTBox})
	if err != nil || len(statements) != 1 || statements[0].SubjectRef() != "Customer" || statements[0].ValueKind != fact.ValueRef {
		t.Fatalf("semantic slice = %#v, err=%v", statements, err)
	}
}
