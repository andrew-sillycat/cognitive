package transport

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/groups"
)

func functionError(w http.ResponseWriter, err error) {
	status := 500
	message := "Function operation failed"
	switch {
	case errors.Is(err, functions.ErrInvalid):
		status = 422
		message = err.Error()
	case errors.Is(err, functions.ErrConflict):
		status = 409
		message = err.Error()
	case errors.Is(err, groups.ErrForbidden):
		status = 403
		message = err.Error()
	case errors.Is(err, sql.ErrNoRows):
		status = 404
		message = "Function not found"
	case errors.Is(err, aipfunction.ErrImplementationPending):
		status = 501
		message = err.Error()
	}
	writeJSONStatus(w, status, map[string]string{"message": message})
}
func (s *server) handleFunctions(w http.ResponseWriter, r *http.Request) {
	if s.deps.Functions == nil {
		http.Error(w, "Functions service unavailable", 503)
		return
	}
	permission := "factory:read"
	if r.Method != "GET" && !(r.Method == "POST" && r.URL.Path == "/api/cognitive/functions/test") {
		permission = "factory:write"
	}
	if !factoryPermissionOK(w, r, permission) {
		return
	}
	ns, ok := groupNamespace(w, r)
	if !ok {
		return
	}
	id := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/api/cognitive/functions"), "/")
	if id == "catalog" {
		if r.Method != "GET" {
			http.Error(w, "method not allowed", 405)
			return
		}
		catalog, err := s.deps.Functions.TypeCatalog()
		if err != nil {
			writeJSONStatus(w, 503, map[string]string{"message": err.Error()})
			return
		}
		writeJSON(w, catalog)
		return
	}
	if id == "test" {
		if r.Method != "POST" {
			http.Error(w, "method not allowed", 405)
			return
		}
		var request aipfunction.TestRequest
		if err := groupJSON(r, &request); err != nil {
			http.Error(w, "invalid test JSON", 400)
			return
		}
		result, err := aipfunction.TestDefinition(r.Context(), s.deps.Functions, ns, request)
		if err != nil {
			functionError(w, err)
			return
		}
		writeJSON(w, result)
		return
	}
	if strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case "GET":
		if id != "" {
			d, err := s.deps.Functions.Get(r.Context(), ns, id, r.URL.Query().Get("version"))
			if err != nil {
				functionError(w, err)
				return
			}
			writeJSON(w, d)
			return
		}
		items, err := s.deps.Functions.List(r.Context(), ns)
		if err != nil {
			functionError(w, err)
			return
		}
		gs, selected, ok := s.filterGroupRefs(w, r)
		if !ok {
			return
		}
		out := []functions.Definition{}
		keyword := strings.ToLower(r.URL.Query().Get("keyword"))
		mode := r.URL.Query().Get("mode")
		objectType := r.URL.Query().Get("object_type")
		for _, d := range items {
			itemMode := d.Spec.Mode
			if itemMode == "" {
				itemMode = "calculation"
			}
			if (objectType == "" || functions.ReadsObject(d.Spec, objectType)) && (mode == "" || mode == itemMode) && strings.Contains(strings.ToLower(d.Spec.ID+" "+d.Spec.Name), keyword) && groups.Matches(gs, selected, groups.AssetRef{Kind: "function", ID: d.Spec.ID, Version: d.Spec.Version}) {
				out = append(out, d)
			}
		}
		writeJSON(w, map[string]any{"items": out, "total": len(out)})
	case "POST", "PATCH":
		if (r.Method == "POST" && id != "") || (r.Method == "PATCH" && id == "") {
			http.Error(w, "invalid route", 400)
			return
		}
		var d functions.Definition
		if err := groupJSON(r, &d); err != nil {
			http.Error(w, "invalid Function JSON", 400)
			return
		}
		if id != "" && id != d.Spec.ID {
			http.Error(w, "function identity cannot change", 400)
			return
		}
		result, err := s.deps.Functions.Save(r.Context(), ns, groupActor(r), d, r.Method == "POST")
		if err != nil {
			functionError(w, err)
			return
		}
		writeJSON(w, result)
	default:
		http.Error(w, "method not allowed", 405)
	}
}
