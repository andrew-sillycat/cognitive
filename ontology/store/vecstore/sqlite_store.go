package vecstore

import (
	"context"
	"database/sql"
	"fmt"
)

// SQLiteStore SQLite 向量缓存实现。
//
// 表结构:
//
//	CREATE TABLE ontology_vec (
//	  model_version TEXT NOT NULL,
//	  kind          TEXT NOT NULL,
//	  item_key      TEXT NOT NULL,
//	  item_text     TEXT,
//	  embedding     BLOB,
//	  PRIMARY KEY (model_version, kind, item_key)
//	)
type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(db *sql.DB) *SQLiteStore {
	return &SQLiteStore{db: db}
}

// Migrate 建表(幂等)。由装配方在启动时调用。
func (s *SQLiteStore) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_vec (
		model_version TEXT NOT NULL,
		kind          TEXT NOT NULL,
		item_key      TEXT NOT NULL,
		item_text     TEXT,
		embedding     BLOB,
		PRIMARY KEY (model_version, kind, item_key)
	)`)
	if err != nil {
		return fmt.Errorf("vecstore sqlite: migrate: %w", err)
	}
	return nil
}

func (s *SQLiteStore) LoadByModel(ctx context.Context, modelVersion string) ([]VecItem, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT kind, item_key, item_text, embedding FROM ontology_vec WHERE model_version = ?`,
		modelVersion)
	if err != nil {
		return nil, fmt.Errorf("vecstore sqlite: load %s: %w", modelVersion, err)
	}
	defer rows.Close()
	var out []VecItem
	for rows.Next() {
		var it VecItem
		var text sql.NullString
		var blob []byte
		if err := rows.Scan(&it.Kind, &it.Key, &text, &blob); err != nil {
			return nil, fmt.Errorf("vecstore sqlite: scan: %w", err)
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

func (s *SQLiteStore) PutVectors(ctx context.Context, modelVersion string, items []VecItem) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("vecstore sqlite: begin: %w", err)
	}
	defer tx.Rollback()
	// 幂等:先删同版本再写
	if _, err := tx.ExecContext(ctx, `DELETE FROM ontology_vec WHERE model_version = ?`, modelVersion); err != nil {
		return fmt.Errorf("vecstore sqlite: delete old: %w", err)
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO ontology_vec (model_version, kind, item_key, item_text, embedding) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("vecstore sqlite: prepare: %w", err)
	}
	defer stmt.Close()
	for _, it := range items {
		blob, err := encodeVec(it.Vec)
		if err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, modelVersion, string(it.Kind), it.Key, it.Text, blob); err != nil {
			return fmt.Errorf("vecstore sqlite: insert %s/%s: %w", it.Kind, it.Key, err)
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) DeleteByModel(ctx context.Context, modelVersion string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM ontology_vec WHERE model_version = ?`, modelVersion)
	if err != nil {
		return fmt.Errorf("vecstore sqlite: delete %s: %w", modelVersion, err)
	}
	return nil
}
