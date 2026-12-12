package factingestion

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// --- T-023 知识入图：IngestTask 模型 + 存储 ---
//
// IngestTask 是 S0-S5 入图流水线的领域任务，底层步进复用编排 run 基建。
// 元模型即入图之法：内容只能映射到 active 本体已声明的对象/关系；范围外进候审区。
//
// 本文件自 cognitive/ingest_store.go 迁入 foundry/factingestion（IngestTask 领域根）。

// IngestTask 入图任务。
type IngestTask struct {
	ID                string       `json:"id"`
	TenantID          string       `json:"tenant_id"`
	Name              string       `json:"name"`
	SourcePath        string       `json:"source_path"`
	Mode              string       `json:"mode"`   // simple / modeling
	Status            string       `json:"status"` // 见 IngestStatus 常量
	CurrentStep       string       `json:"current_step"`
	Progress          int          `json:"progress"` // 0-100
	Owner             string       `json:"owner,omitempty"`
	OntologyDomain    string       `json:"ontology_domain,omitempty"`
	OntologyVersion   string       `json:"ontology_version,omitempty"`
	TargetTypes       []string     `json:"target_types,omitempty"`       // S0 简单模式目标对象范围
	TargetRelations   []string     `json:"target_relations,omitempty"`   // S0 目标关系范围
	AdoptedCandidates []string     `json:"adopted_candidates,omitempty"` // modeling 模式采纳的候选模型
	Steps             []IngestStep `json:"steps"`
	BatchID           string       `json:"batch_id,omitempty"`
	Ingested          IngestCounts `json:"ingested"`
	ProposalID        string       `json:"proposal_id,omitempty"`    // modeling 产的 ChangeProposal
	FailReason        string       `json:"failure_reason,omitempty"` // 前端契约键 failure_reason
	CreatedAt         string       `json:"created_at"`
	UpdatedAt         string       `json:"updated_at"`
	// 内部承载 S3/S4 结果（不直接出 JSON，经投影端点暴露）
	Recognition []IngestEntity `json:"-"`
	Mapping     IngestMapping  `json:"-"`
}

// IngestStep S0-S5 单步进度。
type IngestStep struct {
	Step       string  `json:"step"`  // S0..S5 标识
	Label      string  `json:"label"` // 展示名
	State      string  `json:"state"` // pending/running/done/failed
	Confidence float64 `json:"confidence,omitempty"`
	Duration   string  `json:"duration,omitempty"`
}

// IngestCounts 已入图统计。
type IngestCounts struct {
	Entities int `json:"entities"`
	Edges    int `json:"edges"`
}

// IngestEntity S3 识别出的实体。
type IngestEntity struct {
	Name       string  `json:"name"`
	MappedType string  `json:"mapped_type"` // 映射到的 active 本体 entity-type，空=范围外
	Excerpt    string  `json:"excerpt"`
	Confidence float64 `json:"confidence"`
	Source     string  `json:"source"` // source_path:line_range（provenance 回链）
	Triage     string  `json:"triage"` // hit/review/conflict
}

// IngestMapping S4 三态映射预览。
type IngestMapping struct {
	Hits      []IngestEntity `json:"hits"`      // 命中可入图
	Review    []IngestEntity `json:"review"`    // 候审不入图待复核（范围外/无匹配类型）
	Conflicts []IngestEntity `json:"conflicts"` // 冲突疑似重复，待人工确认
}

// status 常量 — spec 卡片徽标据此渲染。
const (
	IngestStatusDraft          = "draft"           // 已创建任务，等待 PipelineDefinition 设计/发布
	IngestStatusParsing        = "parsing"         // S1 解析中
	IngestStatusExtracting     = "extracting"      // S2 结构抽取中
	IngestStatusRecognizing    = "recognizing"     // S3 识别中
	IngestStatusMappingPreview = "mapping_preview" // S4 映射预览中
	IngestStatusAwaitingCommit = "awaiting_commit" // 待确认入图
	IngestStatusCompleted      = "completed"       // 已完成
	IngestStatusFailed         = "failed"          // 失败
)

// triage 三态。
const (
	IngestTriageHit      = "hit"
	IngestTriageReview   = "review"
	IngestTriageConflict = "conflict"
)

// step state。
const (
	IngestStepPending = "pending"
	IngestStepRunning = "running"
	IngestStepDone    = "done"
	IngestStepFailed  = "failed"
)

// mode。
const (
	IngestModeSimple   = "simple"
	IngestModeModeling = "modeling"
)

// IngestTaskStore 任务持久化。测试用 Mem，生产走 SQLIngestTaskStore（PostgreSQL/SQLite）。
type IngestTaskStore interface {
	Create(ctx context.Context, t *IngestTask) error
	Get(ctx context.Context, id string) (*IngestTask, error)
	List(ctx context.Context, tenantID string) ([]*IngestTask, error)
	Save(ctx context.Context, t *IngestTask) error
}

// MemIngestTaskStore 内存实现。
type MemIngestTaskStore struct {
	mu   sync.RWMutex
	data map[string]*IngestTask
	seq  int
}

func NewMemIngestTaskStore() *MemIngestTaskStore {
	return &MemIngestTaskStore{data: make(map[string]*IngestTask)}
}

func (m *MemIngestTaskStore) Create(_ context.Context, t *IngestTask) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t.ID == "" {
		m.seq++
		t.ID = fmt.Sprintf("ingest-%03d", m.seq)
	}
	if t.TenantID == "" {
		return fmt.Errorf("ingest task tenant_id is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	t.CreatedAt = now
	t.UpdatedAt = now
	m.data[t.ID] = t
	return nil
}

func (m *MemIngestTaskStore) Get(_ context.Context, id string) (*IngestTask, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data[id], nil
}

func (m *MemIngestTaskStore) List(_ context.Context, tenantID string) ([]*IngestTask, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*IngestTask, 0, len(m.data))
	for _, t := range m.data {
		if t.TenantID == tenantID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (m *MemIngestTaskStore) Save(_ context.Context, t *IngestTask) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if current := m.data[t.ID]; current != nil && current.TenantID != t.TenantID {
		return fmt.Errorf("ingest task tenant cannot change")
	}
	t.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	m.data[t.ID] = t
	return nil
}
