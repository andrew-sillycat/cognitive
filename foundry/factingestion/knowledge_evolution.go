package factingestion

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"dintal.io/harvest/foundry/pipeline"
)

// KnowledgeEvolution is a tenant-scoped projection over persisted document
// Pipeline runs. It does not own a second candidate store: decisions are written
// back to pipeline.PipelineProductionRun so the global queue and run write gate always
// observe the same state.
type knowledgeEvolutionReviewSource interface {
	ListTasks(ctx context.Context, tenantID string) ([]*IngestTask, error)
	ListPipelineProductionRuns(ctx context.Context, taskID string) ([]pipeline.PipelineProductionRun, error)
	GetPipelineRunReview(ctx context.Context, taskID, runID, tenantID string) (*pipeline.PipelineRunReview, error)
	DecidePipelineRunCandidate(ctx context.Context, taskID, runID, candidateID, tenantID, actor string, request pipeline.DecidePipelineCandidateRequest) (*pipeline.PipelineRunReview, error)
}

// KnowledgeEvolutionReviewSource 是 KnowledgeEvolutionService 的评审源依赖注入边界。
// 导出别名供 cognitive 兼容层的单行委托引用（实现本体 knowledgeEvolutionReviewSource
// 保持未导出）；IngestService 结构满足该接口。
type KnowledgeEvolutionReviewSource = knowledgeEvolutionReviewSource

type IntoGraphCandidate struct {
	ID            string  `json:"id"`
	TaskID        string  `json:"task_id"`
	RunID         string  `json:"run_id"`
	CandidateID   string  `json:"candidate_id"`
	ClaimType     string  `json:"claim_type"` // entity | relation
	Name          string  `json:"name,omitempty"`
	TypeLabel     string  `json:"type_label,omitempty"`
	FromLabel     string  `json:"from_label,omitempty"`
	RelationLabel string  `json:"relation_label,omitempty"`
	ToLabel       string  `json:"to_label,omitempty"`
	SourceRef     string  `json:"source_ref"`
	Confidence    float64 `json:"confidence"`
	EvidenceSpan  string  `json:"evidence_span,omitempty"`
	QualityIssue  string  `json:"quality_issue,omitempty"`
	DetailURL     *string `json:"detail_url"`
	Verdict       *string `json:"verdict"` // confirmed | rejected | null
}

type IntoGraphPendingStats struct {
	Total      int `json:"total"`
	AutoAccept int `json:"auto_accept"` // 保留前端兼容；正式管线不自动裁决，恒为 0
	Pending    int `json:"pending"`
	Confirmed  int `json:"confirmed"`
	Rejected   int `json:"rejected"`
}

type IntoGraphCandidatesResponse struct {
	Items []*IntoGraphCandidate `json:"items"`
}

type IntoGraphDecideRequest struct {
	Verdict string `json:"verdict"`
	Reason  string `json:"reason,omitempty"`
}

type KnowledgeEvolutionService struct {
	source knowledgeEvolutionReviewSource
}

func NewKnowledgeEvolutionService(source knowledgeEvolutionReviewSource) *KnowledgeEvolutionService {
	return &KnowledgeEvolutionService{source: source}
}

