package ontologydesign

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"dintal.io/harvest/foundry/datasupply/domain"
	datasupplyports "dintal.io/harvest/foundry/datasupply/ports"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type datasetLister interface {
	List(ctx context.Context, q datasupplyports.DatasetQuery) ([]*domain.Dataset, int, error)
}

// CatalogColumnView 供蓝图四源供数对账选择器展示的已注册物理表列摘要。
type CatalogColumnView struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Sample string `json:"sample,omitempty"`
}

// CatalogDatasetView 供蓝图按需认领对照的数据目录物理表摘要。
type CatalogDatasetView struct {
	ID       string              `json:"id"`
	Name     string              `json:"name"`
	Kind     string              `json:"kind"`
	RowCount int                 `json:"row_count"`
	Columns  []CatalogColumnView `json:"columns"`
}

// BlueprintCompiledEntityView 蓝图编译投影出的领域对象卡片摘要。
type BlueprintCompiledEntityView struct {
	Key                 string   `json:"key"`
	Label               string   `json:"label"`
	Role                string   `json:"role"`
	PrimaryKey          string   `json:"primary_key"`
	ScopedPropertyCount int      `json:"scoped_property_count"`
	ScopedProperties    []string `json:"scoped_properties"`
	PropertyCount       int      `json:"property_count"`
	Properties          []string `json:"properties"`
	SharedWithBase      bool     `json:"shared_with_base"`
	TraceStages         []string `json:"trace_stages"`
}

// BlueprintCompiledRelationView 蓝图编译投影出的领域关系摘要（含承载对象标识）。
type BlueprintCompiledRelationView struct {
	Key                string `json:"key"`
	Label              string `json:"label"`
	SourceEntity       string `json:"source_entity"`
	TargetEntity       string `json:"target_entity"`
	Cardinality        string `json:"cardinality"`
	BackingEntity      string `json:"backing_entity,omitempty"`
	BackingEntityLabel string `json:"backing_entity_label,omitempty"`
	StageID            string `json:"stage_id,omitempty"`
}

// BlueprintCompiledMaterialView 蓝图编译分流的作业凭证（MaterialSpec / SlotProfile）摘要。
type BlueprintCompiledMaterialView struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	TargetEntity string `json:"target_entity,omitempty"`
	MaxAgeDays   int    `json:"max_age_days,omitempty"`
	SlotBound    bool   `json:"slot_bound"`
	SlotID       string `json:"slot_id,omitempty"`
	StageID      string `json:"stage_id,omitempty"`
}

// BlueprintCompiledActionView 蓝图编译产出的受控人类行动摘要（Maker ≠ Checker）。
type BlueprintCompiledActionView struct {
	Key              string   `json:"key"`
	Label            string   `json:"label"`
	TargetEntity     string   `json:"target_entity"`
	MakerRole        string   `json:"maker_role,omitempty"`
	CheckerRole      string   `json:"checker_role,omitempty"`
	RequiresApproval bool     `json:"requires_approval"`
	AllowedActors    []string `json:"allowed_actors"`
	StageID          string   `json:"stage_id,omitempty"`
}

// BlueprintCompiledRuleView 蓝图系统托底槽与分流条件编译出的确定性守卫规则摘要。
type BlueprintCompiledRuleView struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Intent     string   `json:"intent"`
	Expression string   `json:"expression"`
	AppliesTo  string   `json:"applies_to"`
	Governs    []string `json:"governs,omitempty"`
	StageID    string   `json:"stage_id,omitempty"`
}

// BlueprintSupplyItemView 四源供数对账行视图（含实时缺口判定）。
type BlueprintSupplyItemView struct {
	schema.BlueprintSupplyBinding
	StageName string `json:"stage_name,omitempty"`
	IsGap     bool   `json:"is_gap"`
	GapReason string `json:"gap_reason,omitempty"`
}

// BlueprintView 前端双视图（业务活动泳道 + 本体与供数投影）消费的蓝图聚合视图。
type BlueprintView struct {
	schema.BlueprintDef
	Status              string                          `json:"status"` // added | modified | published
	Changed             bool                            `json:"changed"`
	DataGapCount        int                             `json:"data_gap_count"`
	StageGapCounts      map[string]int                  `json:"stage_gap_counts"`
	CatalogTablesTotal  int                             `json:"catalog_tables_total"`
	ClaimedTablesCount  int                             `json:"claimed_tables_count"`
	FilteredTablesCount int                             `json:"filtered_tables_count"`
	ClaimedTables       []string                        `json:"claimed_tables,omitempty"`
	CompiledEntities    []BlueprintCompiledEntityView   `json:"compiled_entities"`
	CompiledRelations   []BlueprintCompiledRelationView `json:"compiled_relations"`
	CompiledMaterials   []BlueprintCompiledMaterialView `json:"compiled_materials"`
	CompiledActions     []BlueprintCompiledActionView   `json:"compiled_actions"`
	CompiledRules       []BlueprintCompiledRuleView     `json:"compiled_rules"`
	CompiledSceneViews  []BlueprintCompiledSceneView    `json:"compiled_scene_views"`
	ArchGraph           SolutionArchGraphView           `json:"arch_graph"`
	SupplyItems         []BlueprintSupplyItemView       `json:"supply_items"`
}

// BlueprintExtractRequest 零对象冷启动与 KB01 制度起草请求（只读预览，不落草稿库）。
type BlueprintExtractRequest struct {
	ID            string `json:"id,omitempty"`
	Name          string `json:"name,omitempty"`
	SourceDocName string `json:"source_doc_name,omitempty"`
	Prose         string `json:"prose"`
	AnchorMode    string `json:"anchor_mode,omitempty"` // matter | subject
	CheckCatalog  bool   `json:"check_catalog"`
}

// BlueprintAnchorOption 单句业务并发粒度定锚选项（屏蔽 SubjectType / TrackedObject 术语）。
type BlueprintAnchorOption struct {
	Mode        string `json:"mode"`
	Label       string `json:"label"`
	Explanation string `json:"explanation"`
}

// BlueprintCitation KB01 制度起草原文段落锚点。
type BlueprintCitation struct {
	StageID    string `json:"stage_id"`
	StageName  string `json:"stage_name"`
	ActivityID string `json:"activity_id"`
	Excerpt    string `json:"excerpt"`
}

// BlueprintExtractResponse 冷启动只读提取结果。
type BlueprintExtractResponse struct {
	Blueprint              schema.BlueprintDef     `json:"blueprint"`
	DisambiguationQuestion string                  `json:"disambiguation_question"`
	AnchorOptions          []BlueprintAnchorOption `json:"anchor_options"`
	CatalogTablesTotal     int                     `json:"catalog_tables_total"`
	MatchedTablesCount     int                     `json:"matched_tables_count"`
	DataGapCount           int                     `json:"data_gap_count"`
	Citations              []BlueprintCitation     `json:"citations"`
}

// BlueprintDiagnosticItem KB02 只读诊断单条发现。
type BlueprintDiagnosticItem struct {
	Kind       string `json:"kind"`     // data_gap | governance_warning
	Severity   string `json:"severity"` // blocking | warning
	StageID    string `json:"stage_id,omitempty"`
	StageName  string `json:"stage_name,omitempty"`
	ActivityID string `json:"activity_id,omitempty"`
	BindingID  string `json:"binding_id,omitempty"`
	Title      string `json:"title"`
	Detail     string `json:"detail"`
}

// BlueprintDiagnosticReport KB02 蓝图供数与门禁缺口只读诊断报告。
type BlueprintDiagnosticReport struct {
	BlueprintID         string                    `json:"blueprint_id"`
	BlueprintName       string                    `json:"blueprint_name"`
	Revision            int                       `json:"revision"`
	ReadyToPublish      bool                      `json:"ready_to_publish"`
	DataGapCount        int                       `json:"data_gap_count"`
	GovernanceWarnings  int                       `json:"governance_warnings"`
	CatalogTablesTotal  int                       `json:"catalog_tables_total"`
	ClaimedTablesCount  int                       `json:"claimed_tables_count"`
	FilteredTablesCount int                       `json:"filtered_tables_count"`
	Items               []BlueprintDiagnosticItem `json:"items"`
}

func nonNilBlueprints(list []schema.BlueprintDef) []schema.BlueprintDef {
	if list == nil {
		return []schema.BlueprintDef{}
	}
	return list
}

func nonNilSlice[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

func findBlueprint(m *schema.OntologyModel, key string) int {
	for i, bp := range m.Blueprints {
		if bp.ID == key {
			return i
		}
	}
	return -1
}

func (s *Service) listCatalogDatasets(ctx context.Context) ([]CatalogDatasetView, map[string]*domain.Dataset, int) {
	byID := map[string]*domain.Dataset{}
	if s.catalog == nil {
		return []CatalogDatasetView{}, byID, 0
	}
	lister, ok := s.catalog.(datasetLister)
	if !ok {
		return []CatalogDatasetView{}, byID, 0
	}
	items, total, err := lister.List(ctx, datasupplyports.DatasetQuery{Page: 1, PageSize: 200})
	if err != nil {
		return []CatalogDatasetView{}, byID, 0
	}
	views := make([]CatalogDatasetView, 0, len(items))
	for _, ds := range items {
		if ds == nil || ds.Status == domain.StatusFailed || ds.Status == domain.StatusSourceDeleted {
			continue
		}
		byID[ds.ID] = ds
		cols := make([]CatalogColumnView, 0, len(ds.Schema.Fields))
		for _, f := range ds.Schema.Fields {
			cols = append(cols, CatalogColumnView{
				Name:   f.Name,
				Type:   f.Type,
				Sample: f.Sample,
			})
		}
		views = append(views, CatalogDatasetView{
			ID:       ds.ID,
			Name:     nonempty(ds.Name, ds.ID),
			Kind:     string(ds.Kind),
			RowCount: ds.RowCount,
			Columns:  cols,
		})
	}
	sort.Slice(views, func(i, j int) bool { return views[i].ID < views[j].ID })
	if total < len(views) {
		total = len(views)
	}
	return views, byID, total
}

func (s *Service) lookupDataset(ctx context.Context, cache map[string]*domain.Dataset, id string) *domain.Dataset {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	if cache != nil {
		if ds, ok := cache[id]; ok {
			return ds
		}
	}
	if s.catalog == nil {
		return nil
	}
	ds, err := s.catalog.Get(ctx, id)
	if err != nil || ds == nil {
		return nil
	}
	if cache != nil {
		cache[id] = ds
	}
	return ds
}

// ExtractBlueprintFromProse 从制度说明或流程描述生成只读业务蓝图预览草案（零落库副作用）。
func (s *Service) ExtractBlueprintFromProse(ctx context.Context, tenant string, req BlueprintExtractRequest) (*BlueprintExtractResponse, error) {
	if _, err := s.load(ctx, tenant); err != nil {
		return nil, err
	}
	prose := strings.TrimSpace(req.Prose)
	if prose == "" {
		return nil, invalid("请输入业务流程说明或制度条款摘要")
	}
	anchorMode := strings.TrimSpace(req.AnchorMode)
	if anchorMode == "" {
		anchorMode = schema.BlueprintAnchorMatter
	}
	if anchorMode != schema.BlueprintAnchorMatter && anchorMode != schema.BlueprintAnchorSubject {
		return nil, invalid("并发跟踪方式须为 matter（按每笔业务独立跟踪）或 subject（按单一客户主体跟踪）")
	}

	_, catalogByID, catalogTotal := s.listCatalogDatasets(ctx)
	bp := buildBlueprintDraftFromProse(req, prose, anchorMode)
	reconcileBlueprintSupplyBindings(&bp)

	matchedTables := map[string]bool{}
	if req.CheckCatalog && len(catalogByID) > 0 {
		matchedTables = autoMatchCatalogSupply(&bp, catalogByID)
	}

	gaps, _ := s.evaluateBlueprintSupply(&bp, ctx, catalogByID)
	citations := []BlueprintCitation{}
	for _, st := range bp.Stages {
		for _, act := range st.Activities {
			if strings.TrimSpace(act.SourceExcerpt) != "" {
				citations = append(citations, BlueprintCitation{
					StageID:    st.ID,
					StageName:  st.Name,
					ActivityID: act.ID,
					Excerpt:    act.SourceExcerpt,
				})
			}
		}
	}

	return &BlueprintExtractResponse{
		Blueprint:              bp,
		DisambiguationQuestion: bp.ConcurrencyQuestion,
		AnchorOptions: []BlueprintAnchorOption{
			{
				Mode:        schema.BlueprintAnchorMatter,
				Label:       "会，按每笔业务事项分别跟踪（推荐）",
				Explanation: fmt.Sprintf("同一%s可同时在办多笔%s，每笔事项各自流转状态、各自归档材料", bp.SubjectEntityLabel, bp.TrackedEntityLabel),
			},
			{
				Mode:        schema.BlueprintAnchorSubject,
				Label:       "不会，直接按客户主体唯一档案跟踪",
				Explanation: fmt.Sprintf("同一时期每个%s仅维护一份主档案，状态直接记录在%s上", bp.SubjectEntityLabel, bp.SubjectEntityLabel),
			},
		},
		CatalogTablesTotal: catalogTotal,
		MatchedTablesCount: len(matchedTables),
		DataGapCount:       gaps,
		Citations:          citations,
	}, nil
}

// DiagnoseBlueprint 提供 KB02 只读诊断：核对当前蓝图草稿的供数缺口与高风险无门禁人类写操作。
func (s *Service) DiagnoseBlueprint(ctx context.Context, tenant, blueprintID string, revision int) (*BlueprintDiagnosticReport, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if revision >= 0 && revision != d.revision {
		return nil, ErrConflict
	}
	idx := findBlueprint(d.model, strings.TrimSpace(blueprintID))
	if idx < 0 {
		return nil, fmt.Errorf("%w: 业务蓝图 %s", ErrNotFound, blueprintID)
	}
	_, catalogByID, catalogTotal := s.listCatalogDatasets(ctx)
	bpView := s.projectBlueprintView(ctx, d, d.model.Blueprints[idx], catalogByID, catalogTotal, nil)

	items := []BlueprintDiagnosticItem{}
	for _, item := range bpView.SupplyItems {
		if !item.IsGap {
			continue
		}
		title := item.Label
		if item.TargetKind == "property" && item.EntityLabel != "" {
			title = item.EntityLabel + " · " + item.Label
		} else if item.TargetKind == "material" && item.MaterialCode != "" {
			title = item.MaterialCode + " · " + item.Label
		}
		items = append(items, BlueprintDiagnosticItem{
			Kind:       "data_gap",
			Severity:   "blocking",
			StageID:    item.StageID,
			StageName:  item.StageName,
			ActivityID: item.ActivityID,
			BindingID:  item.ID,
			Title:      title,
			Detail:     item.GapReason,
		})
	}

	hasGate := false
	var writeActs []struct {
		stageID   string
		stageName string
		act       schema.BlueprintActivityDef
	}
	for _, st := range bpView.Stages {
		for _, act := range st.Activities {
			if act.Lane == schema.BlueprintLaneHuman && act.Kind == schema.BlueprintActHumanGate {
				hasGate = true
			}
			if act.Lane == schema.BlueprintLaneHuman && act.Kind != schema.BlueprintActHumanGate && len(act.Outputs) > 0 {
				writeActs = append(writeActs, struct {
					stageID   string
					stageName string
					act       schema.BlueprintActivityDef
				}{st.ID, st.Name, act})
			}
		}
	}
	govWarnings := 0
	if !hasGate && len(writeActs) > 0 {
		for _, wa := range writeActs {
			govWarnings++
			items = append(items, BlueprintDiagnosticItem{
				Kind:       "governance_warning",
				Severity:   "warning",
				StageID:    wa.stageID,
				StageName:  wa.stageName,
				ActivityID: wa.act.ID,
				Title:      fmt.Sprintf("%s · %s 缺少后续独立复核门禁", wa.stageName, wa.act.Name),
				Detail:     "该经办活动存在业务字段核定写回，但蓝图尚未配置 ◆ 独立复核门禁（Checker ≠ Maker）",
			})
		}
	}

	return &BlueprintDiagnosticReport{
		BlueprintID:         bpView.ID,
		BlueprintName:       bpView.Name,
		Revision:            d.revision,
		ReadyToPublish:      bpView.DataGapCount == 0,
		DataGapCount:        bpView.DataGapCount,
		GovernanceWarnings:  govWarnings,
		CatalogTablesTotal:  bpView.CatalogTablesTotal,
		ClaimedTablesCount:  bpView.ClaimedTablesCount,
		FilteredTablesCount: bpView.FilteredTablesCount,
		Items:               items,
	}, nil
}

func (s *Service) changeBlueprint(ctx context.Context, d *draft, c Change) error {
	m := d.model
	index := findBlueprint(m, c.Key)
	if err := checkExistence(c, index >= 0); err != nil {
		return err
	}
	if c.Action == "delete" {
		prev := m.Blueprints[index]
		m.Blueprints = slices.Delete(m.Blueprints, index, index+1)
		s.removeBlueprintCompiledArtifacts(d, prev, nil)
		for i := range m.Blueprints {
			if err := s.compileBlueprintIntoModel(ctx, m, &m.Blueprints[i]); err != nil {
				return err
			}
		}
		return nil
	}
	if c.Blueprint == nil {
		return invalid("请提交完整的业务蓝图定义")
	}
	bp := *c.Blueprint
	bp.ID = c.Key
	if strings.TrimSpace(c.Label) != "" {
		bp.Name = strings.TrimSpace(c.Label)
	}
	if strings.TrimSpace(c.Description) != "" {
		bp.Description = strings.TrimSpace(c.Description)
	}
	if strings.TrimSpace(bp.Name) == "" {
		return invalid("业务蓝图名称不能为空")
	}
	normalizeBlueprint(&bp)
	reconcileBlueprintSupplyBindings(&bp)

	// 先对候选蓝图单独跑治理红线检查，返回面向业务专家的可读中文提示。
	probe := &schema.OntologyModel{
		Version:     nonempty(m.Version, "0.1.0"),
		Domain:      nonempty(m.Domain, "default"),
		EntityTypes: map[string]schema.EntityTypeDef{"_Probe": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}}},
		Blueprints:  []schema.BlueprintDef{bp},
	}
	for _, iss := range modelcheck.ValidateModel(probe).Issues {
		if iss.Severity == modelcheck.SeverityError && strings.HasPrefix(iss.Code, "blueprint.") {
			return invalid("%s", translateBlueprintIssue(iss))
		}
	}

	var prev *schema.BlueprintDef
	if index >= 0 {
		oldCopy := m.Blueprints[index]
		prev = &oldCopy
	}
	if prev != nil {
		s.removeBlueprintCompiledArtifacts(d, *prev, &bp)
	}
	if index < 0 {
		m.Blueprints = append(m.Blueprints, bp)
	} else {
		m.Blueprints[index] = bp
	}
	for i := range m.Blueprints {
		if err := s.compileBlueprintIntoModel(ctx, m, &m.Blueprints[i]); err != nil {
			return err
		}
	}
	return nil
}

