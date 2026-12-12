package factingestion

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/ontology/store/sqlutil"
)

// 本文件自 cognitive/ingest_task_sql_store.go 迁入 foundry/factingestion。
// SQL 方言常量复用 foundry/pipeline 的 PipelineStoreSQLite/Postgres。

type SQLIngestTaskStore struct {
	db      *sqlutil.DB
	dialect string
}

// persistentIngestTaskPayload separates the public task projection from the
// private S3/S4 working state. Recognition and Mapping intentionally remain
// json:"-" on IngestTask so the task endpoint does not leak candidate detail,
// while the durable store must retain them for restart-safe review and commit.
type persistentIngestTaskPayload struct {
	Task        IngestTask     `json:"task"`
	Recognition []IngestEntity `json:"recognition,omitempty"`
	Mapping     IngestMapping  `json:"mapping,omitempty"`
}

func NewSQLIngestTaskStore(ctx context.Context, db *sql.DB, dialect string) (*SQLIngestTaskStore, error) {
	if db == nil {
		return nil, fmt.Errorf("ingest task store: db required")
	}
	store := &SQLIngestTaskStore{db: sqlutil.WrapWithDialect(db, dialect), dialect: dialect}
	var statements []string
	switch dialect {
	case pipeline.PipelineStoreSQLite:
		statements = []string{
			`CREATE TABLE IF NOT EXISTS ingest_task (
				id TEXT PRIMARY KEY,
				tenant_id TEXT NOT NULL,
				task_json TEXT NOT NULL,
				created_at TEXT NOT NULL,
				updated_at TEXT NOT NULL
			)`,
			`CREATE INDEX IF NOT EXISTS idx_ingest_task_tenant_created ON ingest_task(tenant_id, created_at DESC)`,
		}
	case pipeline.PipelineStorePostgres:
		statements = []string{
			`CREATE TABLE IF NOT EXISTS ingest_task (
				id VARCHAR(191) PRIMARY KEY,
				tenant_id VARCHAR(191) NOT NULL,
				task_json JSONB NOT NULL,
				created_at TIMESTAMPTZ NOT NULL,
				updated_at TIMESTAMPTZ NOT NULL
			)`,
			`CREATE INDEX IF NOT EXISTS idx_ingest_task_tenant_created ON ingest_task(tenant_id, created_at DESC)`,
		}
	default:
		return nil, fmt.Errorf("ingest task store: unsupported dialect %q", dialect)
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return nil, fmt.Errorf("ingest task store migrate: %w", err)
		}
	}
	return store, nil
}

func (s *SQLIngestTaskStore) Create(ctx context.Context, task *IngestTask) error {
	if task == nil {
		return fmt.Errorf("create ingest task: task required")
	}
	task.TenantID = strings.TrimSpace(task.TenantID)
	if task.TenantID == "" {
		return fmt.Errorf("create ingest task: tenant_id required")
	}
	if task.ID == "" {
		id, err := newPersistentIngestTaskID()
		if err != nil {
			return err
		}
		task.ID = id
	}
	now := time.Now().UTC()
	task.CreatedAt = now.Format(time.RFC3339Nano)
	task.UpdatedAt = task.CreatedAt
	raw, err := encodePersistentIngestTask(task)
	if err != nil {
		return fmt.Errorf("encode ingest task: %w", err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO ingest_task(id, tenant_id, task_json, created_at, updated_at) VALUES(?, ?, ?, ?, ?)`,
		task.ID, task.TenantID, raw, now, now,
	); err != nil {
		return fmt.Errorf("create ingest task: %w", err)
	}
	return nil
}

func (s *SQLIngestTaskStore) Get(ctx context.Context, id string) (*IngestTask, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT task_json FROM ingest_task WHERE id = ?`, id).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get ingest task: %w", err)
	}
	return decodePersistentIngestTask(raw)
}

func (s *SQLIngestTaskStore) List(ctx context.Context, tenantID string) ([]*IngestTask, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, fmt.Errorf("list ingest tasks: tenant_id required")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT task_json FROM ingest_task WHERE tenant_id = ? ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list ingest tasks: %w", err)
	}
	defer rows.Close()
	tasks := make([]*IngestTask, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		task, err := decodePersistentIngestTask(raw)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (s *SQLIngestTaskStore) Save(ctx context.Context, task *IngestTask) error {
	if task == nil || strings.TrimSpace(task.ID) == "" || strings.TrimSpace(task.TenantID) == "" {
		return fmt.Errorf("save ingest task: id and tenant_id required")
	}
	updatedAt := time.Now().UTC()
	task.UpdatedAt = updatedAt.Format(time.RFC3339Nano)
	raw, err := encodePersistentIngestTask(task)
	if err != nil {
		return fmt.Errorf("encode ingest task: %w", err)
	}
	result, err := s.db.ExecContext(ctx,
		`UPDATE ingest_task SET task_json = ?, updated_at = ? WHERE id = ? AND tenant_id = ?`,
		raw, updatedAt, task.ID, task.TenantID,
	)
	if err != nil {
		return fmt.Errorf("save ingest task: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("save ingest task: task %q not found for tenant", task.ID)
	}
	return nil
}

func decodePersistentIngestTask(raw []byte) (*IngestTask, error) {
	var payload persistentIngestTaskPayload
	if err := json.Unmarshal(raw, &payload); err == nil && payload.Task.ID != "" {
		payload.Task.Recognition = payload.Recognition
		payload.Task.Mapping = payload.Mapping
		if payload.Task.TenantID == "" {
			return nil, fmt.Errorf("decode ingest task: persisted identity is incomplete")
		}
		return &payload.Task, nil
	}

	// Backward-compatible read for rows written before the persistence envelope
	// was introduced. Their private working state was never stored, but the task
	// identity and public progress remain recoverable.
	var task IngestTask
	if err := json.Unmarshal(raw, &task); err != nil {
		return nil, fmt.Errorf("decode ingest task: %w", err)
	}
	if task.ID == "" || task.TenantID == "" {
		return nil, fmt.Errorf("decode ingest task: persisted identity is incomplete")
	}
	return &task, nil
}

func encodePersistentIngestTask(task *IngestTask) ([]byte, error) {
	payload := persistentIngestTaskPayload{
		Task:        *task,
		Recognition: task.Recognition,
		Mapping:     task.Mapping,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode ingest task: %w", err)
	}
	return raw, nil
}

func newPersistentIngestTaskID() (string, error) {
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("generate ingest task id: %w", err)
	}
	return "ingest-" + hex.EncodeToString(random), nil
}
