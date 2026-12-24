package modelcheck

import (
	"fmt"
	"sort"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func modelUsesVerificationPrimitives(m *schema.OntologyModel) bool {
	if len(m.MaterialCatalog) > 0 || len(m.SlotProfiles) > 0 {
		return true
	}
	for _, et := range m.EntityTypes {
		for _, pd := range et.Properties {
			if pd.TruthPolicy != nil {
				return true
			}
		}
		for _, f := range et.Features {
			if f.TruthPolicy != nil {
				return true
			}
		}
		for _, bm := range et.BoundMappings {
			if len(bm.FieldProofs) > 0 {
				return true
			}
		}
	}
	for _, rel := range m.Relations {
		if rel.TruthPolicy != nil {
			return true
		}
	}
	return false
}

func countPrimaryDomainEntities(entities map[string]schema.EntityTypeDef) int {
	count := 0
	for _, et := range entities {
		switch et.ObjectKind {
		case schema.ObjectKindDict, schema.ObjectKindDomain, schema.ObjectKindOperational:
			// 受控字典、分类类目与作业运营对象不计入主业务领域实体上限。
			continue
		default:
			count++
		}
	}
	return count
}

func collectAllMappingKeys(m *schema.OntologyModel) map[string]schema.SourceMappingDef {
	all := make(map[string]schema.SourceMappingDef)
	for _, ename := range sortedEntityNames(m.EntityTypes) {
		for _, bm := range m.EntityTypes[ename].BoundMappings {
			if bm.Key != "" {
				all[bm.Key] = bm
			}
		}
	}
	return all
}

func checkGovernanceAndEvidenceNodes(m *schema.OntologyModel, r *ModelValidationReport) {
	riskTier := ""
	if m.Governance != nil {
		riskTier = strings.TrimSpace(m.Governance.RiskTier)
	}
	if riskTier == "" && modelUsesVerificationPrimitives(m) {
		r.add(SeverityError, "governance.risk_tier_required", "governance.risk_tier",
			"governance.risk_tier is required when material_catalog, slot_profiles, truth_policy or field_proofs are declared")
	}

	isHighRisk := false
	if m.Governance != nil {
		switch riskTier {
		case "", schema.RiskTierAssist, schema.RiskTierOperational:
		case schema.RiskTierHighRiskDecision:
			isHighRisk = true
		default:
			r.add(SeverityError, "governance.risk_tier_invalid", "governance.risk_tier",
				"risk_tier %q must be one of %s/%s/%s",
				m.Governance.RiskTier, schema.RiskTierAssist, schema.RiskTierOperational, schema.RiskTierHighRiskDecision)
		}

		de := m.Governance.DomainEntities
		hasExplicitScale := de.RecommendedMin > 0 || de.RecommendedMax > 0 || de.MaxEntities > 0
		if hasExplicitScale || isHighRisk {
			effective := de
			defaults := schema.DefaultDomainEntityGovernance()
			if isHighRisk {
				if effective.RecommendedMin == 0 {
					effective.RecommendedMin = defaults.RecommendedMin
				}
				if effective.RecommendedMax == 0 {
					effective.RecommendedMax = defaults.RecommendedMax
				}
				if effective.MaxEntities == 0 {
					effective.MaxEntities = defaults.MaxEntities
				}
			}
			if effective.RecommendedMin > 0 && effective.RecommendedMax > 0 && effective.RecommendedMin > effective.RecommendedMax {
				r.add(SeverityError, "governance.domain_entities_range_invalid", "governance.domain_entities",
					"recommended_min (%d) cannot exceed recommended_max (%d)", effective.RecommendedMin, effective.RecommendedMax)
			}
			if effective.RecommendedMax > 0 && effective.MaxEntities > 0 && effective.RecommendedMax > effective.MaxEntities {
				r.add(SeverityError, "governance.domain_entities_range_invalid", "governance.domain_entities",
					"recommended_max (%d) cannot exceed max_entities (%d)", effective.RecommendedMax, effective.MaxEntities)
			}
			count := countPrimaryDomainEntities(m.EntityTypes)
			if effective.MaxEntities > 0 && count > effective.MaxEntities {
				r.add(SeverityError, "governance.domain_entities_exceeded", "entity_types",
					"domain has %d primary entity_types (excluding dict/domain), exceeding max_entities=%d; merge role variants via Interfaces/PropertyGroups and move operational tickets out of domain entities",
					count, effective.MaxEntities)
			} else if effective.RecommendedMax > 0 && count > effective.RecommendedMax {
				r.add(SeverityWarning, "governance.domain_entities_above_recommended", "entity_types",
					"domain has %d primary entity_types, above recommended_max=%d; check for role bloat", count, effective.RecommendedMax)
			}
			if effective.RecommendedMin > 0 && count > 0 && count < effective.RecommendedMin {
				r.add(SeverityWarning, "governance.domain_entities_below_recommended", "entity_types",
					"domain has %d primary entity_types, below recommended_min=%d", count, effective.RecommendedMin)
			}
		}
	}

	if len(m.EvidenceNodes) > 0 {
		if isHighRisk {
			r.add(SeverityError, "evidence_node.forbidden_in_high_risk", "evidence_nodes",
				"evidence_nodes (%d declared) are forbidden in %s models to prevent reification explosion; embed SourceAnchor Struct and manage files via operational DocumentArtifact",
				len(m.EvidenceNodes), schema.RiskTierHighRiskDecision)
		} else {
			r.add(SeverityWarning, "evidence_node.deprecated_reification", "evidence_nodes",
				"evidence_nodes is deprecated; reifying document chunks as graph nodes causes graph explosion, migrate to embedded SourceAnchor Struct")
		}
	}

	// 高风险严肃核验域采用冲突策略白名单门禁：禁止 latest_wins、空值或未知回退策略静默覆盖冲突数据。
	if isHighRisk {
		names := sortedEntityNames(m.EntityTypes)
		for _, ename := range names {
			et := m.EntityTypes[ename]
			if et.ObjectKind == schema.ObjectKindDict || et.ObjectKind == schema.ObjectKindOperational {
				continue
			}
			loc := fmt.Sprintf("entity.%s.conflict_strategy", ename)
			if et.ConflictStrategy == schema.ConflictStrategyLatestWins {
				r.add(SeverityError, "truth_policy.latest_wins_forbidden", loc,
					"conflict_strategy=\"latest_wins\" is forbidden in %s models; use conflict_gap, human_review, no_override or truth_policy",
					schema.RiskTierHighRiskDecision)
			} else if !schema.IsSafeHighRiskConflictStrategy(et.ConflictStrategy) {
				r.add(SeverityError, "truth_policy.conflict_strategy_unsafe", loc,
					"conflict_strategy %q is not permitted in %s models; explicitly declare one of conflict_gap/human_review/no_override/truth_policy",
					et.ConflictStrategy, schema.RiskTierHighRiskDecision)
			}
		}
	}
}

func checkStructTypes(m *schema.OntologyModel, r *ModelValidationReport) {
	builtins := schema.BuiltinStructTypes()
	names := make([]string, 0, len(m.StructTypes))
	for name := range m.StructTypes {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, sname := range names {
		sdef := m.StructTypes[sname]
		if strings.TrimSpace(sname) == "" {
			r.add(SeverityError, "struct.name_missing", "struct_types", "struct_type name cannot be empty")
			continue
		}
		loc := "struct_type." + sname
		if _, isBuiltin := builtins[sname]; isBuiltin {
			r.add(SeverityError, "struct.builtin_override_forbidden", loc,
				"struct_type %q is a platform built-in struct and cannot be overridden", sname)
			continue
		}
		if sdef.Builtin {
			r.add(SeverityError, "struct.builtin_flag_forbidden", loc+".builtin",
				"custom struct_type %q cannot set builtin=true; builtin is reserved for platform structs", sname)
		}
		if strings.TrimSpace(sdef.Alias) == "" {
			r.add(SeverityError, "struct.alias_missing", loc+".alias", "struct_type %q alias is required", sname)
		}
		if len(sdef.Fields) == 0 {
			r.add(SeverityError, "struct.fields_empty", loc, "struct_type %q must declare at least one field", sname)
			continue
		}
		fnames := make([]string, 0, len(sdef.Fields))
		for fname := range sdef.Fields {
			fnames = append(fnames, fname)
		}
		sort.Strings(fnames)
		for _, fname := range fnames {
			fdef := sdef.Fields[fname]
			floc := fmt.Sprintf("%s.field.%s", loc, fname)
			if strings.TrimSpace(fname) == "" {
				r.add(SeverityError, "struct.field_name_missing", loc, "struct field name cannot be empty")
				continue
			}
			if fdef.HasRetiredValueType() {
				r.add(SeverityError, "struct.field_value_type_retired", floc, "%v", schema.ErrValueTypeRetired)
			}
			if !schema.ValidStructFieldType(fdef.Type) {
				r.add(SeverityError, "struct.field_type_invalid", floc, "field type %q is not a supported scalar or struct type", fdef.Type)
				continue
			}
			if fdef.Type == "enum" && (fdef.Validation == nil || len(fdef.Validation.Enum) == 0) {
				r.add(SeverityError, "struct.enum_values_missing", floc+".validation.enum",
					"enum struct field %q requires non-empty validation.enum values", fname)
			}
			if err := schema.ValidateValidationDef(fdef.Validation); err != nil {
				r.add(SeverityError, "struct.field_validation_invalid", floc+".validation", "%v", err)
			}
			checkStructRefClosure(m, floc, "struct.field", fdef.Type, fdef.StructRef, r)
		}
	}

	// 检测复合值结构体的循环内嵌（Struct 是内联值而非指针图节点，严禁 A -> B -> A 递归环）。
	const (
		stateUnvisited = 0
		stateVisiting  = 1
		stateVisited   = 2
	)
	state := make(map[string]int, len(m.StructTypes))
	var dfs func(name string, stack []string)
	dfs = func(name string, stack []string) {
		state[name] = stateVisiting
		def, ok := m.StructTypes[name]
		if ok {
			fnames := make([]string, 0, len(def.Fields))
			for fn := range def.Fields {
				fnames = append(fnames, fn)
			}
			sort.Strings(fnames)
			for _, fn := range fnames {
				fd := def.Fields[fn]
				if !schema.IsStructTypeRef(fd.Type) || fd.StructRef == "" {
					continue
				}
				if _, isBuiltin := builtins[fd.StructRef]; isBuiltin {
					continue
				}
				if _, exists := m.StructTypes[fd.StructRef]; !exists {
					continue
				}
				switch state[fd.StructRef] {
				case stateVisiting:
					cyclePath := append(append([]string(nil), stack...), fd.StructRef)
					r.add(SeverityError, "struct.cyclic_nesting", "struct_type."+name,
						"cyclic struct nesting detected: %s", strings.Join(cyclePath, " -> "))
				case stateUnvisited:
					dfs(fd.StructRef, append(stack, fd.StructRef))
				}
			}
		}
		state[name] = stateVisited
	}
	for _, sname := range names {
		if _, isBuiltin := builtins[sname]; isBuiltin {
			continue
		}
		if state[sname] == stateUnvisited {
			dfs(sname, []string{sname})
		}
	}
}

func checkStructRefClosure(m *schema.OntologyModel, loc, codePrefix, typeName, structRef string, r *ModelValidationReport) {
	if schema.IsStructTypeRef(typeName) {
		if strings.TrimSpace(structRef) == "" {
			r.add(SeverityError, codePrefix+"_ref_missing", loc, "type=%s requires struct_ref", typeName)
			return
		}
		if _, ok := schema.ResolveStructType(m.StructTypes, structRef); !ok {
			r.add(SeverityError, codePrefix+"_ref_dangling", loc, "struct_ref %q is neither a built-in nor a declared struct_type", structRef)
		}
		return
	}
	if strings.TrimSpace(structRef) != "" {
		r.add(SeverityError, codePrefix+"_ref_unexpected", loc, "struct_ref %q is only valid when type is struct or struct[], got %q", structRef, typeName)
	}
}

func checkPropertyRetiredValueType(loc, codePrefix string, hasRetired bool, r *ModelValidationReport) {
	if hasRetired {
		r.add(SeverityError, codePrefix+".value_type_retired", loc, "%v", schema.ErrValueTypeRetired)
	}
}

func checkInterfaces(m *schema.OntologyModel, r *ModelValidationReport) {
	seen := make(map[string]struct{}, len(m.Interfaces))
	for i, iface := range m.Interfaces {
		loc := fmt.Sprintf("interfaces[%d]", i)
		if strings.TrimSpace(iface.Name) == "" {
			r.add(SeverityError, "interface.name_missing", loc, "interface name is required")
			continue
		}
		loc = "interface." + iface.Name
		if _, dup := seen[iface.Name]; dup {
			r.add(SeverityError, "interface.name_duplicate", loc, "duplicate interface name %q", iface.Name)
		}
		seen[iface.Name] = struct{}{}
		if _, shadows := m.EntityTypes[iface.Name]; shadows {
			r.add(SeverityError, "interface.name_shadows_entity", loc,
				"interface %q cannot share the same name as an existing entity_type", iface.Name)
		}

		sharedProps := make(map[string]schema.InterfacePropDef, len(iface.SharedProperties))
		for pi, sp := range iface.SharedProperties {
			ploc := fmt.Sprintf("%s.shared_properties[%d]", loc, pi)
			if strings.TrimSpace(sp.Name) == "" {
				r.add(SeverityError, "interface.prop_name_missing", ploc, "shared property name is required")
				continue
			}
			ploc = fmt.Sprintf("%s.shared_property.%s", loc, sp.Name)
			if _, dup := sharedProps[sp.Name]; dup {
				r.add(SeverityError, "interface.prop_duplicate", loc, "duplicate shared property %q", sp.Name)
			}
			checkPropertyRetiredValueType(ploc, "interface.prop", sp.HasRetiredValueType(), r)
			if err := schema.ValidateValidationDef(sp.Validation); err != nil {
				r.add(SeverityError, "interface.prop_validation_invalid", ploc+".validation", "%v", err)
			}
			if strings.TrimSpace(sp.Type) == "" {
				r.add(SeverityError, "interface.prop_type_missing", ploc, "shared property %q type is required", sp.Name)
			} else if !schema.ValidPropertyType(sp.Type) {
				r.add(SeverityError, "interface.prop_type_invalid", ploc, "shared property %q type %q is invalid", sp.Name, sp.Type)
			} else {
				checkStructRefClosure(m, ploc, "interface.prop_struct", sp.Type, sp.StructRef, r)
			}
			sharedProps[sp.Name] = sp
		}

		implSeen := make(map[string]struct{}, len(iface.Implementations))
		for ii, impl := range iface.Implementations {
			iloc := fmt.Sprintf("%s.implementations[%d]", loc, ii)
			if strings.TrimSpace(impl.EntityType) == "" {
				r.add(SeverityError, "interface.impl_entity_missing", iloc, "implementation entity_type is required")
				continue
			}
			if _, dup := implSeen[impl.EntityType]; dup {
				r.add(SeverityError, "interface.impl_entity_duplicate", iloc, "entity_type %q implements interface %q more than once", impl.EntityType, iface.Name)
			}
			implSeen[impl.EntityType] = struct{}{}
			et, ok := m.EntityTypes[impl.EntityType]
			if !ok {
				r.add(SeverityError, "interface.impl_entity_dangling", iloc, "implementation entity_type %q is not declared", impl.EntityType)
				continue
			}
			if err := et.NormalizeObjectFeatures(); err != nil {
				// 特征词汇冲突在 checkEntities 中统一报 entity.feature_vocabulary_conflict，此处跳过以免基于未合并视图误报。
				continue
			}

			for _, sp := range iface.SharedProperties {
				if strings.TrimSpace(sp.Name) == "" {
					continue
				}
				targetProp := impl.PropertyBindings[sp.Name]
				if targetProp == "" {
					if _, sameNameExists := et.Properties[sp.Name]; sameNameExists {
						targetProp = sp.Name
					}
				}
				if targetProp == "" {
					if sp.Required {
						r.add(SeverityError, "interface.binding_missing", iloc,
							"entity_type %q does not bind required interface property %q", impl.EntityType, sp.Name)
					}
					continue
				}
				targetDef, exists := et.Properties[targetProp]
				if !exists {
					r.add(SeverityError, "interface.binding_dangling", iloc,
						"property_bindings[%q] -> %q is not a declared property of %s", sp.Name, targetProp, impl.EntityType)
				} else if sp.Type != "" && targetDef.Type != "" && !schema.CompatibleInterfacePropertyTypes(sp.Type, sp.StructRef, targetDef.Type, targetDef.StructRef) {
					r.add(SeverityError, "interface.binding_type_mismatch", iloc,
						"property_bindings[%q] -> %s.%s type %q is incompatible with interface property type %q", sp.Name, impl.EntityType, targetProp, targetDef.Type, sp.Type)
				}
			}

			bindingKeys := make([]string, 0, len(impl.PropertyBindings))
			for k := range impl.PropertyBindings {
				bindingKeys = append(bindingKeys, k)
			}
			sort.Strings(bindingKeys)
			for _, sharedKey := range bindingKeys {
				if _, ok := sharedProps[sharedKey]; !ok {
					r.add(SeverityError, "interface.binding_unknown_shared_prop", iloc,
						"property_bindings key %q is not declared in interface %s shared_properties", sharedKey, iface.Name)
				}
			}
		}
	}
}

func checkMaterialCatalogAndSlotProfiles(m *schema.OntologyModel, logicIDs map[string]struct{}, r *ModelValidationReport) (map[string]struct{}, map[string]struct{}) {
	materialCodes := make(map[string]struct{}, len(m.MaterialCatalog))
	for i, mat := range m.MaterialCatalog {
		loc := fmt.Sprintf("material_catalog[%d]", i)
		if strings.TrimSpace(mat.Code) == "" {
			r.add(SeverityError, "material.code_missing", loc, "material code is required")
			continue
		}
		loc = "material." + mat.Code
		if _, dup := materialCodes[mat.Code]; dup {
			r.add(SeverityError, "material.code_duplicate", loc, "duplicate material code %q", mat.Code)
		}
		materialCodes[mat.Code] = struct{}{}
		if strings.TrimSpace(mat.Name) == "" {
			r.add(SeverityError, "material.name_missing", loc, "material %q name is required", mat.Code)
		}
		if mat.MaxAgeDays < 0 {
			r.add(SeverityError, "material.max_age_invalid", loc, "material %q max_age_days cannot be negative (%d)", mat.Code, mat.MaxAgeDays)
		}
	}

	relationTypes := make(map[string]struct{}, len(m.Relations))
	for _, rel := range m.Relations {
		if rel.Type != "" {
			relationTypes[rel.Type] = struct{}{}
		}
	}
	propertyGroupSlotRefs := make(map[string]map[string]struct{})
	for ename, et := range m.EntityTypes {
		for _, pg := range et.PropertyGroups {
			if pg.Key == "" {
				continue
			}
			refKey := ename + "." + pg.Key
			refs := make(map[string]struct{}, len(pg.SlotProfileRefs))
			for _, sref := range pg.SlotProfileRefs {
				refs[sref] = struct{}{}
			}
			propertyGroupSlotRefs[refKey] = refs
		}
	}

	slotIDs := make(map[string]struct{}, len(m.SlotProfiles))
	for i, sp := range m.SlotProfiles {
		loc := fmt.Sprintf("slot_profiles[%d]", i)
		if strings.TrimSpace(sp.ID) == "" {
			r.add(SeverityError, "slot_profile.id_missing", loc, "slot_profile id is required")
			continue
		}
		loc = "slot_profile." + sp.ID
		if _, dup := slotIDs[sp.ID]; dup {
			r.add(SeverityError, "slot_profile.id_duplicate", loc, "duplicate slot_profile id %q", sp.ID)
		}
		slotIDs[sp.ID] = struct{}{}
		if strings.TrimSpace(sp.Name) == "" {
			r.add(SeverityError, "slot_profile.name_missing", loc, "slot_profile %q name is required", sp.ID)
		}

		switch sp.TargetKind {
		case schema.SlotTargetEntity:
			if _, ok := m.EntityTypes[sp.TargetRef]; !ok {
				r.add(SeverityError, "slot_profile.target_dangling", loc, "target entity_type %q is not declared", sp.TargetRef)
			}
		case schema.SlotTargetInterface:
			if _, ok := m.InterfaceByName(sp.TargetRef); !ok {
				r.add(SeverityError, "slot_profile.target_dangling", loc, "target interface %q is not declared", sp.TargetRef)
			}
		case schema.SlotTargetPropertyGroup:
			groupSlots, ok := propertyGroupSlotRefs[sp.TargetRef]
			if !ok {
				r.add(SeverityError, "slot_profile.target_dangling", loc, "target property_group %q (expected EntityType.GroupKey) is not declared", sp.TargetRef)
			} else if _, linked := groupSlots[sp.ID]; !linked {
				r.add(SeverityWarning, "slot_profile.property_group_unlinked", loc,
					"slot_profile %q targets property_group %q, but that group's slot_profile_refs does not list %q",
					sp.ID, sp.TargetRef, sp.ID)
			}
		case schema.SlotTargetRelationRole:
			if _, ok := relationTypes[sp.TargetRef]; !ok {
				r.add(SeverityError, "slot_profile.target_dangling", loc, "target relation %q is not declared", sp.TargetRef)
			}
			if sp.RelationEndpoint != "source" && sp.RelationEndpoint != "target" {
				r.add(SeverityError, "slot_profile.endpoint_invalid", loc,
					"target_kind=relation_role requires relation_endpoint to be \"source\" or \"target\", got %q", sp.RelationEndpoint)
			}
		default:
			r.add(SeverityError, "slot_profile.target_kind_invalid", loc,
				"target_kind %q must be one of entity/interface/property_group/relation_role", sp.TargetKind)
		}

		for _, mcode := range sp.RequiredMaterials {
			if _, ok := materialCodes[mcode]; !ok {
				r.add(SeverityError, "slot_profile.material_dangling", loc, "required_material %q is not declared in material_catalog", mcode)
			}
		}
		for _, mcode := range sp.OptionalMaterials {
			if _, ok := materialCodes[mcode]; !ok {
				r.add(SeverityError, "slot_profile.material_dangling", loc, "optional_material %q is not declared in material_catalog", mcode)
			}
		}
		for _, lref := range sp.LogicRefs {
			if _, ok := logicIDs[lref]; !ok {
				r.add(SeverityError, "slot_profile.logic_dangling", loc, "logic_ref %q is not a declared logic id", lref)
			}
		}
	}
	return materialCodes, slotIDs
}

func checkTruthPolicy(loc string, tp *schema.TruthPolicyDef, materialCodes map[string]struct{}, mappingKeys map[string]schema.SourceMappingDef, r *ModelValidationReport) {
	if tp == nil {
		return
	}
	switch tp.ResolutionStrategy {
	case "", schema.TruthResolutionPriorityWithCheck, schema.TruthResolutionConservativeMax, schema.TruthResolutionExactConsensus:
	default:
		r.add(SeverityError, "truth_policy.strategy_invalid", loc+".resolution_strategy",
			"resolution_strategy %q must be priority_with_check, conservative_max or exact_consensus", tp.ResolutionStrategy)
	}
	switch tp.AdjudicationMode {
	case "", schema.AdjudicationAutoIfAnchored, schema.AdjudicationHumanConfirm, schema.AdjudicationHumanOnly:
	default:
		r.add(SeverityError, "truth_policy.adjudication_invalid", loc+".adjudication_mode",
			"adjudication_mode %q must be auto_if_anchored, human_confirm or human_only", tp.AdjudicationMode)
	}
	if err := schema.ValidateDecimalThreshold(tp.DeviationThreshold); err != nil {
		r.add(SeverityError, "truth_policy.threshold_invalid", loc+".deviation_threshold", "%v", err)
	}
	if tp.MaxSourceAgeDays < 0 {
		r.add(SeverityError, "truth_policy.max_age_invalid", loc+".max_source_age_days",
			"max_source_age_days cannot be negative (%d)", tp.MaxSourceAgeDays)
	}
	for _, src := range tp.AuthorityOrder {
		_, inMaterials := materialCodes[src]
		_, inMappings := mappingKeys[src]
		if !inMaterials && !inMappings {
			r.add(SeverityError, "truth_policy.authority_source_unknown", loc+".authority_order",
				"authority_order source %q is neither in material_catalog nor in declared bound_mappings", src)
		}
	}
}

func checkEntityVerificationExtensions(
	m *schema.OntologyModel,
	ename string,
	et *schema.EntityTypeDef,
	mappingKeys map[string]schema.SourceMappingDef,
	materialCodes, slotIDs map[string]struct{},
	r *ModelValidationReport,
) {
	pnames := make([]string, 0, len(et.Properties))
	for pname := range et.Properties {
		pnames = append(pnames, pname)
	}
	sort.Strings(pnames)
	for _, pname := range pnames {
		pd := et.Properties[pname]
		ploc := fmt.Sprintf("entity.%s.property.%s", ename, pname)
		if pd.Type != "" && !schema.ValidPropertyType(pd.Type) {
			r.add(SeverityError, "property.type_invalid", ploc, "property type %q is not a supported logical type", pd.Type)
		}
		if err := schema.ValidateValidationDef(pd.Validation); err != nil {
			r.add(SeverityError, "property.validation_invalid", ploc+".validation", "%v", err)
		}
		checkStructRefClosure(m, ploc, "property.struct", pd.Type, pd.StructRef, r)
		checkPropertyRetiredValueType(ploc, "property", pd.HasRetiredValueType(), r)
		checkTruthPolicy(ploc+".truth_policy", pd.TruthPolicy, materialCodes, mappingKeys, r)
	}

	// 校验按需激活属性组 PropertyGroups
	groupKeys := make(map[string]struct{}, len(et.PropertyGroups))
	for gi, pg := range et.PropertyGroups {
		gloc := fmt.Sprintf("entity.%s.property_groups[%d]", ename, gi)
		if strings.TrimSpace(pg.Key) == "" {
			r.add(SeverityError, "property_group.key_missing", gloc, "property_group key is required")
			continue
		}
		gloc = fmt.Sprintf("entity.%s.property_group.%s", ename, pg.Key)
		if _, dup := groupKeys[pg.Key]; dup {
			r.add(SeverityError, "property_group.key_duplicate", gloc, "duplicate property_group key %q on %s", pg.Key, ename)
		}
		groupKeys[pg.Key] = struct{}{}
		if strings.TrimSpace(pg.ActivateWhen) == "" {
			r.add(SeverityError, "property_group.activate_when_missing", gloc+".activate_when", "activate_when expression is required")
		}
		if len(pg.Properties) == 0 {
			r.add(SeverityError, "property_group.properties_empty", gloc+".properties", "property_group %q must include at least one property", pg.Key)
		}
		inGroup := make(map[string]struct{}, len(pg.Properties))
		for _, propKey := range pg.Properties {
			inGroup[propKey] = struct{}{}
			if _, ok := et.Properties[propKey]; !ok {
				r.add(SeverityError, "property_group.property_dangling", gloc+".properties",
					"property %q is not declared on entity %s", propKey, ename)
			}
		}
		for _, reqKey := range pg.RequiredOnActive {
			pd, exists := et.Properties[reqKey]
			if !exists {
				r.add(SeverityError, "property_group.property_dangling", gloc+".required_on_active",
					"required_on_active property %q is not declared on entity %s", reqKey, ename)
				continue
			}
			if _, ok := inGroup[reqKey]; !ok {
				r.add(SeverityError, "property_group.required_not_in_group", gloc+".required_on_active",
					"required_on_active property %q must also be listed in property_group %q properties", reqKey, pg.Key)
			}
			if pd.Required {
				r.add(SeverityWarning, "property_group.already_globally_required", gloc+".required_on_active",
					"property %q is already globally required=true on %s; conditional required_on_active is redundant and will block inactive instances", reqKey, ename)
			}
		}
		for _, sref := range pg.SlotProfileRefs {
			if _, ok := slotIDs[sref]; !ok {
				r.add(SeverityError, "property_group.slot_profile_dangling", gloc+".slot_profile_refs",
					"slot_profile_ref %q is not declared in slot_profiles", sref)
			}
		}
	}

	// 校验目标同构映射 TargetBindings 及证面三级证明力映射 FieldProofs
	dictKeys := make(map[string]struct{}, len(m.Dictionaries))
	for _, d := range m.Dictionaries {
		if d.Key != "" {
			dictKeys[d.Key] = struct{}{}
		}
	}
	for _, bs := range et.BoundMappings {
		if len(bs.TargetBindings) > 0 {
			checkTargetBindings(m, ename, et, bs.Key, bs.TargetBindings, dictKeys, r)
		}
		if len(bs.FieldProofs) == 0 {
			continue
		}
		mloc := fmt.Sprintf("entity.%s.bound_source.%s.field_proofs", ename, bs.Key)
		srcFields := make([]string, 0, len(bs.FieldProofs))
		for sf := range bs.FieldProofs {
			srcFields = append(srcFields, sf)
		}
		sort.Strings(srcFields)
		for _, srcField := range srcFields {
			fp := bs.FieldProofs[srcField]
			floc := mloc + "." + srcField
			if strings.TrimSpace(fp.TargetField) == "" {
				r.add(SeverityError, "mapping.field_proof_target_missing", floc, "target_field is required for field_proof %q", srcField)
				continue
			}
			switch fp.ProofLevel {
			case schema.ProofLevelDirect:
				if _, ok := et.Properties[fp.TargetField]; !ok {
					r.add(SeverityError, "mapping.field_proof_dangling", floc,
						"direct_proof %q -> %q target is not a property of %s", srcField, fp.TargetField, ename)
				}
			case schema.ProofLevelClueOnly:
				if len(fp.RequiresCorroboration) == 0 {
					r.add(SeverityWarning, "mapping.clue_missing_corroboration", floc,
						"clue_only field %q should declare requires_corroboration sources (e.g. M06 identity card)", srcField)
				} else {
					for _, csrc := range fp.RequiresCorroboration {
						_, inMat := materialCodes[csrc]
						_, inMap := mappingKeys[csrc]
						if !inMat && !inMap {
							r.add(SeverityError, "mapping.corroboration_source_unknown", floc,
								"corroboration source %q is neither in material_catalog nor in entity bound_mappings", csrc)
						}
					}
				}
			case schema.ProofLevelArtifactMetadata:
				if _, pollutes := et.Properties[fp.TargetField]; pollutes {
					r.add(SeverityError, "mapping.artifact_meta_pollutes_entity", floc,
						"artifact_metadata %q targets domain entity property %s.%s; document metadata must land on operational DocumentArtifact",
						srcField, ename, fp.TargetField)
				}
			default:
				r.add(SeverityError, "mapping.proof_level_invalid", floc,
					"proof_level %q must be direct_proof, clue_only or artifact_metadata", fp.ProofLevel)
			}
		}
	}
}

func checkTargetBindings(
	m *schema.OntologyModel,
	ename string,
	et *schema.EntityTypeDef,
	mappingKey string,
	bindings map[string]schema.FieldBindingDef,
	dictKeys map[string]struct{},
	r *ModelValidationReport,
) {
	mloc := fmt.Sprintf("entity.%s.bound_source.%s.target_bindings", ename, mappingKey)
	targetKeys := make([]string, 0, len(bindings))
	for tk := range bindings {
		targetKeys = append(targetKeys, tk)
	}
	sort.Strings(targetKeys)
	for _, tk := range targetKeys {
		b := bindings[tk]
		bloc := mloc + "." + tk
		pd, exists := et.Properties[tk]
		if !exists {
			r.add(SeverityError, "mapping.target_binding_dangling", bloc,
				"target_binding %q is not a declared property on %s", tk, ename)
			continue
		}
		checkFieldBindingNode(m, bloc, pd.Type, pd.StructRef, b, dictKeys, r)
	}
}

func checkFieldBindingNode(
	m *schema.OntologyModel,
	loc, typeName, structRef string,
	b schema.FieldBindingDef,
	dictKeys map[string]struct{},
	r *ModelValidationReport,
) {
	if !schema.ValidNormalizer(b.Normalizer) {
		r.add(SeverityError, "mapping.normalizer_invalid", loc+".normalizer",
			"normalizer %q is not in the platform whitelist", b.Normalizer)
	}
	if b.DictRef != "" {
		if _, ok := dictKeys[b.DictRef]; !ok {
			r.add(SeverityError, "mapping.dict_ref_dangling", loc+".dict_ref",
				"dict_ref %q is not declared in model dictionaries", b.DictRef)
		}
	}
	col := strings.TrimSpace(b.Column)
	if typeName == schema.ValueTypeStruct {
		if col != "" && len(b.Fields) > 0 {
			r.add(SeverityError, "mapping.struct_ambiguous_binding", loc,
				"struct binding cannot declare both top-level column %q and fields subtree", col)
			return
		}
		if col == "" && len(b.Fields) == 0 {
			r.add(SeverityError, "mapping.struct_binding_empty", loc,
				"struct binding must declare either a struct column or fields subtree")
			return
		}
		if len(b.Fields) > 0 {
			sdef, ok := schema.ResolveStructType(m.StructTypes, structRef)
			if !ok {
				return
			}
			subKeys := make([]string, 0, len(b.Fields))
			for sk := range b.Fields {
				subKeys = append(subKeys, sk)
			}
			sort.Strings(subKeys)
			for _, sk := range subKeys {
				subLoc := loc + ".fields." + sk
				subBind := b.Fields[sk]
				fdef, declared := sdef.Fields[sk]
				if !declared {
					if !schema.ValidNormalizer(subBind.Normalizer) {
						r.add(SeverityError, "mapping.normalizer_invalid", subLoc+".normalizer",
							"normalizer %q is not in the platform whitelist", subBind.Normalizer)
					}
					if subBind.DictRef != "" {
						if _, ok := dictKeys[subBind.DictRef]; !ok {
							r.add(SeverityError, "mapping.dict_ref_dangling", subLoc+".dict_ref",
								"dict_ref %q is not declared in model dictionaries", subBind.DictRef)
						}
					}
					r.add(SeverityError, "mapping.struct_field_unknown", subLoc,
						"field %q is not declared on struct %s", sk, structRef)
					continue
				}
				checkFieldBindingNode(m, subLoc, fdef.Type, fdef.StructRef, subBind, dictKeys, r)
			}
			reqNames := make([]string, 0, len(sdef.Fields))
			for fn, fd := range sdef.Fields {
				if fd.Required {
					reqNames = append(reqNames, fn)
				}
			}
			sort.Strings(reqNames)
			for _, fn := range reqNames {
				sb, covered := b.Fields[fn]
				if !covered || (strings.TrimSpace(sb.Column) == "" && sb.Default == nil && len(sb.Fields) == 0) {
					r.add(SeverityError, "mapping.struct_required_field_missing", loc+".fields."+fn,
						"required struct field %s.%s must be bound to a column, default, or nested fields", structRef, fn)
				}
			}
		}
		return
	}
	// Scalar or array leaf binding
	if len(b.Fields) > 0 {
		r.add(SeverityError, "mapping.scalar_fields_forbidden", loc+".fields",
			"non-struct target of type %q cannot declare fields subtree", typeName)
		return
	}
	if col == "" && b.Default == nil {
		r.add(SeverityError, "mapping.leaf_source_missing", loc,
			"binding must specify column or default value")
	}
}

func sortedEntityNames(entities map[string]schema.EntityTypeDef) []string {
	out := make([]string, 0, len(entities))
	for name := range entities {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
