package conflict

import "github.com/andrew-sillycat/cognitive/core/ontology/registry"

// Strategy 冲突仲裁策略接口
type Strategy interface {
	Resolve(existing *registry.Entity, incoming map[string]any) map[string]any
}

// Get 根据策略名获取策略实例。
// Fail-closed：只有显式声明 "latest_wins" 或 "highest_trust" 才允许自动覆盖；
// "human_review" / "conflict_gap" / "no_override" / "truth_policy" 以及空值或未知策略一律返回 PreserveOnConflict，禁止静默覆写既有值。
func Get(name string) Strategy {
	switch name {
	case "latest_wins":
		return &LatestWins{}
	case "highest_trust":
		return &HighestTrust{}
	default:
		return &PreserveOnConflict{}
	}
}
