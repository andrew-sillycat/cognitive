package transport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"

	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
)

const sceneViewRoot = "/api/cognitive/scene-views"
const (
	scenePublished = "GET " + sceneViewRoot + "/{id}/published"
	sceneRecords   = "GET " + sceneViewRoot + "/{id}/records"
	sceneDetail    = "GET " + sceneViewRoot + "/{id}/records/{recordId}"
	sceneValidate  = "POST " + sceneViewRoot + "/{id}/records/{recordId}/actions/{actionId}/validate"
	sceneApply     = "POST " + sceneViewRoot + "/{id}/records/{recordId}/actions/{actionId}/apply"
	sceneRequest   = "GET " + sceneViewRoot + "/{id}/action-requests/{requestKey}"
)

func (s *server) registerSceneViews(mux *http.ServeMux) {
	mux.HandleFunc("GET "+sceneViewRoot, s.handleSceneViews)
	mux.HandleFunc("POST "+sceneViewRoot, s.handleSceneViews)
	for _, pattern := range []string{scenePublished, sceneRecords, sceneDetail, sceneValidate, sceneApply, sceneRequest} {
		mux.HandleFunc(pattern, s.handlePublishedScene)
	}
}

func (s *server) readerScope(w http.ResponseWriter, r *http.Request) sceneview.Scope {
	ctx := r.Context()
	scope := sceneview.Scope{Tenant: strings.TrimSpace(TenantID(ctx)), Org: strings.TrimSpace(OrgID(ctx))}
	user := strings.TrimSpace(UserID(ctx))
	if strings.HasPrefix(scope.Tenant, "local-demo:") {
		return sceneview.Scope{}
	}
	if _, ok := authn.PrincipalFromContext(ctx); !ok && scope.Tenant == "" && scope.Org == "" && user == "" {
		if id, ok := s.localDemoID(w, r); ok {
			scope.Tenant, scope.Org, user = "local-demo:"+id, "demo", "demo:"+id
			scope.DemoTenant = s.deps.OSDKDemoTenant
		}
	}
	scope.User = user
	return scope
}
func (s *server) sceneViewScope(w http.ResponseWriter, r *http.Request) (sceneview.Scope, bool) {
	scope := s.readerScope(w, r)
	if scope.Tenant == "" || scope.Org == "" || scope.User == "" {
		writeJSONStatus(w, 401, map[string]string{"message": "请登录后访问组织数据。"})
		return sceneview.Scope{}, false
	}
	if !hasFactoryPermission(r, "factory:read") {
		writeJSONStatus(w, 403, map[string]string{"message": "当前账号无权读取组织数据。"})
		return sceneview.Scope{}, false
	}
	scope.Evaluator = sceneEvaluator{server: s}
	return scope, true
}