func translateBlueprintIssue(iss modelcheck.Issue) string {
	switch iss.Code {
	case "blueprint.gate_non_human":
		return "终审/复核门禁禁止分配给 Agent 或系统自动代批，必须由人类复核岗位承担"
	case "blueprint.agent_direct_write_forbidden":
		return "Agent 数智员工泳道仅允许产出候选《待核实单》提案或提供只读筛查参考，禁止直接改写正式业务账本"
	case "blueprint.gate_sod_violation", "blueprint.gate_maker_invalid":
		return "独立复核门禁岗位不能与任何前序经办岗位相同，且须绑定有效的前序人类经办节点（必须满足异人异岗复核 Checker ≠ Maker）"
	case "blueprint.edge_system_tray_forbidden":
		return "底部「系统底数与规则托底」自动运行，无需也不能连接人工权责流转线"
	case "blueprint.proposal_edge_invalid":
		return "《待核实单》提案交接线必须从 🤖 Agent 泳道连向 👤 人类裁决岗位"
	case "blueprint.return_edge_invalid", "blueprint.return_max_missing":
		return "门禁退回虚线必须从 ◆ 人类复核门禁退回前序阶段的人类经办节点，且须声明最大退回次数（≥1）"
	default:
		return iss.Message
	}
}

func normalizeBlueprint(bp *schema.BlueprintDef) {
	bp.ID = strings.TrimSpace(bp.ID)
	bp.Name = strings.TrimSpace(bp.Name)
	bp.Description = strings.TrimSpace(bp.Description)
	bp.SourceDocName = strings.TrimSpace(bp.SourceDocName)
	if bp.AnchorMode == "" {
		bp.AnchorMode = schema.BlueprintAnchorMatter
	}
	if bp.SubjectEntity == "" {
		bp.SubjectEntity = "Organization"
	}
	if bp.SubjectEntityLabel == "" {
		bp.SubjectEntityLabel = "企业客户"
	}
	if bp.AnchorMode == schema.BlueprintAnchorMatter {
		if bp.TrackedEntity == "" {
			bp.TrackedEntity = "BusinessMatter"
		}
		if bp.TrackedEntityLabel == "" {
			bp.TrackedEntityLabel = "业务事项"
		}
	} else {
		bp.TrackedEntity = bp.SubjectEntity
		bp.TrackedEntityLabel = bp.SubjectEntityLabel
	}
	if bp.ConcurrencyQuestion == "" {
		bp.ConcurrencyQuestion = fmt.Sprintf("同一%s是否可能同时在办多笔不同的%s？", bp.SubjectEntityLabel, bp.TrackedEntityLabel)
	}

	// 确保核心锚点实体在 bp.Entities 中声明（排除 subject 模式下未消费的独立事项实体）。
	filteredEntities := make([]schema.BlueprintEntitySpec, 0, len(bp.Entities)+2)
	seenEnt := map[string]bool{}
	for _, ent := range bp.Entities {
		ent.Key = strings.TrimSpace(ent.Key)
		if ent.Key == "" {
			continue
		}
		if bp.AnchorMode == schema.BlueprintAnchorSubject && ent.Role == "tracked" && ent.Key != bp.SubjectEntity {
			continue
		}
		if seenEnt[ent.Key] {
			continue
		}
		seenEnt[ent.Key] = true
		if ent.PrimaryKey == "" {
			ent.PrimaryKey = defaultEntityPK(ent.Key)
		}
		if ent.PrimaryDisplay == "" {
			ent.PrimaryDisplay = "name"
		}
		filteredEntities = append(filteredEntities, ent)
	}
	if bp.AnchorMode == schema.BlueprintAnchorMatter && !seenEnt[bp.TrackedEntity] {
		seenEnt[bp.TrackedEntity] = true
		filteredEntities = append([]schema.BlueprintEntitySpec{{
			Key:            bp.TrackedEntity,
			Label:          bp.TrackedEntityLabel,
			PrimaryKey:     defaultEntityPK(bp.TrackedEntity),
			PrimaryDisplay: "name",
			Role:           "tracked",
		}}, filteredEntities...)
	}
	if !seenEnt[bp.SubjectEntity] {
		seenEnt[bp.SubjectEntity] = true
		filteredEntities = append(filteredEntities, schema.BlueprintEntitySpec{
			Key:            bp.SubjectEntity,
			Label:          bp.SubjectEntityLabel,
			PrimaryKey:     defaultEntityPK(bp.SubjectEntity),
			PrimaryDisplay: "name",
			Role:           "subject",
		})
	}
	bp.Entities = filteredEntities

	for si := range bp.Stages {
		if bp.Stages[si].Order <= 0 {
			bp.Stages[si].Order = si + 1
		}
		if strings.TrimSpace(bp.Stages[si].ID) == "" {
			bp.Stages[si].ID = fmt.Sprintf("stage_%02d", si+1)
		}
		for ai := range bp.Stages[si].Activities {
			act := &bp.Stages[si].Activities[ai]
			if strings.TrimSpace(act.ID) == "" {
				act.ID = fmt.Sprintf("act_%s_%d", bp.Stages[si].ID, ai+1)
			}
			// 在单主体模式下，将引用原事项实体的字段自动收敛至主体实体。
			if bp.AnchorMode == schema.BlueprintAnchorSubject {
				for ci := range act.CheckItems {
					if !seenEnt[act.CheckItems[ci].Entity] && act.CheckItems[ci].Entity != "" {
						act.CheckItems[ci].Entity = bp.SubjectEntity
						act.CheckItems[ci].EntityLabel = bp.SubjectEntityLabel
					}
				}
				for oi := range act.Outputs {
					if !seenEnt[act.Outputs[oi].Entity] && act.Outputs[oi].Entity != "" {
						act.Outputs[oi].Entity = bp.SubjectEntity
						act.Outputs[oi].EntityLabel = bp.SubjectEntityLabel
					}
				}
			}
		}
	}
}

func defaultEntityPK(entityKey string) string {
	snake := camelToSnake(entityKey)
	if snake == "" {
		return "id"
	}
	return snake + "_id"
}

func camelToSnake(s string) string {
	var out strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				out.WriteByte('_')
			}
			out.WriteRune(r + ('a' - 'A'))
		} else if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			out.WriteRune(r)
		}
	}
	return strings.Trim(out.String(), "_")
}

var nonSlug = regexp.MustCompile(`[^a-zA-Z0-9_]+`)

func safeIdentifier(raw, fallback string) string {
	raw = strings.TrimSpace(raw)
	raw = nonSlug.ReplaceAllString(raw, "_")
	raw = strings.Trim(raw, "_")
	if raw == "" {
		return fallback
	}
	if raw[0] >= '0' && raw[0] <= '9' {
		raw = fallback + "_" + raw
	}
	if len(raw) > 96 {
		raw = raw[:96]
	}
	if !identifier.MatchString(raw) {
		return fallback
	}
	return raw
}

func inferPropertyTypeFromLabel(label, hint string) string {
	if hint != "" && schema.ValidPropertyType(hint) {
		return hint
	}
	lower := strings.ToLower(label)
	switch {
	case strings.Contains(label, "金额") || strings.Contains(label, "敞口") || strings.Contains(label, "估值") ||
		strings.Contains(label, "余额") || strings.Contains(label, "报价") || strings.Contains(lower, "amt") || strings.Contains(lower, "fen"):
		return "money_fen"
	case strings.Contains(label, "率") || strings.Contains(label, "比例") || strings.Contains(lower, "ltv") || strings.Contains(lower, "bps"):
		return "rate_bps"
	case strings.Contains(label, "是否") || strings.Contains(label, "承诺") || strings.HasPrefix(lower, "has_") || strings.HasPrefix(lower, "is_"):
		return "boolean"
	case strings.Contains(label, "日期") || strings.HasSuffix(lower, "_date"):
		return "date"
	case strings.Contains(label, "次数") || strings.Contains(label, "数量") || strings.HasSuffix(lower, "_count"):
		return "int"
	default:
		return "string"
	}
}

