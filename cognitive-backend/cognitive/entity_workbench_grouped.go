package cognitive

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/ontology/schema"
)

// CognitionGroup B-05 按数据源分组的认知列表。
type CognitionGroup struct {
	SourceKey   string          `json:"source_key"`
	SourceName  string          `json:"source_name"`
	SourceType  string          `json:"source_type"`
	IdentityMap string          `json:"identity_map"`
	Cognitions  []CognitionCard `json:"cognitions"`
}

// CognitionGroupedResponse B-05 分组版响应。
type CognitionGroupedResponse struct {
	EntityType string           `json:"entity_type"`
	Groups     []CognitionGroup `json:"groups"`
	Total      int              `json:"total"`
}

// ListCognitionsGrouped B-05: 认知按数据源分组返回。
func (s *EntityWorkbenchService) ListCognitionsGrouped(ctx context.Context, entityType string) (*CognitionGroupedResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	bindings, err := s.store.ListBindings(ctx, entityType)
	if err != nil {
		return nil, err
	}
	coveredBy := buildCoveredByMap(bindings)
	// BoundSources 也贡献覆盖
	for _, bs := range et.BoundSources {
		for _, target := range bs.FieldMap {
			coveredBy[target] = append(coveredBy[target], bs.Key)
		}
	}

	instanceCount := s.countInstances(ctx, entityType)
	overlays, _ := s.overlays.GetOverlays(ctx, entityType)

	// 构建 source_key → 属性 key 列表 的反向映射
	sourceToProps := make(map[string][]string)
	for key, prop := range et.Properties {
		switch prop.Supply.Kind {
		case schema.SupplySourced:
			assigned := false
			if keys := coveredBy[key]; len(keys) > 0 {
				for _, sk := range keys {
					sourceToProps[sk] = append(sourceToProps[sk], key)
					assigned = true
				}
			}
			if !assigned {
				sourceToProps["_gap"] = append(sourceToProps["_gap"], key)
			}
		case schema.SupplyDerived:
			sourceToProps["_derived"] = append(sourceToProps["_derived"], key)
		case schema.SupplyExpert:
			sourceToProps["_expert"] = append(sourceToProps["_expert"], key)
		default:
			// declared/relational/stateful/none → 按 supply_kind 分组
			sourceToProps["_"+prop.Supply.Kind] = append(sourceToProps["_"+prop.Supply.Kind], key)
		}
	}

	// 构建 source 元数据
	sourceMeta := make(map[string]sourceInfo)
	for _, bs := range et.BoundSources {
		sourceMeta[bs.Key] = sourceInfo{
			name:        bs.Key,
			sourceType:  providerTypeLabel(bs.ProviderType),
			identityMap: buildIdentityMapText(bs.IdentityMap, et.IdentityFields),
		}
	}
	for _, b := range bindings {
		if _, ok := sourceMeta[b.Key]; !ok {
			sourceMeta[b.Key] = sourceInfo{
				name:        b.Key,
				sourceType:  providerTypeLabel(b.ProviderType),
				identityMap: buildIdentityMapText(b.IdentityMap, et.IdentityFields),
			}
		}
	}
	// 虚拟分组元数据
	sourceMeta["_derived"] = sourceInfo{name: "推导/计算", sourceType: "derived", identityMap: ""}
	sourceMeta["_expert"] = sourceInfo{name: "专家经验", sourceType: "expert · 类型级", identityMap: ""}
	sourceMeta["_declared"] = sourceInfo{name: "声明值", sourceType: "declared", identityMap: ""}
	sourceMeta["_gap"] = sourceInfo{name: "未接入", sourceType: "gap", identityMap: ""}

	// 组装分组
	groups := make([]CognitionGroup, 0)
	for sk, propKeys := range sourceToProps {
		sort.Strings(propKeys)
		cards := make([]CognitionCard, 0, len(propKeys))
		for _, key := range propKeys {
			prop := et.Properties[key]
			card := buildCognitionCard(key, prop, coveredBy, overlays, instanceCount, et.IdentityFields)
			cards = append(cards, card)
		}

		meta := sourceMeta[sk]
		groups = append(groups, CognitionGroup{
			SourceKey:   sk,
			SourceName:  meta.name,
			SourceType:  meta.sourceType,
			IdentityMap: meta.identityMap,
			Cognitions:  cards,
		})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].SourceKey < groups[j].SourceKey })

	total := 0
	for _, g := range groups {
		total += len(g.Cognitions)
	}

	return &CognitionGroupedResponse{
		EntityType: entityType,
		Groups:     groups,
		Total:      total,
	}, nil
}

type sourceInfo struct {
	name        string
	sourceType  string
	identityMap string
}
