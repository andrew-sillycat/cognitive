package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dintal.io/harvest/foundry/instances"
)

type fakeTimelineStore struct {
	query  instances.TimelineEventQuery
	events []instances.TimelineEventRecord
	total  int
}

func (f *fakeTimelineStore) QueryTimelineEvents(ctx context.Context, query instances.TimelineEventQuery) ([]instances.TimelineEventRecord, int, error) {
	f.query = query
	return f.events, f.total, nil
}

func TestHandleInstanceGraphTimelineReturnsTimelineJSON(t *testing.T) {
	store := &fakeTimelineStore{
		events: []instances.TimelineEventRecord{{
			ID:               "evt-001",
			Type:             "relation_added",
			OccurredAt:       time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC),
			Source:           "督查编码系统",
			Title:            "新增关系",
			RelationKey:      "depends_on",
			TargetInstanceID: "task-002",
			TargetLabel:      "任务二",
		}},
		total: 1,
	}
	handler := NewHandler(Deps{InstanceTimeline: instances.NewInstanceTimelineService(store)})
	req := httptest.NewRequest(http.MethodGet, "/api/cognitive/instance-graph/timeline?instance_id=task-001&entity_type_key=Task&event_type=relation_added&limit=10&cursor=evt-002", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if store.query.InstanceID != "task-001" || store.query.EntityTypeKey != "Task" || store.query.EventType != "relation_added" || store.query.Limit != 10 || store.query.Cursor != "evt-002" {
		t.Fatalf("query = %#v", store.query)
	}
	var got instances.InstanceTimelineResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.InstanceID != "task-001" || got.EntityTypeKey != "Task" || got.Total != 1 {
		t.Fatalf("response = %#v", got)
	}
	if len(got.Events) != 1 || got.Events[0].RelationKey != "depends_on" || got.Events[0].TargetInstanceID != "task-002" {
		t.Fatalf("events = %#v", got.Events)
	}
}

func TestHandleInstanceGraphTimelineRequiresInstanceID(t *testing.T) {
	handler := NewHandler(Deps{InstanceTimeline: instances.NewInstanceTimelineService(&fakeTimelineStore{})})
	req := httptest.NewRequest(http.MethodGet, "/api/cognitive/instance-graph/timeline?entity_type_key=Task", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}
