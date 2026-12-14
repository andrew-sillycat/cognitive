package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/ontology/query"
)

func (s *server) handleGraphReasoning(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	fail := func(code int, message string) { writeJSONStatus(w, code, map[string]string{"message": message}) }
	reader, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	svc := s.deps.GraphReasoning
	if svc == nil {
		fail(503, "图谱推演服务未启用")
		return
	}
	scope := objectScope(reader)
	var out any
	var err error
	if r.Method == http.MethodPost {
		if media, _, parseErr := mime.ParseMediaType(r.Header.Get("Content-Type")); parseErr != nil || media != "application/json" {
			fail(415, "请使用 JSON")
			return
		}
		var req graphreasoning.QueryRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF {
			fail(400, "无效的图谱推演请求")
			return
		}
		out, err = svc.Query(r.Context(), scope, req)
	} else {
		out, err = svc.Overview(r.Context(), scope, hasFactoryPermission(r, "factory:write"))
	}
	switch {
	case err == nil:
		writeJSON(w, out)
	case errors.Is(err, sql.ErrNoRows):
		fail(404, "对象或对象集不存在或无权访问")
	case errors.Is(err, query.ErrInvalid), errors.Is(err, query.ErrGroups):
		fail(400, "图谱推演参数无效")
	case errors.Is(err, context.DeadlineExceeded):
		fail(504, "推演超时，请缩小范围")
	default:
		fail(500, "图谱推演失败")
	}
}
