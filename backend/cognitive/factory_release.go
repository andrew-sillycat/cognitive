package cognitive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// FactoryReleaseRequest is the small control-plane contract used by the
// CognitiveFactory UI.  The draft itself stays in workspace cognition so the
// release operation is repeatable and auditable.
type FactoryReleaseRequest struct {
	Environment string `json:"environment"`
	Revision    string `json:"revision"`
	Actor       string `json:"actor"`
}

type FactoryDeploymentRequest struct {
	ReleaseID   string `json:"release_id"`
	Environment string `json:"environment"`
	Actor       string `json:"actor"`
}

type FactoryDeploymentResponse struct {
	WorkspaceID         string `json:"workspace_id"`
	ReleaseID           string `json:"release_id"`
	Environment         string `json:"environment"`
	ManifestEnvironment string `json:"manifest_environment"`
	Status              string `json:"status"`
	DeployedAt          string `json:"deployed_at"`
}

type FactoryRollbackRequest struct {
	ReleaseID   string `json:"release_id"`
	Environment string `json:"environment"`
	Actor       string `json:"actor,omitempty"`
}

type FactoryRollbackResponse struct {
	WorkspaceID       string `json:"workspace_id"`
	Environment       string `json:"environment"`
	PreviousReleaseID string `json:"previous_release_id,omitempty"`
	ReleaseID         string `json:"release_id"`
	Status            string `json:"status"`
	RolledBackAt      string `json:"rolled_back_at"`
}

type FactoryRuntimeBinding struct {
	ReleaseID   string `json:"release_id"`
	Environment string `json:"environment"`
	PackID      string `json:"pack_id,omitempty"`
	PackVersion string `json:"pack_version,omitempty"`
}

type FactoryReleaseResponse struct {
	ReleaseID           string                `json:"release_id"`
	WorkspaceID         string                `json:"workspace_id"`
	Environment         string                `json:"environment"`
	Revision            string                `json:"revision"`
	Digest              string                `json:"digest"`
	CandidateCount      int                   `json:"candidate_count"`
	PublishedAt         string                `json:"published_at"`
	ReviewRevision      string                `json:"review_revision,omitempty"`
	ReviewDigest        string                `json:"review_digest,omitempty"`
	ValidationRevision  string                `json:"validation_revision,omitempty"`
	RuntimeBinding      FactoryRuntimeBinding `json:"runtime_binding"`
	RepositoryCommit    string                `json:"repository_commit,omitempty"`
	RepositoryPath      string                `json:"repository_path,omitempty"`
	Owner               string                `json:"owner,omitempty"`
	AcceptanceCriteria  []string              `json:"acceptance_criteria,omitempty"`
	BuilderInvocationID string                `json:"builder_invocation_id,omitempty"`
}

// FactoryReleaseRecord is the read model used by the runtime center. It is
// derived from immutable release manifests; it is never a second source of
// truth for a release.
type FactoryReleaseRecord struct {
	ReleaseID           string                `json:"release_id"`
	WorkspaceID         string                `json:"workspace_id"`
	WorkspaceName       string                `json:"workspace_name"`
	Environment         string                `json:"environment"`
	Revision            string                `json:"revision"`
	Digest              string                `json:"digest"`
	CandidateCount      int                   `json:"candidate_count"`
	PublishedAt         string                `json:"published_at"`
	ReviewRevision      string                `json:"review_revision,omitempty"`
	ReviewDigest        string                `json:"review_digest,omitempty"`
	ValidationRevision  string                `json:"validation_revision,omitempty"`
	RepositoryCommit    string                `json:"repository_commit,omitempty"`
	RuntimeBinding      FactoryRuntimeBinding `json:"runtime_binding"`
	Owner               string                `json:"owner,omitempty"`
	AcceptanceCriteria  []string              `json:"acceptance_criteria,omitempty"`
	BuilderInvocationID string                `json:"builder_invocation_id,omitempty"`
}

// FactoryDeploymentRecord is the runtime-center read model. It is projected
// from the deployment cognition written by Deploy; the release manifest stays
// immutable and remains the source of truth for the release itself.
type FactoryDeploymentRecord struct {
	WorkspaceID         string `json:"workspace_id"`
	WorkspaceName       string `json:"workspace_name"`
	ReleaseID           string `json:"release_id"`
	Environment         string `json:"environment"`
	ManifestEnvironment string `json:"manifest_environment"`
	Status              string `json:"status"`
	Actor               string `json:"actor,omitempty"`
	DeployedAt          string `json:"deployed_at"`
}

// FactorySemanticNode is a project-scoped projection of a primitive draft.
// It is intentionally a view model, not another ontology primitive.
type FactorySemanticNode struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	State      string `json:"state"`
	Source     string `json:"source,omitempty"`
	Confidence int    `json:"confidence,omitempty"`
}

