package transport

import (
	"net/http"
	"strconv"

	"dintal.io/harvest/foundry/instances"
)

// handleInstanceGraph D-01: GET /api/cognitive/instance-graph
func (s *server) handleInstanceGraph(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.InstanceGraph == nil {
		http.Error(w, "instance graph service not configured", http.StatusNotImplemented)
		return
	}

	q := r.URL.Query()
	depth, _ := strconv.Atoi(q.Get("depth"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	scope, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	req := instances.InstanceGraphRequest{
		TenantID:   objectScope(scope).DataTenant,
		Domain:     q.Get("domain"),
		EntityType: q.Get("entity_type"),
		Depth:      depth,
		Limit:      limit,
		Relation:   q.Get("relation"),
	}

	result, err := s.deps.InstanceGraph.GetInstanceGraph(r.Context(), req)
	writeEWResponse(w, result, err)
}
