package cognitive

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestSQLPipelineBackfillStore_PersistsAggregateAndCASRevision(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.TempDir()+"/backfill.sqlite?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store, err := NewSQLPipelineBackfillStore(ctx, db, PipelineStoreSQLite)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	backfill := PipelineBackfill{
		ID: "backfill-1", TenantID: "tenant-a", Name: "历史回填", Status: PipelineBackfillPlanning,
		Revision: 1, CreatedAt: now, UpdatedAt: now,
		Items: []PipelineBackfillItem{{ID: "period-001", PeriodCode: "2025-M01-YTD", State: PipelineBackfillPlanning, UpdatedAt: now}},
	}
	if err := store.CreatePipelineBackfill(ctx, backfill); err != nil {
		t.Fatal(err)
	}
	backfill.Revision = 2
	backfill.Status = PipelineBackfillPipelineDesign
	backfill.UpdatedAt = time.Now().UTC().Add(time.Second).Format(time.RFC3339Nano)
	updated, err := store.SavePipelineBackfillIfRevision(ctx, backfill, 1)
	if err != nil || !updated {
		t.Fatalf("CAS update failed: updated=%v err=%v", updated, err)
	}
	updated, err = store.SavePipelineBackfillIfRevision(ctx, backfill, 1)
	if err != nil || updated {
		t.Fatalf("stale revision must not overwrite: updated=%v err=%v", updated, err)
	}
	loaded, err := store.GetPipelineBackfill(ctx, backfill.ID)
	if err != nil || loaded == nil || loaded.Revision != 2 || loaded.Status != PipelineBackfillPipelineDesign {
		t.Fatalf("persisted aggregate mismatch: %#v err=%v", loaded, err)
	}
	items, err := store.ListPipelineBackfills(ctx, "tenant-a")
	if err != nil || len(items) != 1 {
		t.Fatalf("tenant list mismatch: %#v err=%v", items, err)
	}
	other, err := store.ListPipelineBackfills(ctx, "tenant-b")
	if err != nil || len(other) != 0 {
		t.Fatalf("cross-tenant list leaked rows: %#v err=%v", other, err)
	}
}
