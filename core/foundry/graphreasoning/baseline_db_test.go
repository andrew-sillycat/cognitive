package graphreasoning

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/changeset"
	"dintal.io/ontology/overlay"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/store/sqlite"
	"dintal.io/ontology/store/sqlutil"
)

func TestSQLiteBaseline(t *testing.T) {
	db, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "baseline.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := sqlite.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	checkBaseline(t, db, sqlite.NewRegistryStore(db))
}

// Run against the two real migration paths. A successful statement does not
// imply a new column exists in a previously created action_log.
func checkBaseline(t *testing.T, db *sql.DB, store registry.RelationStore) {
	t.Helper()
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	must(err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO action_log(log_id,action_id,capability_id,capability_run_id,status,occurred_at) VALUES ('old','preview','c','run','intent_recorded','2025-02-01')`)
	must(err)
	_, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS action_log(log_id TEXT PRIMARY KEY, tx_seq BIGINT, atomic_changeset TEXT,tenant_id TEXT)`)
	must(err)
	rows, err := tx.QueryContext(ctx, `SELECT * FROM action_log WHERE log_id='old'`)
	must(err)
	cols, err := rows.Columns()
	must(err)
	if !rows.Next() {
		t.Fatal("legacy intent disappeared")
	}
	must(rows.Close())
	for _, c := range cols {
		if c == "tx_seq" || c == "tenant_id" || c == "atomic_changeset" {
			t.Fatalf("legacy schema changed, update migration test: %v", cols)
		}
	}
	must(tx.Rollback())

	_, err = db.ExecContext(ctx, `INSERT INTO entity(id,entity_type,tenant_id,identity_fields,props,lifecycle_state) VALUES ('src','Industry','tenant','{}','{}','active'),('dst','Industry','tenant','{}','{}','active')`)
	must(err)
	begin := time.Date(2025, 4, 5, 10, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	end := begin.Add(time.Hour)
	rel := registry.RelationInstance{ID: "contract", TenantID: "tenant", FromEntityID: "src", ToEntityID: "dst", RelationType: "contributes_to", ReviewState: registry.ReviewApproved, Confidence: 0.4, LifecycleState: registry.LifecycleActive, EffectiveFrom: begin, EffectiveTo: &end}
	var sourceID int64
	must(db.QueryRowContext(ctx, `INSERT INTO entity_provenance(entity_id,origin,derivation) VALUES ('src','{"source_id":"baseline-test"}','{}') RETURNING id`).Scan(&sourceID))
	rel.ProvenanceRefs = []int64{sourceID}
	must(store.PutRelation(ctx, &rel))
	got, err := store.GetRelation(ctx, rel.ID)
	must(err)
	if got == nil || !got.EffectiveFrom.Equal(begin) || got.EffectiveTo == nil || !got.EffectiveTo.Equal(end) {
		t.Fatalf("lost validity after insert: %+v", got)
	}
	// A caller without any temporal fields must not accidentally reopen a closed contract.
	rel.EffectiveFrom, rel.EffectiveTo = time.Time{}, nil
	must(store.PutRelation(ctx, &rel))
	all, err := store.QueryRelations(ctx, registry.RelationFilter{TenantID: rel.TenantID})
	must(err)
	if len(all) != 1 || !all[0].EffectiveFrom.Equal(begin) || all[0].EffectiveTo == nil || !all[0].EffectiveTo.Equal(end) {
		t.Fatalf("lost interval on upsert: %+v", all)
	}
	bad := rel
	bad.EffectiveTo = &begin
	if err := store.PutRelation(ctx, &bad); err == nil {
		t.Fatal("ambiguous end without start accepted")
	}
	bad.EffectiveFrom = begin
	if err := store.PutRelation(ctx, &bad); err == nil {
		t.Fatal("empty interval accepted")
	}
	wrapped := sqlutil.Wrap(db)
	checkAt := func(at time.Time, want int) {
		t.Helper()
		stored, err := store.GetRelation(ctx, rel.ID)
		must(err)
		if stored == nil || stored.EligibleAt(at) != (want == 1) {
			t.Fatalf("projection predicate at %v disagreed with expectation %d: %+v", at, want, stored)
		}
		tx, err := wrapped.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		must(err)
		defer tx.Rollback()
		edges, err := readEdges(ctx, tx, rel.TenantID, industrialModel(true), []string{"src", "dst"}, false, at, 2)
		must(err)
		if len(edges) != want || (want == 1 && edges[0].ID != rel.ID) {
			t.Fatalf("at %v got %+v, want %d", at, edges, want)
		}
	}
	checkAt(begin.Add(-time.Microsecond), 0)
	checkAt(begin, 1)
	checkAt(end.Add(-time.Microsecond), 1)
	checkAt(end, 0)
	if wrapped.Dialect() == sqlutil.DialectSQLite {
		// Old timestamps use datetime() or a calendar date. The instant just
		// before the boundary must not be rounded up to the next millisecond.
		_, err = db.ExecContext(ctx, "UPDATE entity_relation SET effective_from='2025-04-05', effective_to='2025-04-05 03:00:00' WHERE relation_id='contract'")
		must(err)
		midnight := end.UTC().Truncate(24 * time.Hour)
		checkAt(midnight.Add(-time.Microsecond), 0)
		checkAt(midnight, 1)
		checkAt(end.Add(-time.Microsecond), 1)
		checkAt(end, 0)
	}
	rel.EffectiveFrom = begin
	rel.ReviewState = registry.ReviewPending
	rel.Confidence = 0.9
	must(store.PutRelation(ctx, &rel))
	checkAt(begin, 0)
	rel.ReviewState = registry.ReviewApproved
	rel.Confidence = 0.4
	must(store.PutRelation(ctx, &rel))
	checkAt(end, 1)
	rel.TenantID = "other"
	if err := store.PutRelation(ctx, &rel); err == nil {
		t.Fatal("cross-tenant overwrite")
	}

	rel.TenantID = "tenant"
	checkAt(end, 1)
	checkStoredGraph(t, db, store, &rel)
}

// Recreate the service and the snapshot from bytes. Current authorization
// comes from the database even though the original business facts do not.
func checkStoredGraph(t *testing.T, db *sql.DB, store registry.RelationStore, rel *registry.RelationInstance) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	snap := snapshot.NewLive(industrialModel(true))
	svc := New(db, snap, nil)
	owner := Scope{Tenant: rel.TenantID, DataTenant: rel.TenantID, Org: "ops", User: "owner"}
	reader := owner
	reader.User = "analyst"
	g, err := svc.SaveGraph(ctx, owner, GraphInstance{Name: "Visible contracts", NodeIDs: []string{"src", "dst"}, Shared: true}, false)
	must(err)
	ref := CanvasRef{GraphID: g.ID, Revision: g.Revision}
	frozen, err := svc.FreezeGraph(ctx, reader, ref)
	must(err)
	id, raw, err := svc.ExportGraphBase(ctx, reader, frozen)
	must(err)
	file := filepath.Join(t.TempDir(), "frozen.json")
	must(os.WriteFile(file, raw, 0600))
	req := QueryRequest{Mode: "paths", SourceID: "src", TargetID: "dst", MaxHops: 2}
	assertPaths := func(branch *GraphBranch, want int) {
		t.Helper()
		out, err := svc.QueryBranch(ctx, reader, branch, req)
		must(err)
		if out.Truncated || len(out.Paths) != want || out.Baseline == nil {
			t.Fatalf("want %d complete paths: %+v", want, out)
		}
	}
	assertPaths(frozen, 1)
	child, err := svc.ForkGraph(ctx, reader, frozen, changeset.Edit{Target: changeset.Target{Kind: changeset.Relation, ID: rel.ID}})
	must(err)
	assertPaths(child, 0)
	assertPaths(frozen, 1)
	originalSource := rel.ProvenanceRefs[0]
	rel.ProvenanceRefs = nil
	rel.ReviewState = registry.ReviewRejected
	must(store.PutRelation(ctx, rel))
	live, err := svc.Query(ctx, reader, req)
	must(err)
	if live.Truncated || len(live.Paths) != 0 {
		t.Fatal("rejected edge leaked")
	}
	svc = New(db, snap, nil)
	content, err := os.ReadFile(file)
	must(err)
	recovered, err := svc.RestoreGraph(ctx, reader, ref, id, content)
	must(err)
	assertPaths(recovered, 1)
	access, err := svc.access(ctx, reader, ref)
	must(err)
	state, err := recovered.facts.Read(access.binding)
	must(err)
	src := state.Relations[rel.ID].Source
	if len(src.ProvenanceRefs) != 1 || src.ProvenanceRefs[0] != originalSource || src.EffectiveFrom == "" {
		t.Fatal("replay lost the original provenance", src)
	}
	src.ProvenanceRefs[0] = 0
	state, err = recovered.facts.Read(access.binding)
	must(err)
	if state.Relations[rel.ID].Source.ProvenanceRefs[0] != originalSource {
		t.Fatal("read leaked mutable provenance")
	}
	content[len(content)-1] ^= 1
	if _, err := svc.RestoreGraph(ctx, reader, ref, id, content); !errors.Is(err, overlay.ErrSnapshot) {
		t.Fatalf("tamper: %v", err)
	}
	other := reader
	other.Tenant, other.DataTenant = "other", "other"
	if _, err := svc.QueryBranch(ctx, other, frozen, req); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("other tenant: %v", err)
	}
	changed := industrialModel(true)
	changed.GraphReasoning.Presets[0].ThresholdBps++
	snap.SetModel(changed)
	if _, err := svc.QueryBranch(ctx, reader, frozen, req); !errors.Is(err, overlay.ErrScope) {
		t.Fatalf("same version, different definition: %v", err)
	}
	snap.SetModel(industrialModel(true))
	assertPaths(recovered, 1)
	_, err = db.ExecContext(ctx, "UPDATE entity SET tenant_id='other' WHERE id='dst'")
	must(err)
	if _, err := svc.QueryBranch(ctx, reader, recovered, req); !errors.Is(err, overlay.ErrScope) {
		t.Fatalf("removed node remained accessible: %v", err)
	}
	if _, _, err := svc.ExportGraphBase(ctx, reader, recovered); !errors.Is(err, overlay.ErrScope) {
		t.Fatalf("removed node remained exportable: %v", err)
	}
	_, err = db.ExecContext(ctx, "UPDATE entity SET tenant_id='tenant' WHERE id='dst'")
	must(err)
	assertPaths(recovered, 1)
	g.EdgeIDs = nil // The rejected edge is no longer valid in a new revision.
	g.Shared = false
	_, err = svc.SaveGraph(ctx, owner, g, false)
	must(err)
	if _, err := svc.QueryBranch(ctx, reader, recovered, req); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("access after unshare: %v", err)
	}
	if _, err := svc.RestoreGraph(ctx, reader, ref, id, raw); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("reopen after unshare: %v", err)
	}
	if _, err := svc.GraphDiff(ctx, reader, child); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("diff after unshare: %v", err)
	}
}
