package trace

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"dintal.io/harvest/foundry/lineage"
)

const (
	knowledgeObjectPrefix   = "obj:"
	knowledgeRelationPrefix = "rel:"
	knowledgeLogicPrefix    = "logic:"
)

// ReasoningLineageService 推理追溯服务 — 回答"一次业务结论怎么推出来"。
//
// 追的是一次决策过程（event → reads → logic eval → decision），不是事实来源（红线 R2/R3）。
// 只读取实际记录，无历史时返回空列表。
type ReasoningLineageService struct {
	store ReasoningTraceStore
}

func NewReasoningLineageService(store ReasoningTraceStore) *ReasoningLineageService {
	return &ReasoningLineageService{store: store}
}

// --- Response DTOs（对齐 spec §9 Backend Tasks）---
//
// DTO 已下沉为 foundry/lineage 的自有契约（reasoning_trace_contract.go），
// 此处以类型别名保持 API 兼容；aip → foundry 为合法依赖方向，别名恒等保证零适配。

type ReasoningTraceSummary = lineage.ReasoningTraceSummary
type ReasoningTraceList = lineage.ReasoningTraceList
type ReasoningRead = lineage.ReasoningRead
type LogicEval = lineage.LogicEval
type LinkedTraceRef = lineage.LinkedTraceRef
type LinkedAssetRef = lineage.LinkedAssetRef
type ReasoningTraceDetail = lineage.ReasoningTraceDetail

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

// MemReasoningTraceStore 内存推理记录存储。
type MemReasoningTraceStore struct {
	mu      sync.RWMutex
	records map[string]*ReasoningTraceRecord
	order   []string
}

func NewMemReasoningTraceStore() *MemReasoningTraceStore {
	s := &MemReasoningTraceStore{records: map[string]*ReasoningTraceRecord{}}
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

// Record adds an execution to the in-process history.
func (s *MemReasoningTraceStore) Record(r ReasoningTraceRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.records[r.ID]; !exists {
		s.order = append(s.order, r.ID)
	}
	s.records[r.ID] = &r
}
func errReasoningTraceNotFound(id string) error {
	return fmt.Errorf("cognitive: reasoning trace %q not found", id)
}
