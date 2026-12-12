package transport

import (
	"encoding/json"
	"net/http"
	"strings"

	capruntime "dintal.io/harvest/aip/capability"
	foundryanalysis "dintal.io/harvest/foundry/analysis"
	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/instances"
	platformcapability "dintal.io/harvest/platform/capability"
)

// GET /api/cognitive/scenarios
func (s *server) handleCognitiveScenarios(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	view, err := s.deps.Analysis.ListScenarios(r.Context(), businessmap.ListScenariosRequest{
		TenantID:   TenantID(r.Context()),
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
	view, err := s.deps.Analysis.GetScenarioDetail(r.Context(), businessmap.GetScenarioDetailRequest{
		TenantID:   TenantID(r.Context()),
		ScenarioID: parts[0],
		TimeWindow: r.URL.Query().Get("time_window"),
	})
	writeCognitiveResponse(w, view, err)
}

// GET /api/cognitive/platform-capabilities
// 业务能力清单：把 OAG 查询面投影成"平台能干什么"，并对运行时实测可用性。
func (s *server) handleCognitivePlatformCapabilities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	view, err := s.deps.Analysis.GetPlatformCapabilities(r.Context(), platformcapability.GetPlatformCapabilitiesRequest{
		TenantID: TenantID(r.Context()),
	})
	writeCognitiveResponse(w, view, err)
}

// GET  /api/cognitive/capabilities/{capability_id}            能力健康(Phase 1)
// POST /api/cognitive/capabilities/{capability_id}/dry-run     能力级 dry-run(追溯)
func (s *server) handleCognitiveCapability(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/cognitive/capabilities/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.Error(w, "capability_id is required", http.StatusBadRequest)
		return
	}

	// POST {id}/dry-run → 能力级 dry-run
	if len(parts) == 2 && parts[1] == "dry-run" {
		s.handleCapabilityDryRun(w, r, parts[0])
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if len(parts) > 1 {
		http.NotFound(w, r)
		return
	}
	view, err := s.deps.Analysis.GetCapabilityHealth(r.Context(), foundryanalysis.GetCapabilityHealthRequest{
		TenantID:     TenantID(r.Context()),
		CapabilityID: parts[0],
	})
	writeCognitiveResponse(w, view, err)
}

// handleCapabilityDryRun POST /api/cognitive/capabilities/{id}/dry-run
func (s *server) handleCapabilityDryRun(w http.ResponseWriter, r *http.Request, capabilityID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.CapabilityDryRun == nil {
		http.Error(w, "capability dry-run service not configured", http.StatusServiceUnavailable)
		return
	}
	var req capruntime.CapabilityDryRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	req.CapabilityID = capabilityID
	result, err := s.deps.CapabilityDryRun.DryRunCapability(r.Context(), req)
	writeAIWorkbenchResponse(w, result, err) // "not found"→404
}

// GET /api/cognitive/entities/{entity_type}/{entity_id}
// GET /api/cognitive/entities/{entity_type}/{entity_id}/neighborhood
// GET /api/cognitive/entities/{entity_type}/{entity_id}/evidence
func (s *server) handleCognitiveEntity(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/cognitive/entities/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		http.Error(w, "entity_type and entity_id are required", http.StatusBadRequest)
		return
	}

	// 检查是否是 assets 子路由（支持 GET + POST）
	if len(parts) >= 3 && parts[2] == "assets" {
		s.handleAssets(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	entityType, entityID := parts[0], parts[1]
	if len(parts) == 2 {
		view, err := s.deps.Analysis.GetEntityDetail(r.Context(), instances.GetEntityDetailRequest{
			TenantID:   TenantID(r.Context()),
			EntityType: entityType,
			EntityID:   entityID,
			ContextID:  r.URL.Query().Get("context_id"),
		})
		writeCognitiveResponse(w, view, err)
		return
	}
	switch parts[2] {
	case "neighborhood":
		view, err := s.deps.Analysis.GetEntityNeighborhood(r.Context(), instances.GetEntityNeighborhoodRequest{
			TenantID:       TenantID(r.Context()),
			EntityType:     entityType,
			EntityID:       entityID,
			Depth:          atoiDefault(r.URL.Query().Get("depth"), 1),
			Limit:          atoiDefault(r.URL.Query().Get("limit"), 50),
			Cursor:         r.URL.Query().Get("cursor"),
			LifecycleState: r.URL.Query().Get("lifecycle_state"),
		})
		writeCognitiveResponse(w, view, err)
	case "evidence":
		view, err := s.deps.Analysis.GetEntityEvidence(r.Context(), instances.GetEntityEvidenceRequest{
			TenantID:   TenantID(r.Context()),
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
