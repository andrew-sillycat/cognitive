package copilot

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/skill"
	graph "dintal.io/harvest/foundry/graphreasoning"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var (
	ErrPageChanged = errors.New("graph context changed")
	ErrGraphQuery  = errors.New("graph query failed")
)

// GraphPage contains references and UI controls, never facts or permissions.
type GraphPage struct {
	AsOf       string       `json:"as_of,omitempty"`
	Domain     string       `json:"domain"`
	Version    string       `json:"version"`
	GraphID    string       `json:"graphId,omitempty"`
	Revision   int          `json:"revision,omitempty"`
	Skill      string       `json:"skill,omitempty"`
	Preset     string       `json:"preset,omitempty"`
	Selected   []string     `json:"selected,omitempty"`
	CanvasOnly bool         `json:"canvasOnly"`
	Canvas     []string     `json:"canvas,omitempty"`
	Paths      GraphOptions `json:"paths"`
	Expand     GraphOptions `json:"expand"`
	Analysis   GraphOptions `json:"analysis"`
	// Explicit form choices override implicit selection. Text is checked separately.
	Objects      []string              `json:"objects,omitempty"`
	ObjectSet    *graph.ObjectSetRef   `json:"objectSet,omitempty"`
	SelectedEdge string                `json:"selectedEdge,omitempty"`
	Scenario     *GraphScenarioContext `json:"scenario,omitempty"`
}

// GraphScenarioContext passes only UI stage selection and deterministic
// simulation request parameters, never client-authored derivation records.
type GraphScenarioContext struct {
	Stage   string              `json:"stage,omitempty"`
	Request *graph.QueryRequest `json:"request,omitempty"`
	RuleID  string              `json:"ruleId,omitempty"`
	LinkID  string              `json:"linkId,omitempty"`
}

type GraphOptions struct {
	Preset    string   `json:"preset,omitempty"`
	Source    string   `json:"sourceId,omitempty"`
	Target    string   `json:"targetId,omitempty"`
	Direction string   `json:"direction,omitempty"`
	Relations []string `json:"relations,omitempty"`
	Hops      int      `json:"maxHops,omitempty"`
	Threshold int64    `json:"thresholdBps,omitempty"`
}
type GraphSkill struct {
	FunctionID      string `json:"functionId,omitempty"`
	FunctionVersion string `json:"functionVersion,omitempty"`
	SkillVersion    string `json:"skillVersion,omitempty"`
	ID              string `json:"id"`
	Mode            string `json:"mode"`
	Label           string `json:"label"`
	Hint            string `json:"hint"`
	Preset          string `json:"preset,omitempty"`
}
type SkillReceipt struct {
	Run *graph.FunctionRun `json:"run,omitempty"`
	GraphSkill
	Status     string   `json:"status"`
	Conditions string   `json:"conditions,omitempty"`
	Endpoints  []string `json:"endpoints,omitempty"`
	Warnings   []string `json:"warnings,omitempty"`
	Truncated  bool     `json:"truncated,omitempty"`
	Evidence   []string `json:"evidence,omitempty"`
	Version    string   `json:"version,omitempty"`
	ElapsedMS  int64    `json:"elapsedMs,omitempty"`
}

// Only returned with the original POST. The conversation stores the summary
// and a bounded list of references, not a copy of the business graph.
type GraphPreview struct {
	Request graph.QueryRequest   `json:"request"`
	Result  *graph.QueryResponse `json:"result"`
	Anchor  string               `json:"anchor,omitempty"`
}

const (
	findPaths       = "graph.find_paths"
	expand          = "graph.expand"
	penetrate       = "graph.penetrate"
	cycles          = "graph.cycles"
	explainRule     = "graph.explain_rule"
	verifyLinkBasis = "graph.verify_link_basis"
)

var graphSkills = []GraphSkill{
	{ID: findPaths, Mode: "paths", Label: "查找路径", Hint: "输入两个对象，例如「从起点到终点」"},
	{ID: expand, Mode: "expand", Label: "展开关联", Hint: "选择起点，或输入对象名和要展开的关系"},
	{ID: penetrate, Mode: "penetrate", Label: "加权溯源", Hint: "选择或输入要向上穿透的目标企业"},
	{ID: cycles, Mode: "cycles", Label: "有向环检测", Hint: "输入参与主体，或查当前范围的全部闭环"},
	{ID: explainRule, Mode: "explain_rule", Label: "解释规则命中", Hint: "选择或输入对象，解释标红、缺证或试算差额"},
	{ID: verifyLinkBasis, Mode: "verify_link", Label: "核查关系依据", Hint: "输入关系/合同编号或关联主体，核查是否计入"},
}

type graphRuntime struct {
	pilotTenant string
	service     *graph.Service
	engine      *skill.Engine
}

