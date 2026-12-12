package vecstore

import (
	"context"
	"database/sql"
	"fmt"

	"dintal.io/ontology/store/sqlutil"
)

// PostgresStore PostgreSQL 向量缓存实现（镜像 SQLiteStore，使用 BYTEA 与 $1..$N 占位符）。
type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_vec (
		model_version VARCHAR(128) NOT NULL,
		kind          VARCHAR(32)  NOT NULL,
		item_key      VARCHAR(256) NOT NULL,
		item_text     TEXT,
		embedding     BYTEA,
		PRIMARY KEY (model_version, kind, item_key)
	)`)
	if err != nil {
		return fmt.Errorf("vecstore postgres: migrate: %w", err)
	}
	return nil
}

func (s *PostgresStore) LoadByModel(ctx context.Context, modelVersion string) ([]VecItem, error) {
	rows, err := sqlutil.QueryPostgres(ctx, s.db,
		`SELECT kind, item_key, item_text, embedding FROM ontology_vec WHERE model_version = ?`,
		modelVersion)
	if err != nil {
		return nil, fmt.Errorf("vecstore postgres: load %s: %w", modelVersion, err)
	}
	defer rows.Close()
	var out []VecItem
	for rows.Next() {
		var it VecItem
		var text sql.NullString
		var blob []byte
		if err := rows.Scan(&it.Kind, &it.Key, &text, &blob); err != nil {
			return nil, fmt.Errorf("vecstore postgres: scan: %w", err)
		}
		it.Text = text.String
		v, err := decodeVec(blob)
		if err != nil {
			return nil, err
		}
		it.Vec = v
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *PostgresStore) PutVectors(ctx context.Context, modelVersion string, items []VecItem) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("vecstore postgres: begin: %w", err)
	}
	defer tx.Rollback()
	if _, err := sqlutil.ExecPostgres(ctx, tx, `DELETE FROM ontology_vec WHERE model_version = ?`, modelVersion); err != nil {
		return fmt.Errorf("vecstore postgres: delete old: %w", err)
	}
	stmt, err := tx.PrepareContext(ctx, sqlutil.RebindPostgres(
		`INSERT INTO ontology_vec (model_version, kind, item_key, item_text, embedding) VALUES (?, ?, ?, ?, ?)`))
	if err != nil {
		return fmt.Errorf("vecstore postgres: prepare: %w", err)
	}
	defer stmt.Close()
	for _, it := range items {
		blob, err := encodeVec(it.Vec)
		if err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, modelVersion, string(it.Kind), it.Key, it.Text, blob); err != nil {
			return fmt.Errorf("vecstore postgres: insert %s/%s: %w", it.Kind, it.Key, err)
		}
	}
	return tx.Commit()
}

func (s *PostgresStore) DeleteByModel(ctx context.Context, modelVersion string) error {
	_, err := sqlutil.ExecPostgres(ctx, s.db, `DELETE FROM ontology_vec WHERE model_version = ?`, modelVersion)
	if err != nil {
		return fmt.Errorf("vecstore postgres: delete %s: %w", modelVersion, err)
	}
	return nil
}
