package cognitive

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/foundry/pipeline"
)

type PipelineProductionRun struct {
	ID              string                               `json:"id"`
	TaskID          string                               `json:"task_id"`
	TenantID        string                               `json:"tenant_id"`
	VersionID       string                               `json:"version_id"`
	Revision        int                                  `json:"revision"`
	VersionDigest   string                               `json:"version_digest"`
	TriggeredBy     string                               `json:"triggered_by,omitempty"`
	Attempts        int                                  `json:"attempts"`
	Status          string                               `json:"status"`
	WriteGrant      *pipeline.WriteGrant                 `json:"write_grant,omitempty"`
	ReviewDecisions map[string]PipelineCandidateDecision `json:"review_decisions,omitempty"`
	ReviewHistory   []PipelineCandidateDecisionEvent     `json:"review_history,omitempty"`
	ReviewSource    *PipelineReviewSource                `json:"review_source,omitempty"`
	Result          pipeline.ProductionRunResult         `json:"result"`
	CreatedAt       string                               `json:"created_at"`
	UpdatedAt       string                               `json:"updated_at"`
}

type PipelineProductionRunStore interface {
	CreateProductionRun(ctx context.Context, run PipelineProductionRun) error
	SaveProductionRun(ctx context.Context, run PipelineProductionRun) error
	GetProductionRun(ctx context.Context, runID string) (*PipelineProductionRun, error)
	ListProductionRuns(ctx context.Context, taskID string) ([]PipelineProductionRun, error)
	ListRecoverableProductionRuns(ctx context.Context) ([]PipelineProductionRun, error)
}

type MemPipelineProductionRunStore struct {
	mu   sync.RWMutex
	data map[string]PipelineProductionRun
}

func NewMemPipelineProductionRunStore() *MemPipelineProductionRunStore {
	return &MemPipelineProductionRunStore{data: map[string]PipelineProductionRun{}}
}

func (s *MemPipelineProductionRunStore) CreateProductionRun(_ context.Context, run PipelineProductionRun) error {
	clone, err := clonePipelineProductionRun(run)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[run.ID]; exists {
		return fmt.Errorf("pipeline production run already exists: %s", run.ID)
	}
	s.data[run.ID] = clone
	return nil
}

func (s *MemPipelineProductionRunStore) SaveProductionRun(_ context.Context, run PipelineProductionRun) error {
	clone, err := clonePipelineProductionRun(run)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[run.ID]; !exists {
		return fmt.Errorf("pipeline production run not found: %s", run.ID)
	}
	s.data[run.ID] = clone
	return nil
}

func (s *MemPipelineProductionRunStore) GetProductionRun(_ context.Context, runID string) (*PipelineProductionRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	run, exists := s.data[runID]
	if !exists {
		return nil, nil
	}
	clone, err := clonePipelineProductionRun(run)
	return &clone, err
}

func (s *MemPipelineProductionRunStore) ListProductionRuns(_ context.Context, taskID string) ([]PipelineProductionRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	runs := make([]PipelineProductionRun, 0)
	for _, run := range s.data {
		if run.TaskID != taskID {
			continue
		}
		clone, err := clonePipelineProductionRun(run)
		if err != nil {
			return nil, err
		}
		runs = append(runs, clone)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].CreatedAt > runs[j].CreatedAt })
	return runs, nil
}

func (s *MemPipelineProductionRunStore) ListRecoverableProductionRuns(_ context.Context) ([]PipelineProductionRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	runs := make([]PipelineProductionRun, 0)
	for _, run := range s.data {
		if run.Status != pipeline.ProductionRunPending && run.Status != pipeline.ProductionRunRunning {
			continue
		}
		clone, err := clonePipelineProductionRun(run)
		if err != nil {
			return nil, err
		}
		runs = append(runs, clone)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].CreatedAt < runs[j].CreatedAt })
	return runs, nil
}

type StartPipelineProductionRunRequest struct {
	Revision     int  `json:"revision"`
	ApproveWrite bool `json:"approve_write"`
}

type ResumePipelineProductionRunRequest struct {
	ApproveWrite bool `json:"approve_write"`
}

func (s *IngestService) WithPipelineProductionRunStore(store PipelineProductionRunStore) *IngestService {
	if store != nil {
		s.runs = store
	}
	return s
}

func (s *IngestService) WithPipelineRuntimeAdapters(registry pipeline.RuntimeAdapterRegistry) *IngestService {
	s.runtime = registry
	return s
}

