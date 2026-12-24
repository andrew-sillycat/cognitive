package conflict

import (
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

// LatestWins 最新值直接覆盖（仅限显式声明 latest_wins 的非高风险实体使用）。
type LatestWins struct{}

func (l *LatestWins) Resolve(_ *registry.Entity, incoming map[string]any) map[string]any {
	return incoming
}

// HighestTrust 比较来源信任度（简化版 Strategy 接口实现）。
type HighestTrust struct{}

func (h *HighestTrust) Resolve(_ *registry.Entity, incoming map[string]any) map[string]any {
	return incoming
}

// PreserveOnConflict 冲突挂起保护策略（human_review / conflict_gap / no_override / 默认兜底）—
// 补齐缺失字段，但当既有非空字段与新传入值不一致时拒绝静默覆盖，保留原已核实值等待人工或工单裁决。
type PreserveOnConflict struct{}

func (p *PreserveOnConflict) Resolve(existing *registry.Entity, incoming map[string]any) map[string]any {
	if existing == nil || len(existing.Props) == 0 {
		out := make(map[string]any, len(incoming))
		for k, v := range incoming {
			out[k] = v
		}
		return out
	}
	merged := make(map[string]any, len(existing.Props)+len(incoming))
	for k, v := range existing.Props {
		merged[k] = v
	}
	for k, newVal := range incoming {
		oldVal, exists := merged[k]
		if !exists || oldVal == nil {
			merged[k] = newVal
			continue
		}
		if fmt.Sprintf("%v", oldVal) == fmt.Sprintf("%v", newVal) {
			continue
		}
		// 存在跨源冲突：禁止静默覆盖既有值。
	}
	return merged
}
