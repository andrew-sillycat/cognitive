// Package km 是 Cognitive 原生知识管理与证据检索边界。
//
// 设计意图：本体和知识图谱保持权威业务对象与关系；km 只负责文档证据块的
// 索引、检索与引用定位。它不维护第二张知识图谱，也不保存权威事实值。
//
// KnowledgeStore 是稳定 Port：RAGFlow 是首期实现，未来可替换为 dintal-km
// 或原生实现，调用方（Pipeline sink、查询运行时）不感知底层 Provider。
package km

import "context"

// SourceLocator 是文档内可追溯定位。字段按原件类型可空，但 ArtifactID 必填。
type SourceLocator struct {
	ArtifactID  string `json:"artifact_id"`
	Page        int    `json:"page,omitempty"`
	PageEnd     int    `json:"page_end,omitempty"`
	Paragraph   int    `json:"paragraph,omitempty"`
	Table       int    `json:"table,omitempty"`
	Row         int    `json:"row,omitempty"`
	Column      int    `json:"column,omitempty"`
	BlockStart  int    `json:"block_start,omitempty"`
	BlockEnd    int    `json:"block_end,omitempty"`
	EvidenceRef string `json:"evidence_ref,omitempty"`
}

// EvidenceRecord 是 Pipeline 产出、写入 km 的统一证据记录。
// 所有 ID 都是稳定业务 ID，不含 RAGFlow/Qdrant 等供应商内部 ID。
type EvidenceRecord struct {
	KnowledgeBaseID   string        `json:"knowledge_base_id"`
	DocumentID        string        `json:"document_id"`
	ChunkID           string        `json:"chunk_id"`
	Content           string        `json:"content"`
	ContentHash       string        `json:"content_hash"`
	Title             string        `json:"title,omitempty"`
	SourceLocator     SourceLocator `json:"source_locator"`
	LinkedObjectRefs  []string      `json:"linked_object_refs,omitempty"`
	ImportantKeywords []string      `json:"important_keywords,omitempty"`
	TenantID          string        `json:"tenant_id"`
	WorkspaceID       string        `json:"workspace_id,omitempty"`
	Classification    string        `json:"classification,omitempty"`
	PeriodRefs        []string      `json:"period_refs,omitempty"`
	ReleaseRefs       []string      `json:"release_refs,omitempty"`
	MethodologyRefs   []string      `json:"methodology_refs,omitempty"`
	AssertionLevel    string        `json:"assertion_level,omitempty"`
	ReviewState       string        `json:"review_state,omitempty"`
}

// Citation 是检索结果带回的引用，业务 ID + 来源定位，绝不携带供应商 ID。
type Citation struct {
	DocumentID    string        `json:"document_id"`
	SourceLocator SourceLocator `json:"source_locator"`
}

// EvidenceResult 是一次检索命中的标准化证据。
type EvidenceResult struct {
	ChunkID          string   `json:"chunk_id"`
	DocumentID       string   `json:"document_id"`
	Content          string   `json:"content"`
	Score            float64  `json:"score"`
	MatchedBy        []string `json:"matched_by,omitempty"`
	Citation         Citation `json:"citation"`
	LinkedObjectRefs []string `json:"linked_object_refs,omitempty"`
}

// SearchRequest 是 Cognitive 对 km 的检索请求。
type SearchRequest struct {
	KnowledgeBaseID  string   `json:"knowledge_base_id"`
	Query            string   `json:"query"`
	TenantID         string   `json:"tenant_id"`
	TopK             int      `json:"top_k,omitempty"`
	VectorWeight     float64  `json:"vector_weight,omitempty"`
	LinkedObjectRefs []string `json:"linked_object_refs,omitempty"`
	PeriodRefs       []string `json:"period_refs,omitempty"`
}

// KnowledgeStore 是稳定 Port。RAGFlow 是首期实现，未来可换 dintal-km / 原生实现。
type KnowledgeStore interface {
	EnsureKnowledgeBase(ctx context.Context, kbID, name string) error
	UpsertEvidence(ctx context.Context, records []EvidenceRecord) (UpsertReceipt, error)
	DeleteByDocument(ctx context.Context, knowledgeBaseID, documentID string) error
	Search(ctx context.Context, req SearchRequest) ([]EvidenceResult, error)
	Health(ctx context.Context) error
}

// UpsertReceipt 返回写入统计，供 Pipeline sink 生成 write_receipt。
type UpsertReceipt struct {
	Accepted int      `json:"accepted"`
	Skipped  int      `json:"skipped"`
	ChunkIDs []string `json:"chunk_ids,omitempty"`
}
