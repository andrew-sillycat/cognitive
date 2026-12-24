package modelcheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func checkOperationalNamespace(m *schema.OntologyModel, r *ModelValidationReport) {
	isHighRisk := m.Governance != nil && strings.TrimSpace(m.Governance.RiskTier) == schema.RiskTierHighRiskDecision

	// 1. 平台四大标准作业对象保留名防遮蔽：禁止 EntityTypes / Interfaces / StructTypes 同名定义。
	for _, ename := range sortedEntityNames(m.EntityTypes) {
		loc := "entity." + ename
		if schema.IsReservedOperationalTypeName(ename) {
			r.add(SeverityError, "operational.reserved_type_shadowed", loc,
				"entity_type %q is a reserved platform operational object (%s/%s/%s/%s) and cannot be declared in domain entity_types",
				ename, schema.OperationalTypeDDCase, schema.OperationalTypeDocumentArtifact, schema.OperationalTypeIssueAlert, schema.OperationalTypeChangeProposal)
		}
		et := m.EntityTypes[ename]
		if !schema.ValidObjectKind(et.ObjectKind) {
			r.add(SeverityError, "entity.object_kind_invalid", loc+".object_kind",
				"object_kind %q must be one of entity/domain/dict/operational", et.ObjectKind)
			continue
		}
		if et.ObjectKind == schema.ObjectKindOperational {
			if isHighRisk {
				r.add(SeverityError, "operational.domain_entity_forbidden_in_high_risk", loc+".object_kind",
					"entity_type %q sets object_kind=\"operational\" inside domain entity_types, which is forbidden in %s models; use platform operational namespace instead",
					ename, schema.RiskTierHighRiskDecision)
			}
			for pi, proj := range et.Projections {
				if proj.Target == schema.ProjectionGraph && proj.Mode != schema.ProjectionNone {
					r.add(SeverityError, "operational.graph_projection_forbidden",
						fmt.Sprintf("%s.projections[%d]", loc, pi),
						"operational object %q is physically isolated from customer business graph and cannot project to graph (mode=%q)",
						ename, proj.Mode)
				}
			}
		}
	}

	for i, iface := range m.Interfaces {
		if schema.IsReservedOperationalTypeName(iface.Name) {
			r.add(SeverityError, "operational.reserved_type_shadowed",
				fmt.Sprintf("interfaces[%d]", i),
				"interface %q collides with reserved platform operational object name", iface.Name)
		}
	}

	structNames := make([]string, 0, len(m.StructTypes))
	for sname := range m.StructTypes {
		structNames = append(structNames, sname)
	}
	slices.Sort(structNames)
	for _, sname := range structNames {
		if schema.IsReservedOperationalTypeName(sname) {
			r.add(SeverityError, "operational.reserved_type_shadowed",
				"struct_type."+sname,
				"struct_type %q collides with reserved platform operational object name", sname)
		}
	}

	// 2. 商业图谱关系端点物理隔离：禁止任何 RelationDef 直接或经由 Interface 连接到 operational 对象或保留作业对象。
	relByType := make(map[string]schema.RelationDef, len(m.Relations))
	for i, rel := range m.Relations {
		loc := fmt.Sprintf("relations[%d]", i)
		if rel.Type != "" {
			loc = "relation." + rel.Type
			relByType[rel.Type] = rel
		}
		checkRelationOperationalIsolation(m, loc+".source", collectRelationTargets(rel.SourceEntity, rel.SourceTypes), r)
		checkRelationOperationalIsolation(m, loc+".target", collectRelationTargets(rel.TargetEntity, rel.TargetTypes), r)
	}

	// 3. ActionGovernance.AllowedActorKinds 闭合与高风险免批拦截。
	for i, action := range m.Actions {
		loc := fmt.Sprintf("actions[%d]", i)
		if action.ID != "" {
			loc = "action." + action.ID
		}
		seenKinds := make(map[string]struct{}, len(action.Governance.AllowedActorKinds))
		hasAgent := false
		for _, kind := range action.Governance.AllowedActorKinds {
			trimmed := strings.TrimSpace(kind)
			if !schema.ValidActorKind(trimmed) {
				r.add(SeverityError, "action.actor_kind_invalid", loc+".governance.allowed_actor_kinds",
					"allowed_actor_kind %q must be one of %s/%s/%s",
					kind, schema.ActorKindPipeline, schema.ActorKindAgent, schema.ActorKindHuman)
				continue
			}
			if _, dup := seenKinds[trimmed]; dup {
				r.add(SeverityError, "action.actor_kind_duplicate", loc+".governance.allowed_actor_kinds",
					"duplicate allowed_actor_kind %q", trimmed)
				continue
			}
			seenKinds[trimmed] = struct{}{}
			if trimmed == schema.ActorKindAgent {
				hasAgent = true
			}
		}
		if isHighRisk && !action.Governance.RequiresApproval {
			if len(action.Governance.AllowedActorKinds) == 0 {
				r.add(SeverityError, "action.l3_actor_kinds_required", loc+".governance.allowed_actor_kinds",
					"action %q has requires_approval=false in %s models and must explicitly declare allowed_actor_kinds (excluding %q)",
					action.ID, schema.RiskTierHighRiskDecision, schema.ActorKindAgent)
			} else if hasAgent {
				r.add(SeverityError, "action.l3_agent_without_approval_forbidden", loc+".governance",
					"action %q allows actor_kind=%q with requires_approval=false, which is forbidden in %s models",
					action.ID, schema.ActorKindAgent, schema.RiskTierHighRiskDecision)
			}
		}
	}

	// 4. OperationalSpecDef 策略声明闭合校验。
	if m.Operational == nil {
		return
	}
	op := m.Operational
	for i, code := range op.CasePolicy.RequiredMaterials {
		if strings.TrimSpace(code) == "" || slices.Contains(op.CasePolicy.RequiredMaterials[:i], code) || !slices.ContainsFunc(m.MaterialCatalog, func(m schema.MaterialSpecDef) bool { return m.Code == code }) {
			r.add(SeverityError, "operational.required_material_invalid", "operational.case_policy.required_materials", "unknown or duplicate required material %q", code)
		}
	}
	switch op.CasePolicy.IsolationScope {
	case "", schema.CaseIsolationTenant, schema.CaseIsolationBranchOrg:
	default:
		r.add(SeverityError, "operational.isolation_scope_invalid", "operational.case_policy.isolation_scope",
			"isolation_scope %q must be %q or %q",
			op.CasePolicy.IsolationScope, schema.CaseIsolationTenant, schema.CaseIsolationBranchOrg)
	}

	if isHighRisk {
		if op.CasePolicy.IsolationScope == schema.CaseIsolationTenant {
			r.add(SeverityWarning, "operational.l3_tenant_isolation_weak", "operational.case_policy.isolation_scope",
				"isolation_scope=%q is broader than recommended %q for %s models",
				schema.CaseIsolationTenant, schema.CaseIsolationBranchOrg, schema.RiskTierHighRiskDecision)
		}
		if !op.CasePolicy.RequireSoDReviewer {
			r.add(SeverityWarning, "operational.l3_sod_forced", "operational.case_policy.require_sod_reviewer",
				"require_sod_reviewer is fail-closed forced to true at runtime for %s models", schema.RiskTierHighRiskDecision)
		}
		if !op.ProposalPolicy.EnforceProposalWriteGate {
			r.add(SeverityWarning, "operational.l3_write_gate_forced", "operational.proposal_policy.enforce_proposal_write_gate",
				"enforce_proposal_write_gate is fail-closed forced to true at runtime for %s models", schema.RiskTierHighRiskDecision)
		}
	}

	if strings.TrimSpace(op.IssuePolicy.HighWaiverRateThreshold) != "" {
		if err := schema.ValidateDecimalThreshold(op.IssuePolicy.HighWaiverRateThreshold); err != nil {
			r.add(SeverityError, "operational.waiver_threshold_invalid", "operational.issue_policy.high_waiver_rate_threshold",
				"invalid high_waiver_rate_threshold: %v", err)
		}
	}

	seenRoles := make(map[string]struct{}, len(op.IssuePolicy.WaiverApproverRoles))
	for _, role := range op.IssuePolicy.WaiverApproverRoles {
		trimmed := strings.TrimSpace(role)
		if trimmed == "" {
			r.add(SeverityError, "operational.waiver_role_invalid", "operational.issue_policy.waiver_approver_roles",
				"waiver_approver_roles cannot contain empty role names")
			continue
		}
		if _, dup := seenRoles[trimmed]; dup {
			r.add(SeverityError, "operational.waiver_role_duplicate", "operational.issue_policy.waiver_approver_roles",
				"duplicate waiver approver role %q", trimmed)
			continue
		}
		seenRoles[trimmed] = struct{}{}
	}

	seenHumanRels := make(map[string]struct{}, len(op.ProposalPolicy.HumanOnlyRelations))
	for _, relName := range op.ProposalPolicy.HumanOnlyRelations {
		trimmed := strings.TrimSpace(relName)
		if trimmed == "" {
			r.add(SeverityError, "operational.human_only_relation_invalid", "operational.proposal_policy.human_only_relations",
				"human_only_relations cannot contain empty entries")
			continue
		}
		if _, dup := seenHumanRels[trimmed]; dup {
			r.add(SeverityError, "operational.human_only_relation_duplicate", "operational.proposal_policy.human_only_relations",
				"duplicate human_only_relation %q", trimmed)
			continue
		}
		seenHumanRels[trimmed] = struct{}{}
		relDef, ok := relByType[trimmed]
		if !ok {
			r.add(SeverityError, "operational.human_only_relation_dangling", "operational.proposal_policy.human_only_relations",
				"human_only_relation %q is not a declared relation", trimmed)
			continue
		}
		if relDef.LinkKind == schema.LinkKindDerivedClue {
			r.add(SeverityError, "operational.human_only_derived_clue_conflict", "operational.proposal_policy.human_only_relations",
				"relation %q has link_kind=derived_clue and cannot be listed in human_only_relations", trimmed)
		}
	}

	seenHumanProps := make(map[string]struct{}, len(op.ProposalPolicy.HumanOnlyProperties))
	for _, propRef := range op.ProposalPolicy.HumanOnlyProperties {
		trimmed := strings.TrimSpace(propRef)
		dot := strings.IndexByte(trimmed, '.')
		if dot <= 0 || dot == len(trimmed)-1 || strings.IndexByte(trimmed[dot+1:], '.') >= 0 {
			r.add(SeverityError, "operational.human_only_property_invalid", "operational.proposal_policy.human_only_properties",
				"human_only_property %q must use format \"EntityType.property\"", propRef)
			continue
		}
		if _, dup := seenHumanProps[trimmed]; dup {
			r.add(SeverityError, "operational.human_only_property_duplicate", "operational.proposal_policy.human_only_properties",
				"duplicate human_only_property %q", trimmed)
			continue
		}
		seenHumanProps[trimmed] = struct{}{}
		etName, propKey := trimmed[:dot], trimmed[dot+1:]
		et, ok := m.EntityTypes[etName]
		if !ok {
			r.add(SeverityError, "operational.human_only_property_dangling", "operational.proposal_policy.human_only_properties",
				"human_only_property %q references undeclared entity_type %q", trimmed, etName)
			continue
		}
		_, inProps := et.Properties[propKey]
		_, inFeatures := et.Features[propKey]
		if !inProps && !inFeatures {
			r.add(SeverityError, "operational.human_only_property_dangling", "operational.proposal_policy.human_only_properties",
				"human_only_property %q is not declared on entity_type %q", trimmed, etName)
		}
	}
}

func collectRelationTargets(single string, union []string) []string {
	if len(union) > 0 {
		return union
	}
	if single != "" {
		return []string{single}
	}
	return nil
}

func checkRelationOperationalIsolation(m *schema.OntologyModel, loc string, refs []string, r *ModelValidationReport) {
	for _, ref := range refs {
		if schema.IsReservedOperationalTypeName(ref) {
			r.add(SeverityError, "operational.relation_endpoint_forbidden", loc,
				"reserved operational object %q cannot participate as a business graph relation endpoint", ref)
			continue
		}
		for _, expanded := range m.ExpandSubjectTypes(ref) {
			if schema.IsReservedOperationalTypeName(expanded) {
				r.add(SeverityError, "operational.relation_endpoint_forbidden", loc,
					"reserved operational object %q (via %q) cannot participate as a business graph relation endpoint", expanded, ref)
				continue
			}
			if et, ok := m.EntityTypes[expanded]; ok && et.ObjectKind == schema.ObjectKindOperational {
				r.add(SeverityError, "operational.relation_endpoint_forbidden", loc,
					"operational object %q (via %q) is isolated from customer business graph and cannot be a relation endpoint", expanded, ref)
			}
		}
	}
}
