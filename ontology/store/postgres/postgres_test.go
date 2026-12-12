package postgres

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestRelationConfidence(t *testing.T) {
	cases := []struct {
		name string
		in   sql.NullFloat64
		want float64
	}{
		{"null 归一为 1.0", sql.NullFloat64{Valid: false}, 1.0},
		{"有效值保留", sql.NullFloat64{Float64: 0.83, Valid: true}, 0.83},
		{"零值有效保留", sql.NullFloat64{Float64: 0, Valid: true}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := relationConfidence(c.in); got != c.want {
				t.Errorf("relationConfidence(%+v) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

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

func TestPostgresMigrationsContainZeroMySQLisms(t *testing.T) {
	forbidden := []string{
		"AUTO_INCREMENT",
		"ENGINE=InnoDB",
		"ON UPDATE CURRENT_TIMESTAMP",
		"ON DUPLICATE KEY",
		"INSERT IGNORE",
		"JSON_CONTAINS",
		"JSON_ARRAY()",
		"JSON_OBJECT()",
		"`",
		" ENUM(",
	}
	all := append(append([]string{}, migrations...), alterMigrations...)
	for i, stmt := range all {
		upper := strings.ToUpper(stmt)
		for _, bad := range forbidden {
			if strings.Contains(upper, strings.ToUpper(bad)) {
				t.Fatalf("statement #%d contains MySQL-specific syntax %q:\n%s", i, bad, stmt)
			}
		}
	}
}

func TestBuildInstanceDSN_PostgresURL(t *testing.T) {
	got, err := BuildInstanceDSN("postgres://admin:secret@127.0.0.1:5432/postgres?sslmode=disable", "harvest", "pw", "credit_dd")
	if err != nil {
		t.Fatalf("BuildInstanceDSN: %v", err)
	}
	want := "postgres://harvest:pw@127.0.0.1:5432/credit_dd?sslmode=disable"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
