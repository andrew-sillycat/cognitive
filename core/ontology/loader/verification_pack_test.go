package loader

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLoadPackAndBuildUsageIndex_PolymorphicAndDerivationRoundTrip(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("manifest.yaml", `
name: credit-dd-phase1-fixture
version: "0.1.0"
industry: banking
model_pack_type: l1_solution_package
cognitive_domains:
  - { key: credit_subject, label: 授信主体 }
entities: [Organization, NaturalPerson, CreditFacility]
governance_file: ontology/governance.yaml
struct_types_file: ontology/struct_types.yaml
interfaces_file: ontology/interfaces.yaml
materials_file: ontology/materials.yaml
slot_profiles_file: ontology/slot_profiles.yaml
relations_file: ontology/relations.yaml
rules_file: ontology/logic.yaml
`)

	mustWrite("ontology/governance.yaml", `
governance:
  risk_tier: L3_HIGH_RISK_DECISION
  business_state:
    max_values: 7
`)

	mustWrite("ontology/struct_types.yaml", `
struct_types:
  RegistrationCapital:
    alias: 认缴资本结构
    fields:
      money:
        type: struct
        struct_ref: Money
`)

	mustWrite("ontology/interfaces.yaml", `
interfaces:
  - name: CreditSubject
    alias: 授信主体
    shared_properties:
      - { name: subject_name, type: string, required: true }
    implementations:
      - entity_type: Organization
        property_bindings: { subject_name: legal_name }
      - entity_type: NaturalPerson
        property_bindings: { subject_name: full_name }
  - name: EmptyExtensionInterface
    alias: 空实现扩展接口
    shared_properties:
      - { name: tag, type: string, required: false }
`)

	mustWrite("ontology/materials.yaml", `
material_catalog:
  - { code: M01, name: 营业执照 }
  - { code: M38, name: 企业征信报告, max_age_days: 30 }
`)

	mustWrite("ontology/slot_profiles.yaml", `
slot_profiles:
  - id: SLOT-SUBJECT
    name: 主体征信槽
    target_kind: interface
    target_ref: CreditSubject
    required_materials: [M38]
    logic_refs: [LOGIC-SUBJECT-CHECK]
`)

	mustWrite("ontology/entities-core.yaml", `
entities:
  Organization:
    alias: 企业
    cognitive_domain: credit_subject
    conflict_strategy: conflict_gap
    identity:
      fields: [credit_code]
    properties:
      credit_code:
        type: string
        validation: { required: true }
      legal_name:
        type: string
        validation: { required: true }
      contact_phone:
        type: string
      capital:
        type: struct
        struct_ref: RegistrationCapital
  NaturalPerson:
    alias: 自然人
    cognitive_domain: credit_subject
    conflict_strategy: conflict_gap
    identity:
      fields: [id_hash]
    properties:
      id_hash:
        type: string
        validation: { required: true }
      full_name:
        type: string
        validation: { required: true }
  CreditFacility:
    alias: 融资债务项
    cognitive_domain: credit_subject
    conflict_strategy: conflict_gap
    identity:
      fields: [facility_id]
    properties:
      facility_id:
        type: string
        validation: { required: true }
`)

	const relations = `
relations:
  credit_obligation:
    alias: 融资债权债务
    source_entity: CreditSubject
    target_entity: CreditFacility
    cardinality: N:M
    direction: directed
    forward_label: 参与融资
    reverse_label: 融资参与方
    forward_api: facilities
    reverse_api: participants
    mapping:
      mode: join_table
      dataset: credit-obligations
      source_field: party_id
      target_field: facility_id
    identity_props: [role]
    properties:
      - { name: role, type: string, required: true }
  implicit_affiliation:
    alias: 疑似隐性关联线索
    direction: undirected
    forward_label: 疑似关联企业
    reverse_label: 疑似关联企业
    link_kind: derived_clue
    source_entity: Organization
    target_entity: Organization
    cardinality: N:M
    derivation:
      mode: property_match
      source_property: contact_phone
      target_property: contact_phone
`
	mustWrite("ontology/relations.yaml", relations)

	mustWrite("ontology/logic.yaml", `
logic:
  - id: LOGIC-SUBJECT-CHECK
    name: 主体征信校验
    intent: 关联主体必须核查征信
    logic_type: validation
    applies_to: CreditSubject
    resolution: { kind: deterministic }
    expression: "true"
  - id: LOGIC-EMPTY-IFACE
    name: 空接口兼容校验
    intent: 空实现接口不得产生幽灵实体影响条目
    logic_type: validation
    applies_to: EmptyExtensionInterface
    resolution: { kind: deterministic }
    expression: "true"
`)

	pack, err := LoadPack(dir)
	if err != nil {
		t.Fatalf("LoadPack failed: %v", err)
	}
	if len(pack.Model.StructTypes) != 1 || len(pack.Model.Interfaces) != 2 || len(pack.Model.SlotProfiles) != 1 {
		t.Fatalf("unexpected pack loaded counts: structs=%d interfaces=%d slots=%d",
			len(pack.Model.StructTypes), len(pack.Model.Interfaces), len(pack.Model.SlotProfiles))
	}

	// Verify B4: derivation block and derived_clue link_kind survive LoadPack intact.
	var clueRel *schema.RelationDef
	for i := range pack.Model.Relations {
		if pack.Model.Relations[i].Type == "implicit_affiliation" {
			clueRel = &pack.Model.Relations[i]
			break
		}
	}
	if clueRel == nil || clueRel.LinkKind != schema.LinkKindDerivedClue || clueRel.Derivation.Mode != "property_match" || clueRel.Derivation.SourceProperty != "contact_phone" {
		t.Fatalf("derived_clue derivation lost during LoadPack: %+v", clueRel)
	}
	i := slices.IndexFunc(pack.Model.Relations, func(r schema.RelationDef) bool { return r.Type == "credit_obligation" })
	if i < 0 {
		t.Fatal("missing credit_obligation")
	}
	rel := pack.Model.Relations[i]
	want := schema.RelationMappingDef{Mode: "join_table", Dataset: "credit-obligations", SourceField: "party_id", TargetField: "facility_id"}
	if rel.ForwardLabel != "参与融资" || rel.ReverseLabel != "融资参与方" || rel.ForwardAPI != "facilities" || rel.ReverseAPI != "participants" ||
		rel.Mapping == nil || *rel.Mapping != want || !slices.Equal(rel.IdentityProps, []string{"role"}) || clueRel.Mapping != nil {
		t.Fatalf("relation metadata did not survive LoadPack: %+v", rel)
	}

	// Verify M9: polymorphic expansion records on concrete entities and NEVER creates a phantom entity for 0-impl interface.
	idx := BuildUsageIndex(pack.Model)
	if _, phantom := idx.EntityUsage["EmptyExtensionInterface"]; phantom {
		t.Fatal("0-implementation interface EmptyExtensionInterface leaked as phantom entry in EntityUsage")
	}
	for _, entityName := range []string{"Organization", "NaturalPerson"} {
		usage := idx.EntityUsage[entityName]
		if usage == nil {
			t.Fatalf("expected EntityUsage for %s via CreditSubject interface expansion", entityName)
		}
		if !slices.Contains(usage.UsedByRelations, "credit_obligation") {
			t.Errorf("%s.UsedByRelations missing credit_obligation: %v", entityName, usage.UsedByRelations)
		}
		if !slices.Contains(usage.UsedByLogics, "LOGIC-SUBJECT-CHECK") {
			t.Errorf("%s.UsedByLogics missing LOGIC-SUBJECT-CHECK: %v", entityName, usage.UsedByLogics)
		}
	}
	mustWrite("ontology/relations.yaml", strings.Replace(relations, "cardinality: N:M", "", 1))
	if _, err := LoadPack(dir); err == nil || !strings.Contains(err.Error(), "[relation.cardinality_missing]") {
		t.Fatalf("pack with missing quantity constraint: %v", err)
	}
}

