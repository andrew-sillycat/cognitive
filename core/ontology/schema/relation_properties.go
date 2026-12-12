package schema

import "fmt"

func resolveRelationPropertiesGovernance(governance *GovernanceDef) RelationPropertiesGovernance {
	g := DefaultRelationPropertiesGovernance()
	if governance == nil {
		return g
	}
	if governance.RelationProperties.MaxProperties > 0 {
		g.MaxProperties = governance.RelationProperties.MaxProperties
	}
	if governance.RelationProperties.RecommendedMax > 0 {
		g.RecommendedMax = governance.RelationProperties.RecommendedMax
	} else if g.RecommendedMax > g.MaxProperties {
		g.RecommendedMax = g.MaxProperties
	}
	return g
}

// ValidateRelationProperties 校验单条关系定义的属性数量是否符合治理约束。
func ValidateRelationProperties(relationType string, props []RelationPropDef, governance *GovernanceDef) error {
	g := resolveRelationPropertiesGovernance(governance)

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
	g := resolveRelationPropertiesGovernance(governance)

	if g.RecommendedMax > 0 && len(props) > g.RecommendedMax {
		return fmt.Sprintf("relation %q: has %d properties, exceeds recommended_max=%d; consider grouping cohesive sub-fields into a StructType or moving verification logic to LogicDef", relationType, len(props), g.RecommendedMax)
	}
	return ""
}
