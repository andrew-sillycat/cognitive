package entityworkbench

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// EntityWorkbenchService 实体工作台服务 — /api/cognitive/entity-types/{et}/* 系列端点数据。
//
// 把一个 EntityType 的完整孪生画像组装给前端：骨架(认知/关系/事理/行动) + 来历(数据源)。
// 数据全部源自 SnapshotProvider(L0 本体) + OAGClient(L1 实例计数) + MappingStore(binding 覆盖)。
type EntityWorkbenchService struct {
	snapshot            SnapshotProvider
	oag                 OAGClient
	store               MappingStore
	overlays            CognitionOverlayStore
	entityTypeOverlays  EntityTypeOverlayStore
	proposals           CognitionProposalStore
	entityTypeProposals EntityTypeProposalStore
}

func NewEntityWorkbenchService(
	snapshot SnapshotProvider,
	oag OAGClient,
	store MappingStore,
	overlays CognitionOverlayStore,
	proposals CognitionProposalStore,
) *EntityWorkbenchService {
	return &EntityWorkbenchService{
		snapshot:           snapshot,
		oag:                oag,
		store:              store,
		overlays:           overlays,
		entityTypeOverlays: NewMemEntityTypeOverlayStore(),
		proposals:          proposals,
	}
}

// SetEntityTypeProposalStore 注入实体类型提案 store（可选依赖，不影响已有构造）。
func (s *EntityWorkbenchService) SetEntityTypeProposalStore(store EntityTypeProposalStore) {
	s.entityTypeProposals = store
}

// --- GET endpoints ---

// GetHeader §3.1 返回实体头部概览。
func (s *EntityWorkbenchService) GetHeader(ctx context.Context, entityType string) (*EntityWorkbenchHeader, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	bindings, err := s.store.ListMappings(ctx, entityType)
	if err != nil {
		return nil, err
	}

	healthPct, healthStatus := deriveWorkbenchHealth(et, bindings)
	relationCount := countRelationsForEntity(model.Relations, entityType)
	instanceCount := s.countInstances(ctx, entityType)
	synonyms := s.entitySynonyms(ctx, entityType)

	return &EntityWorkbenchHeader{
		EntityType:     entityType,
		DisplayName:    firstNonEmpty(et.Alias, entityType),
		Alias:          et.Alias,
		Synonyms:       synonyms,
		Domain:         et.CognitiveDomain,
		Description:    et.Description,
		HealthPercent:  healthPct,
		HealthStatus:   healthStatus,
		CognitionCount: len(et.Properties),
		RelationCount:  relationCount,
		InstanceCount:  instanceCount,
		SourcesSummary: buildSourcesSummary(et.BoundMappings, bindings),
		IdentityFields: safeStrings(et.IdentityFields),
	}, nil
}

// ListCognitions §3.2 返回认知卡片列表。
func (s *EntityWorkbenchService) ListCognitions(ctx context.Context, entityType string) (*CognitionListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	bindings, err := s.store.ListMappings(ctx, entityType)
	if err != nil {
		return nil, err
	}
	coveredBy := buildCoveredByMap(bindings)

	instanceCount := s.countInstances(ctx, entityType)

	overlays, _ := s.overlays.GetOverlays(ctx, entityType)

	cards := make([]CognitionCard, 0, len(et.Properties))
	for key, prop := range et.Properties {
		card := buildCognitionCard(key, prop, coveredBy, overlays, instanceCount, et.IdentityFields)
		cards = append(cards, card)
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].Key < cards[j].Key })

	return &CognitionListResponse{
		EntityType: entityType,
		Cognitions: cards,
		Total:      len(cards),
	}, nil
}

