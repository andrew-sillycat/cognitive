package cognitive

import (
	"context"
	"strings"
	"testing"
)

func TestFactoryReviewLifecycleAndStaleDraft(t *testing.T) {
	release, workspaces, workspaceID := newFactoryReleaseTestService(t)
	review := NewFactoryReviewService(workspaces)
	_ = release
	ctx := context.Background()
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"评审目标","revision":"rev-1","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	initial, err := review.Get(ctx, workspaceID)
	if err != nil || initial.Status != "draft" || initial.Stale {
		t.Fatalf("initial review state = %+v, err=%v", initial, err)
	}
	pending, err := review.Act(ctx, workspaceID, FactoryReviewActionRequest{Action: "submit", Actor: "analyst"})
	if err != nil || pending.Status != "pending" || pending.Stale {
		t.Fatalf("submit state = %+v, err=%v", pending, err)
	}
	approved, err := review.Act(ctx, workspaceID, FactoryReviewActionRequest{Action: "approve", Actor: "reviewer", Note: "结构与来源已确认"})
	if err != nil || approved.Status != "approved" || approved.Stale || len(approved.History) != 2 {
		t.Fatalf("approve state = %+v, err=%v", approved, err)
	}
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"评审目标","revision":"rev-1","candidates":[{"id":"contract","title":"合同（修订）","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	stale, err := review.Get(ctx, workspaceID)
	if err != nil || !stale.Stale || stale.Status != "approved" {
		t.Fatalf("stale approval = %+v, err=%v", stale, err)
	}
	if err := review.RequireApproved(ctx, workspaceID); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("expected stale approval to block release, got %v", err)
	}
	if _, err := review.Act(ctx, workspaceID, FactoryReviewActionRequest{Action: "submit"}); err != nil {
		t.Fatalf("resubmit current draft: %v", err)
	}
	if _, err := review.Act(ctx, workspaceID, FactoryReviewActionRequest{Action: "approve"}); err != nil {
		t.Fatalf("approve current draft: %v", err)
	}
}

func TestFactoryReleaseRequiresApprovedCurrentReview(t *testing.T) {
	release, workspaces, workspaceID := newFactoryReleaseTestService(t)
	review := NewFactoryReviewService(workspaces)
	release.WithReviewService(review).WithReviewRequired(true)
	ctx := context.Background()
	if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", `{"goal":"发布目标","revision":"rev-1","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	if _, err := release.Release(ctx, workspaceID, FactoryReleaseRequest{}); err == nil || !strings.Contains(err.Error(), "approved review") {
		t.Fatalf("expected review gate, got %v", err)
	}
	if _, err := review.Act(ctx, workspaceID, FactoryReviewActionRequest{Action: "submit"}); err != nil {
		t.Fatal(err)
	}
	if _, err := release.Release(ctx, workspaceID, FactoryReleaseRequest{}); err == nil || !strings.Contains(err.Error(), "approved review") {
		t.Fatalf("pending review should block release, got %v", err)
	}
	if _, err := review.Act(ctx, workspaceID, FactoryReviewActionRequest{Action: "approve"}); err != nil {
		t.Fatal(err)
	}
	released, err := release.Release(ctx, workspaceID, FactoryReleaseRequest{})
	if err != nil {
		t.Fatalf("approved review should allow release: %v", err)
	}
	if released.ReviewRevision != "rev-1" || released.ReviewDigest == "" {
		t.Fatalf("release audit metadata missing: %+v", released)
	}
	rows, err := workspaces.GetCognitions(ctx, workspaceID, "solution", released.ReleaseID)
	if err != nil || len(rows) == 0 || !strings.Contains(rows[0].Value, `"review"`) {
		t.Fatalf("release manifest does not contain review metadata: rows=%+v err=%v", rows, err)
	}
}
