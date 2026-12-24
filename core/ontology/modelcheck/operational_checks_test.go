package modelcheck

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func validOperationalTestBaseModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		Governance: &schema.GovernanceDef{
			RiskTier: schema.RiskTierHighRiskDecision,
			DomainEntities: schema.DomainEntityGovernance{
				RecommendedMin: 1,
				RecommendedMax: 5,
				MaxEntities:    8,
			},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				Alias:            "企业机构",
				NLDefinition:     "独立法人或非法人授信关联组织",
				IdentityFields:   []string{"credit_code"},
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				Properties: map[string]schema.PropertyDef{
					"credit_code":  {Type: "string", Required: true},
					"ubo_verified": {Type: "bool"},
				},
			},
			"NaturalPerson": {
				Alias:            "自然人",
				NLDefinition:     "实控人、高管或个人担保人",
				IdentityFields:   []string{"id_hash"},
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				Properties: map[string]schema.PropertyDef{
					"id_hash": {Type: "string", Required: true},
				},
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:      "actual_control",
				Direction: "directed", ForwardLabel: "实际控制的企业", ReverseLabel: "实际控制人",
				Alias:        "实际控制",
				SourceTypes:  []string{"Organization", "NaturalPerson"},
				TargetEntity: "Organization",
				Cardinality:  "N:M",
			},
			{
				Type:      "implicit_affiliation",
				Direction: "undirected", ForwardLabel: "疑似关联企业", ReverseLabel: "疑似关联企业",
				Alias:        "隐性关联线索",
				LinkKind:     schema.LinkKindDerivedClue,
				SourceEntity: "Organization",
				TargetEntity: "Organization",
				Cardinality:  "N:M",
				Discovery:    schema.RelationDiscovery{Mode: "rule_based", Rule: "shared_phone"},
			},
		},
	}
}

func TestOperationalChecks_RejectReservedTypeShadowing(t *testing.T) {
	// 1. EntityType shadowing DDCase
	m1 := validOperationalTestBaseModel()
	m1.EntityTypes[schema.OperationalTypeDDCase] = schema.EntityTypeDef{
		Alias:            "尽调案卷",
		NLDefinition:     "错误混入领域实体的案卷",
		IdentityFields:   []string{"id"},
		ConflictStrategy: schema.ConflictStrategyConflictGap,
		Properties:       map[string]schema.PropertyDef{"id": {Type: "string", Required: true}},
	}
	r1 := ValidateModel(m1)
	if !hasCode(r1, "operational.reserved_type_shadowed") {
		t.Fatalf("expected operational.reserved_type_shadowed for EntityType DDCase, got %+v", r1.Issues)
	}

	// 2. Interface shadowing DocumentArtifact
	m2 := validOperationalTestBaseModel()
	m2.Interfaces = []schema.InterfaceDef{{
		Name:  schema.OperationalTypeDocumentArtifact,
		Alias: "文档原件",
		Implementations: []schema.InterfaceImplDef{
			{EntityType: "Organization"},
		},
	}}
	r2 := ValidateModel(m2)
	if !hasCode(r2, "operational.reserved_type_shadowed") {
		t.Fatalf("expected operational.reserved_type_shadowed for Interface DocumentArtifact, got %+v", r2.Issues)
	}

	// 3. StructType shadowing ChangeProposal
	m3 := validOperationalTestBaseModel()
	m3.StructTypes = map[string]schema.StructTypeDef{
		schema.OperationalTypeChangeProposal: {
			Alias:  "提案结构体",
			Fields: map[string]schema.StructFieldDef{"note": {Type: "string"}},
		},
	}
	r3 := ValidateModel(m3)
	if !hasCode(r3, "operational.reserved_type_shadowed") {
		t.Fatalf("expected operational.reserved_type_shadowed for StructType ChangeProposal, got %+v", r3.Issues)
	}
}