// reconcileBlueprintSupplyBindings 确保阶段卡片引用的所有消费属性与作业材料均进入四源供数对账表，同时保留用户已手工绑定的供数配置。
func reconcileBlueprintSupplyBindings(bp *schema.BlueprintDef) {
	existing := make(map[string]schema.BlueprintSupplyBinding, len(bp.SupplyBindings))
	for _, b := range bp.SupplyBindings {
		if b.ID != "" {
			existing[b.ID] = b
		}
	}
	entLabels := map[string]string{}
	for _, ent := range bp.Entities {
		entLabels[ent.Key] = nonempty(ent.Label, ent.Key)
	}
	matByCode := map[string]int{}
	for i, m := range bp.Materials {
		matByCode[m.Code] = i
	}

	seen := map[string]bool{}
	ordered := []schema.BlueprintSupplyBinding{}

	upsertProp := func(stageID, actID, actLane, actKind, actionID string, ref schema.BlueprintElementRef, isOutput bool) {
		if ref.Kind == "deliverable" || ref.Kind == "material" {
			return
		}
		ent := strings.TrimSpace(ref.Entity)
		if ent == "" {
			ent = nonempty(bp.TrackedEntity, bp.SubjectEntity)
		}
		if entLabels[ent] == "" && ref.EntityLabel != "" {
			entLabels[ent] = ref.EntityLabel
		}
		prop := strings.TrimSpace(ref.Property)
		if prop == "" {
			prop = safeIdentifier(camelToSnake(ref.Label), fmt.Sprintf("field_%d", len(ordered)+1))
		}
		id := ent + "." + prop
		if seen[id] {
			if isOutput && actLane == schema.BlueprintLaneHuman && actKind != schema.BlueprintActHumanGate {
				for idx := range ordered {
					if ordered[idx].ID == id && ordered[idx].SupplySource == "" {
						ordered[idx].SupplySource = schema.BlueprintSupplyAction
						ordered[idx].ActionRef = actionID
					}
				}
			}
			return
		}
		seen[id] = true
		prev, had := existing[id]
		ptype := inferPropertyTypeFromLabel(nonempty(ref.Label, prop), nonempty(ref.PropertyType, prev.PropertyType))
		item := schema.BlueprintSupplyBinding{
			ID:              id,
			TargetKind:      "property",
			Entity:          ent,
			EntityLabel:     nonempty(entLabels[ent], nonempty(ref.EntityLabel, ent)),
			Property:        prop,
			Label:           nonempty(ref.Label, nonempty(prev.Label, prop)),
			PropertyType:    ptype,
			Required:        prev.Required,
			StageID:         nonempty(prev.StageID, stageID),
			ActivityID:      nonempty(prev.ActivityID, actID),
			SupplySource:    prev.SupplySource,
			Dataset:         prev.Dataset,
			Column:          prev.Column,
			UnitTransform:   prev.UnitTransform,
			DocMaterialCode: prev.DocMaterialCode,
			SlotBound:       prev.SlotBound,
			AdjudicatorRole: prev.AdjudicatorRole,
			ActionRef:       prev.ActionRef,
		}
		if !had && isOutput && actLane == schema.BlueprintLaneHuman && actKind != schema.BlueprintActHumanGate {
			item.SupplySource = schema.BlueprintSupplyAction
			item.ActionRef = actionID
		}
		ordered = append(ordered, item)
	}

	for _, st := range bp.Stages {
		for _, act := range st.Activities {
			actActionID := nonempty(act.ActionID, blueprintActionID(bp.ID, st.ID, act.ID))
			for _, mcode := range act.InputMaterials {
				mcode = strings.TrimSpace(mcode)
				if mcode == "" {
					continue
				}
				if _, ok := matByCode[mcode]; !ok {
					bp.Materials = append(bp.Materials, schema.BlueprintMaterialSpec{
						Code:         mcode,
						Name:         mcode + " 作业凭证",
						TargetEntity: nonempty(bp.TrackedEntity, bp.SubjectEntity),
						MaxAgeDays:   365,
						StageID:      st.ID,
					})
					matByCode[mcode] = len(bp.Materials) - 1
				}
			}
			for _, ci := range act.CheckItems {
				upsertProp(st.ID, act.ID, act.Lane, act.Kind, actActionID, ci, false)
			}
			for _, out := range act.Outputs {
				upsertProp(st.ID, act.ID, act.Lane, act.Kind, actActionID, out, true)
			}
		}
	}

	// 将所有保留但未被卡片移除的显式属性对账项追加回来（如单主体切换时过滤无效实体）。
	validEnt := map[string]bool{}
	for _, e := range bp.Entities {
		validEnt[e.Key] = true
	}
	for _, prev := range bp.SupplyBindings {
		if prev.TargetKind == "property" && !seen[prev.ID] && validEnt[prev.Entity] {
			seen[prev.ID] = true
			ordered = append(ordered, prev)
		}
	}

	// 为每份 MaterialSpec 生成或同步收件槽对账行（material:<CODE>）。
	for i := range bp.Materials {
		mat := &bp.Materials[i]
		id := "material:" + mat.Code
		if prev, ok := existing[id]; ok {
			if prev.SlotBound {
				mat.SlotBound = true
			}
			if prev.SupplySource == "unbound" && !prev.SlotBound {
				mat.SlotBound = false
			}
		}
		supply := ""
		if mat.SlotBound {
			supply = schema.BlueprintSupplyDoc
		}
		ordered = append(ordered, schema.BlueprintSupplyBinding{
			ID:              id,
			TargetKind:      "material",
			Entity:          nonempty(mat.TargetEntity, nonempty(bp.TrackedEntity, bp.SubjectEntity)),
			EntityLabel:     entLabels[nonempty(mat.TargetEntity, nonempty(bp.TrackedEntity, bp.SubjectEntity))],
			MaterialCode:    mat.Code,
			Label:           mat.Name,
			StageID:         mat.StageID,
			SupplySource:    supply,
			DocMaterialCode: mat.Code,
			SlotBound:       mat.SlotBound,
		})
	}

	bp.SupplyBindings = ordered
}

func blueprintActionID(bpID, stageID, actID string) string {
	return safeIdentifier("bp_"+bpID+"_"+stageID+"_"+actID, "bp_stage_action")
}

func blueprintSlotID(bpID, matCode string) string {
	return safeIdentifier("slot_"+strings.ToLower(bpID)+"_"+strings.ToLower(matCode), "slot_material")
}

func (s *Service) evaluateBlueprintSupply(bp *schema.BlueprintDef, ctx context.Context, catalogCache map[string]*domain.Dataset) (int, []BlueprintSupplyItemView) {
	stageNames := map[string]string{}
	for _, st := range bp.Stages {
		stageNames[st.ID] = st.Name
	}
	matByCode := map[string]schema.BlueprintMaterialSpec{}
	for _, m := range bp.Materials {
		matByCode[m.Code] = m
	}

	gapCount := 0
	items := make([]BlueprintSupplyItemView, 0, len(bp.SupplyBindings))
	for _, b := range bp.SupplyBindings {
		view := BlueprintSupplyItemView{
			BlueprintSupplyBinding: b,
			StageName:              stageNames[b.StageID],
		}
		switch b.TargetKind {
		case "material":
			mat, ok := matByCode[b.MaterialCode]
			bound := b.SlotBound || (ok && mat.SlotBound)
			view.SlotBound = bound
			if !bound {
				view.IsGap = true
				view.GapReason = fmt.Sprintf("作业凭证 %s（%s）尚未绑定案件上传收件槽位", b.MaterialCode, b.Label)
			}
		default:
			switch strings.TrimSpace(b.SupplySource) {
			case "", "unbound":
				view.IsGap = true
				view.GapReason = "尚未绑定供数来源（可绑定物理表列、文档抽取、阶段活动产出或人工录入）"
			case schema.BlueprintSupplyTable:
				dsID, col := strings.TrimSpace(b.Dataset), strings.TrimSpace(b.Column)
				if dsID == "" || col == "" {
					view.IsGap = true
					view.GapReason = "库表同步须同时指定物理表（Dataset）与源字段列（Column）"
				} else if s.catalog != nil {
					ds := s.lookupDataset(ctx, catalogCache, dsID)
					if ds == nil && len(catalogCache) > 0 {
						view.IsGap = true
						view.GapReason = fmt.Sprintf("数据目录中不存在物理表 %s", dsID)
					} else if ds != nil {
						foundCol := false
						for _, f := range ds.Schema.Fields {
							if f.Name == col {
								foundCol = true
								break
							}
						}
						if !foundCol {
							view.IsGap = true
							view.GapReason = fmt.Sprintf("物理表 %s 中不存在字段列 %s", dsID, col)
						}
					}
				}
			case schema.BlueprintSupplyDoc:
				code := strings.TrimSpace(b.DocMaterialCode)
				if code == "" {
					view.IsGap = true
					view.GapReason = "文档抽取须指定对应的作业凭证编码（如 M56 / M78）"
				} else if m, ok := matByCode[code]; ok && !m.SlotBound && !b.SlotBound {
					view.IsGap = true
					view.GapReason = fmt.Sprintf("依赖的作业凭证 %s 尚未绑定案件上传槽位", code)
				}
			case schema.BlueprintSupplyAction:
				if strings.TrimSpace(b.ActionRef) == "" {
					view.IsGap = true
					view.GapReason = "阶段活动产出须指定写入该字段的受控行动标识"
				}
			case schema.BlueprintSupplyInput:
				// 当阶段人工表单录入：显式确认合法，无缺口。
			default:
				view.IsGap = true
				view.GapReason = fmt.Sprintf("未知供数来源类型 %q", b.SupplySource)
			}
		}
		if view.IsGap {
			gapCount++
		}
		items = append(items, view)
	}
	return gapCount, items
}

// removeBlueprintCompiledArtifacts 在蓝图更新（如切换 matter/subject 定锚）或删除时清理上一版由本蓝图独有生成的派生定义，绝不误删基线已有定义。
func (s *Service) removeBlueprintCompiledArtifacts(d *draft, prev schema.BlueprintDef, next *schema.BlueprintDef) {
	m := d.model
	keepEntities := map[string]bool{}
	collectBP := func(b schema.BlueprintDef) {
		for _, e := range b.Entities {
			keepEntities[e.Key] = true
		}
		for _, r := range b.Relations {
			if r.BackingEntity != "" {
				keepEntities[r.BackingEntity] = true
			}
		}
	}
	if next != nil {
		collectBP(*next)
	}
	for _, obp := range m.Blueprints {
		if obp.ID == prev.ID {
			continue
		}
		collectBP(obp)
	}

	// 1. 清理本蓝图生成的 SlotProfiles、Actions、Logic（剩余蓝图将在紧随其后的重编译循环中按最新锚点重新生成）
	slotPrefix := "slot_" + strings.ToLower(prev.ID) + "_"
	m.SlotProfiles = slices.DeleteFunc(m.SlotProfiles, func(sp schema.SlotProfileDef) bool {
		return strings.HasPrefix(sp.ID, slotPrefix)
	})
	actIds := map[string]bool{}
	ruleIds := map[string]bool{}
	for _, st := range prev.Stages {
		for _, act := range st.Activities {
			if act.Lane == schema.BlueprintLaneHuman && act.Kind != schema.BlueprintActHumanGate {
				actIds[nonempty(act.ActionID, blueprintActionID(prev.ID, st.ID, act.ID))] = true
			}
			if act.RuleID != "" {
				ruleIds[act.RuleID] = true
			}
		}
	}
	publishedActions := map[string]bool{}
	for _, a := range d.published.Actions {
		publishedActions[a.ID] = true
	}
	m.Actions = slices.DeleteFunc(m.Actions, func(a schema.ActionDef) bool {
		return !publishedActions[a.ID] && (actIds[a.ID] || strings.HasPrefix(a.ID, "bp_"+prev.ID+"_"))
	})
	publishedLogic := map[string]bool{}
	for _, l := range d.published.Logic {
		publishedLogic[l.ID] = true
	}
	m.Logic = slices.DeleteFunc(m.Logic, func(l schema.LogicDef) bool {
		return !publishedLogic[l.ID] && (ruleIds[l.ID] || strings.HasPrefix(l.ID, "RULE_BP_"+strings.ToUpper(prev.ID)))
	})

	// 2. 清理本蓝图生成的非基线 Relations（剩余及更新后的蓝图会重新编译所需关系）
	publishedRels := map[string]bool{}
	for _, r := range d.published.Relations {
		publishedRels[r.Type] = true
	}
	prevRelKeys := map[string]bool{
		safeIdentifier(camelToSnake(prev.SubjectEntity)+"_"+camelToSnake(prev.TrackedEntity)+"s", "subject_matters"): true,
	}
	for _, r := range prev.Relations {
		prevRelKeys[r.Key] = true
		if r.BackingEntity != "" {
			prevRelKeys[r.Key+"_source"] = true
			prevRelKeys[r.Key+"_target"] = true
		}
	}
	m.Relations = slices.DeleteFunc(m.Relations, func(r schema.RelationDef) bool {
		return !publishedRels[r.Type] && prevRelKeys[r.Type]
	})

	// 3. 清理本蓝图生成的 Materials（仅限基线不存在且未被其他蓝图引用）
	otherMats := map[string]bool{}
	for _, mat := range d.published.MaterialCatalog {
		otherMats[mat.Code] = true
	}
	for _, obp := range m.Blueprints {
		if obp.ID == prev.ID {
			continue
		}
		for _, mat := range obp.Materials {
			otherMats[mat.Code] = true
		}
	}
	if next != nil {
		for _, mat := range next.Materials {
			otherMats[mat.Code] = true
		}
	}
	m.MaterialCatalog = slices.DeleteFunc(m.MaterialCatalog, func(mat schema.MaterialSpecDef) bool {
		return !otherMats[mat.Code]
	})

	// 4. 清理本蓝图独有生成且新蓝图、其他蓝图及手工定义均不再引用的 EntityTypes
	for _, e := range prev.Entities {
		if _, inPublished := d.published.EntityTypes[e.Key]; inPublished || keepEntities[e.Key] {
			continue
		}
		if dependency(m, Change{Kind: "entity", Key: e.Key}) != "" {
			continue
		}
		delete(m.EntityTypes, e.Key)
	}
	for _, r := range prev.Relations {
		if r.BackingEntity == "" {
			continue
		}
		if _, inPublished := d.published.EntityTypes[r.BackingEntity]; inPublished || keepEntities[r.BackingEntity] {
			continue
		}
		if dependency(m, Change{Kind: "entity", Key: r.BackingEntity}) != "" {
			continue
		}
		delete(m.EntityTypes, r.BackingEntity)
	}
}

