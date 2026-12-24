package snapshot

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strings"

	"dintal.io/harvest/foundry/datasupply/domain"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// RelationCatalog reads dataset profiles only. No relationship instances are
// created, counted or approved by the model activation check.
type RelationCatalog interface {
	Get(context.Context, string) (*domain.Dataset, error)
}

type RelationSourceCheck struct {
	Status string `json:"status"` // blocked | empty | checked | warning
	Detail string `json:"detail"`
}

func blocked(reason string) RelationSourceCheck { return RelationSourceCheck{"blocked", reason} }

// CheckRelationSources is shared by the design projection and SwitchActive.
// Re-read the catalog per request. A saved draft is never evidence of readiness.
func CheckRelationSources(ctx context.Context, m *schema.OntologyModel, catalog RelationCatalog) map[string]RelationSourceCheck {
	results := map[string]RelationSourceCheck{}
	profiles := map[string]*domain.Dataset{}
	counts := map[string]int{}
	for _, r := range m.Relations {
		counts[r.Type]++
	}
	for _, r := range m.Relations {
		if schema.RelationCardinalityCode(r.Cardinality) != "M:N" {
			continue
		}
		b := r.Mapping
		switch {
		case counts[r.Type] != 1:
			results[r.Type] = blocked("关系标识重复，请在模型包中区分后再绑定。")
		case b != nil && b.Mode == "backing_object":
			if err := ValidateBackingObject(m, r); err != nil {
				results[r.Type] = blocked(err.Error())
			} else {
				results[r.Type] = RelationSourceCheck{"checked", "中间对象和两条 N:1 关系有效，无需额外关联表。"}
			}
		case (b == nil || b.Mode == "direct") && (r.LinkKind == schema.LinkKindDerivedClue || r.Derivation != (schema.RelationDerivationDef{}) || r.Discovery.Rule != "" || (r.Discovery.Mode != "" && r.Discovery.Mode != "explicit" && r.Discovery.Mode != "explicit_human_only")):
			results[r.Type] = RelationSourceCheck{"warning", "沿用已有推导定义，需另行核对规则输入。"}
		case b == nil || b.Mode == "direct" || b.Mode == "unconfigured" || b.Mode == "":
			results[r.Type] = blocked("请选择或生成关联表，或指定中间对象及两条关联关系。")
		case b.Mode == "api" || b.Mode == "manual":
			results[r.Type] = RelationSourceCheck{"warning", "沿用已有写入渠道，尚未验证实际供数。"}
		case b.Mode != "join_table":
			results[r.Type] = blocked("多对多关系不能使用单列外键，请选择关联数据集。")
		default:
			if _, ok := profiles[b.Dataset]; !ok && catalog != nil && b.Dataset != "" {
				d, err := catalog.Get(ctx, b.Dataset)
				if err == nil {
					profiles[b.Dataset] = d
				} else {
					profiles[b.Dataset] = nil
				}
			}
			check := checkJoinProfile(r, profiles[b.Dataset])
			if check.Status != "blocked" {
				if message := checkKeyTypes(m, r, profiles[b.Dataset]); message != "" {
					check = blocked(message)
				}
			}
			results[r.Type] = check
		}
	}
	return results
}

// ValidateBackingObject uses the same two legs in the editor and the pack
// check. An object-backed link does not require an additional join dataset.
func ValidateBackingObject(m *schema.OntologyModel, r schema.RelationDef) error {
	b := r.Mapping
	if m == nil || b == nil || b.Mode != "backing_object" || schema.RelationCardinalityCode(r.Cardinality) != "M:N" || b.Dataset != "" || b.SourceField != "" || b.TargetField != "" {
		return fmt.Errorf("中间对象只适用于多对多关系，请移除数据集和列参数")
	}
	if _, ok := m.EntityTypes[b.BridgeEntity]; !ok || b.SourceLink == b.TargetLink || b.SourceLink == "" || b.TargetLink == "" {
		return fmt.Errorf("请选择已声明的中间对象和两条不同的关系")
	}
	for _, end := range []struct {
		key, entity string
		union       []string
	}{{b.SourceLink, r.SourceEntity, r.SourceTypes}, {b.TargetLink, r.TargetEntity, r.TargetTypes}} {
		count := 0
		expected := concreteTypes(m, end.entity, end.union)
		for _, leg := range m.Relations {
			if leg.Type != end.key {
				continue
			}
			count++
			card := schema.RelationCardinalityCode(leg.Cardinality)
			if leg.Type == r.Type || leg.SourceEntity != b.BridgeEntity || len(leg.SourceTypes) != 0 || (card != "N:1" && card != "M:N") ||
				(leg.Mapping != nil && leg.Mapping.Mode == "backing_object") || len(expected) == 0 || !maps.Equal(expected, concreteTypes(m, leg.TargetEntity, leg.TargetTypes)) {
				return fmt.Errorf("承载关系 %s 须从中间对象指向相同的具体端点集合，基数限 N:1 或 M:N", leg.Type)
			}
		}
		if count != 1 {
			return fmt.Errorf("中间对象引用的关系 %s 缺失或重名", end.key)
		}
	}
	return nil
}

