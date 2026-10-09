package cognitive

import (
	"context"
	"fmt"
	"time"
)

const defaultTimelineLimit = 50

var supportedTimelineEventTypes = map[string]struct{}{
	"":                 {},
	"all":              {},
	"property_changed": {},
	"relation_added":   {},
	"relation_removed": {},
	"asset_changed":    {},
}

type InstanceTimelineRequest struct {
	InstanceID    string
	EntityTypeKey string
	Limit         int
	Cursor        string
	EventType     string
}

type InstanceTimelineResponse struct {
	InstanceID    string                  `json:"instance_id"`
	EntityTypeKey string                  `json:"entity_type_key"`
	Events        []InstanceTimelineEvent `json:"events"`
	NextCursor    *string                 `json:"next_cursor"`
	Total         int                     `json:"total"`
}

type InstanceTimelineEvent struct {
	ID               string                `json:"id"`
	Type             string                `json:"type"`
	OccurredAt       string                `json:"occurred_at"`
	Source           string                `json:"source,omitempty"`
	Title            string                `json:"title,omitempty"`
	PropertyKey      string                `json:"property_key,omitempty"`
	PreviousValue    any                   `json:"previous_value,omitempty"`
	CurrentValue     any                   `json:"current_value,omitempty"`
	RelationKey      string                `json:"relation_key,omitempty"`
	TargetInstanceID string                `json:"target_instance_id,omitempty"`
	TargetLabel      string                `json:"target_label,omitempty"`
	AssetID          string                `json:"asset_id,omitempty"`
	FileName         string                `json:"file_name,omitempty"`
	Status           string                `json:"status,omitempty"`
	EvidenceRefs     []TimelineEvidenceRef `json:"evidence_refs,omitempty"`
}

type TimelineEvidenceRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type TimelineEventQuery struct {
	InstanceID    string
	EntityTypeKey string
	Limit         int
	Cursor        string
	EventType     string
}

type TimelineEventRecord struct {
	ID               string
	Type             string
	OccurredAt       time.Time
	Source           string
	Title            string
	PropertyKey      string
	PreviousValue    any
	CurrentValue     any
	RelationKey      string
	TargetInstanceID string
	TargetLabel      string
	AssetID          string
	FileName         string
	Status           string
	EvidenceRefs     []TimelineEvidenceRef
	NextCursor       string
}

type TimelineEventStore interface {
	QueryTimelineEvents(ctx context.Context, query TimelineEventQuery) ([]TimelineEventRecord, int, error)
}

type InstanceTimelineService struct {
	store TimelineEventStore
}

func NewInstanceTimelineService(store TimelineEventStore) *InstanceTimelineService {
	return &InstanceTimelineService{store: store}
}

func (s *InstanceTimelineService) GetTimeline(ctx context.Context, req InstanceTimelineRequest) (*InstanceTimelineResponse, error) {
	if req.InstanceID == "" {
		return nil, fmt.Errorf("instance timeline: instance_id is required")
	}
	if req.EntityTypeKey == "" {
		return nil, fmt.Errorf("instance timeline: entity_type_key is required")
	}
	if _, ok := supportedTimelineEventTypes[req.EventType]; !ok {
		return nil, fmt.Errorf("instance timeline: unsupported event_type %q", req.EventType)
	}
	if req.Limit <= 0 {
		req.Limit = defaultTimelineLimit
	}
	if s.store == nil {
		return nil, fmt.Errorf("instance timeline: event store not configured")
	}

	records, total, err := s.store.QueryTimelineEvents(ctx, TimelineEventQuery{
		InstanceID:    req.InstanceID,
		EntityTypeKey: req.EntityTypeKey,
		Limit:         req.Limit,
		Cursor:        req.Cursor,
		EventType:     req.EventType,
	})
	if err != nil {
		return nil, err
	}

	resp := &InstanceTimelineResponse{
		InstanceID:    req.InstanceID,
		EntityTypeKey: req.EntityTypeKey,
		Events:        make([]InstanceTimelineEvent, 0, len(records)),
		Total:         total,
	}
	for _, record := range records {
		event := InstanceTimelineEvent{
			ID:               record.ID,
			Type:             record.Type,
			OccurredAt:       record.OccurredAt.UTC().Format(time.RFC3339),
			Source:           record.Source,
			Title:            record.Title,
			PropertyKey:      record.PropertyKey,
			PreviousValue:    record.PreviousValue,
			CurrentValue:     record.CurrentValue,
			RelationKey:      record.RelationKey,
			TargetInstanceID: record.TargetInstanceID,
			TargetLabel:      record.TargetLabel,
			AssetID:          record.AssetID,
			FileName:         record.FileName,
			Status:           record.Status,
			EvidenceRefs:     record.EvidenceRefs,
		}
		resp.Events = append(resp.Events, event)
		if record.NextCursor != "" {
			cursor := record.NextCursor
			resp.NextCursor = &cursor
		}
	}
	return resp, nil
}
