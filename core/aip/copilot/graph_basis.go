package copilot

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/skill"
	graph "dintal.io/harvest/foundry/graphreasoning"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var asciiTokenRE = regexp.MustCompile(`\b(?:(?:rel_)?backed:[A-Za-z0-9_:-]+|[A-Za-z][A-Za-z0-9_-]{1,64})\b`)

type basisRuleCall struct {
	service *graph.Service
	scope   graph.Scope
	req     graph.ExplainRuleRequest
}

type basisLinkCall struct {
	service *graph.Service
	scope   graph.Scope
	req     graph.VerifyLinkBasisRequest
}

func executeBasisSkill(ctx context.Context, def GraphSkill, in skill.NativeHandlerRequest) (*skill.NativeHandlerResult, error) {
	if in.SkillID != def.ID {
		return nil, query.ErrInvalid
	}
	switch def.ID {
	case explainRule:
		call, ok := in.Payload["explain_rule"].(basisRuleCall)
		if !ok {
			return nil, query.ErrInvalid
		}
		res, err := call.service.ExplainRule(ctx, call.scope, call.req)
		if err != nil {
			return nil, err
		}
		return &skill.NativeHandlerResult{
			Output:   map[string]any{"result": res},
			Evidence: []skill.EvidenceItem{{StepRef: in.SkillID, Field: "explain_rule", Value: call.req.TargetID, Source: "graphreasoning.Service.ExplainRule"}},
		}, nil
	case verifyLinkBasis:
		call, ok := in.Payload["verify_link"].(basisLinkCall)
		if !ok {
			return nil, query.ErrInvalid
		}
		res, err := call.service.VerifyLinkBasis(ctx, call.scope, call.req)
		if err != nil {
			return nil, err
		}
		return &skill.NativeHandlerResult{
			Output:   map[string]any{"result": res},
			Evidence: []skill.EvidenceItem{{StepRef: in.SkillID, Field: "verify_link", Value: cmp.Or(call.req.ContractID, call.req.EdgeID, call.req.AnchorID), Source: "graphreasoning.Service.VerifyLinkBasis"}},
		}, nil
	default:
		return nil, query.ErrInvalid
	}
}

func parseRequestedStage(rawMessage, pageStage string) string {
	switch {
	case strings.Contains(rawMessage, "基线") || strings.Contains(rawMessage, "冲击前"):
		return scenario.Baseline
	case strings.Contains(rawMessage, "冲击后") && !strings.Contains(rawMessage, "行动"):
		return scenario.Shocked
	case strings.Contains(rawMessage, "行动后") || strings.Contains(rawMessage, "叠加行动") || strings.Contains(rawMessage, "调到") || strings.Contains(rawMessage, "降至"):
		return scenario.Remediated
	}
	return strings.TrimSpace(pageStage)
}

