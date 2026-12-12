package transport

import (
	"net/http"
	"strings"
)

// handleAIFoundation 路由: /api/cognitive/ai-foundation[/sub]
func (s *server) handleAIFoundation(w http.ResponseWriter, r *http.Request) {
	if s.deps.AIFoundation == nil {
		http.Error(w, "ai foundation service not configured", http.StatusNotImplemented)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/ai-foundation")
	rest = strings.TrimPrefix(rest, "/")

	switch {
	case rest == "" || rest == "models":
		// GET /api/cognitive/ai-foundation[/models]
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result := s.deps.AIFoundation.ListModels(r.Context())
		writeEWResponse(w, result, nil)

	case rest == "summary":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result := s.deps.AIFoundation.GetSummary(r.Context())
		writeEWResponse(w, result, nil)

	case rest == "bindings":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result := s.deps.AIFoundation.ListBindings(r.Context())
		writeEWResponse(w, result, nil)

	case rest == "traces/today" || rest == "traces":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result := s.deps.AIFoundation.GetTraces(r.Context())
		writeEWResponse(w, result, nil)

	case rest == "health":
		// POST /api/cognitive/ai-foundation/health — 探测所有模型
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		results := s.deps.AIFoundation.ProbeHealth(r.Context())
		writeEWResponse(w, results, nil)

	case strings.HasPrefix(rest, "health/"):
		// POST /api/cognitive/ai-foundation/health/{model_id}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		modelID := strings.TrimPrefix(rest, "health/")
		result := s.deps.AIFoundation.ProbeOne(r.Context(), modelID)
		writeEWResponse(w, result, nil)

	case strings.HasPrefix(rest, "models/"):
		// GET /api/cognitive/ai-foundation/models/{id}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		modelID := strings.TrimPrefix(rest, "models/")
		result := s.deps.AIFoundation.GetModel(r.Context(), modelID)
		if result == nil {
			http.Error(w, "model not found", http.StatusNotFound)
			return
		}
		writeEWResponse(w, result, nil)

	default:
		http.NotFound(w, r)
	}
}
