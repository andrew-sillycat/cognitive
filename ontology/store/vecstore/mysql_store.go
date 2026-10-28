package vecstore

import (
	"context"
	"database/sql"
	"fmt"
)

// MySQLStore MySQL 向量缓存实现。镜像 SQLiteStore,方言差异:ON CONFLICT → ON DUPLICATE KEY。
//
// 表结构:
//
//	CREATE TABLE ontology_vec (
//	  model_version VARCHAR(128) NOT NULL,
//	  kind          VARCHAR(32)  NOT NULL,
//	  item_key      VARCHAR(256) NOT NULL,
//	  item_text     TEXT,
//	  embedding     LONGBLOB,
//	  PRIMARY KEY (model_version, kind, item_key)
//	)
type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}

func (s *MySQLStore) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_vec (
		model_version VARCHAR(128) NOT NULL,
		kind          VARCHAR(32)  NOT NULL,
		item_key      VARCHAR(256) NOT NULL,
		item_text     TEXT,
		embedding     LONGBLOB,
		PRIMARY KEY (model_version, kind, item_key)
	) DEFAULT CHARSET=utf8mb4`)
	if err != nil {
		return fmt.Errorf("vecstore mysql: migrate: %w", err)
	}
	return nil
}

func (s *MySQLStore) LoadByModel(ctx context.Context, modelVersion string) ([]VecItem, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT kind, item_key, item_text, embedding FROM ontology_vec WHERE model_version = ?`,
		modelVersion)
	if err != nil {
		return nil, fmt.Errorf("vecstore mysql: load %s: %w", modelVersion, err)
	}
	defer rows.Close()
	var out []VecItem
	for rows.Next() {
		var it VecItem
		var text sql.NullString
		var blob []byte
		if err := rows.Scan(&it.Kind, &it.Key, &text, &blob); err != nil {
			return nil, fmt.Errorf("vecstore mysql: scan: %w", err)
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

func (s *MySQLStore) PutVectors(ctx context.Context, modelVersion string, items []VecItem) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("vecstore mysql: begin: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM ontology_vec WHERE model_version = ?`, modelVersion); err != nil {
		return fmt.Errorf("vecstore mysql: delete old: %w", err)
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO ontology_vec (model_version, kind, item_key, item_text, embedding) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("vecstore mysql: prepare: %w", err)
	}
	defer stmt.Close()
	for _, it := range items {
		blob, err := encodeVec(it.Vec)
		if err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, modelVersion, string(it.Kind), it.Key, it.Text, blob); err != nil {
			return fmt.Errorf("vecstore mysql: insert %s/%s: %w", it.Kind, it.Key, err)
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) DeleteByModel(ctx context.Context, modelVersion string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM ontology_vec WHERE model_version = ?`, modelVersion)
	if err != nil {
		return fmt.Errorf("vecstore mysql: delete %s: %w", modelVersion, err)
	}
	return nil
}
