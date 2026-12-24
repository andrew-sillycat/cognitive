package transport

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
)

// The same authenticated scope as ObjectSets, including the isolated demo
// tenant. A request may narrow the graph but cannot supply its own authority.
func (s *server) handleOAGQuery(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	fail := func(status int, code oag.ErrorCode, msg string) {
		writeJSONStatus(w, status, map[string]any{"ok": false, "code": code, "message": msg})
	}
	scope, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	if s.deps.OAG == nil {
		fail(503, oag.ErrRegistryUnavailable, "未配置查询服务")
		return
	}
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		fail(415, oag.ErrInvalidConstraint, "请使用 JSON")
		return
	}
	var req oag.QueryRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF {
		fail(400, oag.ErrInvalidConstraint, "查询格式错误")
		return
	}
	tenant := objectScope(scope).DataTenant
	c := &req.Constraints
	if tenant == "" || c.TenantID != "" && c.TenantID != tenant || c.PermissionScope != "" && c.PermissionScope != oag.ScopeAgentDefault {
		fail(403, oag.ErrPermissionDenied, "无权访问指定范围")
		return
	}
	c.TenantID = tenant
	c.PermissionScope = oag.ScopeAgentDefault
	switch req.QueryType {
	case oag.QueryObjectLookup, oag.QueryObjectSearch, oag.QuerySchemaLookup, oag.QuerySchemaMeta:
	case oag.QueryRelationLookup, oag.QueryNeighborhood, oag.QueryGraphTraverse, oag.QueryEvidenceLookup, oag.QueryExplain:
		if req.Output.Evidence != "none" {
			req.Output.IncludeEvidence = true
		}
	default:
		fail(400, oag.ErrInvalidQueryType, "不支持的查询")
		return
	}
	result, err := s.deps.OAG.BusinessGraphQuery(r.Context(), req)
	if err != nil {
		var qe *oag.QueryError
		if !errors.As(err, &qe) || qe.Code == oag.ErrRegistryUnavailable {
			fail(503, oag.ErrRegistryUnavailable, "查询服务暂不可用")
			return
		}
		status := 400
		if qe.Code == oag.ErrPermissionDenied {
			status = 403
		}
		fail(status, qe.Code, qe.Message)
		return
	}
	writeJSONStatus(w, 200, map[string]any{"ok": true, "result": result})
}
