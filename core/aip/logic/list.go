package logic

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// LogicListService 提供 T-005C 逻辑工作台所需的完整逻辑列表。
type LogicListService struct {
	snapshot SnapshotProvider
}

func NewLogicListService(snapshot SnapshotProvider) *LogicListService {
	return &LogicListService{snapshot: snapshot}
}

// LogicListParams 查询参数
type LogicListParams struct {
	Keyword  string // 模糊搜索 name/intent
	Status   string // ready/solid/review/draft/all
	Strength string // hard/firm/soft/advisory/all
	Supply   string // expert/declared/learned/sourced/all
	Gap      string // gap(仅看有治理缺口)/clean(仅看已收紧)/all
}

// CognitiveLogicListResponse T-005C 契约响应
type CognitiveLogicListResponse struct {
	Summary LogicListSummary `json:"summary"`
	Items   []LogicListItem  `json:"items"`
}

type LogicListSummary struct {
	Total           int `json:"total"`
	RunnableCount   int `json:"runnable_count"`
	ReviewCount     int `json:"review_count"`
	UnassignedCount int `json:"unassigned_count"`
	// GapCount 有治理缺口的事理数（缺禁止推理/转人工条件/证据要求），目录页据此提示待收紧。
	GapCount int `json:"gap_count"`
}

type LogicListItem struct {
	Version              string                    `json:"version"`
	PublicationStatus    string                    `json:"publication_status"`
	Inputs               []schema.LogicPortDef     `json:"inputs"`
	Output               *schema.LogicPortDef      `json:"output"`
	Condition            *schema.LogicConditionDef `json:"condition"`
	ID                   string                    `json:"id"`
	Name                 string                    `json:"name"`
	Intent               string                    `json:"intent"`
	IntentRevision       string                    `json:"intent_revision"`
	LogicType            string                    `json:"logic_type"`
	LogicTypeLabel       string                    `json:"logic_type_label"`
	Deprecated           bool                      `json:"deprecated"`
	AbilityRef           *LogicAbilityRef          `json:"ability_ref"`
	Scenario             string                    `json:"scenario"`
	AppliesTo            []LogicAppliesEntry       `json:"applies_to"`
	Status               string                    `json:"status"`
	StatusLabel          string                    `json:"status_label"`
	Strength             string                    `json:"strength"`
	StrengthLabel        string                    `json:"strength_label"`
	Supply               LogicSupplyInfo           `json:"supply"`
	Scope                string                    `json:"scope"`
	Reads                []string                  `json:"reads"`
	Writes               []string                  `json:"writes"`
	EvidenceRequirements []string                  `json:"evidence_requirements"`
	Priority             int                       `json:"priority"`
	OnConflict           string                    `json:"on_conflict"`
	SampleInput          string                    `json:"sample_input"`
	Hint                 string                    `json:"hint"`

	// ── 负向下界与召回态 —— 与元模型 LogicDef 同名字段一一对位 ──
	Prohibitions  []string           `json:"prohibitions"`
	Boundaries    []string           `json:"boundaries"`
	ReviewWhen    []string           `json:"review_when"`
	ExclusiveWith []string           `json:"exclusive_with"`
	Retrieval     *LogicRetrievalDTO `json:"retrieval"`
	// Resolution 裁决方式，前端据此判断该显示会话/决策表/编排哪种实现视图。
	Resolution      string `json:"resolution"`
	ResolutionLabel string `json:"resolution_label"`
	// GovernanceGap 治理缺口:reasoning 缺负向下界等,供目录页显示"待收紧"。
	GovernanceGap []string `json:"governance_gap"`
}

// LogicRetrievalDTO 召回态触发的传输形态。
type LogicRetrievalDTO struct {
	AlwaysRecall    bool     `json:"always_recall"`
	SurfaceCues     []string `json:"surface_cues"`
	SemanticQueries []string `json:"semantic_queries"`
}

type LogicAbilityRef struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type LogicAppliesEntry struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
}

type LogicSupplyInfo struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