func (s *server) handleSceneViews(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	fail := func(status int, message string) { writeJSONStatus(w, status, map[string]string{"message": message}) }
	scope, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	service := s.deps.SceneViews
	if service == nil {
		fail(503, "场景视图服务未启用。")
		return
	}
	canWrite := hasFactoryPermission(r, "factory:write")
	ctx := r.Context()
	var catalog *sceneview.Catalog
	var err error
	if r.Method == http.MethodPost {
		if !canWrite {
			fail(403, "当前账号无权修改场景视图。")
			return
		}
		if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
			fail(415, "请使用 JSON 提交视图配置。")
			return
		}
		var body struct {
			sceneview.Change
			Revision *int `json:"revision"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		dec.DisallowUnknownFields()
		if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF || body.Base == "" || body.Revision == nil || *body.Revision < 0 {
			fail(400, "请提供模型基线、修订号和合法的视图配置。")
			return
		}
		body.Change.Revision = *body.Revision
		catalog, err = service.Change(ctx, scope, body.Change)
	} else {
		catalog, err = service.Read(ctx, scope, canWrite)
	}
	if err == nil {
		writeJSON(w, struct {
			*sceneview.Catalog
			CanWrite          bool `json:"can_write"`
			CanExecuteActions bool `json:"can_execute_actions"`
		}{catalog, canWrite, canExecuteScene(r, scope) && s.deps.Operational != nil})
		return
	}
	sceneError(w, err)
}

func sceneError(w http.ResponseWriter, err error) {
	fail := func(status int, message string) { writeJSONStatus(w, status, map[string]string{"message": message}) }
	switch {
	case errors.Is(err, sceneview.ErrQuery):
		fail(400, err.Error())
	case errors.Is(err, sceneview.ErrPreflight), errors.Is(err, sceneview.ErrReplay), errors.Is(err, sceneview.ErrDrift):
		fail(409, err.Error())
	case errors.Is(err, sceneview.ErrConflict):
		fail(409, sceneview.ErrConflict.Error())
	case errors.Is(err, sceneview.ErrNotFound):
		fail(404, sceneview.ErrNotFound.Error())
	case errors.Is(err, sceneview.ErrInvalid):
		fail(422, err.Error())
	default:
		fail(500, "场景视图操作未完成，请刷新并核对最新版本。")
	}
}

func canExecuteScene(r *http.Request, scope sceneview.Scope) bool {
	principal, verified := authn.PrincipalFromContext(r.Context())
	if !verified {
		return scope.DemoTenant != ""
	}
	return slices.ContainsFunc(principal.Permissions, func(permission string) bool {
		return permission == "actions:execute" || permission == "operational:propose" || permission == "scene:execute"
	})
}

func (s *server) handlePublishedScene(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	fail := func(status int, message string) { writeJSONStatus(w, status, map[string]string{"message": message}) }
	scope, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	if s.deps.SceneViews == nil {
		fail(503, "场景视图服务未启用。")
		return
	}
	canExecute := canExecuteScene(r, scope)
	pilot := s.deps.PilotTenant != "" && s.deps.PilotTenant == scope.Tenant
	if (r.Pattern == sceneApply || pilot && (r.Pattern == sceneValidate || r.Pattern == sceneRequest)) && !canExecute {
		fail(403, "当前账号无权提交行动。")
		return
	}
	if (r.Pattern == sceneApply || r.Pattern == sceneRequest || pilot && r.Pattern == sceneValidate) && s.deps.Operational == nil {
		fail(503, "行动审批服务未启用。")
		return
	}
	ctx, query := r.Context(), r.URL.Query()
	revision, err := strconv.Atoi(query.Get("revision"))
	if err != nil || query.Get("base") == "" || revision < 1 {
		fail(400, "请指定模型基线和发布修订号。")
		return
	}
	pub, err := s.deps.SceneViews.Published(ctx, scope, query.Get("base"), r.PathValue("id"), revision)
	if err != nil {
		sceneError(w, err)
		return
	}
	pub.CanExecuteActions = canExecute && s.deps.Operational != nil && pub.View.Source == "instances"
	if pilot {
		principal, verified := authn.PrincipalFromContext(ctx)
		pub.RequireExistingCase(s.deps.Operational, func(action, kind, id string) bool {
			return verified && humanCaseActor(principal) && principal.AllowsAction(action, kind, id)
		})
	}
	recordID, actionID := r.PathValue("recordId"), r.PathValue("actionId")
	var response any
	status := 200
	switch r.Pattern {
	case scenePublished:
		response = pub
	case sceneRecords:
		filter := sceneview.Query{Keyword: query.Get("q"), PageToken: query.Get("pageToken"), Controls: map[string]string{}}
		if query.Has("setId") || query.Has("setRevision") {
			rev, e := strconv.Atoi(query.Get("setRevision"))
			if e != nil || s.deps.ObjectSets == nil {
				sceneError(w, sceneview.ErrQuery)
				return
			}
			sc := objectScope(scope)
			a, e := s.deps.ObjectSets.Resolve(ctx, sc, query.Get("setId"), rev)
			if e != nil || a.Output != pub.View.Entity {
				sceneError(w, sceneview.ErrQuery)
				return
			}
			filter.Set = &a.Definition
			filter.Executor = s.deps.ObjectSets.Reader(sc)
		}
		if query.Has("limit") {
			filter.Limit, err = strconv.Atoi(query.Get("limit"))
			if err != nil || filter.Limit < 1 || filter.Limit > 100 {
				sceneError(w, sceneview.ErrQuery)
				return
			}
		}
		for key, values := range query {
			if path, ok := strings.CutPrefix(key, "ctrl."); ok {
				if len(values) != 1 {
					sceneError(w, sceneview.ErrQuery)
					return
				}
				filter.Controls[path] = values[0]
			}
		}
		if path := query.Get("controlField"); path != "" {
			filter.Controls[path] = query.Get("controlValue")
		}
		response, err = pub.Records(ctx, filter)
	case sceneDetail:
		_, response, err = pub.Detail(ctx, recordID, "")
	case sceneRequest:
		response, err = pub.Request(ctx, s.deps.Operational, r.PathValue("requestKey"), "")
	case sceneValidate, sceneApply:
		if pilot {
			principal, verified := authn.PrincipalFromContext(r.Context())
			if !verified || !humanCaseActor(principal) || !principal.AllowsAction(actionID, pub.View.Entity, recordID) {
				fail(403, "当前账号无权对该对象提交行动。")
				return
			}
		}
		if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
			fail(415, "请使用 JSON 提交行动参数。")
			return
		}
		var input sceneview.ActionInput
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			fail(400, "请提供合法的行动参数。")
			return
		}
		if r.Pattern == sceneValidate {
			response, err = pub.Validate(ctx, recordID, actionID, input)
		} else {
			result, applyErr := pub.Apply(ctx, s.deps.Operational, recordID, actionID, r.Header.Get("Idempotency-Key"), input)
			response, err = result, applyErr
			if result.Status == "PENDING_APPROVAL" {
				status = 202
			}
		}
	}
	if err != nil {
		sceneError(w, err)
		return
	}
	writeJSONStatus(w, status, response)
}

type sceneEvaluator struct {
	server *server
	rules  *logicassets.Reader
}

func (adapter sceneEvaluator) Evaluate(ctx context.Context, namespace, actor string, option sceneview.CheckOption, inputs map[string]any, persist bool) (sceneview.Evaluation, error) {
	deps := adapter.server.deps
	values := make(map[string]any, len(inputs))
	for name, value := range inputs {
		switch typed := value.(type) {
		case int64:
			value = float64(typed)
		case int:
			value = float64(typed)
		}
		values[name] = value
	}
	if option.Kind == "function" && deps.Functions != nil {
		definition, err := deps.Functions.Get(ctx, namespace, option.Ref, option.Version)
		if err != nil {
			return sceneview.Evaluation{}, err
		}
		run, err := aipfunction.EvaluateDefinition(ctx, deps.Functions, namespace, *definition, values)
		if err != nil {
			return sceneview.Evaluation{}, err
		}
		if len(definition.Spec.Outputs) != 1 {
			return sceneview.Evaluation{}, sceneview.ErrInvalid
		}
		return sceneview.Evaluation{Value: run.Outputs[definition.Spec.Outputs[0].Name]}, nil
	}
	if option.Kind == "rule" && deps.LogicRuntime != nil {
		var run *logicassets.Run
		var err error
		if adapter.rules != nil {
			run, err = deps.LogicRuntime.RunTransactionalRule(ctx, adapter.rules, namespace, option.Ref, option.Version, actor, values)

		} else {
			run, err = deps.LogicRuntime.RunPinned(ctx, namespace, option.Ref, option.Version, actor, values, persist)
		}
		if err != nil {
			return sceneview.Evaluation{}, err
		}
		if run == nil || run.Status != "completed" || run.Version != option.Version {
			return sceneview.Evaluation{}, sceneview.ErrInvalid
		}
		value := run.Output
		if object, ok := value.(map[string]any); ok {
			value = object["matched"]
		}
		if matched, ok := value.(bool); ok {
			return sceneview.Evaluation{Matched: matched, RunID: run.ID}, nil
		}
	}
	return sceneview.Evaluation{}, sceneview.ErrInvalid
}
