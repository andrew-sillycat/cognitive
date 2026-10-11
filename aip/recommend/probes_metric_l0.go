package recommend

import (
	"context"
	"fmt"

	"dintal.io/ontology/schema"
)

// L0 结构挖掘探针（规格 §3 L0）—— 确定性、无 LLM、无需读实例数据。
// 读本体语义轴（Property 的 Type/Supply/Shape/Scope + Relations）产出指标/维度候选。
//
// 所有 L0 探针 Kind=Realtime、ResolvedBy=structural。

// MetricCapabilityID 指标探查能力 id。
const MetricCapabilityID = "metric_exploration"

// NewMetricRecommender 组装指标探查能力的 L0 探针集（P2 范围）。
// L1 类比 / L2 数据画像探针在后续阶段追加。
func NewMetricRecommender() *Recommender {
	return &Recommender{
		CapabilityID: MetricCapabilityID,
		WriteTarget:  "term_registry",
		Probes: []Probe{
			&derivedAdoptProbe{},      // L0-1
			&numericAggregateProbe{},  // L0-2 + L0-6
			&timeseriesProbe{},        // L0-3
			&relationDimensionProbe{}, // L0-5
			&documentColumnProbe{},    // L0-7
			&analogyMetricProbe{},     // L1-1 术语类比
			&MetricProfileProbe{},     // L2 数据画像（batch，调度器预计算）
		},
	}
}

// --- L0-1 派生属性收编：Supply=derived 的 property 已是引擎算出的指标 ---

type derivedAdoptProbe struct{}

func (p *derivedAdoptProbe) ID() string         { return "l0_derived_adopt" }
func (p *derivedAdoptProbe) Kind() ProbeKind    { return ProbeRealtime }
func (p *derivedAdoptProbe) ResolvedBy() string { return ResolvedByStructural }

func (p *derivedAdoptProbe) Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error) {
	if rc.Model == nil {
		return nil, nil
	}
	out := []Candidate{}
	for _, eid := range rc.EntityIDs {
		et, ok := rc.Model.EntityTypes[eid]
		if !ok {
			continue
		}
		for pname, prop := range et.Properties {
			if prop.Supply.Kind != schema.SupplyDerived {
				continue
			}
			functionRef := prop.Supply.Descriptor["function_ref"]
			legacyLogicRef := prop.Supply.Descriptor["logic_ref"]
			calcRef := firstNonEmptyStr(functionRef, legacyLogicRef)
			out = append(out, metricCandidate(metricSpec{
				name:       propLabel(prop, pname) + "（已定义）",
				layer:      "atomic",
				calc:       fmt.Sprintf("derived(%s.%s) via %s", eid, pname, firstNonEmptyStr(calcRef, "function")),
				hostEntity: eid,
				scope:      "type",
				confidence: 0.95, // 本体已声明的派生指标，最高可信
				resolvedBy: ResolvedByStructural,
				probeID:    p.ID(),
				sourceRef:  fmt.Sprintf("ontology:%s.%s", eid, pname),
			}))
		}
	}
	return out, nil
}

// --- L0-2 数值列聚合 + L0-6 聚合方式推断 ---

type numericAggregateProbe struct{}

func (p *numericAggregateProbe) ID() string         { return "l0_numeric_aggregate" }
func (p *numericAggregateProbe) Kind() ProbeKind    { return ProbeRealtime }
func (p *numericAggregateProbe) ResolvedBy() string { return ResolvedByStructural }

func (p *numericAggregateProbe) Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error) {
	if rc.Model == nil {
		return nil, nil
	}
	hasTime := hasTimeDimension(rc)
	out := []Candidate{}
	for _, eid := range rc.EntityIDs {
		et, ok := rc.Model.EntityTypes[eid]
		if !ok {
			continue
		}
		label := entityLabel(rc.Model, eid)
		for pname, prop := range et.Properties {
			if prop.Supply.Kind == schema.SupplyDerived || !isNumericType(prop.Type) {
				continue
			}
			agg := inferAggregation(pname)
			out = append(out, metricCandidate(metricSpec{
				name:       label + propLabel(prop, pname) + aggSuffix(agg),
				layer:      "aggregation",
				agg:        agg,
				calc:       fmt.Sprintf("%s(%s.%s)", agg, eid, pname),
				hostEntity: eid,
				scope:      "type",
				confidence: measureConfidence(true, hasTime), // 有主实体
				resolvedBy: ResolvedByStructural,
				probeID:    p.ID(),
				sourceRef:  fmt.Sprintf("ontology:%s.%s", eid, pname),
			}))
		}
	}
	return out, nil
}

