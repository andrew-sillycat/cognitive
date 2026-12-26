package journeyruntime

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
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

// Reconcile is retryable after a crash between action commit and goal update.
// Receipt lookup is anchored to the proposal, never just the shared facility.
func (s *Store) Reconcile(ctx context.Context, i Instance, d schema.JourneyDef, f schema.ConditionEvaluationContext, org, facility string, values map[string]any) error {
	if i.Waiting != "human_decision" || i.Release != Digest(d) || d.Outcome == nil {
		return ErrStale
	}
	var rec Receipt
	var action, status string
	err := s.db.QueryRowContext(ctx, `SELECT p.proposal_id,c.status FROM journey_proposal p JOIN op_change_proposal c ON c.tenant_id=p.tenant_id AND c.id=p.proposal_id
	JOIN journey_activation a ON a.tenant_id=p.tenant_id AND a.id=p.activation_id
	WHERE p.tenant_id=? AND p.instance_id=? AND c.case_id=? AND a.revision=?`, i.Tenant, i.ID, i.Case, i.Revision-1).Scan(&rec.ProposalID, &status)
	if err != nil {
		return err
	}
	if status == schema.ProposalStatusRejected || status == schema.ProposalStatusSuperseded {
		i.Revision++
		i.Status, i.Waiting = "active", ""
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if err = cas(ctx, tx, i, 0); err != nil {
			return err
		}
		return tx.Commit()
	}
	_, a, err := s.Proposal(ctx, i.Tenant, rec.ProposalID)
	if err != nil {
		return err
	}
	prop := a.Result.Proposals[0]
	if prop.Target != facility || a.Package.Instance.Case != i.Case || a.Package.Instance.Asset != i.Asset {
		return ErrStale
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT r.log_id,r.command_id,r.actor_id,r.instance_rev,r.action_id FROM action_receipt r
	JOIN entity e ON e.tenant_id=r.tenant_id AND e.id=? AND e.instance_rev=r.instance_rev
	WHERE r.tenant_id=? AND r.org_id=? AND r.case_id=? AND r.proposal_id=?`, facility, i.Tenant, org, i.Case, rec.ProposalID).Scan(&rec.LogID, &rec.Command, &rec.Approver, &rec.Version, &action)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrStale
	}
	if err != nil {
		return err
	}
	if action != prop.Action || rec.Approver == "" || rec.Approver == a.Event.Actor || status != schema.ProposalStatusAccepted {
		return ErrStale
	}
	rec.Readback = map[string]any{"scope": values["scope"], "margin_ratio_bps": values["margin_ratio_bps"], "exposure_amount_fen": values["exposure_amount_fen"]}
	for field, param := range map[string]string{"exposure_amount_fen": "adjusted_exposure_fen", "margin_ratio_bps": "supplement_margin_bps"} {
		if values[field] == nil || Digest(values[field]) != Digest(prop.Parameters[param]) {
			return ErrStale
		}
	}
	f.Stage = i.Stage
	f.ActionReceipts = map[string]string{"action://" + action: "approved"}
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
	if err = cas(ctx, tx, i, 1); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO journey_outcome(tenant_id,instance_id,payload) VALUES(?,?,?)`, i.Tenant, i.ID, string(raw)); err != nil {
		return err
	}
	return tx.Commit()
}
