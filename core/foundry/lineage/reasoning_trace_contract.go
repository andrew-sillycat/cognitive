package lineage

import "context"

// 本文件是 foundry/lineage 自有的推理留痕契约：DTO 从 aip/trace 下沉至此，
// aip/trace 以类型别名保持 API 兼容（aip → foundry 为合法依赖方向）。
// 字段与 json tag 与下沉前逐字一致，行为零变化。

// --- Response DTOs（对齐 spec §9 Backend Tasks）---

// ReasoningTraceSummary 推理追溯列表条目（瘦列表）。
type ReasoningTraceSummary struct {
	ID              string `json:"id"`
	EventSummary    string `json:"event_summary"`
	CapabilityRef   string `json:"capability_ref"`
	DecisionSummary string `json:"decision_summary"`
	Status          string `json:"status"` // processed | review | failed
	Confidence      string `json:"confidence"`
}

type ReasoningTraceList struct {
	Traces []ReasoningTraceSummary `json:"traces"`
	Total  int                     `json:"total"`
}

// ReasoningRead 推理读取的一条事实（红线 R4：必须带 asset_id 才能钻到知识追溯）。
type ReasoningRead struct {
	AssetType     string `json:"asset_type"` // object | relation | logic
	AssetID       string `json:"asset_id"`   // 对齐 knowledge asset id（obj:/rel:/logic: 前缀）
	FieldPath     string `json:"field_path"`
	Value         string `json:"value"`
	ProvenanceRef string `json:"provenance_ref,omitempty"`
}

// LogicEval 单条逻辑评估（命中/未命中/阻断都记录，红线 R3）。
type LogicEval struct {
	LogicID      string   `json:"logic_id"`
	Name         string   `json:"name"`
	Matched      bool     `json:"matched"`
	Status       string   `json:"status"` // matched | not_matched | blocked
	Reason       string   `json:"reason"`
	EvidenceRefs []string `json:"evidence_refs,omitempty"`
	Score        string   `json:"score,omitempty"`
}

// LinkedTraceRef is the reverse navigation edge from a knowledge asset to a
// decision trace. Foundry consumes this small cross-layer reference without
// importing the trace implementation.
type LinkedTraceRef struct {
	TraceID string `json:"trace_id"`
	Name    string `json:"name"`
	ReadVia string `json:"read_via"`
}

// LinkedAssetRef 推理 → 知识跳转引用。
type LinkedAssetRef struct {
	AssetID string `json:"asset_id"`
	Name    string `json:"name"`
}

// ReasoningTraceDetail 推理追溯详情。
type ReasoningTraceDetail struct {
	TraceID         string           `json:"trace_id"`
	Event           string           `json:"event"`
	Input           string           `json:"input"`
	Marks           []string         `json:"marks,omitempty"` // 输入里需高亮的证据片段
	CapabilityRef   string           `json:"capability_ref"`
	Confidence      string           `json:"confidence"`
	Status          string           `json:"status"`
	Reads           []ReasoningRead  `json:"reads"`
	LogicEvals      []LogicEval      `json:"logic_evals"`
	Decision        string           `json:"decision"`
	Outputs         []string         `json:"outputs"`
	ReviewFlags     []string         `json:"review_flags"`
	Conflict        string           `json:"conflict"`
	Routing         string           `json:"routing"`
	Opinion         string           `json:"opinion"`
	Review          string           `json:"review"`
	LinkedAssetRefs []LinkedAssetRef `json:"linked_asset_refs"` // 红线 R4：可跳知识追溯
}

// ReasoningTraceSource 推理追溯读取窄接口：lineage 视图层只消费这三个方法，
// 不依赖 aip/trace 的具体服务类型。*trace.ReasoningLineageService 经类型别名恒等自动满足本接口。
type ReasoningTraceSource interface {
	ListTraces(ctx context.Context) (*ReasoningTraceList, error)
	GetTrace(ctx context.Context, traceID string) (*ReasoningTraceDetail, error)
	TracesReadingAsset(ctx context.Context, assetID string) []LinkedTraceRef
}
