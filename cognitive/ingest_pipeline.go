package cognitive

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/ontology/schema"
)

// PipelineDefinitionStore 保存可变草稿；发布版持久化会在 PipelineVersion 仓中独立实现。
type PipelineDefinitionStore interface {
	Get(ctx context.Context, taskID string) (*pipeline.Definition, error)
	Save(ctx context.Context, taskID string, definition pipeline.Definition) error
	SaveIfRevision(ctx context.Context, taskID string, definition pipeline.Definition, expectedRevision int) (bool, error)
}

type MemPipelineDefinitionStore struct {
	mu   sync.RWMutex
	data map[string]pipeline.Definition
}

type PipelineVersion struct {
	ID          string                 `json:"id"`
	TaskID      string                 `json:"task_id"`
	Revision    int                    `json:"revision"`
	Definition  pipeline.Definition    `json:"definition"`
	Plan        pipeline.ExecutionPlan `json:"plan"`
	Digest      string                 `json:"digest"`
	PublishedAt string                 `json:"published_at"`
	PublishedBy string                 `json:"published_by,omitempty"`
}

type PipelineVersionStore interface {
	GetVersion(ctx context.Context, taskID string, revision int) (*PipelineVersion, error)
	ListVersions(ctx context.Context, taskID string) ([]PipelineVersion, error)
	CreateVersion(ctx context.Context, version PipelineVersion) error
}

type MemPipelineVersionStore struct {
	mu   sync.RWMutex
	data map[string]map[int]PipelineVersion
}

func NewMemPipelineVersionStore() *MemPipelineVersionStore {
	return &MemPipelineVersionStore{data: make(map[string]map[int]PipelineVersion)}
}

func (s *MemPipelineVersionStore) GetVersion(_ context.Context, taskID string, revision int) (*PipelineVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	version, ok := s.data[taskID][revision]
	if !ok {
		return nil, nil
	}
	clone, err := clonePipelineVersion(version)
	return &clone, err
}

func (s *MemPipelineVersionStore) ListVersions(_ context.Context, taskID string) ([]PipelineVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	versions := make([]PipelineVersion, 0, len(s.data[taskID]))
	for _, version := range s.data[taskID] {
		clone, err := clonePipelineVersion(version)
		if err != nil {
			return nil, err
		}
		versions = append(versions, clone)
	}
	sortPipelineVersions(versions)
	return versions, nil
}

func (s *MemPipelineVersionStore) CreateVersion(_ context.Context, version PipelineVersion) error {
	clone, err := clonePipelineVersion(version)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data[version.TaskID] == nil {
		s.data[version.TaskID] = make(map[int]PipelineVersion)
	}
	if _, exists := s.data[version.TaskID][version.Revision]; exists {
		return fmt.Errorf("pipeline version already exists: task=%s revision=%d", version.TaskID, version.Revision)
	}
	s.data[version.TaskID][version.Revision] = clone
	return nil
}

func NewMemPipelineDefinitionStore() *MemPipelineDefinitionStore {
	return &MemPipelineDefinitionStore{data: make(map[string]pipeline.Definition)}
}

func (s *MemPipelineDefinitionStore) Get(_ context.Context, taskID string) (*pipeline.Definition, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	definition, ok := s.data[taskID]
	if !ok {
		return nil, nil
	}
	clone, err := clonePipelineDefinition(definition)
	return &clone, err
}

func (s *MemPipelineDefinitionStore) Save(_ context.Context, taskID string, definition pipeline.Definition) error {
	clone, err := clonePipelineDefinition(definition)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[taskID] = clone
	return nil
}

func (s *MemPipelineDefinitionStore) SaveIfRevision(_ context.Context, taskID string, definition pipeline.Definition, expectedRevision int) (bool, error) {
	clone, err := clonePipelineDefinition(definition)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.data[taskID]
	if !ok || current.Metadata.Revision != expectedRevision {
		return false, nil
	}
	s.data[taskID] = clone
	return true, nil
}

type PipelineSaveResult struct {
	Definition pipeline.Definition       `json:"definition"`
	Validation pipeline.ValidationResult `json:"validation"`
}

