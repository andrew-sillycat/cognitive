package cognitive

import (
	"context"
	"testing"
)

func TestFactoryMergePreviewsSemanticConflict(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	commits := NewFactoryCommitService(workspaces)
	merge := NewFactoryMergeService(workspaces, commits)
	ctx := context.Background()
	putDraft := func(title string) {
		t.Helper()
		raw := `{"goal":"合同评审","revision":"draft-1","candidates":[{"id":"contract","title":"` + title + `","kind":"object","source":"制度.md","state":"accepted"}]}`
		if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
			t.Fatal(err)
		}
	}
	putDraft("合同")
	base, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "main", Message: "基线"})
	if err != nil {
		t.Fatal(err)
	}
	putDraft("销售合同")
	ours, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "feature/ours", Message: "我方修改"})
	if err != nil {
		t.Fatal(err)
	}
	putDraft("采购合同")
	theirs, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "feature/theirs", Message: "对方修改"})
	if err != nil {
		t.Fatal(err)
	}
	preview, err := merge.Merge(ctx, workspaceID, FactoryMergeRequest{BaseCommitID: base.CommitID, OursCommitID: ours.CommitID, TheirsCommitID: theirs.CommitID})
	if err != nil {
		t.Fatal(err)
	}
	if preview.Status != "conflicted" || len(preview.Conflicts) != 1 || preview.Applied {
		t.Fatalf("unexpected conflict preview: %+v", preview)
	}
}

func TestFactoryMergeAppliesCleanSemanticChangesToDraft(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	commits := NewFactoryCommitService(workspaces)
	merge := NewFactoryMergeService(workspaces, commits)
	ctx := context.Background()
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","revision":"draft-1","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	base, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","revision":"draft-2","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"},{"id":"supplier","title":"供应商","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	ours, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "feature/ours"})
	if err != nil {
		t.Fatal(err)
	}
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","revision":"draft-3","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	theirs, err := commits.Commit(ctx, workspaceID, FactoryCommitRequest{Branch: "feature/theirs"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := merge.Merge(ctx, workspaceID, FactoryMergeRequest{BaseCommitID: base.CommitID, OursCommitID: ours.CommitID, TheirsCommitID: theirs.CommitID, Apply: true, Actor: "tester"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "clean" || !result.Applied || len(result.MergedCandidates) != 2 {
		t.Fatalf("unexpected clean merge: %+v", result)
	}
	rows, err := workspaces.GetCognitions(ctx, workspaceID, "solution", "draft")
	if err != nil || len(rows) != 1 || rows[0].Value == "" {
		t.Fatalf("merged draft not persisted: rows=%+v err=%v", rows, err)
	}
}
