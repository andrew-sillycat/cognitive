package oag

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/internal/memstore"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type fakeFeatureResolver struct {
	result   *FeatureResolveResult
	err      error
	requests []FeatureResolveRequest
}

func (r *fakeFeatureResolver) Resolve(_ context.Context, request FeatureResolveRequest) (*FeatureResolveResult, error) {
	r.requests = append(r.requests, request)
	return r.result, r.err
}

func federatedTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0",
		Domain:  "telemetry",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {
				IdentityFields: []string{"id"},
				Features: map[string]schema.FeatureDef{
					"id":    {Type: "string", Required: true},
					"score": {Type: "number"},
					"temperature": {
						Type: "number", Modality: schema.ModalityTimeSeries,
						Carrier: schema.CarrierQuery, BindingRef: "sensor-temperature",
						Temporality: schema.TemporalityDef{Mode: schema.TemporalEventStream},
					},
				},
			},
		},
		StorageBindings: []schema.StorageBindingDef{{
			Ref: "sensor-temperature", EntityType: "Sensor", Feature: "temperature",
			ConnectorRef: "connector.telemetry", Freshness: "5m", Consistency: schema.ConsistencySnapshot,
		}},
	}
}

func federatedTestStore(t *testing.T) *memstore.RegistryStore {
	t.Helper()
	store := memstore.NewRegistryStore()
	for _, entity := range []*registry.Entity{
		{
			ID: "sensor:one", EntityType: "Sensor", TenantID: "tenant-a", LifecycleState: registry.LifecycleActive,
			InlineValues: map[string]registry.FeatureValue{"id": {Value: "one"}, "score": {Value: 9}},
			FeatureRefs:  map[string][]registry.FeatureRef{"temperature": {{BindingRef: "sensor-temperature", Ref: "series:one"}}},
		},
		{
			ID: "sensor:two", EntityType: "Sensor", TenantID: "tenant-a", LifecycleState: registry.LifecycleActive,
			InlineValues: map[string]registry.FeatureValue{"id": {Value: "two"}, "score": {Value: 10.5}},
		},
	} {
		if err := store.Put(context.Background(), entity); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

func TestBuildQueryPlanRejectsUnknownFeatureSelectionAndFilter(t *testing.T) {
	store := federatedTestStore(t)
	service := NewService(federatedTestModel(), store, store)

	for _, request := range []QueryRequest{
		{QueryType: QueryObjectSearch, Target: Target{EntityTypes: []string{"Sensor"}, FeaturePaths: []string{"missing"}}},
		{QueryType: QueryObjectSearch, Target: Target{EntityTypes: []string{"Sensor"}}, Query: Query{Filters: map[string]any{"missing__gte": 1}}},
	} {
		_, err := service.BuildQueryPlan(context.Background(), request)
		queryErr, ok := err.(*QueryError)
		if !ok || queryErr.Code != ErrInvalidFeature {
			t.Fatalf("expected invalid_feature for %#v, got %v", request, err)
		}
	}
}

func TestBuildQueryPlanOrdersRegistryBeforeBindingsPerEntity(t *testing.T) {
	model := federatedTestModel()
	model.EntityTypes["Camera"] = schema.EntityTypeDef{Features: map[string]schema.FeatureDef{
		"image": {Type: "asset_set", Carrier: schema.CarrierRef, BindingRef: "camera-image"},
	}}
	model.StorageBindings = append(model.StorageBindings, schema.StorageBindingDef{
		Ref: "camera-image", EntityType: "Camera", Feature: "image", ConnectorRef: "connector.objects",
	})
	store := memstore.NewRegistryStore()
	service := NewService(model, store, store)

	plan, err := service.BuildQueryPlan(context.Background(), QueryRequest{
		QueryType: QueryObjectSearch,
		Target: Target{
			EntityTypes:  []string{"Sensor", "Camera"},
			FeaturePaths: []string{"Camera.image", "Sensor.temperature"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"registry:Camera", "binding:Camera:image", "registry:Sensor", "binding:Sensor:temperature"}
	if len(plan.Steps) != len(want) {
		t.Fatalf("steps = %#v, want %v", plan.Steps, want)
	}
	for index, id := range want {
		if plan.Steps[index].ID != id {
			t.Fatalf("step %d = %q, want %q; plan=%#v", index, plan.Steps[index].ID, id, plan.Steps)
		}
	}
}

func TestFederatedQueryHydratesAndFiltersNumericValues(t *testing.T) {
	store := federatedTestStore(t)
	service := NewService(federatedTestModel(), store, store)
	resolver := &fakeFeatureResolver{result: &FeatureResolveResult{Values: map[string]registry.FeatureValue{
		"sensor:one": {Value: "9.5"},
		"sensor:two": {Value: "10.5"},
	}}}
	service.RegisterFeatureResolver("connector.telemetry", resolver)

	result, err := service.Query(context.Background(), QueryRequest{
		QueryType:   QueryObjectSearch,
		Target:      Target{EntityTypes: []string{"Sensor"}, FeaturePaths: []string{"temperature"}},
		Query:       Query{Filters: map[string]any{"temperature__gte": 10}},
		Constraints: Constraints{TenantID: "tenant-a", Limit: 20},
		Output:      Output{IncludeQueryPlan: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Objects) != 1 || result.Objects[0].ObjectID != "sensor:two" {
		t.Fatalf("numeric federated filter returned %#v", result.Objects)
	}
	if got := result.Objects[0].Features["temperature"].Value; got != "10.5" {
		t.Fatalf("resolved feature = %#v", got)
	}
	if result.QueryPlan == nil || len(result.QueryPlan.Steps) != 2 {
		t.Fatalf("query plan was not exposed: %#v", result.QueryPlan)
	}
	if len(resolver.requests) != 1 || resolver.requests[0].Step.Freshness != "5m" {
		t.Fatalf("resolver request did not inherit binding policy: %#v", resolver.requests)
	}
}

func TestInlineNumericFilterDoesNotCompareLexicographically(t *testing.T) {
	store := federatedTestStore(t)
	service := NewService(federatedTestModel(), store, store)

	result, err := service.Query(context.Background(), QueryRequest{
		QueryType:   QueryObjectSearch,
		Target:      Target{EntityTypes: []string{"Sensor"}, FeaturePaths: []string{"score"}},
		Query:       Query{Filters: map[string]any{"score__gte": 10}},
		Constraints: Constraints{TenantID: "tenant-a", Limit: 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Objects) != 1 || result.Objects[0].ObjectID != "sensor:two" {
		t.Fatalf("inline numeric filter returned %#v", result.Objects)
	}
}

func TestMissingResolverReturnsPartialOrRequiresComplete(t *testing.T) {
	store := federatedTestStore(t)
	service := NewService(federatedTestModel(), store, store)
	request := QueryRequest{
		QueryType:   QueryObjectLookup,
		Target:      Target{ObjectIDs: []string{"sensor:one"}, FeaturePaths: []string{"temperature"}},
		Constraints: Constraints{TenantID: "tenant-a"},
	}

	result, err := service.Query(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Partial || len(result.Objects) != 1 || !result.Objects[0].Partial || len(result.Objects[0].FeatureRefs["temperature"]) != 1 {
		t.Fatalf("expected partial reference-only object, got %#v", result)
	}
	if len(result.Warnings) != 1 || result.Warnings[0].Code != "feature_resolver_unavailable" {
		t.Fatalf("expected resolver warning, got %#v", result.Warnings)
	}

	request.Constraints.PartialResultPolicy = PartialRequireComplete
	_, err = service.Query(context.Background(), request)
	var queryErr *QueryError
	if !errors.As(err, &queryErr) || queryErr.Code != ErrResolverUnavailable {
		t.Fatalf("require_complete should fail with resolver_unavailable, got %v", err)
	}
}

func TestExternalFilterCandidateWindowHonorsCompletenessPolicy(t *testing.T) {
	store := memstore.NewRegistryStore()
	values := make(map[string]registry.FeatureValue, 101)
	for index := 0; index < 101; index++ {
		id := fmt.Sprintf("sensor:%03d", index)
		if err := store.Put(context.Background(), &registry.Entity{
			ID: id, EntityType: "Sensor", TenantID: "tenant-a", LifecycleState: registry.LifecycleActive,
			InlineValues: map[string]registry.FeatureValue{"id": {Value: id}},
		}); err != nil {
			t.Fatal(err)
		}
		values[id] = registry.FeatureValue{Value: index}
	}
	service := NewService(federatedTestModel(), store, store)
	service.RegisterFeatureResolver("connector.telemetry", &fakeFeatureResolver{result: &FeatureResolveResult{Values: values}})
	request := QueryRequest{
		QueryType: QueryObjectSearch,
		Target:    Target{EntityTypes: []string{"Sensor"}},
		Query:     Query{Filters: map[string]any{"temperature__gte": 0}},
		Constraints: Constraints{
			TenantID: "tenant-a", Limit: 1,
		},
	}

	result, err := service.Query(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Partial || len(result.Warnings) != 1 || result.Warnings[0].Code != "federated_filter_candidate_window" {
		t.Fatalf("bounded query did not expose partial result: %#v", result)
	}

	request.Constraints.PartialResultPolicy = PartialRequireComplete
	_, err = service.Query(context.Background(), request)
	var queryErr *QueryError
	if !errors.As(err, &queryErr) || queryErr.Code != ErrLimitExceeded {
		t.Fatalf("require_complete should reject a truncated candidate window, got %v", err)
	}
}
