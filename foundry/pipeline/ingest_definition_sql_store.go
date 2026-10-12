package pipeline

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// SQL 持久化存储自 cognitive/ingest_pipeline_sql_store.go 迁入 foundry/pipeline。
// 方言常量 PipelineStoreSQLite/MySQL 是本包的稳定契约，factingestion 的 SQL
// 任务存储直接复用（不再另设副本）。

const (
	PipelineStoreSQLite = "sqlite"
	PipelineStoreMySQL  = "mysql"
)

// SQLPipelineDefinitionStore 持久化当前可变草稿。不可变 PipelineVersion 会使用独立表，
// 避免草稿覆盖发布制品。
type SQLPipelineDefinitionStore struct {
	db      *sql.DB
	dialect string
}

func NewSQLPipelineDefinitionStore(ctx context.Context, db *sql.DB, dialect string) (*SQLPipelineDefinitionStore, error) {
	if db == nil {
		return nil, fmt.Errorf("pipeline definition store: db required")
	}
	store := &SQLPipelineDefinitionStore{db: db, dialect: dialect}
	var ddls []string
	switch dialect {
	case PipelineStoreSQLite:
		ddls = []string{`CREATE TABLE IF NOT EXISTS pipeline_definition_draft (
			task_id TEXT PRIMARY KEY,
			definition_json TEXT NOT NULL,
			revision INTEGER NOT NULL,
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`, `CREATE TABLE IF NOT EXISTS pipeline_version (
			task_id TEXT NOT NULL,
			revision INTEGER NOT NULL,
			version_json TEXT NOT NULL,
			published_at TEXT NOT NULL,
			PRIMARY KEY(task_id, revision)
		)`, `CREATE TABLE IF NOT EXISTS pipeline_sample_run (
			run_id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			revision INTEGER NOT NULL,
			run_json TEXT NOT NULL,
			status TEXT NOT NULL,
			started_at TEXT NOT NULL
		)`, `CREATE TABLE IF NOT EXISTS pipeline_production_run (
			run_id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			revision INTEGER NOT NULL,
			run_json TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`}
	case PipelineStoreMySQL:
		ddls = []string{`CREATE TABLE IF NOT EXISTS pipeline_definition_draft (
			task_id VARCHAR(191) PRIMARY KEY,
			definition_json JSON NOT NULL,
			revision INT NOT NULL,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, `CREATE TABLE IF NOT EXISTS pipeline_version (
			task_id VARCHAR(191) NOT NULL,
			revision INT NOT NULL,
			version_json JSON NOT NULL,
			published_at TIMESTAMP NOT NULL,
			PRIMARY KEY(task_id, revision)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, `CREATE TABLE IF NOT EXISTS pipeline_sample_run (
			run_id VARCHAR(191) PRIMARY KEY,
			task_id VARCHAR(191) NOT NULL,
			revision INT NOT NULL,
			run_json JSON NOT NULL,
			status VARCHAR(32) NOT NULL,
			started_at TIMESTAMP NOT NULL,
			INDEX idx_pipeline_sample_task_started(task_id, started_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, `CREATE TABLE IF NOT EXISTS pipeline_production_run (
			run_id VARCHAR(191) PRIMARY KEY,
			task_id VARCHAR(191) NOT NULL,
			revision INT NOT NULL,
			run_json JSON NOT NULL,
			status VARCHAR(32) NOT NULL,
			created_at TIMESTAMP(6) NOT NULL,
			updated_at TIMESTAMP(6) NOT NULL,
			INDEX idx_pipeline_production_task_created(task_id, created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`}
	default:
		return nil, fmt.Errorf("pipeline definition store: unsupported dialect %q", dialect)
	}
	for _, ddl := range ddls {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return nil, fmt.Errorf("pipeline definition store migrate: %w", err)
		}
	}
	return store, nil
}

func (s *SQLPipelineDefinitionStore) Get(ctx context.Context, taskID string) (*Definition, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT definition_json FROM pipeline_definition_draft WHERE task_id = ?`, taskID).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get pipeline definition: %w", err)
	}
	var definition Definition
	if err := json.Unmarshal(raw, &definition); err != nil {
		return nil, fmt.Errorf("decode pipeline definition: %w", err)
	}
	return &definition, nil
}

func (s *SQLPipelineDefinitionStore) Save(ctx context.Context, taskID string, definition Definition) error {
	raw, err := json.Marshal(definition)
	if err != nil {
		return err
	}
	var statement string
	if s.dialect == PipelineStoreSQLite {
		statement = `INSERT INTO pipeline_definition_draft(task_id, definition_json, revision, updated_at)
			VALUES(?, ?, ?, datetime('now'))
			ON CONFLICT(task_id) DO UPDATE SET definition_json=excluded.definition_json, revision=excluded.revision, updated_at=datetime('now')`
	} else {
		statement = `INSERT INTO pipeline_definition_draft(task_id, definition_json, revision)
			VALUES(?, ?, ?) ON DUPLICATE KEY UPDATE definition_json=VALUES(definition_json), revision=VALUES(revision)`
	}
	if _, err := s.db.ExecContext(ctx, statement, taskID, raw, definition.Metadata.Revision); err != nil {
		return fmt.Errorf("save pipeline definition: %w", err)
	}
	return nil
}

func (s *SQLPipelineDefinitionStore) SaveIfRevision(ctx context.Context, taskID string, definition Definition, expectedRevision int) (bool, error) {
	raw, err := json.Marshal(definition)
	if err != nil {
		return false, err
	}
	statement := `UPDATE pipeline_definition_draft SET definition_json = ?, revision = ? WHERE task_id = ? AND revision = ?`
	if s.dialect == PipelineStoreSQLite {
		statement = `UPDATE pipeline_definition_draft SET definition_json = ?, revision = ?, updated_at = datetime('now') WHERE task_id = ? AND revision = ?`
	}
	result, err := s.db.ExecContext(ctx, statement, raw, definition.Metadata.Revision, taskID, expectedRevision)
	if err != nil {
		return false, fmt.Errorf("update pipeline definition: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected == 1, nil
}

func (s *SQLPipelineDefinitionStore) GetVersion(ctx context.Context, taskID string, revision int) (*PipelineVersion, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT version_json FROM pipeline_version WHERE task_id = ? AND revision = ?`, taskID, revision).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get pipeline version: %w", err)
	}
	var version PipelineVersion
	if err := json.Unmarshal(raw, &version); err != nil {
		return nil, fmt.Errorf("decode pipeline version: %w", err)
	}
	return &version, nil
}

func (s *SQLPipelineDefinitionStore) ListVersions(ctx context.Context, taskID string) ([]PipelineVersion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT version_json FROM pipeline_version WHERE task_id = ? ORDER BY revision DESC`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list pipeline versions: %w", err)
	}
	defer rows.Close()
	versions := make([]PipelineVersion, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var version PipelineVersion
		if err := json.Unmarshal(raw, &version); err != nil {
			return nil, fmt.Errorf("decode pipeline version: %w", err)
		}
		versions = append(versions, version)
	}
	return versions, rows.Err()
}

func (s *SQLPipelineDefinitionStore) CreateVersion(ctx context.Context, version PipelineVersion) error {
	raw, err := json.Marshal(version)
	if err != nil {
		return err
	}
	publishedAt, err := parsePipelineStoreTime(version.PublishedAt, "published_at")
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO pipeline_version(task_id, revision, version_json, published_at) VALUES(?, ?, ?, ?)`,
		version.TaskID, version.Revision, raw, publishedAt,
	); err != nil {
		return fmt.Errorf("create pipeline version: %w", err)
	}
	return nil
}

func (s *SQLPipelineDefinitionStore) CreateSampleRun(ctx context.Context, run PipelineSampleRun) error {
	raw, err := json.Marshal(run)
	if err != nil {
		return err
	}
	startedAt, err := parsePipelineStoreTime(run.Result.StartedAt, "started_at")
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO pipeline_sample_run(run_id, task_id, revision, run_json, status, started_at) VALUES(?, ?, ?, ?, ?, ?)`,
		run.ID, run.TaskID, run.Revision, raw, run.Result.Status, startedAt,
	); err != nil {
		return fmt.Errorf("create pipeline sample run: %w", err)
	}
	return nil
}

func (s *SQLPipelineDefinitionStore) GetSampleRun(ctx context.Context, runID string) (*PipelineSampleRun, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT run_json FROM pipeline_sample_run WHERE run_id = ?`, runID).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get pipeline sample run: %w", err)
	}
	var run PipelineSampleRun
	if err := json.Unmarshal(raw, &run); err != nil {
		return nil, fmt.Errorf("decode pipeline sample run: %w", err)
	}
	return &run, nil
}

func (s *SQLPipelineDefinitionStore) ListSampleRuns(ctx context.Context, taskID string) ([]PipelineSampleRun, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT run_json FROM pipeline_sample_run WHERE task_id = ? ORDER BY started_at DESC`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list pipeline sample runs: %w", err)
	}
	defer rows.Close()
	runs := make([]PipelineSampleRun, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var run PipelineSampleRun
		if err := json.Unmarshal(raw, &run); err != nil {
			return nil, fmt.Errorf("decode pipeline sample run: %w", err)
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (s *SQLPipelineDefinitionStore) CreateProductionRun(ctx context.Context, run PipelineProductionRun) error {
	raw, err := json.Marshal(run)
	if err != nil {
		return err
	}
	createdAt, err := parsePipelineStoreTime(run.CreatedAt, "created_at")
	if err != nil {
		return err
	}
	updatedAt, err := parsePipelineStoreTime(run.UpdatedAt, "updated_at")
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO pipeline_production_run(run_id, task_id, revision, run_json, status, created_at, updated_at) VALUES(?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.TaskID, run.Revision, raw, run.Status, createdAt, updatedAt,
	); err != nil {
		return fmt.Errorf("create pipeline production run: %w", err)
	}
	return nil
}

func (s *SQLPipelineDefinitionStore) SaveProductionRun(ctx context.Context, run PipelineProductionRun) error {
	raw, err := json.Marshal(run)
	if err != nil {
		return err
	}
	updatedAt, err := parsePipelineStoreTime(run.UpdatedAt, "updated_at")
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx,
		`UPDATE pipeline_production_run SET run_json = ?, status = ?, updated_at = ? WHERE run_id = ?`,
		raw, run.Status, updatedAt, run.ID,
	)
	if err != nil {
		return fmt.Errorf("save pipeline production run: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("pipeline production run not found: %s", run.ID)
	}
	return nil
}

func (s *SQLPipelineDefinitionStore) GetProductionRun(ctx context.Context, runID string) (*PipelineProductionRun, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT run_json FROM pipeline_production_run WHERE run_id = ?`, runID).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get pipeline production run: %w", err)
	}
	var run PipelineProductionRun
	if err := json.Unmarshal(raw, &run); err != nil {
		return nil, fmt.Errorf("decode pipeline production run: %w", err)
	}
	return &run, nil
}

func (s *SQLPipelineDefinitionStore) ListProductionRuns(ctx context.Context, taskID string) ([]PipelineProductionRun, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT run_json FROM pipeline_production_run WHERE task_id = ? ORDER BY created_at DESC`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list pipeline production runs: %w", err)
	}
	defer rows.Close()
	runs := make([]PipelineProductionRun, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var run PipelineProductionRun
		if err := json.Unmarshal(raw, &run); err != nil {
			return nil, fmt.Errorf("decode pipeline production run: %w", err)
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (s *SQLPipelineDefinitionStore) ListRecoverableProductionRuns(ctx context.Context) ([]PipelineProductionRun, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT run_json FROM pipeline_production_run WHERE status IN (?, ?) ORDER BY created_at ASC`,
		ProductionRunPending, ProductionRunRunning,
	)
	if err != nil {
		return nil, fmt.Errorf("list recoverable pipeline production runs: %w", err)
	}
	defer rows.Close()
	runs := make([]PipelineProductionRun, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var run PipelineProductionRun
		if err := json.Unmarshal(raw, &run); err != nil {
			return nil, fmt.Errorf("decode recoverable pipeline production run: %w", err)
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func parsePipelineStoreTime(value, field string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("pipeline store %s must be RFC3339: %w", field, err)
	}
	return parsed.UTC(), nil
}
