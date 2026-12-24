package workspace

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// SupabaseStore 保存工作空间定义与内容。
type SupabaseStore struct {
	db *sql.DB
}

func NewSupabaseStore(db *sql.DB) *SupabaseStore {
	return &SupabaseStore{db: db}
}

func (s *SupabaseStore) Migrate(ctx context.Context) error {
	for _, ddl := range workspaceDDL {
		if _, err := s.db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("workspace supabase migrate: %w", err)
		}
	}
	return nil
}

var workspaceDDL = []string{
	`CREATE TABLE IF NOT EXISTS workspace (
		id          VARCHAR(64) PRIMARY KEY,
		name        VARCHAR(200) NOT NULL,
		description TEXT,
		status      VARCHAR(20) NOT NULL DEFAULT 'active',
		created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE TABLE IF NOT EXISTS workspace_source_ref (
		workspace_id VARCHAR(64) NOT NULL,
		source_id    VARCHAR(64) NOT NULL,
		added_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (workspace_id, source_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_source_ref_ws ON workspace_source_ref (workspace_id)`,
	`CREATE TABLE IF NOT EXISTS workspace_cognition (
		id           BIGSERIAL PRIMARY KEY,
		workspace_id VARCHAR(64) NOT NULL,
		target_kind  VARCHAR(20) NOT NULL,
		target_id    VARCHAR(200) NOT NULL,
		"key"        VARCHAR(50) NOT NULL,
		value        TEXT NOT NULL,
		updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE (workspace_id, target_kind, target_id, "key")
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_cognition_ws ON workspace_cognition (workspace_id)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_cognition_target ON workspace_cognition (target_kind, target_id)`,
}

func (s *SupabaseStore) CreateWorkspace(ctx context.Context, ws *Workspace) error {
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`INSERT INTO workspace (id, name, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		ws.ID, ws.Name, ws.Description, ws.Status, ws.CreatedAt, ws.UpdatedAt,
	)
	return err
}

func (s *SupabaseStore) GetWorkspace(ctx context.Context, id string) (*Workspace, error) {
	row := sqlutil.QueryRowPostgres(ctx, s.db,
		`SELECT id, name, COALESCE(description,''), status, created_at, updated_at FROM workspace WHERE id = ?`, id)
	ws := &Workspace{}
	if err := row.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.Status, &ws.CreatedAt, &ws.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return ws, nil
}

func (s *SupabaseStore) ListWorkspaces(ctx context.Context) ([]*Workspace, error) {
	rows, err := sqlutil.QueryPostgres(ctx, s.db,
		`SELECT id, name, COALESCE(description,''), status, created_at, updated_at FROM workspace ORDER BY created_at DESC`)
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
	return out, rows.Err()
}

func (s *SupabaseStore) UpdateWorkspace(ctx context.Context, ws *Workspace) error {
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`UPDATE workspace SET name = ?, description = ?, status = ?, updated_at = NOW() WHERE id = ?`,
		ws.Name, ws.Description, ws.Status, ws.ID,
	)
	return err
}

func (s *SupabaseStore) AddSourceRef(ctx context.Context, workspaceID, sourceID string) error {
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`INSERT INTO workspace_source_ref (workspace_id, source_id) VALUES (?, ?) ON CONFLICT (workspace_id, source_id) DO NOTHING`,
		workspaceID, sourceID,
	)
	return err
}

func (s *SupabaseStore) RemoveSourceRef(ctx context.Context, workspaceID, sourceID string) error {
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`DELETE FROM workspace_source_ref WHERE workspace_id = ? AND source_id = ?`,
		workspaceID, sourceID,
	)
	return err
}

func (s *SupabaseStore) ListSourceRefs(ctx context.Context, workspaceID string) ([]string, error) {
	rows, err := sqlutil.QueryPostgres(ctx, s.db,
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
	return ids, rows.Err()
}

func (s *SupabaseStore) PutCognition(ctx context.Context, c *Cognition) error {
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`INSERT INTO workspace_cognition (workspace_id, target_kind, target_id, "key", value) VALUES (?, ?, ?, ?, ?) `+
			`ON CONFLICT (workspace_id, target_kind, target_id, "key") DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()`,
		c.WorkspaceID, c.TargetKind, c.TargetID, c.Key, c.Value,
	)
	return err
}

func (s *SupabaseStore) GetCognitions(ctx context.Context, workspaceID, targetKind, targetID string) ([]*Cognition, error) {
	rows, err := sqlutil.QueryPostgres(ctx, s.db,
		`SELECT workspace_id, target_kind, target_id, "key", value, updated_at FROM workspace_cognition WHERE workspace_id = ? AND target_kind = ? AND target_id = ? ORDER BY "key"`,
		workspaceID, targetKind, targetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCognitionsPostgres(rows)
}

func (s *SupabaseStore) ListCognitionsByWorkspace(ctx context.Context, workspaceID, targetKind string) ([]*Cognition, error) {
	rows, err := sqlutil.QueryPostgres(ctx, s.db,
		`SELECT workspace_id, target_kind, target_id, "key", value, updated_at FROM workspace_cognition WHERE workspace_id = ? AND target_kind = ? ORDER BY target_id, "key"`,
		workspaceID, targetKind,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCognitionsPostgres(rows)
}

func (s *SupabaseStore) DeleteCognition(ctx context.Context, workspaceID, targetKind, targetID, key string) error {
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`DELETE FROM workspace_cognition WHERE workspace_id = ? AND target_kind = ? AND target_id = ? AND "key" = ?`,
		workspaceID, targetKind, targetID, key,
	)
	return err
}

func scanCognitionsPostgres(rows *sql.Rows) ([]*Cognition, error) {
	var out []*Cognition
	for rows.Next() {
		c := &Cognition{}
		if err := rows.Scan(&c.WorkspaceID, &c.TargetKind, &c.TargetID, &c.Key, &c.Value, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
