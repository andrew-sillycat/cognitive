package transport

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"dintal.io/harvest/aip/copilot"
	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/ontology/query"
	"dintal.io/ontology/schema"
)

func writeGraphResult(w http.ResponseWriter, r *http.Request, out any, err error) {
	fail := func(code int, message string) {
		writeJSONStatus(w, code, map[string]string{"message": message})
	}
	switch {
	case err == nil:
		writeJSON(w, out)
	case errors.Is(err, context.Canceled) || (r != nil && errors.Is(r.Context().Err(), context.Canceled)):
		writeJSONStatus(w, 499, map[string]string{"message": "请求已取消"})
	case errors.Is(err, sql.ErrNoRows):
		fail(404, "对象、对象集或子图不存在或无权访问")
	case errors.Is(err, graphreasoning.ErrConflict):
		fail(409, err.Error())
	case errors.Is(err, query.ErrInvalid), errors.Is(err, query.ErrGroups):
		fail(400, "关系探索参数无效")
	case errors.Is(err, context.DeadlineExceeded) || (r != nil && errors.Is(r.Context().Err(), context.DeadlineExceeded)):
		fail(504, "关系探索超时，请缩小范围")
	default:
		fail(500, "关系探索失败")
	}
}

func decodeStrictJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if media, _, parseErr := mime.ParseMediaType(r.Header.Get("Content-Type")); parseErr != nil || media != "application/json" {
		writeJSONStatus(w, 415, map[string]string{"message": "请使用 JSON"})
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
	decoder.DisallowUnknownFields()
	if decoder.Decode(target) != nil || decoder.Decode(new(any)) != io.EOF {
		writeJSONStatus(w, 400, map[string]string{"message": "无效的关系探索请求"})
		return false
	}
	return true
}

func (s *server) handleGraphReasoning(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	reader, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	svc := s.deps.GraphReasoning
	if svc == nil {
		writeJSONStatus(w, 503, map[string]string{"message": "关系探索服务未启用"})
		return
	}
	scope := objectScope(reader)
	if r.Method == http.MethodPost {
		var req graphreasoning.QueryRequest
		if !decodeStrictJSON(w, r, &req) {
			return
		}
		var out *graphreasoning.QueryResponse
		var err error
		if b, ok := aipfunction.RegisteredGraph(req.Mode); ok && s.deps.PilotTenant != "" && s.deps.PilotTenant == scope.Tenant {
			out, err = aipfunction.InvokeGraph(r.Context(), svc, scope, req, "", b.Spec.ID, b.Spec.Version)
		} else if req.AnchorID != "" {
			err = query.ErrInvalid
		} else {
			out, err = svc.Query(r.Context(), scope, req)
		}
		writeGraphResult(w, r, out, err)
		return
	}
	out, err := svc.Overview(r.Context(), scope, hasFactoryPermission(r, "factory:write"))
	if err == nil && s.deps.Copilot != nil {
		writeJSON(w, struct {
			*graphreasoning.Overview
			Skills []copilot.GraphSkill `json:"skills"`
		}{out, s.deps.Copilot.GraphSkills(scope, out.ReasoningPresets)})
		return
	}
	writeGraphResult(w, r, out, err)
}

func (s *server) handleGraphPreview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	reader, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	if !hasFactoryPermission(r, "factory:write") {
		writeJSONStatus(w, 403, map[string]string{"message": "无权试运行分析模板"})
		return
	}
	if s.deps.GraphReasoning == nil {
		writeJSONStatus(w, 503, map[string]string{"message": "关系探索服务未启用"})
		return
	}
	var body struct {
		Template schema.GraphReasoningPreset `json:"template"`
		TargetID string                      `json:"targetId"`
	}
	if !decodeStrictJSON(w, r, &body) {
		return
	}
	out, err := s.deps.GraphReasoning.Preview(r.Context(), objectScope(reader), body.Template, body.TargetID)
	writeGraphResult(w, r, out, err)
}

