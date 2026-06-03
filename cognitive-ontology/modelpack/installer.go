package modelpack

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"dintal.io/ontology/schema"
)

// InstallInput 安装输入
type InstallInput struct {
	Manifest    *Manifest
	Model       *schema.OntologyModel
	ContentHash string
}

// InstallReport 安装结果
type InstallReport struct {
	PackID           string
	Name             string
	Version          string
	ContentHash      string
	EntityCount      int
	RelationCount    int
	RuleCount        int
	ActionCount      int
	DryRun           bool
	AlreadyInstalled bool // 同 name+version+hash 已存在，未做任何写入
}

// Install 把 LoadedPack 写入 L0 定义表（事务内执行）
//
// 边界：只写 L0 schema_version / model_pack / entity_type_def / property_def /
// relation_type_def / rule_def / action_def。**不**写 L1 seed_data；种子实例属于
// 候选事实，必须经过事实入库的 TrustGate 流程。
func Install(ctx context.Context, db *sql.DB, in *InstallInput, dryRun bool) (*InstallReport, error) {
	if in == nil || in.Manifest == nil || in.Model == nil {
		return nil, fmt.Errorf("install: input is nil")
	}
	m := in.Manifest

	report := &InstallReport{
		Name:          m.Name,
		Version:       m.Version,
		ContentHash:   in.ContentHash,
		EntityCount:   len(in.Model.EntityTypes),
		RelationCount: len(in.Model.Relations),
		RuleCount:     len(in.Model.Logic),
		ActionCount:   len(in.Model.Actions),
		DryRun:        dryRun,
		PackID:        deriveID(m.Name, m.Version),
	}

	// 幂等：同 (name,version,content_hash) 已装则跳过
	var existing string
	err := db.QueryRowContext(ctx,
		`SELECT content_hash FROM model_pack WHERE name=? AND version=?`,
		m.Name, m.Version,
	).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("install: lookup existing: %w", err)
	}
	if err == nil && existing == in.ContentHash {
		report.AlreadyInstalled = true
		return report, nil
	}
	if err == nil && existing != in.ContentHash && !dryRun {
		// 同名同版本但内容不同 — Phase 1 拒绝，避免静默覆盖；后续走 diff 流程
		return nil, fmt.Errorf("install: pack %s@%s already installed with different content_hash (existing=%s, new=%s); aborting to avoid silent overwrite", m.Name, m.Version, existing, in.ContentHash)
	}

	if dryRun {
		return report, nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("install: begin tx: %w", err)
	}
	defer tx.Rollback()

	if err := writeSchemaVersion(ctx, tx, m, in.Model, in.ContentHash); err != nil {
		return nil, fmt.Errorf("schema_version: %w", err)
	}
	if err := writeModelPack(ctx, tx, report); err != nil {
		return nil, fmt.Errorf("model_pack: %w", err)
	}
	if err := writeEntityTypes(ctx, tx, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("entity_type_def: %w", err)
	}
	if err := writeRelations(ctx, tx, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("relation_type_def: %w", err)
	}
	if err := writeLogic(ctx, tx, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("logic_def: %w", err)
	}
	if err := writeSourceBindings(ctx, tx, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("source_binding_def: %w", err)
	}
	if err := writeActions(ctx, tx, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("action_def: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("install: commit: %w", err)
	}
	return report, nil
}

// === 各表写入 ===