// StartPipelineProductionRun 只接受已发布且持久化的不可变版本。调用立即返回 pending
// Run，执行在后台推进；approve_write 只由认证身份转换成绑定版本摘要的 WriteGrant。
func (s *IngestService) StartPipelineProductionRun(ctx context.Context, taskID string, request StartPipelineProductionRunRequest, triggeredBy, tenantID string) (*PipelineProductionRun, error) {
	if _, err := s.RequireTaskTenant(ctx, taskID, tenantID); err != nil {
		return nil, err
	}
	version, err := s.versions.GetVersion(ctx, taskID, request.Revision)
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, fmt.Errorf("pipeline version not found: task=%s revision=%d", taskID, request.Revision)
	}
	if request.ApproveWrite && pipelineVersionRequiresReview(version) {
		return nil, &IngestRequestError{Message: "document pipeline write approval requires candidate review after extraction"}
	}
	now := time.Now().UTC()
	run := PipelineProductionRun{
		ID: fmt.Sprintf("run-%s-r%d-%d", taskID, request.Revision, now.UnixNano()), TaskID: taskID,
		VersionID: version.ID, Revision: version.Revision, VersionDigest: version.Digest, TenantID: strings.TrimSpace(tenantID),
		TriggeredBy: strings.TrimSpace(triggeredBy), Status: pipeline.ProductionRunPending,
		Result:    pipeline.ProductionRunResult{Status: pipeline.ProductionRunPending, Nodes: []pipeline.RuntimeNodeResult{}, Issues: []string{}, Checkpoint: pipeline.RuntimeCheckpoint{Outputs: map[string][]pipeline.ArtifactRef{}, CompletedNodes: []string{}}},
		CreatedAt: now.Format(time.RFC3339Nano), UpdatedAt: now.Format(time.RFC3339Nano),
	}
	if request.ApproveWrite {
		grant, err := newPipelineWriteGrant(run.TriggeredBy, version.Digest, now)
		if err != nil {
			return nil, err
		}
		run.WriteGrant = grant
	}
	if err := s.runs.CreateProductionRun(ctx, run); err != nil {
		return nil, err
	}
	go s.executePipelineProductionRun(context.Background(), run.ID)
	return &run, nil
}

func (s *IngestService) ResumePipelineProductionRun(ctx context.Context, taskID, runID string, request ResumePipelineProductionRunRequest, triggeredBy, tenantID string) (*PipelineProductionRun, error) {
	run, err := s.GetPipelineProductionRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if run.TaskID != taskID {
		return nil, fmt.Errorf("pipeline run %q does not belong to task %q", runID, taskID)
	}
	if run.TenantID != strings.TrimSpace(tenantID) {
		return nil, &IngestRequestError{Message: "pipeline run tenant does not match current organization"}
	}
	if run.Status != pipeline.ProductionRunAwaitingWriteGrant && run.Status != pipeline.ProductionRunFailed && run.Status != pipeline.ProductionRunCancelled {
		return nil, fmt.Errorf("pipeline run %q is not resumable (status=%s)", runID, run.Status)
	}
	if request.ApproveWrite {
		version, versionErr := s.versions.GetVersion(ctx, taskID, run.Revision)
		if versionErr != nil {
			return nil, versionErr
		}
		if version == nil || version.Digest != run.VersionDigest {
			return nil, fmt.Errorf("pipeline version for run %q is unavailable or changed", runID)
		}
		selectionDigest, selectionErr := s.preparePipelineReviewSelection(ctx, run, version)
		if selectionErr != nil {
			return nil, selectionErr
		}
		grant, err := newPipelineWriteGrant(strings.TrimSpace(triggeredBy), run.VersionDigest, time.Now().UTC())
		if err != nil {
			return nil, err
		}
		grant.SelectionDigest = selectionDigest
		run.WriteGrant = grant
	}
	run.Status = pipeline.ProductionRunPending
	run.Result.Status = pipeline.ProductionRunPending
	run.Result.Issues = []string{}
	run.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if err := s.runs.SaveProductionRun(ctx, *run); err != nil {
		return nil, err
	}
	go s.executePipelineProductionRun(context.Background(), run.ID)
	return run, nil
}

func (s *IngestService) GetPipelineProductionRun(ctx context.Context, runID string) (*PipelineProductionRun, error) {
	run, err := s.runs.GetProductionRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, fmt.Errorf("pipeline production run %q not found", runID)
	}
	return run, nil
}

func (s *IngestService) ListPipelineProductionRuns(ctx context.Context, taskID string) ([]PipelineProductionRun, error) {
	return s.runs.ListProductionRuns(ctx, taskID)
}

// RecoverPipelineProductionRuns resumes runs interrupted while pending or
// running. The persisted checkpoint controls the exact resume point. Runs that
// are awaiting a write grant are deliberately excluded so restart can never
// bypass the human approval boundary.
func (s *IngestService) RecoverPipelineProductionRuns(ctx context.Context) (int, error) {
	runs, err := s.runs.ListRecoverableProductionRuns(ctx)
	if err != nil {
		return 0, fmt.Errorf("list recoverable pipeline runs: %w", err)
	}
	recovered := 0
	for index := range runs {
		run := &runs[index]
		task, taskErr := s.tasks.Get(ctx, run.TaskID)
		if taskErr != nil {
			return recovered, fmt.Errorf("recover pipeline run %s task: %w", run.ID, taskErr)
		}
		if task == nil || task.TenantID != run.TenantID {
			run.Status = pipeline.ProductionRunFailed
			run.Result.Status = pipeline.ProductionRunFailed
			run.Result.Issues = []string{"persisted ingest task is missing or tenant ownership changed"}
			run.Result.FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
			run.UpdatedAt = run.Result.FinishedAt
			if saveErr := s.runs.SaveProductionRun(ctx, *run); saveErr != nil {
				return recovered, fmt.Errorf("fail orphaned pipeline run %s: %w", run.ID, saveErr)
			}
			continue
		}
		run.Status = pipeline.ProductionRunPending
		run.Result.Status = pipeline.ProductionRunPending
		run.Result.CurrentNode = ""
		run.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
		if saveErr := s.runs.SaveProductionRun(ctx, *run); saveErr != nil {
			return recovered, fmt.Errorf("prepare pipeline run %s recovery: %w", run.ID, saveErr)
		}
		recovered++
		go s.executePipelineProductionRun(context.Background(), run.ID)
	}
	return recovered, nil
}

