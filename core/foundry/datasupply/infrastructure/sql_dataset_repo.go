package infrastructure

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/ports"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// SQLDatasetRepo persists the dataset catalog and its immutable profile
// payload in the same database as the CognitiveFactory workspace.  The
// denormalized payload keeps the domain value objects intact while indexed
// columns support the data-center filters used by the UI.
type SQLDatasetRepo struct {
	db *sqlutil.DB
}

func NewSQLDatasetRepo(db *sql.DB) *SQLDatasetRepo {
	if db == nil {
		return &SQLDatasetRepo{}
	}
	return &SQLDatasetRepo{db: sqlutil.Wrap(db)}
}

func (r *SQLDatasetRepo) Migrate(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("dataset repo database is not configured")
	}
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS cognitive_factory_dataset (
		id             VARCHAR(255) PRIMARY KEY,
		data_source_id VARCHAR(255) NOT NULL,
		name           VARCHAR(512) NOT NULL,
		kind           VARCHAR(64) NOT NULL,
		status         VARCHAR(64) NOT NULL,
		revision       VARCHAR(255),
		digest         VARCHAR(255),
		payload_json   TEXT NOT NULL,
		created_at     VARCHAR(64),
		updated_at     VARCHAR(64)
	)`)
	if err != nil {
		return fmt.Errorf("dataset repo migrate: %w", err)
	}
	_, err = r.db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_factory_dataset_source ON cognitive_factory_dataset (data_source_id)`)
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "already exists") {
		return fmt.Errorf("dataset repo index: %w", err)
	}
	return nil
}

func (r *SQLDatasetRepo) Save(ctx context.Context, ds *domain.Dataset) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("dataset repo database is not configured")
	}
	if ds == nil {
		return fmt.Errorf("dataset is required")
	}
	if err := ds.Validate(); err != nil {
		return err
	}
	payload, err := json.Marshal(ds)
	if err != nil {
		return fmt.Errorf("encode dataset %s: %w", ds.ID, err)
	}
	result, err := r.db.ExecContext(ctx, `UPDATE cognitive_factory_dataset
		SET data_source_id = ?, name = ?, kind = ?, status = ?, revision = ?, digest = ?, payload_json = ?, created_at = ?, updated_at = ?
		WHERE id = ?`, ds.DataSourceID, ds.Name, ds.Kind, ds.Status, ds.Revision, ds.Digest, string(payload), ds.CreatedAt, ds.UpdatedAt, ds.ID)
	if err != nil {
		return fmt.Errorf("update dataset %s: %w", ds.ID, err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect dataset %s update: %w", ds.ID, err)
	}
	if rows > 0 {
		return nil
	}
	if _, err := r.db.ExecContext(ctx, `INSERT INTO cognitive_factory_dataset
		(id, data_source_id, name, kind, status, revision, digest, payload_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, ds.ID, ds.DataSourceID, ds.Name, ds.Kind, ds.Status, ds.Revision, ds.Digest, string(payload), ds.CreatedAt, ds.UpdatedAt); err != nil {
		return fmt.Errorf("insert dataset %s: %w", ds.ID, err)
	}
	return nil
}

func (r *SQLDatasetRepo) Get(ctx context.Context, id string) (*domain.Dataset, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("dataset repo database is not configured")
	}
	var payload string
	err := r.db.QueryRowContext(ctx, `SELECT payload_json FROM cognitive_factory_dataset WHERE id = ?`, strings.TrimSpace(id)).Scan(&payload)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get dataset %s: %w", id, err)
	}
	var ds domain.Dataset
	if err := json.Unmarshal([]byte(payload), &ds); err != nil {
		return nil, fmt.Errorf("decode dataset %s: %w", id, err)
	}
	return &ds, nil
}

func (r *SQLDatasetRepo) List(ctx context.Context, q ports.DatasetQuery) ([]*domain.Dataset, int, error) {
	if r == nil || r.db == nil {
		return nil, 0, fmt.Errorf("dataset repo database is not configured")
	}
	where := make([]string, 0, 3)
	args := make([]any, 0, 3)
	if strings.TrimSpace(q.DataSourceID) != "" {
		where = append(where, "data_source_id = ?")
		args = append(args, strings.TrimSpace(q.DataSourceID))
	}
	if q.Kind != "" {
		where = append(where, "kind = ?")
		args = append(args, q.Kind)
	}
	if q.Status != "" {
		where = append(where, "status = ?")
		args = append(args, q.Status)
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM cognitive_factory_dataset"+clause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count datasets: %w", err)
	}
	query := "SELECT payload_json FROM cognitive_factory_dataset" + clause + " ORDER BY updated_at DESC, id"
	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize > 0 {
		query += " LIMIT ? OFFSET ?"
		args = append(args, pageSize, (page-1)*pageSize)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list datasets: %w", err)
	}
	defer rows.Close()
	items := make([]*domain.Dataset, 0)
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, 0, fmt.Errorf("scan dataset: %w", err)
		}
		var ds domain.Dataset
		if err := json.Unmarshal([]byte(payload), &ds); err != nil {
			return nil, 0, fmt.Errorf("decode listed dataset: %w", err)
		}
		items = append(items, &ds)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate datasets: %w", err)
	}
	return items, total, nil
}
