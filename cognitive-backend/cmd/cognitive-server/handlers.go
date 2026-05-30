package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"dintal.io/harvest/cognitive"
)

type server struct {
	skeleton     *cognitive.SkeletonService
	instance     *cognitive.InstanceService
	twin         *cognitive.TwinService
	scenario     *cognitive.ScenarioService
	ask          *cognitive.AskService
	modelDomain  string
	modelVersion string
}

// GET /api/home/twin?tenant=...
func (s *server) handleTwin(w http.ResponseWriter, r *http.Request) {
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenant"))
	graph, err := s.twin.GetTwinGraph(r.Context(), tenantID)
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
	view, err := s.twin.GetHomeTwinView(r.Context(), cognitive.GetHomeTwinViewRequest{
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

func firstQuery(r *http.Request, key, fallback string) string {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value != "" {
		return value
	}
	return fallback
}

// GET /api/cognitive/objects?domain=...&tenant=...
func (s *server) handleObjects(w http.ResponseWriter, r *http.Request) {
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenant"))
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))

	cards, err := s.skeleton.ListBusinessObjects(r.Context(), cognitive.ListBusinessObjectsRequest{
		TenantID:        tenantID,
		CognitiveDomain: domain,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"version": s.modelVersion,
		"domain":  s.modelDomain,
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

	detail, err := s.skeleton.GetEntityTypeDetail(r.Context(), cognitive.GetEntityTypeDetailRequest{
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

	overview, err := s.instance.GetOverview(r.Context(), cognitive.GetInstanceOverviewRequest{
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

// GET /api/cognitive/scenarios?tenant_id=...
func (s *server) handleCognitiveScenarios(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	view, err := s.scenario.ListScenarios(r.Context(), cognitive.ListScenariosRequest{
		TenantID:   firstQuery(r, "tenant_id", "default"),
		Status:     firstQuery(r, "status", "active"),
		TimeWindow: r.URL.Query().Get("time_window"),
		Limit:      atoiDefault(r.URL.Query().Get("limit"), 50),
		Cursor:     r.URL.Query().Get("cursor"),
	})
	writeCognitiveResponse(w, view, err)
}

// GET /api/cognitive/scenarios/{scenario_id}
func (s *server) handleCognitiveScenarioDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/cognitive/scenarios/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.Error(w, "scenario_id is required", http.StatusBadRequest)
		return
	}
	if len(parts) > 1 {
		http.NotFound(w, r)
		return
	}
	view, err := s.scenario.GetScenarioDetail(r.Context(), cognitive.GetScenarioDetailRequest{
		TenantID:   firstQuery(r, "tenant_id", "default"),
		ScenarioID: parts[0],
		TimeWindow: r.URL.Query().Get("time_window"),
	})
	writeCognitiveResponse(w, view, err)
}

// GET /api/cognitive/entities/{entity_type}/{entity_id}
// GET /api/cognitive/entities/{entity_type}/{entity_id}/neighborhood
// GET /api/cognitive/entities/{entity_type}/{entity_id}/evidence
func (s *server) handleCognitiveEntity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/cognitive/entities/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		http.Error(w, "entity_type and entity_id are required", http.StatusBadRequest)
		return
	}
	entityType, entityID := parts[0], parts[1]
	if len(parts) == 2 {
		view, err := s.instance.GetEntityDetail(r.Context(), cognitive.GetEntityDetailRequest{
			TenantID:   firstQuery(r, "tenant_id", "default"),
			EntityType: entityType,
			EntityID:   entityID,
			ContextID:  r.URL.Query().Get("context_id"),
		})
		writeCognitiveResponse(w, view, err)
		return
	}
	switch parts[2] {
	case "neighborhood":
		view, err := s.instance.GetEntityNeighborhood(r.Context(), cognitive.GetEntityNeighborhoodRequest{
			TenantID:     firstQuery(r, "tenant_id", "default"),
			EntityType:   entityType,
			EntityID:     entityID,
			Depth:        atoiDefault(r.URL.Query().Get("depth"), 1),
			Limit:        atoiDefault(r.URL.Query().Get("limit"), 50),
			Cursor:       r.URL.Query().Get("cursor"),
			QualityState: r.URL.Query().Get("quality_state"),
		})
		writeCognitiveResponse(w, view, err)
	case "evidence":
		view, err := s.instance.GetEntityEvidence(r.Context(), cognitive.GetEntityEvidenceRequest{
			TenantID:   firstQuery(r, "tenant_id", "default"),
			EntityType: entityType,
			EntityID:   entityID,
			Limit:      atoiDefault(r.URL.Query().Get("limit"), 20),
			Cursor:     r.URL.Query().Get("cursor"),
		})
		writeCognitiveResponse(w, view, err)
	default:
		http.NotFound(w, r)
	}
}

func writeCognitiveResponse(w http.ResponseWriter, value any, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, value)
}

func atoiDefault(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(payload)
}

// POST /api/ask
// Body: {"tenant_id": "...", "user_id": "...", "query": "..."}
// 返回 reasoning trace + answer。trace 异步上报到 agentops，反向索引同步落库。
func (s *server) handleAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.ask == nil {
		http.Error(w, "ask service not configured", http.StatusServiceUnavailable)
		return
	}
	var req cognitive.AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := s.ask.Ask(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, resp)
}
