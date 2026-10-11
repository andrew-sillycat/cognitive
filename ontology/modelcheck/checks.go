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
		// constraint 是治理约束,可以不挂宿主对象,但必须能定位生效范围。
		if l.AppliesTo == "" && l.LogicType == schema.LogicTypeConstraint {
			if l.Scope == nil && len(l.Governs) == 0 {
				r.add(SeverityError, "logic.constraint_unscoped", loc, "constraint logic requires applies_to, scope or governs")
			}
		} else if l.AppliesTo == "" {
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
		if l.LogicType == schema.LogicTypeCalculation {
			r.add(SeverityWarning, "logic.calculation_deprecated", loc, "logic_type=calculation is deprecated; pure computation belongs to FunctionSpec")
		}
		if l.ApproverRole != "" && l.Strength != schema.StrengthFirm {
			r.add(SeverityWarning, "logic.approver_role_unused", loc, "approver_role only applies to strength=firm, got %q", l.Strength)
		}
		if l.EffectiveFrom != "" && l.EffectiveUntil != "" && l.EffectiveUntil <= l.EffectiveFrom {
			r.add(SeverityError, "logic.effective_range_invalid", loc, "effective_until %q must be after effective_from %q", l.EffectiveUntil, l.EffectiveFrom)
		}
		// constraint 本身就是边界,不要求再声明负向下界。
		if (l.Resolution.Kind == "" || l.Resolution.Kind == schema.ResolutionReasoning) && l.LogicType != schema.LogicTypeConstraint && len(l.Prohibitions) == 0 {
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

// checkLogicGovernance 校验治理 Logic 的 governs 闭合到已声明的 Action/Journey。
func checkLogicGovernance(m *schema.OntologyModel, r *ModelValidationReport) {
	targets := make(map[string]struct{}, len(m.Actions)+len(m.Journeys))
	for _, action := range m.Actions {
		targets[action.ID] = struct{}{}
	}
	for _, journey := range m.Journeys {
		targets[journey.ID] = struct{}{}
	}
	for _, l := range m.Logic {
		for _, target := range l.Governs {
			if _, ok := targets[target]; !ok {
				r.add(SeverityError, "logic.governs_dangling", "logic."+l.ID, "governs %q is not a declared action or journey", target)
			}
		}
	}
}

func checkPolicyPacks(m *schema.OntologyModel, logicIDs map[string]struct{}, r *ModelValidationReport) {
	ids := make(map[string]struct{}, len(m.PolicyPacks))
	for i, pack := range m.PolicyPacks {
		loc := fmt.Sprintf("policy_packs[%d]", i)
		if pack.ID == "" {
			r.add(SeverityError, "policy.id_missing", loc, "policy pack id is required")
		} else {
			if _, duplicate := ids[pack.ID]; duplicate {
				r.add(SeverityError, "policy.id_duplicate", "policy."+pack.ID, "duplicate policy pack id %q", pack.ID)
			}
			ids[pack.ID] = struct{}{}
			loc = "policy." + pack.ID
		}
		if strings.TrimSpace(pack.Name) == "" {
			r.add(SeverityError, "policy.name_missing", loc, "policy pack name is required")
		}
		if len(pack.LogicRefs) == 0 {
			r.add(SeverityError, "policy.logic_refs_missing", loc, "policy pack requires at least one logic_ref")
		}
		for _, ref := range pack.LogicRefs {
			if _, ok := logicIDs[ref]; !ok {
				r.add(SeverityError, "policy.logic_ref_dangling", loc, "logic_ref %q is not a declared logic id", ref)
			}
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
