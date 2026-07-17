package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// handleWorkspaces 处理 /api/workspace 根路由(GET list / POST create)。
func (s *server) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := s.deps.Workspace.List(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if list == nil {
			writeJSON(w, []struct{}{})
			return
		}
		writeJSON(w, list)
	case http.MethodPost:
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		ws, err := s.deps.Workspace.Create(r.Context(), req.Name, req.Description)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		writeJSON(w, ws)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleWorkspaceDetail 处理 /api/workspace/{wid} 及子路径。
func (s *server) handleWorkspaceDetail(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/workspace/")
	parts := strings.SplitN(path, "/", 3)
	wid := parts[0]
	if wid == "" {
		http.Error(w, "workspace id required", http.StatusBadRequest)
		return
	}

	if len(parts) == 1 {
		s.handleWorkspaceCRUD(w, r, wid)
		return
	}

	sub := parts[1]
	switch sub {
	case "sources":
		if len(parts) == 3 && parts[2] != "" {
			s.handleWorkspaceSourceItem(w, r, wid, parts[2])
		} else {
			s.handleWorkspaceSources(w, r, wid)
		}
	case "cognition":
		s.handleWorkspaceCognition(w, r, wid)
	default:
		http.Error(w, "unknown workspace sub-path: "+sub, http.StatusNotFound)
	}
}

func (s *server) handleWorkspaceCRUD(w http.ResponseWriter, r *http.Request, wid string) {
	switch r.Method {
	case http.MethodGet:
		ws, err := s.deps.Workspace.Get(r.Context(), wid)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if ws == nil {
			http.Error(w, "workspace not found", http.StatusNotFound)
			return
		}
		writeJSON(w, ws)
	case http.MethodPut:
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Status      string `json:"status"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.deps.Workspace.Update(r.Context(), wid, req.Name, req.Description, req.Status); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceSources(w http.ResponseWriter, r *http.Request, wid string) {
	switch r.Method {
	case http.MethodGet:
		ids, err := s.deps.Workspace.ListSources(r.Context(), wid)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if ids == nil {
			ids = []string{}
		}
		writeJSON(w, map[string]any{"sources": ids})
	case http.MethodPost:
		var req struct {
			SourceID string `json:"source_id"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.deps.Workspace.AddSource(r.Context(), wid, req.SourceID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceSourceItem(w http.ResponseWriter, r *http.Request, wid, sourceID string) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := s.deps.Workspace.RemoveSource(r.Context(), wid, sourceID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleWorkspaceCognition(w http.ResponseWriter, r *http.Request, wid string) {
	switch r.Method {
	case http.MethodGet:
		targetKind := r.URL.Query().Get("target_kind")
		targetID := r.URL.Query().Get("target_id")
		if targetKind == "" {
			http.Error(w, "target_kind required", http.StatusBadRequest)
			return
		}
		if targetID != "" {
			cogs, err := s.deps.Workspace.GetCognitions(r.Context(), wid, targetKind, targetID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, map[string]any{"cognitions": cogs})
		} else {
			cogs, err := s.deps.Workspace.ListCognitions(r.Context(), wid, targetKind)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, map[string]any{"cognitions": cogs})
		}
	case http.MethodPut:
		var req struct {
			TargetKind string `json:"target_kind"`
			TargetID   string `json:"target_id"`
			Key        string `json:"key"`
			Value      string `json:"value"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.deps.Workspace.PutCognition(r.Context(), wid, req.TargetKind, req.TargetID, req.Key, req.Value); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case http.MethodDelete:
		targetKind := r.URL.Query().Get("target_kind")
		targetID := r.URL.Query().Get("target_id")
		key := r.URL.Query().Get("key")
		if targetKind == "" || targetID == "" || key == "" {
			http.Error(w, "target_kind, target_id, key required", http.StatusBadRequest)
			return
		}
		if err := s.deps.Workspace.DeleteCognition(r.Context(), wid, targetKind, targetID, key); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// workspaceItem 只为让空列表返回 [] 而非 null — 目前通过 []struct{}{} 处理
