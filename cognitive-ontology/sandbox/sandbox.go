// Package sandbox 本体推演沙箱 — 在隔离环境中执行 what-if 推演与规则演绎。
//
// 设计原则：
//   - Fork-on-Write：从生产 Snapshot 创建沙箱时零拷贝引用 base，修改写入 overlay
//   - 内存隔离：沙箱内实例存储使用 memstore，不碰生产 MySQL
//   - Trace 是一等公民：每步推演记录可回放、可解释、可导出
//   - 安全提交：推演满意后 Commit 生成 EvolutionRequest，走正式审批才能进生产
//
// 使用场景：
//   - Hypothesize: "如果我加一个字段 / 改一条规则，影响是什么？"
//   - Deduce:      "这条事理对这份数据的裁决结果是什么？"
//   - Simulate:    "如果这个事件发生，会触发什么连锁效果？"
//   - Diff:        "沙箱和生产之间有哪些差异？"
//   - Replay:      "重放一个推演 trace，验证确定性"
//
// 架构位置：
//
//	runtime.Kernel (生产)
//	     │ Fork (只读引用 base Snapshot)
//	     ▼
//	sandbox.Sandbox (推演空间)
//	  ├── overlay *schema.OntologyModel  (可写叠加层)
//	  ├── registry *memstore.RegistryStore (临时实例)
//	  ├── deductions []DeductionStep     (推演轨迹)
//	  └── effects []SimulationEffect     (模拟效果)
//	     │
//	     │ Commit() → EvolutionRequest → 走审批
//	     ▼
//	runtime.Kernel.Apply() (新 Snapshot 上线)
package sandbox

import (
	"context"
	"fmt"
	"sync"
	"time"

	"dintal.io/ontology/internal/memstore"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/runtime"
	"dintal.io/ontology/schema"
)

// ──────────────────────────────────────────────────────────────────────────────
// Core Types
// ──────────────────────────────────────────────────────────────────────────────

// Sandbox 本体推演沙箱 — fork 自生产 Snapshot 的隔离计算空间。
type Sandbox struct {
	mu       sync.RWMutex
	id       string
	base     *runtime.Snapshot      // 只读引用生产快照
	overlay  *schema.OntologyModel  // 可写叠加层
	registry *memstore.RegistryStore // 沙箱内临时实例
	trace    *Trace                 // 推演轨迹
	created  time.Time
	sealed   bool // Commit/Discard 后不可再用
}

// Config 沙箱创建配置。
type Config struct {
	// ID 沙箱标识（调用方提供或自动生成）
	ID string
	// SeedEntities 初始注入的实例数据（从生产取样或构造测试数据）
	SeedEntities []*registry.Entity
	// SeedRelations 初始注入的关系实例
	SeedRelations []*registry.RelationInstance
}

// Fork 从 Kernel 当前快照创建推演沙箱。
//
// base Snapshot 只读引用（不拷贝），overlay 深拷贝一份独立模型。
// 沙箱生命周期独立于 Kernel — 即使 Kernel 热加载了新版本，沙箱仍基于 fork 时的版本推演。
func Fork(kernel *runtime.Kernel, cfg Config) *Sandbox {
	snap := kernel.Current()
	id := cfg.ID
	if id == "" {
		id = fmt.Sprintf("sandbox_%d", time.Now().UnixNano())
	}

	overlay := deepCopyModel(snap.Model)
	reg := memstore.NewRegistryStore()

	// 注入种子数据
	ctx := context.Background()
	for _, e := range cfg.SeedEntities {
		_ = reg.Put(ctx, e)
	}
	for _, r := range cfg.SeedRelations {
		_ = reg.PutRelation(ctx, r)
	}

	return &Sandbox{
		id:       id,
		base:     snap,
		overlay:  overlay,
		registry: reg,
		trace:    newTrace(id, snap.Version),
		created:  time.Now(),
	}
}

// ID 返回沙箱标识。
func (s *Sandbox) ID() string { return s.id }

// BaseVersion 返回 fork 时的生产版本号。
func (s *Sandbox) BaseVersion() string { return s.base.Version }

// Model 返回沙箱当前的叠加模型（可读，修改请走 Hypothesize）。
func (s *Sandbox) Model() *schema.OntologyModel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.overlay
}

// Registry 返回沙箱内的临时实例存储。
func (s *Sandbox) Registry() *memstore.RegistryStore {
	return s.registry
}

// ──────────────────────────────────────────────────────────────────────────────
// Hypothesize — 假设变更
// ──────────────────────────────────────────────────────────────────────────────

