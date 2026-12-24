package osdk

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"dintal.io/harvest/foundry/instances"
	scope "dintal.io/harvest/foundry/osdk"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Edit struct {
	Property string `json:"property"`
	Value    any    `json:"value"`
}
type ActionResult struct {
	ID         string    `json:"actionId"`
	Status     string    `json:"status,omitempty"`
	Key        string    `json:"idempotencyKey,omitempty"`
	Proposal   string    `json:"proposalId,omitempty"`
	Valid      bool      `json:"valid"`
	Violations []string  `json:"violations"`
	Edits      []Edit    `json:"plannedEdits"`
	Approval   bool      `json:"requiresApproval"`
	Runs       []Verdict `json:"ruleRuns"`
	Behavior   string    `json:"productionBehavior,omitempty"`
}

var (
	comparison      = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*(>=|<=|>|<|==|!=)\s*(-?[0-9]+(?:\.[0-9]+)?|'[^']*'|true|false)$`)
	flag            = regexp.MustCompile(`^(!?)([A-Za-z_][A-Za-z0-9_]*)$`)
	blocked         = &scope.Error{Status: 422, Code: "OSDK_RULE_BLOCKED", Message: "行动条件不满足"}
	executionDenied = &scope.Error{Status: 403, Code: "OSDK_EXECUTION_DENIED", Message: "无权提交此行动"}
)

