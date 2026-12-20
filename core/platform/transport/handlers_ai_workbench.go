package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	factory "dintal.io/harvest/fde/factory"
	"dintal.io/harvest/platform/pagination"
)

// maxUploadBytes 文档上传体积上限（契约 §错误 413）。
const maxUploadBytes = 12 << 20 // 12 MiB

// handleAIWorkbenchSessionsRoot 处理 POST /api/ai-workbench/sessions（新建会话，契约 §1）。
func (s *server) handleAIWorkbenchSessionsRoot(w http.ResponseWriter, r *http.Request) {
	if s.deps.AIWorkbench == nil {
		http.Error(w, "ai-workbench service not configured", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req factory.CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	result, err := s.deps.AIWorkbench.CreateSession(r.Context(), req)
	writeAIWorkbenchResponse(w, result, err)
}

// handleAIWorkbenchSessions 处理熔炉坊会话子资源（契约 §2/§3/§4/§5/§6/§8/§9）：
//
//	GET    /sessions/{id}                     会话信息
//	POST   /sessions/{id}/messages            发消息→卡片
//	GET    /sessions/{id}/entities            可用实体（分页）
//	POST   /sessions/{id}/documents           文档上传（multipart）
//	GET    /sessions/{id}/cards               卡片流（分页）
//	GET    /sessions/{id}/context             上下文查询
//	POST   /sessions/{id}/context             上下文加载
//	DELETE /sessions/{id}/context/{ref_id}    上下文卸载
func (s *server) handleAIWorkbenchSessions(w http.ResponseWriter, r *http.Request) {
	if s.deps.AIWorkbench == nil {
		http.Error(w, "ai-workbench service not configured", http.StatusServiceUnavailable)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/ai-workbench/sessions/")
	parts := strings.SplitN(rest, "/", 3)
	id := parts[0]
	if id == "" {
		http.Error(w, "session id required in path", http.StatusBadRequest)
		return
	}
	subpath := ""
	if len(parts) > 1 {
		subpath = parts[1]
	}
	// SplitN keeps the optional third segment in parts[2]. Only the
	// `cards/generate` endpoint needs to be promoted to a dispatch key;
	// `context/{ref_id}` must remain under the context handler so it can
	// inspect the reference id itself.
	if subpath == "cards" && len(parts) > 2 && parts[2] == "generate" {
		subpath = "cards/generate"
	}

	switch subpath {
	case "":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result, err := s.deps.AIWorkbench.GetSession(r.Context(), id)
		writeAIWorkbenchResponse(w, result, err)

	case "messages":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req factory.PostMessageRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		result, err := s.deps.AIWorkbench.PostMessage(r.Context(), id, req)
		writeAIWorkbenchResponse(w, result, err)

	case "entities":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result, err := s.deps.AIWorkbench.ListEntities(r.Context(), id, parsePageParams(r))
		writeAIWorkbenchResponse(w, result, err)

	case "documents":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleAIWorkbenchDocumentUpload(w, r, id)

	case "cards":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result, err := s.deps.AIWorkbench.GetCards(r.Context(), id, parsePageParams(r))
		writeAIWorkbenchResponse(w, result, err)

	case "cards/generate":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req factory.GenerateCardsRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		result, err := s.deps.AIWorkbench.GenerateCards(r.Context(), id, req)
		writeAIWorkbenchResponse(w, result, err)

	case "context":
		s.handleAIWorkbenchContext(w, r, id, parts)

	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}

// handleAIWorkbenchContext 处理 §9 上下文增删查。
func (s *server) handleAIWorkbenchContext(w http.ResponseWriter, r *http.Request, id string, parts []string) {
	// DELETE /sessions/{id}/context/{ref_id}
	refID := ""
	if len(parts) > 2 {
		refID = parts[2]
	}

	switch r.Method {
	case http.MethodGet:
		result, err := s.deps.AIWorkbench.GetContext(r.Context(), id)
		writeAIWorkbenchResponse(w, result, err)
	case http.MethodPost:
		var req struct {
			Category string `json:"category"`
			RefID    string `json:"ref_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		result, err := s.deps.AIWorkbench.LoadContext(r.Context(), id, req.Category, req.RefID)
		writeAIWorkbenchResponse(w, result, err)
	case http.MethodDelete:
		if refID == "" {
			http.Error(w, "ref_id required in path", http.StatusBadRequest)
			return
		}
		result, err := s.deps.AIWorkbench.UnloadContext(r.Context(), id, refID)
		writeAIWorkbenchResponse(w, result, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleAIWorkbenchDocumentUpload 处理 §5 multipart 文档上传。
func (s *server) handleAIWorkbenchDocumentUpload(w http.ResponseWriter, r *http.Request, id string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+(1<<20))
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		http.Error(w, "upload too large or malformed", http.StatusRequestEntityTooLarge)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file field required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size > maxUploadBytes {
		http.Error(w, "upload too large", http.StatusRequestEntityTooLarge)
		return
	}
	result, uerr := s.deps.AIWorkbench.UploadDocument(r.Context(), id, header.Filename, file)
	writeAIWorkbenchResponse(w, result, uerr)
}

// writeAIWorkbenchResponse 把 service sentinel error 映射成 HTTP 状态码（契约 §错误与状态）。
func writeAIWorkbenchResponse(w http.ResponseWriter, value any, err error) {
	if err != nil {
		switch {
		case errors.Is(err, factory.ErrWorkbenchNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, factory.ErrWorkbenchConflict):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, factory.ErrWorkbenchBadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, factory.ErrWorkbenchUnavailable):
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
		case errors.Is(err, factory.ErrWorkbenchUnprocessable):
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		case strings.Contains(err.Error(), "not found"):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, value)
}

// parsePageParams 从 query 解析分页参数（pagination.md）。
func parsePageParams(r *http.Request) pagination.PageParams {
	return pagination.PageParams{
		Page:      atoiDefault(firstQuery(r, "page", ""), 1),
		PageSize:  atoiDefault(firstQuery(r, "page_size", ""), 20),
		SortBy:    firstQuery(r, "sort_by", ""),
		SortOrder: firstQuery(r, "sort_order", "desc"),
	}
}
