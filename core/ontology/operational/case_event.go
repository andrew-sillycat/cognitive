package operational

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// CaseRequest is supplied by the authenticated caller, never decoded from business JSON.
type CaseRequest struct {
	RequireRevision    bool
	ActorID, Branch    string
	Manager, CanReturn bool
	Key                string
	ExpectedRev        int64
}

type caseRequestKey struct{}

func WithCaseRequest(ctx context.Context, r CaseRequest) context.Context {
	return context.WithValue(ctx, caseRequestKey{}, r)
}

func caseRequest(ctx context.Context, c *DDCase, fallbackActor string) (CaseRequest, error) {
	r, supplied := ctx.Value(caseRequestKey{}).(CaseRequest)
	if branch, ok := CallerBranchFromContext(ctx); ok && branch != c.BranchOrgID {
		return r, ErrCrossBranchAccessDenied
	}
	if !supplied {
		// Internal create and seal already carry a named actor.
		r.ActorID, r.Branch = fallbackActor, c.BranchOrgID
	}
	if r.Branch != c.BranchOrgID || supplied && r.Branch == "" {
		return r, ErrCrossBranchAccessDenied
	}
	if strings.TrimSpace(r.ActorID) == "" || fallbackActor != "" && r.ActorID != fallbackActor {
		return r, ErrCaseForbidden
	}
	return r, nil
}

type caseCommand struct {
	CaseRequest
	operation, next string
	digest          []byte
}

func newCaseCommand(ctx context.Context, c *DDCase, operation, next, actor string) (caseCommand, error) {
	r, err := caseRequest(ctx, c, actor)
	if err != nil {
		return caseCommand{}, err
	}
	if operation == "create" && (c.Status != schema.CaseStatusDraft || c.SealedAt != nil || c.SealedModelVersion != "" || c.SealedSnapshotDigest != "") {
		return caseCommand{}, validationErr("expected an unsealed draft")
	}
	if operation != "create" && r.ActorID != c.OwnerActorID && r.ActorID != c.ReviewerActorID && !(r.Manager && r.CanReturn) {
		return caseCommand{}, ErrCaseForbidden
	}
	if r.Key == "" {
		r.Key = "internal:" + rand.Text()
	} else {
		r.Key = "client:" + r.Key
	}
	fields := []any{operation, c.TenantID, c.ID, c.BranchOrgID, r.ActorID, next, r.ExpectedRev}
	if operation == "create" {
		fields = append(fields, c.SubjectEntityID, c.Title, c.ReviewerActorID, c.ReviewerAssignedBy)
	}
	b, _ := json.Marshal(fields)
	sum := sha256.Sum256(b)
	return caseCommand{r, operation, next, sum[:]}, nil
}

func (cmd caseCommand) authorize(c *DDCase, from string) error {
	owner := cmd.ActorID == c.OwnerActorID
	reviewer := cmd.ActorID == c.ReviewerActorID && !owner
	switch {
	case cmd.operation == "seal":
		if !reviewer {
			return ErrSoDViolation
		}
	case cmd.operation == "create":
		if !owner {
			return ErrCaseForbidden
		}
	case from == schema.CaseStatusReadyToSeal:
		if !reviewer && !(cmd.Manager && cmd.CanReturn) {
			return ErrCaseForbidden
		}
	case from == schema.CaseStatusInReview && cmd.next == schema.CaseStatusMitigating:
		if !owner && !reviewer {
			return ErrCaseForbidden
		}
	default:
		if !owner {
			return ErrCaseForbidden
		}
	}
	return nil
}

func (cmd caseCommand) check(c *DDCase, requireReviewer bool) error {
	if err := cmd.authorize(c, c.Status); err != nil {
		return err
	}
	if cmd.RequireRevision && cmd.ExpectedRev == 0 {
		return ErrCaseRevisionRequired
	}
	if c.Status == schema.CaseStatusSealed {
		return ErrCaseSealed
	}
	if cmd.ExpectedRev != 0 && cmd.ExpectedRev != c.InstanceRev {
		return ErrCaseRevision
	}
	if cmd.operation == "seal" {
		if c.Status != schema.CaseStatusReadyToSeal && c.Status != schema.CaseStatusInReview && c.Status != schema.CaseStatusMitigating {
			return validationErr("cannot seal dd_case from status %q", c.Status)
		}
		return nil
	}
	if !validCaseTransition(c.Status, cmd.next) {
		return validationErr("invalid dd_case status transition %s -> %s", c.Status, cmd.next)
	}
	if requireReviewer && (c.ReviewerActorID == "" || c.ReviewerActorID == c.OwnerActorID) {
		return ErrSoDViolation
	}
	return nil
}

type CaseEvent struct {
	Ref         string    `json:"ref"`
	Revision    int64     `json:"revision"`
	Previous    int64     `json:"prev_state_rev"`
	From        string    `json:"from,omitempty"`
	To          string    `json:"to"`
	ActorID     string    `json:"actor_id"`
	Operation   string    `json:"operation"`
	RawAt       time.Time `json:"raw_at"`
	EffectiveAt time.Time `json:"at"`
	Quality     string    `json:"time_quality"`
	// Time in From, not the open time in To.
	DurationMS    *int64 `json:"prior_ms"`
	UnknownReason string `json:"prior_unknown,omitempty"`
}

// Only the mutable fields needed to reconstruct the first response travel with an event.
type caseReceipt struct {
	CaseEvent
	caseID, reviewer, assignedBy string
	sealDigest, modelVersion     string
	digest, responseDigest       []byte
}

