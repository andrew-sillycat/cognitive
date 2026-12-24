package transport

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"io"
	"net/http"
	"strconv"
	"strings"

	"dintal.io/harvest/aip/osdk"
	scope "dintal.io/harvest/foundry/osdk"
	"dintal.io/harvest/foundry/osdk/artifact"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
)

func osdkResponse(writer http.ResponseWriter, status int, value any, err error) {
	if err != nil {
		var problem *scope.Error
		if !errors.As(err, &problem) {
			problem = &scope.Error{Status: 500, Code: "OSDK_INTERNAL", Message: "服务内部错误"}
		}
		status = problem.Status
		value = problem
	}
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(value)
}
func osdkBody(writer http.ResponseWriter, req *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(writer, req.Body, 1<<20))
	if _, graph := dst.(*oag.QueryRequest); graph {
		decoder.UseNumber()
	}
	decoder.DisallowUnknownFields()
	if decoder.Decode(dst) != nil || decoder.Decode(new(any)) != io.EOF {
		osdkResponse(writer, 400, nil, scope.Invalid("请求 JSON 格式或字段不正确"))
		return false
	}
	return true
}
func (server *server) registerOSDK(mux *http.ServeMux) {
	for _, route := range []string{"GET /catalog", "GET /apps", "POST /apps", "GET /apps/{appId}", "PUT /apps/{appId}", "DELETE /apps/{appId}", "GET /apps/{appId}/credentials", "POST /apps/{appId}/credentials", "DELETE /apps/{appId}/credentials/{credentialId}", "GET /apps/{appId}/artifacts/{kind}", "POST /apps/{appId}/preview"} {
		method, pattern, _ := strings.Cut(route, " ")
		mux.HandleFunc(method+" /api/cognitive/osdk"+pattern, func(writer http.ResponseWriter, req *http.Request) { server.controlOSDK(writer, req, route) })
	}
}
func (server *server) controlOSDK(writer http.ResponseWriter, req *http.Request, route string) {
	permission := "factory:read"
	if req.Method != "GET" || strings.HasSuffix(route, "/credentials") {
		permission = "factory:write"
	}
	if !hasFactoryPermission(req, permission) {
		osdkResponse(writer, 403, nil, scope.Denied)
		return
	}
	ns, problem, code := resolveGroupNamespace(req)
	if problem != "" {
		failure := scope.Invalid(problem)
		if code == 403 {
			failure = scope.Denied
		}
		osdkResponse(writer, code, nil, failure)
		return
	}
	runtime := server.deps.OSDK
	store := runtime.Store
	ctx := req.Context()
	id := req.PathValue("appId")
	actor := groupActor(req).ID
	tenant := TenantID(ctx)
	org := OrgID(ctx)
	if server.deps.LocalBrowserDemo && server.deps.OSDKDemoTenant != "" {
		tenant = server.deps.OSDKDemoTenant
		org = tenant
	}
	cred := scope.Credential{Namespace: ns, AppID: id, Tenant: tenant, Org: org, Subject: actor, CreatedBy: actor}
	status := 200
	var payload any
	var err error
	var app scope.Application
	if id != "" {
		app, err = store.Get(ctx, ns, id)
		if err != nil {
			osdkResponse(writer, 500, nil, err)
			return
		}
	}
	switch route {
	case "GET /catalog":
		payload, err = store.Catalog(ctx, ns)
	case "GET /apps":
		var apps []scope.Application
		apps, err = store.List(ctx, ns)
		payload = map[string]any{"apps": apps}
	case "GET /apps/{appId}":
		payload, err = store.Describe(ctx, ns, id)
	case "POST /apps", "PUT /apps/{appId}":
		var input scope.Application
		if !osdkBody(writer, req, &input) {
			return
		}
		if id == "" {
			status = 201
		} else {
			input.Domain = app.Domain
		}
		payload, err = store.Save(ctx, ns, actor, id, input)
	case "DELETE /apps/{appId}":
		err = store.Disable(ctx, ns, id, actor)
		payload = map[string]bool{"ok": true}
	case "GET /apps/{appId}/credentials":
		var list []scope.Credential
		list, err = store.Credentials(ctx, ns, id)
		payload = map[string]any{"credentials": list}
	case "POST /apps/{appId}/credentials":
		var input struct {
			Name        string   `json:"name"`
			Permissions []string `json:"permissions"`
			Hours       int      `json:"expiresInHours"`
		}
		if !osdkBody(writer, req, &input) {
			return
		}
		cred.Name = input.Name
		cred.Permissions = input.Permissions
		var token string
		cred, token, err = store.Issue(ctx, cred, input.Hours)
		status = 201
		payload = map[string]any{"credential": cred, "token": token}
	case "DELETE /apps/{appId}/credentials/{credentialId}":
		err = store.Revoke(ctx, ns, id, req.PathValue("credentialId"), actor)
		payload = map[string]bool{"ok": true}
	case "GET /apps/{appId}/artifacts/{kind}":
		var resolved *scope.ResolvedApplication
		resolved, err = store.Resolve(ctx, ns, app)
		if err != nil {
			break
		}
		switch req.PathValue("kind") {
		case "typescript":
			payload = artifact.SDK(resolved)
		case "openapi.json":
			payload = artifact.OpenAPI(resolved)
		case "docs":
			payload = artifact.Docs(resolved)
		default:
			err = scope.Invalid("未知制品类型")
		}
	case "POST /apps/{appId}/preview":
		var input osdk.Request
		if !osdkBody(writer, req, &input) {
			return
		}
		cred.Permissions = []string{"objects:read", "queries:execute", "rules:evaluate", "actions:validate"}
		var session *osdk.Session
		session, err = runtime.Open(ctx, cred, true)
		if err == nil {
			payload, err = session.Call(ctx, input)
		}
	}
	osdkResponse(writer, status, payload, err)
}

