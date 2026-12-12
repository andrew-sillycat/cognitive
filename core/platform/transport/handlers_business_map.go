package transport

import (
	"net/http"

	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/groups"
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
		gs, selected, ok := s.filterGroupRefs(w, r)
		if !ok {
			return
		}
		filtered := list.Items[:0]
		version := ""
		if s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
			version = s.deps.Snapshot.CurrentModel().Version
		}
		for _, entity := range list.Items {
			if groups.Matches(gs, selected, groups.AssetRef{Kind: "object_type", ID: entity.Name, Version: version}) {
				filtered = append(filtered, entity)
			}
		}
		list.Items = filtered
		list.Total = len(filtered)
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
		ObjectType: r.URL.Query().Get("object_type"),
		Keyword:    r.URL.Query().Get("keyword"),
		Status:     r.URL.Query().Get("status"),
	})
	if err == nil && list != nil {
		list.Items = slicePage(list.Items, parsePage(r))
	}
	writeCognitiveResponse(w, list, err)
}
