package query_test

import (
	"errors"
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/exact"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestMain(m *testing.M) { os.Exit(testsupabase.Run(m)) }

func TestSnapshotObjectSet(t *testing.T) {
	ctx := t.Context()
	raw, err := testsupabase.Open(t, "snapshot")
	if err != nil {
		t.Fatal(err)
	}
	db := sqlutil.Wrap(raw)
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
	s, err := query.NewSnapshot(db, input)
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
	s, err = query.NewSnapshot(db, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.All(ctx, &query.ObjectSet{EntityType: "Entry", Metric: "amount"}); !errors.Is(err, exact.ErrOverflow) {
		t.Fatal(err)
	}
	input.Objects = nil
	if _, err = query.NewSnapshot(db, input); !errors.Is(err, query.ErrInvalid) {
		t.Fatal("dangling links", err)
	}
	input.Links = nil
	s, err = query.NewSnapshot(db, input)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.Count(ctx, &query.ObjectSet{EntityType: "Entry"}); n != 0 || err != nil {
		t.Fatal(n, err)
	}
}
