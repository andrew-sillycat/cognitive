package factingestion

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/foundry/pipeline"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// IngestService 管理入图草稿、已发布管线及其执行记录。
type IngestService struct {
	snapshot                      SnapshotProvider
	tasks                         IngestTaskStore
	inboxDir                      string // OBS inbox 本地目录（Phase 1；真实 OBS 待 adapter）
	pipelines                     pipeline.PipelineDefinitionStore
	versions                      pipeline.PipelineVersionStore
	sampleRuns                    pipeline.PipelineSampleRunStore
	operators                     pipeline.OperatorRegistry
	executors                     pipeline.SampleExecutorRegistry
	runtime                       pipeline.RuntimeAdapterRegistry
	runs                          pipeline.PipelineProductionRunStore
	backfills                     pipeline.PipelineBackfillStore
	artifacts                     pipeline.PipelineRowArtifactStore
	operatorAvailabilityOverrides map[string]pipeline.PipelineOperatorAvailability
	pipelineDefinitionTemplates   []pipeline.DefinitionTemplate
}

func NewIngestService(snapshot SnapshotProvider, tasks IngestTaskStore, inboxDir string) *IngestService {
	return &IngestService{
		snapshot: snapshot, tasks: tasks, inboxDir: inboxDir,
		pipelines: pipeline.NewMemPipelineDefinitionStore(), versions: pipeline.NewMemPipelineVersionStore(), sampleRuns: pipeline.NewMemPipelineSampleRunStore(),
		operators:                     pipeline.BuiltinOperatorRegistry(),
		runs:                          pipeline.NewMemPipelineProductionRunStore(),
		backfills:                     pipeline.NewMemPipelineBackfillStore(),
		operatorAvailabilityOverrides: map[string]pipeline.PipelineOperatorAvailability{},
	}
}

// --- DTO ---

// InboxFile OBS inbox 只读文件项。
type InboxFile struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Type     string `json:"type"` // 扩展名（csv/pdf/docx...）
	Size     int64  `json:"size"`
	MTime    string `json:"mtime"`
	Readable bool   `json:"readable"`
	Reason   string `json:"reason,omitempty"`
}

type InboxFilesResponse struct {
	Files []InboxFile `json:"inbox_files"`
	Total int         `json:"total"`
}

// CandidateModel 建模路径候选对象模型。
type CandidateModel struct {
	Name       string   `json:"name"`
	MappedType string   `json:"mapped_type"`
	Confidence float64  `json:"confidence"`
	Properties []string `json:"properties"`
	Relations  []string `json:"relations"`
	SourceSpan string   `json:"source_span"`
}

type ProposeModelsResponse struct {
	Candidates []CandidateModel `json:"candidate_models"`
	Degraded   bool             `json:"degraded"` // LLM 能力未就绪时 true（建模路径灰置）
	Reason     string           `json:"reason,omitempty"`
}

// IngestCreateTaskRequest 创建入图任务。
type IngestCreateTaskRequest struct {
	Name              string   `json:"name"`
	SourcePath        string   `json:"source_path"`
	Mode              string   `json:"mode"` // simple / modeling
	TargetTypes       []string `json:"target_types,omitempty"`
	TargetRelations   []string `json:"target_relations,omitempty"`
	AdoptedCandidates []string `json:"adopted_candidates,omitempty"`
	Owner             string   `json:"owner,omitempty"`
	DesignOnly        bool     `json:"design_only,omitempty"` // 兼容旧请求，创建任务总是保存为草稿
	OntologyDomain    string   `json:"ontology_domain,omitempty"`
	OntologyVersion   string   `json:"ontology_version,omitempty"`
	TenantID          string   `json:"-"`
}

// IngestRequestError 表示调用方可修正的请求错误，transport 映射为 HTTP 400。
type IngestRequestError struct{ Message string }

func (e *IngestRequestError) Error() string { return e.Message }

// --- 方法 ---

