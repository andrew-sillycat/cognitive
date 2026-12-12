package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	factory "dintal.io/harvest/fde/factory"
)

// FactoryShadowRunRequest evaluates two already-deployed immutable Releases
// against the same input. It is read-only: proposals are recorded, but no
// Action is approved or executed by a shadow run.
type FactoryShadowRunRequest struct {
	BaselineReleaseID  string `json:"baseline_release_id"`
	CandidateReleaseID string `json:"candidate_release_id"`
	Environment        string `json:"environment"`
	Input              string `json:"input,omitempty"`
	Actor              string `json:"actor,omitempty"`
	AgentID            string `json:"agent_id,omitempty"`
}

// FactoryShadowRunBatchRequest evaluates a bounded sample of the same inputs
// against two immutable releases. The caller owns sampling (for example, a
// production event consumer can pass a 1% sample); the Factory owns the
// deterministic comparison and evidence record.
type FactoryShadowRunBatchRequest struct {
	BaselineReleaseID  string   `json:"baseline_release_id"`
	CandidateReleaseID string   `json:"candidate_release_id"`
	Environment        string   `json:"environment"`
	Inputs             []string `json:"inputs"`
	Actor              string   `json:"actor,omitempty"`
	AgentID            string   `json:"agent_id,omitempty"`
}

type FactoryShadowSample struct {
	Index       int                       `json:"index"`
	Input       string                    `json:"input"`
	ShadowRunID string                    `json:"shadow_run_id"`
	Status      string                    `json:"status"`
	Differences []FactoryShadowDifference `json:"differences"`
}

type FactoryShadowBatchRecord struct {
	BatchID            string                   `json:"batch_id"`
	WorkspaceID        string                   `json:"workspace_id"`
	Environment        string                   `json:"environment"`
	BaselineReleaseID  string                   `json:"baseline_release_id"`
	CandidateReleaseID string                   `json:"candidate_release_id"`
	SampleCount        int                      `json:"sample_count"`
	ChangedSampleCount int                      `json:"changed_sample_count"`
	Samples            []FactoryShadowSample    `json:"samples"`
	Evidence           []FactoryRuntimeEvidence `json:"evidence"`
	CreatedAt          string                   `json:"created_at"`
}

// FactoryShadowBatchAssessmentRequest turns a batch comparison into an
// explicit quality decision. Exceeding either threshold creates a candidate
// feedback item tied to the candidate Release; it never changes a Release in
// place or deploys it automatically.
type FactoryShadowBatchAssessmentRequest struct {
	MaxChangedRatio   float64 `json:"max_changed_ratio,omitempty"`
	MaxChangedSamples int     `json:"max_changed_samples,omitempty"`
	Actor             string  `json:"actor,omitempty"`
}

type FactoryShadowBatchAssessment struct {
	AssessmentID       string  `json:"assessment_id"`
	BatchID            string  `json:"batch_id"`
	WorkspaceID        string  `json:"workspace_id"`
	CandidateReleaseID string  `json:"candidate_release_id"`
	SampleCount        int     `json:"sample_count"`
	ChangedSampleCount int     `json:"changed_sample_count"`
	ChangedRatio       float64 `json:"changed_ratio"`
	MaxChangedRatio    float64 `json:"max_changed_ratio"`
	MaxChangedSamples  int     `json:"max_changed_samples,omitempty"`
	Status             string  `json:"status"` // passed | threshold_exceeded
	Detail             string  `json:"detail"`
	FeedbackID         string  `json:"feedback_id,omitempty"`
	CreatedAt          string  `json:"created_at"`
}

type FactoryShadowDifference struct {
	Key       string `json:"key"`
	Baseline  string `json:"baseline,omitempty"`
	Candidate string `json:"candidate,omitempty"`
	Changed   bool   `json:"changed"`
	Detail    string `json:"detail"`
}

