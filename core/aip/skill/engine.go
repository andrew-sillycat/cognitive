package skill

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// OAGClient 技能执行所需的 OAG 查询能力。
type OAGClient interface {
	Lookup(ctx context.Context, entityID string) (map[string]any, error)
	Search(ctx context.Context, entityType string, filter map[string]any) ([]map[string]any, error)
	Neighborhood(ctx context.Context, entityID, relation string) ([]map[string]any, error)
}

// LogicEvaluator 事理计算能力（纯规则，确定性）。
type LogicEvaluator interface {
	Eval(ctx context.Context, logicRef string, inputs map[string]any) (map[string]any, error)
}

// LLMEvaluator LLM 推理能力 — 由框架层注入，harvest 不持有 LLM。
// prompt 是已渲染好的完整提示词，outputSchema 约束返回格式。
type LLMEvaluator interface {
	Eval(ctx context.Context, prompt string, outputSchema map[string]OutputFieldDef) (map[string]any, error)
}

// Engine 业务能力执行引擎。
type Engine struct {
	packs    map[string]*SkillPack
	handlers map[string]NativeHandler
}

// NewEngine 创建空引擎，需调用 Load 加载技能包。
func NewEngine() *Engine {
	return &Engine{packs: make(map[string]*SkillPack), handlers: make(map[string]NativeHandler)}
}

// RegisterNativeHandler binds a declarative Skill runtime.handler to code.
// Registration is explicit so loading YAML never grants code execution by itself.
func (e *Engine) RegisterNativeHandler(name string, handler NativeHandler) error {
	name = strings.TrimSpace(name)
	if name == "" || handler == nil {
		return fmt.Errorf("skill native handler name and implementation are required")
	}
	if _, exists := e.handlers[name]; exists {
		return fmt.Errorf("skill native handler %q already registered", name)
	}
	e.handlers[name] = handler
	return nil
}

// RegisterExplicit binds a compiled, page-only Skill to its native handler.
// These bindings never participate in the general keyword matcher.
func (e *Engine) RegisterExplicit(pack SkillPack, handler NativeHandler) error {
	if pack.ID == "" || pack.Name == "" || e.packs[pack.ID] != nil {
		return fmt.Errorf("invalid or duplicate skill %q", pack.ID)
	}
	pack.Runtime = SkillRuntime{Handler: pack.ID, Invocation: "explicit"}
	if err := e.RegisterNativeHandler(pack.ID, handler); err != nil {
		return err
	}
	e.packs[pack.ID] = &pack
	return nil
}

// Load 从目录加载技能包。
func (e *Engine) Load(dir string) error {
	packs, err := LoadPacks(dir)
	if err != nil {
		return err
	}
	for id, pack := range packs {
		e.packs[id] = pack
	}
	return nil
}

// PackCount 返回已加载的技能包数量。
func (e *Engine) PackCount() int {
	return len(e.packs)
}

// Packs 返回所有已加载的技能包（用于注入意图路由等）。
func (e *Engine) Packs() map[string]*SkillPack {
	return e.packs
}

// RuntimeReady reports whether a loaded Skill has all explicitly required
// native runtime bindings. Declarative step-based Skills are ready once loaded;
// a Skill naming runtime.handler is ready only after that handler is registered.
func (e *Engine) RuntimeReady(skillID string) bool {
	pack, ok := e.packs[skillID]
	if !ok {
		return false
	}
	if strings.TrimSpace(pack.Runtime.Handler) == "" {
		return true
	}
	_, ok = e.handlers[pack.Runtime.Handler]
	return ok
}

// Match 检查查询文本是否命中某个技能的 triggers。
// 返回匹配的 skillID、置信度和是否命中。
func (e *Engine) Match(query string) (skillID string, confidence float64, ok bool) {
	query = strings.ToLower(query)
	var bestID string
	var bestScore float64

	for id, pack := range e.packs {
		if pack.Runtime.Invocation == "explicit" {
			continue
		}
		for _, trigger := range pack.Triggers {
			if strings.Contains(query, strings.ToLower(trigger)) {
				// 更长的 trigger 匹配优先级更高
				score := float64(len(trigger)) / float64(len(query)+1)
				if score > bestScore {
					bestScore = score
					bestID = id
				}
			}
		}
	}

	if bestID == "" {
		return "", 0, false
	}
	// 归一化到 [0.5, 1.0] 区间
	confidence = 0.5 + bestScore*0.5
	if confidence > 1.0 {
		confidence = 1.0
	}
	return bestID, confidence, true
}

