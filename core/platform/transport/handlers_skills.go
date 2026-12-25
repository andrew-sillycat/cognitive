package transport

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"dintal.io/harvest/aip/dshcompiler"
	aipfunction "dintal.io/harvest/aip/function"
	aipskill "dintal.io/harvest/aip/skillplaybook"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/skills"
)

func skillError(w http.ResponseWriter, err error) {
	status := 500
	message := "Skill operation failed"
	switch {
	case errors.Is(err, skills.ErrInvalid), errors.Is(err, functions.ErrInvalid):
		status = 422
		message = err.Error()
	case errors.Is(err, skills.ErrConflict), errors.Is(err, functions.ErrConflict):
		status = 409
		message = err.Error()
	case errors.Is(err, groups.ErrForbidden):
		status = 403
		message = err.Error()
	case errors.Is(err, sql.ErrNoRows):
		status = 404
		message = "Skill not found"
	case errors.Is(err, aipfunction.ErrImplementationPending):
		status = 501
		message = err.Error()
	}
	writeJSONStatus(w, status, map[string]string{"message": message})
}

func (s *server) handleSkills(w http.ResponseWriter, r *http.Request) {
	if s.deps.Skills == nil {
		http.Error(w, "Skills service unavailable", 503)
		return
	}
	id := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/api/cognitive/skills"), "/")
	isReadInvoke := r.Method == "POST" && (id == "invoke" || strings.HasSuffix(id, "/invoke") || strings.HasSuffix(id, "/dsh-bundle"))
	permission := "factory:read"
	if r.Method != "GET" && !isReadInvoke {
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

	runInvoke := func(def skills.Definition, req aipskill.PlaybookInvokeRequest) {
		res, err := aipskill.InvokePlaybook(r.Context(), s.deps.Skills, ns, def, req, resolveEvalScope())
		if err != nil {
			skillError(w, err)
			return
		}
		pinned := res.CalledFunctionVersion
		if pinned == "" {
			pinned = def.FunctionPin.FunctionID + "@" + def.FunctionPin.FunctionVersion
		}
		savedRun, recErr := s.deps.Skills.RecordRun(r.Context(), ns, skills.SkillRunRecord{
			SkillID:         def.ID,
			SkillVersion:    def.Version,
			PinnedFunction:  pinned,
			UserPrompt:      req.Message,
			Status:          res.Status,
			ResolvedInputs:  res.ResolvedInputs,
			FunctionOutputs: res.FunctionOutputs,
			Headline:        res.Headline,
			Explanation:     res.Explanation,
			RefusalNotice:   res.RefusalNotice,
			ProposedAction:  res.ProposedAction,
			DurationMS:      res.DurationMS,
		})
		if recErr == nil && savedRun != nil {
			res.RunID = savedRun.RunID
		}
		writeJSON(w, res)
	}

	if id == "catalog" {
		if r.Method != "GET" {
			http.Error(w, "method not allowed", 405)
			return
		}
		writeJSON(w, s.deps.Skills.Catalog())
		return
	}

	if id == "invoke" {
		if r.Method != "POST" {
			http.Error(w, "method not allowed", 405)
			return
		}
		var req aipskill.PlaybookInvokeRequest
		if err := groupJSON(r, &req); err != nil || req.Definition == nil {
			http.Error(w, "invalid skill invoke JSON", 400)
			return
		}
		runInvoke(*req.Definition, req)
		return
	}

	if baseID, subAction, hasSlash := strings.Cut(id, "/"); hasSlash {
		if baseID == "" {
			http.NotFound(w, r)
			return
		}
		if subAction == "invoke" && r.Method == "POST" {
			var req aipskill.PlaybookInvokeRequest
			if err := groupJSON(r, &req); err != nil {
				http.Error(w, "invalid skill invoke JSON", 400)
				return
			}
			var def *skills.Definition
			if req.Definition != nil {
				if req.Definition.ID != baseID {
					http.Error(w, "skill identity mismatch", 400)
					return
				}
				def = req.Definition
			} else {
				ver := strings.TrimSpace(req.Version)
				if ver == "" {
					ver = strings.TrimSpace(r.URL.Query().Get("version"))
				}
				var loaded *skills.Definition
				var getErr error
				if ver != "" {
					loaded, getErr = s.deps.Skills.Get(r.Context(), ns, baseID, ver)
				} else {
					loaded, getErr = s.deps.Skills.GetLatest(r.Context(), ns, baseID)
				}
				if getErr != nil {
					skillError(w, getErr)
					return
				}
				def = loaded
			}
			runInvoke(*def, req)
			return
		}
		if subAction == "dsh-bundle" && (r.Method == "GET" || r.Method == "POST") {
			var def *skills.Definition
			mcpURL := strings.TrimSpace(r.URL.Query().Get("mcp_url"))
			appID := strings.TrimSpace(r.URL.Query().Get("app_id"))
			if r.Method == "POST" && r.ContentLength != 0 {
				var req struct {
					Definition     *skills.Definition `json:"definition"`
					Version        string             `json:"version"`
					MCPEndpointURL string             `json:"mcp_endpoint_url"`
					AppID          string             `json:"app_id"`
				}
				if err := groupJSON(r, &req); err != nil {
					http.Error(w, "invalid dsh-bundle JSON", 400)
					return
				}
				if req.MCPEndpointURL != "" {
					mcpURL = strings.TrimSpace(req.MCPEndpointURL)
				}
				if req.AppID != "" {
					appID = strings.TrimSpace(req.AppID)
				}
				if req.Definition != nil {
					if req.Definition.ID != baseID {
						http.Error(w, "skill identity mismatch", 400)
						return
					}
					def = req.Definition
				} else if strings.TrimSpace(req.Version) != "" {
					loaded, getErr := s.deps.Skills.Get(r.Context(), ns, baseID, strings.TrimSpace(req.Version))
					if getErr != nil {
						skillError(w, getErr)
						return
					}
					def = loaded
				}
			}
			if def == nil {
				ver := strings.TrimSpace(r.URL.Query().Get("version"))
				var loaded *skills.Definition
				var getErr error
				if ver != "" {
					loaded, getErr = s.deps.Skills.Get(r.Context(), ns, baseID, ver)
				} else {
					loaded, getErr = s.deps.Skills.GetLatest(r.Context(), ns, baseID)
				}
				if getErr != nil {
					skillError(w, getErr)
					return
				}
				def = loaded
			}
			var boundFn *functions.Definition
			var valErr error
			if def.Status == "published" && s.deps.Skills.Functions() != nil {
				boundFn, valErr = s.deps.Skills.Functions().Get(r.Context(), ns, def.FunctionPin.FunctionID, def.FunctionPin.FunctionVersion)
			} else {
				probe := *def
				probe.Status = "draft"
				boundFn, valErr = s.deps.Skills.Validate(r.Context(), ns, &probe)
			}
			if valErr != nil {
				skillError(w, valErr)
				return
			}
			domain := s.deps.ModelDomain
			ontoVer := s.deps.ModelVersion
			if s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
				m := s.deps.Snapshot.CurrentModel()
				if m.Domain != "" {
					domain = m.Domain
				}
				if m.Version != "" {
					ontoVer = m.Version
				}
			}
			bundle, compErr := dshcompiler.CompileSkillBundle(dshcompiler.SkillCompileInput{
				OntologyDomain:  domain,
				OntologyVersion: ontoVer,
				MCPEndpointURL:  mcpURL,
				AppID:           appID,
				Skill:           *def,
				BoundFunction:   *boundFn,
			})
			if compErr != nil {
				writeJSONStatus(w, 422, map[string]string{"message": compErr.Error()})
				return
			}
			writeJSON(w, bundle)
			return
		}
		if subAction == "publish" && r.Method == "POST" {
			var req struct {
				Version string `json:"version"`
			}
			if r.ContentLength != 0 {
				if err := groupJSON(r, &req); err != nil {
					http.Error(w, "invalid publish JSON", 400)
					return
				}
			}
			ver := strings.TrimSpace(req.Version)
			if ver == "" {
				ver = strings.TrimSpace(r.URL.Query().Get("version"))
			}
			published, err := s.deps.Skills.Publish(r.Context(), ns, groupActor(r), baseID, ver)
			if err != nil {
				skillError(w, err)
				return
			}
			writeJSON(w, published)
			return
		}
		if subAction == "runs" && r.Method == "GET" {
			runs, err := s.deps.Skills.ListRuns(r.Context(), ns, baseID)
			if err != nil {
				skillError(w, err)
				return
			}
			writeJSON(w, map[string]any{"items": runs, "total": len(runs)})
			return
		}
		if runID, okRun := strings.CutPrefix(subAction, "runs/"); okRun && r.Method == "DELETE" && runID != "" && !strings.Contains(runID, "/") {
			if err := s.deps.Skills.DeleteRun(r.Context(), ns, groupActor(r), baseID, runID); err != nil {
				skillError(w, err)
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
			d, err := s.deps.Skills.Get(r.Context(), ns, id, r.URL.Query().Get("version"))
			if err != nil {
				skillError(w, err)
				return
			}
			writeJSON(w, d)
			return
		}
		items, err := s.deps.Skills.List(r.Context(), ns)
		if err != nil {
			skillError(w, err)
			return
		}
		gs, selected, ok := s.filterGroupRefs(w, r)
		if !ok {
			return
		}
		keyword := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("keyword")))
		fnFilter := strings.TrimSpace(r.URL.Query().Get("function_id"))
		catFilter := strings.TrimSpace(r.URL.Query().Get("category"))
		out := make([]skills.Definition, 0, len(items))
		for _, item := range items {
			if fnFilter != "" && item.FunctionPin.FunctionID != fnFilter {
				continue
			}
			if catFilter != "" && item.Category != catFilter {
				continue
			}
			if keyword != "" && !strings.Contains(strings.ToLower(item.ID+" "+item.Name+" "+item.Category+" "+item.Description+" "+item.FunctionPin.FunctionID+" "+strings.Join(item.Triggers, " ")), keyword) {
				continue
			}
			if !groups.Matches(gs, selected, groups.AssetRef{Kind: "skill", ID: item.ID, Version: item.Version}) {
				continue
			}
			out = append(out, item)
		}
		writeJSON(w, map[string]any{"items": out, "total": len(out)})
	case "POST", "PATCH":
		if (r.Method == "POST" && id != "") || (r.Method == "PATCH" && id == "") {
			http.Error(w, "invalid route", 400)
			return
		}
		var d skills.Definition
		if err := groupJSON(r, &d); err != nil {
			http.Error(w, "invalid Skill JSON", 400)
			return
		}
		if id != "" && id != d.ID {
			http.Error(w, "skill identity cannot change", 400)
			return
		}
		saved, err := s.deps.Skills.Save(r.Context(), ns, groupActor(r), d, r.Method == "POST")
		if err != nil {
			skillError(w, err)
			return
		}
		writeJSON(w, saved)
	case "DELETE":
		if id == "" {
			http.Error(w, "invalid route", 400)
			return
		}
		if err := s.deps.Skills.Delete(r.Context(), ns, groupActor(r), id, r.URL.Query().Get("version")); err != nil {
			skillError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", 405)
	}
}
