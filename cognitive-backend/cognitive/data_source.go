package cognitive

import (
	"context"
	"fmt"

	"dintal.io/ontology/schema"
)

// DataSourceService 数据源注册表服务 — B-01/B-02 端点数据。
//
// 聚合 BindingStore 的 source_binding_def 和本体 BoundSources 为 "可选数据源列表"，
// 供建模工具的 "创建实体" 流程使用。
type DataSourceService struct {
	snapshot    SnapshotProvider
	store       BindingStore
	schemaCache DataSourceSchemaCache
}

// DataSourceSchemaCache 数据源字段 schema 缓存接口。
// Phase 1: 由管理员注册时录入字段列表，缓存到 DB。
type DataSourceSchemaCache interface {
	GetSchema(ctx context.Context, sourceKey string) (*DataSourceSchema, error)
	PutSchema(ctx context.Context, sourceKey string, s *DataSourceSchema) error
}

// DataSourceSummary B-01 数据源概览。
type DataSourceSummary struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	ProviderType string `json:"provider_type"`
	FieldCount   int    `json:"field_count"`
	Status       string `json:"status"`
}

// DataSourceListResponse B-01 响应。
type DataSourceListResponse struct {
	Sources []DataSourceSummary `json:"sources"`
	Total   int                 `json:"total"`
}

// DataSourceField B-02 字段定义。
type DataSourceField struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	FullType    string   `json:"full_type"`
	Nullable    bool     `json:"nullable"`
	Constraints []string `json:"constraints"`
	SourcePath  string   `json:"source_path"`
}

// DataSourceSchema B-02 缓存对象。
type DataSourceSchema struct {
	SourceKey    string            `json:"source_key"`
	SourceName   string            `json:"source_name"`
	ProviderType string            `json:"provider_type"`
	TableName    string            `json:"table_name"`
	Fields       []DataSourceField `json:"fields"`
}

func NewDataSourceService(snapshot SnapshotProvider, store BindingStore, cache DataSourceSchemaCache) *DataSourceService {
	return &DataSourceService{snapshot: snapshot, store: store, schemaCache: cache}
}

// ListDataSources B-01: 返回全部已注册数据源。
// 聚合来源：所有 EntityType 的 BoundSources + BindingStore 运行时写回的 binding。
func (s *DataSourceService) ListDataSources(ctx context.Context) (*DataSourceListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("data_source: ontology snapshot is nil")
	}

	seen := make(map[string]*DataSourceSummary)

	// 从本体 BoundSources 收集
	for _, et := range model.EntityTypes {
		for _, bs := range et.BoundSources {
			if _, ok := seen[bs.Key]; ok {
				continue
			}
			seen[bs.Key] = &DataSourceSummary{
				Key:          bs.Key,
				Name:         bs.Key,
				ProviderType: providerTypeLabel(bs.ProviderType),
				FieldCount:   len(bs.FieldMap),
				Status:       "active",
			}
		}
	}

	// 从 BindingStore 补充运行时写入的 binding
	for etName := range model.EntityTypes {
		bindings, err := s.store.ListBindings(ctx, etName)
		if err != nil {
			continue
		}
		for _, b := range bindings {
			if _, ok := seen[b.Key]; ok {
				// 更新 field_count 取更大值
				if len(b.FieldMap) > seen[b.Key].FieldCount {
					seen[b.Key].FieldCount = len(b.FieldMap)
				}
				continue
			}
			seen[b.Key] = &DataSourceSummary{
				Key:          b.Key,
				Name:         b.Key,
				ProviderType: providerTypeLabel(b.ProviderType),
				FieldCount:   len(b.FieldMap),
				Status:       "active",
			}
		}
	}

	// 如果有 schema cache，用缓存的 field_count 覆盖（更准确）
	if s.schemaCache != nil {
		for key, summary := range seen {
			cached, err := s.schemaCache.GetSchema(ctx, key)
			if err == nil && cached != nil {
				summary.FieldCount = len(cached.Fields)
				if cached.SourceName != "" {
					summary.Name = cached.SourceName
				}
			}
			seen[key] = summary
		}
	}

	sources := make([]DataSourceSummary, 0, len(seen))
	for _, ds := range seen {
		sources = append(sources, *ds)
	}

	return &DataSourceListResponse{Sources: sources, Total: len(sources)}, nil
}

// GetDataSourceSchema B-02: 返回数据源的字段 schema（从缓存读）。
func (s *DataSourceService) GetDataSourceSchema(ctx context.Context, sourceKey string) (*DataSourceSchema, error) {
	if s.schemaCache == nil {
		return nil, fmt.Errorf("data_source: schema cache not configured")
	}

	cached, err := s.schemaCache.GetSchema(ctx, sourceKey)
	if err != nil {
		return nil, err
	}
	if cached != nil {
		return cached, nil
	}

	// 缓存未命中：从本体 BoundSources 的 field_map 生成基本 schema
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("data_source: source %q not found", sourceKey)
	}

	var binding *schema.SourceBindingDef
	for _, et := range model.EntityTypes {
		for i := range et.BoundSources {
			if et.BoundSources[i].Key == sourceKey {
				binding = &et.BoundSources[i]
				break
			}
		}
		if binding != nil {
			break
		}
	}

	if binding == nil {
		return nil, fmt.Errorf("data_source: source %q not found", sourceKey)
	}

	// 从 field_map 反推字段列表（基本信息，无 full_type/constraints）
	fields := make([]DataSourceField, 0, len(binding.FieldMap))
	for srcField := range binding.FieldMap {
		fields = append(fields, DataSourceField{
			Name:        srcField,
			Type:        "unknown",
			FullType:    "unknown",
			Nullable:    true,
			Constraints: []string{},
			SourcePath:  sourceKey + "." + srcField,
		})
	}

	result := &DataSourceSchema{
		SourceKey:    sourceKey,
		SourceName:   sourceKey,
		ProviderType: providerTypeLabel(binding.ProviderType),
		TableName:    "",
		Fields:       fields,
	}

	// 写入缓存供后续使用
	_ = s.schemaCache.PutSchema(ctx, sourceKey, result)

	return result, nil
}

func providerTypeLabel(pt string) string {
	switch pt {
	case schema.ProviderExpert:
		return "expert · 手动录入"
	default:
		return "system · 自动同步"
	}
}

// --- 内存实现 Schema Cache ---

// MemSchemaCache 内存 schema 缓存实现（开发/测试用）。
type MemSchemaCache struct {
	data map[string]*DataSourceSchema
}

func NewMemSchemaCache() *MemSchemaCache {
	return &MemSchemaCache{data: make(map[string]*DataSourceSchema)}
}

func (m *MemSchemaCache) GetSchema(_ context.Context, sourceKey string) (*DataSourceSchema, error) {
	return m.data[sourceKey], nil
}

func (m *MemSchemaCache) PutSchema(_ context.Context, sourceKey string, s *DataSourceSchema) error {
	m.data[sourceKey] = s
	return nil
}
