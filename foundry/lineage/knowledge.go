package lineage

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

// KnowledgeLineageService 知识追溯服务 — 回答"这个对象字段/关系/逻辑候选凭什么存在"。
//
// 数据来源：L0 骨架 + provenance 台账走 snapshot.Provider，字段级数据源走 datasupply.MappingStore。
// 不持有 *sql.DB，不触发采集，只读派生（T-010 红线 R5：不改事实、不重跑 pipeline）。
type KnowledgeLineageService struct {
	snapshot  snapshot.Provider
	store     datasupply.MappingStore
	reasoning ReasoningTraceLookup // 反查"该资产被哪些推理读取"，可选；nil 时 linked_trace_refs 为空
}

// ReasoningTraceLookup 抽象出"按 knowledge asset id 反查推理记录"的最小依赖，
// 让 knowledge service 不直接依赖 reasoning store 的具体类型，仅消费跨链引用。
type ReasoningTraceLookup interface {
	TracesReadingAsset(ctx context.Context, assetID string) []trace.LinkedTraceRef
}

func NewKnowledgeLineageService(snapshot snapshot.Provider, store datasupply.MappingStore) *KnowledgeLineageService {
	return &KnowledgeLineageService{snapshot: snapshot, store: store}
}

// SetReasoningLookup 注入推理反查能力（在 cmd 装配 reasoning service 之后回填）。
func (s *KnowledgeLineageService) SetReasoningLookup(lookup ReasoningTraceLookup) {
	s.reasoning = lookup
}

// --- Response DTOs ---

// KnowledgeAsset 知识资产列表条目（瘦列表，详情走 {asset_id}）。
type KnowledgeAsset struct {
	ID            string `json:"id"`
	Type          string `json:"type"` // object | relation | logic
	Name          string `json:"name"`
	Description   string `json:"description"`
	Status        string `json:"status"` // active | confirmed | review | draft
	SourceCount   int    `json:"source_count"`
	PipelineCount int    `json:"pipeline_count"`
}

type KnowledgeAssetList struct {
	Assets []KnowledgeAsset `json:"assets"`
	Total  int              `json:"total"`
}

// SourceRef 一条来源片段（字段级/关系级/逻辑级多源 provenance，红线 R1）。
type SourceRef struct {
	Role         string `json:"role"`                     // winner | candidate | supporting
	SourceFile   string `json:"source_file"`              // 印证文件/数据源名
	DataSourceID string `json:"data_source_id,omitempty"` // 跳数据供给定位
	RawRef       string `json:"raw_ref,omitempty"`        // 原始位置（行号/section）
	Note         string `json:"note,omitempty"`           // 合并/变体说明
}

// ValueProvenance 字段级来源。
type ValueProvenance struct {
	FieldPath     string      `json:"field_path"`
	CurrentValue  string      `json:"current_value"`
	SourceRefs    []SourceRef `json:"source_refs"`
	PipelineRunID string      `json:"pipeline_run_id,omitempty"` // Phase 2 占位
	MergeStrategy string      `json:"merge_strategy"`
	Confidence    string      `json:"confidence"`
}

// FieldProvenance 对象的单字段来源（详情里列多个字段时用）。
type FieldProvenance struct {
	FieldPath  string      `json:"field_path"`
	SourceRefs []SourceRef `json:"source_refs"`
	Rule       string      `json:"rule,omitempty"`
}

// RelationProvenance 关系级来源。
type RelationProvenance struct {
	RelationType  string      `json:"relation_type"`
	Source        string      `json:"source"`
	Target        string      `json:"target"`
	SourceRefs    []SourceRef `json:"source_refs"`
	MergeStrategy string      `json:"merge_strategy"`
	Confidence    string      `json:"confidence"`
}

// LogicAssetProvenance 逻辑候选级来源。
type LogicAssetProvenance struct {
	LogicID      string      `json:"logic_id"`
	Intent       string      `json:"intent"`
	LogicType    string      `json:"logic_type"`
	Resolution   string      `json:"resolution"`
	Supply       string      `json:"supply"`
	SourceRefs   []SourceRef `json:"source_refs"`
	Universality string      `json:"universality,omitempty"`
}

