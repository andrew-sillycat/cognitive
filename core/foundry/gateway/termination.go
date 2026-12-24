package gateway

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// The existing provenance store uses the same ID namespace for edges and
// entities. Keep the opening references in their original order.
func applyTermination(ctx context.Context, tx *sqlutil.Tx, p *operational.ChangeProposal, rev int64) (int64, error) {
	grant, err := operational.ConsumeWriteGrant(ctx, p.TenantID, p.TargetKind, p.TargetType, p.RelationFromID, p.RelationToID)
	if err != nil {
		return 0, err
	}
	if grant.ProposalID() != p.ID || grant.CaseID() != p.CaseID || len(p.SourceAnchors) != 1 || !p.SourceAnchors[0].HasCompleteFiveAnchors() {
		return 0, operational.ErrProposalWriteGateRequired
	}
	v, err := operational.LockTermination(ctx, tx, p, rev)
	if err != nil {
		return 0, err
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
	var ref int64
	err = tx.QueryRowContext(ctx, `INSERT INTO entity_provenance(entity_id,property_name,origin,derivation) VALUES(?,'effective_to',?,?) RETURNING id`, v.ID, string(origin), string(derivation)).Scan(&ref)
	if err != nil {
		return 0, err
	}
	refs, err := json.Marshal(append(v.Refs, ref))
	if err != nil {
		return 0, err
	}
	var version int64
	err = tx.QueryRowContext(ctx, `UPDATE entity_relation SET effective_to=?,provenance_refs=?,instance_rev=instance_rev+1
 WHERE tenant_id=? AND relation_id=? AND relation_type=? AND instance_rev=? AND lifecycle_state='active' AND review_state='approved'
 AND from_entity_id=? AND to_entity_id=? RETURNING instance_rev`, v.End.Format("2006-01-02T15:04:05.000000Z"), string(refs), p.TenantID, v.ID, p.TargetType, rev, p.RelationFromID, p.RelationToID).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) || err == nil && version != rev+1 {
		return 0, operational.ErrProposalStateConflict
	}
	return version, err
}
