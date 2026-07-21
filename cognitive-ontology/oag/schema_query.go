package oag

import (
	"fmt"
	"sort"
	"strings"

	"dintal.io/ontology/schema"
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
	if err := et.NormalizeObjectFeatures(); err != nil {
		return nil, &QueryError{Code: ErrInvalidFeature, Message: err.Error()}
	}

	alias := et.Alias
	if alias == "" {
		alias = entityType
	}

	var items []SchemaItem
	var lines []string
	lines = append(lines, fmt.Sprintf("## %s（%s）\n", alias, entityType))
	lines = append(lines, "| 特征 | 字段名 | 类型 / 模态 | 承载 | 数据来源 | 说明 |")
	lines = append(lines, "|------|--------|-------------|------|----------|------|")

	featureNames := make([]string, 0, len(et.Properties))
	for name := range et.Properties {
		featureNames = append(featureNames, name)
	}
	sort.Strings(featureNames)
	for _, key := range featureNames {
		prop := et.Properties[key]
		prop.NormalizeFederatedFeature()
		label := prop.DisplayLabel
		if prop.Semantic != nil && prop.Semantic.Alias != "" {
			label = prop.Semantic.Alias
		}
		if label == "" {
			label = key
		}
		typStr := localizeType(prop.Type)
		supply := localizeSupply(prop.Supply.Kind)
		desc := prop.Description
		if prop.Semantic != nil && prop.Semantic.Description != "" {
			desc = prop.Semantic.Description
		}
		if desc == "" {
			desc = "-"
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %s / %s | %s | %s | %s |", label, key, typStr, prop.Modality, prop.Carrier, supply, desc))

		items = append(items, SchemaItem{
			Name:  key,
			Alias: label,
			Type:  prop.Type,
			Extra: map[string]any{
				"supply": prop.Supply.Kind, "description": desc, "required": prop.Required,
				"modality": prop.Modality, "cardinality": prop.Cardinality, "carrier": prop.Carrier,
				"temporality": prop.Temporality, "binding_ref": prop.BindingRef, "projections": prop.Projections,
			},
		})
	}

	lines = append(lines, fmt.Sprintf("\n共 %d 个对象特征。", len(et.Properties)))

	return &OAGQueryResult{
		Schema: &SchemaResult{
			Concept: "Features",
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
// Target.MetaConcept 指定概念: EntityTypes / Relations / BoundMappings /
// Features / Properties(兼容) / StorageBindings / Capabilities。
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
		for i, name := range sortedEntityTypeNames(s.ontology.EntityTypes) {
			td := s.ontology.EntityTypes[name]
			alias := td.Alias
			if alias == "" {
				alias = name
			}
			featureCount := ontologyFeatureCount(td)
			domain := td.CognitiveDomain
			line := fmt.Sprintf("%d. **%s**（%s）— %d 个对象特征", i+1, alias, name, featureCount)
			if domain != "" {
				line += "，领域: " + domain
			}
			if td.Description != "" {
				line += "，" + td.Description
			}
			lines = append(lines, line)
			items = append(items, SchemaItem{Name: name, Alias: alias, Type: "entity_type", Extra: map[string]any{"feature_count": featureCount, "prop_count": featureCount, "domain": domain}})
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
		sourceNames := make([]string, 0, len(sources))
		for name := range sources {
			sourceNames = append(sourceNames, name)
		}
		sort.Strings(sourceNames)
		for i, name := range sourceNames {
			types := sources[name]
			sort.Strings(types)
			line := fmt.Sprintf("%d. **%s** — 供给实体: %s", i+1, name, strings.Join(types, ", "))
			lines = append(lines, line)
			items = append(items, SchemaItem{Name: name, Type: "bound_source", Extra: map[string]any{"entity_types": types}})
		}

	case "Features", "Properties":
		totalFeatures := 0
		for _, td := range s.ontology.EntityTypes {
			totalFeatures += ontologyFeatureCount(td)
		}
		lines = append(lines, fmt.Sprintf("当前本体模型共定义了 %d 个对象特征（分布在 %d 个对象类型中）：\n", totalFeatures, len(s.ontology.EntityTypes)))
		for _, name := range sortedEntityTypeNames(s.ontology.EntityTypes) {
			td := s.ontology.EntityTypes[name]
			alias := td.Alias
			if alias == "" {
				alias = name
			}
			count := ontologyFeatureCount(td)
			lines = append(lines, fmt.Sprintf("- **%s**（%s）：%d 个对象特征", alias, name, count))
			items = append(items, SchemaItem{Name: name, Alias: alias, Type: "entity_type", Extra: map[string]any{"feature_count": count, "prop_count": count}})
		}

	case "StorageBindings":
		bindings := append([]schema.StorageBindingDef(nil), s.ontology.StorageBindings...)
		sort.Slice(bindings, func(i, j int) bool { return bindings[i].Ref < bindings[j].Ref })
		lines = append(lines, fmt.Sprintf("当前本体模型共声明了 %d 个特征存储绑定：\n", len(bindings)))
		for i, binding := range bindings {
			line := fmt.Sprintf("%d. **%s** — %s.%s → %s", i+1, binding.Ref, binding.EntityType, binding.Feature, binding.ConnectorRef)
			if binding.Freshness != "" {
				line += "，freshness: " + binding.Freshness
			}
			if binding.Consistency != "" {
				line += "，consistency: " + binding.Consistency
			}
			lines = append(lines, line)
			items = append(items, SchemaItem{Name: binding.Ref, Type: "storage_binding", Extra: map[string]any{
				"entity_type": binding.EntityType, "feature": binding.Feature,
				"connector_ref": binding.ConnectorRef, "locator": binding.Locator,
				"freshness": binding.Freshness, "consistency": binding.Consistency,
				"capabilities": binding.Capabilities,
			}})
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

func sortedEntityTypeNames(entityTypes map[string]schema.EntityTypeDef) []string {
	names := make([]string, 0, len(entityTypes))
	for name := range entityTypes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func ontologyFeatureCount(entity schema.EntityTypeDef) int {
	names := make(map[string]struct{}, len(entity.Properties)+len(entity.Features))
	for name := range entity.Properties {
		names[name] = struct{}{}
	}
	for name := range entity.Features {
		names[name] = struct{}{}
	}
	return len(names)
}
