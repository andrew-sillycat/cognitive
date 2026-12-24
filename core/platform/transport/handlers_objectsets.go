package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/sceneview"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
)

func objectScope(sc sceneview.Scope) objectset.Scope {
	t := sc.Tenant
	if strings.HasPrefix(t, "local-demo:") && sc.DemoTenant != "" {
		t = sc.DemoTenant
	}
	return objectset.Scope{Tenant: sc.Tenant, Org: sc.Org, User: sc.User, DataTenant: t}
}
func (s *server) handleObjectSets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	fail := func(code int, msg string) { writeJSONStatus(w, code, map[string]string{"message": msg}) }
	sc, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	scope := objectScope(sc)
	svc := s.deps.ObjectSets
	if svc == nil {
		fail(503, "对象集服务未启用")
		return
	}
	ctx := r.Context()
	var out any
	var err error
	canWrite := hasFactoryPermission(r, "factory:write")
	if r.Method == http.MethodGet {
		var assets []objectset.Asset
		assets, err = svc.List(ctx, scope, r.URL.Query().Get("id"))
		out = map[string]any{"assets": assets, "catalog": svc.Reader(scope).Catalog, "canWrite": canWrite, "sample": scope.Tenant != scope.DataTenant}
	} else {
		if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
			fail(415, "请使用 JSON")
			return
		}
		var b struct {
			Action string          `json:"action"`
			Asset  objectset.Asset `json:"asset"`
			Limit  int             `json:"limit"`
			Offset int             `json:"offset"`
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
		d.DisallowUnknownFields()
		if d.Decode(&b) != nil || d.Decode(new(any)) != io.EOF {
			fail(400, "无效的对象集请求")
			return
		}
		switch b.Action {
		case "preview", "execute":
			a := b.Asset
			if b.Action == "execute" {
				a, err = svc.Resolve(ctx, scope, a.ID, a.Revision)
			}
			if err == nil {
				a.Definition.Offset = b.Offset
				a.Definition.Limit = b.Limit
				out, err = svc.Reader(scope).Execute(ctx, &a.Definition)
			}
		case "impact":
			if s.deps.LogicRuntime == nil || s.deps.LogicRuntime.Store == nil {
				fail(503, "Logic 依赖检查不可用")
				return
			}
			if _, err = svc.Resolve(ctx, scope, b.Asset.ID, b.Asset.Revision); err == nil {
				space, ok := logicAssetSpace(w, r)
				if !ok {
					return
				}
				out, err = s.deps.LogicRuntime.ObjectSetImpact(ctx, space, b.Asset.ID)
			}
		case "save", "archive":
			if !canWrite {
				fail(403, "无权修改对象集")
				return
			}
			out, err = svc.Save(ctx, scope, b.Asset, b.Action == "archive")
		default:
			err = query.ErrInvalid
		}
	}
	switch {
	case err == nil:
		writeJSON(w, out)
	case errors.Is(err, sql.ErrNoRows):
		fail(404, "对象集不存在或无权访问")
	case errors.Is(err, objectset.ErrConflict):
		fail(409, err.Error())
	case errors.Is(err, query.ErrInvalid), errors.Is(err, query.ErrGroups):
		fail(400, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		fail(504, "查询超时，请缩小范围")
	default:
		fail(500, "对象集查询失败")
	}
}
