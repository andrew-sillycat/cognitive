package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// BusinessEvent 业务事件
type BusinessEvent struct {
	ID              int64
	EventType       string
	OccurredAt      time.Time
	DetectedAt      time.Time
	SourceMode      string
	Confidence      float64
	Properties      map[string]any
	RelatedEntities []map[string]any
	ProvenanceID    *int64
}

type EventStore struct {
	db *sql.DB
}

func NewEventStore(db *sql.DB) *EventStore {
	return &EventStore{db: db}
}

func (s *EventStore) Record(ctx context.Context, e *BusinessEvent) error {
	propsJSON, _ := json.Marshal(e.Properties)
	relJSON, _ := json.Marshal(e.RelatedEntities)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO business_event (event_type,occurred_at,detected_at,source_mode,confidence,properties,related_entities,provenance_id) VALUES (?,?,?,?,?,?,?,?)`,
		e.EventType, e.OccurredAt, e.DetectedAt, e.SourceMode, e.Confidence, propsJSON, relJSON, e.ProvenanceID)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	e.ID = id
	return nil
}

func (s *EventStore) QueryByType(ctx context.Context, eventType string, limit int) ([]*BusinessEvent, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id,event_type,occurred_at,detected_at,source_mode,confidence,properties,related_entities,provenance_id FROM business_event WHERE event_type=? ORDER BY occurred_at DESC LIMIT ?",
		eventType, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*BusinessEvent
	for rows.Next() {
		var e BusinessEvent
		var propsJSON, relJSON []byte
		var provID sql.NullInt64
		rows.Scan(&e.ID, &e.EventType, &e.OccurredAt, &e.DetectedAt, &e.SourceMode, &e.Confidence, &propsJSON, &relJSON, &provID)
		json.Unmarshal(propsJSON, &e.Properties)
		json.Unmarshal(relJSON, &e.RelatedEntities)
		if provID.Valid {
			e.ProvenanceID = &provID.Int64
		}
		result = append(result, &e)
	}
	return result, nil
}