// compileBlueprintIntoModel 将业务蓝图确定性编译注入当前租户的共享本体草稿（严格不导入未消费物理表、不生成旧 JourneyDef）。
func (s *Service) compileBlueprintIntoModel(ctx context.Context, m *schema.OntologyModel, bp *schema.BlueprintDef) error {
	if m.EntityTypes == nil {
		m.EntityTypes = make(map[string]schema.EntityTypeDef)
	}
	// 若模型启用了 MaterialCatalog / SlotProfiles / TruthPolicy 且尚未设置 Governance.RiskTier，默认启用 L2_OPERATIONAL 满足治理闭合校验。
	if m.Governance == nil {
		m.Governance = &schema.GovernanceDef{
			RiskTier:      schema.RiskTierOperational,
			BusinessState: schema.DefaultBusinessStateGovernance(),
		}
	} else if strings.TrimSpace(m.Governance.RiskTier) == "" {
		m.Governance.RiskTier = schema.RiskTierOperational
	}
	isHighRisk := strings.TrimSpace(m.Governance.RiskTier) == schema.RiskTierHighRiskDecision

	_, catalogCache, _ := s.listCatalogDatasets(ctx)

	// 1. 编译作业材料契约 MaterialCatalog（绝不落为领域 EntityTypes）
	matIndex := map[string]int{}
	for i, mat := range m.MaterialCatalog {
		matIndex[mat.Code] = i
	}
	for _, bmat := range bp.Materials {
		code := strings.TrimSpace(bmat.Code)
		if code == "" {
			continue
		}
		maxAge := bmat.MaxAgeDays
		if maxAge <= 0 {
			maxAge = 365
		}
		spec := schema.MaterialSpecDef{
			Code:       code,
			Name:       nonempty(bmat.Name, code),
			Category:   nonempty(bmat.Category, "blueprint_evidence"),
			MaxAgeDays: maxAge,
		}
		if idx, exists := matIndex[code]; exists {
			m.MaterialCatalog[idx] = spec
		} else {
			matIndex[code] = len(m.MaterialCatalog)
			m.MaterialCatalog = append(m.MaterialCatalog, spec)
		}
	}

	// 2. 编译按需消费的领域 EntityTypes（含业务状态属性与主键/显示标题）
	ensureEntity := func(spec schema.BlueprintEntitySpec) {
		if schema.IsReservedOperationalTypeName(spec.Key) {
			return
		}
		et, exists := m.EntityTypes[spec.Key]
		pk := nonempty(spec.PrimaryKey, defaultEntityPK(spec.Key))
		if exists && len(et.IdentityFields) > 0 {
			pk = et.IdentityFields[0]
		}
		if !exists {
			et = schema.EntityTypeDef{
				Alias:          nonempty(spec.Label, spec.Key),
				Description:    nonempty(spec.Description, fmt.Sprintf("由业务蓝图「%s」按需注入的业务对象", bp.Name)),
				IdentityFields: []string{pk},
				LifecycleState: schema.EntityLifecycleExperimental,
				Properties:     map[string]schema.PropertyDef{},
			}
		} else if et.Alias == "" {
			et.Alias = nonempty(spec.Label, spec.Key)
		}
		if isHighRisk && !schema.IsSafeHighRiskConflictStrategy(et.ConflictStrategy) {
			et.ConflictStrategy = schema.ConflictStrategyHumanReview
		} else if et.ConflictStrategy == "" {
			et.ConflictStrategy = schema.ConflictStrategyHumanReview
		}
		if et.Properties == nil {
			et.Properties = map[string]schema.PropertyDef{}
		}
		if _, hasPK := et.Properties[pk]; !hasPK {
			et.Properties[pk] = schema.PropertyDef{
				Type:        "string",
				Required:    true,
				Cardinality: schema.CardinalityOne,
				Semantic:    &schema.SemanticDef{Alias: nonempty(spec.Label, spec.Key) + "编号"},
			}
		}
		if !exists {
			disp := nonempty(spec.PrimaryDisplay, "name")
			if _, hasDisp := et.Properties[disp]; !hasDisp {
				et.Properties[disp] = schema.PropertyDef{
					Type:     "string",
					Semantic: &schema.SemanticDef{Alias: nonempty(spec.Label, spec.Key) + "名称"},
				}
			}
			et.PrimaryDisplay = disp
		}
		// 锚点跟踪实体自动具备业务状态字段（供阶段受控 Action 状态流转使用，替代旧 Journey）。
		anchorKey := nonempty(bp.TrackedEntity, bp.SubjectEntity)
		if spec.Key == anchorKey {
			if _, hasStatus := et.Properties["business_status"]; !hasStatus {
				et.Properties["business_status"] = schema.PropertyDef{
					Type:     "string",
					Semantic: &schema.SemanticDef{Alias: "当前办理阶段状态"},
					Supply: schema.SupplyDef{
						Kind:       schema.SupplyStateful,
						Descriptor: map[string]string{"state_machine_ref": bp.ID, "blueprint_ref": bp.ID},
					},
				}
			}
		}
		m.EntityTypes[spec.Key] = et
	}

	for _, ent := range bp.Entities {
		ensureEntity(ent)
	}
	for _, rel := range bp.Relations {
		if existingIdx, _ := findRelation(m, rel.Key); existingIdx >= 0 {
			// 增量工作空间已存在同名关系（如带金额属性与互保分析模板的 external_guarantee），直接复用不覆盖。
			continue
		}
		if rel.BackingEntity != "" {
			ensureEntity(schema.BlueprintEntitySpec{
				Key:            rel.BackingEntity,
				Label:          nonempty(rel.BackingEntityLabel, rel.Label+"记录"),
				PrimaryKey:     defaultEntityPK(rel.BackingEntity),
				PrimaryDisplay: "name",
				Role:           "bridge",
			})
		}
	}

	// 3. 编译人类经办活动对应的受控 ActionDef（Agent 泳道绝不生成写 Action）
	hasReviewGate := false
	for _, st := range bp.Stages {
		for _, act := range st.Activities {
			if act.Lane == schema.BlueprintLaneHuman && act.Kind == schema.BlueprintActHumanGate {
				hasReviewGate = true
			}
		}
	}
	anchorEntity := nonempty(bp.TrackedEntity, bp.SubjectEntity)
	actionIndex := map[string]int{}
	for i, a := range m.Actions {
		actionIndex[a.ID] = i
	}
	stagePrevState := "Draft"
	stageActionIDs := map[string][]string{}
	for si, st := range bp.Stages {
		nextState := safeIdentifier(st.ID, fmt.Sprintf("Stage_%02d", si+1))
		transitionedInStage := false
		for ai, act := range st.Activities {
			if act.Lane != schema.BlueprintLaneHuman || act.Kind == schema.BlueprintActHumanGate {
				continue
			}
			actID := nonempty(act.ActionID, blueprintActionID(bp.ID, st.ID, act.ID))
			bp.Stages[si].Activities[ai].ActionID = actID
			stageActionIDs[st.ID] = append(stageActionIDs[st.ID], actID)

			params := []schema.ActionParamDef{}
			effects := []schema.ActionEffectDef{}
			seenTargets := map[string]bool{}
			for _, out := range act.Outputs {
				if out.Kind == "deliverable" || out.Kind == "material" {
					continue
				}
				ent := nonempty(out.Entity, anchorEntity)
				prop := nonempty(out.Property, safeIdentifier(camelToSnake(out.Label), "confirmed_value"))
				if prop == "business_status" && ent == anchorEntity {
					continue
				}
				ptype := inferPropertyTypeFromLabel(nonempty(out.Label, prop), out.PropertyType)
				target := ent + "." + prop
				if seenTargets[target] {
					continue
				}
				seenTargets[target] = true
				params = append(params, schema.ActionParamDef{
					Name:     prop,
					Type:     ptype,
					Required: true,
					Source:   "human_input",
				})
				effects = append(effects, schema.ActionEffectDef{
					EffectType: "update_property",
					Target:     target,
					Expression: "params." + prop,
				})
			}

			transitions := []schema.ActionStateTransitionDef{}
			if !transitionedInStage {
				transitions = append(transitions, schema.ActionStateTransitionDef{
					ObjectType: anchorEntity,
					Property:   "business_status",
					From:       stagePrevState,
					To:         nextState,
				})
				stagePrevState = nextState
				transitionedInStage = true
			}

			actDef := schema.ActionDef{
				ID:           actID,
				Name:         act.Name,
				Alias:        fmt.Sprintf("%s · %s", st.Name, act.Name),
				Description:  nonempty(act.Description, fmt.Sprintf("由业务蓝图「%s」%s（岗位：%s）编译生成的受控人类操作", bp.Name, st.Name, nonempty(act.Role, "经办岗"))),
				TargetEntity: anchorEntity,
				Parameters:   params,
				Effects:      effects,
				Governance: schema.ActionGovernance{
					RequiresApproval:  hasReviewGate,
					AllowedActorKinds: []string{schema.ActorKindHuman},
				},
				StateTransitions: transitions,
			}
			if idx, exists := actionIndex[actID]; exists {
				m.Actions[idx] = actDef
			} else {
				actionIndex[actID] = len(m.Actions)
				m.Actions = append(m.Actions, actDef)
			}
		}
	}

	// 4. 编译四源供数契约（PropertyDef + BoundMappings + TruthPolicy + SlotProfiles）
	slotIndex := map[string]int{}
	for i, sp := range m.SlotProfiles {
		slotIndex[sp.ID] = i
	}
	for _, b := range bp.SupplyBindings {
		if b.TargetKind == "material" {
			if !b.SlotBound {
				continue
			}
			targetEnt := nonempty(b.Entity, anchorEntity)
			if _, ok := m.EntityTypes[targetEnt]; !ok {
				targetEnt = anchorEntity
			}
			slotID := blueprintSlotID(bp.ID, b.MaterialCode)
			sp := schema.SlotProfileDef{
				ID:                slotID,
				Name:              fmt.Sprintf("%s · %s 收件槽", bp.Name, b.Label),
				TargetKind:        schema.SlotTargetEntity,
				TargetRef:         targetEnt,
				RequiredMaterials: []string{b.MaterialCode},
			}
			if idx, exists := slotIndex[slotID]; exists {
				m.SlotProfiles[idx] = sp
			} else {
				slotIndex[slotID] = len(m.SlotProfiles)
				m.SlotProfiles = append(m.SlotProfiles, sp)
			}
			continue
		}

		et, exists := m.EntityTypes[b.Entity]
		if !exists {
			continue
		}
		if et.Properties == nil {
			et.Properties = map[string]schema.PropertyDef{}
		}
		prop := et.Properties[b.Property]
		prop.Type = inferPropertyTypeFromLabel(b.Label, b.PropertyType)
		prop.Required = prop.Required || b.Required
		if prop.Semantic == nil {
			prop.Semantic = &schema.SemanticDef{}
		}
		prop.Semantic.Alias = nonempty(b.Label, b.Property)
		pk := et.IdentityFields[0]

		switch strings.TrimSpace(b.SupplySource) {
		case schema.BlueprintSupplyTable:
			dsID, col := strings.TrimSpace(b.Dataset), strings.TrimSpace(b.Column)
			if dsID != "" && col != "" {
				upsertEntityTableMapping(&et, b.Entity, pk, dsID, col, b.Property, s.lookupDataset(ctx, catalogCache, dsID))
				prop.Supply = schema.SupplyDef{
					Kind: schema.SupplySourced,
					Descriptor: map[string]string{
						"source_ref":       dsID,
						"blueprint_ref":    bp.ID,
						"blueprint_supply": schema.BlueprintSupplyTable,
						"unit_transform":   b.UnitTransform,
					},
				}
				prop.TruthPolicy = nil
			} else {
				prop.Supply = schema.SupplyDef{
					Kind:       schema.SupplyNone,
					Descriptor: map[string]string{"blueprint_ref": bp.ID, "blueprint_supply": "unbound"},
				}
			}
		case schema.BlueprintSupplyDoc:
			code := strings.TrimSpace(b.DocMaterialCode)
			if code != "" {
				if _, hasMat := matIndex[code]; !hasMat {
					matIndex[code] = len(m.MaterialCatalog)
					m.MaterialCatalog = append(m.MaterialCatalog, schema.MaterialSpecDef{
						Code:       code,
						Name:       code + " 作业凭证",
						Category:   "blueprint_evidence",
						MaxAgeDays: 365,
					})
				}
				mapKey := upsertEntityDocMapping(&et, b.Entity, code, b.Property)
				prop.Supply = schema.SupplyDef{
					Kind: schema.SupplySourced,
					Descriptor: map[string]string{
						"source_ref":       mapKey,
						"blueprint_ref":    bp.ID,
						"blueprint_supply": schema.BlueprintSupplyDoc,
						"material_code":    code,
					},
				}
				prop.TruthPolicy = &schema.TruthPolicyDef{
					ResolutionStrategy: schema.TruthResolutionPriorityWithCheck,
					AuthorityOrder:     []string{code},
					AdjudicationMode:   schema.AdjudicationHumanConfirm,
				}
			} else {
				prop.Supply = schema.SupplyDef{
					Kind:       schema.SupplyNone,
					Descriptor: map[string]string{"blueprint_ref": bp.ID, "blueprint_supply": "unbound"},
				}
			}
		case schema.BlueprintSupplyAction:
			actRef := nonempty(strings.TrimSpace(b.ActionRef), bp.ID)
			prop.Supply = schema.SupplyDef{
				Kind: schema.SupplyStateful,
				Descriptor: map[string]string{
					"state_machine_ref": actRef,
					"blueprint_ref":     bp.ID,
					"blueprint_supply":  schema.BlueprintSupplyAction,
				},
			}
		case schema.BlueprintSupplyInput:
			prop.Supply = schema.SupplyDef{
				Kind: schema.SupplyDeclared,
				Descriptor: map[string]string{
					"declared_value":   "human_stage_input",
					"blueprint_ref":    bp.ID,
					"blueprint_supply": schema.BlueprintSupplyInput,
				},
			}
		default:
			prop.Supply = schema.SupplyDef{
				Kind:       schema.SupplyNone,
				Descriptor: map[string]string{"blueprint_ref": bp.ID, "blueprint_supply": "unbound"},
			}
		}

		et.Properties[b.Property] = prop
		m.EntityTypes[b.Entity] = et
	}

	// 5. 编译领域关系（含事项→主体关联及承载对象 backing_object 关系对）
	upsertRel := func(rel schema.RelationDef) {
		idx, _ := findRelation(m, rel.Type)
		if idx >= 0 {
			m.Relations[idx] = rel
		} else {
			m.Relations = append(m.Relations, rel)
		}
	}
	if bp.AnchorMode == schema.BlueprintAnchorMatter && bp.SubjectEntity != "" && bp.TrackedEntity != "" && bp.SubjectEntity != bp.TrackedEntity {
		relKey := safeIdentifier(camelToSnake(bp.SubjectEntity)+"_"+camelToSnake(bp.TrackedEntity)+"s", "subject_matters")
		if idx, _ := findRelation(m, relKey); idx < 0 {
			upsertRel(schema.RelationDef{
				Type:         relKey,
				Alias:        fmt.Sprintf("%s关联%s", bp.SubjectEntityLabel, bp.TrackedEntityLabel),
				SourceEntity: bp.SubjectEntity,
				TargetEntity: bp.TrackedEntity,
				Cardinality:  "1:N",
				Direction:    "directed",
				ForwardLabel: "发起" + bp.TrackedEntityLabel,
				ReverseLabel: "所属" + bp.SubjectEntityLabel,
			})
		}
	}
	for _, r := range bp.Relations {
		if existingIdx, _ := findRelation(m, r.Key); existingIdx >= 0 {
			continue
		}
		if _, ok := m.EntityTypes[r.SourceEntity]; !ok {
			continue
		}
		if _, ok := m.EntityTypes[r.TargetEntity]; !ok {
			continue
		}
		card := nonempty(r.Cardinality, "1:N")
		var mapping *schema.RelationMappingDef
		if r.BackingEntity != "" && schema.RelationCardinalityCode(card) == "M:N" {
			srcLeg := r.Key + "_source"
			dstLeg := r.Key + "_target"
			upsertRel(schema.RelationDef{
				Type:         srcLeg,
				Alias:        r.Label + "发起方",
				SourceEntity: r.BackingEntity,
				TargetEntity: r.SourceEntity,
				Cardinality:  "N:1",
				Direction:    "directed",
				ForwardLabel: "关联起点",
				ReverseLabel: "承载记录",
			})
			upsertRel(schema.RelationDef{
				Type:         dstLeg,
				Alias:        r.Label + "对手方",
				SourceEntity: r.BackingEntity,
				TargetEntity: r.TargetEntity,
				Cardinality:  "N:1",
				Direction:    "directed",
				ForwardLabel: "关联终点",
				ReverseLabel: "承载记录",
			})
			mapping = &schema.RelationMappingDef{
				Mode:         "backing_object",
				BridgeEntity: r.BackingEntity,
				SourceLink:   srcLeg,
				TargetLink:   dstLeg,
			}
		} else if schema.RelationCardinalityCode(card) == "M:N" {
			mapping = &schema.RelationMappingDef{Mode: "manual"}
		}
		upsertRel(schema.RelationDef{
			Type:         r.Key,
			Alias:        nonempty(r.Label, r.Key),
			Description:  r.Description,
			SourceEntity: r.SourceEntity,
			TargetEntity: r.TargetEntity,
			Cardinality:  card,
			Direction:    "directed",
			ForwardLabel: nonempty(r.ForwardLabel, nonempty(r.Label, "关联目标")),
			ReverseLabel: nonempty(r.ReverseLabel, "被"+nonempty(r.Label, "关联")),
			Mapping:      mapping,
		})
	}

	// 6. 编译系统托底槽确定性守卫规则（LogicDef）
	logicIndex := map[string]int{}
	for i, l := range m.Logic {
		logicIndex[l.ID] = i
	}
	for si, st := range bp.Stages {
		for ai, act := range st.Activities {
			if act.Lane != schema.BlueprintLaneSystem || act.Kind != schema.BlueprintActSystemRule {
				continue
			}
			ruleID := nonempty(act.RuleID, fmt.Sprintf("RULE_BP_%s_S%02d_%d", strings.ToUpper(safeIdentifier(bp.ID, "MAIN")), si+1, ai+1))
			bp.Stages[si].Activities[ai].RuleID = ruleID
			governs := append([]string{}, stageActionIDs[st.ID]...)
			ld := schema.LogicDef{
				ID:         ruleID,
				Name:       act.Name,
				Intent:     nonempty(act.RuleIntent, nonempty(act.Description, act.Name)),
				LogicType:  schema.LogicTypeValidation,
				AppliesTo:  anchorEntity,
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic},
				Expression: nonempty(act.RuleExpr, "true"),
				Strength:   schema.StrengthHard,
				Governs:    governs,
			}
			if idx, exists := logicIndex[ruleID]; exists {
				m.Logic[idx] = ld
			} else {
				logicIndex[ruleID] = len(m.Logic)
				m.Logic = append(m.Logic, ld)
			}
		}
	}

	return nil
}

