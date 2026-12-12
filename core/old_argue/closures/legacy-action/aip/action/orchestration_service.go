package action

import (
	"context"
	"fmt"
	"sync"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
	"gopkg.in/yaml.v3"
)

// OrchestrationService 能力编排服务 — 列表/详情/统计 + 草稿(导入/改/发布) + 运行实例(跑/中断/回退/重跑)。
//
// 编排定义事实源是 pack 的只读 model.Orchestrations；编辑走草稿层，发布产 ChangeProposal。
// 运行实例复用 schema.CapabilityRun 数据结构，ContextSnapshot 承载 pipeline 步进状态。
type OrchestrationService struct {
	snapshot  snapshot.Provider
	engine    *OrchestrationEngine
	drafts    OrchestrationDraftStore
	runs      OrchestrationRunStore
	proposals ProposalStore // 复用提案模式做 publish（target=orchestration）
}

func NewOrchestrationService(
	snapshot snapshot.Provider,
	engine *OrchestrationEngine,
	drafts OrchestrationDraftStore,
	runs OrchestrationRunStore,
	proposals ProposalStore,
) *OrchestrationService {
	return &OrchestrationService{snapshot: snapshot, engine: engine, drafts: drafts, runs: runs, proposals: proposals}
}

// --- 运行实例存储（复用 schema.CapabilityRun 结构；Mem 先行，MySQL 后续）---

// Proposal is the minimal change proposal shape required by the AIP action
// service. The owning FDE/transport layer can adapt its persistence model.
type Proposal struct {
	Key         string
	Label       string
	Type        string
	Description string
}

// ProposalStore is the small publish seam; the action package does not own
// proposal persistence or approval policy.
type ProposalStore interface {
	Create(ctx context.Context, target string, proposal *Proposal) (string, error)
}

type OrchestrationRunStore interface {
	Create(ctx context.Context, run *schema.CapabilityRun) error
	Get(ctx context.Context, id string) (*schema.CapabilityRun, error)
	Save(ctx context.Context, run *schema.CapabilityRun) error
	List(ctx context.Context) ([]*schema.CapabilityRun, error)
}

type MemOrchestrationRunStore struct {
	mu   sync.RWMutex
	data map[string]*schema.CapabilityRun
	seq  int
}

func NewMemOrchestrationRunStore() *MemOrchestrationRunStore {
	return &MemOrchestrationRunStore{data: make(map[string]*schema.CapabilityRun)}
}

func (m *MemOrchestrationRunStore) Create(_ context.Context, run *schema.CapabilityRun) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if run.ID == "" {
		m.seq++
		run.ID = fmt.Sprintf("orch-run-%03d", m.seq)
	}
	m.data[run.ID] = run
	return nil
}
func (m *MemOrchestrationRunStore) Get(_ context.Context, id string) (*schema.CapabilityRun, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data[id], nil
}
func (m *MemOrchestrationRunStore) Save(_ context.Context, run *schema.CapabilityRun) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[run.ID] = run
	return nil
}
func (m *MemOrchestrationRunStore) List(_ context.Context) ([]*schema.CapabilityRun, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*schema.CapabilityRun, 0, len(m.data))
	for _, r := range m.data {
		out = append(out, r)
	}
	return out, nil
}

// --- DTO ---

type OrchestrationListItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	BlockCount int    `json:"block_count"`
	RunCount   int    `json:"run_count"`
	Trigger    string `json:"trigger,omitempty"`
	WriteGate  string `json:"write_gate,omitempty"`
}

type OrchestrationListResponse struct {
	Items []OrchestrationListItem `json:"items"`
	Total int                     `json:"total"`
}

type OrchestrationStatsResponse struct {
	OrchestrationCount int `json:"orchestration_count"`
	CapabilityCount    int `json:"capability_count"`
	RunCount           int `json:"run_count"`
	SuccessCount       int `json:"success_count"`
}

type OrchestrationBlockView struct {
	Step      int    `json:"step"`
	Block     string `json:"block"`
	Label     string `json:"label,omitempty"`
	EvalKind  string `json:"eval_kind"`
	InSchema  string `json:"in_schema,omitempty"`
	OutSchema string `json:"out_schema,omitempty"`
}

