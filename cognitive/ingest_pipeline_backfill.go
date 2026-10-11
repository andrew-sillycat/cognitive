package cognitive

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/ontology/schema"
)

const (
	PipelineBackfillPlanning       = "planning"
	PipelineBackfillPipelineDesign = "pipeline_design"
	PipelineBackfillReady          = "ready"
	PipelineBackfillRunning        = "running"
	PipelineBackfillAwaitingReview = "awaiting_review"
	PipelineBackfillCompleted      = "completed"
	PipelineBackfillFailed         = "failed"
	PipelineBackfillCancelled      = "cancelled"

	PipelineBackfillFailureHalt     = "halt"
	PipelineBackfillFailureContinue = "continue"

	maxPipelineBackfillItems = 240
)

var pipelineBackfillPeriodCode = regexp.MustCompile(`^\d{4}-(?:M(?:0[1-9]|1[0-2])(?:-YTD)?|Q[1-4]|Y)$`)

type PipelineBackfillSourceInput struct {
	PeriodCode string `json:"period_code"`
	SourcePath string `json:"source_path"`
}

type CreatePipelineBackfillRequest struct {
	Name            string                        `json:"name"`
	Sources         []PipelineBackfillSourceInput `json:"sources"`
	TargetTypes     []string                      `json:"target_types,omitempty"`
	TargetRelations []string                      `json:"target_relations,omitempty"`
	OntologyDomain  string                        `json:"ontology_domain,omitempty"`
	OntologyVersion string                        `json:"ontology_version,omitempty"`
	FailurePolicy   string                        `json:"failure_policy,omitempty"`
}

type PipelineBackfillPolicy struct {
	Ordering         string `json:"ordering"`
	MaxInFlight      int    `json:"max_in_flight"`
	ReviewMode       string `json:"review_mode"`
	FailurePolicy    string `json:"failure_policy"`
	ResumeCheckpoint bool   `json:"resume_from_checkpoint"`
}

type PipelineBackfillItem struct {
	ID                   string `json:"id"`
	Sequence             int    `json:"sequence"`
	PeriodCode           string `json:"period_code"`
	SourcePath           string `json:"source_path"`
	TaskID               string `json:"task_id,omitempty"`
	Revision             int    `json:"revision,omitempty"`
	RunID                string `json:"run_id,omitempty"`
	State                string `json:"state"`
	NextAction           string `json:"next_action,omitempty"`
	Failure              string `json:"failure,omitempty"`
	DesignSourceItemID   string `json:"design_source_item_id,omitempty"`
	DesignSourceRevision int    `json:"design_source_revision,omitempty"`
	DesignSourceDigest   string `json:"design_source_digest,omitempty"`
	DesignReusedBy       string `json:"design_reused_by,omitempty"`
	DesignReusedAt       string `json:"design_reused_at,omitempty"`
	UpdatedAt            string `json:"updated_at"`
}

type ReusePipelineBackfillDesignRequest struct {
	SourceItemID   string `json:"source_item_id"`
	SourceRevision int    `json:"source_revision,omitempty"`
}

type PipelineBackfillDesignReuseResult struct {
	Backfill       *PipelineBackfill `json:"backfill"`
	SourceItemID   string            `json:"source_item_id"`
	SourceRevision int               `json:"source_revision"`
	TargetItemID   string            `json:"target_item_id"`
	TargetRevision int               `json:"target_revision"`
}

type PipelineBackfill struct {
	ID              string                 `json:"id"`
	TenantID        string                 `json:"tenant_id"`
	Name            string                 `json:"name"`
	Status          string                 `json:"status"`
	NextAction      string                 `json:"next_action,omitempty"`
	Revision        int                    `json:"revision"`
	OntologyDomain  string                 `json:"ontology_domain"`
	OntologyVersion string                 `json:"ontology_version"`
	TargetTypes     []string               `json:"target_types,omitempty"`
	TargetRelations []string               `json:"target_relations,omitempty"`
	Policy          PipelineBackfillPolicy `json:"policy"`
	Items           []PipelineBackfillItem `json:"items"`
	CreatedBy       string                 `json:"created_by"`
	CreatedAt       string                 `json:"created_at"`
	UpdatedAt       string                 `json:"updated_at"`
}

