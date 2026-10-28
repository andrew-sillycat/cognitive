package factingestion

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
	_ "modernc.org/sqlite"
)

func TestSQLIngestTaskStore_PersistsFullTaskAndIsolatesTenant(t *testing.T) {
	ctx := context.Background()
	databasePath := filepath.Join(t.TempDir(), "ingest-task-store.db")
	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewSQLIngestTaskStore(ctx, db, pipeline.PipelineStoreSQLite)
	if err != nil {
		t.Fatal(err)
	}
	task := &IngestTask{
		TenantID: "tenant-a", Name: "月度指标", SourcePath: "/secure/a.csv", Status: IngestStatusAwaitingCommit,
		OntologyDomain: "economic-analysis", OntologyVersion: "0.2.0",
		TargetTypes: []string{"IndicatorFact"}, Recognition: []IngestEntity{{Name: "增加值", MappedType: "IndicatorFact"}},
		Mapping: IngestMapping{Hits: []IngestEntity{{Name: "增加值", MappedType: "IndicatorFact"}}},
	}
	if err := store.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	if task.ID == "" || task.CreatedAt == "" {
		t.Fatalf("persistent identity was not assigned: %#v", task)
	}
	task.Progress = 90
	if err := store.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopenedDB, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopenedDB.Close()
	reopened, err := NewSQLIngestTaskStore(ctx, reopenedDB, pipeline.PipelineStoreSQLite)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.Get(ctx, task.ID)
	if err != nil || got == nil || got.Progress != 90 || got.OntologyDomain != "economic-analysis" || got.OntologyVersion != "0.2.0" || len(got.Recognition) != 1 || len(got.Mapping.Hits) != 1 {
		t.Fatalf("full task state was not recovered: task=%#v err=%v", got, err)
	}
	tenantA, err := reopened.List(ctx, "tenant-a")
	if err != nil || len(tenantA) != 1 {
		t.Fatalf("tenant task list mismatch: tasks=%#v err=%v", tenantA, err)
	}
	tenantB, err := reopened.List(ctx, "tenant-b")
	if err != nil || len(tenantB) != 0 {
		t.Fatalf("cross-tenant task leaked: tasks=%#v err=%v", tenantB, err)
	}
	got.TenantID = "tenant-b"
	if err := reopened.Save(ctx, got); err == nil {
		t.Fatal("tenant ownership must be immutable")
	}
}
