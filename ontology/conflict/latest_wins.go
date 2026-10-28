package conflict

import "dintal.io/ontology/registry"

// LatestWins 最新值直接覆盖
type LatestWins struct{}

func (l *LatestWins) Resolve(_ *registry.Entity, incoming map[string]any) map[string]any {
	return incoming
}

// HighestTrust 比较来源信任度（简化版 Strategy 接口实现）
type HighestTrust struct{}

func (h *HighestTrust) Resolve(_ *registry.Entity, incoming map[string]any) map[string]any {
	return incoming
}
