package factingestion

import (
	"context"

	"dintal.io/harvest/foundry/supplyruntime"
)

type EvaluationConclusion string

const (
	EvaluationConclusionVerified  EvaluationConclusion = "verified"
	EvaluationConclusionRejected  EvaluationConclusion = "rejected"
	EvaluationConclusionUncertain EvaluationConclusion = "uncertain"
)

type EvaluationRequest struct {
	HandoffID string
	RunID     string
	TaskID    string
	Candidate supplyruntime.HandoffCandidate
}

type EvaluationResult struct {
	CandidateID string
	Status      string
	Dimension   string
	Conclusion  EvaluationConclusion
	Confidence  float64
	Reason      string
	Trace       map[string]string
}

type EvaluationSkillRunner interface {
	Evaluate(ctx context.Context, req EvaluationRequest) (EvaluationResult, error)
}

type NoopEvaluationSkillRunner struct{}

func (NoopEvaluationSkillRunner) Evaluate(_ context.Context, req EvaluationRequest) (EvaluationResult, error) {
	return EvaluationResult{CandidateID: candidateID(req.Candidate), Status: "skipped", Conclusion: EvaluationConclusionUncertain, Reason: "evaluation skill not configured"}, nil
}
