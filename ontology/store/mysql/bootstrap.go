package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
)

// Bootstrap 一键初始化：建表 + 加载模型包到 L0 表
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

// SyncModelToDB 将 OntologyModel 同步到 L0 定义表（幂等）
func SyncModelToDB(ctx context.Context, db *sql.DB, m *schema.OntologyModel) error {
	// entity_type_def
	for name, td := range m.EntityTypes {
		if err := td.NormalizeObjectFeatures(); err != nil {
			return fmt.Errorf("entity type %s: %w", name, err)
		}
		_, err := db.ExecContext(ctx,
			`INSERT INTO entity_type_def (name,alias,description,domain,identity_fields,conflict_strategy,storage_primary,storage_attachments,object_views,projections,property_groups,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE alias=VALUES(alias),description=VALUES(description),conflict_strategy=VALUES(conflict_strategy),object_views=VALUES(object_views),projections=VALUES(projections),property_groups=VALUES(property_groups),schema_version=VALUES(schema_version)`,
			name, td.Alias, td.Description, m.Domain, mustJSON(td.IdentityFields), td.ConflictStrategy, td.Storage.Primary, td.Storage.Attachments, mustJSON(td.ObjectViews), mustJSON(td.Projections), mustJSON(td.PropertyGroups), m.Version)
		if err != nil {
			return err
		}

		// property_def
		for pname, pdef := range td.Properties {
			pdef.NormalizeFederatedFeature()
			_, err := db.ExecContext(ctx,
				`INSERT INTO property_def (entity_type,name,type,struct_ref,supply_kind,supply_descriptor,truth_policy,carrier,shape,modality,cardinality,temporality,binding_ref,projections,required,description,storage,validation,schema_version)
				 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE type=VALUES(type),struct_ref=VALUES(struct_ref),supply_kind=VALUES(supply_kind),supply_descriptor=VALUES(supply_descriptor),truth_policy=VALUES(truth_policy),carrier=VALUES(carrier),shape=VALUES(shape),modality=VALUES(modality),cardinality=VALUES(cardinality),temporality=VALUES(temporality),binding_ref=VALUES(binding_ref),projections=VALUES(projections),required=VALUES(required),description=VALUES(description),validation=VALUES(validation),schema_version=VALUES(schema_version)`,
				name, pname, pdef.Type, pdef.StructRef, defaultSupplyKind(pdef.Supply.Kind), mustJSON(pdef.Supply.Descriptor), mustJSON(pdef.TruthPolicy), pdef.Carrier, pdef.Shape, pdef.Modality, pdef.Cardinality, mustJSON(pdef.Temporality), pdef.BindingRef, mustJSON(pdef.Projections), pdef.Required, pdef.Description, "registry", mustJSON(pdef.Validation), m.Version)
			if err != nil {
				return err
			}
		}

		// source_mapping_def
		for _, bs := range td.BoundMappings {
			binds := bs.BindsEntity
			if binds == "" {
				binds = name
			}
			_, err := db.ExecContext(ctx,
				`INSERT INTO source_mapping_def (entity_type,mapping_key,binds_entity,descriptor,field_map,field_proofs,identity_map,schema_version)
				 VALUES (?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE binds_entity=VALUES(binds_entity),descriptor=VALUES(descriptor),field_map=VALUES(field_map),field_proofs=VALUES(field_proofs),identity_map=VALUES(identity_map),schema_version=VALUES(schema_version)`,
				name, bs.Key, binds, mustJSON(bs.Descriptor), mustJSON(bs.FieldMap), mustJSON(bs.FieldProofs), mustJSON(bs.IdentityMap), m.Version)
			if err != nil {
				return err
			}
		}
	}

	for sname, st := range m.StructTypes {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO struct_type_def (name,alias,description,fields,schema_version)
			 VALUES (?,?,?,?,?) ON DUPLICATE KEY UPDATE alias=VALUES(alias),description=VALUES(description),fields=VALUES(fields),schema_version=VALUES(schema_version)`,
			sname, st.Alias, st.Description, mustJSON(st.Fields), m.Version); err != nil {
			return err
		}
	}
	for _, mat := range m.MaterialCatalog {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO material_spec_def (code,name,category,max_age_days,authority_level,description,schema_version)
			 VALUES (?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),category=VALUES(category),max_age_days=VALUES(max_age_days),authority_level=VALUES(authority_level),description=VALUES(description),schema_version=VALUES(schema_version)`,
			mat.Code, mat.Name, mat.Category, mat.MaxAgeDays, mat.AuthorityLevel, mat.Description, m.Version); err != nil {
			return err
		}
	}
	for _, sp := range m.SlotProfiles {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO slot_profile_def (id,name,description,target_kind,target_ref,relation_endpoint,role_filter,required_materials,optional_materials,logic_refs,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),description=VALUES(description),target_kind=VALUES(target_kind),target_ref=VALUES(target_ref),relation_endpoint=VALUES(relation_endpoint),role_filter=VALUES(role_filter),required_materials=VALUES(required_materials),optional_materials=VALUES(optional_materials),logic_refs=VALUES(logic_refs),schema_version=VALUES(schema_version)`,
			sp.ID, sp.Name, sp.Description, sp.TargetKind, sp.TargetRef, sp.RelationEndpoint, sp.RoleFilter, mustJSON(sp.RequiredMaterials), mustJSON(sp.OptionalMaterials), mustJSON(sp.LogicRefs), m.Version); err != nil {
			return err
		}
	}

	for _, binding := range m.StorageBindings {
		_, err := db.ExecContext(ctx,
			`INSERT INTO storage_binding_def (ref,entity_type,feature,connector_ref,locator,freshness,consistency,capabilities,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE entity_type=VALUES(entity_type),feature=VALUES(feature),connector_ref=VALUES(connector_ref),locator=VALUES(locator),freshness=VALUES(freshness),consistency=VALUES(consistency),capabilities=VALUES(capabilities),schema_version=VALUES(schema_version)`,
			binding.Ref, binding.EntityType, binding.Feature, binding.ConnectorRef, mustJSON(binding.Locator), binding.Freshness, binding.Consistency, mustJSON(binding.Capabilities), m.Version)
		if err != nil {
			return err
		}
	}

	// relation_type_def
	for _, rel := range m.Relations {
		_, err := db.ExecContext(ctx,
			`INSERT INTO relation_type_def (type,alias,description,link_kind,source_entity,source_types,target_entity,target_types,cardinality,direction,identity_props,truth_policy,discovery_mode,discovery_rule,derivation,confidence_threshold,properties,projections,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE alias=VALUES(alias),description=VALUES(description),link_kind=VALUES(link_kind),source_entity=VALUES(source_entity),source_types=VALUES(source_types),target_entity=VALUES(target_entity),target_types=VALUES(target_types),direction=VALUES(direction),identity_props=VALUES(identity_props),truth_policy=VALUES(truth_policy),discovery_mode=VALUES(discovery_mode),discovery_rule=VALUES(discovery_rule),derivation=VALUES(derivation),properties=VALUES(properties),projections=VALUES(projections),schema_version=VALUES(schema_version)`,
			rel.Type, rel.Alias, rel.Description, defaultStr(rel.LinkKind, schema.LinkKindDomainFact), rel.SourceEntity, mustJSON(rel.SourceTypes), rel.TargetEntity, mustJSON(rel.TargetTypes), rel.Cardinality, defaultStr(rel.Direction, "outgoing"), mustJSON(rel.IdentityProps), mustJSON(rel.TruthPolicy), defaultStr(rel.Discovery.Mode, "explicit"), rel.Discovery.Rule, mustJSON(rel.Derivation), rel.Discovery.ConfidenceThreshold, mustJSON(rel.Properties), mustJSON(rel.Projections), m.Version)
		if err != nil {
			return err
		}
	}

	// logic_def
	for _, l := range m.Logic {
		_, err := db.ExecContext(ctx,
			`INSERT INTO logic_def (id,name,description,intent,logic_type,resolution_kind,supply_kind,supply_descriptor,expression,model_ref,workflow_ref,applies_to,trigger_on,on_conflict,priority,strength,scope_json,reads_json,writes_json,condition_json,evidence_json,trace_json,governs_json,effective_from,effective_until,approver_role,schema_version)
				 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),intent=VALUES(intent),resolution_kind=VALUES(resolution_kind),expression=VALUES(expression),priority=VALUES(priority),strength=VALUES(strength),scope_json=VALUES(scope_json),reads_json=VALUES(reads_json),writes_json=VALUES(writes_json),condition_json=VALUES(condition_json),evidence_json=VALUES(evidence_json),trace_json=VALUES(trace_json),governs_json=VALUES(governs_json),effective_from=VALUES(effective_from),effective_until=VALUES(effective_until),approver_role=VALUES(approver_role),schema_version=VALUES(schema_version)`,
			l.ID, l.Name, l.Description, l.Intent, l.LogicType, defaultStr(l.Resolution.Kind, schema.ResolutionReasoning), defaultSupplyKind(l.Supply.Kind), mustJSON(l.Supply.Descriptor), l.Expression, l.ModelRef, l.WorkflowRef, l.AppliesTo, defaultStr(l.TriggerOn, "on_write"), l.OnConflict, l.Priority, l.Strength, mustJSON(l.Scope), mustJSON(l.Reads), mustJSON(l.Writes), mustJSON(l.Condition), mustJSON(l.Evidence), mustJSON(l.Trace), mustJSON(l.Governs), l.EffectiveFrom, l.EffectiveUntil, l.ApproverRole, m.Version)
		if err != nil {
			return err
		}
	}

	// action_def
	for _, action := range m.Actions {
		_, err := db.ExecContext(ctx,
			`INSERT INTO action_def (id,name,alias,description,skill_ref,target_entity,parameters,preconditions,effects,governance,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE alias=VALUES(alias),description=VALUES(description),skill_ref=VALUES(skill_ref),schema_version=VALUES(schema_version)`,
			action.ID, action.Name, action.Alias, action.Description, mustJSON(action.SkillRef), action.TargetEntity, mustJSON(action.Parameters), mustJSON(action.Preconditions), mustJSON(action.Effects), mustJSON(action.Governance), m.Version)
		if err != nil {
			return err
		}
	}

	// event_type_def
	for _, evt := range m.EventTypes {
		_, err := db.ExecContext(ctx,
			`INSERT INTO event_type_def (name,alias,category,related_entities,properties,triggers,schema_version)
			 VALUES (?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE alias=VALUES(alias),related_entities=VALUES(related_entities),schema_version=VALUES(schema_version)`,
			evt.Name, evt.Alias, evt.Category, mustJSON(evt.RelatedEntities), mustJSON(evt.Properties), mustJSON(evt.Triggers), m.Version)
		if err != nil {
			return err
		}
	}

	// interface_def + properties + implementations
	for _, iface := range m.Interfaces {
		db.ExecContext(ctx,
			`INSERT INTO interface_def (name,alias,description,schema_version) VALUES (?,?,?,?) ON DUPLICATE KEY UPDATE alias=VALUES(alias),description=VALUES(description)`,
			iface.Name, iface.Alias, iface.Description, m.Version)
		for _, sp := range iface.SharedProperties {
			db.ExecContext(ctx,
				`INSERT INTO interface_property (interface_name,name,type,struct_ref,semantic_role,required) VALUES (?,?,?,?,?,?) ON DUPLICATE KEY UPDATE type=VALUES(type),struct_ref=VALUES(struct_ref),semantic_role=VALUES(semantic_role),required=VALUES(required)`,
				iface.Name, sp.Name, sp.Type, sp.StructRef, sp.SemanticRole, sp.Required)
		}
		for _, impl := range iface.Implementations {
			db.ExecContext(ctx,
				`INSERT INTO interface_implementation (interface_name,entity_type,property_bindings) VALUES (?,?,?) ON DUPLICATE KEY UPDATE property_bindings=VALUES(property_bindings)`,
				iface.Name, impl.EntityType, mustJSON(impl.PropertyBindings))
		}
	}

	// model_version
	for _, mv := range m.ModelVersions {
		_, err := db.ExecContext(ctx,
			`INSERT INTO model_version (id,name,alias,provider,model_type,version,artifact_uri,external_platform,capability_profiles,evaluation_evidence,status,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),capability_profiles=VALUES(capability_profiles),evaluation_evidence=VALUES(evaluation_evidence),status=VALUES(status),schema_version=VALUES(schema_version)`,
			mv.ID, mv.Name, mv.Alias, mv.Provider, mv.ModelType, mv.Version, mv.ArtifactURI, mv.ExternalPlatform, mustJSON(mv.CapabilityProfiles), mustJSON(mv.EvaluationEvidence), mv.Status, m.Version)
		if err != nil {
			return err
		}
	}

	return nil
}

func mustJSON(v any) []byte {
	if v == nil {
		return []byte("null")
	}
	b, _ := json.Marshal(v)
	return b
}

func defaultStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// defaultSupplyKind 兜底 supply.kind，缺省按 declared（值写死 pack，无上游供给者）。
func defaultSupplyKind(k string) string {
	if k == "" {
		return schema.SupplyDeclared
	}
	return k
}
