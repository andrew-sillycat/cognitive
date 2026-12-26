package journeyruntime

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

func BindProposal(ctx context.Context, tx *sqlutil.Tx, a Activation, proposal string) error {
	i := a.Package.Instance
	if i.Status != "active" || a.Result == nil || len(a.Result.Proposals) != 1 {
		return ErrDenied
	}
	i.Revision++
	i.Status, i.Waiting = "waiting", "human_decision"
	if err := cas(ctx, tx, i, 0); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO journey_proposal(tenant_id,proposal_id,activation_id,instance_id) VALUES(?,?,?,?)`, i.Tenant, proposal, a.ID, i.ID)
	return err
}

func (s *Store) Proposal(ctx context.Context, tenant, proposal string) (Instance, Activation, error) {
	var i Instance
	var a Activation
	var raw, payload, res string
	err := s.db.QueryRowContext(ctx, `SELECT i.payload,a.payload,r.payload FROM journey_proposal p
	JOIN journey_instance i ON i.tenant_id=p.tenant_id AND i.id=p.instance_id
	JOIN journey_activation a ON a.tenant_id=p.tenant_id AND a.id=p.activation_id AND a.instance_id=i.id
	JOIN journey_result r ON r.tenant_id=a.tenant_id AND r.activation_id=a.id
	WHERE p.tenant_id=? AND p.proposal_id=?`, tenant, proposal).Scan(&raw, &payload, &res)
	if err != nil {
		return i, a, err
	}
	if json.Unmarshal([]byte(raw), &i) != nil || json.Unmarshal([]byte(payload), &a) != nil || json.Unmarshal([]byte(res), &a.Result) != nil || a.Result == nil || len(a.Result.Proposals) != 1 {
		return i, a, ErrStale
	}
	a.ProposalID = proposal
	return i, a, nil
}

func (s *Store) Outcome(ctx context.Context, i Instance) (*Outcome, error) {
	if i.OutcomeRef == "" {
		return nil, nil
	}
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT payload FROM journey_outcome WHERE tenant_id=? AND instance_id=?`, i.Tenant, i.ID).Scan(&raw); err != nil {
		return nil, err
	}
	var o Outcome
	if err := json.Unmarshal([]byte(raw), &o); err != nil {
		return nil, err
	}
	return &o, nil
}

// EvaluateOutcome returns no decision for incomplete or contradictory criteria.
func EvaluateOutcome(spec *schema.JourneyOutcomeSpec, f schema.ConditionEvaluationContext) string {
	if spec == nil {
		return ""
	}
	for _, code := range spec.RequiredEvidence {
		if f.Evidence[code] != schema.EvidenceValid {
			return ""
		}
	}
	result := ""
	for status, expr := range map[string]*schema.ConditionExpr{"completed": spec.Success, "failed": spec.Failure, "escalated": spec.Escalation, "cancelled": spec.Cancellation} {
		if expr == nil {
			continue
		}
		switch schema.EvaluateCondition(expr, f) {
		case schema.TruthUnknown:
			return ""
		case schema.TruthTrue:
			if result != "" {
				return ""
			}
			result = status
		}
	}
	return result
}

const PendingSync = "completion_pending_sync"

func (i Instance) AwaitingDecision() bool {
	return i.Waiting == "human_decision" || i.Waiting == PendingSync
}

func (i Instance) BoundTo(a Activation) bool {
	from := a.Package.Instance
	from.Revision++
	if i.Waiting == PendingSync {
		from.Revision++
	}
	from.Waiting, from.Status = i.Waiting, "waiting"
	return i.AwaitingDecision() && i == from
}

// DecisionReader verifies the bound proposal against authoritative domain records.
type DecisionReader func(context.Context, *sqlutil.Tx, Activation) (Decision, error)
type Decision struct {
	Returned bool
	Receipt  Receipt
}

func validReceipt(a Activation, r Receipt) bool {
	return r.ProposalID != "" && r.ProposalID == a.ProposalID && r.Command != "" && r.LogID != "" &&
		r.Approver != "" && r.Approver != a.Event.Actor && r.Version > 0 && r.Readback != nil
}

