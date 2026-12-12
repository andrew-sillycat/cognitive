package runtime

import (
	"context"
	"database/sql"
	"dintal.io/harvest/fde/factory"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"dintal.io/ontology/store/workspace"
	_ "modernc.org/sqlite"
	"testing"
)

// 同源于原 cognitive/factory_release_test.go 的最小测试构造；
// SQL DSN、迁移、清理及真实 workspace/release 装配保持恒等，仅替换公开包路径。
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
