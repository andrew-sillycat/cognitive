package trace

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	LayerMetaModel = "L0"
	LayerOntology  = "L1"
	LayerRuntime   = "L2"
)

type CognitiveGraphInput struct {
	Model              *schema.OntologyModel
	Queries            []FullQueryTrace
	Changes            []OntologyChange
	Entities           []*registry.Entity
	ProvenanceByEntity map[string][]*provenance.Provenance
}

type CognitiveGraph struct {
	Nodes    []GraphNode     `json:"nodes"`
	Edges    []GraphEdge     `json:"edges"`
	Stats    GraphStats      `json:"stats"`
	Timeline []TimelineEvent `json:"timeline"`
}

type GraphStats struct {
	CurrentVersion string `json:"currentVersion"`
	MetaModelCount int    `json:"metaModelCount"`
	OntologyCount  int    `json:"ontologyCount"`
	PropertyCount  int    `json:"propertyCount"`
	RelationCount  int    `json:"relationCount"`
	EntityCount    int    `json:"entityCount"`
	QueryCount     int    `json:"queryCount"`
	EvolutionCount int    `json:"evolutionCount"`
}

type GraphNode struct {
	ID      string         `json:"id"`
	Kind    string         `json:"kind"`
	Label   string         `json:"label"`
	Layer   string         `json:"layer"`
	RefType string         `json:"refType"`
	RefID   string         `json:"refId"`
	Summary string         `json:"summary"`
	Metrics map[string]any `json:"metrics,omitempty"`
}

type GraphEdge struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Kind   string  `json:"kind"`
	Label  string  `json:"label"`
	Weight float64 `json:"weight,omitempty"`
}

type TimelineEvent struct {
	ID              string    `json:"id"`
	Kind            string    `json:"kind"`
	Version         string    `json:"version"`
	Title           string    `json:"title"`
	Reason          string    `json:"reason"`
	Actor           string    `json:"actor"`
	At              time.Time `json:"at"`
	AffectedNodeIDs []string  `json:"affectedNodeIds"`
	RelatedTraceIDs []string  `json:"relatedTraceIds"`
}

func BuildCognitiveGraph(input CognitiveGraphInput) CognitiveGraph {
	builder := &cognitiveGraphBuilder{
		input: input,
		nodes: map[string]GraphNode{},
		edges: map[string]GraphEdge{},
	}
	builder.addMetaModels()
	builder.addOntology()
	builder.addEntities()
	builder.addQueries()
	builder.addChanges()
	return builder.graph()
}

func FilterCognitiveGraph(graph CognitiveGraph, view, since string) CognitiveGraph {
	if view == "" && since == "" {
		return graph
	}

	allowedKinds := map[string]bool{}
	switch view {
	case "metamodel":
		allowedKinds = map[string]bool{"metamodel": true, "ontology_type": true, "property": true, "relation": true}
	case "ontology":
		allowedKinds = map[string]bool{"ontology_type": true, "property": true, "relation": true, "entity": true}
	case "qa":
		allowedKinds = map[string]bool{"ontology_type": true, "property": true, "relation": true, "question": true, "answer": true, "evidence": true}
	case "version":
		allowedKinds = map[string]bool{"ontology_type": true, "property": true, "relation": true, "version": true, "question": true, "answer": true, "evidence": true}
	default:
		for _, node := range graph.Nodes {
			allowedKinds[node.Kind] = true
		}
	}

	cutoff, hasCutoff := sinceCutoff(since)
	keptTimeline := make([]TimelineEvent, 0, len(graph.Timeline))
	timelineNodes := map[string]bool{}
	for _, event := range graph.Timeline {
		if hasCutoff && event.At.Before(cutoff) {
			continue
		}
		keptTimeline = append(keptTimeline, event)
		for _, id := range event.AffectedNodeIDs {
			timelineNodes[id] = true
		}
		for _, id := range event.RelatedTraceIDs {
			timelineNodes["question:"+id] = true
		}
	}

	kept := map[string]bool{}
	var nodes []GraphNode
	for _, node := range graph.Nodes {
		if !allowedKinds[node.Kind] {
			continue
		}
		if view == "version" && hasCutoff && !timelineNodes[node.ID] && node.Kind != "version" {
			continue
		}
		kept[node.ID] = true
		nodes = append(nodes, node)
	}

	var edges []GraphEdge
	for _, edge := range graph.Edges {
		if kept[edge.From] && kept[edge.To] {
			edges = append(edges, edge)
		}
	}

	graph.Nodes = nodes
	graph.Edges = edges
	if hasCutoff || view == "version" {
		graph.Timeline = keptTimeline
	}
	return graph
}

