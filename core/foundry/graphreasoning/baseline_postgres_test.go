//go:build overlaypg

package graphreasoning

import (
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/ontology/store/postgres"
)

// No application DSN. Start a private cluster on a short, owner-only Unix socket.
func TestPostgresBaseline(t *testing.T) {
	root, err := os.MkdirTemp("/tmp", "cog-pg-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	raw, err := exec.Command("pg_config", "--bindir").Output()
	if err != nil {
		t.Fatal(err)
	}
	run := func(name string, args ...string) {
		t.Helper()
		cmd := exec.Command(filepath.Join(strings.TrimSpace(string(raw)), name), args...)
		cmd.Dir = root
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%s: %v %s", name, e, b)
		}
	}
	run("initdb", "-D", "data", "--no-locale", "-E", "UTF8", "-U", "overlay_test", "-A", "trust")
	run("pg_ctl", "-D", "data", "-w", "-l", "server.log", "-o", "-c listen_addresses='' -k "+root+" -p 54639", "start")
	defer run("pg_ctl", "-D", "data", "-m", "fast", "-w", "stop")
	db, err := postgres.Open(t.Context(), "host="+root+" port=54639 user=overlay_test dbname=postgres sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := postgres.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	t.Run("commit order", func(t *testing.T) { checkCommitOrder(t, db) })
	checkBaseline(t, db, postgres.NewRegistryStore(db))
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
	// Experiment with a transactional per-tenant counter. No production migration.
	_, err = db.ExecContext(ctx, `CREATE TABLE counter_probe(tenant TEXT PRIMARY KEY,n BIGINT); INSERT INTO counter_probe VALUES ('a',0),('b',0)`)
	must(err)
	writer, err := db.BeginTx(ctx, nil)
	must(err)
	defer writer.Rollback()
	const inc = "UPDATE counter_probe SET n=n+1 WHERE tenant='a' RETURNING n"
	var n int
	must(writer.QueryRowContext(ctx, inc).Scan(&n))
	other, err := db.BeginTx(ctx, nil)
	must(err)
	defer other.Rollback()
	_, err = other.ExecContext(ctx, "UPDATE counter_probe SET n=n+1 WHERE tenant='b'")
	must(err)
	_, err = other.ExecContext(ctx, "SELECT * FROM counter_probe WHERE tenant='a' FOR UPDATE NOWAIT")
	if err == nil || !strings.Contains(err.Error(), "55P03") {
		t.Fatalf("same tenant did not wait: %v", err)
	}
	must(other.Rollback())
	must(writer.Rollback())
	must(db.QueryRowContext(ctx, inc).Scan(&n))
	if n != 1 {
		t.Fatalf("rollback advanced counter to %d", n)
	}
}
