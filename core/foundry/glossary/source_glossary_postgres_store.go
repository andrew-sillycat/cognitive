package glossary

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"dintal.io/ontology/store/sqlutil"
)

// PostgresSourceTermStore 源域术语 PostgreSQL 持久化（原生扫描 TIMESTAMPTZ 到 time.Time）。
type PostgresSourceTermStore struct {
	db *sql.DB
}

func NewPostgresSourceTermStore(ctx context.Context, db *sql.DB) (*PostgresSourceTermStore, error) {
	s := &PostgresSourceTermStore{db: db}
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *PostgresSourceTermStore) ensureSchema(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS source_term (
			id         VARCHAR(64) PRIMARY KEY,
			term       VARCHAR(256) NOT NULL,
			definition TEXT,
			note       TEXT,
			category   VARCHAR(256),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_source_term_category ON source_term (category)`,
	}
	for _, ddl := range stmts {
		if _, err := s.db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("source_term_store: ensure schema: %w", err)
		}
	}
	return nil
}

func (s *PostgresSourceTermStore) Count(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM source_term`).Scan(&n)
	return n, err
}

func (s *PostgresSourceTermStore) List(ctx context.Context, filter SourceTermFilter) ([]SourceTerm, error) {
	q := `SELECT id, term, COALESCE(definition,''), COALESCE(note,''), COALESCE(category,''), updated_at FROM source_term`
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
		if err := rows.Scan(&t.ID, &t.Term, &t.Definition, &t.Note, &t.Category, &t.UpdatedAt); err != nil {
			return nil, err
		}
		if filter.Query != "" && !termMatches(t, filter.Query) {
			continue
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *PostgresSourceTermStore) GetByID(ctx context.Context, id string) (*SourceTerm, error) {
	var t SourceTerm
	err := sqlutil.QueryRowPostgres(ctx, s.db,
		`SELECT id, term, COALESCE(definition,''), COALESCE(note,''), COALESCE(category,''), updated_at FROM source_term WHERE id = ?`, id,
	).Scan(&t.ID, &t.Term, &t.Definition, &t.Note, &t.Category, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("source_term_store: get %s: %w", id, err)
	}
	return &t, nil
}

func (s *PostgresSourceTermStore) Create(ctx context.Context, t *SourceTerm) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("sterm-%d", time.Now().UnixMilli())
	}
	t.UpdatedAt = time.Now()
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`INSERT INTO source_term (id, term, definition, note, category, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		t.ID, t.Term, t.Definition, t.Note, t.Category, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: create: %w", err)
	}
	return nil
}

func (s *PostgresSourceTermStore) Update(ctx context.Context, t *SourceTerm) error {
	t.UpdatedAt = time.Now()
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`UPDATE source_term SET term=?, definition=?, note=?, category=?, updated_at=? WHERE id=?`,
		t.Term, t.Definition, t.Note, t.Category, t.UpdatedAt, t.ID,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: update: %w", err)
	}
	return nil
}
