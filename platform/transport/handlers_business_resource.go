package transport

import (
	"net/http"

	"dintal.io/harvest/foundry/catalog"
)

func (s *server) handleBusinessResources(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.BusinessResource == nil {
		http.Error(w, "business resource service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.BusinessResource.List(r.Context(), catalog.BusinessResourceListRequest{
		Type: r.URL.Query().Get("type"), Status: r.URL.Query().Get("status"), Query: r.URL.Query().Get("q"),
	})
	writeEWResponse(w, result, err)
}

func (s *server) handleBusinessResourcesSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.BusinessResource == nil {
		http.Error(w, "business resource service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.BusinessResource.Summary(r.Context())
	writeEWResponse(w, result, err)
}
