package cognitive

import (
	"context"
	"strings"

	"dintal.io/harvest/cognitive/recommend"
)

// vocabTermLookup 把 VocabularyService 适配成 recommend.TermLookup（L1 类比探针用）。
//
// 指标类术语靠 tag 约定识别（GlossaryTerm 无显式 measure 字段）：
// tag 含 "measure" / "指标" / "metric" 视为指标术语。仅取 active 术语。
type vocabTermLookup struct {
	vocab *VocabularyService
}

// NewVocabTermLookup 构造 TermLookup 适配器；vocab 为 nil 时返回 nil（L1 优雅降级）。
func NewVocabTermLookup(vocab *VocabularyService) recommend.TermLookup {
	if vocab == nil {
		return nil
	}
	return &vocabTermLookup{vocab: vocab}
}

// metricTermTags 识别指标类术语的 tag 约定。
var metricTermTags = []string{"measure", "指标", "metric", "度量", "口径"}

func (l *vocabTermLookup) ExistingMetrics(ctx context.Context) ([]string, error) {
	resp, err := l.vocab.ListTerms(ctx, "active", "")
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, t := range resp.Items {
		if hasMetricTag(t.Tags) {
			out = append(out, t.Term)
		}
	}
	return out, nil
}

func hasMetricTag(tags []string) bool {
	for _, tag := range tags {
		low := strings.ToLower(tag)
		for _, m := range metricTermTags {
			if strings.Contains(low, m) {
				return true
			}
		}
	}
	return false
}
