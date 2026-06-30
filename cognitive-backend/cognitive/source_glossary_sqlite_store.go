package cognitive

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// SQLiteSourceTermStore 源域术语 SQLite 持久化。
// 纯 Go modernc.org/sqlite。避开旧 vocabulary store 的 NOW() 方言坑：
// 时戳一律应用层 time.Now() 填入，建表用 datetime('now') 默认值。
type SQLiteSourceTermStore struct {
	db *sql.DB
}

// NewSQLiteSourceTermStore 构造并确保表存在（自包含 DDL，不依赖 ontology migrate）。
// 首次空库自动写入种子数据，方便本地开发无需手动导入。
func NewSQLiteSourceTermStore(ctx context.Context, db *sql.DB) (*SQLiteSourceTermStore, error) {
	s := &SQLiteSourceTermStore{db: db}
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}
	if err := s.seedIfEmpty(ctx); err != nil {
		// 种子失败不致命，只告警
		_ = err
	}
	return s, nil
}

func (s *SQLiteSourceTermStore) seedIfEmpty(ctx context.Context) error {
	n, err := s.Count(ctx)
	if err != nil || n > 0 {
		return err
	}
	mem := NewMemSourceTermStore()
	items, _ := mem.List(ctx, SourceTermFilter{})
	for i := range items {
		if e := s.Create(ctx, &items[i]); e != nil {
			return e
		}
	}
	return nil
}

func (s *SQLiteSourceTermStore) ensureSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS source_term (
		id           TEXT PRIMARY KEY,
		standard_id  TEXT,
		term         TEXT NOT NULL,
		definition   TEXT,
		term_usage   TEXT,
		aliases      TEXT,
		category     TEXT,
		status       TEXT NOT NULL DEFAULT 'draft',
		updated_at   TEXT NOT NULL DEFAULT (datetime('now'))
	)`)
	if err != nil {
		return fmt.Errorf("source_term_store: ensure schema: %w", err)
	}
	return nil
}

func (s *SQLiteSourceTermStore) Count(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM source_term`).Scan(&n)
	return n, err
}

func (s *SQLiteSourceTermStore) List(ctx context.Context, filter SourceTermFilter) ([]SourceTerm, error) {
	q := `SELECT id, standard_id, term, definition, term_usage, aliases, category, status, updated_at FROM source_term`
	var conds []string
	var args []any
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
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
		// query 关键词在应用层过滤（命中标准词/释义/别名）。
		if filter.Query != "" && !termMatches(t, filter.Query) {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *SQLiteSourceTermStore) GetByID(ctx context.Context, id string) (*SourceTerm, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, standard_id, term, definition, term_usage, aliases, category, status, updated_at FROM source_term WHERE id = ?`, id)
	t, err := scanSourceTermRow(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("source_term_store: get %s: %w", id, err)
	}
	return &t, nil
}

func (s *SQLiteSourceTermStore) Create(ctx context.Context, t *SourceTerm) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("sterm-%d", time.Now().UnixMilli())
	}
	t.UpdatedAt = time.Now()
	aliasesJSON, _ := json.Marshal(t.Aliases)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO source_term (id, standard_id, term, definition, term_usage, aliases, category, status, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, nullStr2(t.StandardID), t.Term, t.Definition, t.Usage, string(aliasesJSON), t.Category, t.Status, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: create: %w", err)
	}
	return nil
}

func (s *SQLiteSourceTermStore) Update(ctx context.Context, t *SourceTerm) error {
	t.UpdatedAt = time.Now()
	aliasesJSON, _ := json.Marshal(t.Aliases)
	_, err := s.db.ExecContext(ctx,
		`UPDATE source_term SET standard_id=?, term=?, definition=?, term_usage=?, aliases=?, category=?, status=?, updated_at=? WHERE id=?`,
		nullStr2(t.StandardID), t.Term, t.Definition, t.Usage, string(aliasesJSON), t.Category, t.Status, t.UpdatedAt, t.ID,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: update: %w", err)
	}
	return nil
}

// --- scan helpers ---

func scanSourceTerm(rows *sql.Rows) (SourceTerm, error) {
	var t SourceTerm
	var standardID, def, usage, aliases, category sql.NullString
	var updatedAt sql.NullString
	if err := rows.Scan(&t.ID, &standardID, &t.Term, &def, &usage, &aliases, &category, &t.Status, &updatedAt); err != nil {
		return t, err
	}
	fillSourceTerm(&t, standardID, def, usage, aliases, category, updatedAt)
	return t, nil
}

func scanSourceTermRow(row *sql.Row) (SourceTerm, error) {
	var t SourceTerm
	var standardID, def, usage, aliases, category sql.NullString
	var updatedAt sql.NullString
	if err := row.Scan(&t.ID, &standardID, &t.Term, &def, &usage, &aliases, &category, &t.Status, &updatedAt); err != nil {
		return t, err
	}
	fillSourceTerm(&t, standardID, def, usage, aliases, category, updatedAt)
	return t, nil
}

func fillSourceTerm(t *SourceTerm, standardID, def, usage, aliases, category, updatedAt sql.NullString) {
	t.StandardID = standardID.String
	t.Definition = def.String
	t.Usage = usage.String
	t.Category = category.String
	t.Aliases = []string{}
	if aliases.Valid && aliases.String != "" {
		json.Unmarshal([]byte(aliases.String), &t.Aliases)
	}
	if updatedAt.Valid {
		if ts, err := time.Parse("2006-01-02 15:04:05", updatedAt.String); err == nil {
			t.UpdatedAt = ts
		} else if ts, err := time.Parse(time.RFC3339, updatedAt.String); err == nil {
			t.UpdatedAt = ts
		}
	}
}

// nullStr2 空串转 NULL（避免与既有 nullStr 命名冲突，本包私有 helper）。
func nullStr2(s string) any {
	if s == "" {
		return nil
	}
	return s
}