// KnowledgeAssetDetail 知识资产详情（三类 provenance 互斥出现 + 跨链跳转）。
type KnowledgeAssetDetail struct {
	Asset              KnowledgeAsset         `json:"asset"`
	Fields             []FieldProvenance      `json:"fields,omitempty"`              // type=object 时的字段来源明细
	ValueProvenance    *ValueProvenance       `json:"value_provenance,omitempty"`    // type=object 主字段
	RelationProvenance *RelationProvenance    `json:"relation_provenance,omitempty"` // type=relation
	LogicProvenance    *LogicAssetProvenance  `json:"logic_provenance,omitempty"`    // type=logic
	Projection         string                 `json:"projection"`                    // 图谱投影描述
	LinkedTraceRefs    []trace.LinkedTraceRef `json:"linked_trace_refs"`             // 红线 R4：可跳推理追溯
}

// --- Query params ---

type ListKnowledgeAssetsParams struct {
	Keyword string
	Type    string // object | relation | logic | all
	Status  string
}

// --- ID 前缀约定（与 reasoning reads[].asset_id 对齐，支撑双向跳转）---

const (
	knowledgeObjectPrefix   = "obj:"
	knowledgeRelationPrefix = "rel:"
	knowledgeLogicPrefix    = "logic:"
)

// --- Service methods ---

// ListAssets 列出知识资产：对象类型、关系、逻辑候选三类（红线 R1：不止对象→raw 一对一）。
func (s *KnowledgeLineageService) ListAssets(ctx context.Context, params ListKnowledgeAssetsParams) (*KnowledgeAssetList, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}
	provIndex := provenanceByRule(model.Provenance)

	assets := make([]KnowledgeAsset, 0)

	// 对象类型
	if typeMatches(params.Type, "object") {
		for name, et := range model.EntityTypes {
			srcCount := len(et.BoundMappings)
			if srcCount == 0 && s.store != nil {
				if bs, _ := s.store.ListMappings(ctx, name); len(bs) > 0 {
					srcCount = len(bs)
				}
			}
			assets = append(assets, KnowledgeAsset{
				ID:            knowledgeObjectPrefix + name,
				Type:          "object",
				Name:          "对象 · " + firstNonEmpty(et.Alias, name),
				Description:   firstNonEmpty(et.NLDefinition, et.Description),
				Status:        objectAssetStatus(et, srcCount),
				SourceCount:   srcCount,
				PipelineCount: pipelineCountForObject(srcCount),
			})
		}
	}

	// 关系
	if typeMatches(params.Type, "relation") {
		for _, r := range model.Relations {
			assets = append(assets, KnowledgeAsset{
				ID:            knowledgeRelationPrefix + r.Type,
				Type:          "relation",
				Name:          "关系 · " + firstNonEmpty(r.Alias, r.Type),
				Description:   firstNonEmpty(r.Description, entityAliasOf(model, r.SourceEntity)+" → "+entityAliasOf(model, r.TargetEntity)),
				Status:        relationAssetStatus(r),
				SourceCount:   1,
				PipelineCount: 0,
			})
		}
	}

	// 逻辑候选
	if typeMatches(params.Type, "logic") {
		for _, l := range model.Logic {
			refs := logicSourceRefs(l, provIndex)
			assets = append(assets, KnowledgeAsset{
				ID:            knowledgeLogicPrefix + l.ID,
				Type:          "logic",
				Name:          "Logic · " + firstNonEmpty(l.Name, l.ID),
				Description:   l.Intent,
				Status:        logicAssetStatus(l),
				SourceCount:   len(refs),
				PipelineCount: 0,
			})
		}
	}

	filtered := assets[:0]
	for _, a := range assets {
		if params.Status != "" && params.Status != "all" && a.Status != params.Status {
			continue
		}
		if params.Keyword != "" {
			kw := strings.ToLower(params.Keyword)
			if !strings.Contains(strings.ToLower(a.Name), kw) && !strings.Contains(strings.ToLower(a.Description), kw) {
				continue
			}
		}
		filtered = append(filtered, a)
	}

	sort.Slice(filtered, func(i, j int) bool { return filtered[i].ID < filtered[j].ID })
	return &KnowledgeAssetList{Assets: filtered, Total: len(filtered)}, nil
}