func writeSchemaVersion(ctx context.Context, tx *sql.Tx, m *Manifest, model *schema.OntologyModel, hash string) error {
	summary := map[string]any{
		"industry":          m.Industry,
		"model_pack_type":   m.ModelPackType,
		"cognitive_domains": m.CognitiveDomains,
		"entity_count":      len(model.EntityTypes),
		"relation_count":    len(model.Relations),
		"rule_count":        len(model.Logic),
		"action_count":      len(model.Actions),
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO schema_version (version, domain, ontology_hash, changes_summary)
		 VALUES (?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE domain=VALUES(domain), ontology_hash=VALUES(ontology_hash), changes_summary=VALUES(changes_summary)`,
		m.Version, slugDomain(m), hash, mustJSON(summary),
	)
	return err
}

func writeModelPack(ctx context.Context, tx *sql.Tx, r *InstallReport) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO model_pack (id, name, domain, version, status, content_hash, model_pack_type, entity_count, relation_count, rule_count, action_count)
		 VALUES (?, ?, ?, ?, 'installed', ?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE
		   status='installed',
		   content_hash=VALUES(content_hash),
		   model_pack_type=VALUES(model_pack_type),
		   entity_count=VALUES(entity_count),
		   relation_count=VALUES(relation_count),
		   rule_count=VALUES(rule_count),
		   action_count=VALUES(action_count)`,
		r.PackID, r.Name, "", r.Version, r.ContentHash, "l1_solution_package",
		r.EntityCount, r.RelationCount, r.RuleCount, r.ActionCount,
	)
	return err
}

func writeEntityTypes(ctx context.Context, tx *sql.Tx, m *schema.OntologyModel, version string) error {
	for name, td := range m.EntityTypes {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO entity_type_def (name, alias, description, nl_definition, domain, identity_fields, conflict_strategy, storage_primary, storage_attachments, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?)
			 ON DUPLICATE KEY UPDATE
			   alias=VALUES(alias), description=VALUES(description), nl_definition=VALUES(nl_definition),
			   identity_fields=VALUES(identity_fields), conflict_strategy=VALUES(conflict_strategy),
			   storage_primary=VALUES(storage_primary), storage_attachments=VALUES(storage_attachments),
			   schema_version=VALUES(schema_version)`,
			name, td.Alias, td.Description, td.NLDefinition, m.Domain,
			mustJSON(td.IdentityFields), td.ConflictStrategy,
			td.Storage.Primary, td.Storage.Attachments, version,
		)
		if err != nil {
			return fmt.Errorf("entity %s: %w", name, err)
		}
		for pname, pd := range td.Properties {
			_, err := tx.ExecContext(ctx,
				`INSERT INTO property_def (entity_type, name, type, supply_kind, supply_descriptor, carrier, shape, required, description, display_label, validation, schema_version)
				 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
				 ON DUPLICATE KEY UPDATE
				   type=VALUES(type), supply_kind=VALUES(supply_kind), supply_descriptor=VALUES(supply_descriptor),
				   carrier=VALUES(carrier), shape=VALUES(shape), required=VALUES(required),
				   description=VALUES(description), display_label=VALUES(display_label),
				   validation=VALUES(validation), schema_version=VALUES(schema_version)`,
				name, pname, pd.Type, pd.Supply.Kind, mustJSON(pd.Supply.Descriptor), pd.Carrier, pd.Shape, pd.Required,
				pd.Description, pd.DisplayLabel, mustJSON(pd.Validation), version,
			)
			if err != nil {
				return fmt.Errorf("property %s.%s: %w", name, pname, err)
			}
		}
	}
	return nil
}

func writeRelations(ctx context.Context, tx *sql.Tx, m *schema.OntologyModel, version string) error {
	for _, r := range m.Relations {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO relation_type_def (type, alias, description, source_entity, target_entity, cardinality, direction, discovery_mode, discovery_rule, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?)
			 ON DUPLICATE KEY UPDATE
			   alias=VALUES(alias), description=VALUES(description),
			   source_entity=VALUES(source_entity), target_entity=VALUES(target_entity),
			   cardinality=VALUES(cardinality), direction=VALUES(direction),
			   discovery_mode=VALUES(discovery_mode), discovery_rule=VALUES(discovery_rule),
			   schema_version=VALUES(schema_version)`,
			r.Type, r.Alias, r.Description,
			r.SourceEntity, r.TargetEntity, r.Cardinality,
			defaultStr(r.Direction, "outgoing"),
			defaultStr(r.Discovery.Mode, "explicit"),
			r.Discovery.Rule, version,
		)
		if err != nil {
			return fmt.Errorf("relation %s: %w", r.Type, err)
		}
	}
	return nil
}

