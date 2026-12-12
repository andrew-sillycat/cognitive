package entityworkbench

import (
	"context"
	"fmt"
)

// CognitionOverlay 认知卡片轻量覆盖（PATCH 端点持久化）。
// 不修改本体模型本身，只覆盖展示层属性（description、display_order、业务命名 alias、本体补充 synonyms）。
// alias/synonyms 是"本体补充"层：source=ontology, locked=false，可编辑；
// 治理源带出的同义词不进 overlay，投影时只读合并（source=governance, locked=true）。
type CognitionOverlay struct {
	Key          string   `json:"key"`
	Description  *string  `json:"description,omitempty"`
	DisplayOrder *int     `json:"display_order,omitempty"`
	Alias        *string  `json:"alias,omitempty"`
	Synonyms     []string `json:"synonyms,omitempty"`
}

// CognitionOverlayStore 认知覆盖持久化接口。Phase 1 可用内存实现。
type CognitionOverlayStore interface {
	GetOverlays(ctx context.Context, entityType string) (map[string]*CognitionOverlay, error)
	UpsertOverlay(ctx context.Context, entityType string, o *CognitionOverlay) error
}

// EntityTypeOverlay 保存对象类型级轻量覆盖。
type EntityTypeOverlay struct {
	EntityType string   `json:"entity_type"`
	Synonyms   []string `json:"synonyms,omitempty"`
}

// EntityTypeOverlayStore 对象类型覆盖持久化接口。
type EntityTypeOverlayStore interface {
	GetEntityTypeOverlay(ctx context.Context, entityType string) (*EntityTypeOverlay, error)
	UpsertEntityTypeOverlay(ctx context.Context, overlay *EntityTypeOverlay) error
}

// CognitionProposal 新增认知提案（待 DA 审批）。
type CognitionProposal struct {
	Key              string            `json:"key"`
	Label            string            `json:"label"`
	Type             string            `json:"type"`
	Level            string            `json:"level"`
	Description      string            `json:"description"`
	IsIdentityField  bool              `json:"is_identity_field"`
	SourceMappingKey string            `json:"source_mapping_key,omitempty"`
	IdentityMap      map[string]string `json:"identity_map,omitempty"`
	FieldMap         map[string]string `json:"field_map,omitempty"`
}

// CognitionProposalStore 认知提案持久化接口。Phase 1 可用内存实现。
type CognitionProposalStore interface {
	Create(ctx context.Context, entityType string, p *CognitionProposal) (approvalID string, err error)
}

// MemOverlayStore 内存实现 — 开发/测试用。
type MemOverlayStore struct {
	data map[string]map[string]*CognitionOverlay // entityType → key → overlay
}

func NewMemOverlayStore() *MemOverlayStore {
	return &MemOverlayStore{data: make(map[string]map[string]*CognitionOverlay)}
}

func (m *MemOverlayStore) GetOverlays(_ context.Context, entityType string) (map[string]*CognitionOverlay, error) {
	if m.data[entityType] == nil {
		return map[string]*CognitionOverlay{}, nil
	}
	return m.data[entityType], nil
}

func (m *MemOverlayStore) UpsertOverlay(_ context.Context, entityType string, o *CognitionOverlay) error {
	if m.data[entityType] == nil {
		m.data[entityType] = make(map[string]*CognitionOverlay)
	}
	m.data[entityType][o.Key] = o
	return nil
}

// MemEntityTypeOverlayStore 内存实现 — 开发/测试用。
type MemEntityTypeOverlayStore struct {
	data map[string]*EntityTypeOverlay
}

func NewMemEntityTypeOverlayStore() *MemEntityTypeOverlayStore {
	return &MemEntityTypeOverlayStore{data: make(map[string]*EntityTypeOverlay)}
}

func (m *MemEntityTypeOverlayStore) GetEntityTypeOverlay(_ context.Context, entityType string) (*EntityTypeOverlay, error) {
	return m.data[entityType], nil
}

func (m *MemEntityTypeOverlayStore) UpsertEntityTypeOverlay(_ context.Context, overlay *EntityTypeOverlay) error {
	if overlay == nil {
		return nil
	}
	m.data[overlay.EntityType] = overlay
	return nil
}

// MemProposalStore 内存实现 — 开发/测试用。
type MemProposalStore struct {
	seq int
}

func NewMemProposalStore() *MemProposalStore {
	return &MemProposalStore{}
}

func (m *MemProposalStore) Create(_ context.Context, _ string, _ *CognitionProposal) (string, error) {
	m.seq++
	return fmt.Sprintf("approval-mem-%03d", m.seq), nil
}
