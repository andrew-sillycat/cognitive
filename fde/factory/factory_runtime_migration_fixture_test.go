package factory_test

import (
	"context"
	"database/sql"
	"testing"

	"dintal.io/harvest/fde/factory"
	fderuntime "dintal.io/harvest/fde/runtime"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"dintal.io/ontology/store/workspace"
	_ "modernc.org/sqlite"
)

// factory_agent_profile_test.go 通过外部测试包调用 runtime，避免 runtime -> factory 的循环。
// 同源于 cognitive/factory_release_test.go 的构造及 factory_runtime_run_test.go 的执行器；
// SQL、迁移、workspace/release 装配与执行器回执逐行保持，仅替换恒等公开类型/构造路径。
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

type factoryTestBindingExecutor struct{ calls int }

func (e *factoryTestBindingExecutor) Execute(_ context.Context, _ fderuntime.FactoryRuntimeRunRecord, proposal fderuntime.FactoryRuntimeActionProposal) (fderuntime.FactoryRuntimeExecutionReceipt, error) {
	e.calls++
	return fderuntime.FactoryRuntimeExecutionReceipt{ActionID: proposal.ActionID, Status: "execution_succeeded", ExternalRef: "bpm:task-001"}, nil
}
