package cognitive

import "dintal.io/harvest/aip/trace"

// Compatibility aliases. Rule execution traces belong to AIP trace; these
// names remain temporarily so the legacy cognitive service keeps compiling.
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
