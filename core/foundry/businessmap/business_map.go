package businessmap

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// BusinessMapService 业务版图总览服务 — 提供 /api/cognitive/business-map/* 系列端点数据。
//
// 数据来源：L0 骨架走 SnapshotProvider，实例计数走 OAGClient，覆盖率走 MappingStore。
// 不持有 *sql.DB，不触发采集。
type BusinessMapService struct {
	snapshot snapshot.Provider
	oag      oag.Client
	store    datasupply.MappingStore
}

func NewBusinessMapService(snapshot snapshot.Provider, oag oag.Client, store datasupply.MappingStore) *BusinessMapService {
	return &BusinessMapService{snapshot: snapshot, oag: oag, store: store}
}

// --- Response DTOs ---

type BusinessMapSummaryCard struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Value    int    `json:"value"`
	Coverage string `json:"coverage,omitempty"`
	GapLabel string `json:"gap_label,omitempty"`
	Severity string `json:"severity,omitempty"` // normal | warning | danger
}

type BusinessMapDomainStat struct {
	Name        string `json:"name"`
	EntityCount int    `json:"entity_count"`
	Coverage    string `json:"coverage,omitempty"`
}

type BusinessMapAttention struct {
	Severity string `json:"severity"` // warning | danger
	Label    string `json:"label"`
}

type BusinessMapSummary struct {
	Cards     []BusinessMapSummaryCard `json:"cards"`
	Domains   []BusinessMapDomainStat  `json:"domains"`
	Attention []BusinessMapAttention   `json:"attention"`
}

// EntityTypeLifecycleSummary 全局类型级生命周期汇总 — 三态计数。
// 数据源是 EntityType.lifecycle_state 真实字段（非启发式）；未声明的类型归 experimental。
type EntityTypeLifecycleSummary struct {
	Lifecycle EntityTypeLifecycleCounts `json:"lifecycle"`
}

// EntityTypeLifecycleCounts 三态计数。
type EntityTypeLifecycleCounts struct {
	Experimental int `json:"experimental"`
	Active       int `json:"active"`
	Deprecated   int `json:"deprecated"`
}

type BusinessMapCapabilityRef struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Status string `json:"status,omitempty"`
}

type BusinessMapEntity struct {
	Name            string                     `json:"name"`
	Alias           string                     `json:"alias"`
	Domain          string                     `json:"domain"`
	DomainLabel     string                     `json:"domain_label"`
	PropertyCount   int                        `json:"property_count"`
	RelationCount   int                        `json:"relation_count"`
	Coverage        string                     `json:"coverage"`
	Status          string                     `json:"status"` // healthy | gap | missing | pending_review | structure_defined
	LifecycleState  string                     `json:"lifecycle_state"`
	LifecycleLabel  string                     `json:"lifecycle_label"`
	CapabilityRefs  []BusinessMapCapabilityRef `json:"capability_refs"`
	SourceSummary   string                     `json:"source_summary"`
	SourceLabels    []string                   `json:"source_labels"`
	SourceSummaries []string                   `json:"source_summaries"`
}

type BusinessMapEntityList struct {
	Items []BusinessMapEntity `json:"items"`
	Total int                 `json:"total"`
}

type BusinessMapRelation struct {
	Key                string `json:"key"`
	Name               string `json:"name"`
	Source             string `json:"source"`
	Target             string `json:"target"`
	Cardinality        string `json:"cardinality"`
	DiscoveryMode      string `json:"discovery_mode"` // declared | learned
	DiscoveryModeLabel string `json:"discovery_mode_label"`
}

type BusinessMapRelationList struct {
	Items []BusinessMapRelation `json:"items"`
	Total int                   `json:"total"`
}

type BusinessMapLogic struct {
	Name       string   `json:"name"`
	AppliesTo  []string `json:"applies_to"`
	Resolution string   `json:"resolution"` // reasoning | deterministic | hybrid
	Supply     string   `json:"supply"`     // declared | expert | learned | regulatory
}

type BusinessMapLogicList struct {
	Items []BusinessMapLogic `json:"items"`
	Total int                `json:"total"`
}

type BusinessMapAction struct {
	Name         string `json:"name"`
	TargetEntity string `json:"target_entity"`
	Skill        string `json:"skill"`
	Status       string `json:"status"` // bound | missing
}

type BusinessMapActionList struct {
	Items []BusinessMapAction `json:"items"`
	Total int                 `json:"total"`
}

// --- Query params ---