type FactorySemanticEdge struct {
	ID    string `json:"id"`
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}

type FactorySemanticProjection struct {
	WorkspaceID string                `json:"workspace_id"`
	Revision    string                `json:"revision"`
	Nodes       []FactorySemanticNode `json:"nodes"`
	Edges       []FactorySemanticEdge `json:"edges"`
	Sources     []string              `json:"sources"`
}

type FactoryArtifactRequest struct {
	ReleaseID string `json:"release_id"`
	TaskID    string `json:"task_id,omitempty"`
	Format    string `json:"format"`
	Title     string `json:"title"`
	URI       string `json:"uri"`
	Digest    string `json:"digest,omitempty"`
}

type FactoryArtifactRecord struct {
	ArtifactID  string `json:"artifact_id"`
	WorkspaceID string `json:"workspace_id"`
	ReleaseID   string `json:"release_id"`
	TaskID      string `json:"task_id,omitempty"`
	Format      string `json:"format"`
	Title       string `json:"title"`
	URI         string `json:"uri"`
	Digest      string `json:"digest,omitempty"`
	EvidenceID  string `json:"evidence_id,omitempty"`
	CreatedAt   string `json:"created_at"`
}

type factoryReleaseDraft struct {
	Goal                string            `json:"goal"`
	Owner               string            `json:"owner"`
	AcceptanceCriteria  []string          `json:"acceptance_criteria"`
	BuilderInvocationID string            `json:"builder_invocation_id"`
	Request             string            `json:"request"`
	Status              string            `json:"status"`
	Candidates          []json.RawMessage `json:"candidates"`
	Changes             []json.RawMessage `json:"changes"`
	Revision            string            `json:"revision"`
}

