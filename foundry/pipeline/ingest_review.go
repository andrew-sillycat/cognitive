package pipeline

// 候选评审契约 DTO 自 cognitive/ingest_pipeline_review.go 迁入 foundry/pipeline。
// 这些是 PipelineProductionRun 持久化结构的一部分（ReviewDecisions/ReviewHistory/
// ReviewSource），也是评审/入图投影的传输契约；评审编排逻辑留在 foundry/factingestion。

type PipelineCandidateDecision struct {
	EventID   string `json:"event_id"`
	Verdict   string `json:"verdict"`
	Reason    string `json:"reason,omitempty"`
	DecidedBy string `json:"decided_by"`
	DecidedAt string `json:"decided_at"`
}

// PipelineCandidateDecisionEvent is append-only. ReviewDecisions remains the
// current projection while this event stream explains every re-decision.
type PipelineCandidateDecisionEvent struct {
	EventID         string `json:"event_id"`
	CandidateID     string `json:"candidate_id"`
	PreviousVerdict string `json:"previous_verdict,omitempty"`
	Verdict         string `json:"verdict"`
	Reason          string `json:"reason,omitempty"`
	DecidedBy       string `json:"decided_by"`
	DecidedAt       string `json:"decided_at"`
}

type PipelineCandidateWriteReceipt struct {
	Kind            string `json:"kind"`
	ObjectID        string `json:"object_id,omitempty"`
	RelationID      string `json:"relation_id,omitempty"`
	RunID           string `json:"run_id"`
	CandidateID     string `json:"candidate_id"`
	ReviewEventID   string `json:"review_event_id,omitempty"`
	SelectionDigest string `json:"selection_digest,omitempty"`
	ApprovedBy      string `json:"approved_by"`
	SourceRef       string `json:"source_ref"`
}

type PipelineReviewSource struct {
	GateNodeID       string        `json:"gate_node_id"`
	AcceptedArtifact ArtifactRef   `json:"accepted_artifact"`
	IssueArtifacts   []ArtifactRef `json:"issue_artifacts,omitempty"`
}

type PipelineReviewCandidate struct {
	ID           string                           `json:"id"`
	TargetKind   string                           `json:"target_kind"`
	TargetRef    string                           `json:"target_ref"`
	Properties   map[string]any                   `json:"properties"`
	FromEntityID string                           `json:"from_entity_id,omitempty"`
	ToEntityID   string                           `json:"to_entity_id,omitempty"`
	Confidence   float64                          `json:"confidence"`
	SourceRef    string                           `json:"source_ref"`
	EvidenceSpan string                           `json:"evidence_span,omitempty"`
	QualityIssue string                           `json:"quality_issue,omitempty"`
	Decision     *PipelineCandidateDecision       `json:"decision,omitempty"`
	History      []PipelineCandidateDecisionEvent `json:"history,omitempty"`
	WriteReceipt *PipelineCandidateWriteReceipt   `json:"write_receipt,omitempty"`
}

type PipelineRunReview struct {
	RunID          string                    `json:"run_id"`
	TaskID         string                    `json:"task_id"`
	RequiresReview bool                      `json:"requires_review"`
	ReadyForWrite  bool                      `json:"ready_for_write"`
	Pending        int                       `json:"pending"`
	Confirmed      int                       `json:"confirmed"`
	Rejected       int                       `json:"rejected"`
	QualityIssues  int                       `json:"quality_issues"`
	Items          []PipelineReviewCandidate `json:"items"`
}

type DecidePipelineCandidateRequest struct {
	Verdict string `json:"verdict"`
	Reason  string `json:"reason,omitempty"`
}

type PipelineCandidateDecisionInput struct {
	CandidateID string `json:"candidate_id"`
	Verdict     string `json:"verdict"`
	Reason      string `json:"reason,omitempty"`
}

type DecidePipelineCandidatesRequest struct {
	Decisions []PipelineCandidateDecisionInput `json:"decisions"`
}
