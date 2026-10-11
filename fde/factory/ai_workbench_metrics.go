package factory

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/aip/recommend"
	platformcard "dintal.io/harvest/platform/card"
)

// 熔炉坊文档上传（契约 §5）与指标口径发现（契约 §6）——确定性启发式实现。
//
// 无文件解析器、禁止调 LLM（CLAUDE.md LLM 归属约束）：
//   - CSV 用 stdlib encoding/csv 解析表头与样本，按列名规则推断 suggested_role；
//   - 指标候选由选中实体属性 + 文档列名按确定性规则产出，不调 LLM；
//   - 候选只入 store pending（打包成 proposal_id），不写术语库（红线：经 confirm 才落库）。

// --- DTO（契约 §5/§6）---

// WorkbenchDocument 上传文档（契约 §5）。
type WorkbenchDocument struct {
	DocumentID       string      `json:"document_id"`
	Filename         string      `json:"filename"`
	Kind             string      `json:"kind"`   // spec_doc | data_table
	Status           string      `json:"status"` // parsing | parsed | failed
	ExtractedSummary string      `json:"extracted_summary,omitempty"`
	RowCount         int         `json:"row_count,omitempty"`
	Columns          []DocColumn `json:"columns"`
	ErrorReason      string      `json:"error_reason,omitempty"`
}

// DocColumn 数据表列（契约 §5）。
type DocColumn struct {
	Name          string `json:"name"`
	Sample        string `json:"sample"`
	SuggestedRole string `json:"suggested_role"` // dimension_time | dimension | measure_basis
}

// MetricCandidate 指标口径候选（契约 §6）。term_type ∈ measure | dimension。
type MetricCandidate struct {
	Name         string   `json:"name"`
	TermType     string   `json:"term_type"`
	Layer        string   `json:"layer"`
	Confidence   float64  `json:"confidence"`
	Aggregation  string   `json:"aggregation,omitempty"`
	Calc         string   `json:"calc,omitempty"`
	BoundEntity  string   `json:"bound_entity,omitempty"`
	SourceDoc    string   `json:"source_doc,omitempty"`
	Dimensions   []string `json:"dimensions,omitempty"`
	Match        string   `json:"match,omitempty"`
	GroupField   string   `json:"group_field,omitempty"`
	DisplayField string   `json:"display_field,omitempty"`
	Levels       []string `json:"levels"`
}

// DiscoverMetricsRequest 指标口径发现请求（契约 §6）。
type DiscoverMetricsRequest struct {
	EntityIDs   []string `json:"entity_ids"`
	DocumentIDs []string `json:"document_ids"`
}

// DiscoverMetricsResponse 指标口径发现响应（契约 §6）。
type DiscoverMetricsResponse struct {
	Candidates []MetricCandidate `json:"candidates"`
	ProposalID string            `json:"proposal_id"`
}

// --- metric 卡渲染结构（对齐 metric-card-spec.md T-016 §4，后端定形态 Web 照渲染）---

// MetricCardPayload 是 card.type=metric 的 payload，一卡一指标，自带渲染所需全字段。
type MetricCardPayload struct {
	Name        string            `json:"name"`                  // 指标名（中文人话）
	Layer       string            `json:"layer"`                 // 四层谱系：atomic|aggregation|comparison|inference
	Calculation string            `json:"calculation"`           // 口径表达式（伪 SQL）
	HostEntity  string            `json:"host_entity,omitempty"` // 主实体 type
	Scope       string            `json:"scope"`                 // instance | type
	Confidence  float64           `json:"confidence"`            // 口径推断置信度 0-1
	TermType    string            `json:"term_type"`             // measure | dimension（供 confirm 入库）
	ProposalID  string            `json:"proposal_id"`           // 所属提案（confirm 用）
	Source      *MetricSource     `json:"source,omitempty"`      // 口径来源表/列/行
	Dimensions  []MetricDimension `json:"dimensions"`            // 下钻维度（带 path）
	Evidence    []MetricEvidence  `json:"evidence"`              // 证据锚点
}

