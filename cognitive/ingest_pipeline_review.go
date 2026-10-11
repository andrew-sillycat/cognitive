package cognitive

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/foundry/pipeline"
)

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
	GateNodeID       string                 `json:"gate_node_id"`
	AcceptedArtifact pipeline.ArtifactRef   `json:"accepted_artifact"`
	IssueArtifacts   []pipeline.ArtifactRef `json:"issue_artifacts,omitempty"`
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

type pipelineReviewRows struct {
	gateNodeID       string
	acceptedArtifact pipeline.ArtifactRef
	issueArtifacts   []pipeline.ArtifactRef
	accepted         []pipeline.Row
	issues           []pipeline.Row
}

func (s *IngestService) WithPipelineArtifactStore(store PipelineRowArtifactStore) *IngestService {
	if store != nil {
		s.artifacts = store
	}
	return s
}

func (s *IngestService) GetPipelineRunReview(ctx context.Context, taskID, runID, tenantID string) (*PipelineRunReview, error) {
	if _, err := s.RequireTaskTenant(ctx, taskID, tenantID); err != nil {
		return nil, err
	}
	run, version, err := s.pipelineRunAndVersion(ctx, taskID, runID, tenantID)
	if err != nil {
		return nil, err
	}
	if !pipelineVersionRequiresReview(version) {
		return &PipelineRunReview{RunID: run.ID, TaskID: taskID, RequiresReview: false, ReadyForWrite: true, Items: []PipelineReviewCandidate{}}, nil
	}
	rows, err := s.loadPipelineReviewRows(ctx, run, version)
	if err != nil {
		return nil, err
	}
	review := buildPipelineRunReview(run, version, rows)
	if err := s.attachPipelineWriteReceipts(ctx, run, version, review); err != nil {
		return nil, err
	}
	return review, nil
}

func (s *IngestService) DecidePipelineRunCandidate(ctx context.Context, taskID, runID, candidateID, tenantID, actor string, request DecidePipelineCandidateRequest) (*PipelineRunReview, error) {
	return s.DecidePipelineRunCandidates(ctx, taskID, runID, tenantID, actor, DecidePipelineCandidatesRequest{Decisions: []PipelineCandidateDecisionInput{{
		CandidateID: candidateID, Verdict: request.Verdict, Reason: request.Reason,
	}}})
}

