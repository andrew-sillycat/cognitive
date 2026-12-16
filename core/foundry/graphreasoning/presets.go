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
	defaultWarnBps        = 7000
	defaultBreachBps      = 8500
)

var reasoningAlgorithms = []string{schema.GraphReasoningAlgorithmPenetrate, schema.GraphReasoningAlgorithmCycles, schema.GraphReasoningAlgorithmSimulate}

var searchDirections = []string{"both", "inbound", "outbound"}

type searchSpec struct {
	TargetTypes    []string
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
	CycleRelation  string
	Scenarios      []schema.GraphReasoningScenario
	Finance        *schema.GraphReasoningFinance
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
		{
			ID: "credit_sandbox", Label: "情景推演", Algorithm: schema.GraphReasoningAlgorithmSimulate, Direction: "both",
			Description:   "对本体属性施加假设冲击或假设风险源违约，沿关联关系传导，对比冲击前后与叠加行动后的规则判决。",
			Relations:     []string{"external_guarantee", "facility_mitigation", "credit_obligation", "equity_ownership", "consolidation"},
			CycleRelation: "external_guarantee", TargetTypes: []string{"Organization"},
			Scenarios: []schema.GraphReasoningScenario{
				{ID: "collateral_haircut", Label: "押品估值下调 -25.00% 压力测试", Description: "触发 LTV 规则阻断与增信补足行动", Shock: &schema.GraphReasoningShock{Property: "appraised_value_fen", DeltaPctBps: -2500}},
				{ID: "guarantor_distress", Label: "担保企业违约沿互保环传染", Description: "多跳担保与授信关联波及"},
			},
			Finance: &schema.GraphReasoningFinance{
				ExposureEntity: "CreditFacility", ExposureProperty: "exposure_amount_fen", MitigationRelation: "facility_mitigation",
				MitigantEntity: "CollateralAsset", MitigantValueProperty: "appraised_value_fen", MitigantCapProperty: "discount_cap_bps",
				DefaultCapBps: defaultWarnBps, WarnBps: defaultWarnBps, BreachBps: defaultBreachBps,
				RatioFunction: "calc_collateral_ltv_bps", RatioRule: "RULE_FACILITY_COLLATERAL_LTV", LimitFunction: "calc_effective_collateral_limit",
			},
			Labels: &schema.GraphReasoningLabels{
				SourceShockSummary: "%d 个风险源主体发生违约，沿本体关联关系传播",
				StageBaseline:      "现状基线", StageShocked: "冲击后（无应对）", StageRemediated: "叠加行动后",
				CycleBanner:   "检测到三角互保闭环，单一节点信用违约将在环内触发连环追偿锁定与风险放大",
				IdleBanner:    "押品估值折价 / 违约传染假设推演",
				PropertyShock: "受冲击本体实体", PropertyLabel: "假设调整的本体属性", DeltaLabel: "属性假设变动幅度 (%)",
				SourceLabel: "违约风险源主体", SetSourceLabel: "或按对象集批量作为风险源", HopsLabel: "传导跳数上限",
				FacilityLabel: "授信设施", CollateralLabel: "押品估值", RatioLabel: "抵质押率", NoFacilityLabel: "无受波及授信设施",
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

func declaredAmong(model *schema.OntologyModel, candidates ...string) []string {
	out := []string{}
	for _, key := range candidates {
		if relationDeclared(model, key) {
			out = append(out, key)
		}
	}
	return out
}

func allRelationTypes(model *schema.OntologyModel) []string {
	out := make([]string, 0, len(model.Relations))
	for _, relation := range model.Relations {
		out = append(out, relation.Type)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func creditCapabilities(model *schema.OntologyModel) (equityOrControl, guarantee bool) {
	equityOrControl = len(declaredAmong(model, "equity_ownership", "equity_holding", "actual_control")) > 0
	guarantee = len(declaredAmong(model, "external_guarantee", "provides_guarantee")) > 0
	return equityOrControl, guarantee
}

func builtinPresetApplies(algorithm string, equityOrControl, guarantee bool) bool {
	switch algorithm {
	case schema.GraphReasoningAlgorithmPenetrate:
		return equityOrControl
	case schema.GraphReasoningAlgorithmCycles:
		return guarantee
	case schema.GraphReasoningAlgorithmSimulate:
		return equityOrControl || guarantee
	default:
		return false
	}
}

func adaptContagionRelations(model *schema.OntologyModel, relations []string) []string {
	out, seen := []string{}, map[string]bool{}
	add := func(keys ...string) {
		for _, key := range keys {
			if !seen[key] {
				seen[key] = true
				out = append(out, key)
			}
		}
	}
	for _, rel := range relations {
		switch rel {
		case "external_guarantee":
			add(declaredAmong(model, "external_guarantee", "provides_guarantee")...)
		case "equity_ownership":
			add(declaredAmong(model, "equity_ownership", "equity_holding")...)
		default:
			if relationDeclared(model, rel) {
				add(rel)
			}
		}
	}
	return out
}

func financeApplicable(model *schema.OntologyModel, finance *schema.GraphReasoningFinance) bool {
	if finance == nil {
		return false
	}
	if !relationDeclared(model, finance.MitigationRelation) {
		return false
	}
	if _, ok := entityOwnsProperty(model, finance.ExposureEntity, finance.ExposureProperty); !ok {
		return false
	}
	if _, ok := entityOwnsProperty(model, finance.MitigantEntity, finance.MitigantValueProperty); !ok {
		return false
	}
	return true
}

func adaptLegacyPreset(model *schema.OntologyModel, preset schema.GraphReasoningPreset) schema.GraphReasoningPreset {
	guarantee := declaredAmong(model, "external_guarantee", "provides_guarantee")
	control := declaredAmong(model, "equity_ownership", "equity_holding", "actual_control")
	switch preset.Algorithm {
	case schema.GraphReasoningAlgorithmPenetrate:
		if len(control) > 0 {
			preset.Relations = control
		}
		if relationDeclared(model, "equity_holding") {
			fields := slices.Clone(preset.WeightFields)
			if !slices.Contains(fields, "holding_ratio") {
				fields = append(fields, "holding_ratio")
			}
			preset.WeightFields = fields
		}
	case schema.GraphReasoningAlgorithmCycles:
		if !relationDeclared(model, "external_guarantee") {
			preset.Relations = allRelationTypes(model)
		}
		variants := []schema.GraphReasoningVariant{}
		for _, variant := range preset.Variants {
			switch {
			case slices.Contains(variant.Relations, "external_guarantee"):
				variant.Relations = guarantee
			case slices.ContainsFunc(variant.Relations, func(key string) bool {
				return key == "equity_ownership" || key == "equity_holding" || key == "actual_control"
			}):
				variant.Relations = control
			}
			variants = append(variants, variant)
		}
		preset.Variants = variants
	case schema.GraphReasoningAlgorithmSimulate:
		preset.Relations = adaptContagionRelations(model, preset.Relations)
		if !relationDeclared(model, preset.CycleRelation) {
			if len(guarantee) > 0 {
				preset.CycleRelation = guarantee[0]
			} else {
				preset.CycleRelation = ""
			}
		}
		if !financeApplicable(model, preset.Finance) {
			preset.Finance = nil
		}
	}
	return preset
}

func validSpec(spec *searchSpec) bool {
	return slices.Contains(searchDirections, spec.Direction) && spec.WeightBasisBps >= 1 &&
		spec.ThresholdBps >= 0 && spec.ThresholdBps <= spec.WeightBasisBps && !invalidFinance(spec.Finance)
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
	out, seen := []schema.GraphReasoningPreset{}, map[string]bool{}
	offer := func(preset schema.GraphReasoningPreset) bool {
		preset.ID, preset.Label, preset.Algorithm = strings.TrimSpace(preset.ID), strings.TrimSpace(preset.Label), strings.TrimSpace(preset.Algorithm)
		preset.Variants = offeredVariants(model, preset.Variants)
		if preset.Disabled || preset.ID == "" || preset.Label == "" || seen[preset.ID] || !slices.Contains(reasoningAlgorithms, preset.Algorithm) ||
			len(preset.Variants) == 0 && !relationsDeclared(model, preset.Relations) {
			return false
		}
		if !validSpec(newSearchSpec(preset)) || preset.Presentation != nil && ValidateTemplate(model, preset) != nil {
			return false
		}
		seen[preset.ID] = true
		out = append(out, preset)
		return true
	}
	declared := model.GraphReasoning != nil && len(model.GraphReasoning.Presets) > 0
	if model.GraphReasoning != nil {
		for _, preset := range model.GraphReasoning.Presets {
			offer(preset)
		}
	}
	if !declared {
		equityOrControl, guarantee := creditCapabilities(model)
		for _, preset := range legacyPresets() {
			if builtinPresetApplies(preset.Algorithm, equityOrControl, guarantee) {
				offer(adaptLegacyPreset(model, preset))
			}
		}
	}
	return out
}

func offeredSimulateFinance(model *schema.OntologyModel) *schema.GraphReasoningFinance {
	for _, preset := range offeredPresets(model) {
		if preset.Algorithm == schema.GraphReasoningAlgorithmSimulate && preset.Finance != nil {
			finance := *preset.Finance
			return &finance
		}
	}
	return nil
}

func newSearchSpec(preset schema.GraphReasoningPreset) *searchSpec {
	spec := &searchSpec{
		TargetTypes: preset.TargetTypes,
		Algorithm:   preset.Algorithm, Relations: slices.Clone(preset.Relations),
		Exclusive: preset.RelationMode == schema.GraphReasoningRelationModeExclusive,
		Direction: strings.TrimSpace(preset.Direction), MaxHops: preset.MaxHops,
		WeightFields: slices.Clone(preset.WeightFields), WeightBasisBps: cmp.Or(preset.WeightBasisBps, defaultWeightBasisBps),
		ThresholdBps: cmp.Or(preset.ThresholdBps, defaultThresholdBps),
		AmountFields: slices.Clone(preset.AmountFields), Verification: preset.Verification, Labels: schema.GraphReasoningLabels{},
		CycleRelation: strings.TrimSpace(preset.CycleRelation), Scenarios: slices.Clone(preset.Scenarios),
	}
	if preset.Finance != nil {
		finance := *preset.Finance
		finance.WarnBps, finance.BreachBps, finance.DefaultCapBps = cmp.Or(finance.WarnBps, defaultWarnBps), cmp.Or(finance.BreachBps, defaultBreachBps), cmp.Or(finance.DefaultCapBps, defaultWarnBps)
		spec.Finance = &finance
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
		if !validSpec(spec) {
			return query.ErrInvalid
		}
		req.Spec = spec
		return checkParameters(preset, req)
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

func invalidFinance(finance *schema.GraphReasoningFinance) bool {
	if finance == nil {
		return false
	}
	for _, key := range []string{finance.ExposureEntity, finance.ExposureProperty, finance.MitigationRelation, finance.MitigantEntity, finance.MitigantValueProperty} {
		if strings.TrimSpace(key) == "" {
			return true
		}
	}
	return finance.WarnBps < 0 || finance.BreachBps <= finance.WarnBps || finance.BreachBps > defaultWeightBasisBps || finance.DefaultCapBps < 0 || finance.DefaultCapBps > defaultWeightBasisBps
}
