package oag

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/internal/memstore"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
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
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if err = supabase.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	store := supabase.NewRegistryStore(db)
	id := registry.ComputeRelationID("supplier_of", "company:a", "company:b")
	src := &provenance.Provenance{EntityID: id, Origin: provenance.Origin{SourceID: "contracts", RawItemID: "supplier-file", EvidenceLocator: "page 1"}}
	if err = supabase.NewProvenanceStore(db).Record(t.Context(), src); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"company:a", "company:b"} {
		if err := store.Put(context.Background(), &registry.Entity{ID: id, TenantID: "tenant-1", EntityType: "Company", LifecycleState: registry.LifecycleActive}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.PutRelation(context.Background(), &registry.RelationInstance{ReviewState: registry.ReviewApproved,
		ID:             registry.ComputeRelationID("supplier_of", "company:a", "company:b"),
		TenantID:       "tenant-1",
		RelationType:   "supplier_of",
		FromEntityID:   "company:a",
		ToEntityID:     "company:b",
		RunID:          "",
		LifecycleState: registry.LifecycleActive,
		ProvenanceRefs: []int64{src.ID},
	}); err != nil {
		t.Fatal(err)
	}
	service := NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Company": {}}, Relations: []schema.RelationDef{{Type: "supplier_of", SourceEntity: "Company", TargetEntity: "Company"}}}, store, store)
	req := QueryRequest{
		QueryType: QueryRelationLookup,
		Output:    Output{IncludeEvidence: true},
		Target: Target{
			ObjectIDs:     []string{"company:a"},
			RelationTypes: []string{"supplier_of"},
		},
		Constraints: Constraints{TenantID: "tenant-1", PermissionScope: ScopeAgentDefault, Limit: 20},
	}
	result, err := service.Query(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Relations) != 1 || len(result.Relations[0].ProvenanceRefs) != 1 {
		t.Fatalf("expected relation with provenance refs, got %#v", result.Relations)
	}

	t.Run("complete export uses only the expected edges and their evidence", func(t *testing.T) {
		graph, err := registrySource(store, store, service.ontology, req)
		if err != nil {
			t.Fatal(err)
		}
		graph.catalog = GraphCatalog(service.ontology, graph.tenant, nil)
		sel := query.RelationSelection{At: time.Now(), Direction: "out", ObjectIDs: req.Target.ObjectIDs, RelationTypes: req.Target.RelationTypes}
		want := map[string]bool{id: true}
		links, err := ReadCompleteLinks(t.Context(), graph, sel, want)
		if err != nil || len(links) != 1 || len(links[0].Evidence) != 1 || links[0].Evidence[0].DocumentID != "supplier-file" {
			t.Fatalf("export: %v %v", links, err)
		}
		reject := func(expected map[string]bool) {
			t.Helper()
			got, err := ReadCompleteLinks(t.Context(), graph, sel, expected)
			var qe *QueryError
			if got != nil || !errors.As(err, &qe) || qe.Code != ErrIncompleteSnapshot {
				t.Fatalf("partial export: %v %v", got, err)
			}
		}
		reject(map[string]bool{})
		reject(map[string]bool{"other": true})
		reject(map[string]bool{id: true, "other": true})
		if _, err = db.ExecContext(t.Context(), "UPDATE entity_relation SET provenance_refs='[]' WHERE tenant_id=$1 AND relation_id=$2", graph.tenant, id); err != nil {
			t.Fatal(err)
		}
		reject(want)
	})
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
