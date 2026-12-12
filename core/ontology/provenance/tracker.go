package provenance

import "context"

// Tracker 溯源追踪接口
type Tracker interface {
	Record(ctx context.Context, p *Provenance) error
	RecordMutation(ctx context.Context, m *Mutation) error
	GetByEntity(ctx context.Context, entityID string) ([]*Provenance, error)
	GetByProperty(ctx context.Context, entityID, propertyName string) (*Provenance, error)
	ListMutations(ctx context.Context, provenanceID int64) ([]*Mutation, error)
}
