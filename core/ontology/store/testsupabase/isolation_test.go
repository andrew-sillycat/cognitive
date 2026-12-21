package testsupabase_test

import (
	"database/sql"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase/connection"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestSharedProjectPrivateSchemasAndReadOnlySource(t *testing.T) {
	ctx := t.Context()
	dsn, stop, err := testsupabase.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := stop(); err != nil {
			t.Error(err)
		}
	})
	for _, invalid := range []struct{ url, schema string }{{"", "cognitive"}, {dsn, "public"}} {
		if db, err := connection.Open(ctx, invalid.url, invalid.schema); err == nil {
			db.Close()
			t.Fatalf("accepted invalid connection for %q", invalid.schema)
		}
	}
	open := func(schema string) *sql.DB {
		t.Helper()
		db, err := connection.Open(ctx, dsn+"&search_path=public", schema)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	apps := map[string]*sql.DB{"credit_dd": open("credit_dd"), "cognitive": open("cognitive")}
	for _, db := range apps {
		if _, err := db.ExecContext(ctx, "CREATE TABLE scope_probe AS SELECT current_schema()::text AS scope"); err != nil {
			t.Fatal(err)
		}
	}
	for name, db := range apps {
		var scope string
		if err := db.QueryRowContext(ctx, "SELECT scope FROM scope_probe").Scan(&scope); err != nil || scope != name {
			t.Fatalf("private schema for %s = %q, err=%v", name, scope, err)
		}
	}
	source := open("")
	var ro string
	if err := source.QueryRowContext(ctx, "SHOW transaction_read_only").Scan(&ro); err != nil || ro != "on" {
		t.Fatalf("read-only source=%q err=%v", ro, err)
	}
	if _, err := source.ExecContext(ctx, "DELETE FROM credit_dd.scope_probe"); err == nil {
		t.Fatal("source accepted a write")
	}
	// Hold two physical sessions at the same time. In this disposable
	// service reset one, then ensure a fresh borrower is still read-only.
	source.SetMaxOpenConns(2)
	first, err := source.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := source.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err := second.QueryRowContext(ctx, "SHOW transaction_read_only").Scan(&ro); err != nil || ro != "on" {
		t.Fatalf("second session read-only=%q err=%v", ro, err)
	}
	if _, err := second.ExecContext(ctx, "RESET ALL"); err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	if err := source.QueryRowContext(ctx, "SHOW transaction_read_only").Scan(&ro); err != nil || ro != "on" {
		t.Fatalf("reused session read-only=%q err=%v", ro, err)
	}
}

// A reachable SQL endpoint alone is insufficient. Use an uninitialized
// database within the same disposable Supabase service to check both clients.
func TestRejectIncompleteSupabaseBeforeSchemaCreation(t *testing.T) {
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
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	if _, err = admin.Exec(ctx, "CREATE DATABASE uninitialized TEMPLATE template0"); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("invalid temporary service address")
	}
	u.Path = "/uninitialized"
	pending, err := pgx.Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer pending.Close(ctx)
	for _, name := range []string{"cognitive", "credit_dd", ""} {
		if db, err := connection.Open(ctx, u.String(), name); err == nil {
			db.Close()
			t.Fatal("accepted incomplete Supabase service", name)
		}
	}
	if db, err := connection.OpenFixture(ctx, dsn+"&cognitive.fixture=disabled"); err == nil {
		db.Close()
		t.Fatal("accepted an unmarked application project as a fixture")
	}
	var exists bool
	for _, client := range []*pgx.Conn{pending, admin} {
		if err := client.QueryRow(ctx, "SELECT to_regnamespace('cognitive') IS NOT NULL OR to_regnamespace('credit_dd') IS NOT NULL").Scan(&exists); err != nil || exists {
			t.Fatalf("application schema created before validation: exists=%v err=%v", exists, err)
		}
	}
}
