package transport

import (
	capruntime "dintal.io/harvest/aip/capability"
	"encoding/json"
	"io"
	"net/http"
)

// handleCapabilityRoute POST /api/cognitive/capability/route
// 接收业务事件，路由到匹配的能力，返回上下文视图 + 可用动作。
func (s *server) handleCapabilityRoute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.CapEngine == nil {
		http.Error(w, "capability engine not configured", http.StatusNotImplemented)
		return
	}

	var event capruntime.CapabilityEvent
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&event); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	result, err := s.deps.CapEngine.RouteEvent(r.Context(), event)
	writeEWResponse(w, result, err)
}

// handleCapabilityAction POST /api/cognitive/capability/action
// 裁决一个动作请求（Action Gate）。
func (s *server) handleCapabilityAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.CapEngine == nil {
		http.Error(w, "capability engine not configured", http.StatusNotImplemented)
		return
	}

	var req capruntime.ActionRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	result, err := s.deps.CapEngine.EvaluateAction(r.Context(), req)
	writeEWResponse(w, result, err)
}
