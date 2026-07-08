package cognitive

import (
	"context"
	"fmt"
	"sync"
)

// 知识演进 —— 入图候选人裁（GET pending-stats / GET candidates / POST candidates/{id}/decide）。
//
// 入图候选 = 从文档抽取出的待入图声明（实体/关系/属性/事理），带置信度 + 证据 + 裁决态。
// 边界与红线：
//   - 真实候选应由知识入图抽取管线（T-023/T-032）产出；管线未接前，本服务**播种演示候选**
//     （福田真实样本，标注为 demo），让页面可渲染；接入抽取管线后替换 seed 为真实产出。
//   - 统计从候选集**派生**（不写死）：verdict=confirmed/rejected 各计一档；未裁决按置信度分流——
//     ≥0.9 进 auto_accept（建议自动入图），<0.9 进 pending（待人裁）。四档互斥、和为 total。
//   - decide 记录人工裁决（本轮内存，非持久；随入图管线落库再替换）。

// IntoGraphCandidate 入图候选（多态：字段随 claim_type 取用）。
type IntoGraphCandidate struct {
	ID            string  `json:"id"`
	ClaimType     string  `json:"claim_type"` // entity | relation | attribute | logic
	Name          string  `json:"name,omitempty"`
	TypeLabel     string  `json:"type_label,omitempty"`
	FromLabel     string  `json:"from_label,omitempty"`
	RelationLabel string  `json:"relation_label,omitempty"`
	ToLabel       string  `json:"to_label,omitempty"`
	SubjectLabel  string  `json:"subject_label,omitempty"`
	AttrName      string  `json:"attr_name,omitempty"`
	AttrValue     string  `json:"attr_value,omitempty"`
	SourceRef     string  `json:"source_ref"`
	Confidence    float64 `json:"confidence"`
	EvidenceSpan  string  `json:"evidence_span,omitempty"`
	DetailURL     *string `json:"detail_url"` // null 时显式输出
	Verdict       *string `json:"verdict"`    // confirmed | rejected | null(待裁)
}

// IntoGraphPendingStats 统计面板（四档互斥，和为 total）。
type IntoGraphPendingStats struct {
	Total      int `json:"total"`
	AutoAccept int `json:"auto_accept"` // 未裁决且置信度≥0.9
	Pending    int `json:"pending"`     // 未裁决且置信度<0.9
	Confirmed  int `json:"confirmed"`
	Rejected   int `json:"rejected"`
}

// IntoGraphCandidatesResponse 候选列表。
type IntoGraphCandidatesResponse struct {
	Items []*IntoGraphCandidate `json:"items"`
}

// IntoGraphDecideRequest 裁决请求。
type IntoGraphDecideRequest struct {
	Verdict string `json:"verdict"` // confirmed | rejected（必填）
	Reason  string `json:"reason,omitempty"`
}

// autoAcceptThreshold 建议自动入图的置信度阈值。
const autoAcceptThreshold = 0.9

// KnowledgeEvolutionService 入图候选人裁服务（内存存，演示种子）。
type KnowledgeEvolutionService struct {
	mu     sync.Mutex
	order  []string
	byID   map[string]*IntoGraphCandidate
	reason map[string]string // id → 裁决原因
}

// NewKnowledgeEvolutionService 构造并播种演示候选。
func NewKnowledgeEvolutionService() *KnowledgeEvolutionService {
	s := &KnowledgeEvolutionService{byID: map[string]*IntoGraphCandidate{}, reason: map[string]string{}}
	s.seedDemo()
	return s
}

func strptr(s string) *string { return &s }

// seedDemo 播种福田真实样本候选（demo，待抽取管线接入后替换）。
func (s *KnowledgeEvolutionService) seedDemo() {
	seed := []*IntoGraphCandidate{
		{
			ID: "e1", ClaimType: "entity", Name: "华强北智能硬件创新高地", TypeLabel: "专项/Project",
			SourceRef: "华强北智能硬件创新高地方案.docx", Confidence: 0.93,
			EvidenceSpan: "第2页：\"建设华强北智能硬件创新高地，打造硬件产业化基地\"",
			DetailURL:    strptr("/cognitive/lineage?claim=e1"), Verdict: nil,
		},
		{
			ID: "r1", ClaimType: "relation", FromLabel: "华强北智能硬件创新高地", RelationLabel: "牵头单位", ToLabel: "福田区发改委",
			SourceRef: "华强北智能硬件创新高地方案.docx", Confidence: 0.87,
			EvidenceSpan: "第1页：\"由区发改委牵头推进\"", DetailURL: nil, Verdict: nil,
		},
		{
			ID: "a1", ClaimType: "attribute", SubjectLabel: "聚龙计划", AttrName: "责任单位", AttrValue: "区科创局",
			SourceRef: "聚龙计划招引实施方案.docx", Confidence: 0.91,
			EvidenceSpan: "表格：\"责任单位：区科技创新局\"", DetailURL: nil, Verdict: nil,
		},
		{
			ID: "l1", ClaimType: "logic", Name: "政策更新触发重归类",
			SourceRef: "\"强街放权2.0\"改革方案.docx", Confidence: 0.64,
			EvidenceSpan: "正文：\"政策调整后需动态调整事项归属\"", DetailURL: nil, Verdict: strptr("rejected"),
		},
	}
	for _, c := range seed {
		s.order = append(s.order, c.ID)
		s.byID[c.ID] = c
	}
}

// PendingStats 从候选集派生统计（不写死）。
func (s *KnowledgeEvolutionService) PendingStats(_ context.Context) (*IntoGraphPendingStats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := &IntoGraphPendingStats{}
	for _, id := range s.order {
		c := s.byID[id]
		st.Total++
		switch {
		case c.Verdict != nil && *c.Verdict == "confirmed":
			st.Confirmed++
		case c.Verdict != nil && *c.Verdict == "rejected":
			st.Rejected++
		case c.Confidence >= autoAcceptThreshold:
			st.AutoAccept++
		default:
			st.Pending++
		}
	}
	return st, nil
}

// ListCandidates 返回候选列表（保序）。
func (s *KnowledgeEvolutionService) ListCandidates(_ context.Context) (*IntoGraphCandidatesResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]*IntoGraphCandidate, 0, len(s.order))
	for _, id := range s.order {
		items = append(items, s.byID[id])
	}
	return &IntoGraphCandidatesResponse{Items: items}, nil
}

// Decide 对单条候选裁决（confirmed/rejected），返回更新后的候选。
func (s *KnowledgeEvolutionService) Decide(_ context.Context, id string, req IntoGraphDecideRequest) (*IntoGraphCandidate, error) {
	if req.Verdict != "confirmed" && req.Verdict != "rejected" {
		return nil, fmt.Errorf("knowledge-evolution: invalid verdict %q (want confirmed|rejected)", req.Verdict)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.byID[id]
	if !ok {
		return nil, fmt.Errorf("knowledge-evolution: candidate %q not found", id)
	}
	v := req.Verdict
	c.Verdict = &v
	if req.Reason != "" {
		s.reason[id] = req.Reason
	}
	return c, nil
}
