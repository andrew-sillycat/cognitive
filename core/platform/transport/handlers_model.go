package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	aipask "dintal.io/harvest/aip/ask"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
)

// POST /api/cognitive/model/validate
// Body: 模型草案（YAML 或 JSON，YAML 是 JSON 超集，统一走 modelcheck.ValidateBytes）。
// 无状态草案体检：返回聚合的完善性 issue 清单（不在首错处中断）。
// 解析失败回 400；解析成功即使有 error 级 issue 也回 200（体检结果本身是正常响应）。
func (s *server) handleModelValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20)) // 4MiB 上限，草案不该更大
	if err != nil {
		http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		http.Error(w, "empty model draft", http.StatusBadRequest)
		return
	}
	report, err := modelcheck.ValidateBytes(body)
	if err != nil {
		http.Error(w, "invalid model draft: "+err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, report)
}

// /api/cognitive/model/{entity_type}/mappings
// /api/cognitive/model/{entity_type}/mappings/{key}
// /api/cognitive/model/{entity_type}/mappings/validate
//
//	GET    .../mappings            列出
//	POST   .../mappings            创建/更新（declared 自审批写回）
//	POST   .../mappings/validate   只体检不写回
//	PUT    .../mappings/{key}      更新（key 取自路径）
//	DELETE .../mappings/{key}      删除
func (s *server) handleModelMappings(w http.ResponseWriter, r *http.Request) {
	if s.deps.Mapping == nil {
		http.Error(w, "mapping service not configured", http.StatusServiceUnavailable)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/model/")
	idx := strings.Index(rest, "/mappings")
	if idx <= 0 {
		http.Error(w, "entity_type is required", http.StatusBadRequest)
		return
	}
	entityType := rest[:idx]
	tail := strings.Trim(strings.TrimPrefix(rest[idx:], "/mappings"), "/") // "", "validate", or "{key}"
	actor := firstQuery(r, "actor", "FDE")
	ctx := r.Context()

	switch {
	case tail == "" && r.Method == http.MethodGet:
		list, err := s.deps.Mapping.ListMappings(ctx, entityType)
		writeMappingResponse(w, map[string]any{"entity_type": entityType, "mappings": list}, err)
	case tail == "" && r.Method == http.MethodPost:
		b, ok := decodeMapping(w, r)
		if !ok {
			return
		}
		res, err := s.deps.Mapping.UpsertMapping(ctx, entityType, actor, b)
		writeMappingResponse(w, res, err)
	case tail == "validate" && r.Method == http.MethodPost:
		b, ok := decodeMapping(w, r)
		if !ok {
			return
		}
		report, err := s.deps.Mapping.ValidateBinding(ctx, entityType, b)
		writeMappingResponse(w, report, err)
	case tail != "" && tail != "validate" && r.Method == http.MethodPut:
		b, ok := decodeMapping(w, r)
		if !ok {
			return
		}
		b.Key = tail
		res, err := s.deps.Mapping.UpsertMapping(ctx, entityType, actor, b)
		writeMappingResponse(w, res, err)
	case tail != "" && tail != "validate" && r.Method == http.MethodDelete:
		deleted, err := s.deps.Mapping.DeleteMapping(ctx, entityType, actor, tail)
		if err == nil && !deleted {
			http.Error(w, "mapping not found", http.StatusNotFound)
			return
		}
		writeMappingResponse(w, map[string]any{"deleted": deleted, "mapping_key": tail}, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// POST /api/ask
// Body: {"query": "..."}; tenant/user always come from the verified token.
// 返回 reasoning trace + answer。trace 异步上报到 agentops，反向索引同步落库。
func (s *server) handleAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.Ask == nil {
		http.Error(w, "ask service not configured", http.StatusServiceUnavailable)
		return
	}
	var req aipask.AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	req.TenantID = TenantID(r.Context())
	req.UserID = UserID(r.Context())
	resp, err := s.deps.Ask.Ask(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, resp)
}
