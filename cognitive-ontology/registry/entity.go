package registry

import "time"

// LifecycleState 对象类型生命周期状态（对标 Palantir Experimental/Active/Deprecated）
type LifecycleState string

const (
	LifecycleExperimental LifecycleState = "experimental"
	LifecycleActive       LifecycleState = "active"
	LifecycleDeprecated   LifecycleState = "deprecated"
)

// SyncState 同步状态
type SyncState string

const (
	SyncPending SyncState = "pending"
	SyncSynced  SyncState = "synced"
	SyncStale   SyncState = "stale"
)

// Entity 实体实例
type Entity struct {
	ID             string
	EntityType     string
	TenantID       string
	SourceID       string
	IdentityFields map[string]any
	Props          map[string]any
	ContentHash    string
	Seq            int64
	LifecycleState LifecycleState
	SyncState      SyncState
	BusinessState  string
	SchemaVersion  string
	OSSRefs        []string
	RagRefs        []RagRef
	FetchedAt      *time.Time
	ExpiresAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// RagRef RAGFlow 文档引用 — registry 是事实源，RAGFlow 是可重建副本。
// semantic_role=embedding 的实例属性文本经 dintal-km 入 RAGFlow 后，按此引用回查。
type RagRef struct {
	KBID        string `json:"kb_id"`        // RAGFlow 知识库标识
	DocID       string `json:"doc_id"`       // RAGFlow 文档标识（回查命中 chunk 用）
	Prop        string `json:"prop"`         // 来源属性 key（哪个 semantic_role=embedding 属性）
	ContentHash string `json:"content_hash"` // 内容指纹 — 比对跳过无变更重传
}
