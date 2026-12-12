package transport

import (
	"net/http"
	"strconv"

	instances "dintal.io/harvest/foundry/instances"
)

func (s *server) handleInstanceGraphTimeline(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.InstanceTimeline == nil {
		http.Error(w, "instance timeline service not configured", http.StatusNotImplemented)
		return
	}

	q := r.URL.Query()
	if q.Get("instance_id") == "" {
		http.Error(w, "instance_id is required", http.StatusBadRequest)
		return
	}
	if q.Get("entity_type_key") == "" {
		http.Error(w, "entity_type_key is required", http.StatusBadRequest)
		return
	}
	if eventType := q.Get("event_type"); eventType != "" && eventType != "all" && eventType != "property_changed" && eventType != "relation_added" && eventType != "relation_removed" && eventType != "asset_changed" {
		http.Error(w, "unsupported event_type", http.StatusBadRequest)
		return
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	result, err := s.deps.InstanceTimeline.GetTimeline(r.Context(), instances.InstanceTimelineRequest{
		InstanceID:    q.Get("instance_id"),
		EntityTypeKey: q.Get("entity_type_key"),
		Limit:         limit,
		Cursor:        q.Get("cursor"),
		EventType:     q.Get("event_type"),
	})
	writeEWResponse(w, result, err)
}
