package cognitive

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/ontology/schema"
)

// SourceSupplyService 来源供给覆盖只读聚合（架构 [事实消费] SourceSupplyView / G4）。
//
// 按 EntityType 聚合：每个属性的来历轴（supply_kind）× 是否被 bound_sources 覆盖，
// 加上该实体的 binding 列表与缺口清单。纯读派生，数据全部来自本体 Snapshot + BindingStore，
// 不触发采集、不读 SupplyRun 运行时（health Phase 1 恒 unmeasured）。
type SourceSupplyService struct {
	snapshot SnapshotProvider
	store    BindingStore
}

func NewSourceSupplyService(snapshot SnapshotProvider, store BindingStore) *SourceSupplyService {
	return &SourceSupplyService{snapshot: snapshot, store: store}
}

// coverage_status 取值（与 contract Shared Enums 对齐）。
const (
	coverageCovered     = "covered"
	coveragePartial     = "partial"
	coverageMissing     = "missing"
	coverageNotRequired = "not_required"
)

const (
	healthUnmeasured = "unmeasured"
	gapSourceGap     = "source_gap"
	gapSeverityMed   = "medium"
)

// PropertyCoverageView 单属性的来源供给覆盖。
type PropertyCoverageView struct {
	Key               string   `json:"key"`
	Label             string   `json:"label"`
	SupplyKind        string   `json:"supply_kind"`
	CoverageStatus    string   `json:"coverage_status"`
	SourceBindingKeys []string `json:"source_binding_keys"`
}

// RelationCoverageView 关系覆盖。Phase 1 占位：关系供给走 RelationDiscovery/Derivation，
// 不经 SourceBinding.field_map（见 Q-004），故 coverage_status 恒 not_required。
type RelationCoverageView struct {
	Type              string   `json:"type"`
	TargetEntity      string   `json:"target_entity"`
	CoverageStatus    string   `json:"coverage_status"`
	SourceBindingKeys []string `json:"source_binding_keys"`
}

// SourceBindingBriefView source-coverage 里的 binding 概要。health Phase 1 恒 unmeasured。
// LastSuccessAt 来自 SupplyRun 读数，Phase 1 未接，恒 null（指针）。
type SourceBindingBriefView struct {
	Key           string  `json:"key"`
	Name          string  `json:"name"`
	ProviderType  string  `json:"provider_type"`
	HealthStatus  string  `json:"health_status"`
	LastSuccessAt *string `json:"last_success_at"`
}

