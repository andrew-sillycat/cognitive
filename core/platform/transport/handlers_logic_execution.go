package transport

import (
	"database/sql"
	"net/http"
	"strings"
)

func (s *server) handleLogicAssetCapabilities(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	if s.deps.LogicRuntime == nil {
		http.Error(w, "Logic execution unavailable", 503)
		return
	}
	image := ""
	if s.deps.LogicRuntime.Code != nil {
		image = s.deps.LogicRuntime.Code.Image
	}
	writeJSON(w, map[string]any{"code_executor_configured": image != "", "code_runtime": image, "code_language": "python"})
}

func (s *server) handleLogicAssetExecution(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/logic-assets/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
		http.Error(w, "invalid Logic identity", 400)
		return
	}
	action, id := parts[0], parts[1]
	valid := action == "active" && (r.Method == "GET" || r.Method == "POST") || action == "run" && r.Method == "POST" || (action == "runs" || action == "dependencies" || action == "impact") && r.Method == "GET"
	if !valid {
		http.Error(w, "method not allowed", 405)
		return
	}
	permission := "factory:read"
	if action == "active" && r.Method == "POST" {
		permission = "factory:write"
	}
	if !factoryPermissionOK(w, r, permission) {
		return
	}
	if s.deps.LogicRuntime == nil || s.deps.LogicAssets == nil {
		http.Error(w, "Logic execution unavailable", 503)
		return
	}
	space, ok := logicAssetSpace(w, r)
	if !ok {
		return
	}
	if action == "impact" {
		result, err := s.deps.LogicRuntime.Impact(r.Context(), space, id, r.URL.Query().Get("version"))
		if err != nil {
			logicAssetError(w, err)
			return
		}
		writeJSON(w, result)
		return
	}
	if action == "dependencies" {
		version := r.URL.Query().Get("version")
		if version == "" {
			version = "draft"
		}
		items, err := s.deps.LogicRuntime.Dependencies(r.Context(), space, id, version)
		if err != nil {
			logicAssetError(w, err)
			return
		}
		writeJSON(w, map[string]any{"items": items, "version": version})
		return
	}
	if action == "active" {
		if r.Method == "GET" {
			a, err := s.deps.LogicAssets.GetActive(r.Context(), space, id)
			if err != nil {
				logicAssetError(w, err)
				return
			}
			writeJSON(w, a)
			return
		}
		var req struct {
			Version  string `json:"version"`
			Revision int64  `json:"revision"`
		}
		if err := groupJSON(r, &req); err != nil {
			http.Error(w, "invalid activation JSON", 400)
			return
		}
		a, err := s.deps.LogicRuntime.Activate(r.Context(), space, id, req.Version, req.Revision)
		if err != nil {
			logicAssetError(w, err)
			return
		}
		writeJSON(w, a)
		return
	}
	if action == "run" {
		var req struct {
			Inputs map[string]any `json:"inputs"`
		}
		if err := groupJSON(r, &req); err != nil {
			http.Error(w, "invalid execution JSON", 400)
			return
		}
		run, err := s.deps.LogicRuntime.Run(r.Context(), space, id, groupActor(r).ID, req.Inputs)
		if err != nil {
			logicAssetError(w, err)
			return
		}
		writeJSON(w, run)
		return
	}
	if runID := r.URL.Query().Get("run_id"); runID != "" {
		run, err := s.deps.LogicAssets.GetRun(r.Context(), space, runID)
		if err == nil && run.LogicID != id {
			err = sql.ErrNoRows
		}
		if err != nil {
			logicAssetError(w, err)
			return
		}
		writeJSON(w, run)
		return
	}
	runs, err := s.deps.LogicAssets.ListRuns(r.Context(), space, id)
	if err != nil {
		logicAssetError(w, err)
		return
	}
	writeJSON(w, map[string]any{"items": runs})
}