func (g *graphRuntime) runBasisSkill(
	ctx context.Context,
	r Request,
	t *Turn,
	view *graph.Service,
	m *schema.OntologyModel,
	scope graph.Scope,
	task GraphSkill,
	names []string,
	start time.Time,
) (*GraphPreview, error) {
	p := r.Graph
	receipt := t.Skill
	if p.CanvasOnly && len(p.Canvas) == 0 {
		t.Answer = "当前画布为空。请添加对象，或在页面切换为全库后再查证。"
		return nil, nil
	}
	var scopeNodes []string
	if p.CanvasOnly {
		scopeNodes = slices.Clone(p.Canvas)
	}
	plan := graphPlan{task: task, page: p, model: m, scope: scope, svc: view, text: compact(r.Message)}
	var simReq *graph.QueryRequest
	var stageName, ruleHint, linkHint string
	if p.Scenario != nil {
		if p.Scenario.Request == nil {
			t.Answer = "请先在页面运行一次情景推演，再核查试算阶段的规则命中或关系依据。"
			return nil, nil
		}
		reqCopy := *p.Scenario.Request
		simReq = &reqCopy
		stageName = parseRequestedStage(r.Message, p.Scenario.Stage)
		ruleHint = strings.TrimSpace(p.Scenario.RuleID)
		linkHint = strings.TrimSpace(p.Scenario.LinkID)
	}

	switch task.ID {
	case explainRule:
		req, note, err := buildExplainRuleRequest(ctx, plan, r.Message, names, scopeNodes, stageName, ruleHint, simReq)
		if err != nil {
			return nil, errors.Join(ErrGraphQuery, err)
		}
		if note != "" {
			t.Answer = note
			return nil, nil
		}
		out, err := g.invokeExplainRule(ctx, view, m, scope, task, req)
		if errors.Is(err, sql.ErrNoRows) {
			t.Answer = "在当前授权范围内未找到该对象，请重新选择要解释的对象。"
			return nil, nil
		}
		if errors.Is(err, graph.ErrScenarioInputChanged) {
			return nil, ErrPageChanged
		}
		if err != nil {
			return nil, errors.Join(ErrGraphQuery, err)
		}
		if _, live, _, liveErr := g.service.PublishedView(scope); liveErr != nil || live != m {
			return nil, ErrPageChanged
		}
		t.Answer = out.Answer
		receipt.Conditions = out.Conditions
		receipt.Warnings = out.Warnings
		receipt.Truncated = out.Incomplete
		receipt.Evidence = out.Evidence
		if !out.NeedsClarification {
			if g.pilotTenant != "" && g.pilotTenant == scope.Tenant {
				if run, runErr := function.StampBasisRun(m, task.FunctionID, task.FunctionVersion, req); runErr == nil {
					receipt.Run = run
				}
			}
			receipt.Status = "complete"
			receipt.ElapsedMS = time.Since(start).Milliseconds()
			if p.Skill != "" && r.Message == task.Label && len(p.Objects) > 0 && p.Objects[0] != "" {
				t.Message = task.Label + " · " + p.Objects[0]
			}
		}
		return nil, nil

	case verifyLinkBasis:
		req, note, err := buildVerifyLinkRequest(ctx, plan, r.Message, names, scopeNodes, stageName, linkHint, simReq)
		if err != nil {
			return nil, errors.Join(ErrGraphQuery, err)
		}
		if note != "" {
			t.Answer = note
			return nil, nil
		}
		out, err := g.invokeVerifyLink(ctx, view, m, scope, task, req)
		if errors.Is(err, sql.ErrNoRows) {
			t.Answer = "在当前授权范围内未找到指定的关系或承载合同，请核对编号或先在画布中选中对应关系。"
			return nil, nil
		}
		if errors.Is(err, graph.ErrScenarioInputChanged) {
			return nil, ErrPageChanged
		}
		if err != nil {
			return nil, errors.Join(ErrGraphQuery, err)
		}
		if _, live, _, liveErr := g.service.PublishedView(scope); liveErr != nil || live != m {
			return nil, ErrPageChanged
		}
		t.Answer = out.Answer
		receipt.Conditions = out.Conditions
		receipt.Warnings = out.Warnings
		receipt.Truncated = out.Incomplete
		receipt.Evidence = out.Evidence
		if !out.NeedsClarification {
			if g.pilotTenant != "" && g.pilotTenant == scope.Tenant {
				if run, runErr := function.StampBasisRun(m, task.FunctionID, task.FunctionVersion, req); runErr == nil {
					receipt.Run = run
				}
			}
			receipt.Status = "complete"
			receipt.ElapsedMS = time.Since(start).Milliseconds()
			if p.Skill != "" && r.Message == task.Label && len(p.Objects) > 0 && p.Objects[0] != "" {
				t.Message = task.Label + " · " + p.Objects[0]
			}
		}
		return nil, nil
	default:
		return nil, query.ErrInvalid
	}
}

func buildExplainRuleRequest(
	ctx context.Context,
	plan graphPlan,
	rawMessage string,
	names, scopeNodes []string,
	stageName, ruleHint string,
	simReq *graph.QueryRequest,
) (graph.ExplainRuleRequest, string, error) {
	p := plan.page
	req := graph.ExplainRuleRequest{
		RuleID:       ruleHint,
		Stage:        stageName,
		AsOf:         p.AsOf,
		ScopeNodeIDs: scopeNodes,
		Scenario:     simReq,
	}
	if len(p.Objects) > 1 {
		return req, "", query.ErrInvalid
	}
	var candidates []string
	if len(p.Objects) == 1 && strings.TrimSpace(p.Objects[0]) != "" {
		candidates = append(candidates, compact(p.Objects[0]))
	} else if len(names) > 0 {
		candidates = append(candidates, names...)
	} else {
		candidates = objectTerms(plan.text, plan.task)
	}
	// Also detect explicit rule or entity IDs mentioned in ASCII tokens (e.g. FIN-A, RULE_...).
	for _, tok := range asciiTokenRE.FindAllString(rawMessage, -1) {
		upper := strings.ToUpper(tok)
		if strings.HasPrefix(upper, "RULE_") && req.RuleID == "" {
			req.RuleID = upper
			continue
		}
		if len(candidates) == 0 {
			candidates = append(candidates, tok)
		}
	}
	for _, term := range candidates {
		if term == "" {
			continue
		}
		id, note, err := plan.resolve(ctx, term)
		if err != nil || note != "" {
			return req, note, err
		}
		if id != "" {
			req.TargetID = id
			break
		}
	}
	if req.TargetID == "" {
		if len(p.Selected) == 1 {
			req.TargetID = p.Selected[0]
		} else if len(p.Selected) > 1 {
			return req, "当前画布选中了多个对象，请只选择一个要解释规则判定的对象，或在输入框中指定编号。", nil
		} else if simReq != nil && simReq.ActionSimulation != nil && simReq.ActionSimulation.TargetID != "" {
			req.TargetID = strings.TrimSpace(simReq.ActionSimulation.TargetID)
		}
	}
	if req.TargetID == "" {
		return req, "请选择或输入一个要解释规则判定的对象（例如授信或企业主体）。", nil
	}
	if p.CanvasOnly && !slices.Contains(p.Canvas, req.TargetID) {
		return req, "指定的对象不在当前画布内，请在画布内重新选择。", nil
	}
	return req, "", nil
}