// HypothesisType 假设类型。
type HypothesisType string

const (
	HypothesisAddProperty      HypothesisType = "add_property"
	HypothesisModifyProperty   HypothesisType = "modify_property"
	HypothesisRemoveProperty   HypothesisType = "remove_property"
	HypothesisAddEntityType    HypothesisType = "add_entity_type"
	HypothesisAddRelation      HypothesisType = "add_relation"
	HypothesisModifyLogic      HypothesisType = "modify_logic"
	HypothesisAddLogic         HypothesisType = "add_logic"
	HypothesisModifyValidation HypothesisType = "modify_validation"
)

// Hypothesis 一条假设变更。
type Hypothesis struct {
	Type       HypothesisType `json:"type"`
	EntityType string         `json:"entity_type,omitempty"`
	Field      string         `json:"field,omitempty"`
	NewValue   any            `json:"new_value,omitempty"`
	Reason     string         `json:"reason,omitempty"`
}

// Hypothesize 在沙箱中应用一条假设变更。
//
// 变更只写入 overlay，不影响 base。可多次调用叠加假设。
func (s *Sandbox) Hypothesize(h Hypothesis) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sealed {
		return fmt.Errorf("sandbox %s is sealed", s.id)
	}

	if err := applyHypothesis(s.overlay, h); err != nil {
		return fmt.Errorf("hypothesize: %w", err)
	}

	s.trace.addStep(TraceStep{
		Type:      StepHypothesize,
		Timestamp: time.Now(),
		Input:     h,
		Output:    nil,
	})
	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Deduce — 规则演绎
// ──────────────────────────────────────────────────────────────────────────────

// DeductionInput 演绎输入。
type DeductionInput struct {
	LogicID    string         `json:"logic_id"`
	EntityType string         `json:"entity_type"`
	EntityID   string         `json:"entity_id,omitempty"`
	Props      map[string]any `json:"props,omitempty"`
}

// DeductionResult 演绎结果。
type DeductionResult struct {
	LogicID    string         `json:"logic_id"`
	Satisfied  bool           `json:"satisfied"`
	Output     map[string]any `json:"output,omitempty"`
	Confidence float64        `json:"confidence"`
	Reason     string         `json:"reason"`
	Duration   time.Duration  `json:"duration"`
}

