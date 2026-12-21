package operational

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

func actionObject(p *ChangeProposal) string {
	if p.TargetKind == ProposalTargetRelation {
		id, _ := p.IdentityFields["relation_id"].(string)
		return id
	}
	return p.TargetEntityID
}

func caseTarget(dd *DDCase, p *ChangeProposal) bool {
	if dd.SubjectEntityID == "" || actionObject(p) == "" {
		return false
	}
	switch p.TargetKind {
	case ProposalTargetRelation:
		return p.RelationFromID == dd.SubjectEntityID || p.RelationToID == dd.SubjectEntityID
	case ProposalTargetEntity:
		if p.IdentityFields["backing_relation"] != nil {
			return p.RelationToID == dd.SubjectEntityID && p.RelationFromID == p.TargetEntityID
		}
		return p.TargetEntityID == dd.SubjectEntityID
	}
	return false
}

// Termination holds the locked business interval. Empty Until means unbounded.
type Termination struct {
	ID               string
	From, Until, End time.Time
	Refs             []int64
}

func ParseEnd(value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || t.IsZero() || !strings.HasSuffix(value, "Z") || t.Nanosecond()%1000 != 0 || len(value) > 27 {
		return time.Time{}, validationErr("expected a UTC instant with at most microsecond precision")
	}
	return t, nil
}

func (v Termination) Validate() error {
	if v.From.IsZero() || !v.End.After(v.From) {
		return validationErr("effective_to must follow effective_from")
	}
	if !v.Until.IsZero() && !v.End.Before(v.Until) {
		return ErrProposalStateConflict
	}
	return nil
}

// LockTermination checks the exact approved edge. Different contracts can
// have identical endpoints, so matching just the two endpoints is unsafe.
func LockTermination(ctx context.Context, tx *sqlutil.Tx, p *ChangeProposal, rev int64) (Termination, error) {
	v := Termination{ID: actionObject(p)}
	if p.TargetKind != ProposalTargetRelation || rev < 1 || v.ID == "" || len(p.PatchProps) != 1 {
		return v, ErrProposalStateConflict
	}
	end, _ := p.PatchProps["effective_to"].(string)
	var err error
	v.End, err = ParseEnd(end)
	if err != nil {
		return v, err
	}
	stmt := `SELECT CAST(r.effective_from AS TEXT),COALESCE(CAST(r.effective_to AS TEXT),''),r.provenance_refs
 FROM entity_relation r
 JOIN entity a ON a.tenant_id=r.tenant_id AND a.id=r.from_entity_id AND a.lifecycle_state='active'
 JOIN entity b ON b.tenant_id=r.tenant_id AND b.id=r.to_entity_id AND b.lifecycle_state='active'
 WHERE r.tenant_id=? AND r.relation_id=? AND r.relation_type=? AND r.instance_rev=?
 AND r.from_entity_id=? AND r.to_entity_id=? AND r.lifecycle_state='active' AND r.review_state='approved'`
	stmt += " FOR UPDATE OF r FOR SHARE OF a,b"
	var from, until string
	var refs []byte
	err = tx.QueryRowContext(ctx, stmt, p.TenantID, v.ID, p.TargetType, rev, p.RelationFromID, p.RelationToID).Scan(&from, &until, &refs)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrProposalStateConflict
	}
	if err != nil {
		return v, err
	}
	v.From = ParseStoredTimestamp(from)
	if until != "" {
		v.Until = ParseStoredTimestamp(until)
		if v.Until.IsZero() {
			return v, ErrProposalStateConflict
		}
	}
	if len(refs) > 0 {
		if err = json.Unmarshal(refs, &v.Refs); err != nil {
			return v, err
		}
	}
	return v, v.Validate()
}
