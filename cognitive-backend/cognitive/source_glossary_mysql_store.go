package cognitive

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// MySQLSourceTermStore 源域术语 MySQL 持久化。镜像 SQLite 版，方言差异：
// datetime('now') → NOW()；TEXT → 显式列类型。
type MySQLSourceTermStore struct {
	db *sql.DB
}

// NewMySQLSourceTermStore 构造并确保表存在。
func NewMySQLSourceTermStore(ctx context.Context, db *sql.DB) (*MySQLSourceTermStore, error) {
	s := &MySQLSourceTermStore{db: db}
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *MySQLSourceTermStore) ensureSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS source_term (
		id           VARCHAR(64) PRIMARY KEY,
		term         VARCHAR(256) NOT NULL,
		definition   TEXT,
		note         TEXT,
		category     VARCHAR(256),
		updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_source_term_category (category)
	)`)
	if err != nil {
		return fmt.Errorf("source_term_store: ensure schema: %w", err)
	}
	return nil
}

func (s *MySQLSourceTermStore) Count(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM source_term`).Scan(&n)
	return n, err
}

func (s *MySQLSourceTermStore) List(ctx context.Context, filter SourceTermFilter) ([]SourceTerm, error) {
	q := `SELECT id, term, definition, note, category, updated_at FROM source_term`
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

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("source_term_store: list: %w", err)
	}
	defer rows.Close()

	var out []SourceTerm
	for rows.Next() {
		t, err := scanSourceTerm(rows)
		if err != nil {
			return nil, err
		}
		if filter.Query != "" && !termMatches(t, filter.Query) {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *MySQLSourceTermStore) GetByID(ctx context.Context, id string) (*SourceTerm, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, term, definition, note, category, updated_at FROM source_term WHERE id = ?`, id)
	t, err := scanSourceTermRow(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("source_term_store: get %s: %w", id, err)
	}
	return &t, nil
}

func (s *MySQLSourceTermStore) Create(ctx context.Context, t *SourceTerm) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("sterm-%d", time.Now().UnixMilli())
	}
	t.UpdatedAt = time.Now()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO source_term (id, term, definition, note, category, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		t.ID, t.Term, t.Definition, t.Note, t.Category, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: create: %w", err)
	}
	return nil
}

func (s *MySQLSourceTermStore) Update(ctx context.Context, t *SourceTerm) error {
	t.UpdatedAt = time.Now()
	_, err := s.db.ExecContext(ctx,
		`UPDATE source_term SET term=?, definition=?, note=?, category=?, updated_at=? WHERE id=?`,
		t.Term, t.Definition, t.Note, t.Category, t.UpdatedAt, t.ID,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: update: %w", err)
	}
	return nil
}
