package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/ontology/schema"
)

// handleOrchestrations 统一分发 /api/cognitive/orchestrations[/...]。
//
// 读：列表 / stats / {id} / {id}/export
// 写：import / drafts/{id}(PUT) / drafts/{id}/publish / {id}/run / runs/{runId}[/halt]
func (s *server) handleOrchestrations(w http.ResponseWriter, r *http.Request) {
	if s.deps.Orchestration == nil {
		http.Error(w, "orchestration service not configured", http.StatusNotImplemented)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/orchestrations")
	rest = strings.Trim(rest, "/")
	parts := strings.Split(rest, "/")

	// /orchestrations
	if rest == "" {
		switch r.Method {
		case http.MethodGet:
			result, err := s.deps.Orchestration.List(r.Context())
			writeOrchResponse(w, result, err)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	switch parts[0] {
	case "stats":
		result, err := s.deps.Orchestration.Stats(r.Context())
		writeOrchResponse(w, result, err)

	case "import":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		d, err := s.deps.Orchestration.ImportYAML(r.Context(), string(body), "FDE")
		writeOrchResponse(w, d, err)

	case "drafts":
		s.handleOrchestrationDrafts(w, r, parts[1:])

	case "runs":
		s.handleOrchestrationRuns(w, r, parts[1:])

	default:
		// {id} / {id}/export / {id}/run
		id := parts[0]
		sub := ""
		if len(parts) > 1 {
			sub = parts[1]
		}
		switch {
		case sub == "" && r.Method == http.MethodGet:
			result, err := s.deps.Orchestration.Detail(r.Context(), id)
			writeOrchResponse(w, result, err)
		case sub == "export" && r.Method == http.MethodGet:
			yamlText, err := s.deps.Orchestration.ExportYAML(r.Context(), id)
			if err != nil {
				writeOrchResponse(w, nil, err)
				return
			}
			w.Header().Set("Content-Type", "application/x-yaml; charset=utf-8")
			w.Write([]byte(yamlText))
		case sub == "run" && r.Method == http.MethodPost:
			var req struct {
				Input map[string]any `json:"input"`
			}
			json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
			run, err := s.deps.Orchestration.RunAll(r.Context(), id, req.Input)
			writeOrchResponse(w, run, err)
		case sub == "blocks" && len(parts) >= 4 && parts[3] == "skill" && r.Method == http.MethodGet:
			// GET /orchestrations/{id}/blocks/{block}/skill — dsl2skill 预览（渲给 LLM 的 markdown）
			md, err := s.deps.Orchestration.PreviewBlockSkill(r.Context(), id, parts[2])
			if err != nil {
				writeOrchResponse(w, nil, err)
				return
			}
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
			w.Write([]byte(md))
		default:
			http.NotFound(w, r)
		}
	}
}

func (s *server) handleOrchestrationDrafts(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 {
		http.NotFound(w, r)
		return
	}
	id := parts[0]
	sub := ""
	if len(parts) > 1 {
		sub = parts[1]
	}
	switch {
	case sub == "" && r.Method == http.MethodPut:
		var spec schema.OrchestrationDef
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&spec); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		d, err := s.deps.Orchestration.UpdateDraft(r.Context(), id, spec, "FDE")
		writeOrchResponse(w, d, err)
	case sub == "publish" && r.Method == http.MethodPost:
		approvalID, err := s.deps.Orchestration.Publish(r.Context(), id)
		writeOrchResponse(w, map[string]string{"approval_id": approvalID}, err)
	default:
		http.NotFound(w, r)
	}
}

func (s *server) handleOrchestrationRuns(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 {
		http.NotFound(w, r)
		return
	}
	runID := parts[0]
	sub := ""
	if len(parts) > 1 {
		sub = parts[1]
	}
	switch {
	case sub == "" && r.Method == http.MethodGet:
		run, err := s.deps.Orchestration.GetRun(r.Context(), runID)
		writeOrchResponse(w, run, err)
	case sub == "halt" && r.Method == http.MethodPost:
		run, err := s.deps.Orchestration.Halt(r.Context(), runID)
		writeOrchResponse(w, run, err)
	default:
		http.NotFound(w, r)
	}
}

// writeOrchResponse 统一响应；"not found" → 404，其余错误 → 500。
func writeOrchResponse(w http.ResponseWriter, value any, err error) {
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
