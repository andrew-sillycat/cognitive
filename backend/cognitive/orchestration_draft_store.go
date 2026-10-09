package cognitive

import (
	"context"
	"fmt"
	"sync"
	"time"

	"dintal.io/ontology/schema"
)

// OrchestrationDraft 编排定义草稿 — 独立于 pack 的只读 orchestrations.yaml。
// 导入/编辑存草稿（不动 pack），发布才走 ChangeProposal 写回。
type OrchestrationDraft struct {
	ID                  string                  `json:"id"`
	BaseOrchestrationID string                  `json:"base_orchestration_id,omitempty"` // 派生自哪个 pack 编排（新建则空）
	Spec                schema.OrchestrationDef `json:"spec"`                            // 编辑中的完整定义
	Status              string                  `json:"status"`                          // draft / published
	UpdatedBy           string                  `json:"updated_by,omitempty"`
	UpdatedAt           string                  `json:"updated_at"`
}

// 草稿状态常量。
const (
	OrchestrationDraftStatusDraft     = "draft"
	OrchestrationDraftStatusPublished = "published"
)

// OrchestrationDraftStore 草稿持久化接口。Phase 2 用内存实现；生产换 MySQL（接口不变）。
type OrchestrationDraftStore interface {
	Get(ctx context.Context, id string) (*OrchestrationDraft, error)
	List(ctx context.Context) ([]*OrchestrationDraft, error)
	Upsert(ctx context.Context, d *OrchestrationDraft) error
	Delete(ctx context.Context, id string) error
}

// MemOrchestrationDraftStore 内存实现 — 开发/测试用（重启丢失，生产换 MySQL）。
type MemOrchestrationDraftStore struct {
	mu   sync.RWMutex
	data map[string]*OrchestrationDraft
	seq  int
}

func NewMemOrchestrationDraftStore() *MemOrchestrationDraftStore {
	return &MemOrchestrationDraftStore{data: make(map[string]*OrchestrationDraft)}
}

func (m *MemOrchestrationDraftStore) Get(_ context.Context, id string) (*OrchestrationDraft, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data[id], nil
}

func (m *MemOrchestrationDraftStore) List(_ context.Context) ([]*OrchestrationDraft, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*OrchestrationDraft, 0, len(m.data))
	for _, d := range m.data {
		out = append(out, d)
	}
	return out, nil
}

func (m *MemOrchestrationDraftStore) Upsert(_ context.Context, d *OrchestrationDraft) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if d.ID == "" {
		m.seq++
		d.ID = fmt.Sprintf("draft-orch-%03d", m.seq)
	}
	if d.Status == "" {
		d.Status = OrchestrationDraftStatusDraft
	}
	d.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	m.data[d.ID] = d
	return nil
}

func (m *MemOrchestrationDraftStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, id)
	return nil
}
