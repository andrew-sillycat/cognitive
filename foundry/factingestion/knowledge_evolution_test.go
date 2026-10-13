package factingestion

import (
	"context"
	"fmt"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
)

type knowledgeEvolutionSourceStub struct {
	tasks     map[string][]*IngestTask
	runs      map[string][]pipeline.PipelineProductionRun
	reviews   map[string]*pipeline.PipelineRunReview
	decisions int
}

func (s *knowledgeEvolutionSourceStub) ListTasks(_ context.Context, tenantID string) ([]*IngestTask, error) {
	return s.tasks[tenantID], nil
}

func (s *knowledgeEvolutionSourceStub) ListPipelineProductionRuns(_ context.Context, taskID string) ([]pipeline.PipelineProductionRun, error) {
	return s.runs[taskID], nil
}

func (s *knowledgeEvolutionSourceStub) GetPipelineRunReview(_ context.Context, taskID, runID, tenantID string) (*pipeline.PipelineRunReview, error) {
	review := s.reviews[runID]
	if review == nil || review.TaskID != taskID || tenantID != "tenant-a" {
		return nil, fmt.Errorf("review not found")
	}
	return review, nil
}

func (s *knowledgeEvolutionSourceStub) DecidePipelineRunCandidate(_ context.Context, taskID, runID, candidateID, tenantID, actor string, request pipeline.DecidePipelineCandidateRequest) (*pipeline.PipelineRunReview, error) {
	review, err := s.GetPipelineRunReview(context.Background(), taskID, runID, tenantID)
	if err != nil || actor == "" {
		return nil, fmt.Errorf("decision denied")
	}
	for index := range review.Items {
		if review.Items[index].ID != candidateID {
			continue
		}
		review.Items[index].Decision = &pipeline.PipelineCandidateDecision{Verdict: request.Verdict, Reason: request.Reason, DecidedBy: actor, DecidedAt: "2026-07-19T08:00:00Z"}
		review.Pending--
		if request.Verdict == "confirmed" {
			review.Confirmed++
		} else {
			review.Rejected++
		}
		review.ReadyForWrite = review.Pending == 0
		s.decisions++
		return review, nil
	}
	return nil, fmt.Errorf("candidate not found")
}

func newKnowledgeEvolutionSourceStub() *knowledgeEvolutionSourceStub {
	confirmed := &pipeline.PipelineCandidateDecision{Verdict: "confirmed", DecidedBy: "reviewer", DecidedAt: "2026-07-19T07:00:00Z"}
	return &knowledgeEvolutionSourceStub{
		tasks: map[string][]*IngestTask{"tenant-a": {{ID: "task-1", TenantID: "tenant-a"}}},
		runs:  map[string][]pipeline.PipelineProductionRun{"task-1": {{ID: "run-1", TaskID: "task-1", TenantID: "tenant-a", Status: "awaiting_write_grant"}}},
		reviews: map[string]*pipeline.PipelineRunReview{"run-1": {
			RunID: "run-1", TaskID: "task-1", RequiresReview: true, Pending: 1, Confirmed: 1, QualityIssues: 1,
			Items: []pipeline.PipelineReviewCandidate{
				{ID: "candidate-entity", TargetKind: "entity", TargetRef: "Finding", Properties: map[string]any{"code": "F-01", "name": "增长结论"}, Confidence: .88, SourceRef: "/report.docx#chunk=1", EvidenceSpan: "指标保持增长"},
				{ID: "candidate-relation", TargetKind: "relation", TargetRef: "supports", FromEntityID: "finding-1", ToEntityID: "indicator-1", Confidence: .93, SourceRef: "/report.docx#chunk=2", Decision: confirmed},
				{ID: "candidate-issue", TargetKind: "entity", TargetRef: "Finding", Properties: map[string]any{"name": "无编码"}, SourceRef: "/report.docx#chunk=3", QualityIssue: "identity field code is required"},
			},
		}},
	}
}

func TestKnowledgeEvolutionProjectsPersistedPipelineReviews(t *testing.T) {
	source := newKnowledgeEvolutionSourceStub()
	service := NewKnowledgeEvolutionService(source)
	response, err := service.ListCandidates(context.Background(), "tenant-a")
	if err != nil || len(response.Items) != 3 {
		t.Fatalf("list real review candidates: response=%#v err=%v", response, err)
	}
	byCandidate := map[string]*IntoGraphCandidate{}
	for _, candidate := range response.Items {
		byCandidate[candidate.CandidateID] = candidate
	}
	if byCandidate["candidate-entity"].Name != "增长结论" || byCandidate["candidate-entity"].Verdict != nil {
		t.Fatalf("entity candidate projection mismatch: %#v", byCandidate["candidate-entity"])
	}
	if byCandidate["candidate-relation"].ClaimType != "relation" || byCandidate["candidate-relation"].Verdict == nil || *byCandidate["candidate-relation"].Verdict != "confirmed" {
		t.Fatalf("relation decision projection mismatch: %#v", byCandidate["candidate-relation"])
	}
	if byCandidate["candidate-issue"].QualityIssue == "" || byCandidate["candidate-issue"].Verdict == nil || *byCandidate["candidate-issue"].Verdict != "rejected" {
		t.Fatalf("quality issue projection mismatch: %#v", byCandidate["candidate-issue"])
	}
	stats, err := service.PendingStats(context.Background(), "tenant-a")
	if err != nil || stats.Total != 3 || stats.Pending != 1 || stats.Confirmed != 1 || stats.Rejected != 1 || stats.AutoAccept != 0 {
		t.Fatalf("derived stats mismatch: stats=%#v err=%v", stats, err)
	}
	empty, err := service.ListCandidates(context.Background(), "tenant-b")
	if err != nil || len(empty.Items) != 0 {
		t.Fatalf("tenant review candidates leaked: response=%#v err=%v", empty, err)
	}
}

func TestKnowledgeEvolutionDecisionWritesBackToPipelineRun(t *testing.T) {
	source := newKnowledgeEvolutionSourceStub()
	service := NewKnowledgeEvolutionService(source)
	id := evolutionCandidateID("run-1", "candidate-entity")
	candidate, err := service.Decide(context.Background(), "tenant-a", "reviewer-a", id, IntoGraphDecideRequest{Verdict: "confirmed", Reason: "证据充分"})
	if err != nil || candidate.Verdict == nil || *candidate.Verdict != "confirmed" || source.decisions != 1 {
		t.Fatalf("pipeline-backed decision failed: candidate=%#v decisions=%d err=%v", candidate, source.decisions, err)
	}
	stats, _ := service.PendingStats(context.Background(), "tenant-a")
	if stats.Pending != 0 || stats.Confirmed != 2 {
		t.Fatalf("decision did not update shared run projection: %#v", stats)
	}
	if _, err := service.Decide(context.Background(), "tenant-a", "reviewer-a", "missing", IntoGraphDecideRequest{Verdict: "confirmed"}); err == nil {
		t.Fatal("unknown candidate must fail")
	}
	issueID := evolutionCandidateID("run-1", "candidate-issue")
	if _, err := service.Decide(context.Background(), "tenant-a", "reviewer-a", issueID, IntoGraphDecideRequest{Verdict: "confirmed"}); err == nil {
		t.Fatal("quality-isolated candidate must not be manually confirmed")
	}
}
