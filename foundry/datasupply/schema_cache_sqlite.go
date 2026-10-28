package datasupply

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// SQLiteSchemaCache 数据源字段 schema 缓存的 SQLite 持久化实现。
// 实现 DataSourceSchemaCache 接口，替代 MemSchemaCache —— SQLite 后端下
// 进程重启不再丢缓存。
//
// schema 是 B-02 端点的派生视图（字段列表 + full_type/constraints），
// 整体以 JSON blob 按 source_key 存一行；PutSchema 覆盖式 upsert。
// 纯 Go modernc.org/sqlite，自包含 DDL，不依赖 ontology migrate。
type SQLiteSchemaCache struct {
	db *sql.DB
}

// NewSQLiteSchemaCache 构造并确保表存在。
func NewSQLiteSchemaCache(ctx context.Context, db *sql.DB) (*SQLiteSchemaCache, error) {
	c := &SQLiteSchemaCache{db: db}
	if err := c.ensureSchema(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *SQLiteSchemaCache) ensureSchema(ctx context.Context) error {
	_, err := c.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS data_source_schema_cache (
		source_key  TEXT PRIMARY KEY,
		payload     TEXT NOT NULL,
		updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
	)`)
	if err != nil {
		return fmt.Errorf("schema_cache: ensure schema: %w", err)
	}
	return nil
}

// GetSchema 按 source_key 取缓存；miss 返回 (nil, nil)，与 MemSchemaCache 语义一致。
func (c *SQLiteSchemaCache) GetSchema(ctx context.Context, sourceKey string) (*DataSourceSchema, error) {
	var payload string
	err := c.db.QueryRowContext(ctx, `SELECT payload FROM data_source_schema_cache WHERE source_key = ?`, sourceKey).Scan(&payload)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("schema_cache: get %s: %w", sourceKey, err)
	}
	var s DataSourceSchema
	if err := json.Unmarshal([]byte(payload), &s); err != nil {
		return nil, fmt.Errorf("schema_cache: unmarshal %s: %w", sourceKey, err)
	}
	return &s, nil
}

// PutSchema 覆盖式写入（upsert）。
func (c *SQLiteSchemaCache) PutSchema(ctx context.Context, sourceKey string, s *DataSourceSchema) error {
	payload, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("schema_cache: marshal %s: %w", sourceKey, err)
	}
	_, err = c.db.ExecContext(ctx,
		`INSERT INTO data_source_schema_cache (source_key, payload, updated_at) VALUES (?, ?, datetime('now'))
		 ON CONFLICT(source_key) DO UPDATE SET payload = excluded.payload, updated_at = datetime('now')`,
		sourceKey, string(payload),
	)
	if err != nil {
		return fmt.Errorf("schema_cache: put %s: %w", sourceKey, err)
	}
	return nil
}