func (s Service) WithGraph(svc *graph.Service, pilotTenant string) *Service {
	if svc == nil {
		return &s
	}
	rt := &graphRuntime{pilotTenant: pilotTenant, service: svc, engine: skill.NewEngine()}
	for _, d := range graphSkills {
		pack := skill.SkillPack{ID: d.ID, Name: d.Label, Description: d.Hint, Version: "1", Evidence: "required", Governance: skill.GovernanceDef{Mode: "read_only"}}
		if err := rt.engine.RegisterExplicit(pack, graphHandler{d}); err != nil {
			panic(err)
		}
	}
	s.graph = rt
	return &s
}

func (s *Service) GraphSkills(scope graph.Scope, presets []schema.GraphReasoningPreset) []GraphSkill {
	if s.graph == nil {
		return nil
	}
	return s.graph.catalog(scope, presets)
}
func (g *graphRuntime) catalog(scope graph.Scope, presets []schema.GraphReasoningPreset) []GraphSkill {
	var result []GraphSkill
	for _, d := range graphSkills {
		isBasis := d.ID == explainRule || d.ID == verifyLinkBasis
		if g.pilotTenant != "" && g.pilotTenant == scope.Tenant {
			var b function.GraphBinding
			var ok bool
			if isBasis {
				b, ok = function.RegisteredGraphBasis(d.Mode)
			} else {
				b, ok = function.RegisteredGraph(d.Mode)
			}
			if !ok || b.SkillID != d.ID {
				continue
			}
			d.SkillVersion, d.FunctionID, d.FunctionVersion = "2", b.Spec.ID, b.Spec.Version
		} else if !g.engine.RuntimeReady(d.ID) {
			continue
		}
		if d.ID == findPaths || d.ID == expand || isBasis {
			result = append(result, d)
			continue
		}
		for _, p := range presets {
			if p.Algorithm == d.Mode && p.AllowCopilot && !p.Disabled {
				entry := d
				entry.Preset, entry.Label = p.ID, p.Label
				result = append(result, entry)
			}
		}
	}
	return result
}

type graphHandler struct{ def GraphSkill }
type graphCall struct {
	service *graph.Service
	scope   graph.Scope
	req     graph.QueryRequest
}

func (h graphHandler) Execute(ctx context.Context, in skill.NativeHandlerRequest) (*skill.NativeHandlerResult, error) {
	if h.def.ID == explainRule || h.def.ID == verifyLinkBasis {
		return executeBasisSkill(ctx, h.def, in)
	}
	call, ok := in.Payload["query"].(graphCall)
	if !ok || call.req.Mode != h.def.Mode || in.SkillID != h.def.ID {
		return nil, query.ErrInvalid
	}
	resp, err := call.service.Query(ctx, call.scope, call.req)
	if err != nil {
		return nil, err
	}
	return &skill.NativeHandlerResult{Output: map[string]any{"result": resp}, Evidence: []skill.EvidenceItem{{StepRef: in.SkillID, Field: "query", Value: call.req, Source: "graphreasoning.Service.Query"}}}, nil
}