type PipelineBackfillStore interface {
	CreatePipelineBackfill(ctx context.Context, backfill PipelineBackfill) error
	GetPipelineBackfill(ctx context.Context, id string) (*PipelineBackfill, error)
	ListPipelineBackfills(ctx context.Context, tenantID string) ([]PipelineBackfill, error)
	SavePipelineBackfillIfRevision(ctx context.Context, backfill PipelineBackfill, expectedRevision int) (bool, error)
}

type MemPipelineBackfillStore struct {
	mu   sync.RWMutex
	data map[string]PipelineBackfill
}

func NewMemPipelineBackfillStore() *MemPipelineBackfillStore {
	return &MemPipelineBackfillStore{data: map[string]PipelineBackfill{}}
}

func (s *MemPipelineBackfillStore) CreatePipelineBackfill(_ context.Context, backfill PipelineBackfill) error {
	clone, err := clonePipelineBackfill(backfill)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[backfill.ID]; exists {
		return fmt.Errorf("pipeline backfill already exists: %s", backfill.ID)
	}
	s.data[backfill.ID] = clone
	return nil
}

func (s *MemPipelineBackfillStore) GetPipelineBackfill(_ context.Context, id string) (*PipelineBackfill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	backfill, exists := s.data[id]
	if !exists {
		return nil, nil
	}
	clone, err := clonePipelineBackfill(backfill)
	return &clone, err
}

func (s *MemPipelineBackfillStore) ListPipelineBackfills(_ context.Context, tenantID string) ([]PipelineBackfill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]PipelineBackfill, 0)
	for _, backfill := range s.data {
		if backfill.TenantID != tenantID {
			continue
		}
		clone, err := clonePipelineBackfill(backfill)
		if err != nil {
			return nil, err
		}
		items = append(items, clone)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}

func (s *MemPipelineBackfillStore) SavePipelineBackfillIfRevision(_ context.Context, backfill PipelineBackfill, expectedRevision int) (bool, error) {
	clone, err := clonePipelineBackfill(backfill)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data[backfill.ID]
	if !exists || current.Revision != expectedRevision {
		return false, nil
	}
	s.data[backfill.ID] = clone
	return true, nil
}

func clonePipelineBackfill(backfill PipelineBackfill) (PipelineBackfill, error) {
	raw, err := json.Marshal(backfill)
	if err != nil {
		return PipelineBackfill{}, err
	}
	var clone PipelineBackfill
	if err := json.Unmarshal(raw, &clone); err != nil {
		return PipelineBackfill{}, err
	}
	return clone, nil
}

func (s *IngestService) WithPipelineBackfillStore(store PipelineBackfillStore) *IngestService {
	if store != nil {
		s.backfills = store
	}
	return s
}

