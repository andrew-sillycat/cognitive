package schema

import (
	"strings"
	"testing"
)

func TestBuiltinStructTypesAndCloneIsolation(t *testing.T) {
	builtins := BuiltinStructTypes()
	for _, want := range []string{
		BuiltinStructSourceAnchor,
		BuiltinStructCandidateClaim,
		BuiltinStructProvenanceShell,
		BuiltinStructMoney,
		BuiltinStructDateRange,
	} {
		def, ok := builtins[want]
		if !ok {
			t.Fatalf("missing builtin struct %q", want)
		}
		if !def.Builtin || len(def.Fields) == 0 {
			t.Fatalf("invalid builtin struct %q: %#v", want, def)
		}
	}

	// Mutating one snapshot must not corrupt subsequent BuiltinStructTypes() calls.
	delete(builtins[BuiltinStructSourceAnchor].Fields, "bbox")
	fresh, ok := ResolveStructType(nil, BuiltinStructSourceAnchor)
	if !ok {
		t.Fatal("ResolveStructType failed for SourceAnchor")
	}
	if _, exists := fresh.Fields["bbox"]; !exists {
		t.Fatal("BuiltinStructTypes leaked map mutation across calls")
	}

	model := &OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		StructTypes: map[string]StructTypeDef{
			"LeaseStatus": {
				Alias: "押品租赁状态",
				Fields: map[string]StructFieldDef{
					"is_leased":         {Type: "boolean", Required: true},
					"has_waiver_letter": {Type: "boolean"},
				},
			},
		},
		EntityTypes: map[string]EntityTypeDef{
			"Organization": {
				IdentityFields: []string{"credit_code"},
				Properties: map[string]PropertyDef{
					"credit_code": {Type: "string", Required: true},
					"reg_capital": {
						Type:      ValueTypeStruct,
						StructRef: BuiltinStructMoney,
						TruthPolicy: &TruthPolicyDef{
							AuthorityOrder:     []string{"M01", "M03"},
							ResolutionStrategy: TruthResolutionExactConsensus,
							RequireFiveAnchors: true,
						},
					},
				},
				PropertyGroups: []PropertyGroupDef{
					{
						Key:              "lgfv_ext",
						Alias:            "政信平台扩展组",
						ActivateWhen:     "self.is_lgfv == true",
						Properties:       []string{"fiscal_revenue"},
						RequiredOnActive: []string{"fiscal_revenue"},
					},
				},
			},
		},
	}

	cloned := CloneOntologyModel(model)
	cloned.StructTypes["LeaseStatus"].Fields["extra"] = StructFieldDef{Type: "string"}
	cloned.EntityTypes["Organization"].Properties["reg_capital"].TruthPolicy.AuthorityOrder[0] = "MUTATED"
	if _, leaked := model.StructTypes["LeaseStatus"].Fields["extra"]; leaked {
		t.Fatal("CloneOntologyModel shared StructTypes field map")
	}
	if model.EntityTypes["Organization"].Properties["reg_capital"].TruthPolicy.AuthorityOrder[0] != "M01" {
		t.Fatal("CloneOntologyModel shared TruthPolicy slice")
	}
}

func TestMetaRegistryVerificationUpdates(t *testing.T) {
	if en := MetaModelRegistry["evidence_node"]; en.Category != MetaCategoryInert {
		t.Fatalf("evidence_node must be downgraded to inert, got %q", en.Category)
	}
	if iface := MetaModelRegistry["interface"]; iface.Category != MetaCategoryReasoning {
		t.Fatalf("interface must be promoted to reasoning polymorphic contract, got %q", iface.Category)
	}
	for _, key := range []string{"struct_type", "material_spec", "slot_profile"} {
		if _, ok := MetaModelRegistry[key]; !ok {
			t.Fatalf("expected %q registered in MetaModelRegistry", key)
		}
	}
}

func TestExpandSubjectTypesAndAntiReificationGuidance(t *testing.T) {
	m := &OntologyModel{
		EntityTypes: map[string]EntityTypeDef{
			"Organization":    {},
			"NaturalPerson":   {},
			"CollateralAsset": {},
		},
		Interfaces: []InterfaceDef{
			{
				Name: "GuaranteeProvider",
				Implementations: []InterfaceImplDef{
					{EntityType: "Organization"},
					{EntityType: "NaturalPerson"},
					{EntityType: "CollateralAsset"},
				},
			},
		},
	}
	got := m.ExpandSubjectTypes("GuaranteeProvider")
	if len(got) != 3 {
		t.Fatalf("want 3 expanded types, got %v", got)
	}

	props := []RelationPropDef{
		{Name: "p1", Type: "string"},
		{Name: "p2", Type: "string"},
		{Name: "p3", Type: "string"},
		{Name: "p4", Type: "string"},
		{Name: "p5", Type: "string"},
		{Name: "p6", Type: "string"},
	}
	if err := ValidateRelationProperties("supply_trade", props, nil); err != nil {
		t.Fatalf("6 properties should pass default max_properties=8: %v", err)
	}
	warn := WarnRelationProperties("supply_trade", props, nil)
	if strings.Contains(warn, "intermediate entity") || !strings.Contains(warn, "StructType") {
		t.Fatalf("relation warning should steer toward StructType/LogicDef instead of reification, got: %s", warn)
	}
}

func TestValidateDecimalThreshold_Boundaries(t *testing.T) {
	for _, valid := range []string{"", "0", "0.0", "0.10", ".10", "1", "1.00"} {
		if err := ValidateDecimalThreshold(valid); err != nil {
			t.Errorf("expected %q to be valid threshold, got: %v", valid, err)
		}
	}
	for _, invalid := range []string{"0.", "-0.1", "1.01", "999", "1e-2", "10%", "abc"} {
		if err := ValidateDecimalThreshold(invalid); err == nil {
			t.Errorf("expected %q to be rejected as invalid threshold", invalid)
		}
	}

	// Partial relation governance config should preserve default recommended_max when <= max_properties (Minor 3)
	fourProps := []RelationPropDef{
		{Name: "a", Type: "string"}, {Name: "b", Type: "string"},
		{Name: "c", Type: "string"}, {Name: "d", Type: "string"},
		{Name: "e", Type: "string"}, {Name: "f", Type: "string"},
	}
	partialGov := &GovernanceDef{RelationProperties: RelationPropertiesGovernance{MaxProperties: 7}}
	if warn := WarnRelationProperties("rel", fourProps, partialGov); warn == "" {
		t.Fatal("partial governance setting only max_properties=7 should still warn when > default recommended_max=5")
	}
}
