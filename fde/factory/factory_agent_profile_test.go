package factory_test

import (
	"context"
	"testing"

	"dintal.io/harvest/fde/factory"
	fderuntime "dintal.io/harvest/fde/runtime"
)

func TestFactoryAgentProfileUpsertListAndGet(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	service := factory.NewFactoryAgentProfileService(workspaces)
	profile, err := service.Upsert(context.Background(), workspaceID, factory.FactoryAgentProfileRequest{
		Name: "合同评审 Agent", Status: "active", JourneyRefs: []string{"contract-review", "contract-review"},
		AllowedActionIDs: []string{"review-action"}, RiskCeiling: "high", Model: "test-model",
	})
	if err != nil {
		t.Fatal(err)
	}
	if profile.ID == "" || profile.Status != "active" || len(profile.JourneyRefs) != 1 || profile.Revision == "" {
		t.Fatalf("profile = %+v", profile)
	}
	loaded, err := service.Get(context.Background(), workspaceID, profile.ID)
	if err != nil || loaded.ID != profile.ID {
		t.Fatalf("loaded = %+v err=%v", loaded, err)
	}
	items, err := service.List(context.Background(), workspaceID)
	if err != nil || len(items) != 1 {
		t.Fatalf("list = %+v err=%v", items, err)
	}
}

func TestFactoryRuntimeRunPinsActiveAgentAndBlocksDisallowedActions(t *testing.T) {
	releaseService, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","revision":"rev-agent","candidates":[{"id":"contract-review","title":"合同评审","kind":"journey","source":"制度.md","state":"accepted"},{"id":"review-action","title":"提交人工复核","kind":"action","source":"制度.md","state":"accepted","payload":{"target_object_ref":"Contract"}},{"id":"pay-action","title":"发起付款","kind":"action","source":"制度.md","state":"accepted"},{"id":"notify-action","title":"通知客户","kind":"action","source":"制度.md","state":"accepted","payload":{"target_object_ref":"Customer"}}]}`); err != nil {
		t.Fatal(err)
	}
	released, err := releaseService.Release(context.Background(), workspaceID, factory.FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := releaseService.Deploy(context.Background(), workspaceID, factory.FactoryDeploymentRequest{ReleaseID: released.ReleaseID, Environment: "staging"}); err != nil {
		t.Fatal(err)
	}
	agents := factory.NewFactoryAgentProfileService(workspaces)
	profile, err := agents.Upsert(context.Background(), workspaceID, factory.FactoryAgentProfileRequest{Name: "合同评审 Agent", Status: "active", AllowedActionIDs: []string{"review-action", "notify-action"}, ObjectScopes: []string{"Contract"}})
	if err != nil {
		t.Fatal(err)
	}
	run, err := fderuntime.NewFactoryRuntimeRunService(workspaces).Run(context.Background(), workspaceID, fderuntime.FactoryRuntimeRunRequest{ReleaseID: released.ReleaseID, Environment: "staging", AgentID: profile.ID})
	if err != nil {
		t.Fatal(err)
	}
	if run.AgentID != profile.ID || run.AgentRevision != profile.Revision || len(run.ActionProposals) != 3 {
		t.Fatalf("agent pin = %+v", run)
	}
	for _, proposal := range run.ActionProposals {
		if proposal.ActionID == "review-action" && proposal.Status != "proposed" {
			t.Fatalf("allowed action = %+v", proposal)
		}
		if proposal.ActionID == "pay-action" && proposal.Status != "blocked_by_agent_profile" {
			t.Fatalf("blocked action = %+v", proposal)
		}
		if proposal.ActionID == "notify-action" && (proposal.Status != "blocked_by_object_scope" || proposal.GuardStatus != "object_scope_denied") {
			t.Fatalf("object scope action = %+v", proposal)
		}
	}
}

func TestFactoryRuntimeRechecksAgentScopeBeforeExternalExecution(t *testing.T) {
	releaseService, workspaces, workspaceID := newFactoryReleaseTestService(t)
	draft := `{"goal":"对象范围执行","candidates":[{"id":"journey","title":"对象范围 Journey","kind":"journey","source":"制度.md","state":"accepted"},{"id":"notify","title":"通知客户","kind":"action","source":"制度.md","state":"accepted","payload":{"target_object_ref":"Customer"}}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", draft); err != nil {
		t.Fatal(err)
	}
	released, err := releaseService.Release(context.Background(), workspaceID, factory.FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := releaseService.Deploy(context.Background(), workspaceID, factory.FactoryDeploymentRequest{ReleaseID: released.ReleaseID, Environment: "staging"}); err != nil {
		t.Fatal(err)
	}
	agents := factory.NewFactoryAgentProfileService(workspaces)
	profile, err := agents.Upsert(context.Background(), workspaceID, factory.FactoryAgentProfileRequest{Name: "范围 Agent", Status: "active", AllowedActionIDs: []string{"notify"}, ObjectScopes: []string{"Customer"}})
	if err != nil {
		t.Fatal(err)
	}
	runs := fderuntime.NewFactoryRuntimeRunService(workspaces)
	run, err := runs.Run(context.Background(), workspaceID, fderuntime.FactoryRuntimeRunRequest{ReleaseID: released.ReleaseID, Environment: "staging", AgentID: profile.ID})
	if err != nil || len(run.ActionProposals) != 1 {
		t.Fatalf("run = %+v err=%v", run, err)
	}
	if _, err := runs.DecideAction(context.Background(), workspaceID, run.RunID, "notify", fderuntime.FactoryRuntimeActionDecisionRequest{Decision: "approve"}); err != nil {
		t.Fatal(err)
	}
	if _, err := agents.Upsert(context.Background(), workspaceID, factory.FactoryAgentProfileRequest{ID: profile.ID, Name: profile.Name, Status: "active", AllowedActionIDs: []string{"notify"}, ObjectScopes: []string{"Contract"}}); err != nil {
		t.Fatal(err)
	}
	executor := &factoryTestBindingExecutor{}
	if _, err := runs.WithResourceBindingExecutor(executor).ExecuteApprovedAction(context.Background(), workspaceID, run.RunID, "notify"); err == nil || executor.calls != 0 {
		t.Fatalf("execution must recheck changed object scope: err=%v calls=%d", err, executor.calls)
	}
}