type PipelinePublishResult struct {
	Definition pipeline.Definition       `json:"definition"`
	Validation pipeline.ValidationResult `json:"validation"`
	Version    *PipelineVersion          `json:"version,omitempty"`
}

type PipelineRunSummary struct {
	ID          string `json:"id"`
	StartedAt   string `json:"started_at"`
	Status      string `json:"status"`
	Description string `json:"description"`
	DurationMS  int64  `json:"duration_ms"`
}

func (s *IngestService) ListPipelineOperators() []pipeline.OperatorDescriptor {
	return s.pipelineOperatorRegistry().List()
}

func (s *IngestService) WithPipelineDefinitionTemplates(templates []pipeline.DefinitionTemplate) *IngestService {
	s.pipelineDefinitionTemplates = append([]pipeline.DefinitionTemplate(nil), templates...)
	return s
}

type PipelineOperatorAvailability struct {
	State            string `json:"state"` // ready | conditional | unavailable
	RuntimeAvailable bool   `json:"runtime_available"`
	SampleAvailable  bool   `json:"sample_available"`
	Note             string `json:"note,omitempty"`
}

// WithPipelineOperatorAvailability records deployment facts that cannot be
// inferred from the generic runtime registry alone. For example the document
// parse adapter is always registered for TXT/DOCX, while PDF readiness depends
// on whether a concrete MinerU command provider was successfully assembled.
func (s *IngestService) WithPipelineOperatorAvailability(ref string, availability PipelineOperatorAvailability) *IngestService {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return s
	}
	if s.operatorAvailabilityOverrides == nil {
		s.operatorAvailabilityOverrides = map[string]PipelineOperatorAvailability{}
	}
	s.operatorAvailabilityOverrides[ref] = availability
	return s
}

// PipelineOperatorAvailabilities 把“Registry 有契约”和“当前环境能执行”分开。
// 设计器据此不会把未装配的 API/MCP/模型能力伪装成可运行算子。
func (s *IngestService) PipelineOperatorAvailabilities() map[string]PipelineOperatorAvailability {
	result := map[string]PipelineOperatorAvailability{}
	for _, descriptor := range s.ListPipelineOperators() {
		availability := PipelineOperatorAvailability{State: "unavailable"}
		if s.runtime != nil {
			_, availability.RuntimeAvailable = s.runtime.ResolveRuntimeAdapter(descriptor.Implementation)
		}
		availability.SampleAvailable = pipelineBuiltinSampleAvailable(descriptor.Ref)
		if !availability.SampleAvailable && s.executors != nil {
			_, availability.SampleAvailable = s.executors.ResolveSampleExecutor(descriptor.Implementation)
		}
		if availability.RuntimeAvailable {
			availability.State = "ready"
		}
		switch descriptor.Ref {
		case "document.parse@1":
			if availability.RuntimeAvailable {
				availability.State = "conditional"
				availability.Note = "TXT、Markdown、DOCX 内置；PDF/PPTX 需要解析 Provider"
			}
		case "document.ocr@1":
			if availability.RuntimeAvailable {
				availability.State = "conditional"
				availability.Note = "原生文本自动跳过；扫描页需要 OCR Provider"
			}
		case "document.extract@1":
			if !availability.RuntimeAvailable {
				availability.Note = "需要显式启用获准的 Schema-bound 文档抽取器"
			}
		case "source.table@1":
			if !availability.RuntimeAvailable {
				availability.Note = "当前环境未装配数据库读取 Adapter"
			}
		default:
			if !availability.RuntimeAvailable {
				availability.Note = "当前运行环境未注册该 implementation"
			}
		}
		if override, ok := s.operatorAvailabilityOverrides[descriptor.Ref]; ok {
			availability = override
		}
		result[descriptor.Ref] = availability
	}
	return result
}

