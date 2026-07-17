package oag

import (
	"fmt"
	"strings"
)

// querySchemaLookup 查某实体类型的属性定义。
// Target.EntityTypes[0] 指定实体类型。
func (s *Service) querySchemaLookup(req QueryRequest) (*OAGQueryResult, error) {
	if s.ontology == nil {
		return nil, &QueryError{Code: ErrRegistryUnavailable, Message: "ontology model not loaded"}
	}
	if len(req.Target.EntityTypes) == 0 {
		return nil, &QueryError{Code: ErrInvalidQueryType, Message: "schema_lookup requires target.entity_types[0]"}
	}

	entityType := req.Target.EntityTypes[0]
	et, ok := s.ontology.EntityTypes[entityType]
	if !ok {
		return nil, &QueryError{Code: ErrInvalidQueryType, Message: fmt.Sprintf("entity type %q not found in schema", entityType)}
	}

	alias := et.Alias
	if alias == "" {
		alias = entityType
	}

	var items []SchemaItem
	var lines []string
	lines = append(lines, fmt.Sprintf("## %s（%s）\n", alias, entityType))
	lines = append(lines, "| 属性 | 字段名 | 类型 | 数据来源 | 说明 |")
	lines = append(lines, "|------|--------|------|----------|------|")

	for key, prop := range et.Properties {
		label := prop.DisplayLabel
		if label == "" {
			label = key
		}
		typStr := localizeType(prop.Type)
		supply := localizeSupply(prop.Supply.Kind)
		desc := prop.Description
		if desc == "" {
			desc = "-"
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s |", label, key, typStr, supply, desc))

		items = append(items, SchemaItem{
			Name:  key,
			Alias: label,
			Type:  prop.Type,
			Extra: map[string]any{"supply": prop.Supply.Kind, "description": prop.Description},
		})
	}

	lines = append(lines, fmt.Sprintf("\n共 %d 个属性。", len(et.Properties)))

	return &OAGQueryResult{
		Schema: &SchemaResult{
			Concept: "Properties",
			Answer:  strings.Join(lines, "\n"),
			Items:   items,
			Source:  "ontology_model",
		},
	}, nil
}

// localizeType 属性类型中文化。
func localizeType(t string) string {
	switch t {
	case "string", "text":
		return "文本"
	case "date":
		return "日期"
	case "datetime":
		return "时间"
	case "number", "int", "integer", "float":
		return "数值"
	case "boolean", "bool":
		return "布尔"
	case "enum":
		return "枚举"
	case "json", "object":
		return "对象"
	case "array", "list":
		return "列表"
	default:
		return t
	}
}

// localizeSupply 数据供给方式中文化。
func localizeSupply(s string) string {
	switch s {
	case "declared", "":
		return "人工录入"
	case "crawler", "crawled":
		return "爬虫采集"
	case "derived", "computed":
		return "系统推导"
	case "imported":
		return "批量导入"
	case "api":
		return "接口同步"
	case "sourced":
		return "系统对接"
	default:
		return s
	}
}

// querySchemaMeta 查系统元本体概念。
// Target.MetaConcept 指定概念: EntityTypes / Relations / BoundMappings / Properties / Capabilities
func (s *Service) querySchemaMeta(req QueryRequest) (*OAGQueryResult, error) {
	if s.ontology == nil {
		return nil, &QueryError{Code: ErrRegistryUnavailable, Message: "ontology model not loaded"}
	}
	concept := req.Target.MetaConcept
	if concept == "" {
		return nil, &QueryError{Code: ErrInvalidQueryType, Message: "schema_meta requires target.meta_concept"}
	}

	var items []SchemaItem
	var lines []string

	switch concept {
	case "EntityTypes":
		lines = append(lines, fmt.Sprintf("当前本体模型（%s@%s）共定义了 %d 个业务实体类型：\n", s.ontology.Domain, s.ontology.Version, len(s.ontology.EntityTypes)))
		i := 0
		for name, td := range s.ontology.EntityTypes {
			i++
			alias := td.Alias
			if alias == "" {
				alias = name
			}
			propCount := len(td.Properties)
			domain := td.CognitiveDomain
			line := fmt.Sprintf("%d. **%s**（%s）— %d 个属性", i, alias, name, propCount)
			if domain != "" {
				line += "，领域: " + domain
			}
			if td.Description != "" {
				line += "，" + td.Description
			}
			lines = append(lines, line)
			items = append(items, SchemaItem{Name: name, Alias: alias, Type: "entity_type", Extra: map[string]any{"prop_count": propCount, "domain": domain}})
		}

	case "Relations":
		lines = append(lines, fmt.Sprintf("当前本体模型共定义了 %d 个关系类型：\n", len(s.ontology.Relations)))
		for i, rel := range s.ontology.Relations {
			alias := rel.Alias
			if alias == "" {
				alias = rel.Type
			}
			line := fmt.Sprintf("%d. **%s**（%s）— %s → %s，基数: %s", i+1, alias, rel.Type, rel.SourceEntity, rel.TargetEntity, rel.Cardinality)
			lines = append(lines, line)
			items = append(items, SchemaItem{Name: rel.Type, Alias: alias, Type: "relation", Extra: map[string]any{"source": rel.SourceEntity, "target": rel.TargetEntity, "cardinality": rel.Cardinality}})
		}

	case "BoundMappings":
		sources := map[string][]string{}
		for typeName, td := range s.ontology.EntityTypes {
			for _, bs := range td.BoundMappings {
				sourceName := bs.Key
				if bs.Descriptor != nil {
					if src := bs.Descriptor["source"]; src != "" {
						sourceName = src + "（" + bs.Key + "）"
					}
				}
				sources[sourceName] = append(sources[sourceName], typeName)
			}
		}
		lines = append(lines, fmt.Sprintf("当前本体模型共接入 %d 个数据源：\n", len(sources)))
		i := 0
		for name, types := range sources {
			i++
			line := fmt.Sprintf("%d. **%s** — 供给实体: %s", i, name, strings.Join(types, ", "))
			lines = append(lines, line)
			items = append(items, SchemaItem{Name: name, Type: "bound_source", Extra: map[string]any{"entity_types": types}})
		}

	case "Properties":
		totalProps := 0
		for _, td := range s.ontology.EntityTypes {
			totalProps += len(td.Properties)
		}
		lines = append(lines, fmt.Sprintf("当前本体模型共定义了 %d 个属性（分布在 %d 个实体类型中）：\n", totalProps, len(s.ontology.EntityTypes)))
		for name, td := range s.ontology.EntityTypes {
			alias := td.Alias
			if alias == "" {
				alias = name
			}
			lines = append(lines, fmt.Sprintf("- **%s**（%s）：%d 个属性", alias, name, len(td.Properties)))
			items = append(items, SchemaItem{Name: name, Alias: alias, Type: "entity_type", Extra: map[string]any{"prop_count": len(td.Properties)}})
		}

	case "Capabilities":
		lines = append(lines, fmt.Sprintf("当前本体模型共定义了 %d 个平台能力：\n", len(s.ontology.Capabilities)))
		for i, cap := range s.ontology.Capabilities {
			line := fmt.Sprintf("%d. **%s**（%s）", i+1, cap.Name, cap.ID)
			if cap.NLDefinition != "" {
				line += " — " + cap.NLDefinition
			}
			lines = append(lines, line)
			items = append(items, SchemaItem{Name: cap.ID, Alias: cap.Name, Type: "capability", Description: cap.NLDefinition})
		}

	default:
		return nil, &QueryError{Code: ErrInvalidQueryType, Message: fmt.Sprintf("unknown meta concept: %s", concept)}
	}

	return &OAGQueryResult{
		Schema: &SchemaResult{
			Concept: concept,
			Answer:  strings.Join(lines, "\n"),
			Items:   items,
			Source:  "ontology_model",
		},
	}, nil
}
