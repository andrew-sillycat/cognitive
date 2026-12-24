package supabase

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type CapabilityRunStore struct {
	db *sql.DB
}

func NewCapabilityRunStore(db *sql.DB) *CapabilityRunStore {
	return &CapabilityRunStore{db: db}
}

func (s *CapabilityRunStore) Create(ctx context.Context, run *schema.CapabilityRun) error {
	_, err := pgExec(ctx, s.db,
		`INSERT INTO capability_run (id,capability_id,trigger_event_id,primary_entity,status,context_snapshot,evidence_refs,created_at,completed_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		run.ID, run.CapabilityID, run.TriggerEventID, run.PrimaryEntity, string(run.Status),
		marshalJSON(run.ContextSnapshot), marshalJSON(run.EvidenceRefs), run.CreatedAt, run.CompletedAt)
	return err
}

func (s *CapabilityRunStore) Get(ctx context.Context, id string) (*schema.CapabilityRun, error) {
	row := pgQueryRow(ctx, s.db,
		`SELECT id,capability_id,trigger_event_id,primary_entity,status,context_snapshot,evidence_refs,created_at,completed_at FROM capability_run WHERE id=?`,
		id)
	run, err := scanCapabilityRun(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return run, err
}

func (s *CapabilityRunStore) UpdateStatus(ctx context.Context, id string, status schema.CapRunStatus) error {
	completedAt := ""
	switch status {
	case schema.CapRunCompleted, schema.CapRunFailed, schema.CapRunCancelled:
		completedAt = time.Now().Format(time.RFC3339)
	}
	if completedAt != "" {
		_, err := pgExec(ctx, s.db,
			`UPDATE capability_run SET status=?, completed_at=? WHERE id=?`,
			string(status), completedAt, id)
		return err
	}
	_, err := pgExec(ctx, s.db, `UPDATE capability_run SET status=? WHERE id=?`, string(status), id)
	return err
}

func (s *CapabilityRunStore) ListActive(ctx context.Context) ([]*schema.CapabilityRun, error) {
	rows, err := pgQuery(ctx, s.db,
		`SELECT id,capability_id,trigger_event_id,primary_entity,status,context_snapshot,evidence_refs,created_at,completed_at FROM capability_run WHERE status=? ORDER BY created_at ASC`,
		string(schema.CapRunActive))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*schema.CapabilityRun
	for rows.Next() {
		run, err := scanCapabilityRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, run)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCapabilityRun(sc rowScanner) (*schema.CapabilityRun, error) {
	var run schema.CapabilityRun
	var status string
	var ctxSnap, evidence []byte
	if err := sc.Scan(
		&run.ID, &run.CapabilityID, &run.TriggerEventID, &run.PrimaryEntity, &status,
		&ctxSnap, &evidence, &run.CreatedAt, &run.CompletedAt,
	); err != nil {
		return nil, err
	}
	run.Status = schema.CapRunStatus(status)
	_ = json.Unmarshal(ctxSnap, &run.ContextSnapshot)
	_ = json.Unmarshal(evidence, &run.EvidenceRefs)
	return &run, nil
}