func factoryDraftDigest(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type factoryReleaseCandidate struct {
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	Kind       string         `json:"kind"`
	State      string         `json:"state"`
	Source     string         `json:"source"`
	Origin     string         `json:"origin"`
	Confidence int            `json:"confidence"`
	Payload    map[string]any `json:"payload"`
}

type factoryReleaseHistoryManifest struct {
	WorkspaceID         string                    `json:"workspace_id"`
	WorkspaceName       string                    `json:"workspace_name"`
	Environment         string                    `json:"environment"`
	Revision            string                    `json:"revision"`
	Digest              string                    `json:"digest"`
	PublishedAt         string                    `json:"published_at"`
	Candidates          []json.RawMessage         `json:"candidates"`
	Review              *factoryReleaseReview     `json:"review,omitempty"`
	Validation          *factoryReleaseValidation `json:"validation,omitempty"`
	RuntimeBinding      FactoryRuntimeBinding     `json:"runtime_binding"`
	Owner               string                    `json:"owner,omitempty"`
	AcceptanceCriteria  []string                  `json:"acceptance_criteria,omitempty"`
	BuilderInvocationID string                    `json:"builder_invocation_id,omitempty"`
}

type factoryReleaseReview struct {
	Status      string `json:"status"`
	Revision    string `json:"revision"`
	DraftDigest string `json:"draft_digest"`
}

type factoryReleaseValidation struct {
	Status          string `json:"status"`
	Revision        string `json:"revision"`
	DatasetID       string `json:"dataset_id,omitempty"`
	DatasetRevision string `json:"dataset_revision,omitempty"`
	DatasetDigest   string `json:"dataset_digest,omitempty"`
	CheckedAt       string `json:"checked_at,omitempty"`
}

var factoryPrimitiveKinds = map[string]struct{}{
	"object": {}, "property": {}, "relation": {}, "event": {}, "function": {},
	"logic": {}, "policy": {}, "action": {}, "evidence": {}, "journey": {},
	// Metric and AnalysisSpec are solution-level composition assets. They
	// are stored in the same candidate/release envelope so their references,
	// source evidence and version can be reviewed together with primitives;
	// they do not expand the ontology kernel.
	"metric": {}, "analysis_spec": {},
}

// normalizeFactoryChanges lets the control plane consume the native Python
// PrimitiveDraft envelope without making the UI learn a second review format.
// Native changes are releasable only after the Factory has marked the draft
// approved; the UI candidate envelope keeps its per-row accept/reject states.
func normalizeFactoryChanges(draft factoryReleaseDraft) ([]json.RawMessage, error) {
	if len(draft.Candidates) > 0 || len(draft.Changes) == 0 {
		return draft.Candidates, nil
	}
	if strings.ToLower(strings.TrimSpace(draft.Status)) != "approved" {
		return nil, fmt.Errorf("native primitive draft must be approved before release")
	}
	changes := make([]json.RawMessage, 0, len(draft.Changes))
	for index, raw := range draft.Changes {
		var change map[string]any
		if err := json.Unmarshal(raw, &change); err != nil {
			return nil, fmt.Errorf("change %d is invalid: %w", index, err)
		}
		kind := strings.TrimSpace(fmt.Sprint(change["kind"]))
		id := strings.TrimSpace(fmt.Sprint(change["id"]))
		payload, _ := change["payload"].(map[string]any)
		if payload == nil {
			payload = map[string]any{}
		}
		title := strings.TrimSpace(fmt.Sprint(payload["label"]))
		if title == "" || title == "<nil>" {
			title = strings.TrimSpace(fmt.Sprint(payload["name"]))
		}
		if title == "" || title == "<nil>" {
			title = id
		}
		source := ""
		if refs, ok := change["source_refs"].([]any); ok && len(refs) > 0 {
			source = strings.TrimSpace(fmt.Sprint(refs[0]))
		}
		confidence := 0
		if value, ok := change["confidence"].(float64); ok {
			confidence = int(value * 100)
		}
		candidate := map[string]any{
			"id": id, "title": title, "kind": kind, "state": "accepted",
			"source": source, "origin": change["origin"], "confidence": confidence,
			"payload": payload,
		}
		encoded, err := json.Marshal(candidate)
		if err != nil {
			return nil, fmt.Errorf("change %d cannot be normalized: %w", index, err)
		}
		changes = append(changes, encoded)
	}
	return changes, nil
}

// FactoryReleaseService persists a verified release manifest without mutating
// the active model pack.  Pack compilation and hot switching remain explicit
// operations in ModelPackService.
type FactoryReleaseService struct {
	workspace          *WorkspaceService
	modelPack          *ModelPackService
	snapshot           SnapshotProvider
	repository         FactoryRepository
	review             *FactoryReviewService
	validationRequired bool
	reviewRequired     bool
}

func NewFactoryReleaseService(workspace *WorkspaceService, modelPack *ModelPackService) *FactoryReleaseService {
	return &FactoryReleaseService{workspace: workspace, modelPack: modelPack}
}

// WithSnapshot enables release-time reference closure against the active
// enterprise ontology. The validation record is still required in production;
// this check keeps direct/offline release callers safe as well.
func (s *FactoryReleaseService) WithSnapshot(snapshot SnapshotProvider) *FactoryReleaseService {
	if s != nil {
		s.snapshot = snapshot
	}
	return s
}

func (s *FactoryReleaseService) WithRepository(repository FactoryRepository) *FactoryReleaseService {
	if s != nil {
		s.repository = repository
	}
	return s
}

// WithValidationRequired makes the HTTP/runtime deployment path refuse a
// release unless the current draft has a matching server-side validation
// record. Tests and offline import tools can leave this disabled explicitly.
func (s *FactoryReleaseService) WithValidationRequired(required bool) *FactoryReleaseService {
	if s != nil {
		s.validationRequired = required
	}
	return s
}

// WithReviewService attaches the persisted change-set review gate. Keeping the
// dependency optional preserves the offline/import constructor used by tests;
// production wiring enables it explicitly.
func (s *FactoryReleaseService) WithReviewService(review *FactoryReviewService) *FactoryReleaseService {
	if s != nil {
		s.review = review
	}
	return s
}

// WithReviewRequired makes publishing require an approved review for the
// exact current draft. The release manifest remains immutable after this gate.
func (s *FactoryReleaseService) WithReviewRequired(required bool) *FactoryReleaseService {
	if s != nil {
		s.reviewRequired = required
	}
	return s
}

func (s *FactoryReleaseService) Release(ctx context.Context, workspaceID string, req FactoryReleaseRequest) (*FactoryReleaseResponse, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory release service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	ws, err := s.workspace.Get(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}

	cognitions, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "draft")
	if err != nil {
		return nil, err
	}
	var raw string
	for _, cognition := range cognitions {
		if cognition != nil && cognition.Key == "primitive_draft" {
			raw = cognition.Value
			break
		}
	}
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("workspace draft is empty")
	}

	var draft factoryReleaseDraft
	if err := json.Unmarshal([]byte(raw), &draft); err != nil {
		return nil, fmt.Errorf("workspace draft is invalid: %w", err)
	}
	if strings.TrimSpace(draft.Goal) == "" {
		draft.Goal = strings.TrimSpace(draft.Request)
	}
	if strings.TrimSpace(draft.Goal) == "" {
		return nil, fmt.Errorf("workspace draft goal is required")
	}
	// Production releases must state who owns the outcome and how it will be
	// accepted.  Exploratory QA/staging releases remain lightweight so teams
	// can iterate before taking operational responsibility.
	environment := strings.ToLower(strings.TrimSpace(req.Environment))
	if environment == "" {
		environment = "staging"
	}
	if environment != "qa" && environment != "staging" && environment != "production" {
		return nil, fmt.Errorf("unsupported release environment: %s", environment)
	}
	draft.Owner = strings.TrimSpace(draft.Owner)
	criteria := make([]string, 0, len(draft.AcceptanceCriteria))
	for _, criterion := range draft.AcceptanceCriteria {
		if value := strings.TrimSpace(criterion); value != "" {
			criteria = append(criteria, value)
		}
	}
	if environment == "production" {
		if draft.Owner == "" {
			return nil, fmt.Errorf("production release owner is required")
		}
		if len(criteria) == 0 {
			return nil, fmt.Errorf("production release acceptance criteria are required")
		}
	}
	if s.validationRequired {
		if err := s.requireValidatedDraft(ctx, workspaceID, draft.Revision, raw); err != nil {
			return nil, err
		}
	}
	if s.reviewRequired {
		if s.review == nil {
			return nil, fmt.Errorf("release requires a configured review service")
		}
		if err := s.review.RequireApproved(ctx, workspaceID); err != nil {
			return nil, err
		}
	}
	var reviewState *FactoryReviewState
	if s.review != nil {
		if state, reviewErr := s.review.Get(ctx, workspaceID); reviewErr == nil && state.Status == "approved" && !state.Stale {
			reviewState = state
		}
	}
	var validationRecord *FactoryValidationResponse
	if s.validationRequired {
		if rows, validationErr := s.workspace.GetCognitions(ctx, workspaceID, "solution", "validation:latest"); validationErr == nil {
			for _, row := range rows {
				if row != nil && row.Key == "validation_record" {
					var record FactoryValidationResponse
					if json.Unmarshal([]byte(row.Value), &record) == nil {
						validationRecord = &record
					}
					break
				}
			}
		}
	}

	rawCandidates, err := normalizeFactoryChanges(draft)
	if err != nil {
		return nil, err
	}
	accepted := make([]factoryReleaseCandidate, 0, len(rawCandidates))
	seenIDs := make(map[string]struct{})
	for index, rawCandidate := range rawCandidates {
		var candidate factoryReleaseCandidate
		if err := json.Unmarshal(rawCandidate, &candidate); err != nil {
			return nil, fmt.Errorf("candidate %d is invalid: %w", index, err)
		}
		candidate.State = strings.ToLower(strings.TrimSpace(candidate.State))
		candidate.Kind = strings.ToLower(strings.TrimSpace(candidate.Kind))
		if candidate.State == "pending" {
			return nil, fmt.Errorf("candidate %s still needs human review", candidate.ID)
		}
		if candidate.State != "accepted" {
			continue
		}
		if strings.TrimSpace(candidate.ID) == "" || strings.TrimSpace(candidate.Title) == "" {
			return nil, fmt.Errorf("accepted candidate %d needs id and title", index)
		}
		if strings.TrimSpace(candidate.Source) == "" {
			return nil, fmt.Errorf("accepted candidate %s needs a source", candidate.ID)
		}
		if _, ok := factoryPrimitiveKinds[candidate.Kind]; !ok {
			return nil, fmt.Errorf("accepted candidate %s has unsupported primitive kind %q", candidate.ID, candidate.Kind)
		}
		if _, duplicate := seenIDs[candidate.ID]; duplicate {
			return nil, fmt.Errorf("accepted candidate id %s is duplicated", candidate.ID)
		}
		seenIDs[candidate.ID] = struct{}{}
		if candidate.Kind == "relation" && candidate.Payload != nil {
			from, hasFrom := candidate.Payload["source_ref"]
			to, hasTo := candidate.Payload["target_ref"]
			if hasFrom != hasTo || (hasFrom && (strings.TrimSpace(fmt.Sprint(from)) == "" || strings.TrimSpace(fmt.Sprint(to)) == "")) {
				return nil, fmt.Errorf("relation %s needs source_ref and target_ref", candidate.ID)
			}
		}
		accepted = append(accepted, candidate)
	}
	if len(accepted) == 0 {
		return nil, fmt.Errorf("release needs at least one accepted candidate")
	}
	if issues := validateFactoryCandidateReferences(accepted, s.snapshot); len(issues) > 0 {
		return nil, fmt.Errorf("accepted candidate references are unresolved: %s", strings.Join(issues, "; "))
	}

	revision := strings.TrimSpace(req.Revision)
	if revision == "" {
		revision = strings.TrimSpace(draft.Revision)
	}
	if revision == "" {
		revision = "draft"
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "cognitive-factory"
	}
	publishedAt := time.Now().UTC().Format(time.RFC3339)

	binding := FactoryRuntimeBinding{Environment: environment}
	if s.modelPack != nil {
		if active, activeErr := s.modelPack.GetActive(ctx); activeErr == nil && active != nil {
			binding.PackID = active.Name
			binding.PackVersion = active.Version
		}
	}
	payload := map[string]any{
		"schema_version":        "cognitive-factory-release/1.0",
		"workspace_id":          workspaceID,
		"workspace_name":        ws.Name,
		"environment":           environment,
		"revision":              revision,
		"actor":                 actor,
		"published_at":          publishedAt,
		"goal":                  strings.TrimSpace(draft.Goal),
		"owner":                 draft.Owner,
		"acceptance_criteria":   criteria,
		"builder_invocation_id": strings.TrimSpace(draft.BuilderInvocationID),
		"candidates":            accepted,
		"runtime_binding":       binding,
	}
	if reviewState != nil {
		payload["review"] = map[string]any{
			"status": reviewState.Status, "revision": reviewState.Revision,
			"draft_digest": reviewState.DraftDigest, "actor": reviewState.Actor,
			"updated_at": reviewState.UpdatedAt,
		}
	}
	if validationRecord != nil {
		payload["validation"] = map[string]any{
			"status": validationRecord.Status, "revision": validationRecord.Revision,
			"dataset_id": validationRecord.DatasetID, "dataset_revision": validationRecord.DatasetRevision,
			"dataset_digest": validationRecord.DatasetDigest, "checked_at": validationRecord.CheckedAt,
		}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode release manifest: %w", err)
	}
	digestBytes := sha256.Sum256(encoded)
	digest := hex.EncodeToString(digestBytes[:])
	releaseID := fmt.Sprintf("release:%s:%s", workspaceID, digest[:16])
	binding.ReleaseID = releaseID
	payload["digest"] = digest
	payload["runtime_binding"] = binding
	encoded, err = json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode runtime binding: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", releaseID, "release_manifest", string(encoded)); err != nil {
		return nil, err
	}
	repositoryCommit := FactoryRepositoryCommitResult{}
	if s.repository != nil {
		repositoryCommit, err = s.repository.CommitRelease(ctx, FactoryRepositoryCommit{
			WorkspaceID: workspaceID,
			ReleaseID:   releaseID,
			Path:        fmt.Sprintf("releases/%s/%s.json", workspaceID, releaseID),
			Message:     fmt.Sprintf("Publish CognitiveFactory release %s", releaseID),
			Actor:       actor,
			Content:     encoded,
		})
		if err != nil {
			return nil, fmt.Errorf("commit release to repository: %w", err)
		}
		if err := s.workspace.PutCognition(ctx, workspaceID, "solution", releaseID, "repository_commit", repositoryCommit.CommitSHA); err != nil {
			return nil, err
		}
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "draft", "active_release", releaseID); err != nil {
		return nil, err
	}
	reviewRevision, reviewDigest, validationRevision := "", "", ""
	if reviewState != nil {
		reviewRevision = reviewState.Revision
		reviewDigest = reviewState.DraftDigest
	}
	if validationRecord != nil {
		validationRevision = validationRecord.Revision
	}

	return &FactoryReleaseResponse{
		ReleaseID:           releaseID,
		WorkspaceID:         workspaceID,
		Environment:         environment,
		Revision:            revision,
		Digest:              digest,
		CandidateCount:      len(accepted),
		PublishedAt:         publishedAt,
		ReviewRevision:      reviewRevision,
		ReviewDigest:        reviewDigest,
		ValidationRevision:  validationRevision,
		RuntimeBinding:      binding,
		RepositoryCommit:    repositoryCommit.CommitSHA,
		RepositoryPath:      repositoryCommit.Path,
		Owner:               draft.Owner,
		AcceptanceCriteria:  criteria,
		BuilderInvocationID: strings.TrimSpace(draft.BuilderInvocationID),
	}, nil
}

