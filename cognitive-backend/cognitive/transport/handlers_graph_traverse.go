package transport

import (
	"encoding/json"
	"net/http"

	"dintal.io/ontology/oag"
)

// handleGraphTraverse POST /api/cognitive/graph/traverse
func (s *server) handleGraphTraverse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.GraphTraverse == nil {
		http.Error(w, "graph traverse service not configured", http.StatusNotImplemented)
		return
	}

	var body struct {
		TenantID  string            `json:"tenant_id"`
		Traversal oag.TraversalPlan `json:"traversal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeEWResponse(w, nil, err)
		return
	}
	if len(body.Traversal.Seeds) == 0 && len(body.Traversal.Steps) == 0 {
		http.Error(w, `{"error":"traversal plan with seeds/steps is required"}`, http.StatusBadRequest)
		return
	}

	result, err := s.deps.GraphTraverse.Traverse(r.Context(), body.Traversal, body.TenantID)
	if err != nil {
		writeEWResponse(w, nil, err)
		return
	}
	writeEWResponse(w, result, nil)
}