type cognitiveGraphBuilder struct {
	input CognitiveGraphInput
	nodes map[string]GraphNode
	edges map[string]GraphEdge
}

func (b *cognitiveGraphBuilder) addMetaModels() {
	for _, meta := range []struct{ id, label, summary string }{
		{"EntityTypeMetaSchema", "EntityType", "定义业务实体类型、身份字段和生命周期"},
		{"PropertyMetaSchema", "Property", "定义属性类型、校验、语义与溯源粒度"},
		{"RelationMetaSchema", "Relation", "定义实体之间的业务关系"},
		{"RuleMetaSchema", "Rule", "定义校验、推理、风险与触发规则"},
		{"ProvenanceMetaSchema", "Provenance", "定义来源、派生和变更审计"},
		{"CapabilityMetaSchema", "Capability", "定义 Agent 可调用能力与治理约束"},
		{"EventTypeMetaSchema", "Event", "定义业务事件和状态投影"},
		{"InterfaceMetaSchema", "Interface", "定义跨实体共享接口契约"},
	} {
		b.addNode(GraphNode{ID: "meta:" + meta.id, Kind: "metamodel", Label: meta.label, Layer: LayerMetaModel, RefType: "metamodel", RefID: meta.id, Summary: meta.summary})
	}
}

func (b *cognitiveGraphBuilder) addOntology() {
	if b.input.Model == nil {
		return
	}
	entityNames := make([]string, 0, len(b.input.Model.EntityTypes))
	for name := range b.input.Model.EntityTypes {
		entityNames = append(entityNames, name)
	}
	sort.Strings(entityNames)
	for _, name := range entityNames {
		def := b.input.Model.EntityTypes[name]
		typeID := ontologyTypeNodeID(name)
		b.addNode(GraphNode{ID: typeID, Kind: "ontology_type", Label: name, Layer: LayerOntology, RefType: "entity_type", RefID: name, Summary: def.Description, Metrics: map[string]any{"identityFields": def.IdentityFields, "propertyCount": len(def.Properties)}})
		b.addEdge(typeID, "meta:EntityTypeMetaSchema", "implements", "implements", 1)

		propNames := make([]string, 0, len(def.Properties))
		for propName := range def.Properties {
			propNames = append(propNames, propName)
		}
		sort.Strings(propNames)
		for _, propName := range propNames {
			prop := def.Properties[propName]
			propID := propertyNodeID(name, propName)
			b.addNode(GraphNode{ID: propID, Kind: "property", Label: name + "." + propName, Layer: LayerOntology, RefType: "property", RefID: name + "." + propName, Summary: prop.Description, Metrics: map[string]any{"type": prop.Type, "required": prop.Required, "supply": prop.Supply.Kind, "carrier": prop.Carrier, "shape": prop.Shape}})
			b.addEdge(typeID, propID, "has_property", "has property", 1)
			b.addEdge(propID, "meta:PropertyMetaSchema", "implements", "implements", 1)
			b.addEdge(propID, "meta:ProvenanceMetaSchema", "tracked_by", "tracked by", 1)
		}
	}

	for _, rel := range b.input.Model.Relations {
		relID := relationNodeID(rel.Type)
		label := rel.Type
		if rel.Alias != "" {
			label = rel.Alias + " / " + rel.Type
		}
		b.addNode(GraphNode{ID: relID, Kind: "relation", Label: label, Layer: LayerOntology, RefType: "relation", RefID: rel.Type, Summary: rel.Description, Metrics: map[string]any{"source": rel.SourceEntity, "target": rel.TargetEntity, "cardinality": rel.Cardinality}})
		b.addEdge(relID, "meta:RelationMetaSchema", "implements", "implements", 1)
		if rel.SourceEntity != "" {
			b.addEdge(ontologyTypeNodeID(rel.SourceEntity), relID, "has_relation", "from", 1)
		}
		if rel.TargetEntity != "" {
			b.addEdge(relID, ontologyTypeNodeID(rel.TargetEntity), "has_relation", "to", 1)
		}
	}
}

