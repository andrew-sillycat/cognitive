package cognitive

import (
	"context"
	"strings"
	"testing"
)

func TestFactoryCommitStoresBranchHistoryAndParent(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	commits := NewFactoryCommitService(workspaces)
	ctx := context.Background()
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","revision":"draft-1","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	first, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "main", Message: "初始语义"})
	if err != nil {
		t.Fatal(err)
	}
	if first.ParentCommitID != "" || first.Branch != "main" || first.CandidateCount != 1 {
		t.Fatalf("unexpected first commit: %+v", first)
	}
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","revision":"draft-2","candidates":[{"id":"contract","title":"采购合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	second, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "main", Message: "修订对象名称"})
	if err != nil {
		t.Fatal(err)
	}
	if second.ParentCommitID != first.CommitID {
		t.Fatalf("second commit parent = %q, want %q", second.ParentCommitID, first.CommitID)
	}
	items, err := commits.List(ctx, workspaceID, "main")
	if err != nil || len(items) != 2 {
		t.Fatalf("commit list = %#v, err=%v", items, err)
	}
	found, err := commits.Get(ctx, workspaceID, second.CommitID)
	if err != nil || found.Digest != second.Digest {
		t.Fatalf("commit get = %#v, err=%v", found, err)
	}

	diff, err := NewFactoryDiffService(workspaces).CompareCommits(ctx, workspaceID, first.CommitID, second.CommitID)
	if err != nil {
		t.Fatal(err)
	}
	if diff.BaseCommitID != first.CommitID || diff.TargetCommitID != second.CommitID || diff.Changed != 1 || len(diff.Items) != 1 {
		t.Fatalf("commit diff = %+v", diff)
	}
}

func TestFactoryCommitSeparatesBranchesAndRejectsInvalidName(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	commits := NewFactoryCommitService(workspaces)
	ctx := context.Background()
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"目标","revision":"draft-1","candidates":[]}`); err != nil {
		t.Fatal(err)
	}
	feature, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "feature/contract"})
	if err != nil {
		t.Fatal(err)
	}
	if feature.Branch != "feature/contract" {
		t.Fatalf("feature branch = %q", feature.Branch)
	}
	items, err := commits.List(ctx, workspaceID, "main")
	if err != nil || len(items) != 0 {
		t.Fatalf("main branch should remain empty: %#v, err=%v", items, err)
	}
	if _, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "bad branch"}); err == nil || !strings.Contains(err.Error(), "branch name") {
		t.Fatalf("invalid branch should fail, got %v", err)
	}
}
