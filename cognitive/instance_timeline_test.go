package cognitive

import (
	"context"
	"testing"
	"time"
)

type fakeTimelineStore struct {
	query  TimelineEventQuery
	events []TimelineEventRecord
	total  int
}

func (f *fakeTimelineStore) QueryTimelineEvents(ctx context.Context, query TimelineEventQuery) ([]TimelineEventRecord, int, error) {
	f.query = query
	return f.events, f.total, nil
}

func TestInstanceTimelineReturnsPropertyChangeEventsFromEventStore(t *testing.T) {
	occurredAt := time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC)
	store := &fakeTimelineStore{
		events: []TimelineEventRecord{{
			ID:            "evt-001",
			Type:          "property_changed",
			OccurredAt:    occurredAt,
			Source:        "督查编码系统",
			Title:         "状态变更",
			PropertyKey:   "status",
			PreviousValue: "处理中",
			CurrentValue:  "已完成",
			EvidenceRefs:  []TimelineEvidenceRef{{ID: "file-001", Name: "反馈材料.pdf", Type: "asset"}},
		}},
		total: 1,
	}
	service := NewInstanceTimelineService(store)

	got, err := service.GetTimeline(context.Background(), InstanceTimelineRequest{
		InstanceID:    "task-001",
		EntityTypeKey: "Task",
		EventType:     "property_changed",
	})
	if err != nil {
		t.Fatalf("GetTimeline() error = %v", err)
	}

	if store.query.InstanceID != "task-001" || store.query.EntityTypeKey != "Task" {
		t.Fatalf("query identity = (%q, %q)", store.query.InstanceID, store.query.EntityTypeKey)
	}
	if store.query.Limit != 50 {
		t.Fatalf("default limit = %d", store.query.Limit)
	}
	if store.query.EventType != "property_changed" {
		t.Fatalf("event_type = %q", store.query.EventType)
	}
	if got.InstanceID != "task-001" || got.EntityTypeKey != "Task" || got.Total != 1 {
		t.Fatalf("response identity/total = %#v", got)
	}
	if len(got.Events) != 1 {
		t.Fatalf("len(events) = %d", len(got.Events))
	}
	event := got.Events[0]
	if event.ID != "evt-001" || event.Type != "property_changed" || event.OccurredAt != "2026-06-15T10:00:00Z" {
		t.Fatalf("event identity = %#v", event)
	}
	if event.PropertyKey != "status" || event.PreviousValue != "处理中" || event.CurrentValue != "已完成" {
		t.Fatalf("property change = %#v", event)
	}
	if len(event.EvidenceRefs) != 1 || event.EvidenceRefs[0].ID != "file-001" {
		t.Fatalf("evidence_refs = %#v", event.EvidenceRefs)
	}
}

func TestInstanceTimelineReturnsEmptyEventsForEmptyStoreResult(t *testing.T) {
	store := &fakeTimelineStore{}
	service := NewInstanceTimelineService(store)

	got, err := service.GetTimeline(context.Background(), InstanceTimelineRequest{
		InstanceID:    "task-001",
		EntityTypeKey: "Task",
	})
	if err != nil {
		t.Fatalf("GetTimeline() error = %v", err)
	}
	if got.Events == nil {
		t.Fatal("events must be an empty array, not nil")
	}
	if len(got.Events) != 0 || got.Total != 0 {
		t.Fatalf("empty response = %#v", got)
	}
}

func TestInstanceTimelineRejectsUnsupportedEventType(t *testing.T) {
	service := NewInstanceTimelineService(&fakeTimelineStore{})

	_, err := service.GetTimeline(context.Background(), InstanceTimelineRequest{
		InstanceID:    "task-001",
		EntityTypeKey: "Task",
		EventType:     "created",
	})
	if err == nil {
		t.Fatal("expected unsupported event_type error")
	}
}
