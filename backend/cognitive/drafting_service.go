package cognitive

import (
	"context"
	"fmt"
	"time"

	"dintal.io/ontology/schema"
)

// DraftingService 拟办状态迁移应用服务（架构 §16）。
//
// 编排：状态机引擎(声明式迁移) + Task 聚合根 + capability_run(溯源聚合键) + ActionLog(审批留痕)。
// M1 范围：纯 txt 输入、写死简单路由、不调 LLM、不接身份(显式传 person_id)。
// 状态迁移一律走状态机引擎 Apply——不在本服务写 switch(纲领 §0.1)。
type DraftingService struct {
	tasks   DraftingTaskStore
	runs    CapabilityRunStore
	logs    ActionLogStore
	traces  RuleTraceStore
	planner RoutingPlanner
	engine  *StateMachineEngine
	sm      *StateMachineDef
}

type draftingTaskLister interface {
	List(ctx context.Context) ([]*DraftingTask, error)
}

// 拟办状态机声明（数据，不是写死的 switch）。M1 内置；未来可移到本体 YAML。
func draftingStateMachine() *StateMachineDef {
	return &StateMachineDef{
		ID:      "drafting_task_sm",
		Initial: "pending",
		States:  []string{"pending", "processing", "completed", "returned"},
		Transitions: []TransitionDef{
			{From: "pending", On: "route_ready", To: "processing"},
			{From: "processing", On: "chain_done", To: "completed"},
			{From: "processing", On: "any_return", To: "returned", Effect: "reset_all"},
			{From: "returned", On: EventAuto, To: "pending"}, // 瞬时态：退回即重置回 pending
		},
		Terminal: []string{"completed"},
	}
}

// NewDraftingService 构造服务并注册命名 effect（reset_all）。
func NewDraftingService(tasks DraftingTaskStore, runs CapabilityRunStore, logs ActionLogStore, traces RuleTraceStore, planner RoutingPlanner) *DraftingService {
	eng := NewStateMachineEngine()
	// reset_all：整体打回重办。payload 是 *DraftingTask；只清当前链路状态，不清 ActionLog 历史。
	eng.RegisterEffect("reset_all", func(payload any) error {
		task, ok := payload.(*DraftingTask)
		if !ok {
			return fmt.Errorf("reset_all: payload not *DraftingTask")
		}
		task.ResetChain()
		return nil
	})
	if planner == nil {
		planner = NewStubRoutingPlanner() // 缺省 demo 路由，保证服务可用
	}
	return &DraftingService{
		tasks: tasks, runs: runs, logs: logs, traces: traces, planner: planner,
		engine: eng, sm: draftingStateMachine(),
	}
}

// CreateTaskRequest 建 Task 请求（M1：纯 txt）。
type CreateTaskRequest struct {
	Text  string `json:"text"`            // 来文正文纯文本
	Title string `json:"title,omitempty"` // 可选；空则取正文前若干字
}

// CreateTask 收来文 txt，建 Task + capability_run，状态 = 初始(pending)。
func (s *DraftingService) CreateTask(ctx context.Context, req CreateTaskRequest) (*DraftingTask, error) {
	if req.Text == "" {
		return nil, fmt.Errorf("drafting: text is empty")
	}
	now := time.Now()
	day := now.Format("20060102")
	cnt, err := s.tasks.CountByDay(ctx, day)
	if err != nil {
		return nil, fmt.Errorf("drafting: count by day: %w", err)
	}
	taskID := EncodeTaskID(cnt+1, now)

	// 建 capability_run 作溯源聚合键（A 方案）。
	run := &schema.CapabilityRun{
		ID:           "run_" + taskID,
		CapabilityID: "capability_oa_drafting",
		Status:       schema.CapRunActive,
		CreatedAt:    now.Format(time.RFC3339),
	}
	if err := s.runs.Create(ctx, run); err != nil {
		return nil, fmt.Errorf("drafting: create run: %w", err)
	}

	task := &DraftingTask{
		TaskID:    taskID,
		Title:     deriveTitle(req.Title, req.Text),
		Status:    "pending",
		RunID:     run.ID,
		Source:    DraftingSource{Text: req.Text, ReceivedAt: now.Format(time.RFC3339)},
		Chain:     []ApprovalDept{},
		Cursor:    ApprovalCursor{},
		CreatedAt: now.Format(time.RFC3339),
		UpdatedAt: now.Format(time.RFC3339),
	}
	if err := s.tasks.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// ListTasks 返回当前运行中的拟办任务投影。持久化实现尚未提供列表能力时，
// 返回明确错误而不是伪造运行数据。
func (s *DraftingService) ListTasks(ctx context.Context) ([]*DraftingTask, error) {
	lister, ok := s.tasks.(draftingTaskLister)
	if !ok {
		return nil, fmt.Errorf("drafting task store does not support list")
	}
	return lister.List(ctx)
}

// deriveTitle 标题：给定则用，否则取正文前 40 字。
func deriveTitle(title, text string) string {
	if title != "" {
		return title
	}
	r := []rune(text)
	if len(r) > 40 {
		return string(r[:40])
	}
	return text
}

// GetTask 取 Task 全貌。
func (s *DraftingService) GetTask(ctx context.Context, taskID string) (*DraftingTask, error) {
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, fmt.Errorf("drafting: task %q not found", taskID)
	}
	return task, nil
}

