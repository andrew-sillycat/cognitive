// Package graph defines eligibility for business graph projections.
package graph

import "github.com/andrew-sillycat/cognitive/core/ontology/schema"

// AllowsEntity rejects operational data even if a model explicitly requests it.
func AllowsEntity(m *schema.OntologyModel, name string) bool {
	if m == nil || schema.IsReservedOperationalTypeName(name) {
		return false
	}
	entity, ok := m.EntityTypes[name]
	return ok && entity.ObjectKind != schema.ObjectKindOperational &&
		entity.ObjectKind != schema.ObjectKindDict && allowed(entity.Projections)
}

func AllowsRelation(r schema.RelationDef) bool { return allowed(r.Projections) }

func allowed(projections []schema.ProjectionDef) bool {
	for _, p := range projections {
		if p.Target == schema.ProjectionGraph && p.Mode == schema.ProjectionNone {
			return false
		}
	}
	return true
}

// Node is a logical projection. The ephemeral graph stores only ordinal IDs.
type Node struct {
	EntityID   string
	EntityType string
	TenantID   string
	Props      map[string]any
}
