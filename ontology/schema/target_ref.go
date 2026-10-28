package schema

import "strings"

const (
	TargetKindEntity   = "entity"
	TargetKindRelation = "relation"
)

// ResolveTargetRef 把 Pipeline、Action 或外部契约中的语义引用解析到当前
// OntologyModel。调用方只能引用已声明对象/关系，不能在运行时隐式创建类型。
func ResolveTargetRef(model *OntologyModel, kind, ref string) (string, bool) {
	if model == nil {
		return "", false
	}
	normalized := strings.TrimSpace(ref)
	switch kind {
	case TargetKindEntity:
		normalized = strings.TrimPrefix(normalized, "entity://")
		_, ok := model.EntityTypes[normalized]
		return normalized, ok
	case TargetKindRelation:
		normalized = strings.TrimPrefix(normalized, "relation://")
		for _, relation := range model.Relations {
			if relation.Type == normalized {
				return normalized, true
			}
		}
	}
	return normalized, false
}
