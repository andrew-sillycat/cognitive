package objectset

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func checkValidityAndAmounts(t *testing.T, db *sql.DB) {
	ctx := t.Context()
	model := &schema.OntologyModel{Domain: "demo", EntityTypes: map[string]schema.EntityTypeDef{
		"Owner": {}, "Firm": {Properties: map[string]schema.PropertyDef{"balance": {Type: "money_fen"}, "ratio": {Type: "rate_bps"}, "region": {Type: "string"}}},
	}, Relations: []schema.RelationDef{{Type: "owns", SourceEntity: "Owner", TargetEntity: "Firm"}}}
	svc, err := New(ctx, db, snapshot.Static{Model: model})
	if err != nil {
		t.Fatal(err)
	}
	exec := func(q string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO entity(id,tenant_id,entity_type,lifecycle_state,identity_fields,props) VALUES
        ('holder','t','Owner','active','{}','{}'),
        ('first','t','Firm','active','{}','{"region":"A","balance":9007199254740993,"ratio":3333}'),
        ('second','t','Firm','active','{}','{"region":"A","balance":2,"ratio":3334}'),
        ('third','t','Firm','active','{}','{"region":"A"}'),
        ('other','x','Firm','active','{}','{"region":"A","balance":999}')`)
	exec(`INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,to_entity_id,relation_type,lifecycle_state,review_state,effective_from,effective_to) VALUES
        ('r1','t','holder','first','owns','active','approved','2025-01-01T00:00:00.000000Z','2025-01-02T00:00:00.000001Z'),
        ('r2','t','holder','second','owns','active','approved','2025-01-02T00:00:00.000001Z','2025-02-01T00:00:00.000000Z'),
        ('r3','t','holder','third','owns','active','pending','2025-01-01T00:00:00.000000Z',NULL),
        ('r4','x','holder','third','owns','active','approved','2024-12-01T00:00:00.000000Z',NULL)`)
	reader := svc.Reader(Scope{"t", "org", "u", "t"})
	members := query.ObjectSet{EntityType: "Owner", Traversals: []query.Traversal{{RelationType: "owns", Direction: "outgoing", TargetType: "Firm"}}}
	boundary := time.Date(2025, 1, 2, 0, 0, 0, 1000, time.UTC)
	for _, tc := range []struct {
		at   time.Time
		want string
	}{
		{boundary.Add(-time.Microsecond), "first"}, {boundary, "second"}, {boundary.AddDate(0, 1, 0), ""},
	} {
		reader.AsOf = tc.at
		r, err := reader.Execute(ctx, &members)
		if err != nil {
			t.Fatal(err)
		}
		expect := 0
		if tc.want != "" {
			expect = 1
		}
		if r.Total != expect || expect == 1 && r.Entities[0]["primaryKey"] != tc.want {
			t.Fatalf("at %v got %+v", tc.at, r)
		}
		if n, err := reader.Count(ctx, &members); err != nil || n != expect {
			t.Fatal(n, err)
		}
		sub, args, err := reader.Membership(&members, "t", "Firm")
		if err != nil {
			t.Fatal(err)
		}
		var n int
		if err = reader.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM ("+sub+") AS members", args...).Scan(&n); err != nil || n != expect {
			t.Fatal(n, err)
		}
	}
	s := query.ObjectSet{EntityType: "Firm", GroupBy: "region", Metric: "balance", Limit: 1}
	r, err := reader.Execute(ctx, &s)
	if err != nil || r.Total != 3 || len(r.Groups) != 1 || r.Groups[0].Exact == nil {
		t.Fatal(r, err)
	}
	g := r.Groups[0]
	if g.Sum != nil || g.Exact.Sum != "9007199254740995" || g.Exact.Count != 2 || g.Exact.Avg != "9007199254740995/2" || g.Exact.Unit != "money_fen" {
		t.Fatal(g.Exact)
	}
	if got := r.Entities[0]["properties"].(map[string]any)["balance"]; got != "9007199254740993" {
		t.Fatal(got)
	}
	s.Metric = "ratio"
	r, err = reader.Execute(ctx, &s)
	if err != nil || r.Groups[0].Exact.Sum != "6667" || r.Groups[0].Exact.Avg != "6667/2" || *r.Groups[0].Sum != 6667 {
		t.Fatal(r, err)
	}
	s.Metric = "balance"
	s.IDs = []string{"third"}
	if r, err = reader.Execute(ctx, &s); err != nil || r.Groups[0].Sum != nil || r.Groups[0].Exact != nil {
		t.Fatal(r, err)
	}
	exec(`INSERT INTO entity(id,tenant_id,entity_type,lifecycle_state,identity_fields,props) VALUES ('invalid','t','Firm','active','{}','{"region":"A","balance":2.5}')`)
	s.IDs = nil
	if _, err = reader.Execute(ctx, &s); !errors.Is(err, query.ErrInvalid) {
		t.Fatalf("fractional minor units accepted: %v", err)
	}
	exec(`UPDATE entity SET props='{"region":"A","balance":9223372036854775807}' WHERE id='invalid'`)
	if r, err = reader.Execute(ctx, &s); err == nil || r != nil {
		t.Fatalf("overflow: %+v %v", r, err)
	}
}
