package cognitive

import (
	"time"

	aipask "dintal.io/harvest/aip/ask"
	"dintal.io/harvest/aip/observability/agentops"
	"dintal.io/harvest/aip/reasoning"
)

// Ask is an AIP service. These aliases keep the old command and transport
// assembly source-compatible while callers migrate to aip/ask directly.
type QAIndexRecord = aipask.QAIndexRecord
type QAIndexWriter = aipask.QAIndexWriter
type AskService = aipask.AskService
type AskRequest = aipask.AskRequest
type AskResponse = aipask.AskResponse

func NewAskService(engine *reasoning.Engine, client *agentops.Client, qaIndex QAIndexWriter) *AskService {
	return aipask.NewAskService(engine, client, qaIndex)
}

func buildQAIndexRecords(trace reasoning.ReasoningTrace, tenantID, userID string, occurredAt time.Time) []QAIndexRecord {
	return aipask.BuildQAIndexRecords(trace, tenantID, userID, occurredAt)
}