func NewOSDKHandler(runtime *osdk.Runtime) http.Handler {
	mux := http.NewServeMux()
	routes := map[string]string{
		"POST /graph/query":                                       "graph_query",
		"POST /objectSets/query":                                  "object_set",
		"GET /metadata":                                           "metadata",
		"GET /objects/{objectType}":                               "list_objects",
		"GET /objects/{objectType}/{primaryKey}":                  "get_object",
		"GET /objects/{objectType}/{primaryKey}/links/{linkName}": "traverse_link",
		"POST /queries/{apiName}/execute":                         "execute_query",
		"POST /rules/{ruleId}/evaluate":                           "evaluate_rule",
		"POST /actions/{actionId}/apply":                          "validate_action",
		"GET /actions/requests/{idempotencyKey}":                  "action_request",
	}
	type sessionKey struct{}
	for route, kind := range routes {
		method, pattern, _ := strings.Cut(route, " ")
		mux.HandleFunc(method+" /api/osdk/v2/ontologies/{ontology}"+pattern, func(writer http.ResponseWriter, req *http.Request) {
			session := req.Context().Value(sessionKey{}).(*osdk.Session)
			if req.PathValue("ontology") != session.App.Domain {
				osdkResponse(writer, 403, nil, scope.Denied)
				return
			}
			if kind == "metadata" {
				osdkResponse(writer, 200, session.Metadata(), nil)
				return
			}
			input := osdk.Request{Kind: kind, Object: req.PathValue("objectType"), ID: req.PathValue("primaryKey"), Link: req.PathValue("linkName"), API: req.PathValue("apiName"), Rule: req.PathValue("ruleId"), Action: req.PathValue("actionId"), Key: req.PathValue("idempotencyKey")}
			if kind == "graph_query" {
				input.Graph = &oag.QueryRequest{}
				if !osdkBody(writer, req, input.Graph) {
					return
				}
			} else if method == "POST" {
				var body struct {
					ObjectSet  *query.ObjectSet `json:"objectSet"`
					Parameters map[string]any   `json:"parameters"`
					Inputs     map[string]any   `json:"inputs"`
					Mode       string           `json:"mode"`
					ID         string           `json:"primaryKey"`
					TargetID   string           `json:"targetId"`
					Target     struct {
						ID   string `json:"primaryKey"`
						Type string `json:"objectType"`
					} `json:"target"`
				}
				if !osdkBody(writer, req, &body) {
					return
				}
				input.ObjectSet = body.ObjectSet
				input.Params = body.Parameters
				input.Inputs = body.Inputs
				input.Mode = body.Mode
				input.ID = cmp.Or(body.Target.ID, body.ID, body.TargetID)
				input.Key = req.Header.Get("Idempotency-Key")
			} else {
				values := req.URL.Query()
				input.Token = values.Get("pageToken")
				if values.Has("pageSize") {
					size, err := strconv.Atoi(values.Get("pageSize"))
					if err != nil || len(values["pageSize"]) != 1 {
						osdkResponse(writer, 400, nil, scope.Invalid("pageSize 应为 1 到 100"))
						return
					}
					input.Size = &size
				}
			}
			value, err := session.Call(req.Context(), input)
			status := 200
			if result, ok := value.(*osdk.ActionResult); ok && result != nil && result.Status == "PENDING_APPROVAL" && kind == "validate_action" {
				status = 202
			}
			osdkResponse(writer, status, value, err)
		})
	}
	mux.HandleFunc("POST /api/osdk/v2/apps/{appId}/mcp", func(writer http.ResponseWriter, req *http.Request) {
		session := req.Context().Value(sessionKey{}).(*osdk.Session)
		server, err := session.MCP(req.PathValue("appId"), strings.Fields(req.Header.Get("Authorization"))[1])
		if err != nil {
			osdkResponse(writer, 500, nil, err)
			return
		}
		server.ServeHTTP(writer, req)
	})
	mux.HandleFunc("/", func(writer http.ResponseWriter, req *http.Request) { osdkResponse(writer, 403, nil, scope.Denied) })
	return http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		fields := strings.Fields(req.Header.Get("Authorization"))
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") || len(req.Header.Values("Authorization")) != 1 {
			osdkResponse(writer, 401, nil, scope.Unauthorized)
			return
		}
		cred, err := runtime.Store.Authenticate(req.Context(), fields[1])
		if err != nil {
			osdkResponse(writer, 500, nil, err)
			return
		}
		session, err := runtime.Open(req.Context(), cred, false)
		if err != nil {
			osdkResponse(writer, 500, nil, err)
			return
		}
		mux.ServeHTTP(writer, req.WithContext(context.WithValue(req.Context(), sessionKey{}, session)))
	})
}