func upsertEntityTableMapping(et *schema.EntityTypeDef, entityKey, pkProp, dsID, col, targetProp string, ds *domain.Dataset) {
	idx := -1
	for i, bm := range et.BoundMappings {
		if bm.Key == dsID {
			idx = i
			break
		}
	}
	pkCol := pkProp
	if ds != nil && len(ds.Schema.Fields) > 0 {
		foundPK := ""
		for _, f := range ds.Schema.Fields {
			lower := strings.ToLower(f.Name)
			if f.Name == pkProp || lower == "id" || strings.HasSuffix(lower, "_id") || strings.HasSuffix(lower, "_code") {
				if f.Name != col {
					foundPK = f.Name
					break
				}
			}
		}
		if foundPK != "" {
			pkCol = foundPK
		}
	}
	if idx < 0 {
		bm := schema.SourceMappingDef{
			Key:         dsID,
			BindsEntity: entityKey,
			FieldMap:    map[string]string{col: targetProp},
			IdentityMap: map[string]string{pkCol: pkProp},
		}
		if pkCol != col {
			bm.FieldMap[pkCol] = pkProp
		} else {
			bm.IdentityMap = map[string]string{col: pkProp}
		}
		et.BoundMappings = append(et.BoundMappings, bm)
		return
	}
	bm := et.BoundMappings[idx]
	if bm.BindsEntity == "" {
		bm.BindsEntity = entityKey
	}
	if bm.FieldMap == nil {
		bm.FieldMap = map[string]string{}
	}
	bm.FieldMap[col] = targetProp
	if len(bm.IdentityMap) == 0 {
		bm.IdentityMap = map[string]string{pkCol: pkProp}
		if _, used := bm.FieldMap[pkCol]; !used {
			bm.FieldMap[pkCol] = pkProp
		}
	}
	et.BoundMappings[idx] = bm
}

func upsertEntityDocMapping(et *schema.EntityTypeDef, entityKey, matCode, targetProp string) string {
	key := safeIdentifier("doc_"+strings.ToLower(matCode)+"_"+strings.ToLower(entityKey), "doc_material_source")
	idx := -1
	for i, bm := range et.BoundMappings {
		if bm.Key == key {
			idx = i
			break
		}
	}
	if idx < 0 {
		et.BoundMappings = append(et.BoundMappings, schema.SourceMappingDef{
			Key:         key,
			BindsEntity: entityKey,
			FieldProofs: map[string]schema.FieldProofDef{
				targetProp: {TargetField: targetProp, ProofLevel: schema.ProofLevelDirect},
			},
		})
		return key
	}
	if et.BoundMappings[idx].FieldProofs == nil {
		et.BoundMappings[idx].FieldProofs = map[string]schema.FieldProofDef{}
	}
	et.BoundMappings[idx].FieldProofs[targetProp] = schema.FieldProofDef{
		TargetField: targetProp,
		ProofLevel:  schema.ProofLevelDirect,
	}
	return key
}

func (s *Service) describeBlueprints(ctx context.Context, d *draft, doc *Document, liveViews map[string]ViewSummary) {
	datasets, catalogByID, catalogTotal := s.listCatalogDatasets(ctx)
	doc.AvailableDatasets = datasets
	doc.CatalogTablesTotal = catalogTotal
	doc.Blueprints = []BlueprintView{}
	doc.RemovedBlueprints = []string{}

	origByKey := map[string]schema.BlueprintDef{}
	for _, bp := range d.published.Blueprints {
		if bp.ID != "" {
			origByKey[bp.ID] = bp
		}
	}
	curKeys := map[string]bool{}
	for _, bp := range d.model.Blueprints {
		if bp.ID != "" {
			curKeys[bp.ID] = true
		}
	}
	for key := range origByKey {
		if !curKeys[key] {
			doc.RemovedBlueprints = append(doc.RemovedBlueprints, key)
		}
	}
	slices.Sort(doc.RemovedBlueprints)
	doc.Dirty = doc.Dirty || len(doc.RemovedBlueprints) > 0

	for _, bp := range d.model.Blueprints {
		if bp.ID == "" {
			continue
		}
		view := s.projectBlueprintView(ctx, d, bp, catalogByID, catalogTotal, liveViews)
		doc.Dirty = doc.Dirty || view.Changed
		doc.Blueprints = append(doc.Blueprints, view)
	}
}

func (s *Service) projectBlueprintView(ctx context.Context, d *draft, bp schema.BlueprintDef, catalogByID map[string]*domain.Dataset, catalogTotal int, liveViews map[string]ViewSummary) BlueprintView {
	var orig schema.BlueprintDef
	existed := false
	for _, obp := range d.published.Blueprints {
		if obp.ID == bp.ID {
			orig = obp
			existed = true
			break
		}
	}

	gapCount, supplyItems := s.evaluateBlueprintSupply(&bp, ctx, catalogByID)
	stageGaps := map[string]int{}
	claimedSet := map[string]bool{}
	for _, item := range supplyItems {
		if item.IsGap && item.StageID != "" {
			stageGaps[item.StageID]++
		}
		if item.SupplySource == schema.BlueprintSupplyTable && strings.TrimSpace(item.Dataset) != "" {
			claimedSet[strings.TrimSpace(item.Dataset)] = true
		}
	}
	for _, st := range bp.Stages {
		for _, act := range st.Activities {
			if strings.TrimSpace(act.SyncDataset) != "" {
				claimedSet[strings.TrimSpace(act.SyncDataset)] = true
			}
		}
	}
	claimedTables := make([]string, 0, len(claimedSet))
	for t := range claimedSet {
		claimedTables = append(claimedTables, t)
	}
	slices.Sort(claimedTables)
	effectiveTotal := catalogTotal
	if effectiveTotal < len(claimedTables) {
		effectiveTotal = len(claimedTables)
	}
	filteredCount := effectiveTotal - len(claimedTables)
	if filteredCount < 0 {
		filteredCount = 0
	}

	// 1. 编译对象投影（严格区分当前蓝图自身消费属性 vs 共享对象全量属性）
	stageTraces := map[string][]string{}
	scopedPropsByEnt := map[string]map[string]bool{}
	recordScopedProp := func(ent, prop string) {
		if ent == "" || prop == "" {
			return
		}
		if scopedPropsByEnt[ent] == nil {
			scopedPropsByEnt[ent] = map[string]bool{}
		}
		scopedPropsByEnt[ent][prop] = true
	}
	for _, st := range bp.Stages {
		for _, act := range st.Activities {
			for _, ref := range append(append([]schema.BlueprintElementRef{}, act.CheckItems...), act.Outputs...) {
				if ref.Kind == "deliverable" || ref.Kind == "material" {
					continue
				}
				ent := nonempty(ref.Entity, nonempty(bp.TrackedEntity, bp.SubjectEntity))
				if !slices.Contains(stageTraces[ent], st.Name) {
					stageTraces[ent] = append(stageTraces[ent], st.Name)
				}
				if ref.Property != "" {
					recordScopedProp(ent, ref.Property)
				}
			}
		}
	}
	for _, b := range bp.SupplyBindings {
		if b.TargetKind == "property" && b.Entity != "" && b.Property != "" {
			recordScopedProp(b.Entity, b.Property)
		}
	}
	sharedEntCounts := map[string]int{}
	for _, obp := range d.model.Blueprints {
		for _, oe := range obp.Entities {
			sharedEntCounts[oe.Key]++
		}
	}

	anchorKey := nonempty(bp.TrackedEntity, bp.SubjectEntity)
	compiledEntities := []BlueprintCompiledEntityView{}
	for _, entSpec := range bp.Entities {
		et, ok := d.model.EntityTypes[entSpec.Key]
		props := []string{}
		pk := nonempty(entSpec.PrimaryKey, defaultEntityPK(entSpec.Key))
		if ok {
			if len(et.IdentityFields) > 0 {
				pk = et.IdentityFields[0]
			}
			for pname := range et.Properties {
				props = append(props, pname)
			}
			slices.Sort(props)
		}
		recordScopedProp(entSpec.Key, pk)
		if entSpec.Key == anchorKey {
			recordScopedProp(entSpec.Key, "business_status")
		}
		scopedList := make([]string, 0, len(scopedPropsByEnt[entSpec.Key]))
		for p := range scopedPropsByEnt[entSpec.Key] {
			scopedList = append(scopedList, p)
		}
		slices.Sort(scopedList)
		_, inPublished := d.published.EntityTypes[entSpec.Key]
		compiledEntities = append(compiledEntities, BlueprintCompiledEntityView{
			Key:                 entSpec.Key,
			Label:               nonempty(entSpec.Label, nonempty(et.Alias, entSpec.Key)),
			Role:                nonempty(entSpec.Role, "participant"),
			PrimaryKey:          pk,
			ScopedPropertyCount: len(scopedList),
			ScopedProperties:    scopedList,
			PropertyCount:       len(props),
			Properties:          props,
			SharedWithBase:      inPublished || sharedEntCounts[entSpec.Key] > 1,
			TraceStages:         stageTraces[entSpec.Key],
		})
	}

	// 2. 编译关系投影
	compiledRelations := []BlueprintCompiledRelationView{}
	if bp.AnchorMode == schema.BlueprintAnchorMatter && bp.SubjectEntity != "" && bp.TrackedEntity != "" && bp.SubjectEntity != bp.TrackedEntity {
		relKey := safeIdentifier(camelToSnake(bp.SubjectEntity)+"_"+camelToSnake(bp.TrackedEntity)+"s", "subject_matters")
		compiledRelations = append(compiledRelations, BlueprintCompiledRelationView{
			Key:          relKey,
			Label:        fmt.Sprintf("%s关联%s", bp.SubjectEntityLabel, bp.TrackedEntityLabel),
			SourceEntity: bp.SubjectEntity,
			TargetEntity: bp.TrackedEntity,
			Cardinality:  "1:N",
		})
	}
	for _, r := range bp.Relations {
		compiledRelations = append(compiledRelations, BlueprintCompiledRelationView{
			Key:                r.Key,
			Label:              nonempty(r.Label, r.Key),
			SourceEntity:       r.SourceEntity,
			TargetEntity:       r.TargetEntity,
			Cardinality:        nonempty(r.Cardinality, "1:N"),
			BackingEntity:      r.BackingEntity,
			BackingEntityLabel: r.BackingEntityLabel,
			StageID:            r.StageID,
		})
	}

	// 3. 编译作业材料投影
	compiledMaterials := []BlueprintCompiledMaterialView{}
	for _, mat := range bp.Materials {
		slotID := ""
		if mat.SlotBound {
			slotID = blueprintSlotID(bp.ID, mat.Code)
		}
		compiledMaterials = append(compiledMaterials, BlueprintCompiledMaterialView{
			Code:         mat.Code,
			Name:         mat.Name,
			TargetEntity: nonempty(mat.TargetEntity, nonempty(bp.TrackedEntity, bp.SubjectEntity)),
			MaxAgeDays:   mat.MaxAgeDays,
			SlotBound:    mat.SlotBound,
			SlotID:       slotID,
			StageID:      mat.StageID,
		})
	}

	// 4. 编译受控人类行动与守卫规则投影
	checkerRole := ""
	for _, st := range bp.Stages {
		for _, act := range st.Activities {
			if act.Lane == schema.BlueprintLaneHuman && act.Kind == schema.BlueprintActHumanGate && checkerRole == "" {
				checkerRole = act.Role
			}
		}
	}
	compiledActions := []BlueprintCompiledActionView{}
	compiledRules := []BlueprintCompiledRuleView{}
	anchorEntity := nonempty(bp.TrackedEntity, bp.SubjectEntity)
	for si, st := range bp.Stages {
		for ai, act := range st.Activities {
			if act.Lane == schema.BlueprintLaneHuman && act.Kind != schema.BlueprintActHumanGate {
				actID := nonempty(act.ActionID, blueprintActionID(bp.ID, st.ID, act.ID))
				compiledActions = append(compiledActions, BlueprintCompiledActionView{
					Key:              actID,
					Label:            act.Name,
					TargetEntity:     anchorEntity,
					MakerRole:        act.Role,
					CheckerRole:      checkerRole,
					RequiresApproval: checkerRole != "",
					AllowedActors:    []string{schema.ActorKindHuman},
					StageID:          st.ID,
				})
			}
			if act.Lane == schema.BlueprintLaneSystem && act.Kind == schema.BlueprintActSystemRule {
				ruleID := nonempty(act.RuleID, fmt.Sprintf("RULE_BP_%s_S%02d_%d", strings.ToUpper(safeIdentifier(bp.ID, "MAIN")), si+1, ai+1))
				compiledRules = append(compiledRules, BlueprintCompiledRuleView{
					ID:         ruleID,
					Name:       act.Name,
					Intent:     nonempty(act.RuleIntent, nonempty(act.Description, act.Name)),
					Expression: nonempty(act.RuleExpr, "true"),
					AppliesTo:  anchorEntity,
					StageID:    st.ID,
				})
			}
		}
	}

	changed := !existed || !sameDefinition(orig, bp)
	status := "published"
	if !existed {
		status = "added"
	} else if changed {
		status = "modified"
	}

	compiledSceneViews, archGraph := s.buildSolutionSceneViewsAndArchGraph(
		d,
		bp,
		existed,
		changed,
		supplyItems,
		claimedTables,
		catalogByID,
		compiledEntities,
		compiledRelations,
		compiledMaterials,
		compiledActions,
		compiledRules,
		liveViews,
	)

	return BlueprintView{
		BlueprintDef:        bp,
		Status:              status,
		Changed:             changed,
		DataGapCount:        gapCount,
		StageGapCounts:      stageGaps,
		CatalogTablesTotal:  catalogTotal,
		ClaimedTablesCount:  len(claimedTables),
		FilteredTablesCount: filteredCount,
		ClaimedTables:       claimedTables,
		CompiledEntities:    compiledEntities,
		CompiledRelations:   compiledRelations,
		CompiledMaterials:   compiledMaterials,
		CompiledActions:     compiledActions,
		CompiledRules:       compiledRules,
		CompiledSceneViews:  compiledSceneViews,
		ArchGraph:           archGraph,
		SupplyItems:         supplyItems,
	}
}

