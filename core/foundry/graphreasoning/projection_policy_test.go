package graphreasoning

import (
	"database/sql"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestGraphExclusionsBeforeLimit(t *testing.T) {
	ctx := t.Context()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := supabase.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	model := industrialModel(false)
	model.EntityTypes["WorkTicket"] = schema.EntityTypeDef{ObjectKind: schema.ObjectKindOperational}
	model.EntityTypes["Dict"] = schema.EntityTypeDef{ObjectKind: schema.ObjectKindDict}
	model.Relations = append(model.Relations, schema.RelationDef{Type: "hidden", Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionNone}}})
	_, err = db.ExecContext(ctx, `INSERT INTO entity(id,entity_type,tenant_id,identity_fields,props)
        VALUES ('op','WorkTicket','a','{}','{}'),('code','Dict','a','{}','{}'),('a','Industry','a','{}','{}'),('b','Industry','a','{}','{}');
        INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,review_state)
        VALUES ('01','a','op','contributes_to','a','approved'),('02','a','a','hidden','b','approved'),
        ('03','a','b','contributes_to','code','approved'),('04','a','a','contributes_to','b','approved')`)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := sqlutil.Wrap(db).BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	nodes, err := readNodes(ctx, tx, "a", model, nil, true)
	if err != nil || len(nodes) != 2 || nodes["a"].ID != "a" || nodes["b"].ID != "b" {
		t.Fatalf("nodes=%v err=%v", nodes, err)
	}
	edges, err := readEdges(ctx, tx, "a", model, nil, false, time.Now(), 1)
	if err != nil || len(edges) != 1 || edges[0].ID != "04" {
		t.Fatalf("edges=%v err=%v", edges, err)
	}
	g := graph{nodes: nodes, edges: edges}
	if err := g.projectTopology(ctx); err != nil {
		t.Fatal(err)
	}
	if len(g.edges) != 1 || g.edges[0].ID != "04" {
		t.Fatalf("native edges=%v", g.edges)
	}
}