func (s *IngestService) executePipelineProductionRun(ctx context.Context, runID string) {
	run, err := s.runs.GetProductionRun(ctx, runID)
	if err != nil || run == nil {
		return
	}
	version, err := s.versions.GetVersion(ctx, run.TaskID, run.Revision)
	if err != nil || version == nil || version.Digest != run.VersionDigest {
		s.failPipelineProductionRun(ctx, run, "published pipeline version is missing or digest changed")
		return
	}
	run.Attempts++
	run.Status = pipeline.ProductionRunRunning
	run.Result.Status = pipeline.ProductionRunRunning
	run.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if err := s.runs.SaveProductionRun(ctx, *run); err != nil {
		return
	}
	resume := run.Result.Checkpoint
	var resumePtr *pipeline.RuntimeCheckpoint
	if len(resume.CompletedNodes) > 0 {
		resumePtr = &resume
	}
	execution := pipeline.ExecuteProductionRun(ctx, pipeline.ProductionRunRequest{
		RunID: run.ID, TaskID: run.TaskID, TenantID: run.TenantID, VersionID: version.ID, VersionDigest: version.Digest,
		TriggeredBy: run.TriggeredBy, Definition: version.Definition, Plan: version.Plan,
		WriteGrant: run.WriteGrant, ResumeFrom: resumePtr,
	}, s.runtime, pipelineRunObserver{store: s.runs, runID: run.ID})
	latest, latestErr := s.runs.GetProductionRun(ctx, run.ID)
	if latestErr != nil || latest == nil {
		return
	}
	if len(execution.Nodes) > 0 {
		last := execution.Nodes[len(execution.Nodes)-1]
		if last.Status == pipeline.ProductionRunAwaitingWriteGrant || last.Status == pipeline.ProductionRunFailed || last.Status == pipeline.ProductionRunCancelled {
			latest.Result.Nodes = append(latest.Result.Nodes, last)
		}
	}
	latest.Status = execution.Status
	latest.Result.Status = execution.Status
	latest.Result.StartedAt = execution.StartedAt
	latest.Result.FinishedAt = execution.FinishedAt
	latest.Result.DurationMS += execution.DurationMS
	latest.Result.CurrentNode = execution.CurrentNode
	latest.Result.Checkpoint = execution.Checkpoint
	latest.Result.Issues = execution.Issues
	latest.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	_ = s.runs.SaveProductionRun(ctx, *latest)
}

func (s *IngestService) failPipelineProductionRun(ctx context.Context, run *PipelineProductionRun, issue string) {
	run.Status = pipeline.ProductionRunFailed
	run.Result.Status = pipeline.ProductionRunFailed
	run.Result.Issues = []string{issue}
	run.Result.FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	run.UpdatedAt = run.Result.FinishedAt
	_ = s.runs.SaveProductionRun(ctx, *run)
}

type pipelineRunObserver struct {
	store PipelineProductionRunStore
	runID string
}

func (o pipelineRunObserver) SaveRuntimeCheckpoint(ctx context.Context, checkpoint pipeline.RuntimeCheckpoint, node pipeline.RuntimeNodeResult) error {
	run, err := o.store.GetProductionRun(ctx, o.runID)
	if err != nil {
		return fmt.Errorf("load production run for checkpoint: %w", err)
	}
	if run == nil {
		return fmt.Errorf("load production run for checkpoint: run %s not found", o.runID)
	}
	run.Result.Checkpoint = checkpoint
	run.Result.Nodes = append(run.Result.Nodes, node)
	run.Result.CurrentNode = node.NodeID
	run.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	return o.store.SaveProductionRun(ctx, *run)
}

func newPipelineWriteGrant(actor, versionDigest string, now time.Time) (*pipeline.WriteGrant, error) {
	if actor == "" {
		return nil, &IngestRequestError{Message: "approve_write requires an authenticated user"}
	}
	return &pipeline.WriteGrant{Approved: true, ApprovedBy: actor, ApprovedAt: now.Format(time.RFC3339Nano), VersionDigest: versionDigest}, nil
}

func clonePipelineProductionRun(run PipelineProductionRun) (PipelineProductionRun, error) {
	raw, err := json.Marshal(run)
	if err != nil {
		return PipelineProductionRun{}, err
	}
	var clone PipelineProductionRun
	if err := json.Unmarshal(raw, &clone); err != nil {
		return PipelineProductionRun{}, err
	}
	return clone, nil
}