func (s *KnowledgeEvolutionService) PendingStats(ctx context.Context, tenantID string) (*IntoGraphPendingStats, error) {
	candidates, err := s.ListCandidates(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	stats := &IntoGraphPendingStats{Total: len(candidates.Items)}
	for _, candidate := range candidates.Items {
		switch {
		case candidate.Verdict == nil:
			stats.Pending++
		case *candidate.Verdict == "confirmed":
			stats.Confirmed++
		default:
			stats.Rejected++
		}
	}
	return stats, nil
}

func (s *KnowledgeEvolutionService) ListCandidates(ctx context.Context, tenantID string) (*IntoGraphCandidatesResponse, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, &IngestRequestError{Message: "knowledge evolution requires organization identity"}
	}
	if s == nil || s.source == nil {
		return nil, fmt.Errorf("knowledge evolution review source is not configured")
	}
	tasks, err := s.source.ListTasks(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	items := make([]*IntoGraphCandidate, 0)
	for _, task := range tasks {
		runs, err := s.source.ListPipelineProductionRuns(ctx, task.ID)
		if err != nil {
			return nil, err
		}
		for _, run := range runs {
			if run.Status != "awaiting_write_grant" && run.Status != "succeeded" {
				continue
			}
			review, err := s.source.GetPipelineRunReview(ctx, task.ID, run.ID, tenantID)
			if err != nil {
				return nil, err
			}
			if !review.RequiresReview {
				continue
			}
			for _, candidate := range review.Items {
				items = append(items, projectEvolutionCandidate(task.ID, run.ID, candidate))
			}
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Verdict == nil && items[j].Verdict != nil {
			return true
		}
		if items[i].Verdict != nil && items[j].Verdict == nil {
			return false
		}
		return items[i].ID < items[j].ID
	})
	return &IntoGraphCandidatesResponse{Items: items}, nil
}

func (s *KnowledgeEvolutionService) Decide(ctx context.Context, tenantID, actor, id string, request IntoGraphDecideRequest) (*IntoGraphCandidate, error) {
	if request.Verdict != "confirmed" && request.Verdict != "rejected" {
		return nil, &IngestRequestError{Message: "knowledge evolution verdict must be confirmed or rejected"}
	}
	runID, candidateID, ok := splitEvolutionCandidateID(id)
	if !ok {
		return nil, fmt.Errorf("knowledge-evolution: candidate %q not found", id)
	}
	items, err := s.ListCandidates(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var current *IntoGraphCandidate
	for _, candidate := range items.Items {
		if candidate.RunID == runID && candidate.CandidateID == candidateID {
			current = candidate
			break
		}
	}
	if current == nil || current.QualityIssue != "" {
		return nil, fmt.Errorf("knowledge-evolution: candidate %q not found", id)
	}
	review, err := s.source.DecidePipelineRunCandidate(ctx, current.TaskID, runID, candidateID, tenantID, actor, pipeline.DecidePipelineCandidateRequest{Verdict: request.Verdict, Reason: request.Reason})
	if err != nil {
		return nil, err
	}
	for _, candidate := range review.Items {
		if candidate.ID == candidateID {
			return projectEvolutionCandidate(current.TaskID, runID, candidate), nil
		}
	}
	return nil, fmt.Errorf("knowledge-evolution: candidate %q disappeared after decision", id)
}

func projectEvolutionCandidate(taskID, runID string, candidate pipeline.PipelineReviewCandidate) *IntoGraphCandidate {
	verdict := (*string)(nil)
	if candidate.Decision != nil {
		value := candidate.Decision.Verdict
		verdict = &value
	} else if candidate.QualityIssue != "" {
		value := "rejected"
		verdict = &value
	}
	name := firstReviewProperty(candidate.Properties, "name", "title", "code", "id")
	if name == "" {
		name = candidate.TargetRef
	}
	detailURL := fmt.Sprintf("/cognitive/graph-formation/%s?tab=production&run=%s&candidate=%s", taskID, runID, candidate.ID)
	return &IntoGraphCandidate{
		ID: evolutionCandidateID(runID, candidate.ID), TaskID: taskID, RunID: runID, CandidateID: candidate.ID,
		ClaimType: candidate.TargetKind, Name: name, TypeLabel: candidate.TargetRef,
		FromLabel: candidate.FromEntityID, RelationLabel: candidate.TargetRef, ToLabel: candidate.ToEntityID,
		SourceRef: candidate.SourceRef, Confidence: candidate.Confidence, EvidenceSpan: candidate.EvidenceSpan,
		QualityIssue: candidate.QualityIssue, DetailURL: &detailURL, Verdict: verdict,
	}
}

func firstReviewProperty(properties map[string]any, keys ...string) string {
	for _, key := range keys {
		value := strings.TrimSpace(fmt.Sprint(properties[key]))
		if value != "" && value != "<nil>" {
			return value
		}
	}
	return ""
}

func evolutionCandidateID(runID, candidateID string) string { return runID + "~" + candidateID }

func splitEvolutionCandidateID(id string) (string, string, bool) {
	parts := strings.SplitN(id, "~", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}