func TestOperationalChecks_EnforceGraphIsolationAndL3DomainPurity(t *testing.T) {
	// 1. L3 domain entity_types cannot smuggle object_kind="operational"
	m1 := validOperationalTestBaseModel()
	m1.EntityTypes["ReviewTicket"] = schema.EntityTypeDef{
		ObjectKind:     schema.ObjectKindOperational,
		Alias:          "核查工单",
		NLDefinition:   "伪装在领域包里的工单",
		IdentityFields: []string{"ticket_id"},
		Properties:     map[string]schema.PropertyDef{"ticket_id": {Type: "string", Required: true}},
	}
	r1 := ValidateModel(m1)
	if !hasCode(r1, "operational.domain_entity_forbidden_in_high_risk") {
		t.Fatalf("expected operational.domain_entity_forbidden_in_high_risk, got %+v", r1.Issues)
	}

	// 2. Even in L2_OPERATIONAL, operational objects cannot project to graph or act as relation endpoints
	m2 := validOperationalTestBaseModel()
	m2.Governance.RiskTier = schema.RiskTierOperational
	m2.EntityTypes["ReviewTicket"] = schema.EntityTypeDef{
		ObjectKind:     schema.ObjectKindOperational,
		Alias:          "核查工单",
		NLDefinition:   "作业工单",
		IdentityFields: []string{"ticket_id"},
		Properties:     map[string]schema.PropertyDef{"ticket_id": {Type: "string", Required: true}},
		Projections: []schema.ProjectionDef{
			{Target: schema.ProjectionGraph, Mode: schema.ProjectionFullFact},
		},
	}
	m2.Relations = append(m2.Relations, schema.RelationDef{
		Type:      "tracks_org",
		Direction: "directed", ForwardLabel: "核查企业", ReverseLabel: "核查工单",
		Alias:        "关联企业",
		SourceEntity: "ReviewTicket",
		TargetEntity: "Organization",
		Cardinality:  "N:1",
	})
	r2 := ValidateModel(m2)
	if !hasCode(r2, "operational.graph_projection_forbidden") {
		t.Fatalf("expected operational.graph_projection_forbidden, got %+v", r2.Issues)
	}
	if !hasCode(r2, "operational.relation_endpoint_forbidden") {
		t.Fatalf("expected operational.relation_endpoint_forbidden, got %+v", r2.Issues)
	}
}

func TestOperationalChecks_ActionActorKindsAndPolicyClosure(t *testing.T) {
	m := validOperationalTestBaseModel()
	m.Actions = []schema.ActionDef{
		{
			ID:           "act_auto_adjudicate",
			Name:         "自动裁决",
			TargetEntity: "Organization",
			Governance: schema.ActionGovernance{
				RequiresApproval:  false,
				AllowedActorKinds: []string{schema.ActorKindAgent, "invalid_bot"},
			},
		},
		{
			ID:           "act_unrestricted_no_approval",
			Name:         "未限制主体的免批动作",
			TargetEntity: "Organization",
			Governance: schema.ActionGovernance{
				RequiresApproval: false,
			},
		},
	}
	m.Operational = &schema.OperationalSpecDef{
		CasePolicy: schema.CasePolicyDef{IsolationScope: "global_unscoped"},
		IssuePolicy: schema.IssueAlertPolicyDef{
			HighWaiverRateThreshold: "1.50",
			WaiverApproverRoles:     []string{"cro", ""},
		},
		ProposalPolicy: schema.ProposalPolicyDef{
			HumanOnlyRelations:  []string{"implicit_affiliation", "undeclared_rel"},
			HumanOnlyProperties: []string{"bad_format", "Organization.missing_prop"},
		},
	}
	r := ValidateModel(m)
	for _, code := range []string{
		"action.actor_kind_invalid",
		"action.l3_agent_without_approval_forbidden",
		"action.l3_actor_kinds_required",
		"operational.isolation_scope_invalid",
		"operational.waiver_threshold_invalid",
		"operational.waiver_role_invalid",
		"operational.human_only_derived_clue_conflict",
		"operational.human_only_relation_dangling",
		"operational.human_only_property_invalid",
		"operational.human_only_property_dangling",
	} {
		if !hasCode(r, code) {
			t.Errorf("expected error code %q, got issues: %+v", code, r.Issues)
		}
	}

	// Clean positive configuration must pass with 0 errors
	clean := validOperationalTestBaseModel()
	clean.Actions = []schema.ActionDef{
		{
			ID:           "act_confirm_ubo",
			Name:         "签批实控人认定",
			TargetEntity: "Organization",
			Governance: schema.ActionGovernance{
				RequiresApproval:  true,
				AllowedActorKinds: []string{schema.ActorKindHuman},
			},
		},
	}
	clean.Operational = &schema.OperationalSpecDef{
		CasePolicy:     schema.CasePolicyDef{IsolationScope: schema.CaseIsolationBranchOrg, RequireSoDReviewer: true},
		ArtifactPolicy: schema.ArtifactPolicyDef{EnforceMaterialCatalog: true, AllowCrossCaseReuseAuth: true},
		IssuePolicy: schema.IssueAlertPolicyDef{
			RequireThreeLayerMitigationOnHighRisk: true,
			WaiverApproverRoles:                   []string{"branch_chief_risk_officer"},
			HighWaiverRateThreshold:               "0.20",
		},
		ProposalPolicy: schema.ProposalPolicyDef{
			EnforceProposalWriteGate: true,
			HumanOnlyRelations:       []string{"actual_control"},
			HumanOnlyProperties:      []string{"Organization.ubo_verified"},
		},
	}
	cleanReport := ValidateModel(clean)
	if !cleanReport.OK || cleanReport.Errors != 0 {
		t.Fatalf("clean operational model must pass modelcheck, got: %+v", cleanReport.Issues)
	}
}

func hasCode(r *ModelValidationReport, code string) bool {
	for _, iss := range r.Issues {
		if iss.Code == code {
			return true
		}
	}
	return false
}
