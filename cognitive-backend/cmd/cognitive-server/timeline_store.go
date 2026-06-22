package main

import (
	"context"

	"dintal.io/harvest/cognitive"
	mysqlstore "dintal.io/ontology/store/mysql"
)

type ontologyTimelineStore struct {
	store *mysqlstore.EventStore
}

func (s ontologyTimelineStore) QueryTimelineEvents(ctx context.Context, query cognitive.TimelineEventQuery) ([]cognitive.TimelineEventRecord, int, error) {
	records, total, err := s.store.QueryTimelineEvents(ctx, mysqlstore.TimelineEventQuery{
		InstanceID:    query.InstanceID,
		EntityTypeKey: query.EntityTypeKey,
		Limit:         query.Limit,
		Cursor:        query.Cursor,
		EventType:     query.EventType,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]cognitive.TimelineEventRecord, 0, len(records))
	for _, record := range records {
		out = append(out, cognitive.TimelineEventRecord{
			ID:               record.ID,
			Type:             record.Type,
			OccurredAt:       record.OccurredAt,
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
			EvidenceRefs:     convertTimelineEvidenceRefs(record.EvidenceRefs),
			NextCursor:       record.NextCursor,
		})
	}
	return out, total, nil
}

func convertTimelineEvidenceRefs(refs []mysqlstore.TimelineEvidenceRef) []cognitive.TimelineEvidenceRef {
	if len(refs) == 0 {
		return nil
	}
	out := make([]cognitive.TimelineEvidenceRef, 0, len(refs))
	for _, ref := range refs {
		out = append(out, cognitive.TimelineEvidenceRef{ID: ref.ID, Name: ref.Name, Type: ref.Type})
	}
	return out
}
