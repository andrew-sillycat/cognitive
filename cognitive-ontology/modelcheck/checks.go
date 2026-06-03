package modelcheck

import (
	"fmt"

	"dintal.io/ontology/schema"
)

func checkModelHeader(m *schema.OntologyModel, r *ModelValidationReport) {
	if m.Version == "" {
		r.add(SeverityError, "model.version_missing", "version", "version is required")
	}
	if m.Domain == "" {
		r.add(SeverityWarning, "model.domain_missing", "domain", "domain is empty")
	}
	if len(m.EntityTypes) == 0 {
		r.add(SeverityError, "model.no_entities", "entity_types", "at least one entity_type is required")
	}
}

// checkLogic 校验事理本身，返回 logic id 集合供属性 derived 闭合检查复用。
func checkLogic(m *schema.OntologyModel, r *ModelValidationReport) map[string]struct{} {
	ids := make(map[string]struct{}, len(m.Logic))
	for i, l := range m.Logic {
		loc := fmt.Sprintf("logic[%d]", i)
		if l.ID == "" {
			r.add(SeverityError, "logic.id_missing", loc, "logic id is required")
		} else {
			if _, dup := ids[l.ID]; dup {
				r.add(SeverityError, "logic.id_duplicate", "logic."+l.ID, "duplicate logic id %q", l.ID)
			}
			ids[l.ID] = struct{}{}
			loc = "logic." + l.ID
		}
		if l.Intent == "" {
			r.add(SeverityWarning, "logic.intent_missing", loc, "intent is empty; intent is the first-class judgment, expression is only its crystallization")
		}
		if l.AppliesTo == "" {
			r.add(SeverityError, "logic.applies_to_missing", loc, "applies_to is required")
		} else if _, ok := m.EntityTypes[l.AppliesTo]; !ok {
			r.add(SeverityError, "logic.applies_to_dangling", loc, "applies_to %q is not a declared entity_type", l.AppliesTo)
		}
		switch l.Resolution.Kind {
		case "", schema.ResolutionReasoning, schema.ResolutionDeterministic, schema.ResolutionHybrid, schema.ResolutionModel, schema.ResolutionOrchestrated:
		default:
			r.add(SeverityError, "logic.resolution_invalid", loc, "resolution.kind %q invalid", l.Resolution.Kind)
		}
		// deterministic/hybrid 结晶应带 expression，否则只是空壳确定性。
		if (l.Resolution.Kind == schema.ResolutionDeterministic || l.Resolution.Kind == schema.ResolutionHybrid) && l.Expression == "" {
			r.add(SeverityWarning, "logic.expression_missing", loc, "resolution.kind=%s but expression is empty", l.Resolution.Kind)
		}
		if l.Resolution.Kind == schema.ResolutionModel && l.ModelRef == "" {
			r.add(SeverityWarning, "logic.model_ref_missing", loc, "resolution.kind=model but model_ref is empty")
		}
		if l.Resolution.Kind == schema.ResolutionOrchestrated && l.WorkflowRef == "" {
			r.add(SeverityWarning, "logic.workflow_ref_missing", loc, "resolution.kind=orchestrated but workflow_ref is empty")
		}
	}
	return ids
}

func checkRelations(m *schema.OntologyModel, r *ModelValidationReport) {
	for i, rel := range m.Relations {
		loc := fmt.Sprintf("relations[%d]", i)
		if rel.Type != "" {
			loc = "relation." + rel.Type
		} else {
			r.add(SeverityError, "relation.type_missing", loc, "relation type is required")
		}
		if rel.SourceEntity == "" {
			r.add(SeverityError, "relation.source_missing", loc, "source_entity is required")
		} else if _, ok := m.EntityTypes[rel.SourceEntity]; !ok {
			r.add(SeverityError, "relation.source_dangling", loc, "source_entity %q is not a declared entity_type", rel.SourceEntity)
		}
		if rel.TargetEntity == "" {
			r.add(SeverityError, "relation.target_missing", loc, "target_entity is required")
		} else if _, ok := m.EntityTypes[rel.TargetEntity]; !ok {
			r.add(SeverityError, "relation.target_dangling", loc, "target_entity %q is not a declared entity_type", rel.TargetEntity)
		}
	}
}
