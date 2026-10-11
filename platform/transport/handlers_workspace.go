package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	factory "dintal.io/harvest/fde/factory"
	fderuntime "dintal.io/harvest/fde/runtime"
	fdeworkspace "dintal.io/harvest/fde/workspace"
)

// handleWorkspaces 处理 /api/workspace 根路由(GET list / POST create)。
func (s *server) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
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
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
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
	case "release":
		s.handleWorkspaceRelease(w, r, wid)
	case "review":
		s.handleWorkspaceReview(w, r, wid)
	case "releases":
		s.handleWorkspaceReleases(w, r, wid)
	case "commits":
		if len(parts) == 3 && parts[2] != "" {
			s.handleWorkspaceCommitDetail(w, r, wid, parts[2])
		} else {
			s.handleWorkspaceCommits(w, r, wid)
		}
	case "deployments":
		s.handleWorkspaceDeployments(w, r, wid)
	case "artifacts":
		s.handleWorkspaceArtifacts(w, r, wid)
	case "deploy":
		s.handleWorkspaceDeploy(w, r, wid)
	case "rollback":
		s.handleWorkspaceRollback(w, r, wid)
	case "semantic":
		s.handleWorkspaceSemantic(w, r, wid)
	case "feedback":
		s.handleWorkspaceFeedback(w, r, wid)
	case "tasks":
		s.handleWorkspaceBuildTasks(w, r, wid)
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
	case "agents":
		if len(parts) == 3 && parts[2] != "" {
			s.handleWorkspaceAgentItem(w, r, wid, parts[2])
		} else {
			s.handleWorkspaceAgents(w, r, wid)
		}
	case "evidence":
		if len(parts) == 3 && parts[2] == "extract" {
			s.handleWorkspaceSourceEvidenceExtract(w, r, wid)
		} else if len(parts) == 3 && parts[2] == "parse" {
			s.handleWorkspaceSourceEvidenceParse(w, r, wid)
		} else {
			s.handleWorkspaceSourceEvidence(w, r, wid)
		}
	case "validate":
		if len(parts) == 3 && parts[2] == "cases" {
			s.handleWorkspaceValidationCases(w, r, wid)
		} else {
			s.handleWorkspaceValidation(w, r, wid)
		}
	case "diff":
		s.handleWorkspaceDiff(w, r, wid)
	case "merge":
		s.handleWorkspaceMerge(w, r, wid)
	case "journey":
		s.handleWorkspaceJourney(w, r, wid, parts)
	case "candidates":
		s.handleWorkspaceCandidates(w, r, wid)
	case "copilot":
		s.handleWorkspaceCopilot(w, r, wid)
	case "import-pack":
		s.handleWorkspacePackImport(w, r, wid)
	default:
		http.Error(w, "unknown workspace sub-path: "+sub, http.StatusNotFound)
	}
}