// MetricSource 口径来源（T-016 §4 source）。
type MetricSource struct {
	Table   string   `json:"table"`
	Columns []string `json:"columns"`
	Rows    string   `json:"rows,omitempty"`
}

// MetricDimension 下钻维度（T-016 §4 dimensions[]）。
type MetricDimension struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Kind string `json:"kind"` // relation | property
}

// MetricEvidence 证据锚点（T-016 §4 evidence[]）。
type MetricEvidence struct {
	Label     string `json:"label"`
	Ref       string `json:"ref"`
	Highlight string `json:"highlight,omitempty"`
}

// --- 文档上传（契约 §5）---

// UploadDocument 解析上传文档。CSV/TSV 走表头解析；其余按 spec_doc 元数据占位（标注未接解析器）。
// 解析失败返回 ErrWorkbenchUnprocessable（422）。
func (s *AIWorkbenchService) UploadDocument(ctx context.Context, sessionID, filename string, body io.Reader) (*WorkbenchDocument, error) {
	if _, ok := s.store.GetSession(sessionID); !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, sessionID)
	}
	if filename == "" {
		return nil, fmt.Errorf("%w: filename required", ErrWorkbenchBadRequest)
	}

	doc := &WorkbenchDocument{
		DocumentID: newWorkbenchID("doc"),
		Filename:   filename,
		Columns:    []DocColumn{},
	}

	lower := strings.ToLower(filename)
	if strings.HasSuffix(lower, ".csv") || strings.HasSuffix(lower, ".tsv") {
		comma := ','
		if strings.HasSuffix(lower, ".tsv") {
			comma = '\t'
		}
		cols, rows, err := parseDelimitedTable(body, comma)
		if err != nil {
			doc.Kind = "data_table"
			doc.Status = "failed"
			doc.ErrorReason = err.Error()
			s.store.PutDocument(sessionID, doc)
			return doc, fmt.Errorf("%w: %s", ErrWorkbenchUnprocessable, err.Error())
		}
		doc.Kind = "data_table"
		doc.Status = "parsed"
		doc.RowCount = rows
		doc.Columns = cols
	} else {
		// 非表格：未接真实解析器，诚实占位（确定性，由文件名派生）。
		doc.Kind = "spec_doc"
		doc.Status = "parsed"
		doc.ExtractedSummary = "文档已登记（未接入解析器，正文未抽取）：" + filename
	}

	s.store.PutDocument(sessionID, doc)
	return doc, nil
}

// parseDelimitedTable 读分隔符表格，返回带 suggested_role 的列定义与数据行数。
func parseDelimitedTable(body io.Reader, comma rune) ([]DocColumn, int, error) {
	r := csv.NewReader(body)
	r.Comma = comma
	r.FieldsPerRecord = -1 // 容忍不等长行

	header, err := r.Read()
	if err != nil {
		return nil, 0, fmt.Errorf("读取表头失败: %v", err)
	}
	if len(header) == 0 {
		return nil, 0, fmt.Errorf("空表头")
	}

	// 首行样本
	sample := make([]string, len(header))
	rowCount := 0
	if first, err := r.Read(); err == nil {
		for i := range first {
			if i < len(sample) {
				sample[i] = first[i]
			}
		}
		rowCount = 1
	}
	// 数其余行数
	for {
		if _, err := r.Read(); err != nil {
			break
		}
		rowCount++
	}

	cols := make([]DocColumn, 0, len(header))
	for i, name := range header {
		s := ""
		if i < len(sample) {
			s = sample[i]
		}
		cols = append(cols, DocColumn{
			Name:          name,
			Sample:        s,
			SuggestedRole: suggestColumnRole(name),
		})
	}
	return cols, rowCount, nil
}

// suggestColumnRole 按列名确定性推断角色（契约 §5 suggested_role）。
func suggestColumnRole(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	switch {
	case containsAny(n, "date", "time", "deadline", "_at", "日期", "时间", "期限"):
		return "dimension_time"
	case containsAny(n, "count", "amount", "num", "total", "qty", "rate", "数量", "金额", "完成", "逾期", "率"):
		return "measure_basis"
	default:
		return "dimension"
	}
}