func responseDigest(c *DDCase) []byte {
	b, err := json.Marshal(c)
	if err != nil {
		return nil
	}
	sum := sha256.Sum256(b)
	return sum[:]
}

func (cmd caseCommand) replay(current *DDCase, saved *caseReceipt) (*DDCase, error) {
	if saved.ActorID != cmd.ActorID || current.BranchOrgID != cmd.Branch {
		return nil, ErrCaseForbidden
	}
	if saved.caseID != current.ID || !bytes.Equal(cmd.digest, saved.digest) {
		return nil, ErrCaseCommandConflict
	}
	// Use the original transition but today's assignment and permissions.
	if err := cmd.authorize(current, saved.From); err != nil {
		return nil, err
	}
	out := cloneCase(current)
	out.ReviewerActorID, out.ReviewerAssignedBy = saved.reviewer, saved.assignedBy
	out.Status, out.InstanceRev, out.UpdatedAt = saved.To, saved.Revision, saved.RawAt.UTC()
	out.SealedSnapshotDigest, out.SealedModelVersion, out.SealedAt = saved.sealDigest, saved.modelVersion, nil
	if out.Status == schema.CaseStatusSealed {
		ts := out.UpdatedAt
		out.SealedAt = &ts
	}
	if len(saved.responseDigest) != sha256.Size || !bytes.Equal(responseDigest(out), saved.responseDigest) {
		return nil, ErrCaseChanged
	}
	out.Replayed = true
	return out, nil
}

const maxClockAdjustment = 5 * time.Second

func (cmd caseCommand) event(c *DDCase, from string, prev CaseEvent) (caseReceipt, error) {
	if prev.Revision != 0 && (prev.To != from || prev.Revision >= c.InstanceRev) || prev.Revision == 0 && from != "" && c.historyFromCreation {
		return caseReceipt{}, ErrCaseChanged
	}
	e := CaseEvent{Revision: c.InstanceRev, Previous: prev.Revision, From: from, To: c.Status, ActorID: cmd.ActorID,
		Operation: cmd.operation, RawAt: c.UpdatedAt, EffectiveAt: c.UpdatedAt, Quality: "exact"}
	if e.RawAt.Before(prev.EffectiveAt) {
		e.EffectiveAt, e.Quality = prev.EffectiveAt, "adjusted"
		if prev.EffectiveAt.Sub(e.RawAt) > maxClockAdjustment {
			e.Quality = "unreliable"
		}
	}
	response := responseDigest(c)
	if response == nil {
		return caseReceipt{}, ErrCaseChanged
	}
	return caseReceipt{CaseEvent: e, caseID: c.ID, reviewer: c.ReviewerActorID, assignedBy: c.ReviewerAssignedBy,
		sealDigest: c.SealedSnapshotDigest, modelVersion: c.SealedModelVersion, digest: cmd.digest, responseDigest: response}, nil
}

func (s *MemoryStore) commitCase(c *DDCase, from string, cmd caseCommand) error {
	k := scopedKey(c.TenantID, c.ID)
	key := scopedKey(c.TenantID, cmd.Key)
	if s.receipts[key] != nil {
		return ErrCaseCommandConflict
	}
	var prev CaseEvent
	if events := s.history[k]; len(events) > 0 {
		prev = events[len(events)-1]
	}
	entry, err := cmd.event(c, from, prev)
	if err != nil {
		return err
	}
	s.cases[k] = cloneCase(c)
	s.history[k] = append(s.history[k], entry.CaseEvent)
	s.receipts[key] = &entry
	return nil
}

func (cmd caseCommand) lookup(ctx context.Context, tx *sqlutil.Tx, c *DDCase) (*DDCase, error) {
	var r caseReceipt
	err := tx.QueryRowContext(ctx, `SELECT case_id, actor_id, request_digest, response_digest, sealed_snapshot_digest, sealed_model_version, revision, from_status, to_status,
		raw_at, reviewer_actor_id, reviewer_assigned_by FROM op_state_event WHERE tenant_id=? AND command_id=?`,
		c.TenantID, cmd.Key).Scan(&r.caseID, &r.ActorID, &r.digest, &r.responseDigest, &r.sealDigest, &r.modelVersion, &r.Revision, &r.From, &r.To, &r.RawAt, &r.reviewer, &r.assignedBy)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return cmd.replay(c, &r)
}

func (cmd caseCommand) appendEvent(ctx context.Context, tx *sqlutil.Tx, c *DDCase, from string) error {
	var prev CaseEvent
	if from != "" {
		err := tx.QueryRowContext(ctx, `SELECT revision, to_status, effective_at FROM op_state_event
			WHERE tenant_id=? AND case_id=? ORDER BY revision DESC LIMIT 1`, c.TenantID, c.ID).
			Scan(&prev.Revision, &prev.To, &prev.EffectiveAt)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
	}
	e, err := cmd.event(c, from, prev)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO op_state_event
		(tenant_id, case_id, branch_org_id, revision, prev_state_rev, from_status, to_status, actor_id, operation,
		 raw_at, effective_at, time_quality, command_id, request_digest, response_digest, sealed_snapshot_digest, sealed_model_version,
		 reviewer_actor_id, reviewer_assigned_by)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT (tenant_id, command_id) DO NOTHING`,
		c.TenantID, c.ID, c.BranchOrgID, e.Revision, e.Previous, from, c.Status, cmd.ActorID, cmd.operation,
		e.RawAt, e.EffectiveAt, e.Quality, cmd.Key, cmd.digest, e.responseDigest, e.sealDigest, e.modelVersion, e.reviewer, e.assignedBy)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrCaseCommandConflict
	}
	return nil
}