// ListProperties B-1b 返回属性语义注解，兼容 Task Pack 的 /properties 契约。
func (s *EntityWorkbenchService) ListProperties(ctx context.Context, entityType string) ([]PropertyAnnotationResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	overlays, _ := s.overlays.GetOverlays(ctx, entityType)
	items := make([]PropertyAnnotationResponse, 0, len(et.Properties))
	for key, prop := range et.Properties {
		alias := cognitionLabel(prop, key)
		synonyms := propertySynonyms(prop)
		if ov := overlays[key]; ov != nil {
			if ov.Alias != nil && *ov.Alias != "" {
				alias = *ov.Alias
			}
			if ov.Synonyms != nil {
				synonyms = safeStrings(ov.Synonyms)
			}
		}
		items = append(items, PropertyAnnotationResponse{
			Name:     key,
			Type:     prop.Type,
			Required: prop.Required,
			Supply:   effectiveSupplyKind(prop.Supply.Kind),
			Alias:    alias,
			Synonyms: synonyms,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

// ListRelations §3.3 返回关系列表。
func (s *EntityWorkbenchService) ListRelations(ctx context.Context, entityType string) (*RelationListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	if _, ok := model.EntityTypes[entityType]; !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	items := make([]WorkbenchRelation, 0)
	for i, r := range model.Relations {
		if r.SourceEntity != entityType && r.TargetEntity != entityType {
			continue
		}
		dir := "outgoing"
		if r.TargetEntity == entityType && r.SourceEntity != entityType {
			dir = "incoming"
		}
		mode := relationDiscoveryMode(r)

		// B-06: 扩展字段
		joinKey := buildJoinKey(r)
		var relProps []RelationPropView
		if len(r.Properties) > 0 {
			relProps = make([]RelationPropView, 0, len(r.Properties))
			for _, p := range r.Properties {
				relProps = append(relProps, RelationPropView{Key: p.Name, Type: p.Type})
			}
		}

		items = append(items, WorkbenchRelation{
			ID:                 fmt.Sprintf("r%d", i+1),
			Direction:          dir,
			Name:               firstNonEmpty(r.Alias, r.Type),
			SourceEntity:       r.SourceEntity,
			TargetEntity:       r.TargetEntity,
			Cardinality:        r.Cardinality,
			Description:        r.Description,
			JoinKey:            joinKey,
			AIUsage:            "",
			DataEvidence:       "",
			DiscoveryMode:      mode,
			DiscoveryModeLabel: discoveryModeLabel(mode),
			Frequency:          "",
			PendingReview:      mode == "learned",
			RelationProperties: relProps,
		})
	}

	return &RelationListResponse{
		EntityType: entityType,
		Relations:  items,
		Total:      len(items),
	}, nil
}

// ListLogics §3.4 返回事理列表。
func (s *EntityWorkbenchService) ListLogics(ctx context.Context, entityType string) (*LogicListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	if _, ok := model.EntityTypes[entityType]; !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	// 构建 actionRef → actionName 映射
	actionNames := make(map[string]string)
	for _, a := range model.Actions {
		actionNames[a.ID] = firstNonEmpty(a.Alias, a.Name)
	}

	items := make([]WorkbenchLogic, 0)
	for _, l := range model.Logic {
		if l.AppliesTo != entityType {
			continue
		}
		var relatedAction *string
		if l.ActionRef != "" {
			if name, ok := actionNames[l.ActionRef]; ok {
				relatedAction = &name
			}
		}
		items = append(items, WorkbenchLogic{
			ID:            l.ID,
			Intent:        l.Intent,
			Description:   l.Description,
			Resolution:    l.Resolution.Kind,
			Supply:        l.Supply.Kind,
			RelatedAction: relatedAction,
		})
	}

	return &LogicListResponse{
		EntityType: entityType,
		Logics:     items,
		Total:      len(items),
	}, nil
}

// ListActions §3.5 返回行动列表。
func (s *EntityWorkbenchService) ListActions(ctx context.Context, entityType string) (*ActionListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	if _, ok := model.EntityTypes[entityType]; !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	// 构建 actionID → triggerLogicName 反查
	triggerSources := make(map[string]string)
	for _, l := range model.Logic {
		if l.ActionRef != "" {
			triggerSources[l.ActionRef] = l.Name
		}
	}

	items := make([]WorkbenchAction, 0)
	for _, a := range model.Actions {
		if a.TargetEntity != entityType {
			continue
		}
		status := "bound"
		if a.SkillRef.SkillID == "" {
			status = "unbound"
		}
		var triggerSource *string
		if name, ok := triggerSources[a.ID]; ok {
			triggerSource = &name
		}
		items = append(items, WorkbenchAction{
			ID:            a.ID,
			Name:          firstNonEmpty(a.Alias, a.Name),
			Description:   a.Description,
			Skill:         a.SkillRef.SkillID,
			Status:        status,
			TriggerSource: triggerSource,
		})
	}

	return &ActionListResponse{
		EntityType: entityType,
		Actions:    items,
		Total:      len(items),
	}, nil
}

// ListSources §3.6 返回来历图谱。
func (s *EntityWorkbenchService) ListSources(ctx context.Context, entityType string) (*SourceListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	bindings, err := s.store.ListMappings(ctx, entityType)
	if err != nil {
		return nil, err
	}

	// 合并 BoundMappings(本体定义) 和 store bindings(运行时写回)
	seen := make(map[string]bool)
	sources := make([]WorkbenchSource, 0)

	for _, bs := range et.BoundMappings {
		seen[bs.Key] = true
		sources = append(sources, buildWorkbenchSource(bs, et))
	}
	for _, b := range bindings {
		if seen[b.Key] {
			continue
		}
		sources = append(sources, buildWorkbenchSource(*b, et))
	}

	// 缺口：sourced 属性无 binding 覆盖
	coveredBy := buildCoveredByMap(bindings)
	for _, bs := range et.BoundMappings {
		for _, target := range bs.FieldMap {
			coveredBy[target] = append(coveredBy[target], bs.Key)
		}
	}

	gaps := make([]SourceGap, 0)
	for pname, prop := range et.Properties {
		if prop.Supply.Kind == schema.SupplySourced && len(coveredBy[pname]) == 0 {
			gaps = append(gaps, SourceGap{
				Key:     pname,
				Message: pname + " 尚无来历 — 需在建模时为该认知配置数据源映射",
			})
		}
	}
	sort.Slice(gaps, func(i, j int) bool { return gaps[i].Key < gaps[j].Key })

	return &SourceListResponse{
		EntityType: entityType,
		Sources:    sources,
		Gaps:       gaps,
		Total:      len(sources) + len(gaps),
	}, nil
}

// --- WRITE endpoints ---

// CreateCognition §3.7 创建认知（进入 DA 审批队列）。
func (s *EntityWorkbenchService) CreateCognition(ctx context.Context, entityType string, req CreateCognitionRequest) (*CreateCognitionResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	// 校验 R-06: identity_field 只允许 int/string
	if req.IsIdentityField && req.Type != "int" && req.Type != "string" {
		return nil, &ValidationError{Field: "is_identity_field", Message: "主键仅支持 int/string 类型"}
	}

	// 校验 R-05: asset_set 需要已有主键
	if req.Type == "asset_set" && len(et.IdentityFields) == 0 {
		return nil, &ValidationError{Field: "type", Message: "asset_set 类型需要该实体已有主键"}
	}

	// 校验 key 唯一
	if _, exists := et.Properties[req.Key]; exists {
		return nil, &ValidationError{Field: "key", Message: fmt.Sprintf("key %q 已存在", req.Key)}
	}

	proposal := &CognitionProposal{
		Key:              req.Key,
		Label:            req.Label,
		Type:             req.Type,
		Level:            req.Level,
		Description:      req.Description,
		IsIdentityField:  req.IsIdentityField,
		SourceMappingKey: req.SourceMappingKey,
		IdentityMap:      req.IdentityMap,
		FieldMap:         req.FieldMap,
	}
	approvalID, err := s.proposals.Create(ctx, entityType, proposal)
	if err != nil {
		return nil, err
	}
	return &CreateCognitionResponse{
		Key:        req.Key,
		Status:     "pending_approval",
		ApprovalID: approvalID,
	}, nil
}

// CreateSource §3.8 添加数据源绑定。
func (s *EntityWorkbenchService) CreateSource(ctx context.Context, entityType string, req CreateSourceRequest) (*CreateSourceResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	if _, ok := model.EntityTypes[entityType]; !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}
	if req.Key == "" {
		return nil, &ValidationError{Field: "key", Message: "key is required"}
	}

	b := &schema.SourceMappingDef{
		Key:         req.Key,
		BindsEntity: entityType,
		IdentityMap: req.IdentityMap,
	}
	_, err := s.store.UpsertMapping(ctx, entityType, model.Version, "FDE", b)
	if err != nil {
		return nil, err
	}
	return &CreateSourceResponse{Key: req.Key, Status: "active"}, nil
}

// PatchCognition §3.9 轻量编辑认知。
func (s *EntityWorkbenchService) PatchCognition(ctx context.Context, entityType, key string, req PatchCognitionRequest) (*PatchCognitionResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}
	if _, exists := et.Properties[key]; !exists {
		return nil, fmt.Errorf("entity_workbench: property %q not found in %q", key, entityType)
	}

	overlay := &CognitionOverlay{
		Key:          key,
		Description:  req.Description,
		DisplayOrder: req.DisplayOrder,
		Alias:        req.Alias,
		Synonyms:     req.Synonyms,
	}
	if err := s.overlays.UpsertOverlay(ctx, entityType, overlay); err != nil {
		return nil, err
	}
	return &PatchCognitionResponse{
		Key:          key,
		Description:  req.Description,
		DisplayOrder: req.DisplayOrder,
		Alias:        req.Alias,
		Synonyms:     req.Synonyms,
	}, nil
}

// PatchEntityType B-1b 对象级同义词轻量编辑。
func (s *EntityWorkbenchService) PatchEntityType(ctx context.Context, entityType string, req PatchEntityTypeRequest) (*PatchEntityTypeResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	if _, ok := model.EntityTypes[entityType]; !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}
	overlay := &EntityTypeOverlay{
		EntityType: entityType,
		Synonyms:   dedupeNonEmpty(req.Synonyms),
	}
	if err := s.entityTypeOverlays.UpsertEntityTypeOverlay(ctx, overlay); err != nil {
		return nil, err
	}
	return &PatchEntityTypeResponse{
		EntityType:     entityType,
		Synonyms:       overlay.Synonyms,
		IndexRebuild:   "queued",
		RebuildTargets: []string{"match_index", "semantic_index"},
	}, nil
}

// SuggestMetadata B-1a 返回一组确定性元数据建议，后续可替换为 AI provider。
func (s *EntityWorkbenchService) SuggestMetadata(_ context.Context, req SuggestMetadataRequest) (*SuggestMetadataResponse, error) {
	if req.FieldName == "" {
		return nil, &ValidationError{Field: "field_name", Message: "field_name is required"}
	}
	name := normalizeAttributeName(req.FieldName)
	chinese := titleFromFieldName(name)
	return &SuggestMetadataResponse{
		AttributeName: name,
		ChineseName:   chinese,
		Description:   fmt.Sprintf("%s，用于描述对象的%s。", chinese, chinese),
		AIUsage:       fmt.Sprintf("用于对象识别、筛选和%s相关判断。", chinese),
		Synonyms:      suggestSynonyms(name, chinese),
	}, nil
}

// --- Internal helpers ---

func (s *EntityWorkbenchService) countInstances(ctx context.Context, entityType string) int {
	if s.oag == nil {
		return 0
	}
	// 复用骨架服务的 OAG 查询模式
	result, err := s.oag.BusinessGraphQuery(ctx, newWorkbenchOAGRequest(entityType))
	if err != nil {
		return 0
	}
	return len(result.Objects)
}

func newWorkbenchOAGRequest(entityType string) oag.QueryRequest {
	return oag.QueryRequest{
		QueryType:   oag.QueryObjectSearch,
		Target:      oag.Target{EntityTypes: []string{entityType}},
		Constraints: newAgentDefaultConstraints("", 100),
	}
}

// NewWorkbenchOAGRequest keeps the query shape in the Foundry projection
// package while allowing the transitional instance-graph adapter to reuse it.
func NewWorkbenchOAGRequest(entityType string) oag.QueryRequest {
	return newWorkbenchOAGRequest(entityType)
}

func deriveWorkbenchHealth(et schema.EntityTypeDef, bindings []*schema.SourceMappingDef) (int, string) {
	coveredBy := buildCoveredByMap(bindings)
	// BoundMappings 也贡献覆盖
	for _, bs := range et.BoundMappings {
		for _, target := range bs.FieldMap {
			coveredBy[target] = append(coveredBy[target], bs.Key)
		}
	}

	sourced := 0
	covered := 0
	for pname, prop := range et.Properties {
		if prop.Supply.Kind == schema.SupplySourced {
			sourced++
			if len(coveredBy[pname]) > 0 {
				covered++
			}
		}
	}

	if sourced == 0 {
		return 100, "healthy"
	}
	pct := covered * 100 / sourced
	switch {
	case pct >= 80:
		return pct, "healthy"
	case pct > 0:
		return pct, "degraded"
	default:
		return 0, "missing"
	}
}

func buildCoveredByMap(bindings []*schema.SourceMappingDef) map[string][]string {
	coveredBy := make(map[string][]string)
	for _, b := range bindings {
		for _, targetProp := range b.FieldMap {
			coveredBy[targetProp] = append(coveredBy[targetProp], b.Key)
		}
	}
	return coveredBy
}

func buildSourcesSummary(boundSources []schema.SourceMappingDef, bindings []*schema.SourceMappingDef) string {
	names := make([]string, 0)
	seen := make(map[string]bool)
	for _, bs := range boundSources {
		if !seen[bs.Key] {
			names = append(names, bs.Key)
			seen[bs.Key] = true
		}
	}
	for _, b := range bindings {
		if !seen[b.Key] {
			names = append(names, b.Key)
			seen[b.Key] = true
		}
	}
	if len(names) == 0 {
		return ""
	}
	return strings.Join(names, " · ")
}

func countRelationsForEntity(relations []schema.RelationDef, entityType string) int {
	count := 0
	for _, r := range relations {
		if r.SourceEntity == entityType || r.TargetEntity == entityType {
			count++
		}
	}
	return count
}

func safeStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Exported projection helpers are consumed by the transitional metadata
// governance adapter. The implementation remains owned by this Foundry
// package; the exports are read-only calculations, not new storage APIs.
func DeriveWorkbenchHealth(et schema.EntityTypeDef, bindings []*schema.SourceMappingDef) (int, string) {
	return deriveWorkbenchHealth(et, bindings)
}

func BuildCoveredByMap(bindings []*schema.SourceMappingDef) map[string][]string {
	return buildCoveredByMap(bindings)
}

func CountRelationsForEntity(relations []schema.RelationDef, entityType string) int {
	return countRelationsForEntity(relations, entityType)
}

func EffectiveSupplyKind(kind string) string {
	return effectiveSupplyKind(kind)
}

func (s *EntityWorkbenchService) entitySynonyms(ctx context.Context, entityType string) []string {
	if s.entityTypeOverlays == nil {
		return []string{}
	}
	overlay, err := s.entityTypeOverlays.GetEntityTypeOverlay(ctx, entityType)
	if err != nil || overlay == nil {
		return []string{}
	}
	return safeStrings(overlay.Synonyms)
}

func buildCognitionCard(key string, prop schema.PropertyDef, coveredBy map[string][]string, overlays map[string]*CognitionOverlay, instanceCount int, identityFields []string) CognitionCard {
	level := "instance"
	if prop.Scope == schema.ScopeType {
		level = "type"
	}

	label := cognitionLabel(prop, key)
	desc := cognitionDescription(prop)
	aiUsage := ""
	if prop.Semantic != nil {
		aiUsage = prop.Semantic.AIUsage
	}

	// 应用 overlay
	if ov, ok := overlays[key]; ok {
		if ov.Description != nil {
			desc = *ov.Description
		}
		if ov.Alias != nil && *ov.Alias != "" {
			label = *ov.Alias
		}
	}
	synonyms := propertySynonyms(prop)
	if ov, ok := overlays[key]; ok && ov.Synonyms != nil {
		synonyms = safeStrings(ov.Synonyms)
	}

	supplyKind := effectiveSupplyKind(prop.Supply.Kind)
	coveragePct := cognitionCoveragePercent(level, supplyKind, key, coveredBy)
	coverageText := cognitionCoverageText(level, coveragePct, instanceCount)
	source := cognitionSourceText(supplyKind, key, coveredBy)
	frequency := cognitionFrequency(prop)
	isGap := supplyKind == schema.SupplyNone || (supplyKind == schema.SupplySourced && len(coveredBy[key]) == 0)
	isIdentity := containsStr(identityFields, key)

	var suggestion *string
	if isGap {
		sug := key + " 缺少数据供给，需接入数据源或专家录入"
		suggestion = &sug
	}

	var expertBlock *ExpertBlock
	if supplyKind == schema.SupplyExpert {
		expertBlock = buildExpertBlock(prop.Supply.Descriptor)
	}

	return CognitionCard{
		Key:             key,
		Label:           label,
		Synonyms:        synonyms,
		Type:            prop.Type,
		Level:           level,
		LevelDetail:     nil,
		Description:     desc,
		AIUsage:         aiUsage,
		CoveragePercent: coveragePct,
		CoverageText:    coverageText,
		Source:          source,
		SupplyKind:      supplyKind,
		Frequency:       frequency,
		IsIdentityField: isIdentity,
		IsGap:           isGap,
		Suggestion:      suggestion,
		FileLink:        nil,
		ExpertBlock:     expertBlock,
	}
}

func cognitionLabel(prop schema.PropertyDef, key string) string {
	if prop.Semantic != nil && prop.Semantic.Alias != "" {
		return prop.Semantic.Alias
	}
	if prop.DisplayLabel != "" {
		return prop.DisplayLabel
	}
	return key
}

func propertySynonyms(prop schema.PropertyDef) []string {
	if prop.Semantic == nil {
		return []string{}
	}
	return safeStrings(prop.Semantic.Aliases)
}

func dedupeNonEmpty(values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]bool)
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func normalizeAttributeName(fieldName string) string {
	name := strings.TrimSpace(fieldName)
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, " ", "_")
	return strings.ToLower(name)
}

