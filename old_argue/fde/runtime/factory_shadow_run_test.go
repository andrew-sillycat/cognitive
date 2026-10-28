package runtime

import (
	"context"
	"strings"
	"testing"

	"dintal.io/harvest/fde/factory"
)

func newFactoryShadowRunFixture(t *testing.T) (*FactoryRuntimeRunService, string, *factory.FactoryReleaseResponse, *factory.FactoryReleaseResponse) {
	t.Helper()
	releaseService, workspaces, workspaceID := newFactoryReleaseTestService(t)
	ctx := context.Background()
	putDraft := func(raw string) {
		t.Helper()
		if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
			t.Fatal(err)
		}
	}
	putDraft(`{"goal":"合同评审","revision":"baseline","candidates":[{"id":"contract-review","title":"合同评审","kind":"journey","source":"制度.md","state":"accepted"},{"id":"notify","title":"通知评审人","kind":"action","source":"制度.md","state":"accepted"}]}`)
	baseline, err := releaseService.Release(ctx, workspaceID, factory.FactoryReleaseRequest{Environment: "staging", Revision: "baseline"})
	if err != nil {
		t.Fatal(err)
	}
	putDraft(`{"goal":"合同评审","revision":"candidate","candidates":[{"id":"contract-review","title":"合同评审（增强）","kind":"journey","source":"制度-v2.md","state":"accepted"},{"id":"notify","title":"通知评审人","kind":"action","source":"制度-v2.md","state":"accepted"},{"id":"archive","title":"归档合同","kind":"action","source":"制度-v2.md","state":"accepted"}]}`)
	candidate, err := releaseService.Release(ctx, workspaceID, factory.FactoryReleaseRequest{Environment: "staging", Revision: "candidate"})
	if err != nil {
		t.Fatal(err)
	}
	return NewFactoryRuntimeRunService(workspaces), workspaceID, baseline, candidate
}

func TestFactoryShadowRunComparesTwoImmutableReleasesReadOnly(t *testing.T) {
	service, workspaces, workspaceID := newFactoryReleaseTestService(t)
	ctx := context.Background()
	putDraft := func(raw string) {
		t.Helper()
		if err := workspaces.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", raw); err != nil {
			t.Fatal(err)
		}
	}
	putDraft(`{"goal":"合同评审","revision":"baseline","candidates":[{"id":"contract-review","title":"合同评审","kind":"journey","source":"制度.md","state":"accepted"},{"id":"notify","title":"通知评审人","kind":"action","source":"制度.md","state":"accepted"}]}`)
	baseline, err := service.Release(ctx, workspaceID, factory.FactoryReleaseRequest{Environment: "staging", Revision: "baseline"})
	if err != nil {
		t.Fatal(err)
	}
	putDraft(`{"goal":"合同评审","revision":"candidate","candidates":[{"id":"contract-review","title":"合同评审（增强）","kind":"journey","source":"制度-v2.md","state":"accepted"},{"id":"notify","title":"通知评审人","kind":"action","source":"制度-v2.md","state":"accepted"},{"id":"archive","title":"归档合同","kind":"action","source":"制度-v2.md","state":"accepted"}]}`)
	candidate, err := service.Release(ctx, workspaceID, factory.FactoryReleaseRequest{Environment: "staging", Revision: "candidate"})
	if err != nil {
		t.Fatal(err)
	}
	runs := NewFactoryRuntimeRunService(workspaces)
	shadow, err := runs.RunShadow(ctx, workspaceID, FactoryShadowRunRequest{BaselineReleaseID: baseline.ReleaseID, CandidateReleaseID: candidate.ReleaseID, Environment: "staging", Input: "合同 C-001"})
	if err != nil {
		t.Fatalf("shadow run: %v", err)
	}
	if !shadow.ReadOnly || shadow.Status != "completed" || shadow.BaselineRunID == "" || shadow.CandidateRunID == "" || len(shadow.Evidence) != 3 {
		t.Fatalf("unexpected shadow record: %+v", shadow)
	}
	for _, runID := range []string{shadow.BaselineRunID, shadow.CandidateRunID} {
		run, err := runs.Get(ctx, workspaceID, runID)
		if err != nil || !run.Shadow {
			t.Fatalf("shadow child run was not marked read-only: run=%+v err=%v", run, err)
		}
	}
	foundChanged := false
	for _, diff := range shadow.Differences {
		if diff.Changed && strings.HasPrefix(diff.Key, "action:archive") {
			foundChanged = true
		}
	}
	if !foundChanged {
		t.Fatalf("shadow comparison did not report candidate action: %+v", shadow.Differences)
	}
	stored, err := runs.GetShadowRun(ctx, workspaceID, shadow.ShadowRunID)
	if err != nil || stored.ShadowRunID != shadow.ShadowRunID {
		t.Fatalf("shadow record not persisted: stored=%+v err=%v", stored, err)
	}
	items, err := runs.ListShadowRuns(ctx, workspaceID)
	if err != nil || len(items) != 1 {
		t.Fatalf("shadow history = %+v err=%v", items, err)
	}
	if _, err := runs.ExecuteApprovedAction(ctx, workspaceID, shadow.BaselineRunID, "notify"); err == nil {
		t.Fatal("shadow run must not approve or execute actions")
	}
}

