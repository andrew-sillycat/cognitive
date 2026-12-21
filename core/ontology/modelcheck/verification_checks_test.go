package modelcheck

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestValidateBytes_CreditDDPhase1CleanModel(t *testing.T) {
	raw := []byte(`
version: "1.0.0"
domain: corporate_credit_dd
governance:
  risk_tier: L3_HIGH_RISK_DECISION
  domain_entities:
    recommended_min: 5
    recommended_max: 8
    max_entities: 12
  business_state:
    max_values: 7

struct_types:
  LeaseStatus:
    alias: 押品租赁状态结构体
    fields:
      is_leased:
        type: boolean
        required: true
      lease_term:
        type: struct
        struct_ref: DateRange
      has_waiver_letter:
        type: boolean
      lease_contract_file:
        type: file
  ContractFulfillment:
    alias: 合同履约统计结构体
    fields:
      invoiced_fen:
        type: money_fen
      settled_fen:
        type: money_fen
      milestone_dates:
        type: date[]

material_catalog:
  - { code: M01, name: 营业执照, authority_level: statutory }
  - { code: M03, name: 备案公司章程, authority_level: statutory }
  - { code: M05, name: 验资报告或入账回单, authority_level: audited }
  - { code: M06, name: 身份证件及婚姻证明, authority_level: statutory }
  - { code: M09, name: 审计报告, authority_level: audited }
  - { code: M11, name: 自编财务报表, authority_level: self_reported }
  - { code: M20, name: 增值税纳税申报表, authority_level: tax_filing }
  - { code: M38, name: 企业征信报告, max_age_days: 30, authority_level: statutory }
  - { code: M47, name: 股东会或董事会担保决议, authority_level: statutory }
  - { code: M48, name: 保证合同, authority_level: statutory }
  - { code: M51, name: 不动产权证, authority_level: statutory }
  - { code: M71, name: 区域财政收支资料, authority_level: statutory }
  - { code: M76, name: 双人面签确认书, authority_level: statutory }
  - { code: M78, name: 承租人破租承诺函, authority_level: statutory }

interfaces:
  - name: CreditSubject
    alias: 授信关联主体接口
    shared_properties:
      - { name: display_name, type: string, required: true }
    implementations:
      - entity_type: Organization
        property_bindings:
          display_name: legal_name
      - entity_type: NaturalPerson
        property_bindings:
          display_name: full_name
  - name: GuaranteeProvider
    alias: 第二还款来源提供方接口
    shared_properties:
      - { name: provider_label, type: string, required: true }
    implementations:
      - entity_type: Organization
        property_bindings:
          provider_label: legal_name
      - entity_type: NaturalPerson
        property_bindings:
          provider_label: full_name
      - entity_type: CollateralAsset
        property_bindings:
          provider_label: asset_cert_no

entity_types:
  Organization:
    alias: 企业/机构主体
    conflict_strategy: conflict_gap
    identity_fields: [credit_code]
    properties:
      credit_code: { type: string, required: true }
      legal_name:
        type: string
        required: true
        truth_policy:
          authority_order: [M01, M03]
          resolution_strategy: exact_consensus
          require_five_anchors: true
          adjudication_mode: auto_if_anchored
      reg_capital:
        type: struct
        struct_ref: Money
      annual_revenue_fen:
        type: money_fen
        truth_policy:
          authority_order: [M09, M20, M11]
          resolution_strategy: priority_with_check
          deviation_threshold: "0.10"
          require_five_anchors: true
          adjudication_mode: auto_if_anchored
      is_lgfv: { type: boolean }
      fiscal_budget_income_fen: { type: money_fen }
    property_groups:
      - key: lgfv_ext
        alias: 政信平台扩展组
        activate_when: "self.is_lgfv == true"
        properties: [fiscal_budget_income_fen]
        required_on_active: [fiscal_budget_income_fen]
        slot_profile_refs: [SLOT-LGFV]
    bound_mappings:
      - key: m01_license
        binds_entity: Organization
        identity_map:
          统一社会信用代码: credit_code
        field_proofs:
          名称:
            target_field: legal_name
            proof_level: direct_proof
          法定代表人:
            target_field: legal_rep_clue
            proof_level: clue_only
            requires_corroboration: [M06]
          登记机关印章:
            target_field: doc_issuing_authority
            proof_level: artifact_metadata
      - key: pboc_credit_api
        binds_entity: Organization
        identity_map:
          credit_code: credit_code

  NaturalPerson:
    alias: 自然人
    conflict_strategy: conflict_gap
    identity_fields: [id_hash]
    properties:
      id_hash: { type: string, required: true }
      full_name: { type: string, required: true }

  CreditFacility:
    alias: 融资与债务项
    conflict_strategy: conflict_gap
    identity_fields: [facility_key]
    properties:
      facility_key: { type: string, required: true }
      scope: { type: enum, required: true }
      amount_fen: { type: money_fen, required: true }

  CollateralAsset:
    alias: 抵质押物
    conflict_strategy: conflict_gap
    identity_fields: [asset_cert_no]
    properties:
      asset_cert_no: { type: string, required: true }
      lease_status:
        type: struct
        struct_ref: LeaseStatus

  BusinessContract:
    alias: 业务合同
    conflict_strategy: conflict_gap
    identity_fields: [contract_no]
    properties:
      contract_no: { type: string, required: true }
      fulfillment:
        type: struct
        struct_ref: ContractFulfillment

relations:
  - type: equity_ownership
    direction: directed
    forward_label: 被投资企业
    reverse_label: 股东
    alias: 股权出资
    source_entity: CreditSubject
    target_entity: Organization
    cardinality: N:M
    properties:
      - { name: share_bps, type: rate_bps, required: true }
      - { name: paid_in_fen, type: money_fen }
  - type: governance_role
    direction: directed
    forward_label: 任职企业
    reverse_label: 任职人员
    alias: 治理任职
    source_entity: NaturalPerson
    target_entity: Organization
    cardinality: N:M
    identity_props: [role]
    properties:
      - { name: role, type: string, required: true }
  - type: actual_control
    direction: directed
    forward_label: 受控或受益企业
    reverse_label: 控制人或受益人
    alias: 实际控制与受益
    source_entity: CreditSubject
    target_entity: Organization
    cardinality: N:M
    truth_policy:
      adjudication_mode: human_only
      require_five_anchors: true
  - type: facility_mitigation
    direction: directed
    forward_label: 增信融资项
    reverse_label: 增信提供方
    alias: 融资增信担保
    source_entity: GuaranteeProvider
    target_entity: CreditFacility
    cardinality: N:M
    properties:
      - { name: nature, type: string, required: true }
      - { name: amount_fen, type: money_fen }
  - type: external_guarantee
    direction: directed
    forward_label: 被担保企业
    reverse_label: 担保方
    alias: 对外担保
    source_entity: CreditSubject
    target_entity: Organization
    cardinality: N:M
    identity_props: [guarantee_contract_no]
    properties:
      - { name: guarantee_contract_no, type: string, required: true }
      - { name: balance_fen, type: money_fen, required: true }
    truth_policy:
      authority_order: [M38, pboc_credit_api, M09]
      resolution_strategy: conservative_max
      max_source_age_days: 30
  - type: implicit_affiliation
    direction: undirected
    forward_label: 疑似关联方
    reverse_label: 疑似关联方
    alias: 疑似隐性关联线索
    link_kind: derived_clue
    source_entity: CreditSubject
    target_entity: CreditSubject
    cardinality: N:M
    discovery:
      mode: rule_based
      rule: "shared_phone_or_address"

logic:
  - id: LOGIC-CREDIT-SUBJECT-REPORT
    name: 关联主体征信时效核查
    intent: 所有授信关联主体征信报告距基准日不得超过30天
    logic_type: validation
    applies_to: CreditSubject
    resolution:
      kind: deterministic
    expression: "age_days(M38.issue_date) <= 30"
  - id: LOGIC-CORP-GUARANTOR-RESOLUTION
    name: 法人保证人决议合规核查
    intent: 法人保证人提供连带保证必须具备章程授权与有效股东会或董事会决议
    logic_type: validation
    applies_to: GuaranteeProvider
    resolution:
      kind: deterministic
    expression: "has_valid_resolution == true"

slot_profiles:
  - id: SLOT-COLLATERAL-BASE
    name: 抵质押物基础权证收件槽
    target_kind: entity
    target_ref: CollateralAsset
    required_materials: [M51]
    optional_materials: [M78]
  - id: SLOT-CREDIT-SUBJECT
    name: 授信主体通用排查槽
    target_kind: interface
    target_ref: CreditSubject
    required_materials: [M38]
    logic_refs: [LOGIC-CREDIT-SUBJECT-REPORT]
  - id: SLOT-LGFV
    name: 政信平台专属财政收件槽
    target_kind: property_group
    target_ref: Organization.lgfv_ext
    required_materials: [M71]
  - id: SLOT-CORP-GUARANTOR
    name: 法人保证人增信核查槽
    target_kind: relation_role
    target_ref: facility_mitigation
    relation_endpoint: source
    role_filter: "nature == '连带保证'"
    required_materials: [M03, M47, M48, M76]
    logic_refs: [LOGIC-CORP-GUARANTOR-RESOLUTION]
`)
	report, err := ValidateBytes(raw)
	if err != nil {
		t.Fatalf("ValidateBytes failed to parse: %v", err)
	}
	if !report.OK || report.Errors != 0 || report.Warnings != 0 {
		t.Fatalf("expected 0 errors and 0 warnings on clean credit DD model, got errors=%d warnings=%d issues=%+v",
			report.Errors, report.Warnings, report.Issues)
	}
}

