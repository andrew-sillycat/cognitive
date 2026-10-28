package schema

import "fmt"

// ValidateRelationProperties 校验单条关系定义的属性数量是否符合治理约束。
func ValidateRelationProperties(relationType string, props []RelationPropDef, governance *GovernanceDef) error {
	g := DefaultRelationPropertiesGovernance()
	if governance != nil && governance.RelationProperties.MaxProperties > 0 {
		g = governance.RelationProperties
	}

	if len(props) > g.MaxProperties {
		return fmt.Errorf("relation %q: has %d properties, exceeds max_properties=%d", relationType, len(props), g.MaxProperties)
	}

	// 属性名去重
	seen := make(map[string]struct{}, len(props))
	for _, p := range props {
		if p.Name == "" {
			return fmt.Errorf("relation %q: property name must not be empty", relationType)
		}
		if _, dup := seen[p.Name]; dup {
			return fmt.Errorf("relation %q: duplicate property %q", relationType, p.Name)
		}
		seen[p.Name] = struct{}{}
	}

	return nil
}

// WarnRelationProperties 返回超过 recommended_max 的警告信息（非阻断）。
func WarnRelationProperties(relationType string, props []RelationPropDef, governance *GovernanceDef) string {
	g := DefaultRelationPropertiesGovernance()
	if governance != nil && governance.RelationProperties.RecommendedMax > 0 {
		g = governance.RelationProperties
	}

	if g.RecommendedMax > 0 && len(props) > g.RecommendedMax {
		return fmt.Sprintf("relation %q: has %d properties, exceeds recommended_max=%d; consider modeling as an intermediate entity", relationType, len(props), g.RecommendedMax)
	}
	return ""
}
