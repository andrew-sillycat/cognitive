package instances

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

func TestInstanceGraphReturnsRelationFiltersAndStableInstanceFields(t *testing.T) {
	model := newTestModel()
	oagClient := &fakeOAG{
		objectsByType: map[string][]oag.BusinessObjectView{
			"Brand": {
				{ObjectID: "brand-1", ObjectType: "Brand", PrimaryProps: map[string]any{"name": "DinTal"}, LifecycleState: registry.LifecycleActive},
			},
			"VehicleTrim": {
				{ObjectID: "trim-1", ObjectType: "VehicleTrim", PrimaryProps: map[string]any{"brand": "DinTal", "model": "X1"}, LifecycleState: registry.LifecycleActive},
			},
		},
		relations: []oag.BusinessRelationView{
			{RelationID: "rel-1", RelationType: "produces", FromObjectID: "brand-1", ToObjectID: "trim-1", LifecycleState: registry.LifecycleActive},
		},
	}
	service := NewInstanceGraphService(staticSnapshot{model: model}, oagClient, nil)

	graph, err := service.GetInstanceGraph(context.Background(), InstanceGraphRequest{Domain: "all", Depth: 1, Limit: 10})
	if err != nil {
		t.Fatalf("GetInstanceGraph() error = %v", err)
	}

	brandNode := findGraphNode(graph.Nodes, "I:brand-1")
	if brandNode == nil {
		t.Fatal("expected brand instance node")
	}
	if brandNode.InstanceID != "brand-1" || brandNode.EntityTypeKey != "Brand" {
		t.Fatalf("instance jump fields = (%q, %q)", brandNode.InstanceID, brandNode.EntityTypeKey)
	}
	data, err := json.Marshal(brandNode)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["health"]; ok || string(fields["quality"]) != `"active"` {
		t.Fatalf("instance must expose lifecycle state without a health score: %s", data)
	}
	if graph.Limit != 10 {
		t.Fatalf("limit = %d", graph.Limit)
	}
	if graph.Truncated {
		t.Fatal("expected graph not truncated")
	}
	if graph.HiddenNodesByType == nil {
		t.Fatal("expected hidden_nodes_by_type")
	}
	if filterCount(graph.RelationFilters, "all") != 1 || filterCount(graph.RelationFilters, "produces") != 1 {
		t.Fatalf("relation filters = %#v", graph.RelationFilters)
	}
	if relationLinkCount(graph.Links) != 1 {
		t.Fatalf("relation links = %#v", graph.Links)
	}
}

func TestInstanceGraphRelationFilterOnlyFiltersRelationLinks(t *testing.T) {
	model := newTestModel()
	oagClient := &fakeOAG{
		objectsByType: map[string][]oag.BusinessObjectView{
			"Brand": {
				{ObjectID: "brand-1", ObjectType: "Brand", PrimaryProps: map[string]any{"name": "DinTal"}, LifecycleState: registry.LifecycleActive},
			},
			"VehicleTrim": {
				{ObjectID: "trim-1", ObjectType: "VehicleTrim", PrimaryProps: map[string]any{"brand": "DinTal", "model": "X1"}, LifecycleState: registry.LifecycleActive},
			},
			"Dealer": {
				{ObjectID: "dealer-1", ObjectType: "Dealer", PrimaryProps: map[string]any{"code": "D001"}, LifecycleState: registry.LifecycleActive},
			},
		},
		relations: []oag.BusinessRelationView{
			{RelationID: "rel-1", RelationType: "produces", FromObjectID: "brand-1", ToObjectID: "trim-1", LifecycleState: registry.LifecycleActive},
			{RelationID: "rel-2", RelationType: "authorizes", FromObjectID: "brand-1", ToObjectID: "dealer-1", LifecycleState: registry.LifecycleActive},
		},
	}
	service := NewInstanceGraphService(staticSnapshot{model: model}, oagClient, nil)

	graph, err := service.GetInstanceGraph(context.Background(), InstanceGraphRequest{Domain: "all", Depth: 1, Limit: 20, Relation: "produces"})
	if err != nil {
		t.Fatalf("GetInstanceGraph() error = %v", err)
	}

	if filterCount(graph.RelationFilters, "authorizes") != 1 {
		t.Fatalf("expected filters to include unselected relation, got %#v", graph.RelationFilters)
	}
	if relationLinkCount(graph.Links) != 1 {
		t.Fatalf("relation links = %#v", graph.Links)
	}
	for _, link := range graph.Links {
		if link.Kind == "relation" && (link.Label == nil || *link.Label != "produces") {
			t.Fatalf("unexpected relation link = %#v", link)
		}
	}
	if countLinkKind(graph.Links, "type_instance") == 0 {
		t.Fatal("expected structural type_instance links to remain")
	}
}

func TestInstanceGraphReportsTruncationByNodeType(t *testing.T) {
	model := newTestModel()
	oagClient := &fakeOAG{
		objectsByType: map[string][]oag.BusinessObjectView{
			"Brand": {
				{ObjectID: "brand-1", ObjectType: "Brand", PrimaryProps: map[string]any{"name": "DinTal"}, LifecycleState: registry.LifecycleActive},
			},
		},
	}
	service := NewInstanceGraphService(staticSnapshot{model: model}, oagClient, nil)

	graph, err := service.GetInstanceGraph(context.Background(), InstanceGraphRequest{EntityType: "Brand", Depth: 2, Limit: 2})
	if err != nil {
		t.Fatalf("GetInstanceGraph() error = %v", err)
	}
	if !graph.Truncated {
		t.Fatal("expected graph truncated")
	}
	if graph.HiddenNodesByType["prop"] == 0 {
		t.Fatalf("hidden_nodes_by_type = %#v", graph.HiddenNodesByType)
	}
	if graph.TotalNodes <= len(graph.Nodes) {
		t.Fatalf("total_nodes = %d, visible = %d", graph.TotalNodes, len(graph.Nodes))
	}
}

func findGraphNode(nodes []GraphNode, id string) *GraphNode {
	for i := range nodes {
		if nodes[i].ID == id {
			return &nodes[i]
		}
	}
	return nil
}

func filterCount(filters []RelationFilter, key string) int {
	for _, filter := range filters {
		if filter.Key == key {
			return filter.Count
		}
	}
	return -1
}

func relationLinkCount(links []GraphLink) int {
	return countLinkKind(links, "relation")
}

func countLinkKind(links []GraphLink, kind string) int {
	count := 0
	for _, link := range links {
		if link.Kind == kind {
			count++
		}
	}
	return count
}
