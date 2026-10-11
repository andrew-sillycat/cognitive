package transport

import (
	"encoding/json"
	"net/http"
)

// GET /api/cognitive/vocabulary/summary
func (s *server) handleVocabularySummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.Vocabulary == nil {
		http.Error(w, "vocabulary service not configured", http.StatusServiceUnavailable)
		return
	}
	resp, err := s.deps.Vocabulary.GetSummary(r.Context())
	writeCognitiveResponse(w, resp, err)
}

// GET /api/cognitive/vocabulary?kind=alias|sys_meta|operation
func (s *server) handleVocabulary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.Vocabulary == nil {
		http.Error(w, "vocabulary service not configured", http.StatusServiceUnavailable)
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		http.Error(w, "query param 'kind' required (alias|sys_meta|operation)", http.StatusBadRequest)
		return
	}
	resp, err := s.deps.Vocabulary.GetByKind(r.Context(), kind)
	writeCognitiveResponse(w, resp, err)
}

// GET/POST /api/cognitive/terms
func (s *server) handleTerms(w http.ResponseWriter, r *http.Request) {
	if s.deps.Vocabulary == nil {
		http.Error(w, "vocabulary service not configured", http.StatusServiceUnavailable)
		return
	}
	switch r.Method {
	case http.MethodGet:
		resp, err := s.deps.Vocabulary.ListTerms(r.Context(), r.URL.Query().Get("status"), r.URL.Query().Get("q"))
		writeCognitiveResponse(w, resp, err)
	case http.MethodPost:
		var body struct {
			Term       string   `json:"term"`
			Definition string   `json:"definition"`
			Tags       []string `json:"tags"`
			Status     string   `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := s.deps.Vocabulary.CreateTerm(r.Context(), body.Term, body.Definition, body.Tags, body.Status)
		writeCognitiveResponse(w, resp, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// PATCH /api/cognitive/terms/{id}
func (s *server) handleTermDetail(w http.ResponseWriter, r *http.Request) {
	if s.deps.Vocabulary == nil {
		http.Error(w, "vocabulary service not configured", http.StatusServiceUnavailable)
		return
	}
	id := extractPathSuffix(r.URL.Path, "/api/cognitive/terms/")
	if id == "" {
		http.Error(w, "term id required", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPatch:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := s.deps.Vocabulary.UpdateTerm(r.Context(), id, body)
		writeCognitiveResponse(w, resp, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// POST /api/cognitive/terms/polish
func (s *server) handleTermPolish(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.Vocabulary == nil {
		http.Error(w, "vocabulary service not configured", http.StatusServiceUnavailable)
		return
	}
	var body struct {
		Term       string `json:"term"`
		Definition string `json:"definition"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := s.deps.Vocabulary.PolishTerm(r.Context(), body.Term, body.Definition)
	writeCognitiveResponse(w, resp, err)
}

// GET/POST /api/cognitive/business-domains
func (s *server) handleBusinessDomains(w http.ResponseWriter, r *http.Request) {
	if s.deps.Vocabulary == nil {
		http.Error(w, "vocabulary service not configured", http.StatusServiceUnavailable)
		return
	}
	switch r.Method {
	case http.MethodGet:
		resp, err := s.deps.Vocabulary.ListDomains(r.Context())
		writeCognitiveResponse(w, resp, err)
	case http.MethodPost:
		var body struct {
			Name          string   `json:"name"`
			Description   string   `json:"description"`
			EntityTypeIDs []string `json:"entity_type_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := s.deps.Vocabulary.CreateDomain(r.Context(), body.Name, body.Description, body.EntityTypeIDs)
		writeCognitiveResponse(w, resp, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