func pipelineBuiltinSampleAvailable(ref string) bool {
	switch ref {
	case "source.table@1", "source.file@1", "source.document@1",
		"transform.select@1", "transform.filter@1", "transform.aggregate@1", "transform.join@1", "transform.dedup@1",
		"knowledge.identity@1", "knowledge.entity-map@1", "knowledge.relation-map@1",
		"quality.gate@1", "sink.graph-upsert@1", "sink.quarantine@1":
		return true
	default:
		return false
	}
}

// WithPipelineOperatorRegistry 注入当前进程锁定的算子 Registry 快照。扩展算子必须
// 先经过声明加载与契约校验；Definition 保存、校验、试跑和发布始终使用同一快照。
func (s *IngestService) WithPipelineOperatorRegistry(registry pipeline.OperatorRegistry) *IngestService {
	if registry != nil {
		s.operators = registry
	}
	return s
}

func (s *IngestService) pipelineOperatorRegistry() pipeline.OperatorRegistry {
	if s.operators == nil {
		return pipeline.BuiltinOperatorRegistry()
	}
	return s.operators
}

// WithPipelineDefinitionStore 注入持久化草稿仓；nil 时保持构造器的内存实现。
func (s *IngestService) WithPipelineDefinitionStore(store PipelineDefinitionStore) *IngestService {
	if store != nil {
		s.pipelines = store
	}
	return s
}

func (s *IngestService) WithPipelineVersionStore(store PipelineVersionStore) *IngestService {
	if store != nil {
		s.versions = store
	}
	return s
}

// GetPipelineDefinition 返回任务的可编辑定义。首次打开时由已知 source/target 生成一个
// 可删除、可改线、可改配置的起点，不把该起点当成不可变执行拓扑。
func (s *IngestService) GetPipelineDefinition(ctx context.Context, taskID string) (*pipeline.Definition, error) {
	if current, err := s.pipelines.Get(ctx, taskID); err != nil || current != nil {
		return current, err
	}
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	modelDomain := task.OntologyDomain
	modelVersion := task.OntologyVersion
	if s.snapshot != nil && s.snapshot.CurrentModel() != nil {
		if modelDomain == "" {
			modelDomain = s.snapshot.CurrentModel().Domain
		}
		if modelVersion == "" {
			modelVersion = s.snapshot.CurrentModel().Version
		}
	}
	definition, err := s.pipelineDefinitionForTask(task, modelDomain, modelVersion)
	if err != nil {
		return nil, err
	}
	if err := s.pipelines.Save(ctx, taskID, definition); err != nil {
		return nil, err
	}
	return &definition, nil
}

func (s *IngestService) pipelineDefinitionForTask(task *IngestTask, modelDomain, modelVersion string) (pipeline.Definition, error) {
	profile := "structured"
	mediaType := strings.TrimPrefix(strings.ToLower(filepath.Ext(task.SourcePath)), ".")
	if isDocumentPipelineFormat(mediaType) {
		profile = "document"
	}
	if mediaType == "txt" || mediaType == "md" {
		mediaType = "text"
	}
	targets := pipelineTargetsForTask(task, modelDomain, modelVersion)
	if template, ok := pipeline.MatchDefinitionTemplate(s.pipelineDefinitionTemplates, profile, targets); ok {
		definition, err := pipeline.InstantiateDefinitionTemplate(*template, pipeline.DefinitionTemplateContext{
			TaskID: task.ID, TaskName: task.Name, Domain: modelDomain, ModelVersion: modelVersion, MediaType: mediaType,
		})
		if err != nil {
			return pipeline.Definition{}, fmt.Errorf("instantiate solution pipeline template %s: %w", template.ID, err)
		}
		validation := pipeline.ValidateDefinition(definition, s.pipelineOperatorRegistry(), s.currentPipelineOntology())
		if !validation.Valid {
			return pipeline.Definition{}, fmt.Errorf("solution pipeline template %s is invalid: %s", template.ID, summarizePipelineValidation(validation))
		}
		return definition, nil
	}
	return defaultPipelineDefinition(task, modelDomain, modelVersion), nil
}

func summarizePipelineValidation(validation pipeline.ValidationResult) string {
	messages := make([]string, 0, len(validation.Issues))
	for _, issue := range validation.Issues {
		messages = append(messages, issue.Path+": "+issue.Message)
	}
	return strings.Join(messages, "; ")
}