// DecidePipelineRunCandidates validates the complete decision set before one
// append-only update. This keeps bulk selection usable for report-sized review
// queues and prevents a partially applied batch when one candidate is invalid.
func (s *IngestService) DecidePipelineRunCandidates(ctx context.Context, taskID, runID, tenantID, actor string, request DecidePipelineCandidatesRequest) (*PipelineRunReview, error) {
	if len(request.Decisions) == 0 || len(request.Decisions) > 1000 {
		return nil, &IngestRequestError{Message: "candidate decision batch must contain between 1 and 1000 items"}
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return nil, &IngestRequestError{Message: "candidate decision requires an authenticated user"}
	}
	if _, err := s.RequireTaskTenant(ctx, taskID, tenantID); err != nil {
		return nil, err
	}
	run, version, err := s.pipelineRunAndVersion(ctx, taskID, runID, tenantID)
	if err != nil {
		return nil, err
	}
	if !pipelineVersionRequiresReview(version) {
		return nil, &IngestRequestError{Message: "structured pipeline candidates do not require per-item review"}
	}
	if run.Status != pipeline.ProductionRunAwaitingWriteGrant {
		return nil, &IngestRequestError{Message: "candidate decisions are accepted only while the run awaits write approval"}
	}
	rows, err := s.loadPipelineReviewRows(ctx, run, version)
	if err != nil {
		return nil, err
	}
	acceptedIDs := make(map[string]bool, len(rows.accepted))
	for _, row := range rows.accepted {
		acceptedIDs[candidateIDForReview(row, version)] = true
	}
	seen := make(map[string]bool, len(request.Decisions))
	for index, input := range request.Decisions {
		candidateID := strings.TrimSpace(input.CandidateID)
		if candidateID == "" {
			return nil, &IngestRequestError{Message: fmt.Sprintf("candidate decision %d requires candidate_id", index)}
		}
		if input.Verdict != "confirmed" && input.Verdict != "rejected" {
			return nil, &IngestRequestError{Message: fmt.Sprintf("candidate %q verdict must be confirmed or rejected", candidateID)}
		}
		if seen[candidateID] {
			return nil, &IngestRequestError{Message: fmt.Sprintf("candidate decision %q is duplicated", candidateID)}
		}
		if !acceptedIDs[candidateID] {
			return nil, fmt.Errorf("pipeline review candidate %q not found", candidateID)
		}
		seen[candidateID] = true
	}
	if run.ReviewDecisions == nil {
		run.ReviewDecisions = map[string]PipelineCandidateDecision{}
	}
	now := time.Now().UTC()
	for index, input := range request.Decisions {
		candidateID := strings.TrimSpace(input.CandidateID)
		decidedAt := now.Add(time.Duration(index) * time.Nanosecond)
		previousVerdict := ""
		if previous, ok := run.ReviewDecisions[candidateID]; ok {
			previousVerdict = previous.Verdict
		}
		eventID := fmt.Sprintf("decision-%s-%d", strings.TrimPrefix(candidateID, "candidate-"), decidedAt.UnixNano())
		decision := PipelineCandidateDecision{
			EventID: eventID, Verdict: input.Verdict, Reason: strings.TrimSpace(input.Reason), DecidedBy: actor,
			DecidedAt: decidedAt.Format(time.RFC3339Nano),
		}
		run.ReviewDecisions[candidateID] = decision
		run.ReviewHistory = append(run.ReviewHistory, PipelineCandidateDecisionEvent{
			EventID: eventID, CandidateID: candidateID, PreviousVerdict: previousVerdict,
			Verdict: decision.Verdict, Reason: decision.Reason, DecidedBy: decision.DecidedBy, DecidedAt: decision.DecidedAt,
		})
	}
	run.UpdatedAt = now.Format(time.RFC3339Nano)
	if err := s.runs.SaveProductionRun(ctx, *run); err != nil {
		return nil, err
	}
	return buildPipelineRunReview(run, version, rows), nil
}

func (s *IngestService) preparePipelineReviewSelection(ctx context.Context, run *PipelineProductionRun, version *PipelineVersion) (string, error) {
	if !pipelineVersionRequiresReview(version) {
		return "", nil
	}
	rows, err := s.loadPipelineReviewRows(ctx, run, version)
	if err != nil {
		return "", err
	}
	review := buildPipelineRunReview(run, version, rows)
	if !review.ReadyForWrite {
		return "", &IngestRequestError{Message: fmt.Sprintf("document candidate review is incomplete: %d pending", review.Pending)}
	}
	confirmed := make([]pipeline.Row, 0, review.Confirmed)
	for _, row := range rows.accepted {
		candidateID := candidateIDForReview(row, version)
		row["_candidate_id"] = candidateID
		decision := run.ReviewDecisions[candidateID]
		if decision.Verdict == "confirmed" {
			row["_review_event_id"] = decision.EventID
			row["_reviewed_by"] = decision.DecidedBy
			row["_reviewed_at"] = decision.DecidedAt
			row["_review_verdict"] = decision.Verdict
			confirmed = append(confirmed, row)
		}
	}
	artifact, err := s.artifacts.PutRows(ctx, run.ID, "review", "accepted", "accepted_candidate", confirmed)
	if err != nil {
		return "", fmt.Errorf("persist reviewed candidate selection: %w", err)
	}
	artifact.Metadata = map[string]any{
		"run_id": run.ID, "task_id": run.TaskID, "tenant_id": run.TenantID,
		"source_artifact_digest": rows.acceptedArtifact.Digest, "confirmed": len(confirmed), "rejected": review.Rejected,
	}
	if run.ReviewSource == nil {
		run.ReviewSource = &PipelineReviewSource{
			GateNodeID: rows.gateNodeID, AcceptedArtifact: rows.acceptedArtifact,
			IssueArtifacts: append([]pipeline.ArtifactRef{}, rows.issueArtifacts...),
		}
	}
	if run.Result.Checkpoint.Outputs == nil {
		run.Result.Checkpoint.Outputs = map[string][]pipeline.ArtifactRef{}
	}
	run.Result.Checkpoint.Outputs[rows.gateNodeID+":accepted"] = []pipeline.ArtifactRef{artifact}
	run.Result.Checkpoint.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	return artifact.Digest, nil
}