func concreteTypes(m *schema.OntologyModel, single string, union []string) map[string]bool {
	if single != "" {
		if len(union) > 0 {
			return nil
		}
		union = []string{single}
	}
	types := map[string]bool{}
	for _, name := range union {
		members := m.ExpandSubjectTypes(name)
		if len(members) == 0 {
			return nil
		}
		for _, member := range members {
			types[member] = true
		}
	}
	return types
}

func keyType(typ string) string {
	switch typ {
	case "int", "int64", "long", "integer":
		return "integer"
	case "string", "text":
		return "string"
	case "boolean", "bool":
		return "boolean"
	}
	return typ
}

func checkKeyTypes(m *schema.OntologyModel, r schema.RelationDef, d *domain.Dataset) string {
	if d == nil {
		return ""
	}
	for _, end := range []struct{ entity, column string }{{r.SourceEntity, r.Mapping.SourceField}, {r.TargetEntity, r.Mapping.TargetField}} {
		e, ok := m.EntityTypes[end.entity]
		if !ok {
			continue
		} // Imported polymorphic links use canonical entity IDs.
		if len(e.IdentityFields) != 1 {
			return "两列关联表要求两端各有一个单字段主键。"
		}
		pk := e.IdentityFields[0]
		expected := e.Properties[pk].Type
		for _, f := range d.Schema.Fields {
			if f.Name != end.column {
				continue
			}
			if expected == "" || f.Type == "" || keyType(f.Type) != keyType(expected) {
				return fmt.Sprintf("列 %s 的类型与 %s.%s 的主键类型 %s 不符。", f.Name, end.entity, pk, expected)
			}
			if d.DataSourceID == "ds_ontology_joins" && f.MappedTo != end.entity+"."+pk {
				return fmt.Sprintf("列 %s 为其他对象生成，请重新选择。", f.Name)
			}
		}
	}
	return ""
}

func checkJoinProfile(r schema.RelationDef, d *domain.Dataset) RelationSourceCheck {
	b := r.Mapping
	if d == nil || d.ID != b.Dataset || d.ID == "" || d.DataSourceID == "" || (d.Status != domain.StatusParsed && d.Status != domain.StatusImported) || d.RowCount < len(d.Rows) {
		return blocked("无法验证数据集，请选择已解析且可用的数据集。")
	}
	if b.BridgeEntity != "" || b.SourceLink != "" || b.TargetLink != "" {
		return blocked("关联表不可同时配置中间对象。")
	}
	// Identity properties distinguish multiple edges for a single endpoint pair.
	keys := append([]string{b.SourceField, b.TargetField}, r.IdentityProps...)
	fields := map[string]int{}
	for _, f := range d.Schema.Fields {
		fields[f.Name]++
	}
	required := map[string]bool{}
	for _, k := range keys {
		if strings.TrimSpace(k) == "" || k != strings.TrimSpace(k) || required[k] {
			return blocked("起点、终点和身份属性须分别对应不同的非空列。")
		}
		required[k] = true
	}
	for _, p := range r.Properties {
		if p.Required {
			required[p.Name] = true
		}
	}
	for k := range required {
		if fields[k] != 1 {
			return blocked(fmt.Sprintf("数据集缺少或重复列「%s」。", k))
		}
	}
	if d.RowCount == 0 {
		return RelationSourceCheck{"empty", "列映射有效，来源为 0 行。当前没有来源记录。"}
	}
	if len(d.Rows) == 0 {
		return blocked("来源包含记录但没有可核验的样本，请重新解析数据集。")
	}
	seen := map[string]int{}
	for i, row := range d.Rows {
		for k := range required {
			if strings.TrimSpace(row[k]) == "" {
				return blocked(fmt.Sprintf("样本第 %d 行的「%s」为空。", i+1, k))
			}
		}
		values := make([]string, len(keys))
		for j, k := range keys {
			values[j] = strings.TrimSpace(row[k])
		}
		key, _ := json.Marshal(values)
		if line := seen[string(key)]; line != 0 {
			return blocked(fmt.Sprintf("样本第 %d 行与第 %d 行的关系键重复，请核对两端及身份属性。", i+1, line))
		}
		seen[string(key)] = i + 1
	}
	return RelationSourceCheck{"checked", fmt.Sprintf("来源共 %d 行，列映射及 %d 行样本通过。未核对全量对象或写入关系。", d.RowCount, len(d.Rows))}
}
