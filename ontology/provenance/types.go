package provenance

import "time"

// Provenance 溯源记录
type Provenance struct {
	ID           int64
	EntityID     string
	PropertyName string // 空 = 实体级溯源; 非空 = 属性级
	Origin       Origin
	Derivation   Derivation
	CreatedAt    time.Time
}

// Origin 来源信息
type Origin struct {
	SourceID        string    `json:"source_id"`
	RawItemID       string    `json:"raw_item_id"`
	OSSPath         string    `json:"oss_path"`
	EvidenceLocator string    `json:"evidence_location"`
	CollectedAt     time.Time `json:"collected_at"`
}

// Derivation 派生信息
type Derivation struct {
	Pipeline         string    `json:"pipeline"`
	ExtractorVersion string    `json:"extractor_version"`
	ModelID          string    `json:"model_id"`
	PromptHash       string    `json:"prompt_hash"`
	Confidence       float64   `json:"confidence"`
	TraceID          string    `json:"trace_id"`
	DerivedAt        time.Time `json:"derived_at"`
}

// Mutation 变更记录
type Mutation struct {
	ID            int64
	ProvenanceID  int64
	MutationType  string // conflict_override|manual_review|re_extraction|inference|correction|restore
	Actor         string // system:{strategy} | user:{user_id}
	PreviousValue any
	NewValue      any
	Reason        string
	Evidence      string
	MutatedAt     time.Time
}
