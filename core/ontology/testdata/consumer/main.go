// A standalone host. No server, model repository or workspace is needed.
package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/action"
	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	_ "modernc.org/sqlite"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	db, err := sql.Open("sqlite", ":memory:")
	must(err)
	defer db.Close()
	ctx := context.Background()
	s, err := query.NewSQLiteSnapshot(db, query.SnapshotInput{
		Scope: "a", At: time.Now(), Catalog: query.Catalog{"Order": {}},
		Objects: []query.SnapshotObject{{ID: "1", Type: "Order"}},
	})
	must(err)
	n, err := s.Count(ctx, &query.ObjectSet{EntityType: "Order"})
	must(err)
	if n != 1 {
		panic("wrong object count")
	}
	m := &schema.OntologyModel{Version: "v1",
		EntityTypes: map[string]schema.EntityTypeDef{"Order": {Properties: map[string]schema.PropertyDef{
			"status": {Type: "string", Validation: &schema.ValidationDef{Enum: []string{"pending", "paid"}}},
		}}},
		Actions: []schema.ActionDef{{ID: "pay", TargetEntity: "Order", StateTransitions: []schema.ActionStateTransitionDef{
			{ObjectType: "Order", Property: "status", From: "pending", To: "paid"},
		}}},
		LogObjectTypes: []schema.LogObjectTypeDef{{ID: "payments", Version: "1", Kind: "state_transition",
			Source:  schema.LogSource{Namespace: "domain", ObjectType: "Order", Property: "status"},
			Capture: schema.LogCapture{OnChange: true}, ReadPolicy: "read"}},
	}
	guards, err := action.Compile(m, nil)
	must(err)
	logs, err := logobject.Compile(m)
	must(err)
	tx, err := db.BeginTx(ctx, nil)
	must(err)
	defer tx.Rollback()
	must(logobject.Migrate(ctx, tx, false))
	_, err = tx.ExecContext(ctx, "CREATE TABLE orders(id TEXT PRIMARY KEY,status TEXT,rev INTEGER)")
	must(err)
	_, err = tx.ExecContext(ctx, "INSERT INTO orders VALUES('1','pending',1)")
	must(err)
	scope := fact.Scope{Tenant: "shop", Namespace: "domain", ID: "root"}
	image := func() (fact.Surface, int64) {
		var state string
		var rev int64
		must(tx.QueryRowContext(ctx, "SELECT status,rev FROM orders WHERE id='1'").Scan(&state, &rev))
		s, err := fact.Freeze(scope, map[fact.Field]fact.Cell{{Type: "Order", ID: "1", Property: "status"}: {Value: state}})
		must(err)
		return s, rev
	}
	before, rev := image()
	in := action.Input{Scope: scope, Actor: "alice", ActorKind: "human", At: time.Now(), Authorized: true, ModelVersion: m.Version, ActionVersion: m.Version,
		Revision: rev, ExpectedRevision: 1, Before: before, Proposal: schema.ActionProposal{ID: "P", ActionRef: "pay", TargetRef: schema.ObjectRef{Type: "Order", ID: "1"}}}
	requireAllow := func(d schema.GuardDecision, err error) {
		must(err)
		if d.Decision != "allow" {
			panic(d.Reason)
		}
	}
	requireAllow(guards.Check(ctx, in))
	_, err = tx.ExecContext(ctx, "UPDATE orders SET status='paid',rev=rev+1 WHERE id='1' AND rev=?", rev)
	must(err)
	after, next := image()
	requireAllow(guards.Verify(ctx, in, action.Outcome{After: after}))
	c := logs.Begin(tx, logobject.Commit{Tenant: scope.Tenant, Ref: "C", Actor: in.Actor, At: in.At})
	must(c.Stage(next, before, after))
	must(c.Flush(ctx))
	must(tx.Commit())
	h, err := logobject.NewReader(db).ReadHistory(ctx, logs, logobject.Query{
		Tenant: scope.Tenant, Actor: in.Actor, Namespace: scope.Namespace, ScopeID: scope.ID, Type: "Order", ID: "1", LogType: "payments",
	}, func(r logobject.Resource) logobject.Access {
		return logobject.Access{Scope: r.Tenant == scope.Tenant && r.ScopeID == scope.ID, Instance: r.ID == "1", Property: r.Property == "status", Policy: r.Policy == "read"}
	})
	must(err)
	if len(h.Items) != 1 || h.Items[0].After != "paid" {
		panic("missing payment")
	}
}
