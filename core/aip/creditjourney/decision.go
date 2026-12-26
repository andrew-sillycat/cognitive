package creditjourney

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	j "dintal.io/harvest/foundry/journeyruntime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// ReadDecision runs both in the approval transaction and during recovery.
// Older approvals without a captured receipt must still match the exact revision.
func (x *Projection) ReadDecision(ctx context.Context, tx *sqlutil.Tx, a j.Activation) (j.Decision, error) {
	var d j.Decision
	i := a.Package.Instance
	prop := a.Result.Proposals[0]
	if i.Case != x.dd.ID || i.Asset != x.Facts.Subject.ID || prop.Target != x.dd.SubjectEntityID || prop.Action != marginAction {
		return d, j.ErrStale
	}
	var status string
	err := tx.QueryRowContext(ctx, `SELECT status FROM op_change_proposal
		WHERE tenant_id=? AND case_id=? AND id=? AND target_entity_id=? AND proposed_by_id=?`,
		i.Tenant, i.Case, a.ProposalID, prop.Target, a.Event.Actor).Scan(&status)
	if err != nil {
		return d, err
	}
	if status == schema.ProposalStatusRejected || status == schema.ProposalStatusSuperseded {
		d.Returned = true
		return d, nil
	}
	if status != schema.ProposalStatusAccepted {
		return d, j.ErrStale
	}
	r := &d.Receipt
	r.ProposalID = a.ProposalID
	var rev int64
	var raw []byte
	err = tx.QueryRowContext(ctx, `SELECT r.log_id,r.command_id,r.actor_id,r.instance_rev,e.instance_rev,e.props
		FROM action_receipt r JOIN op_change_proposal p ON p.tenant_id=r.tenant_id AND p.id=r.proposal_id
		 AND p.case_id=r.case_id AND p.applied_version=r.instance_rev AND p.adjudicated_by_id=r.actor_id
		JOIN entity e ON e.tenant_id=r.tenant_id AND e.id=p.applied_object_id AND e.entity_type='CreditFacility' AND e.lifecycle_state='active'
		WHERE r.tenant_id=? AND r.org_id=? AND r.case_id=? AND r.proposal_id=? AND r.action_id=? AND e.id=? FOR SHARE OF e`,
		i.Tenant, x.scope.Org, i.Case, a.ProposalID, prop.Action, prop.Target).Scan(&r.LogID, &r.Command, &r.Approver, &r.Version, &rev, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return d, j.ErrStale
	}
	if err != nil {
		return d, err
	}
	if rev < r.Version || rev != r.Version && !x.recovering || r.Approver != x.Reviewer() {
		return d, j.ErrStale
	}
	var current struct {
		Scope    string `json:"scope"`
		Exposure int64  `json:"exposure_amount_fen"`
		Margin   int64  `json:"margin_ratio_bps"`
	}
	if json.Unmarshal(raw, &current) != nil || current.Scope != "our_bank_existing" ||
		j.Digest(current.Exposure) != j.Digest(prop.Parameters["adjusted_exposure_fen"]) ||
		j.Digest(current.Margin) != j.Digest(prop.Parameters["supplement_margin_bps"]) {
		return d, j.ErrStale
	}
	r.Readback = map[string]any{"scope": current.Scope, "exposure_amount_fen": current.Exposure, "margin_ratio_bps": current.Margin}
	return d, nil
}
