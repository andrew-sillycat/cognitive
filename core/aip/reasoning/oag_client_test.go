package reasoning

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type fakeOAGStore struct {
	entities map[string]*registry.Entity
}

func (s *fakeOAGStore) Get(_ context.Context, id string) (*registry.Entity, error) {
	return s.entities[id], nil
}
func (s *fakeOAGStore) Put(_ context.Context, entity *registry.Entity) error {
	s.entities[entity.ID] = entity
	return nil
}
func (s *fakeOAGStore) FindByIdentity(context.Context, string, map[string]any) (*registry.Entity, error) {
	return nil, nil
}
func (s *fakeOAGStore) Query(_ context.Context, filter registry.EntityFilter) ([]*registry.Entity, error) {
	var result []*registry.Entity
	for _, entity := range s.entities {
		if filter.EntityType != "" && entity.EntityType != filter.EntityType {
			continue
		}
		if filter.LifecycleState != nil && entity.LifecycleState != *filter.LifecycleState {
			continue
		}
		result = append(result, entity)
	}
	return result, nil
}
func (s *fakeOAGStore) Delete(context.Context, string) error { return nil }
func (s *fakeOAGStore) GetRelation(context.Context, string) (*registry.RelationInstance, error) {
	return nil, nil
}
func (s *fakeOAGStore) PutRelation(context.Context, *registry.RelationInstance) error { return nil }
func (s *fakeOAGStore) QueryRelations(context.Context, registry.RelationFilter) ([]*registry.RelationInstance, error) {
	return nil, nil
}

func TestServiceOAGClientCallsBusinessGraphQuery(t *testing.T) {
	store := &fakeOAGStore{entities: map[string]*registry.Entity{
		"company:byd": {ID: "company:byd", EntityType: "Company", Props: map[string]any{"name": "BYD"}, LifecycleState: registry.LifecycleActive},
	}}
	service := oag.NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Company": {}}}, store, store)
	client := ServiceOAGClient{Service: service}

	result, err := client.BusinessGraphQuery(context.Background(), oag.QueryRequest{QueryType: oag.QueryObjectSearch, Target: oag.Target{EntityTypes: []string{"Company"}}})
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(result.Objects) != 1 || result.Objects[0].ObjectID != "company:byd" {
		t.Fatalf("objects = %#v", result.Objects)
	}
}

func TestServiceOAGClientPropagatesOAGErrors(t *testing.T) {
	store := &fakeOAGStore{entities: map[string]*registry.Entity{}}
	client := ServiceOAGClient{Service: oag.NewService(&schema.OntologyModel{}, store, store)}
	_, err := client.BusinessGraphQuery(context.Background(), oag.QueryRequest{QueryType: oag.QueryType("bad")})
	if err == nil {
		t.Fatal("expected error")
	}
}
