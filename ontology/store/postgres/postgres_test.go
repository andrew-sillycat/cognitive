package postgres

import (
	"context"
	"os"
	"strconv"
	"testing"
)

// These tests need a PostgreSQL 16 server with age, vector, postgis and
// btree_gist installed. Point COGNITIVE_PG_DSN at it, e.g.
//
//	COGNITIVE_PG_DSN='postgres://cognitive:cognitive@localhost:54329/cognitive?sslmode=disable' \
//	  go test dintal.io/ontology/store/postgres
func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("COGNITIVE_PG_DSN")
	if dsn == "" {
		t.Skip("set COGNITIVE_PG_DSN to run PostgreSQL integration tests")
	}
	return dsn
}

var wantTables = []string{
	"semantic_blobs",
	"semantic_commits",
	"semantic_releases",
	"semantic_refs",
	"case_ledger",
	"object_heads",
	"fact_assertions",
	"entity_spatial_projection",
	"spatial_trajectories",
	"audit_events",
}

func TestMigrateCreatesTenTablesAndGraph(t *testing.T) {
	ctx := context.Background()
	dsn := testDSN(t)

	if err := Migrate(ctx, dsn); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := Migrate(ctx, dsn); err != nil {
		t.Fatalf("second Migrate is not idempotent: %v", err)
	}

	pool, err := Open(ctx, dsn)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer pool.Close()

	for _, table := range wantTables {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)`,
			table).Scan(&exists); err != nil {
			t.Fatalf("probe table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("table %s missing after migration", table)
		}
	}

	var graph bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM ag_catalog.ag_graph WHERE name = 'onto_graph')`).Scan(&graph); err != nil {
		t.Fatalf("probe graph: %v", err)
	}
	if !graph {
		t.Error("graph onto_graph missing after migration")
	}
}

// TestSingleTransactionJSONBPostGISCypher is the T01 positive gate: one
// transaction writes JSONB, filters on PostGIS geography and reads a vertex
// back through Apache AGE.
func TestSingleTransactionJSONBPostGISCypher(t *testing.T) {
	ctx := context.Background()
	dsn := testDSN(t)
	if err := Migrate(ctx, dsn); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool, err := Open(ctx, dsn)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`INSERT INTO semantic_blobs (digest, kind, object_id, canonical_doc)
		 VALUES ($1, 'entity_type', 'Enterprise', $2)
		 ON CONFLICT (digest) DO NOTHING`,
		"jcs-sha256:t01-positive-gate", `{"object_id":"Enterprise","props":{"b":2,"a":1}}`); err != nil {
		t.Fatalf("insert JSONB: %v", err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO entity_spatial_projection
		   (tenant_id, graph_scope, subject_ref, feature_name, instance_rev, geom, geojson, h3_r9, valid_from)
		 VALUES ($1, 'global', $2, 'office_location', 1,
		         ST_GeogFromText('SRID=4326;POINT(121.4737 31.2304)'),
		         '{"type":"Point","coordinates":[121.4737,31.2304]}'::jsonb, $3, NOW())
		 ON CONFLICT DO NOTHING`,
		"t01", "Enterprise:t01", "8940e1b2893ffff"); err != nil {
		t.Fatalf("insert PostGIS geography: %v", err)
	}

	var within100m bool
	if err := tx.QueryRow(ctx,
		`SELECT ST_DWithin(geom, ST_GeogFromText('SRID=4326;POINT(121.4741 31.2304)'), 100)
		   FROM entity_spatial_projection
		  WHERE tenant_id = 't01' AND subject_ref = 'Enterprise:t01'`).Scan(&within100m); err != nil {
		t.Fatalf("ST_DWithin: %v", err)
	}
	if !within100m {
		t.Error("ST_DWithin missed a point 30m away")
	}

	if _, err := tx.Exec(ctx,
		`SELECT * FROM cypher('onto_graph', $$ CREATE (:T01Probe {entity_id: 't01', instance_rev: 1}) $$) AS (a agtype)`); err != nil {
		t.Fatalf("cypher CREATE: %v", err)
	}

	// This AGE build has no ->> operator on agtype, so the property is
	// selected inside cypher and cast to text at the SQL boundary.
	var revText string
	if err := tx.QueryRow(ctx,
		`SELECT rev::text
		   FROM cypher('onto_graph', $$ MATCH (v:T01Probe {entity_id: 't01'}) RETURN v.instance_rev $$) AS (rev agtype)`).Scan(&revText); err != nil {
		t.Fatalf("cypher MATCH: %v", err)
	}
	rev, err := strconv.ParseInt(revText, 10, 64)
	if err != nil {
		t.Fatalf("parse cypher instance_rev %q: %v", revText, err)
	}
	if rev != 1 {
		t.Errorf("vertex instance_rev = %d, want 1", rev)
	}
}

// TestStaleRevisionCasIsRejected is the T01 negative gate at the SQL layer:
// replaying a ref update with a stale revision must update zero rows.
func TestStaleRevisionCasIsRejected(t *testing.T) {
	ctx := context.Background()
	dsn := testDSN(t)
	if err := Migrate(ctx, dsn); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool, err := Open(ctx, dsn)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer pool.Close()

	const scope, ref = "t01-cas", "channel/cas-probe"
	if _, err := pool.Exec(ctx, `DELETE FROM semantic_refs WHERE scope = $1 AND ref_name = $2`, scope, ref); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM semantic_refs WHERE scope = $1 AND ref_name = $2`, scope, ref)
	})

	if _, err := pool.Exec(ctx,
		`INSERT INTO semantic_refs (scope, ref_name, target_id, revision, updated_by)
		 VALUES ($1, $2, 'release@1', 1, 'human:test')`, scope, ref); err != nil {
		t.Fatalf("seed ref: %v", err)
	}

	advance := func(expected int64) int64 {
		tag, err := pool.Exec(ctx,
			`UPDATE semantic_refs SET revision = revision + 1, target_id = 'release@2', updated_by = 'human:test', updated_at = NOW()
			  WHERE scope = $1 AND ref_name = $2 AND revision = $3`, scope, ref, expected)
		if err != nil {
			t.Fatalf("cas update: %v", err)
		}
		return tag.RowsAffected()
	}

	if rows := advance(1); rows != 1 {
		t.Fatalf("first advance affected %d rows, want 1", rows)
	}
	if rows := advance(1); rows != 0 {
		t.Fatalf("stale revision replay affected %d rows, want 0", rows)
	}
	if rows := advance(2); rows != 1 {
		t.Fatalf("second advance affected %d rows, want 1", rows)
	}
}
