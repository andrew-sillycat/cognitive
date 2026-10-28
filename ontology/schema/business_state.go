package schema

import "fmt"

// ValidateBusinessStates 校验实体类型的 business_state 声明是否符合治理约束。
// governance 来自行业包配置，为 nil 时使用默认值。
func ValidateBusinessStates(entityName string, states EntityStatesDef, governance *GovernanceDef) error {
	if len(states.Values) == 0 {
		return nil // 无状态声明，合法
	}

	gov := DefaultBusinessStateGovernance()
	if governance != nil {
		gov = governance.BusinessState
		if gov.MaxValues == 0 {
			gov.MaxValues = 7 // 安全兜底
		}
	}

	if len(states.Values) > gov.MaxValues {
		return fmt.Errorf("entity %q: business_state has %d values, exceeds max_values %d (状态只表达对象所处阶段，不表达原因、优先级或标签)",
			entityName, len(states.Values), gov.MaxValues)
	}

	// default 必须在 values 中
	if states.Default != "" {
		found := false
		for _, v := range states.Values {
			if v == states.Default {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("entity %q: business_state default %q not in values %v",
				entityName, states.Default, states.Values)
		}
	}

	// 检查重复
	seen := make(map[string]struct{}, len(states.Values))
	for _, v := range states.Values {
		if _, dup := seen[v]; dup {
			return fmt.Errorf("entity %q: business_state has duplicate value %q", entityName, v)
		}
		seen[v] = struct{}{}
	}

	return nil
}

// ValidateBusinessStateMutation 校验 business_state 变更是否符合 lifecycle_state 可变性约束。
//   - experimental: 自由增删改
//   - active: 只能新增，不能删除已有值（已被实例使用的 key 不可删/改语义）
//   - deprecated: 状态冻结，不允许任何修改
func ValidateBusinessStateMutation(entityName string, lifecycle string, oldValues, newValues []string) error {
	switch lifecycle {
	case "experimental":
		// 自由修改，无约束
		return nil

	case "active":
		// 只能新增，不能删除已有值
		oldSet := make(map[string]struct{}, len(oldValues))
		for _, v := range oldValues {
			oldSet[v] = struct{}{}
		}
		for v := range oldSet {
			found := false
			for _, nv := range newValues {
				if nv == v {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("entity %q (active): cannot remove business_state %q — state keys in use cannot be deleted, only deprecated",
					entityName, v)
			}
		}
		return nil

	case "deprecated":
		// 冻结，不允许任何修改
		if !sliceEqual(oldValues, newValues) {
			return fmt.Errorf("entity %q (deprecated): business_state is frozen, no modifications allowed", entityName)
		}
		return nil

	default:
		return nil
	}
}

func sliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
