package transport

import (
	"net/http"
	"strings"
)

// handleProjectionEntityWorkbench 处理 /api/cognitive/projections/entity-workbench/{entityType}。
// 这是一个聚合投影 read model，不拥有领域事实。
func (s *server) handleProjectionEntityWorkbench(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.EntityWorkbench == nil {
		http.Error(w, "entity workbench service not configured", http.StatusNotImplemented)
		return
	}

	entityType := strings.TrimPrefix(r.URL.Path, "/api/cognitive/projections/entity-workbench/")
	entityType = strings.TrimSuffix(entityType, "/")
	if entityType == "" {
		http.Error(w, "entity_type is required", http.StatusBadRequest)
		return
	}

	result, err := s.deps.EntityWorkbench.GetEntityWorkbenchProjection(r.Context(), entityType)
	writeEWResponse(w, result, err)
}
