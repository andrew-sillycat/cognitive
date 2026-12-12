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
	// InlineValues is the modality-aware replacement for Props. Props remains a
	// compatibility mirror for scalar callers while InlineValues carries time,
	// provenance and confidence metadata.
	InlineValues map[string]FeatureValue
	// FeatureRefs stores opaque references to data owned by federated stores.
	// The binding decides how to resolve Ref/Locator; registry never dereferences
	// connector credentials itself.
	FeatureRefs      map[string][]FeatureRef
	SchemaReleaseRef string
	ContentHash      string
	Seq              int64
	LifecycleState   LifecycleState
	SyncState        SyncState
	BusinessState    string
	SchemaVersion    string
	OSSRefs          []string
	RagRefs          []RagRef
	FetchedAt        *time.Time
	ExpiresAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type FeatureValue struct {
	Value          any        `json:"value"`
	ValidFrom      *time.Time `json:"valid_from,omitempty"`
	ValidTo        *time.Time `json:"valid_to,omitempty"`
	RecordedAt     *time.Time `json:"recorded_at,omitempty"`
	ProvenanceRefs []int64    `json:"provenance_refs,omitempty"`
	Confidence     *float64   `json:"confidence,omitempty"`
}

type FeatureRef struct {
	BindingRef     string            `json:"binding_ref"`
	Ref            string            `json:"ref,omitempty"`
	Locator        map[string]string `json:"locator,omitempty"`
	ContentType    string            `json:"content_type,omitempty"`
	Version        string            `json:"version,omitempty"`
	ContentHash    string            `json:"content_hash,omitempty"`
	ValidFrom      *time.Time        `json:"valid_from,omitempty"`
	ValidTo        *time.Time        `json:"valid_to,omitempty"`
	RecordedAt     *time.Time        `json:"recorded_at,omitempty"`
	ProvenanceRefs []int64           `json:"provenance_refs,omitempty"`
	Metadata       map[string]any    `json:"metadata,omitempty"`
}

// NormalizeFeatureStorage keeps old and new inline representations readable
// during migration. It does not materialize external FeatureRefs into Props.
func (e *Entity) NormalizeFeatureStorage() {
	if e.InlineValues == nil {
		e.InlineValues = make(map[string]FeatureValue, len(e.Props))
	}
	for name, value := range e.Props {
		if _, exists := e.InlineValues[name]; !exists {
			e.InlineValues[name] = FeatureValue{Value: value}
		}
	}
	if e.Props == nil {
		e.Props = make(map[string]any, len(e.InlineValues))
	}
	// InlineValues is the richer representation and therefore authoritative
	// when both forms contain the same feature. Keep Props as a complete scalar
	// mirror for legacy filters, text search and callers during migration.
	for name, value := range e.InlineValues {
		e.Props[name] = value.Value
	}
}

func (e *Entity) InlineFeature(name string) (FeatureValue, bool) {
	if value, ok := e.InlineValues[name]; ok {
		return value, true
	}
	value, ok := e.Props[name]
	return FeatureValue{Value: value}, ok
}

// RagRef RAGFlow 文档引用 — registry 是事实源，RAGFlow 是可重建副本。
// semantic_role=embedding 的实例属性文本经 dintal-km 入 RAGFlow 后，按此引用回查。
type RagRef struct {
	KBID        string `json:"kb_id"`        // RAGFlow 知识库标识
	DocID       string `json:"doc_id"`       // RAGFlow 文档标识（回查命中 chunk 用）
	Prop        string `json:"prop"`         // 来源属性 key（哪个 semantic_role=embedding 属性）
	ContentHash string `json:"content_hash"` // 内容指纹 — 比对跳过无变更重传
}