type ListEntitiesParams struct {
	Keyword    string
	Domain     string
	Status     string
	Lifecycle  string
	Capability string
}

type ListRelationsParams struct {
	Keyword string
	Mode    string
}

type ListLogicsParams struct {
	Keyword    string
	Resolution string
	Supply     string
}

type ListActionsParams struct {
	ObjectType string
	Keyword    string
	Status     string
}

// --- Service methods ---

// entityBindings 查询实体是否有数据源绑定（合并 YAML BoundMappings + MappingStore 动态写回）。
func (s *BusinessMapService) entityBindings(ctx context.Context, entityType string, et schema.EntityTypeDef) []*schema.SourceMappingDef {
	// 先从 YAML BoundMappings
	if len(et.BoundMappings) > 0 {
		result := make([]*schema.SourceMappingDef, len(et.BoundMappings))
		for i := range et.BoundMappings {
			result[i] = &et.BoundMappings[i]
		}
		return result
	}
	// 再从 MappingStore
	if s.store != nil {
		bindings, _ := s.store.ListMappings(ctx, entityType)
		if len(bindings) > 0 {
			return bindings
		}
	}
	return nil
}

// GetSummary 返回业务版图总览统计。
// GetEntityTypeLifecycleSummary 返回全局类型级生命周期三态计数。
// 遍历本体所有 EntityType，按 lifecycle_state 真实字段聚合（非启发式）。
func (s *BusinessMapService) GetEntityTypeLifecycleSummary(_ context.Context) (*EntityTypeLifecycleSummary, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("businessmap: ontology snapshot is nil")
	}
	var counts EntityTypeLifecycleCounts
	for _, et := range model.EntityTypes {
		switch entityLifecycleState(et) {
		case schema.EntityLifecycleActive:
			counts.Active++
		case schema.EntityLifecycleDeprecated:
			counts.Deprecated++
		default:
			counts.Experimental++
		}
	}
	return &EntityTypeLifecycleSummary{Lifecycle: counts}, nil
}

func (s *BusinessMapService) GetSummary(ctx context.Context) (*BusinessMapSummary, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("businessmap: ontology snapshot is nil")
	}

	entityCount := len(model.EntityTypes)
	relationCount := len(model.Relations)
	logicCount := len(model.Logic)
	actionCount := len(model.Actions)
	journeyCount := len(model.Journeys)

	// 计算实体覆盖率：有 bound_mappings 或 MappingStore 中有绑定的实体 / 总实体
	entityCovered := 0
	entityGaps := 0
	attention := make([]BusinessMapAttention, 0)
	for name, et := range model.EntityTypes {
		if bindings := s.entityBindings(ctx, name, et); len(bindings) > 0 {
			entityCovered++
		} else {
			entityGaps++
			alias := firstNonEmpty(et.Alias, name)
			attention = append(attention, BusinessMapAttention{
				Severity: "danger",
				Label:    alias + " — 实体未接入任何数据源",
			})
		}
	}

	// 事理覆盖率：有确定性表达或 expert/regulatory 来源的算 covered
	logicCovered := 0
	for _, l := range model.Logic {
		if l.Resolution.Kind == schema.ResolutionDeterministic || l.Supply.Kind == schema.SupplyExpert {
			logicCovered++
		}
	}
	logicGaps := logicCount - logicCovered

	// Action 覆盖率：有 skill_ref.skill_id 的算 bound
	actionBound := 0
	for _, a := range model.Actions {
		if a.SkillRef.SkillID != "" {
			actionBound++
		}
	}
	actionGaps := actionCount - actionBound

	cards := []BusinessMapSummaryCard{
		{Key: "entities", Label: "实体", Value: entityCount, Coverage: percent(entityCovered, entityCount), GapLabel: gapLabel(entityGaps, "缺口"), Severity: severity(entityGaps)},
		{Key: "relations", Label: "关系", Value: relationCount},
		{Key: "logic", Label: "事理", Value: logicCount, Coverage: percent(logicCovered, logicCount), GapLabel: gapLabel(logicGaps, "待结晶"), Severity: severity(logicGaps)},
		{Key: "actions", Label: "行动", Value: actionCount, Coverage: percent(actionBound, actionCount), GapLabel: gapLabel(actionGaps, "未实现"), Severity: severity(actionGaps)},
		{Key: "journeys", Label: "Journey", Value: journeyCount},
	}

	// 按 domain 聚合
	domainMap := map[string]*BusinessMapDomainStat{}
	for _, et := range model.EntityTypes {
		dom := et.CognitiveDomain
		if dom == "" {
			dom = "_unspecified"
		}
		stat, ok := domainMap[dom]
		if !ok {
			stat = &BusinessMapDomainStat{Name: dom}
			domainMap[dom] = stat
		}
		stat.EntityCount++
	}
	domains := make([]BusinessMapDomainStat, 0, len(domainMap))
	for _, stat := range domainMap {
		domains = append(domains, *stat)
	}
	sort.Slice(domains, func(i, j int) bool { return domains[i].Name < domains[j].Name })

	sort.Slice(attention, func(i, j int) bool { return attention[i].Label < attention[j].Label })

	return &BusinessMapSummary{
		Cards:     cards,
		Domains:   domains,
		Attention: attention,
	}, nil
}

