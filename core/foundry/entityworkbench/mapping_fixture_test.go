package entityworkbench

import (
	"context"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// memMappingStore 供迁移后的 patch_cognition_test.go 使用，保留完整 CRUD/audit 行为。
// 原 cognitive/mapping_test.go 的同源 fixture；legacy 副本已随最后消费者迁出而回收。
// 与 foundry/datasupply/mapping_test.go、foundry/governance/governance_projection_test.go 同源，CRUD/audit 语义改动需同步。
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
