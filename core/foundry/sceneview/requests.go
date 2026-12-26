package sceneview

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

const reserveRequestSQL = `INSERT INTO scene_view_action_request
 (tenant_id,org_id,user_id,scoped_key,base_digest,view_id,revision,preflight_digest,proposal_tenant,result)
 VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`

const requestSchema = `CREATE TABLE IF NOT EXISTS scene_view_action_request (
 tenant_id TEXT NOT NULL, org_id TEXT NOT NULL, user_id TEXT NOT NULL, scoped_key TEXT NOT NULL,
 base_digest TEXT NOT NULL, view_id TEXT NOT NULL, revision BIGINT NOT NULL,
 preflight_digest TEXT NOT NULL UNIQUE, proposal_tenant TEXT NOT NULL, result TEXT NOT NULL,
 PRIMARY KEY(tenant_id,org_id,user_id,scoped_key))`

var (
	requestKey   = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
	ErrPreflight = errors.New("预检凭证无效或已过期，请重新预检")
	ErrDrift     = errors.New("记录在预检后已发生变更，请重新预检后再提交")
	ErrReplay    = errors.New("请求键或预检凭证已使用")
)

func validKey(key string) bool { return requestKey.MatchString(key) && key != "." && key != ".." }

func (pub *Published) plan(id string) (actionPlan, error) {
	if pub.scope.User == "" || pub.View.Source != "instances" || !slices.Contains(pub.View.Actions, id) {
		return actionPlan{}, ErrNotFound
	}
	return pub.catalog.entity(pub.View.Entity).action(pub.model, pub.View, id)
}

func (pub *Published) factsDigest(ctx context.Context, db sqlutil.Executor, detail Detail, plan actionPlan, dd *operational.DDCase) (string, error) {
	if dd != nil && plan.definition.ID == confirmLTV {
		digest, _, err := pub.actionFacts(ctx, db, dd, detail, plan)
		return digest, err
	}
	var hash string
	err := db.QueryRowContext(ctx, `SELECT content_hash FROM entity WHERE tenant_id=? AND entity_type=? AND id=? AND lifecycle_state='active'`, detail.tenant, pub.View.Entity, detail.Record.ID).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrDrift
	}
	if err != nil {
		return "", err
	}
	if dd != nil {
		return pub.service.sign("case-facts", dd, detail.tenant, hash, detail.raw.Values, detail.Linked, plan.gates), nil
	}
	return pub.service.sign("facts", detail.tenant, hash, detail.raw.Values, detail.Linked, plan.gates), nil
}

func (pub *Published) signature(recordID, actionID, caseID string, params map[string]any, claims string) string {
	if caseID != "" {
		claims = pub.service.sign("case", caseID, claims)
	}
	return pub.service.sign("preflight", pub.scope.Tenant, pub.scope.Org, pub.scope.User, pub.Base, pub.View.ID, pub.View.Revision, recordID, actionID, params, claims)
}

func (pub *Published) Validate(ctx context.Context, recordID, actionID string, input ActionInput) (ActionResult, error) {
	plan, err := pub.plan(actionID)
	if err != nil {
		return ActionResult{}, err
	}
	detail, err := pub.facts(ctx, pub.View, recordID)
	if err != nil {
		return ActionResult{}, err
	}
	dd, err := pub.selectedCase(ctx, detail, input.CaseID)
	if err != nil {
		return ActionResult{}, err
	}
	result := pub.validate(ctx, detail, plan, input.Parameters, false)
	result.CaseID = input.CaseID
	if result.Valid {
		digest, err := pub.factsDigest(ctx, pub.service.db, detail, plan, dd)
		if err != nil {
			return ActionResult{}, err
		}
		expires := time.Now().UTC().Add(5 * time.Minute)
		claims := fmt.Sprintf("%d.%s.%s", expires.Unix(), rand.Text(), digest)
		result.PreflightToken = claims + "." + pub.signature(recordID, actionID, input.CaseID, input.Parameters, claims)
		result.ExpiresAt = expires.Format(time.RFC3339)
	}
	return result, nil
}

func (pub *Published) Request(ctx context.Context, ops *operational.Coordinator, key, digest string) (ActionResult, error) {
	var result ActionResult
	if !validKey(key) || pub.scope.User == "" {
		return result, ErrInvalid
	}
	var stored, tenant, encoded string
	err := pub.service.db.QueryRowContext(ctx, `SELECT preflight_digest,proposal_tenant,result FROM scene_view_action_request
 WHERE tenant_id=? AND org_id=? AND user_id=? AND scoped_key=? AND base_digest=? AND view_id=? AND revision=?`, pub.scope.Tenant, pub.scope.Org, pub.scope.User, key, pub.Base, pub.View.ID, pub.View.Revision).Scan(&stored, &tenant, &encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrNotFound
	}
	if err != nil {
		return result, err
	}
	if digest != "" && digest != stored {
		return result, ErrReplay
	}
	if err = json.Unmarshal([]byte(encoded), &result); err != nil {
		return result, err
	}
	if !slices.Contains(pub.View.Actions, result.ActionID) {
		return ActionResult{}, ErrNotFound
	}
	proposal, err := ops.Store().GetProposal(ctx, tenant, result.ProposalID)
	if err != nil {
		return result, err
	}
	if proposal == nil {
		return result, ErrReplay
	}
	if result.CaseID != "" {
		if pub.canReadAction == nil || !pub.canReadAction(result.ActionID, proposal.TargetType, proposal.TargetEntityID) {
			return ActionResult{}, ErrNotFound
		}
		dd, e := ops.GetCaseForBranch(ctx, tenant, pub.scope.Org, result.CaseID)
		if e != nil || !pub.CanExecuteActions || !pub.owns(dd, proposal.TargetEntityID) || proposal.CaseID != dd.ID || proposal.ProposedByID != pub.scope.User {
			return ActionResult{}, ErrNotFound
		}
	}
	switch proposal.Status {
	case schema.ProposalStatusAccepted:
		result.Status = "COMPLETED"
	case schema.ProposalStatusApplying:
		result.Status = "IN_FLIGHT"
	case schema.ProposalStatusRejected, schema.ProposalStatusSuperseded:
		result.Status = "REJECTED"
	}
	return result, nil
}