func TestFactoryShadowRunRequiresDifferentReleases(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	runs := NewFactoryRuntimeRunService(workspaces)
	_, err := runs.RunShadow(context.Background(), workspaceID, FactoryShadowRunRequest{BaselineReleaseID: "release:same", CandidateReleaseID: "release:same"})
	if err == nil || !strings.Contains(err.Error(), "different releases") {
		t.Fatalf("expected distinct release guard, got %v", err)
	}
}

func TestFactoryShadowRunBatchPersistsSamplesAndChangedCount(t *testing.T) {
	ctx := context.Background()
	runs, workspaceID, baseline, candidate := newFactoryShadowRunFixture(t)
	batch, err := runs.RunShadowBatch(ctx, workspaceID, FactoryShadowRunBatchRequest{
		BaselineReleaseID: baseline.ReleaseID, CandidateReleaseID: candidate.ReleaseID,
		Environment: "staging", Inputs: []string{"合同 C-001", "合同 C-002", "合同 C-001"},
	})
	if err != nil {
		t.Fatalf("shadow batch: %v", err)
	}
	if batch.SampleCount != 2 || len(batch.Samples) != 2 || len(batch.Evidence) != 2 {
		t.Fatalf("unexpected shadow batch: %+v", batch)
	}
	for index, sample := range batch.Samples {
		if sample.Index != index || sample.ShadowRunID == "" || sample.Status != "completed" {
			t.Fatalf("invalid shadow sample: %+v", sample)
		}
	}
	items, err := runs.ListShadowBatches(ctx, workspaceID)
	if err != nil || len(items) != 1 || items[0].BatchID != batch.BatchID {
		t.Fatalf("shadow batch history: items=%+v err=%v", items, err)
	}
}

func TestFactoryShadowBatchAssessmentCreatesFeedbackOnThresholdBreach(t *testing.T) {
	ctx := context.Background()
	runs, workspaceID, baseline, candidate := newFactoryShadowRunFixture(t)
	feedback := factory.NewFactoryFeedbackService(runs.workspace)
	runs.WithFeedbackService(feedback)
	batch, err := runs.RunShadowBatch(ctx, workspaceID, FactoryShadowRunBatchRequest{
		BaselineReleaseID: baseline.ReleaseID, CandidateReleaseID: candidate.ReleaseID,
		Environment: "staging", Inputs: []string{"合同 C-001", "合同 C-002"},
	})
	if err != nil {
		t.Fatalf("shadow batch: %v", err)
	}
	assessment, err := runs.AssessShadowBatch(ctx, workspaceID, batch.BatchID, FactoryShadowBatchAssessmentRequest{MaxChangedRatio: 0.05, Actor: "reviewer"})
	if err != nil {
		t.Fatalf("assess shadow batch: %v", err)
	}
	if assessment.Status != "threshold_exceeded" || assessment.FeedbackID == "" || assessment.ChangedRatio != 1 {
		t.Fatalf("unexpected assessment: %+v", assessment)
	}
	items, err := feedback.List(ctx, workspaceID)
	if err != nil || len(items) != 1 || items[0].Category != "shadow_regression" || items[0].ReleaseID != candidate.ReleaseID {
		t.Fatalf("shadow assessment feedback = %+v err=%v", items, err)
	}
	second, err := runs.AssessShadowBatch(ctx, workspaceID, batch.BatchID, FactoryShadowBatchAssessmentRequest{MaxChangedRatio: 0.99})
	if err != nil || second.FeedbackID != assessment.FeedbackID {
		t.Fatalf("assessment should be idempotent: second=%+v err=%v", second, err)
	}
}