// ListEntities 列出本体中的实体类型，支持 keyword/domain/status 过滤。
func (s *BusinessMapService) ListEntities(ctx context.Context, params ListEntitiesParams) (*BusinessMapEntityList, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("businessmap: ontology snapshot is nil")
	}

	relationCounts := countRelationsByEntity(model.Relations)
	capabilityRefs := capabilityRefsByEntity(model.LegacyScenarioPolicies)
	capabilityIDs := capabilityIDsByEntity(capabilityRefs)
	items := make([]BusinessMapEntity, 0, len(model.EntityTypes))

	for name, et := range model.EntityTypes {
		// keyword 过滤
		if params.Keyword != "" {
			kw := strings.ToLower(params.Keyword)
			if !strings.Contains(strings.ToLower(name), kw) && !strings.Contains(strings.ToLower(et.Alias), kw) {
				continue
			}
		}
		// domain 过滤
		if params.Domain != "" && params.Domain != "all" && et.CognitiveDomain != params.Domain {
			continue
		}

		bindings := s.entityBindings(ctx, name, et)
		status := entityStatusWithBindings(et, bindings)
		// status 过滤
		if params.Status != "" && params.Status != "all" {
			if params.Status == "gap" && status != "gap" && status != "missing" {
				continue
			}
			if params.Status == "pending" && status != "pending_review" {
				continue
			}
		}

		lifecycleState := entityLifecycleState(et)
		if params.Lifecycle != "" && params.Lifecycle != "all" && lifecycleState != params.Lifecycle {
			continue
		}

		refs := capabilityRefs[name]
		if refs == nil {
			refs = []BusinessMapCapabilityRef{}
		}
		if params.Capability != "" && params.Capability != "all" && !containsString(capabilityIDs[name], params.Capability) {
			continue
		}

		sourceLabels, sourceSummaries := bindingSourceLabels(bindings)
		sourceSummary := ""
		if len(sourceLabels) > 0 {
			sourceSummary = sourceLabels[0]
		}

		coverage := entityCoveragePercentWithBindings(et, bindings)

		items = append(items, BusinessMapEntity{
			Name:            name,
			Alias:           firstNonEmpty(et.Alias, name),
			Domain:          et.CognitiveDomain,
			DomainLabel:     model.DomainLabel(et.CognitiveDomain),
			PropertyCount:   len(et.Properties),
			RelationCount:   relationCounts[name],
			Coverage:        coverage,
			Status:          status,
			LifecycleState:  lifecycleState,
			LifecycleLabel:  lifecycleStateLabel(lifecycleState),
			CapabilityRefs:  refs,
			SourceSummary:   sourceSummary,
			SourceLabels:    sourceLabels,
			SourceSummaries: sourceSummaries,
		})
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return &BusinessMapEntityList{Items: items, Total: len(items)}, nil
}

// ListRelations 列出本体中的关系定义，支持 keyword/mode 过滤。
func (s *BusinessMapService) ListRelations(ctx context.Context, params ListRelationsParams) (*BusinessMapRelationList, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("businessmap: ontology snapshot is nil")
	}

	items := make([]BusinessMapRelation, 0, len(model.Relations))
	for _, r := range model.Relations {
		mode := relationDiscoveryMode(r)

		if params.Keyword != "" {
			kw := strings.ToLower(params.Keyword)
			if !strings.Contains(strings.ToLower(r.Type), kw) && !strings.Contains(strings.ToLower(r.Alias), kw) {
				continue
			}
		}
		if params.Mode != "" && params.Mode != "all" && mode != params.Mode {
			continue
		}

		items = append(items, BusinessMapRelation{
			Key:                r.Type,
			Name:               firstNonEmpty(r.Alias, r.Type),
			Source:             entityAliasOf(model, r.SourceEntity),
			Target:             entityAliasOf(model, r.TargetEntity),
			Cardinality:        r.Cardinality,
			DiscoveryMode:      mode,
			DiscoveryModeLabel: discoveryModeLabel(mode),
		})
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return &BusinessMapRelationList{Items: items, Total: len(items)}, nil
}

