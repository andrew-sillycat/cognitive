package schema

import (
	"fmt"
	"strings"
)

// ValidateStateChanges is used at design, publish and execution time. Loading
// historical definitions remains possible even if they need manual repair.
func (a ActionDef) ValidateStateChanges() error {
	effects := map[string]bool{}
	for _, e := range a.Effects {
		if e.EffectType != "update_property" {
			continue
		}
		if effects[e.Target] {
			return fmt.Errorf("行动 %s 重复写入 %s", a.ID, e.Target)
		}
		effects[e.Target] = true
	}
	seen := map[[2]string]bool{}
	for _, s := range a.StateTransitions {
		field := s.ObjectType + "." + s.Property
		key := [2]string{field, s.From}
		if strings.TrimSpace(s.From) == "" || strings.TrimSpace(s.To) == "" || strings.TrimSpace(s.From) == "*" || strings.TrimSpace(s.To) == "*" || seen[key] || effects[field] {
			return fmt.Errorf("行动 %s 的状态流转 %s 起点、终点不明确或与其他写入冲突", a.ID, field)
		}
		seen[key] = true
	}
	return nil
}
