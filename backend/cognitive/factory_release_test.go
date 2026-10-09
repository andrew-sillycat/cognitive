package cognitive

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"dintal.io/ontology/store/workspace"
	_ "modernc.org/sqlite"
)

func newFactoryReleaseTestService(t *testing.T) (*FactoryReleaseService, *WorkspaceService, string) {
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
	workspaces := NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "测试工程", "Factory 发布测试")
	if err != nil {
		t.Fatal(err)
	}
	return NewFactoryReleaseService(workspaces, nil), workspaces, ws.ID
}

func TestFactoryReleasePersistsManifestAndBinding(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	draft := map[string]any{
		"goal":     "记住一单拟办事项走到哪一步",
		"revision": "draft-7f3a",
		"candidates": []map[string]any{
			{"id": "matter", "title": "拟办事项", "kind": "Object", "source": "职责办法.pdf", "state": "accepted"},
			{"id": "ignored", "title": "跳过项", "kind": "Relation", "source": "职责办法.pdf", "state": "rejected"},
		},
	}
	raw, _ := json.Marshal(draft)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", string(raw)); err != nil {
		t.Fatal(err)
	}

	released, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "staging", Revision: "v0.4.5", Actor: "tester"})
	if err != nil {
		t.Fatal(err)
	}
	if released.CandidateCount != 1 || released.RuntimeBinding.ReleaseID != released.ReleaseID {
		t.Fatalf("unexpected release: %+v", released)
	}
	rows, err := workspaces.GetCognitions(context.Background(), workspaceID, "solution", released.ReleaseID)
	if err != nil || len(rows) != 1 || !strings.Contains(rows[0].Value, "cognitive-factory-release/1.0") {
		t.Fatalf("release manifest not persisted: rows=%+v err=%v", rows, err)
	}
	draftRows, err := workspaces.GetCognitions(context.Background(), workspaceID, "solution", "draft")
	if err != nil || len(draftRows) != 2 {
		t.Fatalf("active release binding not persisted: rows=%+v err=%v", draftRows, err)
	}
}

