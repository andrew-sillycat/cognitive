package eval

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"maps"
	"slices"
	"strings"
	"time"

	graph "dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/opstatus"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func CompletenessCheck(out *graph.QueryResponse) error {
	if out == nil {
		return ErrMissing
	}
	if out.DependencyIncomplete || out.Truncated || out.Graph.Truncated {
		return ErrIncomplete
	}
	for _, node := range out.Graph.Nodes {
		if node.RiskStatus == "missing_evidence" {
			return ErrIncomplete
		}
		for _, rule := range node.RuleVerdicts {
			if rule.State == "missing_evidence" {
				return ErrIncomplete
			}
		}
	}
	if out.Penetration != nil {
		for _, h := range out.Penetration.Holders {
			if h.VerificationState == "incomplete" {
				return ErrIncomplete
			}
		}
	}
	return nil
}

type Target struct{ Kind, ID, Field string }

func MustChange(t Target, before, after, wantBefore, wantAfter any) error {
	if t.ID == "" || t.Kind == "" || t.Field == "" || !equal(before, wantBefore) || !equal(after, wantAfter) || equal(before, after) {
		return fmt.Errorf("%s %s.%s: expected %v -> %v, got %v -> %v", t.Kind, t.ID, t.Field, wantBefore, wantAfter, before, after)
	}
	return nil
}
func equal(a, b any) bool {
	x, e := json.Marshal(a)
	y, f := json.Marshal(b)
	return e == nil && f == nil && bytes.Equal(x, y)
}

// Rows are selected independently of the command response. Compare the
// complete persisted rows, including versions and content hashes.
type Image map[string]string