func titleFromFieldName(fieldName string) string {
	parts := strings.FieldsFunc(fieldName, func(r rune) bool { return r == '_' || r == '-' || r == ' ' })
	if len(parts) == 0 {
		return fieldName
	}
	known := map[string]string{
		"id":       "ID",
		"name":     "名称",
		"status":   "状态",
		"type":     "类型",
		"date":     "日期",
		"time":     "时间",
		"amount":   "金额",
		"code":     "编码",
		"desc":     "描述",
		"reason":   "原因",
		"customer": "客户",
		"task":     "任务",
	}
	labels := make([]string, 0, len(parts))
	for _, part := range parts {
		if label, ok := known[strings.ToLower(part)]; ok {
			labels = append(labels, label)
			continue
		}
		labels = append(labels, part)
	}
	return strings.Join(labels, "")
}

func suggestSynonyms(attributeName, chineseName string) []string {
	synonyms := []string{attributeName}
	if chineseName != "" && chineseName != attributeName {
		synonyms = append(synonyms, chineseName)
	}
	return dedupeNonEmpty(synonyms)
}

func cognitionDescription(prop schema.PropertyDef) string {
	if prop.Semantic != nil && prop.Semantic.Description != "" {
		return prop.Semantic.Description
	}
	return prop.Description
}

