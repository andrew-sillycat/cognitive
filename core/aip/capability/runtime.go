package capability

import (
	"context"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/assets"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// --- Phase 1: Capability Router + Action Gate ---
// 最小引擎：事件匹配 → 选中能力 → 投影上下文 → 裁决动作请求。

// CapabilityEngine 业务能力运行时引擎。
// UndeclaredActionMode 未声明动作的处置模式（不变式 I-6 强制点）。
//
// 平台不变式 I-6 要求「写只经 Action，未声明即拒绝」。历史实现为开放边界
// （未声明默认允许），直接翻转会影响所有未补齐 action_contracts 的能力，
// 因此分两级上线：
//
//	Observe（默认）—— 仍然放行，但 verdict 标记为 not_declared_observed，
//	                  供采集白名单。用于过渡期，不得长期停留。
//	Enforce        —— 未声明即 denied_not_declared，符合 I-6。
//
// 迁移路径：Observe 采集 → 补齐 action_contracts → 切 Enforce。
type UndeclaredActionMode int

const (
	// UndeclaredObserve 观察模式：放行但标记，用于采集待补声明的动作。
	UndeclaredObserve UndeclaredActionMode = iota
	// UndeclaredEnforce 强制模式：未声明即拒绝（不变式 I-6 的目标态）。
	UndeclaredEnforce
)

// UndeclaredActionObserver 接收观察模式下命中的未声明动作，用于采集白名单。
// 实现方应做去重与持久化；nil 时不采集。
type UndeclaredActionObserver interface {
	ObserveUndeclaredAction(ctx context.Context, capabilityID, action string)
}

type CapabilityEngine struct {
	assets   *assets.AssetService
	snapshot SnapshotProvider
	oag      foundryoag.Client
	runs     CapabilityRunStore

	// undeclaredMode 控制未声明动作的处置，默认 UndeclaredObserve。
	undeclaredMode UndeclaredActionMode
	// undeclaredObserver 观察模式下的采集回调，可为 nil。
	undeclaredObserver UndeclaredActionObserver
}

// SetUndeclaredActionMode 设置未声明动作的处置模式。
// 生产环境补齐 action_contracts 后应切到 UndeclaredEnforce。
func (e *CapabilityEngine) SetUndeclaredActionMode(mode UndeclaredActionMode) {
	e.undeclaredMode = mode
}

// SetUndeclaredActionObserver 设置观察模式下的白名单采集回调。
func (e *CapabilityEngine) SetUndeclaredActionObserver(obs UndeclaredActionObserver) {
	e.undeclaredObserver = obs
}

// CapabilityRunStore 能力运行实例持久化。
type CapabilityRunStore interface {
	Create(ctx context.Context, run *schema.CapabilityRun) error
	Get(ctx context.Context, id string) (*schema.CapabilityRun, error)
	UpdateStatus(ctx context.Context, id string, status schema.CapRunStatus) error
	ListActive(ctx context.Context) ([]*schema.CapabilityRun, error)
}

func NewCapabilityEngine(snapshot snapshot.Provider, oag foundryoag.Client, runs CapabilityRunStore) *CapabilityEngine {
	return &CapabilityEngine{snapshot: snapshot, oag: oag, runs: runs}
}

// --- Router: 事件匹配 → 激活能力 ---

// RouteEvent 接收一个业务事件，扫描所有已注册 Capability，返回匹配的能力并创建 CapabilityRun。
func (e *CapabilityEngine) RouteEvent(ctx context.Context, event CapabilityEvent) (*CapabilityRouteResult, error) {
	model := e.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("capability_engine: ontology snapshot is nil")
	}

	if len(model.LegacyScenarioPolicies) == 0 {
		return &CapabilityRouteResult{Matched: false}, nil
	}

	// 按 routing_priority 降序扫描，首个匹配即选中
	var best *schema.LegacyScenarioPolicyDef
	bestPriority := -1

	for i := range model.LegacyScenarioPolicies {
		cap := &model.LegacyScenarioPolicies[i]
		if e.matchActivation(ctx, cap, event, model) {
			if cap.Activation.RoutingPriority > bestPriority {
				best = cap
				bestPriority = cap.Activation.RoutingPriority
			}
		}
	}

	if best == nil {
		return &CapabilityRouteResult{Matched: false}, nil
	}

	// 检查互斥：如果有活跃的 conflicting run，不再激活
	if len(best.Activation.ConflictsWith) > 0 {
		activeRuns, _ := e.runs.ListActive(ctx)
		for _, run := range activeRuns {
			for _, conflict := range best.Activation.ConflictsWith {
				if run.CapabilityID == conflict {
					return &CapabilityRouteResult{
						Matched: false,
						Reason:  fmt.Sprintf("与活跃能力 %s 互斥", conflict),
					}, nil
				}
			}
		}
	}

	// 创建 CapabilityRun
	run := &schema.CapabilityRun{
		ID:             generateID("cr"),
		CapabilityID:   best.ID,
		TriggerEventID: event.EventID,
		PrimaryEntity:  fmt.Sprintf("%s:%s", event.EntityType, event.EntityID),
		Status:         schema.CapRunActive,
		CreatedAt:      time.Now().Format(time.RFC3339),
	}
	if err := e.runs.Create(ctx, run); err != nil {
		return nil, fmt.Errorf("capability_engine: create run: %w", err)
	}

	// 投影上下文
	contextView := e.projectContext(ctx, best, event, model)

	return &CapabilityRouteResult{
		Matched:      true,
		CapabilityID: best.ID,
		RunID:        run.ID,
		ContextView:  contextView,
		Actions:      e.buildAvailableActions(best),
	}, nil
}

