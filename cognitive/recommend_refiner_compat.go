package cognitive

import (
	"strings"

	recommend "dintal.io/harvest/aip/recommend"
)

// Compatibility aliases. Metric refinement belongs to AIP recommendation.
type RefinerChatClient = recommend.RefinerChatClient
type MetricRefiner = recommend.MetricRefiner

func NewMetricRefiner(chat RefinerChatClient) *MetricRefiner {
	return recommend.NewMetricRefiner(chat)
}

// candidatePayloadName is retained for package-local compatibility tests.
func candidatePayloadName(c recommend.Candidate) string {
	if c.Payload == nil {
		return ""
	}
	for _, key := range []string{"name", "metric", "label", "id"} {
		if value, ok := c.Payload[key].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
