package glossary

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// SupabaseSourceTermStore 源域术语 PostgreSQL 持久化（原生扫描 TIMESTAMPTZ 到 time.Time）。
type SupabaseSourceTermStore struct {
	db *sql.DB
}

func NewSupabaseSourceTermStore(ctx context.Context, db *sql.DB) (*SupabaseSourceTermStore, error) {
	s := &SupabaseSourceTermStore{db: db}
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *SupabaseSourceTermStore) ensureSchema(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS source_term (
			id            VARCHAR(64) PRIMARY KEY,
			term          VARCHAR(256) NOT NULL,
			aliases_json  TEXT,
			definition    TEXT,
			note          TEXT,
			standard_code VARCHAR(128),
			category      VARCHAR(256),
			updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE source_term ADD COLUMN IF NOT EXISTS standard_code VARCHAR(128)`,
		`ALTER TABLE source_term ADD COLUMN IF NOT EXISTS aliases_json TEXT`,
		`CREATE INDEX IF NOT EXISTS idx_source_term_category ON source_term (category)`,
	}
	for _, ddl := range stmts {
		if _, err := s.db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("source_term_store: ensure schema: %w", err)
		}
	}
	return nil
}

func (s *SupabaseSourceTermStore) Count(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM source_term`).Scan(&n)
	return n, err
}

func (s *SupabaseSourceTermStore) List(ctx context.Context, filter SourceTermFilter) ([]SourceTerm, error) {
	q := `SELECT id, term, COALESCE(aliases_json,''), COALESCE(definition,''), COALESCE(note,''), COALESCE(standard_code,''), COALESCE(category,''), updated_at FROM source_term`
	var conds []string
	var args []any
	if filter.Category != "" {
		conds = append(conds, "category LIKE ?")
		args = append(args, filter.Category+"%")
	}
	if len(conds) > 0 {
		q += " WHERE " + strings.Join(conds, " AND ")
	}
	q += " ORDER BY id"

	rows, err := sqlutil.QueryPostgres(ctx, s.db, q, args...)
	if err != nil {
		return nil, fmt.Errorf("source_term_store: list: %w", err)
	}
	defer rows.Close()

	var out []SourceTerm
	for rows.Next() {
		var t SourceTerm
		var aliasesRaw string
		if err := rows.Scan(&t.ID, &t.Term, &aliasesRaw, &t.Definition, &t.Note, &t.StandardCode, &t.Category, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.Aliases = decodeAliasesJSON(aliasesRaw)
		if filter.Query != "" && !termMatches(t, filter.Query) {
			continue
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *SupabaseSourceTermStore) GetByID(ctx context.Context, id string) (*SourceTerm, error) {
	var t SourceTerm
	var aliasesRaw string
	err := sqlutil.QueryRowPostgres(ctx, s.db,
		`SELECT id, term, COALESCE(aliases_json,''), COALESCE(definition,''), COALESCE(note,''), COALESCE(standard_code,''), COALESCE(category,''), updated_at FROM source_term WHERE id = ?`, id,
	).Scan(&t.ID, &t.Term, &aliasesRaw, &t.Definition, &t.Note, &t.StandardCode, &t.Category, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("source_term_store: get %s: %w", id, err)
	}
	t.Aliases = decodeAliasesJSON(aliasesRaw)
	return &t, nil
}

func (s *SupabaseSourceTermStore) Create(ctx context.Context, t *SourceTerm) error {
	if t.ID == "" {
		t.ID = nextSourceTermID()
	}
	t.UpdatedAt = time.Now()
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`INSERT INTO source_term (id, term, aliases_json, definition, note, standard_code, category, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Term, encodeAliasesJSON(t.Aliases), t.Definition, t.Note, t.StandardCode, t.Category, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: create: %w", err)
	}
	return nil
}

func (s *SupabaseSourceTermStore) Update(ctx context.Context, t *SourceTerm) error {
	t.UpdatedAt = time.Now()
	res, err := sqlutil.ExecPostgres(ctx, s.db,
		`UPDATE source_term SET term=?, aliases_json=?, definition=?, note=?, standard_code=?, category=?, updated_at=? WHERE id=?`,
		t.Term, encodeAliasesJSON(t.Aliases), t.Definition, t.Note, t.StandardCode, t.Category, t.UpdatedAt, t.ID,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: update: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrTermNotFound
	}
	return nil
}

func (s *SupabaseSourceTermStore) Delete(ctx context.Context, id string) error {
	res, err := sqlutil.ExecPostgres(ctx, s.db, `DELETE FROM source_term WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("source_term_store: delete: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrTermNotFound
	}
	return nil
}

func encodeAliasesJSON(aliases []string) string {
	if len(aliases) == 0 {
		return ""
	}
	b, err := json.Marshal(aliases)
	if err != nil {
		return ""
	}
	return string(b)
}

func decodeAliasesJSON(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || len(out) == 0 {
		return nil
	}
	return out
}