func effectiveSupplyKind(kind string) string {
	if kind == "" {
		return schema.SupplyDeclared
	}
	return kind
}

func cognitionCoveragePercent(level, supplyKind, key string, coveredBy map[string][]string) int {
	if level == "type" {
		return -1
	}
	switch supplyKind {
	case schema.SupplySourced:
		if len(coveredBy[key]) > 0 {
			return 100
		}
		return 0
	case schema.SupplyNone:
		return 0
	default:
		// declared/derived/expert/relational/stateful — 不需要外部覆盖
		return 100
	}
}

func cognitionCoverageText(level string, pct, instanceCount int) string {
	if level == "type" {
		return "全局通用"
	}
	if pct <= 0 {
		return fmt.Sprintf("覆盖 0/%d", instanceCount)
	}
	return fmt.Sprintf("覆盖 %d/%d", instanceCount, instanceCount)
}

func cognitionSourceText(supplyKind, key string, coveredBy map[string][]string) string {
	switch supplyKind {
	case schema.SupplySourced:
		bindingKeys := coveredBy[key]
		if len(bindingKeys) > 0 {
			return bindingKeys[0] + " → 直接映射"
		}
		return "未接入"
	case schema.SupplyExpert:
		return "经验录入"
	case schema.SupplyDerived:
		return "引擎计算"
	case schema.SupplyDeclared:
		return "声明值"
	case schema.SupplyNone:
		return "未接入"
	default:
		return "声明值"
	}
}

