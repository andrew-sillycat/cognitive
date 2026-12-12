package recommend

import (
	"context"
	"strings"

	"dintal.io/ontology/schema"
)

// L1 类比与关联探针（规格 §3 L1）—— 确定性，读已有定义（术语库），不读实例数据。
// 核心价值："用公司已沉淀的指标口径，类比推到当前选中实体上"——知识复用。
//
// Kind=Realtime（依赖本次选中实体），ResolvedBy=analogy，confidence 低于 L0 结构信号。

// analogyMetricProbe L1-1 术语类比：把术语库已有的指标术语，作为模板建议到结构相关的选中实体。
//
// 数据限制（诚实）：GlossaryTerm 只有 name+tags，无实体绑定，无法知道某指标原属哪个实体。
// 故采用"相关性"判定：已有指标名若提及选中实体的别名或其某个属性标签，则建议复用到该实体。
// 引擎按 (kind,name) 去重：若 L0 已以更高 confidence 产出同名候选，L0 胜；L1 只补 L0 没覆盖的。
type analogyMetricProbe struct{}

func (p *analogyMetricProbe) ID() string         { return "l1_term_analogy" }
func (p *analogyMetricProbe) Kind() ProbeKind    { return ProbeRealtime }
func (p *analogyMetricProbe) ResolvedBy() string { return ResolvedByAnalogy }

func (p *analogyMetricProbe) Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error) {
	if rc.Vocab == nil || rc.Model == nil {
		return nil, nil // 无术语库 → L1 优雅降级
	}
	metrics, err := rc.Vocab.ExistingMetrics(ctx)
	if err != nil || len(metrics) == 0 {
		return nil, nil
	}

	out := []Candidate{}
	for _, eid := range rc.EntityIDs {
		et, ok := rc.Model.EntityTypes[eid]
		if !ok {
			continue
		}
		label := entityLabel(rc.Model, eid)
		propLabels := entityPropertyLabels(et)

		for _, term := range metrics {
			if !termRelatesToEntity(term, label, propLabels) {
				continue
			}
			out = append(out, Candidate{
				Kind:       "metric",
				Confidence: 0.7, // 类比信号，低于 L0 结构推断
				ResolvedBy: ResolvedByAnalogy,
				ProbeID:    p.ID(),
				Payload: map[string]any{
					"name":        term,
					"layer":       "aggregation",
					"calculation": "", // 复用已有口径，具体表达式经 confirm 时取术语库定义
					"host_entity": eid,
					"scope":       "type",
					"confidence":  0.7,
					"term_type":   "measure",
					"based_on":    term, // 可追溯：类比自哪个已有指标
					"dimensions":  []map[string]any{},
				},
				Evidence: []Evidence{
					{Label: "类比来源", Ref: "term_registry:" + term, Highlight: "已有指标口径，建议复用到 " + label},
				},
			})
		}
	}
	return out, nil
}

// termRelatesToEntity 判定已有指标术语是否与该实体相关：术语名提及实体别名或其某属性标签。
func termRelatesToEntity(term, entityLabel string, propLabels []string) bool {
	if entityLabel != "" && strings.Contains(term, entityLabel) {
		return true
	}
	for _, pl := range propLabels {
		if pl != "" && strings.Contains(term, pl) {
			return true
		}
	}
	return false
}

// entityPropertyLabels 取实体所有属性的展示标签（类比匹配用）。
func entityPropertyLabels(et schema.EntityTypeDef) []string {
	labels := make([]string, 0, len(et.Properties))
	for pname, prop := range et.Properties {
		labels = append(labels, propLabel(prop, pname))
	}
	return labels
}
