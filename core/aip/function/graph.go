package function

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	graph "dintal.io/harvest/foundry/graphreasoning"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// GraphBinding is selected by the server. Neither the client nor the model
// can supply a handler, a read scope, or a version override.
type GraphBinding struct {
	SkillID string
	Mode    string
	Spec    schema.FunctionSpec
}

// Registered graph ports describe the concrete JSON fields of QueryRequest
// and QueryResponse. Composite types are native Go contracts, not scalar
// columns and not editable Function Workbench drafts.
func RegisteredGraph(mode string) (GraphBinding, bool) {
	var id, skill string
	port := func(name, kind string, required bool) schema.FunctionPort {
		return schema.FunctionPort{Name: name, Kind: "native", Type: kind, Required: required}
	}
	inputs := []schema.FunctionPort{port("as_of", "string", false), port("relations", "[]string", false), port("maxHops", "int", false), port("scopeNodeIds", "[]string", false)}
	outputs := []schema.FunctionPort{port("graph", "Subgraph", true), port("truncated", "bool", true), port("warnings", "[]string", true)}
	switch mode {
	case "paths":
		id, skill = "graphFindPaths", "graph.find_paths"
		inputs = append(inputs, port("sourceId", "string", true), port("targetId", "string", true), port("direction", "string", false))
		outputs = append(outputs, port("paths", "[]PathResult", true))
	case "expand":
		id, skill = "graphExpand", "graph.expand"
		inputs = append(inputs, port("seedIds", "[]string", false), port("objectSet", "ObjectSetRef", false), port("direction", "string", false))
	case "penetrate":
		id, skill = "graphPenetrate", "graph.penetrate"
		inputs = append(inputs, port("targetId", "string", true), port("sourceId", "string", false), port("anchorId", "string", false), port("preset", "string", false), port("thresholdBps", "int64", false), port("weightField", "string", false))
		outputs = append(outputs, port("penetration", "PenetrationReport", true))
	case "cycles":
		id, skill = "graphCycles", "graph.cycles"
		inputs = append(inputs, port("anchorId", "string", false), port("preset", "string", false))
		outputs = append(outputs, port("cycles", "[]CycleResult", true))
	default:
		return GraphBinding{}, false
	}
	return GraphBinding{SkillID: skill, Mode: mode, Spec: schema.FunctionSpec{
		DefinitionEnvelope: schema.DefinitionEnvelope{ID: id, Name: id, Version: "1.0.0", Status: "published"},
		Mode:               "ontology_query", ImplementationRef: "registered:" + id, Inputs: inputs, Outputs: outputs,
	}}, true
}

// RegisteredGraphBasis describes read-only rule and link-basis explanation
// functions for Copilot without exposing simulation execution through InvokeGraph.
func RegisteredGraphBasis(mode string) (GraphBinding, bool) {
	port := func(name, kind string, required bool) schema.FunctionPort {
		return schema.FunctionPort{Name: name, Kind: "native", Type: kind, Required: required}
	}
	var id, skill string
	var inputs, outputs []schema.FunctionPort
	switch mode {
	case "explain_rule":
		id, skill = "graphExplainRule", "graph.explain_rule"
		inputs = []schema.FunctionPort{
			port("targetId", "string", true),
			port("ruleId", "string", false),
			port("stage", "string", false),
			port("as_of", "string", false),
			port("scopeNodeIds", "[]string", false),
		}
		outputs = []schema.FunctionPort{port("explanation", "RuleExplanation", true)}
	case "verify_link":
		id, skill = "graphVerifyLinkBasis", "graph.verify_link_basis"
		inputs = []schema.FunctionPort{
			port("edgeId", "string", false),
			port("contractId", "string", false),
			port("anchorId", "string", false),
			port("peerId", "string", false),
			port("stage", "string", false),
			port("as_of", "string", false),
			port("scopeNodeIds", "[]string", false),
		}
		outputs = []schema.FunctionPort{port("basis", "LinkBasisExplanation", true)}
	default:
		return GraphBinding{}, false
	}
	return GraphBinding{SkillID: skill, Mode: mode, Spec: schema.FunctionSpec{
		DefinitionEnvelope: schema.DefinitionEnvelope{ID: id, Name: id, Version: "1.0.0", Status: "published"},
		Mode:               "ontology_query", ImplementationRef: "registered:" + id, Inputs: inputs, Outputs: outputs,
	}}, true
}