// ListLogics 列出本体中的事理定义，支持 keyword/resolution/supply 过滤。
func (s *BusinessMapService) ListLogics(ctx context.Context, params ListLogicsParams) (*BusinessMapLogicList, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("businessmap: ontology snapshot is nil")
	}

	items := make([]BusinessMapLogic, 0, len(model.Logic))
	for _, l := range model.Logic {
		if params.Keyword != "" {
			kw := strings.ToLower(params.Keyword)
			if !strings.Contains(strings.ToLower(l.Name), kw) && !strings.Contains(strings.ToLower(l.Intent), kw) {
				continue
			}
		}
		if params.Resolution != "" && params.Resolution != "all" && l.Resolution.Kind != params.Resolution {
			continue
		}
		if params.Supply != "" && params.Supply != "all" && l.Supply.Kind != params.Supply {
			continue
		}

		appliesTo := []string{}
		if l.AppliesTo != "" {
			appliesTo = []string{l.AppliesTo}
		}

		items = append(items, BusinessMapLogic{
			Name:       l.Name,
			AppliesTo:  appliesTo,
			Resolution: l.Resolution.Kind,
			Supply:     l.Supply.Kind,
		})
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return &BusinessMapLogicList{Items: items, Total: len(items)}, nil
}

// ListActions 列出本体中的行动定义，支持 keyword/status 过滤。
func (s *BusinessMapService) ListActions(ctx context.Context, params ListActionsParams) (*BusinessMapActionList, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("businessmap: ontology snapshot is nil")
	}

	items := make([]BusinessMapAction, 0, len(model.Actions))
	for _, a := range model.Actions {
		if params.ObjectType != "" && len(a.ChangeReferences(params.ObjectType)) == 0 {
			continue
		}
		if params.Keyword != "" {
			kw := strings.ToLower(params.Keyword)
			if !strings.Contains(strings.ToLower(a.Name), kw) && !strings.Contains(strings.ToLower(a.Alias), kw) {
				continue
			}
		}

		status := "missing"
		if a.SkillRef.SkillID != "" {
			status = "bound"
		}
		if params.Status != "" && params.Status != "all" && status != params.Status {
			continue
		}

		items = append(items, BusinessMapAction{
			Name:         firstNonEmpty(a.Alias, a.Name),
			TargetEntity: a.TargetEntity,
			Skill:        a.SkillRef.SkillID,
			Status:       status,
		})
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return &BusinessMapActionList{Items: items, Total: len(items)}, nil
}

// --- helpers ---

func percent(covered, total int) string {
	if total == 0 {
		return "0%"
	}
	return fmt.Sprintf("%d%%", covered*100/total)
}

func gapLabel(gaps int, suffix string) string {
	if gaps == 0 {
		return ""
	}
	return fmt.Sprintf("%d %s", gaps, suffix)
}

func severity(gaps int) string {
	if gaps == 0 {
		return "normal"
	}
	if gaps <= 2 {
		return "warning"
	}
	return "danger"
}

func entityStatus(et schema.EntityTypeDef) string {
	return entityStatusWithBindings(et, nil)
}

func entityStatusWithBindings(et schema.EntityTypeDef, bindings []*schema.SourceMappingDef) string {
	hasBound := len(et.BoundMappings) > 0 || len(bindings) > 0
	if !hasBound {
		return "gap"
	}
	// 有 source 但属性都是 declared → structure_defined
	hasSourcing := false
	for _, p := range et.Properties {
		if p.Supply.Kind == schema.SupplySourced {
			hasSourcing = true
			break
		}
	}
	if !hasSourcing {
		return "structure_defined"
	}
	return "healthy"
}

func entityCoveragePercent(et schema.EntityTypeDef) string {
	return entityCoveragePercentWithBindings(et, nil)
}