// matchActivation 评估能力的激活条件是否满足。
func (e *CapabilityEngine) matchActivation(ctx context.Context, cap *schema.LegacyScenarioPolicyDef, event CapabilityEvent, model *schema.OntologyModel) bool {
	act := cap.Activation

	// 1. trigger_event 匹配（空 trigger_event 表示任何事件都可触发）
	if act.TriggerEvent != "" && act.TriggerEvent != event.EventType {
		return false
	}

	// 2. conditions 全部满足（ANY 模式：conditions 之间是 OR）
	if len(act.Conditions) == 0 {
		return false
	}

	for _, cond := range act.Conditions {
		if e.evaluateCondition(ctx, cond, event, model) {
			return true // OR 语义：任一条件满足即激活
		}
	}
	return false
}

// evaluateCondition 评估单条激活条件。
func (e *CapabilityEngine) evaluateCondition(ctx context.Context, cond schema.CapCondition, event CapabilityEvent, model *schema.OntologyModel) bool {
	// entity 类型匹配
	if cond.Entity != "" && cond.Entity != event.EntityType {
		return false
	}

	// state 匹配
	if cond.State != "" && cond.State != event.EntityState {
		return false
	}

	// property_match
	for key, expected := range cond.PropertyMatch {
		// 特殊表达式支持
		if expected == "has_required_unfilled" {
			// 检查该属性是否是 asset_set 且有未填充的 required sub_property
			if !e.checkAssetGap(ctx, event.EntityType, event.EntityID, key) {
				return false
			}
			continue
		}
		if actual, ok := event.Properties[key]; !ok || fmt.Sprintf("%v", actual) != expected {
			return false
		}
	}

	return true
}

// WithAssets connects the same per-instance coverage used by the asset screen.
func (e *CapabilityEngine) WithAssets(service *assets.AssetService) *CapabilityEngine {
	e.assets = service
	return e
}

func (e *CapabilityEngine) checkAssetGap(ctx context.Context, entityType, entityID, propertyName string) bool {
	if e.assets == nil || entityID == "" {
		return false
	}
	coverage, err := e.assets.GetCoverage(ctx, entityType, entityID, propertyName)
	return err == nil && coverage.FilledRequired < coverage.RequiredSlots
}

// --- Context Projector: 投影受控 AI 视图 ---