type FactoryShadowRunRecord struct {
	ShadowRunID        string                    `json:"shadow_run_id"`
	WorkspaceID        string                    `json:"workspace_id"`
	Environment        string                    `json:"environment"`
	BaselineReleaseID  string                    `json:"baseline_release_id"`
	CandidateReleaseID string                    `json:"candidate_release_id"`
	BaselineDigest     string                    `json:"baseline_digest"`
	CandidateDigest    string                    `json:"candidate_digest"`
	BaselineRunID      string                    `json:"baseline_run_id"`
	CandidateRunID     string                    `json:"candidate_run_id"`
	Input              string                    `json:"input,omitempty"`
	Status             string                    `json:"status"` // completed | failed
	ReadOnly           bool                      `json:"read_only"`
	Differences        []FactoryShadowDifference `json:"differences"`
	Evidence           []FactoryRuntimeEvidence  `json:"evidence"`
	CreatedAt          string                    `json:"created_at"`
}

// RunShadow performs a deterministic comparison of the two read-only runtime
// projections. Both inputs must be immutable published Releases; the shadow
// path does not change the active environment binding.
func (s *FactoryRuntimeRunService) RunShadow(ctx context.Context, workspaceID string, req FactoryShadowRunRequest) (*FactoryShadowRunRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	baselineID := strings.TrimSpace(req.BaselineReleaseID)
	candidateID := strings.TrimSpace(req.CandidateReleaseID)
	if workspaceID == "" || baselineID == "" || candidateID == "" {
		return nil, fmt.Errorf("workspace id, baseline release id and candidate release id are required")
	}
	if baselineID == candidateID {
		return nil, fmt.Errorf("shadow run requires two different releases")
	}
	environment := strings.ToLower(strings.TrimSpace(req.Environment))
	if environment == "" {
		environment = "staging"
	}
	input := strings.TrimSpace(req.Input)
	if input == "" {
		input = "影子运行输入"
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "cognitive-factory-shadow"
	}
	// Run validates both manifests. Actor is marked as shadow so any downstream report can distinguish it from a user
	// initiated runtime invocation.
	baseline, err := s.run(ctx, workspaceID, FactoryRuntimeRunRequest{ReleaseID: baselineID, Environment: environment, Input: input, Actor: actor + ":shadow", AgentID: req.AgentID}, true)
	if err != nil {
		return nil, fmt.Errorf("shadow baseline run: %w", err)
	}
	candidate, err := s.run(ctx, workspaceID, FactoryRuntimeRunRequest{ReleaseID: candidateID, Environment: environment, Input: input, Actor: actor + ":shadow", AgentID: req.AgentID}, true)
	if err != nil {
		return nil, fmt.Errorf("shadow candidate run: %w", err)
	}
	differences := compareFactoryShadowRuns(baseline, candidate)
	seed := workspaceID + "|" + baselineID + "|" + candidateID + "|" + input + "|" + time.Now().UTC().Format(time.RFC3339Nano)
	digest := sha256.Sum256([]byte(seed))
	shadowID := "shadow:" + hex.EncodeToString(digest[:])[:20]
	createdAt := time.Now().UTC().Format(time.RFC3339)
	record := &FactoryShadowRunRecord{
		ShadowRunID: shadowID, WorkspaceID: workspaceID, Environment: environment,
		BaselineReleaseID: baselineID, CandidateReleaseID: candidateID,
		BaselineDigest: baseline.ReleaseDigest, CandidateDigest: candidate.ReleaseDigest,
		BaselineRunID: baseline.RunID, CandidateRunID: candidate.RunID, Input: input,
		Status: "completed", ReadOnly: true, Differences: differences,
		Evidence: []FactoryRuntimeEvidence{
			{EvidenceID: shadowID + ":input", Kind: "shadow_input", Summary: "影子双跑使用同一输入", SourceRef: "runtime:" + shadowID + "#input", Verified: true, CreatedAt: createdAt},
			{EvidenceID: shadowID + ":baseline", Kind: "shadow_baseline_run", Summary: "基线 Release 的只读运行已记录", SourceRef: "runtime:" + baseline.RunID, Verified: true, CreatedAt: createdAt},
			{EvidenceID: shadowID + ":candidate", Kind: "shadow_candidate_run", Summary: "候选 Release 的只读运行已记录", SourceRef: "runtime:" + candidate.RunID, Verified: true, CreatedAt: createdAt},
		},
		CreatedAt: createdAt,
	}
	encoded, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("encode shadow run: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", shadowID, "shadow_run_manifest", string(encoded)); err != nil {
		return nil, err
	}
	return record, nil
}

