package logicassets

import (
	"context"
	"encoding/json"
)

type Active struct {
	Version  string `json:"version"`
	Revision int64  `json:"revision"`
}

func (s *Reader) GetActive(ctx context.Context, space, id string) (*Active, error) {
	var a Active
	err := s.db.QueryRowContext(ctx, `SELECT version,revision FROM ontology_logic_active WHERE space_id=? AND id=?`, space, id).Scan(&a.Version, &a.Revision)
	return &a, err
}

// SetActive is called only after runtime validation; expected is the activation
// revision, not a draft revision. Switching a version never edits that version.
func (s *Store) SetActive(ctx context.Context, space, id, version string, expected int64) (*Active, error) {
	if _, err := s.GetVersion(ctx, space, id, version); err != nil {
		return nil, err
	}
	var query string
	var args []any
	if expected == 0 {
		query = `INSERT INTO ontology_logic_active(space_id,id,version,revision) SELECT ?,?,?,1 WHERE NOT EXISTS(SELECT 1 FROM ontology_logic_active WHERE space_id=? AND id=?)`
		args = []any{space, id, version, space, id}
	} else {
		query = `UPDATE ontology_logic_active SET version=?,revision=revision+1 WHERE space_id=? AND id=? AND revision=?`
		args = []any{version, space, id, expected}
	}
	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, ErrConflict
	}
	return &Active{Version: version, Revision: expected + 1}, nil
}

type Run struct {
	Dependencies []Dependency   `json:"dependencies,omitempty"`
	ID           string         `json:"id"`
	LogicID      string         `json:"logic_id"`
	Version      string         `json:"version"`
	Actor        string         `json:"actor"`
	Status       string         `json:"status"`
	Inputs       map[string]any `json:"inputs"`
	Output       any            `json:"output"`
	Error        string         `json:"error,omitempty"`
	StartedAt    string         `json:"started_at"`
	FinishedAt   string         `json:"finished_at,omitempty"`
	Trace        []RunStep      `json:"trace"`
}
type Dependency struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Version string `json:"version"`
}
type RunStep struct {
	Stage  string `json:"stage"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

func (s *Store) CreateRun(ctx context.Context, space string, run Run) error {
	raw, err := json.Marshal(run)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO ontology_logic_run(space_id,id,logic_id,status,started_at,payload) VALUES(?,?,?,?,?,?)`, space, run.ID, run.LogicID, run.Status, run.StartedAt, string(raw))
	return err
}
func (s *Store) FinishRun(ctx context.Context, space string, run Run) error {
	raw, err := json.Marshal(run)
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, `UPDATE ontology_logic_run SET payload=?,status=? WHERE space_id=? AND id=? AND logic_id=? AND status='running'`, string(raw), run.Status, space, run.ID, run.LogicID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrConflict
	}
	return nil
}
func (s *Store) GetRun(ctx context.Context, space, id string) (*Run, error) {
	var raw string
	var run Run
	if err := s.db.QueryRowContext(ctx, `SELECT payload FROM ontology_logic_run WHERE space_id=? AND id=?`, space, id).Scan(&raw); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(raw), &run); err != nil {
		return nil, err
	}
	return &run, nil
}
func (s *Store) ListRuns(ctx context.Context, space, id string) ([]Run, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT payload FROM ontology_logic_run WHERE space_id=? AND logic_id=? ORDER BY started_at DESC,id DESC LIMIT 100`, space, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Run{}
	for rows.Next() {
		var raw string
		var run Run
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &run); err != nil {
			return nil, err
		}
		items = append(items, run)
	}
	return items, rows.Err()
}
