package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
	pgstore "dintal.io/ontology/store/postgres"
	sqlitestore "dintal.io/ontology/store/sqlite"
)

// storageAdapter 抽象认知中心的持久化底座，让 cognitive-server 能在 PostgreSQL（生产）
// 与 SQLite（本地单文件/端到端测试）之间切换。
type storageAdapter interface {
	kind() string
	open(ctx context.Context, postgresDSN, sqliteDSN string) (*sql.DB, error)
	migrate(ctx context.Context, db *sql.DB) error
	syncModel(ctx context.Context, db *sql.DB, m *schema.OntologyModel) error
	supportsGraph() bool
	registryStore(db *sql.DB) registryStore
	bindingStore(db *sql.DB) bindingStore
}

type registryStore interface {
	registry.RegistryStore
	registry.RelationStore
}

type bindingStore interface {
	GetMapping(ctx context.Context, entityType, key string) (*schema.SourceMappingDef, error)
	ListMappings(ctx context.Context, entityType string) ([]*schema.SourceMappingDef, error)
	UpsertMapping(ctx context.Context, entityType, version, actor string, b *schema.SourceMappingDef) (created bool, err error)
	DeleteMapping(ctx context.Context, entityType, version, actor, key string) (deleted bool, err error)
}

func newStorageAdapter(kind string) storageAdapter {
	switch kind {
	case "sqlite":
		return &sqliteStoreAdapter{}
	case "postgres", "postgresql", "":
		return &postgresStoreAdapter{}
	default:
		log.Printf("cognitive-server: unknown --store %q, falling back to postgres", kind)
		return &postgresStoreAdapter{}
	}
}

// --- PostgreSQL ---

type postgresStoreAdapter struct{}

func (postgresStoreAdapter) kind() string { return "postgres" }

func (postgresStoreAdapter) open(_ context.Context, postgresDSN, _ string) (*sql.DB, error) {
	db, err := sql.Open(pgstore.DriverName, postgresDSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	return db, nil
}

func (postgresStoreAdapter) migrate(ctx context.Context, db *sql.DB) error {
	return pgstore.Migrate(ctx, db)
}

func (postgresStoreAdapter) syncModel(ctx context.Context, db *sql.DB, m *schema.OntologyModel) error {
	return pgstore.SyncModelToDB(ctx, db, m)
}

func (postgresStoreAdapter) supportsGraph() bool { return true }

func (postgresStoreAdapter) registryStore(db *sql.DB) registryStore {
	return pgstore.NewRegistryStore(db)
}

func (postgresStoreAdapter) bindingStore(db *sql.DB) bindingStore {
	return pgstore.NewMappingStore(db)
}

// --- SQLite ---

type sqliteStoreAdapter struct{}

func (sqliteStoreAdapter) kind() string { return "sqlite" }

func (sqliteStoreAdapter) open(ctx context.Context, _, sqliteDSN string) (*sql.DB, error) {
	return sqlitestore.Open(ctx, sqliteDSN)
}

func (sqliteStoreAdapter) migrate(ctx context.Context, db *sql.DB) error {
	return sqlitestore.Migrate(ctx, db)
}

func (sqliteStoreAdapter) syncModel(ctx context.Context, db *sql.DB, m *schema.OntologyModel) error {
	return sqlitestore.SyncModelToDB(ctx, db, m)
}

func (sqliteStoreAdapter) supportsGraph() bool { return false }

func (sqliteStoreAdapter) registryStore(db *sql.DB) registryStore {
	return sqlitestore.NewRegistryStore(db)
}

func (sqliteStoreAdapter) bindingStore(db *sql.DB) bindingStore {
	return sqlitestore.NewMappingStore(db)
}