// EvaluateAllBlueprintSupplyGaps 供发布预检门禁汇总草稿中所有业务蓝图的未消解 DataGap。
func (s *Service) EvaluateAllBlueprintSupplyGaps(ctx context.Context, m *schema.OntologyModel) (int, []string) {
	if m == nil || len(m.Blueprints) == 0 {
		return 0, nil
	}
	_, catalogByID, _ := s.listCatalogDatasets(ctx)
	totalGaps := 0
	reasons := []string{}
	for i := range m.Blueprints {
		bp := m.Blueprints[i]
		gaps, items := s.evaluateBlueprintSupply(&bp, ctx, catalogByID)
		totalGaps += gaps
		for _, item := range items {
			if !item.IsGap {
				continue
			}
			stageLabel := nonempty(item.StageName, item.StageID)
			targetLabel := item.Label
			if item.TargetKind == "material" && item.MaterialCode != "" {
				targetLabel = item.MaterialCode + " " + item.Label
			} else if item.EntityLabel != "" {
				targetLabel = item.EntityLabel + "·" + item.Label
			}
			if len(reasons) < 5 {
				reasons = append(reasons, fmt.Sprintf("「%s」%s · %s（%s）", bp.Name, stageLabel, targetLabel, item.GapReason))
			}
		}
	}
	return totalGaps, reasons
}

func autoMatchCatalogSupply(bp *schema.BlueprintDef, catalog map[string]*domain.Dataset) map[string]bool {
	matchedTables := map[string]bool{}
	dsIDs := make([]string, 0, len(catalog))
	for id := range catalog {
		dsIDs = append(dsIDs, id)
	}
	slices.Sort(dsIDs)

	for i := range bp.SupplyBindings {
		b := &bp.SupplyBindings[i]
		if b.TargetKind != "property" || (b.SupplySource != "" && b.SupplySource != "unbound") {
			continue
		}
		propLower := strings.ToLower(b.Property)
		for _, dsID := range dsIDs {
			ds := catalog[dsID]
			if ds == nil {
				continue
			}
			for _, f := range ds.Schema.Fields {
				colLower := strings.ToLower(f.Name)
				if colLower == propLower || strings.HasSuffix(colLower, "_"+propLower) ||
					(propLower == "exposure_amt" && (colLower == "exposure_amt" || colLower == "loan_amount" || colLower == "facility_amt")) ||
					(propLower == "credit_code" && (colLower == "credit_code" || colLower == "uscc" || colLower == "unified_credit_code")) ||
					(propLower == "appraised_value_fen" && (colLower == "appraised_value" || colLower == "appraised_value_fen")) {
					b.SupplySource = schema.BlueprintSupplyTable
					b.Dataset = ds.ID
					b.Column = f.Name
					if b.PropertyType == "money_fen" && !strings.HasSuffix(colLower, "_fen") {
						b.UnitTransform = "yuan_to_fen"
					}
					matchedTables[ds.ID] = true
					break
				}
			}
			if b.SupplySource == schema.BlueprintSupplyTable {
				break
			}
		}
	}
	return matchedTables
}

