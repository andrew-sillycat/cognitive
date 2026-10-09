package cognitive

import (
	"context"
	"testing"
	"time"

	"dintal.io/ontology/schema"
)

// --- 状态机引擎 ---

func TestStateMachineApplyAndIllegal(t *testing.T) {
	eng := NewStateMachineEngine()
	sm := draftingStateMachine()

	// 合法迁移
	res, err := eng.Apply(sm, "pending", "route_ready", nil)
	if err != nil {
		t.Fatalf("legal transition: %v", err)
	}
	if res.To != "processing" {
		t.Errorf("to=%s, want processing", res.To)
	}
	// 非法迁移被拒
	if _, err := eng.Apply(sm, "completed", "route_ready", nil); err == nil {
		t.Error("expected illegal transition rejected from completed")
	}
}

func TestStateMachineEffectAndAutoChain(t *testing.T) {
	eng := NewStateMachineEngine()
	called := false
	eng.RegisterEffect("reset_all", func(payload any) error { called = true; return nil })
	sm := draftingStateMachine()

	// any_return: 带 reset_all effect，且 returned 瞬时态自动回 pending
	res, err := eng.Apply(sm, "processing", "any_return", nil)
	if err != nil {
		t.Fatalf("any_return: %v", err)
	}
	if !called {
		t.Error("reset_all effect not invoked")
	}
	if res.To != "pending" {
		t.Errorf("to=%s, want pending (auto-chained from returned)", res.To)
	}
	if !res.Chained {
		t.Error("expected chained=true (returned auto→pending)")
	}
}

// --- taskid 编码 ---

func TestEncodeTaskID(t *testing.T) {
	now := time.Date(2026, 6, 18, 14, 30, 22, 0, time.Local)
	got := EncodeTaskID(3, now)
	want := "Task-3-20260618143022"
	if got != want {
		t.Errorf("taskid = %q, want %q", got, want)
	}
}

// --- 拟办服务端到端 ---

func newDraftingSvc() *DraftingService {
	return NewDraftingService(NewMemDraftingTaskStore(), NewMemCapabilityRunStore(),
		NewMemActionLogStore(), NewMemRuleTraceStore(), NewStubRoutingPlanner())
}

