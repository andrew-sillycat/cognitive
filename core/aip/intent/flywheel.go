package intent

import (
	"sync"
	"time"
)

// TrainingPair L3 产出的标注对
type TrainingPair struct {
	Query     string
	Intent    *Intent
	Timestamp time.Time
}

// Flywheel 飞轮反馈 — 收集 L3 标注对，分析高频映射
type Flywheel struct {
	mu    sync.Mutex
	pairs []TrainingPair
}

// NewFlywheel 创建飞轮实例
func NewFlywheel() *Flywheel {
	return &Flywheel{}
}

// Record 记录一条 L3 标注对
func (f *Flywheel) Record(query string, intent *Intent) {
	f.mu.Lock()
	f.pairs = append(f.pairs, TrainingPair{
		Query:     query,
		Intent:    intent,
		Timestamp: time.Now(),
	})
	f.mu.Unlock()
}

// AliasSuggestion 别名建议
type AliasSuggestion struct {
	EntityType string
	Alias      string
	Count      int
}

// SuggestAliases 分析高频标注对，返回别名建议
func (f *Flywheel) SuggestAliases(minCount int) []AliasSuggestion {
	f.mu.Lock()
	pairs := append([]TrainingPair{}, f.pairs...)
	f.mu.Unlock()

	freq := map[string]map[string]int{} // entity_type → query → count
	for _, p := range pairs {
		if p.Intent == nil || len(p.Intent.Entities) == 0 || p.Intent.ResolvedBy != "llm" {
			continue
		}
		et := p.Intent.Entities[0].Type
		if freq[et] == nil {
			freq[et] = map[string]int{}
		}
		freq[et][p.Query]++
	}

	var suggestions []AliasSuggestion
	for et, queries := range freq {
		for q, count := range queries {
			if count >= minCount {
				suggestions = append(suggestions, AliasSuggestion{
					EntityType: et,
					Alias:      q,
					Count:      count,
				})
			}
		}
	}
	return suggestions
}

// Drain 导出并清空标注对（用于持久化或训练）
func (f *Flywheel) Drain() []TrainingPair {
	f.mu.Lock()
	pairs := f.pairs
	f.pairs = nil
	f.mu.Unlock()
	return pairs
}
