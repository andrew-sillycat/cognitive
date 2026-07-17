package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/cognitive"
)

// handleIngest 统一分发 /api/ingest/...（T-023 知识入图）。
//
//	GET  /api/ingest/inbox-files
//	POST /api/ingest/propose-models
//	GET|POST /api/ingest/tasks
//	GET  /api/ingest/tasks/{id}[/recognition|/mapping-preview]
//	POST /api/ingest/tasks/{id}/commit|/rerun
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

	case "tasks":
		s.handleIngestTasks(w, r, parts[1:])

	case "batches":
		s.handleIngestBatches(w, r, parts[1:])

	default:
		http.NotFound(w, r)
	}
}

func (s *server) handleIngestTasks(w http.ResponseWriter, r *http.Request, parts []string) {
	// /tasks
	if len(parts) == 0 || parts[0] == "" {
		switch r.Method {
		case http.MethodGet:
			result, err := s.deps.Ingest.ListTasks(r.Context())
			// 前端契约键为 items（见 KnowledgeIntoGraphTaskListContract）。
			writeIngestResponse(w, map[string]any{"items": result, "total": len(result)}, err)
		case http.MethodPost:
			var req cognitive.IngestCreateTaskRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			result, err := s.deps.Ingest.CreateTask(r.Context(), req)
			writeIngestResponse(w, result, err)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	id := parts[0]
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
	case sub == "commit" && r.Method == http.MethodPost:
		var req cognitive.CommitRequest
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
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, value)
}
