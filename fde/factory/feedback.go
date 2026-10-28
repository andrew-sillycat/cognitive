package factory

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/fde/workspace"
)

// FactoryRuntimeFeedbackRequest describes a problem found while a fixed
// release is running. It becomes a candidate change record; it never edits
// the release or production definition in place.
type FactoryRuntimeFeedbackRequest struct {
	ReleaseID string `json:"release_id"`
	TaskID    string `json:"task_id,omitempty"`
	Category  string `json:"category"`
	Detail    string `json:"detail"`
	Actor     string `json:"actor"`
}

type FactoryRuntimeFeedback struct {
	FeedbackID  string `json:"feedback_id"`
	WorkspaceID string `json:"workspace_id"`
	ReleaseID   string `json:"release_id"`
	TaskID      string `json:"task_id,omitempty"`
	BuildTaskID string `json:"build_task_id,omitempty"`
	Category    string `json:"category"`
	Detail      string `json:"detail"`
	Actor       string `json:"actor"`
	Status      string `json:"status"` // candidate | accepted | dismissed
	CreatedAt   string `json:"created_at"`
}

// FactoryBuildTask is the project-space work item created from runtime
// feedback. It points back to the immutable Release and feedback record; it
// never edits the Release or active production definitions.
type FactoryBuildTask struct {
	BuildTaskID string `json:"build_task_id"`
	WorkspaceID string `json:"workspace_id"`
	FeedbackID  string `json:"feedback_id"`
	ReleaseID   string `json:"release_id"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Detail      string `json:"detail"`
	Status      string `json:"status"` // open | accepted | dismissed
	CreatedAt   string `json:"created_at"`
}

type FactoryFeedbackService struct {
	workspace *workspace.WorkspaceService
}

func NewFactoryFeedbackService(workspace *workspace.WorkspaceService) *FactoryFeedbackService {
	return &FactoryFeedbackService{workspace: workspace}
}

func (s *FactoryFeedbackService) Create(ctx context.Context, workspaceID string, req FactoryRuntimeFeedbackRequest) (*FactoryRuntimeFeedback, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory feedback service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" || strings.TrimSpace(req.ReleaseID) == "" {
		return nil, fmt.Errorf("workspace id and release id are required")
	}
	if strings.TrimSpace(req.Detail) == "" {
		return nil, fmt.Errorf("feedback detail is required")
	}
	if ws, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	} else if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}
	// Ensure feedback points at an existing immutable release. This avoids
	// creating orphan runtime issues that cannot be replayed later.
	releaseRows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", strings.TrimSpace(req.ReleaseID))
	if err != nil {
		return nil, err
	}
	foundRelease := false
	for _, row := range releaseRows {
		if row != nil && row.Key == "release_manifest" {
			foundRelease = true
			break
		}
	}
	if !foundRelease {
		return nil, fmt.Errorf("release %s not found", req.ReleaseID)
	}
	now := time.Now().UTC()
	feedback := &FactoryRuntimeFeedback{
		FeedbackID:  fmt.Sprintf("feedback:%s:%d", workspaceID, now.UnixNano()),
		WorkspaceID: workspaceID,
		ReleaseID:   strings.TrimSpace(req.ReleaseID),
		TaskID:      strings.TrimSpace(req.TaskID),
		Category:    strings.TrimSpace(req.Category),
		Detail:      strings.TrimSpace(req.Detail),
		Actor:       strings.TrimSpace(req.Actor),
		Status:      "candidate",
		CreatedAt:   now.Format(time.RFC3339),
	}
	if feedback.Category == "" {
		feedback.Category = "runtime_issue"
	}
	feedback.BuildTaskID = fmt.Sprintf("build-task:%s", feedback.FeedbackID)
	task := FactoryBuildTask{
		BuildTaskID: feedback.BuildTaskID,
		WorkspaceID: workspaceID,
		FeedbackID:  feedback.FeedbackID,
		ReleaseID:   feedback.ReleaseID,
		Category:    feedback.Category,
		Title:       fmt.Sprintf("处理运行反馈：%s", feedback.Category),
		Detail:      feedback.Detail,
		Status:      "open",
		CreatedAt:   feedback.CreatedAt,
	}
	encoded, err := json.Marshal(feedback)
	if err != nil {
		return nil, fmt.Errorf("encode runtime feedback: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", feedback.FeedbackID, "runtime_feedback", string(encoded)); err != nil {
		return nil, err
	}
	taskEncoded, err := json.Marshal(task)
	if err != nil {
		return nil, fmt.Errorf("encode build task: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", task.BuildTaskID, "build_task", string(taskEncoded)); err != nil {
		return nil, err
	}
	return feedback, nil
}

func (s *FactoryFeedbackService) List(ctx context.Context, workspaceID string) ([]FactoryRuntimeFeedback, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory feedback service not configured")
	}
	rows, err := s.workspace.ListCognitions(ctx, strings.TrimSpace(workspaceID), "solution")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryRuntimeFeedback, 0)
	for _, row := range rows {
		if row == nil || row.Key != "runtime_feedback" {
			continue
		}
		var item FactoryRuntimeFeedback
		if err := json.Unmarshal([]byte(row.Value), &item); err != nil {
			return nil, fmt.Errorf("runtime feedback %s is invalid: %w", row.TargetID, err)
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}

// ListBuildTasks returns runtime-feedback work items for the project. The
// project page can use this list to continue construction without copying
// feedback into a second task database.
func (s *FactoryFeedbackService) ListBuildTasks(ctx context.Context, workspaceID string) ([]FactoryBuildTask, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory feedback service not configured")
	}
	rows, err := s.workspace.ListCognitions(ctx, strings.TrimSpace(workspaceID), "solution")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryBuildTask, 0)
	for _, row := range rows {
		if row == nil || row.Key != "build_task" {
			continue
		}
		var item FactoryBuildTask
		if err := json.Unmarshal([]byte(row.Value), &item); err != nil {
			return nil, fmt.Errorf("build task %s is invalid: %w", row.TargetID, err)
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}