// ListInboxFiles 读 OBS inbox 目录（只读）。
func (s *IngestService) ListInboxFiles(_ context.Context) (*InboxFilesResponse, error) {
	if s.inboxDir == "" {
		return &InboxFilesResponse{Files: []InboxFile{}}, nil
	}
	entries, err := os.ReadDir(s.inboxDir)
	if err != nil {
		// 目录不可读是合法事实（inbox 未配置/不存在）→ 返回空，不报错
		return &InboxFilesResponse{Files: []InboxFile{}}, nil
	}
	files := make([]InboxFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		path := filepath.Join(s.inboxDir, e.Name())
		// DirEntry.IsDir does not follow directory symlinks. Resolve the target
		// here so linked directories and empty placeholders cannot masquerade as
		// selectable source files.
		info, ierr := os.Stat(path)
		if ierr == nil && (!info.Mode().IsRegular() || info.Size() == 0) {
			continue
		}
		f := InboxFile{
			Name:     e.Name(),
			Path:     path,
			Type:     strings.TrimPrefix(filepath.Ext(e.Name()), "."),
			Readable: ierr == nil && info.Mode().IsRegular() && info.Size() > 0,
		}
		if ierr == nil {
			f.Size = info.Size()
			f.MTime = info.ModTime().UTC().Format(time.RFC3339)
			if info.Mode().IsRegular() && info.Size() == 0 {
				f.Type = "empty"
				f.Reason = "source file is empty"
			}
		} else {
			f.Reason = "source file is not readable"
		}
		files = append(files, f)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return &InboxFilesResponse{Files: files, Total: len(files)}, nil
}

// ProposeModels 建模路径：源结构→候选对象模型。Phase 1 LLM 能力未就绪 → 降级（建模路径灰置）。
func (s *IngestService) ProposeModels(_ context.Context, sourcePath string) (*ProposeModelsResponse, error) {
	if sourcePath == "" {
		return nil, &IngestRequestError{Message: "propose-models: source_path required"}
	}
	// 本期不接 LLM「源结构→对象模型」能力 → 降级（spec 允许：建模路径灰置，简单路径不受影响）
	return &ProposeModelsResponse{
		Candidates: []CandidateModel{},
		Degraded:   true,
		Reason:     "LLM 源结构→对象模型能力 Phase 1 未就绪；建模入图路径降级，简单入图路径不受影响",
	}, nil
}

// CreateTask 只保存管线草稿，发布后由 ProductionRun 执行。
func (s *IngestService) CreateTask(ctx context.Context, req IngestCreateTaskRequest) (*IngestTask, error) {
	if req.SourcePath == "" {
		return nil, &IngestRequestError{Message: "create task: source_path required"}
	}
	if strings.TrimSpace(req.TenantID) == "" {
		return nil, &IngestRequestError{Message: "create task: organization identity required"}
	}
	mode := req.Mode
	if mode == "" {
		mode = IngestModeSimple
	}
	if len(req.TargetTypes) > 0 && len(req.TargetRelations) > 0 {
		return nil, &IngestRequestError{Message: "create task: target_types and target_relations cannot both be set"}
	}
	if len(req.TargetTypes)+len(req.TargetRelations) > pipeline.MaxDefinitionTargets {
		return nil, &IngestRequestError{Message: fmt.Sprintf("create task: at most %d ontology targets are allowed", pipeline.MaxDefinitionTargets)}
	}
	var model *schema.OntologyModel
	if s.snapshot != nil {
		model = s.snapshot.CurrentModel()
	}
	if model == nil && (len(req.TargetTypes) > 0 || len(req.TargetRelations) > 0) {
		return nil, &IngestRequestError{Message: "create task: ontology snapshot unavailable"}
	}
	if model != nil {
		if req.OntologyDomain != "" && req.OntologyDomain != model.Domain {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create task: ontology domain changed from %q to %q", req.OntologyDomain, model.Domain)}
		}
		if req.OntologyVersion != "" && req.OntologyVersion != model.Version {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create task: ontology version changed from %q to %q", req.OntologyVersion, model.Version)}
		}
		req.OntologyDomain = model.Domain
		req.OntologyVersion = model.Version
	}
	for index, ref := range req.TargetTypes {
		normalized, ok := schema.ResolveTargetRef(model, schema.TargetKindEntity, ref)
		if !ok {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create task: unknown ontology entity target %q", ref)}
		}
		req.TargetTypes[index] = normalized
	}
	for index, ref := range req.TargetRelations {
		normalized, ok := schema.ResolveTargetRef(model, schema.TargetKindRelation, ref)
		if !ok {
			return nil, &IngestRequestError{Message: fmt.Sprintf("create task: unknown ontology relation target %q", ref)}
		}
		req.TargetRelations[index] = normalized
	}
	if duplicate := duplicateIngestTarget(req.TargetTypes); duplicate != "" {
		return nil, &IngestRequestError{Message: fmt.Sprintf("create task: duplicate ontology entity target %q", duplicate)}
	}
	if duplicate := duplicateIngestTarget(req.TargetRelations); duplicate != "" {
		return nil, &IngestRequestError{Message: fmt.Sprintf("create task: duplicate ontology relation target %q", duplicate)}
	}
	sourceInfo, sourceErr := os.Stat(req.SourcePath)
	if sourceErr != nil || !sourceInfo.Mode().IsRegular() {
		return nil, &IngestRequestError{Message: "create task: source_path must be a readable regular file"}
	}
	if sourceInfo.Size() == 0 {
		return nil, &IngestRequestError{Message: "create task: source file must not be empty"}
	}
	name := req.Name
	if name == "" {
		name = filepath.Base(req.SourcePath)
	}
	t := &IngestTask{
		TenantID:          strings.TrimSpace(req.TenantID),
		Name:              name,
		SourcePath:        req.SourcePath,
		Mode:              mode,
		Status:            IngestStatusDraft,
		CurrentStep:       "S0",
		TargetTypes:       req.TargetTypes,
		TargetRelations:   req.TargetRelations,
		AdoptedCandidates: req.AdoptedCandidates,
		Owner:             req.Owner,
		OntologyDomain:    req.OntologyDomain,
		OntologyVersion:   req.OntologyVersion,
		Steps:             initialSteps(),
	}
	if err := s.tasks.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func duplicateIngestTarget(items []string) string {
	seen := map[string]bool{}
	for _, item := range items {
		if seen[item] {
			return item
		}
		seen[item] = true
	}
	return ""
}

// ListTasks / GetTask / GetRecognition / GetMappingPreview

func (s *IngestService) ListTasks(ctx context.Context, tenantID string) ([]*IngestTask, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, &IngestRequestError{Message: "list tasks: organization identity required"}
	}
	tasks, err := s.tasks.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].CreatedAt > tasks[j].CreatedAt })
	return tasks, nil
}