// --- 指标口径发现（契约 §6）---

// DiscoverMetrics 委托推荐引擎（recommend 子包）做指标探查，再把候选适配成 §6 响应 + T-016 metric 卡。
// 候选打包成一个 proposal_id 入 store pending，不写术语库（经 §7 confirm 才落库，红线不变）。
func (s *AIWorkbenchService) DiscoverMetrics(ctx context.Context, sessionID string, req DiscoverMetricsRequest) (*DiscoverMetricsResponse, error) {
	if _, ok := s.store.GetSession(sessionID); !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, sessionID)
	}
	// 校验文档存在
	docs := []*WorkbenchDocument{}
	for _, did := range req.DocumentIDs {
		doc, ok := s.store.GetDocument(sessionID, did)
		if !ok {
			return nil, fmt.Errorf("%w: document %q", ErrWorkbenchNotFound, did)
		}
		docs = append(docs, doc)
	}

	// 调推荐引擎（实时探针 L0/L1 同步跑 + L2 batch 读缓存）。引擎合并去重排序，候选带 resolved_by 可追溯。
	rc := &recommend.RecommendContext{
		Model:     s.snapshot.CurrentModel(),
		Documents: toDocumentSignals(docs),
		EntityIDs: req.EntityIDs,
		Vocab:     s.vocab, // L1 类比；nil 时 L1 降级
		Cache:     s.cache, // L2 数据画像缓存；nil 时 L2 无结果（不阻塞实时）
	}
	result, err := s.metricEngine().Recommend(ctx, recommend.MetricCapabilityID, rc)
	if err != nil {
		return nil, fmt.Errorf("ai-workbench: discover metrics: %w", err)
	}

	proposalID := newWorkbenchID("prop")

	// 汇总维度候选作为度量卡的下钻轴（关系/时间维），同时供前端渲染。
	drillDims := metricDrillDimensions(result.Candidates)

	candidates := []MetricCandidate{}
	metricCards := []platformcard.Card{}
	for _, c := range result.Candidates {
		switch c.Kind {
		case "metric":
			mc := metricCandidateFrom(c, proposalID)
			candidates = append(candidates, mc)
			metricCards = append(metricCards, newMetricCard(proposalID, metricCardPayloadFrom(c, proposalID, drillDims)))
		case "dimension":
			candidates = append(candidates, dimensionCandidateFrom(c))
		}
	}

	s.store.PutProposal(sessionID, proposalID, candidates)

	// 无 measure 列时仍出一张引导卡，诚实告知未发现可聚合度量。
	if len(metricCards) == 0 {
		s.store.AppendCard(sessionID, newEmptyMetricCard(proposalID, drillDims))
	} else {
		for _, c := range metricCards {
			s.store.AppendCard(sessionID, c)
		}
	}

	return &DiscoverMetricsResponse{
		Candidates: candidates,
		ProposalID: proposalID,
	}, nil
}

// metricEngine 返回（或 lazy 构建）注册了指标探查能力的推荐引擎。
// 当前 Refiner=nil（L3 LLM 归框架，未接），退化到 L0 确定性结果。
func (s *AIWorkbenchService) metricEngine() *recommend.Engine {
	if s.engine == nil {
		s.engine = recommend.NewDefaultEngine(nil)
	}
	return s.engine
}

// toDocumentSignals 把 WorkbenchDocument 投影成 recommend 的只读文档信号（解耦）。
func toDocumentSignals(docs []*WorkbenchDocument) []recommend.DocumentSignal {
	out := make([]recommend.DocumentSignal, 0, len(docs))
	for _, d := range docs {
		cols := make([]recommend.ColumnSignal, 0, len(d.Columns))
		for _, c := range d.Columns {
			cols = append(cols, recommend.ColumnSignal{Name: c.Name, Sample: c.Sample, SuggestedRole: c.SuggestedRole})
		}
		out = append(out, recommend.DocumentSignal{
			DocumentID: d.DocumentID, Filename: d.Filename, Kind: d.Kind,
			RowCount: d.RowCount, Columns: cols, SpecText: d.ExtractedSummary,
		})
	}
	return out
}

