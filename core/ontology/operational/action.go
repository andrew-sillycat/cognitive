package operational

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

type ActionCommand struct {
	Tenant, Org, Actor, ProposalID, CommandID, Note string
	Authorize                                       func(action, kind, object string) bool
	// Runs once, after the authoritative receipt is written and before commit.
	OnApplied func(context.Context, *sqlutil.Tx) error
}
type ActionReceipt struct {
	*ChangeProposal
	CommandID string `json:"command_id"`
	LogID     string `json:"log_id"`
	TxSeq     int64  `json:"tx_seq"`
}

// ActionDecision is derived from a locked, published action. The transport
// supplies neither the patch nor its evidence.
type ActionDecision struct {
	RelationIDs, ContractIDs                   []string
	ActionID, Name, Version, Preflight, RuleID string
	RuleMatched                                bool
	Revision                                   int64
	Parameters, Basis, Changes                 json.RawMessage
	Anchor                                     SourceAnchorRef
}
type ActionRecheck func(context.Context, *sqlutil.Tx, *DDCase, *ChangeProposal, []*DocumentArtifact, string) (ActionDecision, error)
type transactionApplier interface {
	ApplyAction(context.Context, *sqlutil.Tx, *ChangeProposal, int64, logobject.Commit) (int64, error)
}