func (e *CapabilityEngine) projectContext(_ context.Context, cap *schema.LegacyScenarioPolicyDef, event CapabilityEvent, model *schema.OntologyModel) *CapabilityContextView {
	cv := &CapabilityContextView{
		CapabilityID: cap.ID,
		RunFacts:     make(map[string]any),
		Missing:      make([]string, 0),
		Policy:       make([]string, 0),
	}

	// include 中的属性值 → facts
	for etName, props := range cap.ContextView.Include {
		if etName == event.EntityType {
			for _, p := range props {
				if val, ok := event.Properties[p]; ok {
					cv.RunFacts[p] = val
				} else {
					cv.Missing = append(cv.Missing, p)
				}
			}
		}
	}

	// computed 字段
	for _, comp := range cap.ContextView.Computed {
		cv.RunFacts["_computed_"+comp.Key] = comp.Description
	}

	// 从 action_contracts 生成 policy 摘要
	for _, ac := range cap.Actions {
		switch ac.Verdict {
		case schema.VerdictHardBlock:
			cv.Policy = append(cv.Policy, fmt.Sprintf("禁止: %s — %s", ac.Action, ac.Reason))
		case schema.VerdictApprovalRequired:
			cv.Policy = append(cv.Policy, fmt.Sprintf("需审批: %s — 审批人: %s", ac.Action, ac.Approver))
		}
	}

	return cv
}

// --- Action Gate: 裁决动作请求 ---

// EvaluateAction 裁决一个动作请求：是否允许执行。
func (e *CapabilityEngine) EvaluateAction(ctx context.Context, req ActionRequest) (*ActionVerdict, error) {
	model := e.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("capability_engine: ontology snapshot is nil")
	}

	// 查找 run
	run, err := e.runs.Get(ctx, req.RunID)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, fmt.Errorf("capability_engine: run %q not found", req.RunID)
	}
	if run.Status != schema.CapRunActive {
		return &ActionVerdict{
			Allowed: false,
			Verdict: "run_not_active",
			Reason:  fmt.Sprintf("能力运行实例状态为 %s，无法执行动作", run.Status),
		}, nil
	}

	// 查找 capability 定义
	var cap *schema.LegacyScenarioPolicyDef
	for i := range model.LegacyScenarioPolicies {
		if model.LegacyScenarioPolicies[i].ID == run.CapabilityID {
			cap = &model.LegacyScenarioPolicies[i]
			break
		}
	}
	if cap == nil {
		return nil, fmt.Errorf("capability_engine: capability %q not found in model", run.CapabilityID)
	}

	// 查找 action_contract
	for _, ac := range cap.Actions {
		if ac.Action != req.Action {
			continue
		}
		switch ac.Verdict {
		case schema.VerdictHardBlock:
			return &ActionVerdict{
				Allowed:          false,
				Verdict:          "hard_block",
				Reason:           ac.Reason,
				EvidenceRequired: nil,
			}, nil

		case schema.VerdictApprovalRequired:
			return &ActionVerdict{
				Allowed:          false,
				Verdict:          "approval_required",
				Reason:           fmt.Sprintf("需要 %s 审批", ac.Approver),
				Approver:         ac.Approver,
				EvidenceRequired: ac.ApprovalEvidence,
			}, nil

		case schema.VerdictAllowed:
			// 检查 preconditions
			if len(ac.Preconditions) > 0 {
				unmet := e.checkPreconditions(ac.Preconditions, req.Context)
				if len(unmet) > 0 {
					return &ActionVerdict{
						Allowed:            false,
						Verdict:            "precondition_unmet",
						Reason:             fmt.Sprintf("前提条件未满足: %v", unmet),
						UnmetPreconditions: unmet,
						OnFail:             ac.OnPreconditionFail,
					}, nil
				}
			}
			return &ActionVerdict{
				Allowed:          true,
				Verdict:          "allowed",
				EvidenceRequired: ac.EvidenceOnExecute,
			}, nil
		}
	}

	// 未在 action_contracts 中声明的动作 —— 不变式 I-6 强制点。
	//
	// 目标态是拒绝（闭合世界）。当前按 undeclaredMode 分级：
	// Observe 放行但标记并采集，Enforce 直接拒绝。
	if e.undeclaredMode == UndeclaredEnforce {
		return &ActionVerdict{
			Allowed: false,
			Verdict: "denied_not_declared",
			Reason:  fmt.Sprintf("动作 %q 未在能力 %q 的 action_contracts 中声明，按平台不变式 I-6 拒绝", req.Action, cap.ID),
		}, nil
	}
	if e.undeclaredObserver != nil {
		e.undeclaredObserver.ObserveUndeclaredAction(ctx, cap.ID, req.Action)
	}
	return &ActionVerdict{
		Allowed: true,
		Verdict: "not_declared_observed",
		Reason:  fmt.Sprintf("动作 %q 未在能力 %q 的 action_contracts 中声明；当前为观察模式放行，切 Enforce 后将被拒绝", req.Action, cap.ID),
	}, nil
}