// GetAsset 返回单个知识资产的字段级/关系级/逻辑级 provenance + 跨链跳转引用。
func (s *KnowledgeLineageService) GetAsset(ctx context.Context, assetID string) (*KnowledgeAssetDetail, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}

	var detail *KnowledgeAssetDetail
	var err error
	switch {
	case strings.HasPrefix(assetID, knowledgeObjectPrefix):
		detail, err = s.objectDetail(ctx, model, strings.TrimPrefix(assetID, knowledgeObjectPrefix))
	case strings.HasPrefix(assetID, knowledgeRelationPrefix):
		detail, err = s.relationDetail(model, strings.TrimPrefix(assetID, knowledgeRelationPrefix))
	case strings.HasPrefix(assetID, knowledgeLogicPrefix):
		detail, err = s.logicDetail(model, strings.TrimPrefix(assetID, knowledgeLogicPrefix))
	default:
		return nil, fmt.Errorf("cognitive: unknown knowledge asset id %q", assetID)
	}
	if err != nil {
		return nil, err
	}

	// 红线 R4：知识 → 推理穿透。reasoning lookup 未装配时为空。
	if s.reasoning != nil {
		detail.LinkedTraceRefs = s.reasoning.TracesReadingAsset(ctx, assetID)
	}
	if detail.LinkedTraceRefs == nil {
		detail.LinkedTraceRefs = []trace.LinkedTraceRef{}
	}
	return detail, nil
}

func (s *KnowledgeLineageService) objectDetail(ctx context.Context, model *schema.OntologyModel, entityType string) (*KnowledgeAssetDetail, error) {
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("cognitive: entity_type %q not found", entityType)
	}
	// source → 供给的属性
	bindings := et.BoundMappings
	if len(bindings) == 0 && s.store != nil {
		if bs, _ := s.store.ListMappings(ctx, entityType); len(bs) > 0 {
			bindings = make([]schema.SourceMappingDef, 0, len(bs))
			for _, b := range bs {
				if b != nil {
					bindings = append(bindings, *b)
				}
			}
		}
	}

	fields := make([]FieldProvenance, 0)
	for _, bs := range bindings {
		srcName := firstNonEmpty(bs.Descriptor["source"], bs.Descriptor["source_root"], bs.Key)
		for srcField, target := range bs.FieldMap {
			fields = append(fields, FieldProvenance{
				FieldPath: entityType + "." + target,
				SourceRefs: []SourceRef{{
					Role:         "winner",
					SourceFile:   srcName,
					DataSourceID: bs.Key,
					RawRef:       srcField,
				}},
				Rule: et.ConflictStrategy,
			})
		}
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].FieldPath < fields[j].FieldPath })

	srcCount := len(bindings)
	asset := KnowledgeAsset{
		ID:            knowledgeObjectPrefix + entityType,
		Type:          "object",
		Name:          "对象 · " + firstNonEmpty(et.Alias, entityType),
		Description:   firstNonEmpty(et.NLDefinition, et.Description),
		Status:        objectAssetStatus(et, srcCount),
		SourceCount:   srcCount,
		PipelineCount: pipelineCountForObject(srcCount),
	}
	return &KnowledgeAssetDetail{
		Asset:      asset,
		Fields:     fields,
		Projection: "实例图谱节点 " + firstNonEmpty(et.Alias, entityType),
	}, nil
}

func (s *KnowledgeLineageService) relationDetail(model *schema.OntologyModel, relType string) (*KnowledgeAssetDetail, error) {
	var rel *schema.RelationDef
	for i := range model.Relations {
		if model.Relations[i].Type == relType {
			rel = &model.Relations[i]
			break
		}
	}
	if rel == nil {
		return nil, fmt.Errorf("cognitive: relation %q not found", relType)
	}
	mode := relationDiscoveryMode(*rel)
	refs := []SourceRef{{
		Role:       "winner",
		SourceFile: discoveryModeLabel(mode),
		Note:       firstNonEmpty(rel.Discovery.Rule, rel.Derivation.Rule),
	}}
	asset := KnowledgeAsset{
		ID:          knowledgeRelationPrefix + rel.Type,
		Type:        "relation",
		Name:        "关系 · " + firstNonEmpty(rel.Alias, rel.Type),
		Description: firstNonEmpty(rel.Description, entityAliasOf(model, rel.SourceEntity)+" → "+entityAliasOf(model, rel.TargetEntity)),
		Status:      relationAssetStatus(*rel),
		SourceCount: 1,
	}
	return &KnowledgeAssetDetail{
		Asset: asset,
		RelationProvenance: &RelationProvenance{
			RelationType:  rel.Type,
			Source:        entityAliasOf(model, rel.SourceEntity),
			Target:        entityAliasOf(model, rel.TargetEntity),
			SourceRefs:    refs,
			MergeStrategy: discoveryModeLabel(mode),
			Confidence:    relationConfidenceText(*rel),
		},
		Projection: "实例图谱边 " + rel.SourceEntity + "--" + rel.Type + "-->" + rel.TargetEntity,
	}, nil
}