func TestFactoryReleaseBlocksPendingCandidate(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	raw := `{"goal":"目标","candidates":[{"id":"x","title":"待审","kind":"Object","source":"doc","state":"pending"}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{}); err == nil || !strings.Contains(err.Error(), "human review") {
		t.Fatalf("expected pending review error, got %v", err)
	}
}

func TestFactoryReleaseCanRequireMatchingValidationRecord(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	service.WithValidationRequired(true)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"需要验证","revision":"rev-1","candidates":[{"id":"x","title":"对象","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{}); err == nil || !strings.Contains(err.Error(), "validation record") {
		t.Fatalf("expected missing validation record to block release, got %v", err)
	}
	draftRaw := `{"goal":"需要验证","revision":"rev-1","candidates":[{"id":"x","title":"对象","kind":"object","source":"制度.md","state":"accepted"}]}`
	validation := `{"revision":"rev-1","draft_digest":"` + factoryDraftDigest(draftRaw) + `","status":"warning","checks":[{"key":"draft","state":"passed","label":"草稿"},{"key":"structure","state":"passed","label":"结构"},{"key":"sources","state":"passed","label":"来源"},{"key":"relations","state":"passed","label":"关系"},{"key":"runtime","state":"passed","label":"运行"}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "validation:latest", "validation_record", validation); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{}); err != nil {
		t.Fatalf("matching validation record should allow release: %v", err)
	}
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"需要验证","revision":"rev-1","candidates":[{"id":"x","title":"对象已改","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{}); err == nil || !strings.Contains(err.Error(), "draft digest") {
		t.Fatalf("changed draft should invalidate validation digest, got %v", err)
	}
}

func TestFactoryReleaseAcceptsNativePrimitiveDraft(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	raw := `{"schema_version":"cognitive-primitive-draft/1.0","request":"建立一单事项的长期记忆","status":"approved","revision":"rev-1","changes":[{"kind":"object","id":"purchase_matter","operation":"upsert","payload":{"label":"业务事项"},"source_refs":["doc:brief"],"origin":"ai","confidence":0.91}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	released, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "qa"})
	if err != nil {
		t.Fatal(err)
	}
	if released.CandidateCount != 1 || released.Environment != "qa" {
		t.Fatalf("unexpected native draft release: %+v", released)
	}
}

func TestFactoryReleaseAcceptsSolutionAnalysisAssets(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	raw := `{"goal":"经营分析方案","revision":"rev-analysis-1","candidates":[{"id":"revenue","title":"收入","kind":"metric","source":"附件一/指标定义","state":"accepted","payload":{"formula":"sum(revenue)"}},{"id":"enterprise_overview","title":"集团整体指标概览","kind":"analysis_spec","source":"附件一/固定经营分析内容框架","state":"accepted","payload":{"metrics":["revenue"],"methods":["period_comparison"]}}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	released, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "qa"})
	if err != nil {
		t.Fatalf("solution analysis assets should be releasable: %v", err)
	}
	if released.CandidateCount != 2 {
		t.Fatalf("candidate count = %d, want 2", released.CandidateCount)
	}
}

func TestFactoryReleaseRejectsDanglingRelationReference(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	raw := `{"goal":"关系闭包","revision":"rev-relation","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"},{"id":"contract_supplier","title":"合同属于供应商","kind":"relation","source":"制度.md","state":"accepted","payload":{"source_ref":"contract","target_ref":"supplier"}}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{}); err == nil || !strings.Contains(err.Error(), "target_ref=supplier") {
		t.Fatalf("dangling relation should block release, got %v", err)
	}
}

func TestFactoryProductionReleaseRequiresOwnerAndAcceptanceCriteria(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	raw := `{"goal":"合同评审","revision":"rev-production","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "production"}); err == nil || !strings.Contains(err.Error(), "owner") {
		t.Fatalf("expected owner gate, got %v", err)
	}
	raw = `{"goal":"合同评审","owner":"法务负责人","acceptance_criteria":[],"revision":"rev-production","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "production"}); err == nil || !strings.Contains(err.Error(), "acceptance criteria") {
		t.Fatalf("expected acceptance criteria gate, got %v", err)
	}
	raw = `{"goal":"合同评审","owner":"法务负责人","acceptance_criteria":["所有高风险条款均有证据","人工审批结果可回放"],"revision":"rev-production","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	released, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "production"})
	if err != nil {
		t.Fatalf("production release with gate metadata should pass: %v", err)
	}
	if released.Owner != "法务负责人" || len(released.AcceptanceCriteria) != 2 {
		t.Fatalf("release gate metadata not returned: %+v", released)
	}
}

type recordingFactoryRepository struct {
	commit FactoryRepositoryCommit
}

func (r *recordingFactoryRepository) CommitRelease(_ context.Context, commit FactoryRepositoryCommit) (FactoryRepositoryCommitResult, error) {
	r.commit = commit
	return FactoryRepositoryCommitResult{CommitSHA: "repo-sha", Path: commit.Path, Branch: "main"}, nil
}

func TestFactoryReleaseCommitsImmutableManifestWhenRepositoryConfigured(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	repository := &recordingFactoryRepository{}
	service.WithRepository(repository)
	raw := `{"goal":"合同评审","revision":"rev-2","candidates":[{"id":"contract","title":"合同","kind":"Object","source":"制度.md","state":"accepted"}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	released, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if released.RepositoryCommit != "repo-sha" || repository.commit.ReleaseID != released.ReleaseID {
		t.Fatalf("repository commit was not attached to release: response=%+v commit=%+v", released, repository.commit)
	}
	if !strings.Contains(string(repository.commit.Content), released.ReleaseID) {
		t.Fatalf("manifest does not contain release binding: %s", repository.commit.Content)
	}
	rows, err := workspaces.GetCognitions(context.Background(), workspaceID, "solution", released.ReleaseID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected manifest and repository commit metadata, got %+v", rows)
	}
}

func TestFactoryReleaseListsImmutableHistory(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	for _, candidate := range []string{"contract", "supplier"} {
		raw := `{"goal":"合同评审","revision":"` + candidate + `","candidates":[{"id":"` + candidate + `","title":"候选","kind":"Object","source":"制度.md","state":"accepted"}]}`
		if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
			t.Fatal(err)
		}
		if _, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "staging"}); err != nil {
			t.Fatal(err)
		}
	}
	releases, err := service.ListReleases(context.Background(), workspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if len(releases) != 2 {
		t.Fatalf("expected two releases, got %+v", releases)
	}
	for _, release := range releases {
		if release.ReleaseID == "" || release.Digest == "" || release.CandidateCount != 1 || release.RuntimeBinding.ReleaseID != release.ReleaseID {
			t.Fatalf("release history is incomplete: %+v", release)
		}
	}
}

func TestFactoryReleaseDeployBindsEnvironmentWithoutMutatingManifest(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	raw := `{"goal":"合同评审","revision":"rev-deploy","candidates":[{"id":"contract","title":"合同","kind":"Object","source":"制度.md","state":"accepted"}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	released, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	deployed, err := service.Deploy(context.Background(), workspaceID, FactoryDeploymentRequest{ReleaseID: released.ReleaseID, Environment: "staging", Actor: "tester"})
	if err != nil {
		t.Fatal(err)
	}
	if deployed.Status != "ready" || deployed.ReleaseID != released.ReleaseID {
		t.Fatalf("unexpected deployment: %+v", deployed)
	}
	rows, err := workspaces.GetCognitions(context.Background(), workspaceID, "runtime", "deployment:staging")
	if err != nil || len(rows) != 2 {
		t.Fatalf("deployment binding not persisted: rows=%+v err=%v", rows, err)
	}
	releaseRows, err := workspaces.GetCognitions(context.Background(), workspaceID, "solution", released.ReleaseID)
	if err != nil || len(releaseRows) != 1 {
		t.Fatalf("deployment mutated release manifest metadata: rows=%+v err=%v", releaseRows, err)
	}
}

func TestFactoryReleaseRollbackRebindsPriorImmutableRelease(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	ctx := context.Background()
	put := func(raw string) {
		t.Helper()
		if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
			t.Fatal(err)
		}
	}
	put(`{"goal":"合同评审","revision":"v1","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`)
	v1, err := service.Release(ctx, workspaceID, FactoryReleaseRequest{Environment: "staging", Revision: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	put(`{"goal":"合同评审","revision":"v2","candidates":[{"id":"contract","title":"合同增强","kind":"object","source":"制度-v2.md","state":"accepted"}]}`)
	v2, err := service.Release(ctx, workspaceID, FactoryReleaseRequest{Environment: "staging", Revision: "v2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Deploy(ctx, workspaceID, FactoryDeploymentRequest{ReleaseID: v2.ReleaseID, Environment: "staging"}); err != nil {
		t.Fatal(err)
	}
	rollback, err := service.Rollback(ctx, workspaceID, FactoryRollbackRequest{ReleaseID: v1.ReleaseID, Environment: "staging", Actor: "release-manager"})
	if err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if rollback.Status != "rolled_back" || rollback.PreviousReleaseID != v2.ReleaseID || rollback.ReleaseID != v1.ReleaseID {
		t.Fatalf("unexpected rollback: %+v", rollback)
	}
	deployments, err := service.ListDeployments(ctx, workspaceID)
	if err != nil || len(deployments) != 1 || deployments[0].ReleaseID != v1.ReleaseID {
		t.Fatalf("deployment after rollback: %+v err=%v", deployments, err)
	}
	rows, err := workspaces.GetCognitions(ctx, workspaceID, "runtime", "deployment:staging")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		if row != nil && row.Key == "rollback_record" && strings.Contains(row.Value, v2.ReleaseID) {
			found = true
		}
	}
	if !found {
		t.Fatalf("rollback record missing: %+v", rows)
	}
}

func TestFactoryReleaseProjectsDraftSemanticMapAndDeployments(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	raw := `{"goal":"合同评审","revision":"rev-semantic","candidates":[{"id":"contract","title":"合同","kind":"Object","source":"制度.md","state":"accepted"},{"id":"supplier","title":"供应商","kind":"Object","source":"制度.md","state":"accepted"},{"id":"contract_supplier","title":"属于","kind":"Relation","source":"制度.md","state":"accepted","payload":{"source_ref":"contract","target_ref":"supplier","label":"属于"}}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
		t.Fatal(err)
	}
	projection, err := service.ProjectSemantic(context.Background(), workspaceID)
	if err != nil || len(projection.Nodes) != 3 || len(projection.Edges) != 1 || len(projection.Sources) != 1 {
		t.Fatalf("unexpected semantic projection: %+v err=%v", projection, err)
	}
	released, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Deploy(context.Background(), workspaceID, FactoryDeploymentRequest{ReleaseID: released.ReleaseID, Environment: "staging"}); err != nil {
		t.Fatal(err)
	}
	deployments, err := service.ListDeployments(context.Background(), workspaceID)
	if err != nil || len(deployments) != 1 || deployments[0].ReleaseID != released.ReleaseID {
		t.Fatalf("unexpected deployment projection: %+v err=%v", deployments, err)
	}
}

func TestFactoryReleaseRegistersArtifactsAgainstRelease(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"报告","candidates":[{"id":"report","title":"报告","kind":"journey","source":"材料","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	released, err := service.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := service.RegisterArtifact(context.Background(), workspaceID, FactoryArtifactRequest{ReleaseID: released.ReleaseID, Format: "pptx", Title: "经营分析报告", URI: "artifact://reports/rev-1.pptx", Digest: "sha256:test"})
	if err != nil || artifact.ArtifactID == "" {
		t.Fatalf("register artifact = %+v err=%v", artifact, err)
	}
	items, err := service.ListArtifacts(context.Background(), workspaceID)
	if err != nil || len(items) != 1 || items[0].ReleaseID != released.ReleaseID || items[0].Format != "pptx" {
		t.Fatalf("list artifacts = %+v err=%v", items, err)
	}
	if items[0].EvidenceID == "" {
		t.Fatalf("artifact output should have evidence id: %+v", items[0])
	}
}