// RunShadowBatch compares the same bounded input sample against two releases.
// Each sample is still a normal read-only shadow run, so existing replay and
// evidence links remain valid instead of introducing a second execution path.
func (s *FactoryRuntimeRunService) RunShadowBatch(ctx context.Context, workspaceID string, req FactoryShadowRunBatchRequest) (*FactoryShadowBatchRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" || strings.TrimSpace(req.BaselineReleaseID) == "" || strings.TrimSpace(req.CandidateReleaseID) == "" {
		return nil, fmt.Errorf("workspace id, baseline release id and candidate release id are required")
	}
	if strings.TrimSpace(req.BaselineReleaseID) == strings.TrimSpace(req.CandidateReleaseID) {
		return nil, fmt.Errorf("shadow run requires two different releases")
	}
	inputs := make([]string, 0, len(req.Inputs))
	seen := map[string]struct{}{}
	totalBytes := 0
	for _, raw := range req.Inputs {
		input := strings.TrimSpace(raw)
		if input == "" || len(input) > 16*1024 {
			continue
		}
		if _, exists := seen[input]; exists {
			continue
		}
		if len(inputs) >= 100 || totalBytes+len(input) > 512*1024 {
			break
		}
		seen[input] = struct{}{}
		inputs = append(inputs, input)
		totalBytes += len(input)
	}
	if len(inputs) == 0 {
		return nil, fmt.Errorf("shadow batch requires at least one non-empty input")
	}
	environment := strings.ToLower(strings.TrimSpace(req.Environment))
	if environment == "" {
		environment = "staging"
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "cognitive-factory-shadow-batch"
	}
	samples := make([]FactoryShadowSample, 0, len(inputs))
	changed := 0
	childIDs := make([]string, 0, len(inputs))
	for index, input := range inputs {
		run, err := s.RunShadow(ctx, workspaceID, FactoryShadowRunRequest{
			BaselineReleaseID: req.BaselineReleaseID, CandidateReleaseID: req.CandidateReleaseID,
			Environment: environment, Input: input, Actor: fmt.Sprintf("%s:%d", actor, index), AgentID: req.AgentID,
		})
		if err != nil {
			return nil, fmt.Errorf("shadow batch sample %d: %w", index, err)
		}
		if len(changedDifferences(run.Differences)) > 0 {
			changed++
		}
		childIDs = append(childIDs, run.ShadowRunID)
		samples = append(samples, FactoryShadowSample{Index: index, Input: input, ShadowRunID: run.ShadowRunID, Status: run.Status, Differences: run.Differences})
	}
	seed := workspaceID + "|" + req.BaselineReleaseID + "|" + req.CandidateReleaseID + "|" + strings.Join(inputs, "\x00") + "|" + time.Now().UTC().Format(time.RFC3339Nano)
	digest := sha256.Sum256([]byte(seed))
	batchID := "shadow-batch:" + hex.EncodeToString(digest[:])[:20]
	createdAt := time.Now().UTC().Format(time.RFC3339)
	record := &FactoryShadowBatchRecord{
		BatchID: batchID, WorkspaceID: workspaceID, Environment: environment,
		BaselineReleaseID: strings.TrimSpace(req.BaselineReleaseID), CandidateReleaseID: strings.TrimSpace(req.CandidateReleaseID),
		SampleCount: len(samples), ChangedSampleCount: changed, Samples: samples,
		Evidence: []FactoryRuntimeEvidence{
			{EvidenceID: batchID + ":sample", Kind: "shadow_batch_input", Summary: fmt.Sprintf("批量影子双跑使用 %d 个样本", len(samples)), SourceRef: "runtime:" + batchID + "#inputs", Verified: true, CreatedAt: createdAt},
			{EvidenceID: batchID + ":children", Kind: "shadow_batch_runs", Summary: "批量影子双跑关联了所有只读子运行", SourceRef: "runtime:" + strings.Join(childIDs, ","), Verified: true, CreatedAt: createdAt},
		}, CreatedAt: createdAt,
	}
	encoded, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("encode shadow batch: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", batchID, "shadow_batch_manifest", string(encoded)); err != nil {
		return nil, err
	}
	return record, nil
}

func changedDifferences(items []FactoryShadowDifference) []FactoryShadowDifference {
	result := make([]FactoryShadowDifference, 0, len(items))
	for _, item := range items {
		if item.Changed {
			result = append(result, item)
		}
	}
	return result
}

