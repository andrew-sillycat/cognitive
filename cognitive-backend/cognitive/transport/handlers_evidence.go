package transport

import (
	"encoding/json"
	"net/http"
	"strings"

	"dintal.io/harvest/cognitive"
)

// POST /api/cognitive/evidence/nodes
func (s *server) handleEvidenceNodes(w http.ResponseWriter, r *http.Request) {
	if s.deps.Evidence == nil {
		http.Error(w, "evidence service not configured", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req cognitive.WriteEvidenceNodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	node, err := s.deps.Evidence.WriteNode(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, node)
}

// POST /api/cognitive/evidence/link
func (s *server) handleEvidenceLink(w http.ResponseWriter, r *http.Request) {
	if s.deps.Evidence == nil {
		http.Error(w, "evidence service not configured", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req cognitive.LinkEvidenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	ref, err := s.deps.Evidence.LinkEvidence(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, ref)
}

// GET /api/cognitive/evidence/{entity_type}/{entity_id}
func (s *server) handleEvidenceQuery(w http.ResponseWriter, r *http.Request) {
	if s.deps.Evidence == nil {
		http.Error(w, "evidence service not configured", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/evidence/")
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "path must be /api/cognitive/evidence/{entity_type}/{entity_id}", http.StatusBadRequest)
		return
	}
	refs, err := s.deps.Evidence.GetEntityEvidence(r.Context(), parts[0], parts[1])
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"entity_type": parts[0], "entity_id": parts[1], "evidence": refs})
}
