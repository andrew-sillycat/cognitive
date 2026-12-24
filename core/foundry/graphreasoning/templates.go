package graphreasoning

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// EditablePresets includes offline templates. Materialize the complete legacy
// catalog on the first edit so adding one template never removes its siblings.
func EditablePresets(model *schema.OntologyModel) []schema.GraphReasoningPreset {
	if model.GraphReasoning != nil && len(model.GraphReasoning.Presets) > 0 {
		return model.GraphReasoning.Presets
	}
	return offeredPresets(model)
}

func HasPlacement(p schema.GraphReasoningPreset, place string) bool {
	if p.Presentation == nil {
		return place == "scenario" && p.Algorithm == "simulate" || place == "toolbar" && p.Algorithm != "simulate"
	}
	return slices.Contains(p.Presentation.Placements, place)
}

// ValidateTemplate checks user-authored references against the draft, including
// fields which may disappear when another part of the model changes.
func ValidateTemplate(m *schema.OntologyModel, p schema.GraphReasoningPreset) error {
	if strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.Label) == "" || !slices.Contains(reasoningAlgorithms, p.Algorithm) {
		return fmt.Errorf("请填写模板标识、名称并选择支持的算法")
	}
	if !validSpec(newSearchSpec(p)) || p.MaxHops < 0 || p.MaxHops > 6 || p.Algorithm == "cycles" && p.MaxHops == 1 {
		return fmt.Errorf("请检查方向、层级和阈值")
	}
	if p.Presentation != nil && p.Algorithm == "penetrate" && (p.ThresholdBps != 0 && p.ThresholdBps < 100 || p.WeightBasisBps != 0 && p.WeightBasisBps != defaultWeightBasisBps) {
		return fmt.Errorf("比例按基点计算，认定阈值应为 1%% 至 100%%")
	}
	if p.Algorithm == "cycles" && p.Direction == "both" && p.Presentation != nil {
		return fmt.Errorf("有向环检测请选择正向或反向")
	}
	if p.RelationMode != "" && p.RelationMode != "all" && p.RelationMode != "exclusive" {
		return fmt.Errorf("不支持的关系选择方式")
	}
	if p.Presentation != nil {
		allowed := []string{"toolbar", "more", "object_menu", "inspector", "subgraph"}
		if p.Algorithm == "simulate" {
			allowed = []string{"scenario", "more"}
		}
		if len(p.Presentation.Placements) == 0 && !p.Disabled {
			return fmt.Errorf("请至少选择一个展示位置")
		}
		if HasPlacement(p, "toolbar") && HasPlacement(p, "more") {
			return fmt.Errorf("工具栏和更多分析只能选择一个")
		}
		if p.Presentation.Order < 0 || p.Presentation.Order > 999 {
			return fmt.Errorf("排序应在 0 到 999 之间")
		}
		for _, place := range p.Presentation.Placements {
			if !slices.Contains(allowed, place) {
				return fmt.Errorf("不支持的展示位置 %q", place)
			}
		}
	}
	if p.AllowCopilot && p.Algorithm == "simulate" {
		return fmt.Errorf("情景推演不支持发布到全局助手")
	}
	for _, key := range p.LockedParameters {
		if key != "max_hops" && !(key == "threshold_bps" && p.Algorithm == "penetrate") && !(key == "relations" && p.Algorithm == "cycles") {
			return fmt.Errorf("无法固定参数 %q", key)
		}
		if key == "max_hops" && p.MaxHops == 0 {
			return fmt.Errorf("请设置固定的最大层级")
		}
	}
	for _, k := range p.TargetTypes {
		if _, ok := m.EntityTypes[k]; !ok {
			return fmt.Errorf("对象类型 %s 不存在", k)
		}
	}
	if len(p.Relations) == 0 && len(p.Variants) == 0 {
		return fmt.Errorf("请至少选择一种关系")
	}
	checkRels := func(keys []string) error {
		for _, key := range keys {
			if !relationDeclared(m, key) {
				return fmt.Errorf("模型中没有关系 %s", key)
			}
		}
		return nil
	}
	if err := checkRels(p.Relations); err != nil {
		return err
	}
	for _, v := range p.Variants {
		if v.ID == "" || v.Label == "" || len(v.Relations) == 0 {
			return fmt.Errorf("关系预设不完整")
		}
		if err := checkRels(v.Relations); err != nil {
			return err
		}
	}
	if p.CycleRelation != "" && !relationDeclared(m, p.CycleRelation) {
		return fmt.Errorf("循环关系 %s 不存在", p.CycleRelation)
	}
	if p.Finance != nil && !financeApplicable(m, p.Finance) {
		return fmt.Errorf("请检查财务计算关联的对象、属性与关系")
	}
	if v := p.Verification; v != nil {
		if !relationDeclared(m, v.Relation) {
			return fmt.Errorf("核验关系 %s 不存在", v.Relation)
		}
		for _, field := range []string{v.BasisField, v.DetailField} {
			if field != "" && !slices.ContainsFunc(m.Relations, func(r schema.RelationDef) bool {
				return r.Type == v.Relation && slices.ContainsFunc(r.Properties, func(prop schema.RelationPropDef) bool { return prop.Name == field })
			}) {
				return fmt.Errorf("核验关系 %s 缺少字段 %s", v.Relation, field)
			}
		}
	}
	// Imported packs may specify fallback names for the same measurement.
	// At least one candidate must resolve on the selected relations.
	fields := p.AmountFields
	kind := "money_fen"
	if p.Algorithm == "penetrate" {
		fields = p.WeightFields
		kind = "rate_bps"
		if len(fields) == 0 {
			return fmt.Errorf("请选择比例字段")
		}
	}
	if len(fields) > 0 {
		for _, rel := range m.Relations {
			if !slices.Contains(p.Relations, rel.Type) {
				continue
			}
			for _, prop := range rel.Properties {
				if slices.Contains(fields, prop.Name) && (prop.Type == kind || prop.Type == "int" || prop.Type == "int64" || prop.Type == "integer") {
					return nil
				}
			}
		}
		return fmt.Errorf("所选关系没有匹配的 %s 字段", kind)
	}
	return nil
}