func entityCoveragePercentWithBindings(et schema.EntityTypeDef, bindings []*schema.SourceMappingDef) string {
	hasBound := len(et.BoundMappings) > 0 || len(bindings) > 0
	total := 0
	covered := 0
	for _, p := range et.Properties {
		if p.Supply.Kind == schema.SupplySourced {
			total++
			if hasBound {
				covered++
			}
		}
	}
	if total == 0 {
		// 所有属性都有绑定，算 100%
		if hasBound {
			return "100%"
		}
		return "0%"
	}
	return fmt.Sprintf("%d%%", covered*100/total)
}

func relationDiscoveryMode(r schema.RelationDef) string {
	switch r.Discovery.Mode {
	case "", "declared", "explicit":
		return "declared"
	default:
		return "learned"
	}
}

// entityAliasOf 按实体类型名取中文 alias；无 alias 时退回类型名，保证供数不空。
func entityAliasOf(model *schema.OntologyModel, name string) string {
	if et, ok := model.EntityTypes[name]; ok {
		return firstNonEmpty(et.Alias, name)
	}
	return name
}

// discoveryModeLabel 发现模式中文名。mode 已归一为 declared/learned。
func discoveryModeLabel(mode string) string {
	switch mode {
	case "declared":
		return "显式声明"
	case "learned":
		return "推断发现"
	default:
		return mode
	}
}

func entityLifecycleState(et schema.EntityTypeDef) string {
	// 读类型级真实字段（loader 已归一，空/非法→experimental）。
	if et.LifecycleState != "" {
		return et.LifecycleState
	}
	return schema.EntityLifecycleExperimental
}

func lifecycleStateLabel(state string) string {
	switch state {
	case "active":
		return "正式可用"
	case "deprecated":
		return "已废弃"
	case "experimental":
		return "试验中"
	default:
		return state
	}
}

// CapabilityRefsByEntity projects legacy Journey/capability participants to
// the business-map view. It is exported only so the transitional cognitive
// adapter can keep its old package-local test helper source-compatible.
func CapabilityRefsByEntity(capabilities []schema.LegacyScenarioPolicyDef) map[string][]BusinessMapCapabilityRef {
	refs := map[string][]BusinessMapCapabilityRef{}
	seen := map[string]bool{} // entity|capabilityID 去重：同一能力经多个参与槽指向同一实体只记一次
	addRef := func(entity string, ref BusinessMapCapabilityRef) {
		if entity == "" {
			return
		}
		key := entity + "|" + ref.ID
		if seen[key] {
			return
		}
		seen[key] = true
		refs[entity] = append(refs[entity], ref)
	}
	for _, capability := range capabilities {
		ref := BusinessMapCapabilityRef{ID: capability.ID, Label: firstNonEmpty(capability.Alias, capability.Name, capability.ID), Status: "bound"}
		addRef(capability.Participants.Primary, ref)
		for _, related := range capability.Participants.Related {
			addRef(related.Entity, ref)
		}
	}
	for entity := range refs {
		sort.Slice(refs[entity], func(i, j int) bool { return refs[entity][i].ID < refs[entity][j].ID })
	}
	return refs
}

func capabilityRefsByEntity(capabilities []schema.LegacyScenarioPolicyDef) map[string][]BusinessMapCapabilityRef {
	return CapabilityRefsByEntity(capabilities)
}

func capabilityIDsByEntity(refs map[string][]BusinessMapCapabilityRef) map[string][]string {
	ids := map[string][]string{}
	for entity, entityRefs := range refs {
		for _, ref := range entityRefs {
			ids[entity] = append(ids[entity], ref.ID)
		}
	}
	return ids
}

func bindingSourceLabels(bindings []*schema.SourceMappingDef) ([]string, []string) {
	labels := make([]string, 0, len(bindings))
	summaries := make([]string, 0, len(bindings))
	seen := map[string]bool{}
	for _, binding := range bindings {
		if binding == nil {
			continue
		}
		label := firstNonEmpty(binding.Descriptor["source"], binding.Descriptor["object_name"], binding.Key)
		if label == "" || seen[label] {
			continue
		}
		seen[label] = true
		labels = append(labels, label)
		summary := label
		if objectName := binding.Descriptor["object_name"]; objectName != "" && objectName != label {
			summary += " / " + objectName
		}
		summaries = append(summaries, summary)
	}
	return labels, summaries
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func countRelationsByEntity(relations []schema.RelationDef) map[string]int {
	counts := make(map[string]int)
	for _, relation := range relations {
		if relation.SourceEntity != "" {
			counts[relation.SourceEntity]++
		}
		if relation.TargetEntity != "" && relation.TargetEntity != relation.SourceEntity {
			counts[relation.TargetEntity]++
		}
	}
	return counts
}
