package ports

import (
	"context"

	"dintal.io/harvest/foundry/datasupply/domain"
)

// DatasetQuery 列表查询条件（遵循分页规范）。
type DatasetQuery struct {
	DataSourceID string
	Kind         domain.DatasetKind
	Status       domain.DatasetStatus
	Page         int
	PageSize     int
}

// IDatasetRepository 数据集仓储端口。
// 实现经 ontology PostgreSQL/SQLite（守 CLAUDE.md：harvest 不直接操作 DB，经 store adapter）。
type IDatasetRepository interface {
	// Save 创建或更新一个 Dataset（按 ID upsert）。持久化前应通过 Validate。
	Save(ctx context.Context, ds *domain.Dataset) error
	// Get 按 ID 取，不存在返回 (nil, nil)。
	Get(ctx context.Context, id string) (*domain.Dataset, error)
	// List 按条件分页查询。
	List(ctx context.Context, q DatasetQuery) (items []*domain.Dataset, total int, err error)
}
