package query_test

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/exact"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlite"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func buildGuaranteeBenchmarkSnapshot(n int) (query.SnapshotInput, query.Traversal) {
	hop := query.Traversal{RelationType: "guarantees", Direction: "outgoing", TargetType: "Contract"}
	in := query.SnapshotInput{
		Scope: "bench-credit",
		At:    time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		Catalog: query.Catalog{
			"Organization": {
				Fields: map[string]string{"region": "string"},
				Links:  []query.Traversal{hop},
			},
			"Contract": {
				Fields: map[string]string{"beneficiary": "string", "status": "string", "amount_fen": "number"},
				Units:  map[string]string{"amount_fen": "money_fen"},
			},
		},
		Objects: []query.SnapshotObject{
			{ID: "ORG-ROOT", Type: "Organization", Props: map[string]any{"region": "nanjing"}},
		},
	}
	buckets := []string{"BANK-NJ", "BANK-JS", "BANK-SH", "BANK-SZ"}
	for i := 0; i < n; i++ {
		cid := fmt.Sprintf("GC-%04d", i)
		status := "confirmed"
		if i%10 == 0 {
			status = "terminated"
		}
		in.Objects = append(in.Objects, query.SnapshotObject{
			ID:   cid,
			Type: "Contract",
			Props: map[string]any{
				"beneficiary": buckets[i%len(buckets)],
				"status":      status,
				"amount_fen":  int64(9007199254740993) + int64(i%7) - 3,
			},
		})
		in.Links = append(in.Links, query.SnapshotLink{
			Type: "guarantees",
			From: "ORG-ROOT",
			To:   cid,
		})
	}
	return in, hop
}

func BenchmarkSQLiteSnapshotFilterAndExactSum(b *testing.B) {
	ctx := b.Context()
	db, err := sqlite.Open(ctx, filepath.Join(b.TempDir(), "bench.sqlite3"))
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	in, hop := buildGuaranteeBenchmarkSnapshot(1000)
	snap, err := query.NewSQLiteSnapshot(db, in)
	if err != nil {
		b.Fatal(err)
	}
	set := &query.ObjectSet{
		EntityType: "Organization",
		IDs:        []string{"ORG-ROOT"},
		Traversals: []query.Traversal{hop},
		Operation:  "intersection",
		Other: &query.ObjectSet{
			EntityType: "Contract",
			Filters:    []query.Filter{{Property: "status", Operator: "eq", Value: "confirmed"}},
		},
		GroupBy: "beneficiary",
		Metric:  "amount_fen",
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := snap.All(ctx, set)
		if err != nil || res.Total != 900 || len(res.Groups) != 4 {
			b.Fatalf("unexpected sqlite benchmark result: %+v %v", res, err)
		}
	}
}

func BenchmarkSupabaseSnapshotFilterAndExactSum(b *testing.B) {
	ctx := b.Context()
	raw, err := testsupabase.Open(b, "bench_snapshot")
	if err != nil {
		b.Fatal(err)
	}
	defer raw.Close()

	in, hop := buildGuaranteeBenchmarkSnapshot(1000)
	snap, err := query.NewSnapshot(sqlutil.Wrap(raw), in)
	if err != nil {
		b.Fatal(err)
	}
	set := &query.ObjectSet{
		EntityType: "Organization",
		IDs:        []string{"ORG-ROOT"},
		Traversals: []query.Traversal{hop},
		Operation:  "intersection",
		Other: &query.ObjectSet{
			EntityType: "Contract",
			Filters:    []query.Filter{{Property: "status", Operator: "eq", Value: "confirmed"}},
		},
		GroupBy: "beneficiary",
		Metric:  "amount_fen",
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := snap.All(ctx, set)
		if err != nil || res.Total != 900 || len(res.Groups) != 4 {
			b.Fatalf("unexpected supabase benchmark result: %+v %v", res, err)
		}
	}
}

func BenchmarkSnapshotMultiHopIntersection(b *testing.B) {
	ctx := b.Context()
	db, err := sqlite.Open(ctx, filepath.Join(b.TempDir(), "intersect.sqlite3"))
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	in, hop := buildGuaranteeBenchmarkSnapshot(800)
	snap, err := query.NewSQLiteSnapshot(db, in)
	if err != nil {
		b.Fatal(err)
	}
	set := &query.ObjectSet{
		EntityType: "Organization",
		IDs:        []string{"ORG-ROOT"},
		Traversals: []query.Traversal{hop},
		Operation:  "intersection",
		Other: &query.ObjectSet{
			EntityType: "Contract",
			Filters: []query.Filter{
				{Property: "beneficiary", Operator: "in", Value: []any{"BANK-NJ", "BANK-JS"}},
				{Property: "status", Operator: "eq", Value: "confirmed"},
			},
		},
		Limit: 50,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := snap.Execute(ctx, set)
		if err != nil || res.Total != 360 || len(res.Entities) != 50 {
			b.Fatalf("unexpected intersection result: %+v %v", res, err)
		}
	}
}

func BenchmarkExactInt64Accumulation(b *testing.B) {
	deltas := []int64{3150000000, -1250000000, 4500000000, -900000000, 1500500001, -1500500001}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var acc int64
		for step := 0; step < 256; step++ {
			next, err := exact.Add(acc, deltas[step%len(deltas)])
			if err != nil {
				b.Fatal(err)
			}
			acc = next
		}
		if acc == 0 {
			b.Fatal("unexpected zero sum")
		}
	}
}