func TestParseAndLoadPack_EnforcePhase1Gates(t *testing.T) {
	// 1. Parse / LoadYAML must reject cyclic struct + dangling struct_ref + L3 latest_wins (B1)
	_, err := Parse([]byte(`
version: "1.0.0"
domain: credit_dd
governance:
  risk_tier: L3_HIGH_RISK_DECISION
struct_types:
  A:
    alias: 环A
    fields:
      b: { type: struct, struct_ref: B }
  B:
    alias: 环B
    fields:
      a: { type: struct, struct_ref: A }
entity_types:
  Org:
    conflict_strategy: latest_wins
    identity_fields: [id]
    properties:
      id: { type: string, required: true }
`))
	if err == nil || !strings.Contains(err.Error(), "modelcheck rejected") {
		t.Fatalf("expected Parse to reject L3/cyclic model via modelcheck, got: %v", err)
	}

	// 2. LoadPack must reject duplicate interface names, builtin override, and path escape ../
	writeMinimalPack := func(t *testing.T, extraManifest, structYAML, ifaceYAML, conflictStrategy string) string {
		t.Helper()
		dir := t.TempDir()
		write := func(rel, content string) {
			full := filepath.Join(dir, rel)
			_ = os.MkdirAll(filepath.Dir(full), 0o755)
			if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("manifest.yaml", `
name: neg-pack
version: "0.1.0"
industry: banking
model_pack_type: l1_solution_package
cognitive_domains:
  - { key: core, label: 核心 }
entities: [Org]
governance_file: ontology/governance.yaml
`+extraManifest)
		write("ontology/governance.yaml", `
governance:
  risk_tier: L3_HIGH_RISK_DECISION
  business_state: { max_values: 7 }
`)
		write("ontology/entities-core.yaml", `
entities:
  Org:
    alias: 企业
    cognitive_domain: core
    conflict_strategy: `+conflictStrategy+`
    identity: { fields: [id] }
    properties:
      id: { type: string, validation: { required: true } }
`)
		if structYAML != "" {
			write("ontology/struct_types.yaml", structYAML)
		}
		if ifaceYAML != "" {
			write("ontology/interfaces.yaml", ifaceYAML)
		}
		return dir
	}

	// Built-in Money override rejected by LoadPack
	dirOverride := writeMinimalPack(t, "struct_types_file: ontology/struct_types.yaml\n", `
struct_types:
  Money:
    alias: 伪造金额
    fields:
      amt: { type: float }
`, "", "conflict_gap")
	if _, err := LoadPack(dirOverride); err == nil || !strings.Contains(err.Error(), "struct.builtin_override_forbidden") {
		t.Fatalf("expected LoadPack to reject Money override, got: %v", err)
	}

	// L3 latest_wins rejected by LoadPack
	dirLatestWins := writeMinimalPack(t, "", "", "", "latest_wins")
	if _, err := LoadPack(dirLatestWins); err == nil || !strings.Contains(err.Error(), "truth_policy.latest_wins_forbidden") {
		t.Fatalf("expected LoadPack to reject L3 latest_wins, got: %v", err)
	}

	// Duplicate interface rejected by LoadPack (M6)
	dirDupIface := writeMinimalPack(t, "interfaces_file: ontology/interfaces.yaml\n", "", `
interfaces:
  - name: Dup
    alias: 一
  - name: Dup
    alias: 二
`, "conflict_gap")
	if _, err := LoadPack(dirDupIface); err == nil || !strings.Contains(err.Error(), "Dup") {
		t.Fatalf("expected LoadPack to reject duplicate interface Dup, got: %v", err)
	}

	// Path traversal ../ rejected by LoadPack (Minor 5)
	dirEscape := writeMinimalPack(t, "materials_file: ../outside.yaml\n", "", "", "conflict_gap")
	if _, err := LoadPack(dirEscape); err == nil || !strings.Contains(err.Error(), "inside pack root") {
		t.Fatalf("expected LoadPack to reject ../ path escape, got: %v", err)
	}

	// OperationalFile round-trip & reserved operational type rejection in LoadPack (Phase 2)
	dirOp := writeMinimalPack(t, "operational_file: ontology/operational.yaml\n", "", "", "conflict_gap")
	if err := os.WriteFile(filepath.Join(dirOp, "ontology", "operational.yaml"), []byte(`
operational:
  case_policy:
    isolation_scope: branch_org
    require_sod_reviewer: true
  issue_policy:
    require_three_layer_mitigation_on_high_risk: true
    waiver_approver_roles: [cro]
    high_waiver_rate_threshold: "0.15"
  proposal_policy:
    enforce_proposal_write_gate: true
    human_only_properties: [Org.id]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	loadedOp, err := LoadPack(dirOp)
	if err != nil {
		t.Fatalf("LoadPack with operational_file failed: %v", err)
	}
	if loadedOp.Model.Operational == nil || !loadedOp.Model.RequiresProposalWriteGate() || !loadedOp.Model.IsHumanOnlyProperty("Org", "id") {
		t.Fatalf("operational_file not merged properly: %+v", loadedOp.Model.Operational)
	}

	// Reference L3 corporate credit due-diligence pack loads with zero modelcheck errors
	refPath := filepath.Join("..", "testdata", "model_packs", "corporate_credit_dd", "ontology.yaml")
	refModel, err := LoadYAML(refPath)
	if err != nil {
		t.Fatalf("LoadYAML corporate-credit-dd-v0.1 failed: %v", err)
	}
	if !refModel.RequiresProposalWriteGate() || !refModel.IsHumanOnlyRelation("actual_control") || len(refModel.EntityTypes) != 5 {
		t.Fatalf("unexpected corporate-credit-dd-v0.1 contract: entities=%d writeGate=%v",
			len(refModel.EntityTypes), refModel.RequiresProposalWriteGate())
	}
}
