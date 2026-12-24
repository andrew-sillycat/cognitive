package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type fakeOAGStore struct {
	entities  map[string]*registry.Entity
	relations map[string]*registry.RelationInstance
}

func newFakeOAGStore() *fakeOAGStore {
	return &fakeOAGStore{entities: map[string]*registry.Entity{}, relations: map[string]*registry.RelationInstance{}}
}

func (s *fakeOAGStore) Get(_ context.Context, id string) (*registry.Entity, error) {
	return s.entities[id], nil
}

func (s *fakeOAGStore) Put(_ context.Context, entity *registry.Entity) error {
	s.entities[entity.ID] = entity
	return nil
}

func (s *fakeOAGStore) FindByIdentity(_ context.Context, entityType string, identity map[string]any) (*registry.Entity, error) {
	return nil, nil
}

func (s *fakeOAGStore) Query(_ context.Context, filter registry.EntityFilter) ([]*registry.Entity, error) {
	var result []*registry.Entity
	for _, entity := range s.entities {
		if filter.EntityType != "" && entity.EntityType != filter.EntityType {
			continue
		}
		if filter.TenantID != "" && entity.TenantID != filter.TenantID {
			continue
		}
		if filter.LifecycleState != nil && entity.LifecycleState != *filter.LifecycleState {
			continue
		}
		result = append(result, entity)
	}
	return result, nil
}

func (s *fakeOAGStore) Delete(_ context.Context, id string) error {
	delete(s.entities, id)
	return nil
}

func (s *fakeOAGStore) GetRelation(_ context.Context, id string) (*registry.RelationInstance, error) {
	return s.relations[id], nil
}

func (s *fakeOAGStore) PutRelation(_ context.Context, relation *registry.RelationInstance) error {
	s.relations[relation.ID] = relation
	return nil
}

func (s *fakeOAGStore) QueryRelations(_ context.Context, filter registry.RelationFilter) ([]*registry.RelationInstance, error) {
	return nil, nil
}

func TestRegisterOAGToolsExecutesBusinessGraphQuery(t *testing.T) {
	store := newFakeOAGStore()
	_ = store.Put(context.Background(), &registry.Entity{ID: "company:byd", EntityType: "Company", TenantID: "tenant-1", Props: map[string]any{"name": "BYD"}, LifecycleState: registry.LifecycleActive})
	service := oag.NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Company": {}}}, store, store)

	reg := &fakeRegistry{}
	if err := RegisterOAGTools(reg, service); err != nil {
		t.Fatalf("register: %v", err)
	}
	tool := reg.tools["business_graph_query"]
	if tool == nil {
		t.Fatal("business_graph_query not registered")
	}
	out, err := tool.Execute(context.Background(), map[string]any{
		"query_type": "object_lookup",
		"target": map[string]any{
			"object_ids": []any{"company:byd"},
		},
		"constraints": map[string]any{
			"tenant_id":        "tenant-1",
			"permission_scope": "agent_default",
		},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(out, "company:byd") {
		t.Fatalf("expected object in output, got %s", out)
	}
}

func TestOAGToolRejectsMissingQueryType(t *testing.T) {
	store := newFakeOAGStore()
	service := oag.NewService(&schema.OntologyModel{}, store, store)
	reg := &fakeRegistry{}
	if err := RegisterOAGTools(reg, service); err != nil {
		t.Fatalf("register: %v", err)
	}
	_, err := reg.tools["business_graph_query"].Execute(context.Background(), map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "query_type") {
		t.Fatalf("expected query_type error, got %v", err)
	}
}
