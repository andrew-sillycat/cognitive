package workspace

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// SQLiteStore 是 workspace Store 的 SQLite 实现。
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore 创建 SQLite workspace store。db 应与 ontology 主库共用同一连接。
func NewSQLiteStore(db *sql.DB) *SQLiteStore {
	return &SQLiteStore{db: db}
}

func (s *SQLiteStore) Migrate(ctx context.Context) error {
	for _, ddl := range sqliteDDL {
		if _, err := s.db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("workspace sqlite migrate: %w", err)
		}
	}
	return nil
}

var sqliteDDL = []string{
	`CREATE TABLE IF NOT EXISTS workspace (
		id          TEXT PRIMARY KEY,
		name        TEXT NOT NULL,
		description TEXT,
		status      TEXT NOT NULL DEFAULT 'active',
		created_at  TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE TABLE IF NOT EXISTS workspace_source_ref (
		workspace_id TEXT NOT NULL,
		source_id    TEXT NOT NULL,
		added_at     TEXT NOT NULL DEFAULT (datetime('now')),
		PRIMARY KEY (workspace_id, source_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_source_ref_ws ON workspace_source_ref (workspace_id)`,
	`CREATE TABLE IF NOT EXISTS workspace_cognition (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id TEXT NOT NULL,
		target_kind  TEXT NOT NULL,
		target_id    TEXT NOT NULL,
		key          TEXT NOT NULL,
		value        TEXT NOT NULL,
		updated_at   TEXT NOT NULL DEFAULT (datetime('now')),
		UNIQUE (workspace_id, target_kind, target_id, key)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_cognition_ws ON workspace_cognition (workspace_id)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_cognition_target ON workspace_cognition (target_kind, target_id)`,
}

// --- workspace CRUD ---

func (s *SQLiteStore) CreateWorkspace(ctx context.Context, ws *Workspace) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO workspace (id, name, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		ws.ID, ws.Name, ws.Description, ws.Status, ws.CreatedAt.Format(time.RFC3339), ws.UpdatedAt.Format(time.RFC3339),
	)
	return err
}

func (s *SQLiteStore) GetWorkspace(ctx context.Context, id string) (*Workspace, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, description, status, created_at, updated_at FROM workspace WHERE id = ?`, id)
	ws := &Workspace{}
	var createdAt, updatedAt string
	if err := row.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.Status, &createdAt, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	ws.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	ws.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	return ws, nil
}

func (s *SQLiteStore) ListWorkspaces(ctx context.Context) ([]*Workspace, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, description, status, created_at, updated_at FROM workspace ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Workspace
	for rows.Next() {
		ws := &Workspace{}
		var createdAt, updatedAt string
		if err := rows.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.Status, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		ws.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		ws.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		out = append(out, ws)
	}
	return out, nil
}

func (s *SQLiteStore) UpdateWorkspace(ctx context.Context, ws *Workspace) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE workspace SET name = ?, description = ?, status = ?, updated_at = datetime('now') WHERE id = ?`,
		ws.Name, ws.Description, ws.Status, ws.ID,
	)
	return err
}

// --- source refs ---

func (s *SQLiteStore) AddSourceRef(ctx context.Context, workspaceID, sourceID string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO workspace_source_ref (workspace_id, source_id) VALUES (?, ?)`,
		workspaceID, sourceID,
	)
	return err
}

func (s *SQLiteStore) RemoveSourceRef(ctx context.Context, workspaceID, sourceID string) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM workspace_source_ref WHERE workspace_id = ? AND source_id = ?`,
		workspaceID, sourceID,
	)
	return err
}

func (s *SQLiteStore) ListSourceRefs(ctx context.Context, workspaceID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT source_id FROM workspace_source_ref WHERE workspace_id = ? ORDER BY added_at`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// --- cognition ---

func (s *SQLiteStore) PutCognition(ctx context.Context, c *Cognition) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO workspace_cognition (workspace_id, target_kind, target_id, key, value, updated_at)
		 VALUES (?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT (workspace_id, target_kind, target_id, key)
		 DO UPDATE SET value = excluded.value, updated_at = datetime('now')`,
		c.WorkspaceID, c.TargetKind, c.TargetID, c.Key, c.Value,
	)
	return err
}

func (s *SQLiteStore) GetCognitions(ctx context.Context, workspaceID, targetKind, targetID string) ([]*Cognition, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT workspace_id, target_kind, target_id, key, value, updated_at
		 FROM workspace_cognition
		 WHERE workspace_id = ? AND target_kind = ? AND target_id = ?
		 ORDER BY key`,
		workspaceID, targetKind, targetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCognitions(rows)
}

func (s *SQLiteStore) ListCognitionsByWorkspace(ctx context.Context, workspaceID, targetKind string) ([]*Cognition, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT workspace_id, target_kind, target_id, key, value, updated_at
		 FROM workspace_cognition
		 WHERE workspace_id = ? AND target_kind = ?
		 ORDER BY target_id, key`,
		workspaceID, targetKind,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCognitions(rows)
}

func (s *SQLiteStore) DeleteCognition(ctx context.Context, workspaceID, targetKind, targetID, key string) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM workspace_cognition WHERE workspace_id = ? AND target_kind = ? AND target_id = ? AND key = ?`,
		workspaceID, targetKind, targetID, key,
	)
	return err
}

func scanCognitions(rows *sql.Rows) ([]*Cognition, error) {
	var out []*Cognition
	for rows.Next() {
		c := &Cognition{}
		var updatedAt string
		if err := rows.Scan(&c.WorkspaceID, &c.TargetKind, &c.TargetID, &c.Key, &c.Value, &updatedAt); err != nil {
			return nil, err
		}
		c.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		if c.UpdatedAt.IsZero() {
			c.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
		}
		out = append(out, c)
	}
	return out, nil
}
