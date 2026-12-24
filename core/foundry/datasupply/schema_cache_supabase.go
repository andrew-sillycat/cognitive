package datasupply

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// SupabaseSchemaCache 数据源字段 schema 缓存的 PostgreSQL 持久化实现。
type SupabaseSchemaCache struct {
	db *sql.DB
}

func NewSupabaseSchemaCache(ctx context.Context, db *sql.DB) (*SupabaseSchemaCache, error) {
	c := &SupabaseSchemaCache{db: db}
	if err := c.ensureSchema(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *SupabaseSchemaCache) ensureSchema(ctx context.Context) error {
	_, err := c.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS data_source_schema_cache (
		source_key  VARCHAR(191) PRIMARY KEY,
		payload     JSONB NOT NULL,
		updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	if err != nil {
		return fmt.Errorf("schema_cache: ensure schema: %w", err)
	}
	return nil
}

func (c *SupabaseSchemaCache) GetSchema(ctx context.Context, sourceKey string) (*DataSourceSchema, error) {
	var payload []byte
	err := sqlutil.QueryRowPostgres(ctx, c.db, `SELECT payload FROM data_source_schema_cache WHERE source_key = ?`, sourceKey).Scan(&payload)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("schema_cache: get %s: %w", sourceKey, err)
	}
	var s DataSourceSchema
	if err := json.Unmarshal(payload, &s); err != nil {
		return nil, fmt.Errorf("schema_cache: unmarshal %s: %w", sourceKey, err)
	}
	return &s, nil
}

func (c *SupabaseSchemaCache) PutSchema(ctx context.Context, sourceKey string, s *DataSourceSchema) error {
	payload, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("schema_cache: marshal %s: %w", sourceKey, err)
	}
	_, err = sqlutil.ExecPostgres(ctx, c.db,
		`INSERT INTO data_source_schema_cache (source_key, payload) VALUES (?, ?)
		 ON CONFLICT (source_key) DO UPDATE SET payload = EXCLUDED.payload, updated_at = NOW()`,
		sourceKey, payload,
	)
	if err != nil {
		return fmt.Errorf("schema_cache: put %s: %w", sourceKey, err)
	}
	return nil
}
