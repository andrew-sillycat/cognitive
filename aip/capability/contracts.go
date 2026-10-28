package capability

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"dintal.io/harvest/aip/logic"
	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/foundry/snapshot"
)

// Capability runtime consumes AIP Logic and Trace contracts. It does not own
// ontology storage or the external tool runtime.
type SnapshotProvider = snapshot.Provider
type LogicDryRunService = logic.LogicDryRunService
type DryRunRequest = logic.DryRunRequest
type LogicEngine = logic.LogicEngine
type LogicExecuteInput = logic.LogicExecuteInput
type RuleTrace = trace.RuleTrace
type RuleTraceStore = trace.RuleTraceStore
type ActionLog = trace.ActionLog
type ActionEffect = trace.ActionEffect
type ActionLogStore = trace.ActionLogStore

const (
	RuleTraceMatched     = trace.RuleTraceMatched
	ActionIntentRecorded = trace.ActionIntentRecorded
	ActionGated          = trace.ActionGated
	ActionSkipped        = trace.ActionSkipped
)

func generateID(prefix string) string {
	return prefix + "_" + randHex(8)
}

func randHex(n int) string {
	if n <= 0 {
		return ""
	}
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return strings.Repeat("0", n*2)
	}
	return hex.EncodeToString(buf)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func nonNilSlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func defaultStr2(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