func (s *server) handleWorkspaceRollback(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryRelease == nil {
		http.Error(w, "factory release service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:publish") {
		return
	}
	var req factory.FactoryRollbackRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if actor := UserID(r.Context()); actor != "" {
		req.Actor = actor
	}
	result, err := s.deps.FactoryRelease.Rollback(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, result)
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

func (s *server) handleWorkspaceSourceEvidence(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryEvidence == nil {
		http.Error(w, "factory source evidence service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		items, err := s.deps.FactoryEvidence.List(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if items == nil {
			items = []factory.FactorySourceEvidence{}
		}
		writeJSON(w, items)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var req factory.FactorySourceEvidenceRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if actor := UserID(r.Context()); actor != "" {
			req.Actor = actor
		}
		item, err := s.deps.FactoryEvidence.Add(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceSourceEvidenceExtract(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryEvidence == nil {
		http.Error(w, "factory source evidence service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:write") {
		return
	}
	var req factory.FactorySourceEvidenceExtractRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if actor := UserID(r.Context()); actor != "" {
		req.Actor = actor
	}
	items, err := s.deps.FactoryEvidence.ExtractText(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSONStatus(w, http.StatusCreated, items)
}

func (s *server) handleWorkspaceSourceEvidenceParse(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryEvidence == nil {
		http.Error(w, "factory source evidence service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:write") {
		return
	}
	var req factory.FactorySourceEvidenceParseRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if actor := UserID(r.Context()); actor != "" {
		req.Actor = actor
	}
	items, err := s.deps.FactoryEvidence.ParseDocument(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSONStatus(w, http.StatusCreated, items)
}

func (s *server) handleWorkspaceAgents(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryAgents == nil {
		http.Error(w, "factory agent profile service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		items, err := s.deps.FactoryAgents.List(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if items == nil {
			items = []factory.FactoryAgentProfile{}
		}
		writeJSON(w, items)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var req factory.FactoryAgentProfileRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if actor := UserID(r.Context()); actor != "" {
			req.Actor = actor
		}
		item, err := s.deps.FactoryAgents.Upsert(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceAgentItem(w http.ResponseWriter, r *http.Request, workspaceID, agentID string) {
	if s.deps.FactoryAgents == nil {
		http.Error(w, "factory agent profile service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		item, err := s.deps.FactoryAgents.Get(r.Context(), workspaceID, agentID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, item)
	case http.MethodPut, http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var req factory.FactoryAgentProfileRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if actor := UserID(r.Context()); actor != "" {
			req.Actor = actor
		}
		req.ID = agentID
		item, err := s.deps.FactoryAgents.Upsert(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceValidationCases(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryValidation == nil {
		http.Error(w, "factory validation service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		cases, err := s.deps.FactoryValidation.ListManualCases(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, cases)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var request factory.FactoryManualValidationCasesRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&request); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		cases, err := s.deps.FactoryValidation.AppendManualCases(r.Context(), workspaceID, request.Cases)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, cases)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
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

func (s *server) handleWorkspacePackImport(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryPackImport == nil {
		http.Error(w, "factory pack import service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:write") {
		return
	}
	var req factory.FactoryPackImportRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	result, err := s.deps.FactoryPackImport.Import(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSONStatus(w, http.StatusCreated, result)
}

func (s *server) handleWorkspaceCandidates(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryBuilder == nil {
		http.Error(w, "factory semantic builder not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:write") {
		return
	}
	var req factory.FactorySemanticBuilderRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	result, err := s.deps.FactoryBuilder.Generate(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, result)
}

func (s *server) handleWorkspaceCopilot(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryCopilot == nil {
		http.Error(w, "factory copilot service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		turns, err := s.deps.FactoryCopilot.ListTurns(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, turns)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var req factory.FactoryCopilotRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		result, err := s.deps.FactoryCopilot.Converse(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, result)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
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

func (s *server) handleWorkspaceCommits(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryCommit == nil {
		http.Error(w, "factory commit service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		items, err := s.deps.FactoryCommit.List(r.Context(), workspaceID, r.URL.Query().Get("branch"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if items == nil {
			items = []factory.FactoryCommitRecord{}
		}
		writeJSON(w, items)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var req factory.FactoryCommitRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		item, err := s.deps.FactoryCommit.Commit(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceCommitDetail(w http.ResponseWriter, r *http.Request, workspaceID, commitID string) {
	if s.deps.FactoryCommit == nil {
		http.Error(w, "factory commit service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	item, err := s.deps.FactoryCommit.Get(r.Context(), workspaceID, commitID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, item)
}

func (s *server) handleWorkspaceReview(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryReview == nil {
		http.Error(w, "factory review service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		state, err := s.deps.FactoryReview.Get(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, state)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var req factory.FactoryReviewActionRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		state, err := s.deps.FactoryReview.Act(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, state)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceDeployments(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.FactoryRelease == nil {
		http.Error(w, "factory release service not configured", http.StatusNotImplemented)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	items, err := s.deps.FactoryRelease.ListDeployments(r.Context(), workspaceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if items == nil {
		items = []factory.FactoryDeploymentRecord{}
	}
	writeJSON(w, items)
}

func (s *server) handleWorkspaceArtifacts(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryRelease == nil {
		http.Error(w, "factory release service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		items, err := s.deps.FactoryRelease.ListArtifacts(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if items == nil {
			items = []factory.FactoryArtifactRecord{}
		}
		writeJSON(w, items)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var req factory.FactoryArtifactRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		item, err := s.deps.FactoryRelease.RegisterArtifact(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceSemantic(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.FactoryRelease == nil {
		http.Error(w, "factory release service not configured", http.StatusNotImplemented)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	projection, err := s.deps.FactoryRelease.ProjectSemantic(r.Context(), workspaceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, projection)
}

func (s *server) handleWorkspaceReleases(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.FactoryRelease == nil {
		http.Error(w, "factory release service not configured", http.StatusNotImplemented)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	releases, err := s.deps.FactoryRelease.ListReleases(r.Context(), workspaceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if releases == nil {
		releases = []factory.FactoryReleaseRecord{}
	}
	writeJSON(w, releases)
}

func (s *server) handleWorkspaceDeploy(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.FactoryRelease == nil {
		http.Error(w, "factory release service not configured", http.StatusNotImplemented)
		return
	}
	if !factoryPermissionOK(w, r, "factory:publish") {
		return
	}
	var req factory.FactoryDeploymentRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.FactoryRelease.Deploy(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSONStatus(w, http.StatusCreated, result)
}

func (s *server) handleWorkspaceFeedback(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryFeedback == nil {
		http.Error(w, "factory feedback service not configured", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		items, err := s.deps.FactoryFeedback.List(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if items == nil {
			items = []factory.FactoryRuntimeFeedback{}
		}
		writeJSON(w, items)
	case http.MethodPost:
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
		var req factory.FactoryRuntimeFeedbackRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		item, err := s.deps.FactoryFeedback.Create(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, item)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleWorkspaceBuildTasks(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryFeedback == nil {
		http.Error(w, "factory feedback service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	items, err := s.deps.FactoryFeedback.ListBuildTasks(r.Context(), workspaceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if items == nil {
		items = []factory.FactoryBuildTask{}
	}
	writeJSON(w, items)
}

func (s *server) handleWorkspaceValidation(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:validate") {
		return
	}
	if s.deps.FactoryValidation == nil {
		http.Error(w, "factory validation service not configured", http.StatusNotImplemented)
		return
	}
	var req factory.FactoryValidationRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil && err != io.EOF {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.FactoryValidation.Validate(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, result)
}

func (s *server) handleWorkspaceDiff(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	if s.deps.FactoryDiff == nil {
		http.Error(w, "factory diff service not configured", http.StatusNotImplemented)
		return
	}
	query := r.URL.Query()
	var result *factory.FactoryDiffResponse
	var err error
	if query.Get("base_commit_id") != "" || query.Get("target_commit_id") != "" {
		result, err = s.deps.FactoryDiff.CompareCommits(r.Context(), workspaceID, query.Get("base_commit_id"), query.Get("target_commit_id"))
	} else {
		result, err = s.deps.FactoryDiff.Compare(r.Context(), workspaceID, query.Get("base_release_id"), query.Get("target_release_id"))
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, result)
}

func (s *server) handleWorkspaceMerge(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if s.deps.FactoryMerge == nil {
		http.Error(w, "factory merge service not configured", http.StatusNotImplemented)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:write") {
		return
	}
	var req factory.FactoryMergeRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.FactoryMerge.Merge(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, result)
}

func (s *server) handleWorkspaceJourney(w http.ResponseWriter, r *http.Request, workspaceID string, parts []string) {
	if s.deps.Workspace == nil {
		http.Error(w, "workspace service not configured", http.StatusServiceUnavailable)
		return
	}
	if len(parts) == 2 && r.Method == http.MethodGet {
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
		journey, err := s.deps.Workspace.GetJourney(r.Context(), workspaceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, journey)
		return
	}
	if len(parts) == 3 && parts[2] == "events" && r.Method == http.MethodPost {
		if !factoryPermissionOK(w, r, "factory:run") {
			return
		}
		var req fdeworkspace.WorkspaceJourneyEventRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		journey, err := s.deps.Workspace.RecordJourneyEvent(r.Context(), workspaceID, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSONStatus(w, http.StatusCreated, journey)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (s *server) handleWorkspaceRelease(w http.ResponseWriter, r *http.Request, workspaceID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.FactoryRelease == nil {
		http.Error(w, "factory release service not configured", http.StatusNotImplemented)
		return
	}
	if !factoryPermissionOK(w, r, "factory:publish") {
		return
	}
	var req factory.FactoryReleaseRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil && err != io.EOF {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := s.deps.FactoryRelease.Release(r.Context(), workspaceID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSONStatus(w, http.StatusCreated, resp)
}

func (s *server) handleWorkspaceCRUD(w http.ResponseWriter, r *http.Request, wid string) {
	switch r.Method {
	case http.MethodGet:
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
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
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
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
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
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
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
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
	if !factoryPermissionOK(w, r, "factory:write") {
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
		if !factoryPermissionOK(w, r, "factory:read") {
			return
		}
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
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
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
		if !factoryPermissionOK(w, r, "factory:write") {
			return
		}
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
