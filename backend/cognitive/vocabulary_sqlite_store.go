package cognitive

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// SQLiteTermStore 业务词汇 SQLite 持久化。镜像 MySQLTermStore，满足同一 TermStore 接口。
//
// 与 mysql 版差异（仅方言）：
//   - 1× NOW() → datetime('now')：Update 的 updated_at 列（应用层填时戳，SQLite 无 ON UPDATE）
type SQLiteTermStore struct {
	db *sql.DB
}

func NewSQLiteTermStore(db *sql.DB) *SQLiteTermStore {
	return &SQLiteTermStore{db: db}
}

func (s *SQLiteTermStore) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM glossary_term").Scan(&count)
	return count, err
}

func (s *SQLiteTermStore) List(ctx context.Context, filter TermFilter) ([]GlossaryTerm, error) {
	query := "SELECT id, term, definition, tags, status, updated_at FROM glossary_term WHERE 1=1"
	var args []any
	if filter.Status != "" {
		query += " AND status = ?"
		args = append(args, filter.Status)
	}
	if filter.Query != "" {
		query += " AND (term LIKE ? OR definition LIKE ?)"
		like := "%" + filter.Query + "%"
		args = append(args, like, like)
	}
	query += " ORDER BY updated_at DESC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []GlossaryTerm
	for rows.Next() {
		var t GlossaryTerm
		var tagsJSON []byte
		if err := rows.Scan(&t.ID, &t.Term, &t.Definition, &tagsJSON, &t.Status, &t.UpdatedAt); err != nil {
			return nil, err
		}
		if len(tagsJSON) > 0 {
			json.Unmarshal(tagsJSON, &t.Tags)
		}
		if t.Tags == nil {
			t.Tags = []string{}
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (s *SQLiteTermStore) Create(ctx context.Context, t *GlossaryTerm) error {
	t.ID = fmt.Sprintf("term-%d", time.Now().UnixMilli())
	t.UpdatedAt = time.Now()
	tagsJSON, _ := json.Marshal(t.Tags)
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO glossary_term (id, term, definition, tags, status) VALUES (?, ?, ?, ?, ?)",
		t.ID, t.Term, t.Definition, tagsJSON, t.Status)
	return err
}

func (s *SQLiteTermStore) Update(ctx context.Context, t *GlossaryTerm) error {
	t.UpdatedAt = time.Now()
	tagsJSON, _ := json.Marshal(t.Tags)
	_, err := s.db.ExecContext(ctx,
		"UPDATE glossary_term SET term=?, definition=?, tags=?, status=?, updated_at=datetime('now') WHERE id=?",
		t.Term, t.Definition, tagsJSON, t.Status, t.ID)
	return err
}

// SQLiteBusinessDomainStore 业务领域 SQLite 持久化。镜像 MySQLBusinessDomainStore，
// 满足同一 BusinessDomainStore 接口。无 MySQL 专有 DML（Create 的 updated_at 在 Go 层设置）。
type SQLiteBusinessDomainStore struct {
	db *sql.DB
}

func NewSQLiteBusinessDomainStore(db *sql.DB) *SQLiteBusinessDomainStore {
	return &SQLiteBusinessDomainStore{db: db}
}

func (s *SQLiteBusinessDomainStore) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM business_domain").Scan(&count)
	return count, err
}

func (s *SQLiteBusinessDomainStore) List(ctx context.Context) ([]BusinessDomain, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, description, entity_type_ids, updated_at FROM business_domain ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []BusinessDomain
	for rows.Next() {
		var d BusinessDomain
		var idsJSON []byte
		if err := rows.Scan(&d.ID, &d.Name, &d.Description, &idsJSON, &d.UpdatedAt); err != nil {
			return nil, err
		}
		if len(idsJSON) > 0 {
			json.Unmarshal(idsJSON, &d.EntityTypeIDs)
		}
		if d.EntityTypeIDs == nil {
			d.EntityTypeIDs = []string{}
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (s *SQLiteBusinessDomainStore) Create(ctx context.Context, d *BusinessDomain) error {
	d.ID = fmt.Sprintf("domain-%d", time.Now().UnixMilli())
	d.UpdatedAt = time.Now()
	idsJSON, _ := json.Marshal(d.EntityTypeIDs)
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO business_domain (id, name, description, entity_type_ids) VALUES (?, ?, ?, ?)",
		d.ID, d.Name, d.Description, idsJSON)
	return err
}
