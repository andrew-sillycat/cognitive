package operational

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// SubmitCaseProposal shares the case lock with sealing. The caller records
// the request receipt in the very same transaction, never on another DB.
func (c *Coordinator) SubmitCaseProposal(ctx context.Context, p *ChangeProposal, expected *DDCase, reserve func(*sqlutil.Tx) error) error {
	store, ok := c.store.(*SQLStore)
	if !ok || expected == nil || reserve == nil || p == nil || p.ProposedByKind != schema.ActorKindHuman {
		return validationErr("SQL case and receipt required")
	}
	out, err := c.prepareProposal(ctx, p)
	if err != nil {
		return err
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	locked, err := store.lockUnsealedCaseForSeal(ctx, tx, out.TenantID, out.CaseID)
	if err != nil {
		return err
	}
	if branch, present := CallerBranchFromContext(ctx); !present || branch == "" || branch != locked.BranchOrgID {
		return ErrCrossBranchAccessDenied
	}
	if locked.OwnerActorID != expected.OwnerActorID || locked.SubjectEntityID != expected.SubjectEntityID || locked.OwnerActorID != out.ProposedByID || !caseTarget(locked, out) ||
		locked.BranchOrgID != expected.BranchOrgID || locked.ID != expected.ID || locked.TenantID != expected.TenantID ||
		locked.Status != expected.Status || locked.ReviewerActorID != expected.ReviewerActorID || !locked.UpdatedAt.Equal(expected.UpdatedAt) {
		return ErrCaseChanged
	}
	if err := reserve(tx); err != nil {
		return err
	}
	if err := insertProposalTx(ctx, tx, out); err != nil {
		return err
	}
	return tx.Commit()
}

var ErrCaseChanged = errors.New("case changed after preflight")

func materialBlockers(spec schema.OperationalSpecDef, dd *DDCase, arts []*DocumentArtifact, at time.Time) []string {
	var missing []string
	for _, code := range spec.CasePolicy.RequiredMaterials {
		if !slices.ContainsFunc(arts, func(a *DocumentArtifact) bool {
			return a.TenantID == dd.TenantID && a.CaseID == dd.ID && a.MaterialCode == code &&
				a.Status == schema.ArtifactStatusValid && !a.IsExpiredAt(at) &&
				a.Metadata["verified_by"] != "" && a.Metadata["verified_by"] == dd.ReviewerActorID && dd.ReviewerActorID != dd.OwnerActorID &&
				a.Metadata["verified_hash"] == a.ContentHash && a.Metadata["verified_at"] != ""
		}) {
			missing = append(missing, fmt.Sprintf("必需材料 %s 缺失、未由当前复核人核验或已过期", code))
		}
	}
	return missing
}

// VerifyArtifact records a human review of the exact content hash presented
// by the reviewer. Uploading a document cannot attest to its own validity.
func (c *Coordinator) VerifyArtifact(ctx context.Context, tenant, caseID, artifactID, hash, actor string) error {
	model, spec, err := c.activeSpec()
	if err != nil {
		return err
	}
	if _, err = c.mustMutableCase(ctx, spec, tenant, caseID); err != nil {
		return err
	}
	store, ok := c.store.(*SQLStore)
	if !ok {
		return validationErr("SQL store required for verification")
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	dd, err := store.lockUnsealedCaseForSeal(ctx, tx, tenant, caseID)
	if err != nil {
		return err
	}
	if org, ok := CallerBranchFromContext(ctx); !ok || org == "" || org != dd.BranchOrgID {
		return ErrCrossBranchAccessDenied
	}
	if actor == "" || actor != dd.ReviewerActorID || actor == dd.OwnerActorID {
		return ErrSoDViolation
	}
	arts, err := ReadCaseArtifacts(ctx, tx, tenant, caseID)
	if err != nil {
		return err
	}
	now := c.nowFn()
	for _, a := range arts {
		if a.ID != artifactID || a.ContentHash != hash || a.IsExpiredAt(now) || !(slices.Contains(spec.CasePolicy.RequiredMaterials, a.MaterialCode) || slices.ContainsFunc(model.MaterialCatalog, func(m schema.MaterialSpecDef) bool { return m.Code == a.MaterialCode })) {
			continue
		}
		if a.Status != schema.ArtifactStatusUploaded && a.Status != schema.ArtifactStatusParsed && a.Status != schema.ArtifactStatusValid {
			continue
		}
		if a.Status == schema.ArtifactStatusValid && a.Metadata["verified_by"] == actor && a.Metadata["verified_hash"] == hash && a.Metadata["verified_at"] != "" {
			return nil
		}
		if a.Metadata == nil {
			a.Metadata = map[string]string{}
		}
		a.Metadata["verified_by"], a.Metadata["verified_hash"], a.Metadata["verified_at"] = actor, hash, formatTime(now)
		raw, err := json.Marshal(a.Metadata)
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE op_document_artifact SET status=?,metadata_json=?,updated_at=? WHERE tenant_id=? AND case_id=? AND id=? AND content_hash=?`, schema.ArtifactStatusValid, string(raw), formatTime(now), tenant, caseID, artifactID, hash)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return ErrArtifactInvalidOrUnauthorized
		}
		return tx.Commit()
	}
	return ErrArtifactInvalidOrUnauthorized
}
