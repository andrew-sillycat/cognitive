package cognitive

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/ontology/schema"
)

// LineageGraphResponse B-07 来历图谱响应。
type LineageGraphResponse struct {
	EntityType    string              `json:"entity_type"`
	IdentityField LineageIdentityField `json:"identity_field"`
	Sources       []LineageSource     `json:"sources"`
	Gaps          []SourceGap         `json:"gaps"`
}

// LineageIdentityField 主键信息。
type LineageIdentityField struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Label string `json:"label"`
}

// LineageSource 来历图谱中的数据源卡片。
type LineageSource struct {
	Key                 string             `json:"key"`
	Name                string             `json:"name"`
	ProviderType        string             `json:"provider_type"`
	IsPrimary           bool               `json:"is_primary"`
	IdentityMap         LineageIdentityMap  `json:"identity_map"`
	SuppliedCognitions  []string           `json:"supplied_cognitions"`
	SuppliedCount       int                `json:"supplied_count"`
	Schedule            string             `json:"schedule"`
	LastSync            *string            `json:"last_sync"`
}

// LineageIdentityMap 结构化身份映射。
type LineageIdentityMap struct {
	SourceField string `json:"source_field"`
	TargetField string `json:"target_field"`
	MatchMode   string `json:"match_mode"`
	Label       string `json:"label"`
	PathPattern string `json:"path_pattern,omitempty"`
}

// GetLineageGraph B-07: 返回来历图谱完整数据（供 Web 渲染 SVG 连线图）。
func (s *EntityWorkbenchService) GetLineageGraph(ctx context.Context, entityType string) (*LineageGraphResponse, error) {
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

	// 主键
	idField := LineageIdentityField{Label: "主识别键"}
	if len(et.IdentityFields) > 0 {
		idField.Key = et.IdentityFields[0]
		if prop, ok := et.Properties[idField.Key]; ok {
			idField.Type = prop.Type
		}
	}

	// 构建 source → 供给的属性列表
	sourceSupplied := make(map[string][]string)
	for _, bs := range et.BoundSources {
		for _, target := range bs.FieldMap {
			sourceSupplied[bs.Key] = append(sourceSupplied[bs.Key], target)
		}
	}
	for _, b := range bindings {
		for _, target := range b.FieldMap {
			sourceSupplied[b.Key] = append(sourceSupplied[b.Key], target)
		}
	}

	// 构建 sources
	seen := make(map[string]bool)
	sources := make([]LineageSource, 0)

	// 从本体 BoundSources
	for i, bs := range et.BoundSources {
		seen[bs.Key] = true
		supplied := sourceSupplied[bs.Key]
		sort.Strings(supplied)

		sources = append(sources, LineageSource{
			Key:                bs.Key,
			Name:               bs.Key,
			ProviderType:       providerTypeLabel(bs.ProviderType),
			IsPrimary:          i == 0, // 第一个为 primary
			IdentityMap:        buildLineageIdentityMap(bs, et.IdentityFields),
			SuppliedCognitions: supplied,
			SuppliedCount:      len(supplied),
			Schedule:           deriveScheduleText(bs.ProviderType),
			LastSync:           nil,
		})
	}

	// 从 BindingStore 补充
	for _, b := range bindings {
		if seen[b.Key] {
			continue
		}
		seen[b.Key] = true
		supplied := sourceSupplied[b.Key]
		sort.Strings(supplied)

		sources = append(sources, LineageSource{
			Key:                b.Key,
			Name:               b.Key,
			ProviderType:       providerTypeLabel(b.ProviderType),
			IsPrimary:          false,
			IdentityMap:        buildLineageIdentityMap(*b, et.IdentityFields),
			SuppliedCognitions: supplied,
			SuppliedCount:      len(supplied),
			Schedule:           deriveScheduleText(b.ProviderType),
			LastSync:           nil,
		})
	}

	// 缺口
	allCovered := make(map[string]bool)
	for _, props := range sourceSupplied {
		for _, p := range props {
			allCovered[p] = true
		}
	}
	gaps := make([]SourceGap, 0)
	for pname, prop := range et.Properties {
		if prop.Supply.Kind == schema.SupplySourced && !allCovered[pname] {
			gaps = append(gaps, SourceGap{
				Key:     pname,
				Message: pname + " 尚无来历 — 需在建模时为该认知配置数据源映射",
			})
		}
	}
	sort.Slice(gaps, func(i, j int) bool { return gaps[i].Key < gaps[j].Key })

	return &LineageGraphResponse{
		EntityType:    entityType,
		IdentityField: idField,
		Sources:       sources,
		Gaps:          gaps,
	}, nil
}

func buildLineageIdentityMap(bs schema.SourceBindingDef, identityFields []string) LineageIdentityMap {
	target := ""
	if len(identityFields) > 0 {
		target = identityFields[0]
	}
	source := ""
	matchMode := "exact"
	for sf := range bs.IdentityMap {
		source = sf
		break
	}
	label := "精确"
	if source == "" && target != "" {
		source = target
		label = "定义"
	}
	return LineageIdentityMap{
		SourceField: source,
		TargetField: target,
		MatchMode:   matchMode,
		Label:       label,
	}
}

func deriveScheduleText(providerType string) string {
	if providerType == schema.ProviderExpert {
		return "手动录入"
	}
	return "每日增量"
}
