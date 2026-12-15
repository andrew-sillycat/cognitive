package graphreasoning

import (
	"cmp"
	"slices"
	"strings"

	"dintal.io/ontology/query"
	"dintal.io/ontology/schema"
)

const (
	defaultWeightBasisBps = 10000
	defaultThresholdBps   = 5000
)

var reasoningAlgorithms = []string{schema.GraphReasoningAlgorithmPenetrate, schema.GraphReasoningAlgorithmCycles}

var searchDirections = []string{"both", "inbound", "outbound"}

type searchSpec struct {
	Algorithm      string
	Relations      []string
	Exclusive      bool
	Direction      string
	MaxHops        int
	WeightFields   []string
	WeightBasisBps int64
	ThresholdBps   int64
	AmountFields   []string
	Verification   *schema.GraphReasoningVerification
	Labels         schema.GraphReasoningLabels
}

func legacyPresets() []schema.GraphReasoningPreset {
	return []schema.GraphReasoningPreset{
		{
			ID: "equity_penetration", Label: "股权穿透", Algorithm: schema.GraphReasoningAlgorithmPenetrate, Direction: "inbound",
			Description: "沿股权出资与实际控制关系向上游逐层穿透，按路径比例乘积汇总直接与间接受益比例，并与人工核准的实际控制关系交叉核验。",
			Relations:   []string{"equity_ownership", "actual_control"}, RelationMode: schema.GraphReasoningRelationModeExclusive,
			TargetTypes: []string{"Organization"}, WeightFields: []string{"share_bps", "beneficial_bps"}, WeightBasisBps: defaultWeightBasisBps, ThresholdBps: defaultThresholdBps,
			Verification: &schema.GraphReasoningVerification{
				Relation: "actual_control", BasisField: "control_kind", DetailField: "control_basis", DefaultBasis: "人工核准实控关系",
				BasisLabels: map[string]string{
					"equity_and_voting": "股权与表决权实控（人工核准）",
					"agreement":         "一致行动/协议控制（人工核准）",
					"board_majority":    "董事会多数席位实控（人工核准）",
				},
			},
			Labels: &schema.GraphReasoningLabels{
				Title: "股权与受益控制人穿透表", Subtitle: "多层股权路径乘积与分支累加核验", Threshold: "实控认定阈值",
				Export:      "另存穿透股东为对象集",
				EmptyIdle:   "选择目标企业并点击画布工具条「股权穿透」查看直接与间接持股汇总。",
				EmptyResult: "目标主体在当前范围内无上游股权或实际控制关系。",
				PickHint:    "单击画布中的企业作为穿透目标 · 也可在上方搜索 · Esc 取消",
				Holder:      "上游股东 / 控制人", Direct: "直接持股", Indirect: "间接穿透", Total: "合计受益比例",
				Verification: "股权穿透与人工实控交叉核验", Paths: "穿透路径拆解",
				VerifiedMatch: "穿透达阈值 · 与人工实控一致", VerifiedOnly: "人工已核准实控",
				AboveThreshold: "穿透达阈值 · 待人工认定", BelowThreshold: "参股 / 受益关联", NoPath: "直接登记",
				MissingWeight: "部分股权/控制边未标注比例，未纳入定量穿透",
			},
		},
		{
			ID: "guarantee_cycles", Label: "互保闭环", Algorithm: schema.GraphReasoningAlgorithmCycles, Direction: "outbound",
			Description: "在有向担保与控制关系上检出闭环，按环内最小单笔金额估计风险锁定下界。",
			Relations:   []string{"external_guarantee"}, AmountFields: []string{"amount_fen", "guarantee_amount_fen"},
			Variants: []schema.GraphReasoningVariant{
				{ID: "guarantee", Label: "担保互保环", Relations: []string{"external_guarantee"}},
				{ID: "control", Label: "股权与实控循环", Relations: []string{"equity_ownership", "actual_control"}},
			},
			Labels: &schema.GraphReasoningLabels{
				Title: "互保环与循环控制检出结果", Subtitle: "自动按环内最小单笔担保额计算风险锁定下界，消除重复旋转环",
				Unit: "个闭环", Export: "另存环内主体为对象集",
				EmptyIdle:   "点击画布工具条「互保闭环」识别连环互保或循环持股结构。",
				EmptyResult: "所选关系类型下未检出有向闭环。",
				Measured:    "连环互保环", Unmeasured: "有向风险闭环",
				MinAmount: "环内最小锁定敞口", TotalAmount: "环内累计担保额",
				MissingAmount: "闭环中部分关系边未标注金额，最小锁定敞口仅按已标注正金额边统计",
			},
		},
	}
}

func relationDeclared(model *schema.OntologyModel, key string) bool {
	return slices.ContainsFunc(model.Relations, func(relation schema.RelationDef) bool { return relation.Type == key })
}

func relationsDeclared(model *schema.OntologyModel, keys []string) bool {
	return slices.ContainsFunc(keys, func(key string) bool { return relationDeclared(model, key) })
}

