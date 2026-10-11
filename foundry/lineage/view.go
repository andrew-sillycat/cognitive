package lineage

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

// LineageViewService 知识溯源视图投影层 — 把数据层（KnowledgeLineageService /
// ReasoningLineageService）+ 本体快照压平成前端 三模式 契约的扁平形状。
//
// 职责切分：服务层 = 事实源（瘦列表 + 详情分离），视图层 = 前端投影（列表内联详情，裸数组）。
// 视图层不持有数据，只 reshape；保持只读（红线 R5）。
type LineageViewService struct {
	knowledge *KnowledgeLineageService
	reasoning *trace.ReasoningLineageService
	snapshot  snapshot.Provider
}

func NewLineageViewService(k *KnowledgeLineageService, r *trace.ReasoningLineageService, s snapshot.Provider) *LineageViewService {
	return &LineageViewService{knowledge: k, reasoning: r, snapshot: s}
}

// --- 前端契约 DTO（裸数组元素，字段名严格对齐前端 mock）---

// FactField 事实来源的字段/端点来源条目。
type FactField struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Rule   string `json:"rule"`
}

// FactAsset 事实来源资产（列表直接内联详情字段）。
type FactAsset struct {
	ID          string      `json:"id"`
	Type        string      `json:"type"`
	Status      string      `json:"status"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Chips       []string    `json:"chips"`
	Asset       string      `json:"asset"`
	Summary     string      `json:"summary"`
	Origin      string      `json:"origin"`
	Pipeline    string      `json:"pipeline"`
	Confirm     string      `json:"confirm"`
	Projection  string      `json:"projection"`
	Fields      []FactField `json:"fields"`
}

// DesignMaterial 设计材料条目。
type DesignMaterial struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// DesignAsset 设计来源资产。origin/contexts/proposal/confirm/materials.content
// 在当前数据模型中不存在，按真实字段规则返回空串，绝不伪造（红线：不伪装真实数据）。
type DesignAsset struct {
	ID          string           `json:"id"`
	Type        string           `json:"type"`
	Status      string           `json:"status"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Chips       []string         `json:"chips"`
	Asset       string           `json:"asset"`
	Summary     string           `json:"summary"`
	Origin      string           `json:"origin"`
	Contexts    string           `json:"contexts"`
	Proposal    string           `json:"proposal"`
	Confirm     string           `json:"confirm"`
	UsedBy      string           `json:"usedBy"`
	Materials   []DesignMaterial `json:"materials"`
}

// ReasoningFact 推理读取的一条事实（assetId 对齐 fact-asset id，支撑跳转，前端约束 #1）。
type ReasoningFact struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Source  string `json:"source"`
	AssetID string `json:"assetId"`
}

