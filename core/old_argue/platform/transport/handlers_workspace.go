	fderuntime "dintal.io/harvest/fde/runtime"
	case "runs":
		if len(parts) == 3 && strings.HasSuffix(parts[2], "/report.html") {
			runID := strings.TrimSuffix(parts[2], "/report.html")
			s.handleWorkspaceRunReport(w, r, wid, runID)
		} else if len(parts) == 3 && strings.Contains(parts[2], "/actions/") {
			pathParts := strings.SplitN(parts[2], "/actions/", 2)
			actionID := pathParts[1]
			if strings.HasSuffix(actionID, "/execute") {
				s.handleWorkspaceRunActionExecution(w, r, wid, pathParts[0], strings.TrimSuffix(actionID, "/execute"))
			} else {
				s.handleWorkspaceRunActionDecision(w, r, wid, pathParts[0], actionID)
			}
		} else if len(parts) == 3 && parts[2] != "" {
			s.handleWorkspaceRunDetail(w, r, wid, parts[2])
		} else {
			s.handleWorkspaceRuns(w, r, wid)
		}
	case "shadow-runs":
		if len(parts) == 3 && parts[2] == "batch" {
			s.handleWorkspaceShadowRunBatch(w, r, wid)
		} else if len(parts) == 3 && strings.HasPrefix(parts[2], "batch/") && strings.HasSuffix(parts[2], "/assess") {
			batchID := strings.TrimSuffix(strings.TrimPrefix(parts[2], "batch/"), "/assess")
			s.handleWorkspaceShadowBatchAssessment(w, r, wid, batchID)
		} else {
			s.handleWorkspaceShadowRuns(w, r, wid)
		}
func (s *server) handleWorkspaceShadowRuns(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryRuntimeRun == nil {
		http.Error(w, "factory runtime run service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		items, err := s.deps.FactoryRuntimeRun.ListShadowRuns(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if items == nil {
			items = []fderuntime.FactoryShadowRunRecord{}
		}
		writeJSON(w, items)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:run") {
			return
		}
		var req fderuntime.FactoryShadowRunRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if actor := UserID(r.Context()); actor != "" {
			req.Actor = actor
		}
		item, err := s.deps.FactoryRuntimeRun.RunShadow(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceShadowRunBatch(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryRuntimeRun == nil {
		http.Error(w, "factory runtime run service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method == http.MethodGet {
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		items, err := s.deps.FactoryRuntimeRun.ListShadowBatches(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if items == nil {
			items = []fderuntime.FactoryShadowBatchRecord{}
		}
		writeJSON(w, items)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:run") {
		return
	}
	var req fderuntime.FactoryShadowRunBatchRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if actor := UserID(r.Context()); actor != "" {
		req.Actor = actor
	}
	item, err := s.deps.FactoryRuntimeRun.RunShadowBatch(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSONStatus(w, http.StatusCreated, item)
}

func (s *server) handleWorkspaceShadowBatchAssessment(w http.ResponseWriter, r *http.Request, workspaceID, batchID string) {
	if s.deps.FactoryRuntimeRun == nil {
		http.Error(w, "factory runtime run service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:run") {
		return
	}
	var req fderuntime.FactoryShadowBatchAssessmentRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil && err != io.EOF {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if actor := UserID(r.Context()); actor != "" {
		req.Actor = actor
	}
	item, err := s.deps.FactoryRuntimeRun.AssessShadowBatch(r.Context(), workspaceID, batchID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSONStatus(w, http.StatusCreated, item)
}

func (s *server) handleWorkspaceRunReport(w http.ResponseWriter, r *http.Request, workspaceID, runID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	if s.deps.FactoryRuntimeRun == nil {
		http.Error(w, "factory runtime run service not configured", http.StatusNotImplemented)
		return
	}
	content, err := s.deps.FactoryRuntimeRun.FactoryRuntimeReportHTML(r.Context(), workspaceID, runID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(content))
}

func (s *server) handleWorkspaceRuns(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryRuntimeRun == nil {
		http.Error(w, "factory runtime run service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		items, err := s.deps.FactoryRuntimeRun.List(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if items == nil {
			items = []fderuntime.FactoryRuntimeRunRecord{}
		}
		writeJSON(w, items)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:run") {
			return
		}
		var req fderuntime.FactoryRuntimeRunRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if actor := UserID(r.Context()); actor != "" {
			req.Actor = actor
		}
		req.TenantID = TenantID(r.Context())
		req.OrgID = OrgID(r.Context())
		item, err := s.deps.FactoryRuntimeRun.Run(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceRunDetail(w http.ResponseWriter, r *http.Request, workspaceID, runID string) {
	if s.deps.FactoryRuntimeRun == nil {
		http.Error(w, "factory runtime run service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	item, err := s.deps.FactoryRuntimeRun.Get(r.Context(), workspaceID, runID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, item)
}

func (s *server) handleWorkspaceRunActionDecision(w http.ResponseWriter, r *http.Request, workspaceID, runID, actionID string) {
	if s.deps.FactoryRuntimeRun == nil {
		http.Error(w, "factory runtime run service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:action:approve") {
		return
	}
	var req fderuntime.FactoryRuntimeActionDecisionRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if actor := UserID(r.Context()); actor != "" {
		req.Actor = actor
	}
	item, err := s.deps.FactoryRuntimeRun.DecideAction(r.Context(), workspaceID, runID, actionID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, item)
}

func (s *server) handleWorkspaceRunActionExecution(w http.ResponseWriter, r *http.Request, workspaceID, runID, actionID string) {
	if s.deps.FactoryRuntimeRun == nil {
		http.Error(w, "factory runtime run service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:action:execute") {
		return
	}
	item, err := s.deps.FactoryRuntimeRun.ExecuteApprovedAction(r.Context(), workspaceID, runID, actionID)
	if err != nil {
		if strings.Contains(err.Error(), "executor not configured") {
			http.Error(w, err.Error(), http.StatusNotImplemented)
		} else {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}
	writeJSON(w, item)
}