type OrchestrationDetailResponse struct {
	ID        string                   `json:"id"`
	Name      string                   `json:"name"`
	Trigger   string                   `json:"trigger,omitempty"`
	WriteGate string                   `json:"write_gate,omitempty"`
	Blocks    []OrchestrationBlockView `json:"blocks"`
}

// --- 读：列表 / 统计 / 详情 ---

func (s *OrchestrationService) List(_ context.Context) (*OrchestrationListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("orchestration: ontology snapshot is nil")
	}
	items := make([]OrchestrationListItem, 0, len(model.Orchestrations))
	for _, o := range model.Orchestrations {
		item := OrchestrationListItem{
			ID: o.ID, Name: o.Name, BlockCount: len(o.Pipeline), Trigger: o.Trigger,
		}
		if o.Governance != nil {
			item.WriteGate = o.Governance.WriteGate
		}
		items = append(items, item)
	}
	return &OrchestrationListResponse{Items: items, Total: len(items)}, nil
}

func (s *OrchestrationService) Stats(ctx context.Context) (*OrchestrationStatsResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("orchestration: ontology snapshot is nil")
	}
	runs, _ := s.runs.List(ctx)
	success := 0
	for _, r := range runs {
		if r.Status == schema.CapRunCompleted {
			success++
		}
	}
	return &OrchestrationStatsResponse{
		OrchestrationCount: len(model.Orchestrations),
		CapabilityCount:    len(model.LegacyScenarioPolicies),
		RunCount:           len(runs),
		SuccessCount:       success,
	}, nil
}

func (s *OrchestrationService) Detail(_ context.Context, id string) (*OrchestrationDetailResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("orchestration: ontology snapshot is nil")
	}
	var orch *schema.OrchestrationDef
	for i := range model.Orchestrations {
		if model.Orchestrations[i].ID == id {
			orch = &model.Orchestrations[i]
			break
		}
	}
	if orch == nil {
		return nil, fmt.Errorf("orchestration %q not found", id)
	}
	actionByID := map[string]schema.ActionDef{}
	for _, a := range model.Actions {
		actionByID[a.ID] = a
	}
	blocks := make([]OrchestrationBlockView, 0, len(orch.Pipeline))
	for i, step := range orch.Pipeline {
		bv := OrchestrationBlockView{Step: i + 1, Block: step.Block, Label: step.Label, EvalKind: schema.ActionEvalDeterministic}
		if a, ok := actionByID[step.Block]; ok && a.IO != nil {
			if a.IO.EvalKind != "" {
				bv.EvalKind = a.IO.EvalKind
			}
			if a.IO.Input != nil {
				bv.InSchema = a.IO.Input.SchemaRef
			}
			if a.IO.Output != nil {
				bv.OutSchema = a.IO.Output.SchemaRef
			}
		}
		blocks = append(blocks, bv)
	}
	detail := &OrchestrationDetailResponse{ID: orch.ID, Name: orch.Name, Trigger: orch.Trigger, Blocks: blocks}
	if orch.Governance != nil {
		detail.WriteGate = orch.Governance.WriteGate
	}
	return detail, nil
}

// --- 导出 / 导入 / 改草稿 / 发布 ---

// ExportYAML 导出某编排（pack 或草稿）为 YAML 文本。
func (s *OrchestrationService) ExportYAML(ctx context.Context, id string) (string, error) {
	if spec := s.findPackOrch(id); spec != nil {
		out, err := yaml.Marshal(orchestrationsWrap{Orchestrations: []schema.OrchestrationDef{*spec}})
		return string(out), err
	}
	if d, _ := s.drafts.Get(ctx, id); d != nil {
		out, err := yaml.Marshal(orchestrationsWrap{Orchestrations: []schema.OrchestrationDef{d.Spec}})
		return string(out), err
	}
	return "", fmt.Errorf("orchestration %q not found", id)
}

