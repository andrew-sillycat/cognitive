package glossary

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"dintal.io/ontology/store/sqlutil"
)

// PostgresTermStore 业务词汇 PostgreSQL 持久化。
type PostgresTermStore struct {
	db *sql.DB
}

func NewPostgresTermStore(db *sql.DB) *PostgresTermStore {
	return &PostgresTermStore{db: db}
}

func (s *PostgresTermStore) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM glossary_term").Scan(&count)
	return count, err
}

func (s *PostgresTermStore) List(ctx context.Context, filter TermFilter) ([]GlossaryTerm, error) {
	query := "SELECT id, term, COALESCE(definition,''), tags, status, updated_at FROM glossary_term WHERE 1=1"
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

	rows, err := sqlutil.QueryPostgres(ctx, s.db, query, args...)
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
			_ = json.Unmarshal(tagsJSON, &t.Tags)
		}
		if t.Tags == nil {
			t.Tags = []string{}
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (s *PostgresTermStore) Create(ctx context.Context, t *GlossaryTerm) error {
	t.ID = fmt.Sprintf("term-%d", time.Now().UnixMilli())
	t.UpdatedAt = time.Now()
	tagsJSON, _ := json.Marshal(t.Tags)
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		"INSERT INTO glossary_term (id, term, definition, tags, status) VALUES (?, ?, ?, ?, ?)",
		t.ID, t.Term, t.Definition, tagsJSON, t.Status)
	return err
}

func (s *PostgresTermStore) Update(ctx context.Context, t *GlossaryTerm) error {
	t.UpdatedAt = time.Now()
	tagsJSON, _ := json.Marshal(t.Tags)
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		"UPDATE glossary_term SET term=?, definition=?, tags=?, status=?, updated_at=NOW() WHERE id=?",
		t.Term, t.Definition, tagsJSON, t.Status, t.ID)
	return err
}

// PostgresBusinessDomainStore 业务领域 PostgreSQL 持久化。
type PostgresBusinessDomainStore struct {
	db *sql.DB
}

func NewPostgresBusinessDomainStore(db *sql.DB) *PostgresBusinessDomainStore {
	return &PostgresBusinessDomainStore{db: db}
}

func (s *PostgresBusinessDomainStore) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM business_domain").Scan(&count)
	return count, err
}

func (s *PostgresBusinessDomainStore) List(ctx context.Context) ([]BusinessDomain, error) {
	rows, err := sqlutil.QueryPostgres(ctx, s.db, "SELECT id, name, COALESCE(description,''), entity_type_ids, updated_at FROM business_domain ORDER BY updated_at DESC")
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
			_ = json.Unmarshal(idsJSON, &d.EntityTypeIDs)
		}
		if d.EntityTypeIDs == nil {
			d.EntityTypeIDs = []string{}
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (s *PostgresBusinessDomainStore) Create(ctx context.Context, d *BusinessDomain) error {
	d.ID = fmt.Sprintf("domain-%d", time.Now().UnixMilli())
	d.UpdatedAt = time.Now()
	idsJSON, _ := json.Marshal(d.EntityTypeIDs)
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		"INSERT INTO business_domain (id, name, description, entity_type_ids) VALUES (?, ?, ?, ?)",
		d.ID, d.Name, d.Description, idsJSON)
	return err
}
