package trace

import (
	"testing"
	"time"

	"dintal.io/harvest/aip/intent/planner"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/runtime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestOntologyTracer(t *testing.T) {
	tracer := NewOntologyTracer()

	result := &runtime.EvolutionResult{
		Request: &runtime.EvolutionRequest{
			ID: "evo-001", EntityType: "VehicleRecall", Field: "affected_count",
			Reason:   "导师微调: 增加影响数量字段",
			Proposed: runtime.ProposedChange{Type: runtime.ChangeAddProperty, NewValue: schema.PropertyDef{Type: "integer"}},
		},
		Verdict: runtime.VerdictApproved,
	}
	tracer.RecordFromEvolution(result, "1.0", "1.1", "agent:导师")

	changes := tracer.List()
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(changes))
	}
	if changes[0].Field != "affected_count" {
		t.Errorf("expected field affected_count, got %s", changes[0].Field)
	}
	if changes[0].Actor != "agent:导师" {
		t.Errorf("expected actor agent:导师, got %s", changes[0].Actor)
	}

	byVer := tracer.ByVersion("1.1")
	if len(byVer) != 1 {
		t.Errorf("expected 1 change for v1.1, got %d", len(byVer))
	}
}

func TestQueryTracer(t *testing.T) {
	tracer := NewQueryTracer()

	tracer.Record(FullQueryTrace{
		ID: "q-001", Question: "宝马有哪些召回", Timestamp: time.Now(),
		Duration: 15 * time.Millisecond,
		Intent: IntentTrace{
			Entities:    []EntityHit{{Type: "VehicleRecall", Name: "召回", Confidence: 0.9}},
			Properties:  []string{"brand"},
			Operation:   "list",
			Method:      "rule_match",
			Confidence:  0.8,
			Constraints: map[string]any{"brand": "宝马"},
			Trace:       []string{"L1:rule_match", "entity:召回→VehicleRecall", "op:有哪些→list"},
			Duration:    5 * time.Millisecond,
		},
		Plan: PlanTrace{
			Steps: []PlanStepTrace{{
				ID: "s1", Storage: "registry", Operation: "get",
				EntityType: "VehicleRecall", Filters: map[string]any{"brand": "宝马"},
				OAGExpr: "Registry.Query(VehicleRecall, {brand=宝马}, fields=[*], limit=20)",
			}},
			Batches:  1,
			Storages: []string{"registry"},
		},
		Execution: []StepTrace{{
			StepID: "s1", Storage: "registry", Operation: "get",
			Duration: 8 * time.Millisecond, ResultCount: 3, FilteredCount: 1,
		}},
		Results: []ResultTrace{{
			EntityID: "abc123", EntityType: "VehicleRecall",
			Properties: map[string]any{"brand": "宝马", "model": "X3"},
			Quality:    "verified",
			Provenance: &provenance.Provenance{ID: 1, EntityID: "abc123", Origin: provenance.Origin{SourceID: "samr-recall-main"}},
			Mutations:  []*provenance.Mutation{{MutationType: "manual_review", Actor: "user:reviewer-001"}},
		}},
		Stats: QueryStats{
			TotalDuration: 15 * time.Millisecond, IntentDuration: 5 * time.Millisecond,
			ExecDuration: 8 * time.Millisecond, TotalEntities: 4, FilteredEntities: 1, ReturnedEntities: 3,
			PropertyCoverage: 0.67, QualityDist: map[string]int{"verified": 2, "unverified": 1},
		},
	})

	last := tracer.Last()
	if last == nil {
		t.Fatal("expected last trace")
	}
	if last.Intent.Entities[0].Type != "VehicleRecall" {
		t.Errorf("expected VehicleRecall, got %s", last.Intent.Entities[0].Type)
	}
	if len(last.Results) != 1 {
		t.Errorf("expected 1 result, got %d", len(last.Results))
	}
	if last.Results[0].Provenance.Origin.SourceID != "samr-recall-main" {
		t.Error("provenance source mismatch")
	}
	if last.Stats.ReturnedEntities != 3 {
		t.Errorf("expected 3 returned, got %d", last.Stats.ReturnedEntities)
	}

	got := tracer.Get("q-001")
	if got == nil || got.Question != "宝马有哪些召回" {
		t.Error("Get by ID failed")
	}
}

func TestFormatOAG(t *testing.T) {
	tests := []struct {
		step planner.QueryStep
		want string
	}{
		{
			step: planner.QueryStep{Storage: "registry", Operation: "get", EntityType: "VehicleRecall", Filters: map[string]any{"brand": "宝马"}, Limit: 20},
			want: "Registry.Query(VehicleRecall, {brand=宝马}, fields=[*], limit=20)",
		},
		{
			step: planner.QueryStep{Storage: "graphstore", Operation: "traverse", EntityType: "VehicleTrim", EntityID: "trim-001", Relation: "has_recall", Direction: "outgoing", Depth: 1},
			want: "Graph.Traverse(VehicleTrim, id=trim-001, rel=has_recall, dir=outgoing, depth=1)",
		},
		{
			step: planner.QueryStep{Storage: "ragflow", Operation: "semantic_search", QueryText: "宝马召回", TopK: 5},
			want: "RAG.Search(\"宝马召回\", topK=5)",
		},
	}
	for _, tt := range tests {
		got := FormatOAG(tt.step)
		if got != tt.want {
			t.Errorf("FormatOAG() = %q, want %q", got, tt.want)
		}
	}
}