// ImportYAML 导入 YAML，校验后存为草稿（不入 pack）。
func (s *OrchestrationService) ImportYAML(ctx context.Context, yamlText, actor string) (*OrchestrationDraft, error) {
	var wrap orchestrationsWrap
	if err := yaml.Unmarshal([]byte(yamlText), &wrap); err != nil {
		return nil, fmt.Errorf("import: parse yaml: %w", err)
	}
	if len(wrap.Orchestrations) == 0 {
		return nil, fmt.Errorf("import: no orchestration in yaml")
	}
	spec := wrap.Orchestrations[0]
	if spec.ID == "" {
		return nil, fmt.Errorf("import: orchestration missing id")
	}
	if len(spec.Pipeline) == 0 {
		return nil, fmt.Errorf("import: pipeline is empty")
	}
	spec.Normalize()
	if err := s.validateBlocks(spec); err != nil {
		return nil, err
	}
	d := &OrchestrationDraft{BaseOrchestrationID: spec.ID, Spec: spec, Status: OrchestrationDraftStatusDraft, UpdatedBy: actor}
	if err := s.drafts.Upsert(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

// UpdateDraft 改草稿 spec。
func (s *OrchestrationService) UpdateDraft(ctx context.Context, id string, spec schema.OrchestrationDef, actor string) (*OrchestrationDraft, error) {
	d, _ := s.drafts.Get(ctx, id)
	if d == nil {
		return nil, fmt.Errorf("draft %q not found", id)
	}
	spec.Normalize()
	if err := s.validateBlocks(spec); err != nil {
		return nil, err
	}
	d.Spec = spec
	d.UpdatedBy = actor
	d.Status = OrchestrationDraftStatusDraft
	if err := s.drafts.Upsert(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

// Publish 发布草稿 → 产 ChangeProposal（审批后写回 pack，红线：不即时生效）。
func (s *OrchestrationService) Publish(ctx context.Context, id string) (approvalID string, err error) {
	d, _ := s.drafts.Get(ctx, id)
	if d == nil {
		return "", fmt.Errorf("draft %q not found", id)
	}
	if s.proposals == nil {
		return "", fmt.Errorf("publish: proposal store not configured")
	}
	// 复用提案模式：target 标 orchestration，spec 摘要进 description。
	approvalID, err = s.proposals.Create(ctx, "_orchestration", &Proposal{
		Key:         d.Spec.ID,
		Label:       d.Spec.Name,
		Type:        "orchestration",
		Description: fmt.Sprintf("发布编排 %s（%d 步）", d.Spec.ID, len(d.Spec.Pipeline)),
	})
	if err != nil {
		return "", err
	}
	d.Status = OrchestrationDraftStatusPublished
	_ = s.drafts.Upsert(ctx, d)
	return approvalID, nil
}

// --- 运行实例：跑整条 / 中断 / 回退 / 重跑单步 ---

type RunStepState struct {
	Step       int            `json:"step"`
	Block      string         `json:"block"`
	EvalKind   string         `json:"eval_kind"`
	ResolvedBy string         `json:"resolved_by"`
	Status     string         `json:"status"`
	Output     map[string]any `json:"output,omitempty"`
	Error      string         `json:"error,omitempty"`
}

// RunAll 跑整条：建 run，逐步执行落库，halt 策略下失败即停。
func (s *OrchestrationService) RunAll(ctx context.Context, orchestrationID string, input map[string]any) (*schema.CapabilityRun, error) {
	pipeline, err := s.engine.Pipeline(orchestrationID)
	if err != nil {
		return nil, err
	}
	run := &schema.CapabilityRun{
		CapabilityID: orchestrationID,
		Status:       schema.CapRunActive,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		ContextSnapshot: map[string]any{
			"orchestration_id": orchestrationID,
			"input":            input,
			"steps":            []any{},
		},
	}
	if err := s.runs.Create(ctx, run); err != nil {
		return nil, err
	}

	onFail := s.engine.OnBlockFail(orchestrationID)
	carry := input
	steps := make([]any, 0, len(pipeline))
	status := schema.CapRunCompleted

	for i, step := range pipeline {
		out, evalKind, execErr := s.engine.ExecuteStep(ctx, orchestrationID, step.Block, carry)
		ss := RunStepState{Step: i + 1, Block: step.Block, EvalKind: evalKind}
		if execErr != nil {
			ss.Status = "failed"
			ss.Error = execErr.Error()
			steps = append(steps, ss)
			if onFail == schema.OrchestrationFailContinue {
				continue
			}
			status = schema.CapRunHeld // halt → held（保留已完成 step 产出，可回退/重跑）
			break
		}
		ss.Status = "done"
		ss.ResolvedBy = out.ResolvedBy
		ss.Output = out.Data
		steps = append(steps, ss)
		carry = out.Data
	}

	run.ContextSnapshot["steps"] = steps
	run.Status = status
	if status == schema.CapRunCompleted {
		run.CompletedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_ = s.runs.Save(ctx, run)
	return run, nil
}

// Halt 中断运行（status=held，保留已完成 step 产出）。
func (s *OrchestrationService) Halt(ctx context.Context, runID string) (*schema.CapabilityRun, error) {
	run, _ := s.runs.Get(ctx, runID)
	if run == nil {
		return nil, fmt.Errorf("run %q not found", runID)
	}
	run.Status = schema.CapRunHeld
	_ = s.runs.Save(ctx, run)
	return run, nil
}

// Get 返回运行实例（步进状态）。
func (s *OrchestrationService) GetRun(ctx context.Context, runID string) (*schema.CapabilityRun, error) {
	run, _ := s.runs.Get(ctx, runID)
	if run == nil {
		return nil, fmt.Errorf("run %q not found", runID)
	}
	return run, nil
}

// PreviewBlockSkill 渲染某 llm block 的 markdown 执行指令（dry，不执行）。
// 非 llm block 返回错误（deterministic/validate 不渲 markdown）。
func (s *OrchestrationService) PreviewBlockSkill(_ context.Context, orchestrationID, blockID string) (string, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return "", fmt.Errorf("orchestration: ontology snapshot is nil")
	}
	orch := s.findPackOrch(orchestrationID)
	if orch == nil {
		if d, _ := s.drafts.Get(context.Background(), orchestrationID); d != nil {
			orch = &d.Spec
		}
	}
	if orch == nil {
		return "", fmt.Errorf("orchestration %q not found", orchestrationID)
	}
	inPipeline := false
	for _, step := range orch.Pipeline {
		if step.Block == blockID {
			inPipeline = true
			break
		}
	}
	if !inPipeline {
		return "", fmt.Errorf("block %q not found in orchestration %q", blockID, orchestrationID)
	}
	var action *schema.ActionDef
	for i := range model.Actions {
		if model.Actions[i].ID == blockID {
			action = &model.Actions[i]
			break
		}
	}
	if action == nil {
		return "", fmt.Errorf("block %q not declared as action", blockID)
	}
	if !action.IsLLM() {
		return "", fmt.Errorf("block %q is not an llm block; dsl2skill only renders llm blocks", blockID)
	}
	return RenderBlockSkill(*action, BlockInput{Data: map[string]any{}, ContextView: map[string]any{}}, model), nil
}

// --- helpers ---

type orchestrationsWrap struct {
	Orchestrations []schema.OrchestrationDef `yaml:"orchestrations"`
}

func (s *OrchestrationService) findPackOrch(id string) *schema.OrchestrationDef {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil
	}
	for i := range model.Orchestrations {
		if model.Orchestrations[i].ID == id {
			return &model.Orchestrations[i]
		}
	}
	return nil
}

func (s *OrchestrationService) validateBlocks(spec schema.OrchestrationDef) error {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return fmt.Errorf("validate: snapshot nil")
	}
	actionIDs := map[string]struct{}{}
	for _, a := range model.Actions {
		actionIDs[a.ID] = struct{}{}
	}
	for _, step := range spec.Pipeline {
		if _, ok := actionIDs[step.Block]; !ok {
			return fmt.Errorf("orchestration %q: block %q not declared as action", spec.ID, step.Block)
		}
	}
	return nil
}
