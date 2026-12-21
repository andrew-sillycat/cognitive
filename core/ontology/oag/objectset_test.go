package oag_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestSearchLimitCountsMatchesAcrossRegistryPages(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := supabase.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := supabase.NewRegistryStore(db)
	for i := 0; i <= 105; i++ {
		id := fmt.Sprintf("%03d", i)
		tenant := "one"
		state := registry.LifecycleActive
		name := "other"
		if i < 2 || i >= 104 {
			name = "target"
		}
		if i == 0 {
			tenant = "two"
		}
		if i == 1 {
			state = registry.LifecycleDeprecated
		}
		if err := store.Put(ctx, &registry.Entity{ID: id, EntityType: "Company", TenantID: tenant, IdentityFields: map[string]any{"id": id}, Props: map[string]any{"name": name}, LifecycleState: state}); err != nil {
			t.Fatal(err)
		}
	}
	svc := oag.NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Company": {Properties: map[string]schema.PropertyDef{"name": {}}}}}, store, store)
	for _, q := range []oag.Query{{Filters: map[string]any{"name": "target"}}, {Text: "target"}} {
		r, err := svc.Query(ctx, oag.QueryRequest{QueryType: oag.QueryObjectSearch, Target: oag.Target{EntityTypes: []string{"Company"}}, Query: q, Constraints: oag.Constraints{TenantID: "one", Limit: 1}})
		if err != nil {
			t.Fatal(err)
		}
		if r.Partial || len(r.Objects) != 1 || r.Objects[0].ObjectID != "104" {
			t.Errorf("%+v: got %+v", q, r)
		}
	}
}

type budgetStore struct {
	registry.RegistryStore
	count int
}

func (s budgetStore) Query(_ context.Context, f registry.EntityFilter) ([]*registry.Entity, error) {
	start := 0
	if f.AfterID != nil {
		n, err := strconv.Atoi(*f.AfterID)
		if err != nil {
			return nil, err
		}
		start = n + 1
	}
	var rows []*registry.Entity
	for i := start; i < min(start+f.Limit, s.count); i++ {
		rows = append(rows, &registry.Entity{ID: fmt.Sprintf("%05d", i), EntityType: f.EntityType, TenantID: f.TenantID, LifecycleState: *f.LifecycleState, Props: map[string]any{"name": "other"}})
	}
	return rows, nil
}

func TestSearchBudgetCompleteness(t *testing.T) {
	model := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Company": {Properties: map[string]schema.PropertyDef{"name": {}}}}}
	req := oag.QueryRequest{QueryType: oag.QueryObjectSearch, Target: oag.Target{EntityTypes: []string{"Company"}}, Query: oag.Query{Text: "missing"}, Constraints: oag.Constraints{TenantID: "one", Limit: 1}}
	for _, count := range []int{10000, 10001} {
		svc := oag.NewService(model, budgetStore{count: count}, nil)
		r, err := svc.Query(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Objects) != 0 || r.Partial != (count > 10000) {
			t.Fatalf("count %d: %+v", count, r)
		}
		if r.Partial && (len(r.Warnings) != 1 || r.Warnings[0].Code != "object_set_scan_budget") {
			t.Fatalf("missing warning: %+v", r)
		}
		strict := req
		strict.Constraints.PartialResultPolicy = oag.PartialRequireComplete
		_, err = svc.Query(context.Background(), strict)
		var qe *oag.QueryError
		if (count == 10000 && err != nil) || (count > 10000 && (!errors.As(err, &qe) || qe.Code != oag.ErrLimitExceeded)) {
			t.Fatalf("count %d: %v", count, err)
		}
	}
}