func (s *IngestService) pipelineRunAndVersion(ctx context.Context, taskID, runID, tenantID string) (*PipelineProductionRun, *PipelineVersion, error) {
	run, err := s.GetPipelineProductionRun(ctx, runID)
	if err != nil {
		return nil, nil, err
	}
	if run.TaskID != taskID || run.TenantID != strings.TrimSpace(tenantID) {
		return nil, nil, fmt.Errorf("pipeline production run %q not found for task %q", runID, taskID)
	}
	version, err := s.versions.GetVersion(ctx, taskID, run.Revision)
	if err != nil {
		return nil, nil, err
	}
	if version == nil || version.Digest != run.VersionDigest {
		return nil, nil, fmt.Errorf("pipeline version for run %q is unavailable or changed", runID)
	}
	return run, version, nil
}

func (s *IngestService) loadPipelineReviewRows(ctx context.Context, run *PipelineProductionRun, version *PipelineVersion) (*pipelineReviewRows, error) {
	if s.artifacts == nil {
		return nil, fmt.Errorf("pipeline candidate review artifact store is not configured")
	}
	gateNodeID := ""
	for _, node := range version.Definition.Spec.Nodes {
		if node.OperatorRef == "quality.gate@1" {
			gateNodeID = node.ID
			break
		}
	}
	if gateNodeID == "" {
		return nil, fmt.Errorf("pipeline candidate review requires quality.gate@1")
	}
	acceptedRefs := run.Result.Checkpoint.Outputs[gateNodeID+":accepted"]
	issueRefs := run.Result.Checkpoint.Outputs[gateNodeID+":issues"]
	if run.ReviewSource != nil {
		gateNodeID = run.ReviewSource.GateNodeID
		acceptedRefs = []pipeline.ArtifactRef{run.ReviewSource.AcceptedArtifact}
		issueRefs = append([]pipeline.ArtifactRef{}, run.ReviewSource.IssueArtifacts...)
	}
	if len(acceptedRefs) != 1 {
		return nil, fmt.Errorf("pipeline review expected one accepted artifact, got %d", len(acceptedRefs))
	}
	accepted, err := s.artifacts.GetRows(ctx, acceptedRefs[0])
	if err != nil {
		return nil, fmt.Errorf("read accepted candidate artifact: %w", err)
	}
	issues := []pipeline.Row{}
	if len(issueRefs) == 1 {
		issues, err = s.artifacts.GetRows(ctx, issueRefs[0])
		if err != nil {
			return nil, fmt.Errorf("read candidate issue artifact: %w", err)
		}
	}
	return &pipelineReviewRows{gateNodeID: gateNodeID, acceptedArtifact: acceptedRefs[0], issueArtifacts: issueRefs, accepted: accepted, issues: issues}, nil
}

func buildPipelineRunReview(run *PipelineProductionRun, version *PipelineVersion, rows *pipelineReviewRows) *PipelineRunReview {
	review := &PipelineRunReview{
		RunID: run.ID, TaskID: run.TaskID, RequiresReview: true, Items: make([]PipelineReviewCandidate, 0, len(rows.accepted)+len(rows.issues)),
	}
	for _, row := range rows.accepted {
		candidate := projectPipelineReviewCandidate(row, version, "")
		for _, event := range run.ReviewHistory {
			if event.CandidateID == candidate.ID {
				candidate.History = append(candidate.History, event)
			}
		}
		if decision, ok := run.ReviewDecisions[candidate.ID]; ok {
			copyOfDecision := decision
			candidate.Decision = &copyOfDecision
			if decision.Verdict == "confirmed" {
				review.Confirmed++
			} else {
				review.Rejected++
			}
		} else {
			review.Pending++
		}
		review.Items = append(review.Items, candidate)
	}
	for _, row := range rows.issues {
		review.Items = append(review.Items, projectPipelineReviewCandidate(row, version, strings.TrimSpace(fmt.Sprint(row["_quality_issue"]))))
		review.QualityIssues++
	}
	review.ReadyForWrite = review.Pending == 0
	sort.SliceStable(review.Items, func(i, j int) bool {
		return review.Items[i].QualityIssue == "" && review.Items[j].QualityIssue != ""
	})
	return review
}

