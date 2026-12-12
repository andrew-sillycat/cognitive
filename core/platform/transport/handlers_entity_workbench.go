package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/entityworkbench"
)

// handleEntityTypes 是 /api/cognitive/entity-types/ 的统一分发器。
// 解析 URL 为 {entityType}/{subpath}/{extraKey}，路由到对应处理函数。
// 兼容已有 source-coverage 端点。
func (s *server) handleEntityTypes(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/entity-types/")
	parts := strings.SplitN(rest, "/", 3)
	entityType := parts[0]
	if entityType == "" {
		http.Error(w, "entity_type is required", http.StatusBadRequest)
		return
	}

	subpath := ""
	if len(parts) > 1 {
		subpath = parts[1]
	}
	extraKey := ""
	if len(parts) > 2 {
		extraKey = parts[2]
	}

	// 全局生命周期汇总: GET /api/cognitive/entity-types/summary
	// 必须在按实体名分发前拦截，否则 entityType="summary" 会被当成实体名。
	if entityType == "summary" && subpath == "" && r.Method == http.MethodGet {
		s.handleEntityTypesGlobalSummary(w, r)
		return
	}
	if entityType == "suggest-metadata" && subpath == "" && r.Method == http.MethodPost {
		s.handleEWSuggestMetadata(w, r)
		return
	}

	switch {
	case subpath == "capabilities" && r.Method == http.MethodGet:
		s.handleObjectCapabilities(w, r, entityType)
	// §3.1 Entity header
	case subpath == "" && r.Method == http.MethodGet:
		s.handleEWHeader(w, r, entityType)

	// B-1b Patch entity-level synonyms.
	case subpath == "" && r.Method == http.MethodPatch:
		s.handleEWPatchEntityType(w, r, entityType)

	// C-02 Entity summary (lightweight card for graph click)
	case subpath == "summary" && r.Method == http.MethodGet:
		s.handleEWSummary(w, r, entityType)

	// B-04 Validate entity type definition
	case subpath == "validate" && r.Method == http.MethodPost:
		s.handleEWValidateEntityType(w, r)

	// §3.2 Cognitions list
	case subpath == "cognitions" && extraKey == "" && r.Method == http.MethodGet:
		// B-05: 如果有 group_by=source 参数，返回分组版
		if r.URL.Query().Get("group_by") == "source" {
			s.handleEWListCognitionsGrouped(w, r, entityType)
		} else {
			s.handleEWListCognitions(w, r, entityType)
		}

	// §3.7 Create cognition
	case subpath == "cognitions" && extraKey == "" && r.Method == http.MethodPost:
		s.handleEWCreateCognition(w, r, entityType)

	// §3.9 Patch cognition
	case subpath == "cognitions" && extraKey != "" && r.Method == http.MethodPatch:
		s.handleEWPatchCognition(w, r, entityType, extraKey)

	// B-1b Semantic property annotations.
	case subpath == "properties" && extraKey == "" && r.Method == http.MethodGet:
		s.handleEWListProperties(w, r, entityType)

	// B-2 Create cognition canonical Task Pack path.
	case subpath == "properties" && extraKey == "" && r.Method == http.MethodPost:
		s.handleEWCreateCognition(w, r, entityType)

	// B-1b/B-4 Patch cognition canonical Task Pack path.
	case subpath == "properties" && extraKey != "" && r.Method == http.MethodPatch:
		s.handleEWPatchCognition(w, r, entityType, extraKey)

	// §3.3 Relations
	case subpath == "relations" && r.Method == http.MethodGet:
		s.handleEWListRelations(w, r, entityType)

	// §3.4 Logics
	case subpath == "logics" && r.Method == http.MethodGet:
		s.handleEWListLogics(w, r, entityType)

	// §3.5 Actions
	case subpath == "actions" && r.Method == http.MethodGet:
		s.handleEWListActions(w, r, entityType)

	// §3.6 Sources (GET)
	case subpath == "sources" && r.Method == http.MethodGet:
		s.handleEWListSources(w, r, entityType)

	// B-07 Lineage graph
	case subpath == "lineage-graph" && r.Method == http.MethodGet:
		s.handleEWLineageGraph(w, r, entityType)

	// §3.8 Sources (POST)
	case subpath == "sources" && r.Method == http.MethodPost:
		s.handleEWCreateSource(w, r, entityType)

	// 兼容已有 source-coverage 端点
	case subpath == "source-coverage" && r.Method == http.MethodGet:
		s.handleEntityTypeSourceCoverageInner(w, r, entityType)

	default:
		http.Error(w, "method not allowed or unknown subpath", http.StatusMethodNotAllowed)
	}
}

// handleEntityTypeSourceCoverageInner 保持已有 source-coverage 行为。
func (s *server) handleEntityTypeSourceCoverageInner(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.SourceSupply == nil {
		http.Error(w, "source supply service not configured", http.StatusServiceUnavailable)
		return
	}
	view, err := s.deps.SourceSupply.GetSourceCoverage(r.Context(), entityType)
	writeMappingResponse(w, view, err)
}

// --- Individual handlers ---

func (s *server) handleEWHeader(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.GetHeader(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWListCognitions(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.ListCognitions(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWListProperties(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.ListProperties(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWListRelations(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.ListRelations(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWListLogics(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.ListLogics(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWListActions(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.ListActions(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWListSources(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.ListSources(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWCreateCognition(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	var req entityworkbench.CreateCognitionRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.EntityWorkbench.CreateCognition(r.Context(), entityType, req)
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

func (s *server) handleEWCreateSource(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	var req entityworkbench.CreateSourceRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.EntityWorkbench.CreateSource(r.Context(), entityType, req)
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

func (s *server) handleEWPatchCognition(w http.ResponseWriter, r *http.Request, entityType, key string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	var req entityworkbench.PatchCognitionRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.EntityWorkbench.PatchCognition(r.Context(), entityType, key, req)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWPatchEntityType(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	var req entityworkbench.PatchEntityTypeRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.EntityWorkbench.PatchEntityType(r.Context(), entityType, req)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWSuggestMetadata(w http.ResponseWriter, r *http.Request) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	var req entityworkbench.SuggestMetadataRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.EntityWorkbench.SuggestMetadata(r.Context(), req)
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
	writeJSON(w, result)
}

// writeEWResponse 统一响应编码 + entity not found → 404。
func writeEWResponse(w http.ResponseWriter, value any, err error) {
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, value)
}

func (s *server) handleEWValidateEntityType(w http.ResponseWriter, r *http.Request) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	var req entityworkbench.CreateEntityTypeRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.EntityWorkbench.ValidateEntityType(r.Context(), req)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWListCognitionsGrouped(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.ListCognitionsGrouped(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

func (s *server) handleEWSummary(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.GetEntitySummary(r.Context(), entityType)
	writeEWResponse(w, result, err)
}

// handleEntityTypesGlobalSummary GET /api/cognitive/entity-types/summary —
// 全局类型级生命周期三态汇总（非单实体）。数据源 BusinessMapService（持有 snapshot）。
func (s *server) handleEntityTypesGlobalSummary(w http.ResponseWriter, r *http.Request) {
	if s.deps.BusinessMap == nil {
		http.Error(w, "business map service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.BusinessMap.GetEntityTypeLifecycleSummary(r.Context())
	writeEWResponse(w, result, err)
}

func (s *server) handleEWLineageGraph(w http.ResponseWriter, r *http.Request, entityType string) {
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.EntityWorkbench.GetLineageGraph(r.Context(), entityType)
	writeEWResponse(w, result, err)
}