// metricDrillDimensions 从引擎候选里抽 dimension 候选，转成度量卡的下钻轴。
func metricDrillDimensions(cands []recommend.Candidate) []MetricDimension {
	dims := []MetricDimension{}
	for _, c := range cands {
		if c.Kind != "dimension" {
			continue
		}
		dims = append(dims, MetricDimension{
			Name: str(c.Payload["name"]),
			Path: str(c.Payload["path"]),
			Kind: str(c.Payload["kind"]),
		})
	}
	return dims
}

// metricCandidateFrom 把引擎 metric 候选适配成 §6 MetricCandidate。
func metricCandidateFrom(c recommend.Candidate, proposalID string) MetricCandidate {
	return MetricCandidate{
		Name:        str(c.Payload["name"]),
		TermType:    "measure",
		Layer:       str(c.Payload["layer"]),
		Confidence:  c.Confidence,
		Aggregation: str(c.Payload["aggregation"]),
		Calc:        str(c.Payload["calculation"]),
		BoundEntity: str(c.Payload["host_entity"]),
		Match:       "resolved_by=" + c.ResolvedBy + " probe=" + c.ProbeID,
		Levels:      []string{},
	}
}

// dimensionCandidateFrom 把引擎 dimension 候选适配成 §6 MetricCandidate（term_type=dimension）。
func dimensionCandidateFrom(c recommend.Candidate) MetricCandidate {
	return MetricCandidate{
		Name:       str(c.Payload["name"]),
		TermType:   "dimension",
		Layer:      "atomic",
		Confidence: c.Confidence,
		GroupField: str(c.Payload["path"]),
		Match:      "resolved_by=" + c.ResolvedBy + " probe=" + c.ProbeID,
		Levels:     []string{},
	}
}

// metricCardPayloadFrom 把引擎 metric 候选适配成 T-016 metric 卡 payload。
func metricCardPayloadFrom(c recommend.Candidate, proposalID string, drillDims []MetricDimension) MetricCardPayload {
	p := MetricCardPayload{
		Name:        str(c.Payload["name"]),
		Layer:       str(c.Payload["layer"]),
		Calculation: str(c.Payload["calculation"]),
		HostEntity:  str(c.Payload["host_entity"]),
		Scope:       firstNonEmptyRaw(str(c.Payload["scope"]), "type"),
		Confidence:  c.Confidence,
		TermType:    "measure",
		ProposalID:  proposalID,
		Dimensions:  drillDims,
	}
	// 来源 + 证据（引擎候选已带）
	if src, ok := c.Payload["source"].(map[string]any); ok {
		p.Source = &MetricSource{Table: str(src["table"]), Rows: str(src["rows"]), Columns: strSlice(src["columns"])}
	}
	for _, e := range c.Evidence {
		p.Evidence = append(p.Evidence, MetricEvidence{Label: e.Label, Ref: e.Ref, Highlight: e.Highlight})
	}
	if p.Evidence == nil {
		p.Evidence = []MetricEvidence{}
	}
	return p
}

// str / strSlice 安全取 map[string]any 字段。
func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func strSlice(v any) []string {
	if ss, ok := v.([]string); ok {
		return ss
	}
	if arr, ok := v.([]any); ok {
		out := make([]string, 0, len(arr))
		for _, e := range arr {
			out = append(out, str(e))
		}
		return out
	}
	return []string{}
}

