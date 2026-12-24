package factory_test

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/fde/factory"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
)

// 外部 factory_test 包的发布 fixture，供保留的 Agent Profile 设计态测试使用。
// 与 factory_migration_fixture_test.go 的发布构造同源；SQL、迁移及 workspace/release 装配保持一致。
func newFactoryReleaseTestService(t *testing.T) (*factory.FactoryReleaseService, *fdeworkspace.WorkspaceService, string) {
	t.Helper()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := workspace.NewSupabaseStore(db)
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