func (s *FactoryReleaseService) requireValidatedDraft(ctx context.Context, workspaceID, draftRevision, draftRaw string) error {
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "validation:latest")
	if err != nil {
		return err
	}
	var raw string
	for _, row := range rows {
		if row != nil && row.Key == "validation_record" {
			raw = row.Value
			break
		}
	}
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("release requires a successful server-side validation record")
	}
	var validation FactoryValidationResponse
	if err := json.Unmarshal([]byte(raw), &validation); err != nil {
		return fmt.Errorf("validation record is invalid: %w", err)
	}
	if strings.TrimSpace(draftRevision) != "" && strings.TrimSpace(validation.Revision) != "" && strings.TrimSpace(draftRevision) != strings.TrimSpace(validation.Revision) {
		return fmt.Errorf("validation revision %s does not match draft revision %s", validation.Revision, draftRevision)
	}
	if strings.TrimSpace(validation.DraftDigest) == "" || !strings.EqualFold(strings.TrimSpace(validation.DraftDigest), factoryDraftDigest(draftRaw)) {
		return fmt.Errorf("validation draft digest does not match the current draft")
	}
	if validation.Status == "failed" {
		return fmt.Errorf("release blocked because the latest validation failed")
	}
	seen := make(map[string]bool, 5)
	for _, check := range validation.Checks {
		switch check.Key {
		case "draft", "structure", "sources", "relations", "runtime":
			seen[check.Key] = true
			if check.State != "passed" {
				return fmt.Errorf("release blocked by validation check %s: %s", check.Label, check.Detail)
			}
		}
	}
	for _, key := range []string{"draft", "structure", "sources", "relations", "runtime"} {
		if !seen[key] {
			return fmt.Errorf("release blocked because validation check %s is missing", key)
		}
	}
	return nil
}

