package pipeline

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// 回填 SQL 持久化自 cognitive/ingest_pipeline_backfill_sql_store.go 迁入 foundry/pipeline。

type SQLPipelineBackfillStore struct {
	db      *sql.DB
	dialect string
}

func NewSQLPipelineBackfillStore(ctx context.Context, db *sql.DB, dialect string) (*SQLPipelineBackfillStore, error) {
	if db == nil {
		return nil, fmt.Errorf("pipeline backfill store: db required")
	}
	store := &SQLPipelineBackfillStore{db: db, dialect: dialect}
	var ddl string
	switch dialect {
	case PipelineStoreSQLite:
		ddl = `CREATE TABLE IF NOT EXISTS pipeline_backfill (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			backfill_json TEXT NOT NULL,
			revision INTEGER NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`
	case PipelineStoreMySQL:
		ddl = `CREATE TABLE IF NOT EXISTS pipeline_backfill (
			id VARCHAR(191) PRIMARY KEY,
			tenant_id VARCHAR(191) NOT NULL,
			backfill_json JSON NOT NULL,
			revision INT NOT NULL,
			created_at TIMESTAMP(6) NOT NULL,
			updated_at TIMESTAMP(6) NOT NULL,
			INDEX idx_pipeline_backfill_tenant_created(tenant_id, created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`
	default:
		return nil, fmt.Errorf("pipeline backfill store: unsupported dialect %q", dialect)
	}
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		return nil, fmt.Errorf("pipeline backfill store migrate: %w", err)
	}
	if dialect == PipelineStoreSQLite {
		if _, err := db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_pipeline_backfill_tenant_created ON pipeline_backfill(tenant_id, created_at DESC)`); err != nil {
			return nil, fmt.Errorf("pipeline backfill store index: %w", err)
		}
	}
	return store, nil
}

func (s *SQLPipelineBackfillStore) CreatePipelineBackfill(ctx context.Context, backfill PipelineBackfill) error {
	if strings.TrimSpace(backfill.ID) == "" || strings.TrimSpace(backfill.TenantID) == "" {
		return fmt.Errorf("create pipeline backfill: id and tenant_id required")
	}
	raw, err := json.Marshal(backfill)
	if err != nil {
		return err
	}
	createdAt, err := time.Parse(time.RFC3339Nano, backfill.CreatedAt)
	if err != nil {
		return fmt.Errorf("create pipeline backfill: invalid created_at: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, backfill.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create pipeline backfill: invalid updated_at: %w", err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO pipeline_backfill(id, tenant_id, backfill_json, revision, created_at, updated_at) VALUES(?, ?, ?, ?, ?, ?)`,
		backfill.ID, backfill.TenantID, raw, backfill.Revision, createdAt, updatedAt,
	); err != nil {
		return fmt.Errorf("create pipeline backfill: %w", err)
	}
	return nil
}

func (s *SQLPipelineBackfillStore) GetPipelineBackfill(ctx context.Context, id string) (*PipelineBackfill, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT backfill_json FROM pipeline_backfill WHERE id = ?`, id).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get pipeline backfill: %w", err)
	}
	var backfill PipelineBackfill
	if err := json.Unmarshal(raw, &backfill); err != nil {
		return nil, fmt.Errorf("decode pipeline backfill: %w", err)
	}
	return &backfill, nil
}

func (s *SQLPipelineBackfillStore) ListPipelineBackfills(ctx context.Context, tenantID string) ([]PipelineBackfill, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT backfill_json FROM pipeline_backfill WHERE tenant_id = ? ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list pipeline backfills: %w", err)
	}
	defer rows.Close()
	items := make([]PipelineBackfill, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var backfill PipelineBackfill
		if err := json.Unmarshal(raw, &backfill); err != nil {
			return nil, fmt.Errorf("decode pipeline backfill: %w", err)
		}
		items = append(items, backfill)
	}
	return items, rows.Err()
}

func (s *SQLPipelineBackfillStore) SavePipelineBackfillIfRevision(ctx context.Context, backfill PipelineBackfill, expectedRevision int) (bool, error) {
	raw, err := json.Marshal(backfill)
	if err != nil {
		return false, err
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, backfill.UpdatedAt)
	if err != nil {
		return false, fmt.Errorf("save pipeline backfill: invalid updated_at: %w", err)
	}
	result, err := s.db.ExecContext(ctx,
		`UPDATE pipeline_backfill SET backfill_json = ?, revision = ?, updated_at = ? WHERE id = ? AND tenant_id = ? AND revision = ?`,
		raw, backfill.Revision, updatedAt, backfill.ID, backfill.TenantID, expectedRevision,
	)
	if err != nil {
		return false, fmt.Errorf("save pipeline backfill: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected == 1, nil
}
