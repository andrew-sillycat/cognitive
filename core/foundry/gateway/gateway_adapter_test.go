package gateway

import (
	"context"
	"database/sql"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type recordingGatewayStore struct {
	relations map[string]*registry.RelationInstance
}

func (s *recordingGatewayStore) GetEntity(context.Context, string) (*registry.Entity, error) {
	return nil, nil
}
func (s *recordingGatewayStore) UpsertEntity(context.Context, *registry.Entity) error { return nil }
func (s *recordingGatewayStore) DeleteEntity(context.Context, string) error           { return nil }
func (s *recordingGatewayStore) UpsertRelation(_ context.Context, rel *registry.RelationInstance) error {
	if s.relations == nil {
		s.relations = make(map[string]*registry.RelationInstance)
	}
	s.relations[rel.ID] = rel
	return nil
}

func TestObjectGatewayCreateRelation_UsesScopedIdentityProps(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				IdentityFields: []string{"credit_code"},
				Properties:     map[string]schema.PropertyDef{"credit_code": {Type: "string", Required: true}},
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:          "consolidation",
				SourceEntity:  "Organization",
				TargetEntity:  "Organization",
				Cardinality:   "1:N",
				IdentityProps: []string{"period"},
				Properties: []schema.RelationPropDef{
					{Name: "period", Type: "string", Required: true},
				},
			},
		},
	}
	store := &recordingGatewayStore{}
	gw := NewObjectGateway(snapshot.NewLive(model), store)
	ctx := context.Background()

	res2024, err := gw.CreateRelation(ctx, RelationWriteRequest{
		RelationType: "consolidation",
		TenantID:     "t1",
		FromEntityID: "org_parent",
		ToEntityID:   "org_child",
		Properties:   map[string]any{"period": "2024"},
	})
	if err != nil {
		t.Fatalf("CreateRelation 2024: %v", err)
	}
	res2025, err := gw.CreateRelation(ctx, RelationWriteRequest{
		RelationType: "consolidation",
		TenantID:     "t1",
		FromEntityID: "org_parent",
		ToEntityID:   "org_child",
		Properties:   map[string]any{"period": "2025"},
	})
	if err != nil {
		t.Fatalf("CreateRelation 2025: %v", err)
	}
	if res2024.RelationID == res2025.RelationID || len(store.relations) != 2 {
		t.Fatalf("expected 2 distinct scoped edges in gateway store, got ids=(%s, %s), count=%d",
			res2024.RelationID, res2025.RelationID, len(store.relations))
	}
}

type noRowsRegistryRW struct{}

func (noRowsRegistryRW) Get(context.Context, string) (*registry.Entity, error) {
	return nil, sql.ErrNoRows
}
func (noRowsRegistryRW) Put(context.Context, *registry.Entity) error { return nil }
func (noRowsRegistryRW) Delete(context.Context, string) error        { return nil }
func (noRowsRegistryRW) PutRelation(context.Context, *registry.RelationInstance) error {
	return nil
}

func TestRegistryGatewayAdapterNormalizesMissingEntity(t *testing.T) {
	entity, err := NewRegistryGatewayAdapter(noRowsRegistryRW{}).GetEntity(context.Background(), "missing")
	if err != nil || entity != nil {
		t.Fatalf("missing registry entity must become nil, nil: entity=%#v err=%v", entity, err)
	}
}
