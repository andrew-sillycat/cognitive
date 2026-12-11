package modelpack

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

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
// dialect 标识当前 *sql.DB 的 SQL 方言，决定 upsert 子句写法。
// 与 store/{mysql,sqlite} 的镜像约定一致：mysql 用 ON DUPLICATE KEY UPDATE col=VALUES(col)，
// sqlite 用 ON CONFLICT(key) DO UPDATE SET col=excluded.col。
type dialect string

const (
	dialectMySQL  dialect = "mysql"
	dialectSQLite dialect = "sqlite"
)

// detectDialect 通过探测 SQL 判方言：sqlite 认 sqlite_version()，mysql 不认。
// 一次轻量往返，Install 本身是低频操作，开销可忽略。
func detectDialect(db *sql.DB) dialect {
	var v string
	if err := db.QueryRow(`SELECT sqlite_version()`).Scan(&v); err == nil {
		return dialectSQLite
	}
	return dialectMySQL
}

// upsertClause 返回 INSERT 之后的 upsert 子句（不含前导空格）。
//   - mysql: ON DUPLICATE KEY UPDATE <col>=VALUES(<col>), <literal>, ...
//   - sqlite: ON CONFLICT(<conflictTarget>) DO UPDATE SET <col>=excluded.<col>, <literal>, ...
//
// setCols：取插入值回写的列（mysql=VALUES(col)，sqlite=excluded.col）。
// literals：字面赋值（如 status='installed'），两种方言原样透传。
// conflictTarget：sqlite 的冲突目标列名，单列如 "name"，复合如 "entity_type,name"（**不带外层括号**，由本函数补；对齐 bootstrap.go 既有写法）。
func upsertClause(d dialect, conflictTarget string, setCols []string, literals ...string) string {
	var parts []string
	switch d {
	case dialectSQLite:
		for _, c := range setCols {
			parts = append(parts, c+"=excluded."+c)
		}
		parts = append(parts, literals...)
		return "ON CONFLICT(" + conflictTarget + ") DO UPDATE SET " + strings.Join(parts, ", ")
	default:
		for _, c := range setCols {
			parts = append(parts, c+"=VALUES("+c+")")
		}
		parts = append(parts, literals...)
		return "ON DUPLICATE KEY UPDATE " + strings.Join(parts, ", ")
	}
}