// ListLogics 返回完整逻辑列表，符合 T-005C 契约。
func (s *LogicListService) ListLogics(ctx context.Context, params LogicListParams) (*CognitiveLogicListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}

	// 构建 capability → logic 反向索引
	capByLogic := buildCapabilityByLogicIndex(model.LegacyScenarioPolicies)

	items := make([]LogicListItem, 0, len(model.Logic))
	runnableCount := 0
	reviewCount := 0
	unassignedCount := 0
	gapCount := 0

	for _, l := range model.Logic {
		// 关键字过滤
		if params.Keyword != "" {
			kw := strings.ToLower(params.Keyword)
			if !strings.Contains(strings.ToLower(l.Name), kw) &&
				!strings.Contains(strings.ToLower(l.Intent), kw) &&
				!strings.Contains(strings.ToLower(l.ID), kw) {
				continue
			}
		}

		// 计算 status
		status := deriveLogicStatus(l)

		// 筛选
		if params.Status != "" && params.Status != "all" && status != params.Status {
			continue
		}
		if params.Strength != "" && params.Strength != "all" && l.Strength != params.Strength {
			continue
		}
		if params.Supply != "" && params.Supply != "all" && l.Supply.Kind != params.Supply {
			continue
		}

		// ability_ref
		var abilityRef *LogicAbilityRef
		if cap, ok := capByLogic[l.ID]; ok {
			abilityRef = &LogicAbilityRef{ID: cap.id, Label: cap.label}
		}

		item := buildLogicItem(l, model, capByLogic, status)

		// 治理缺口筛选 —— gap 由 buildLogicItem 派生，故在构造后过滤。
		if params.Gap != "" && params.Gap != "all" {
			hasGap := len(item.GovernanceGap) > 0
			if (params.Gap == "gap") != hasGap {
				continue
			}
		}
		items = append(items, item)

		// 统计
		switch status {
		case "ready":
			runnableCount++
		case "review":
			reviewCount++
		}
		if abilityRef == nil {
			unassignedCount++
		}
		if len(item.GovernanceGap) > 0 {
			gapCount++
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })

	return &CognitiveLogicListResponse{
		Summary: LogicListSummary{
			Total:           len(items),
			RunnableCount:   runnableCount,
			ReviewCount:     reviewCount,
			UnassignedCount: unassignedCount,
			GapCount:        gapCount,
		},
		Items: items,
	}, nil
}

// LogicProvenance 知识追溯区块 — 单条事理的来历指针。
// 只返回来源指针(supply 来历 + source_ref 标签 + provenance_ref ID),
// 台账正文在 ledger_doc 指向的 PROVENANCE.md,后端不加载正文。
type LogicProvenance struct {
	SupplyKind    string `json:"supply_kind"`    // expert/declared/learned/sourced
	SupplyLabel   string `json:"supply_label"`   // 中文:专家经验/人工声明/...
	SourceRef     string `json:"source_ref"`     // descriptor[source_ref]:prompt_all_units/...
	SourceLabel   string `json:"source_label"`   // 中文:通用提示词/职责清单/...
	ProvenanceRef string `json:"provenance_ref"` // descriptor[provenance_ref]:PROV-rule_xxx
	LedgerDoc     string `json:"ledger_doc"`     // 台账正文位置
	// 以下来自结构化台账 provenance.yaml（按 provenance_ref 关联）
	SourceFiles  []string `json:"source_files"` // 印证文件（代表）
	Universality string   `json:"universality"` // 通用 / 单位特有
	VariantNote  string   `json:"variant_note"` // 变体/加强说明
}

// LogicDetailResponse 单条事理详情 = 列表 item 全字段 + provenance 区块。
type LogicDetailResponse struct {
	LogicListItem
	Provenance LogicProvenance `json:"provenance"`
}

// provenanceLedgerDoc 来源台账正文文件(相对 model pack 根)。
const provenanceLedgerDoc = "ontology/PROVENANCE.md"

// GetLogicDetail 返回单条事理详情,含知识追溯 provenance 区块。
func (s *LogicListService) GetLogicDetail(ctx context.Context, id string) (*LogicDetailResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}

	var found *schema.LogicDef
	for i := range model.Logic {
		if model.Logic[i].ID == id {
			found = &model.Logic[i]
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("logic %q not found", id)
	}

	capByLogic := buildCapabilityByLogicIndex(model.LegacyScenarioPolicies)
	item := buildLogicItem(*found, model, capByLogic, deriveLogicStatus(*found))

	desc := found.Supply.Descriptor
	sourceRef := descriptorValue(desc, "source_ref")
	provRef := descriptorValue(desc, "provenance_ref")
	prov := LogicProvenance{
		SupplyKind:    found.Supply.Kind,
		SupplyLabel:   supplyLabel(found.Supply.Kind),
		SourceRef:     sourceRef,
		SourceLabel:   sourceRefLabel(sourceRef),
		ProvenanceRef: provRef,
		LedgerDoc:     provenanceLedgerDoc,
		SourceFiles:   []string{},
	}
	// 按 provenance_ref 关联结构化台账,填充来源明细
	if provRef != "" {
		for i := range model.Provenance {
			if model.Provenance[i].Ref == provRef {
				e := model.Provenance[i]
				prov.SourceFiles = nonNilSlice(e.SourceFiles)
				prov.Universality = e.Universality
				prov.VariantNote = e.VariantNote
				break
			}
		}
	}

	return &LogicDetailResponse{LogicListItem: item, Provenance: prov}, nil
}

