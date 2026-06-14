package skill

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// OAGClient 技能执行所需的 OAG 查询能力。
type OAGClient interface {
	Lookup(ctx context.Context, entityID string) (map[string]any, error)
	Search(ctx context.Context, entityType string, filter map[string]any) ([]map[string]any, error)
	Neighborhood(ctx context.Context, entityID, relation string) ([]map[string]any, error)
}

// LogicEvaluator 事理计算能力（只读）。
type LogicEvaluator interface {
	Eval(ctx context.Context, logicRef string, inputs map[string]any) (map[string]any, error)
}

// Engine 业务能力执行引擎。
type Engine struct {
	packs map[string]*SkillPack
}

// NewEngine 创建空引擎，需调用 Load 加载技能包。
func NewEngine() *Engine {
	return &Engine{packs: make(map[string]*SkillPack)}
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

// Match 检查查询文本是否命中某个技能的 triggers。
// 返回匹配的 skillID、置信度和是否命中。
func (e *Engine) Match(query string) (skillID string, confidence float64, ok bool) {
	query = strings.ToLower(query)
	var bestID string
	var bestScore float64

	for id, pack := range e.packs {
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
func (e *Engine) Execute(ctx context.Context, skillID string, target SkillTarget, oag OAGClient, logic LogicEvaluator) (*SkillResult, error) {
	pack, ok := e.packs[skillID]
	if !ok {
		return nil, fmt.Errorf("skill not found: %s", skillID)
	}

	// 校验 target entity_type
	if pack.Input.Target.Required && target.EntityType != pack.Input.Target.EntityType {
		return nil, fmt.Errorf("skill %s requires target type %s, got %s", skillID, pack.Input.Target.EntityType, target.EntityType)
	}

	result := &SkillResult{
		SkillID:    skillID,
		Target:     target,
		Output:     make(map[string]any),
		Governance: GovernanceState{Mode: pack.Governance.Mode, PendingAction: pack.Governance.ConfirmAction, Status: "awaiting_confirmation"},
		ExecutedAt: time.Now(),
	}

	// 按步骤顺序执行
	stepResults := make(map[string]any) // stepID → 执行结果
	for _, step := range pack.Steps {
		start := time.Now()
		var stepResult any
		var err error

		switch step.Type {
		case "oag_query":
			stepResult, err = e.executeOAGStep(ctx, step, target, oag)
		case "logic_eval":
			stepResult, err = e.executeLogicStep(ctx, step, stepResults, logic)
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

	// 最后一个 logic_eval 步骤的结果作为 output
	for i := len(pack.Steps) - 1; i >= 0; i-- {
		if pack.Steps[i].Type == "logic_eval" {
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

func (e *Engine) executeOAGStep(ctx context.Context, step SkillStep, target SkillTarget, oag OAGClient) (any, error) {
	if oag == nil {
		return nil, fmt.Errorf("oag client not available")
	}

	queryType, _ := step.Query["type"].(string)
	switch queryType {
	case "object_lookup":
		return oag.Lookup(ctx, target.EntityID)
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
		return oag.Search(ctx, entityType, filter)
	case "neighborhood":
		relation, _ := step.Query["relation"].(string)
		return oag.Neighborhood(ctx, target.EntityID, relation)
	default:
		return nil, fmt.Errorf("unknown oag query type: %s", queryType)
	}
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