func cognitionFrequency(prop schema.PropertyDef) *string {
	if prop.Supply.Schedule != nil && prop.Supply.Schedule.Frequency != "" {
		freq := freqDisplayText(prop.Supply.Schedule.Frequency, prop.Supply.Schedule.SyncMode)
		return &freq
	}
	return nil
}

func freqDisplayText(freq, mode string) string {
	text := freq
	switch freq {
	case "daily":
		text = "每日"
	case "hourly":
		text = "每小时"
	case "realtime":
		text = "实时"
	case "weekly":
		text = "每周"
	}
	if mode == "incremental" {
		text += "增量"
	}
	return text
}

func buildExpertBlock(descriptor map[string]string) *ExpertBlock {
	if len(descriptor) == 0 {
		return nil
	}
	block := &ExpertBlock{
		Quote:        descriptor["quote"],
		Author:       descriptor["author"],
		ConfirmedBy:  descriptor["confirmed_by"],
		VersionCount: 1,
	}
	if block.Quote == "" && block.Author == "" {
		return nil
	}
	return block
}

func buildWorkbenchSource(bs schema.SourceMappingDef, et schema.EntityTypeDef) WorkbenchSource {
	identityMapText := buildIdentityMapText(bs.IdentityMap, et.IdentityFields)
	suppliedKnowledge := buildSuppliedKnowledgeText(bs.FieldMap, et)
	schedule := bs.Descriptor["schedule"]

	return WorkbenchSource{
		Key:               bs.Key,
		Name:              bs.Key,
		IdentityMap:       identityMapText,
		SuppliedKnowledge: suppliedKnowledge,
		Schedule:          schedule,
		PendingConfirm:    false,
	}
}

