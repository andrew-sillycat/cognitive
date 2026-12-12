package ontologydesign

import (
	"regexp"
	"strings"

	"dintal.io/ontology/schema"
)

var datasetID = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`)

// Alias normalization is only for validation. Never rewrite an imported
// cardinality when the author edits unrelated fields.
func cardinality(value string) string {
	switch value {
	case "1:1", "one_to_one":
		return "1:1"
	case "1:N", "one_to_many":
		return "1:N"
	case "N:1", "many_to_one":
		return "N:1"
	case "M:N", "N:M", "many_to_many":
		return "M:N"
	default:
		return ""
	}
}

func validateMapping(m *schema.OntologyModel, r schema.RelationDef) error {
	b := r.Mapping
	if b == nil {
		return nil
	}
	card := cardinality(r.Cardinality)
	bridge := b.BridgeEntity != "" || b.SourceLink != "" || b.TargetLink != ""
	fields := b.SourceField != "" || b.TargetField != ""
	switch b.Mode {
	case "direct":
		if bridge || fields || b.Dataset != "" {
			return invalid("直接定义关系不能携带来源或桥接参数")
		}
	case "join_table":
		if card != "M:N" || bridge || !datasetID.MatchString(b.Dataset) {
			return invalid("关联表只适用于多对多关系，请选择有效的数据集并移除桥接参数")
		}
		if !sourceColumn.MatchString(b.SourceField) || !sourceColumn.MatchString(b.TargetField) ||
			strings.TrimSpace(b.SourceField) == "" || strings.TrimSpace(b.TargetField) == "" ||
			strings.TrimSpace(b.SourceField) == strings.TrimSpace(b.TargetField) {
			return invalid("请选择两列不同的起点和终点对象 ID")
		}
	case "foreign_key":
		if card == "" || card == "M:N" || bridge || b.Dataset != "" {
			return invalid("外键只适用于一对一、一对多或多对一关系，请移除数据集和桥接参数")
		}
		src, dst := m.EntityTypes[r.SourceEntity], m.EntityTypes[r.TargetEntity]
		left, right := src.Properties[b.SourceField], dst.Properties[b.TargetField]
		if !scalarType(left.Type) || left.Type != right.Type || left.Cardinality == schema.CardinalityMany || right.Cardinality == schema.CardinalityMany {
			return invalid("外键两端须为已声明、类型一致的单值属性")
		}
		srcKey := len(src.IdentityFields) == 1 && src.IdentityFields[0] == b.SourceField
		dstKey := len(dst.IdentityFields) == 1 && dst.IdentityFields[0] == b.TargetField
		if card == "1:N" && !srcKey || card == "N:1" && !dstKey || card == "1:1" && !srcKey && !dstKey {
			return invalid("外键映射中一方须使用单字段主键，一对一时至少一端须使用主键")
		}
	case "backing_object":
		if card != "M:N" || b.Dataset != "" || fields {
			return invalid("桥接对象只适用于多对多关系，请移除数据集和列参数")
		}
		if _, ok := m.EntityTypes[b.BridgeEntity]; !ok || b.SourceLink == b.TargetLink {
			return invalid("请选择已声明的桥接对象和两条不同的关系")
		}
		check := func(link, endpoint string) bool {
			i, count := findRelation(m, link)
			if link == "" || link == r.Type || count != 1 {
				return false
			}
			leg := m.Relations[i]
			return !readonly(m, leg, count) && leg.SourceEntity == b.BridgeEntity &&
				leg.TargetEntity == endpoint && cardinality(leg.Cardinality) == "N:1"
		}
		if !check(b.SourceLink, r.SourceEntity) || !check(b.TargetLink, r.TargetEntity) {
			return invalid("两条关系须分别从同一桥接对象以多对一指向起点和终点")
		}
	default:
		return invalid("不支持此关系映射方式")
	}
	return nil
}