func (b *cognitiveGraphBuilder) addEntities() {
	for _, entity := range b.input.Entities {
		if entity == nil {
			continue
		}
		entityID := entityNodeID(entity.ID)
		b.addNode(GraphNode{ID: entityID, Kind: "entity", Label: entityLabel(entity), Layer: LayerRuntime, RefType: "entity", RefID: entity.ID, Summary: string(entity.LifecycleState), Metrics: map[string]any{"entityType": entity.EntityType, "quality": string(entity.LifecycleState)}})
		b.addEdge(ontologyTypeNodeID(entity.EntityType), entityID, "instantiated_by", "instance", 1)
		for _, p := range b.input.ProvenanceByEntity[entity.ID] {
			if p == nil {
				continue
			}
			evidenceID := evidenceNodeID(entity.ID, p.ID)
			b.addNode(GraphNode{ID: evidenceID, Kind: "evidence", Label: p.Origin.SourceID, Layer: LayerRuntime, RefType: "evidence", RefID: fmt.Sprintf("%s:%d", entity.ID, p.ID), Summary: p.Origin.EvidenceLocator, Metrics: map[string]any{"pipeline": p.Derivation.Pipeline, "confidence": p.Derivation.Confidence}})
			b.addEdge(entityID, evidenceID, "supported_by", "evidence", p.Derivation.Confidence)
		}
	}
}

func (b *cognitiveGraphBuilder) addQueries() {
	for _, query := range b.input.Queries {
		questionID := questionNodeID(query.ID)
		b.addNode(GraphNode{ID: questionID, Kind: "question", Label: query.Question, Layer: LayerRuntime, RefType: "query", RefID: query.ID, Summary: query.Intent.Method, Metrics: map[string]any{"operation": query.Intent.Operation, "confidence": query.Intent.Confidence, "returnedEntities": query.Stats.ReturnedEntities}})
		answerID := answerNodeID(query.ID)
		b.addNode(GraphNode{ID: answerID, Kind: "answer", Label: "回答 " + query.ID, Layer: LayerRuntime, RefType: "answer", RefID: query.ID, Summary: query.Answer.Text, Metrics: map[string]any{"confidence": query.Answer.Confidence, "sourceRefs": query.Answer.SourceRefs}})
		b.addEdge(questionID, answerID, "answered_by", "answered by", query.Answer.Confidence)

		for _, hit := range query.Intent.Entities {
			b.addEdge(questionID, ontologyTypeNodeID(hit.Type), "hit_by", hit.Name, hit.Confidence)
		}
		for _, hit := range query.Intent.Properties {
			for _, entity := range query.Intent.Entities {
				b.addEdge(questionID, propertyNodeID(entity.Type, hit), "hit_by", "hit property", 1)
			}
		}
		for _, rel := range query.Intent.Relations {
			b.addEdge(questionID, relationNodeID(rel), "hit_by", "hit relation", 1)
		}
		for _, result := range query.Results {
			b.addEdge(questionID, entityNodeID(result.EntityID), "returned", "returned", 1)
			if result.Provenance != nil {
				b.addEdge(answerID, evidenceNodeID(result.EntityID, result.Provenance.ID), "supported_by", "source", result.Provenance.Derivation.Confidence)
			}
		}
	}
}

func (b *cognitiveGraphBuilder) addChanges() {
	sort.Slice(b.input.Changes, func(i, j int) bool { return b.input.Changes[i].AppliedAt.Before(b.input.Changes[j].AppliedAt) })
	for _, change := range b.input.Changes {
		versionID := versionNodeID(change.VersionTo)
		b.addNode(GraphNode{ID: versionID, Kind: "version", Label: "v" + change.VersionTo, Layer: LayerRuntime, RefType: "version", RefID: change.VersionTo, Summary: change.Reason, Metrics: map[string]any{"actor": change.Actor, "from": change.VersionFrom}})
		b.addEdge(ontologyTypeNodeID(change.EntityType), versionID, "changed_in", "changed in", 1)
		if change.Field != "" {
			b.addEdge(propertyNodeID(change.EntityType, change.Field), versionID, "changed_in", "changed in", 1)
		}
		for _, traceID := range b.relatedQueries(change) {
			b.addEdge(versionID, questionNodeID(traceID), "related_trace", "affects", 1)
		}
	}
}

func (b *cognitiveGraphBuilder) graph() CognitiveGraph {
	nodes := make([]GraphNode, 0, len(b.nodes))
	for _, node := range b.nodes {
		nodes = append(nodes, node)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })

	edges := make([]GraphEdge, 0, len(b.edges))
	for _, edge := range b.edges {
		edges = append(edges, edge)
	}
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].From+edges[i].Kind+edges[i].To < edges[j].From+edges[j].Kind+edges[j].To
	})

	return CognitiveGraph{Nodes: nodes, Edges: edges, Stats: b.stats(), Timeline: b.timeline()}
}

