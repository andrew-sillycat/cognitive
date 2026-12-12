package main

import (
	"context"
	"database/sql"

	"dintal.io/harvest/aip/intent"
	"dintal.io/ontology/store/vecstore"
)

// vecCacheAdapter 把 ontology vecstore.Store 适配为 intent.VectorCache。
// 两边 VecItem 类型不同(ontology 用 VecKind 类型,intent 用 string),adapter 做转换。
type vecCacheAdapter struct {
	store vecstore.Store
}

// newSemanticVecCache 按存储后端构造向量缓存。sqlite/postgres 各自实现,nil = 禁用缓存。
// 返回 *vecCacheAdapter(同时实现 intent.VectorCache 和 Migrate)。
func newSemanticVecCache(storeKind string, db *sql.DB) *vecCacheAdapter {
	var s vecstore.Store
	switch storeKind {
	case "sqlite":
		s = vecstore.NewSQLiteStore(db)
	case "postgres", "postgresql":
		s = vecstore.NewPostgresStore(db)
	default:
		return nil
	}
	return &vecCacheAdapter{store: s}
}

// Migrate 透传给底层 store(若实现了 Migrate)。
func (a *vecCacheAdapter) Migrate(ctx context.Context) error {
	type migrater interface{ Migrate(context.Context) error }
	if m, ok := a.store.(migrater); ok {
		return m.Migrate(ctx)
	}
	return nil
}

func (a *vecCacheAdapter) LoadByModel(ctx context.Context, modelVersion string) ([]intent.VecItem, error) {
	items, err := a.store.LoadByModel(ctx, modelVersion)
	if err != nil {
		return nil, err
	}
	out := make([]intent.VecItem, 0, len(items))
	for _, it := range items {
		out = append(out, intent.VecItem{
			Kind: string(it.Kind),
			Key:  it.Key,
			Text: it.Text,
			Vec:  it.Vec,
		})
	}
	return out, nil
}

func (a *vecCacheAdapter) PutVectors(ctx context.Context, modelVersion string, items []intent.VecItem) error {
	out := make([]vecstore.VecItem, 0, len(items))
	for _, it := range items {
		out = append(out, vecstore.VecItem{
			Kind: vecstore.VecKind(it.Kind),
			Key:  it.Key,
			Text: it.Text,
			Vec:  it.Vec,
		})
	}
	return a.store.PutVectors(ctx, modelVersion, out)
}
