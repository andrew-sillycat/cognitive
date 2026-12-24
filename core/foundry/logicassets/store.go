// Package logicassets persists shared Logic drafts independently of project membership.
// Validation and execution belong to the caller; saving a draft grants no data access.
package logicassets

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

var ErrConflict = errors.New("logic draft changed; reload before saving")
var ErrInvalid = errors.New("invalid logic asset")

type Implementation struct {
	Kind   string          `json:"kind"` // rule, code, orchestration
	Config json.RawMessage `json:"config"`
}

// Definition retains the complete editor contract and tests, not only a list projection.
type Definition struct {
	Origin         *Origin         `json:"origin,omitempty"`
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Purpose        string          `json:"purpose"`
	SourceProject  string          `json:"source_project,omitempty"`
	Contract       json.RawMessage `json:"contract"`
	Implementation Implementation  `json:"implementation"`
	Tests          json.RawMessage `json:"tests,omitempty"`
}

type Draft struct {
	Definition
	Revision  int64  `json:"revision"`
	UpdatedAt string `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`
}

// Reader can use a transaction without opening an independent connection.
type Reader struct{ db sqlutil.Executor }

func ReadIn(tx *sqlutil.Tx) *Reader { return &Reader{db: tx} }

type Store struct {
	*Reader
	pool *sqlutil.DB
}

func NewStore(ctx context.Context, db *sql.DB) (*Store, error) {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_logic_draft (
		space_id VARCHAR(192) NOT NULL, id VARCHAR(192) NOT NULL,
		revision BIGINT NOT NULL, payload TEXT NOT NULL, PRIMARY KEY(space_id,id))`)
	if err != nil {
		return nil, err
	}
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_logic_version (
		space_id VARCHAR(192) NOT NULL, id VARCHAR(192) NOT NULL, version VARCHAR(80) NOT NULL,
		payload TEXT NOT NULL, created_at VARCHAR(40) NOT NULL, created_by VARCHAR(192) NOT NULL,
		PRIMARY KEY(space_id,id,version))`)
	if err != nil {
		return nil, err
	}
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS ontology_logic_active(space_id VARCHAR(192) NOT NULL,id VARCHAR(192) NOT NULL,version VARCHAR(80) NOT NULL,revision BIGINT NOT NULL,PRIMARY KEY(space_id,id))`,
		`CREATE TABLE IF NOT EXISTS ontology_logic_run(space_id VARCHAR(192) NOT NULL,id VARCHAR(64) NOT NULL,logic_id VARCHAR(192) NOT NULL,status VARCHAR(16) NOT NULL,started_at VARCHAR(40) NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(space_id,id))`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return nil, err
		}
	}
	pool := sqlutil.Wrap(db)
	return &Store{Reader: &Reader{db: pool}, pool: pool}, nil
}

func (s *Store) GetDraft(ctx context.Context, space, id string) (*Draft, error) {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT payload FROM ontology_logic_draft WHERE space_id=? AND id=?`, space, id).Scan(&raw); err != nil {
		return nil, err
	}
	var d Draft
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Reader) ListDrafts(ctx context.Context, space string) ([]Draft, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT payload FROM ontology_logic_draft WHERE space_id=? ORDER BY id`, space)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Draft{}
	for rows.Next() {
		var raw string
		var d Draft
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &d); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func validate(space string, d Draft) error {
	bad := func(reason string) error { return fmt.Errorf("%w: %s", ErrInvalid, reason) }
	if strings.TrimSpace(space) == "" || len(space) > 192 || strings.TrimSpace(d.ID) == "" || len(d.ID) > 192 || strings.TrimSpace(d.Name) == "" || len(d.Name) > 256 || d.Revision < 0 {
		return bad("space, identity, name or revision")
	}
	switch d.Implementation.Kind {
	case "rule", "code", "orchestration":
	default:
		return bad("implementation kind")
	}
	// Incomplete objects are valid drafts; malformed or non-object configurations are not.
	for _, raw := range []json.RawMessage{d.Contract, d.Implementation.Config} {
		var object map[string]json.RawMessage
		if len(raw) > 2<<20 || json.Unmarshal(raw, &object) != nil || object == nil {
			return bad("contract and implementation config must be JSON objects")
		}
	}
	if len(d.Tests) > 2<<20 || (len(d.Tests) > 0 && !json.Valid(d.Tests)) {
		return bad("tests JSON")
	}
	if len(d.Purpose) > 32000 || len(d.SourceProject) > 192 {
		return bad("metadata too large")
	}
	return nil
}

// SaveDraft uses compare-and-swap: revision zero creates, a positive revision updates.
// The original row survives failed writes; project metadata is never a storage namespace.
func (s *Store) SaveDraft(ctx context.Context, space, actor string, d Draft) (*Draft, error) {
	if err := validate(space, d); err != nil {
		return nil, err
	}
	expected := d.Revision
	if expected == 0 && d.Origin != nil {
		return nil, fmt.Errorf("%w: origin is managed by migration", ErrInvalid)
	}
	if expected > 0 {
		current, err := s.GetDraft(ctx, space, d.ID)
		if err != nil {
			return nil, err
		}
		if current.Revision != expected {
			return nil, ErrConflict
		}
		// Origin is immutable server-owned evidence, not an editable field.
		d.Origin = current.Origin
	}
	d.Revision++
	d.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	d.UpdatedBy = actor
	raw, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	if expected == 0 {
		// Conditional insertion avoids treating an existing identity as an overwrite.
		result, err := s.db.ExecContext(ctx, `INSERT INTO ontology_logic_draft(space_id,id,revision,payload) SELECT ?,?,?,? WHERE NOT EXISTS (SELECT 1 FROM ontology_logic_draft WHERE space_id=? AND id=?)`, space, d.ID, d.Revision, string(raw), space, d.ID)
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
	} else {
		result, err := s.db.ExecContext(ctx, `UPDATE ontology_logic_draft SET revision=?,payload=? WHERE space_id=? AND id=? AND revision=?`, d.Revision, string(raw), space, d.ID, expected)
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
	}
	return &d, nil
}