// ListReleases returns release history for one workspace. The manifest is
// authoritative; repository metadata is optional and is read from the
// cognition rows written alongside a repository commit.
func (s *FactoryReleaseService) ListReleases(ctx context.Context, workspaceID string) ([]FactoryReleaseRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory release service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	ws, err := s.workspace.Get(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}
	rows, err := s.workspace.ListCognitions(ctx, workspaceID, "solution")
	if err != nil {
		return nil, err
	}
	records := make([]FactoryReleaseRecord, 0)
	for _, row := range rows {
		if row == nil || row.Key != "release_manifest" || !strings.HasPrefix(row.TargetID, "release:") {
			continue
		}
		var manifest factoryReleaseHistoryManifest
		if err := json.Unmarshal([]byte(row.Value), &manifest); err != nil {
			return nil, fmt.Errorf("release manifest %s is invalid: %w", row.TargetID, err)
		}
		digestBytes := sha256.Sum256([]byte(row.Value))
		digest := manifest.Digest
		if digest == "" {
			digest = "sha256:" + hex.EncodeToString(digestBytes[:])
		}
		record := FactoryReleaseRecord{
			ReleaseID:           row.TargetID,
			WorkspaceID:         workspaceID,
			WorkspaceName:       manifest.WorkspaceName,
			Environment:         manifest.Environment,
			Revision:            manifest.Revision,
			Digest:              digest,
			CandidateCount:      len(manifest.Candidates),
			PublishedAt:         manifest.PublishedAt,
			RuntimeBinding:      manifest.RuntimeBinding,
			Owner:               manifest.Owner,
			AcceptanceCriteria:  manifest.AcceptanceCriteria,
			BuilderInvocationID: manifest.BuilderInvocationID,
		}
		if manifest.Review != nil {
			record.ReviewRevision = manifest.Review.Revision
			record.ReviewDigest = manifest.Review.DraftDigest
		}
		if manifest.Validation != nil {
			record.ValidationRevision = manifest.Validation.Revision
		}
		if record.WorkspaceName == "" {
			record.WorkspaceName = ws.Name
		}
		for _, metadata := range rows {
			if metadata != nil && metadata.TargetID == row.TargetID && metadata.Key == "repository_commit" {
				record.RepositoryCommit = strings.TrimSpace(metadata.Value)
				break
			}
		}
		record.RuntimeBinding.ReleaseID = row.TargetID
		record.RuntimeBinding.Environment = record.Environment
		records = append(records, record)
	}
	sort.SliceStable(records, func(i, j int) bool {
		return records[i].PublishedAt > records[j].PublishedAt
	})
	return records, nil
}

