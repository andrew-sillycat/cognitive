package gateway

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// ApplyAction updates one existing entity or relation through the coordinator's transaction.
// Never call the standalone registry upsert here. It cannot join this commit.
func (a *GatewayProposalApplier) ApplyAction(ctx context.Context, tx *sqlutil.Tx, p *operational.ChangeProposal, rev int64, commit logobject.Commit) (int64, error) {
	if a == nil || a.gateway == nil || tx == nil || p == nil || rev < 1 || len(p.PatchProps) == 0 {
		return 0, operational.ErrProposalWriteGateRequired
	}
	if p.TargetKind == operational.ProposalTargetRelation {
		return applyTermination(ctx, tx, p, rev)
	}
	if p.TargetKind != operational.ProposalTargetEntity || p.TargetEntityID == "" {
		return 0, operational.ErrProposalWriteGateRequired
	}
	grant, err := operational.ConsumeWriteGrant(ctx, p.TenantID, p.TargetKind, p.TargetType, p.TargetEntityID, "")
	if err != nil {
		return 0, err
	}
	if grant.ProposalID() != p.ID || grant.CaseID() != p.CaseID {
		return 0, operational.ErrProposalWriteGateRequired
	}
	model := a.gateway.snapshot.CurrentModel()
	if model == nil {
		return 0, operational.ErrCaseChanged
	}
	def, ok := model.EntityTypes[p.TargetType]
	if !ok {
		return 0, operational.ErrCaseChanged
	}
	var plain, features []byte
	var business string
	err = tx.QueryRowContext(ctx, `SELECT props,inline_values,COALESCE(business_state,'') FROM entity WHERE tenant_id=? AND id=? AND entity_type=? AND instance_rev=? AND lifecycle_state='active' FOR UPDATE`, p.TenantID, p.TargetEntityID, p.TargetType, rev).Scan(&plain, &features, &business)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, operational.ErrCaseChanged
	}
	if err != nil {
		return 0, err
	}
	// Preserve unrelated fields and large numbers byte-for-byte when decoding.
	var props, inline, refs map[string]json.RawMessage
	if err = json.Unmarshal(plain, &props); err != nil {
		return 0, err
	}
	if props == nil {
		return 0, operational.ErrCaseChanged
	}
	if len(features) > 0 {
		if err = json.Unmarshal(features, &inline); err != nil {
			return 0, err
		}
	}
	if inline == nil {
		inline = map[string]json.RawMessage{}
	}
	var plan *logobject.Plan
	var before []logobject.State
	if slices.ContainsFunc(model.LogObjectTypes, func(d schema.LogObjectTypeDef) bool {
		return d.Source.Namespace == "domain" && d.Source.ObjectType == p.TargetType
	}) {
		live, ok := a.gateway.snapshot.(interface {
			LogPlan(*schema.OntologyModel) *logobject.Plan
		})
		if !ok {
			return 0, operational.ErrCaseChanged
		}
		plan = live.LogPlan(model)
		if plan == nil {
			return 0, operational.ErrCaseChanged
		}
		before, err = plan.ProjectDomain(p.TargetType, p.TargetEntityID, props, inline, business)
		if err != nil {
			return 0, err
		}
	}
	if raw := props["provenance"]; len(raw) > 0 {
		if err = json.Unmarshal(raw, &refs); err != nil {
			return 0, err
		}
	}
	prov := buildProposalProvenance(p)
	origin, err := json.Marshal(prov.Origin)
	if err != nil {
		return 0, err
	}
	derivation, err := json.Marshal(prov.Derivation)
	if err != nil {
		return 0, err
	}
	for _, name := range slices.Sorted(maps.Keys(p.PatchProps)) {
		value := p.PatchProps[name]
		if _, ok := def.Properties[name]; !ok || slices.Contains(def.IdentityFields, name) || value == nil {
			return 0, operational.ErrCaseChanged
		}
		var ref int64
		if err = tx.QueryRowContext(ctx, `INSERT INTO entity_provenance(entity_id,property_name,origin,derivation) VALUES(?,?,?,?) RETURNING id`, p.TargetEntityID, name, string(origin), string(derivation)).Scan(&ref); err != nil {
			return 0, err
		}
		if props[name], err = json.Marshal(value); err != nil {
			return 0, err
		}
		if inline[name], err = json.Marshal(registry.FeatureValue{Value: value, RecordedAt: &prov.CreatedAt, ProvenanceRefs: []int64{ref}}); err != nil {
			return 0, err
		}
		// The old display citation must no longer assert the previous value.
		delete(refs, name)
	}
	if refs != nil {
		if props["provenance"], err = json.Marshal(refs); err != nil {
			return 0, err
		}
		if raw, exists := inline["provenance"]; exists {
			var field map[string]json.RawMessage
			if err = json.Unmarshal(raw, &field); err != nil {
				return 0, err
			}
			if field == nil {
				return 0, operational.ErrCaseChanged
			}
			field["value"] = props["provenance"]
			if inline["provenance"], err = json.Marshal(field); err != nil {
				return 0, err
			}
		}
	}
	plain, err = json.Marshal(props)
	if err != nil {
		return 0, err
	}
	features, err = json.Marshal(inline)
	if err != nil {
		return 0, err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(plain))[:16]
	var version int64
	var state any
	if p.IdentityFields["backing_relation"] != nil || slices.ContainsFunc(before, func(v logobject.State) bool { return v.Property == "business_state" }) {
		if next, ok := p.PatchProps["business_state"].(string); ok {
			state = next
			business = next
		}
	}
	// One formal command writes exactly one entity. Stage its final projection
	// before the CAS, so the database can reject every unlogged overwrite.
	if plan != nil {
		after, err := plan.ProjectDomain(p.TargetType, p.TargetEntityID, props, inline, business)
		if err != nil {
			return 0, err
		}
		capture := plan.Begin(tx, commit)
		scope, err := capture.Scope("domain", "root", func() (int64, []logobject.State, error) { return rev + 1, before, nil })
		if err != nil {
			return 0, err
		}
		if err = scope.Save(after); err != nil {
			return 0, err
		}
		if err = capture.Flush(ctx); err != nil {
			return 0, err
		}
	}
	err = tx.QueryRowContext(ctx, `UPDATE entity SET props=?,inline_values=?,seq=seq+1,content_hash=?,business_state=COALESCE(?,business_state),sync_state='pending',updated_at=CURRENT_TIMESTAMP,instance_rev=instance_rev+1
 WHERE tenant_id=? AND id=? AND entity_type=? AND lifecycle_state='active' AND instance_rev=? RETURNING instance_rev`,
		string(plain), string(features), hash, state, p.TenantID, p.TargetEntityID, p.TargetType, rev).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, operational.ErrCaseChanged
	}
	return version, err
}