// DraftingTrace 一个 Task 的溯源视图：Task 全貌 + 路由依据 + 审批/退回事件链（按 run_id 聚合）。
type DraftingTrace struct {
	Task       *DraftingTask `json:"task"`
	RuleTraces []RuleTrace   `json:"rule_traces"` // 路由依据：哪条规则路由到哪个部门（真路由时有）
	ActionLogs []ActionLog   `json:"action_logs"` // 审批/退回事件，含退回历史（reset 不清）
}

// Trace 按 task 聚合溯源链（基于 task 的溯源，A 方案经 run_id）：路由依据 + 审批事件。
func (s *DraftingService) Trace(ctx context.Context, taskID string) (*DraftingTrace, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	out := &DraftingTrace{Task: task, RuleTraces: []RuleTrace{}, ActionLogs: []ActionLog{}}
	if s.traces != nil {
		if rts, err := s.traces.ListByRun(ctx, task.RunID); err == nil {
			out.RuleTraces = rts
		}
	}
	logs, err := s.logs.ListByRun(ctx, task.RunID)
	if err != nil {
		return nil, err
	}
	out.ActionLogs = logs
	return out, nil
}

// Cards 把 Task 投影成卡片流（来源/提炼/链路/步骤，§16.6）。
func (s *DraftingService) Cards(ctx context.Context, taskID string) ([]Card, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	return DraftingTaskCards(task), nil
}

// Route 生成审批链路，状态 pending → processing。
// 经可插拔 RoutingPlanner：stub=demo 固定链路；logic=真职责匹配（部门真、persons 待数据）。
func (s *DraftingService) Route(ctx context.Context, taskID string) (*DraftingTask, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	run, err := s.runs.Get(ctx, task.RunID)
	if err != nil {
		return nil, err
	}
	// 经可插拔 planner 算审批链路（stub=demo / logic=真职责匹配）。
	chain, err := s.planner.Plan(ctx, run, task.Source.Text)
	if err != nil {
		return nil, fmt.Errorf("drafting: route plan: %w", err)
	}
	task.Chain = chain
	task.Cursor = ApprovalCursor{DeptIndex: 0, ApproverIndex: 0}

	if err := s.transition(ctx, task, "route_ready"); err != nil {
		return nil, err
	}
	return task, s.save(ctx, task)
}

// Approve 当前 cursor 审批人通过；推进 cursor，走完链尾则 → completed。
func (s *DraftingService) Approve(ctx context.Context, taskID, personID, reason string) (*DraftingTask, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	cur := task.CurrentApprover()
	if cur == nil {
		return nil, fmt.Errorf("drafting: no current approver (chain done or not routed)")
	}
	// cursor 锁：只有当前待批人能操作（不靠权限，靠 cursor，纲领无关、状态机自洽）。
	if cur.PersonID != personID {
		return nil, fmt.Errorf("drafting: %q is not the current approver (%q)", personID, cur.PersonID)
	}

	now := time.Now().Format(time.RFC3339)
	cur.Status = ApproverApproved
	cur.Reason = reason
	cur.ActedAt = now
	s.logAction(ctx, task, "approve", personID, reason)

	if task.AdvanceCursor() { // 链尾 → 完成
		if err := s.transition(ctx, task, "chain_done"); err != nil {
			return nil, err
		}
	}
	return task, s.save(ctx, task)
}

// Return 退回：当前审批人触发，整体打回重办（reset_all + 自动回 pending）。
func (s *DraftingService) Return(ctx context.Context, taskID, personID, reason string) (*DraftingTask, error) {
	if reason == "" {
		return nil, fmt.Errorf("drafting: return reason is required") // 红线：退回必带原因
	}
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	cur := task.CurrentApprover()
	if cur == nil {
		return nil, fmt.Errorf("drafting: no current approver")
	}
	if cur.PersonID != personID {
		return nil, fmt.Errorf("drafting: %q is not the current approver (%q)", personID, cur.PersonID)
	}

	// 先留痕（reset_all 会清当前链路状态，但 ActionLog 历史不清——退回可追溯）。
	s.logAction(ctx, task, "return", personID, reason)

	// any_return 迁移带 reset_all effect，且 returned 瞬时态自动回 pending。
	if err := s.transition(ctx, task, "any_return"); err != nil {
		return nil, err
	}
	return task, s.save(ctx, task)
}

// transition 走状态机引擎，更新 task.Status。状态迁移的唯一入口（不在别处写 switch）。
func (s *DraftingService) transition(_ context.Context, task *DraftingTask, event string) error {
	res, err := s.engine.Apply(s.sm, task.Status, event, task)
	if err != nil {
		return err
	}
	task.Status = res.To
	return nil
}

// logAction 把审批/退回事件写 ActionLog（挂 run_id，溯源聚合键）。
func (s *DraftingService) logAction(ctx context.Context, task *DraftingTask, action, personID, reason string) {
	_ = s.logs.Append(ctx, []ActionLog{{
		LogID:           "al_" + randHex(8),
		ActionID:        action,
		ActionName:      action,
		CapabilityID:    "capability_oa_drafting",
		CapabilityRunID: task.RunID,
		Status:          ActionIntentRecorded,
		Approver:        personID,
		Reason:          reason,
		OccurredAt:      time.Now().Format(time.RFC3339Nano),
	}})
}

func (s *DraftingService) save(ctx context.Context, task *DraftingTask) error {
	task.UpdatedAt = time.Now().Format(time.RFC3339)
	return s.tasks.Update(ctx, task)
}