// CoverageGapView 覆盖缺口。Phase 1 只产 source_gap（sourced 属性无 binding 覆盖）。
type CoverageGapView struct {
	ID               string `json:"id"`
	Type             string `json:"type"`
	Severity         string `json:"severity"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	AffectedProperty string `json:"affected_property,omitempty"`
}

// AffectedScenarioView 受来源覆盖缺口影响的业务场景。Phase 1 不做场景影响计算，恒空数组。
type AffectedScenarioView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Impact string `json:"impact"`
}

// CoverageHealthView 实体级健康摘要。Phase 1 由覆盖缺口推导，不读 SupplyRun。
// AffectedScenarios Phase 1 恒空数组（非 nil），前端可安全读 .length。
type CoverageHealthView struct {
	Status            string                 `json:"status"`
	Summary           string                 `json:"summary"`
	AffectedScenarios []AffectedScenarioView `json:"affected_scenarios"`
}

// EntitySourceCoverageView 一个 EntityType 的来源供给覆盖聚合。
//
// 注意与 types.go 的 SourceCoverageView 区分：后者是 home-twin 里"一个数据源覆盖了哪些
// EntityType"的反向视角；本类型是"一个 EntityType 被哪些来源供给覆盖"的正向视角。
type EntitySourceCoverageView struct {
	EntityType  string                   `json:"entity_type"`
	EntityLabel string                   `json:"entity_label"`
	Health      CoverageHealthView       `json:"health"`
	Properties  []PropertyCoverageView   `json:"properties"`
	Relations   []RelationCoverageView   `json:"relations"`
	Sources     []SourceBindingBriefView `json:"sources"`
	Gaps        []CoverageGapView        `json:"gaps"`
}

// GetSourceCoverage 聚合某 EntityType 的来源供给覆盖。
func (s *SourceSupplyService) GetSourceCoverage(ctx context.Context, entityType string) (*EntitySourceCoverageView, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("cognitive: entity_type %q not found in ontology", entityType)
	}

	bindings, err := s.store.ListBindings(ctx, entityType)
	if err != nil {
		return nil, err
	}

	// 每个属性被哪些 binding 的 field_map 覆盖（field_map value = 本实体属性 key）。
	coveredBy := make(map[string][]string)
	for _, b := range bindings {
		for _, targetProp := range b.FieldMap {
			coveredBy[targetProp] = append(coveredBy[targetProp], b.Key)
		}
	}
	for k := range coveredBy {
		sort.Strings(coveredBy[k])
	}

	view := &EntitySourceCoverageView{
		EntityType:  entityType,
		EntityLabel: et.Alias,
		Properties:  buildPropertyCoverage(et, coveredBy),
		Relations:   buildRelationCoverage(model.Relations, entityType),
		Sources:     buildSourceBriefs(bindings),
		Gaps:        nil,
	}
	view.Gaps = deriveSourceGaps(view.Properties, et)
	view.Health = deriveHealth(view.Gaps)
	return view, nil
}

func buildPropertyCoverage(et schema.EntityTypeDef, coveredBy map[string][]string) []PropertyCoverageView {
	out := make([]PropertyCoverageView, 0, len(et.Properties))
	for pname, pd := range et.Properties {
		keys := coveredBy[pname]
		out = append(out, PropertyCoverageView{
			Key:               pname,
			Label:             pd.DisplayLabel,
			SupplyKind:        supplyKindOrNone(pd.Supply.Kind),
			CoverageStatus:    coverageForProperty(pd, len(keys)),
			SourceBindingKeys: keys,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func supplyKindOrNone(kind string) string {
	if kind == "" {
		return schema.SupplyDeclared
	}
	return kind
}

// coverageForProperty 只有 sourced 属性需要 binding 供给，其它来历轴 not_required。
func coverageForProperty(pd schema.PropertyDef, bindingCount int) string {
	if pd.Supply.Kind != schema.SupplySourced {
		return coverageNotRequired
	}
	if bindingCount > 0 {
		return coverageCovered
	}
	return coverageMissing
}

// buildRelationCoverage Phase 1 占位：列出以该实体为源的关系，覆盖态恒 not_required。
func buildRelationCoverage(relations []schema.RelationDef, entityType string) []RelationCoverageView {
	out := make([]RelationCoverageView, 0)
	for _, rel := range relations {
		if rel.SourceEntity != entityType {
			continue
		}
		out = append(out, RelationCoverageView{
			Type:              rel.Type,
			TargetEntity:      rel.TargetEntity,
			CoverageStatus:    coverageNotRequired,
			SourceBindingKeys: []string{},
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}

func buildSourceBriefs(bindings []*schema.SourceBindingDef) []SourceBindingBriefView {
	out := make([]SourceBindingBriefView, 0, len(bindings))
	for _, b := range bindings {
		out = append(out, SourceBindingBriefView{
			Key:           b.Key,
			Name:          b.Key,
			ProviderType:  providerOrSystem(b.ProviderType),
			HealthStatus:  healthUnmeasured,
			LastSuccessAt: nil,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func providerOrSystem(p string) string {
	if p == "" {
		return schema.ProviderSystem
	}
	return p
}

// deriveSourceGaps sourced 属性无 binding 覆盖 → source_gap。
func deriveSourceGaps(props []PropertyCoverageView, et schema.EntityTypeDef) []CoverageGapView {
	gaps := make([]CoverageGapView, 0)
	for _, p := range props {
		if p.SupplyKind == schema.SupplySourced && p.CoverageStatus == coverageMissing {
			label := p.Label
			if label == "" {
				label = p.Key
			}
			gaps = append(gaps, CoverageGapView{
				ID:               "gap-source-" + p.Key,
				Type:             gapSourceGap,
				Severity:         gapSeverityMed,
				Title:            label + " 缺少来源供给",
				Description:      "属性 " + p.Key + " 标记为 sourced 但没有任何 SourceBinding 的 field_map 覆盖",
				AffectedProperty: p.Key,
			})
		}
	}
	return gaps
}

// deriveHealth Phase 1：无缺口 healthy，有缺口 degraded（不读 SupplyRun，不会 blocked）。
// AffectedScenarios Phase 1 恒空数组（不做场景影响计算），保证前端可安全读 .length。
func deriveHealth(gaps []CoverageGapView) CoverageHealthView {
	if len(gaps) == 0 {
		return CoverageHealthView{Status: "healthy", Summary: "所有 sourced 属性均有来源供给", AffectedScenarios: []AffectedScenarioView{}}
	}
	return CoverageHealthView{
		Status:            "degraded",
		Summary:           fmt.Sprintf("%d 个 sourced 属性缺少来源供给", len(gaps)),
		AffectedScenarios: []AffectedScenarioView{},
	}
}