func TestValidateModel_Phase1GuardrailsRejectViolations(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		Governance: &schema.GovernanceDef{
			RiskTier: schema.RiskTierHighRiskDecision,
			DomainEntities: schema.DomainEntityGovernance{
				RecommendedMin: 1,
				RecommendedMax: 1,
				MaxEntities:    1, // deliberately exceeded below (2 primary entities)
			},
		},
		EvidenceNodes: []schema.EvidenceNodeDef{
			{ID: "chunk_1", Name: "Chunk", ContentType: "text"},
		},
		StructTypes: map[string]schema.StructTypeDef{
			"SourceAnchor": { // illegal override of built-in
				Alias:  "FakeOverride",
				Fields: map[string]schema.StructFieldDef{"page": {Type: "int64"}},
			},
			"ForgedBuiltin": {
				Alias:   "",   // missing alias
				Builtin: true, // forged builtin flag
				Fields: map[string]schema.StructFieldDef{
					"status": {Type: "enum"}, // missing validation.enum
				},
			},
			"CycleA": {
				Alias:  "A",
				Fields: map[string]schema.StructFieldDef{"b": {Type: "struct", StructRef: "CycleB"}},
			},
			"CycleB": {
				Alias:  "B",
				Fields: map[string]schema.StructFieldDef{"a": {Type: "struct[]", StructRef: "CycleA"}},
			},
		},
		MaterialCatalog: []schema.MaterialSpecDef{
			{Code: "M01", Name: "营业执照"},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				IdentityFields:   []string{"code"},
				ConflictStrategy: "latest_wins", // forbidden in L3
				Properties: map[string]schema.PropertyDef{
					"code":    {Type: "string", Required: true},
					"bad_typ": {Type: "nonsense_type"},
					"bad_ref": {Type: "struct", StructRef: "NoSuchStruct"},
					"revenue": {
						Type: "money_fen",
						TruthPolicy: &schema.TruthPolicyDef{
							AuthorityOrder:     []string{"M99_UNKNOWN"},
							DeviationThreshold: "999", // exceeds [0, 1] upper bound
						},
					},
				},
				PropertyGroups: []schema.PropertyGroupDef{
					{
						Key:              "bad_group",
						ActivateWhen:     "",
						Properties:       []string{"code"},
						RequiredOnActive: []string{"code"}, // already globally required -> warning
						SlotProfileRefs:  []string{"MISSING_SLOT"},
					},
				},
				BoundMappings: []schema.SourceMappingDef{
					{
						Key:         "m01",
						BindsEntity: "Organization",
						FieldProofs: map[string]schema.FieldProofDef{
							"印章": {
								TargetField: "code", // pollutes domain property!
								ProofLevel:  schema.ProofLevelArtifactMetadata,
							},
						},
					},
				},
			},
			"NaturalPerson": {
				IdentityFields:   []string{"id"},
				ConflictStrategy: "", // empty conflict_strategy is also unsafe in L3!
				Properties:       map[string]schema.PropertyDef{"id": {Type: "string", Required: true}},
			},
		},
		Interfaces: []schema.InterfaceDef{
			{
				Name: "Organization", // shadows entity_type!
				SharedProperties: []schema.InterfacePropDef{
					{Name: "p", Type: "string", Required: true},
					{Name: "s", Type: "struct"}, // missing struct_ref on interface prop
				},
				Implementations: []schema.InterfaceImplDef{{EntityType: "NaturalPerson"}}, // missing required binding 'p'
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:          "bad_clue",
				LinkKind:      schema.LinkKindDerivedClue,
				SourceEntity:  "Organization",
				SourceTypes:   []string{"NaturalPerson"}, // ambiguous!
				TargetEntity:  "Organization",
				Cardinality:   "N:M",
				Discovery:     schema.RelationDiscovery{Mode: "explicit"}, // forbidden for derived_clue!
				IdentityProps: []string{"missing_edge_prop"},
				Properties: []schema.RelationPropDef{
					{Name: "bad_edge_prop", Type: "bogus_edge_type"},
				},
			},
		},
		SlotProfiles: []schema.SlotProfileDef{
			{
				ID:                "SLOT-1",
				Name:              "担保角色槽",
				TargetKind:        schema.SlotTargetRelationRole,
				TargetRef:         "bad_clue",
				RelationEndpoint:  "middle", // invalid endpoint
				RequiredMaterials: []string{"M404"},
				LogicRefs:         []string{"LOGIC-404"},
			},
			{
				ID:         "SLOT-UNLINKED",
				Name:       "未反向关联的属性组槽",
				TargetKind: schema.SlotTargetPropertyGroup,
				TargetRef:  "Organization.bad_group",
			},
		},
	}

	report := ValidateModel(m)
	if report.OK {
		t.Fatal("expected report.OK == false on violating model")
	}
	got := codes(report)
	mustHave := []string{
		"governance.domain_entities_exceeded",
		"evidence_node.forbidden_in_high_risk",
		"truth_policy.latest_wins_forbidden",
		"truth_policy.conflict_strategy_unsafe",
		"struct.builtin_override_forbidden",
		"struct.builtin_flag_forbidden",
		"struct.alias_missing",
		"struct.enum_values_missing",
		"struct.cyclic_nesting",
		"property.type_invalid",
		"property.struct_ref_dangling",
		"truth_policy.authority_source_unknown",
		"truth_policy.threshold_invalid",
		"property_group.activate_when_missing",
		"property_group.already_globally_required",
		"property_group.slot_profile_dangling",
		"mapping.artifact_meta_pollutes_entity",
		"interface.name_shadows_entity",
		"interface.prop_struct_ref_missing",
		"interface.binding_missing",
		"relation.source_ambiguous",
		"relation.derived_clue_not_rule_based",
		"relation.identity_prop_dangling",
		"relation.prop_type_invalid",
		"slot_profile.endpoint_invalid",
		"slot_profile.material_dangling",
		"slot_profile.logic_dangling",
		"slot_profile.property_group_unlinked",
	}
	for _, want := range mustHave {
		if got[want] == 0 {
			t.Errorf("missing expected validation issue code %q; got codes=%+v", want, got)
		}
	}
}

