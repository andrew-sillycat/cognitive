package transport

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/logicassets"
)

func logicAssetSpace(w http.ResponseWriter, r *http.Request) (string, bool) {
	shared := r.Clone(r.Context())
	u := *r.URL
	shared.URL = &u
	q := u.Query()
	q.Set("scope", "enterprise")
	q.Del("workspace_id")
	u.RawQuery = q.Encode()
	return groupNamespace(w, shared)
}

func logicAssetError(w http.ResponseWriter, err error) {
	status := 500
	message := "Logic asset operation failed"
	switch {
	case errors.Is(err, logicassets.ErrConflict):
		status = 409
		message = err.Error()
	case errors.Is(err, logicassets.ErrInvalid):
		status = 422
		message = err.Error()
	case errors.Is(err, sql.ErrNoRows):
		status = 404
		message = "Logic asset not found"
	}
	writeJSONStatus(w, status, map[string]string{"message": message})
}

// Draft identity is organization-wide. Project context is metadata, not a copy
// of the asset or a grant of permission. Legacy Logic endpoints remain readable.
func (s *server) handleLogicAssetDraft(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", 405)
		return
	}
	permission := "factory:read"
	if r.Method == http.MethodPut {
		permission = "factory:write"
	}
	if !factoryPermissionOK(w, r, permission) {
		return
	}
	if s.deps.LogicAssets == nil {
		http.Error(w, "Logic assets unavailable", 503)
		return
	}
	id := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/api/cognitive/logic-assets/drafts"), "/")
	if (strings.TrimSpace(id) == "" && r.Method != http.MethodGet) || strings.Contains(id, "/") {
		http.Error(w, "invalid Logic identity", 400)
		return
	}
	// Reuse verified tenant/organization partitioning without partitioning by project.
	space, ok := logicAssetSpace(w, r)
	if !ok {
		return
	}
	if id == "" {
		items, err := s.deps.LogicAssets.ListDrafts(r.Context(), space)
		if err != nil {
			writeJSONStatus(w, 500, map[string]string{"message": "Logic draft list failed"})
			return
		}
		writeJSON(w, map[string]any{"items": items, "total": len(items)})
		return
	}
	var result *logicassets.Draft
	var err error
	if r.Method == http.MethodGet {
		result, err = s.deps.LogicAssets.GetDraft(r.Context(), space, id)
	} else {
		var d logicassets.Draft
		if err = groupJSON(r, &d); err != nil {
			http.Error(w, "invalid Logic JSON", 400)
			return
		}
		if d.ID != id {
			http.Error(w, "Logic identity cannot change", 400)
			return
		}
		result, err = s.deps.LogicAssets.SaveDraft(r.Context(), space, groupActor(r).ID, d)
	}
	if err != nil {
		logicAssetError(w, err)
		return
	}
	writeJSON(w, result)
}

func (s *server) handleLogicAssetVersion(w http.ResponseWriter, r *http.Request) {
	compare := strings.HasPrefix(r.URL.Path, "/api/cognitive/logic-assets/compare/")
	if r.Method != http.MethodGet && (r.Method != http.MethodPost || compare) {
		http.Error(w, "method not allowed", 405)
		return
	}
	permission := "factory:read"
	if r.Method == http.MethodPost {
		permission = "factory:write"
	}
	if !factoryPermissionOK(w, r, permission) {
		return
	}
	if s.deps.LogicAssets == nil {
		http.Error(w, "Logic assets unavailable", 503)
		return
	}
	id := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/api/cognitive/logic-assets/versions/"), "/api/cognitive/logic-assets/compare/")
	if strings.TrimSpace(id) == "" || strings.Contains(id, "/") {
		http.Error(w, "invalid Logic identity", 400)
		return
	}
	space, ok := logicAssetSpace(w, r)
	if !ok {
		return
	}
	if compare {
		get := func(version string) (logicassets.Definition, error) {
			if version == "draft" {
				d, err := s.deps.LogicAssets.GetDraft(r.Context(), space, id)
				if err != nil {
					return logicassets.Definition{}, err
				}
				return d.Definition, nil
			}
			v, err := s.deps.LogicAssets.GetVersion(r.Context(), space, id, version)
			if err != nil {
				return logicassets.Definition{}, err
			}
			return v.Definition, nil
		}
		before, err := get(r.URL.Query().Get("before"))
		if err != nil {
			logicAssetError(w, err)
			return
		}
		after, err := get(r.URL.Query().Get("after"))
		if err != nil {
			logicAssetError(w, err)
			return
		}
		changes, err := logicassets.Compare(before, after)
		if err != nil {
			logicAssetError(w, err)
			return
		}
		writeJSON(w, map[string]any{"changes": changes})
		return
	}
	if r.Method == http.MethodPost {
		var request struct {
			Version  string `json:"version"`
			Revision int64  `json:"revision"`
		}
		if err := groupJSON(r, &request); err != nil {
			http.Error(w, "invalid version JSON", 400)
			return
		}
		v, err := s.deps.LogicAssets.SaveVersion(r.Context(), space, id, groupActor(r).ID, request.Version, request.Revision)
		if err != nil {
			logicAssetError(w, err)
			return
		}
		writeJSON(w, v)
		return
	}
	if version := r.URL.Query().Get("version"); version != "" {
		v, err := s.deps.LogicAssets.GetVersion(r.Context(), space, id, version)
		if err != nil {
			logicAssetError(w, err)
			return
		}
		writeJSON(w, v)
		return
	}
	items, err := s.deps.LogicAssets.ListVersions(r.Context(), space, id)
	if err != nil {
		logicAssetError(w, err)
		return
	}
	writeJSON(w, map[string]any{"items": items})
}