func buildIdentityMapText(identityMap map[string]string, identityFields []string) string {
	if len(identityMap) == 0 {
		if len(identityFields) > 0 {
			return identityFields[0] + " → " + identityFields[0] + "（精确）"
		}
		return "未配置"
	}
	parts := make([]string, 0, len(identityMap))
	for src, tgt := range identityMap {
		parts = append(parts, src+" → "+tgt+"（精确）")
	}
	sort.Strings(parts)
	return strings.Join(parts, ", ")
}

func buildSuppliedKnowledgeText(fieldMap map[string]string, et schema.EntityTypeDef) string {
	if len(fieldMap) == 0 {
		return "— 未配置字段映射"
	}
	targets := make([]string, 0, len(fieldMap))
	for _, tgt := range fieldMap {
		targets = append(targets, tgt)
	}
	sort.Strings(targets)
	return strings.Join(targets, ", ") + fmt.Sprintf(" — 覆盖 %d/%d", len(targets), len(et.Properties))
}

func containsStr(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

// buildJoinKey 从 RelationDef 的 derivation 推导 join_key 表达式。
func buildJoinKey(r schema.RelationDef) string {
	if r.Derivation.SourceProperty != "" && r.Derivation.TargetProperty != "" {
		return r.SourceEntity + "." + r.Derivation.SourceProperty + " → " + r.TargetEntity + "." + r.Derivation.TargetProperty
	}
	if r.Discovery.Rule != "" {
		return "推断 — " + r.Discovery.Rule
	}
	return ""
}
