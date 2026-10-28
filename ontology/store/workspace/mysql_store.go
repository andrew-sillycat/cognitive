package workspace

import (
	"context"
	"database/sql"
	"fmt"
)

// MySQLStore 是 workspace Store 的 MySQL 实现。
type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}

func (s *MySQLStore) Migrate(ctx context.Context) error {
	for _, ddl := range mysqlDDL {
		if _, err := s.db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("workspace mysql migrate: %w", err)
		}
	}
	return nil
}

var mysqlDDL = []string{
	`CREATE TABLE IF NOT EXISTS workspace (
		id          VARCHAR(64) PRIMARY KEY,
		name        VARCHAR(200) NOT NULL,
		description TEXT,
		status      VARCHAR(20) NOT NULL DEFAULT 'active',
		created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS workspace_source_ref (
		workspace_id VARCHAR(64) NOT NULL,
		source_id    VARCHAR(64) NOT NULL,
		added_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (workspace_id, source_id),
		INDEX idx_ws_source_ref_ws (workspace_id)
	)`,
	`CREATE TABLE IF NOT EXISTS workspace_cognition (
		id           BIGINT PRIMARY KEY AUTO_INCREMENT,
		workspace_id VARCHAR(64) NOT NULL,
		target_kind  VARCHAR(20) NOT NULL,
		target_id    VARCHAR(200) NOT NULL,
		` + "`key`" + `  VARCHAR(50) NOT NULL,
		value        TEXT NOT NULL,
		updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_ws_cognition (workspace_id, target_kind, target_id, ` + "`key`" + `),
		INDEX idx_ws_cognition_ws (workspace_id),
		INDEX idx_ws_cognition_target (target_kind, target_id)
	)`,
}

// --- workspace CRUD ---

func (s *MySQLStore) CreateWorkspace(ctx context.Context, ws *Workspace) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO workspace (id, name, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		ws.ID, ws.Name, ws.Description, ws.Status, ws.CreatedAt, ws.UpdatedAt,
	)
	return err
}

func (s *MySQLStore) GetWorkspace(ctx context.Context, id string) (*Workspace, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, description, status, created_at, updated_at FROM workspace WHERE id = ?`, id)
	ws := &Workspace{}
	if err := row.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.Status, &ws.CreatedAt, &ws.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return ws, nil
}

func (s *MySQLStore) ListWorkspaces(ctx context.Context) ([]*Workspace, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, description, status, created_at, updated_at FROM workspace ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Workspace
	for rows.Next() {
		ws := &Workspace{}
		if err := rows.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.Status, &ws.CreatedAt, &ws.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, ws)
	}
	return out, nil
}

func (s *MySQLStore) UpdateWorkspace(ctx context.Context, ws *Workspace) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE workspace SET name = ?, description = ?, status = ?, updated_at = NOW() WHERE id = ?`,
		ws.Name, ws.Description, ws.Status, ws.ID,
	)
	return err
}

// --- source refs ---

func (s *MySQLStore) AddSourceRef(ctx context.Context, workspaceID, sourceID string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT IGNORE INTO workspace_source_ref (workspace_id, source_id) VALUES (?, ?)`,
		workspaceID, sourceID,
	)
	return err
}

func (s *MySQLStore) RemoveSourceRef(ctx context.Context, workspaceID, sourceID string) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM workspace_source_ref WHERE workspace_id = ? AND source_id = ?`,
		workspaceID, sourceID,
	)
	return err
}

func (s *MySQLStore) ListSourceRefs(ctx context.Context, workspaceID string) ([]string, error) {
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

func (s *MySQLStore) PutCognition(ctx context.Context, c *Cognition) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO workspace_cognition (workspace_id, target_kind, target_id, `key`, value) VALUES (?, ?, ?, ?, ?) "+
			"ON DUPLICATE KEY UPDATE value = VALUES(value), updated_at = NOW()",
		c.WorkspaceID, c.TargetKind, c.TargetID, c.Key, c.Value,
	)
	return err
}

func (s *MySQLStore) GetCognitions(ctx context.Context, workspaceID, targetKind, targetID string) ([]*Cognition, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT workspace_id, target_kind, target_id, `key`, value, updated_at FROM workspace_cognition WHERE workspace_id = ? AND target_kind = ? AND target_id = ? ORDER BY `key`",
		workspaceID, targetKind, targetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCognitionsMySQL(rows)
}

func (s *MySQLStore) ListCognitionsByWorkspace(ctx context.Context, workspaceID, targetKind string) ([]*Cognition, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT workspace_id, target_kind, target_id, `key`, value, updated_at FROM workspace_cognition WHERE workspace_id = ? AND target_kind = ? ORDER BY target_id, `key`",
		workspaceID, targetKind,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCognitionsMySQL(rows)
}

func (s *MySQLStore) DeleteCognition(ctx context.Context, workspaceID, targetKind, targetID, key string) error {
	_, err := s.db.ExecContext(ctx,
		"DELETE FROM workspace_cognition WHERE workspace_id = ? AND target_kind = ? AND target_id = ? AND `key` = ?",
		workspaceID, targetKind, targetID, key,
	)
	return err
}

func scanCognitionsMySQL(rows *sql.Rows) ([]*Cognition, error) {
	var out []*Cognition
	for rows.Next() {
		c := &Cognition{}
		if err := rows.Scan(&c.WorkspaceID, &c.TargetKind, &c.TargetID, &c.Key, &c.Value, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}
