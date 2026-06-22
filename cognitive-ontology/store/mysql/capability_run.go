package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"dintal.io/ontology/schema"
)

// CapabilityRunStore 能力运行实例的 MySQL 持久化（T-020 Phase 2）。
//
// 用 schema.CapabilityRun 作 I/O 类型 —— 它本就是 ontology schema 的运行时类型，
// 这里直接读写，无需 row 中转。方法签名与 cognitive.CapabilityRunStore 接口一致，
// Go 结构化接口令本类型直接满足该接口，cmd 装配时无需适配器。
type CapabilityRunStore struct {
	db *sql.DB
}

func NewCapabilityRunStore(db *sql.DB) *CapabilityRunStore {
	return &CapabilityRunStore{db: db}
}

func (s *CapabilityRunStore) Create(ctx context.Context, run *schema.CapabilityRun) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO capability_run (id,capability_id,trigger_event_id,primary_entity,status,context_snapshot,evidence_refs,created_at,completed_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		run.ID, run.CapabilityID, run.TriggerEventID, run.PrimaryEntity, string(run.Status),
		marshalJSON(run.ContextSnapshot), marshalJSON(run.EvidenceRefs), run.CreatedAt, run.CompletedAt)
	return err
}

func (s *CapabilityRunStore) Get(ctx context.Context, id string) (*schema.CapabilityRun, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id,capability_id,trigger_event_id,primary_entity,status,context_snapshot,evidence_refs,created_at,completed_at FROM capability_run WHERE id=?`,
		id)
	run, err := scanCapabilityRun(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return run, err
}

// UpdateStatus 更新状态；置为 completed/failed/cancelled 时补 completed_at。
func (s *CapabilityRunStore) UpdateStatus(ctx context.Context, id string, status schema.CapRunStatus) error {
	completedAt := ""
	switch status {
	case schema.CapRunCompleted, schema.CapRunFailed, schema.CapRunCancelled:
		completedAt = time.Now().Format(time.RFC3339)
	}
	if completedAt != "" {
		_, err := s.db.ExecContext(ctx,
			`UPDATE capability_run SET status=?, completed_at=? WHERE id=?`,
			string(status), completedAt, id)
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE capability_run SET status=? WHERE id=?`, string(status), id)
	return err
}

func (s *CapabilityRunStore) ListActive(ctx context.Context) ([]*schema.CapabilityRun, error) {
	rows, err := s.db.QueryContext(ctx,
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

// rowScanner 抽象 *sql.Row 与 *sql.Rows 共有的 Scan。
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
	json.Unmarshal(ctxSnap, &run.ContextSnapshot)
	json.Unmarshal(evidence, &run.EvidenceRefs)
	return &run, nil
}