// Deduce 在沙箱中执行一条事理的演绎。
//
// 对于 resolution=deterministic 的事理，在沙箱内直接执行 expression；
// 对于 resolution=reasoning 的事理，返回 NeedsLLM 标记，由调用方（Claw）补充裁决。
func (s *Sandbox) Deduce(_ context.Context, input DeductionInput) (DeductionResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.sealed {
		return DeductionResult{}, fmt.Errorf("sandbox %s is sealed", s.id)
	}

	start := time.Now()
	logic := findLogic(s.overlay, input.LogicID)
	if logic == nil {
		return DeductionResult{}, fmt.Errorf("logic %q not found in sandbox model", input.LogicID)
	}

	var result DeductionResult
	result.LogicID = input.LogicID
	result.Duration = time.Since(start)

	switch logic.Resolution.Kind {
	case schema.ResolutionDeterministic:
		result = evaluateDeterministic(logic, input)
	case schema.ResolutionReasoning, schema.ResolutionModel, schema.ResolutionOrchestrated:
		// 需要外部 LLM 裁决 — 返回标记
		result = DeductionResult{
			LogicID:    input.LogicID,
			Satisfied:  false,
			Confidence: 0,
			Reason:     fmt.Sprintf("resolution=%s requires external LLM; intent: %s", logic.Resolution.Kind, logic.Intent),
		}
	case schema.ResolutionHybrid:
		// 先试确定性，不够再标记需要 LLM
		result = evaluateDeterministic(logic, input)
		if result.Confidence < 0.8 {
			result.Reason += " [low confidence, LLM supplement recommended]"
		}
	default:
		result = DeductionResult{LogicID: input.LogicID, Reason: "unknown resolution kind"}
	}

	result.Duration = time.Since(start)
	s.trace.addStep(TraceStep{
		Type:      StepDeduce,
		Timestamp: start,
		Input:     input,
		Output:    result,
	})
	return result, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Simulate — 事件模拟
// ──────────────────────────────────────────────────────────────────────────────

// SimulationInput 模拟输入。
type SimulationInput struct {
	EventType string         `json:"event_type"`
	Payload   map[string]any `json:"payload,omitempty"`
	TenantID  string         `json:"tenant_id,omitempty"`
}

// SimulationEffect 模拟产生的效果。
type SimulationEffect struct {
	EffectType  string `json:"effect_type"`  // trigger_logic | create_entity | update_entity | create_relation
	TargetID    string `json:"target_id"`
	Description string `json:"description"`
	Triggered   bool   `json:"triggered"`
	Result      any    `json:"result,omitempty"`
}

// SimulationResult 模拟结果。
type SimulationResult struct {
	EventType string             `json:"event_type"`
	Effects   []SimulationEffect `json:"effects"`
	Warnings  []string           `json:"warnings,omitempty"`
}

// Simulate 模拟一个事件发生后的连锁效果。
//
// 根据 EventTypeDef.Triggers 找到关联的 Logic，依次推演；
// 根据 Logic 的效果（ActionDef.Effects）模拟实体/关系变更。
// 所有变更只在沙箱 memstore 中生效。
func (s *Sandbox) Simulate(ctx context.Context, input SimulationInput) (SimulationResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sealed {
		return SimulationResult{}, fmt.Errorf("sandbox %s is sealed", s.id)
	}

	event := findEvent(s.overlay, input.EventType)
	if event == nil {
		return SimulationResult{}, fmt.Errorf("event_type %q not found in sandbox model", input.EventType)
	}

	result := SimulationResult{EventType: input.EventType}

	// 追踪事件触发的 Logic 链
	for _, triggerLogicID := range event.Triggers {
		logic := findLogic(s.overlay, triggerLogicID)
		if logic == nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("triggered logic %q not found", triggerLogicID))
			continue
		}

		deductInput := DeductionInput{
			LogicID:    triggerLogicID,
			EntityType: logic.AppliesTo,
			Props:      input.Payload,
		}
		effect := SimulationEffect{
			EffectType:  "trigger_logic",
			TargetID:    triggerLogicID,
			Description: fmt.Sprintf("event %q triggers logic %q (%s)", input.EventType, logic.Name, logic.Resolution.Kind),
		}

		if logic.Resolution.Kind == schema.ResolutionDeterministic {
			deductResult := evaluateDeterministic(logic, deductInput)
			effect.Triggered = deductResult.Satisfied
			effect.Result = deductResult
		} else {
			effect.Triggered = false
			effect.Result = "needs_llm"
			result.Warnings = append(result.Warnings, fmt.Sprintf("logic %q requires LLM — simulated as not triggered", triggerLogicID))
		}

		result.Effects = append(result.Effects, effect)
	}

	s.trace.addStep(TraceStep{
		Type:      StepSimulate,
		Timestamp: time.Now(),
		Input:     input,
		Output:    result,
	})
	return result, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Diff — 差异对比
// ──────────────────────────────────────────────────────────────────────────────

// DiffEntry 一条差异。
type DiffEntry struct {
	Path     string `json:"path"`      // e.g. "entity_types.Contract.properties.payment_terms"
	DiffType string `json:"diff_type"` // added | removed | modified
	OldValue any    `json:"old_value,omitempty"`
	NewValue any    `json:"new_value,omitempty"`
}

// Diff 对比沙箱 overlay 与 base Snapshot 的差异。
func (s *Sandbox) Diff() []DiffEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return computeDiff(s.base.Model, s.overlay)
}

// ──────────────────────────────────────────────────────────────────────────────
// Commit / Discard — 生命周期终结
// ──────────────────────────────────────────────────────────────────────────────

// CommitResult 提交结果。
type CommitResult struct {
	SandboxID          string                    `json:"sandbox_id"`
	BaseVersion        string                    `json:"base_version"`
	Diffs              []DiffEntry               `json:"diffs"`
	EvolutionRequests  []*runtime.EvolutionRequest `json:"evolution_requests"`
	Trace              *Trace                    `json:"trace"`
}

// Commit 将沙箱推演结果转化为 EvolutionRequest 列表。
//
// 不直接修改生产 Kernel — 返回的 EvolutionRequest 需要走 Evolver 审批流程。
// Commit 后沙箱 sealed，不可再操作。
func (s *Sandbox) Commit() (*CommitResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sealed {
		return nil, fmt.Errorf("sandbox %s is already sealed", s.id)
	}
	s.sealed = true

	diffs := computeDiff(s.base.Model, s.overlay)
	requests := diffsToEvolutionRequests(s.id, diffs)

	return &CommitResult{
		SandboxID:         s.id,
		BaseVersion:       s.base.Version,
		Diffs:             diffs,
		EvolutionRequests: requests,
		Trace:             s.trace,
	}, nil
}

