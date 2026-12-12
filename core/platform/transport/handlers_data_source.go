package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/entityworkbench"
)

// handleDataSources B-01: GET /api/cognitive/data-sources
func (s *server) handleDataSources(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.DataSource == nil {
		http.Error(w, "data source service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.DataSource.ListDataSources(r.Context())
	writeEWResponse(w, result, err)
}

// handleDataSourceSchema B-02: GET /api/cognitive/data-sources/{key}/schema
func (s *server) handleDataSourceSchema(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.DataSource == nil {
		http.Error(w, "data source service not configured", http.StatusNotImplemented)
		return
	}

	// 解析路径: /api/cognitive/data-sources/{key}/schema
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/data-sources/")
	parts := strings.SplitN(rest, "/", 2)
	sourceKey := parts[0]
	if sourceKey == "" {
		http.Error(w, "source key is required", http.StatusBadRequest)
		return
	}

	// 只响应 /schema 子路径
	subpath := ""
	if len(parts) > 1 {
		subpath = parts[1]
	}
	if subpath != "schema" {
		http.Error(w, "unknown subpath", http.StatusNotFound)
		return
	}

	result, err := s.deps.DataSource.GetDataSourceSchema(r.Context(), sourceKey)
	writeEWResponse(w, result, err)
}

// handleEntityTypesRoot B-03: POST /api/cognitive/entity-types (无尾部斜杠)
func (s *server) handleEntityTypesRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}

	var req entityworkbench.CreateEntityTypeRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	result, err := s.deps.EntityWorkbench.CreateEntityType(r.Context(), req)
	if err != nil {
		if ve, ok := err.(*entityworkbench.ValidationError); ok {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ve)
			return
		}
		writeEWResponse(w, nil, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(result)
}
