package transport

import (
	capruntime "dintal.io/harvest/aip/capability"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// 能力运行时 — 执行能力 + 查溯源（T-020 Phase 2）。
// 路由前缀 /api/capabilities/。
//   POST /api/capabilities/{id}/execute
//   GET  /api/capabilities/{id}/executions/{eid}/trace

// handleCapabilityRuntime 按路径后缀分发 execute / trace。
func (s *server) handleCapabilityRuntime(w http.ResponseWriter, r *http.Request) {
	if s.deps.CapRuntime == nil {
		http.Error(w, "capability runtime not configured", http.StatusNotImplemented)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/capabilities/")
	parts := strings.Split(rest, "/")
	// {id}/execute → [id, execute]
	// {id}/executions/{eid}/trace → [id, executions, eid, trace]
	switch {
	case len(parts) == 2 && parts[1] == "execute":
		s.handleCapabilityExecute(w, r)
	case len(parts) == 4 && parts[1] == "executions" && parts[3] == "trace":
		s.handleCapabilityTrace(w, r, parts[2])
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}

// handleCapabilityExecute POST /api/capabilities/{id}/execute
// 执行一次能力：路由 → 规则 → 动作 → 返回完整执行结果（含 rule_traces + action_logs）。
func (s *server) handleCapabilityExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req capruntime.CapabilityExecuteRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.deps.CapRuntime.Execute(r.Context(), req)
	writeCognitiveResponse(w, result, err)
}

// handleCapabilityTrace GET /api/capabilities/{id}/executions/{eid}/trace
// 按 run id 聚合溯源链（rule_traces + action_logs）。
func (s *server) handleCapabilityTrace(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	result, err := s.deps.CapRuntime.Trace(r.Context(), runID)
	writeMappingResponse(w, result, err) // not found → 404
}