func (s *KnowledgeLineageService) logicDetail(model *schema.OntologyModel, logicID string) (*KnowledgeAssetDetail, error) {
	var l *schema.LogicDef
	for i := range model.Logic {
		if model.Logic[i].ID == logicID {
			l = &model.Logic[i]
			break
		}
	}
	if l == nil {
		return nil, fmt.Errorf("cognitive: logic %q not found", logicID)
	}
	provIndex := provenanceByRule(model.Provenance)
	prov := provIndex[l.ID]
	universality := ""
	if prov != nil {
		universality = prov.Universality
	}
	asset := KnowledgeAsset{
		ID:          knowledgeLogicPrefix + l.ID,
		Type:        "logic",
		Name:        "Logic · " + firstNonEmpty(l.Name, l.ID),
		Description: l.Intent,
		Status:      logicAssetStatus(*l),
		SourceCount: len(logicSourceRefs(*l, provIndex)),
	}
	return &KnowledgeAssetDetail{
		Asset: asset,
		LogicProvenance: &LogicAssetProvenance{
			LogicID:      l.ID,
			Intent:       l.Intent,
			LogicType:    l.LogicType,
			Resolution:   firstNonEmpty(l.Resolution.Kind, schema.ResolutionReasoning),
			Supply:       l.Supply.Kind,
			SourceRefs:   logicSourceRefs(*l, provIndex),
			Universality: universality,
		},
		Projection: "事理引擎规则 " + l.ID,
	}, nil
}

// --- helpers ---

func typeMatches(filter, t string) bool {
	return filter == "" || filter == "all" || filter == t
}

func provenanceByRule(entries []schema.ProvenanceEntry) map[string]*schema.ProvenanceEntry {
	idx := make(map[string]*schema.ProvenanceEntry, len(entries))
	for i := range entries {
		idx[entries[i].RuleID] = &entries[i]
	}
	return idx
}

// logicSourceRefs 把 provenance 台账的 source_files 投影成多源 SourceRef（红线 R1：逻辑级多源）。
func logicSourceRefs(l schema.LogicDef, provIndex map[string]*schema.ProvenanceEntry) []SourceRef {
	prov := provIndex[l.ID]
	if prov == nil {
		// 无台账：退回 supply.descriptor 里的 provenance_ref（best-effort）
		if ref := l.Supply.Descriptor["provenance_ref"]; ref != "" {
			return []SourceRef{{Role: "supporting", SourceFile: ref}}
		}
		return []SourceRef{}
	}
	refs := make([]SourceRef, 0, len(prov.SourceFiles))
	for i, f := range prov.SourceFiles {
		role := "supporting"
		if i == 0 {
			role = "winner"
		} else if i == 1 {
			role = "candidate"
		}
		refs = append(refs, SourceRef{
			Role:       role,
			SourceFile: f,
			RawRef:     prov.Ref,
			Note:       prov.VariantNote,
		})
	}
	return refs
}

func objectAssetStatus(et schema.EntityTypeDef, srcCount int) string {
	if srcCount == 0 {
		return "draft"
	}
	for _, p := range et.Properties {
		if p.Supply.Kind == schema.SupplySourced {
			return "active"
		}
	}
	return "confirmed"
}

func relationAssetStatus(r schema.RelationDef) string {
	if relationDiscoveryMode(r) == "declared" {
		return "confirmed"
	}
	return "review"
}

func logicAssetStatus(l schema.LogicDef) string {
	switch l.Resolution.Kind {
	case schema.ResolutionDeterministic:
		return "active"
	case schema.ResolutionHybrid:
		return "confirmed"
	default:
		return "review"
	}
}

func relationConfidenceText(r schema.RelationDef) string {
	if relationDiscoveryMode(r) == "declared" {
		return "声明即确认"
	}
	if r.Discovery.ConfidenceThreshold > 0 {
		return fmt.Sprintf("阈值 %.2f", r.Discovery.ConfidenceThreshold)
	}
	return "推断待确认"
}

// pipelineCountForObject Phase 1 占位：有 source 即认为经过 1 条入图 pipeline（Phase 2 接真实运行记录）。
func pipelineCountForObject(srcCount int) int {
	if srcCount > 0 {
		return 1
	}
	return 0
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func entityAliasOf(model *schema.OntologyModel, name string) string {
	if model != nil {
		if et, ok := model.EntityTypes[name]; ok {
			return firstNonEmpty(et.Alias, name)
		}
	}
	return name
}

func relationDiscoveryMode(r schema.RelationDef) string {
	switch r.Discovery.Mode {
	case "", "declared", "explicit":
		return "declared"
	default:
		return "learned"
	}
}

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
