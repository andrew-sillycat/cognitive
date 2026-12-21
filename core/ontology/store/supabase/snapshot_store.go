package supabase

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
)

type SnapshotStore struct{ db *sql.DB }

var _ fact.SnapshotStore = (*SnapshotStore)(nil)

func NewSnapshotStore(db *sql.DB) *SnapshotStore { return &SnapshotStore{db: db} }

func (s *SnapshotStore) Create(ctx context.Context, v *fact.Snapshot) error {
	if v.ID == "" || v.TenantID == "" {
		return fmt.Errorf("snapshot: id and tenant_id are required")
	}
	if v.RecordedAt.IsZero() {
		v.RecordedAt = time.Now().UTC()
	}
	if err := v.Validate(); err != nil {
		return err
	}
	wm, err := json.Marshal(v.SourceWatermark)
	if err != nil {
		return err
	}
	_, err = pgExec(ctx, s.db, `INSERT INTO fact_snapshot (id,tenant_id,scope_ref,source_watermark,observed_at,recorded_at,fact_digest,evidence_digest) VALUES (?,?,?,?,?,?,?,?)`, v.ID, v.TenantID, v.ScopeRef, wm, v.ObservedAt, v.RecordedAt, v.FactDigest, v.EvidenceDigest)
	return err
}

func (s *SnapshotStore) CreateForFacts(ctx context.Context, snapshot *fact.Snapshot, assertions []fact.Assertion) error {
	digest, err := fact.DigestAssertions(assertions)
	if err != nil {
		return err
	}
	snapshot.FactDigest = digest
	return s.Create(ctx, snapshot)
}

func (s *SnapshotStore) Get(ctx context.Context, tenantID, id string) (*fact.Snapshot, error) {
	var v fact.Snapshot
	var wm []byte
	if err := pgQueryRow(ctx, s.db, `SELECT id,tenant_id,scope_ref,source_watermark,observed_at,recorded_at,fact_digest,evidence_digest FROM fact_snapshot WHERE tenant_id=? AND id=?`, tenantID, id).Scan(&v.ID, &v.TenantID, &v.ScopeRef, &wm, &v.ObservedAt, &v.RecordedAt, &v.FactDigest, &v.EvidenceDigest); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(wm, &v.SourceWatermark); err != nil {
		return nil, err
	}
	return &v, nil
}