func TestValidateModel_RiskTierRequiredAndNoCatalogBypassAndDictExclusion(t *testing.T) {
	// 1. Missing risk_tier + missing material_catalog must NOT bypass authority_order or material checks (M1, M3)
	mNoCatalog := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Org": {
				IdentityFields: []string{"id"},
				Properties: map[string]schema.PropertyDef{
					"id": {Type: "string", Required: true},
					"rev": {
						Type: "money_fen",
						TruthPolicy: &schema.TruthPolicyDef{
							AuthorityOrder: []string{"BOGUS_SOURCE"},
						},
					},
				},
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:         "debt",
				SourceEntity: "Org",
				TargetEntity: "Org",
				Cardinality:  "N:M",
				TruthPolicy: &schema.TruthPolicyDef{
					AuthorityOrder: []string{"BOGUS_REL_SOURCE"},
				},
			},
		},
		SlotProfiles: []schema.SlotProfileDef{
			{
				ID:                "S1",
				Name:              "S1",
				TargetKind:        schema.SlotTargetEntity,
				TargetRef:         "Org",
				RequiredMaterials: []string{"M01_UNDECLARED"},
			},
		},
	}
	c1 := codes(ValidateModel(mNoCatalog))
	if c1["governance.risk_tier_required"] != 1 {
		t.Fatalf("expected governance.risk_tier_required, got %+v", c1)
	}
	if c1["truth_policy.authority_source_unknown"] != 2 {
		t.Fatalf("expected 2 authority_source_unknown errors (entity + relation) without catalog, got %+v", c1)
	}
	if c1["slot_profile.material_dangling"] != 1 {
		t.Fatalf("expected slot_profile.material_dangling when material_catalog is omitted, got %+v", c1)
	}

	// 2. ObjectKindDict excluded from primary domain entity count in L3 (M2)
	entities := make(map[string]schema.EntityTypeDef)
	for i := 0; i < 8; i++ {
		name := "Entity" + string(rune('A'+i))
		entities[name] = schema.EntityTypeDef{
			ObjectKind:       schema.ObjectKindEntity,
			ConflictStrategy: schema.ConflictStrategyConflictGap,
			IdentityFields:   []string{"id"},
			Properties:       map[string]schema.PropertyDef{"id": {Type: "string", Required: true}},
		}
	}
	for i := 0; i < 6; i++ {
		name := "Dict" + string(rune('A'+i))
		entities[name] = schema.EntityTypeDef{
			ObjectKind:     schema.ObjectKindDict,
			IdentityFields: []string{"code"},
			Properties:     map[string]schema.PropertyDef{"code": {Type: "string", Required: true}},
		}
	}
	mWithDicts := &schema.OntologyModel{
		Version:     "1.0.0",
		Domain:      "credit_dd",
		Governance:  &schema.GovernanceDef{RiskTier: schema.RiskTierHighRiskDecision},
		EntityTypes: entities,
	}
	repDicts := ValidateModel(mWithDicts)
	if !repDicts.OK || repDicts.Errors != 0 || codes(repDicts)["governance.domain_entities_above_recommended"] != 0 {
		t.Fatalf("8 primary entities + 6 dicts should stay within recommended 5~8 and max 12, got: %+v", repDicts.Issues)
	}
}