// SavePipelineDefinition 使用 baseRevision 做乐观锁。草稿可以不完整，但保存后立即返回
// 当前本体快照上的验证结果，前端据此禁用试跑/发布。
func (s *IngestService) SavePipelineDefinition(ctx context.Context, taskID string, definition pipeline.Definition, baseRevision int) (*PipelineSaveResult, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	current, err := s.GetPipelineDefinition(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if baseRevision != current.Metadata.Revision {
		return nil, fmt.Errorf("pipeline revision conflict: expected %d, current %d", baseRevision, current.Metadata.Revision)
	}
	definition.APIVersion = pipeline.DefinitionAPIVersion
	definition.Kind = pipeline.DefinitionKind
	definition.Metadata.ID = "pipeline://ingest/" + taskID
	definition.Metadata.Revision = current.Metadata.Revision + 1
	definition.Metadata.Status = "draft"
	if strings.TrimSpace(definition.Metadata.Name) == "" {
		definition.Metadata.Name = current.Metadata.Name
	}
	if err := validatePipelineTaskDefinitionTargets(task, definition); err != nil {
		return nil, err
	}
	validation := pipeline.ValidateDefinition(definition, s.pipelineOperatorRegistry(), s.currentPipelineOntology())
	saved, err := s.pipelines.SaveIfRevision(ctx, taskID, definition, baseRevision)
	if err != nil {
		return nil, err
	}
	if !saved {
		latest, latestErr := s.pipelines.Get(ctx, taskID)
		if latestErr != nil {
			return nil, latestErr
		}
		latestRevision := 0
		if latest != nil {
			latestRevision = latest.Metadata.Revision
		}
		return nil, fmt.Errorf("pipeline revision conflict: expected %d, current %d", baseRevision, latestRevision)
	}
	return &PipelineSaveResult{Definition: definition, Validation: validation}, nil
}

func (s *IngestService) ValidatePipelineDefinition(_ context.Context, definition pipeline.Definition) pipeline.ValidationResult {
	return pipeline.ValidateDefinition(definition, s.pipelineOperatorRegistry(), s.currentPipelineOntology())
}

// PublishPipelineDefinition 把当前已验证 revision 固化为不可变版本。发布不会启动生产
// Run；运行必须显式选择这个版本，避免“保存即执行”。
func (s *IngestService) PublishPipelineDefinition(ctx context.Context, taskID string, revision int, publishedBy string) (*PipelinePublishResult, error) {
	definition, err := s.GetPipelineDefinition(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if definition.Metadata.Revision != revision {
		return nil, fmt.Errorf("pipeline revision conflict: expected %d, current %d", revision, definition.Metadata.Revision)
	}
	plan, validation := pipeline.CompileDefinition(*definition, s.pipelineOperatorRegistry(), s.currentPipelineOntology())
	result := &PipelinePublishResult{Definition: *definition, Validation: validation}
	if !validation.Valid || plan == nil {
		return result, nil
	}
	if existing, err := s.versions.GetVersion(ctx, taskID, revision); err != nil {
		return nil, err
	} else if existing != nil {
		result.Version = existing
		result.Definition = existing.Definition
		return result, nil
	}
	sampleRuns, err := s.sampleRuns.ListSampleRuns(ctx, taskID)
	if err != nil {
		return nil, err
	}
	hasSuccessfulSample := false
	for _, run := range sampleRuns {
		if run.Revision == revision && run.Result.Status == "success" {
			hasSuccessfulSample = true
			break
		}
	}
	if !hasSuccessfulSample {
		result.Validation.Valid = false
		result.Validation.Issues = append(result.Validation.Issues, pipeline.ValidationIssue{
			Code: "publish.sample_run_required", Severity: "error", Path: "metadata.revision",
			Message: "当前 revision 必须先完成一次成功的样本试跑",
		})
		return result, nil
	}
	publishedDefinition, err := clonePipelineDefinition(*definition)
	if err != nil {
		return nil, err
	}
	publishedDefinition.Metadata.Status = "published"
	digest, err := pipelineDefinitionDigest(publishedDefinition)
	if err != nil {
		return nil, err
	}
	version := PipelineVersion{
		ID:          fmt.Sprintf("pipeline://ingest/%s/versions/%d", taskID, revision),
		TaskID:      taskID,
		Revision:    revision,
		Definition:  publishedDefinition,
		Plan:        *plan,
		Digest:      digest,
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
		PublishedBy: strings.TrimSpace(publishedBy),
	}
	if err := s.versions.CreateVersion(ctx, version); err != nil {
		return nil, err
	}
	// 只有草稿仍是被发布 revision 时才把当前头标成 published；并发产生的新草稿不会被覆盖。
	if updated, updateErr := s.pipelines.SaveIfRevision(ctx, taskID, publishedDefinition, revision); updateErr != nil {
		return nil, updateErr
	} else if updated {
		result.Definition = publishedDefinition
	}
	result.Version = &version
	return result, nil
}

func (s *IngestService) ListPipelineVersions(ctx context.Context, taskID string) ([]PipelineVersion, error) {
	return s.versions.ListVersions(ctx, taskID)
}

func (s *IngestService) currentPipelineOntology() *schema.OntologyModel {
	if s.snapshot == nil {
		return nil
	}
	return s.snapshot.CurrentModel()
}

// ListPipelineRuns 把现有 IngestTask 运行态投影成设计器的运行记录，不另造演示批次。
func (s *IngestService) ListPipelineRuns(ctx context.Context, taskID string) ([]PipelineRunSummary, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	status := "running"
	switch task.Status {
	case IngestStatusCompleted:
		status = "success"
	case IngestStatusFailed:
		status = "failed"
	}
	return []PipelineRunSummary{{
		ID:          task.ID,
		StartedAt:   task.CreatedAt,
		Status:      status,
		Description: fmt.Sprintf("%s · %s", task.CurrentStep, task.Status),
	}}, nil
}

func defaultPipelineDefinition(task *IngestTask, modelDomain, modelVersion string) pipeline.Definition {
	targets := pipelineTargetsForTask(task, modelDomain, modelVersion)
	primary := pipeline.OntologyTarget{Kind: schema.TargetKindEntity, Domain: modelDomain, ModelVersion: modelVersion}
	if len(targets) > 0 {
		primary = targets[0]
		targets = append([]pipeline.OntologyTarget(nil), targets...)
	} else {
		targets = []pipeline.OntologyTarget{primary}
	}
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(task.SourcePath)), ".")
	if isDocumentPipelineFormat(format) {
		return defaultDocumentPipelineDefinition(task, targets)
	}
	supportedFormats := map[string]bool{"csv": true, "xlsx": true, "jsonl": true, "parquet": true}
	if !supportedFormats[format] {
		format = "auto"
	}
	nodes := []pipeline.DefinitionNode{
		{ID: "source", OperatorRef: "source.file@1", Position: pipeline.NodePosition{X: 90, Y: 80}, Config: map[string]any{"resource_ref": "resource://ingest-file/" + task.ID, "format": format}},
	}
	edges := []pipeline.DefinitionEdge{}
	for index, target := range targets {
		mappingID := "mapping"
		if len(targets) > 1 {
			mappingID = "mapping-" + pipelineTargetNodeSuffix(target)
		}
		mappingRef := "knowledge.entity-map@1"
		mappingConfig := map[string]any{"target_schema_ref": target.Kind + "://" + target.Ref, "field_map": ""}
		if target.Kind == schema.TargetKindRelation {
			mappingRef = "knowledge.relation-map@1"
			mappingConfig = map[string]any{"target_schema_ref": target.Kind + "://" + target.Ref, "source_identity": "", "target_identity": ""}
		}
		nodes = append(nodes, pipeline.DefinitionNode{ID: mappingID, OperatorRef: mappingRef, Position: pipeline.NodePosition{X: 135 + float64(index%4)*175, Y: 220 + float64(index/4)*85}, Config: mappingConfig})
		edges = append(edges,
			pipeline.DefinitionEdge{ID: "edge-source-" + mappingID, From: pipeline.EdgeEndpoint{Node: "source", Port: "records"}, To: pipeline.EdgeEndpoint{Node: mappingID, Port: "records"}},
			pipeline.DefinitionEdge{ID: "edge-" + mappingID + "-quality", From: pipeline.EdgeEndpoint{Node: mappingID, Port: "candidates"}, To: pipeline.EdgeEndpoint{Node: "quality", Port: "candidates"}},
		)
	}
	nodes = append(nodes,
		pipeline.DefinitionNode{ID: "quality", OperatorRef: "quality.gate@1", Position: pipeline.NodePosition{X: 815, Y: 220}, Config: map[string]any{"policy_ref": "policy://knowledge-ingest/default@1"}},
		pipeline.DefinitionNode{ID: "upsert", OperatorRef: "sink.graph-upsert@1", Position: pipeline.NodePosition{X: 815, Y: 360}, Config: map[string]any{"write_mode": "upsert", "human_confirm": true}},
		pipeline.DefinitionNode{ID: "quarantine", OperatorRef: "sink.quarantine@1", Position: pipeline.NodePosition{X: 815, Y: 475}, Config: map[string]any{"queue_ref": "queue://knowledge-engineering/review"}},
	)
	edges = append(edges,
		pipeline.DefinitionEdge{ID: "edge-quality-upsert", From: pipeline.EdgeEndpoint{Node: "quality", Port: "accepted"}, To: pipeline.EdgeEndpoint{Node: "upsert", Port: "accepted"}},
		pipeline.DefinitionEdge{ID: "edge-quality-quarantine", From: pipeline.EdgeEndpoint{Node: "quality", Port: "issues"}, To: pipeline.EdgeEndpoint{Node: "quarantine", Port: "issues"}},
	)
	return pipeline.Definition{
		APIVersion: pipeline.DefinitionAPIVersion,
		Kind:       pipeline.DefinitionKind,
		Metadata: pipeline.DefinitionMetadata{
			ID:       "pipeline://ingest/" + task.ID,
			Name:     task.Name + " · 构建管线",
			Revision: 1,
			Status:   "draft",
		},
		Spec: pipeline.DefinitionSpec{
			Profile: "structured",
			Target:  primary,
			Targets: targets,
			Nodes:   nodes,
			Edges:   edges,
		},
	}
}

