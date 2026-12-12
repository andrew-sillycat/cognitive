package factory_test

import (
	"context"
	"database/sql"
	"testing"

	"dintal.io/harvest/fde/factory"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"dintal.io/ontology/store/workspace"
	_ "modernc.org/sqlite"
)

// 外部 factory_test 包的发布 fixture，供保留的 Agent Profile 设计态测试使用。
// 与 factory_migration_fixture_test.go 的发布构造同源；SQL、迁移及 workspace/release 装配保持一致。
func newFactoryReleaseTestService(t *testing.T) (*factory.FactoryReleaseService, *fdeworkspace.WorkspaceService, string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaces := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "测试工程", "Factory 发布测试")
	if err != nil {
		t.Fatal(err)
	}
	return factory.NewFactoryReleaseService(workspaces, nil), workspaces, ws.ID
}
