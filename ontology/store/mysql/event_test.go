package mysql

import (
	"testing"
	"time"
)

func TestBusinessEventToTimelineRecordProjectsSupportedEventFields(t *testing.T) {
	event := &BusinessEvent{
		ID:         7,
		EventType:  "asset_changed",
		OccurredAt: time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC),
		Properties: map[string]any{
			"id":        "evt-asset-001",
			"source":    "督查编码系统",
			"title":     "材料更新",
			"asset_id":  "file-001",
			"file_name": "反馈材料.pdf",
			"status":    "uploaded",
			"evidence_refs": []any{
				map[string]any{"id": "file-001", "name": "反馈材料.pdf", "type": "asset"},
			},
		},
	}

	got := businessEventToTimelineRecord(event)

	if got.ID != "evt-asset-001" || got.Type != "asset_changed" || got.Source != "督查编码系统" {
		t.Fatalf("record identity = %#v", got)
	}
	if got.AssetID != "file-001" || got.FileName != "反馈材料.pdf" || got.Status != "uploaded" {
		t.Fatalf("asset fields = %#v", got)
	}
	if len(got.EvidenceRefs) != 1 || got.EvidenceRefs[0].ID != "file-001" {
		t.Fatalf("evidence refs = %#v", got.EvidenceRefs)
	}
}

func TestBusinessEventMatchesTimelineInstanceByRelatedEntities(t *testing.T) {
	event := &BusinessEvent{
		RelatedEntities: []map[string]any{
			{"role": "subject", "entity_type": "Task", "id": "task-001"},
		},
	}

	if !businessEventMatchesInstance(event, "task-001", "Task") {
		t.Fatal("expected event to match timeline instance")
	}
	if businessEventMatchesInstance(event, "task-002", "Task") {
		t.Fatal("unexpected match for different instance")
	}
}