func validatePipelineTaskTargets(task *IngestTask, targets []pipeline.OntologyTarget) error {
	if task == nil {
		return fmt.Errorf("pipeline task target is unavailable")
	}
	expected := pipelineTargetsForTask(task, task.OntologyDomain, task.OntologyVersion)
	if len(expected) > 0 {
		actualSet := map[string]bool{}
		for _, target := range targets {
			actualSet[target.Kind+"://"+strings.TrimPrefix(target.Ref, target.Kind+"://")] = true
		}
		if len(actualSet) != len(expected) {
			return &IngestRequestError{Message: "pipeline target scope does not match the task target scope"}
		}
		for _, target := range expected {
			if !actualSet[target.Kind+"://"+target.Ref] {
				return &IngestRequestError{Message: fmt.Sprintf("pipeline target %s://%s is outside task scope", target.Kind, target.Ref)}
			}
		}
	}
	for _, target := range targets {
		if task.OntologyDomain != "" && target.Domain != task.OntologyDomain {
			return &IngestRequestError{Message: fmt.Sprintf("pipeline ontology domain %q does not match task snapshot %q", target.Domain, task.OntologyDomain)}
		}
		if task.OntologyVersion != "" && target.ModelVersion != task.OntologyVersion {
			return &IngestRequestError{Message: fmt.Sprintf("pipeline ontology version %q does not match task snapshot %q", target.ModelVersion, task.OntologyVersion)}
		}
	}
	return nil
}

