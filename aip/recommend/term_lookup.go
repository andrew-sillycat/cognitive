package recommend

import (
	"context"
	"strings"

	"dintal.io/harvest/foundry/glossary"
)

// vocabularyTermLookup adapts the published glossary to the optional metric
// term probe. It only reads active terms; recommendation remains a candidate
// operation and never writes the glossary.
type vocabularyTermLookup struct {
	vocab *glossary.VocabularyService
}

// NewVocabularyTermLookup constructs the optional glossary adapter. A nil
// vocabulary service deliberately disables the probe and preserves the empty
// result instead of inventing terms.
func NewVocabularyTermLookup(vocab *glossary.VocabularyService) TermLookup {
	if vocab == nil {
		return nil
	}
	return &vocabularyTermLookup{vocab: vocab}
}

var metricTermTags = []string{"measure", "指标", "metric", "度量", "口径"}

func (l *vocabularyTermLookup) ExistingMetrics(ctx context.Context) ([]string, error) {
	resp, err := l.vocab.ListTerms(ctx, "active", "")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0)
	for _, term := range resp.Items {
		if hasMetricTag(term.Tags) {
			out = append(out, term.Term)
		}
	}
	return out, nil
}

func hasMetricTag(tags []string) bool {
	for _, tag := range tags {
		low := strings.ToLower(tag)
		for _, marker := range metricTermTags {
			if strings.Contains(low, marker) {
				return true
			}
		}
	}
	return false
}