func descriptorValue(desc map[string]string, key string) string {
	if desc == nil {
		return ""
	}
	return desc[key]
}

// buildLogicItem 把一条 LogicDef 投影成列表/详情共用的 item。
// 列表(ListLogics)和详情(GetLogicDetail)都调它,避免两套构造逻辑分叉。
func buildLogicItem(l schema.LogicDef, model *schema.OntologyModel, capByLogic map[string]capRef, status string) LogicListItem {
	var abilityRef *LogicAbilityRef
	if cap, ok := capByLogic[l.ID]; ok {
		abilityRef = &LogicAbilityRef{ID: cap.id, Label: cap.label}
	}

	appliesTo := make([]LogicAppliesEntry, 0)
	if l.AppliesTo != "" {
		label := l.AppliesTo
		if et, exists := model.EntityTypes[l.AppliesTo]; exists {
			label = firstNonEmpty(et.Alias, l.AppliesTo)
		}
		appliesTo = append(appliesTo, LogicAppliesEntry{ID: l.AppliesTo, Label: label, Kind: "entity_type"})
	}

	scopeStr := ""
	scenario := ""
	if l.Scope != nil {
		parts := make([]string, 0, 3)
		if l.Scope.Domain != "" {
			parts = append(parts, l.Scope.Domain)
		}
		if l.Scope.UnitRef != "" {
			parts = append(parts, l.Scope.UnitRef)
		}
		if l.Scope.Scenario != "" {
			parts = append(parts, l.Scope.Scenario)
		}
		scopeStr = strings.Join(parts, " / ")
		scenario = l.Scope.Scenario
	}

	evidenceReqs := make([]string, 0)
	if l.Evidence != nil {
		if l.Evidence.Required {
			evidenceReqs = append(evidenceReqs, "命中后必须产出证据")
		}
		if l.Evidence.SourceSpanRequired {
			evidenceReqs = append(evidenceReqs, "必须有原文片段")
		}
		evidenceReqs = append(evidenceReqs, l.Evidence.Fields...)
	}

	strengthCode := defaultStr2(l.Strength, "soft")
	resolutionKind := defaultStr2(l.Resolution.Kind, schema.ResolutionReasoning)

	var retrieval *LogicRetrievalDTO
	if l.Retrieval != nil {
		retrieval = &LogicRetrievalDTO{
			AlwaysRecall:    l.Retrieval.AlwaysRecall,
			SurfaceCues:     nonNilSlice(l.Retrieval.SurfaceCues),
			SemanticQueries: nonNilSlice(l.Retrieval.SemanticQueries),
		}
	}

	// 治理缺口：目录页据此显示"待收紧"，与 modelcheck 的 warning 同源同判据。
	gaps := make([]string, 0, 3)
	if resolutionKind == schema.ResolutionReasoning && len(l.Prohibitions) == 0 {
		gaps = append(gaps, "缺禁止推理：智能裁决无负向下界")
	}
	if len(l.ReviewWhen) == 0 {
		gaps = append(gaps, "缺转人工条件：证据不足时无兜底")
	}
	if l.Evidence == nil || !l.Evidence.Required {
		gaps = append(gaps, "未要求证据：结论不可追溯")
	}

	return LogicListItem{
		Version:              l.Version,
		PublicationStatus:    l.Status,
		Inputs:               l.Inputs,
		Output:               l.Output,
		Condition:            l.Condition,
		ID:                   l.ID,
		Name:                 l.Name,
		Intent:               l.Intent,
		IntentRevision:       schema.LogicIntentRevision(l.Intent),
		LogicType:            l.LogicType,
		LogicTypeLabel:       logicTypeLabel(l.LogicType),
		Deprecated:           l.LogicType == schema.LogicTypeCalculation,
		AbilityRef:           abilityRef,
		Scenario:             scenario,
		AppliesTo:            appliesTo,
		Status:               status,
		StatusLabel:          logicStatusLabel(status),
		Strength:             strengthCode,
		StrengthLabel:        strengthLabel(strengthCode),
		Supply:               LogicSupplyInfo{Kind: l.Supply.Kind, Label: supplyLabel(l.Supply.Kind)},
		Scope:                scopeStr,
		Reads:                nonNilSlice(l.Reads),
		Writes:               nonNilSlice(l.Writes),
		EvidenceRequirements: evidenceReqs,
		Priority:             l.Priority,
		OnConflict:           l.OnConflict,
		SampleInput:          "",
		Hint:                 logicTypeHint(l.LogicType),
		Prohibitions:         nonNilSlice(l.Prohibitions),
		Boundaries:           nonNilSlice(l.Boundaries),
		ReviewWhen:           nonNilSlice(l.ReviewWhen),
		ExclusiveWith:        nonNilSlice(l.ExclusiveWith),
		Retrieval:            retrieval,
		Resolution:           resolutionKind,
		ResolutionLabel:      resolutionLabel(resolutionKind),
		GovernanceGap:        gaps,
	}
}