func checkParameters(p schema.GraphReasoningPreset, req *QueryRequest) error {
	if slices.Contains(p.LockedParameters, "max_hops") && req.MaxHops != 0 && req.MaxHops != p.MaxHops {
		return query.ErrInvalid
	}
	if slices.Contains(p.LockedParameters, "threshold_bps") && req.ThresholdBps != 0 && req.ThresholdBps != cmp.Or(p.ThresholdBps, defaultThresholdBps) {
		return query.ErrInvalid
	}
	if slices.Contains(p.LockedParameters, "relations") && len(req.Relations) > 0 {
		return query.ErrInvalid
	}
	if p.Algorithm == "simulate" && p.Direction != "" {
		req.Direction = p.Direction
	}
	if p.Presentation != nil && p.Algorithm != "cycles" && (req.WeightField != "" || len(req.Relations) > 0) {
		return query.ErrInvalid
	}
	return nil
}

// Preview executes a single draft against readable live facts. The caller
// cannot supply object sets, simulated actions or a replacement ontology.
func (svc *Service) Preview(ctx context.Context, scope Scope, p schema.GraphReasoningPreset, target string) (*QueryResponse, error) {
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	p.Disabled = false
	if err := ValidateTemplate(model, p); err != nil {
		return nil, fmt.Errorf("%w: %v", query.ErrInvalid, err)
	}
	preview := *model
	preview.GraphReasoning = &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{p}}
	req := QueryRequest{Mode: p.Algorithm, Preset: p.ID, MaxHops: p.MaxHops}
	switch p.Algorithm {
	case "penetrate":
		req.TargetID = target
		req.MaxHops = cmp.Or(req.MaxHops, 4)
	case "cycles":
		req.MaxHops = cmp.Or(req.MaxHops, 5)
	case "simulate":
		if target == "" {
			return nil, query.ErrInvalid
		}
		req.SeedIDs = []string{target}
	}
	return svc.queryModel(ctx, scope, &preview, req)
}