func (e *CapabilityEngine) checkPreconditions(preconditions []schema.CapPrecondition, ctx map[string]any) []string {
	var unmet []string
	for _, pc := range preconditions {
		val, ok := ctx[pc.Field]
		if !ok {
			unmet = append(unmet, pc.Field)
			continue
		}
		switch pc.Operator {
		case "eq", "":
			if fmt.Sprintf("%v", val) != fmt.Sprintf("%v", pc.Value) {
				unmet = append(unmet, pc.Field)
			}
		case "in":
			// Phase 1: 简化 — 只检查值存在
			if val == nil || val == "" {
				unmet = append(unmet, pc.Field)
			}
		case "not_null":
			if val == nil || val == "" {
				unmet = append(unmet, pc.Field)
			}
		case "true":
			if val != true && val != "true" {
				unmet = append(unmet, pc.Field)
			}
		}
	}
	return unmet
}

// buildAvailableActions 从能力声明中提取可用动作列表（供 AI context）。
func (e *CapabilityEngine) buildAvailableActions(cap *schema.LegacyScenarioPolicyDef) []AvailableAction {
	var actions []AvailableAction
	for _, ac := range cap.Actions {
		aa := AvailableAction{
			Action:  ac.Action,
			Verdict: ac.Verdict,
		}
		if ac.Verdict == schema.VerdictHardBlock {
			aa.Blocked = true
			aa.Reason = ac.Reason
		}
		if ac.Verdict == schema.VerdictApprovalRequired {
			aa.NeedsApproval = true
			aa.Approver = ac.Approver
		}
		actions = append(actions, aa)
	}
	return actions
}

// --- 请求/响应类型 ---

// CapabilityEvent 触发能力路由的业务事件。
type CapabilityEvent struct {
	EventID     string         `json:"event_id"`
	EventType   string         `json:"event_type"`
	EntityType  string         `json:"entity_type"`
	EntityID    string         `json:"entity_id"`
	EntityState string         `json:"entity_state,omitempty"`
	Properties  map[string]any `json:"properties,omitempty"`
}

// CapabilityRouteResult 路由结果。
type CapabilityRouteResult struct {
	Matched      bool                   `json:"matched"`
	CapabilityID string                 `json:"capability_id,omitempty"`
	RunID        string                 `json:"run_id,omitempty"`
	Reason       string                 `json:"reason,omitempty"`
	ContextView  *CapabilityContextView `json:"context_view,omitempty"`
	Actions      []AvailableAction      `json:"actions,omitempty"`
}

// CapabilityContextView 投影后的 AI 可见视图。
type CapabilityContextView struct {
	CapabilityID string         `json:"capability_id"`
	RunFacts     map[string]any `json:"facts"`
	Missing      []string       `json:"missing"`
	Policy       []string       `json:"policy"`
}

// ActionRequest 动作裁决请求。
type ActionRequest struct {
	RunID   string         `json:"run_id"`
	Action  string         `json:"action"`
	Context map[string]any `json:"context,omitempty"` // 当前上下文（用于 precondition 评估）
}

// ActionVerdict 动作裁决结果。
type ActionVerdict struct {
	Allowed bool `json:"allowed"`
	// Verdict 取值：allowed / hard_block / approval_required / precondition_unmet
	// / run_not_active / not_declared_observed / denied_not_declared
	Verdict            string   `json:"verdict"`
	Reason             string   `json:"reason,omitempty"`
	Approver           string   `json:"approver,omitempty"`
	EvidenceRequired   []string `json:"evidence_required,omitempty"`
	UnmetPreconditions []string `json:"unmet_preconditions,omitempty"`
	OnFail             string   `json:"on_fail,omitempty"` // hold_until_satisfied/reject/prompt_user
}

// AvailableAction 可用动作摘要（投影进 AI context）。
type AvailableAction struct {
	Action        string `json:"action"`
	Verdict       string `json:"verdict"`
	Blocked       bool   `json:"blocked,omitempty"`
	Reason        string `json:"reason,omitempty"`
	NeedsApproval bool   `json:"needs_approval,omitempty"`
	Approver      string `json:"approver,omitempty"`
}
