package schema

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestOperationalSpecMetaRegistered(t *testing.T) {
	def, ok := MetaModelRegistry["operational_spec"]
	if !ok || def.Name != "operational_spec" || def.Category != MetaCategoryGovernance {
		t.Fatalf("operational_spec meta-model must be registered as governance: %#v ok=%v", def, ok)
	}
	if len(def.Fields) != 4 {
		t.Fatalf("operational_spec must declare 4 sub-policy fields, got %d", len(def.Fields))
	}
}

func TestEffectiveOperationalSpecDefaultsForHighRisk(t *testing.T) {
	m := &OntologyModel{Governance: &GovernanceDef{RiskTier: RiskTierHighRiskDecision}}
	spec, ok := m.EffectiveOperationalSpec()
	if !ok {
		t.Fatal("L3 model must activate default operational spec")
	}
	if spec.CasePolicy.IsolationScope != CaseIsolationBranchOrg || !spec.CasePolicy.RequireSoDReviewer {
		t.Fatalf("L3 default case policy must fail-closed to branch_org + SoD: %+v", spec.CasePolicy)
	}
	if !spec.ArtifactPolicy.EnforceMaterialCatalog || !spec.ProposalPolicy.EnforceProposalWriteGate {
		t.Fatalf("L3 default artifact/proposal gates must be on: %+v", spec)
	}
	if !m.RequiresProposalWriteGate() {
		t.Fatal("RequiresProposalWriteGate must be true under L3")
	}
}

func TestEffectiveOperationalSpecAbsentWithoutSection(t *testing.T) {
	m := &OntologyModel{Governance: &GovernanceDef{RiskTier: RiskTierOperational}}
	if _, ok := m.EffectiveOperationalSpec(); ok {
		t.Fatal("non-high-risk model without operational section must not activate operational spec")
	}
	if m.RequiresProposalWriteGate() {
		t.Fatal("write gate must stay off without operational section")
	}
	var nilModel *OntologyModel
	if _, ok := nilModel.EffectiveOperationalSpec(); ok {
		t.Fatal("nil model must not activate operational spec")
	}
}

func TestEffectiveOperationalSpecExplicitPolicyAndL3Floor(t *testing.T) {
	m := &OntologyModel{
		Governance:  &GovernanceDef{RiskTier: RiskTierAssist},
		Operational: &OperationalSpecDef{CasePolicy: CasePolicyDef{IsolationScope: CaseIsolationTenant}},
	}
	spec, ok := m.EffectiveOperationalSpec()
	if !ok || spec.CasePolicy.IsolationScope != CaseIsolationTenant || spec.CasePolicy.RequireSoDReviewer {
		t.Fatalf("explicit tenant policy must survive non-high-risk without forced SoD: %+v ok=%v", spec, ok)
	}
	if spec.ProposalPolicy.EnforceProposalWriteGate {
		t.Fatal("non-high-risk must not force write gate")
	}

	highRisk := &OntologyModel{
		Governance:  &GovernanceDef{RiskTier: RiskTierHighRiskDecision},
		Operational: &OperationalSpecDef{ProposalPolicy: ProposalPolicyDef{EnforceProposalWriteGate: false}},
	}
	spec, ok = highRisk.EffectiveOperationalSpec()
	if !ok || !spec.ProposalPolicy.EnforceProposalWriteGate || !spec.CasePolicy.RequireSoDReviewer {
		t.Fatalf("L3 must fail-closed force write gate + SoD over explicit policy: %+v ok=%v", spec, ok)
	}
}

func TestReservedOperationalTypeNamesAndActorKinds(t *testing.T) {
	for _, name := range []string{OperationalTypeDDCase, OperationalTypeDocumentArtifact, OperationalTypeIssueAlert, OperationalTypeChangeProposal} {
		if !IsReservedOperationalTypeName(name) {
			t.Fatalf("%s must be a reserved operational type name", name)
		}
	}
	for _, name := range []string{"Organization", "DDCaseImpl", "", "ddcase"} {
		if IsReservedOperationalTypeName(name) {
			t.Fatalf("%q must not be treated as reserved operational type name", name)
		}
	}
	for _, kind := range []string{ActorKindPipeline, ActorKindAgent, ActorKindHuman} {
		if !ValidActorKind(kind) {
			t.Fatalf("actor kind %q must be valid", kind)
		}
	}
	for _, kind := range []string{"bot", "", "Human"} {
		if ValidActorKind(kind) {
			t.Fatalf("actor kind %q must be invalid", kind)
		}
	}
}