// Execute 执行指定技能，返回结构化结果。
func (e *Engine) Execute(ctx context.Context, skillID string, target SkillTarget, oag OAGClient, logic LogicEvaluator, llm ...LLMEvaluator) (*SkillResult, error) {
	return e.ExecuteRequest(ctx, skillID, SkillExecutionRequest{Target: target}, oag, logic, llm...)
}

// ExecuteRequest supports payload-oriented Skills while preserving the legacy
// target-oriented Execute entrypoint.
func (e *Engine) ExecuteRequest(ctx context.Context, skillID string, request SkillExecutionRequest, oag OAGClient, logic LogicEvaluator, llm ...LLMEvaluator) (*SkillResult, error) {
	pack, ok := e.packs[skillID]
	if !ok {
		return nil, fmt.Errorf("skill not found: %s", skillID)
	}

	// 校验 target entity_type
	if pack.Input.Target.Required && request.Target.EntityType != pack.Input.Target.EntityType {
		return nil, fmt.Errorf("skill %s requires target type %s, got %s", skillID, pack.Input.Target.EntityType, request.Target.EntityType)
	}
	if err := validatePayload(pack.Input.Payload, request.Payload); err != nil {
		return nil, fmt.Errorf("skill %s payload: %w", skillID, err)
	}

	result := &SkillResult{
		SkillID:    skillID,
		Target:     request.Target,
		Output:     make(map[string]any),
		Governance: GovernanceState{Mode: pack.Governance.Mode, PendingAction: pack.Governance.ConfirmAction, Status: "awaiting_confirmation"},
		ExecutedAt: time.Now(),
	}
	if pack.Runtime.Handler != "" {
		return e.executeNativeHandler(ctx, pack, request, result)
	}

	// 按步骤顺序执行
	stepResults := make(map[string]any) // stepID → 执行结果
	for _, step := range pack.Steps {
		start := time.Now()
		var stepResult any
		var err error

		switch step.Type {
		case "oag_query":
			stepResult, err = e.executeOAGStep(ctx, step, request.Target, oag)
		case "logic_eval":
			stepResult, err = e.executeLogicStep(ctx, step, stepResults, logic)
		case "llm_eval":
			var llmClient LLMEvaluator
			if len(llm) > 0 && llm[0] != nil {
				llmClient = llm[0]
			}
			stepResult, err = e.executeLLMStep(ctx, step, stepResults, pack.Output, llmClient)
		default:
			err = fmt.Errorf("unknown step type: %s", step.Type)
		}

		trace := StepTrace{StepID: step.ID, Type: step.Type, Duration: time.Since(start).Milliseconds()}
		if err != nil {
			trace.Error = err.Error()
			result.Steps = append(result.Steps, trace)
			// 继续执行后续步骤（非致命错误）
			continue
		}
		result.Steps = append(result.Steps, trace)
		stepResults[step.ID] = stepResult
	}

	// 最后一个 eval 步骤（logic_eval 或 llm_eval）的结果作为 output
	for i := len(pack.Steps) - 1; i >= 0; i-- {
		if pack.Steps[i].Type == "logic_eval" || pack.Steps[i].Type == "llm_eval" {
			if out, ok := stepResults[pack.Steps[i].ID]; ok {
				if m, ok := out.(map[string]any); ok {
					result.Output = m
				}
			}
			break
		}
	}

	// 构建证据
	if pack.Evidence == "required" {
		for stepID, data := range stepResults {
			result.Evidence = append(result.Evidence, EvidenceItem{
				StepRef: stepID,
				Field:   "result",
				Value:   data,
				Source:  "oag",
			})
		}
	}

	return result, nil
}

func (e *Engine) executeNativeHandler(ctx context.Context, pack *SkillPack, request SkillExecutionRequest, result *SkillResult) (*SkillResult, error) {
	handler, ok := e.handlers[pack.Runtime.Handler]
	if !ok {
		return nil, fmt.Errorf("skill %s native handler %q is not registered", pack.ID, pack.Runtime.Handler)
	}
	start := time.Now()
	nativeResult, err := handler.Execute(ctx, NativeHandlerRequest{
		SkillID: pack.ID,
		Target:  request.Target,
		Payload: request.Payload,
	})
	if err != nil {
		return nil, fmt.Errorf("skill %s native handler %q: %w", pack.ID, pack.Runtime.Handler, err)
	}
	if nativeResult == nil {
		return nil, fmt.Errorf("skill %s native handler %q returned nil result", pack.ID, pack.Runtime.Handler)
	}
	result.Output = nativeResult.Output
	if result.Output == nil {
		result.Output = make(map[string]any)
	}
	result.Evidence = nativeResult.Evidence
	result.Steps = nativeResult.Steps
	if len(result.Steps) == 0 {
		result.Steps = []StepTrace{{
			StepID: pack.Runtime.Handler, Type: "native_handler", Duration: time.Since(start).Milliseconds(),
		}}
	}
	if pack.Evidence == "required" && len(result.Evidence) == 0 {
		return nil, fmt.Errorf("skill %s requires evidence but native handler returned none", pack.ID)
	}
	return result, nil
}