func offeredVariants(model *schema.OntologyModel, variants []schema.GraphReasoningVariant) []schema.GraphReasoningVariant {
	variants = slices.DeleteFunc(slices.Clone(variants), func(variant schema.GraphReasoningVariant) bool {
		return strings.TrimSpace(variant.ID) == "" || strings.TrimSpace(variant.Label) == "" || !relationsDeclared(model, variant.Relations)
	})
	if len(variants) == 0 {
		return nil
	}
	for index := range variants {
		variants[index].ID, variants[index].Label = strings.TrimSpace(variants[index].ID), strings.TrimSpace(variants[index].Label)
	}
	return variants
}

func offeredPresets(model *schema.OntologyModel) []schema.GraphReasoningPreset {
	out, declared := []schema.GraphReasoningPreset{}, map[string]bool{}
	offer := func(preset schema.GraphReasoningPreset) bool {
		preset.ID, preset.Label, preset.Algorithm = strings.TrimSpace(preset.ID), strings.TrimSpace(preset.Label), strings.TrimSpace(preset.Algorithm)
		preset.Variants = offeredVariants(model, preset.Variants)
		if preset.ID == "" || preset.Label == "" || !slices.Contains(reasoningAlgorithms, preset.Algorithm) ||
			len(preset.Variants) == 0 && !relationsDeclared(model, preset.Relations) {
			return false
		}
		out = append(out, preset)
		return true
	}
	if model.GraphReasoning != nil {
		for _, preset := range model.GraphReasoning.Presets {
			if offer(preset) {
				declared[preset.Algorithm] = true
			}
		}
	}
	for _, preset := range legacyPresets() {
		if !declared[preset.Algorithm] {
			offer(preset)
		}
	}
	return out
}

func newSearchSpec(preset schema.GraphReasoningPreset) *searchSpec {
	spec := &searchSpec{
		Algorithm: preset.Algorithm, Relations: slices.Clone(preset.Relations),
		Exclusive: preset.RelationMode == schema.GraphReasoningRelationModeExclusive,
		Direction: strings.TrimSpace(preset.Direction), MaxHops: preset.MaxHops,
		WeightFields: slices.Clone(preset.WeightFields), WeightBasisBps: cmp.Or(preset.WeightBasisBps, defaultWeightBasisBps),
		ThresholdBps: cmp.Or(preset.ThresholdBps, defaultThresholdBps),
		AmountFields: slices.Clone(preset.AmountFields), Verification: preset.Verification, Labels: schema.GraphReasoningLabels{},
	}
	if spec.Direction == "" {
		spec.Direction = "outbound"
		if spec.Algorithm == schema.GraphReasoningAlgorithmPenetrate {
			spec.Direction = "inbound"
		}
	}
	if len(spec.Relations) == 0 && len(preset.Variants) > 0 {
		spec.Relations = slices.Clone(preset.Variants[0].Relations)
	}
	if preset.Labels != nil {
		spec.Labels = *preset.Labels
	}
	return spec
}

func isReasoningMode(mode string) bool {
	return slices.Contains(reasoningAlgorithms, mode)
}

func resolveSearchSpec(model *schema.OntologyModel, req *QueryRequest) error {
	presetID := strings.TrimSpace(req.Preset)
	for _, preset := range offeredPresets(model) {
		if preset.Algorithm != req.Mode || presetID != "" && preset.ID != presetID {
			continue
		}
		spec := newSearchSpec(preset)
		if !slices.Contains(searchDirections, spec.Direction) || spec.WeightBasisBps < 1 || spec.ThresholdBps < 0 || spec.ThresholdBps > spec.WeightBasisBps {
			return query.ErrInvalid
		}
		req.Spec = spec
		return nil
	}
	return query.ErrInvalid
}

func (data *graph) relationReaches(relation, nodeID, direction string) bool {
	return slices.ContainsFunc(data.edges, func(edge Edge) bool {
		if edge.RelationType != relation {
			return false
		}
		return direction != "outbound" && edge.To == nodeID || direction != "inbound" && edge.From == nodeID
	})
}

func (spec *searchSpec) pickRelations(data *graph, candidates []string, target string) []string {
	if !spec.Exclusive || len(candidates) < 2 {
		return candidates
	}
	if target != "" {
		for _, key := range candidates {
			if data.relationReaches(key, target, spec.Direction) {
				return []string{key}
			}
		}
	}
	return []string{candidates[0]}
}

func (spec *searchSpec) resolveRelations(data *graph, requested []string, target string) []string {
	if len(requested) == 0 {
		return spec.pickRelations(data, spec.Relations, target)
	}
	if !spec.Exclusive {
		return requested
	}
	covered := true
	for _, key := range spec.Relations {
		covered = covered && slices.Contains(requested, key)
	}
	if !covered {
		return requested
	}
	selected := spec.pickRelations(data, spec.Relations, target)
	for _, key := range requested {
		if !slices.Contains(spec.Relations, key) {
			selected = append(selected, key)
		}
	}
	return selected
}
