package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestActionMigrationSupabase(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	checkActionMigration(t, db, supabase.Migrate)
	logs, err := supabase.NewActionLogStore(db).ListByRun(t.Context(), "legacy-run")
	if err != nil || len(logs) != 1 || logs[0].Status != "intent_recorded" || logs[0].LogID != "old" {
		t.Fatal(logs, err)
	}
}

func checkActionMigration(t *testing.T, db *sql.DB, migrate func(context.Context, *sql.DB) error) {
	t.Helper()
	ctx := t.Context()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	run := func(q string) { t.Helper(); _, e := db.ExecContext(ctx, q); must(e) }
	// The former intent schema has no tenant information or fact watermark.
	legacyDDL := `CREATE TABLE action_log (
  log_id VARCHAR(64) PRIMARY KEY, action_id VARCHAR(128) NOT NULL, action_name VARCHAR(255) NOT NULL DEFAULT '',
  capability_id VARCHAR(128) NOT NULL, capability_run_id VARCHAR(64) NOT NULL, triggered_by_rule VARCHAR(128) NOT NULL DEFAULT '',
  status VARCHAR(32) NOT NULL, verdict VARCHAR(32) NOT NULL DEFAULT '', reason TEXT, approver VARCHAR(64) NOT NULL DEFAULT '',
  effects_intent JSONB, evidence_refs JSONB, occurred_at VARCHAR(40) NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`
	run(legacyDDL)
	run(`INSERT INTO action_log(log_id,action_id,capability_id,capability_run_id,status,reason,occurred_at)
 VALUES('old','preview','c','legacy-run','intent_recorded',NULL,'2025-02-01')`)
	// Fail part way through real DDL, then retry the same upgrade.
	run("CREATE TABLE action_outbox(unrelated TEXT)")
	if err := migrate(ctx, db); err == nil {
		t.Fatal("incompatible outbox silently accepted")
	}
	if _, err := db.ExecContext(ctx, "SELECT tx_seq FROM action_log"); err == nil {
		t.Fatal("failed migration left a partial ledger")
	}
	run("DROP TABLE action_outbox")
	must(migrate(ctx, db))
	run("INSERT INTO entity(id,tenant_id,entity_type,identity_fields,props) VALUES('old-facility','a','CreditFacility','{}','{}')")
	run("UPDATE entity SET props='{\"scope\":\"apply_this_case\"}' WHERE id='old-facility'")
	must(migrate(ctx, db))
	var n int
	for _, q := range []string{
		"SELECT COUNT(*) FROM action_log WHERE log_id='old' AND status='intent_recorded' AND capability_run_id='legacy-run' AND tx_seq IS NULL AND tenant_id IS NULL AND atomic_changeset IS NULL",
		"SELECT COUNT(*) FROM entity WHERE id='old-facility' AND instance_rev=2",
		"SELECT COUNT(*) FROM action_schema_migration WHERE version=1",
	} {
		must(db.QueryRowContext(ctx, q).Scan(&n))
		if n != 1 {
			t.Fatalf("%s: %d", q, n)
		}
	}
}