// AcceptAction uses the same case lock as sealing, assignment and rejection.
// The command key is scoped by the verified reviewer and case, even on retry.
func (c *Coordinator) AcceptAction(ctx context.Context, cmd ActionCommand, check ActionRecheck) (*ActionReceipt, error) {
	store, ok := c.store.(*SQLStore)
	applier, canApply := c.applier.(transactionApplier)
	if !ok || !canApply || check == nil || cmd.Actor == "" || cmd.CommandID == "" || cmd.Org == "" || cmd.Tenant == "" {
		return nil, ErrProposalWriteGateRequired
	}
	initial, err := store.GetProposal(ctx, cmd.Tenant, cmd.ProposalID)
	if err != nil {
		return nil, err
	}
	if initial == nil {
		return nil, ErrCaseNotFound
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	dd, err := store.lockCase(ctx, tx, cmd.Tenant, initial.CaseID)
	if err != nil {
		return nil, err
	}
	if dd.BranchOrgID != cmd.Org {
		return nil, ErrCrossBranchAccessDenied
	}
	p, err := getProposal(ctx, tx, cmd.Tenant, cmd.ProposalID)
	if err != nil {
		return nil, err
	}
	if p == nil || p.CaseID != dd.ID || !caseTarget(dd, p) || p.ProposedByKind != schema.ActorKindHuman || p.ProposedByID != dd.OwnerActorID {
		return nil, ErrProposalStateConflict
	}
	if err = verifyAssignedReviewerSoD(dd, p, cmd.Actor); err != nil {
		return nil, err
	}
	var raw, id string
	err = tx.QueryRowContext(ctx, "SELECT action_id,binding FROM action_proposal WHERE tenant_id=? AND proposal_id=?", cmd.Tenant, p.ID).Scan(&id, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProposalStateConflict
	}
	if err != nil {
		return nil, err
	}
	if cmd.Authorize == nil || !cmd.Authorize(id, p.TargetType, actionObject(p)) {
		return nil, ErrProposalWriteGateRequired
	}
	payload, err := json.Marshal([]string{p.ID, raw, cmd.Note})
	if err != nil {
		return nil, err
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(payload))
	receipt := &ActionReceipt{ChangeProposal: p, CommandID: cmd.CommandID}
	var previous string
	var version int64
	err = tx.QueryRowContext(ctx, `SELECT payload_hash,log_id,tx_seq,instance_rev FROM action_receipt
 WHERE tenant_id=? AND org_id=? AND actor_id=? AND case_id=? AND action_id=? AND command_id=?`,
		cmd.Tenant, cmd.Org, cmd.Actor, p.CaseID, id, cmd.CommandID).Scan(&previous, &receipt.LogID, &receipt.TxSeq, &version)
	if err == nil {
		if previous != digest || p.Status != schema.ProposalStatusAccepted || p.AppliedVersion != version || p.AdjudicatedByID != cmd.Actor {
			return nil, ErrProposalStateConflict
		}
		return receipt, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if dd.Status == schema.CaseStatusSealed {
		return nil, ErrCaseSealed
	}
	if p.Status != schema.ProposalStatusPending || dd.Status != schema.CaseStatusInReview && dd.Status != schema.CaseStatusMitigating {
		return nil, ErrProposalStateConflict
	}
	model, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if err = model.ValidateActionActor(id, schema.ActorKindHuman); err != nil {
		return nil, ErrHumanAdjudicationRequired
	}
	arts, err := ReadCaseArtifacts(ctx, tx, cmd.Tenant, p.CaseID)
	if err != nil {
		return nil, err
	}
	decision, err := check(ctx, tx, dd, p, arts, raw)
	if err != nil {
		return nil, err
	}
	if p.TargetKind == ProposalTargetRelation {
		if _, err = LockTermination(ctx, tx, p, decision.Revision); err != nil {
			return nil, err
		}
	}
	if decision.ActionID != id || decision.Revision < 1 || decision.Version == "" || model.Version == "" || c.models.CurrentModel() != model {
		return nil, ErrCaseChanged
	}
	if err = checkDecisionEvidence(spec, dd, arts, decision.Anchor, evaluateProposalGovernance(model, p).maxSourceAgeDays, c.nowFn()); err != nil {
		return nil, err
	}
	if !cmd.Authorize(id, p.TargetType, actionObject(p)) {
		return nil, ErrProposalWriteGateRequired
	}
	p.SourceAnchors = []SourceAnchorRef{decision.Anchor}
	p.ArtifactIDs = []string{decision.Anchor.ArtifactID}
	p.AdjudicatedByKind, p.AdjudicatedByID, p.AdjudicationNote = schema.ActorKindHuman, cmd.Actor, cmd.Note
	grantCtx, grant, err := mintProposalWriteGrant(ctx, p)
	if err != nil {
		return nil, err
	}
	receipt.LogID = rand.Text()
	grant.decision, grant.release = &decision, model
	commit := logobject.Commit{Tenant: cmd.Tenant, Actor: cmd.Actor, Ref: receipt.LogID, At: c.nowFn()}
	version, err = applier.ApplyAction(grantCtx, tx, p, decision.Revision, commit)
	if err != nil {
		return nil, err
	}
	if !grant.consumed.Load() || version != decision.Revision+1 {
		return nil, ErrProposalWriteGateRequired
	}
	if err = recordAction(ctx, tx, cmd, receipt, decision, model.Version, version, digest, commit.At); err != nil {
		return nil, err
	}
	if cmd.OnApplied != nil {
		if err = cmd.OnApplied(ctx, tx); err != nil {
			return nil, err
		}
	}
	// Return the exact database representation (including timestamp precision)
	// on both the initial delivery and any later replay.
	receipt.ChangeProposal, err = getProposal(ctx, tx, cmd.Tenant, p.ID)
	if err != nil {
		return nil, err
	}
	if receipt.ChangeProposal == nil || receipt.Status != schema.ProposalStatusAccepted || c.models.CurrentModel() != model {
		return nil, ErrCaseChanged
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return receipt, nil
}

func checkDecisionEvidence(spec schema.OperationalSpecDef, dd *DDCase, arts []*DocumentArtifact, anchor SourceAnchorRef, days int, now time.Time) error {
	if len(materialBlockers(spec, dd, arts, now)) > 0 || !anchor.HasCompleteFiveAnchors() {
		return ErrFiveAnchorsRequired
	}
	for _, a := range arts {
		if a.ID == anchor.ArtifactID && a.ContentHash == anchor.ContentHash && a.VerifiedFor(dd, now) && (days <= 0 || now.Before(a.CollectedAt.AddDate(0, 0, days))) {
			return nil
		}
	}
	return ErrArtifactInvalidOrUnauthorized
}

func recordAction(ctx context.Context, tx *sqlutil.Tx, cmd ActionCommand, r *ActionReceipt, d ActionDecision, model string, version int64, digest string, now time.Time) error {
	anchors, err := json.Marshal(r.SourceAnchors)
	if err != nil {
		return err
	}
	ids, err := json.Marshal(r.ArtifactIDs)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE op_change_proposal SET status=?,adjudicated_by_kind=?,adjudicated_by_id=?,adjudication_note=?,adjudicated_at=?,source_anchors=?,artifact_ids=?,applied_object_id=?,applied_version=? WHERE tenant_id=? AND case_id=? AND id=? AND status=?`,
		schema.ProposalStatusAccepted, schema.ActorKindHuman, cmd.Actor, cmd.Note, formatTime(now), string(anchors), string(ids), actionObject(r.ChangeProposal), version, cmd.Tenant, r.CaseID, r.ID, schema.ProposalStatusPending)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrProposalStateConflict
	}
	// This counter row remains locked until COMMIT. Sequence generators would
	// allow a later transaction to publish first or leave holes after rollback.
	err = tx.QueryRowContext(ctx, `INSERT INTO action_watermark(tenant_id,tx_seq) VALUES(?,1)
 ON CONFLICT(tenant_id) DO UPDATE SET tx_seq=action_watermark.tx_seq+1 RETURNING tx_seq`, cmd.Tenant).Scan(&r.TxSeq)
	if err != nil {
		return err
	}
	// Append the observed approval to the existing basis in the same transaction.
	// Keep the original rule run, anchors and versioned facts in their existing fields.
	var basis map[string]json.RawMessage
	if err = json.Unmarshal(d.Basis, &basis); err != nil || basis == nil {
		return derivation.ErrInvalid
	}
	rec := derivation.DerivationRecord{
		Schema: 1, Host: "action_log", RunID: r.LogID, Tenant: cmd.Tenant, DataTenant: cmd.Tenant, Org: cmd.Org, Actor: cmd.Actor, CaseID: r.CaseID,
		Stage: "formal", AsOf: now.UTC(), ExecutedAt: now.UTC(), ModelVersion: model, ScopeDigest: d.Preflight,
		Steps: []derivation.DerivationStep{{
			ID: r.ID, Key: derivation.AlignmentKey{Site: "accept", OperatorID: d.ActionID, TargetID: actionObject(r.ChangeProposal), RelationIDs: d.RelationIDs, ContractIDs: d.ContractIDs},
			Version: d.Version, Status: derivation.Evaluated, EvidenceIDs: r.ArtifactIDs,
			Inputs: map[string]derivation.Input{
				"verified_rule": {Value: derivation.Value{Type: "rule", Text: d.RuleID}, Source: "decision_basis.rule"},
				"proposal":      {Value: derivation.Value{Type: "proposal", Text: r.ID}, Source: "action_proposal"},
			},
			Outputs: map[string]derivation.Value{"approved": {Type: "boolean", Text: "true"}},
		}},
	}
	if err = rec.Validate(); err != nil {
		return err
	}
	basis["derivation"], err = json.Marshal(rec)
	if err != nil {
		return err
	}
	d.Basis, err = json.Marshal(basis)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO action_log(log_id,action_id,action_name,capability_id,capability_run_id,triggered_by_rule,status,verdict,reason,approver,evidence_refs,occurred_at,
 tenant_id,org_id,actor_id,case_id,command_id,tx_seq,model_version,action_version,preflight_digest,typed_parameters,decision_basis,atomic_changeset,summary_template)
 VALUES(?,?,?,?,?,?,'applied','approved',?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.LogID, d.ActionID, d.Name, "scene_action", r.ID, d.RuleID, cmd.Note, cmd.Actor, string(ids), formatTime(now),
		cmd.Tenant, cmd.Org, cmd.Actor, r.CaseID, cmd.CommandID, r.TxSeq, model, d.Version, d.Preflight, string(d.Parameters), string(d.Basis), string(d.Changes), d.Name)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO action_receipt(tenant_id,org_id,actor_id,case_id,action_id,command_id,payload_hash,proposal_id,log_id,tx_seq,instance_rev) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		cmd.Tenant, cmd.Org, cmd.Actor, r.CaseID, d.ActionID, cmd.CommandID, digest, r.ID, r.LogID, r.TxSeq, version)
	if err != nil {
		return err
	}
	payload := map[string]any{"log_id": r.LogID, "tenant_id": cmd.Tenant, "tx_seq": r.TxSeq, "instance_rev": version}
	payload[r.TargetKind+"_id"] = actionObject(r.ChangeProposal)
	event, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO action_outbox(delivery_key,tenant_id,tx_seq,log_id,payload) VALUES(?,?,?,?,?)`, "action:"+r.LogID, cmd.Tenant, r.TxSeq, r.LogID, string(event))
	return err
}
