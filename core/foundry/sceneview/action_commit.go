package sceneview

import (
	"bytes"
	"context"
	"crypto/hmac"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"dintal.io/harvest/foundry/instances"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/pipeline"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

const confirmLTV = "confirm_collateral_ltv_margin"

// The pending proposal is an immutable reference to the approved input, not
// a client-authored patch. The second signature survives the preflight TTL.
type actionBinding struct {
	Base, View, Preflight, Facts, Request, Proposal, Case, Org, Owner, Record string
	Revision                                                                  int
	Parameters                                                                map[string]any
	Edits                                                                     []Edit
	Runs                                                                      []RuleRun
}
type envelope struct {
	Binding   actionBinding
	Signature string
}

func (pub *Published) bindAction(ctx context.Context, tx *sqlutil.Tx, dd *operational.DDCase, result ActionResult, params map[string]any, digest, facts string) error {
	b := actionBinding{
		Base: pub.Base, View: pub.View.ID, Revision: pub.View.Revision,
		Preflight: digest, Facts: facts, Request: result.RequestKey, Proposal: result.ProposalID,
		Case: dd.ID, Org: dd.BranchOrgID, Owner: dd.OwnerActorID, Record: dd.SubjectEntityID,
		Parameters: params, Edits: result.PlannedEdits, Runs: result.RuleRuns,
	}
	raw, err := json.Marshal(envelope{b, pub.service.sign("pending-action-v1", dd.TenantID, result.ActionID, b)})
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO action_proposal(tenant_id,proposal_id,action_id,binding) VALUES(?,?,?,?)`, dd.TenantID, result.ProposalID, result.ActionID, string(raw))
	return err
}

type bindingVersions struct {
	Entity, Case, View, Rule           int64
	RuleDigest, ViewDigest, EntityHash string
	Edges                              []edgeVersion
	Materials                          []*operational.DocumentArtifact
}
type edgeVersion struct {
	ID, Source, Type, From, Until, Relation string
	Revision, Endpoint                      int64
}

// Read the signed inputs and the revisions used for the write together.
func (pub *Published) actionFacts(ctx context.Context, q sqlutil.Executor, dd *operational.DDCase, detail Detail, plan actionPlan) (string, bindingVersions, error) {
	dep, err := pub.dependencies(ctx, q, dd, detail, plan)
	if err != nil {
		return "", dep, err
	}
	digest := pub.service.sign("case-action-v1", dd, detail.tenant, detail.raw.Values, detail.Linked, plan.definition, plan.gates, dep)
	return digest, dep, nil
}

func (pub *Published) dependencies(ctx context.Context, q sqlutil.Executor, dd *operational.DDCase, detail Detail, plan actionPlan) (bindingVersions, error) {
	var v bindingVersions
	if len(plan.gates) != 1 || plan.gates[0].Option.Ref != "RULE_FACILITY_COLLATERAL_LTV" || pub.View.Entity != "CreditFacility" {
		return v, ErrDrift
	}
	rule := plan.gates[0].Option
	var payload, definition string
	query := `SELECT e.instance_rev,e.content_hash,c.instance_rev,s.revision,s.definition,a.revision,l.payload
 FROM entity e JOIN op_dd_case c ON c.tenant_id=e.tenant_id AND c.subject_entity_id=e.id
 JOIN scene_view s ON s.tenant_id=c.tenant_id AND s.org_id=c.branch_org_id
 JOIN ontology_logic_active a ON a.space_id=? AND a.id=? AND a.version=?
 JOIN ontology_logic_version l ON l.space_id=a.space_id AND l.id=a.id AND l.version=a.version
 WHERE e.tenant_id=? AND e.id=? AND e.entity_type=? AND e.lifecycle_state='active' AND c.id=? AND s.view_id=? AND s.base_digest=?`
	if _, ok := q.(*sqlutil.Tx); ok {
		query += " FOR SHARE OF s,a,l"
	}
	err := q.QueryRowContext(ctx, query,
		pub.scope.Namespace(), rule.Ref, rule.Version, dd.TenantID, dd.SubjectEntityID, pub.View.Entity, dd.ID, pub.View.ID, pub.Base).Scan(&v.Entity, &v.EntityHash, &v.Case, &v.View, &definition, &v.Rule, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrDrift
	}
	if err != nil {
		return v, err
	}
	if v.Entity < 1 || v.Case < 1 || v.Rule < 1 || v.View < 1 {
		return v, ErrDrift
	}
	v.RuleDigest, v.ViewDigest = pub.service.sign(payload), pub.service.sign(definition)
	v.Materials, err = operational.ReadCaseArtifacts(ctx, q, dd.TenantID, dd.ID)
	if err != nil {
		return v, err
	}
	// Include every active endpoint that can influence the published projection.
	rows, err := q.QueryContext(ctx, `SELECT r.relation_id,r.instance_rev,e.id,e.entity_type,e.instance_rev,r.relation_type,
 CAST(r.effective_from AS TEXT),COALESCE(CAST(r.effective_to AS TEXT),'')
 FROM entity_relation r JOIN entity e ON e.id=r.from_entity_id AND e.tenant_id=r.tenant_id
 WHERE r.tenant_id=? AND r.to_entity_id=? AND r.relation_type IN ('facility_mitigation','credit_obligation')
 AND r.lifecycle_state='active' AND r.review_state='approved' AND e.lifecycle_state='active' ORDER BY r.relation_id`, dd.TenantID, dd.SubjectEntityID)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	now := time.Now().UTC()
	linked := detail.Linked["collateral"]
	count := 0
	for rows.Next() {
		var e edgeVersion
		if err = rows.Scan(&e.ID, &e.Revision, &e.Source, &e.Type, &e.Endpoint, &e.Relation, &e.From, &e.Until); err != nil {
			return v, err
		}
		if e.Revision < 1 || e.Endpoint < 1 {
			return v, ErrDrift
		}
		v.Edges = append(v.Edges, e)
		if e.Type != "CollateralAsset" || e.Relation != "facility_mitigation" {
			continue
		}
		count++
		start := operational.ParseStoredTimestamp(e.From)
		if linked.Truncated || len(linked.Records) != 1 || linked.Records[0].ID != e.Source || start.IsZero() || start.After(now) || e.Until != "" && !now.Before(operational.ParseStoredTimestamp(e.Until)) {
			return v, ErrDrift
		}
	}
	if err = rows.Err(); err != nil {
		return v, err
	}
	if count != 1 {
		return v, ErrDrift
	}
	return v, nil
}

// AcceptAction is only wired for the case pilot. Reconstruct the published
// scene and run its rule on the transaction connection.
func (s *Service) AcceptAction(ctx context.Context, ops *operational.Coordinator, cmd operational.ActionCommand, files *pipeline.FilePipelineArtifactStore, evaluator func(*logicassets.Reader) CheckEvaluator) (*operational.ActionReceipt, error) {
	if !validKey(cmd.CommandID) || files == nil {
		return nil, ErrInvalid
	}
	return ops.AcceptAction(ctx, cmd, func(ctx context.Context, tx *sqlutil.Tx, dd *operational.DDCase, p *operational.ChangeProposal, arts []*operational.DocumentArtifact, raw string) (operational.ActionDecision, error) {
		var decision operational.ActionDecision
		if p.TargetKind == operational.ProposalTargetRelation || p.IdentityFields["backing_relation"] != nil {
			return s.checkTermination(ctx, tx, dd, p, arts, raw, files)
		}
		if evaluator == nil {
			return decision, ErrInvalid
		}
		var env envelope
		if err := json.Unmarshal([]byte(raw), &env); err != nil {
			return decision, err
		}
		b := env.Binding
		expected := s.sign("pending-action-v1", dd.TenantID, confirmLTV, b)
		if !hmac.Equal([]byte(env.Signature), []byte(expected)) || b.Proposal != p.ID ||
			b.Owner != dd.OwnerActorID || b.Case != dd.ID || b.Record != dd.SubjectEntityID || b.Org != dd.BranchOrgID {
			return decision, ErrDrift
		}
		// Protect the membership predicate against a concurrent additional edge.
		if _, err := tx.ExecContext(ctx, "LOCK TABLE entity_relation IN SHARE MODE"); err != nil {
			return decision, err
		}
		if err := lockInputs(ctx, tx, dd); err != nil {
			return decision, err
		}
		local := *s
		local.db, local.reader, local.rules, local.functions = tx, instances.ReadIn(tx), logicassets.ReadIn(tx), nil
		scope := Scope{Tenant: dd.TenantID, Org: dd.BranchOrgID, User: dd.OwnerActorID, Evaluator: evaluator(local.rules)}
		pub, err := local.Published(ctx, scope, b.Base, b.View, b.Revision)
		if err != nil {
			return decision, err
		}
		plan, err := pub.plan(confirmLTV)
		if err != nil || p.TargetType != pub.View.Entity || !plan.definition.Governance.RequiresApproval {
			return decision, ErrDrift
		}
		detail, err := pub.facts(ctx, pub.View, b.Record)
		if err != nil {
			return decision, err
		}
		facts, dep, err := pub.actionFacts(ctx, tx, dd, detail, plan)
		if err != nil {
			return decision, err
		}
		if !hmac.Equal([]byte(b.Facts), []byte(facts)) {
			return decision, ErrDrift
		}
		result := pub.validate(ctx, detail, plan, b.Parameters, false)
		if !result.Valid || !sameJSON(result.PlannedEdits, b.Edits) || len(p.PatchProps) != len(b.Edits) ||
			len(b.Runs) != 1 || len(result.RuleRuns) != 1 || b.Runs[0].Version != result.RuleRuns[0].Version ||
			b.Runs[0].ID != result.RuleRuns[0].ID || b.Runs[0].Matched != result.RuleRuns[0].Matched {
			return decision, ErrDrift
		}
		for _, e := range b.Edits {
			if !sameJSON(p.PatchProps[e.Property], e.Value) {
				return decision, ErrDrift
			}
		}
		beforeInputs, okBefore := detail.inputs(plan.gates[0].Bindings)
		afterDetail := detail
		afterDetail.Record.Values = maps.Clone(detail.Record.Values)
		for _, e := range b.Edits {
			afterDetail.Record.Values[e.Property] = e.Value
		}
		afterInputs, okAfter := afterDetail.inputs(plan.gates[0].Bindings)
		if !okBefore || !okAfter {
			return decision, ErrDrift
		}

		anchor, err := confirmEvidence(ctx, files, dd, arts, p, detail)
		if err != nil {
			return decision, err
		}
		version := plan.definition.Version
		if version == "" {
			version = pub.model.Version
		}
		decision = operational.ActionDecision{ActionID: confirmLTV, Name: plan.name(), Version: version, Revision: dep.Entity, Preflight: b.Preflight, RuleID: b.Runs[0].ID, Anchor: anchor}
		decision.RuleMatched = result.RuleRuns[0].Matched
		for _, edge := range dep.Edges {
			if edge.Relation == "facility_mitigation" && edge.Type == "CollateralAsset" {
				decision.RelationIDs = append(decision.RelationIDs, edge.ID)
			}
		}
		typed := map[string]any{}
		for _, param := range plan.definition.Parameters {
			typed[param.Name] = map[string]any{"type": param.Type, "value": b.Parameters[param.Name]}
		}
		decision.Parameters, err = json.Marshal(typed)
		if err != nil {
			return decision, err
		}
		decision.Changes, err = json.Marshal(map[string]any{"entity_id": b.Record, "entity_type": p.TargetType, "before_rev": dep.Entity, "after_rev": dep.Entity + 1, "edits": b.Edits})
		if err != nil {
			return decision, err
		}
		decision.Basis, err = json.Marshal(map[string]any{
			"proposer": b.Owner, "request": b.Request, "case_rev": dep.Case,
			"view": b.View, "view_revision": b.Revision, "base": b.Base, "facts": facts, "edges": dep.Edges,
			"rule": b.Runs[0], "rule_revision": dep.Rule, "rule_digest": dep.RuleDigest,
			"rule_inputs_before": beforeInputs, "rule_inputs_after": afterInputs,
			"evidence": anchor,
		})
		return decision, err
	})
}

func lockInputs(ctx context.Context, tx *sqlutil.Tx, dd *operational.DDCase) error {
	// Same ordering for every facility, including two loans with one collateral.
	rows, err := tx.QueryContext(ctx, `SELECT id FROM entity WHERE tenant_id=? AND (id=? OR id IN
 (SELECT from_entity_id FROM entity_relation WHERE tenant_id=? AND to_entity_id=? AND relation_type IN ('facility_mitigation','credit_obligation')))
 ORDER BY id FOR UPDATE`, dd.TenantID, dd.SubjectEntityID, dd.TenantID, dd.SubjectEntityID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return err
		}
	}
	return rows.Err()
}

func confirmEvidence(ctx context.Context, files *pipeline.FilePipelineArtifactStore, dd *operational.DDCase, arts []*operational.DocumentArtifact, p *operational.ChangeProposal, detail Detail) (operational.SourceAnchorRef, error) {
	var empty operational.SourceAnchorRef
	amount, a := number(p.PatchProps["exposure_amount_fen"])
	rate, b := number(p.PatchProps["margin_ratio_bps"])
	prior, c := number(detail.Record.Values["exposure_amount_fen"])
	margin, d := number(detail.Record.Values["margin_ratio_bps"])
	if !a || !b || !c || !d || amount >= prior || rate <= margin || p.PatchProps["scope"] != "our_bank_existing" {
		return empty, ErrInvalid
	}
	line := fmt.Sprintf("案卷 %s 授信 %s 核定敞口 %.0f 分，保证金比例 %.0f 基点", p.CaseID, p.TargetEntityID, amount, rate)
	var match *operational.DocumentArtifact
	now := time.Now().UTC()
	for _, art := range arts {
		if art.MaterialCode != "M41" || !art.VerifiedFor(dd, now) {
			continue
		}
		if match != nil {
			return empty, operational.ErrArtifactInvalidOrUnauthorized
		}
		match = art
	}
	if match == nil || !strings.HasPrefix(match.StorageURI, "artifact://pipeline/") || strings.ContainsAny(match.StorageURI, "%\\") || strings.Contains(match.StorageURI, "..") {
		return empty, operational.ErrFiveAnchorsRequired
	}
	data, err := files.GetBlob(ctx, pipeline.ArtifactRef{URI: match.StorageURI, Digest: match.ContentHash, Count: int64(len(line))})
	if err != nil || string(data) != line {
		return empty, operational.ErrArtifactInvalidOrUnauthorized
	}
	return operational.SourceAnchorRef{ArtifactID: match.ID, ContentHash: match.ContentHash, PageOrSheet: "1", RegionOrCell: "第 1 行", RawQuote: line, ReadbackMatched: true}, nil
}

// Compare wire values. JSON decodes amounts into float64, while a projected
// money_fen value may still be int64. Unsafe integer parameters are rejected
// before this point by validParameter.
func sameJSON(a, b any) bool {
	l, err := json.Marshal(a)
	if err != nil {
		return false
	}
	r, err := json.Marshal(b)
	return err == nil && bytes.Equal(l, r)
}