func validatePipelineTaskDefinitionTargets(task *IngestTask, definition pipeline.Definition) error {
	targets := pipeline.BusinessDefinitionTargets(definition)
	if len(targets) > 0 {
		primary := definition.Spec.Target
		primaryRef := strings.TrimPrefix(primary.Ref, primary.Kind+"://")
		firstRef := strings.TrimPrefix(targets[0].Ref, targets[0].Kind+"://")
		if primary.Kind != targets[0].Kind || primaryRef != firstRef {
			return &IngestRequestError{Message: "pipeline primary target does not match the locked task target scope"}
		}
	}
	return validatePipelineTaskTargets(task, targets)
}

func defaultDocumentPipelineDefinition(task *IngestTask, targets []pipeline.OntologyTarget) pipeline.Definition {
	mediaType := strings.TrimPrefix(strings.ToLower(filepath.Ext(task.SourcePath)), ".")
	if mediaType == "txt" || mediaType == "md" {
		mediaType = "text"
	}
	primary := targets[0]
	nodes := []pipeline.DefinitionNode{
		{ID: "document-source", OperatorRef: "source.document@1", Position: pipeline.NodePosition{X: 75, Y: 80}, Config: map[string]any{"resource_ref": "resource://ingest-file/" + task.ID, "media_type": mediaType}},
		{ID: "document-parse", OperatorRef: "document.parse@1", Position: pipeline.NodePosition{X: 250, Y: 80}, Config: map[string]any{"parser": "auto", "preserve_tables": true}},
		{ID: "document-ocr", OperatorRef: "document.ocr@1", Position: pipeline.NodePosition{X: 425, Y: 80}, Config: map[string]any{"engine": "auto", "languages": "zh-CN,en", "only_if_needed": true}},
		{ID: "document-layout", OperatorRef: "document.layout@1", Position: pipeline.NodePosition{X: 600, Y: 80}, Config: map[string]any{"strategy": "layout-first"}},
		{ID: "document-chunk", OperatorRef: "document.chunk@1", Position: pipeline.NodePosition{X: 775, Y: 80}, Config: map[string]any{"strategy": "section-aware", "max_tokens": 800}},
	}
	edges := []pipeline.DefinitionEdge{
		{ID: "edge-source-parse", From: pipeline.EdgeEndpoint{Node: "document-source", Port: "document"}, To: pipeline.EdgeEndpoint{Node: "document-parse", Port: "document"}},
		{ID: "edge-parse-ocr", From: pipeline.EdgeEndpoint{Node: "document-parse", Port: "artifact"}, To: pipeline.EdgeEndpoint{Node: "document-ocr", Port: "artifact"}},
		{ID: "edge-ocr-layout", From: pipeline.EdgeEndpoint{Node: "document-ocr", Port: "artifact"}, To: pipeline.EdgeEndpoint{Node: "document-layout", Port: "artifact"}},
		{ID: "edge-layout-chunk", From: pipeline.EdgeEndpoint{Node: "document-layout", Port: "artifact"}, To: pipeline.EdgeEndpoint{Node: "document-chunk", Port: "artifact"}},
	}
	for index, target := range targets {
		extractID := "document-extract"
		if len(targets) > 1 {
			extractID = "document-extract-" + pipelineTargetNodeSuffix(target)
		}
		profile := "evidence-first"
		if target.Ref == "indicator-fact" || target.Ref == "industry-performance" {
			profile = "table-first"
		}
		nodes = append(nodes, pipeline.DefinitionNode{ID: extractID, OperatorRef: "document.extract@1", Position: pipeline.NodePosition{X: 135 + float64(index%4)*175, Y: 220 + float64(index/4)*85}, Config: map[string]any{"target_schema_ref": target.Kind + "://" + target.Ref, "extract_profile": profile, "min_confidence": 0.65}})
		edges = append(edges,
			pipeline.DefinitionEdge{ID: "edge-chunk-" + extractID, From: pipeline.EdgeEndpoint{Node: "document-chunk", Port: "chunks"}, To: pipeline.EdgeEndpoint{Node: extractID, Port: "chunks"}},
			pipeline.DefinitionEdge{ID: "edge-" + extractID + "-quality", From: pipeline.EdgeEndpoint{Node: extractID, Port: "candidates"}, To: pipeline.EdgeEndpoint{Node: "quality", Port: "candidates"}},
		)
	}
	nodes = append(nodes,
		pipeline.DefinitionNode{ID: "quality", OperatorRef: "quality.gate@1", Position: pipeline.NodePosition{X: 815, Y: 220}, Config: map[string]any{"policy_ref": "policy://knowledge-ingest/document-evidence@1"}},
		pipeline.DefinitionNode{ID: "upsert", OperatorRef: "sink.graph-upsert@1", Position: pipeline.NodePosition{X: 815, Y: 360}, Config: map[string]any{"write_mode": "upsert", "human_confirm": true}},
		pipeline.DefinitionNode{ID: "quarantine", OperatorRef: "sink.quarantine@1", Position: pipeline.NodePosition{X: 815, Y: 475}, Config: map[string]any{"queue_ref": "queue://knowledge-engineering/document-review"}},
	)
	edges = append(edges,
		pipeline.DefinitionEdge{ID: "edge-quality-upsert", From: pipeline.EdgeEndpoint{Node: "quality", Port: "accepted"}, To: pipeline.EdgeEndpoint{Node: "upsert", Port: "accepted"}},
		pipeline.DefinitionEdge{ID: "edge-quality-quarantine", From: pipeline.EdgeEndpoint{Node: "quality", Port: "issues"}, To: pipeline.EdgeEndpoint{Node: "quarantine", Port: "issues"}},
	)
	return pipeline.Definition{
		APIVersion: pipeline.DefinitionAPIVersion,
		Kind:       pipeline.DefinitionKind,
		Metadata: pipeline.DefinitionMetadata{
			ID: "pipeline://ingest/" + task.ID, Name: task.Name + " · 文档知识管线", Revision: 1, Status: "draft",
		},
		Spec: pipeline.DefinitionSpec{
			Profile: "document",
			Target:  primary,
			Targets: targets,
			Nodes:   nodes,
			Edges:   edges,
		},
	}
}