func Install(ctx context.Context, db *sql.DB, in *InstallInput, dryRun bool) (*InstallReport, error) {
	if in == nil || in.Manifest == nil || in.Model == nil {
		return nil, fmt.Errorf("install: input is nil")
	}
	m := in.Manifest
	d := detectDialect(db)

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

	if err := writeSchemaVersion(ctx, tx, d, m, in.Model, in.ContentHash); err != nil {
		return nil, fmt.Errorf("schema_version: %w", err)
	}
	if err := writeModelPack(ctx, tx, d, report); err != nil {
		return nil, fmt.Errorf("model_pack: %w", err)
	}
	if err := writeEntityTypes(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("entity_type_def: %w", err)
	}
	if err := writeStructTypes(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("struct_type_def: %w", err)
	}
	if err := writeInterfaces(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("interface_def: %w", err)
	}
	if err := writeMaterialCatalog(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("material_spec_def: %w", err)
	}
	if err := writeSlotProfiles(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("slot_profile_def: %w", err)
	}
	if err := writeRelations(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("relation_type_def: %w", err)
	}
	if err := writeLogic(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("logic_def: %w", err)
	}
	if err := writeSourceMappings(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("source_mapping_def: %w", err)
	}
	if err := writeStorageBindings(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("storage_binding_def: %w", err)
	}
	if err := writeActions(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("action_def: %w", err)
	}
	if err := writeEvidenceNodes(ctx, tx, d, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("evidence_node_def: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("install: commit: %w", err)
	}
	return report, nil
}

// === 各表写入 ===

func writeSchemaVersion(ctx context.Context, tx *sql.Tx, d dialect, m *Manifest, model *schema.OntologyModel, hash string) error {
	summary := map[string]any{
		"industry":          m.Industry,
		"model_pack_type":   m.ModelPackType,
		"cognitive_domains": m.CognitiveDomains,
		"entity_count":      len(model.EntityTypes),
		"relation_count":    len(model.Relations),
		"rule_count":        len(model.Logic),
		"action_count":      len(model.Actions),
	}
	upsert := upsertClause(d, "version",
		[]string{"domain", "ontology_hash", "changes_summary"})
	_, err := tx.ExecContext(ctx,
		`INSERT INTO schema_version (version, domain, ontology_hash, changes_summary)
		 VALUES (?, ?, ?, ?) `+upsert,
		m.Version, slugDomain(m), hash, mustJSON(summary),
	)
	return err
}

func writeModelPack(ctx context.Context, tx *sql.Tx, d dialect, r *InstallReport) error {
	upsert := upsertClause(d, "id",
		[]string{"content_hash", "model_pack_type", "entity_count", "relation_count", "rule_count", "action_count"},
		"status='installed'")
	_, err := tx.ExecContext(ctx,
		`INSERT INTO model_pack (id, name, domain, version, status, content_hash, model_pack_type, entity_count, relation_count, rule_count, action_count)
		 VALUES (?, ?, ?, ?, 'installed', ?, ?, ?, ?, ?, ?) `+upsert,
		r.PackID, r.Name, "", r.Version, r.ContentHash, "l1_solution_package",
		r.EntityCount, r.RelationCount, r.RuleCount, r.ActionCount,
	)
	return err
}

func writeEntityTypes(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	entityUpsert := upsertClause(d, "name",
		[]string{"alias", "description", "nl_definition", "identity_fields", "conflict_strategy", "storage_primary", "storage_attachments", "object_views", "projections", "property_groups", "schema_version"})
	propUpsert := upsertClause(d, "entity_type,name",
		[]string{"type", "struct_ref", "supply_kind", "supply_descriptor", "truth_policy", "carrier", "shape", "modality", "cardinality", "temporality", "binding_ref", "projections", "required", "description", "display_label", "validation", "schema_version"})
	for name, td := range m.EntityTypes {
		if err := td.NormalizeObjectFeatures(); err != nil {
			return fmt.Errorf("entity %s: %w", name, err)
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO entity_type_def (name, alias, description, nl_definition, domain, identity_fields, conflict_strategy, storage_primary, storage_attachments, object_views, projections, property_groups, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?) `+entityUpsert,
			name, td.Alias, td.Description, td.NLDefinition, m.Domain,
			mustJSON(td.IdentityFields), td.ConflictStrategy,
			td.Storage.Primary, td.Storage.Attachments, mustJSON(td.ObjectViews), mustJSON(td.Projections), mustJSON(td.PropertyGroups), version,
		)
		if err != nil {
			return fmt.Errorf("entity %s: %w", name, err)
		}
		for pname, pd := range td.Properties {
			pd.NormalizeFederatedFeature()
			_, err := tx.ExecContext(ctx,
				`INSERT INTO property_def (entity_type, name, type, struct_ref, supply_kind, supply_descriptor, truth_policy, carrier, shape, modality, cardinality, temporality, binding_ref, projections, required, description, display_label, validation, schema_version)
				 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) `+propUpsert,
				name, pname, pd.Type, pd.StructRef, defaultStr(pd.Supply.Kind, schema.SupplyDeclared), mustJSON(pd.Supply.Descriptor), mustJSON(pd.TruthPolicy), pd.Carrier, pd.Shape,
				pd.Modality, pd.Cardinality, mustJSON(pd.Temporality), pd.BindingRef, mustJSON(pd.Projections), pd.Required,
				pd.Description, pd.DisplayLabel, mustJSON(pd.Validation), version,
			)
			if err != nil {
				return fmt.Errorf("property %s.%s: %w", name, pname, err)
			}
		}
	}
	return nil
}

func writeRelations(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause(d, "type",
		[]string{"alias", "description", "link_kind", "source_entity", "source_types", "target_entity", "target_types", "cardinality", "direction", "identity_props", "truth_policy", "discovery_mode", "discovery_rule", "derivation", "properties", "projections", "schema_version"})
	for _, r := range m.Relations {
		if r.SourceEntity == "" && len(r.SourceTypes) == 0 {
			return fmt.Errorf("relation %s: source_entity or source_types is required", r.Type)
		}
		if r.TargetEntity == "" && len(r.TargetTypes) == 0 {
			return fmt.Errorf("relation %s: target_entity or target_types is required", r.Type)
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO relation_type_def (type, alias, description, link_kind, source_entity, source_types, target_entity, target_types, cardinality, direction, identity_props, truth_policy, discovery_mode, discovery_rule, derivation, properties, projections, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) `+upsert,
			r.Type, r.Alias, r.Description,
			defaultStr(r.LinkKind, schema.LinkKindDomainFact),
			r.SourceEntity, mustJSON(r.SourceTypes),
			r.TargetEntity, mustJSON(r.TargetTypes),
			r.Cardinality,
			defaultStr(r.Direction, "outgoing"),
			mustJSON(r.IdentityProps),
			mustJSON(r.TruthPolicy),
			defaultStr(r.Discovery.Mode, "explicit"),
			r.Discovery.Rule,
			mustJSON(r.Derivation),
			mustJSON(r.Properties),
			mustJSON(r.Projections), version,
		)
		if err != nil {
			return fmt.Errorf("relation %s: %w", r.Type, err)
		}
	}
	return nil
}

