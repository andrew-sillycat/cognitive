package datasupply

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// MySQLSchemaCache 数据源字段 schema 缓存的 MySQL 持久化实现。
// 实现 DataSourceSchemaCache 接口，与 SQLiteSchemaCache 对称 —— 两后端
// 一律持久化，进程重启不丢缓存。schema 整体以 JSON 存一行，按 source_key upsert。
type MySQLSchemaCache struct {
	db *sql.DB
}

// NewMySQLSchemaCache 构造并确保表存在。
func NewMySQLSchemaCache(ctx context.Context, db *sql.DB) (*MySQLSchemaCache, error) {
	c := &MySQLSchemaCache{db: db}
	if err := c.ensureSchema(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *MySQLSchemaCache) ensureSchema(ctx context.Context) error {
	_, err := c.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS data_source_schema_cache (
		source_key  VARCHAR(191) PRIMARY KEY,
		payload     JSON NOT NULL,
		updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return fmt.Errorf("schema_cache: ensure schema: %w", err)
	}
	return nil
}

// GetSchema 按 source_key 取缓存；miss 返回 (nil, nil)，与 MemSchemaCache 语义一致。
func (c *MySQLSchemaCache) GetSchema(ctx context.Context, sourceKey string) (*DataSourceSchema, error) {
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
func (c *MySQLSchemaCache) PutSchema(ctx context.Context, sourceKey string, s *DataSourceSchema) error {
	payload, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("schema_cache: marshal %s: %w", sourceKey, err)
	}
	_, err = c.db.ExecContext(ctx,
		`INSERT INTO data_source_schema_cache (source_key, payload) VALUES (?, ?)
		 ON DUPLICATE KEY UPDATE payload = VALUES(payload)`,
		sourceKey, string(payload),
	)
	if err != nil {
		return fmt.Errorf("schema_cache: put %s: %w", sourceKey, err)
	}
	return nil
}
