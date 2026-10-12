package transport

import (
	"encoding/json"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/factingestion"
)

// handleKnowledgeEvolution 处理知识演进 · 入图候选人裁：
//
//	GET  /api/knowledge-evolution/into-graph/pending-stats            统计面板
//	GET  /api/knowledge-evolution/into-graph/candidates               候选列表
//	POST /api/knowledge-evolution/into-graph/candidates/{id}/decide   单条裁决
func (s *server) handleKnowledgeEvolution(w http.ResponseWriter, r *http.Request) {
	if s.deps.KnowledgeEvolution == nil {
		http.Error(w, "knowledge evolution service not configured", http.StatusNotImplemented)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/knowledge-evolution/into-graph")
	rest = strings.Trim(rest, "/")

	switch {
	case r.Method == http.MethodGet && rest == "pending-stats":
		result, err := s.deps.KnowledgeEvolution.PendingStats(r.Context(), TenantID(r.Context()))
		writeIngestResponse(w, result, err)
	case r.Method == http.MethodGet && rest == "candidates":
		result, err := s.deps.KnowledgeEvolution.ListCandidates(r.Context(), TenantID(r.Context()))
		writeIngestResponse(w, result, err)
	case r.Method == http.MethodPost && strings.HasPrefix(rest, "candidates/") && strings.HasSuffix(rest, "/decide"):
		id := strings.TrimSuffix(strings.TrimPrefix(rest, "candidates/"), "/decide")
		id = strings.Trim(id, "/")
		if id == "" {
			http.Error(w, "candidate id is required", http.StatusBadRequest)
			return
		}
		var req factingestion.IntoGraphDecideRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		result, err := s.deps.KnowledgeEvolution.Decide(r.Context(), TenantID(r.Context()), UserID(r.Context()), id, req)
		writeIngestResponse(w, result, err)
	default:
		http.NotFound(w, r)
	}
}
