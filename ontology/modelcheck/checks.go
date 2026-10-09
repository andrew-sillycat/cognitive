package modelcheck

import (
	"fmt"
	"strings"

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
		if strings.TrimSpace(l.Intent) == "" {
			r.add(SeverityError, "logic.intent_missing", loc, "intent is required; intent is the first-class judgment, expression is only its crystallization")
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
		// reasoning 缺负向下界 = 空壳智能裁决，对位 expression_missing。
		// 正向约束(strength/on_conflict)管"多硬、冲突怎么办"，管不住推理路径本身。
		if (l.Resolution.Kind == "" || l.Resolution.Kind == schema.ResolutionReasoning) && len(l.Prohibitions) == 0 {
			r.add(SeverityWarning, "logic.prohibitions_missing", loc,
				"resolution.kind=reasoning but prohibitions is empty; reasoning logic without negative bounds has no floor")
		}
		switch l.OnConflict {
		case "", schema.ConflictHigherPriorityWins, schema.ConflictMergeOutputs,
			schema.ConflictRequireHumanReview, schema.ConflictBlockOutput,
			schema.ConflictPreferMoreSpecificScope:
		default:
			r.add(SeverityError, "logic.on_conflict_invalid", loc, "on_conflict %q invalid", l.OnConflict)
		}
		for ei, ex := range l.ExclusiveWith {
			if strings.TrimSpace(ex) == "" {
				r.add(SeverityError, "logic.exclusive_with_empty", fmt.Sprintf("%s.exclusive_with[%d]", loc, ei),
					"exclusive_with entry is empty")
			} else if ex == l.ID {
				r.add(SeverityError, "logic.exclusive_with_self", loc, "logic %q cannot be exclusive with itself", l.ID)
			}
		}
		if l.Resolution.Kind == schema.ResolutionOrchestrated && l.WorkflowRef == "" {
			r.add(SeverityWarning, "logic.workflow_ref_missing", loc, "resolution.kind=orchestrated but workflow_ref is empty")
		}
		inputNames := map[string]struct{}{}
		for inputIndex, input := range l.Inputs {
			inputLoc := fmt.Sprintf("%s.inputs[%d]", loc, inputIndex)
			if strings.TrimSpace(input.Name) == "" {
				r.add(SeverityError, "logic.input_name_missing", inputLoc, "input name is required")
				continue
			}
			if _, duplicate := inputNames[input.Name]; duplicate {
				r.add(SeverityError, "logic.input_name_duplicate", inputLoc, "duplicate input name %q", input.Name)
			}
			inputNames[input.Name] = struct{}{}
			if strings.TrimSpace(input.Type) == "" {
				r.add(SeverityWarning, "logic.input_type_missing", inputLoc, "input type is empty")
			}
		}
		if l.Output != nil && strings.TrimSpace(l.Output.Name) == "" {
			r.add(SeverityError, "logic.output_name_missing", loc+".output", "output name is required")
		}
	}
	// 互斥引用必须指向已声明事理 —— 需全量 ids，故第二遍。
	for _, l := range m.Logic {
		for _, ex := range l.ExclusiveWith {
			if ex == "" || ex == l.ID {
				continue // 已在第一遍报过
			}
			if _, ok := ids[ex]; !ok {
				r.add(SeverityError, "logic.exclusive_with_dangling", "logic."+l.ID,
					"exclusive_with %q is not a declared logic id", ex)
			}
		}
	}
	return ids
}

func checkPolicies(m *schema.OntologyModel, r *ModelValidationReport) {
	ids := make(map[string]struct{}, len(m.Policies))
	for i, policy := range m.Policies {
		loc := fmt.Sprintf("policies[%d]", i)
		if policy.ID == "" {
			r.add(SeverityError, "policy.id_missing", loc, "policy id is required")
		} else {
			if _, duplicate := ids[policy.ID]; duplicate {
				r.add(SeverityError, "policy.id_duplicate", "policy."+policy.ID, "duplicate policy id %q", policy.ID)
			}
			ids[policy.ID] = struct{}{}
			loc = "policy." + policy.ID
		}
		if strings.TrimSpace(policy.Name) == "" {
			r.add(SeverityError, "policy.name_missing", loc, "policy name is required")
		}
		if len(policy.Rules) == 0 {
			r.add(SeverityError, "policy.rules_missing", loc, "at least one policy rule is required")
		}
	}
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
