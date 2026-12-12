package logic

import (
	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/foundry/snapshot"
)

// SnapshotProvider is the Foundry release view consumed by AIP logic. Logic
// never owns the ontology model; it evaluates the published snapshot supplied
// by the Foundry boundary.
type SnapshotProvider = snapshot.Provider
type StaticSnapshot = snapshot.Static

// Rule traces are AIP observability contracts. Aliases keep the logic package
// focused on evaluation while the trace store remains independently usable by
// other AIP services.
type RuleTrace = trace.RuleTrace
type RuleTraceStore = trace.RuleTraceStore
type MemRuleTraceStore = trace.MemRuleTraceStore

const (
	RuleTraceMatched   = trace.RuleTraceMatched
	RuleTraceUnmatched = trace.RuleTraceUnmatched
	RuleTraceReview    = trace.RuleTraceReview
	RuleTraceSkipped   = trace.RuleTraceSkipped
)

func NewMemRuleTraceStore() *MemRuleTraceStore { return trace.NewMemRuleTraceStore() }
