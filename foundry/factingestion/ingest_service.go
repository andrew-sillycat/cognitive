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
	"dintal.io/ontology/schema"
)

// --- T-023 知识入图 IngestService ---
//
// FDE 把 OBS 文件变成 L1 图事实。受元模型规约：内容只能映射到 active 本体已声明的
// 对象/关系；范围外进候审区（不写），不自动建类型、不裸写；每条事实回链来源。
// S0-S5 流水线：S0 目标范围 → S1 解析 → S2 结构抽取 → S3 识别(命中/候审分流) →
// S4 三态映射预览 → S5 确认入图(经写闸 + provenance + batch)。

// IngestService 知识入图服务。
type IngestService struct {
	snapshot                      SnapshotProvider
	tasks                         IngestTaskStore
	proposals                     CognitionProposalStore // modeling 模式产 ChangeProposal
	inboxDir                      string                 // OBS inbox 本地目录（Phase 1；真实 OBS 待 adapter）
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

func NewIngestService(snapshot SnapshotProvider, tasks IngestTaskStore, proposals CognitionProposalStore, inboxDir string) *IngestService {
	return &IngestService{
		snapshot: snapshot, tasks: tasks, proposals: proposals, inboxDir: inboxDir,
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
	DesignOnly        bool     `json:"design_only,omitempty"` // 仅创建任务与 Definition，不抢跑旧 S1-S4 流程
	OntologyDomain    string   `json:"ontology_domain,omitempty"`
	OntologyVersion   string   `json:"ontology_version,omitempty"`
	TenantID          string   `json:"-"`
}

// IngestRequestError 表示调用方可修正的请求错误，transport 映射为 HTTP 400。
type IngestRequestError struct{ Message string }

func (e *IngestRequestError) Error() string { return e.Message }

type CommitRequest struct {
	ConfirmedHits  []string `json:"confirmed_hits"`  // 确认入图的实体 name
	MergeConflicts []string `json:"merge_conflicts"` // 确认合并的冲突项
}

type CommitResponse struct {
	BatchID  string       `json:"batch_id"`
	Ingested IngestCounts `json:"ingested"`
}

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

// CreateTask 创建入图任务。普通任务异步推进旧 S1-S4 兼容流程；Pipeline
// 设计入口使用 design_only，只创建可持久化任务与 Definition 上下文，待版本发布后
// 再由 ProductionRun 执行，避免用户尚未完成编排就抢跑数据处理。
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
	status := IngestStatusParsing
	currentStep := "S1"
	if req.DesignOnly {
		status = IngestStatusDraft
		currentStep = "S0"
	}
	t := &IngestTask{
		TenantID:          strings.TrimSpace(req.TenantID),
		Name:              name,
		SourcePath:        req.SourcePath,
		Mode:              mode,
		Status:            status,
		CurrentStep:       currentStep,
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
	if !req.DesignOnly {
		// 兼容旧直接入图入口：异步跑流水线（前端轮询 GetTask）。用独立 context，不随请求取消。
		go s.runPipeline(context.Background(), t.ID)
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

// runPipeline 跑 S1-S4（推进到待确认入图；S5 由 Commit 触发）。
func (s *IngestService) runPipeline(ctx context.Context, taskID string) {
	t, _ := s.tasks.Get(ctx, taskID)
	if t == nil {
		return
	}

	// S1 解析（deterministic）
	s.advance(ctx, t, "S1", IngestStatusParsing, 20)
	content, rerr := os.ReadFile(t.SourcePath)
	if rerr != nil {
		s.fail(ctx, t, "S1", "源文件不可读: "+rerr.Error())
		return
	}

	// S2 结构抽取（deterministic）
	s.advance(ctx, t, "S2", IngestStatusExtracting, 40)

	// S3 实体/关系识别（命中/候审分流 —— 元模型即法）
	s.advance(ctx, t, "S3", IngestStatusRecognizing, 60)
	entities := s.recognize(content, t)
	t.Recognition = entities

	// S4 三态映射预览（deterministic 投影，不写库）
	s.advance(ctx, t, "S4", IngestStatusMappingPreview, 80)
	t.Mapping = triageMapping(entities)

	// 推进到待确认入图（S5 等人工 Commit）
	t.Status = IngestStatusAwaitingCommit
	t.CurrentStep = "S5"
	t.Progress = 90
	setStepState(t, "S3", IngestStepDone)
	setStepState(t, "S4", IngestStepDone)
	setStepState(t, "S5", IngestStepRunning)
	_ = s.tasks.Save(ctx, t)
}

// recognize S3：从内容识别实体，按 active 本体 + 目标范围判定 triage（元模型即法）。
// Phase 1 用确定性占位识别（按 CSV 行/文本行），LLM 识别待接 dsl2skill。
func (s *IngestService) recognize(content []byte, t *IngestTask) []IngestEntity {
	model := s.snapshot.CurrentModel()
	// 目标范围：S0 选定的 target_types；空则全 active 类型
	allowed := map[string]bool{}
	if model != nil {
		if len(t.TargetTypes) > 0 {
			for _, tp := range t.TargetTypes {
				allowed[tp] = true
			}
		} else {
			for et := range model.EntityTypes {
				allowed[et] = true
			}
		}
	}

	// 占位识别：按行抽取候选（真实 NER+LLM 待接）。每行尝试映射到目标类型。
	lines := strings.Split(string(content), "\n")
	out := make([]IngestEntity, 0)
	limit := 20
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || i >= limit {
			continue
		}
		mappedType := guessType(line, allowed)
		triage := IngestTriageReview // 默认候审（范围外/无匹配 → 不写）
		if mappedType != "" {
			triage = IngestTriageHit // 命中 active 已声明类型 → 可入图
		}
		out = append(out, IngestEntity{
			Name:       firstN(line, 40),
			MappedType: mappedType,
			Excerpt:    firstN(line, 80),
			Confidence: 0.6,
			Source:     fmt.Sprintf("%s:L%d", t.SourcePath, i+1), // provenance 回链
			Triage:     triage,
		})
	}
	return out
}

// Commit S5：只写 confirmed_hits（命中且人工确认）；候审/冲突不写；产 batch_id + provenance。
func (s *IngestService) Commit(ctx context.Context, taskID string, req CommitRequest) (*CommitResponse, error) {
	t, _ := s.tasks.Get(ctx, taskID)
	if t == nil {
		return nil, fmt.Errorf("ingest task %q not found", taskID)
	}
	if t.Status != IngestStatusAwaitingCommit {
		return nil, fmt.Errorf("ingest task %q not awaiting commit (status=%s)", taskID, t.Status)
	}

	confirmed := map[string]bool{}
	for _, h := range req.ConfirmedHits {
		confirmed[h] = true
	}
	// 只统计 confirmed 且 triage=hit 的（红线：候审不写、未确认不写）
	entities := 0
	for _, e := range t.Mapping.Hits {
		if confirmed[e.Name] {
			entities++
		}
	}
	batchID := fmt.Sprintf("batch-%s-%d", taskID, time.Now().Unix())

	// modeling 模式：采纳的候选模型产 ChangeProposal（不自动建类型）
	if t.Mode == IngestModeModeling && s.proposals != nil && len(t.AdoptedCandidates) > 0 {
		approvalID, _ := s.proposals.Create(ctx, "_ingest", &CognitionProposal{
			Key:         t.SourcePath,
			Label:       t.Name,
			Type:        "ingest_modeling",
			Description: fmt.Sprintf("入图建模采纳 %d 个候选对象模型", len(t.AdoptedCandidates)),
		})
		t.ProposalID = approvalID
	}

	// S5 真实写图（registry/graph）待接 OAG 批量写 —— 本期记 batch + 计数（范围外标 gap）。
	t.BatchID = batchID
	t.Ingested = IngestCounts{Entities: entities, Edges: 0}
	t.Status = IngestStatusCompleted
	t.CurrentStep = "S5"
	t.Progress = 100
	setStepState(t, "S5", IngestStepDone)
	_ = s.tasks.Save(ctx, t)

	return &CommitResponse{BatchID: batchID, Ingested: t.Ingested}, nil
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

// Rerun 从指定步骤重跑。
func (s *IngestService) Rerun(ctx context.Context, id, fromStep string) (*IngestTask, error) {
	t, err := s.GetTask(ctx, id)
	if err != nil {
		return nil, err
	}
	t.Status = IngestStatusParsing
	t.CurrentStep = "S1"
	t.Progress = 0
	t.FailReason = ""
	t.Steps = initialSteps()
	_ = s.tasks.Save(ctx, t)
	go s.runPipeline(context.Background(), id)
	return t, nil
}

// Rollback 批次回滚。Phase 1 记标记；真实图反写待 OAG 删除能力。
func (s *IngestService) Rollback(ctx context.Context, batchID string) error {
	if batchID == "" {
		return fmt.Errorf("rollback: batch_id required")
	}
	// 范围外：真实从图删除该 batch 的事实 —— 待 OAG 删除能力。
	return nil
}

// --- helpers ---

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

func (s *IngestService) advance(ctx context.Context, t *IngestTask, step, status string, progress int) {
	t.CurrentStep = step
	t.Status = status
	t.Progress = progress
	setStepState(t, step, IngestStepRunning)
	// 前一步标 done
	for i := range t.Steps {
		if t.Steps[i].Step == step && i > 0 {
			if t.Steps[i-1].State == IngestStepRunning {
				t.Steps[i-1].State = IngestStepDone
			}
		}
	}
	_ = s.tasks.Save(ctx, t)
}

func (s *IngestService) fail(ctx context.Context, t *IngestTask, step, reason string) {
	t.Status = IngestStatusFailed
	t.CurrentStep = step
	t.FailReason = reason
	setStepState(t, step, IngestStepFailed)
	_ = s.tasks.Save(ctx, t)
}

func setStepState(t *IngestTask, step, state string) {
	for i := range t.Steps {
		if t.Steps[i].Step == step {
			t.Steps[i].State = state
			return
		}
	}
}

// triageMapping 把识别结果按 triage 分三态。
func triageMapping(entities []IngestEntity) IngestMapping {
	m := IngestMapping{Hits: []IngestEntity{}, Review: []IngestEntity{}, Conflicts: []IngestEntity{}}
	for _, e := range entities {
		switch e.Triage {
		case IngestTriageHit:
			m.Hits = append(m.Hits, e)
		case IngestTriageConflict:
			m.Conflicts = append(m.Conflicts, e)
		default:
			m.Review = append(m.Review, e)
		}
	}
	return m
}

// guessType 占位：行内容含某 active 类型名/别名则命中（真实 NER+LLM 待接 dsl2skill）。
func guessType(line string, allowed map[string]bool) string {
	for tp := range allowed {
		if strings.Contains(line, tp) {
			return tp
		}
	}
	return ""
}

func firstN(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