func TestHumanOnlyAdjudicationHelpers(t *testing.T) {
	m := &OntologyModel{
		EntityTypes: map[string]EntityTypeDef{
			"Organization": {
				Properties: map[string]PropertyDef{
					"ubo_verified": {TruthPolicy: &TruthPolicyDef{AdjudicationMode: AdjudicationHumanOnly}},
					"reg_capital":  {TruthPolicy: &TruthPolicyDef{AdjudicationMode: AdjudicationAutoIfAnchored}},
				},
			},
		},
		Relations: []RelationDef{
			{Type: "actual_control", TruthPolicy: &TruthPolicyDef{AdjudicationMode: AdjudicationHumanOnly}},
			{Type: "supplies_to"},
		},
	}
	if !m.IsHumanOnlyProperty("Organization", "ubo_verified") {
		t.Fatal("human_only property must be detected via property TruthPolicy")
	}
	if m.IsHumanOnlyProperty("Organization", "reg_capital") {
		t.Fatal("non human_only property must not be flagged")
	}
	if !m.IsHumanOnlyRelation("actual_control") {
		t.Fatal("human_only relation must be detected via relation TruthPolicy")
	}
	if m.IsHumanOnlyRelation("supplies_to") {
		t.Fatal("non human_only relation must not be flagged")
	}
	if m.IsHumanOnlyProperty("Organization", "missing") || m.IsHumanOnlyRelation("missing") {
		t.Fatal("missing definitions must never be flagged human-only")
	}

	withList := &OntologyModel{
		Operational: &OperationalSpecDef{
			ProposalPolicy: ProposalPolicyDef{
				HumanOnlyRelations:  []string{"actual_control"},
				HumanOnlyProperties: []string{"Organization.ub_verified"},
			},
		},
	}
	if !withList.IsHumanOnlyRelation("actual_control") || !withList.IsHumanOnlyProperty("Organization", "ub_verified") {
		t.Fatal("operational proposal policy human-only lists must be honored")
	}
}

func TestOperationalSpecYAMLRoundTrip(t *testing.T) {
	model := &OntologyModel{
		Version:    "1.0.0",
		Governance: &GovernanceDef{RiskTier: RiskTierHighRiskDecision},
		Operational: &OperationalSpecDef{
			CasePolicy:     CasePolicyDef{IsolationScope: CaseIsolationBranchOrg, RequireSoDReviewer: true},
			ArtifactPolicy: ArtifactPolicyDef{EnforceMaterialCatalog: true, AllowCrossCaseReuseAuth: true},
			IssuePolicy:    IssueAlertPolicyDef{RequireThreeLayerMitigationOnHighRisk: true, WaiverApproverRoles: []string{"risk_compliance"}, HighWaiverRateThreshold: "0.20"},
			ProposalPolicy: ProposalPolicyDef{EnforceProposalWriteGate: true, HumanOnlyRelations: []string{"actual_control"}, HumanOnlyProperties: []string{"Organization.ub_verified"}},
		},
	}
	b, err := yaml.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	var back OntologyModel
	if err := yaml.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	spec, ok := back.EffectiveOperationalSpec()
	if !ok || !spec.ProposalPolicy.EnforceProposalWriteGate || !spec.CasePolicy.RequireSoDReviewer {
		t.Fatalf("operational spec yaml round-trip lost fail-closed fields: %+v ok=%v", spec, ok)
	}
	if spec.IssuePolicy.HighWaiverRateThreshold != "0.20" || len(spec.IssuePolicy.WaiverApproverRoles) != 1 {
		t.Fatalf("operational spec yaml round-trip lost issue policy fields: %+v", spec.IssuePolicy)
	}
}