func (s *IngestService) CreatePipelineBackfill(ctx context.Context, request CreatePipelineBackfillRequest, actor, tenantID string) (*PipelineBackfill, error) {
	tenantID = strings.TrimSpace(tenantID)
	actor = strings.TrimSpace(actor)
	if tenantID == "" || actor == "" {
		return nil, &IngestRequestError{Message: "create backfill: organization and user identity are required"}
	}
	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" {
		return nil, &IngestRequestError{Message: "create backfill: name required"}
	}
	if len(request.Sources) == 0 || len(request.Sources) > maxPipelineBackfillItems {
		return nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: sources must contain between 1 and %d items", maxPipelineBackfillItems)}
	}
	request.FailurePolicy = strings.TrimSpace(request.FailurePolicy)
	if request.FailurePolicy == "" {
		request.FailurePolicy = PipelineBackfillFailureHalt
	}
	if request.FailurePolicy != PipelineBackfillFailureHalt && request.FailurePolicy != PipelineBackfillFailureContinue {
		return nil, &IngestRequestError{Message: "create backfill: failure_policy must be halt or continue"}
	}
	model := s.currentPipelineOntology()
	if model == nil {
		return nil, &IngestRequestError{Message: "create backfill: ontology snapshot unavailable"}
	}
	if request.OntologyDomain != "" && request.OntologyDomain != model.Domain {
		return nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: ontology domain changed from %q to %q", request.OntologyDomain, model.Domain)}
	}
	if request.OntologyVersion != "" && request.OntologyVersion != model.Version {
		return nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: ontology version changed from %q to %q", request.OntologyVersion, model.Version)}
	}
	targetTypes, targetRelations, err := normalizePipelineBackfillTargets(model, request.TargetTypes, request.TargetRelations)
	if err != nil {
		return nil, err
	}

	sources := append([]PipelineBackfillSourceInput(nil), request.Sources...)
	seenPeriods := map[string]bool{}
	seenPaths := map[string]bool{}
	for index := range sources {
		sources[index].PeriodCode = strings.ToUpper(strings.TrimSpace(sources[index].PeriodCode))
		sources[index].SourcePath = strings.TrimSpace(sources[index].SourcePath)
		if !pipelineBackfillPeriodCode.MatchString(sources[index].PeriodCode) {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: invalid period_code %q", sources[index].PeriodCode)}
		}
		absolute, pathErr := filepath.Abs(sources[index].SourcePath)
		if pathErr != nil {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: resolve source_path: %v", pathErr)}
		}
		info, statErr := os.Stat(absolute)
		if statErr != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: source must be a readable non-empty file: %s", sources[index].SourcePath)}
		}
		sources[index].SourcePath = absolute
		if seenPeriods[sources[index].PeriodCode] {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: duplicate period_code %q", sources[index].PeriodCode)}
		}
		if seenPaths[absolute] {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: duplicate source_path %q", absolute)}
		}
		seenPeriods[sources[index].PeriodCode] = true
		seenPaths[absolute] = true
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].PeriodCode < sources[j].PeriodCode })

	id, err := newPipelineBackfillID()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	backfill := PipelineBackfill{
		ID: id, TenantID: tenantID, Name: request.Name, Status: PipelineBackfillPlanning, Revision: 1,
		OntologyDomain: model.Domain, OntologyVersion: model.Version,
		TargetTypes: targetTypes, TargetRelations: targetRelations,
		Policy: PipelineBackfillPolicy{
			Ordering: "period_ascending", MaxInFlight: 1, ReviewMode: "per_period",
			FailurePolicy: request.FailurePolicy, ResumeCheckpoint: true,
		},
		Items: make([]PipelineBackfillItem, len(sources)), CreatedBy: actor, CreatedAt: now, UpdatedAt: now,
	}
	for index, source := range sources {
		backfill.Items[index] = PipelineBackfillItem{
			ID: fmt.Sprintf("period-%03d", index+1), Sequence: index + 1,
			PeriodCode: source.PeriodCode, SourcePath: source.SourcePath,
			State: PipelineBackfillPlanning, UpdatedAt: now,
		}
	}
	if err := s.backfills.CreatePipelineBackfill(ctx, backfill); err != nil {
		return nil, err
	}

	for index := range backfill.Items {
		item := &backfill.Items[index]
		task, createErr := s.CreateTask(ctx, IngestCreateTaskRequest{
			Name: request.Name + " · " + item.PeriodCode, SourcePath: item.SourcePath,
			Mode: IngestModeSimple, TargetTypes: append([]string(nil), targetTypes...),
			TargetRelations: append([]string(nil), targetRelations...), Owner: actor, DesignOnly: true,
			OntologyDomain: model.Domain, OntologyVersion: model.Version, TenantID: tenantID,
		})
		if createErr == nil {
			item.TaskID = task.ID
			_, createErr = s.GetPipelineDefinition(ctx, task.ID)
		}
		item.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
		if createErr != nil {
			item.State = PipelineBackfillFailed
			item.Failure = createErr.Error()
			backfill.Status = PipelineBackfillFailed
			backfill.NextAction = "repair_source_or_scope"
		} else {
			item.State = PipelineBackfillPipelineDesign
			item.NextAction = "sample_and_publish"
		}
		expected := backfill.Revision
		backfill.Revision++
		backfill.UpdatedAt = item.UpdatedAt
		updated, saveErr := s.backfills.SavePipelineBackfillIfRevision(ctx, backfill, expected)
		if saveErr != nil || !updated {
			if saveErr == nil {
				saveErr = fmt.Errorf("pipeline backfill revision conflict")
			}
			return nil, saveErr
		}
		if createErr != nil && backfill.Policy.FailurePolicy == PipelineBackfillFailureHalt {
			break
		}
	}
	return s.GetPipelineBackfill(ctx, backfill.ID, tenantID)
}