func buildBlueprintDraftFromProse(req BlueprintExtractRequest, prose, anchorMode string) schema.BlueprintDef {
	isSupplyChain := strings.Contains(prose, "供应链") || strings.Contains(prose, "保理") ||
		strings.Contains(prose, "应收账款") || strings.Contains(prose, "发票")
	isPostLoan := strings.Contains(prose, "贷后") || strings.Contains(prose, "重估") ||
		strings.Contains(prose, "巡检") || strings.Contains(prose, "市价异动")
	isCreditDD := !isSupplyChain && !isPostLoan && (strings.Contains(prose, "授信") || strings.Contains(prose, "尽调") ||
		strings.Contains(prose, "押品") || strings.Contains(prose, "担保") ||
		strings.Contains(strings.ToLower(prose), "ltv") || strings.Contains(prose, "融资"))

	bpID := safeIdentifier(req.ID, "")
	if bpID == "" {
		switch {
		case isSupplyChain:
			bpID = "supply_chain_factoring_onboarding"
		case isPostLoan:
			bpID = "post_loan_collateral_revaluation"
		case isCreditDD:
			bpID = "corporate_credit_due_diligence"
		default:
			bpID = "business_blueprint_main"
		}
	}

	if isSupplyChain {
		name := nonempty(strings.TrimSpace(req.Name), "供应链应收账款保理准入蓝图")
		bp := schema.BlueprintDef{
			ID:                  bpID,
			Name:                name,
			Description:         "围绕供应商应收账款转让融资的贸易背景核查、发票与买方确权穿透、中登网登记核验及异人终审封签流程。",
			SourceDocName:       nonempty(req.SourceDocName, "供应链保理业务操作规程 v1.8"),
			SourceProse:         prose,
			ConcurrencyQuestion: "同一家供应商客户是否可能同时在办多笔不同批次的应收账款保理申请？",
			AnchorMode:          anchorMode,
			TrackedEntity:       "FactoringApplication",
			TrackedEntityLabel:  "保理融资申请",
			SubjectEntity:       "Organization",
			SubjectEntityLabel:  "企业客户",
			CheckCatalog:        req.CheckCatalog,
			Entities: []schema.BlueprintEntitySpec{
				{Key: "FactoringApplication", Label: "保理融资申请", PrimaryKey: "factoring_id", PrimaryDisplay: "name", Role: "tracked"},
				{Key: "Organization", Label: "企业客户", PrimaryKey: "org_id", PrimaryDisplay: "name", Role: "subject"},
				{Key: "TradeReceivable", Label: "应收账款凭证", PrimaryKey: "receivable_id", PrimaryDisplay: "name", Role: "participant"},
			},
			Relations: []schema.BlueprintRelationSpec{
				{
					Key:          "factoring_receivables",
					Label:        "保理纳管应收账款",
					SourceEntity: nonemptyIf(anchorMode == schema.BlueprintAnchorMatter, "FactoringApplication", "Organization"),
					TargetEntity: "TradeReceivable",
					Cardinality:  "1:N",
					ForwardLabel: "纳管应收款",
					ReverseLabel: "所属保理申请",
					StageID:      "stage_02",
				},
			},
			Materials: []schema.BlueprintMaterialSpec{
				{Code: "M31", Name: "增值税电子发票查验单", Category: "trade", TargetEntity: "TradeReceivable", MaxAgeDays: 90, SlotBound: true, Required: true, StageID: "stage_02"},
				{Code: "M34", Name: "中登网应收账款转让登记证明", Category: "trade", TargetEntity: "FactoringApplication", MaxAgeDays: 180, SlotBound: false, Required: true, StageID: "stage_02"},
			},
			Stages: []schema.BlueprintStageDef{
				{
					ID:    "stage_01",
					Order: 1,
					Name:  "贸易背景与核心额度初核",
					Goal:  "核实供应商主体资质、核心企业买方额度及申请保理融资额",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:   "act_sc1_human",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanEntry,
							Name: "保理进件与核心买方额度初核",
							Role: "供应链客户经理",
							CheckItems: []schema.BlueprintElementRef{
								{Entity: "Organization", EntityLabel: "企业客户", Property: "credit_code", Label: "供应商信用代码", PropertyType: "string"},
								{Entity: "FactoringApplication", EntityLabel: "保理融资申请", Property: "factoring_amt_fen", Label: "申请保理融资金额", PropertyType: "money_fen"},
							},
							Outputs: []schema.BlueprintElementRef{
								{Entity: "FactoringApplication", EntityLabel: "保理融资申请", Property: "core_buyer_name", Label: "核定核心买方名称", PropertyType: "string"},
							},
							SourceExcerpt: "第一章 第4条：供应链客户经理受理保理申请时，须核对供应商主体信用代码及核心企业买方授信可用额度。",
						},
						{
							ID:          "act_sc1_sync",
							Lane:        schema.BlueprintLaneSystem,
							Kind:        schema.BlueprintActSystemSync,
							Name:        "自动同步客户主档消费列",
							Role:        "系统自动托底",
							SyncDataset: "t_org_customer",
						},
					},
				},
				{
					ID:    "stage_02",
					Order: 2,
					Name:  "发票查验与买方确权穿透",
					Goal:  "提取发票查验单与中登网登记件，人工裁决买方确权有效性并核算融资比例",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:             "act_sc2_agent",
							Lane:           schema.BlueprintLaneAgent,
							Kind:           schema.BlueprintActAgentExtract,
							Name:           "解析发票与中登登记件起草待核实单",
							Role:           "贸易单证提取助手",
							InputMaterials: []string{"M31", "M34"},
							Outputs:        []schema.BlueprintElementRef{{Kind: "deliverable", Label: "《待核实单》"}},
							SourceExcerpt:  "第二章 第9条：对增值税发票查验单（M31）及中登网转让登记证明（M34）提取要素，交客户经理核对重号与质押冲突。",
						},
						{
							ID:   "act_sc2_human",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanAdjudicate,
							Name: "裁决买方确权有效性与保理成数",
							Role: "供应链客户经理",
							CheckItems: []schema.BlueprintElementRef{
								{Entity: "TradeReceivable", EntityLabel: "应收账款凭证", Property: "invoice_amount_fen", Label: "发票含税金额", PropertyType: "money_fen"},
								{Entity: "TradeReceivable", EntityLabel: "应收账款凭证", Property: "buyer_confirmed", Label: "核心买方确权状态", PropertyType: "boolean"},
							},
							Outputs: []schema.BlueprintElementRef{
								{Entity: "FactoringApplication", EntityLabel: "保理融资申请", Property: "advance_rate_bps", Label: "核定保理融资比例", PropertyType: "rate_bps"},
							},
							SourceExcerpt: "第二章 第12条：必须取得核心企业买方确权且融资比例不超过应收账款净额的 80%（8000 bps）。",
						},
						{
							ID:         "act_sc2_rule",
							Lane:       schema.BlueprintLaneSystem,
							Kind:       schema.BlueprintActSystemRule,
							Name:       "保理融资成数 80% 红线守卫",
							Role:       "系统自动托底",
							RuleID:     "RULE_FACTORING_ADVANCE_RATE",
							RuleIntent: "保理融资比例不得超过 80%（8000 bps）",
							RuleExpr:   "advance_rate_bps <= 8000",
						},
					},
				},
				{
					ID:    "stage_03",
					Order: 3,
					Name:  "保理独立终审与封签",
					Goal:  "保理审查岗异人独立复核，通过后自动封签放款台账",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:              "act_sc3_gate",
							Lane:            schema.BlueprintLaneHuman,
							Kind:            schema.BlueprintActHumanGate,
							Name:            "保理业务独立终审门禁",
							Role:            "保理审查岗",
							MakerActivityID: "act_sc2_human",
							MaxReturns:      2,
							Description:     "强制审贷分离复核（禁止客户经理自审、禁止 Agent 代批）",
							SourceExcerpt:   "第三章 第16条：保理审查岗独立复核贸易真实性与中登网唯一登记顺位，通过后封签准入。",
						},
						{
							ID:   "act_sc3_seal",
							Lane: schema.BlueprintLaneSystem,
							Kind: schema.BlueprintActSystemSeal,
							Name: "放行后自动封签并落保理正式账本",
							Role: "系统自动托底",
						},
					},
				},
			},
			Edges: []schema.BlueprintEdgeDef{
				{ID: "edge_sc_1_2", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_sc1_human", ToActivityID: "act_sc2_human", Label: "主干流转"},
				{ID: "edge_sc_prop", Kind: schema.BlueprintEdgeProposal, FromActivityID: "act_sc2_agent", ToActivityID: "act_sc2_human", Label: "《待核实单》"},
				{ID: "edge_sc_2_3", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_sc2_human", ToActivityID: "act_sc3_gate", Label: "提交审查"},
				{ID: "edge_sc_ret", Kind: schema.BlueprintEdgeReturn, FromActivityID: "act_sc3_gate", ToActivityID: "act_sc2_human", Label: "确权存疑退回补查 · 限 2 次", MaxReturns: 2},
			},
			SupplyBindings: []schema.BlueprintSupplyBinding{
				{
					ID:           "Organization.credit_code",
					TargetKind:   "property",
					Entity:       "Organization",
					EntityLabel:  "企业客户",
					Property:     "credit_code",
					Label:        "供应商信用代码",
					PropertyType: "string",
					Required:     true,
					StageID:      "stage_01",
					ActivityID:   "act_sc1_human",
					SupplySource: schema.BlueprintSupplyInput,
				},
				{
					ID:           "FactoringApplication.factoring_amt_fen",
					TargetKind:   "property",
					Entity:       "FactoringApplication",
					EntityLabel:  "保理融资申请",
					Property:     "factoring_amt_fen",
					Label:        "申请保理融资金额",
					PropertyType: "money_fen",
					Required:     true,
					StageID:      "stage_01",
					ActivityID:   "act_sc1_human",
					SupplySource: schema.BlueprintSupplyInput,
				},
				{
					ID:              "TradeReceivable.invoice_amount_fen",
					TargetKind:      "property",
					Entity:          "TradeReceivable",
					EntityLabel:     "应收账款凭证",
					Property:        "invoice_amount_fen",
					Label:           "发票含税金额",
					PropertyType:    "money_fen",
					StageID:         "stage_02",
					ActivityID:      "act_sc2_human",
					SupplySource:    schema.BlueprintSupplyDoc,
					DocMaterialCode: "M31",
					SlotBound:       true,
					AdjudicatorRole: "供应链客户经理",
				},
				{
					ID:           "TradeReceivable.buyer_confirmed",
					TargetKind:   "property",
					Entity:       "TradeReceivable",
					EntityLabel:  "应收账款凭证",
					Property:     "buyer_confirmed",
					Label:        "核心买方确权状态",
					PropertyType: "boolean",
					StageID:      "stage_02",
					ActivityID:   "act_sc2_human",
					SupplySource: schema.BlueprintSupplyUnbound,
				},
			},
		}
		normalizeBlueprint(&bp)
		return bp
	}

	if isPostLoan {
		name := nonempty(strings.TrimSpace(req.Name), "押品贷后重估与风险预警处置蓝图")
		bp := schema.BlueprintDef{
			ID:                  bpID,
			Name:                name,
			Description:         "针对存量授信押品市价异动或定期巡检的重估任务触发、现场查勘提取裁决及风险资产独立复核流程。",
			SourceDocName:       nonempty(req.SourceDocName, "押品贷后动态重估管理办法 v3.0"),
			SourceProse:         prose,
			ConcurrencyQuestion: "同一件抵质押物在不同年度或风险事件下是否会产生多笔独立的贷后重估工单？",
			AnchorMode:          anchorMode,
			TrackedEntity:       "RevaluationTask",
			TrackedEntityLabel:  "贷后重估任务",
			SubjectEntity:       "CollateralAsset",
			SubjectEntityLabel:  "抵质押物",
			CheckCatalog:        req.CheckCatalog,
			Entities: []schema.BlueprintEntitySpec{
				{Key: "RevaluationTask", Label: "贷后重估任务", PrimaryKey: "reval_task_id", PrimaryDisplay: "name", Role: "tracked"},
				{Key: "CollateralAsset", Label: "抵质押物", PrimaryKey: "collateral_id", PrimaryDisplay: "name", Role: "subject"},
			},
			Materials: []schema.BlueprintMaterialSpec{
				{Code: "M82", Name: "贷后现场查勘与重估报告", Category: "post_loan", TargetEntity: "RevaluationTask", MaxAgeDays: 90, SlotBound: false, Required: true, StageID: "stage_02"},
			},
			Stages: []schema.BlueprintStageDef{
				{
					ID:    "stage_01",
					Order: 1,
					Name:  "市价异动监测与任务立案",
					Goal:  "登记押品市价跌幅预警并立案贷后重估核查",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:   "act_pl1_human",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanEntry,
							Name: "登记贷后重估核查范围",
							Role: "贷后管户经理",
							CheckItems: []schema.BlueprintElementRef{
								{Entity: "CollateralAsset", EntityLabel: "抵质押物", Property: "appraised_value_fen", Label: "原入账评估净值", PropertyType: "money_fen"},
							},
							Outputs: []schema.BlueprintElementRef{
								{Entity: "RevaluationTask", EntityLabel: "贷后重估任务", Property: "trigger_reason", Label: "触发重估原因", PropertyType: "string"},
							},
							SourceExcerpt: "第一章 第2条：抵质押物市场价格指数下跌超 15% 时，管户经理须在 5 个工作日内发起贷后重估任务。",
						},
						{
							ID:   "act_pl1_agent",
							Lane: schema.BlueprintLaneAgent,
							Kind: schema.BlueprintActAgentAssist,
							Name: "周边司法拍卖与挂牌均价初筛",
							Role: "估值监测助手",
							Description: "↑ 同阶段只读拉取同片区近期成交均价供管户经理参考",
						},
					},
				},
				{
					ID:    "stage_02",
					Order: 2,
					Name:  "现场查勘提取与重估裁决",
					Goal:  "解析现场查勘与重估单，裁决最新重估净值与敞口覆盖率",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:             "act_pl2_agent",
							Lane:           schema.BlueprintLaneAgent,
							Kind:           schema.BlueprintActAgentExtract,
							Name:           "解析贷后查勘重估报告产出待核实单",
							Role:           "材料提取助手",
							InputMaterials: []string{"M82"},
							Outputs:        []schema.BlueprintElementRef{{Kind: "deliverable", Label: "《待核实单》"}},
							SourceExcerpt:  "第二章 第7条：提取现场查勘与重估报告（M82）中的现状完好度、空置率及最新评估净值。",
						},
						{
							ID:   "act_pl2_human",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanAdjudicate,
							Name: "认定最新重估净值与折价率",
							Role: "贷后管户经理",
							Outputs: []schema.BlueprintElementRef{
								{Entity: "RevaluationTask", EntityLabel: "贷后重估任务", Property: "revalued_amount_fen", Label: "认定重估净值", PropertyType: "money_fen"},
							},
						},
						{
							ID:         "act_pl2_rule",
							Lane:       schema.BlueprintLaneSystem,
							Kind:       schema.BlueprintActSystemRule,
							Name:       "重估净值非零有效性守卫",
							Role:       "系统自动托底",
							RuleID:     "RULE_POST_LOAN_REVAL_POSITIVE",
							RuleIntent: "认定重估净值必须大于 0",
							RuleExpr:   "revalued_amount_fen > 0",
						},
					},
				},
				{
					ID:    "stage_03",
					Order: 3,
					Name:  "风险资产独立复核封签",
					Goal:  "风险资产管理岗异人独立复核重估结论并更新押品正式估值",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:              "act_pl3_gate",
							Lane:            schema.BlueprintLaneHuman,
							Kind:            schema.BlueprintActHumanGate,
							Name:            "押品重估独立复核门禁",
							Role:            "风险资产管理岗",
							MakerActivityID: "act_pl2_human",
							MaxReturns:      1,
							SourceExcerpt:   "第三章 第11条：风险资产管理岗独立复核现场查勘依据与重估折价合理性，复核通过后封签生效。",
						},
						{
							ID:   "act_pl3_seal",
							Lane: schema.BlueprintLaneSystem,
							Kind: schema.BlueprintActSystemSeal,
							Name: "放行后自动封签并更新押品重估台账",
							Role: "系统自动托底",
						},
					},
				},
			},
			Edges: []schema.BlueprintEdgeDef{
				{ID: "edge_pl_1_2", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_pl1_human", ToActivityID: "act_pl2_human", Label: "主干流转"},
				{ID: "edge_pl_prop", Kind: schema.BlueprintEdgeProposal, FromActivityID: "act_pl2_agent", ToActivityID: "act_pl2_human", Label: "《待核实单》"},
				{ID: "edge_pl_2_3", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_pl2_human", ToActivityID: "act_pl3_gate", Label: "提交复核"},
				{ID: "edge_pl_ret", Kind: schema.BlueprintEdgeReturn, FromActivityID: "act_pl3_gate", ToActivityID: "act_pl2_human", Label: "查勘依据不足退回 · 限 1 次", MaxReturns: 1},
			},
			SupplyBindings: []schema.BlueprintSupplyBinding{
				{
					ID:           "CollateralAsset.appraised_value_fen",
					TargetKind:   "property",
					Entity:       "CollateralAsset",
					EntityLabel:  "抵质押物",
					Property:     "appraised_value_fen",
					Label:        "原入账评估净值",
					PropertyType: "money_fen",
					StageID:      "stage_01",
					ActivityID:   "act_pl1_human",
					SupplySource: schema.BlueprintSupplyInput,
				},
			},
		}
		normalizeBlueprint(&bp)
		return bp
	}

	if isCreditDD {
		name := nonempty(strings.TrimSpace(req.Name), "对公授信尽调与押品核验蓝图")
		bp := schema.BlueprintDef{
			ID:                  bpID,
			Name:                name,
			Description:         "围绕单笔对公融资申请的进件底数核查、押品与租赁穿透、超限增信分流及异人独立终审封签流程。",
			SourceDocName:       nonempty(req.SourceDocName, "对公授信尽调作业指导书"),
			SourceProse:         prose,
			ConcurrencyQuestion: "同一家企业客户是否可能同时在办多笔不同的融资申请？",
			AnchorMode:          anchorMode,
			TrackedEntity:       "CreditFacility",
			TrackedEntityLabel:  "融资项",
			SubjectEntity:       "Organization",
			SubjectEntityLabel:  "企业客户",
			CheckCatalog:        req.CheckCatalog,
			Entities: []schema.BlueprintEntitySpec{
				{Key: "CreditFacility", Label: "融资项", PrimaryKey: "facility_id", PrimaryDisplay: "name", Role: "tracked"},
				{Key: "Organization", Label: "企业客户", PrimaryKey: "org_id", PrimaryDisplay: "name", Role: "subject"},
				{Key: "CollateralAsset", Label: "抵质押物", PrimaryKey: "collateral_id", PrimaryDisplay: "name", Role: "participant"},
			},
			Relations: []schema.BlueprintRelationSpec{
				{
					Key:          "facility_collaterals",
					Label:        "押品增信担保",
					SourceEntity: nonemptyIf(anchorMode == schema.BlueprintAnchorMatter, "CreditFacility", "Organization"),
					TargetEntity: "CollateralAsset",
					Cardinality:  "1:N",
					ForwardLabel: "关联押品",
					ReverseLabel: "担保业务",
					StageID:      "stage_02",
				},
				{
					Key:                "external_guarantee",
					Label:              "企业对外担保",
					Description:        "多笔担保合同由独立担保合同台账承载，支持互保闭环穿透与单笔核验",
					SourceEntity:       "Organization",
					TargetEntity:       "Organization",
					Cardinality:        "M:N",
					ForwardLabel:       "对外担保",
					ReverseLabel:       "获保企业",
					BackingEntity:      "GuaranteeContract",
					BackingEntityLabel: "担保合同台账",
					StageID:            "stage_01",
				},
			},
			Materials: []schema.BlueprintMaterialSpec{
				{Code: "M56", Name: "不动产评估报告", Category: "collateral", TargetEntity: "CollateralAsset", MaxAgeDays: 180, SlotBound: true, Required: true, StageID: "stage_02"},
				{Code: "M78", Name: "押品租赁合同与破租承诺函", Category: "collateral", TargetEntity: "CollateralAsset", MaxAgeDays: 365, SlotBound: false, Required: true, StageID: "stage_02"},
			},
			Stages: []schema.BlueprintStageDef{
				{
					ID:    "stage_01",
					Order: 1,
					Name:  "进件与底数核查",
					Goal:  "建档确认借款主体身份与申请敞口，筛查对外互保线索",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:   "act_s1_human_entry",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanEntry,
							Name: "进件建档与底数初核",
							Role: "客户经理",
							CheckItems: []schema.BlueprintElementRef{
								{Entity: "Organization", EntityLabel: "企业客户", Property: "credit_code", Label: "统一社会信用代码", PropertyType: "string"},
								{Entity: "CreditFacility", EntityLabel: "融资项", Property: "exposure_amt", Label: "申请授信敞口金额", PropertyType: "money_fen"},
							},
							Outputs: []schema.BlueprintElementRef{
								{Entity: "CreditFacility", EntityLabel: "融资项", Property: "purpose_summary", Label: "融资用途核定摘要", PropertyType: "string"},
							},
							SourceExcerpt: "第一章 第3条：客户经理受理授信进件时，须核对借款企业统一社会信用代码、申请敞口金额及融资用途。",
						},
						{
							ID:            "act_s1_agent_screen",
							Lane:          schema.BlueprintLaneAgent,
							Kind:          schema.BlueprintActAgentAssist,
							Name:          "互保圈与征信线索初筛",
							Role:          "关联筛查助手",
							Description:   "↑ 同阶段只读辅助客户经理识别潜在互保闭环，不自动写入结论",
							SourceExcerpt: "第一章 第5条：利用智能工具辅助开展对外担保闭环初筛，结果仅供主办客户经理尽调参考。",
						},
						{
							ID:          "act_s1_sys_sync",
							Lane:        schema.BlueprintLaneSystem,
							Kind:        schema.BlueprintActSystemSync,
							Name:        "自动同步信贷与客户底表消费列",
							Role:        "系统自动托底",
							SyncDataset: "t_credit_facility",
						},
					},
				},
				{
					ID:    "stage_02",
					Order: 2,
					Name:  "押品与租赁穿透",
					Goal:  "提取评估报告与租赁原件，由客户经理裁决有效估值与破租承诺",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:             "act_s2_agent_extract",
							Lane:           schema.BlueprintLaneAgent,
							Kind:           schema.BlueprintActAgentExtract,
							Name:           "解析评估与租赁原件起草待核实单",
							Role:           "材料提取助手",
							InputMaterials: []string{"M56", "M78"},
							Outputs: []schema.BlueprintElementRef{
								{Kind: "deliverable", Label: "《待核实单》"},
							},
							SourceExcerpt: "第二章 第8条：对不动产评估报告（M56）及租赁合同（M78）提取关键估值与租约条款，生成待核实单交主办调查人逐项核验。",
						},
						{
							ID:   "act_s2_human_adjudicate",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanAdjudicate,
							Name: "裁决押品估值与破租承诺",
							Role: "客户经理",
							CheckItems: []schema.BlueprintElementRef{
								{Entity: "CollateralAsset", EntityLabel: "抵质押物", Property: "appraised_value_fen", Label: "押品评估净值", PropertyType: "money_fen"},
								{Entity: "CollateralAsset", EntityLabel: "抵质押物", Property: "has_waiver_letter", Label: "破租承诺状态", PropertyType: "boolean"},
							},
							Outputs: []schema.BlueprintElementRef{
								{Entity: "CollateralAsset", EntityLabel: "抵质押物", Property: "confirmed_ltv_bps", Label: "核定抵质押率 LTV", PropertyType: "rate_bps"},
							},
							SourceExcerpt: "第二章 第11条：存在先租后抵情形的，客户经理须核实承租人破租承诺状态并认定最终抵质押率（LTV）。",
						},
						{
							ID:         "act_s2_sys_ltv",
							Lane:       schema.BlueprintLaneSystem,
							Kind:       schema.BlueprintActSystemRule,
							Name:       "押品 LTV 70% 红线守卫计算",
							Role:       "系统自动托底",
							RuleID:     "RULE_FACILITY_COLLATERAL_LTV",
							RuleIntent: "核定抵质押率不得超过 70%（7000 bps），超限须进入增信方案调整阶段",
							RuleExpr:   "confirmed_ltv_bps <= 7000",
						},
					},
				},
				{
					ID:    "stage_03",
					Order: 3,
					Name:  "增信方案调整",
					Goal:  "针对 LTV > 70% 的业务追加保证金或调降授信敞口",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:   "act_s3_human_mitigate",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanAdjudicate,
							Name: "落实追加缓释或调降敞口",
							Role: "客户经理",
							Outputs: []schema.BlueprintElementRef{
								{Entity: "CreditFacility", EntityLabel: "融资项", Property: "mitigation_plan", Label: "增信缓释落实方案", PropertyType: "string"},
							},
							SourceExcerpt: "第三章 第15条：抵质押率超 70% 的申请，须追加保证金、补充担保或调减授信敞口后方可提交审查。",
						},
						{
							ID:         "act_s3_sys_recalc",
							Lane:       schema.BlueprintLaneSystem,
							Kind:       schema.BlueprintActSystemRule,
							Name:       "自动复算增信后风险敞口",
							Role:       "系统自动托底",
							RuleID:     "RULE_FACILITY_MITIGATION_RECALC",
							RuleIntent: "增信调整阶段必须填写明确的缓释落实方案",
							RuleExpr:   "mitigation_plan != ''",
						},
					},
				},
				{
					ID:    "stage_04",
					Order: 4,
					Name:  "独立审查与封签",
					Goal:  "授信审查岗异人独立终审（Checker ≠ Maker），通过后自动封签落账",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:              "act_s4_human_gate",
							Lane:            schema.BlueprintLaneHuman,
							Kind:            schema.BlueprintActHumanGate,
							Name:            "授信独立审查终审门禁",
							Role:            "授信审查岗",
							MakerActivityID: "act_s2_human_adjudicate",
							MaxReturns:      2,
							Description:     "终审门禁强制异人复核（禁止客户经理自审自批、禁止 Agent 代批），未通过退回押品穿透补查",
							SourceExcerpt:   "第四章 第20条：授信审查岗实行审贷分离独立复核，退回补充调查最多不超过 2 次；审查通过后封签归档。",
						},
						{
							ID:   "act_s4_sys_seal",
							Lane: schema.BlueprintLaneSystem,
							Kind: schema.BlueprintActSystemSeal,
							Name: "放行后自动封签案卷并落正式账本",
							Role: "系统自动托底",
						},
					},
				},
			},
			Edges: []schema.BlueprintEdgeDef{
				{ID: "edge_s1_s2", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_s1_human_entry", ToActivityID: "act_s2_human_adjudicate", Label: "主干流转"},
				{ID: "edge_s2_proposal", Kind: schema.BlueprintEdgeProposal, FromActivityID: "act_s2_agent_extract", ToActivityID: "act_s2_human_adjudicate", Label: "《待核实单》"},
				{ID: "edge_s2_s4_pass", Kind: schema.BlueprintEdgeBranch, FromActivityID: "act_s2_human_adjudicate", ToActivityID: "act_s4_human_gate", Label: "LTV ≤ 70% 直达审查", Condition: "confirmed_ltv_bps <= 7000"},
				{ID: "edge_s2_s3_high", Kind: schema.BlueprintEdgeBranch, FromActivityID: "act_s2_human_adjudicate", ToActivityID: "act_s3_human_mitigate", Label: "LTV > 70% 增信分流", Condition: "confirmed_ltv_bps > 7000"},
				{ID: "edge_s3_s4", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_s3_human_mitigate", ToActivityID: "act_s4_human_gate", Label: "增信后送审"},
				{ID: "edge_s4_return_s2", Kind: schema.BlueprintEdgeReturn, FromActivityID: "act_s4_human_gate", ToActivityID: "act_s2_human_adjudicate", Label: "未通过退回补查 · 限 2 次", MaxReturns: 2},
			},
			SupplyBindings: []schema.BlueprintSupplyBinding{
				{
					ID:           "Organization.credit_code",
					TargetKind:   "property",
					Entity:       "Organization",
					EntityLabel:  "企业客户",
					Property:     "credit_code",
					Label:        "统一社会信用代码",
					PropertyType: "string",
					Required:     true,
					StageID:      "stage_01",
					ActivityID:   "act_s1_human_entry",
					SupplySource: schema.BlueprintSupplyInput,
				},
				{
					ID:           "CreditFacility.exposure_amt",
					TargetKind:   "property",
					Entity:       "CreditFacility",
					EntityLabel:  "融资项",
					Property:     "exposure_amt",
					Label:        "申请授信敞口金额",
					PropertyType: "money_fen",
					Required:     true,
					StageID:      "stage_01",
					ActivityID:   "act_s1_human_entry",
					SupplySource: schema.BlueprintSupplyInput,
				},
				{
					ID:              "CollateralAsset.appraised_value_fen",
					TargetKind:      "property",
					Entity:          "CollateralAsset",
					EntityLabel:     "抵质押物",
					Property:        "appraised_value_fen",
					Label:           "押品评估净值",
					PropertyType:    "money_fen",
					StageID:         "stage_02",
					ActivityID:      "act_s2_human_adjudicate",
					SupplySource:    schema.BlueprintSupplyDoc,
					DocMaterialCode: "M56",
					SlotBound:       true,
					AdjudicatorRole: "客户经理",
				},
				{
					ID:           "CollateralAsset.has_waiver_letter",
					TargetKind:   "property",
					Entity:       "CollateralAsset",
					EntityLabel:  "抵质押物",
					Property:     "has_waiver_letter",
					Label:        "破租承诺状态",
					PropertyType: "boolean",
					StageID:      "stage_02",
					ActivityID:   "act_s2_human_adjudicate",
					SupplySource: schema.BlueprintSupplyUnbound, // 显式保留为待核对 DataGap
				},
			},
		}
		normalizeBlueprint(&bp)
		return bp
	}

	// 通用业务流程解析：按行/句号切分阶段，自动构建合规三泳道骨架与一项待接源字段供对账核验。
	lines := splitProseSteps(prose)
	name := nonempty(strings.TrimSpace(req.Name), "新建业务权责蓝图")
	bp := schema.BlueprintDef{
		ID:                  bpID,
		Name:                name,
		Description:         "从业务流程描述自动提取的阶段权责与供数对账草案。",
		SourceDocName:       nonempty(req.SourceDocName, "业务流程说明"),
		SourceProse:         prose,
		ConcurrencyQuestion: "同一客户主体是否可能同时在办多笔不同的业务申请？",
		AnchorMode:          anchorMode,
		TrackedEntity:       "BusinessApplication",
		TrackedEntityLabel:  "业务申请单",
		SubjectEntity:       "CustomerAccount",
		SubjectEntityLabel:  "客户主体",
		CheckCatalog:        req.CheckCatalog,
		Entities: []schema.BlueprintEntitySpec{
			{Key: "BusinessApplication", Label: "业务申请单", PrimaryKey: "application_id", PrimaryDisplay: "name", Role: "tracked"},
			{Key: "CustomerAccount", Label: "客户主体", PrimaryKey: "customer_id", PrimaryDisplay: "name", Role: "subject"},
		},
		Materials: []schema.BlueprintMaterialSpec{
			{Code: "M01", Name: "业务申请附件原件", Category: "general", TargetEntity: "BusinessApplication", MaxAgeDays: 365, SlotBound: false, Required: true, StageID: "stage_01"},
		},
	}

	if len(lines) < 2 {
		lines = []string{"受理业务申请并提取附件材料", "业务复核岗独立终审并归档"}
	}
	var prevHumanID string
	var firstHumanID string
	for i, stepText := range lines {
		sid := fmt.Sprintf("stage_%02d", i+1)
		isLast := i == len(lines)-1
		if isLast {
			gateID := fmt.Sprintf("act_%s_gate", sid)
			bp.Stages = append(bp.Stages, schema.BlueprintStageDef{
				ID:    sid,
				Order: i + 1,
				Name:  truncateTitle(stepText, fmt.Sprintf("阶段 %02d · 独立复核", i+1)),
				Goal:  stepText,
				Activities: []schema.BlueprintActivityDef{
					{
						ID:              gateID,
						Lane:            schema.BlueprintLaneHuman,
						Kind:            schema.BlueprintActHumanGate,
						Name:            "独立复核终审门禁",
						Role:            "独立复核岗",
						MakerActivityID: firstHumanID,
						MaxReturns:      1,
						SourceExcerpt:   stepText,
					},
					{
						ID:   fmt.Sprintf("act_%s_seal", sid),
						Lane: schema.BlueprintLaneSystem,
						Kind: schema.BlueprintActSystemSeal,
						Name: "门禁通过后自动封签落账",
						Role: "系统自动托底",
					},
				},
			})
			if prevHumanID != "" {
				bp.Edges = append(bp.Edges, schema.BlueprintEdgeDef{
					ID:             fmt.Sprintf("edge_%d_to_gate", i),
					Kind:           schema.BlueprintEdgeFlow,
					FromActivityID: prevHumanID,
					ToActivityID:   gateID,
					Label:          "提交终审",
				})
			}
			if firstHumanID != "" {
				bp.Edges = append(bp.Edges, schema.BlueprintEdgeDef{
					ID:             "edge_gate_return",
					Kind:           schema.BlueprintEdgeReturn,
					FromActivityID: gateID,
					ToActivityID:   firstHumanID,
					Label:          "退回补充核实 · 限 1 次",
					MaxReturns:     1,
				})
			}
			continue
		}

		humanID := fmt.Sprintf("act_%s_human", sid)
		acts := []schema.BlueprintActivityDef{}
		if i == 0 {
			agentID := fmt.Sprintf("act_%s_agent", sid)
			acts = append(acts, schema.BlueprintActivityDef{
				ID:             agentID,
				Lane:           schema.BlueprintLaneAgent,
				Kind:           schema.BlueprintActAgentExtract,
				Name:           "解析附件产出待核实单",
				Role:           "材料提取助手",
				InputMaterials: []string{"M01"},
				Outputs:        []schema.BlueprintElementRef{{Kind: "deliverable", Label: "《待核实单》"}},
				SourceExcerpt:  stepText,
			})
			bp.Edges = append(bp.Edges, schema.BlueprintEdgeDef{
				ID:             "edge_s1_proposal",
				Kind:           schema.BlueprintEdgeProposal,
				FromActivityID: agentID,
				ToActivityID:   humanID,
				Label:          "《待核实单》",
			})
		}
		acts = append(acts, schema.BlueprintActivityDef{
			ID:   humanID,
			Lane: schema.BlueprintLaneHuman,
			Kind: schema.BlueprintActHumanAdjudicate,
			Name: truncateTitle(stepText, fmt.Sprintf("阶段 %02d 经办核实", i+1)),
			Role: "业务经办岗",
			CheckItems: []schema.BlueprintElementRef{
				{
					Entity:       "BusinessApplication",
					EntityLabel:  "业务申请单",
					Property:     fmt.Sprintf("stage_%02d_amount_fen", i+1),
					Label:        fmt.Sprintf("阶段%d核查金额", i+1),
					PropertyType: "money_fen",
				},
			},
			Outputs: []schema.BlueprintElementRef{
				{
					Entity:       "BusinessApplication",
					EntityLabel:  "业务申请单",
					Property:     fmt.Sprintf("stage_%02d_opinion", i+1),
					Label:        fmt.Sprintf("阶段%d经办认定意见", i+1),
					PropertyType: "string",
				},
			},
			SourceExcerpt: stepText,
		})
		acts = append(acts, schema.BlueprintActivityDef{
			ID:         fmt.Sprintf("act_%s_rule", sid),
			Lane:       schema.BlueprintLaneSystem,
			Kind:       schema.BlueprintActSystemRule,
			Name:       "阶段必填与额度合规守卫",
			Role:       "系统自动托底",
			RuleIntent: "确保经办认定意见非空且金额合规",
			RuleExpr:   fmt.Sprintf("stage_%02d_opinion != ''", i+1),
		})
		bp.Stages = append(bp.Stages, schema.BlueprintStageDef{
			ID:         sid,
			Order:      i + 1,
			Name:       truncateTitle(stepText, fmt.Sprintf("阶段 %02d", i+1)),
			Goal:       stepText,
			Activities: acts,
		})
		if firstHumanID == "" {
			firstHumanID = humanID
		}
		if prevHumanID != "" {
			bp.Edges = append(bp.Edges, schema.BlueprintEdgeDef{
				ID:             fmt.Sprintf("edge_%d_%d", i, i+1),
				Kind:           schema.BlueprintEdgeFlow,
				FromActivityID: prevHumanID,
				ToActivityID:   humanID,
				Label:          "流转下一阶段",
			})
		}
		prevHumanID = humanID
	}

	normalizeBlueprint(&bp)
	return bp
}

func nonemptyIf(cond bool, t, f string) string {
	if cond {
		return t
	}
	return f
}

func splitProseSteps(prose string) []string {
	raw := strings.FieldsFunc(prose, func(r rune) bool {
		return r == '\n' || r == '；' || r == ';' || r == '。'
	})
	out := []string{}
	for _, item := range raw {
		clean := strings.TrimSpace(item)
		clean = strings.TrimLeft(clean, "0123456789.、)） -•\t")
		clean = strings.TrimSpace(clean)
		if clean != "" {
			out = append(out, clean)
		}
		if len(out) >= 6 {
			break
		}
	}
	return out
}

func truncateTitle(s, fallback string) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) == 0 {
		return fallback
	}
	if len(runes) > 14 {
		return string(runes[:14])
	}
	return string(runes)
}
