package transport

import (
	"database/sql"
	"net/http"

	"dintal.io/harvest/foundry/logicassets"
)

// The request identifies an authorized source. Source content and provenance
// are read server-side; callers cannot inject a fabricated migration payload.
func (s *server) handleLogicAssetMigration(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !factoryPermissionOK(w, r, "factory:write") {
		return
	}
	if s.deps.LogicAssets == nil {
		http.Error(w, "Logic assets unavailable", 503)
		return
	}
	var request struct {
		Kind     string `json:"kind"`
		ID       string `json:"id"`
		Version  string `json:"version"`
		Revision int64  `json:"revision"`
	}
	if err := groupJSON(r, &request); err != nil {
		http.Error(w, "invalid migration reference", 400)
		return
	}
	space, ok := logicAssetSpace(w, r)
	if !ok {
		return
	}
	var definition logicassets.Definition
	var err error
	switch request.Kind {
	case "function":
		if s.deps.Functions == nil {
			http.Error(w, "Function source unavailable", 503)
			return
		}
		ns, ok := groupNamespace(w, r)
		if !ok {
			return
		}
		source, e := s.deps.Functions.Get(r.Context(), ns, request.ID, request.Version)
		if e != nil {
			logicAssetError(w, e)
			return
		}
		if source.Revision != request.Revision {
			logicAssetError(w, logicassets.ErrConflict)
			return
		}
		definition, err = logicassets.ConvertFunctionWithValues(r.Context(), ns, r.URL.Query().Get("workspace_id"), *source, s.deps.ValueTypes)
	case "logic":
		if s.deps.Snapshot == nil {
			http.Error(w, "Logic source unavailable", 503)
			return
		}
		model := s.deps.Snapshot.CurrentModel()
		if model == nil {
			http.Error(w, "Logic source unavailable", 503)
			return
		}
		found := false
		for _, source := range model.Logic {
			if source.ID != request.ID {
				continue
			}
			found = true
			if source.Version != request.Version {
				logicAssetError(w, logicassets.ErrConflict)
				return
			}
			definition, err = logicassets.ConvertLogic(space, source)
			if err == nil {
				definition.Origin.ModelVersion = model.Version
			}
			break
		}
		if !found {
			logicAssetError(w, sql.ErrNoRows)
			return
		}
	default:
		http.Error(w, "unknown migration kind", 400)
		return
	}
	if err != nil {
		logicAssetError(w, err)
		return
	}
	result, err := s.deps.LogicAssets.ImportLegacy(r.Context(), space, groupActor(r).ID, definition)
	if err != nil {
		logicAssetError(w, err)
		return
	}
	writeJSON(w, result)
}
