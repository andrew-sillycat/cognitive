package recommend

import (
	"fmt"
	"strings"

	"dintal.io/ontology/schema"
)

// 指标候选构造 + 结构挖掘 helper（L0 共用）。
// metric 候选 payload 对齐 metric-card-spec.md T-016 §4，前端照渲染。

type metricSpec struct {
	name        string
	layer       string // atomic | aggregation | comparison | inference
	agg         string
	calc        string
	hostEntity  string
	scope       string
	confidence  float64
	resolvedBy  string
	probeID     string
	sourceRef   string // 单一来源锚点（本体属性）
	sourceTable string // 文档表来源
	sourceCol   string
	sourceRows  string
}

// metricCandidate 把 spec 组装成统一 Candidate，payload 为 T-016 metric 形态。
func metricCandidate(s metricSpec) Candidate {
	payload := map[string]any{
		"name":        s.name,
		"layer":       s.layer,
		"calculation": s.calc,
		"host_entity": s.hostEntity,
		"scope":       firstNonEmptyStr(s.scope, "type"),
		"confidence":  s.confidence,
		"term_type":   "measure",
		"aggregation": s.agg,
		"dimensions":  []map[string]any{}, // 由引擎/适配层汇入关系维度
	}
	ev := []Evidence{}
	if s.sourceTable != "" {
		payload["source"] = map[string]any{"table": s.sourceTable, "columns": []string{s.sourceCol}, "rows": s.sourceRows}
		ev = append(ev, Evidence{Label: "口径来源", Ref: s.sourceTable + "#" + s.sourceCol, Highlight: s.calc})
	} else if s.sourceRef != "" {
		ev = append(ev, Evidence{Label: "口径来源", Ref: s.sourceRef, Highlight: s.calc})
	}
	return Candidate{
		Kind:       "metric",
		Payload:    payload,
		Confidence: s.confidence,
		ResolvedBy: s.resolvedBy,
		ProbeID:    s.probeID,
		Evidence:   ev,
	}
}

type dimensionSpec struct {
	name       string
	path       string
	kind       string // relation | property
	hostEntity string
	confidence float64
	probeID    string
	levels     []string
}

// dimensionCandidate 维度候选（term_type=dimension）。
func dimensionCandidate(s dimensionSpec) Candidate {
	levels := s.levels
	if levels == nil {
		levels = []string{}
	}
	return Candidate{
		Kind: "dimension",
		Payload: map[string]any{
			"name":        s.name,
			"path":        s.path,
			"kind":        s.kind,
			"host_entity": s.hostEntity,
			"term_type":   "dimension",
			"levels":      levels,
		},
		Confidence: s.confidence,
		ResolvedBy: ResolvedByStructural,
		ProbeID:    s.probeID,
	}
}

// --- 结构分析 helper ---

// isNumericType 判断本体属性类型是否数值（可作度量基础）。
func isNumericType(t string) bool {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "int", "integer", "float", "double", "number", "decimal", "bigint", "tinyint", "long":
		return true
	}
	return false
}

// inferAggregation 按字段名确定性推断聚合方式。
func inferAggregation(col string) string {
	n := strings.ToLower(col)
	switch {
	case containsAnyStr(n, "rate", "ratio", "率", "占比"):
		return "AVG"
	case containsAnyStr(n, "amount", "total", "sum", "金额", "总额", "合计"):
		return "SUM"
	default:
		return "COUNT"
	}
}

func aggSuffix(agg string) string {
	switch agg {
	case "SUM":
		return "合计"
	case "AVG":
		return "均值"
	default:
		return "数"
	}
}

// metricCalc 生成口径表达式（伪 SQL）。
func metricCalc(agg, hostEntity, col string) string {
	target := col
	if hostEntity != "" {
		target = hostEntity + "." + col
	}
	return fmt.Sprintf("%s(%s)", agg, target)
}

// measureConfidence 动态置信度：基线 0.6，有主实体 +0.15，有时间维 +0.1。
func measureConfidence(hasHost, hasTime bool) float64 {
	c := 0.6
	if hasHost {
		c += 0.15
	}
	if hasTime {
		c += 0.1
	}
	return c
}

// hasTimeDimension 判断上下文里是否有时间维（文档时间列）。
func hasTimeDimension(rc *RecommendContext) bool {
	for _, doc := range rc.Documents {
		for _, col := range doc.Columns {
			if col.SuggestedRole == "dimension_time" {
				return true
			}
		}
	}
	return false
}

// entityLabel 取实体中文别名，无则回退 type 名。
func entityLabel(model *schema.OntologyModel, eid string) string {
	if model == nil || eid == "" {
		return eid
	}
	if et, ok := model.EntityTypes[eid]; ok {
		return firstNonEmptyStr(et.Alias, eid)
	}
	return eid
}

// propLabel 取属性展示名：Semantic.Alias > DisplayLabel > 字段名。
func propLabel(prop schema.PropertyDef, pname string) string {
	if prop.Semantic != nil && prop.Semantic.Alias != "" {
		return prop.Semantic.Alias
	}
	return firstNonEmptyStr(prop.DisplayLabel, pname)
}

// rowSpan 把行数表达成 T-016 source.rows 形态。
func rowSpan(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf("L2-%d", n+1)
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func containsAnyStr(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