func validatePayload(definition map[string]PayloadFieldDef, payload map[string]any) error {
	for name, field := range definition {
		value, exists := payload[name]
		if field.Required && (!exists || value == nil) {
			return fmt.Errorf("required field %q is missing", name)
		}
		if !exists || value == nil || field.Type == "" {
			continue
		}
		valid := false
		switch field.Type {
		case "string":
			_, valid = value.(string)
		case "object":
			_, valid = value.(map[string]any)
		case "array":
			kind := reflect.TypeOf(value).Kind()
			valid = kind == reflect.Slice || kind == reflect.Array
		case "number":
			switch value.(type) {
			case int, int32, int64, float32, float64:
				valid = true
			}
		case "boolean":
			_, valid = value.(bool)
		default:
			return fmt.Errorf("field %q declares unsupported type %q", name, field.Type)
		}
		if !valid {
			return fmt.Errorf("field %q must be %s", name, field.Type)
		}
	}
	return nil
}

func (e *Engine) executeOAGStep(ctx context.Context, step SkillStep, target SkillTarget, oag OAGClient) (any, error) {
	if oag == nil {
		return nil, fmt.Errorf("oag client not available")
	}

	// 解析 select 字段列表（可选，不声明则返回全部）
	var selectFields []string
	if sel, ok := step.Query["select"]; ok {
		if arr, ok := sel.([]any); ok {
			for _, item := range arr {
				if s, ok := item.(string); ok {
					selectFields = append(selectFields, s)
				}
			}
		}
	}

	queryType, _ := step.Query["type"].(string)
	switch queryType {
	case "object_lookup":
		result, err := oag.Lookup(ctx, target.EntityID)
		if err != nil {
			return nil, err
		}
		return projectFields(result, selectFields), nil
	case "object_search":
		entityType, _ := step.Query["entity_type"].(string)
		filter := make(map[string]any)
		if f, ok := step.Query["filter"].(map[string]any); ok {
			for k, v := range f {
				if s, ok := v.(string); ok && s == "$target.id" {
					filter[k] = target.EntityID
				} else {
					filter[k] = v
				}
			}
		}
		results, err := oag.Search(ctx, entityType, filter)
		if err != nil {
			return nil, err
		}
		return projectList(results, selectFields), nil
	case "neighborhood":
		relation, _ := step.Query["relation"].(string)
		results, err := oag.Neighborhood(ctx, target.EntityID, relation)
		if err != nil {
			return nil, err
		}
		return projectList(results, selectFields), nil
	default:
		return nil, fmt.Errorf("unknown oag query type: %s", queryType)
	}
}

// projectFields 只保留 select 声明的字段，未声明则返回全部。
func projectFields(data map[string]any, fields []string) map[string]any {
	if len(fields) == 0 || data == nil {
		return data
	}
	projected := make(map[string]any, len(fields))
	for _, f := range fields {
		if v, ok := data[f]; ok {
			projected[f] = v
		}
	}
	return projected
}

// projectList 对列表中的每个元素做属性投影。
func projectList(list []map[string]any, fields []string) []map[string]any {
	if len(fields) == 0 {
		return list
	}
	result := make([]map[string]any, len(list))
	for i, item := range list {
		result[i] = projectFields(item, fields)
	}
	return result
}

func (e *Engine) executeLogicStep(ctx context.Context, step SkillStep, priorResults map[string]any, logic LogicEvaluator) (any, error) {
	if logic == nil {
		return nil, fmt.Errorf("logic evaluator not available")
	}

	inputs := make(map[string]any)
	for _, ref := range step.InputRefs {
		inputs[ref] = priorResults[ref]
	}
	return logic.Eval(ctx, step.LogicRef, inputs)
}

func (e *Engine) executeLLMStep(ctx context.Context, step SkillStep, priorResults map[string]any, output SkillOutput, llm LLMEvaluator) (any, error) {
	if llm == nil {
		return nil, fmt.Errorf("llm evaluator not available")
	}

	// 渲染 prompt：把 {{step-id}} 占位符替换为前序步骤结果
	rendered := step.Prompt
	for _, ref := range step.InputRefs {
		placeholder := "{{" + ref + "}}"
		data := priorResults[ref]
		rendered = strings.ReplaceAll(rendered, placeholder, fmt.Sprintf("%v", data))
	}

	return llm.Eval(ctx, rendered, output.Schema)
}