func buildVerifyLinkRequest(
	ctx context.Context,
	plan graphPlan,
	rawMessage string,
	names, scopeNodes []string,
	stageName, linkHint string,
	simReq *graph.QueryRequest,
) (graph.VerifyLinkBasisRequest, string, error) {
	p := plan.page
	req := graph.VerifyLinkBasisRequest{
		Stage:        stageName,
		AsOf:         p.AsOf,
		ScopeNodeIDs: scopeNodes,
		Scenario:     simReq,
	}
	var rawTerms []string
	for _, v := range p.Objects {
		if s := strings.TrimSpace(v); s != "" {
			rawTerms = append(rawTerms, s)
		}
	}
	if len(rawTerms) == 0 {
		if len(names) > 0 {
			rawTerms = append(rawTerms, names...)
		} else {
			rawTerms = objectTerms(plan.text, plan.task)
		}
	}

	// Check explicit ASCII IDs in rawMessage first (e.g. backed:..., REL_..., G1).
	if len(rawTerms) == 0 {
		for _, tok := range asciiTokenRE.FindAllString(rawMessage, -1) {
			rawTerms = append(rawTerms, tok)
		}
	}

	if len(rawTerms) == 1 {
		term := strings.TrimSpace(rawTerms[0])
		if strings.HasPrefix(term, "rel_backed:") || strings.HasPrefix(term, "backed:") {
			req.EdgeID = term
			return req, "", nil
		}
		// Try resolving as a visible graph entity first; if not found as a normal
		// subject node, pass it through as EdgeID/ContractID candidate so
		// VerifyLinkBasis checks entity_relation and backing bridge entities!
		id, note, err := plan.resolve(ctx, compact(term))
		if err != nil {
			return req, "", err
		}
		if id != "" {
			req.AnchorID = id
		} else if strings.Contains(note, "匹配多个对象") {
			return req, note, nil
		} else {
			req.EdgeID = term
		}
	} else if len(rawTerms) >= 2 {
		id1, note1, err := plan.resolve(ctx, compact(rawTerms[0]))
		if err != nil || note1 != "" {
			return req, note1, err
		}
		id2, note2, err := plan.resolve(ctx, compact(rawTerms[1]))
		if err != nil || note2 != "" {
			return req, note2, err
		}
		req.AnchorID, req.PeerID = id1, id2
	}

	if req.EdgeID == "" && req.ContractID == "" && req.AnchorID == "" {
		switch {
		case linkHint != "":
			req.EdgeID = linkHint
		case strings.TrimSpace(p.SelectedEdge) != "":
			req.EdgeID = strings.TrimSpace(p.SelectedEdge)
		case len(p.Selected) == 2:
			req.AnchorID, req.PeerID = p.Selected[0], p.Selected[1]
		case len(p.Selected) == 1:
			req.AnchorID = p.Selected[0]
		case simReq != nil && len(simReq.DisabledEdgeIDs) == 1:
			req.EdgeID = simReq.DisabledEdgeIDs[0]
		case simReq != nil && len(simReq.ExcludedBackingIDs) == 1:
			req.ContractID = simReq.ExcludedBackingIDs[0]
		}
	}
	if req.EdgeID == "" && req.ContractID == "" && req.AnchorID == "" {
		return req, "请在画布选中一条关系/两个关联主体，或输入要核查的关系编号、承载合同编号。", nil
	}
	return req, "", nil
}

func (g *graphRuntime) invokeExplainRule(
	ctx context.Context,
	view *graph.Service,
	m *schema.OntologyModel,
	scope graph.Scope,
	task GraphSkill,
	req graph.ExplainRuleRequest,
) (*graph.RuleExplanation, error) {
	_ = m
	if g.pilotTenant != "" && g.pilotTenant == scope.Tenant {
		return view.ExplainRule(ctx, scope, req)
	}
	result, err := g.engine.ExecuteRequest(ctx, task.ID, skill.SkillExecutionRequest{Payload: map[string]any{"explain_rule": basisRuleCall{view, scope, req}}}, nil, nil)
	if err != nil {
		return nil, err
	}
	out, ok := result.Output["result"].(*graph.RuleExplanation)
	if !ok || out == nil {
		return nil, ErrGraphQuery
	}
	return out, nil
}

func (g *graphRuntime) invokeVerifyLink(
	ctx context.Context,
	view *graph.Service,
	m *schema.OntologyModel,
	scope graph.Scope,
	task GraphSkill,
	req graph.VerifyLinkBasisRequest,
) (*graph.LinkBasisExplanation, error) {
	if g.pilotTenant != "" && g.pilotTenant == scope.Tenant {
		return view.VerifyLinkBasis(ctx, scope, req)
	}
	result, err := g.engine.ExecuteRequest(ctx, task.ID, skill.SkillExecutionRequest{Payload: map[string]any{"verify_link": basisLinkCall{view, scope, req}}}, nil, nil)
	if err != nil {
		return nil, err
	}
	out, ok := result.Output["result"].(*graph.LinkBasisExplanation)
	if !ok || out == nil {
		return nil, ErrGraphQuery
	}
	return out, nil
}
