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
	isReadEval := r.Method == "POST" && (r.URL.Path == "/api/cognitive/functions/test" || r.URL.Path == "/api/cognitive/functions/run-tests")
	if r.Method != "GET" && !isReadEval {
		permission = "factory:write"
	}
	if !factoryPermissionOK(w, r, permission) {
		return
	}
	ns, ok := groupNamespace(w, r)
	if !ok {
		return
	}
	resolveEvalScope := func() aipfunction.EvalScope {
		tenant := TenantID(r.Context())
		if s.deps.LocalBrowserDemo && tenant == "" {
			if s.deps.OSDKDemoTenant != "" {
				tenant = s.deps.OSDKDemoTenant
			} else {
				tenant = s.deps.PilotTenant
			}
		}
		return aipfunction.EvalScope{TenantID: tenant, LLM: s.deps.FunctionLLM}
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
		result, err := aipfunction.TestDefinitionWithScope(r.Context(), s.deps.Functions, ns, request, resolveEvalScope())
		if err != nil {
			functionError(w, err)
			return
		}
		if !result.Paused && strings.TrimSpace(request.Definition.Spec.ID) != "" {
			_, _ = s.deps.Functions.RecordRun(r.Context(), ns, functions.FunctionRunRecord{
				FunctionID: request.Definition.Spec.ID,
				Version:    request.Definition.Spec.Version,
				Inputs:     request.Inputs,
				Outputs:    result.Outputs,
				Digest:     result.Digest,
				DurationMS: result.DurationMS,
			})
		}
		writeJSON(w, result)
		return
	}
	if id == "run-tests" {
		if r.Method != "POST" {
			http.Error(w, "method not allowed", 405)
			return
		}
		var request struct {
			Definition functions.Definition `json:"definition"`
		}
		if err := groupJSON(r, &request); err != nil {
			http.Error(w, "invalid run-tests JSON", 400)
			return
		}
		results, allPassed, err := aipfunction.RunUnitTestSuite(r.Context(), s.deps.Functions, ns, request.Definition, resolveEvalScope())
		if err != nil {
			functionError(w, err)
			return
		}
		writeJSON(w, map[string]any{"all_passed": allPassed, "results": results})
		return
	}
	if baseID, subAction, hasSlash := strings.Cut(id, "/"); hasSlash {
		if subAction == "publish" && r.Method == "POST" && baseID != "" && !strings.Contains(subAction, "/") {
			var req struct {
				Version string `json:"version"`
			}
			if r.ContentLength != 0 {
				if err := groupJSON(r, &req); err != nil {
					http.Error(w, "invalid publish JSON", 400)
					return
				}
			}
			version := strings.TrimSpace(req.Version)
			if version == "" {
				version = strings.TrimSpace(r.URL.Query().Get("version"))
			}
			candidate, getErr := s.deps.Functions.Get(r.Context(), ns, baseID, version)
			if getErr != nil {
				functionError(w, getErr)
				return
			}
			if len(candidate.UnitTests) > 0 {
				suiteRes, allPassed, suiteErr := aipfunction.RunUnitTestSuite(r.Context(), s.deps.Functions, ns, *candidate, resolveEvalScope())
				if suiteErr != nil {
					functionError(w, suiteErr)
					return
				}
				if !allPassed {
					failedIDs := []string{}
					for _, row := range suiteRes {
						if !row.Passed {
							failedIDs = append(failedIDs, row.ID)
						}
					}
					writeJSONStatus(w, 422, map[string]any{
						"message": "服务端单元测试门禁未通过，禁止发布: " + strings.Join(failedIDs, ", "),
						"results": suiteRes,
					})
					return
				}
			}
			published, err := s.deps.Functions.Publish(r.Context(), ns, groupActor(r), baseID, version)
			if err != nil {
				functionError(w, err)
				return
			}
			writeJSON(w, published)
			return
		}
		if subAction == "runs" && r.Method == "GET" && baseID != "" {
			runs, err := s.deps.Functions.ListRuns(r.Context(), ns, baseID)
			if err != nil {
				functionError(w, err)
				return
			}
			writeJSON(w, map[string]any{"items": runs, "total": len(runs)})
			return
		}
		if runID, okRun := strings.CutPrefix(subAction, "runs/"); okRun && r.Method == "DELETE" && baseID != "" && runID != "" && !strings.Contains(runID, "/") {
			if err := s.deps.Functions.DeleteRun(r.Context(), ns, groupActor(r), baseID, runID); err != nil {
				functionError(w, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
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
	case "DELETE":
		if id == "" {
			http.Error(w, "invalid route", 400)
			return
		}
		if err := s.deps.Functions.Delete(r.Context(), ns, groupActor(r), id, r.URL.Query().Get("version")); err != nil {
			functionError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", 405)
	}
}
