package supabase

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Bootstrap 一键初始化：建表 + 加载模型包到 PostgreSQL L0 表。
func Bootstrap(ctx context.Context, db *sql.DB, modelPackPath string) (*schema.OntologyModel, error) {
	if err := Migrate(ctx, db); err != nil {
		return nil, fmt.Errorf("bootstrap migrate: %w", err)
	}
	model, err := loader.LoadYAML(modelPackPath)
	if err != nil {
		return nil, fmt.Errorf("bootstrap load yaml: %w", err)
	}
	if err := SyncModelToDB(ctx, db, model); err != nil {
		return nil, fmt.Errorf("bootstrap sync: %w", err)
	}
	return model, nil
}

// SyncModelToDB 将 OntologyModel 同步到 PostgreSQL L0 定义表（幂等）。
func SyncModelToDB(ctx context.Context, db *sql.DB, m *schema.OntologyModel) error {
	if err := modelcheck.ValidateRelationDefinitions(m); err != nil {
		return err
	}
	for name, td := range m.EntityTypes {
		if err := td.NormalizeObjectFeatures(); err != nil {
			return fmt.Errorf("entity type %s: %w", name, err)
		}
		_, err := pgExec(ctx, db,
			`INSERT INTO entity_type_def (name,object_kind,alias,description,domain,identity_fields,conflict_strategy,storage_primary,storage_attachments,object_views,projections,property_groups,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)
			 ON CONFLICT (name) DO UPDATE SET object_kind=EXCLUDED.object_kind,alias=EXCLUDED.alias,description=EXCLUDED.description,conflict_strategy=EXCLUDED.conflict_strategy,object_views=EXCLUDED.object_views,projections=EXCLUDED.projections,property_groups=EXCLUDED.property_groups,schema_version=EXCLUDED.schema_version,updated_at=NOW()`,
			name, defaultStr(td.ObjectKind, schema.ObjectKindEntity), td.Alias, td.Description, m.Domain, mustJSON(td.IdentityFields), td.ConflictStrategy, td.Storage.Primary, td.Storage.Attachments, mustJSON(td.ObjectViews), mustJSON(td.Projections), mustJSON(td.PropertyGroups), m.Version)
		if err != nil {
			return err
		}

		for pname, pdef := range td.Properties {
			pdef.NormalizeFederatedFeature()
			_, err := pgExec(ctx, db,
				`INSERT INTO property_def (entity_type,name,type,struct_ref,supply_kind,supply_descriptor,truth_policy,carrier,shape,modality,cardinality,temporality,binding_ref,projections,required,description,storage,validation,schema_version)
				 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
				 ON CONFLICT (entity_type,name) DO UPDATE SET type=EXCLUDED.type,struct_ref=EXCLUDED.struct_ref,supply_kind=EXCLUDED.supply_kind,supply_descriptor=EXCLUDED.supply_descriptor,truth_policy=EXCLUDED.truth_policy,carrier=EXCLUDED.carrier,shape=EXCLUDED.shape,modality=EXCLUDED.modality,cardinality=EXCLUDED.cardinality,temporality=EXCLUDED.temporality,binding_ref=EXCLUDED.binding_ref,projections=EXCLUDED.projections,required=EXCLUDED.required,description=EXCLUDED.description,validation=EXCLUDED.validation,schema_version=EXCLUDED.schema_version`,
				name, pname, pdef.Type, pdef.StructRef, defaultSupplyKind(pdef.Supply.Kind), mustJSON(pdef.Supply.Descriptor), mustJSON(pdef.TruthPolicy), pdef.Carrier, pdef.Shape, pdef.Modality, pdef.Cardinality, mustJSON(pdef.Temporality), pdef.BindingRef, mustJSON(pdef.Projections), pdef.Required, pdef.Description, "registry", mustJSON(pdef.Validation), m.Version)
			if err != nil {
				return err
			}
		}

		for _, bs := range td.BoundMappings {
			binds := bs.BindsEntity
			if binds == "" {
				binds = name
			}
			_, err := pgExec(ctx, db,
				`INSERT INTO source_mapping_def (entity_type,mapping_key,binds_entity,descriptor,field_map,field_proofs,identity_map,schema_version)
				 VALUES (?,?,?,?,?,?,?,?)
				 ON CONFLICT (entity_type,mapping_key) DO UPDATE SET binds_entity=EXCLUDED.binds_entity,descriptor=EXCLUDED.descriptor,field_map=EXCLUDED.field_map,field_proofs=EXCLUDED.field_proofs,identity_map=EXCLUDED.identity_map,schema_version=EXCLUDED.schema_version,updated_at=NOW()`,
				name, bs.Key, binds, mustJSON(bs.Descriptor), mustJSON(bs.FieldMap), mustJSON(bs.FieldProofs), mustJSON(bs.IdentityMap), m.Version)
			if err != nil {
				return err
			}
		}
	}

	for sname, st := range m.StructTypes {
		if _, err := pgExec(ctx, db,
			`INSERT INTO struct_type_def (name,alias,description,fields,schema_version)
			 VALUES (?,?,?,?,?)
			 ON CONFLICT (name) DO UPDATE SET alias=EXCLUDED.alias,description=EXCLUDED.description,fields=EXCLUDED.fields,schema_version=EXCLUDED.schema_version`,
			sname, st.Alias, st.Description, mustJSON(st.Fields), m.Version); err != nil {
			return err
		}
	}
	for _, mat := range m.MaterialCatalog {
		if _, err := pgExec(ctx, db,
			`INSERT INTO material_spec_def (code,name,category,max_age_days,authority_level,description,schema_version)
			 VALUES (?,?,?,?,?,?,?)
			 ON CONFLICT (code) DO UPDATE SET name=EXCLUDED.name,category=EXCLUDED.category,max_age_days=EXCLUDED.max_age_days,authority_level=EXCLUDED.authority_level,description=EXCLUDED.description,schema_version=EXCLUDED.schema_version`,
			mat.Code, mat.Name, mat.Category, mat.MaxAgeDays, mat.AuthorityLevel, mat.Description, m.Version); err != nil {
			return err
		}
	}
	for _, sp := range m.SlotProfiles {
		if _, err := pgExec(ctx, db,
			`INSERT INTO slot_profile_def (id,name,description,target_kind,target_ref,relation_endpoint,role_filter,required_materials,optional_materials,logic_refs,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?)
			 ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name,description=EXCLUDED.description,target_kind=EXCLUDED.target_kind,target_ref=EXCLUDED.target_ref,relation_endpoint=EXCLUDED.relation_endpoint,role_filter=EXCLUDED.role_filter,required_materials=EXCLUDED.required_materials,optional_materials=EXCLUDED.optional_materials,logic_refs=EXCLUDED.logic_refs,schema_version=EXCLUDED.schema_version`,
			sp.ID, sp.Name, sp.Description, sp.TargetKind, sp.TargetRef, sp.RelationEndpoint, sp.RoleFilter, mustJSON(sp.RequiredMaterials), mustJSON(sp.OptionalMaterials), mustJSON(sp.LogicRefs), m.Version); err != nil {
			return err
		}
	}

	if opSpec, ok := m.EffectiveOperationalSpec(); ok {
		if _, err := pgExec(ctx, db,
			`INSERT INTO operational_spec_def (domain,case_policy,artifact_policy,issue_policy,proposal_policy,schema_version)
			 VALUES (?,?,?,?,?,?)
			 ON CONFLICT (domain) DO UPDATE SET case_policy=EXCLUDED.case_policy,artifact_policy=EXCLUDED.artifact_policy,issue_policy=EXCLUDED.issue_policy,proposal_policy=EXCLUDED.proposal_policy,schema_version=EXCLUDED.schema_version,updated_at=NOW()`,
			defaultStr(m.Domain, "default"), mustJSON(opSpec.CasePolicy), mustJSON(opSpec.ArtifactPolicy), mustJSON(opSpec.IssuePolicy), mustJSON(opSpec.ProposalPolicy), m.Version); err != nil {
			return err
		}
	}

	for _, binding := range m.StorageBindings {
		_, err := pgExec(ctx, db,
			`INSERT INTO storage_binding_def (ref,entity_type,feature,connector_ref,locator,freshness,consistency,capabilities,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?)
			 ON CONFLICT (ref) DO UPDATE SET entity_type=EXCLUDED.entity_type,feature=EXCLUDED.feature,connector_ref=EXCLUDED.connector_ref,locator=EXCLUDED.locator,freshness=EXCLUDED.freshness,consistency=EXCLUDED.consistency,capabilities=EXCLUDED.capabilities,schema_version=EXCLUDED.schema_version,updated_at=NOW()`,
			binding.Ref, binding.EntityType, binding.Feature, binding.ConnectorRef, mustJSON(binding.Locator), binding.Freshness, binding.Consistency, mustJSON(binding.Capabilities), m.Version)
		if err != nil {
			return err
		}
	}

	for _, rel := range m.Relations {
		_, err := pgExec(ctx, db,
			`INSERT INTO relation_type_def (type,alias,description,link_kind,source_entity,source_types,target_entity,target_types,
			 cardinality,direction,forward_label,reverse_label,identity_props,truth_policy,discovery_mode,discovery_rule,
			 derivation,confidence_threshold,properties,projections,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
			 ON CONFLICT (type) DO UPDATE SET alias=excluded.alias,description=excluded.description,link_kind=excluded.link_kind,
			 source_entity=excluded.source_entity,source_types=excluded.source_types,target_entity=excluded.target_entity,target_types=excluded.target_types,
			 cardinality=excluded.cardinality,direction=excluded.direction,forward_label=excluded.forward_label,reverse_label=excluded.reverse_label,
			 identity_props=excluded.identity_props,truth_policy=excluded.truth_policy,discovery_mode=excluded.discovery_mode,
			 discovery_rule=excluded.discovery_rule,derivation=excluded.derivation,properties=excluded.properties,
			 projections=excluded.projections,schema_version=excluded.schema_version`,
			rel.Type, rel.Alias, rel.Description, defaultStr(rel.LinkKind, schema.LinkKindDomainFact),
			rel.SourceEntity, mustJSON(rel.SourceTypes), rel.TargetEntity, mustJSON(rel.TargetTypes),
			rel.Cardinality, rel.Direction, rel.ForwardLabel, rel.ReverseLabel, mustJSON(rel.IdentityProps), mustJSON(rel.TruthPolicy),
			defaultStr(rel.Discovery.Mode, "explicit"), rel.Discovery.Rule, mustJSON(rel.Derivation), rel.Discovery.ConfidenceThreshold,
			mustJSON(rel.Properties), mustJSON(rel.Projections), m.Version)
		if err != nil {
			return err
		}
	}

	for _, l := range m.Logic {
		_, err := pgExec(ctx, db,
			`INSERT INTO logic_def (id,name,description,intent,logic_type,resolution_kind,supply_kind,supply_descriptor,expression,model_ref,workflow_ref,applies_to,trigger_on,on_conflict,priority,strength,scope_json,reads_json,writes_json,condition_json,evidence_json,trace_json,governs_json,effective_from,effective_until,approver_role,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
			 ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name,intent=EXCLUDED.intent,resolution_kind=EXCLUDED.resolution_kind,expression=EXCLUDED.expression,priority=EXCLUDED.priority,strength=EXCLUDED.strength,scope_json=EXCLUDED.scope_json,reads_json=EXCLUDED.reads_json,writes_json=EXCLUDED.writes_json,condition_json=EXCLUDED.condition_json,evidence_json=EXCLUDED.evidence_json,trace_json=EXCLUDED.trace_json,governs_json=EXCLUDED.governs_json,effective_from=EXCLUDED.effective_from,effective_until=EXCLUDED.effective_until,approver_role=EXCLUDED.approver_role,schema_version=EXCLUDED.schema_version`,
			l.ID, l.Name, l.Description, l.Intent, l.LogicType, defaultStr(l.Resolution.Kind, schema.ResolutionReasoning), defaultSupplyKind(l.Supply.Kind), mustJSON(l.Supply.Descriptor), l.Expression, l.ModelRef, l.WorkflowRef, l.AppliesTo, defaultStr(l.TriggerOn, "on_write"), l.OnConflict, l.Priority, l.Strength, mustJSON(l.Scope), mustJSON(l.Reads), mustJSON(l.Writes), mustJSON(l.Condition), mustJSON(l.Evidence), mustJSON(l.Trace), mustJSON(l.Governs), l.EffectiveFrom, l.EffectiveUntil, l.ApproverRole, m.Version)
		if err != nil {
			return err
		}
	}

	for _, action := range m.Actions {
		_, err := pgExec(ctx, db,
			`INSERT INTO action_def (id,name,alias,description,skill_ref,target_entity,parameters,preconditions,effects,governance,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?)
			 ON CONFLICT (id) DO UPDATE SET alias=EXCLUDED.alias,description=EXCLUDED.description,skill_ref=EXCLUDED.skill_ref,governance=EXCLUDED.governance,schema_version=EXCLUDED.schema_version`,
			action.ID, action.Name, action.Alias, action.Description, mustJSON(action.SkillRef), defaultStr(action.TargetEntity, "_global"), mustJSON(action.Parameters), mustJSON(action.Preconditions), mustJSON(action.Effects), mustJSON(action.Governance), m.Version)
		if err != nil {
			return err
		}
	}

	for _, evt := range m.EventTypes {
		_, err := pgExec(ctx, db,
			`INSERT INTO event_type_def (name,alias,category,related_entities,properties,triggers,schema_version)
			 VALUES (?,?,?,?,?,?,?)
			 ON CONFLICT (name) DO UPDATE SET alias=EXCLUDED.alias,related_entities=EXCLUDED.related_entities,schema_version=EXCLUDED.schema_version`,
			evt.Name, evt.Alias, evt.Category, mustJSON(evt.RelatedEntities), mustJSON(evt.Properties), mustJSON(evt.Triggers), m.Version)
		if err != nil {
			return err
		}
	}

	for _, iface := range m.Interfaces {
		if _, err := pgExec(ctx, db,
			`INSERT INTO interface_def (name,alias,description,schema_version) VALUES (?,?,?,?) ON CONFLICT (name) DO UPDATE SET alias=EXCLUDED.alias,description=EXCLUDED.description`,
			iface.Name, iface.Alias, iface.Description, m.Version); err != nil {
			return err
		}
		for _, sp := range iface.SharedProperties {
			if _, err := pgExec(ctx, db,
				`INSERT INTO interface_property (interface_name,name,type,struct_ref,semantic_role,required) VALUES (?,?,?,?,?,?) ON CONFLICT (interface_name,name) DO UPDATE SET type=EXCLUDED.type,struct_ref=EXCLUDED.struct_ref,semantic_role=EXCLUDED.semantic_role,required=EXCLUDED.required`,
				iface.Name, sp.Name, sp.Type, sp.StructRef, sp.SemanticRole, sp.Required); err != nil {
				return err
			}
		}
		for _, impl := range iface.Implementations {
			if _, err := pgExec(ctx, db,
				`INSERT INTO interface_implementation (interface_name,entity_type,property_bindings) VALUES (?,?,?) ON CONFLICT (interface_name,entity_type) DO UPDATE SET property_bindings=EXCLUDED.property_bindings`,
				iface.Name, impl.EntityType, mustJSON(impl.PropertyBindings)); err != nil {
				return err
			}
		}
	}

	for _, mv := range m.ModelVersions {
		_, err := pgExec(ctx, db,
			`INSERT INTO model_version (id,name,alias,provider,model_type,version,artifact_uri,external_platform,capability_profiles,evaluation_evidence,status,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
			 ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name,capability_profiles=EXCLUDED.capability_profiles,evaluation_evidence=EXCLUDED.evaluation_evidence,status=EXCLUDED.status,schema_version=EXCLUDED.schema_version,updated_at=NOW()`,
			mv.ID, mv.Name, mv.Alias, mv.Provider, mv.ModelType, mv.Version, mv.ArtifactURI, mv.ExternalPlatform, mustJSON(mv.CapabilityProfiles), mustJSON(mv.EvaluationEvidence), mv.Status, m.Version)
		if err != nil {
			return err
		}
	}

	return nil
}

func defaultSupplyKind(k string) string {
	if k == "" {
		return schema.SupplyDeclared
	}
	return k
}

// RequireEmptyWorkspace prevents an empty startup from masking an installed
// ontology or business facts. Migration history and platform settings may exist.
func RequireEmptyWorkspace(ctx context.Context, db *sql.DB) error {
	var populated bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM model_pack)
		OR EXISTS (SELECT FROM entity_type_def) OR EXISTS (SELECT FROM relation_type_def)
		OR EXISTS (SELECT FROM entity) OR EXISTS (SELECT FROM entity_relation)`).Scan(&populated); err != nil {
		return fmt.Errorf("inspect workspace: %w", err)
	}
	if populated {
		return fmt.Errorf("workspace already contains a model or facts; specify -model-pack")
	}
	return nil
}
