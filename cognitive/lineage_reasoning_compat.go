package cognitive

import "dintal.io/harvest/aip/trace"

type ReasoningLineageService = trace.ReasoningLineageService
type ReasoningTraceSummary = trace.ReasoningTraceSummary
type ReasoningTraceList = trace.ReasoningTraceList
type ReasoningRead = trace.ReasoningRead
type LogicEval = trace.LogicEval
type LinkedAssetRef = trace.LinkedAssetRef
type ReasoningTraceDetail = trace.ReasoningTraceDetail
type ReasoningTraceRecord = trace.ReasoningTraceRecord
type ReasoningTraceStore = trace.ReasoningTraceStore
type MemReasoningTraceStore = trace.MemReasoningTraceStore

type LinkedTraceRef = trace.LinkedTraceRef

func NewReasoningLineageService(store trace.ReasoningTraceStore) *trace.ReasoningLineageService {
	return trace.NewReasoningLineageService(store)
}
func NewMemReasoningTraceStore() *trace.MemReasoningTraceStore {
	return trace.NewMemReasoningTraceStore()
}
