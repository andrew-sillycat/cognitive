package glossary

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
		id            TEXT PRIMARY KEY,
		term          TEXT NOT NULL,
		aliases_json  TEXT,
		definition    TEXT,
		note          TEXT,
		standard_code TEXT,
		category      TEXT,
		updated_at    TEXT NOT NULL DEFAULT (datetime('now'))
	)`)
	if err != nil {
		return fmt.Errorf("source_term_store: ensure schema: %w", err)
	}
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE source_term ADD COLUMN standard_code TEXT`)
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE source_term ADD COLUMN aliases_json TEXT`)
	return nil
}

func (s *SQLiteSourceTermStore) Count(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM source_term`).Scan(&n)
	return n, err
}

func (s *SQLiteSourceTermStore) List(ctx context.Context, filter SourceTermFilter) ([]SourceTerm, error) {
	q := `SELECT id, term, aliases_json, definition, note, standard_code, category, updated_at FROM source_term`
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
		// query 关键词在应用层过滤（命中标准词/释义/别名）。
		if filter.Query != "" && !termMatches(t, filter.Query) {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *SQLiteSourceTermStore) GetByID(ctx context.Context, id string) (*SourceTerm, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, term, aliases_json, definition, note, standard_code, category, updated_at FROM source_term WHERE id = ?`, id)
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
		t.ID = nextSourceTermID()
	}
	t.UpdatedAt = time.Now()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO source_term (id, term, aliases_json, definition, note, standard_code, category, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Term, encodeAliasesJSON(t.Aliases), t.Definition, t.Note, t.StandardCode, t.Category, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("source_term_store: create: %w", err)
	}
	return nil
}

func (s *SQLiteSourceTermStore) Update(ctx context.Context, t *SourceTerm) error {
	t.UpdatedAt = time.Now()
	res, err := s.db.ExecContext(ctx,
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

func (s *SQLiteSourceTermStore) Delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM source_term WHERE id = ?`, id)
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

// --- scan helpers ---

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

func scanSourceTerm(rows *sql.Rows) (SourceTerm, error) {
	var t SourceTerm
	var aliasesJSON, def, note, stdCode, category sql.NullString
	var updatedAt sql.NullString
	if err := rows.Scan(&t.ID, &t.Term, &aliasesJSON, &def, &note, &stdCode, &category, &updatedAt); err != nil {
		return t, err
	}
	fillSourceTerm(&t, aliasesJSON, def, note, stdCode, category, updatedAt)
	return t, nil
}

func scanSourceTermRow(row *sql.Row) (SourceTerm, error) {
	var t SourceTerm
	var aliasesJSON, def, note, stdCode, category sql.NullString
	var updatedAt sql.NullString
	if err := row.Scan(&t.ID, &t.Term, &aliasesJSON, &def, &note, &stdCode, &category, &updatedAt); err != nil {
		return t, err
	}
	fillSourceTerm(&t, aliasesJSON, def, note, stdCode, category, updatedAt)
	return t, nil
}

func fillSourceTerm(t *SourceTerm, aliasesJSON, def, note, stdCode, category, updatedAt sql.NullString) {
	t.Aliases = decodeAliasesJSON(aliasesJSON.String)
	t.Definition = def.String
	t.Note = note.String
	t.StandardCode = stdCode.String
	t.Category = category.String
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