// resolutionLabel 裁决方式的中文标签 —— 前端按 resolution 分化实现视图，不按 logic_type。
func resolutionLabel(kind string) string {
	switch kind {
	case schema.ResolutionReasoning:
		return "智能裁决"
	case schema.ResolutionDeterministic:
		return "确定性裁决"
	case schema.ResolutionHybrid:
		return "混合裁决"
	case schema.ResolutionModel:
		return "模型裁决"
	case schema.ResolutionOrchestrated:
		return "编排裁决"
	default:
		return kind
	}
}

type capRef struct {
	id    string
	label string
}

func buildCapabilityByLogicIndex(capabilities []schema.LegacyScenarioPolicyDef) map[string]capRef {
	index := map[string]capRef{}
	for _, cap := range capabilities {
		if cap.RuleSet == nil {
			continue
		}
		for _, ruleID := range cap.RuleSet.Rules {
			index[ruleID] = capRef{id: cap.ID, label: firstNonEmpty(cap.Alias, cap.Name)}
		}
	}
	return index
}

func deriveLogicStatus(l schema.LogicDef) string {
	// solid: 有确定性表达式或 condition
	if l.Resolution.Kind == schema.ResolutionDeterministic || l.Condition != nil {
		return "solid"
	}
	// ready: 有 intent + reasoning + reads，且负向下界已声明。
	// 缺 prohibitions 的智能裁决只能算"待补充" —— 产品红线："未绑定实现或回归未通过
	// 的 Logic 不能显示可运行"，无负向下界的 reasoning 同理不能显示就绪。
	if l.Intent != "" && len(l.Reads) > 0 {
		if len(l.Prohibitions) == 0 {
			return "review"
		}
		return "ready"
	}
	// review: 有 intent 但缺少 reads/writes 或 evidence
	if l.Intent != "" {
		return "review"
	}
	return "draft"
}

func supplyLabel(kind string) string {
	switch kind {
	case "expert":
		return "专家经验"
	case "declared":
		return "人工声明"
	case "learned":
		return "样例试跑"
	case "sourced":
		return "系统导入"
	default:
		return kind
	}
}

// sourceRefLabel 把 supply.descriptor.source_ref 标签映射成中文。
// 取值见 model pack PROVENANCE.md 的来源标签说明。
func sourceRefLabel(ref string) string {
	switch ref {
	case "prompt_all_units":
		return "通用提示词(全单位)"
	case "responsibility_sheet":
		return "职责清单/业务范围表"
	case "prompt_and_feedback":
		return "提示词+反馈案例"
	case "feedback_case":
		return "反馈案例(纠错)"
	case "":
		return ""
	default:
		return ref
	}
}

// logicTypeLabel 把 logic_type code 映射成中文展示。
// 唯一的 code→中文 映射源,前端不做映射(T-005C 红线)。
// code 取值见 schema.LogicDef.LogicType 注释:validation/calculation/inference/risk/trigger/constraint。
func logicTypeLabel(logicType string) string {
	switch logicType {
	case "validation":
		return "校验"
	case "calculation":
		return "计算"
	case "inference":
		return "推理"
	case "constraint":
		return "约束"
	case "trigger":
		return "触发"
	case "risk":
		return "风险"
	default:
		return logicType
	}
}

// strengthLabel 把 strength code 映射成中文。code 见 schema 常量 StrengthHard/Firm/Soft/Advisory。
func strengthLabel(strength string) string {
	switch strength {
	case "hard":
		return "强制"
	case "firm":
		return "默认遵守"
	case "soft":
		return "建议"
	case "advisory":
		return "参考"
	default:
		return strength
	}
}

// logicStatusLabel 把 deriveLogicStatus 的派生 status 映射成中文。
// status 是 service 派生值(非元模型字段):solid/ready/review/draft。
func logicStatusLabel(status string) string {
	switch status {
	case "solid":
		return "可固化"
	case "ready":
		return "就绪"
	case "review":
		return "待补充"
	case "draft":
		return "草稿"
	default:
		return status
	}
}

func logicTypeHint(logicType string) string {
	switch logicType {
	case "calculation":
		return "输入来文正文片段，最好包含动作词和日期。"
	case "validation":
		return "输入待校验的输出内容。"
	case "inference":
		return "输入来文正文片段，系统将匹配候选职责。"
	case "constraint":
		return "输入待校验的事实片段。"
	case "trigger":
		return "输入对象属性变化描述。"
	default:
		return "输入相关业务文本片段。"
	}
}

func nonNilSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
