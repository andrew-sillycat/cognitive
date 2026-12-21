package query_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/exact"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlite"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestMain(m *testing.M) { os.Exit(testsupabase.Run(m)) }

func TestSnapshotObjectSet(t *testing.T) {
	t.Run("supabase", func(t *testing.T) {
		raw, err := testsupabase.Open(t, "snapshot")
		if err != nil {
			t.Fatal(err)
		}
		testObjectSet(t, sqlutil.Wrap(raw), query.NewSnapshot)
	})
	t.Run("sqlite", func(t *testing.T) {
		db, err := sqlite.Open(t.Context(), t.TempDir()+"/本地 #?.sqlite3")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		testObjectSet(t, db, query.NewSQLiteSnapshot)
	})
}

func testObjectSet(t *testing.T, db query.SQLReader, open func(query.SQLReader, query.SnapshotInput) (*query.Snapshot, error)) {
	t.Helper()
	ctx := t.Context()
	hop := query.Traversal{RelationType: "refers", Direction: "outgoing", TargetType: "Entry"}
	input := query.SnapshotInput{Scope: "case-a", At: time.Now(), Catalog: query.Catalog{
		"Subject": {Links: []query.Traversal{hop}},
		"Entry":   {Fields: map[string]string{"party": "string", "amount": "number"}, Units: map[string]string{"amount": "money_fen"}},
	}, Objects: []query.SnapshotObject{{ID: "root", Type: "Subject"}}}
	for i := 0; i < 213; i++ {
		id := fmt.Sprintf("e%03d", i)
		props := map[string]any{"party": id, "secret": "private"}
		if i != 2 {
			props["amount"] = int64(i + 1)
		}
		if i == 0 {
			props["amount"] = int64(9007199254740993)
		}
		input.Objects = append(input.Objects, query.SnapshotObject{ID: id, Type: "Entry", Props: props})
		input.Links = append(input.Links, query.SnapshotLink{Type: "refers", From: "root", To: id})
	}
	s, err := open(db, input)
	if err != nil {
		t.Fatal(err)
	}
	input.Objects[1].Props["amount"] = int64(9)
	q := query.ObjectSet{EntityType: "Subject", Traversals: []query.Traversal{hop}, GroupBy: "party", Metric: "amount"}
	if _, err = s.Execute(ctx, &q); !errors.Is(err, query.ErrGroups) {
		t.Fatal(err)
	}
	all, err := s.All(ctx, &q)
	if err != nil || all.Total != 213 || len(all.Entities) != 213 || len(all.Groups) != 213 || all.Groups[0].Exact.Sum != "9007199254740993" || all.Groups[2].Exact != nil {
		t.Fatal("all", err)
	}
	first := all.Entities[0]["properties"].(map[string]any)
	if first["amount"] != "9007199254740993" || first["secret"] != nil {
		t.Fatal(first)
	}
	q.GroupBy = ""
	q.Operation = "intersection"
	q.Other = &query.ObjectSet{EntityType: "Entry", Filters: []query.Filter{{Property: "party", Operator: "in", Value: []any{"e000", "e001", "e002"}}}}
	q.Limit = 1
	res, err := s.Execute(ctx, &q)
	if err != nil || res.Total != 3 || len(res.Entities) != 1 || res.Groups[0].Exact.Count != 2 || res.Groups[0].Exact.Sum != "9007199254740995" || res.Groups[0].Exact.Avg != "9007199254740995/2" {
		t.Fatal(res, err)
	}
	if _, err = s.All(ctx, &q); !errors.Is(err, query.ErrInvalid) {
		t.Fatal(err)
	}
	if n, err := s.Count(ctx, &q); n != 3 || err != nil {
		t.Fatal(n, err)
	}
	q.IDs = []string{}
	if n, err := s.Count(ctx, &q); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	q.Projection = []string{"secret"}
	if _, err = s.Execute(ctx, &q); !errors.Is(err, query.ErrInvalid) {
		t.Fatal(err)
	}
	input.Objects[1].Props["amount"] = int64(math.MaxInt64)
	s, err = open(db, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.All(ctx, &query.ObjectSet{EntityType: "Entry", Metric: "amount"}); !errors.Is(err, exact.ErrOverflow) {
		t.Fatal(err)
	}
	// The middle addition overflows int64, but the final sum is in range.
	// JSON filters must not coerce the key through a 53-bit float.
	numeric := query.SnapshotInput{Scope: "case-b", At: input.At, Catalog: query.Catalog{
		"Item": {Fields: map[string]string{"checked": "boolean", "note": "string", "金额-分": "number"}, Units: map[string]string{"金额-分": "money_fen"}},
	}}
	for i, v := range []int64{math.MaxInt64, 1, -1} {
		numeric.Objects = append(numeric.Objects, query.SnapshotObject{ID: fmt.Sprint(i), Type: "Item", Props: map[string]any{"checked": true, "note": "乙方's ?合同", "金额-分": v}})
	}
	s, err = open(db, numeric)
	if err != nil {
		t.Fatal(err)
	}
	set := &query.ObjectSet{EntityType: "Item", GroupBy: "checked", Metric: "金额-分", Filters: []query.Filter{
		{Property: "note", Operator: "contains", Value: "'s ?"},
		{Property: "checked", Operator: "eq", Value: true},
	}}
	res, err = s.All(ctx, set)
	if err != nil || len(res.Groups) != 1 || res.Groups[0].Key != true || res.Groups[0].Exact == nil || res.Groups[0].Exact.Sum != "9223372036854775807" {
		t.Fatal("signed total", res, err)
	}
	set.Filters = append(set.Filters, query.Filter{Property: "金额-分", Operator: "eq", Value: json.Number("9223372036854775807")})
	if n, err := s.Count(ctx, set); n != 1 || err != nil {
		t.Fatal("exact filter", n, err)
	}
	input.Objects = nil
	if _, err = open(db, input); !errors.Is(err, query.ErrInvalid) {
		t.Fatal("dangling links", err)
	}
	input.Links = nil
	s, err = open(db, input)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.Count(ctx, &query.ObjectSet{EntityType: "Entry"}); n != 0 || err != nil {
		t.Fatal(n, err)
	}
}