func (pub *Published) Apply(ctx context.Context, ops *operational.Coordinator, recordID, actionID, key string, input ActionInput) (ActionResult, error) {
	return pub.apply(ctx, ops, recordID, actionID, key, input, nil)
}

// SubmitBound records a server-side causation link in the signed case transaction.
func (pub *Published) SubmitBound(ctx context.Context, recordID, actionID, key string, input ActionInput, bind func(*sqlutil.Tx, string) error) (ActionResult, error) {
	if pub.caseOps == nil || bind == nil || input.CaseID == "" || actionID != confirmLTV {
		return ActionResult{}, ErrInvalid
	}
	return pub.apply(ctx, pub.caseOps, recordID, actionID, key, input, bind)
}

func (pub *Published) apply(ctx context.Context, ops *operational.Coordinator, recordID, actionID, key string, input ActionInput, bind func(*sqlutil.Tx, string) error) (ActionResult, error) {
	if !validKey(key) {
		return ActionResult{}, fmt.Errorf("%w：需要合法的 Idempotency-Key", ErrInvalid)
	}
	plan, err := pub.plan(actionID)
	if err != nil {
		return ActionResult{}, err
	}
	if (pub.caseOps != nil) != (input.CaseID != "") {
		return ActionResult{}, ErrPreflight
	}
	parts := strings.SplitN(input.PreflightToken, ".", 4)
	if len(parts) != 4 {
		return ActionResult{}, ErrPreflight
	}
	expires, err := strconv.ParseInt(parts[0], 10, 64)
	signature := pub.signature(recordID, actionID, input.CaseID, input.Parameters, strings.Join(parts[:3], "."))
	if err != nil || !hmac.Equal([]byte(signature), []byte(parts[3])) {
		return ActionResult{}, ErrPreflight
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(input.PreflightToken)))
	if previous, err := pub.Request(ctx, ops, key, digest); !errors.Is(err, ErrNotFound) {
		return previous, err
	}
	if time.Now().Unix() >= expires {
		return ActionResult{}, ErrPreflight
	}
	detail, err := pub.facts(ctx, pub.View, recordID)
	if errors.Is(err, ErrNotFound) {
		return ActionResult{}, ErrDrift
	}
	if err != nil {
		return ActionResult{}, err
	}
	dd, err := pub.selectedCase(ctx, detail, input.CaseID)
	if err != nil {
		return ActionResult{}, err
	}
	facts, err := pub.factsDigest(ctx, pub.service.db, detail, plan, dd)
	if err != nil {
		return ActionResult{}, err
	}
	if !hmac.Equal([]byte(facts), []byte(parts[2])) {
		return ActionResult{}, ErrDrift
	}
	result := pub.validate(ctx, detail, plan, input.Parameters, true)
	if !result.Valid {
		return result, fmt.Errorf("%w：%s", ErrInvalid, strings.Join(result.Violations, "、"))
	}
	if pub.service.snap.CurrentModel() != pub.model {
		return result, ErrConflict
	}
	result.CaseID = input.CaseID
	result.RequestKey, result.ProposalID, result.Status = key, "PROP_"+rand.Text(), "PENDING_APPROVAL"
	encoded, err := json.Marshal(result)
	if err != nil {
		return result, err
	}
	scope := pub.scope
	if dd != nil {
		return pub.submitExisting(ctx, dd, detail, result, digest, string(encoded), facts, plan, input.Parameters, bind)
	}
	reserved, err := pub.service.db.ExecContext(ctx, reserveRequestSQL, scope.Tenant, scope.Org, scope.User, key, pub.Base, pub.View.ID, pub.View.Revision, digest, detail.tenant, string(encoded))
	if err != nil {
		return result, err
	}
	count, err := reserved.RowsAffected()
	if err != nil {
		return result, err
	}
	if count != 1 {
		return result, ErrReplay
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	finish = operational.WithCallerBranch(finish, scope.Org)
	actor := "user:" + scope.User
	patch := map[string]any{}
	for _, edit := range result.PlannedEdits {
		patch[edit.Property] = edit.Value
	}
	dd, err = ops.CreateCase(finish, &operational.DDCase{ID: "SCENE_" + rand.Text(), TenantID: detail.tenant, BranchOrgID: scope.Org, SubjectEntityID: recordID, Title: plan.name(), OwnerActorID: actor})
	if err == nil {
		_, err = ops.SubmitProposal(finish, &operational.ChangeProposal{ID: result.ProposalID, TenantID: detail.tenant, CaseID: dd.ID, TargetKind: operational.ProposalTargetEntity, TargetType: pub.View.Entity, TargetEntityID: recordID, ProposedByKind: schema.ActorKindHuman, ProposedByID: actor, PatchProps: patch})
	}
	if err != nil {
		if proposal, readErr := ops.Store().GetProposal(finish, detail.tenant, result.ProposalID); readErr == nil && proposal == nil {
			_, releaseErr := pub.service.db.ExecContext(finish, `DELETE FROM scene_view_action_request WHERE preflight_digest=?`, digest)
			return ActionResult{}, errors.Join(err, releaseErr)
		}
		return ActionResult{}, err
	}
	return result, nil
}
