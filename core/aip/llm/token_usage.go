package llm

import "fmt"

// TokenUsage holds provider-neutral token accounting for a single LLM call or Run.
//
// PromptTokens is uncached input; CacheReadTokens and CacheCreationTokens are
// cached input buckets; CompletionTokens is all output including thinking/reasoning;
// ReasoningTokens is informational only (already included in CompletionTokens)
// and must never be added a second time.
type TokenUsage struct {
	PromptTokens            int  `json:"prompt_tokens"`
	TotalContextInputTokens int  `json:"total_context_input_tokens,omitempty"`
	CompletionTokens        int  `json:"completion_tokens"`
	TotalTokens             int  `json:"total_tokens"`
	CacheReadTokens         int  `json:"cache_read_tokens,omitempty"`
	CacheCreationTokens     int  `json:"cache_creation_tokens,omitempty"`
	ReasoningTokens         int  `json:"reasoning_tokens,omitempty"`
	CacheEstimated          bool `json:"cache_estimated,omitempty"`
}

// WithCanonicalTotal sets TotalTokens to the canonical sum across all input buckets
// and output tokens, keeping a larger provider-reported total if an adapter did not
// split out an extra provider bucket.
func (u TokenUsage) WithCanonicalTotal() TokenUsage {
	u.TotalTokens = max(
		u.TotalTokens,
		u.PromptTokens+u.CacheReadTokens+u.CacheCreationTokens+u.CompletionTokens,
	)
	return u
}

// Add accumulates another call's canonical usage into a Run total.
func (u TokenUsage) Add(other TokenUsage) TokenUsage {
	a := u.WithCanonicalTotal()
	b := other.WithCanonicalTotal()
	return TokenUsage{
		PromptTokens:            a.PromptTokens + b.PromptTokens,
		TotalContextInputTokens: a.TotalContextInputTokens + b.TotalContextInputTokens,
		CompletionTokens:        a.CompletionTokens + b.CompletionTokens,
		TotalTokens:             a.TotalTokens + b.TotalTokens,
		CacheReadTokens:         a.CacheReadTokens + b.CacheReadTokens,
		CacheCreationTokens:     a.CacheCreationTokens + b.CacheCreationTokens,
		ReasoningTokens:         a.ReasoningTokens + b.ReasoningTokens,
		CacheEstimated:          a.CacheEstimated || b.CacheEstimated,
	}.WithCanonicalTotal()
}

// HasTokens reports whether any measured token bucket is non-zero.
func (u TokenUsage) HasTokens() bool {
	return u.PromptTokens != 0 ||
		u.TotalContextInputTokens != 0 ||
		u.CompletionTokens != 0 ||
		u.TotalTokens != 0 ||
		u.CacheReadTokens != 0 ||
		u.CacheCreationTokens != 0 ||
		u.ReasoningTokens != 0
}

// CacheHitRate returns the fraction of input tokens served from prompt cache,
// or -1 when cache metrics were not reported.
func (u TokenUsage) CacheHitRate() float64 {
	totalIn := u.PromptTokens + u.CacheReadTokens + u.CacheCreationTokens
	if totalIn == 0 || (u.CacheReadTokens == 0 && u.CacheCreationTokens == 0) {
		return -1
	}
	return float64(u.CacheReadTokens) / float64(totalIn)
}

// CheckBudget verifies canonical TotalTokens against an explicit Run token cap.
// A non-positive maxTotalTokens means no token budget cap is configured.
func (u TokenUsage) CheckBudget(maxTotalTokens int) error {
	if maxTotalTokens <= 0 {
		return nil
	}
	canonical := u.WithCanonicalTotal()
	if canonical.TotalTokens > maxTotalTokens {
		return fmt.Errorf("token budget exceeded: used %d > limit %d", canonical.TotalTokens, maxTotalTokens)
	}
	return nil
}