func pipelineTargetsForTask(task *IngestTask, domain, version string) []pipeline.OntologyTarget {
	if task == nil {
		return nil
	}
	targets := make([]pipeline.OntologyTarget, 0, len(task.TargetTypes)+len(task.TargetRelations))
	for _, ref := range task.TargetTypes {
		targets = append(targets, pipeline.OntologyTarget{Kind: schema.TargetKindEntity, Ref: ref, Domain: domain, ModelVersion: version})
	}
	for _, ref := range task.TargetRelations {
		targets = append(targets, pipeline.OntologyTarget{Kind: schema.TargetKindRelation, Ref: ref, Domain: domain, ModelVersion: version})
	}
	return targets
}

func pipelineTargetNodeSuffix(target pipeline.OntologyTarget) string {
	value := strings.ToLower(target.Kind + "-" + target.Ref)
	value = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return '-'
	}, value)
	return strings.Trim(value, "-")
}

func isDocumentPipelineFormat(format string) bool {
	switch format {
	case "pdf", "doc", "docx", "ppt", "pptx", "txt", "md":
		return true
	default:
		return false
	}
}

func clonePipelineDefinition(definition pipeline.Definition) (pipeline.Definition, error) {
	data, err := json.Marshal(definition)
	if err != nil {
		return pipeline.Definition{}, err
	}
	var clone pipeline.Definition
	if err := json.Unmarshal(data, &clone); err != nil {
		return pipeline.Definition{}, err
	}
	return clone, nil
}

func clonePipelineVersion(version PipelineVersion) (PipelineVersion, error) {
	data, err := json.Marshal(version)
	if err != nil {
		return PipelineVersion{}, err
	}
	var clone PipelineVersion
	if err := json.Unmarshal(data, &clone); err != nil {
		return PipelineVersion{}, err
	}
	return clone, nil
}

func pipelineDefinitionDigest(definition pipeline.Definition) (string, error) {
	data, err := json.Marshal(definition)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(data)), nil
}

func sortPipelineVersions(versions []PipelineVersion) {
	sort.Slice(versions, func(i, j int) bool { return versions[i].Revision > versions[j].Revision })
}