func TestDraftingEndToEndApprove(t *testing.T) {
	svc := newDraftingSvc()
	ctx := context.Background()

	task, err := svc.CreateTask(ctx, CreateTaskRequest{Text: "关于做好传染病防控工作的通知"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if task.Status != "pending" {
		t.Fatalf("initial status=%s, want pending", task.Status)
	}

	task, err = svc.Route(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("route: %v", err)
	}
	if task.Status != "processing" {
		t.Fatalf("after route status=%s, want processing", task.Status)
	}

	// 两个串行审批人依次通过 → completed
	if _, err := svc.Approve(ctx, task.TaskID, "person_a", "同意"); err != nil {
		t.Fatalf("approve a: %v", err)
	}
	task, err = svc.Approve(ctx, task.TaskID, "person_b", "同意")
	if err != nil {
		t.Fatalf("approve b: %v", err)
	}
	if task.Status != "completed" {
		t.Errorf("status=%s, want completed", task.Status)
	}
}

func TestDraftingCursorLock(t *testing.T) {
	svc := newDraftingSvc()
	ctx := context.Background()
	task, _ := svc.CreateTask(ctx, CreateTaskRequest{Text: "x"})
	svc.Route(ctx, task.TaskID)

	// person_b 不是当前 cursor（应为 person_a）→ 拒绝
	if _, err := svc.Approve(ctx, task.TaskID, "person_b", "越权"); err == nil {
		t.Error("expected cursor lock: person_b cannot approve before person_a")
	}
}

func TestDraftingReturnResetsAll(t *testing.T) {
	svc := newDraftingSvc()
	ctx := context.Background()
	task, _ := svc.CreateTask(ctx, CreateTaskRequest{Text: "x"})
	svc.Route(ctx, task.TaskID)
	svc.Approve(ctx, task.TaskID, "person_a", "同意") // 第一人批了，cursor 到 person_b

	// person_b 退回 → 整体打回重办
	task, err := svc.Return(ctx, task.TaskID, "person_b", "方向错了，打回")
	if err != nil {
		t.Fatalf("return: %v", err)
	}
	if task.Status != "pending" {
		t.Errorf("after return status=%s, want pending (reset)", task.Status)
	}
	// 所有审批人重置为 pending（包括之前批过的 person_a）
	for _, d := range task.Chain {
		for _, a := range d.Approvers {
			if a.Status != ApproverPending {
				t.Errorf("approver %s status=%s, want pending after reset", a.PersonID, a.Status)
			}
		}
	}
	if task.Cursor.DeptIndex != 0 || task.Cursor.ApproverIndex != 0 {
		t.Errorf("cursor=%+v, want zero after reset", task.Cursor)
	}

	// 退回历史不清：trace 仍能查到 approve + return 事件
	tr, err := svc.Trace(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("trace: %v", err)
	}
	var sawReturn bool
	for _, l := range tr.ActionLogs {
		if l.ActionID == "return" && l.Reason == "方向错了，打回" {
			sawReturn = true
		}
	}
	if !sawReturn {
		t.Error("return event not in trace (history must survive reset)")
	}
}

func TestDraftingReturnRequiresReason(t *testing.T) {
	svc := newDraftingSvc()
	ctx := context.Background()
	task, _ := svc.CreateTask(ctx, CreateTaskRequest{Text: "x"})
	svc.Route(ctx, task.TaskID)
	if _, err := svc.Return(ctx, task.TaskID, "person_a", ""); err == nil {
		t.Error("expected error: return reason required")
	}
}

func TestDraftingDayIndex(t *testing.T) {
	svc := newDraftingSvc()
	ctx := context.Background()
	t1, _ := svc.CreateTask(ctx, CreateTaskRequest{Text: "a"})
	t2, _ := svc.CreateTask(ctx, CreateTaskRequest{Text: "b"})
	// 同一天第 1、第 2 个，序号递增
	if t1.TaskID == t2.TaskID {
		t.Error("taskids must differ")
	}
}

// --- M2: 卡片投影 ---

func TestDraftingCardsProjection(t *testing.T) {
	svc := newDraftingSvc()
	ctx := context.Background()
	task, _ := svc.CreateTask(ctx, CreateTaskRequest{Text: "关于做好防控工作的通知"})

	// 未路由：只有来源 + 提炼卡
	cards, err := svc.Cards(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("cards: %v", err)
	}
	if len(cards) != 2 {
		t.Fatalf("before route want 2 cards (source/extract), got %d", len(cards))
	}
	// 路由后：补链路 + 步骤卡
	svc.Route(ctx, task.TaskID)
	cards, _ = svc.Cards(ctx, task.TaskID)
	types := map[CardType]bool{}
	for _, c := range cards {
		types[c.Type] = true
		if c.Meta.Deletable {
			t.Errorf("card %q deletable, must be false", c.ID)
		}
	}
	for _, want := range []CardType{CardTypeTaskSource, CardTypeTaskExtract, CardTypeApprovalChain, CardTypeApprovalStep} {
		if !types[want] {
			t.Errorf("missing card type %q after route", want)
		}
	}
}

func TestApprovalStepCardHasApproveReturn(t *testing.T) {
	svc := newDraftingSvc()
	ctx := context.Background()
	task, _ := svc.CreateTask(ctx, CreateTaskRequest{Text: "x"})
	svc.Route(ctx, task.TaskID)
	cards, _ := svc.Cards(ctx, task.TaskID)

	var step *Card
	for i := range cards {
		if cards[i].Type == CardTypeApprovalStep {
			step = &cards[i]
		}
	}
	if step == nil {
		t.Fatal("no approval_step card")
	}
	var hasApprove, hasReturn, primaries bool
	pc := 0
	for _, a := range step.Actions {
		if a.ID == "approve" {
			hasApprove = true
		}
		if a.ID == "return" {
			hasReturn = true
		}
		if a.Kind == ActionPrimary {
			pc++
		}
	}
	primaries = pc <= 1
	if !hasApprove || !hasReturn {
		t.Error("approval_step must have approve + return actions")
	}
	if !primaries {
		t.Errorf("approval_step has %d primary actions, want <=1", pc)
	}
}

// --- M2: trace 含 RuleTraces 字段 ---

func TestDraftingTraceHasRuleTracesField(t *testing.T) {
	svc := newDraftingSvc()
	ctx := context.Background()
	task, _ := svc.CreateTask(ctx, CreateTaskRequest{Text: "x"})
	svc.Route(ctx, task.TaskID)
	tr, err := svc.Trace(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("trace: %v", err)
	}
	// stub planner 不跑 LogicEngine，故 RuleTraces 空但字段必须非 nil（结构就绪）
	if tr.RuleTraces == nil {
		t.Error("RuleTraces must be non-nil slice")
	}
}

// --- M2: 真路由不伪造 persons ---

func TestLogicRoutingPlannerNoFakePersons(t *testing.T) {
	// 喂一个无规则的空模型：LogicEngine 无 rule_set → Plan 应报错或返回空链，
	// 绝不返回硬编假人。这里验证「不伪造」红线。
	model := &schema.OntologyModel{
		EntityTypes:            map[string]schema.EntityTypeDef{"Task": {Alias: "任务"}},
		LegacyScenarioPolicies: []schema.LegacyScenarioPolicyDef{{ID: "capability_oa_drafting", Name: "拟办"}}, // 无 rule_set
	}
	snap := &mockLogicSnapshot{model: model}
	eng := NewLogicEngine(snap, NewLogicDryRunService(snap, nil), NewMemRuleTraceStore())
	planner := NewLogicRoutingPlanner(eng)

	run := &schema.CapabilityRun{ID: "r1", CapabilityID: "capability_oa_drafting", Status: schema.CapRunActive}
	chain, err := planner.Plan(context.Background(), run, "随便一段来文")
	// 无 rule_set → LogicEngine.Execute 报错，Plan 透传错误；不返回任何假链路。
	if err == nil && len(chain) > 0 {
		// 若侥幸有链，断言其中没有硬编假人
		for _, d := range chain {
			if len(d.Approvers) > 0 {
				t.Errorf("dept %q has fabricated approvers without person data source", d.DeptName)
			}
		}
	}
}
