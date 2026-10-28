package factory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"dintal.io/harvest/fde/workspace"
)

// FactoryReviewActionRequest is the explicit control-plane command used to
// move a project change set through human review.  Review is persisted against
// the draft rather than kept in the browser, so a release cannot bypass it by
// changing clients.
type FactoryReviewActionRequest struct {
	Action string `json:"action"` // submit | approve | reject | reopen
	Actor  string `json:"actor,omitempty"`
	Note   string `json:"note,omitempty"`
}

type FactoryReviewEvent struct {
	Action      string `json:"action"`
	Actor       string `json:"actor,omitempty"`
	Note        string `json:"note,omitempty"`
	Revision    string `json:"revision"`
	DraftDigest string `json:"draft_digest"`
	At          string `json:"at"`
}

// FactoryReviewState is a read model for the project change-set review.  The
// current draft fields make stale approvals visible instead of silently
// treating an approval for an older draft as valid.
type FactoryReviewState struct {
	WorkspaceID        string               `json:"workspace_id"`
	Status             string               `json:"status"` // draft | pending | approved | rejected
	Revision           string               `json:"revision,omitempty"`
	DraftDigest        string               `json:"draft_digest,omitempty"`
	CurrentRevision    string               `json:"current_revision,omitempty"`
	CurrentDraftDigest string               `json:"current_draft_digest,omitempty"`
	Stale              bool                 `json:"stale"`
	Actor              string               `json:"actor,omitempty"`
	Note               string               `json:"note,omitempty"`
	UpdatedAt          string               `json:"updated_at,omitempty"`
	History            []FactoryReviewEvent `json:"history"`
}

type factoryReviewServiceState struct {
	WorkspaceID string               `json:"workspace_id"`
	Status      string               `json:"status"`
	Revision    string               `json:"revision"`
	DraftDigest string               `json:"draft_digest"`
	Actor       string               `json:"actor,omitempty"`
	Note        string               `json:"note,omitempty"`
	UpdatedAt   string               `json:"updated_at"`
	History     []FactoryReviewEvent `json:"history"`
}

// FactoryReviewService owns the persisted review gate for a project change
// set.  It deliberately uses Workspace cognition storage: review is metadata
// about a draft and does not become an ontology primitive.
type FactoryReviewService struct {
	workspace *workspace.WorkspaceService
}

func NewFactoryReviewService(workspace *workspace.WorkspaceService) *FactoryReviewService {
	return &FactoryReviewService{workspace: workspace}
}

func (s *FactoryReviewService) Get(ctx context.Context, workspaceID string) (*FactoryReviewState, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory review service not configured")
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

	revision, digest, _, err := s.currentDraft(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	state := factoryReviewServiceState{WorkspaceID: workspaceID, Status: "draft", History: []FactoryReviewEvent{}}
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "review")
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row != nil && row.Key == "review_state" && strings.TrimSpace(row.Value) != "" {
			if err := json.Unmarshal([]byte(row.Value), &state); err != nil {
				return nil, fmt.Errorf("review state is invalid: %w", err)
			}
			break
		}
	}
	if state.WorkspaceID == "" {
		state.WorkspaceID = workspaceID
	}
	if state.Status == "" {
		state.Status = "draft"
	}
	if state.History == nil {
		state.History = []FactoryReviewEvent{}
	}
	stale := false
	if state.Status == "pending" || state.Status == "approved" || state.Status == "rejected" {
		stale = state.Revision != revision || state.DraftDigest != digest
	}
	return &FactoryReviewState{
		WorkspaceID:        workspaceID,
		Status:             state.Status,
		Revision:           state.Revision,
		DraftDigest:        state.DraftDigest,
		CurrentRevision:    revision,
		CurrentDraftDigest: digest,
		Stale:              stale,
		Actor:              state.Actor,
		Note:               state.Note,
		UpdatedAt:          state.UpdatedAt,
		History:            state.History,
	}, nil
}

func (s *FactoryReviewService) Act(ctx context.Context, workspaceID string, req FactoryReviewActionRequest) (*FactoryReviewState, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory review service not configured")
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		return nil, fmt.Errorf("review action is required")
	}
	if action != "submit" && action != "approve" && action != "reject" && action != "reopen" {
		return nil, fmt.Errorf("unsupported review action: %s", action)
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "cognitive-factory"
	}
	revision, digest, raw, err := s.currentDraft(ctx, strings.TrimSpace(workspaceID))
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("review requires a saved workspace draft")
	}
	current, err := s.Get(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	status := current.Status
	switch action {
	case "submit":
		if (status == "pending" || status == "approved") && !current.Stale {
			return nil, fmt.Errorf("review is already %s", status)
		}
		status = "pending"
	case "approve":
		if status != "pending" {
			return nil, fmt.Errorf("only a pending review can be approved")
		}
		if current.Stale {
			return nil, fmt.Errorf("review is stale; submit the current draft again")
		}
		status = "approved"
	case "reject":
		if status != "pending" {
			return nil, fmt.Errorf("only a pending review can be rejected")
		}
		status = "rejected"
	case "reopen":
		if status != "approved" && status != "rejected" {
			return nil, fmt.Errorf("only an approved or rejected review can be reopened")
		}
		status = "draft"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	state := factoryReviewServiceState{
		WorkspaceID: workspaceID,
		Status:      status,
		Revision:    revision,
		DraftDigest: digest,
		Actor:       actor,
		Note:        strings.TrimSpace(req.Note),
		UpdatedAt:   now,
		History:     append([]FactoryReviewEvent{}, current.History...),
	}
	state.History = append(state.History, FactoryReviewEvent{Action: action, Actor: actor, Note: strings.TrimSpace(req.Note), Revision: revision, DraftDigest: digest, At: now})
	if len(state.History) > 100 {
		state.History = state.History[len(state.History)-100:]
	}
	encoded, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("encode review state: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "review", "review_state", string(encoded)); err != nil {
		return nil, err
	}
	return s.Get(ctx, workspaceID)
}

// RequireApproved is called by release. It is intentionally independent from
// the UI: a release can only be created for the exact draft that was approved.
func (s *FactoryReviewService) RequireApproved(ctx context.Context, workspaceID string) error {
	state, err := s.Get(ctx, workspaceID)
	if err != nil {
		return err
	}
	if state.Status != "approved" {
		return fmt.Errorf("release requires an approved review; current status is %s", state.Status)
	}
	if state.Stale {
		return fmt.Errorf("release blocked because the approved review is stale")
	}
	return nil
}

func (s *FactoryReviewService) currentDraft(ctx context.Context, workspaceID string) (revision, digest, raw string, err error) {
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return "", "", "", fmt.Errorf("workspace id is required")
	}
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "draft")
	if err != nil {
		return "", "", "", err
	}
	for _, row := range rows {
		if row != nil && row.Key == "primitive_draft" {
			raw = strings.TrimSpace(row.Value)
			break
		}
	}
	if raw == "" {
		return "", "", "", nil
	}
	var draft struct {
		Revision string `json:"revision"`
	}
	if err := json.Unmarshal([]byte(raw), &draft); err != nil {
		return "", "", "", fmt.Errorf("workspace draft is invalid: %w", err)
	}
	revision = strings.TrimSpace(draft.Revision)
	if revision == "" {
		revision = "draft"
	}
	sum := sha256.Sum256([]byte(raw))
	digest = hex.EncodeToString(sum[:])
	return revision, digest, raw, nil
}
