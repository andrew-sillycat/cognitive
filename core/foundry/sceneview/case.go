package sceneview

import (
	"context"
	"errors"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

type CaseChoice struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// RequireExistingCase is enabled only by server assembly, never by the request.
func (pub *Published) RequireExistingCase(ops *operational.Coordinator, authorize func(action, kind, id string) bool) {
	pub.caseOps = ops
	pub.canReadAction = authorize
}
func (pub *Published) owns(dd *operational.DDCase, record string) bool {
	return dd != nil && dd.TenantID == pub.scope.Tenant && dd.BranchOrgID == pub.scope.Org &&
		dd.OwnerActorID == pub.scope.User && dd.SubjectEntityID == record && record != ""
}
func (pub *Published) caseChoices(ctx context.Context, record string) ([]CaseChoice, error) {
	cases, err := pub.caseOps.ListCasesForBranch(ctx, pub.scope.Tenant, pub.scope.Org)
	if err != nil {
		return nil, err
	}
	out := []CaseChoice{}
	for _, dd := range cases {
		if pub.owns(dd, record) && dd.Status != schema.CaseStatusSealed {
			out = append(out, CaseChoice{dd.ID, dd.Title, dd.Status})
		}
	}
	return out, nil
}

func (pub *Published) selectedCase(ctx context.Context, detail Detail, id string) (*operational.DDCase, error) {
	if pub.caseOps == nil {
		if id != "" {
			return nil, ErrInvalid
		}
		return nil, nil
	}
	if id == "" {
		return nil, fmt.Errorf("%w：请先选择本次办理的尽调案号", ErrInvalid)
	}
	if detail.tenant != pub.scope.Tenant || !pub.CanExecuteActions {
		return nil, ErrNotFound
	}
	dd, err := pub.caseOps.GetCaseForBranch(ctx, detail.tenant, pub.scope.Org, id)
	if err != nil && !errors.Is(err, operational.ErrCaseNotFound) && !errors.Is(err, operational.ErrCrossBranchAccessDenied) {
		return nil, err
	}
	if err != nil || !pub.owns(dd, detail.Record.ID) {
		return nil, ErrNotFound
	}
	if dd.Status == schema.CaseStatusSealed {
		return nil, ErrDrift
	}
	return dd, nil
}

func (pub *Published) submitExisting(ctx context.Context, dd *operational.DDCase, detail Detail, result ActionResult, digest, encoded, expectedFacts string, plan actionPlan, params map[string]any, bind func(*sqlutil.Tx, string) error) (ActionResult, error) {
	scope := pub.scope
	patch := map[string]any{}
	for _, edit := range result.PlannedEdits {
		patch[edit.Property] = edit.Value
	}
	proposal := &operational.ChangeProposal{ID: result.ProposalID, TenantID: dd.TenantID, CaseID: dd.ID, TargetKind: operational.ProposalTargetEntity, TargetType: pub.View.Entity, TargetEntityID: detail.Record.ID, ProposedByKind: schema.ActorKindHuman, ProposedByID: scope.User, PatchProps: patch}
	err := pub.caseOps.SubmitCaseProposal(operational.WithCallerBranch(ctx, scope.Org), proposal, dd, func(tx *sqlutil.Tx) error {
		if pub.service.snap.CurrentModel() != pub.model {
			return ErrConflict
		}
		current, err := pub.factsDigest(ctx, tx, detail, plan, dd)
		if err != nil {
			return err
		}
		if current != expectedFacts {
			return ErrDrift
		}
		res, err := tx.ExecContext(ctx, reserveRequestSQL, scope.Tenant, scope.Org, scope.User, result.RequestKey, pub.Base, pub.View.ID, pub.View.Revision, digest, dd.TenantID, encoded)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrReplay
		}
		if bind != nil {
			if err := bind(tx, result.ProposalID); err != nil {
				return err
			}
		}
		if result.ActionID == confirmLTV {
			return pub.bindAction(ctx, tx, dd, result, params, digest, expectedFacts)
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrReplay) {
			prior, e := pub.Request(ctx, pub.caseOps, result.RequestKey, digest)
			if !errors.Is(e, ErrNotFound) {
				return prior, e
			}
		}
		if errors.Is(err, operational.ErrCaseChanged) || errors.Is(err, operational.ErrCaseSealed) {
			return ActionResult{}, ErrDrift
		}
		return ActionResult{}, err
	}
	return result, nil
}
