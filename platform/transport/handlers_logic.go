package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	aiplogic "dintal.io/harvest/aip/logic"
)

// GET /api/cognitive/logic
func (s *server) handleLogicList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.LogicList == nil {
		http.Error(w, "logic list service not configured", http.StatusServiceUnavailable)
		return
	}

	q := r.URL.Query()
	params := aiplogic.LogicListParams{
		Keyword:  q.Get("keyword"),
		Status:   q.Get("status"),
		Strength: q.Get("strength"),
		Supply:   q.Get("supply"),
		Gap:      q.Get("gap"),
	}

	result, err := s.deps.LogicList.ListLogics(r.Context(), params)
	if err == nil && result != nil {
		result.Items = slicePage(result.Items, parsePage(r))
	}
	writeCognitiveResponse(w, result, err)
}

// /api/cognitive/logic/{id}        GET  → 详情(含 provenance)
// /api/cognitive/logic/{id}/dry-run POST → 模拟执行
// 两者共用 /api/cognitive/logic/ 前缀,按 method + 后缀分流。
func (s *server) handleLogicDryRun(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/logic/")
	if strings.HasSuffix(rest, "/dry-run") {
		s.handleLogicDryRunExec(w, r, strings.TrimSuffix(rest, "/dry-run"))
		return
	}
	// 无 /dry-run 后缀 → 详情(仅 GET)
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.LogicList == nil {
		http.Error(w, "logic list service not configured", http.StatusServiceUnavailable)
		return
	}
	if rest == "" {
		http.Error(w, "logic id required in path", http.StatusBadRequest)
		return
	}
	result, err := s.deps.LogicList.GetLogicDetail(r.Context(), rest)
	writeAIWorkbenchResponse(w, result, err) // "not found"→404,其余→500
}

// POST /api/cognitive/logic/{id}/dry-run
func (s *server) handleLogicDryRunExec(w http.ResponseWriter, r *http.Request, logicID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.LogicDryRun == nil {
		http.Error(w, "logic dry-run service not configured", http.StatusServiceUnavailable)
		return
	}
	if logicID == "" {
		http.Error(w, "logic id required in path", http.StatusBadRequest)
		return
	}

	var req aiplogic.DryRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	req.LogicID = logicID

	result, err := s.deps.LogicDryRun.Run(r.Context(), req)
	var inputErr *aiplogic.DryRunInputError
	if errors.As(err, &inputErr) {
		http.Error(w, inputErr.Error(), http.StatusBadRequest)
		return
	}
	writeCognitiveResponse(w, result, err)
}