func (s *IngestService) GetPipelineBackfill(ctx context.Context, id, tenantID string) (*PipelineBackfill, error) {
	backfill, err := s.backfills.GetPipelineBackfill(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if backfill == nil || backfill.TenantID != strings.TrimSpace(tenantID) {
		return nil, fmt.Errorf("pipeline backfill %q not found", id)
	}
	return s.projectPipelineBackfill(ctx, backfill)
}

func (s *IngestService) ListPipelineBackfills(ctx context.Context, tenantID string) ([]PipelineBackfill, error) {
	items, err := s.backfills.ListPipelineBackfills(ctx, strings.TrimSpace(tenantID))
	if err != nil {
		return nil, err
	}
	result := make([]PipelineBackfill, 0, len(items))
	for index := range items {
		projected, projectErr := s.projectPipelineBackfill(ctx, &items[index])
		if projectErr != nil {
			return nil, projectErr
		}
		result = append(result, *projected)
	}
	return result, nil
}

func (s *IngestService) AdvancePipelineBackfill(ctx context.Context, id, actor, tenantID string) (*PipelineBackfill, error) {
	backfill, err := s.backfills.GetPipelineBackfill(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if backfill == nil || backfill.TenantID != strings.TrimSpace(tenantID) {
		return nil, fmt.Errorf("pipeline backfill %q not found", id)
	}
	if backfill.Status == PipelineBackfillCancelled {
		return nil, &IngestRequestError{Message: "advance backfill: batch is cancelled"}
	}
	projected, err := s.projectPipelineBackfill(ctx, backfill)
	if err != nil {
		return nil, err
	}
	if projected.Status == PipelineBackfillRunning || projected.Status == PipelineBackfillAwaitingReview || projected.Status == PipelineBackfillCompleted {
		return projected, nil
	}
	for index := range projected.Items {
		item := &projected.Items[index]
		switch item.State {
		case PipelineBackfillCompleted:
			continue
		case PipelineBackfillFailed:
			if projected.Policy.FailurePolicy == PipelineBackfillFailureContinue {
				continue
			}
			projected.Status = PipelineBackfillFailed
			projected.NextAction = "retry_failed_period"
			return projected, nil
		case PipelineBackfillPipelineDesign:
			projected.Status = PipelineBackfillPipelineDesign
			projected.NextAction = "sample_and_publish"
			return projected, nil
		case PipelineBackfillReady:
			return s.startPipelineBackfillItem(ctx, backfill, item.ID, actor, tenantID)
		default:
			return projected, nil
		}
	}
	return projected, nil
}

func (s *IngestService) RetryPipelineBackfillItem(ctx context.Context, id, itemID, actor, tenantID string) (*PipelineBackfill, error) {
	backfill, err := s.backfills.GetPipelineBackfill(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if backfill == nil || backfill.TenantID != strings.TrimSpace(tenantID) {
		return nil, fmt.Errorf("pipeline backfill %q not found", id)
	}
	projected, err := s.projectPipelineBackfill(ctx, backfill)
	if err != nil {
		return nil, err
	}
	for index := range projected.Items {
		if projected.Items[index].ID != itemID {
			continue
		}
		if projected.Items[index].State != PipelineBackfillFailed {
			return nil, &IngestRequestError{Message: "retry backfill item: item is not failed"}
		}
		return s.startPipelineBackfillItem(ctx, backfill, itemID, actor, tenantID)
	}
	return nil, fmt.Errorf("pipeline backfill item %q not found", itemID)
}

func (s *IngestService) CancelPipelineBackfill(ctx context.Context, id, tenantID string) (*PipelineBackfill, error) {
	backfill, err := s.backfills.GetPipelineBackfill(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if backfill == nil || backfill.TenantID != strings.TrimSpace(tenantID) {
		return nil, fmt.Errorf("pipeline backfill %q not found", id)
	}
	projected, err := s.projectPipelineBackfill(ctx, backfill)
	if err != nil {
		return nil, err
	}
	if projected.Status == PipelineBackfillRunning || projected.Status == PipelineBackfillAwaitingReview {
		return nil, &IngestRequestError{Message: "cancel backfill: active period must finish or be rejected first"}
	}
	expected := backfill.Revision
	backfill.Status = PipelineBackfillCancelled
	backfill.NextAction = "none"
	backfill.Revision++
	backfill.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	updated, err := s.backfills.SavePipelineBackfillIfRevision(ctx, *backfill, expected)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, fmt.Errorf("pipeline backfill revision conflict")
	}
	return s.GetPipelineBackfill(ctx, id, tenantID)
}

// ReusePipelineBackfillDesign copies one immutable, published period design into
// another period's draft. It deliberately does not copy sample runs, versions,
// production runs, reviews, or write grants. The target period therefore still
// has to pass its own sample-and-publish gate against its own source artifact.
func (s *IngestService) ReusePipelineBackfillDesign(ctx context.Context, id, targetItemID string, request ReusePipelineBackfillDesignRequest, actor, tenantID string) (*PipelineBackfillDesignReuseResult, error) {
	id = strings.TrimSpace(id)
	targetItemID = strings.TrimSpace(targetItemID)
	request.SourceItemID = strings.TrimSpace(request.SourceItemID)
	actor = strings.TrimSpace(actor)
	tenantID = strings.TrimSpace(tenantID)
	if actor == "" || tenantID == "" {
		return nil, &IngestRequestError{Message: "reuse backfill design: organization and user identity are required"}
	}
	if request.SourceItemID == "" || targetItemID == "" || request.SourceItemID == targetItemID {
		return nil, &IngestRequestError{Message: "reuse backfill design: different source_item_id and target item are required"}
	}

	persisted, err := s.backfills.GetPipelineBackfill(ctx, id)
	if err != nil {
		return nil, err
	}
	if persisted == nil || persisted.TenantID != tenantID {
		return nil, fmt.Errorf("pipeline backfill %q not found", id)
	}
	projected, err := s.projectPipelineBackfill(ctx, persisted)
	if err != nil {
		return nil, err
	}
	if projected.Status == PipelineBackfillCancelled {
		return nil, &IngestRequestError{Message: "reuse backfill design: batch is cancelled"}
	}

	var sourceItem, targetItem *PipelineBackfillItem
	for index := range projected.Items {
		item := &projected.Items[index]
		switch item.ID {
		case request.SourceItemID:
			sourceItem = item
		case targetItemID:
			targetItem = item
		}
	}
	if sourceItem == nil || targetItem == nil {
		return nil, &IngestRequestError{Message: "reuse backfill design: source or target period is not part of this batch"}
	}
	if sourceItem.TaskID == "" || targetItem.TaskID == "" {
		return nil, &IngestRequestError{Message: "reuse backfill design: source and target tasks must be materialized"}
	}
	if targetItem.State != PipelineBackfillPipelineDesign {
		return nil, &IngestRequestError{Message: "reuse backfill design: target period must still be in pipeline_design"}
	}
	targetVersions, err := s.versions.ListVersions(ctx, targetItem.TaskID)
	if err != nil {
		return nil, err
	}
	if len(targetVersions) > 0 {
		return nil, &IngestRequestError{Message: "reuse backfill design: target period already has a published version"}
	}
	targetRuns, err := s.runs.ListProductionRuns(ctx, targetItem.TaskID)
	if err != nil {
		return nil, err
	}
	if len(targetRuns) > 0 {
		return nil, &IngestRequestError{Message: "reuse backfill design: target period already has production history"}
	}

	sourceVersions, err := s.versions.ListVersions(ctx, sourceItem.TaskID)
	if err != nil {
		return nil, err
	}
	if len(sourceVersions) == 0 {
		return nil, &IngestRequestError{Message: "reuse backfill design: source period must have a published version"}
	}
	sourceVersion := &sourceVersions[0]
	if request.SourceRevision > 0 {
		sourceVersion = nil
		for index := range sourceVersions {
			if sourceVersions[index].Revision == request.SourceRevision {
				sourceVersion = &sourceVersions[index]
				break
			}
		}
		if sourceVersion == nil {
			return nil, &IngestRequestError{Message: fmt.Sprintf("reuse backfill design: source revision %d is not published", request.SourceRevision)}
		}
	}

	targetDefinition, err := s.GetPipelineDefinition(ctx, targetItem.TaskID)
	if err != nil {
		return nil, err
	}
	definition, err := clonePipelineDefinition(sourceVersion.Definition)
	if err != nil {
		return nil, err
	}
	definition.Metadata.ID = "pipeline://ingest/" + targetItem.TaskID
	definition.Metadata.Name = strings.TrimSuffix(targetDefinition.Metadata.Name, " · 构建管线") + " · 构建管线"
	definition.Metadata.Status = "draft"
	definition.Metadata.DerivedFrom = sourceVersion.ID
	rebindPipelineBackfillResourceRefs(&definition, sourceItem.TaskID, targetItem.TaskID)
	targetTask, err := s.GetTask(ctx, targetItem.TaskID)
	if err != nil {
		return nil, err
	}
	if err := validatePipelineTaskDefinitionTargets(targetTask, definition); err != nil {
		return nil, err
	}
	preflight := pipeline.ValidateDefinition(definition, s.pipelineOperatorRegistry(), s.currentPipelineOntology())
	if !preflight.Valid {
		return nil, &IngestRequestError{Message: "reuse backfill design: copied definition is invalid for the target period: " + summarizePipelineValidation(preflight)}
	}
	saved, err := s.SavePipelineDefinition(ctx, targetItem.TaskID, definition, targetDefinition.Metadata.Revision)
	if err != nil {
		return nil, err
	}
	if !saved.Validation.Valid {
		return nil, &IngestRequestError{Message: "reuse backfill design: copied definition is invalid for the target period: " + summarizePipelineValidation(saved.Validation)}
	}

	reusedAt := time.Now().UTC().Format(time.RFC3339Nano)
	if err := s.recordPipelineBackfillDesignReuse(ctx, id, targetItemID, request.SourceItemID, sourceVersion.Revision, sourceVersion.Digest, actor, reusedAt, tenantID); err != nil {
		return nil, err
	}
	backfill, err := s.GetPipelineBackfill(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	return &PipelineBackfillDesignReuseResult{
		Backfill: backfill, SourceItemID: request.SourceItemID, SourceRevision: sourceVersion.Revision,
		TargetItemID: targetItemID, TargetRevision: saved.Definition.Metadata.Revision,
	}, nil
}

func rebindPipelineBackfillResourceRefs(definition *pipeline.Definition, sourceTaskID, targetTaskID string) {
	if definition == nil {
		return
	}
	sourceRef := "resource://ingest-file/" + sourceTaskID
	targetRef := "resource://ingest-file/" + targetTaskID
	for index := range definition.Spec.Nodes {
		definition.Spec.Nodes[index].Config = rebindPipelineBackfillConfig(definition.Spec.Nodes[index].Config, sourceRef, targetRef)
	}
}

func rebindPipelineBackfillConfig(config map[string]any, sourceRef, targetRef string) map[string]any {
	if config == nil {
		return nil
	}
	rebound := make(map[string]any, len(config))
	for key, value := range config {
		rebound[key] = rebindPipelineBackfillValue(value, sourceRef, targetRef)
	}
	return rebound
}

func rebindPipelineBackfillValue(value any, sourceRef, targetRef string) any {
	switch typed := value.(type) {
	case string:
		return strings.ReplaceAll(typed, sourceRef, targetRef)
	case map[string]any:
		return rebindPipelineBackfillConfig(typed, sourceRef, targetRef)
	case []any:
		result := make([]any, len(typed))
		for index := range typed {
			result[index] = rebindPipelineBackfillValue(typed[index], sourceRef, targetRef)
		}
		return result
	default:
		return value
	}
}

func (s *IngestService) recordPipelineBackfillDesignReuse(ctx context.Context, id, targetItemID, sourceItemID string, sourceRevision int, sourceDigest, actor, reusedAt, tenantID string) error {
	for attempt := 0; attempt < 5; attempt++ {
		current, err := s.backfills.GetPipelineBackfill(ctx, id)
		if err != nil {
			return err
		}
		if current == nil || current.TenantID != tenantID {
			return fmt.Errorf("pipeline backfill %q not found", id)
		}
		found := false
		for index := range current.Items {
			if current.Items[index].ID != targetItemID {
				continue
			}
			found = true
			current.Items[index].DesignSourceItemID = sourceItemID
			current.Items[index].DesignSourceRevision = sourceRevision
			current.Items[index].DesignSourceDigest = sourceDigest
			current.Items[index].DesignReusedBy = actor
			current.Items[index].DesignReusedAt = reusedAt
			current.Items[index].UpdatedAt = reusedAt
			break
		}
		if !found {
			return fmt.Errorf("pipeline backfill item %q not found", targetItemID)
		}
		expected := current.Revision
		current.Revision++
		current.UpdatedAt = reusedAt
		updated, err := s.backfills.SavePipelineBackfillIfRevision(ctx, *current, expected)
		if err != nil {
			return err
		}
		if updated {
			return nil
		}
	}
	return fmt.Errorf("pipeline backfill revision conflict")
}

func (s *IngestService) startPipelineBackfillItem(ctx context.Context, persisted *PipelineBackfill, itemID, actor, tenantID string) (*PipelineBackfill, error) {
	projected, err := s.projectPipelineBackfill(ctx, persisted)
	if err != nil {
		return nil, err
	}
	itemIndex := -1
	for index := range projected.Items {
		if projected.Items[index].ID == itemID {
			itemIndex = index
			break
		}
	}
	if itemIndex < 0 {
		return nil, fmt.Errorf("pipeline backfill item %q not found", itemID)
	}
	item := projected.Items[itemIndex]
	if item.Revision <= 0 || item.TaskID == "" {
		return nil, &IngestRequestError{Message: "start backfill item: pipeline must be sampled and published first"}
	}
	for index := 0; index < itemIndex; index++ {
		if projected.Items[index].State != PipelineBackfillCompleted && !(projected.Policy.FailurePolicy == PipelineBackfillFailureContinue && projected.Items[index].State == PipelineBackfillFailed) {
			return nil, &IngestRequestError{Message: "start backfill item: earlier period has not reached a terminal state"}
		}
	}

	expected := persisted.Revision
	claimed := *persisted
	claimed.Revision++
	claimed.Status = PipelineBackfillRunning
	claimed.NextAction = "wait_for_period_run"
	claimed.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	for index := range claimed.Items {
		if claimed.Items[index].ID == itemID {
			claimed.Items[index].State = "starting"
			claimed.Items[index].NextAction = "wait"
			claimed.Items[index].Failure = ""
			claimed.Items[index].UpdatedAt = claimed.UpdatedAt
		}
	}
	updated, err := s.backfills.SavePipelineBackfillIfRevision(ctx, claimed, expected)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, fmt.Errorf("pipeline backfill revision conflict")
	}

	run, startErr := s.StartPipelineProductionRun(ctx, item.TaskID, StartPipelineProductionRunRequest{Revision: item.Revision}, actor, tenantID)
	current, loadErr := s.backfills.GetPipelineBackfill(ctx, persisted.ID)
	if loadErr != nil || current == nil {
		if loadErr == nil {
			loadErr = fmt.Errorf("pipeline backfill disappeared after run start")
		}
		return nil, loadErr
	}
	expected = current.Revision
	current.Revision++
	current.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	for index := range current.Items {
		if current.Items[index].ID != itemID {
			continue
		}
		current.Items[index].UpdatedAt = current.UpdatedAt
		if startErr != nil {
			current.Items[index].State = PipelineBackfillFailed
			current.Items[index].NextAction = "retry"
			current.Items[index].Failure = startErr.Error()
			current.Status = PipelineBackfillFailed
			current.NextAction = "retry_failed_period"
		} else {
			current.Items[index].RunID = run.ID
			current.Items[index].Revision = run.Revision
			current.Items[index].State = PipelineBackfillRunning
			current.Items[index].NextAction = "wait"
			current.Status = PipelineBackfillRunning
			current.NextAction = "wait_for_period_run"
		}
	}
	updated, saveErr := s.backfills.SavePipelineBackfillIfRevision(ctx, *current, expected)
	if saveErr != nil || !updated {
		if saveErr == nil {
			saveErr = fmt.Errorf("pipeline backfill revision conflict")
		}
		return nil, saveErr
	}
	if startErr != nil {
		return s.GetPipelineBackfill(ctx, persisted.ID, tenantID)
	}
	return s.GetPipelineBackfill(ctx, persisted.ID, tenantID)
}

func (s *IngestService) projectPipelineBackfill(ctx context.Context, stored *PipelineBackfill) (*PipelineBackfill, error) {
	projected, err := clonePipelineBackfill(*stored)
	if err != nil {
		return nil, err
	}
	if projected.Status == PipelineBackfillCancelled {
		return &projected, nil
	}
	for index := range projected.Items {
		item := &projected.Items[index]
		if item.TaskID == "" || item.State == PipelineBackfillFailed && item.RunID == "" {
			continue
		}
		if item.State == "starting" && item.RunID == "" {
			item.NextAction = "wait"
			continue
		}
		versions, versionErr := s.versions.ListVersions(ctx, item.TaskID)
		if versionErr != nil {
			return nil, versionErr
		}
		if len(versions) == 0 {
			item.State = PipelineBackfillPipelineDesign
			item.NextAction = "sample_and_publish"
			continue
		}
		item.Revision = versions[0].Revision
		runs, runErr := s.runs.ListProductionRuns(ctx, item.TaskID)
		if runErr != nil {
			return nil, runErr
		}
		if len(runs) == 0 {
			item.State = PipelineBackfillReady
			item.NextAction = "start"
			continue
		}
		latest := runs[0]
		item.RunID = latest.ID
		switch latest.Status {
		case pipeline.ProductionRunPending, pipeline.ProductionRunRunning:
			item.State = PipelineBackfillRunning
			item.NextAction = "wait"
		case pipeline.ProductionRunAwaitingWriteGrant:
			item.State = PipelineBackfillAwaitingReview
			item.NextAction = "review_and_approve"
		case pipeline.ProductionRunSucceeded:
			item.State = PipelineBackfillCompleted
			item.NextAction = "done"
		case pipeline.ProductionRunFailed:
			item.State = PipelineBackfillFailed
			item.NextAction = "retry"
			if len(latest.Result.Issues) > 0 {
				item.Failure = latest.Result.Issues[0]
			}
		}
	}
	projected.Status, projected.NextAction = summarizePipelineBackfill(projected)
	return &projected, nil
}

func summarizePipelineBackfill(backfill PipelineBackfill) (string, string) {
	completed := 0
	for _, item := range backfill.Items {
		switch item.State {
		case PipelineBackfillCompleted:
			completed++
			continue
		case PipelineBackfillFailed:
			if backfill.Policy.FailurePolicy == PipelineBackfillFailureContinue {
				continue
			}
			return PipelineBackfillFailed, "retry_failed_period"
		case PipelineBackfillRunning, "starting":
			return PipelineBackfillRunning, "wait_for_period_run"
		case PipelineBackfillAwaitingReview:
			return PipelineBackfillAwaitingReview, "review_and_approve_period"
		case PipelineBackfillReady:
			return PipelineBackfillReady, "start_next_period"
		case PipelineBackfillPipelineDesign, PipelineBackfillPlanning:
			return PipelineBackfillPipelineDesign, "sample_and_publish"
		default:
			return PipelineBackfillPlanning, "inspect_periods"
		}
	}
	if completed == len(backfill.Items) {
		return PipelineBackfillCompleted, "none"
	}
	return PipelineBackfillPlanning, "inspect_periods"
}

func normalizePipelineBackfillTargets(model *schema.OntologyModel, entityRefs, relationRefs []string) ([]string, []string, error) {
	if len(entityRefs) > 0 && len(relationRefs) > 0 {
		return nil, nil, &IngestRequestError{Message: "create backfill: target_types and target_relations cannot both be set"}
	}
	if len(entityRefs)+len(relationRefs) == 0 || len(entityRefs)+len(relationRefs) > pipeline.MaxDefinitionTargets {
		return nil, nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: between 1 and %d ontology targets are required", pipeline.MaxDefinitionTargets)}
	}
	types := append([]string(nil), entityRefs...)
	relations := append([]string(nil), relationRefs...)
	for index, ref := range types {
		normalized, ok := schema.ResolveTargetRef(model, schema.TargetKindEntity, ref)
		if !ok {
			return nil, nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: unknown ontology entity target %q", ref)}
		}
		types[index] = normalized
	}
	for index, ref := range relations {
		normalized, ok := schema.ResolveTargetRef(model, schema.TargetKindRelation, ref)
		if !ok {
			return nil, nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: unknown ontology relation target %q", ref)}
		}
		relations[index] = normalized
	}
	if duplicate := duplicateIngestTarget(types); duplicate != "" {
		return nil, nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: duplicate ontology entity target %q", duplicate)}
	}
	if duplicate := duplicateIngestTarget(relations); duplicate != "" {
		return nil, nil, &IngestRequestError{Message: fmt.Sprintf("create backfill: duplicate ontology relation target %q", duplicate)}
	}
	return types, relations, nil
}

func newPipelineBackfillID() (string, error) {
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("generate pipeline backfill id: %w", err)
	}
	return "backfill-" + hex.EncodeToString(random), nil
}
