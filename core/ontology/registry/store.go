package registry

import "context"

// EntityFilter 实体查询过滤条件
type EntityFilter struct {
	AfterID        *string // Exclusive cursor in ascending ID order.
	EntityType     string
	TenantID       string
	LifecycleState *LifecycleState
	Limit          int
	Offset         int
}

// RegistryStore 实体存储接口 — 具体实现由消费方注入
type RegistryStore interface {
	Get(ctx context.Context, id string) (*Entity, error)
	Put(ctx context.Context, entity *Entity) error
	FindByIdentity(ctx context.Context, entityType string, identity map[string]any) (*Entity, error)
	Query(ctx context.Context, filter EntityFilter) ([]*Entity, error)
	Delete(ctx context.Context, id string) error
}

type RelationStore interface {
	GetRelation(ctx context.Context, id string) (*RelationInstance, error)
	PutRelation(ctx context.Context, relation *RelationInstance) error
	QueryRelations(ctx context.Context, filter RelationFilter) ([]*RelationInstance, error)
}
