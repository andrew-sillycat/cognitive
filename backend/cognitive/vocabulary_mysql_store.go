package cognitive

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// MySQLTermStore 业务词汇 MySQL 持久化
type MySQLTermStore struct {
	db *sql.DB
}

func NewMySQLTermStore(db *sql.DB) *MySQLTermStore {
	return &MySQLTermStore{db: db}
}

func (s *MySQLTermStore) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM glossary_term").Scan(&count)
	return count, err
}

func (s *MySQLTermStore) List(ctx context.Context, filter TermFilter) ([]GlossaryTerm, error) {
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

func (s *MySQLTermStore) Create(ctx context.Context, t *GlossaryTerm) error {
	t.ID = fmt.Sprintf("term-%d", time.Now().UnixMilli())
	t.UpdatedAt = time.Now()
	tagsJSON, _ := json.Marshal(t.Tags)
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO glossary_term (id, term, definition, tags, status) VALUES (?, ?, ?, ?, ?)",
		t.ID, t.Term, t.Definition, tagsJSON, t.Status)
	return err
}

func (s *MySQLTermStore) Update(ctx context.Context, t *GlossaryTerm) error {
	t.UpdatedAt = time.Now()
	tagsJSON, _ := json.Marshal(t.Tags)
	_, err := s.db.ExecContext(ctx,
		"UPDATE glossary_term SET term=?, definition=?, tags=?, status=?, updated_at=NOW() WHERE id=?",
		t.Term, t.Definition, tagsJSON, t.Status, t.ID)
	return err
}

// MySQLBusinessDomainStore 业务领域 MySQL 持久化
type MySQLBusinessDomainStore struct {
	db *sql.DB
}

func NewMySQLBusinessDomainStore(db *sql.DB) *MySQLBusinessDomainStore {
	return &MySQLBusinessDomainStore{db: db}
}

func (s *MySQLBusinessDomainStore) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM business_domain").Scan(&count)
	return count, err
}

func (s *MySQLBusinessDomainStore) List(ctx context.Context) ([]BusinessDomain, error) {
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

func (s *MySQLBusinessDomainStore) Create(ctx context.Context, d *BusinessDomain) error {
	d.ID = fmt.Sprintf("domain-%d", time.Now().UnixMilli())
	d.UpdatedAt = time.Now()
	idsJSON, _ := json.Marshal(d.EntityTypeIDs)
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO business_domain (id, name, description, entity_type_ids) VALUES (?, ?, ?, ?)",
		d.ID, d.Name, d.Description, idsJSON)
	return err
}