func StampBasisRun(model *schema.OntologyModel, id, version string, payload any) (*graph.FunctionRun, error) {
	if model == nil || id == "" || version == "" {
		return nil, query.ErrInvalid
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &graph.FunctionRun{
		ID:           id,
		Version:      version,
		RunID:        rand.Text(),
		RequestHash:  fmt.Sprintf("%x", sha256.Sum256(raw)),
		Domain:       model.Domain,
		ModelVersion: model.Version,
	}, nil
}

// Go decoding checks field types. Apply the selected function's allowlist
// separately so a newly added request field is denied until registered.
func (b GraphBinding) checkPorts(req graph.QueryRequest) ([]byte, error) {
	raw, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	delete(fields, "mode")
	for _, p := range b.Spec.Inputs {
		if p.Required && len(fields[p.Name]) == 0 {
			return nil, query.ErrInvalid
		}
		delete(fields, p.Name)
	}
	if len(fields) > 0 {
		return nil, query.ErrInvalid
	}
	return raw, nil
}

// InvokeGraph pins the model for the whole run. A page may use a template
// that is unavailable to Copilot. Always check that distinction server-side.
func InvokeGraph(ctx context.Context, svc *graph.Service, scope graph.Scope, req graph.QueryRequest, skillID, id, version string) (*graph.QueryResponse, error) {
	return invokeGraph(ctx, svc, scope, req, skillID, id, version, nil)
}

// InvokeGraphBranch uses the same registered function, port and Skill checks.
// The branch is chosen by the server and is not an input port.
func InvokeGraphBranch(ctx context.Context, svc *graph.Service, scope graph.Scope, req graph.QueryRequest, skillID, id, version string, branch *graph.GraphBranch) (*graph.QueryResponse, error) {
	if branch == nil {
		return nil, query.ErrInvalid
	}
	return invokeGraph(ctx, svc, scope, req, skillID, id, version, branch)
}

func invokeGraph(ctx context.Context, svc *graph.Service, scope graph.Scope, req graph.QueryRequest, skillID, id, version string, branch *graph.GraphBranch) (*graph.QueryResponse, error) {
	b, ok := RegisteredGraph(req.Mode)
	if !ok || b.Spec.ID != id || b.Spec.Version != version || (skillID != "" && b.SkillID != skillID) ||
		req.Shock != nil || req.RelationShock != nil || req.DisabledEdgeIDs != nil || req.ExcludedBackingIDs != nil || req.ActionSimulation != nil || req.Spec != nil ||
		(req.ScopeNodeIDs != nil && len(req.ScopeNodeIDs) == 0) {
		return nil, query.ErrInvalid
	}
	raw, err := b.checkPorts(req)
	if err != nil {
		return nil, err
	}
	switch req.Mode {
	case "paths":
		if strings.TrimSpace(req.SourceID) == strings.TrimSpace(req.TargetID) || skillID != "" && (req.MaxHops < 2 || req.MaxHops > 5) {
			return nil, query.ErrInvalid
		}
	case "expand":
		if (req.ObjectSet != nil && req.ObjectSet.Revision < 1) || (req.ObjectSet != nil) == (len(req.SeedIDs) > 0) {
			return nil, query.ErrInvalid
		}
	}
	view, model, presets, err := svc.PublishedView(scope)
	if err != nil {
		return nil, err
	}
	if skillID != "" && (req.Mode == "cycles" || req.Mode == "penetrate") && !slices.ContainsFunc(presets, func(p schema.GraphReasoningPreset) bool {
		return p.ID == req.Preset && p.Algorithm == req.Mode && p.AllowCopilot && !p.Disabled
	}) {
		return nil, query.ErrInvalid
	}
	if req.AnchorID != "" && len(req.ScopeNodeIDs) > 0 && !slices.Contains(req.ScopeNodeIDs, req.AnchorID) {
		return nil, query.ErrInvalid
	}
	var out *graph.QueryResponse
	if branch == nil {
		out, err = view.Query(ctx, scope, req)
	} else {
		out, err = view.QueryBranch(ctx, scope, branch, req)
	}
	if err != nil {
		return nil, err
	}
	if out == nil || out.Mode != req.Mode || out.Simulation != nil || (out.Penetration != nil) != (req.Mode == "penetrate") {
		return nil, query.ErrInvalid
	}
	_, live, _, err := svc.PublishedView(scope)
	if err != nil || live != model {
		return nil, query.ErrInvalid
	}
	if branch != nil {
		if out.Baseline == nil {
			return nil, query.ErrInvalid
		}
		raw, err = json.Marshal([]any{json.RawMessage(raw), out.Baseline})
		if err != nil {
			return nil, err
		}
	}
	out.FunctionRun = &graph.FunctionRun{ID: id, Version: version, RunID: rand.Text(), RequestHash: fmt.Sprintf("%x", sha256.Sum256(raw)), Domain: model.Domain, ModelVersion: model.Version}
	return out, nil
}
