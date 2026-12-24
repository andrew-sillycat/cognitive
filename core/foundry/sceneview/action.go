package sceneview

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type actionPlan struct {
	definition schema.ActionDef
	conditions [][]string
	gates      []gate
}
type gate struct {
	Option   CheckOption
	Expect   bool
	Bindings map[string]string
}

var conditionPattern = regexp.MustCompile(`^(!?)\s*([A-Za-z_][A-Za-z0-9_]*)(?:\s*(>=|<=|>|<|==|!=)\s*(-?[0-9]+(?:\.[0-9]+)?|'[^']*'|true|false))?$`)

func (entity Entity) actionDefinition(model *schema.OntologyModel, view View, id string) (actionPlan, error) {
	plan := actionPlan{}
	index := slices.IndexFunc(model.Actions, func(action schema.ActionDef) bool { return action.ID == id && action.TargetEntity == view.Entity })
	if index < 0 {
		return plan, fmt.Errorf("%w：对象不支持行动 %s", ErrInvalid, id)
	}
	action := model.Actions[index]
	if err := action.ValidateStateChanges(); err != nil {
		return plan, fmt.Errorf("%w：%s", ErrInvalid, err)
	}
	plan.definition = action
	applied := map[string]bool{}
	for _, ref := range action.AppliedLogics {
		applied[ref.LogicID] = true
	}
	now := time.Now().UTC()
	governed := map[string]bool{}
	for _, rule := range model.Logic {
		if !slices.Contains(rule.Governs, action.ID) {
			continue
		}
		if slices.ContainsFunc(model.Journeys, func(j schema.JourneyDef) bool { return j.ID == action.ID }) {
			return plan, fmt.Errorf("%w：治理目标重名 %s", ErrInvalid, id)
		}
		active, err := inRuleWindow(rule, now)
		if err != nil {
			return plan, err
		}
		if !active {
			delete(applied, rule.ID)
			continue
		}
		// Unsupported scopes and exemptions cannot safely become unconditional gates.
		if rule.Scope != nil || rule.AppliesTo != "" && rule.AppliesTo != view.Entity || rule.Strength != "" && rule.Strength != schema.StrengthHard || rule.ApproverRole != "" {
			return plan, fmt.Errorf("%w：规则 %s 需要核对适用范围和审批条件", ErrInvalid, rule.ID)
		}
		governed[rule.ID] = true
		applied[rule.ID] = true
	}
	for _, text := range action.Preconditions {
		parts := conditionPattern.FindStringSubmatch(strings.TrimSpace(text))
		if parts == nil || parts[1] != "" && parts[3] != "" {
			return plan, fmt.Errorf("%w：不支持行动条件 %s", ErrInvalid, text)
		}
		name := parts[2]
		_, rule := entity.check("rule", name)
		if rule || applied[name] || strings.HasPrefix(name, "RULE_") {
			if parts[3] != "" && !(parts[3] == "==" && (parts[4] == "true" || parts[4] == "false")) {
				return plan, fmt.Errorf("%w：无效规则条件 %s", ErrInvalid, text)
			}
			expect := parts[1] == "" && parts[4] != "false"
			if governed[name] && !expect {
				return plan, fmt.Errorf("%w：规则 %s 的治理要求与前置条件冲突", ErrInvalid, name)
			}
			if idx := slices.IndexFunc(plan.gates, func(g gate) bool { return g.Option.Ref == name }); idx >= 0 {
				if plan.gates[idx].Expect != expect {
					return plan, fmt.Errorf("%w：前置条件冲突 %s", ErrInvalid, name)
				}
				continue
			}
			plan.gates = append(plan.gates, gate{Option: CheckOption{Ref: name}, Expect: expect})
			delete(applied, name)
		} else {
			if !slices.Contains(view.Fields, name) {
				return plan, fmt.Errorf("%w：行动条件字段 %s 未发布", ErrInvalid, name)
			}
			plan.conditions = append(plan.conditions, parts)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(applied)) {
		plan.gates = append(plan.gates, gate{Option: CheckOption{Ref: name}, Expect: true})
	}
	for _, effect := range action.Effects {
		path, local := strings.CutPrefix(effect.Target, view.Entity+".")
		param, bound := strings.CutPrefix(effect.Expression, "params.")
		if !local || !bound || effect.EffectType != "update_property" || strings.Contains(path, ".") || !slices.Contains(view.Fields, path) || !slices.ContainsFunc(action.Parameters, func(def schema.ActionParamDef) bool { return def.Name == param }) {
			return plan, fmt.Errorf("%w：行动变更字段未发布或不支持 %s", ErrInvalid, effect.Target)
		}
	}
	for _, transition := range action.StateTransitions {
		if transition.ObjectType != view.Entity || !slices.Contains(view.Fields, transition.Property) {
			return plan, fmt.Errorf("%w：状态字段 %s 未发布", ErrInvalid, transition.Property)
		}
	}
	return plan, nil
}

func (entity Entity) action(model *schema.OntologyModel, view View, id string) (actionPlan, error) {
	plan, err := entity.actionDefinition(model, view, id)
	if err != nil {
		return plan, err
	}
	for index := range plan.gates {
		gate := &plan.gates[index]
		option, found := entity.check("rule", gate.Option.Ref)
		if !found {
			return plan, fmt.Errorf("%w：未找到适用的生效规则 %s", ErrInvalid, gate.Option.Ref)
		}
		gate.Option, gate.Bindings = option, map[string]string{}
		for _, name := range option.Inputs {
			if entity.field(name).Path != "" {
				if slices.Contains(view.Fields, name) {
					gate.Bindings[name] = "$primary." + name
				}
			} else {
				for _, link := range view.links() {
					if option.permits(view.Entity, link.Relation, link.TargetEntity) && slices.Contains(link.Fields, name) {
						if gate.Bindings[name] != "" {
							return plan, fmt.Errorf("%w：规则关联字段 %s 不唯一", ErrInvalid, name)
						}
						gate.Bindings[name] = "$link." + link.ID + "." + name
					}
				}
			}
			if gate.Bindings[name] == "" {
				return plan, fmt.Errorf("%w：规则依赖字段 %s 未发布", ErrInvalid, name)
			}
		}
	}
	return plan, nil
}

func satisfies(parts []string, value any) bool {
	operator, literal := parts[3], parts[4]
	switch typed := value.(type) {
	case bool:
		if operator == "" {
			return typed == (parts[1] == "")
		}
		return (literal == "true" || literal == "false") && (operator == "==" && typed == (literal == "true") || operator == "!=" && typed != (literal == "true"))
	case string:
		if !strings.HasPrefix(literal, "'") {
			return false
		}
		expected := literal[1 : len(literal)-1]
		return operator == "==" && typed == expected || operator == "!=" && typed != expected
	}
	actual, ok := number(value)
	expected, err := strconv.ParseFloat(literal, 64)
	if !ok || err != nil {
		return false
	}
	switch operator {
	case ">":
		return actual > expected
	case "<":
		return actual < expected
	case ">=":
		return actual >= expected
	case "<=":
		return actual <= expected
	case "==":
		return actual == expected
	case "!=":
		return actual != expected
	}
	return false
}

func validParameter(kind string, value any) bool {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed) != "" && slices.Contains([]string{"string", "text", "date", "timestamp"}, kind)
	case bool:
		return kind == "bool" || kind == "boolean"
	}
	numeric, ok := number(value)
	if !ok {
		return false
	}
	if kind == "float" || kind == "number" || kind == "double" {
		return true
	}
	if math.Trunc(numeric) != numeric || math.Abs(numeric) > 1<<53-1 {
		return false
	}
	switch kind {
	case "integer", "int", "long", "int64":
		return true
	case "money_fen":
		return numeric >= 0
	case "rate_bps":
		return numeric >= 0 && numeric <= 10000
	}
	return false
}