func condition(text string, props map[string]any) bool {
	text = strings.TrimSpace(text)
	if parts := flag.FindStringSubmatch(text); parts != nil {
		value, ok := props[parts[2]].(bool)
		return ok && value == (parts[1] == "")
	}
	parts := comparison.FindStringSubmatch(text)
	if parts == nil {
		return false
	}
	operand, operator, literal := props[parts[1]], parts[2], parts[3]
	switch value := operand.(type) {
	case float64:
		number, err := strconv.ParseFloat(literal, 64)
		if err != nil {
			return false
		}
		switch operator {
		case ">":
			return value > number
		case "<":
			return value < number
		case ">=":
			return value >= number
		case "<=":
			return value <= number
		case "==":
			return value == number
		case "!=":
			return value != number
		}
	case string:
		if strings.HasPrefix(literal, "'") {
			want := literal[1 : len(literal)-1]
			return operator == "==" && value == want || operator == "!=" && value != want
		}
	case bool:
		if literal == "true" || literal == "false" {
			want := literal == "true"
			return operator == "==" && value == want || operator == "!=" && value != want
		}
	}
	return false
}
func parameter(kind string, value any) bool {
	switch typed := value.(type) {
	case string:
		return (kind == "text" || kind == "string" || kind == "date" || kind == "timestamp") && strings.TrimSpace(typed) != ""
	case bool:
		return kind == "bool" || kind == "boolean"
	case float64:
		if kind == "double" || kind == "number" || kind == "float" {
			return true
		}
		if math.Trunc(typed) != typed || math.Abs(typed) > 9007199254740991 {
			return false
		}
		switch kind {
		case "integer", "long", "int", "int64":
			return true
		case "money_fen":
			return typed >= 0
		case "rate_bps":
			return typed >= 0 && typed <= 10000
		}
	}
	return false
}
func (session *Session) facts(ctx context.Context, action scope.Action, ruleID string, target *instances.ScopedObject) (map[string]any, error) {
	facts := map[string]any{}
	loaded := map[scope.Fact]*instances.ScopedObject{}
	for _, rule := range session.Catalog.Rules {
		if rule.ID != ruleID {
			continue
		}
		for _, input := range rule.Inputs {
			source := target
			if fact, joined := action.Facts[rule.ID+":"+input.Name]; joined {
				if loaded[fact] == nil {
					sel, err := session.traversal(target.Type, target.ID, fact.Name)
					if err != nil || sel.Relation != fact.Link || !slices.Contains(sel.Types, fact.Peer) {
						return nil, blocked
					}
					sel.Types = []string{fact.Peer}
					sel.Limit = 2
					rows, err := session.read(ctx, sel)
					if err != nil {
						return nil, err
					}
					if len(rows) != 1 {
						return nil, blocked
					}
					loaded[fact] = &rows[0]
				}
				source = loaded[fact]
			}
			value := source.Properties[input.Name]
			if value == nil {
				return nil, blocked
			}
			facts[input.Name] = value
		}
		return facts, nil
	}
	return nil, blocked
}
func (session *Session) validate(ctx context.Context, req Request, action scope.Action, execute bool) (*ActionResult, error) {
	result := &ActionResult{ID: action.ID, Violations: []string{}, Edits: []Edit{}, Approval: action.Approval, Runs: []Verdict{}}
	if session.Preview && action.Approval {
		result.Behavior = "PENDING_APPROVAL_202"
	}
	target, err := session.one(ctx, action.Target, req.ID)
	if err != nil {
		return result, err
	}
	fail := func(issue string) { result.Violations = append(result.Violations, issue) }
	if err = session.Store.Model.CurrentModel().ValidateActionActor(action.ID, schema.ActorKindPipeline); err != nil {
		fail("行动不允许应用调用")
	}
	allowed := map[string]bool{}
	for _, param := range action.Params {
		allowed[param.Name] = true
		value, present := req.Params[param.Name]
		if (!present && param.Required) || (present && !parameter(param.Type, value)) {
			fail("参数缺失或类型错误: " + param.Name)
		}
	}
	for key := range req.Params {
		if !allowed[key] {
			fail("未声明参数: " + key)
		}
	}
	for _, text := range action.Conditions {
		if !condition(text, target.Properties) {
			fail("条件未通过: " + text)
		}
	}
	for _, gate := range action.Gates {
		inputs, err := session.facts(ctx, action, gate.ID, target)
		if err != nil {
			if !errors.Is(err, blocked) {
				return result, err
			}
			fail("缺少唯一可信事实: " + gate.ID)
			continue
		}
		verdict, err := session.evaluate(ctx, gate.ID, inputs, execute)
		if errors.Is(err, scope.Stale) {
			return result, err
		}
		if err != nil {
			fail("规则求值失败: " + gate.ID)
			continue
		}
		result.Runs = append(result.Runs, verdict)
		if verdict.Matched != gate.Expect {
			fail("规则条件未通过: " + gate.ID)
		}
	}
	for _, effect := range action.Definition.Effects {
		key, local := strings.CutPrefix(effect.Target, action.Target+".")
		name, bound := strings.CutPrefix(effect.Expression, "params.")
		if !local || !bound || !allowed[name] || effect.EffectType != "update_property" || strings.Contains(key, ".") {
			fail("不支持的行动效果: " + effect.Target)
			continue
		}
		if value, ok := req.Params[name]; ok {
			result.Edits = append(result.Edits, Edit{key, value})
		}
	}
	for _, transition := range action.Definition.StateTransitions {
		if transition.ObjectType != action.Target || target.Properties[transition.Property] != transition.From {
			fail("状态不匹配: " + transition.Property)
			continue
		}
		result.Edits = append(result.Edits, Edit{transition.Property, transition.To})
	}
	result.Valid = len(result.Violations) == 0
	return result, nil
}
func (session *Session) apply(ctx context.Context, req Request) (*ActionResult, error) {
	index := slices.IndexFunc(session.Catalog.Actions, func(action scope.Action) bool { return action.ID == req.Action })
	if index < 0 {
		return nil, scope.Denied
	}
	action := session.Catalog.Actions[index]
	if req.Mode == "" || req.Mode == "VALIDATE_ONLY" {
		if !session.Cred.Has("actions:validate") {
			return nil, scope.Denied
		}
		return session.validate(ctx, req, action, false)
	}
	if req.Mode != "VALIDATE_AND_EXECUTE" {
		return nil, scope.Invalid("mode 无效")
	}
	if session.Preview || !session.Cred.Has("actions:execute") || !session.App.Policy.Allow || !slices.Contains(session.App.Policy.Actions, action.ID) {
		return nil, executionDenied
	}
	if !idempotencyKeyPattern.MatchString(req.Key) || req.Key == "." || req.Key == ".." || strings.TrimSpace(req.ID) == "" {
		return nil, scope.Invalid("需提供合法的 Idempotency-Key 与 primaryKey")
	}
	raw, err := json.Marshal([]any{session.Cred.Tenant, req.Action, req.ID, req.Params})
	if err != nil {
		return nil, scope.Invalid("无效参数")
	}
	digest := scope.Digest(string(raw))
	created, err := session.Store.Reserve(ctx, session.Cred, req.Key, digest, req.Action, req.ID)
	if err != nil {
		return nil, err
	}
	if !created {
		return session.status(ctx, req.Key, digest)
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	result, err := session.validate(finish, req, action, true)
	if result != nil {
		result.Key = req.Key
	}
	if err == nil && !result.Valid {
		err = blocked
	}
	if err == nil {
		err = session.propose(finish, req, action, result)
	}
	var problem *scope.Error
	if err != nil {
		if !errors.As(err, &problem) || result == nil {
			_ = session.Store.ReleaseInFlight(finish, session.Cred, req.Key)
			return nil, err
		}
		result.Status = "FAILED"
	}
	if updateErr := session.finish(finish, "IN_FLIGHT", result, problem); updateErr != nil {
		return nil, updateErr
	}
	return result, err
}

var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,192}$`)
func (session *Session) propose(ctx context.Context, req Request, action scope.Action, result *ActionResult) error {
	cred := session.Cred
	ctx = operational.WithCallerBranch(ctx, cred.Org)
	patch := map[string]any{}
	for _, edit := range result.Edits {
		patch[edit.Property] = edit.Value
	}
	if len(patch) == 0 {
		return blocked
	}
	actor := "osdk:" + cred.AppID + ":" + cred.ID
	ddCase, err := session.Operational.CreateCase(ctx, &operational.DDCase{ID: "OSDK_" + rand.Text(), TenantID: cred.Tenant, BranchOrgID: cred.Org, SubjectEntityID: req.ID, Title: action.Name, OwnerActorID: actor})
	if err != nil {
		return err
	}
	proposal, err := session.Operational.SubmitProposal(ctx, &operational.ChangeProposal{ID: "PROP_" + rand.Text(), TenantID: cred.Tenant, CaseID: ddCase.ID, TargetKind: operational.ProposalTargetEntity, TargetType: action.Target, TargetEntityID: req.ID, ProposedByKind: schema.ActorKindPipeline, ProposedByID: actor, PatchProps: patch})
	if err != nil {
		return err
	}
	result.Proposal = proposal.ID
	result.Status = "PENDING_APPROVAL"
	if !result.Approval {
		if _, err = session.Operational.AcceptAndApplyProposal(ctx, cred.Tenant, proposal.ID, schema.ActorKindPipeline, actor, action.ID); err == nil {
			result.Status = "COMPLETED"
		} else {
			result.Approval = true
		}
	}
	return nil
}
func (session *Session) finish(ctx context.Context, previous string, result *ActionResult, problem *scope.Error) error {
	ids := []string{}
	for _, run := range result.Runs {
		ids = append(ids, run.RunID)
	}
	return session.Store.Finish(ctx, session.Cred, result.Key, previous, result.Status, result.Proposal, strings.Join(ids, ","), result, problem)
}
func (session *Session) status(ctx context.Context, key, digest string) (*ActionResult, error) {
	record, err := session.Store.Request(ctx, session.Cred, key)
	if err != nil {
		return nil, err
	}
	if digest != "" && (record.Status == "IN_FLIGHT" || record.Digest != digest) {
		return nil, scope.IdempotencyConflict
	}
	if !slices.Contains(session.App.Actions, record.Action) {
		return nil, scope.Denied
	}
	if digest != "" && record.Problem != nil {
		record.Problem.Status = record.HTTPStatus
		return nil, record.Problem
	}
	result := ActionResult{ID: record.Action, Key: key, Status: record.Status}
	if record.Status == "IN_FLIGHT" {
		return &result, nil
	}
	if err = json.Unmarshal(record.Result, &result); err != nil {
		return nil, err
	}
	if result.Status == "PENDING_APPROVAL" {
		proposal, err := session.Operational.Store().GetProposal(ctx, session.Cred.Tenant, result.Proposal)
		if err != nil {
			return nil, err
		}
		if proposal == nil {
			return nil, errors.New("missing proposal")
		}
		switch proposal.Status {
		case schema.ProposalStatusAccepted:
			result.Status = "COMPLETED"
		case schema.ProposalStatusRejected, schema.ProposalStatusSuperseded:
			result.Status = "REJECTED"
		}
		if result.Status != record.Status {
			if err = session.finish(ctx, record.Status, &result, nil); err != nil {
				return nil, err
			}
		}
	}
	return &result, nil
}
