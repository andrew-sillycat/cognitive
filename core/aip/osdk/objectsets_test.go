package osdk

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	scope "dintal.io/harvest/foundry/osdk"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestObjectSetApplicationScope(t *testing.T) {
	ctx := t.Context()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err = supabase.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"A": {Properties: map[string]schema.PropertyDef{"label": {}, "secret": {}}}, "B": {}}}
	store, err := scope.NewStore(ctx, db, snapshot.Static{Model: model}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	session := Session{Runtime: &Runtime{Store: store}, Cred: scope.Credential{Tenant: "org"}, ResolvedApplication: &scope.ResolvedApplication{App: scope.Application{Objects: []string{"A"}}, Catalog: scope.Catalog{Objects: []scope.Object{{Key: "A", Properties: []scope.Property{{Key: "label"}}}}}}}
	req := Request{Kind: "object_set", ObjectSet: &query.ObjectSet{EntityType: "A"}}
	if _, err = session.Call(ctx, req); err == nil {
		t.Fatal("missing permission")
	}
	session.Cred.Permissions = []string{"objects:read"}
	if _, err = session.Call(ctx, req); err != nil {
		t.Fatal(err)
	}
	for _, set := range []*query.ObjectSet{{EntityType: "B"}, {EntityType: "A", GroupBy: "secret"}, {EntityType: "A", Filters: []query.Filter{{Property: "secret", Operator: "eq", Value: "x"}}}, {EntityType: "A", Operation: "union", Other: &query.ObjectSet{EntityType: "B"}}} {
		req.ObjectSet = set
		if _, err = session.Call(ctx, req); err == nil {
			t.Fatal("scope widened", set)
		}
	}
}
