package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/cognitive"
)

// 拟办状态迁移应用（架构 §16）。路由前缀 /api/cognitive/drafting/tasks。
//   POST   /tasks                  建 Task（纯 txt）
//   GET    /tasks/{id}             取 Task 全貌
//   POST   /tasks/{id}/route       生成审批链路，pending→processing
//   POST   /tasks/{id}/approve     当前审批人通过
//   POST   /tasks/{id}/return      退回（整体打回重办）
//   GET    /tasks/{id}/trace       基于 task 的溯源

func (s *server) handleDraftingTasks(w http.ResponseWriter, r *http.Request) {
	if s.deps.Drafting == nil {
		http.Error(w, "drafting service not configured", http.StatusServiceUnavailable)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/drafting/tasks")
	rest = strings.TrimPrefix(rest, "/")

	switch {
	case rest == "" && r.Method == http.MethodGet:
		tasks, err := s.deps.Drafting.ListTasks(r.Context())
		writeCognitiveResponse(w, tasks, err)
	case rest == "" && r.Method == http.MethodPost: // 建 Task
		var req cognitive.CreateTaskRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		task, err := s.deps.Drafting.CreateTask(r.Context(), req)
		writeCognitiveResponse(w, task, err)
	default:
		s.handleDraftingTaskSub(w, r, rest)
	}
}

// handleDraftingTaskSub 处理 /{id} 及 /{id}/{action}。
func (s *server) handleDraftingTaskSub(w http.ResponseWriter, r *http.Request, rest string) {
	parts := strings.Split(rest, "/")
	if parts[0] == "" {
		http.Error(w, "task id required", http.StatusBadRequest)
		return
	}
	taskID := parts[0]
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}

	switch action {
	case "": // GET /tasks/{id}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		task, err := s.deps.Drafting.GetTask(r.Context(), taskID)
		writeMappingResponse(w, task, err)
	case "trace":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		tr, err := s.deps.Drafting.Trace(r.Context(), taskID)
		writeMappingResponse(w, tr, err)
	case "cards":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		cards, err := s.deps.Drafting.Cards(r.Context(), taskID)
		writeMappingResponse(w, cards, err)
	case "route":
		s.draftingMutate(w, r, taskID, "route")
	case "approve":
		s.draftingMutate(w, r, taskID, "approve")
	case "return":
		s.draftingMutate(w, r, taskID, "return")
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}

// draftingActionBody approve/return 的请求体。
type draftingActionBody struct {
	PersonID string `json:"person_id"`
	Reason   string `json:"reason,omitempty"`
}

func (s *server) draftingMutate(w http.ResponseWriter, r *http.Request, taskID, op string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body draftingActionBody
	if op == "approve" || op == "return" {
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
	}
	var (
		task *cognitive.DraftingTask
		err  error
	)
	switch op {
	case "route":
		task, err = s.deps.Drafting.Route(r.Context(), taskID)
	case "approve":
		task, err = s.deps.Drafting.Approve(r.Context(), taskID, body.PersonID, body.Reason)
	case "return":
		task, err = s.deps.Drafting.Return(r.Context(), taskID, body.PersonID, body.Reason)
	}
	writeCognitiveResponse(w, task, err)
}
