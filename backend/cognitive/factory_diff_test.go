package cognitive

import (
	"context"
	"testing"
)

func TestFactoryDiffReportsDraftAdditionsAndChanges(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	manifest := `{"revision":"v1","candidates":[{"id":"contract","title":"合同","kind":"object","state":"accepted","source":"制度.md","payload":{"label":"合同"}}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "release:v1", "release_manifest", manifest); err != nil {
		t.Fatal(err)
	}
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "active_release", "release:v1"); err != nil {
		t.Fatal(err)
	}
	draft := `{"revision":"draft-2","candidates":[{"id":"contract","title":"销售合同","kind":"object","state":"accepted","source":"制度-v2.md","payload":{"label":"销售合同"}},{"id":"supplier","title":"供应商","kind":"object","state":"accepted","source":"制度-v2.md"}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", draft); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryDiffService(workspaces).Diff(context.Background(), workspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if result.BaseReleaseID != "release:v1" || result.Revision != "draft-2" || result.Added != 1 || result.Changed != 1 || result.Removed != 0 || len(result.Items) != 2 {
		t.Fatalf("unexpected diff: %+v", result)
	}
}

func TestFactoryDiffReportsRemovedPublishedDefinition(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "release:v1", "release_manifest", `{"candidates":[{"id":"old","title":"旧定义","kind":"object","state":"accepted","source":"制度.md"}]}`); err != nil {
		t.Fatal(err)
	}
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "active_release", "release:v1"); err != nil {
		t.Fatal(err)
	}
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"清理","candidates":[]}`); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryDiffService(workspaces).Diff(context.Background(), workspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if result.Removed != 1 || result.Items[0].Status != "removed" {
		t.Fatalf("unexpected removed diff: %+v", result)
	}
}

func TestFactoryDiffComparesFixedReleasesWithoutReadingDraft(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	ctx := context.Background()
	for id, manifest := range map[string]string{
		"release:v1": `{"revision":"v1","candidates":[{"id":"rule","kind":"logic","payload":{"threshold":100}},{"id":"old","kind":"object"}]}`,
		"release:v2": `{"revision":"v2","candidates":[{"id":"rule","kind":"logic","payload":{"threshold":200}},{"id":"new","kind":"object"}]}`,
	} {
		if err := workspaces.PutCognition(ctx, workspaceID, "solution", id, "release_manifest", manifest); err != nil {
			t.Fatal(err)
		}
	}
	// An unrelated incomplete draft must not affect a historical comparison.
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", "invalid-json"); err != nil {
		t.Fatal(err)
	}
	service := NewFactoryDiffService(workspaces)
	result, err := service.Compare(ctx, workspaceID, "release:v1", "release:v2")
	if err != nil {
		t.Fatal(err)
	}
	if result.BaseRevision != "v1" || result.Revision != "v2" || result.TargetReleaseID != "release:v2" || result.Added != 1 || result.Removed != 1 || result.Changed != 1 {
		t.Fatalf("unexpected historical diff: %+v", result)
	}
	if len(result.Items) != 3 || result.Items[0].ID != "new" || result.Items[1].ID != "old" || result.Items[2].ID != "rule" {
		t.Fatalf("unstable item order: %+v", result.Items)
	}
	rule := result.Items[2]
	if rule.Before == nil || rule.After == nil || rule.Before.Payload["threshold"] != float64(100) || rule.After.Payload["threshold"] != float64(200) {
		t.Fatalf("missing rule change evidence: %+v", rule)
	}
	if result.Items[0].Before != nil || result.Items[0].After == nil || result.Items[1].Before == nil || result.Items[1].After != nil {
		t.Fatal("incorrect addition/removal sides")
	}
	same, err := service.Compare(ctx, workspaceID, "release:v1", "release:v1")
	if err != nil || len(same.Items) != 0 {
		t.Fatalf("identical releases differ: %+v %v", same, err)
	}
	for _, pair := range [][2]string{{"release:missing", "release:v2"}, {"release:v1", "release:missing"}, {"", "release:v2"}} {
		if _, err := service.Compare(ctx, workspaceID, pair[0], pair[1]); err == nil {
			t.Fatalf("accepted invalid comparison %v", pair)
		}
	}
	other, err := workspaces.Create(ctx, "Other project", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Compare(ctx, other.ID, "release:v1", "release:v2"); err == nil {
		t.Fatal("read releases from another workspace")
	}
}