func (s *IngestService) attachPipelineWriteReceipts(ctx context.Context, run *PipelineProductionRun, version *PipelineVersion, review *PipelineRunReview) error {
	if s.artifacts == nil || review == nil {
		return nil
	}
	sinkNodeID := ""
	for _, node := range version.Definition.Spec.Nodes {
		if node.OperatorRef == "sink.graph-upsert@1" {
			sinkNodeID = node.ID
			break
		}
	}
	if sinkNodeID == "" {
		return nil
	}
	refs := run.Result.Checkpoint.Outputs[sinkNodeID+":receipt"]
	if len(refs) == 0 {
		return nil
	}
	if len(refs) != 1 {
		return fmt.Errorf("pipeline review expected one graph write receipt artifact, got %d", len(refs))
	}
	rows, err := s.artifacts.GetRows(ctx, refs[0])
	if err != nil {
		return fmt.Errorf("read graph write receipt artifact: %w", err)
	}
	byCandidate := make(map[string]*PipelineCandidateWriteReceipt, len(rows))
	for _, row := range rows {
		candidateID := cleanPipelineReviewValue(row["candidate_id"])
		if candidateID == "" {
			continue
		}
		kind := "entity"
		if cleanPipelineReviewValue(row["relation_id"]) != "" {
			kind = "relation"
		}
		byCandidate[candidateID] = &PipelineCandidateWriteReceipt{
			Kind: kind, ObjectID: cleanPipelineReviewValue(row["object_id"]), RelationID: cleanPipelineReviewValue(row["relation_id"]),
			RunID: cleanPipelineReviewValue(row["run_id"]), CandidateID: candidateID,
			ReviewEventID: cleanPipelineReviewValue(row["review_event_id"]), SelectionDigest: cleanPipelineReviewValue(row["selection_digest"]),
			ApprovedBy: cleanPipelineReviewValue(row["approved_by"]), SourceRef: cleanPipelineReviewValue(row["source_ref"]),
		}
	}
	for index := range review.Items {
		if receipt := byCandidate[review.Items[index].ID]; receipt != nil {
			review.Items[index].WriteReceipt = receipt
		}
	}
	return nil
}

func projectPipelineReviewCandidate(row pipeline.Row, version *PipelineVersion, qualityIssue string) PipelineReviewCandidate {
	confidence, _ := pipelineConfigFloatValue(row["_confidence"])
	targetKind, targetRef := pipelineReviewCandidateTarget(row, version)
	return PipelineReviewCandidate{
		ID: candidateIDForReview(row, version), TargetKind: targetKind, TargetRef: targetRef,
		Properties: pipelineCandidateProperties(row), FromEntityID: cleanPipelineReviewValue(row["_from_entity_id"]),
		ToEntityID: cleanPipelineReviewValue(row["_to_entity_id"]), Confidence: confidence,
		SourceRef: pipelineCandidateSourceID(row), EvidenceSpan: cleanPipelineReviewValue(row["_evidence_excerpt"]), QualityIssue: qualityIssue,
	}
}

func candidateIDForReview(row pipeline.Row, version *PipelineVersion) string {
	if id := cleanPipelineReviewValue(row["_candidate_id"]); id != "" {
		return id
	}
	targetKind, targetRef := pipelineReviewCandidateTarget(row, version)
	return pipelineCandidateID(row, targetKind, targetRef)
}

func pipelineReviewCandidateTarget(row pipeline.Row, version *PipelineVersion) (string, string) {
	kind := cleanPipelineReviewValue(row["_candidate_kind"])
	ref := cleanPipelineReviewValue(row["_target_ref"])
	if version != nil && (kind == "" || ref == "") {
		kind = version.Definition.Spec.Target.Kind
		ref = version.Definition.Spec.Target.Ref
	}
	return kind, strings.TrimPrefix(ref, kind+"://")
}

func pipelineVersionRequiresReview(version *PipelineVersion) bool {
	return version != nil && version.Definition.Spec.Profile == "document"
}

func cleanPipelineReviewValue(value any) string {
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "<nil>" {
		return ""
	}
	return text
}

func pipelineConfigFloatValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	default:
		return 0, false
	}
}
