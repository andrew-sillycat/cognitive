package objectset

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/query"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/postgres"
	"dintal.io/ontology/store/sqlite"
)

func TestSets(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err = sqlite.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	checkSets(t, db)
}
func TestPostgresSets(t *testing.T) {
	dsn := os.Getenv("OSS_TEST_POSTGRES")
	if dsn == "" {
		t.Skip("isolated test database required")
	}
	db, err := postgres.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`CREATE TEMP TABLE entity(id TEXT PRIMARY KEY,tenant_id TEXT,entity_type TEXT,props JSONB,identity_fields JSONB,lifecycle_state TEXT);CREATE TEMP TABLE entity_relation(relation_id TEXT,tenant_id TEXT,from_entity_id TEXT,to_entity_id TEXT,relation_type TEXT,lifecycle_state TEXT,review_state TEXT); SET search_path TO pg_temp`); err != nil {
		t.Fatal(err)
	}
	checkSets(t, db)
	if os.Getenv("OSS_TEST_MILLION") == "1" {
		if _, err = db.Exec(`INSERT INTO entity(id,tenant_id,entity_type,props,lifecycle_state) SELECT 'm'||i,'scale','Firm',jsonb_build_object('amount',i),'active' FROM generate_series(1,1000000) AS i; ANALYZE entity`); err != nil {
			t.Fatal(err)
		}
		svc, err := New(t.Context(), db, snapshot.Static{Model: &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Firm": {Properties: map[string]schema.PropertyDef{"amount": {Type: "number"}}}}}})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		reader := svc.Reader(Scope{"scale", "org", "member", "scale"})
		set := query.ObjectSet{EntityType: "Firm", Limit: 1, Filters: []query.Filter{{Property: "amount", Operator: "gte", Value: 999991}}, Metric: "amount", Sort: []query.SortField{{Property: "amount", Direction: "desc"}}}
		r, err := reader.Execute(t.Context(), &set)
		if err != nil || r.Total != 10 || len(r.Entities) != 1 || r.Entities[0]["primaryKey"] != "m1000000" || *r.Groups[0].Sum != 9999955 {
			t.Fatal(r, err)
		}
		t.Log("1M selective query", time.Since(start))
		set.Filters = nil
		start = time.Now()
		r, err = reader.Execute(t.Context(), &set)
		if err != nil || r.Total != 1000000 || *r.Groups[0].Sum != 500000500000 {
			t.Fatal(r, err)
		}
		t.Log("1M sort and aggregate", time.Since(start))
	}
}
func checkSets(t *testing.T, db *sql.DB) {
	ctx := context.Background()
	m := &schema.OntologyModel{Domain: "demo", EntityTypes: map[string]schema.EntityTypeDef{"Firm": {Properties: map[string]schema.PropertyDef{"amount": {Type: "number"}, "city": {Type: "string"}}}, "Owner": {}}, Relations: []schema.RelationDef{{Type: "owns", SourceEntity: "Owner", TargetEntity: "Firm"}}}
	s, err := New(ctx, db, snapshot.Static{Model: m})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO entity(id,tenant_id,entity_type,props,lifecycle_state,identity_fields) VALUES ('a','t','Firm','{"amount":10,"city":"BJ","secret":1}','active','{}'),('b','t','Firm','{"amount":20,"city":"BJ"}','active','{}'),('c','t','Firm','{"amount":20,"city":"SH"}','active','{}'),('d','x','Firm','{"amount":999}','active','{}'),('e','t','Firm','{}','deprecated','{}'),('p','t','Owner','{}','active','{}')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,to_entity_id,relation_type,lifecycle_state,review_state) VALUES ('1','t','p','a','owns','active','approved'),('2','t','p','b','owns','active','pending'),('3','t','p','d','owns','active','approved')`)
	if err != nil {
		t.Fatal(err)
	}
	scope := Scope{"t", "org", "u", "t"}
	e := s.Reader(scope)
	run := func(set query.ObjectSet) *query.Result {
		t.Helper()
		r, err := e.Execute(ctx, &set)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	set := query.ObjectSet{EntityType: "Firm", Metric: "amount", GroupBy: "city", Sort: []query.SortField{{Property: "amount", Direction: "desc"}}, Offset: 1, Limit: 1}
	r := run(set)
	if r.Total != 3 || len(r.Entities) != 1 || r.Entities[0]["primaryKey"] != "c" || len(r.Groups) != 2 || *r.Groups[0].Sum != 30 || *r.Groups[0].Avg != 15 {
		t.Fatal(r)
	}
	set.Filters = []query.Filter{{Property: "amount", Operator: "gte", Value: 20}}
	set.Other = &query.ObjectSet{EntityType: "Firm", IDs: []string{"a", "b", "d", "e"}}
	for op, n := range map[string]int{"union": 3, "difference": 1, "intersection": 1} {
		set.Operation = op
		if r = run(set); r.Total != n {
			t.Fatal(op, r)
		}
	}
	set = query.ObjectSet{EntityType: "Owner", Traversals: []query.Traversal{{RelationType: "owns", Direction: "outgoing", TargetType: "Firm"}}}
	r = run(set)
	if r.Total != 1 || r.Entities[0]["primaryKey"] != "a" || r.Entities[0]["properties"].(map[string]any)["secret"] != nil {
		t.Fatal(r)
	}
	if run(query.ObjectSet{EntityType: "Firm", IDs: []string{}}).Total != 0 {
		t.Fatal("empty widened")
	}
	if _, err = e.Execute(ctx, &query.ObjectSet{EntityType: "Firm", Metric: "secret"}); !errors.Is(err, query.ErrInvalid) {
		t.Fatal(err)
	}
	back := query.ObjectSet{EntityType: "Firm", IDs: []string{"a"}, Traversals: []query.Traversal{{RelationType: "owns", Direction: "incoming", TargetType: "Owner"}, {RelationType: "owns", Direction: "outgoing", TargetType: "Firm", Filters: []query.Filter{{Property: "city", Operator: "contains", Value: "B"}}}}}
	if n, err := e.Count(ctx, &back); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if got := run(query.ObjectSet{EntityType: "Firm", Offset: 10, Metric: "amount"}); got.Total != 3 || len(got.Entities) != 0 || *got.Groups[0].Sum != 50 {
		t.Fatal(got)
	}
	a, err := s.Save(ctx, scope, Asset{Name: "set", Definition: set}, false)
	if err != nil {
		t.Fatal(err)
	}
	viewer := scope
	viewer.User = "reader"
	if _, err = s.Resolve(ctx, viewer, a.ID, 1); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	a.Shared = true
	next, err := s.Save(ctx, scope, a, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Save(ctx, scope, a, false); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if l, err := s.List(ctx, viewer, a.ID); err != nil || len(l) != 1 || l[0].Revision != 2 {
		t.Fatal(l, err)
	}
	if _, err = s.Save(ctx, viewer, next, false); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	next.Shared = false
	if next, err = s.Save(ctx, scope, next, false); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Resolve(ctx, viewer, a.ID, 2); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	if _, err = s.Save(ctx, scope, next, true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Resolve(ctx, scope, a.ID, 1); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("archived history visible", err)
	}
	if _, err = s.Save(ctx, scope, next, false); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("archived set revived", err)
	}
	bad := scope
	bad.DataTenant = "x"
	if _, err = s.Reader(bad).Execute(ctx, &set); !errors.Is(err, query.ErrInvalid) {
		t.Fatal("data scope mismatch", err)
	}
	for _, invalid := range []query.ObjectSet{
		{EntityType: "Firm", Operation: "intersection", Other: &query.ObjectSet{EntityType: "Owner"}},
		{EntityType: "Firm", Filters: []query.Filter{{Property: "city", Operator: "in", Value: []any{}}}},
		{EntityType: "Firm", Filters: []query.Filter{{Property: "amount", Operator: "eq", Value: "10"}}},
		{EntityType: "Firm", Sort: []query.SortField{{Property: "amount", Direction: "invalid"}}},
		{EntityType: "Firm", Traversals: []query.Traversal{{RelationType: "owns", Direction: "outgoing", TargetType: "Owner"}}},
	} {
		if _, err = e.Execute(ctx, &invalid); !errors.Is(err, query.ErrInvalid) {
			t.Fatal(invalid, err)
		}
	}
}
