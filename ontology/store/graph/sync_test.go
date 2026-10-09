package graph

import (
	"context"
	"testing"

	"dintal.io/ontology/internal/memstore"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

type recordingStore struct {
	nodes        map[string]*Node
	edges        map[string]*Edge
	deletedNodes []string
	deletedEdges []string
}

func newRecordingStore() *recordingStore {
	return &recordingStore{nodes: map[string]*Node{}, edges: map[string]*Edge{}}
}

func (s *recordingStore) UpsertNode(_ context.Context, node *Node) error {
	s.nodes[node.EntityID] = node
	return nil
}
func (s *recordingStore) DeleteNode(_ context.Context, entityID string) error {
	s.deletedNodes = append(s.deletedNodes, entityID)
	delete(s.nodes, entityID)
	return nil
}
func (s *recordingStore) GetNode(_ context.Context, entityID string) (*Node, error) {
	return s.nodes[entityID], nil
}
func (s *recordingStore) UpsertEdge(_ context.Context, edge *Edge) error {
	s.edges[edge.RelationID] = edge
	return nil
}
func (s *recordingStore) DeleteEdge(_ context.Context, relationID string) error {
	s.deletedEdges = append(s.deletedEdges, relationID)
	delete(s.edges, relationID)
	return nil
}
func (s *recordingStore) Traverse(_ context.Context, _ TraversalOpts) (*TraversalResult, error) {
	return &TraversalResult{}, nil
}
func (s *recordingStore) Query(_ context.Context, _ PatternMatch) (*TraversalResult, error) {
	return &TraversalResult{}, nil
}
func (s *recordingStore) BulkUpsertNodes(ctx context.Context, nodes []*Node) error {
	for _, node := range nodes {
		if err := s.UpsertNode(ctx, node); err != nil {
			return err
		}
	}
	return nil
}
func (s *recordingStore) BulkUpsertEdges(ctx context.Context, edges []*Edge) error {
	for _, edge := range edges {
		if err := s.UpsertEdge(ctx, edge); err != nil {
			return err
		}
	}
	return nil
}
func (s *recordingStore) Ping(context.Context) error  { return nil }
func (s *recordingStore) Close(context.Context) error { return nil }

func TestSyncEntityUsesOntologyGraphProjection(t *testing.T) {
	ctx := context.Background()
	registryStore := memstore.NewRegistryStore()
	entity := &registry.Entity{
		ID: "sensor:one", EntityType: "Sensor", TenantID: "tenant-a",
		IdentityFields: map[string]any{"id": "one"},
		InlineValues: map[string]registry.FeatureValue{
			"status": {Value: "online"},
			"notes":  {Value: "do not project"},
		},
		LifecycleState: registry.LifecycleActive,
	}
	if err := registryStore.Put(ctx, entity); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{
		"Sensor": {
			Features: map[string]schema.FeatureDef{
				"id":     {Type: "string", Required: true},
				"status": {Type: "string"},
				"notes":  {Type: "string"},
				"series": {Type: "number", Carrier: schema.CarrierQuery, BindingRef: "series-binding"},
			},
			Projections: []schema.ProjectionDef{{
				Target: schema.ProjectionGraph, Mode: schema.ProjectionSummary,
				Fields: []string{"status", "series"},
			}},
		},
	}}
	graphStore := newRecordingStore()
	syncer := NewSyncer(graphStore, registryStore, registryStore, SyncConfig{
		Ontology: model, SearchableProps: map[string][]string{"Sensor": {"notes"}},
	})

	if err := syncer.SyncEntity(ctx, entity.ID); err != nil {
		t.Fatal(err)
	}
	node := graphStore.nodes[entity.ID]
	if node == nil || node.Props["id"] != "one" || node.Props["status"] != "online" {
		t.Fatalf("projected node = %#v", node)
	}
	if _, leaked := node.Props["notes"]; leaked {
		t.Fatalf("legacy SearchableProps leaked into explicit projection: %#v", node.Props)
	}
	if _, external := node.Props["series"]; external {
		t.Fatalf("graph sync must not dereference external features: %#v", node.Props)
	}
}

func TestSyncDeletesOntologyExcludedEntityAndRelation(t *testing.T) {
	ctx := context.Background()
	registryStore := memstore.NewRegistryStore()
	entity := &registry.Entity{ID: "sensor:none", EntityType: "Sensor", LifecycleState: registry.LifecycleActive}
	if err := registryStore.Put(ctx, entity); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionNone}}},
		},
		Relations: []schema.RelationDef{{
			Type: "CONNECTS", Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionNone}},
		}},
	}
	graphStore := newRecordingStore()
	syncer := NewSyncer(graphStore, registryStore, registryStore, SyncConfig{Ontology: model})
	if err := syncer.SyncEntity(ctx, entity.ID); err != nil {
		t.Fatal(err)
	}
	relation := &registry.RelationInstance{ID: "r1", RelationType: "CONNECTS", LifecycleState: registry.LifecycleActive, Confidence: 1}
	if err := syncer.SyncRelation(ctx, relation); err != nil {
		t.Fatal(err)
	}
	if len(graphStore.deletedNodes) != 1 || graphStore.deletedNodes[0] != entity.ID {
		t.Fatalf("excluded entity was not deleted: %#v", graphStore.deletedNodes)
	}
	if len(graphStore.deletedEdges) != 1 || graphStore.deletedEdges[0] != relation.ID {
		t.Fatalf("excluded relation was not deleted: %#v", graphStore.deletedEdges)
	}
}
