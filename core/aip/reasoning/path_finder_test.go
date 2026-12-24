package reasoning

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestPathFinderDucha(t *testing.T) {
	model := &schema.OntologyModel{
		Relations: []schema.RelationDef{
			{Type: "contains", SourceEntity: "SpecialItem", TargetEntity: "Task"},
			{Type: "assigned_to", SourceEntity: "Task", TargetEntity: "UnitHolder"},
			{Type: "receives", SourceEntity: "Task", TargetEntity: "Feedback"},
			{Type: "checked_by", SourceEntity: "Feedback", TargetEntity: "CheckRecord"},
			{Type: "reminded_by", SourceEntity: "Task", TargetEntity: "Reminder"},
			{Type: "instructed_by", SourceEntity: "Task", TargetEntity: "Instruction"},
		},
	}
	pf := NewPathFinder(model)

	// UnitHolder → Feedback（需要经过 Task）
	path := pf.FindPath("UnitHolder", "Feedback", 4)
	if path == nil {
		t.Fatal("expected path UnitHolder→Feedback, got nil")
	}
	if len(path) != 2 {
		t.Fatalf("expected 2 hops, got %d: %+v", len(path), path)
	}
	// hop 1: UnitHolder ←[assigned_to]← Task (反向)
	if path[0].EntityType != "Task" || path[0].Direction != "in" || path[0].RelationType != "assigned_to" {
		t.Fatalf("hop 1 wrong: %+v", path[0])
	}
	// hop 2: Task →[receives]→ Feedback
	if path[1].EntityType != "Feedback" || path[1].Direction != "out" || path[1].RelationType != "receives" {
		t.Fatalf("hop 2 wrong: %+v", path[1])
	}

	// UnitHolder → CheckRecord（需要 Task → Feedback → CheckRecord）
	path2 := pf.FindPath("UnitHolder", "CheckRecord", 4)
	if path2 == nil {
		t.Fatal("expected path UnitHolder→CheckRecord, got nil")
	}
	if len(path2) != 3 {
		t.Fatalf("expected 3 hops, got %d: %+v", len(path2), path2)
	}

	// Task → Feedback（直连，1 跳）
	path3 := pf.FindPath("Task", "Feedback", 4)
	if path3 == nil || len(path3) != 1 {
		t.Fatalf("expected 1 hop Task→Feedback, got %+v", path3)
	}

	// CompleteTargetObjects
	objects := pf.CompleteTargetObjects("UnitHolder", "UH006", "Feedback")
	if objects == nil {
		t.Fatal("CompleteTargetObjects returned nil")
	}
	if len(objects) != 3 {
		t.Fatalf("expected 3 objects [UnitHolder, Task, Feedback], got %d: %+v", len(objects), objects)
	}
	if objects[0].EntityType != "UnitHolder" || objects[0].ObjectID != "UH006" {
		t.Fatalf("first object wrong: %+v", objects[0])
	}
	if objects[1].EntityType != "Task" {
		t.Fatalf("middle object wrong: %+v", objects[1])
	}
	if objects[2].EntityType != "Feedback" {
		t.Fatalf("last object wrong: %+v", objects[2])
	}
}
