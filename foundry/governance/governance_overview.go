package governance

import (
	"context"
	"fmt"
	"time"
)

// 元数据治理 —— 指标发现/决策 + 总览日报/修正回流（governance 路径）。
//
// 边界与红线：
//   - discover-metrics：治理路径不自建 AI 指标发现，真实发现在 AI 熔炉坊 session 路径
//     （/api/ai-workbench/sessions/{id}/discover-metrics）。此处返回诚实空态，不伪造候选。
//   - confirm/reject：记录人工对指标候选的决策（本轮内存存，非持久；真正入库随指标平台落地）。
//   - classify-report：分类日报管线未接入 → 返回零统计 + gap 标记（不伪造），
//     confirmed/rejected 反映本会话已做的决策数（真实）。
//   - fix：收下人工纠正请求存起来，回 accepted（回流管线未接入前不落库）。

// --- 指标发现（stub，真实发现在熔炉坊）---

// GovernanceMetricCandidate 指标候选（对齐前端 AiForgeMetricCandidate 关键字段）。
type GovernanceMetricCandidate struct {
	Name        string  `json:"name"`
	TermType    string  `json:"term_type"`
	Layer       string  `json:"layer"`
	Confidence  float64 `json:"confidence"`
	Calc        string  `json:"calc,omitempty"`
	BoundEntity string  `json:"bound_entity,omitempty"`
}

// GovernanceDiscoverMetricsResponse 指标发现响应（对齐前端 AiForgeDiscoverMetricsResponse）。
type GovernanceDiscoverMetricsResponse struct {
	Candidates []GovernanceMetricCandidate `json:"candidates"`
	ProposalID string                      `json:"proposal_id"`
}

// DiscoverMetrics 治理路径的指标发现：诚实空态（真实发现走熔炉坊 session 路径）。
func (s *GovernanceProjectionService) DiscoverMetrics(_ context.Context, _ string) (*GovernanceDiscoverMetricsResponse, error) {
	return &GovernanceDiscoverMetricsResponse{Candidates: []GovernanceMetricCandidate{}, ProposalID: ""}, nil
}

// --- 指标确认/驳回 ---

// GovernanceMetricDecisionResponse 指标决策结果。
type GovernanceMetricDecisionResponse struct {
	EntityID string `json:"entity_id"`
	MetricID string `json:"metric_id"`
	Decision string `json:"decision"` // confirm | reject
	Status   string `json:"status"`   // confirmed | rejected
}

// DecideMetric 记录对某指标候选的人工决策（confirm/reject）。
func (s *GovernanceProjectionService) DecideMetric(_ context.Context, entityID, metricID, decision string) (*GovernanceMetricDecisionResponse, error) {
	if entityID == "" || metricID == "" {
		return nil, fmt.Errorf("governance: entity_id and metric_id are required")
	}
	status := ""
	switch decision {
	case "confirm":
		status = "confirmed"
	case "reject":
		status = "rejected"
	default:
		return nil, fmt.Errorf("governance: invalid decision %q (want confirm|reject)", decision)
	}
	s.mu.Lock()
	if s.metricDecisions == nil {
		s.metricDecisions = map[string]string{}
	}
	s.metricDecisions[entityID+"/"+metricID] = decision
	s.mu.Unlock()
	return &GovernanceMetricDecisionResponse{EntityID: entityID, MetricID: metricID, Decision: decision, Status: status}, nil
}

// --- 总览日报 ---

// GovernanceClassifyStats 分类统计（对齐前端总览四个统计框）。
type GovernanceClassifyStats struct {
	Total          int `json:"total"`
	AutoClassified int `json:"auto_classified"`
	Pending        int `json:"pending"`
	Confirmed      int `json:"confirmed"`
	Rejected       int `json:"rejected"`
}

// GovernanceGap 空态/未就绪标记（诚实呈现，不伪造）。
type GovernanceGap struct {
	Ready  bool   `json:"ready"`
	Reason string `json:"reason"`
}

// GovernanceClassifyReportResponse 总览日报（统计 + 库表卡片 + 文件源卡片）。
type GovernanceClassifyReportResponse struct {
	RunID            string                   `json:"run_id,omitempty"`
	Algorithm        string                   `json:"algorithm,omitempty"`
	AlgorithmVersion string                   `json:"algorithm_version,omitempty"`
	CompletedAt      *time.Time               `json:"completed_at,omitempty"`
	Stats            GovernanceClassifyStats  `json:"stats"`
	TableCards       []GovernanceClassifyCard `json:"table_cards"`
	FileCards        []GovernanceClassifyCard `json:"file_cards"`
	Gap              *GovernanceGap           `json:"gap,omitempty"`
}

// GovernanceClassifyCard is one source object and its reproducible evidence.
type GovernanceClassifyCard struct {
	ID             string   `json:"id"`
	SourceID       string   `json:"source_id"`
	Src            string   `json:"src"`
	SrcType        string   `json:"src_type"`
	Name           string   `json:"name"`
	Classification string   `json:"classification"`
	Confidence     float64  `json:"confidence"`
	Status         string   `json:"status"`
	Method         string   `json:"method"`
	Evidence       []string `json:"evidence"`
	Reason         string   `json:"reason,omitempty"`
}

// ClassifyReport returns the latest durable completed run plus decisions.
func (s *GovernanceProjectionService) ClassifyReport(ctx context.Context) (*GovernanceClassifyReportResponse, error) {
	return s.latestClassificationReport(ctx)
}

// --- 问答修正回流 ---

// GovernanceFixRequest 人工纠正分类请求（对齐前端修正弹窗）。
type GovernanceFixRequest struct {
	Reason               string `json:"reason"`                // boundary | sample | missing | taxonomy
	OtherDescription     string `json:"other_description"`     // 自由文本
	TargetClassification string `json:"target_classification"` // 目标分类
}

// GovernanceFixResponse 修正回流受理结果。
type GovernanceFixResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"` // accepted
}

type governanceFixRecord struct {
	ID  string
	Req GovernanceFixRequest
	At  time.Time
}

// SubmitFix 收下人工纠正请求（回流管线未接入前存内存、回 accepted，不静默丢弃）。
func (s *GovernanceProjectionService) SubmitFix(_ context.Context, req GovernanceFixRequest) (*GovernanceFixResponse, error) {
	if req.Reason == "" && req.OtherDescription == "" && req.TargetClassification == "" {
		return nil, fmt.Errorf("governance: empty fix request")
	}
	id := fmt.Sprintf("fix-%d", time.Now().UnixNano())
	s.mu.Lock()
	s.fixes = append(s.fixes, governanceFixRecord{ID: id, Req: req, At: time.Now()})
	s.mu.Unlock()
	return &GovernanceFixResponse{ID: id, Status: "accepted"}, nil
}
