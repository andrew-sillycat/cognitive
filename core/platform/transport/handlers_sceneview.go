package transport

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
)

const sceneViewRoot = "/api/cognitive/scene-views"

func (s *server) registerSceneViews(mux *http.ServeMux) {
	mux.HandleFunc("GET "+sceneViewRoot, s.handleSceneViews)
	mux.HandleFunc("POST "+sceneViewRoot, s.handleSceneViews)
	mux.HandleFunc("GET "+sceneViewRoot+"/{id}/records", s.handleSceneViews)
}

func (s *server) sceneViewScope(w http.ResponseWriter, r *http.Request) (sceneview.Scope, bool) {
	ctx := r.Context()
	scope := sceneview.Scope{Tenant: strings.TrimSpace(TenantID(ctx)), Org: strings.TrimSpace(OrgID(ctx))}
	user := strings.TrimSpace(UserID(ctx))
	if _, ok := authn.PrincipalFromContext(ctx); !ok && scope.Tenant == "" && scope.Org == "" && user == "" {
		if id, ok := s.localDemoID(w, r); ok {
			scope.Tenant, scope.Org, user = "local-demo:"+id, "demo", "demo:"+id
		}
	}
	if scope.Tenant == "" || scope.Org == "" || user == "" {
		writeJSONStatus(w, 401, map[string]string{"message": "请登录后访问组织场景视图。"})
		return sceneview.Scope{}, false
	}
	if !hasFactoryPermission(r, "factory:read") {
		writeJSONStatus(w, 403, map[string]string{"message": "当前账号无权读取场景视图。"})
		return sceneview.Scope{}, false
	}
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
	switch {
	case r.PathValue("id") != "":
		query := r.URL.Query()
		revision, parseErr := strconv.Atoi(query.Get("revision"))
		if query.Get("base") == "" || parseErr != nil || revision <= 0 {
			fail(400, "请指定模型基线和发布修订号。")
			return
		}
		var data sceneview.Projection
		data, err = service.Records(ctx, scope, query.Get("base"), r.PathValue("id"), revision)
		if err == nil {
			writeJSON(w, data)
			return
		}
	case r.Method == http.MethodPost:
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
	default:
		catalog, err = service.Read(ctx, scope, canWrite)
	}
	switch {
	case err == nil:
		writeJSON(w, struct {
			*sceneview.Catalog
			CanWrite bool `json:"can_write"`
		}{catalog, canWrite})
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
