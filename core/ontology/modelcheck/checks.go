package modelcheck

import (
	"fmt"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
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
	// 规则只能指向快照中唯一的模型版本 ID，供应商别名不参与解析。
	versions := make(map[string]struct{}, len(m.ModelVersions))
	for i, version := range m.ModelVersions {
		registerSolutionID(versions, version.ID, fmt.Sprintf("model_versions[%d]", i), "model_version", r)
	}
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
		} else if !m.IsEntityOrInterface(l.AppliesTo) {
			r.add(SeverityError, "logic.applies_to_dangling", loc, "applies_to %q is neither a declared entity_type nor an interface", l.AppliesTo)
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
		if l.Resolution.Kind == schema.ResolutionModel {
			if strings.TrimSpace(l.ModelRef) == "" {
				r.add(SeverityError, "logic.model_ref_missing", loc, "resolution.kind=model requires model_ref")
			} else if _, ok := versions[l.ModelRef]; !ok {
				r.add(SeverityError, "logic.model_ref_not_found", loc, "model_ref %q must reference a declared model version id", l.ModelRef)
			}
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

// ValidateRelationDefinitions protects persistence and draft export without
// requiring unrelated parts of a draft to be ready for publication.
func ValidateRelationDefinitions(m *schema.OntologyModel) error {
	if m == nil {
		return fmt.Errorf("model is nil")
	}
	seen := make(map[string]struct{}, len(m.Relations))
	var report ModelValidationReport
	for i, rel := range m.Relations {
		checkRelationDefinition(m, i, rel, seen, &report)
	}
	for _, issue := range report.Issues {
		if issue.Severity == SeverityError {
			return fmt.Errorf("[%s] %s: %s", issue.Code, issue.Location, issue.Message)
		}
	}
	return nil
}

func checkRelationDefinition(m *schema.OntologyModel, i int, rel schema.RelationDef, seenTypes map[string]struct{}, r *ModelValidationReport) string {
	loc := fmt.Sprintf("relations[%d]", i)
	if rel.Type != "" {
		loc = "relation." + rel.Type
		if _, dup := seenTypes[rel.Type]; dup {
			r.add(SeverityError, "relation.type_duplicate", loc, "关系标识 %q 重复，请改用接口、联合类型或独立标识", rel.Type)
		}
		seenTypes[rel.Type] = struct{}{}
	}
	for _, issue := range schema.RelationDefinitionIssues(rel) {
		r.add(SeverityError, issue.Code, loc, "%s", issue.Message)
	}

	// 起点校验：支持单一 EntityType/Interface (source_entity) 或受控联合类型 (source_types)，二者互斥。
	switch {
	case rel.SourceEntity != "" && len(rel.SourceTypes) > 0:
		r.add(SeverityError, "relation.source_ambiguous", loc, "specify either source_entity or source_types, not both")
	case rel.SourceEntity == "" && len(rel.SourceTypes) == 0:
		r.add(SeverityError, "relation.source_missing", loc, "source_entity or source_types is required")
	case rel.SourceEntity != "":
		if !m.IsEntityOrInterface(rel.SourceEntity) {
			r.add(SeverityError, "relation.source_dangling", loc, "source_entity %q is neither a declared entity_type nor an interface", rel.SourceEntity)
		}
	default:
		seenSrc := make(map[string]struct{}, len(rel.SourceTypes))
		for _, st := range rel.SourceTypes {
			if strings.TrimSpace(st) == "" {
				r.add(SeverityError, "relation.source_missing", loc, "source_types cannot contain empty entries")
				continue
			}
			if _, dup := seenSrc[st]; dup {
				r.add(SeverityError, "relation.source_duplicate", loc, "duplicate entry %q in source_types", st)
				continue
			}
			seenSrc[st] = struct{}{}
			if !m.IsEntityOrInterface(st) {
				r.add(SeverityError, "relation.source_dangling", loc, "source_types entry %q is neither a declared entity_type nor an interface", st)
			}
		}
	}

	// 终点校验：支持单一 EntityType/Interface (target_entity) 或受控联合类型 (target_types)，二者互斥。
	switch {
	case rel.TargetEntity != "" && len(rel.TargetTypes) > 0:
		r.add(SeverityError, "relation.target_ambiguous", loc, "specify either target_entity or target_types, not both")
	case rel.TargetEntity == "" && len(rel.TargetTypes) == 0:
		r.add(SeverityError, "relation.target_missing", loc, "target_entity or target_types is required")
	case rel.TargetEntity != "":
		if !m.IsEntityOrInterface(rel.TargetEntity) {
			r.add(SeverityError, "relation.target_dangling", loc, "target_entity %q is neither a declared entity_type nor an interface", rel.TargetEntity)
		}
	default:
		seenDst := make(map[string]struct{}, len(rel.TargetTypes))
		for _, tt := range rel.TargetTypes {
			if strings.TrimSpace(tt) == "" {
				r.add(SeverityError, "relation.target_missing", loc, "target_types cannot contain empty entries")
				continue
			}
			if _, dup := seenDst[tt]; dup {
				r.add(SeverityError, "relation.target_duplicate", loc, "duplicate entry %q in target_types", tt)
				continue
			}
			seenDst[tt] = struct{}{}
			if !m.IsEntityOrInterface(tt) {
				r.add(SeverityError, "relation.target_dangling", loc, "target_types entry %q is neither a declared entity_type nor an interface", tt)
			}
		}
	}

	return loc
}

func checkRelations(m *schema.OntologyModel, materialCodes map[string]struct{}, allMappingKeys map[string]schema.SourceMappingDef, r *ModelValidationReport) {
	seenTypes := make(map[string]struct{}, len(m.Relations))
	for i, rel := range m.Relations {
		loc := checkRelationDefinition(m, i, rel, seenTypes, r)

		// LinkKind 校验与规则派生线索边约束
		switch rel.LinkKind {
		case "", schema.LinkKindDomainFact:
		case schema.LinkKindDerivedClue:
			isRuleDriven := rel.Discovery.Mode == "rule_based" || strings.TrimSpace(rel.Derivation.Mode) != ""
			if !isRuleDriven || rel.Discovery.Mode == "explicit" {
				r.add(SeverityError, "relation.derived_clue_not_rule_based", loc,
					"link_kind=derived_clue requires discovery.mode=\"rule_based\" or derivation rule; manual explicit edge creation is forbidden")
			}
			if rel.TruthPolicy != nil && rel.TruthPolicy.AdjudicationMode == schema.AdjudicationHumanOnly {
				r.add(SeverityError, "relation.derived_clue_human_only_conflict", loc,
					"link_kind=derived_clue is purely rule-derived and cannot use adjudication_mode=human_only")
			}
		default:
			r.add(SeverityError, "relation.link_kind_invalid", loc,
				"link_kind %q must be %s or %s", rel.LinkKind, schema.LinkKindDomainFact, schema.LinkKindDerivedClue)
		}

		// 关系属性治理、StructRef 闭合与 IdentityProps 多边区分键校验
		if err := schema.ValidateRelationProperties(rel.Type, rel.Properties, m.Governance); err != nil {
			r.add(SeverityError, "relation.properties_invalid", loc+".properties", "%v", err)
		} else if warn := schema.WarnRelationProperties(rel.Type, rel.Properties, m.Governance); warn != "" {
			r.add(SeverityWarning, "relation.properties_above_recommended", loc+".properties", "%s", warn)
		}

		propByName := make(map[string]schema.RelationPropDef, len(rel.Properties))
		for pi, rp := range rel.Properties {
			ploc := fmt.Sprintf("%s.properties[%d]", loc, pi)
			if rp.Name != "" {
				ploc = fmt.Sprintf("%s.property.%s", loc, rp.Name)
				propByName[rp.Name] = rp
			}
			if strings.TrimSpace(rp.Type) == "" {
				r.add(SeverityError, "relation.prop_type_missing", ploc, "relation property %q type is required", rp.Name)
			} else if !schema.ValidPropertyType(rp.Type) {
				r.add(SeverityError, "relation.prop_type_invalid", ploc, "relation property %q type %q is not a supported logical type", rp.Name, rp.Type)
			}
			checkStructRefClosure(m, ploc, "relation.prop_struct", rp.Type, rp.StructRef, r)
		}

		seenIDProps := make(map[string]struct{}, len(rel.IdentityProps))
		for _, idp := range rel.IdentityProps {
			if _, dup := seenIDProps[idp]; dup {
				r.add(SeverityError, "relation.identity_prop_duplicate", loc+".identity_props", "duplicate identity_prop %q", idp)
				continue
			}
			seenIDProps[idp] = struct{}{}
			rp, exists := propByName[idp]
			if !exists {
				r.add(SeverityError, "relation.identity_prop_dangling", loc+".identity_props",
					"identity_prop %q is not declared in relation %q properties", idp, rel.Type)
				continue
			}
			if !rp.Required {
				r.add(SeverityWarning, "relation.identity_prop_optional", loc+".identity_props",
					"identity_prop %q on relation %q is not marked required=true; missing values may collide edge IDs", idp, rel.Type)
			}
		}

		checkTruthPolicy(loc+".truth_policy", rel.TruthPolicy, materialCodes, allMappingKeys, r)
	}
}

func checkActions(m *schema.OntologyModel, r *ModelValidationReport) {
	for i, action := range m.Actions {
		loc := fmt.Sprintf("actions[%d]", i)
		if action.ID != "" {
			loc = "action." + action.ID
		}
		if action.TargetEntity != "" && !m.IsEntityOrInterface(action.TargetEntity) {
			// Host states are not graph entities. Only explicitly declared
			// enum transitions on one unambiguous host type may target them.
			if err := checkHostTransitions(m, action); err != nil {
				r.add(SeverityError, "action.target_entity_dangling", loc,
					"target_entity %q is not a declared entity, interface or supported host transition: %v", action.TargetEntity, err)
			}
		}
	}
}
