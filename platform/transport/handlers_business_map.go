package transport

import (
	"net/http"

	"dintal.io/harvest/foundry/businessmap"
)

// GET /api/cognitive/business-map/summary
func (s *server) handleBusinessMapSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.BusinessMap == nil {
		http.Error(w, "business map service not configured", http.StatusServiceUnavailable)
		return
	}
	summary, err := s.deps.BusinessMap.GetSummary(r.Context())
	writeCognitiveResponse(w, summary, err)
}

// GET /api/cognitive/business-map/entities?keyword=&domain=&status=&lifecycle=&capability=
func (s *server) handleBusinessMapEntities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.BusinessMap == nil {
		http.Error(w, "business map service not configured", http.StatusServiceUnavailable)
		return
	}
	list, err := s.deps.BusinessMap.ListEntities(r.Context(), businessmap.ListEntitiesParams{
		Keyword:    r.URL.Query().Get("keyword"),
		Domain:     r.URL.Query().Get("domain"),
		Status:     r.URL.Query().Get("status"),
		Lifecycle:  r.URL.Query().Get("lifecycle"),
		Capability: r.URL.Query().Get("capability"),
	})
	if err == nil && list != nil {
		list.Items = slicePage(list.Items, parsePage(r))
	}
	writeCognitiveResponse(w, list, err)
}

// GET /api/cognitive/business-map/relations?keyword=&mode=
func (s *server) handleBusinessMapRelations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.BusinessMap == nil {
		http.Error(w, "business map service not configured", http.StatusServiceUnavailable)
		return
	}
	list, err := s.deps.BusinessMap.ListRelations(r.Context(), businessmap.ListRelationsParams{
		Keyword: r.URL.Query().Get("keyword"),
		Mode:    r.URL.Query().Get("mode"),
	})
	if err == nil && list != nil {
		list.Items = slicePage(list.Items, parsePage(r))
	}
	writeCognitiveResponse(w, list, err)
}

// GET /api/cognitive/business-map/logics?keyword=&resolution=&supply=
func (s *server) handleBusinessMapLogics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.BusinessMap == nil {
		http.Error(w, "business map service not configured", http.StatusServiceUnavailable)
		return
	}
	list, err := s.deps.BusinessMap.ListLogics(r.Context(), businessmap.ListLogicsParams{
		Keyword:    r.URL.Query().Get("keyword"),
		Resolution: r.URL.Query().Get("resolution"),
		Supply:     r.URL.Query().Get("supply"),
	})
	if err == nil && list != nil {
		list.Items = slicePage(list.Items, parsePage(r))
	}
	writeCognitiveResponse(w, list, err)
}

// GET /api/cognitive/business-map/actions?keyword=&status=
func (s *server) handleBusinessMapActions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.BusinessMap == nil {
		http.Error(w, "business map service not configured", http.StatusServiceUnavailable)
		return
	}
	list, err := s.deps.BusinessMap.ListActions(r.Context(), businessmap.ListActionsParams{
		Keyword: r.URL.Query().Get("keyword"),
		Status:  r.URL.Query().Get("status"),
	})
	if err == nil && list != nil {
		list.Items = slicePage(list.Items, parsePage(r))
	}
	writeCognitiveResponse(w, list, err)
}
