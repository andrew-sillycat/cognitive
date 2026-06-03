package transport

import (
	"net/http"
	"strings"

	"dintal.io/harvest/cognitive"
)

// GET /api/home/twin?tenant=...
func (s *server) handleTwin(w http.ResponseWriter, r *http.Request) {
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenant"))
	graph, err := s.deps.Twin.GetTwinGraph(r.Context(), tenantID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, graph)
}

// GET /api/cognitive/home-twin?tenant_id=...&model_version=...&snapshot_version=...
func (s *server) handleCognitiveHomeTwin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	view, err := s.deps.Analysis.GetHomeTwinView(r.Context(), cognitive.GetHomeTwinViewRequest{
		TenantID:        firstQuery(r, "tenant_id", "default"),
		ModelVersion:    r.URL.Query().Get("model_version"),
		SnapshotVersion: r.URL.Query().Get("snapshot_version"),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, view)
}

// GET /api/cognitive/objects?domain=...&tenant=...
func (s *server) handleObjects(w http.ResponseWriter, r *http.Request) {
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenant"))
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))

	cards, err := s.deps.Skeleton.ListBusinessObjects(r.Context(), cognitive.ListBusinessObjectsRequest{
		TenantID:        tenantID,
		CognitiveDomain: domain,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"version": s.deps.ModelVersion,
		"domain":  s.deps.ModelDomain,
		"cards":   cards,
	})
}

// GET /api/cognitive/objects/{entity_type}
func (s *server) handleObjectDetail(w http.ResponseWriter, r *http.Request) {
	entityType := strings.TrimPrefix(r.URL.Path, "/api/cognitive/objects/")
	if entityType == "" {
		http.Error(w, "entity_type is required", http.StatusBadRequest)
		return
	}
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenant"))

	detail, err := s.deps.Skeleton.GetEntityTypeDetail(r.Context(), cognitive.GetEntityTypeDetailRequest{
		TenantID:         tenantID,
		EntityType:       entityType,
		InstancePreviewN: 5,
	})
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, detail)
}

// GET /api/cognitive/instance/{object_id}
func (s *server) handleInstance(w http.ResponseWriter, r *http.Request) {
	objectID := strings.TrimPrefix(r.URL.Path, "/api/cognitive/instance/")
	if objectID == "" {
		http.Error(w, "object_id is required", http.StatusBadRequest)
		return
	}
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenant"))

	overview, err := s.deps.Instance.GetOverview(r.Context(), cognitive.GetInstanceOverviewRequest{
		TenantID: tenantID,
		ObjectID: objectID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if overview == nil {
		http.Error(w, "instance not found", http.StatusNotFound)
		return
	}
	writeJSON(w, overview)
}
