package cognitive

import (
	"context"
	"testing"
)

func TestFactoryRuntimeFeedbackBecomesCandidateChange(t *testing.T) {
	releaseService, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"运行反馈","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	release, err := releaseService.Release(context.Background(), workspaceID, FactoryReleaseRequest{Environment: "staging"})
	if err != nil {
		t.Fatal(err)
	}
	feedbackService := NewFactoryFeedbackService(workspaces)
	feedback, err := feedbackService.Create(context.Background(), workspaceID, FactoryRuntimeFeedbackRequest{ReleaseID: release.ReleaseID, TaskID: "Task-1", Category: "rule", Detail: "规则证据不足"})
	if err != nil {
		t.Fatal(err)
	}
	if feedback.Status != "candidate" || feedback.ReleaseID != release.ReleaseID {
		t.Fatalf("unexpected runtime feedback: %+v", feedback)
	}
	if feedback.BuildTaskID == "" {
		t.Fatalf("runtime feedback did not create a build task: %+v", feedback)
	}
	items, err := feedbackService.List(context.Background(), workspaceID)
	if err != nil || len(items) != 1 || items[0].FeedbackID != feedback.FeedbackID {
		t.Fatalf("feedback history not persisted: items=%+v err=%v", items, err)
	}
	tasks, err := feedbackService.ListBuildTasks(context.Background(), workspaceID)
	if err != nil || len(tasks) != 1 || tasks[0].BuildTaskID != feedback.BuildTaskID || tasks[0].Status != "open" {
		t.Fatalf("build task not persisted: tasks=%+v err=%v", tasks, err)
	}
}