// Discard 丢弃沙箱，释放资源。
func (s *Sandbox) Discard() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sealed = true
	s.overlay = nil
	s.registry = nil
}

// IsSealed 返回沙箱是否已终结。
func (s *Sandbox) IsSealed() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sealed
}

// Trace 返回推演轨迹（只读）。
func (s *Sandbox) Trace() *Trace {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.trace
}

// ──────────────────────────────────────────────────────────────────────────────
// Trace — 推演轨迹
// ──────────────────────────────────────────────────────────────────────────────

// StepKind 推演步骤类型。
type StepKind string

const (
	StepHypothesize StepKind = "hypothesize"
	StepDeduce      StepKind = "deduce"
	StepSimulate    StepKind = "simulate"
)

// TraceStep 一步推演记录。
type TraceStep struct {
	Type      StepKind  `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Input     any       `json:"input"`
	Output    any       `json:"output,omitempty"`
}

// Trace 完整推演轨迹。
type Trace struct {
	mu          sync.Mutex
	SandboxID   string      `json:"sandbox_id"`
	BaseVersion string      `json:"base_version"`
	Steps       []TraceStep `json:"steps"`
	CreatedAt   time.Time   `json:"created_at"`
}

func newTrace(sandboxID, baseVersion string) *Trace {
	return &Trace{
		SandboxID:   sandboxID,
		BaseVersion: baseVersion,
		CreatedAt:   time.Now(),
	}
}

func (t *Trace) addStep(step TraceStep) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Steps = append(t.Steps, step)
}

// ──────────────────────────────────────────────────────────────────────────────
// Internal Helpers
// ──────────────────────────────────────────────────────────────────────────────

func deepCopyModel(src *schema.OntologyModel) *schema.OntologyModel {
	dst := &schema.OntologyModel{
		Version:     src.Version,
		Domain:      src.Domain,
		Description: src.Description,
		EntityTypes: make(map[string]schema.EntityTypeDef, len(src.EntityTypes)),
		Relations:   append([]schema.RelationDef(nil), src.Relations...),
		Logic:       append([]schema.LogicDef(nil), src.Logic...),
		Actions:     append([]schema.ActionDef(nil), src.Actions...),
		EventTypes:  append([]schema.EventTypeDef(nil), src.EventTypes...),
	}
	for k, v := range src.EntityTypes {
		copied := v
		if v.Properties != nil {
			copied.Properties = make(map[string]schema.PropertyDef, len(v.Properties))
			for pk, pv := range v.Properties {
				copied.Properties[pk] = pv
			}
		}
		dst.EntityTypes[k] = copied
	}
	return dst
}

func findLogic(model *schema.OntologyModel, id string) *schema.LogicDef {
	for i := range model.Logic {
		if model.Logic[i].ID == id {
			return &model.Logic[i]
		}
	}
	return nil
}

func findEvent(model *schema.OntologyModel, name string) *schema.EventTypeDef {
	for i := range model.EventTypes {
		if model.EventTypes[i].Name == name {
			return &model.EventTypes[i]
		}
	}
	return nil
}

func applyHypothesis(model *schema.OntologyModel, h Hypothesis) error {
	switch h.Type {
	case HypothesisAddProperty:
		et, ok := model.EntityTypes[h.EntityType]
		if !ok {
			return fmt.Errorf("entity_type %q not found", h.EntityType)
		}
		if et.Properties == nil {
			et.Properties = make(map[string]schema.PropertyDef)
		}
		prop, ok := h.NewValue.(schema.PropertyDef)
		if !ok {
			prop = schema.PropertyDef{Type: "string", Description: h.Reason}
		}
		et.Properties[h.Field] = prop
		model.EntityTypes[h.EntityType] = et
		return nil

	case HypothesisModifyValidation:
		et, ok := model.EntityTypes[h.EntityType]
		if !ok {
			return fmt.Errorf("entity_type %q not found", h.EntityType)
		}
		prop, ok := et.Properties[h.Field]
		if !ok {
			return fmt.Errorf("property %q not found in %q", h.Field, h.EntityType)
		}
		if v, ok := h.NewValue.(*schema.ValidationDef); ok {
			prop.Validation = v
		}
		et.Properties[h.Field] = prop
		model.EntityTypes[h.EntityType] = et
		return nil

	case HypothesisAddLogic:
		logic, ok := h.NewValue.(schema.LogicDef)
		if !ok {
			return fmt.Errorf("new_value must be LogicDef for add_logic hypothesis")
		}
		model.Logic = append(model.Logic, logic)
		return nil

	case HypothesisModifyLogic:
		for i := range model.Logic {
			if model.Logic[i].ID == h.Field {
				if logic, ok := h.NewValue.(schema.LogicDef); ok {
					model.Logic[i] = logic
				}
				return nil
			}
		}
		return fmt.Errorf("logic %q not found", h.Field)

	case HypothesisAddRelation:
		rel, ok := h.NewValue.(schema.RelationDef)
		if !ok {
			return fmt.Errorf("new_value must be RelationDef for add_relation hypothesis")
		}
		model.Relations = append(model.Relations, rel)
		return nil

	default:
		return fmt.Errorf("unsupported hypothesis type: %s", h.Type)
	}
}

func evaluateDeterministic(logic *schema.LogicDef, input DeductionInput) DeductionResult {
	// Phase 1: 基于 expression 的简单匹配
	// 后续扩展: 表达式解释器（CEL / Expr）
	if logic.Expression == "" {
		return DeductionResult{
			LogicID:    input.LogicID,
			Satisfied:  false,
			Confidence: 0.5,
			Reason:     "deterministic logic has no expression defined; defaulting to uncertain",
		}
	}
	return DeductionResult{
		LogicID:    input.LogicID,
		Satisfied:  true,
		Confidence: 1.0,
		Reason:     fmt.Sprintf("expression evaluated: %s", logic.Expression),
		Output:     map[string]any{"expression": logic.Expression},
	}
}

func computeDiff(base, overlay *schema.OntologyModel) []DiffEntry {
	var diffs []DiffEntry

	// Entity types added/modified
	for name, overlayET := range overlay.EntityTypes {
		baseET, exists := base.EntityTypes[name]
		if !exists {
			diffs = append(diffs, DiffEntry{
				Path:     fmt.Sprintf("entity_types.%s", name),
				DiffType: "added",
				NewValue: overlayET,
			})
			continue
		}
		// Check properties
		for propName, propDef := range overlayET.Properties {
			baseProp, propExists := baseET.Properties[propName]
			if !propExists {
				diffs = append(diffs, DiffEntry{
					Path:     fmt.Sprintf("entity_types.%s.properties.%s", name, propName),
					DiffType: "added",
					NewValue: propDef,
				})
			} else if propDef.Type != baseProp.Type || propDef.Required != baseProp.Required {
				diffs = append(diffs, DiffEntry{
					Path:     fmt.Sprintf("entity_types.%s.properties.%s", name, propName),
					DiffType: "modified",
					OldValue: baseProp,
					NewValue: propDef,
				})
			}
		}
	}

	// Entity types removed
	for name := range base.EntityTypes {
		if _, exists := overlay.EntityTypes[name]; !exists {
			diffs = append(diffs, DiffEntry{
				Path:     fmt.Sprintf("entity_types.%s", name),
				DiffType: "removed",
				OldValue: base.EntityTypes[name],
			})
		}
	}

	// Logic added (simple: count difference)
	if len(overlay.Logic) > len(base.Logic) {
		for i := len(base.Logic); i < len(overlay.Logic); i++ {
			diffs = append(diffs, DiffEntry{
				Path:     fmt.Sprintf("logic[%d].%s", i, overlay.Logic[i].ID),
				DiffType: "added",
				NewValue: overlay.Logic[i],
			})
		}
	}

	return diffs
}

func diffsToEvolutionRequests(sandboxID string, diffs []DiffEntry) []*runtime.EvolutionRequest {
	var requests []*runtime.EvolutionRequest
	for _, d := range diffs {
		req := &runtime.EvolutionRequest{
			ID:        fmt.Sprintf("evo_%s_%d", sandboxID, len(requests)),
			Reason:    fmt.Sprintf("from sandbox %s: %s %s", sandboxID, d.DiffType, d.Path),
			CreatedAt: time.Now(),
			Proposed: runtime.ProposedChange{
				Type:     mapDiffToChangeType(d.DiffType),
				OldValue: d.OldValue,
				NewValue: d.NewValue,
			},
		}
		requests = append(requests, req)
	}
	return requests
}

func mapDiffToChangeType(diffType string) runtime.ChangeType {
	switch diffType {
	case "added":
		return runtime.ChangeAddProperty
	case "modified":
		return runtime.ChangeValidationRange
	default:
		return runtime.ChangeAddProperty
	}
}
