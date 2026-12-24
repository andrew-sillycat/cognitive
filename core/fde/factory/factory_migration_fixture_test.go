package factory

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	fdeworkspace "dintal.io/harvest/fde/workspace"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
)

// 同源于 cognitive/factory_release_test.go；SQL、迁移、workspace 与 release 装配保持恒等。
// 消费者：factory_feedback_test.go、factory_review_test.go、
// factory_source_evidence_test.go、factory_validation_test.go。
func newFactoryReleaseTestService(t *testing.T) (*FactoryReleaseService, *fdeworkspace.WorkspaceService, string) {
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
	return NewFactoryReleaseService(workspaces, nil), workspaces, ws.ID
}
