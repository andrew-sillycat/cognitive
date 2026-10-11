package sqlite

import (
	"context"
	"database/sql"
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

// SyncModelToDB 将 OntologyModel 同步到 L0 定义表（幂等）。
// 与 mysql 版差异：ON DUPLICATE KEY UPDATE col=VALUES(col) → ON CONFLICT(主键) DO UPDATE SET col=excluded.col；
// INSERT IGNORE → INSERT OR IGNORE。各 ON CONFLICT 目标列见行内注释（均对应 migrate.go 的唯一约束）。
func SyncModelToDB(ctx context.Context, db *sql.DB, m *schema.OntologyModel) error {
	// entity_type_def — PK name
	for name, td := range m.EntityTypes {
		if err := td.NormalizeObjectFeatures(); err != nil {
			return fmt.Errorf("entity type %s: %w", name, err)
		}
		_, err := db.ExecContext(ctx,
			`INSERT INTO entity_type_def (name,alias,description,domain,identity_fields,conflict_strategy,storage_primary,storage_attachments,object_views,projections,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET alias=excluded.alias,description=excluded.description,conflict_strategy=excluded.conflict_strategy,object_views=excluded.object_views,projections=excluded.projections,schema_version=excluded.schema_version`,
			name, td.Alias, td.Description, m.Domain, mustJSON(td.IdentityFields), td.ConflictStrategy, td.Storage.Primary, td.Storage.Attachments, mustJSON(td.ObjectViews), mustJSON(td.Projections), m.Version)
		if err != nil {
			return err
		}

		// property_def — UNIQUE (entity_type, name)
		for pname, pdef := range td.Properties {
			pdef.NormalizeFederatedFeature()
			_, err := db.ExecContext(ctx,
				`INSERT INTO property_def (entity_type,name,type,supply_kind,supply_descriptor,carrier,shape,modality,cardinality,temporality,binding_ref,projections,required,description,storage,validation,schema_version)
				 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(entity_type,name) DO UPDATE SET type=excluded.type,supply_kind=excluded.supply_kind,supply_descriptor=excluded.supply_descriptor,carrier=excluded.carrier,shape=excluded.shape,modality=excluded.modality,cardinality=excluded.cardinality,temporality=excluded.temporality,binding_ref=excluded.binding_ref,projections=excluded.projections,required=excluded.required,description=excluded.description,validation=excluded.validation,schema_version=excluded.schema_version`,
				name, pname, pdef.Type, defaultSupplyKind(pdef.Supply.Kind), mustJSON(pdef.Supply.Descriptor), pdef.Carrier, pdef.Shape, pdef.Modality, pdef.Cardinality, mustJSON(pdef.Temporality), pdef.BindingRef, mustJSON(pdef.Projections), pdef.Required, pdef.Description, "registry", mustJSON(pdef.Validation), m.Version)
			if err != nil {
				return err
			}
		}

		// source_mapping_def — UNIQUE (entity_type, mapping_key)
		for _, bs := range td.BoundMappings {
			binds := bs.BindsEntity
			if binds == "" {
				binds = name
			}
			_, err := db.ExecContext(ctx,
				`INSERT INTO source_mapping_def (entity_type,mapping_key,binds_entity,descriptor,field_map,identity_map,schema_version)
				 VALUES (?,?,?,?,?,?,?) ON CONFLICT(entity_type,mapping_key) DO UPDATE SET binds_entity=excluded.binds_entity,descriptor=excluded.descriptor,field_map=excluded.field_map,identity_map=excluded.identity_map,schema_version=excluded.schema_version`,
				name, bs.Key, binds, mustJSON(bs.Descriptor), mustJSON(bs.FieldMap), mustJSON(bs.IdentityMap), m.Version)
			if err != nil {
				return err
			}
		}
	}

	for _, binding := range m.StorageBindings {
		_, err := db.ExecContext(ctx,
			`INSERT INTO storage_binding_def (ref,entity_type,feature,connector_ref,locator,freshness,consistency,capabilities,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?) ON CONFLICT(ref) DO UPDATE SET entity_type=excluded.entity_type,feature=excluded.feature,connector_ref=excluded.connector_ref,locator=excluded.locator,freshness=excluded.freshness,consistency=excluded.consistency,capabilities=excluded.capabilities,schema_version=excluded.schema_version`,
			binding.Ref, binding.EntityType, binding.Feature, binding.ConnectorRef, mustJSON(binding.Locator), binding.Freshness, binding.Consistency, mustJSON(binding.Capabilities), m.Version)
		if err != nil {
			return err
		}
	}

	// relation_type_def — PK type
	for _, rel := range m.Relations {
		_, err := db.ExecContext(ctx,
			`INSERT INTO relation_type_def (type,alias,source_entity,target_entity,cardinality,discovery_mode,discovery_rule,confidence_threshold,properties,projections,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(type) DO UPDATE SET alias=excluded.alias,source_entity=excluded.source_entity,target_entity=excluded.target_entity,projections=excluded.projections,schema_version=excluded.schema_version`,
			rel.Type, rel.Alias, rel.SourceEntity, rel.TargetEntity, rel.Cardinality, rel.Discovery.Mode, rel.Discovery.Rule, rel.Discovery.ConfidenceThreshold, mustJSON(rel.Properties), mustJSON(rel.Projections), m.Version)
		if err != nil {
			return err
		}
	}

	// logic_def — PK id
	for _, l := range m.Logic {
		_, err := db.ExecContext(ctx,
			`INSERT INTO logic_def (id,name,description,intent,logic_type,resolution_kind,supply_kind,supply_descriptor,expression,model_ref,workflow_ref,applies_to,trigger_on,on_conflict,priority,strength,scope_json,reads_json,writes_json,condition_json,evidence_json,trace_json,governs_json,effective_from,effective_until,approver_role,schema_version)
				 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,intent=excluded.intent,resolution_kind=excluded.resolution_kind,expression=excluded.expression,priority=excluded.priority,strength=excluded.strength,scope_json=excluded.scope_json,reads_json=excluded.reads_json,writes_json=excluded.writes_json,condition_json=excluded.condition_json,evidence_json=excluded.evidence_json,trace_json=excluded.trace_json,governs_json=excluded.governs_json,effective_from=excluded.effective_from,effective_until=excluded.effective_until,approver_role=excluded.approver_role,schema_version=excluded.schema_version`,
			l.ID, l.Name, l.Description, l.Intent, l.LogicType, defaultStr(l.Resolution.Kind, schema.ResolutionReasoning), defaultSupplyKind(l.Supply.Kind), mustJSON(l.Supply.Descriptor), l.Expression, l.ModelRef, l.WorkflowRef, l.AppliesTo, defaultStr(l.TriggerOn, "on_write"), l.OnConflict, l.Priority, l.Strength, mustJSON(l.Scope), mustJSON(l.Reads), mustJSON(l.Writes), mustJSON(l.Condition), mustJSON(l.Evidence), mustJSON(l.Trace), mustJSON(l.Governs), l.EffectiveFrom, l.EffectiveUntil, l.ApproverRole, m.Version)
		if err != nil {
			return err
		}
	}

	// action_def — PK id
	for _, action := range m.Actions {
		_, err := db.ExecContext(ctx,
			`INSERT INTO action_def (id,name,alias,description,skill_ref,target_entity,parameters,preconditions,effects,governance,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET alias=excluded.alias,description=excluded.description,skill_ref=excluded.skill_ref,schema_version=excluded.schema_version`,
			action.ID, action.Name, action.Alias, action.Description, mustJSON(action.SkillRef), action.TargetEntity, mustJSON(action.Parameters), mustJSON(action.Preconditions), mustJSON(action.Effects), mustJSON(action.Governance), m.Version)
		if err != nil {
			return err
		}
	}

	// event_type_def — PK name
	for _, evt := range m.EventTypes {
		_, err := db.ExecContext(ctx,
			`INSERT INTO event_type_def (name,alias,category,related_entities,properties,triggers,schema_version)
			 VALUES (?,?,?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET alias=excluded.alias,related_entities=excluded.related_entities,schema_version=excluded.schema_version`,
			evt.Name, evt.Alias, evt.Category, mustJSON(evt.RelatedEntities), mustJSON(evt.Properties), mustJSON(evt.Triggers), m.Version)
		if err != nil {
			return err
		}
	}

	// interface_def + properties + implementations
	for _, iface := range m.Interfaces {
		db.ExecContext(ctx,
			`INSERT INTO interface_def (name,alias,description,schema_version) VALUES (?,?,?,?) ON CONFLICT(name) DO UPDATE SET alias=excluded.alias,description=excluded.description`,
			iface.Name, iface.Alias, iface.Description, m.Version)
		for _, sp := range iface.SharedProperties {
			// interface_property — UNIQUE (interface_name, name)；INSERT IGNORE → INSERT OR IGNORE
			db.ExecContext(ctx,
				`INSERT OR IGNORE INTO interface_property (interface_name,name,type,semantic_role,required) VALUES (?,?,?,?,?)`,
				iface.Name, sp.Name, sp.Type, sp.SemanticRole, sp.Required)
		}
		for _, impl := range iface.Implementations {
			// interface_implementation — UNIQUE (interface_name, entity_type)
			db.ExecContext(ctx,
				`INSERT INTO interface_implementation (interface_name,entity_type,property_bindings) VALUES (?,?,?) ON CONFLICT(interface_name,entity_type) DO UPDATE SET property_bindings=excluded.property_bindings`,
				iface.Name, impl.EntityType, mustJSON(impl.PropertyBindings))
		}
	}

	// model_version — PK id
	for _, mv := range m.ModelVersions {
		_, err := db.ExecContext(ctx,
			`INSERT INTO model_version (id,name,alias,provider,model_type,version,artifact_uri,external_platform,capability_profiles,evaluation_evidence,status,schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,capability_profiles=excluded.capability_profiles,evaluation_evidence=excluded.evaluation_evidence,status=excluded.status,schema_version=excluded.schema_version`,
			mv.ID, mv.Name, mv.Alias, mv.Provider, mv.ModelType, mv.Version, mv.ArtifactURI, mv.ExternalPlatform, mustJSON(mv.CapabilityProfiles), mustJSON(mv.EvaluationEvidence), mv.Status, m.Version)
		if err != nil {
			return err
		}
	}

	return nil
}