// --- L0-3 时序度量：Shape=windowed/series_ref → 可聚合 + 同环比 ---

type timeseriesProbe struct{}

func (p *timeseriesProbe) ID() string         { return "l0_timeseries" }
func (p *timeseriesProbe) Kind() ProbeKind    { return ProbeRealtime }
func (p *timeseriesProbe) ResolvedBy() string { return ResolvedByStructural }

func (p *timeseriesProbe) Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error) {
	if rc.Model == nil {
		return nil, nil
	}
	out := []Candidate{}
	for _, eid := range rc.EntityIDs {
		et, ok := rc.Model.EntityTypes[eid]
		if !ok {
			continue
		}
		label := entityLabel(rc.Model, eid)
		for pname, prop := range et.Properties {
			if prop.Shape != "windowed" && prop.Shape != "series_ref" {
				continue
			}
			// 同比/环比对比层候选
			out = append(out, metricCandidate(metricSpec{
				name:       label + propLabel(prop, pname) + "环比",
				layer:      "comparison",
				calc:       fmt.Sprintf("PERIOD_OVER_PERIOD(%s.%s)", eid, pname),
				hostEntity: eid,
				scope:      "type",
				confidence: 0.8,
				resolvedBy: ResolvedByStructural,
				probeID:    p.ID(),
				sourceRef:  fmt.Sprintf("ontology:%s.%s", eid, pname),
			}))
		}
	}
	return out, nil
}

// --- L0-5 关系维度路径：以选中实体为 source 的关系 → 下钻维度 ---

type relationDimensionProbe struct{}

func (p *relationDimensionProbe) ID() string         { return "l0_relation_dimension" }
func (p *relationDimensionProbe) Kind() ProbeKind    { return ProbeRealtime }
func (p *relationDimensionProbe) ResolvedBy() string { return ResolvedByStructural }

func (p *relationDimensionProbe) Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error) {
	if rc.Model == nil {
		return nil, nil
	}
	out := []Candidate{}
	seen := map[string]bool{}
	for _, eid := range rc.EntityIDs {
		for _, rel := range rc.Model.Relations {
			if rel.SourceEntity != eid {
				continue
			}
			tgt := entityLabel(rc.Model, rel.TargetEntity)
			if seen[tgt] {
				continue
			}
			seen[tgt] = true
			out = append(out, dimensionCandidate(dimensionSpec{
				name:       tgt,
				path:       fmt.Sprintf("%s → %s → %s", eid, firstNonEmptyStr(rel.Alias, rel.Type), rel.TargetEntity),
				kind:       "relation",
				hostEntity: eid,
				confidence: 0.9,
				probeID:    p.ID(),
			}))
		}
	}
	return out, nil
}

// --- L0-7 文档列补充：本体没有、仅文档有的列 → 列名规则推 ---

type documentColumnProbe struct{}

func (p *documentColumnProbe) ID() string         { return "l0_document_column" }
func (p *documentColumnProbe) Kind() ProbeKind    { return ProbeRealtime }
func (p *documentColumnProbe) ResolvedBy() string { return ResolvedByStructural }

func (p *documentColumnProbe) Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error) {
	hostEntity := ""
	if len(rc.EntityIDs) > 0 {
		hostEntity = rc.EntityIDs[0]
	}
	hasTime := hasTimeDimension(rc)
	out := []Candidate{}
	for _, doc := range rc.Documents {
		for _, col := range doc.Columns {
			if col.SuggestedRole != "measure_basis" {
				continue
			}
			agg := inferAggregation(col.Name)
			out = append(out, metricCandidate(metricSpec{
				name:        col.Name + aggSuffix(agg),
				layer:       "aggregation",
				agg:         agg,
				calc:        metricCalc(agg, hostEntity, col.Name),
				hostEntity:  hostEntity,
				scope:       "type",
				confidence:  measureConfidence(hostEntity != "", hasTime),
				resolvedBy:  ResolvedByStructural,
				probeID:     p.ID(),
				sourceTable: doc.Filename,
				sourceCol:   col.Name,
				sourceRows:  rowSpan(doc.RowCount),
			}))
		}
		// 时间列作为维度
		for _, col := range doc.Columns {
			if col.SuggestedRole == "dimension_time" {
				out = append(out, dimensionCandidate(dimensionSpec{
					name: "时间", path: col.Name, kind: "property", hostEntity: hostEntity,
					confidence: 0.8, probeID: p.ID(), levels: []string{"年", "月", "日"},
				}))
			}
		}
	}
	return out, nil
}