// ReasoningRule 规则评估链条目。
type ReasoningRule struct {
	Status string `json:"status"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
	Score  string `json:"score"`
}

// ReasoningTraceView 推理溯源（列表内联详情）。
type ReasoningTraceView struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Chips       []string        `json:"chips"`
	Capability  string          `json:"capability"`
	Confidence  string          `json:"confidence"`
	Input       string          `json:"input"`
	Marks       []string        `json:"marks"`
	Facts       []ReasoningFact `json:"facts"`
	Rules       []ReasoningRule `json:"rules"`
	Conflict    string          `json:"conflict"`
	Routing     string          `json:"routing"`
	Opinion     string          `json:"opinion"`
	Review      string          `json:"review"`
}

// FactAssets 投影事实来源裸数组：knowledge 瘦列表 + 逐条详情压平。
func (s *LineageViewService) FactAssets(ctx context.Context, params ListKnowledgeAssetsParams) ([]FactAsset, error) {
	list, err := s.knowledge.ListAssets(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]FactAsset, 0, len(list.Assets))
	for _, a := range list.Assets {
		detail, err := s.knowledge.GetAsset(ctx, a.ID)
		if err != nil {
			// 列表里有的资产详情应当总能取到；取不到则跳过该条而非整体失败。
			continue
		}
		fa := FactAsset{
			ID:          a.ID,
			Type:        a.Type,
			Status:      a.Status,
			Name:        a.Name,
			Description: a.Description,
			Chips:       factChips(a),
			Asset:       a.Name,
			Summary:     a.Description,
			Origin:      factOrigin(detail),
			Pipeline:    "", // pipeline_run_id 仍占位，无真实运行记录（gap）
			Confirm:     "", // 无确认审计记录（gap）
			Projection:  detail.Projection,
			Fields:      factFields(detail),
		}
		out = append(out, fa)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// factChips 生成列表标签：[type, status]，object 追加 "N 源"。
func factChips(a KnowledgeAsset) []string {
	chips := []string{a.Type, a.Status}
	if a.Type == "object" && a.SourceCount > 0 {
		chips = append(chips, itoa(a.SourceCount)+" 源")
	}
	return chips
}

// factOrigin 从详情的 source_refs 去重 join 出来源材料串。
func factOrigin(d *KnowledgeAssetDetail) string {
	files := make([]string, 0)
	switch {
	case d.LogicProvenance != nil:
		for _, r := range d.LogicProvenance.SourceRefs {
			files = append(files, r.SourceFile)
		}
	case d.RelationProvenance != nil:
		for _, r := range d.RelationProvenance.SourceRefs {
			files = append(files, r.SourceFile)
		}
	default:
		for _, f := range d.Fields {
			for _, r := range f.SourceRefs {
				files = append(files, r.SourceFile)
			}
		}
	}
	return dedupeJoin(files)
}

// factFields 把详情压平成字段/端点来源表。
func factFields(d *KnowledgeAssetDetail) []FactField {
	fields := make([]FactField, 0)
	switch {
	case d.LogicProvenance != nil:
		for _, r := range d.LogicProvenance.SourceRefs {
			fields = append(fields, FactField{Name: d.LogicProvenance.LogicID, Source: r.SourceFile, Rule: r.Role})
		}
	case d.RelationProvenance != nil:
		src := ""
		if len(d.RelationProvenance.SourceRefs) > 0 {
			src = d.RelationProvenance.SourceRefs[0].SourceFile
		}
		fields = append(fields, FactField{Name: d.RelationProvenance.RelationType, Source: src, Rule: d.RelationProvenance.MergeStrategy})
	default:
		for _, f := range d.Fields {
			src := ""
			if len(f.SourceRefs) > 0 {
				src = f.SourceRefs[0].SourceFile
			}
			fields = append(fields, FactField{Name: f.FieldPath, Source: src, Rule: f.Rule})
		}
	}
	return fields
}

// DesignAssets 投影设计来源裸数组：从本体快照遍历 capability/scenario/logic/action。
//
// 真实字段规则：origin/contexts/proposal/confirm 在数据模型中不存在，一律空串。
// usedBy 从 schema 关系计算，materials.name 从 provenance 取，materials.content 无来源恒空。
func (s *LineageViewService) DesignAssets(ctx context.Context, keyword, typ, status string) ([]DesignAsset, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("lineage: ontology snapshot is nil")
	}
	provIndex := provenanceByRule(model.Provenance)
	assets := make([]DesignAsset, 0)

	// capability
	if typeMatches(typ, "capability") {
		for _, c := range model.LegacyScenarioPolicies {
			assets = append(assets, DesignAsset{
				ID:          "cap:" + c.ID,
				Type:        "capability",
				Status:      "active",
				Name:        firstNonEmpty(c.Name, c.Alias, c.ID),
				Description: c.NLDefinition,
				Chips:       []string{"capability", "P" + itoa(c.Activation.RoutingPriority)},
				Asset:       firstNonEmpty(c.Name, c.Alias, c.ID),
				Summary:     c.NLDefinition,
				UsedBy:      capabilityUsedBy(c),
				Materials:   []DesignMaterial{},
			})
		}
	}

	// scenario — 本体中场景非一等元模型，从 logic.scope.scenario 去重派生（真实信号）。
	if typeMatches(typ, "scenario") {
		for _, name := range distinctScenarios(model) {
			assets = append(assets, DesignAsset{
				ID:        "scn:" + name,
				Type:      "scenario",
				Status:    "active",
				Name:      "场景 · " + name,
				Chips:     []string{"scenario"},
				Asset:     name,
				Materials: []DesignMaterial{},
			})
		}
	}

	// logic
	if typeMatches(typ, "logic") {
		for _, l := range model.Logic {
			assets = append(assets, DesignAsset{
				ID:          "logic:" + l.ID,
				Type:        "logic",
				Status:      logicAssetStatus(l),
				Name:        firstNonEmpty(l.Name, l.ID),
				Description: l.Intent,
				Chips:       []string{"logic", l.LogicType},
				Asset:       firstNonEmpty(l.Name, l.ID),
				Summary:     l.Intent,
				UsedBy:      logicUsedBy(l),
				Materials:   logicMaterials(l, provIndex),
			})
		}
	}

	// action
	if typeMatches(typ, "action") {
		for _, a := range model.Actions {
			assets = append(assets, DesignAsset{
				ID:          "act:" + a.ID,
				Type:        "action",
				Status:      actionStatus(a),
				Name:        firstNonEmpty(a.Name, a.Alias, a.ID),
				Description: a.Description,
				Chips:       []string{"action"},
				Asset:       firstNonEmpty(a.Name, a.Alias, a.ID),
				Summary:     a.Description,
				UsedBy:      actionUsedBy(a),
				Materials:   []DesignMaterial{},
			})
		}
	}

	filtered := assets[:0]
	for _, a := range assets {
		if status != "" && status != "all" && a.Status != status {
			continue
		}
		if keyword != "" {
			kw := strings.ToLower(keyword)
			if !strings.Contains(strings.ToLower(a.Name), kw) && !strings.Contains(strings.ToLower(a.Description), kw) {
				continue
			}
		}
		filtered = append(filtered, a)
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].ID < filtered[j].ID })
	return filtered, nil
}

// capabilityUsedBy 能力服务于哪些实体（primary + related）。
func capabilityUsedBy(c schema.LegacyScenarioPolicyDef) string {
	parts := make([]string, 0)
	if c.Participants.Primary != "" {
		parts = append(parts, c.Participants.Primary)
	}
	for _, r := range c.Participants.Related {
		parts = append(parts, r.Entity)
	}
	return dedupeJoin(parts)
}

// logicUsedBy 逻辑作用于哪个实体 + 触发哪个 action。
func logicUsedBy(l schema.LogicDef) string {
	parts := make([]string, 0)
	if l.AppliesTo != "" {
		parts = append(parts, l.AppliesTo)
	}
	if l.ActionRef != "" {
		parts = append(parts, "→ "+l.ActionRef)
	}
	return dedupeJoin(parts)
}

// actionUsedBy 行动作用于哪个目标实体。
func actionUsedBy(a schema.ActionDef) string {
	return a.TargetEntity
}

// actionStatus 行动状态：需审批 → review，否则 active。
func actionStatus(a schema.ActionDef) string {
	if a.Governance.RequiresApproval {
		return "review"
	}
	return "active"
}

// logicMaterials 从 provenance 台账取支撑文件名（content 无来源恒空）。
func logicMaterials(l schema.LogicDef, provIndex map[string]*schema.ProvenanceEntry) []DesignMaterial {
	mats := make([]DesignMaterial, 0)
	if prov := provIndex[l.ID]; prov != nil {
		for _, f := range prov.SourceFiles {
			mats = append(mats, DesignMaterial{Name: f, Content: ""})
		}
	}
	return mats
}

// distinctScenarios 从所有 logic.scope.scenario 去重收集。
func distinctScenarios(model *schema.OntologyModel) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, l := range model.Logic {
		if l.Scope != nil && l.Scope.Scenario != "" && !seen[l.Scope.Scenario] {
			seen[l.Scope.Scenario] = true
			out = append(out, l.Scope.Scenario)
		}
	}
	sort.Strings(out)
	return out
}

// ReasoningTraces 投影推理溯源裸数组：reasoning 瘦列表 + 逐条详情 reshape。
func (s *LineageViewService) ReasoningTraces(ctx context.Context) ([]ReasoningTraceView, error) {
	list, err := s.reasoning.ListTraces(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ReasoningTraceView, 0, len(list.Traces))
	for _, t := range list.Traces {
		d, err := s.reasoning.GetTrace(ctx, t.ID)
		if err != nil {
			continue
		}
		facts := make([]ReasoningFact, 0, len(d.Reads))
		for _, r := range d.Reads {
			facts = append(facts, ReasoningFact{
				Name:    r.FieldPath,
				Value:   r.Value,
				Source:  composeSource(r),
				AssetID: r.AssetID,
			})
		}
		rules := make([]ReasoningRule, 0, len(d.LogicEvals))
		for _, e := range d.LogicEvals {
			rules = append(rules, ReasoningRule{Status: e.Status, Name: e.Name, Reason: e.Reason, Score: e.Score})
		}
		marks := d.Marks
		if marks == nil {
			marks = []string{}
		}
		out = append(out, ReasoningTraceView{
			ID:          d.TraceID,
			Name:        firstNonEmpty(d.Event, t.EventSummary),
			Description: d.Decision,
			Chips:       []string{d.CapabilityRef, d.Status},
			Capability:  d.CapabilityRef,
			Confidence:  d.Confidence,
			Input:       d.Input,
			Marks:       marks,
			Facts:       facts,
			Rules:       rules,
			Conflict:    d.Conflict,
			Routing:     d.Routing,
			Opinion:     d.Opinion,
			Review:      d.Review,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// composeSource 组装事实来源串：field_path · provenance_ref（满足前端约束 #2 钻取）。
func composeSource(r trace.ReasoningRead) string {
	if r.ProvenanceRef != "" {
		return r.FieldPath + " · " + r.ProvenanceRef
	}
	return r.FieldPath
}

// --- 通用 helper ---

// dedupeJoin 去重 + 去空后用 "、" 连接。
func dedupeJoin(items []string) string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it == "" || seen[it] {
			continue
		}
		seen[it] = true
		out = append(out, it)
	}
	return strings.Join(out, "、")
}

// itoa 小整数转字符串（避免引入 strconv 仅为一处）。
func itoa(n int) string {
	return strconv.Itoa(n)
}
