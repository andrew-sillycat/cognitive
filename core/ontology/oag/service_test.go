package oag

import (
	"context"
	"testing"

	"dintal.io/ontology/internal/memstore"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

func TestDefaultScopeOnlyReturnsVerifiedObjects(t *testing.T) {
	store := memstore.NewRegistryStore()
	_ = store.Put(context.Background(), &registry.Entity{ID: "company:verified", EntityType: "Company", TenantID: "tenant-1", Props: map[string]any{"name": "BYD"}, LifecycleState: registry.LifecycleActive})
	_ = store.Put(context.Background(), &registry.Entity{ID: "company:unverified", EntityType: "Company", TenantID: "tenant-1", Props: map[string]any{"name": "Draft"}, LifecycleState: registry.LifecycleExperimental})

	service := NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Company": {}}}, store, store)
	result, err := service.Query(context.Background(), QueryRequest{
		QueryType: QueryObjectSearch,
		Target:    Target{EntityTypes: []string{"Company"}},
		Query:     Query{Text: ""},
		Constraints: Constraints{
			TenantID:        "tenant-1",
			PermissionScope: ScopeAgentDefault,
			Limit:           20,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Objects) != 1 || result.Objects[0].ObjectID != "company:verified" {
		t.Fatalf("expected only verified object, got %#v", result.Objects)
	}
}

func TestReviewerCanQueryUnverifiedObjects(t *testing.T) {
	store := memstore.NewRegistryStore()
	_ = store.Put(context.Background(), &registry.Entity{ID: "company:unverified", EntityType: "Company", TenantID: "tenant-1", Props: map[string]any{"name": "Draft"}, LifecycleState: registry.LifecycleExperimental})

	service := NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Company": {}}}, store, store)
	result, err := service.Query(context.Background(), QueryRequest{
		QueryType: QueryReviewQuery,
		Target:    Target{EntityTypes: []string{"Company"}},
		Constraints: Constraints{
			TenantID:        "tenant-1",
			PermissionScope: ScopeReviewer,
			LifecycleStates: []registry.LifecycleState{registry.LifecycleExperimental},
			Limit:           20,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Objects) != 1 || result.Objects[0].LifecycleState != registry.LifecycleExperimental {
		t.Fatalf("expected unverified review object, got %#v", result.Objects)
	}
}

func TestUnknownQueryTypeReturnsStructuredError(t *testing.T) {
	store := memstore.NewRegistryStore()
	service := NewService(&schema.OntologyModel{}, store, store)
	_, err := service.Query(context.Background(), QueryRequest{QueryType: "missing"})
	if queryErr, ok := err.(*QueryError); !ok || queryErr.Code != ErrInvalidQueryType {
		t.Fatalf("expected invalid_query_type, got %#v", err)
	}
}

func TestInvalidFederationConstraintReturnsStructuredError(t *testing.T) {
	store := memstore.NewRegistryStore()
	service := NewService(&schema.OntologyModel{}, store, store)
	_, err := service.Query(context.Background(), QueryRequest{
		QueryType:   QueryObjectSearch,
		Constraints: Constraints{PartialResultPolicy: "best_effortish"},
	})
	if queryErr, ok := err.(*QueryError); !ok || queryErr.Code != ErrInvalidConstraint {
		t.Fatalf("expected invalid_constraint, got %#v", err)
	}
}

func TestRelationLookupReturnsRelations(t *testing.T) {
	store := memstore.NewRegistryStore()
	_ = store.PutRelation(context.Background(), &registry.RelationInstance{
		ID:             registry.ComputeRelationID("supplier_of", "company:a", "company:b"),
		TenantID:       "tenant-1",
		RelationType:   "supplier_of",
		FromEntityID:   "company:a",
		ToEntityID:     "company:b",
		RunID:          "",
		LifecycleState: registry.LifecycleActive,
		ProvenanceRefs: []int64{1},
	})

	service := NewService(&schema.OntologyModel{}, store, store)
	result, err := service.Query(context.Background(), QueryRequest{
		QueryType: QueryRelationLookup,
		Target: Target{
			ObjectIDs:     []string{"company:a"},
			RelationTypes: []string{"supplier_of"},
		},
		Constraints: Constraints{TenantID: "tenant-1", PermissionScope: ScopeAgentDefault, Limit: 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Relations) != 1 || len(result.Relations[0].ProvenanceRefs) != 1 {
		t.Fatalf("expected relation with provenance refs, got %#v", result.Relations)
	}
}

func TestObjectLookupHonorsIDsWhenEntityTypeIsAlsoProvided(t *testing.T) {
	store := memstore.NewRegistryStore()
	for _, entity := range []*registry.Entity{
		{ID: "company:a", EntityType: "Company", Props: map[string]any{"name": "A"}, LifecycleState: registry.LifecycleActive},
		{ID: "company:b", EntityType: "Company", Props: map[string]any{"name": "B"}, LifecycleState: registry.LifecycleActive},
	} {
		if err := store.Put(context.Background(), entity); err != nil {
			t.Fatal(err)
		}
	}
	service := NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Company": {}}}, store, store)
	result, err := service.Query(context.Background(), QueryRequest{
		QueryType: QueryObjectLookup,
		Target:    Target{ObjectIDs: []string{"company:a"}, EntityTypes: []string{"Company"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Objects) != 1 || result.Objects[0].ObjectID != "company:a" {
		t.Fatalf("lookup returned %#v", result.Objects)
	}
	if got := result.Objects[0].Features["name"].Value; got != "A" {
		t.Fatalf("default object view omitted rich feature values: %#v", result.Objects[0])
	}
}