func (r *run) image() (Image, error) {
	out := Image{}
	for _, item := range []struct{ name, table, id string }{
		{"binding", "action_proposal", "proposal_id"}, {"artifact", "op_document_artifact", "id"},
		{"entity", "entity", "id"}, {"relation", "entity_relation", "relation_id"}, {"case", "op_dd_case", "id"},
		{"proposal", "op_change_proposal", "id"}, {"receipt", "action_receipt", "log_id"}, {"log", "action_log", "log_id"},
		{"outbox", "action_outbox", "delivery_key"}, {"watermark", "action_watermark", "tenant_id"}, {"source", "entity_provenance", "id"},
	} {
		rows, err := r.db.QueryContext(r.ctx, "SELECT "+item.id+",* FROM "+item.table)
		if err != nil {
			return nil, err
		}
		cols, err := rows.Columns()
		if err != nil {
			rows.Close()
			return nil, err
		}
		for rows.Next() {
			var id string
			values := make([]any, len(cols))
			fields := make([]any, len(cols))
			fields[0] = &id
			for i := 1; i < len(cols); i++ {
				fields[i] = &values[i]
			}
			if err = rows.Scan(fields...); err != nil {
				rows.Close()
				return nil, err
			}
			raw, err := json.Marshal(values)
			if err != nil {
				rows.Close()
				return nil, err
			}
			out[item.name+":"+id] = digest(raw)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}
func MustNotTouch(before, after Image, protect []string) error {
	for _, k := range protect {
		if before[k] == "" || before[k] != after[k] {
			return fmt.Errorf("protected row %s missing or changed", k)
		}
	}
	return nil
}
func MustReject(expected int, cause error, before, after Image) error {
	if cause == nil || expected == 0 {
		return fmt.Errorf("expected rejection %d", expected)
	}
	status := opstatus.Code(cause)
	if status != expected || status == 500 {
		return fmt.Errorf("expected %d, got %d: %w", expected, status, cause)
	}
	return identical(before, after)
}
func identical(before, after Image) error {
	if !maps.Equal(before, after) {
		for k, v := range before {
			if after[k] != v {
				return fmt.Errorf("changed %s", k)
			}
		}
		for k := range after {
			if _, ok := before[k]; !ok {
				return fmt.Errorf("added %s", k)
			}
		}
	}
	return nil
}

func (r *run) openingEvidence(edge *registry.RelationInstance) error {
	line := fmt.Sprintf("关系 %s 自 %s 生效", edge.ID, edge.EffectiveFrom.Format("2006-01-02T15:04:05Z"))
	f, err := r.files.PutBlob(r.ctx, "opening", "contracts", edge.ID, "text/plain", []byte(line))
	if err != nil {
		return err
	}
	a := operational.SourceAnchorRef{ArtifactID: f.URI, ContentHash: f.Digest, PageOrSheet: "1", RegionOrCell: "第 1 行", RawQuote: line}
	data, err := r.files.GetBlob(r.ctx, f)
	if err != nil || !bytes.Equal(data, []byte(line)) {
		return fmt.Errorf("cannot read opening evidence %s", edge.ID)
	}
	a.ReadbackMatched = true
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	var id int64
	if err = r.sql.QueryRowContext(r.ctx, "INSERT INTO entity_provenance(entity_id,property_name,origin,derivation) VALUES(?,'effective_from',?,'{}') RETURNING id", edge.ID, string(raw)).Scan(&id); err != nil {
		return err
	}
	edge.ProvenanceRefs = []int64{id}
	return nil
}

func (r *run) prepare(st Step) (sceneview.TerminationRequest, error) {
	in := sceneview.TerminationRequest{CaseID: st.Case, ID: st.Target, EffectiveTo: st.End, Action: st.Action, Reason: "合同解除", Artifact: fmt.Sprintf("letter-%d", len(r.Checks)+1)}
	for _, rel := range r.Fixture.Relations {
		if rel.ID == st.Target {
			in.Kind, in.Type = "relation", rel.Type
		}
	}
	for _, e := range r.Fixture.Entities {
		if e.ID == st.Target {
			in.Kind, in.Type = "entity", e.Type
		}
	}
	if in.Type == "" || r.Fixture.Cases[st.Case] == "" || !slices.ContainsFunc(r.model.Actions, func(a schema.ActionDef) bool { return a.ID == in.Action && a.Status == "published" }) {
		return in, ErrInvalid
	}
	_, rev, err := r.interval(in)
	if err != nil {
		return in, err
	}
	in.Expected = rev
	line := fmt.Sprintf("案卷 %s 解除 %s %s 生效于 %s，原因 %s", st.Case, in.Type, in.ID, st.End, in.Reason)
	if st.Fault == "mismatch" {
		line += "（有误）"
	}
	f, err := r.files.PutBlob(r.ctx, st.Case, "release", in.Artifact, "text/plain", []byte(line))
	if err != nil {
		return in, err
	}
	a := &operational.DocumentArtifact{ID: in.Artifact, TenantID: r.Actor.Tenant, CaseID: st.Case, MaterialCode: "release_letter", ContentHash: f.Digest, StorageURI: f.URI, Status: schema.ArtifactStatusUploaded}
	if _, err = r.ops.RegisterArtifact(r.ctx, a); err != nil {
		return in, err
	}
	if st.Fault != "unverified" {
		if err = r.ops.VerifyArtifact(r.ctx, a.TenantID, a.CaseID, a.ID, a.ContentHash, r.Actor.Reviewer); err != nil {
			return in, err
		}
	}
	return in, nil
}

func (r *run) interval(in sceneview.TerminationRequest) (string, int64, error) {
	var v string
	var rev int64
	if in.Kind == "relation" {
		err := r.sql.QueryRowContext(r.ctx, `SELECT COALESCE(CAST(effective_to AS TEXT),''),instance_rev FROM entity_relation WHERE tenant_id=? AND relation_id=? AND lifecycle_state='active' AND review_state='approved'`, r.Actor.Tenant, in.ID).Scan(&v, &rev)
		if v != "" {
			v = operational.ParseStoredTimestamp(v).Format(time.RFC3339Nano)
		}
		return v, rev, err
	}
	var data []byte
	if err := r.sql.QueryRowContext(r.ctx, `SELECT props,instance_rev FROM entity WHERE tenant_id=? AND id=? AND lifecycle_state='active'`, r.Actor.Tenant, in.ID).Scan(&data, &rev); err != nil {
		return "", 0, err
	}
	var item struct {
		End string `json:"effective_to"`
	}
	err := json.Unmarshal(data, &item)
	return item.End, rev, err
}

func (r *run) rejection(st Step, cause error, before, after Image) error {
	if err := MustReject(st.Expect, cause, before, after); err != nil {
		return err
	}
	r.Trace = append(r.Trace, map[string]any{"rejected": st.Fault, "status": opstatus.Code(cause), "target": st.Target, "changed_rows": 0})
	return nil
}

func (r *run) commit(st Step) error {
	in, err := r.prepare(st)
	if err != nil {
		return fmt.Errorf("precondition: %w", err)
	}
	a := r.Actor
	scope := sceneview.Scope{Tenant: a.Tenant, Org: a.Org, User: a.User}
	initial, err := r.image()
	if err != nil {
		return err
	}
	id, err := r.views.SubmitTermination(r.ctx, r.ops, scope, in)
	if st.Fault == "interval" || st.Fault == "outside" || st.Fault == "extend" {
		after, e := r.image()
		if e != nil {
			return e
		}
		if !errors.Is(err, map[string]error{"interval": operational.ErrValidation, "outside": operational.ErrProposalWriteGateRequired, "extend": operational.ErrProposalStateConflict}[st.Fault]) {
			return fmt.Errorf("wrong preflight rejection: %v", err)
		}
		return r.rejection(st, err, initial, after)
	}
	if err != nil {
		return fmt.Errorf("submit: %w", err)
	}
	if st.Op == "pending" {
		p, e := r.ops.Store().GetProposal(r.ctx, a.Tenant, id)
		if e != nil {
			return e
		}
		if p == nil || p.Status != schema.ProposalStatusPending {
			return ErrMissing
		}
		r.pending[st.Case] = id
		return nil
	}
	principal := authn.Principal{Subject: a.Reviewer, TenantID: a.Tenant, OrgID: a.Org, Roles: []string{"reviewer"}, ActionScopes: []string{in.Action}, ObjectScopes: []string{in.Type + ":" + in.ID}}
	if st.Fault == "revoked" {
		principal.ObjectScopes = []string{in.Type + ":not-authorized"}
	}
	if st.Fault == "expired" {
		r.ops.WithClock(func() time.Time { return r.at.AddDate(0, 0, 31) })
		defer r.ops.WithClock(func() time.Time { return r.at })
	}
	if st.Fault == "self" {
		principal.Subject = a.User
	}
	if st.Fault == "stale" {
		// Commit a competing change first. The refused writer must leave that
		// writer's actual version and all other rows exactly as it found them.
		if in.Kind != "relation" {
			return ErrInvalid
		}
		res, e := r.sql.ExecContext(r.ctx, "UPDATE entity_relation SET confidence=0.81 WHERE relation_id=? AND tenant_id=?", in.ID, a.Tenant)
		if e != nil {
			return e
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return ErrMissing
		}
	}
	cmd := operational.ActionCommand{Tenant: a.Tenant, Org: a.Org, Actor: principal.Subject, ProposalID: id, CommandID: "accept-" + id, Note: "同意解除", Authorize: principal.AllowsAction}
	before, err := r.image()
	if err != nil {
		return err
	}
	prior, rev, err := r.interval(in)
	if err != nil {
		return err
	}
	accept := func() (*operational.ActionReceipt, error) {
		return r.views.AcceptAction(r.ctx, r.ops, cmd, r.files, nil)
	}
	receipt, cause := accept()
	after, err := r.image()
	if err != nil {
		return err
	}
	if st.Op == "reject" {
		want := map[string]error{"revoked": operational.ErrProposalWriteGateRequired, "expired": operational.ErrArtifactInvalidOrUnauthorized, "self": operational.ErrSoDViolation, "stale": operational.ErrProposalStateConflict, "unverified": operational.ErrFiveAnchorsRequired, "mismatch": operational.ErrArtifactInvalidOrUnauthorized}[st.Fault]
		if want == nil || !errors.Is(cause, want) {
			return fmt.Errorf("wrong rejection for %s: %v", st.Fault, cause)
		}
		return r.rejection(st, cause, before, after)
	}
	if cause != nil {
		return cause
	}
	if receipt == nil || receipt.LogID == "" || receipt.TxSeq < 1 || receipt.ID != id || receipt.AppliedObjectID != in.ID || receipt.AppliedVersion != rev+1 || receipt.Status != schema.ProposalStatusAccepted || len(receipt.SourceAnchors) != 1 || !receipt.SourceAnchors[0].HasCompleteFiveAnchors() {
		return fmt.Errorf("receipt mismatch")
	}
	now, next, err := r.interval(in)
	if err != nil {
		return err
	}
	if err = MustChange(Target{in.Kind, in.ID, "effective_to"}, prior, now, "", st.End); err != nil {
		return err
	}
	if err = MustChange(Target{in.Kind, in.ID, "instance_rev"}, rev, next, in.Expected, in.Expected+1); err != nil {
		return err
	}
	for _, k := range st.Protect {
		if strings.HasPrefix(k, "pending:") {
			k = "proposal:" + r.pending[strings.TrimPrefix(k, "pending:")]
		}
		if err = MustNotTouch(initial, after, []string{k}); err != nil {
			return err
		}
	}
	for k := range before {
		if k == in.Kind+":"+in.ID || k == "proposal:"+id || k == "watermark:"+a.Tenant {
			continue
		}
		if err = MustNotTouch(before, after, []string{k}); err != nil {
			return err
		}
	}
	expected := map[string]int{"log": 1, "receipt": 1, "outbox": 1, "source": len(receipt.PatchProps)}
	if before["watermark:"+a.Tenant] == "" {
		expected["watermark"] = 1
	}
	var seq int64 = 1
	for key := range before {
		if strings.HasPrefix(key, "log:") {
			seq++
		}
	}
	if receipt.TxSeq != seq {
		return fmt.Errorf("expected tx_seq %d, got %d", seq, receipt.TxSeq)
	}
	for k := range after {
		if before[k] == "" {
			kind, _, _ := strings.Cut(k, ":")
			expected[kind]--
		}
	}
	for k, n := range expected {
		if n != 0 {
			return fmt.Errorf("unexpected change count for %s, difference %d", k, -n)
		}
	}
	if err = r.audit(in, receipt); err != nil {
		return err
	}
	again, err := accept()
	if err != nil || !equal(again, receipt) {
		return fmt.Errorf("idempotency mismatch: %v", err)
	}
	replay, err := r.image()
	if err != nil {
		return err
	}
	if err = identical(after, replay); err != nil {
		return err
	}
	r.Trace = append(r.Trace, map[string]any{"log_id": receipt.LogID, "tx_seq": receipt.TxSeq, "target": in.ID, "instance_rev": next, "effective_to": now})
	return nil
}

func (r *run) audit(in sceneview.TerminationRequest, rec *operational.ActionReceipt) error {
	var diff, basis, params, event []byte
	var name, model, ver, preflight string
	err := r.sql.QueryRowContext(r.ctx, `SELECT a.atomic_changeset,a.decision_basis,a.typed_parameters,a.summary_template,a.model_version,a.action_version,a.preflight_digest,o.payload
 FROM action_log a JOIN action_receipt r USING(tenant_id,log_id,tx_seq) JOIN action_outbox o USING(tenant_id,log_id,tx_seq)
 JOIN action_watermark w USING(tenant_id,tx_seq)
 WHERE a.tenant_id=? AND a.log_id=? AND a.tx_seq=? AND a.status='applied' AND a.action_id=? AND a.case_id=? AND r.command_id=? AND r.instance_rev=? AND o.status='pending'`,
		r.Actor.Tenant, rec.LogID, rec.TxSeq, in.Action, in.CaseID, rec.CommandID, in.Expected+1).Scan(&diff, &basis, &params, &name, &model, &ver, &preflight, &event)
	if err != nil {
		return err
	}
	var actual sceneview.TerminationRequest
	var recorded struct {
		Kind, ID      string
		Before, After struct {
			End      *string `json:"effective_to"`
			Revision int64   `json:"instance_rev"`
		}
	}
	var proof struct {
		Derivation derivation.DerivationRecord
		Evidence   operational.SourceAnchorRef
		Start      string  `json:"effective_from"`
		Rule       string  `json:"rule_version"`
		Refs       []int64 `json:"original_references"`
	}
	var message map[string]any
	if json.Unmarshal(params, &actual) != nil || json.Unmarshal(diff, &recorded) != nil || json.Unmarshal(basis, &proof) != nil || json.Unmarshal(event, &message) != nil || actual != in ||
		recorded.ID != in.ID || recorded.Kind != in.Kind || recorded.Before.End != nil || recorded.After.End == nil || *recorded.After.End != in.EffectiveTo || recorded.Before.Revision != in.Expected || recorded.After.Revision != in.Expected+1 ||
		!equal(proof.Evidence, rec.SourceAnchors[0]) || proof.Start == "" || proof.Rule == "" || model != r.model.Version || ver == "" || preflight == "" || name == "" || message[in.Kind+"_id"] != in.ID {
		return fmt.Errorf("inconsistent action ledger for %s", in.ID)
	}
	d := proof.Derivation
	if d.Validate() != nil || d.Stage != "formal" || d.Tenant != r.Actor.Tenant || d.RunID != rec.LogID || d.CaseID != in.CaseID || len(d.Steps) != 1 || d.Steps[0].Key.TargetID != in.ID || d.Steps[0].Key.OperatorID != in.Action || d.Steps[0].Outputs["approved"].Text != "true" {
		return fmt.Errorf("invalid action derivation for %s", in.ID)
	}
	r.Trace = append(r.Trace, d)
	if in.Kind == "entity" && in.Type != "" && len(r.model.EntityTypes[in.Type].States.Values) > 0 {
		var state string
		if err = r.sql.QueryRowContext(r.ctx, "SELECT business_state FROM entity WHERE tenant_id=? AND id=?", r.Actor.Tenant, in.ID).Scan(&state); err != nil {
			return err
		}
		if state != "terminated" || rec.PatchProps["business_state"] != state {
			return fmt.Errorf("unclosed commitment state: %s", state)
		}
	}
	if in.Kind == "relation" {
		rel, err := r.store.GetRelation(r.ctx, in.ID)
		if err != nil {
			return err
		}
		if rel == nil || len(proof.Refs) == 0 || len(rel.ProvenanceRefs) != len(proof.Refs)+1 || !slices.Equal(proof.Refs, rel.ProvenanceRefs[:len(proof.Refs)]) {
			return fmt.Errorf("original evidence lost")
		}
		var origin []byte
		if err = r.sql.QueryRowContext(r.ctx, "SELECT origin FROM entity_provenance WHERE entity_id=? AND id=? AND property_name='effective_to'", in.ID, rel.ProvenanceRefs[len(proof.Refs)]).Scan(&origin); err != nil {
			return err
		}
		var v provenance.Origin
		var refs []operational.SourceAnchorRef
		if json.Unmarshal(origin, &v) != nil || json.Unmarshal([]byte(v.EvidenceLocator), &refs) != nil || !equal(refs, rec.SourceAnchors) {
			return errors.New("release anchor lost")
		}
	}
	return nil
}