// newMetricCard 单条指标卡（T-016 §4）。一卡一指标，payload 自带渲染全字段。
// confirm 走提案接口；Web 用 payload.name 填 selected_candidates 实现按条确认。
func newMetricCard(proposalID string, p MetricCardPayload) platformcard.Card {
	confirmKind := platformcard.ActionPrimary
	summary := fmt.Sprintf("%s · over %s · scope=%s", layerLabel(p.Layer), firstNonEmptyRaw(p.HostEntity, "—"), p.Scope)
	if p.Confidence < 0.7 {
		confirmKind = platformcard.ActionWarn // 低置信度：confirm 标 warn（T-016 §8）
		summary = "置信度偏低，建议人工复核 · " + summary
	}

	payload := map[string]any{
		"name":        p.Name,
		"layer":       p.Layer,
		"calculation": p.Calculation,
		"host_entity": p.HostEntity,
		"scope":       p.Scope,
		"confidence":  p.Confidence,
		"term_type":   p.TermType,
		"proposal_id": p.ProposalID,
		"dimensions":  p.Dimensions,
		"evidence":    p.Evidence,
	}
	if p.Source != nil {
		payload["source"] = p.Source
	}

	confirmAPI := "/api/ai-workbench/proposals/" + proposalID + "/confirm"
	return platformcard.Card{
		ID:      "metric:" + slugify(p.Name),
		Type:    platformcard.CardTypeMetric,
		Title:   p.Name,
		Status:  platformcard.CardStatusPending,
		Summary: summary,
		Payload: payload,
		Actions: []platformcard.CardAction{
			{ID: "confirm", Label: "确认写入本体", Kind: confirmKind,
				Target: &platformcard.CardTarget{Method: "POST", API: confirmAPI}, Phase: 1},
			{ID: "edit", Label: "修正口径", Kind: platformcard.ActionDefault, Phase: 1},
			{ID: "dismiss", Label: "排除", Kind: platformcard.ActionWarn, Phase: 1},
		},
		Meta:         newMeta("AI 口径发现", 1),
		SourceModule: "discover-metrics",
		CreatedAt:    nowRFC3339(),
	}
}

// newEmptyMetricCard 未发现可聚合度量时的诚实空卡（仍挂提案，维度可作为术语确认）。
func newEmptyMetricCard(proposalID string, dims []MetricDimension) platformcard.Card {
	return platformcard.Card{
		ID:      "metric:empty:" + proposalID,
		Type:    platformcard.CardTypeMetric,
		Title:   "未发现可聚合度量",
		Status:  platformcard.CardStatusPending,
		Summary: fmt.Sprintf("上传表中没有可作度量基础的列；已识别 %d 个可下钻维度。", len(dims)),
		Payload: map[string]any{
			"name":        "未发现度量",
			"layer":       "atomic",
			"calculation": "",
			"scope":       "type",
			"confidence":  0.0,
			"term_type":   "dimension",
			"proposal_id": proposalID,
			"dimensions":  dims,
			"evidence":    []MetricEvidence{},
		},
		Actions: []platformcard.CardAction{
			{ID: "dismiss", Label: "排除", Kind: platformcard.ActionWarn, Phase: 1},
		},
		Meta:         newMeta("AI 口径发现", 1),
		SourceModule: "discover-metrics",
		CreatedAt:    nowRFC3339(),
	}
}

// layerLabel 四层谱系中文标签（T-016 §3）。
func layerLabel(layer string) string {
	switch layer {
	case "atomic":
		return "原子指标"
	case "aggregation":
		return "聚合指标"
	case "comparison":
		return "对比指标"
	case "inference":
		return "推断指标"
	default:
		return layer
	}
}

// slugify 把指标名转成 id 友好的 slug（保留中文，空白/标点换下划线）。
func slugify(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch {
		case r == ' ' || r == '\t' || r == '/' || r == '·':
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return newWorkbenchID("m")
	}
	return b.String()
}

// --- 共享 helper ---

// containsAny 报告 s 是否含任意一个 sub（用于关键词规则）。
func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// newWorkbenchID 生成带前缀的短 id（无外部依赖，crypto/rand + hex）。
func newWorkbenchID(prefix string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b)
}

// nowRFC3339 当前时间 RFC3339（UTC）。
func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// sortEntitiesByID 按 id 升序排序，保证分页稳定。
func sortEntitiesByID(items []WorkbenchEntity) {
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
}