func (s *FactoryRuntimeRunService) ListShadowBatches(ctx context.Context, workspaceID string) ([]FactoryShadowBatchRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	rows, err := s.workspace.ListCognitions(ctx, strings.TrimSpace(workspaceID), "runtime")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryShadowBatchRecord, 0)
	for _, row := range rows {
		if row == nil || row.Key != "shadow_batch_manifest" || !strings.HasPrefix(row.TargetID, "shadow-batch:") {
			continue
		}
		var record FactoryShadowBatchRecord
		if err := json.Unmarshal([]byte(row.Value), &record); err != nil {
			return nil, fmt.Errorf("shadow batch %s is invalid: %w", row.TargetID, err)
		}
		items = append(items, record)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}

// AssessShadowBatch evaluates a persisted batch against explicit thresholds.
// A threshold breach becomes a normal runtime feedback/build task, preserving
// the same human review and release flow as manually reported bad cases.
func (s *FactoryRuntimeRunService) AssessShadowBatch(ctx context.Context, workspaceID, batchID string, req FactoryShadowBatchAssessmentRequest) (*FactoryShadowBatchAssessment, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	batchID = strings.TrimSpace(batchID)
	if workspaceID == "" || batchID == "" {
		return nil, fmt.Errorf("workspace id and batch id are required")
	}
	if !strings.HasPrefix(batchID, "shadow-batch:") {
		return nil, fmt.Errorf("invalid shadow batch id")
	}
	assessmentID := batchID + ":assessment"
	if rows, err := s.workspace.GetCognitions(ctx, workspaceID, "runtime", assessmentID); err == nil {
		for _, row := range rows {
			if row == nil || row.Key != "shadow_batch_assessment" {
				continue
			}
			var existing FactoryShadowBatchAssessment
			if json.Unmarshal([]byte(row.Value), &existing) == nil {
				return &existing, nil
			}
		}
	}
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "runtime", batchID)
	if err != nil {
		return nil, err
	}
	var batch FactoryShadowBatchRecord
	found := false
	for _, row := range rows {
		if row == nil || row.Key != "shadow_batch_manifest" {
			continue
		}
		if err := json.Unmarshal([]byte(row.Value), &batch); err != nil {
			return nil, fmt.Errorf("shadow batch %s is invalid: %w", batchID, err)
		}
		found = true
		break
	}
	if !found {
		return nil, fmt.Errorf("shadow batch %s not found", batchID)
	}
	maxRatio := req.MaxChangedRatio
	if maxRatio <= 0 {
		maxRatio = 0.05
	}
	if maxRatio > 1 {
		return nil, fmt.Errorf("max changed ratio must be between 0 and 1")
	}
	changedRatio := 0.0
	if batch.SampleCount > 0 {
		changedRatio = float64(batch.ChangedSampleCount) / float64(batch.SampleCount)
	}
	status := "passed"
	detail := fmt.Sprintf("%d/%d 个样本变化（%.2f%%），未超过 %.2f%% 阈值", batch.ChangedSampleCount, batch.SampleCount, changedRatio*100, maxRatio*100)
	thresholdExceeded := changedRatio > maxRatio || (req.MaxChangedSamples > 0 && batch.ChangedSampleCount > req.MaxChangedSamples)
	if thresholdExceeded {
		status = "threshold_exceeded"
		detail = fmt.Sprintf("%d/%d 个样本变化（%.2f%%），超过 %.2f%% 阈值", batch.ChangedSampleCount, batch.SampleCount, changedRatio*100, maxRatio*100)
		if req.MaxChangedSamples > 0 {
			detail += fmt.Sprintf("或 %d 个样本上限", req.MaxChangedSamples)
		}
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "cognitive-factory-shadow-assessment"
	}
	assessment := &FactoryShadowBatchAssessment{
		AssessmentID: assessmentID, BatchID: batch.BatchID, WorkspaceID: workspaceID,
		CandidateReleaseID: batch.CandidateReleaseID, SampleCount: batch.SampleCount,
		ChangedSampleCount: batch.ChangedSampleCount, ChangedRatio: changedRatio,
		MaxChangedRatio: maxRatio, MaxChangedSamples: req.MaxChangedSamples,
		Status: status, Detail: detail, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if thresholdExceeded && s.feedback != nil {
		feedback, feedbackErr := s.feedback.Create(ctx, workspaceID, factory.FactoryRuntimeFeedbackRequest{
			ReleaseID: batch.CandidateReleaseID, Category: "shadow_regression",
			Detail: fmt.Sprintf("批量影子评估 %s：%s", batch.BatchID, detail), Actor: actor,
		})
		if feedbackErr != nil {
			return nil, fmt.Errorf("create shadow feedback: %w", feedbackErr)
		}
		assessment.FeedbackID = feedback.FeedbackID
	}
	encoded, err := json.Marshal(assessment)
	if err != nil {
		return nil, fmt.Errorf("encode shadow assessment: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", assessmentID, "shadow_batch_assessment", string(encoded)); err != nil {
		return nil, err
	}
	return assessment, nil
}

func compareFactoryShadowRuns(baseline, candidate *FactoryRuntimeRunRecord) []FactoryShadowDifference {
	if baseline == nil || candidate == nil {
		return []FactoryShadowDifference{{Key: "run", Changed: true, Detail: "缺少一侧运行结果"}}
	}
	result := make([]FactoryShadowDifference, 0)
	add := func(key, before, after, detail string) {
		result = append(result, FactoryShadowDifference{Key: key, Baseline: before, Candidate: after, Changed: before != after, Detail: detail})
	}
	add("journey_id", baseline.JourneyID, candidate.JourneyID, "Journey 路由")
	add("journey_state", baseline.JourneyState, candidate.JourneyState, "Journey 状态")
	add("journey_stage", baseline.JourneyStage, candidate.JourneyStage, "Journey 阶段")
	add("status", baseline.Status, candidate.Status, "运行状态")
	baseActions := make(map[string]FactoryRuntimeActionProposal, len(baseline.ActionProposals))
	for _, action := range baseline.ActionProposals {
		baseActions[action.ActionID] = action
	}
	candidateActions := make(map[string]FactoryRuntimeActionProposal, len(candidate.ActionProposals))
	for _, action := range candidate.ActionProposals {
		candidateActions[action.ActionID] = action
	}
	keys := make([]string, 0, len(baseActions)+len(candidateActions))
	seen := map[string]bool{}
	for key := range baseActions {
		keys = append(keys, key)
		seen[key] = true
	}
	for key := range candidateActions {
		if !seen[key] {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		before, after := baseActions[key], candidateActions[key]
		if _, ok := baseActions[key]; !ok {
			add("action:"+key, "", after.Status, "候选版本新增 Action")
			continue
		}
		if _, ok := candidateActions[key]; !ok {
			add("action:"+key, before.Status, "", "候选版本移除 Action")
			continue
		}
		add("action:"+key+":guard", before.GuardStatus, after.GuardStatus, "Action Guard")
		add("action:"+key+":status", before.Status, after.Status, "Action 状态")
	}
	return result
}

func (s *FactoryRuntimeRunService) GetShadowRun(ctx context.Context, workspaceID, shadowID string) (*FactoryShadowRunRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	rows, err := s.workspace.GetCognitions(ctx, strings.TrimSpace(workspaceID), "runtime", strings.TrimSpace(shadowID))
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row == nil || row.Key != "shadow_run_manifest" {
			continue
		}
		var record FactoryShadowRunRecord
		if err := json.Unmarshal([]byte(row.Value), &record); err != nil {
			return nil, fmt.Errorf("shadow run %s is invalid: %w", shadowID, err)
		}
		return &record, nil
	}
	return nil, fmt.Errorf("shadow run %s not found", shadowID)
}

func (s *FactoryRuntimeRunService) ListShadowRuns(ctx context.Context, workspaceID string) ([]FactoryShadowRunRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	rows, err := s.workspace.ListCognitions(ctx, strings.TrimSpace(workspaceID), "runtime")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryShadowRunRecord, 0)
	for _, row := range rows {
		if row == nil || row.Key != "shadow_run_manifest" || !strings.HasPrefix(row.TargetID, "shadow:") {
			continue
		}
		var record FactoryShadowRunRecord
		if err := json.Unmarshal([]byte(row.Value), &record); err != nil {
			return nil, fmt.Errorf("shadow run %s is invalid: %w", row.TargetID, err)
		}
		items = append(items, record)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}
