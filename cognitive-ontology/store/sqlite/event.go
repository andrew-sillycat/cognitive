package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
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

type TimelineEvidenceRef struct {
	ID   string
	Name string
	Type string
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
	return scanBusinessEvents(rows)
}

// QueryTimelineEvents 镜像 mysql 版。
//
// 与 mysql 版的关键差异：WHERE 子句里的 JSON_CONTAINS(related_entities, JSON_OBJECT(...))
// 在 SQLite 没有等价聚合函数，改用 json_each + json_extract + EXISTS 子查询在 SQL 层判定
// related_entities 数组中是否存在匹配 4 种键组合之一的元素。
//
// 这样做（而非拉全量到应用层 businessEventMatchesInstance 过滤）是为了让 total(COUNT)
// 与游标分页(id < cursor) 都在 DB 层精确工作，行为与 mysql 版逐字对齐。
// modernc.org/sqlite v1.34.5 默认编译带 json1（json_each / json_extract 可用）。
//
// CAST(json_extract(...) AS TEXT) 把 id 字段（可能是字符串或数字）统一成文本，
// 与字符串查询参数比较，兼容 MySQL JSON_CONTAINS 的类型宽松比较语义。
func (s *EventStore) QueryTimelineEvents(ctx context.Context, query TimelineEventQuery) ([]TimelineEventRecord, int, error) {
	if query.Limit <= 0 {
		query.Limit = 50
	}

	where := `WHERE EXISTS (
  SELECT 1 FROM json_each(related_entities) je
  WHERE (CAST(json_extract(je.value,'$.id') AS TEXT)=? AND CAST(json_extract(je.value,'$.entity_type') AS TEXT)=?)
     OR (CAST(json_extract(je.value,'$.id') AS TEXT)=? AND CAST(json_extract(je.value,'$.entity_type_key') AS TEXT)=?)
     OR (CAST(json_extract(je.value,'$.instance_id') AS TEXT)=? AND CAST(json_extract(je.value,'$.entity_type') AS TEXT)=?)
     OR (CAST(json_extract(je.value,'$.instance_id') AS TEXT)=? AND CAST(json_extract(je.value,'$.entity_type_key') AS TEXT)=?)
)`
	args := []any{query.InstanceID, query.EntityTypeKey, query.InstanceID, query.EntityTypeKey, query.InstanceID, query.EntityTypeKey, query.InstanceID, query.EntityTypeKey}
	if query.EventType != "" && query.EventType != "all" {
		where += " AND event_type=?"
		args = append(args, query.EventType)
	}
	if cursorID, err := strconv.ParseInt(query.Cursor, 10, 64); err == nil && cursorID > 0 {
		where += " AND id<?"
		args = append(args, cursorID)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM business_event "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectArgs := append([]any{}, args...)
	selectArgs = append(selectArgs, query.Limit+1)
	rows, err := s.db.QueryContext(ctx,
		"SELECT id,event_type,occurred_at,detected_at,source_mode,confidence,properties,related_entities,provenance_id FROM business_event "+where+" ORDER BY occurred_at DESC, id DESC LIMIT ?",
		selectArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	events, err := scanBusinessEvents(rows)
	if err != nil {
		return nil, 0, err
	}
	hasNext := len(events) > query.Limit
	if hasNext {
		events = events[:query.Limit]
	}
	records := make([]TimelineEventRecord, 0, len(events))
	for _, event := range events {
		records = append(records, businessEventToTimelineRecord(event))
	}
	if hasNext && len(records) > 0 {
		records[len(records)-1].NextCursor = strconv.FormatInt(events[len(events)-1].ID, 10)
	}
	return records, total, nil
}

func scanBusinessEvents(rows *sql.Rows) ([]*BusinessEvent, error) {
	var result []*BusinessEvent
	for rows.Next() {
		var e BusinessEvent
		var propsJSON, relJSON []byte
		var provID sql.NullInt64
		if err := rows.Scan(&e.ID, &e.EventType, &e.OccurredAt, &e.DetectedAt, &e.SourceMode, &e.Confidence, &propsJSON, &relJSON, &provID); err != nil {
			return nil, err
		}
		json.Unmarshal(propsJSON, &e.Properties)
		json.Unmarshal(relJSON, &e.RelatedEntities)
		if provID.Valid {
			e.ProvenanceID = &provID.Int64
		}
		result = append(result, &e)
	}
	return result, rows.Err()
}

func businessEventMatchesInstance(event *BusinessEvent, instanceID, entityTypeKey string) bool {
	for _, related := range event.RelatedEntities {
		id := stringFromAny(firstMapValue(related, "id", "instance_id", "entity_id"))
		entityType := stringFromAny(firstMapValue(related, "entity_type", "entity_type_key"))
		if id == instanceID && entityType == entityTypeKey {
			return true
		}
	}
	return false
}

func businessEventToTimelineRecord(event *BusinessEvent) TimelineEventRecord {
	props := event.Properties
	return TimelineEventRecord{
		ID:               firstNonEmptyString(stringFromAny(props["id"]), fmt.Sprintf("evt-%d", event.ID)),
		Type:             event.EventType,
		OccurredAt:       event.OccurredAt,
		Source:           stringFromAny(firstMapValue(props, "source", "source_name")),
		Title:            stringFromAny(props["title"]),
		PropertyKey:      stringFromAny(props["property_key"]),
		PreviousValue:    firstMapValue(props, "previous_value", "old_value"),
		CurrentValue:     firstMapValue(props, "current_value", "new_value"),
		RelationKey:      stringFromAny(firstMapValue(props, "relation_key", "relation_type")),
		TargetInstanceID: stringFromAny(firstMapValue(props, "target_instance_id", "target_entity_id")),
		TargetLabel:      stringFromAny(firstMapValue(props, "target_label", "target_name")),
		AssetID:          stringFromAny(firstMapValue(props, "asset_id", "file_id")),
		FileName:         stringFromAny(firstMapValue(props, "file_name", "asset_name")),
		Status:           stringFromAny(props["status"]),
		EvidenceRefs:     timelineEvidenceRefsFromAny(props["evidence_refs"]),
	}
}

func timelineEvidenceRefsFromAny(value any) []TimelineEvidenceRef {
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	refs := make([]TimelineEvidenceRef, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		refs = append(refs, TimelineEvidenceRef{
			ID:   stringFromAny(m["id"]),
			Name: stringFromAny(m["name"]),
			Type: stringFromAny(m["type"]),
		})
	}
	return refs
}

func firstMapValue(m map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := m[key]; ok {
			return value
		}
	}
	return nil
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func stringFromAny(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", v)
	}
}