func writeLogic(ctx context.Context, tx *sql.Tx, m *schema.OntologyModel, version string) error {
	for _, l := range m.Logic {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO logic_def (id, name, description, intent, logic_type, resolution_kind, supply_kind, supply_descriptor, expression, model_ref, workflow_ref, applies_to, trigger_on, on_conflict, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
			 ON DUPLICATE KEY UPDATE
			   name=VALUES(name), description=VALUES(description),
			   intent=VALUES(intent), logic_type=VALUES(logic_type), resolution_kind=VALUES(resolution_kind),
			   supply_kind=VALUES(supply_kind), supply_descriptor=VALUES(supply_descriptor),
			   expression=VALUES(expression), model_ref=VALUES(model_ref), workflow_ref=VALUES(workflow_ref),
			   applies_to=VALUES(applies_to), trigger_on=VALUES(trigger_on), on_conflict=VALUES(on_conflict),
			   schema_version=VALUES(schema_version)`,
			l.ID, l.Name, l.Description, l.Intent, l.LogicType,
			defaultStr(l.Resolution.Kind, schema.ResolutionReasoning),
			l.Supply.Kind, mustJSON(l.Supply.Descriptor),
			l.Expression, l.ModelRef, l.WorkflowRef,
			l.AppliesTo, defaultStr(l.TriggerOn, "on_write"),
			l.OnConflict, version,
		)
		if err != nil {
			return fmt.Errorf("logic %s: %w", l.ID, err)
		}
	}
	return nil
}

func writeSourceBindings(ctx context.Context, tx *sql.Tx, m *schema.OntologyModel, version string) error {
	for ename, td := range m.EntityTypes {
		for _, bs := range td.BoundSources {
			_, err := tx.ExecContext(ctx,
				`INSERT INTO source_binding_def (entity_type, binding_key, provider_type, binds_entity, descriptor, field_map, identity_map, schema_version)
				 VALUES (?,?,?,?,?,?,?,?)
				 ON DUPLICATE KEY UPDATE
				   provider_type=VALUES(provider_type), binds_entity=VALUES(binds_entity),
				   descriptor=VALUES(descriptor), field_map=VALUES(field_map), identity_map=VALUES(identity_map),
				   schema_version=VALUES(schema_version)`,
				ename, bs.Key, bs.ProviderType, defaultStr(bs.BindsEntity, ename),
				mustJSON(bs.Descriptor), mustJSON(bs.FieldMap), mustJSON(bs.IdentityMap), version,
			)
			if err != nil {
				return fmt.Errorf("source_binding %s.%s: %w", ename, bs.Key, err)
			}
		}
	}
	return nil
}

func writeActions(ctx context.Context, tx *sql.Tx, m *schema.OntologyModel, version string) error {
	for _, a := range m.Actions {
		// action_def 表 target_entity 必填；包内 actions 可能没有 target，使用占位
		target := a.TargetEntity
		if target == "" {
			target = "_global"
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO action_def (id, name, alias, description, skill_ref, target_entity, schema_version)
			 VALUES (?,?,?,?,?,?,?)
			 ON DUPLICATE KEY UPDATE
			   name=VALUES(name), alias=VALUES(alias), description=VALUES(description),
			   skill_ref=VALUES(skill_ref), target_entity=VALUES(target_entity),
			   schema_version=VALUES(schema_version)`,
			a.ID, a.Name, a.Alias, a.Description,
			mustJSON(a.SkillRef), target, version,
		)
		if err != nil {
			return fmt.Errorf("action %s: %w", a.ID, err)
		}
	}
	return nil
}

// === helpers ===

func deriveID(name, version string) string {
	h := sha1.Sum([]byte(name + "@" + version))
	return name + "-" + hex.EncodeToString(h[:8])
}

func defaultStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func mustJSON(v any) []byte {
	if v == nil {
		return []byte("null")
	}
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("null")
	}
	return b
}

func slugDomain(m *Manifest) string {
	if m.Industry == "" {
		return m.Name
	}
	return m.Industry
}

// === query (for `pack list`) ===

// ListInstalled 读取 model_pack 表
func ListInstalled(ctx context.Context, db *sql.DB) ([]*Pack, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, name, version, COALESCE(domain,''),
		        COALESCE(model_pack_type,'l1_solution_package'),
		        COALESCE(content_hash,''), status,
		        COALESCE(entity_count,0), COALESCE(relation_count,0),
		        COALESCE(rule_count,0), COALESCE(action_count,0)
		 FROM model_pack
		 ORDER BY installed_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var packs []*Pack
	for rows.Next() {
		var p Pack
		if err := rows.Scan(&p.ID, &p.Name, &p.Version, &p.Domain,
			&p.ModelPackType, &p.ContentHash, &p.Status,
			&p.EntityCount, &p.RelationCount, &p.RuleCount, &p.ActionCount); err != nil {
			return nil, err
		}
		packs = append(packs, &p)
	}
	return packs, rows.Err()
}
