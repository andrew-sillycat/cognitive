package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
	mysqlstore "dintal.io/ontology/store/mysql"
	sqlitestore "dintal.io/ontology/store/sqlite"
)

// storageAdapter 抽象认知中心的持久化底座，让 cognitive-server 能在 MySQL（生产）
// 与 SQLite（本地 T-025 换包端点端到端测试，不起 MySQL）之间切换。
//
// 仅抽象装配期需要的"开库 / 迁移 / 同步本体 / 取若干 store"四类操作。
// 各 store 的读写语义对两个后端完全一致（sqlite 镜像逐方法镜像 mysql），故返回接口类型，
// 调用方不感知具体实现。
//
// SQLite 不支持的部分（memgraph 图、含 NOW() 方言的 data_supply/术语表的写路径）
// 由调用方按 supportsGraph() / kind 软禁用（log warning，不 fatal）—— T-025 八端点
// 只依赖 model_pack 表 + LiveSnapshot + 本地包目录，不受影响。
type storageAdapter interface {
	kind() string
	open(ctx context.Context, mysqlDSN, sqliteDSN string) (*sql.DB, error)
	migrate(ctx context.Context, db *sql.DB) error
	syncModel(ctx context.Context, db *sql.DB, m *schema.OntologyModel) error
	supportsGraph() bool
	// registryStore 返回同时满足 registry.RegistryStore + registry.RelationStore +
	// cognitive.RegistryRW 的实例（两个后端的 *RegistryStore 都实现这三接口）。
	registryStore(db *sql.DB) registryStore
	bindingStore(db *sql.DB) bindingStore
}

// registryStore 是 RegistryStore + RelationStore + RegistryRW 的并集 —— oag.Service、
// graphsync.Syncer、cognitive.RegistryGatewayAdapter 都靠这些方法，单一变量喂全部。
type registryStore interface {
	registry.RegistryStore
	registry.RelationStore
}

// bindingStore = cognitive.MappingStore（此处单独命名避免与 cognitive 包同名冲突）。
type bindingStore interface {
	GetMapping(ctx context.Context, entityType, key string) (*schema.SourceMappingDef, error)
	ListMappings(ctx context.Context, entityType string) ([]*schema.SourceMappingDef, error)
	UpsertMapping(ctx context.Context, entityType, version, actor string, b *schema.SourceMappingDef) (created bool, err error)
	DeleteMapping(ctx context.Context, entityType, version, actor, key string) (deleted bool, err error)
}

// newStorageAdapter 按kind 选底座。未知 kind 回退 mysql 并告警。
func newStorageAdapter(kind string) storageAdapter {
	switch kind {
	case "sqlite":
		return &sqliteStoreAdapter{}
	case "mysql", "":
		return &mysqlStoreAdapter{}
	default:
		log.Printf("cognitive-server: unknown --store %q, falling back to mysql", kind)
		return &mysqlStoreAdapter{}
	}
}

// --- MySQL ---

type mysqlStoreAdapter struct{}

func (mysqlStoreAdapter) kind() string { return "mysql" }

func (mysqlStoreAdapter) open(_ context.Context, mysqlDSN, _ string) (*sql.DB, error) {
	db, err := sql.Open("mysql", mysqlDSN)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	return db, nil
}

func (mysqlStoreAdapter) migrate(ctx context.Context, db *sql.DB) error {
	return mysqlstore.Migrate(ctx, db)
}

func (mysqlStoreAdapter) syncModel(ctx context.Context, db *sql.DB, m *schema.OntologyModel) error {
	return mysqlstore.SyncModelToDB(ctx, db, m)
}

func (mysqlStoreAdapter) supportsGraph() bool { return true }

func (mysqlStoreAdapter) registryStore(db *sql.DB) registryStore {
	return mysqlstore.NewRegistryStore(db)
}

func (mysqlStoreAdapter) bindingStore(db *sql.DB) bindingStore {
	return mysqlstore.NewMappingStore(db)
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