// ListDeployments returns the current environment bindings for a workspace.
// Each environment has one active binding; Deploy overwrites that environment
// record while preserving every immutable release manifest.
func (s *FactoryReleaseService) ListDeployments(ctx context.Context, workspaceID string) ([]FactoryDeploymentRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory release service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	ws, err := s.workspace.Get(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}
	rows, err := s.workspace.ListCognitions(ctx, workspaceID, "runtime")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryDeploymentRecord, 0)
	for _, row := range rows {
		if row == nil || row.Key != "deployment_record" || !strings.HasPrefix(row.TargetID, "deployment:") {
			continue
		}
		var item FactoryDeploymentRecord
		if err := json.Unmarshal([]byte(row.Value), &item); err != nil {
			return nil, fmt.Errorf("deployment record %s is invalid: %w", row.TargetID, err)
		}
		if item.WorkspaceID == "" {
			item.WorkspaceID = workspaceID
		}
		if item.WorkspaceName == "" {
			item.WorkspaceName = ws.Name
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Environment < items[j].Environment })
	return items, nil
}

// RegisterArtifact records an externally rendered report artifact against an
// immutable release. The renderer owns the bytes; Factory owns the lineage.
func (s *FactoryReleaseService) RegisterArtifact(ctx context.Context, workspaceID string, req FactoryArtifactRequest) (*FactoryArtifactRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory release service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" || strings.TrimSpace(req.ReleaseID) == "" || strings.TrimSpace(req.Format) == "" || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.URI) == "" {
		return nil, fmt.Errorf("workspace id, release id, format, title and uri are required")
	}
	if _, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	}
	releaseRows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", strings.TrimSpace(req.ReleaseID))
	if err != nil {
		return nil, err
	}
	foundRelease := false
	for _, row := range releaseRows {
		if row != nil && row.Key == "release_manifest" {
			foundRelease = true
			break
		}
	}
	if !foundRelease {
		return nil, fmt.Errorf("release %s not found", req.ReleaseID)
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format != "html" && format != "ppt" && format != "pptx" {
		return nil, fmt.Errorf("unsupported artifact format: %s", req.Format)
	}
	now := time.Now().UTC()
	artifact := &FactoryArtifactRecord{
		ArtifactID: fmt.Sprintf("artifact:%s:%d", workspaceID, now.UnixNano()), WorkspaceID: workspaceID,
		ReleaseID: strings.TrimSpace(req.ReleaseID), TaskID: strings.TrimSpace(req.TaskID), Format: format,
		Title: strings.TrimSpace(req.Title), URI: strings.TrimSpace(req.URI), Digest: strings.TrimSpace(req.Digest), EvidenceID: "evidence:" + fmt.Sprintf("artifact:%s:%d", workspaceID, now.UnixNano()), CreatedAt: now.Format(time.RFC3339),
	}
	encoded, err := json.Marshal(artifact)
	if err != nil {
		return nil, fmt.Errorf("encode artifact: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", artifact.ArtifactID, "artifact_record", string(encoded)); err != nil {
		return nil, err
	}
	evidence := FactoryRuntimeEvidence{
		EvidenceID: artifact.EvidenceID,
		Kind:       "output_artifact",
		Summary:    artifact.Title + " 已登记为 Release 产物",
		SourceRef:  artifact.URI,
		Verified:   true,
		CreatedAt:  artifact.CreatedAt,
	}
	evidenceJSON, err := json.Marshal(evidence)
	if err != nil {
		return nil, fmt.Errorf("encode artifact evidence: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", artifact.ArtifactID, "artifact_evidence", string(evidenceJSON)); err != nil {
		return nil, err
	}
	return artifact, nil
}

func (s *FactoryReleaseService) ListArtifacts(ctx context.Context, workspaceID string) ([]FactoryArtifactRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory release service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	rows, err := s.workspace.ListCognitions(ctx, workspaceID, "runtime")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryArtifactRecord, 0)
	for _, row := range rows {
		if row == nil || row.Key != "artifact_record" {
			continue
		}
		var item FactoryArtifactRecord
		if err := json.Unmarshal([]byte(row.Value), &item); err != nil {
			return nil, fmt.Errorf("artifact record %s is invalid: %w", row.TargetID, err)
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}

// ProjectSemantic returns a read-only graph-like projection of the current
// project draft. Relation endpoints are rendered as edges and their source
// references remain available for evidence inspection.
func (s *FactoryReleaseService) ProjectSemantic(ctx context.Context, workspaceID string) (*FactorySemanticProjection, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory release service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	if ws, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	} else if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "draft")
	if err != nil {
		return nil, err
	}
	projection := &FactorySemanticProjection{WorkspaceID: workspaceID, Nodes: []FactorySemanticNode{}, Edges: []FactorySemanticEdge{}, Sources: []string{}}
	var raw string
	for _, row := range rows {
		if row != nil && row.Key == "primitive_draft" {
			raw = row.Value
			break
		}
	}
	if strings.TrimSpace(raw) == "" {
		return projection, nil
	}
	var draft factoryReleaseDraft
	if err := json.Unmarshal([]byte(raw), &draft); err != nil {
		return nil, fmt.Errorf("workspace draft is invalid: %w", err)
	}
	projection.Revision = strings.TrimSpace(draft.Revision)
	rawCandidates, err := normalizeFactoryChanges(draft)
	if err != nil {
		return nil, err
	}
	sources := make(map[string]struct{})
	for index, rawCandidate := range rawCandidates {
		var candidate factoryReleaseCandidate
		if err := json.Unmarshal(rawCandidate, &candidate); err != nil {
			return nil, fmt.Errorf("candidate %d is invalid: %w", index, err)
		}
		candidate.ID = strings.TrimSpace(candidate.ID)
		if candidate.ID == "" {
			continue
		}
		projection.Nodes = append(projection.Nodes, FactorySemanticNode{ID: candidate.ID, Title: candidate.Title, Kind: candidate.Kind, State: candidate.State, Source: candidate.Source, Confidence: candidate.Confidence})
		if strings.TrimSpace(candidate.Source) != "" {
			sources[candidate.Source] = struct{}{}
		}
		if strings.EqualFold(candidate.Kind, "relation") && candidate.Payload != nil {
			from := strings.TrimSpace(fmt.Sprint(candidate.Payload["source_ref"]))
			to := strings.TrimSpace(fmt.Sprint(candidate.Payload["target_ref"]))
			if from != "" && to != "" && from != "<nil>" && to != "<nil>" {
				label := strings.TrimSpace(fmt.Sprint(candidate.Payload["label"]))
				if label == "" || label == "<nil>" {
					label = candidate.Title
				}
				projection.Edges = append(projection.Edges, FactorySemanticEdge{ID: candidate.ID, From: from, To: to, Label: label})
			}
		}
	}
	for source := range sources {
		projection.Sources = append(projection.Sources, source)
	}
	sort.Strings(projection.Sources)
	return projection, nil
}

// Deploy binds an immutable release to a runtime environment. It does not
// mutate the release manifest or start external workers; runtime adapters can
// consume the deployment record and apply the binding in their own process.
func (s *FactoryReleaseService) Deploy(ctx context.Context, workspaceID string, req FactoryDeploymentRequest) (*FactoryDeploymentResponse, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory release service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	releaseID := strings.TrimSpace(req.ReleaseID)
	if workspaceID == "" || releaseID == "" {
		return nil, fmt.Errorf("workspace id and release id are required")
	}
	ws, err := s.workspace.Get(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", releaseID)
	if err != nil {
		return nil, err
	}
	var manifest factoryReleaseHistoryManifest
	found := false
	for _, row := range rows {
		if row != nil && row.Key == "release_manifest" {
			if err := json.Unmarshal([]byte(row.Value), &manifest); err != nil {
				return nil, fmt.Errorf("release manifest is invalid: %w", err)
			}
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("release %s not found", releaseID)
	}
	environment := strings.ToLower(strings.TrimSpace(req.Environment))
	if environment == "" {
		environment = manifest.Environment
	}
	if environment != "qa" && environment != "staging" && environment != "production" {
		return nil, fmt.Errorf("unsupported deployment environment: %s", environment)
	}
	deployedAt := time.Now().UTC().Format(time.RFC3339)
	record := map[string]any{
		"workspace_id": workspaceID, "workspace_name": ws.Name, "release_id": releaseID,
		"environment": environment, "manifest_environment": manifest.Environment,
		"actor": strings.TrimSpace(req.Actor), "status": "ready", "deployed_at": deployedAt,
	}
	encoded, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("encode deployment record: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", "deployment:"+environment, "deployment_record", string(encoded)); err != nil {
		return nil, err
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", "deployment:"+environment, "active_release", releaseID); err != nil {
		return nil, err
	}
	return &FactoryDeploymentResponse{
		WorkspaceID: workspaceID, ReleaseID: releaseID, Environment: environment,
		ManifestEnvironment: manifest.Environment, Status: "ready", DeployedAt: deployedAt,
	}, nil
}

// Rollback rebinds an environment to a previously published immutable
// Release. It records the old and new bindings so the operational change is
// itself replayable; it never edits or deletes either Release manifest.
func (s *FactoryReleaseService) Rollback(ctx context.Context, workspaceID string, req FactoryRollbackRequest) (*FactoryRollbackResponse, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory release service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	targetReleaseID := strings.TrimSpace(req.ReleaseID)
	if workspaceID == "" || targetReleaseID == "" {
		return nil, fmt.Errorf("workspace id and release id are required")
	}
	environment := strings.ToLower(strings.TrimSpace(req.Environment))
	if environment == "" {
		environment = "staging"
	}
	if environment != "qa" && environment != "staging" && environment != "production" {
		return nil, fmt.Errorf("unsupported deployment environment: %s", environment)
	}
	previousReleaseID := ""
	if rows, err := s.workspace.GetCognitions(ctx, workspaceID, "runtime", "deployment:"+environment); err == nil {
		for _, row := range rows {
			if row != nil && row.Key == "deployment_record" {
				var current FactoryDeploymentRecord
				if json.Unmarshal([]byte(row.Value), &current) == nil {
					previousReleaseID = strings.TrimSpace(current.ReleaseID)
				}
				break
			}
		}
	}
	if previousReleaseID == targetReleaseID {
		return nil, fmt.Errorf("release %s is already active in %s", targetReleaseID, environment)
	}
	deployed, err := s.Deploy(ctx, workspaceID, FactoryDeploymentRequest{ReleaseID: targetReleaseID, Environment: environment, Actor: strings.TrimSpace(req.Actor)})
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	result := &FactoryRollbackResponse{WorkspaceID: workspaceID, Environment: environment, PreviousReleaseID: previousReleaseID, ReleaseID: deployed.ReleaseID, Status: "rolled_back", RolledBackAt: now}
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode rollback record: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", "deployment:"+environment, "rollback_record", string(encoded)); err != nil {
		return nil, err
	}
	return result, nil
}
