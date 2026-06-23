package transport

import (
	"net/http"
	"strings"
)

// handleProjectionMetadataGovernance 处理元数据治理视图投影：
//   - GET /api/cognitive/projections/metadata-governance          对象列表（可选 ?src= 过滤）
//   - GET /api/cognitive/projections/metadata-governance/entities/{id}  字段详情
//
// 只读聚合投影 read model，不拥有领域事实。写入口在
// PATCH /api/cognitive/projections/entity-workbench/{entityType}/cognitions/{key}（overlay 层）。
func (s *server) handleProjectionMetadataGovernance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.Governance == nil {
		http.Error(w, "governance projection service not configured", http.StatusNotImplemented)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/projections/metadata-governance")
	rest = strings.Trim(rest, "/")

	// 字段详情: entities/{id}
	if strings.HasPrefix(rest, "entities/") {
		entityID := strings.TrimPrefix(rest, "entities/")
		entityID = strings.Trim(entityID, "/")
		if entityID == "" {
			http.Error(w, "entity_id is required", http.StatusBadRequest)
			return
		}
		result, err := s.deps.Governance.GetFieldDetail(r.Context(), entityID)
		writeEWResponse(w, result, err)
		return
	}

	// 对象列表（rest 为空）
	if rest == "" {
		src := r.URL.Query().Get("src")
		result, err := s.deps.Governance.ListObjects(r.Context(), src)
		writeEWResponse(w, result, err)
		return
	}

	http.NotFound(w, r)
}