func writeLogic(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause(d, "id",
		[]string{"name", "description", "intent", "logic_type", "resolution_kind", "supply_kind", "supply_descriptor", "expression", "model_ref", "workflow_ref", "applies_to", "trigger_on", "on_conflict", "priority", "strength", "scope_json", "reads_json", "writes_json", "condition_json", "evidence_json", "trace_json", "governs_json", "effective_from", "effective_until", "approver_role", "schema_version"})
	for _, l := range m.Logic {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO logic_def (id, name, description, intent, logic_type, resolution_kind, supply_kind, supply_descriptor, expression, model_ref, workflow_ref, applies_to, trigger_on, on_conflict, priority, strength, scope_json, reads_json, writes_json, condition_json, evidence_json, trace_json, governs_json, effective_from, effective_until, approver_role, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) `+upsert,
			l.ID, l.Name, l.Description, l.Intent, l.LogicType,
			defaultStr(l.Resolution.Kind, schema.ResolutionReasoning),
			l.Supply.Kind, mustJSON(l.Supply.Descriptor),
			l.Expression, l.ModelRef, l.WorkflowRef,
			l.AppliesTo, defaultStr(l.TriggerOn, "on_write"),
			l.OnConflict, l.Priority, l.Strength, mustJSON(l.Scope), mustJSON(l.Reads), mustJSON(l.Writes), mustJSON(l.Condition), mustJSON(l.Evidence), mustJSON(l.Trace), mustJSON(l.Governs), l.EffectiveFrom, l.EffectiveUntil, l.ApproverRole, version,
		)
		if err != nil {
			return fmt.Errorf("logic %s: %w", l.ID, err)
		}
	}
	return nil
}

func writeSourceMappings(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause(d, "entity_type,mapping_key",
		[]string{"binds_entity", "descriptor", "field_map", "field_proofs", "identity_map", "schema_version"})
	for ename, td := range m.EntityTypes {
		for _, bs := range td.BoundMappings {
			_, err := tx.ExecContext(ctx,
				`INSERT INTO source_mapping_def (entity_type, mapping_key, binds_entity, descriptor, field_map, field_proofs, identity_map, schema_version)
				 VALUES (?,?,?,?,?,?,?,?) `+upsert,
				ename, bs.Key, defaultStr(bs.BindsEntity, ename),
				mustJSON(bs.Descriptor), mustJSON(bs.FieldMap), mustJSON(bs.FieldProofs), mustJSON(bs.IdentityMap), version,
			)
			if err != nil {
				return fmt.Errorf("source_mapping %s.%s: %w", ename, bs.Key, err)
			}
		}
	}
	return nil
}

func writeStructTypes(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	if len(m.StructTypes) == 0 {
		return nil
	}
	upsert := upsertClause(d, "name", []string{"alias", "description", "fields", "schema_version"})
	for name, st := range m.StructTypes {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO struct_type_def (name, alias, description, fields, schema_version)
			 VALUES (?,?,?,?,?) `+upsert,
			name, st.Alias, st.Description, mustJSON(st.Fields), version,
		)
		if err != nil {
			return fmt.Errorf("struct_type %s: %w", name, err)
		}
	}
	return nil
}

