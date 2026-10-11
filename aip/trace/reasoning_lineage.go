package trace

import (
	"context"
	"sort"
	"strings"
	"sync"
)

const (
	knowledgeObjectPrefix   = "obj:"
	knowledgeRelationPrefix = "rel:"
	knowledgeLogicPrefix    = "logic:"
)

// ReasoningLineageService 推理追溯服务 — 回答"一次业务结论怎么推出来"。
//
// 追的是一次决策过程（event → reads → logic eval → decision），不是事实来源（红线 R2/R3）。
// Phase 1 数据来自 ReasoningTraceStore（内存 seed 福田样例）；未来由 capability runtime /
// dry-run 在执行后写入。本服务只读，不重跑推理（红线 R5）。
type ReasoningLineageService struct {
	store ReasoningTraceStore
}

func NewReasoningLineageService(store ReasoningTraceStore) *ReasoningLineageService {
	return &ReasoningLineageService{store: store}
}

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

// --- Store ---

// ReasoningTraceRecord 一条完整推理记录（store 落地形态，service 投影成列表/详情两种视图）。
type ReasoningTraceRecord struct {
	ID            string
	EventSummary  string
	Event         string
	Input         string
	Marks         []string
	CapabilityRef string
	Confidence    string
	Status        string
	Reads         []ReasoningRead
	LogicEvals    []LogicEval
	Decision      string
	Outputs       []string
	ReviewFlags   []string
	Conflict      string
	Routing       string
	Opinion       string
	Review        string
}

// ReasoningTraceStore 推理记录存储。Phase 1 内存实现；未来可换 MySQL 持久化。
type ReasoningTraceStore interface {
	List(ctx context.Context) ([]*ReasoningTraceRecord, error)
	Get(ctx context.Context, id string) (*ReasoningTraceRecord, error)
}

// --- Service methods ---

// ListTraces 返回推理追溯瘦列表。
func (s *ReasoningLineageService) ListTraces(ctx context.Context) (*ReasoningTraceList, error) {
	records, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	traces := make([]ReasoningTraceSummary, 0, len(records))
	for _, r := range records {
		traces = append(traces, ReasoningTraceSummary{
			ID:              r.ID,
			EventSummary:    r.EventSummary,
			CapabilityRef:   r.CapabilityRef,
			DecisionSummary: r.Decision,
			Status:          r.Status,
			Confidence:      r.Confidence,
		})
	}
	sort.Slice(traces, func(i, j int) bool { return traces[i].ID < traces[j].ID })
	return &ReasoningTraceList{Traces: traces, Total: len(traces)}, nil
}

// GetTrace 返回单条推理追溯详情（event/reads/logic eval/decision，红线 R3）。
func (s *ReasoningLineageService) GetTrace(ctx context.Context, traceID string) (*ReasoningTraceDetail, error) {
	r, err := s.store.Get(ctx, traceID)
	if err != nil {
		return nil, err
	}
	detail := &ReasoningTraceDetail{
		TraceID:         r.ID,
		Event:           r.Event,
		Input:           r.Input,
		Marks:           r.Marks,
		CapabilityRef:   r.CapabilityRef,
		Confidence:      r.Confidence,
		Status:          r.Status,
		Reads:           r.Reads,
		LogicEvals:      r.LogicEvals,
		Decision:        r.Decision,
		Outputs:         r.Outputs,
		ReviewFlags:     r.ReviewFlags,
		Conflict:        r.Conflict,
		Routing:         r.Routing,
		Opinion:         r.Opinion,
		Review:          r.Review,
		LinkedAssetRefs: linkedAssetsFromReads(r.Reads),
	}
	if detail.Reads == nil {
		detail.Reads = []ReasoningRead{}
	}
	if detail.LogicEvals == nil {
		detail.LogicEvals = []LogicEval{}
	}
	if detail.Outputs == nil {
		detail.Outputs = []string{}
	}
	if detail.ReviewFlags == nil {
		detail.ReviewFlags = []string{}
	}
	return detail, nil
}

// TracesReadingAsset 实现 ReasoningTraceLookup：反查哪些推理读取了指定 knowledge asset。
// 供 KnowledgeLineageService 的 linked_trace_refs 使用（红线 R4 反向穿透）。
func (s *ReasoningLineageService) TracesReadingAsset(ctx context.Context, assetID string) []LinkedTraceRef {
	records, err := s.store.List(ctx)
	if err != nil {
		return []LinkedTraceRef{}
	}
	refs := make([]LinkedTraceRef, 0)
	seen := map[string]bool{}
	for _, r := range records {
		for _, read := range r.Reads {
			if read.AssetID == assetID && !seen[r.ID] {
				seen[r.ID] = true
				refs = append(refs, LinkedTraceRef{
					TraceID: r.ID,
					Name:    r.EventSummary,
					ReadVia: read.FieldPath,
				})
			}
		}
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].TraceID < refs[j].TraceID })
	return refs
}

// linkedAssetsFromReads 从 reads 提取去重的知识资产引用（推理 → 知识跳转）。
func linkedAssetsFromReads(reads []ReasoningRead) []LinkedAssetRef {
	refs := make([]LinkedAssetRef, 0)
	seen := map[string]bool{}
	for _, read := range reads {
		if read.AssetID == "" || seen[read.AssetID] {
			continue
		}
		seen[read.AssetID] = true
		name := read.FieldPath
		if name == "" {
			name = strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(read.AssetID, knowledgeObjectPrefix), knowledgeRelationPrefix), knowledgeLogicPrefix)
		}
		refs = append(refs, LinkedAssetRef{AssetID: read.AssetID, Name: name})
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].AssetID < refs[j].AssetID })
	return refs
}

// --- MemReasoningTraceStore ---

// MemReasoningTraceStore 内存推理记录存储（Phase 1 seed 福田样例）。
type MemReasoningTraceStore struct {
	mu      sync.RWMutex
	records map[string]*ReasoningTraceRecord
	order   []string
}

func NewMemReasoningTraceStore() *MemReasoningTraceStore {
	s := &MemReasoningTraceStore{records: map[string]*ReasoningTraceRecord{}}
	s.seedFutian()
	return s
}

func (s *MemReasoningTraceStore) List(_ context.Context) ([]*ReasoningTraceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*ReasoningTraceRecord, 0, len(s.order))
	for _, id := range s.order {
		out = append(out, s.records[id])
	}
	return out, nil
}

func (s *MemReasoningTraceStore) Get(_ context.Context, id string) (*ReasoningTraceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.records[id]
	if !ok {
		return nil, errReasoningTraceNotFound(id)
	}
	return r, nil
}

func (s *MemReasoningTraceStore) put(r *ReasoningTraceRecord) {
	if _, exists := s.records[r.ID]; !exists {
		s.order = append(s.order, r.ID)
	}
	s.records[r.ID] = r
}