// Persist the observed readback in the action transaction, before attempting
// the independently retryable Outcome append.
func MarkApplied(ctx context.Context, tx *sqlutil.Tx, i Instance, a Activation, read DecisionReader) error {
	if i.Waiting != "human_decision" || !i.BoundTo(a) {
		return ErrStale
	}
	decision, err := read(ctx, tx, a)
	if err != nil {
		return err
	}
	if decision.Returned || !validReceipt(a, decision.Receipt) {
		return ErrStale
	}
	i.Revision++
	i.Waiting = PendingSync
	return recordEvent(ctx, tx, i, "applied", a.ProposalID, decision.Receipt)
}

// Internal delivery does not consume an external event cursor.
func (s *Store) Reconcile(ctx context.Context, i Instance, d schema.JourneyDef, f schema.ConditionEvaluationContext, event *Event, read DecisionReader) error {
	if !i.AwaitingDecision() || i.Release != Digest(d) || d.Outcome == nil {
		return ErrStale
	}
	var proposal string
	err := s.db.QueryRowContext(ctx, `SELECT p.proposal_id FROM journey_proposal p JOIN journey_activation a ON a.tenant_id=p.tenant_id AND a.id=p.activation_id AND a.instance_id=p.instance_id
	WHERE p.tenant_id=? AND p.instance_id=? ORDER BY a.revision DESC LIMIT 1`, i.Tenant, i.ID).Scan(&proposal)
	if err != nil {
		return err
	}
	current, a, err := s.Proposal(ctx, i.Tenant, proposal)
	if err != nil {
		return err
	}
	if current != i || !i.BoundTo(a) {
		return ErrStale
	}
	origin, key, payload := "decision", proposal, any(proposal)
	if event != nil {
		e := *event
		if err = s.prepareEvent(ctx, &i, &e); err != nil {
			return err
		}
		origin, key, payload = "external", e.Key, e
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	observed, err := read(ctx, tx, a)
	if err != nil {
		return err
	}
	if observed.Returned {
		if i.Waiting != "human_decision" {
			return ErrStale
		}
		i.Revision++
		i.Status, i.Waiting = "active", ""
		if err = recordEvent(ctx, tx, i, origin, key, payload); err != nil {
			return err
		}
		return tx.Commit()
	}
	rec := observed.Receipt
	if !validReceipt(a, rec) {
		return ErrStale
	}
	if i.Waiting == PendingSync {
		var raw string
		if err = tx.QueryRowContext(ctx, `SELECT payload FROM journey_event WHERE tenant_id=? AND instance_id=? AND origin='applied' AND dedup_key=? AND revision=?`, i.Tenant, i.ID, proposal, i.Revision).Scan(&raw); err != nil {
			return err
		}
		var original Receipt
		if err = json.Unmarshal([]byte(raw), &original); err != nil || Digest(original) != Digest(rec) {
			return ErrStale
		}
		rec = original
	}
	f.Stage = i.Stage
	f.ActionReceipts = map[string]string{"action://" + a.Result.Proposals[0].Action: "approved"}
	decision := EvaluateOutcome(d.Outcome, f)
	if decision == "" {
		return ErrStale
	}
	o := Outcome{ID: "jo_" + rand.Text(), Status: decision, ReleaseDigest: a.Package.ReleaseDigest, Activation: a.ID, DefinitionRelease: i.Release, PackageDigest: a.Package.PackageDigest, Receipt: rec, At: time.Now().UTC()}
	raw, err := json.Marshal(o)
	if err != nil {
		return err
	}
	i.Revision++
	i.Status, i.Waiting, i.OutcomeRef = decision, "", o.ID
	if err = recordEvent(ctx, tx, i, origin, key, payload); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO journey_outcome(tenant_id,instance_id,payload) VALUES(?,?,?)`, i.Tenant, i.ID, string(raw)); err != nil {
		return err
	}
	return tx.Commit()
}
