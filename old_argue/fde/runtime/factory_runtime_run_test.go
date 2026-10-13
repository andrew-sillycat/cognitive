package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"dintal.io/harvest/fde/factory"
)

type factoryTestBindingExecutor struct{ calls int }

func (e *factoryTestBindingExecutor) Execute(_ context.Context, _ FactoryRuntimeRunRecord, proposal FactoryRuntimeActionProposal) (FactoryRuntimeExecutionReceipt, error) {
	e.calls++
	return FactoryRuntimeExecutionReceipt{ActionID: proposal.ActionID, Status: "execution_succeeded", ExternalRef: "bpm:task-001"}, nil
}

func TestFactoryRuntimeRunPinsReleaseAndRecordsEvidence(t *testing.T) {
	releaseService, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","builder_invocation_id":"builder-invocation:test","revision":"rev-run","candidates":[{"id":"contract-review","title":"合同评审","kind":"Journey","source":"制度.md","state":"accepted"},{"id":"review-action","title":"提交人工复核","kind":"Action","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	released, err := releaseService.Release(context.Background(), workspaceID, factory.FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := releaseService.Deploy(context.Background(), workspaceID, factory.FactoryDeploymentRequest{ReleaseID: released.ReleaseID, Environment: "staging", Actor: "tester"}); err != nil {
		t.Fatal(err)
	}
	runs := NewFactoryRuntimeRunService(workspaces)
	record, err := runs.Run(context.Background(), workspaceID, FactoryRuntimeRunRequest{ReleaseID: released.ReleaseID, Environment: "staging", Input: "审查合同 C-001", Actor: "reviewer"})
	if err != nil {
		t.Fatal(err)
	}
	if record.ReleaseID != released.ReleaseID || record.ReleaseDigest != released.Digest || record.JourneyID != "contract-review" || record.Status != "completed" {
		t.Fatalf("runtime record is not pinned: %+v", record)
	}
	if len(record.Events) != 2 || len(record.Evidence) == 0 || !runtimeEvidenceKind(record.Evidence, "model_invocation") || len(record.ActionProposals) != 1 || record.ActionProposals[0].Status != "proposed" || !record.ActionProposals[0].ExternalWrite {
		t.Fatalf("runtime evidence/action boundary = %+v", record)
	}
	decided, err := runs.DecideAction(context.Background(), workspaceID, record.RunID, "review-action", FactoryRuntimeActionDecisionRequest{Decision: "approve", Actor: "reviewer", Note: "材料齐全后允许交给外部执行器"})
	if err != nil {
		t.Fatal(err)
	}
	if decided.ActionProposals[0].Status != "approved_pending_execution" || len(decided.ActionReceipts) != 1 || decided.ActionReceipts[0].Status != "approval_recorded" || !runtimeEvidenceKind(decided.Evidence, "action_decision") {
		t.Fatalf("action decision is not recorded honestly: %+v", decided)
	}
	if len(decided.Events) != 3 || !strings.Contains(decided.Events[2].Summary, "尚未执行") {
		t.Fatalf("action decision event = %+v", decided.Events)
	}
	bindingExecutor := &factoryTestBindingExecutor{}
	executor := NewFactoryRuntimeRunService(workspaces).WithResourceBindingExecutor(bindingExecutor)
	executed, err := executor.ExecuteApprovedAction(context.Background(), workspaceID, record.RunID, "review-action")
	if err != nil {
		t.Fatal(err)
	}
	if executed.ActionProposals[0].Status != "executed" || len(executed.ExecutionReceipts) != 1 || executed.ExecutionReceipts[0].ExternalRef != "bpm:task-001" || !runtimeEvidenceKind(executed.Evidence, "action_execution") {
		t.Fatalf("execution receipt = %+v", executed)
	}
	retried, err := executor.ExecuteApprovedAction(context.Background(), workspaceID, record.RunID, "review-action")
	if err != nil || len(retried.ExecutionReceipts) != 1 || bindingExecutor.calls != 1 {
		t.Fatalf("execution must be idempotent, calls=%d receipts=%+v err=%v", bindingExecutor.calls, retried.ExecutionReceipts, err)
	}

	loaded, err := runs.Get(context.Background(), workspaceID, record.RunID)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(loaded)
	if len(encoded) == 0 {
		t.Fatal("runtime record was not persisted")
	}
	items, err := runs.List(context.Background(), workspaceID)
	if err != nil || len(items) != 1 {
		t.Fatalf("runtime list = %+v err=%v", items, err)
	}
	report, err := runs.FactoryRuntimeReportHTML(context.Background(), workspaceID, record.RunID)
	if err != nil || !strings.Contains(report, "C-001") || !strings.Contains(report, "运行报告") || !strings.Contains(report, "行动决策回执") {
		t.Fatalf("runtime report = %d bytes err=%v", len(report), err)
	}
	artifacts, err := factory.NewFactoryReleaseService(workspaces, nil).ListArtifacts(context.Background(), workspaceID)
	if err != nil || len(artifacts) != 1 || artifacts[0].Format != "html" || !strings.Contains(artifacts[0].URI, "/report.html") {
		t.Fatalf("runtime report artifact = %+v err=%v", artifacts, err)
	}
}

func runtimeEvidenceKind(items []FactoryRuntimeEvidence, kind string) bool {
	for _, item := range items {
		if item.Kind == kind {
			return true
		}
	}
	return false
}

func TestFactoryRuntimeRunRequiresDeployment(t *testing.T) {
	releaseService, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"人工验证","candidates":[{"id":"x","title":"对象","kind":"Object","source":"材料","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	released, err := releaseService.Release(context.Background(), workspaceID, factory.FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewFactoryRuntimeRunService(workspaces).Run(context.Background(), workspaceID, FactoryRuntimeRunRequest{ReleaseID: released.ReleaseID, Environment: "staging"})
	if err == nil {
		t.Fatal("runtime run should require a ready deployment")
	}
}

func TestFactoryRuntimeActionAuthorizerRunsBeforeExternalExecutor(t *testing.T) {
	releaseService, workspaces, workspaceID := newFactoryReleaseTestService(t)
	ctx := context.Background()
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","candidates":[{"id":"review","title":"提交复核","kind":"action","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	release, err := releaseService.Release(ctx, workspaceID, factory.FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := releaseService.Deploy(ctx, workspaceID, factory.FactoryDeploymentRequest{ReleaseID: release.ReleaseID, Environment: "staging"}); err != nil {
		t.Fatal(err)
	}
	executor := &factoryTestBindingExecutor{}
	runs := NewFactoryRuntimeRunService(workspaces).WithResourceBindingExecutor(executor).WithActionAuthorizer(FactoryRuntimeActionAuthorizerFunc(func(_ context.Context, _ string, _ FactoryRuntimeRunRecord, proposal FactoryRuntimeActionProposal) error {
		if proposal.TargetObjectRef == "" || proposal.ActionID == "review" {
			return fmt.Errorf("实例范围未授权")
		}
		return nil
	}))
	run, err := runs.Run(ctx, workspaceID, FactoryRuntimeRunRequest{ReleaseID: release.ReleaseID, Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runs.DecideAction(ctx, workspaceID, run.RunID, "review", FactoryRuntimeActionDecisionRequest{Decision: "approve"}); err != nil {
		t.Fatal(err)
	}
	if _, err := runs.ExecuteApprovedAction(ctx, workspaceID, run.RunID, "review"); err == nil || !strings.Contains(err.Error(), "authorization denied") || executor.calls != 0 {
		t.Fatalf("authorization did not block executor: err=%v calls=%d", err, executor.calls)
	}
}
