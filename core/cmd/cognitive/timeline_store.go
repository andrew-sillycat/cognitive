package main

import (
	"context"

	aipask "dintal.io/harvest/aip/ask"
	instances "dintal.io/harvest/foundry/instances"
	pgstore "github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

type ontologyTimelineStore struct {
	store *pgstore.EventStore
}

func (s ontologyTimelineStore) QueryTimelineEvents(ctx context.Context, query instances.TimelineEventQuery) ([]instances.TimelineEventRecord, int, error) {
	records, total, err := s.store.QueryTimelineEvents(ctx, pgstore.TimelineEventQuery{
		InstanceID:    query.InstanceID,
		EntityTypeKey: query.EntityTypeKey,
		Limit:         query.Limit,
		Cursor:        query.Cursor,
		EventType:     query.EventType,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]instances.TimelineEventRecord, 0, len(records))
	for _, record := range records {
		out = append(out, instances.TimelineEventRecord{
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

func convertTimelineEvidenceRefs(refs []pgstore.TimelineEvidenceRef) []instances.TimelineEvidenceRef {
	if len(refs) == 0 {
		return nil
	}
	out := make([]instances.TimelineEvidenceRef, 0, len(refs))
	for _, ref := range refs {
		out = append(out, instances.TimelineEvidenceRef{ID: ref.ID, Name: ref.Name, Type: ref.Type})
	}
	return out
}

type supabaseQAIndexAdapter struct {
	store *pgstore.QAIndexStore
}

func (a *supabaseQAIndexAdapter) Insert(ctx context.Context, records []aipask.QAIndexRecord) error {
	rows := make([]pgstore.QAIndexRecord, 0, len(records))
	for _, r := range records {
		rows = append(rows, pgstore.QAIndexRecord{
			TraceID:    r.TraceID,
			TenantID:   r.TenantID,
			EntityType: r.EntityType,
			EntityID:   r.EntityID,
			Intent:     r.Intent,
			UserID:     r.UserID,
			OccurredAt: r.OccurredAt,
		})
	}
	return a.store.Insert(ctx, rows)
}
