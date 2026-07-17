package conflict

import "dintal.io/ontology/registry"

// Strategy 冲突仲裁策略接口
type Strategy interface {
	Resolve(existing *registry.Entity, incoming map[string]any) map[string]any
}

// Get 根据策略名获取策略实例
func Get(name string) Strategy {
	switch name {
	case "latest_wins":
		return &LatestWins{}
	case "highest_trust":
		return &HighestTrust{}
	default:
		return &LatestWins{}
	}
}
