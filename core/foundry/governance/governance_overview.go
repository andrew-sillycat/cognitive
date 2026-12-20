package governance

import (
	"context"
	"fmt"
	"time"
)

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