func writeInterfaces(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	if len(m.Interfaces) == 0 {
		return nil
	}
	ifaceUpsert := upsertClause(d, "name", []string{"alias", "description", "schema_version"})
	propUpsert := upsertClause(d, "interface_name,name", []string{"type", "struct_ref", "semantic_role", "required"})
	implUpsert := upsertClause(d, "interface_name,entity_type", []string{"property_bindings"})
	for _, iface := range m.Interfaces {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO interface_def (name, alias, description, schema_version) VALUES (?,?,?,?) `+ifaceUpsert,
			iface.Name, iface.Alias, iface.Description, version,
		); err != nil {
			return fmt.Errorf("interface %s: %w", iface.Name, err)
		}
		for _, sp := range iface.SharedProperties {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO interface_property (interface_name, name, type, struct_ref, semantic_role, required) VALUES (?,?,?,?,?,?) `+propUpsert,
				iface.Name, sp.Name, sp.Type, sp.StructRef, sp.SemanticRole, sp.Required,
			); err != nil {
				return fmt.Errorf("interface_property %s.%s: %w", iface.Name, sp.Name, err)
			}
		}
		for _, impl := range iface.Implementations {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO interface_implementation (interface_name, entity_type, property_bindings) VALUES (?,?,?) `+implUpsert,
				iface.Name, impl.EntityType, mustJSON(impl.PropertyBindings),
			); err != nil {
				return fmt.Errorf("interface_implementation %s.%s: %w", iface.Name, impl.EntityType, err)
			}
		}
	}
	return nil
}

func writeMaterialCatalog(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	if len(m.MaterialCatalog) == 0 {
		return nil
	}
	upsert := upsertClause(d, "code", []string{"name", "category", "max_age_days", "authority_level", "description", "schema_version"})
	for _, mat := range m.MaterialCatalog {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO material_spec_def (code, name, category, max_age_days, authority_level, description, schema_version)
			 VALUES (?,?,?,?,?,?,?) `+upsert,
			mat.Code, mat.Name, mat.Category, mat.MaxAgeDays, mat.AuthorityLevel, mat.Description, version,
		)
		if err != nil {
			return fmt.Errorf("material_spec %s: %w", mat.Code, err)
		}
	}
	return nil
}

func writeSlotProfiles(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	if len(m.SlotProfiles) == 0 {
		return nil
	}
	upsert := upsertClause(d, "id",
		[]string{"name", "description", "target_kind", "target_ref", "relation_endpoint", "role_filter", "required_materials", "optional_materials", "logic_refs", "schema_version"})
	for _, sp := range m.SlotProfiles {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO slot_profile_def (id, name, description, target_kind, target_ref, relation_endpoint, role_filter, required_materials, optional_materials, logic_refs, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?) `+upsert,
			sp.ID, sp.Name, sp.Description, sp.TargetKind, sp.TargetRef, sp.RelationEndpoint, sp.RoleFilter,
			mustJSON(sp.RequiredMaterials), mustJSON(sp.OptionalMaterials), mustJSON(sp.LogicRefs), version,
		)
		if err != nil {
			return fmt.Errorf("slot_profile %s: %w", sp.ID, err)
		}
	}
	return nil
}

func writeStorageBindings(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause(d, "ref",
		[]string{"entity_type", "feature", "connector_ref", "locator", "freshness", "consistency", "capabilities", "schema_version"})
	for _, binding := range m.StorageBindings {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO storage_binding_def (ref, entity_type, feature, connector_ref, locator, freshness, consistency, capabilities, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?) `+upsert,
			binding.Ref, binding.EntityType, binding.Feature, binding.ConnectorRef,
			mustJSON(binding.Locator), binding.Freshness, binding.Consistency, mustJSON(binding.Capabilities), version,
		)
		if err != nil {
			return fmt.Errorf("storage_binding %s: %w", binding.Ref, err)
		}
	}
	return nil
}

func writeActions(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause(d, "id",
		[]string{"name", "alias", "description", "skill_ref", "target_entity", "schema_version"})
	for _, a := range m.Actions {
		// action_def 表 target_entity 必填；包内 actions 可能没有 target，使用占位
		target := a.TargetEntity
		if target == "" {
			target = "_global"
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO action_def (id, name, alias, description, skill_ref, target_entity, schema_version)
			 VALUES (?,?,?,?,?,?,?) `+upsert,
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

func writeEvidenceNodes(ctx context.Context, tx *sql.Tx, d dialect, m *schema.OntologyModel, version string) error {
	if len(m.EvidenceNodes) == 0 {
		return nil
	}
	upsert := upsertClause(d, "id",
		[]string{"name", "alias", "description", "content_type", "schema_version"})
	for _, en := range m.EvidenceNodes {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO evidence_node_def (id, name, alias, description, content_type, schema_version)
			 VALUES (?,?,?,?,?,?) `+upsert,
			en.ID, en.Name, en.Alias, en.Description, en.ContentType, version,
		)
		if err != nil {
			return fmt.Errorf("evidence_node_def %s: %w", en.ID, err)
		}
	}
	return nil
}
