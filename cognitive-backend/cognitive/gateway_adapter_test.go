package cognitive

import (
	"context"
	"database/sql"
	"testing"

	"dintal.io/ontology/registry"
)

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
