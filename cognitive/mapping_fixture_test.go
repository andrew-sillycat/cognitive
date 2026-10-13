package cognitive

import (
	"context"

	"dintal.io/ontology/schema"
)

// memMappingStore 保留给尚未迁移的 patch_cognition_test.go。
// 从原 cognitive/mapping_test.go 复制最小 fixture；与现 foundry/datasupply/mapping_test.go、
// foundry/governance/governance_projection_test.go 中的副本同源，方法语义保持一致，改动需同步。
type memMappingStore struct {
	data   map[string]map[string]*schema.SourceMappingDef // entityType -> key -> binding
	audits []string
}

func newMemStore() *memMappingStore {
	return &memMappingStore{data: map[string]map[string]*schema.SourceMappingDef{}}
}

func (m *memMappingStore) GetMapping(_ context.Context, et, key string) (*schema.SourceMappingDef, error) {
	if m.data[et] == nil {
		return nil, nil
	}
	return m.data[et][key], nil
}
func (m *memMappingStore) ListMappings(_ context.Context, et string) ([]*schema.SourceMappingDef, error) {
	var out []*schema.SourceMappingDef
	for _, b := range m.data[et] {
		out = append(out, b)
	}
	return out, nil
}
func (m *memMappingStore) UpsertMapping(_ context.Context, et, version, actor string, b *schema.SourceMappingDef) (bool, error) {
	if m.data[et] == nil {
		m.data[et] = map[string]*schema.SourceMappingDef{}
	}
	_, existed := m.data[et][b.Key]
	m.data[et][b.Key] = b
	m.audits = append(m.audits, actor+":"+version)
	return !existed, nil
}
func (m *memMappingStore) DeleteMapping(_ context.Context, et, version, actor, key string) (bool, error) {
	if m.data[et] == nil || m.data[et][key] == nil {
		return false, nil
	}
	delete(m.data[et], key)
	m.audits = append(m.audits, "del:"+actor)
	return true, nil
}
