package trace

import (
	"strings"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/runtime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestBuildCognitiveGraph_MetamodelOntologyQuestionClosure(t *testing.T) {
	model := testCognitiveModel()
	queryTracer := NewQueryTracer()
	ontologyTracer := NewOntologyTracer()
	now := time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)

	entity := &registry.Entity{
		ID:             "recall-001",
		EntityType:     "VehicleRecall",
		Props:          map[string]any{"brand": "宝马", "affected_count": 31524},
		LifecycleState: registry.LifecycleActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	prov := &provenance.Provenance{
		ID:       1,
		EntityID: "recall-001",
		Origin: provenance.Origin{
			SourceID:        "samr-recall-main",
			EvidenceLocator: "https://example.test/recall/001",
			CollectedAt:     now.Add(-2 * time.Hour),
		},
		Derivation: provenance.Derivation{Pipeline: "harvest-recall", Confidence: 0.95},
		CreatedAt:  now,
	}

	queryTracer.Record(FullQueryTrace{
		ID:        "qt-001",
		Question:  "宝马X3召回数量",
		Timestamp: now.Add(-30 * time.Minute),
		Intent: IntentTrace{
			Entities:   []EntityHit{{Type: "VehicleRecall", Name: "召回", Confidence: 0.9}},
			Properties: []string{"affected_count"},
			Operation:  "lookup",
			Method:     "rule_match",
		},
		Results: []ResultTrace{{
			EntityID:   entity.ID,
			EntityType: entity.EntityType,
			Properties: entity.Props,
			Quality:    string(entity.LifecycleState),
			Provenance: prov,
		}},
		Answer: AnswerTrace{Text: "宝马X3/X4召回影响数量：31524辆。", SourceRefs: []string{"https://example.test/recall/001"}, Confidence: 0.9},
		Stats:  QueryStats{ReturnedEntities: 1, TotalEntities: 1, QualityDist: map[string]int{"verified": 1}},
	})

	ontologyTracer.Record(OntologyChange{
		ID:          "evo-001",
		VersionFrom: "1.0",
		VersionTo:   "1.1",
		ChangeType:  runtime.ChangeAddProperty,
		EntityType:  "VehicleRecall",
		Field:       "affected_count",
		Actor:       "agent:导师",
		Reason:      "用户频繁查询召回影响数量，当前本体缺少该属性",
		AppliedAt:   now.Add(-1 * time.Hour),
	})

	graph := BuildCognitiveGraph(CognitiveGraphInput{
		Model:              model,
		Queries:            queryTracer.List(),
		Changes:            ontologyTracer.List(),
		Entities:           []*registry.Entity{entity},
		ProvenanceByEntity: map[string][]*provenance.Provenance{entity.ID: {prov}},
	})

	assertNode(t, graph, "meta:PropertyMetaSchema", "metamodel", "L0")
	assertNode(t, graph, "ontology:VehicleRecall", "ontology_type", "L1")
	assertNode(t, graph, "property:VehicleRecall.affected_count", "property", "L1")
	assertNode(t, graph, "question:qt-001", "question", "L2")
	assertNode(t, graph, "answer:qt-001", "answer", "L2")
	assertNode(t, graph, "evidence:recall-001:1", "evidence", "L2")

	assertEdge(t, graph, "property:VehicleRecall.affected_count", "meta:PropertyMetaSchema", "implements")
	assertEdge(t, graph, "ontology:VehicleRecall", "property:VehicleRecall.affected_count", "has_property")
	assertEdge(t, graph, "question:qt-001", "property:VehicleRecall.affected_count", "hit_by")
	assertEdge(t, graph, "question:qt-001", "answer:qt-001", "answered_by")
	assertEdge(t, graph, "answer:qt-001", "evidence:recall-001:1", "supported_by")
	assertEdge(t, graph, "property:VehicleRecall.affected_count", "version:1.1", "changed_in")

	if graph.Stats.CurrentVersion != "1.1" {
		t.Fatalf("expected current version 1.1, got %q", graph.Stats.CurrentVersion)
	}
	if graph.Stats.QueryCount != 1 {
		t.Fatalf("expected query count 1, got %d", graph.Stats.QueryCount)
	}
	if len(graph.Timeline) != 1 {
		t.Fatalf("expected one timeline event, got %d", len(graph.Timeline))
	}
	if !contains(graph.Timeline[0].AffectedNodeIDs, "property:VehicleRecall.affected_count") {
		t.Fatalf("expected timeline to affect affected_count, got %#v", graph.Timeline[0].AffectedNodeIDs)
	}
	if !contains(graph.Timeline[0].RelatedTraceIDs, "qt-001") {
		t.Fatalf("expected timeline to relate qt-001, got %#v", graph.Timeline[0].RelatedTraceIDs)
	}
}

func TestFilterCognitiveGraph_ByViewAndSince(t *testing.T) {
	graph := CognitiveGraph{
		Nodes: []GraphNode{
			{ID: "meta:PropertyMetaSchema", Kind: "metamodel", Layer: "L0"},
			{ID: "property:VehicleRecall.affected_count", Kind: "property", Layer: "L1"},
			{ID: "entity:recall-001", Kind: "entity", Layer: "L2"},
			{ID: "question:qt-001", Kind: "question", Layer: "L2"},
		},
		Edges: []GraphEdge{
			{From: "property:VehicleRecall.affected_count", To: "meta:PropertyMetaSchema", Kind: "implements"},
			{From: "property:VehicleRecall.affected_count", To: "entity:recall-001", Kind: "instantiated_by"},
			{From: "question:qt-001", To: "property:VehicleRecall.affected_count", Kind: "hit_by"},
		},
		Timeline: []TimelineEvent{
			{ID: "old", At: time.Now().Add(-48 * time.Hour), AffectedNodeIDs: []string{"property:VehicleRecall.affected_count"}},
			{ID: "new", At: time.Now().Add(-2 * time.Hour), AffectedNodeIDs: []string{"question:qt-001"}},
		},
	}

	meta := FilterCognitiveGraph(graph, "metamodel", "")
	assertNode(t, meta, "meta:PropertyMetaSchema", "metamodel", "L0")
	assertNode(t, meta, "property:VehicleRecall.affected_count", "property", "L1")
	assertNoNode(t, meta, "entity:recall-001")
	assertNoNode(t, meta, "question:qt-001")

	qa := FilterCognitiveGraph(graph, "qa", "")
	assertNode(t, qa, "question:qt-001", "question", "L2")
	assertNode(t, qa, "property:VehicleRecall.affected_count", "property", "L1")
	assertNoNode(t, qa, "entity:recall-001")

	recent := FilterCognitiveGraph(graph, "version", "24h")
	if len(recent.Timeline) != 1 || recent.Timeline[0].ID != "new" {
		t.Fatalf("expected only recent timeline event, got %#v", recent.Timeline)
	}
}

func testCognitiveModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0",
		Domain:  "auto_retail",
		EntityTypes: map[string]schema.EntityTypeDef{
			"VehicleRecall": {
				Description:    "召回公告",
				IdentityFields: []string{"recall_id"},
				Properties: map[string]schema.PropertyDef{
					"brand":          {Type: "string", Required: true, Description: "品牌"},
					"affected_count": {Type: "integer", Description: "影响数量"},
				},
			},
		},
		Relations: []schema.RelationDef{{Type: "has_recall", SourceEntity: "VehicleTrim", TargetEntity: "VehicleRecall", Alias: "召回"}},
	}
}

func assertNode(t *testing.T, graph CognitiveGraph, id, kind, layer string) {
	t.Helper()
	for _, node := range graph.Nodes {
		if node.ID == id {
			if node.Kind != kind || node.Layer != layer {
				t.Fatalf("node %s = kind %s layer %s, want kind %s layer %s", id, node.Kind, node.Layer, kind, layer)
			}
			return
		}
	}
	t.Fatalf("missing node %s; available: %s", id, nodeIDs(graph.Nodes))
}

func assertNoNode(t *testing.T, graph CognitiveGraph, id string) {
	t.Helper()
	for _, node := range graph.Nodes {
		if node.ID == id {
			t.Fatalf("unexpected node %s", id)
		}
	}
}

func assertEdge(t *testing.T, graph CognitiveGraph, from, to, kind string) {
	t.Helper()
	for _, edge := range graph.Edges {
		if edge.From == from && edge.To == to && edge.Kind == kind {
			return
		}
	}
	t.Fatalf("missing edge %s -[%s]-> %s", from, kind, to)
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func nodeIDs(nodes []GraphNode) string {
	ids := make([]string, 0, len(nodes))
	for _, node := range nodes {
		ids = append(ids, node.ID)
	}
	return strings.Join(ids, ", ")
}