// RequireTaskTenant 是所有 task 子资源的统一授权门。Transport 在路由到详情、
// Pipeline、Run、Commit 前调用，Runtime Source 仍会再做一次深层校验。
func (s *IngestService) RequireTaskTenant(ctx context.Context, taskID, tenantID string) (*IngestTask, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, &IngestRequestError{Message: "organization identity required"}
	}
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil || task.TenantID != tenantID {
		return nil, fmt.Errorf("ingest task %q not found", taskID)
	}
	return task, nil
}

func (s *IngestService) GetTask(ctx context.Context, id string) (*IngestTask, error) {
	t, _ := s.tasks.Get(ctx, id)
	if t == nil {
		return nil, fmt.Errorf("ingest task %q not found", id)
	}
	return t, nil
}

func (s *IngestService) GetRecognition(ctx context.Context, id string) ([]IngestEntity, error) {
	t, err := s.GetTask(ctx, id)
	if err != nil {
		return nil, err
	}
	return t.Recognition, nil
}

func (s *IngestService) GetMappingPreview(ctx context.Context, id string) (*IngestMapping, error) {
	t, err := s.GetTask(ctx, id)
	if err != nil {
		return nil, err
	}
	return &t.Mapping, nil
}

func initialSteps() []IngestStep {
	defs := []struct{ step, label string }{
		{"S0", "目标范围"}, {"S1", "解析"}, {"S2", "结构抽取"},
		{"S3", "实体/关系识别"}, {"S4", "映射预览"}, {"S5", "确认入图"},
	}
	steps := make([]IngestStep, len(defs))
	for i, d := range defs {
		state := IngestStepPending
		if d.step == "S0" {
			state = IngestStepDone // S0 目标范围在创建时已定
		}
		steps[i] = IngestStep{Step: d.step, Label: d.label, State: state}
	}
	return steps
}
