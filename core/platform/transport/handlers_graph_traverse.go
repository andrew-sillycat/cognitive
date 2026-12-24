package transport

import (
	"encoding/json"
	"net/http"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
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

	scope, ok := s.sceneViewScope(w, r)
	if !ok {
		return
	}
	var body struct {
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

	result, err := s.deps.GraphTraverse.Traverse(r.Context(), body.Traversal, objectScope(scope).DataTenant)
	if err != nil {
		writeEWResponse(w, nil, err)
		return
	}
	writeEWResponse(w, result, nil)
}