func (g *graphRuntime) run(ctx context.Context, r Request, t *Turn, model ModelPair) (*GraphPreview, error) {
	p, scope := r.Graph, r.GraphScope
	if p.Domain == "" || p.Version == "" || len(p.Selected) > 300 || len(p.Objects) > 2 || len(p.Canvas) > 300 ||
		len(p.Skill) > 128 || len(p.Preset) > 256 || len(p.SelectedEdge) > 256 ||
		p.Skill == "" && (len(p.Objects) != 0 || p.Preset != "") {
		return nil, ErrInvalid
	}
	if sc := p.Scenario; sc != nil {
		if len(sc.Stage) > 32 || len(sc.RuleID) > 128 || len(sc.LinkID) > 256 || (sc.Request != nil && sc.Request.Mode != "simulate") {
			return nil, ErrInvalid
		}
	}
	view, m, presets, err := g.service.PublishedView(scope)
	if err != nil || m.Domain != p.Domain || m.Version != p.Version {
		return nil, ErrPageChanged
	}
	catalog := g.catalog(scope, presets)
	task, names, note, err := routeGraph(ctx, r, catalog, model)
	if err != nil || task.ID == "" && note == "" {
		return nil, err
	}
	if utf8.RuneCountInString(r.Message) > 2000 {
		return nil, ErrInvalid
	}
	t.Source, t.Domain, t.Version = "skill", m.Domain, m.Version
	receipt := &SkillReceipt{GraphSkill: task, Status: "clarify", Version: cmp.Or(task.SkillVersion, "1")}
	t.Skill = receipt
	if note != "" {
		t.Answer = note
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	start := time.Now()
	if p.GraphID != "" {
		history, err := view.ListGraphs(ctx, scope, p.GraphID)
		if err != nil {
			return nil, errors.Join(ErrGraphQuery, err)
		}
		if !slices.ContainsFunc(history, func(g graph.GraphInstance) bool { return g.Revision == p.Revision }) {
			return nil, ErrPageChanged
		}
	}
	if p.Scenario != nil && task.ID != explainRule && task.ID != verifyLinkBasis {
		t.Answer = "当前处于情景推演模式，仅支持「解释规则命中」与「核查关系依据」只读查证；如需查找路径或展开关联，请先退出情景推演。"
		return nil, nil
	}
	if task.ID == explainRule || task.ID == verifyLinkBasis {
		return g.runBasisSkill(ctx, r, t, view, m, scope, task, names, start)
	}
	var preset schema.GraphReasoningPreset
	for _, v := range presets {
		if v.ID == task.Preset {
			preset = v
		}
	}
	plan := graphPlan{task: task, page: p, model: m, preset: preset, scope: scope, svc: view, text: compact(r.Message)}
	req, anchor, note, err := plan.build(ctx, names)
	if err != nil {
		return nil, errors.Join(ErrGraphQuery, err)
	}
	if note != "" {
		if req.Mode == "paths" && (req.SourceID == "") != (req.TargetID == "") {
			receipt.Endpoints = []string{req.SourceID, req.TargetID}
		}
		t.Answer = note
		return nil, nil
	}
	req.AnchorID = anchor
	var resp *graph.QueryResponse
	if g.pilotTenant != "" && g.pilotTenant == scope.Tenant {
		resp, err = function.InvokeGraph(ctx, view, scope, req, task.ID, task.FunctionID, task.FunctionVersion)
		if err != nil {
			return nil, errors.Join(ErrGraphQuery, err)
		}
		receipt.Run = resp.FunctionRun
	} else {
		result, err := g.engine.ExecuteRequest(ctx, task.ID, skill.SkillExecutionRequest{Payload: map[string]any{"query": graphCall{view, scope, req}}}, nil, nil)
		if err != nil {
			return nil, errors.Join(ErrGraphQuery, err)
		}
		var ok bool
		resp, ok = result.Output["result"].(*graph.QueryResponse)
		if !ok || resp == nil {
			return nil, ErrGraphQuery
		}
	}
	// Do not deliver a result after the active model has been replaced.
	_, live, _, err := g.service.PublishedView(scope)
	if err != nil || live != m {
		return nil, ErrPageChanged
	}
	receipt.Status = "complete"
	receipt.ElapsedMS = time.Since(start).Milliseconds()
	receipt.Truncated = resp.Truncated
	receipt.Warnings = resp.Warnings
	receipt.Conditions = plan.conditions(req)
	t.Answer = graphAnswer(resp, anchor, plan.anchorLabel, receipt)
	if p.Skill != "" && r.Message == task.Label && len(p.Objects) > 0 {
		var labels []string
		for _, value := range p.Objects {
			if value != "" {
				labels = append(labels, value)
			}
		}
		if len(labels) > 0 {
			separator := "、"
			if task.Mode == "paths" {
				separator = " → "
			}
			t.Message = task.Label + " · " + strings.Join(labels, separator)
		}
	}
	return &GraphPreview{Request: req, Result: resp, Anchor: anchor}, nil
}

type graphPlan struct {
	task        GraphSkill
	page        *GraphPage
	model       *schema.OntologyModel
	preset      schema.GraphReasoningPreset
	scope       graph.Scope
	svc         *graph.Service
	text        string
	anchorLabel string
}

func (p graphPlan) conditions(q graph.QueryRequest) string {
	parts := []string{"全库"}
	if q.AsOf != "" {
		parts = append(parts, "截至 "+q.AsOf)
	}
	if len(q.ScopeNodeIDs) > 0 {
		parts[0] = fmt.Sprintf("仅画布对象（%d）", len(q.ScopeNodeIDs))
	}
	if q.Direction != "" {
		parts = append(parts, map[string]string{"both": "双向", "outbound": "正向", "inbound": "反向"}[q.Direction])
	}
	parts = append(parts, fmt.Sprintf("最多 %d 跳", q.MaxHops))
	if q.Mode == "penetrate" {
		parts = append(parts, fmt.Sprintf("阈值 %.2f%%", float64(q.ThresholdBps)/100))
	}
	if q.Preset != "" && len(q.Relations) == 0 {
		parts = append(parts, "按已发布模板")
	} else {
		labels := []string{}
		for _, rel := range p.model.Relations {
			if slices.Contains(q.Relations, rel.Type) {
				labels = append(labels, cmp.Or(rel.Alias, rel.Type))
			}
		}
		if len(labels) == len(p.model.Relations) {
			parts = append(parts, "全部关系")
		} else {
			parts = append(parts, strings.Join(labels, "、"))
		}
	}
	return strings.Join(parts, " · ")
}
