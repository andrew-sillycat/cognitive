package gateway

import (
	"context"
	"database/sql"
	"errors"

	"dintal.io/ontology/registry"
)

// RegistryGatewayAdapter 把 ontology RegistryStore 适配为 GatewayStore 接口。
type RegistryGatewayAdapter struct {
	store RegistryRW
}

// RegistryRW 是 GatewayStore 需要的底层读写能力（由 pgstore.RegistryStore / sqlitestore.RegistryStore 满足）。
type RegistryRW interface {
	Get(ctx context.Context, id string) (*registry.Entity, error)
	Put(ctx context.Context, entity *registry.Entity) error
	Delete(ctx context.Context, id string) error
	PutRelation(ctx context.Context, rel *registry.RelationInstance) error
}

func NewRegistryGatewayAdapter(store RegistryRW) *RegistryGatewayAdapter {
	return &RegistryGatewayAdapter{store: store}
}

func (a *RegistryGatewayAdapter) GetEntity(ctx context.Context, id string) (*registry.Entity, error) {
	entity, err := a.store.Get(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return entity, err
}

func (a *RegistryGatewayAdapter) UpsertEntity(ctx context.Context, entity *registry.Entity) error {
	return a.store.Put(ctx, entity)
}

func (a *RegistryGatewayAdapter) DeleteEntity(ctx context.Context, id string) error {
	return a.store.Delete(ctx, id)
}

func (a *RegistryGatewayAdapter) UpsertRelation(ctx context.Context, rel *registry.RelationInstance) error {
	return a.store.PutRelation(ctx, rel)
}

// PutIfSeq never falls back to a read followed by an unconditional write.
func (a *RegistryGatewayAdapter) PutIfSeq(ctx context.Context, e *registry.Entity, seq int64) (bool, error) {
	store, ok := a.store.(conditionalEntityWriter)
	if !ok {
		return false, errors.New("registry does not support conditional writes")
	}
	return store.PutIfSeq(ctx, e, seq)
}
