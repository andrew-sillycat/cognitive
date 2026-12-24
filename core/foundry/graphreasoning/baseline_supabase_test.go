package graphreasoning

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestSupabaseBaseline(t *testing.T) {
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := supabase.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	t.Run("commit order", func(t *testing.T) { checkCommitOrder(t, db) })
	checkBaseline(t, db, supabase.NewRegistryStore(db))
}

func checkCommitOrder(t *testing.T, db *sql.DB) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := db.ExecContext(ctx, `CREATE TABLE sequence_probe (seq BIGSERIAL PRIMARY KEY); ALTER SEQUENCE sequence_probe_seq_seq RESTART WITH 101`)
	must(err)
	a, err := db.BeginTx(ctx, nil)
	must(err)
	defer a.Rollback()
	var first, second int64
	must(a.QueryRowContext(ctx, "INSERT INTO sequence_probe DEFAULT VALUES RETURNING seq").Scan(&first))
	must(db.QueryRowContext(ctx, "INSERT INTO sequence_probe DEFAULT VALUES RETURNING seq").Scan(&second))
	count := func(want int) {
		t.Helper()
		var before, after int
		must(db.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE seq <= $1), count(*) FILTER (WHERE seq > $1) FROM sequence_probe`, second).Scan(&before, &after))
		if first != 101 || second != 102 || before != want || after != 0 {
			t.Fatalf("allocation %d,%d watermark counts %d,%d", first, second, before, after)
		}
	}
	count(1)
	must(a.Commit())
	count(2)
	// The migrated ledger serializes increments only within one tenant.
	_, err = db.ExecContext(ctx, `INSERT INTO action_watermark(tenant_id,tx_seq) VALUES ('a',1),('b',1)`)
	must(err)
	writer, err := db.BeginTx(ctx, nil)
	must(err)
	defer writer.Rollback()
	const inc = "UPDATE action_watermark SET tx_seq=tx_seq+1 WHERE tenant_id='a' RETURNING tx_seq"
	var n int
	must(writer.QueryRowContext(ctx, inc).Scan(&n))
	other, err := db.BeginTx(ctx, nil)
	must(err)
	defer other.Rollback()
	_, err = other.ExecContext(ctx, "UPDATE action_watermark SET tx_seq=tx_seq+1 WHERE tenant_id='b'")
	must(err)
	_, err = other.ExecContext(ctx, "SELECT * FROM action_watermark WHERE tenant_id='a' FOR UPDATE NOWAIT")
	if err == nil || !strings.Contains(err.Error(), "55P03") {
		t.Fatalf("same tenant did not wait: %v", err)
	}
	must(other.Rollback())
	must(writer.Rollback())
	must(db.QueryRowContext(ctx, inc).Scan(&n))
	if n != 2 {
		t.Fatalf("rollback advanced counter to %d", n)
	}
}
