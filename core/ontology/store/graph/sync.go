package graph

import (
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// ProjectNode returns only the identity and declared inline fields.
// Query-backed fields require separate authorization and are never followed.
func ProjectNode(m *schema.OntologyModel, e *registry.Entity) *Node {
	if e == nil || e.LifecycleState != registry.LifecycleActive || !AllowsEntity(m, e.EntityType) {
		return nil
	}
	props := make(map[string]any)
	for k, v := range e.IdentityFields {
		props[k] = v
	}
	for _, key := range graphFeatureKeys(m.EntityTypes[e.EntityType]) {
		if v, ok := e.InlineFeature(key); ok {
			props[key] = v.Value
		}
	}
	return &Node{EntityID: e.ID, EntityType: e.EntityType, TenantID: e.TenantID, Props: props}
}

func graphFeatureKeys(entity schema.EntityTypeDef) []string {
	if err := entity.NormalizeObjectFeatures(); err != nil {
		return nil
	}
	seen := map[string]struct{}{}
	var keys []string
	add := func(name string) {
		feature, exists := entity.Properties[name]
		if !exists {
			return
		}
		feature.NormalizeFederatedFeature()
		if feature.Carrier != schema.CarrierInline {
			return
		}
		if _, duplicate := seen[name]; duplicate {
			return
		}
		seen[name] = struct{}{}
		keys = append(keys, name)
	}
	for _, projection := range entity.Projections {
		if projection.Target != schema.ProjectionGraph {
			continue
		}
		if projection.Mode == schema.ProjectionNone {
			continue
		}
		if projection.Mode == schema.ProjectionFullFact && len(projection.Fields) == 0 {
			for name := range entity.Properties {
				add(name)
			}
			continue
		}
		for _, field := range projection.Fields {
			add(field)
		}
	}
	for name, feature := range entity.Properties {
		for _, projection := range feature.Projections {
			if projection.Target != schema.ProjectionGraph {
				continue
			}
			if projection.Mode == schema.ProjectionSummary || projection.Mode == schema.ProjectionFullFact || projection.Mode == "" {
				add(name)
			}
		}
	}
	return keys
}