func (b *cognitiveGraphBuilder) timeline() []TimelineEvent {
	events := make([]TimelineEvent, 0, len(b.input.Changes))
	for _, change := range b.input.Changes {
		affected := []string{ontologyTypeNodeID(change.EntityType)}
		if change.Field != "" {
			affected = append(affected, propertyNodeID(change.EntityType, change.Field))
		}
		events = append(events, TimelineEvent{
			ID:              change.ID,
			Kind:            "ontology_change",
			Version:         change.VersionTo,
			Title:           fmt.Sprintf("%s %s.%s", change.ChangeType, change.EntityType, change.Field),
			Reason:          change.Reason,
			Actor:           change.Actor,
			At:              change.AppliedAt,
			AffectedNodeIDs: affected,
			RelatedTraceIDs: b.relatedQueries(change),
		})
	}
	sort.Slice(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	return events
}

func (b *cognitiveGraphBuilder) relatedQueries(change OntologyChange) []string {
	seen := map[string]bool{}
	for _, query := range b.input.Queries {
		for _, entity := range query.Intent.Entities {
			if entity.Type == change.EntityType {
				seen[query.ID] = true
			}
		}
		for _, property := range query.Intent.Properties {
			if property == change.Field {
				seen[query.ID] = true
			}
		}
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (b *cognitiveGraphBuilder) stats() GraphStats {
	currentVersion := "1.0"
	if b.input.Model != nil && b.input.Model.Version != "" {
		currentVersion = b.input.Model.Version
	}
	for _, change := range b.input.Changes {
		if change.VersionTo != "" {
			currentVersion = change.VersionTo
		}
	}
	propertyCount := 0
	if b.input.Model != nil {
		for _, entityType := range b.input.Model.EntityTypes {
			propertyCount += len(entityType.Properties)
		}
	}
	ontologyCount := 0
	relationCount := 0
	if b.input.Model != nil {
		ontologyCount = len(b.input.Model.EntityTypes)
		relationCount = len(b.input.Model.Relations)
	}
	return GraphStats{
		CurrentVersion: currentVersion,
		MetaModelCount: 8,
		OntologyCount:  ontologyCount,
		PropertyCount:  propertyCount,
		RelationCount:  relationCount,
		EntityCount:    len(b.input.Entities),
		QueryCount:     len(b.input.Queries),
		EvolutionCount: len(b.input.Changes),
	}
}

func (b *cognitiveGraphBuilder) addNode(node GraphNode) {
	if node.ID == "" {
		return
	}
	if existing, ok := b.nodes[node.ID]; ok {
		if existing.Summary == "" {
			existing.Summary = node.Summary
		}
		if existing.Label == "" {
			existing.Label = node.Label
		}
		b.nodes[node.ID] = existing
		return
	}
	b.nodes[node.ID] = node
}

func (b *cognitiveGraphBuilder) addEdge(from, to, kind, label string, weight float64) {
	if from == "" || to == "" || kind == "" {
		return
	}
	key := from + "\x00" + kind + "\x00" + to
	b.edges[key] = GraphEdge{From: from, To: to, Kind: kind, Label: label, Weight: weight}
}

func ontologyTypeNodeID(name string) string { return "ontology:" + name }
func propertyNodeID(entityType, property string) string {
	return "property:" + entityType + "." + property
}
func relationNodeID(name string) string   { return "relation:" + name }
func entityNodeID(id string) string       { return "entity:" + id }
func questionNodeID(id string) string     { return "question:" + id }
func answerNodeID(id string) string       { return "answer:" + id }
func versionNodeID(version string) string { return "version:" + version }
func evidenceNodeID(entityID string, provenanceID int64) string {
	return fmt.Sprintf("evidence:%s:%d", entityID, provenanceID)
}

func entityLabel(entity *registry.Entity) string {
	if entity == nil {
		return ""
	}
	for _, key := range []string{"recall_id", "name", "model", "brand"} {
		if value, ok := entity.Props[key]; ok && fmt.Sprintf("%v", value) != "" {
			return fmt.Sprintf("%v", value)
		}
	}
	return entity.ID
}

func sinceCutoff(since string) (time.Time, bool) {
	switch strings.ToLower(since) {
	case "1h":
		return time.Now().Add(-time.Hour), true
	case "12h":
		return time.Now().Add(-12 * time.Hour), true
	case "24h", "1d":
		return time.Now().Add(-24 * time.Hour), true
	case "1w":
		return time.Now().Add(-7 * 24 * time.Hour), true
	case "1m":
		return time.Now().Add(-30 * 24 * time.Hour), true
	default:
		return time.Time{}, false
	}
}
