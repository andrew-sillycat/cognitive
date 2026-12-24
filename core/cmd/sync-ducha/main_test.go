package main

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase/connection"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestSupabaseSyncMappedColumns(t *testing.T) {
	ctx := t.Context()
	dsn, stop, err := testsupabase.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := stop(); err != nil {
			t.Error(err)
		}
	}()
	dst, err := supabase.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer dst.Close()
	if err := supabase.Migrate(ctx, dst); err != nil {
		t.Fatal(err)
	}
	if _, err := dst.ExecContext(ctx, "CREATE TABLE public.dc_task (guid0 text, item_guid text, task_name text); INSERT INTO public.dc_task VALUES ('T1','I1','督查')"); err != nil {
		t.Fatal(err)
	}
	src, err := connection.Open(ctx, dsn, "")
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	m := tableMapping{EntityType: "Task", SourceTable: "DC_TASK", IdentityCol: "GUID0", FieldMap: map[string]string{"name": "TASK_NAME", "ITEM_GUID": "ITEM_GUID"}}
	for range 2 {
		if n, err := syncTable(ctx, src, dst, m, "tenant-a", false); err != nil || n != 1 {
			t.Fatalf("import count=%d: %v", n, err)
		}
	}
	if _, err := syncTable(ctx, src, dst, m, "tenant-b", false); err == nil {
		t.Fatal("another tenant overwrote the object")
	}
	var name string
	if err := dst.QueryRowContext(ctx, "SELECT props->>'name' FROM entity WHERE tenant_id='tenant-a' AND id='T1'").Scan(&name); err != nil || name != "督查" {
		t.Fatalf("stored name=%q: %v", name, err)
	}
	if n, err := syncRelations(ctx, src, dst, nil, "tenant-a", false); err != nil || n != 1 {
		t.Fatalf("relations=%d: %v", n, err)
	}
}