func (s *server) handleGraphInstances(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	reader, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	svc := s.deps.GraphReasoning
	if svc == nil {
		writeJSONStatus(w, 503, map[string]string{"message": "关系探索服务未启用"})
		return
	}
	scope := objectScope(reader)
	if r.Method == http.MethodGet {
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if id == "" {
			list, err := svc.ListGraphs(r.Context(), scope, "")
			writeGraphResult(w, r, map[string]any{
				"graphs":         list,
				"canWriteGraphs": hasFactoryPermission(r, "factory:write"),
			}, err)
			return
		}
		rev := 0
		if rawRev := strings.TrimSpace(r.URL.Query().Get("revision")); rawRev != "" {
			parsed, parseErr := strconv.Atoi(rawRev)
			if parseErr != nil || parsed < 1 {
				writeGraphResult(w, r, nil, query.ErrInvalid)
				return
			}
			rev = parsed
		}
		rootID := strings.TrimSpace(r.URL.Query().Get("rootId"))
		out, err := svc.HydrateGraph(r.Context(), scope, id, rev, rootID)
		writeGraphResult(w, r, out, err)
		return
	}

	if !hasFactoryPermission(r, "factory:write") {
		writeJSONStatus(w, 403, map[string]string{"message": "无权修改子图实例"})
		return
	}
	var req graphreasoning.GraphMutationRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	if req.Action != "save" && req.Action != "archive" {
		writeGraphResult(w, r, nil, query.ErrInvalid)
		return
	}
	// Disallow client-supplied IDs when creating a new subgraph over HTTP to prevent private-ID probing/squatting.
	if req.Action == "save" && req.Graph.Revision == 0 && strings.TrimSpace(req.Graph.ID) != "" {
		writeGraphResult(w, r, nil, query.ErrInvalid)
		return
	}
	out, err := svc.SaveGraph(r.Context(), scope, req.Graph, req.Action == "archive")
	writeGraphResult(w, r, out, err)
}

// Object links can point outside the bounded overview. Resolve only the requested
// object's direct neighbors, using the same scope and limits as an explicit expand.
func (s *server) handleGraphNeighborhood(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	reader, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	svc := s.deps.GraphReasoning
	if svc == nil {
		writeJSONStatus(w, 503, map[string]string{"message": "关系探索服务未启用"})
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	entity := strings.TrimSpace(r.URL.Query().Get("entityType"))
	out, err := svc.Query(r.Context(), objectScope(reader), graphreasoning.QueryRequest{
		Mode: "expand", SeedIDs: []string{id}, MaxHops: 1, Direction: "both",
	})
	if err != nil {
		writeGraphResult(w, r, nil, err)
		return
	}
	for _, node := range out.Graph.Nodes {
		if node.ID == id && (entity == "" || node.EntityType == entity) {
			writeGraphResult(w, r, out.Graph, nil)
			return
		}
	}
	writeGraphResult(w, r, nil, sql.ErrNoRows)
}

func (s *server) handleGraphNodeSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	reader, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	svc := s.deps.GraphReasoning
	if svc == nil {
		writeJSONStatus(w, 503, map[string]string{"message": "关系探索服务未启用"})
		return
	}
	scope := objectScope(reader)
	nodes, err := svc.SearchNodes(
		r.Context(),
		scope,
		r.URL.Query().Get("q"),
		r.URL.Query().Get("entityType"),
		r.URL.Query().Get("interface"),
	)
	writeGraphResult(w, r, map[string]any{"nodes": nodes}, err)
}

type graphEvaluator struct {
	functions *functions.Service
	runtime   *logicruntime.Runtime
}

func (adapter graphEvaluator) EvaluateFunction(ctx context.Context, namespace string, def functions.Definition, inputs map[string]any) (map[string]any, error) {
	if adapter.functions == nil {
		return nil, query.ErrInvalid
	}
	values := make(map[string]any, len(inputs))
	for k, v := range inputs {
		switch typed := v.(type) {
		case int64:
			v = float64(typed)
		case int:
			v = float64(typed)
		}
		values[k] = v
	}
	run, err := aipfunction.EvaluateDefinition(ctx, adapter.functions, namespace, def, values)
	if err != nil {
		if adapter.functions.ValidateValues(ctx, namespace, def.Spec.Inputs, values) == nil {
			run, err = aipfunction.Evaluate(ctx, def.Spec, values)
		}
	}
	if err != nil || run == nil {
		return nil, cmp.Or(err, query.ErrInvalid)
	}
	return run.Outputs, nil
}

func (adapter graphEvaluator) EvaluateRule(ctx context.Context, namespace, ruleID, version, actor string, inputs map[string]any) (bool, error) {
	if adapter.runtime == nil {
		return false, query.ErrInvalid
	}
	values := make(map[string]any, len(inputs))
	for k, v := range inputs {
		switch typed := v.(type) {
		case int64:
			v = float64(typed)
		case int:
			v = float64(typed)
		}
		values[k] = v
	}
	run, err := adapter.runtime.RunPinned(ctx, namespace, ruleID, version, actor, values, false)
	if err != nil {
		return false, err
	}
	if run == nil || run.Status != "completed" || (version != "" && run.Version != version) {
		return false, query.ErrInvalid
	}
	out := run.Output
	if obj, ok := out.(map[string]any); ok {
		out = obj["matched"]
	}
	matched, ok := out.(bool)
	if !ok {
		return false, query.ErrInvalid
	}
	return matched, nil
}
