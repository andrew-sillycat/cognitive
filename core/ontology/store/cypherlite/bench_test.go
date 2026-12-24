package cypherlite

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkCypherLiteBatchProjectionAndMatch(b *testing.B) {
	const arcs = 256
	const nodes = 128
	var patterns []string
	params := map[string]any{"__query_start_ms__": int64(0)}
	for n := 1; n <= nodes; n++ {
		patterns = append(patterns, fmt.Sprintf("(v%d:Object {idx:%d})", n, n))
	}
	for i := 0; i < arcs; i++ {
		u := (i % nodes) + 1
		v := ((i*5 + 1) % nodes) + 1
		fkey := fmt.Sprintf("f%d", i)
		params[fkey] = int64(1500000000 + i)
		patterns = append(patterns, fmt.Sprintf("(v%d)-[:ARC {amount_fen: $%s}]->(v%d)", u, fkey, v))
	}
	createStmt := "CREATE " + strings.Join(patterns, ",")
	dir := b.TempDir()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db, err := OpenProjection(filepath.Join(dir, fmt.Sprintf("proj-%d.cyl", i)))
		if err != nil {
			b.Fatal(err)
		}
		if err := db.BeginImport(); err != nil {
			db.Close()
			b.Fatal(err)
		}
		if _, _, err := db.Exec(createStmt, params); err != nil {
			db.Close()
			b.Fatal(err)
		}
		if err := db.CommitImport(); err != nil {
			db.Close()
			b.Fatal(err)
		}
		rows, _, err := db.Exec("MATCH (a)-[r:ARC]->(b) RETURN a.idx AS src, b.idx AS dst, r.amount_fen AS fen", nil)
		_ = db.Close()
		if err != nil || len(rows) != arcs {
			b.Fatalf("expected %d readback arcs, got %d (%v)", arcs, len(rows), err)
		}
	}
}