type ActionInput struct {
	CaseID         string         `json:"caseId,omitempty"`
	Parameters     map[string]any `json:"parameters"`
	PreflightToken string         `json:"preflightToken"`
}
type ActionResult struct {
	CaseID           string    `json:"caseId,omitempty"`
	ActionID         string    `json:"actionId"`
	Valid            bool      `json:"valid"`
	Violations       []string  `json:"violations"`
	PlannedEdits     []Edit    `json:"plannedEdits"`
	RequiresApproval bool      `json:"requiresApproval"`
	RuleRuns         []RuleRun `json:"ruleRuns"`
	PreflightToken   string    `json:"preflightToken,omitempty"`
	ExpiresAt        string    `json:"expiresAt,omitempty"`
	Status           string    `json:"status,omitempty"`
	RequestKey       string    `json:"requestKey,omitempty"`
	ProposalID       string    `json:"proposalId,omitempty"`
}
type Edit struct {
	Property string `json:"property"`
	Before   any    `json:"before,omitempty"`
	Value    any    `json:"value"`
}
type RuleRun struct {
	ID      string `json:"ruleId"`
	Version string `json:"version"`
	RunID   string `json:"runId"`
	Matched bool   `json:"matched"`
}

func (pub *Published) validate(ctx context.Context, detail Detail, plan actionPlan, params map[string]any, execute bool) ActionResult {
	action, scope := plan.definition, pub.scope
	result := ActionResult{ActionID: action.ID, Violations: []string{}, PlannedEdits: []Edit{}, RuleRuns: []RuleRun{}, RequiresApproval: action.Governance.RequiresApproval || pub.model.Governance != nil && pub.model.Governance.RiskTier == schema.RiskTierHighRiskDecision}
	fail := func(issue string) { result.Violations = append(result.Violations, issue) }
	if pub.model.ValidateActionActor(action.ID, schema.ActorKindHuman) != nil {
		fail("行动不允许真人发起")
	}
	for _, param := range action.Parameters {
		value, ok := params[param.Name]
		if !ok && param.Required || ok && !validParameter(param.Type, value) {
			fail("参数缺失或类型错误: " + param.Name)
		}
	}
	for name := range params {
		if !slices.ContainsFunc(action.Parameters, func(param schema.ActionParamDef) bool { return param.Name == name }) {
			fail("未声明参数: " + name)
		}
	}
	for _, condition := range plan.conditions {
		if !satisfies(condition, detail.Record.Values[condition[2]]) {
			fail("条件未通过: " + condition[0])
		}
	}
	for _, gate := range plan.gates {
		inputs, ok := detail.inputs(gate.Bindings)
		if !ok || scope.Evaluator == nil {
			fail("缺少唯一可信事实: " + gate.Option.Ref)
			continue
		}
		run, err := scope.Evaluator.Evaluate(ctx, scope.Namespace(), "user:"+scope.User, gate.Option, inputs, execute)
		if err != nil {
			fail("规则求值失败: " + gate.Option.Ref)
			continue
		}
		result.RuleRuns = append(result.RuleRuns, RuleRun{gate.Option.Ref, gate.Option.Version, run.RunID, run.Matched})
		if run.Matched != gate.Expect {
			fail("规则条件未通过: " + gate.Option.Ref)
		}
	}
	for _, effect := range action.Effects {
		if value, ok := params[strings.TrimPrefix(effect.Expression, "params.")]; ok {
			prop := strings.TrimPrefix(effect.Target, action.TargetEntity+".")
			result.PlannedEdits = append(result.PlannedEdits, Edit{Property: prop, Before: detail.Record.Values[prop], Value: value})
		}
	}
	matched := map[string]bool{}
	for _, transition := range action.StateTransitions {
		prop := transition.Property
		if detail.Record.Values[prop] != transition.From {
			if _, exists := matched[prop]; !exists {
				matched[prop] = false
			}
			continue
		}
		matched[prop] = true
		result.PlannedEdits = append(result.PlannedEdits, Edit{Property: prop, Before: transition.From, Value: transition.To})
	}
	for _, prop := range slices.Sorted(maps.Keys(matched)) {
		if !matched[prop] {
			fail("状态不匹配: " + prop)
		}
	}
	if len(result.PlannedEdits) == 0 {
		fail("行动没有可提交的变更")
	}
	result.Valid = len(result.Violations) == 0
	return result
}

func (plan actionPlan) name() string {
	return cmp.Or(plan.definition.Alias, plan.definition.Name, plan.definition.ID)
}

func inRuleWindow(rule schema.LogicDef, now time.Time) (bool, error) {
	var bounds [2]time.Time
	for i, raw := range []string{rule.EffectiveFrom, rule.EffectiveUntil} {
		if raw == "" {
			continue
		}
		at, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			at, err = time.Parse(time.DateOnly, raw)
		}
		if err != nil {
			return false, fmt.Errorf("%w：规则 %s 生效时间无效", ErrInvalid, rule.ID)
		}
		bounds[i] = at
	}
	if !bounds[1].IsZero() && !bounds[0].Before(bounds[1]) {
		return false, fmt.Errorf("%w：规则 %s 生效区间无效", ErrInvalid, rule.ID)
	}
	return !now.Before(bounds[0]) && (bounds[1].IsZero() || now.Before(bounds[1])), nil
}
