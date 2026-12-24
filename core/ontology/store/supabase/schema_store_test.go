package supabase

import (
	"bytes"
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/modelpack"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestSchemaStorePersistsFederatedDefinitions(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	var required int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns
		WHERE table_schema=current_schema() AND table_name='relation_type_def'
		  AND column_name IN ('direction','forward_label','reverse_label') AND is_nullable='NO' AND column_default IS NULL`).Scan(&required); err != nil || required != 3 {
		t.Fatalf("new relation table requires direction and both labels without defaults: %d, %v", required, err)
	}

	model := &schema.OntologyModel{
		Version: "1.0", Domain: "telemetry",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {
				IdentityFields: []string{"id"},
				Features: map[string]schema.FeatureDef{
					"id": {Type: "string", Required: true},
					"temperature": {
						Type: "number", Modality: schema.ModalityTimeSeries, Carrier: schema.CarrierQuery,
						Cardinality: schema.CardinalityMany, BindingRef: "sensor-temperature",
						Temporality: schema.TemporalityDef{Mode: schema.TemporalEventStream},
						Projections: []schema.ProjectionDef{{Target: schema.ProjectionTimeSeries, Mode: schema.ProjectionFullFact}},
					},
				},
				ObjectViews: []schema.ObjectViewDef{{Name: "monitoring", Features: []string{"id", "temperature"}}},
				Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionIdentity}},
			},
		},
		StorageBindings: []schema.StorageBindingDef{{
			Ref: "sensor-temperature", EntityType: "Sensor", Feature: "temperature",
			ConnectorRef: "connector.telemetry", Locator: map[string]string{"measurement": "temperature"},
			Freshness: "5m", Consistency: schema.ConsistencySnapshot, Capabilities: []string{"range"},
		}},
		Relations: []schema.RelationDef{{
			Type: "CONNECTED_TO", Alias: "传感器互联", SourceEntity: "Sensor", TargetEntity: "Sensor", Cardinality: "N:M",
			Direction: "undirected", ForwardLabel: "连接", ReverseLabel: "连接",
			Discovery:   schema.RelationDiscovery{Mode: "explicit"},
			Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionIdentityAndRelation}},
		}},
	}
	if err := SyncModelToDB(ctx, db, model); err != nil {
		t.Fatal(err)
	}

	store := NewSchemaStore(db)
	entities, err := store.ListEntityTypes(ctx)
	if err != nil || len(entities) != 1 {
		t.Fatalf("entity definitions: %#v, %v", entities, err)
	}
	if !bytes.Contains(entities[0].ObjectViews, []byte("monitoring")) || !bytes.Contains(entities[0].Projections, []byte("graph")) {
		t.Fatalf("object views/projections were not persisted: %#v", entities[0])
	}
	properties, err := store.ListProperties(ctx, "Sensor")
	if err != nil || len(properties) != 2 {
		t.Fatalf("feature definitions: %#v, %v", properties, err)
	}
	var temperature *PropertyDefRow
	for _, property := range properties {
		if property.Name == "temperature" {
			temperature = property
		}
	}
	if temperature == nil || temperature.Modality != schema.ModalityTimeSeries || temperature.BindingRef != "sensor-temperature" || !bytes.Contains(temperature.Temporality, []byte(schema.TemporalEventStream)) {
		t.Fatalf("temperature definition = %#v", temperature)
	}
	bindings, err := store.ListStorageBindings(ctx, "Sensor")
	if err != nil || len(bindings) != 1 || bindings[0].Locator["measurement"] != "temperature" || bindings[0].Capabilities[0] != "range" {
		t.Fatalf("storage bindings: %#v, %v", bindings, err)
	}
	relations, err := store.ListRelationTypes(ctx)
	if err != nil || len(relations) != 1 || relations[0].Direction != "undirected" || relations[0].ForwardLabel != "连接" ||
		relations[0].ReverseLabel != "连接" || !bytes.Contains(relations[0].Projections, []byte("graph")) {
		t.Fatalf("relation definitions: %#v, %v", relations, err)
	}
}

func TestSchemaStorePersistsLogicGovernanceFields(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{Version: "1.0", Domain: "sales", Logic: []schema.LogicDef{{
		ID: "sales.review", Name: "销售复核", Intent: "需复核", LogicType: schema.LogicTypeConstraint,
		Governs: []string{"submit-contract"}, EffectiveFrom: "2026-01-01", EffectiveUntil: "2026-12-31", ApproverRole: "finance_reviewer",
	}}}
	if err := SyncModelToDB(ctx, db, model); err != nil {
		t.Fatal(err)
	}
	rows, err := NewSchemaStore(db).ListLogic(ctx)
	if err != nil || len(rows) != 1 {
		t.Fatalf("logic rows: %#v, %v", rows, err)
	}
	got := rows[0]
	if got.EffectiveFrom != "2026-01-01" || got.EffectiveUntil != "2026-12-31" || got.ApproverRole != "finance_reviewer" || len(got.Governs) != 1 || got.Governs[0] != "submit-contract" {
		t.Fatalf("logic governance fields = %#v", got)
	}
}

func TestSchemaStoreAndInstallerRoundTripPhase1Metadata(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	model := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		Governance: &schema.GovernanceDef{
			RiskTier: schema.RiskTierHighRiskDecision,
		},
		Operational: &schema.OperationalSpecDef{
			CasePolicy:     schema.CasePolicyDef{IsolationScope: schema.CaseIsolationBranchOrg, RequireSoDReviewer: true},
			ArtifactPolicy: schema.ArtifactPolicyDef{EnforceMaterialCatalog: true, AllowCrossCaseReuseAuth: true},
			IssuePolicy:    schema.IssueAlertPolicyDef{RequireThreeLayerMitigationOnHighRisk: true, WaiverApproverRoles: []string{"cro"}, HighWaiverRateThreshold: "0.20"},
			ProposalPolicy: schema.ProposalPolicyDef{EnforceProposalWriteGate: true, HumanOnlyProperties: []string{"Organization.reg_capital"}},
		},
		StructTypes: map[string]schema.StructTypeDef{
			"LeaseInfo": {
				Alias: "租赁状态",
				Fields: map[string]schema.StructFieldDef{
					"is_leased": {Type: "boolean", Required: true},
				},
			},
		},
		MaterialCatalog: []schema.MaterialSpecDef{
			{Code: "M01", Name: "营业执照", MaxAgeDays: 0, AuthorityLevel: "statutory"},
			{Code: "M38", Name: "企业征信", MaxAgeDays: 30, AuthorityLevel: "statutory"},
		},
		Interfaces: []schema.InterfaceDef{
			{
				Name:  "CreditSubject",
				Alias: "授信主体",
				SharedProperties: []schema.InterfacePropDef{
					{Name: "cap", Type: schema.ValueTypeStruct, StructRef: schema.BuiltinStructMoney, Required: false},
				},
				Implementations: []schema.InterfaceImplDef{
					{EntityType: "Organization", PropertyBindings: map[string]string{"cap": "reg_capital"}},
				},
			},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				Alias:            "企业",
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				IdentityFields:   []string{"credit_code"},
				Properties: map[string]schema.PropertyDef{
					"credit_code": {Type: "string", Required: true},
					"reg_capital": {
						Type:      schema.ValueTypeStruct,
						StructRef: schema.BuiltinStructMoney,
						TruthPolicy: &schema.TruthPolicyDef{
							AuthorityOrder:     []string{"M01"},
							ResolutionStrategy: schema.TruthResolutionExactConsensus,
							RequireFiveAnchors: true,
						},
					},
					"fiscal_income": {Type: schema.ValueTypeMoneyFen},
				},
				PropertyGroups: []schema.PropertyGroupDef{
					{
						Key:          "lgfv_ext",
						Alias:        "政信扩展",
						ActivateWhen: "self.is_lgfv == true",
						Properties:   []string{"fiscal_income"},
					},
				},
				BoundMappings: []schema.SourceMappingDef{
					{
						Key:         "m01_map",
						BindsEntity: "Organization",
						FieldProofs: map[string]schema.FieldProofDef{
							"印章": {TargetField: "seal_meta", ProofLevel: schema.ProofLevelArtifactMetadata},
						},
					},
				},
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:          "consolidation",
				Alias:         "并表关系",
				LinkKind:      schema.LinkKindDomainFact,
				SourceTypes:   []string{"CreditSubject"},
				TargetTypes:   []string{"Organization"},
				Cardinality:   "1:N",
				Direction:     "directed",
				ForwardLabel:  "合并报表包含",
				ReverseLabel:  "纳入合并报表",
				IdentityProps: []string{"period"},
				TruthPolicy: &schema.TruthPolicyDef{
					AuthorityOrder:   []string{"M38"},
					AdjudicationMode: schema.AdjudicationHumanConfirm,
				},
				Derivation: schema.RelationDerivationDef{Mode: "property_match"},
				Properties: []schema.RelationPropDef{
					{Name: "period", Type: "string", Required: true},
				},
			},
		},
		SlotProfiles: []schema.SlotProfileDef{
			{
				ID:                "SLOT-1",
				Name:              "主体必收槽",
				TargetKind:        schema.SlotTargetInterface,
				TargetRef:         "CreditSubject",
				RequiredMaterials: []string{"M01", "M38"},
			},
		},
	}

	if err := SyncModelToDB(ctx, db, model); err != nil {
		t.Fatalf("SyncModelToDB: %v", err)
	}

	store := NewSchemaStore(db)
	entities, err := store.ListEntityTypes(ctx)
	if err != nil || len(entities) != 1 || !bytes.Contains(entities[0].PropertyGroups, []byte("lgfv_ext")) {
		t.Fatalf("entity property_groups round-trip failed: %+v, err=%v", entities, err)
	}
	props, err := store.ListProperties(ctx, "Organization")
	if err != nil {
		t.Fatal(err)
	}
	var regCap *PropertyDefRow
	for _, p := range props {
		if p.Name == "reg_capital" {
			regCap = p
		}
	}
	if regCap == nil || regCap.StructRef != schema.BuiltinStructMoney || !bytes.Contains(regCap.TruthPolicy, []byte("exact_consensus")) {
		t.Fatalf("property struct_ref/truth_policy round-trip failed: %+v", regCap)
	}
	mappings, err := store.ListSourceMappings(ctx, "Organization")
	if err != nil || len(mappings) != 1 || !bytes.Contains(mappings[0].FieldProofs, []byte("artifact_metadata")) {
		t.Fatalf("source_mapping field_proofs round-trip failed: %+v, err=%v", mappings, err)
	}
	rels, err := store.ListRelationTypes(ctx)
	if err != nil || len(rels) != 1 || len(rels[0].SourceTypes) != 1 || rels[0].SourceTypes[0] != "CreditSubject" || len(rels[0].IdentityProps) != 1 || rels[0].IdentityProps[0] != "period" {
		t.Fatalf("relation phase1 columns round-trip failed: %+v, err=%v", rels, err)
	}
	structs, err := store.ListStructTypes(ctx)
	if err != nil || len(structs) != 1 || structs[0].Name != "LeaseInfo" {
		t.Fatalf("struct_type_def round-trip failed: %+v, err=%v", structs, err)
	}
	materials, err := store.ListMaterialSpecs(ctx)
	if err != nil || len(materials) != 2 {
		t.Fatalf("material_spec_def round-trip failed: %+v, err=%v", materials, err)
	}
	slots, err := store.ListSlotProfiles(ctx)
	if err != nil || len(slots) != 1 || len(slots[0].RequiredMaterials) != 2 {
		t.Fatalf("slot_profile_def round-trip failed: %+v, err=%v", slots, err)
	}
	ifaces, err := store.ListInterfaces(ctx)
	if err != nil || len(ifaces) != 1 || len(ifaces[0].Properties) != 1 || ifaces[0].Properties[0].StructRef != schema.BuiltinStructMoney {
		t.Fatalf("interface_property struct_ref round-trip failed: %+v, err=%v", ifaces, err)
	}

	// Verify modelpack.Install also persists all Phase 1 definitions cleanly into a fresh DB (M4).
	installDB, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer installDB.Close()
	if err := Migrate(ctx, installDB); err != nil {
		t.Fatal(err)
	}
	_, err = modelpack.Install(ctx, installDB, &modelpack.InstallInput{
		Manifest: &modelpack.Manifest{
			Name:          "credit-dd-v1",
			Version:       "1.0.0",
			Industry:      "banking",
			ModelPackType: modelpack.PackTypeL1Solution,
		},
		Model:       model,
		ContentHash: "sha256:test",
	}, false)
	if err != nil {
		t.Fatalf("modelpack.Install failed on Phase 1 model: %v", err)
	}
	installStore := NewSchemaStore(installDB)
	if st, err := installStore.ListStructTypes(ctx); err != nil || len(st) != 1 {
		t.Fatalf("modelpack.Install struct_types persistence failed: %+v, %v", st, err)
	}
	if sp, err := installStore.ListSlotProfiles(ctx); err != nil || len(sp) != 1 {
		t.Fatalf("modelpack.Install slot_profiles persistence failed: %+v, %v", sp, err)
	}
	if rels, err := installStore.ListRelationTypes(ctx); err != nil || len(rels) != 1 || len(rels[0].SourceTypes) != 1 ||
		rels[0].Direction != "directed" || rels[0].ForwardLabel != "合并报表包含" || rels[0].ReverseLabel != "纳入合并报表" {
		t.Fatalf("modelpack.Install relation persistence failed: %+v, %v", rels, err)
	}
	if opRow, err := store.GetOperationalSpec(ctx, "credit_dd"); err != nil || opRow == nil || !opRow.Spec.ProposalPolicy.EnforceProposalWriteGate {
		t.Fatalf("SyncModelToDB operational_spec_def round-trip failed: %+v, err=%v", opRow, err)
	}
	if opRow, err := installStore.GetOperationalSpec(ctx, "credit_dd"); err != nil || opRow == nil || len(opRow.Spec.IssuePolicy.WaiverApproverRoles) != 1 {
		t.Fatalf("modelpack.Install operational_spec_def round-trip failed: %+v, err=%v", opRow, err)
	}
}

func TestLegacyRelationDefinitions(t *testing.T) {
	ctx := t.Context()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// This table predates the two labels. Never infer them from the alias or
	// replace a historical direction until a validated definition is supplied.
	if _, err := db.ExecContext(ctx, `CREATE TABLE relation_type_def (
		type TEXT PRIMARY KEY, alias TEXT, description TEXT, source_entity TEXT, target_entity TEXT,
		cardinality TEXT, direction TEXT DEFAULT 'outgoing', discovery_mode TEXT, discovery_rule TEXT,
		confidence_threshold REAL, properties JSONB, embedding_vec BYTEA, schema_version TEXT);
		INSERT INTO relation_type_def (type,alias,source_entity,target_entity,cardinality,discovery_mode)
		VALUES ('parent','母公司','Company','Company','1:1','explicit')`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	check := func(cardinality, direction, forward, reverse string) {
		t.Helper()
		rows, err := NewSchemaStore(db).ListRelationTypes(ctx)
		if err != nil || len(rows) != 1 {
			t.Fatalf("read relations: %v, %v", rows, err)
		}
		r := rows[0]
		if r.Cardinality != cardinality || r.Direction != direction || r.ForwardLabel != forward || r.ReverseLabel != reverse {
			t.Fatalf("unexpected stored relation: %+v", r)
		}
	}
	check("1:1", "outgoing", "", "")
	m := &schema.OntologyModel{Domain: "sales", Version: "1",
		EntityTypes: map[string]schema.EntityTypeDef{"Company": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}}},
		Relations: []schema.RelationDef{{Type: "parent", Alias: "母公司", SourceEntity: "Company", TargetEntity: "Company",
			Cardinality: "N:1", ForwardLabel: "母公司为", ReverseLabel: "子公司为"}}}
	in := &modelpack.InstallInput{Model: m, Manifest: &modelpack.Manifest{Name: "sales", Version: "1", Industry: "sales", ModelPackType: modelpack.PackTypeL1Solution}, ContentHash: "test"}
	if err := SyncModelToDB(ctx, db, m); err == nil {
		t.Fatal("sync accepted missing direction")
	}
	for _, dryRun := range []bool{true, false} {
		if _, err := modelpack.Install(ctx, db, in, dryRun); err == nil {
			t.Fatal("install accepted missing direction")
		}
	}
	if rows, err := NewSchemaStore(db).ListEntityTypes(ctx); err != nil || len(rows) != 0 {
		t.Fatalf("partial sync before relation validation: %v, %v", rows, err)
	}
	check("1:1", "outgoing", "", "")
	r := &m.Relations[0]
	r.Direction = "directed"
	if err := SyncModelToDB(ctx, db, m); err != nil {
		t.Fatal(err)
	}
	check("N:1", "directed", "母公司为", "子公司为")
	r.Cardinality, r.Direction, r.ForwardLabel, r.ReverseLabel = "1:N", "bidirectional", "控股", "受控于"
	if _, err := modelpack.Install(ctx, db, in, false); err != nil {
		t.Fatal(err)
	}
	check("1:N", "bidirectional", "控股", "受控于")
	m.Relations = append(m.Relations, *r)
	if _, err := modelpack.Install(ctx, db, in, false); err == nil {
		t.Fatal("a matching content hash must not bypass duplicate relation validation")
	}
}
