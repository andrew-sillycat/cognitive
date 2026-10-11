package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"dintal.io/ontology/fact"
)

type SnapshotStore struct{ db *sql.DB }

var _ fact.SnapshotStore = (*SnapshotStore)(nil)

func NewSnapshotStore(db *sql.DB) *SnapshotStore { return &SnapshotStore{db: db} }

func (s *SnapshotStore) Create(ctx context.Context, snapshot *fact.Snapshot) error {
	if snapshot.ID == "" || snapshot.TenantID == "" {
		return fmt.Errorf("snapshot: id and tenant_id are required")
	}
	if snapshot.RecordedAt.IsZero() {
		snapshot.RecordedAt = time.Now().UTC()
	}
	if err := snapshot.Validate(); err != nil {
		return err
	}
	watermark, err := json.Marshal(snapshot.SourceWatermark)
	if err != nil {
		return fmt.Errorf("snapshot watermark: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO fact_snapshot
		(id,tenant_id,scope_ref,source_watermark,observed_at,recorded_at,fact_digest,evidence_digest)
		VALUES (?,?,?,?,?,?,?,?)`, snapshot.ID, snapshot.TenantID, snapshot.ScopeRef, watermark,
		snapshot.ObservedAt, snapshot.RecordedAt, snapshot.FactDigest, snapshot.EvidenceDigest)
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
	var snapshot fact.Snapshot
	var watermark []byte
	var observedAt, recordedAt string
	err := s.db.QueryRowContext(ctx, `SELECT id,tenant_id,scope_ref,source_watermark,observed_at,recorded_at,fact_digest,evidence_digest
		FROM fact_snapshot WHERE tenant_id=? AND id=?`, tenantID, id).
		Scan(&snapshot.ID, &snapshot.TenantID, &snapshot.ScopeRef, &watermark, &observedAt, &recordedAt, &snapshot.FactDigest, &snapshot.EvidenceDigest)
	if err != nil {
		return nil, err
	}
	snapshot.SourceWatermark = map[string]string{}
	if err := json.Unmarshal(watermark, &snapshot.SourceWatermark); err != nil {
		return nil, err
	}
	snapshot.ObservedAt, err = parseFactTime(observedAt)
	if err != nil {
		return nil, err
	}
	snapshot.RecordedAt, err = parseFactTime(recordedAt)
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}
