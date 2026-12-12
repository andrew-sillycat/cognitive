package transport

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/factingestion"
	"dintal.io/harvest/foundry/pipeline"
)

// handleIngest 统一分发 /api/ingest/...（T-023 知识入图）。
//
//	GET  /api/ingest/inbox-files
//	POST /api/ingest/propose-models
//	GET|POST /api/ingest/tasks
//	GET  /api/ingest/tasks/{id}[/recognition|/mapping-preview]
//	GET|PUT /api/ingest/tasks/{id}/pipeline
//	POST /api/ingest/tasks/{id}/pipeline/validate|/publish
//	GET  /api/ingest/tasks/{id}/pipeline/versions
//	GET|POST /api/ingest/tasks/{id}/pipeline/sample-runs
//	GET|POST /api/ingest/tasks/{id}/pipeline/runs
//	GET /api/ingest/tasks/{id}/pipeline/runs/{run_id}
//	GET /api/ingest/tasks/{id}/pipeline/runs/{run_id}/review
//	POST /api/ingest/tasks/{id}/pipeline/runs/{run_id}/review/candidates[/{candidate_id}]
//	POST /api/ingest/tasks/{id}/pipeline/runs/{run_id}/resume
//	POST /api/ingest/tasks/{id}/commit|/rerun
//	GET|POST /api/ingest/backfills
//	GET /api/ingest/backfills/{id}
//	POST /api/ingest/backfills/{id}/advance|/cancel
//	POST /api/ingest/backfills/{id}/items/{item_id}/retry
//	POST /api/ingest/backfills/{id}/items/{item_id}/reuse-design
//	POST /api/ingest/batches/{batch_id}/rollback
func (s *server) handleIngest(w http.ResponseWriter, r *http.Request) {
	if s.deps.Ingest == nil {
		http.Error(w, "ingest service not configured", http.StatusNotImplemented)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/ingest/")
	rest = strings.Trim(rest, "/")
	parts := strings.Split(rest, "/")

	switch parts[0] {
	case "inbox-files":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result, err := s.deps.Ingest.ListInboxFiles(r.Context())
		writeIngestResponse(w, result, err)

	case "propose-models":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			SourcePath string `json:"source_path"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
		result, err := s.deps.Ingest.ProposeModels(r.Context(), req.SourcePath)
		writeIngestResponse(w, result, err)

	case "operator-registry":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		operators := s.deps.Ingest.ListPipelineOperators()
		writeIngestResponse(w, map[string]any{"items": operators, "total": len(operators), "availability": s.deps.Ingest.PipelineOperatorAvailabilities()}, nil)

	case "tasks":
		s.handleIngestTasks(w, r, parts[1:])

	case "backfills":
		s.handleIngestBackfills(w, r, parts[1:])

	case "batches":
		s.handleIngestBatches(w, r, parts[1:])

	default:
		http.NotFound(w, r)
	}
}

func (s *server) handleIngestBackfills(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 || parts[0] == "" {
		switch r.Method {
		case http.MethodGet:
			items, err := s.deps.Ingest.ListPipelineBackfills(r.Context(), TenantID(r.Context()))
			writeIngestResponse(w, map[string]any{"items": items, "total": len(items)}, err)
		case http.MethodPost:
			var request pipeline.CreatePipelineBackfillRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&request); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			result, err := s.deps.Ingest.CreatePipelineBackfill(r.Context(), request, UserID(r.Context()), TenantID(r.Context()))
			writeIngestResponse(w, result, err)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	id := parts[0]
	switch {
	case len(parts) == 1 && r.Method == http.MethodGet:
		result, err := s.deps.Ingest.GetPipelineBackfill(r.Context(), id, TenantID(r.Context()))
		writeIngestResponse(w, result, err)
	case len(parts) == 2 && parts[1] == "advance" && r.Method == http.MethodPost:
		result, err := s.deps.Ingest.AdvancePipelineBackfill(r.Context(), id, UserID(r.Context()), TenantID(r.Context()))
		writeIngestResponse(w, result, err)
	case len(parts) == 2 && parts[1] == "cancel" && r.Method == http.MethodPost:
		result, err := s.deps.Ingest.CancelPipelineBackfill(r.Context(), id, TenantID(r.Context()))
		writeIngestResponse(w, result, err)
	case len(parts) == 4 && parts[1] == "items" && parts[3] == "retry" && r.Method == http.MethodPost:
		result, err := s.deps.Ingest.RetryPipelineBackfillItem(r.Context(), id, parts[2], UserID(r.Context()), TenantID(r.Context()))
		writeIngestResponse(w, result, err)
	case len(parts) == 4 && parts[1] == "items" && parts[3] == "reuse-design" && r.Method == http.MethodPost:
		var request pipeline.ReusePipelineBackfillDesignRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&request); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		result, err := s.deps.Ingest.ReusePipelineBackfillDesign(r.Context(), id, parts[2], request, UserID(r.Context()), TenantID(r.Context()))
		writeIngestResponse(w, result, err)
	default:
		http.NotFound(w, r)
	}
}

func (s *server) handleIngestTasks(w http.ResponseWriter, r *http.Request, parts []string) {
	// /tasks
	if len(parts) == 0 || parts[0] == "" {
		switch r.Method {
		case http.MethodGet:
			result, err := s.deps.Ingest.ListTasks(r.Context(), TenantID(r.Context()))
			// 前端契约键为 items（见 KnowledgeIntoGraphTaskListContract）。
			writeIngestResponse(w, map[string]any{"items": result, "total": len(result)}, err)
		case http.MethodPost:
			var req factingestion.IngestCreateTaskRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			req.TenantID = TenantID(r.Context())
			if req.Owner == "" {
				req.Owner = UserID(r.Context())
			}
			result, err := s.deps.Ingest.CreateTask(r.Context(), req)
			writeIngestResponse(w, result, err)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	id := parts[0]
	if _, err := s.deps.Ingest.RequireTaskTenant(r.Context(), id, TenantID(r.Context())); err != nil {
		writeIngestResponse(w, nil, err)
		return
	}
	sub := ""
	if len(parts) > 1 {
		sub = parts[1]
	}
	switch {
	case sub == "" && r.Method == http.MethodGet:
		result, err := s.deps.Ingest.GetTask(r.Context(), id)
		writeIngestResponse(w, result, err)
	case sub == "recognition" && r.Method == http.MethodGet:
		ents, err := s.deps.Ingest.GetRecognition(r.Context(), id)
		writeIngestResponse(w, map[string]any{"entities": ents}, err)
	case sub == "mapping-preview" && r.Method == http.MethodGet:
		result, err := s.deps.Ingest.GetMappingPreview(r.Context(), id)
		writeIngestResponse(w, result, err)
	case sub == "pipeline" && len(parts) == 2 && r.Method == http.MethodGet:
		result, err := s.deps.Ingest.GetPipelineDefinition(r.Context(), id)
		writeIngestResponse(w, result, err)
	case sub == "pipeline" && len(parts) == 2 && r.Method == http.MethodPut:
		var req struct {
			Definition   pipeline.Definition `json:"definition"`
			BaseRevision int                 `json:"base_revision"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		result, err := s.deps.Ingest.SavePipelineDefinition(r.Context(), id, req.Definition, req.BaseRevision)
		if err != nil && strings.Contains(err.Error(), "revision conflict") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeIngestResponse(w, result, err)
	case sub == "pipeline" && len(parts) == 3 && parts[2] == "validate" && r.Method == http.MethodPost:
		var req struct {
			Definition pipeline.Definition `json:"definition"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		writeIngestResponse(w, s.deps.Ingest.ValidatePipelineDefinition(r.Context(), req.Definition), nil)
	case sub == "pipeline" && len(parts) == 3 && parts[2] == "publish" && r.Method == http.MethodPost:
		var req struct {
			Revision int `json:"revision"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		result, err := s.deps.Ingest.PublishPipelineDefinition(r.Context(), id, req.Revision, UserID(r.Context()))
		if err != nil && strings.Contains(err.Error(), "revision conflict") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeIngestResponse(w, result, err)
	case sub == "pipeline" && len(parts) == 3 && parts[2] == "versions" && r.Method == http.MethodGet:
		versions, err := s.deps.Ingest.ListPipelineVersions(r.Context(), id)
		writeIngestResponse(w, map[string]any{"items": versions, "total": len(versions)}, err)
	case sub == "pipeline" && len(parts) == 3 && parts[2] == "sample-runs" && r.Method == http.MethodGet:
		runs, err := s.deps.Ingest.ListPipelineSampleRuns(r.Context(), id)
		writeIngestResponse(w, map[string]any{"items": runs, "total": len(runs)}, err)
	case sub == "pipeline" && len(parts) == 3 && parts[2] == "sample-runs" && r.Method == http.MethodPost:
		var req struct {
			Revision int `json:"revision"`
			Limit    int `json:"limit"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		result, err := s.deps.Ingest.RunPipelineSample(r.Context(), id, req.Revision, req.Limit)
		if err != nil && strings.Contains(err.Error(), "revision conflict") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeIngestResponse(w, result, err)
	case sub == "pipeline" && len(parts) == 4 && parts[2] == "sample-runs" && r.Method == http.MethodGet:
		run, err := s.deps.Ingest.GetPipelineSampleRun(r.Context(), parts[3])
		writeIngestResponse(w, run, err)
	case sub == "pipeline" && len(parts) == 3 && parts[2] == "runs" && r.Method == http.MethodGet:
		runs, err := s.deps.Ingest.ListPipelineProductionRuns(r.Context(), id)
		writeIngestResponse(w, map[string]any{"items": runs, "total": len(runs)}, err)
	case sub == "pipeline" && len(parts) == 3 && parts[2] == "runs" && r.Method == http.MethodPost:
		var req pipeline.StartPipelineProductionRunRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		run, err := s.deps.Ingest.StartPipelineProductionRun(r.Context(), id, req, UserID(r.Context()), TenantID(r.Context()))
		writeIngestResponse(w, run, err)
	case sub == "pipeline" && len(parts) == 4 && parts[2] == "runs" && r.Method == http.MethodGet:
		run, err := s.deps.Ingest.GetPipelineProductionRun(r.Context(), parts[3])
		if err == nil && run != nil && run.TaskID != id {
			err = fmt.Errorf("pipeline production run %q not found for task %q", parts[3], id)
			run = nil
		}
		writeIngestResponse(w, run, err)
	case sub == "pipeline" && len(parts) == 5 && parts[2] == "runs" && parts[4] == "review" && r.Method == http.MethodGet:
		review, err := s.deps.Ingest.GetPipelineRunReview(r.Context(), id, parts[3], TenantID(r.Context()))
		writeIngestResponse(w, review, err)
	case sub == "pipeline" && len(parts) == 6 && parts[2] == "runs" && parts[4] == "review" && parts[5] == "candidates" && r.Method == http.MethodPost:
		var req pipeline.DecidePipelineCandidatesRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		review, err := s.deps.Ingest.DecidePipelineRunCandidates(r.Context(), id, parts[3], TenantID(r.Context()), UserID(r.Context()), req)
		writeIngestResponse(w, review, err)
	case sub == "pipeline" && len(parts) == 7 && parts[2] == "runs" && parts[4] == "review" && parts[5] == "candidates" && r.Method == http.MethodPost:
		var req pipeline.DecidePipelineCandidateRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		review, err := s.deps.Ingest.DecidePipelineRunCandidate(r.Context(), id, parts[3], parts[6], TenantID(r.Context()), UserID(r.Context()), req)
		writeIngestResponse(w, review, err)
	case sub == "pipeline" && len(parts) == 5 && parts[2] == "runs" && parts[4] == "resume" && r.Method == http.MethodPost:
		var req pipeline.ResumePipelineProductionRunRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		run, err := s.deps.Ingest.ResumePipelineProductionRun(r.Context(), id, parts[3], req, UserID(r.Context()), TenantID(r.Context()))
		writeIngestResponse(w, run, err)
	case sub == "runs" && r.Method == http.MethodGet:
		runs, err := s.deps.Ingest.ListPipelineRuns(r.Context(), id)
		writeIngestResponse(w, map[string]any{"items": runs}, err)
	case sub == "commit" && r.Method == http.MethodPost:
		var req factingestion.CommitRequest
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
		result, err := s.deps.Ingest.Commit(r.Context(), id, req)
		writeIngestResponse(w, result, err)
	case sub == "rerun" && r.Method == http.MethodPost:
		var req struct {
			FromStep string `json:"from_step"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
		result, err := s.deps.Ingest.Rerun(r.Context(), id, req.FromStep)
		writeIngestResponse(w, result, err)
	default:
		http.NotFound(w, r)
	}
}

func (s *server) handleIngestBatches(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) < 2 || parts[1] != "rollback" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	batchID := parts[0]
	err := s.deps.Ingest.Rollback(r.Context(), batchID)
	writeIngestResponse(w, map[string]any{"batch_id": batchID, "rolled_back": err == nil}, err)
}

// writeIngestResponse "not found" → 404，其余 → 500。
func writeIngestResponse(w http.ResponseWriter, value any, err error) {
	if err != nil {
		var requestErr *factingestion.IngestRequestError
		if errors.As(err, &requestErr) {
			http.Error(w, requestErr.Error(), http.StatusBadRequest)
			return
		}
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, value)
}
