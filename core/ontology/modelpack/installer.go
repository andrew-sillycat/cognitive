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
	"dintal.io/ontology/store/sqlutil"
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
	AlreadyInstalled bool
}

// upsertClause 生成 PostgreSQL 与 SQLite 通用的标准 SQL ON CONFLICT (<target>) DO UPDATE SET col=EXCLUDED.col 子句。
func upsertClause(conflictTarget string, setCols []string, literals ...string) string {
	parts := make([]string, 0, len(setCols)+len(literals))
	for _, c := range setCols {
		parts = append(parts, c+"=EXCLUDED."+c)
	}
	parts = append(parts, literals...)
	return "ON CONFLICT (" + conflictTarget + ") DO UPDATE SET " + strings.Join(parts, ", ")
}

func execDialect(ctx context.Context, ex sqlutil.Executor, d sqlutil.Dialect, query string, args ...any) (sql.Result, error) {
	return ex.ExecContext(ctx, sqlutil.Rebind(d, query), args...)
}

func Install(ctx context.Context, db *sql.DB, in *InstallInput, dryRun bool) (*InstallReport, error) {
	if in == nil || in.Manifest == nil || in.Model == nil {
		return nil, fmt.Errorf("install: input is nil")
	}
	m := in.Manifest
	d := sqlutil.DetectDialect(db)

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

	var existing string
	err := db.QueryRowContext(ctx,
		sqlutil.Rebind(d, `SELECT content_hash FROM model_pack WHERE name=? AND version=?`),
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
	if err := writeOperationalSpec(ctx, tx, d, m, in.Model, m.Version); err != nil {
		return nil, fmt.Errorf("operational_spec_def: %w", err)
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

func writeSchemaVersion(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *Manifest, model *schema.OntologyModel, hash string) error {
	summary := map[string]any{
		"industry":          m.Industry,
		"model_pack_type":   m.ModelPackType,
		"cognitive_domains": m.CognitiveDomains,
		"entity_count":      len(model.EntityTypes),
		"relation_count":    len(model.Relations),
		"rule_count":        len(model.Logic),
		"action_count":      len(model.Actions),
	}
	upsert := upsertClause("version", []string{"domain", "ontology_hash", "changes_summary"})
	_, err := execDialect(ctx, tx, d,
		`INSERT INTO schema_version (version, domain, ontology_hash, changes_summary)
		 VALUES (?, ?, ?, ?) `+upsert,
		m.Version, slugDomain(m), hash, mustJSON(summary),
	)
	return err
}

func writeModelPack(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, r *InstallReport) error {
	upsert := upsertClause("id",
		[]string{"content_hash", "model_pack_type", "entity_count", "relation_count", "rule_count", "action_count"},
		"status='installed'")
	_, err := execDialect(ctx, tx, d,
		`INSERT INTO model_pack (id, name, domain, version, status, content_hash, model_pack_type, entity_count, relation_count, rule_count, action_count)
		 VALUES (?, ?, ?, ?, 'installed', ?, ?, ?, ?, ?, ?) `+upsert,
		r.PackID, r.Name, "", r.Version, r.ContentHash, "l1_solution_package",
		r.EntityCount, r.RelationCount, r.RuleCount, r.ActionCount,
	)
	return err
}

func writeEntityTypes(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	entityUpsert := upsertClause("name",
		[]string{"object_kind", "alias", "description", "nl_definition", "identity_fields", "conflict_strategy", "storage_primary", "storage_attachments", "object_views", "projections", "property_groups", "schema_version"})
	propUpsert := upsertClause("entity_type,name",
		[]string{"type", "struct_ref", "supply_kind", "supply_descriptor", "truth_policy", "carrier", "shape", "modality", "cardinality", "temporality", "binding_ref", "projections", "required", "description", "display_label", "validation", "schema_version"})
	for name, td := range m.EntityTypes {
		if err := td.NormalizeObjectFeatures(); err != nil {
			return fmt.Errorf("entity %s: %w", name, err)
		}
		_, err := execDialect(ctx, tx, d,
			`INSERT INTO entity_type_def (name, object_kind, alias, description, nl_definition, domain, identity_fields, conflict_strategy, storage_primary, storage_attachments, object_views, projections, property_groups, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?) `+entityUpsert,
			name, defaultStr(td.ObjectKind, schema.ObjectKindEntity), td.Alias, td.Description, td.NLDefinition, m.Domain,
			mustJSON(td.IdentityFields), td.ConflictStrategy,
			td.Storage.Primary, td.Storage.Attachments, mustJSON(td.ObjectViews), mustJSON(td.Projections), mustJSON(td.PropertyGroups), version,
		)
		if err != nil {
			return fmt.Errorf("entity %s: %w", name, err)
		}
		for pname, pd := range td.Properties {
			pd.NormalizeFederatedFeature()
			_, err := execDialect(ctx, tx, d,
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

func writeOperationalSpec(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, _ *Manifest, model *schema.OntologyModel, version string) error {
	spec, ok := model.EffectiveOperationalSpec()
	if !ok {
		return nil
	}
	domain := defaultStr(model.Domain, "default")
	upsert := upsertClause("domain", []string{"case_policy", "artifact_policy", "issue_policy", "proposal_policy", "schema_version"})
	_, err := execDialect(ctx, tx, d,
		`INSERT INTO operational_spec_def (domain, case_policy, artifact_policy, issue_policy, proposal_policy, schema_version)
		 VALUES (?,?,?,?,?,?) `+upsert,
		domain, mustJSON(spec.CasePolicy), mustJSON(spec.ArtifactPolicy), mustJSON(spec.IssuePolicy), mustJSON(spec.ProposalPolicy), version,
	)
	return err
}

func writeRelations(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause("type",
		[]string{"alias", "description", "link_kind", "source_entity", "source_types", "target_entity", "target_types", "cardinality", "direction", "identity_props", "truth_policy", "discovery_mode", "discovery_rule", "derivation", "properties", "projections", "schema_version"})
	for _, r := range m.Relations {
		if r.SourceEntity == "" && len(r.SourceTypes) == 0 {
			return fmt.Errorf("relation %s: source_entity or source_types is required", r.Type)
		}
		if r.TargetEntity == "" && len(r.TargetTypes) == 0 {
			return fmt.Errorf("relation %s: target_entity or target_types is required", r.Type)
		}
		_, err := execDialect(ctx, tx, d,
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

func writeLogic(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause("id",
		[]string{"name", "description", "intent", "logic_type", "resolution_kind", "supply_kind", "supply_descriptor", "expression", "model_ref", "workflow_ref", "applies_to", "trigger_on", "on_conflict", "priority", "strength", "scope_json", "reads_json", "writes_json", "condition_json", "evidence_json", "trace_json", "governs_json", "effective_from", "effective_until", "approver_role", "schema_version"})
	for _, l := range m.Logic {
		_, err := execDialect(ctx, tx, d,
			`INSERT INTO logic_def (id, name, description, intent, logic_type, resolution_kind, supply_kind, supply_descriptor, expression, model_ref, workflow_ref, applies_to, trigger_on, on_conflict, priority, strength, scope_json, reads_json, writes_json, condition_json, evidence_json, trace_json, governs_json, effective_from, effective_until, approver_role, schema_version)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) `+upsert,
			l.ID, l.Name, l.Description, l.Intent, l.LogicType,
			defaultStr(l.Resolution.Kind, schema.ResolutionReasoning),
			defaultStr(l.Supply.Kind, schema.SupplyDeclared), mustJSON(l.Supply.Descriptor),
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

func writeSourceMappings(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause("entity_type,mapping_key",
		[]string{"binds_entity", "descriptor", "field_map", "field_proofs", "identity_map", "schema_version"})
	for ename, td := range m.EntityTypes {
		for _, bs := range td.BoundMappings {
			_, err := execDialect(ctx, tx, d,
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

func writeStructTypes(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	if len(m.StructTypes) == 0 {
		return nil
	}
	upsert := upsertClause("name", []string{"alias", "description", "fields", "schema_version"})
	for name, st := range m.StructTypes {
		_, err := execDialect(ctx, tx, d,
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

func writeInterfaces(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	if len(m.Interfaces) == 0 {
		return nil
	}
	ifaceUpsert := upsertClause("name", []string{"alias", "description", "schema_version"})
	propUpsert := upsertClause("interface_name,name", []string{"type", "struct_ref", "semantic_role", "required"})
	implUpsert := upsertClause("interface_name,entity_type", []string{"property_bindings"})
	for _, iface := range m.Interfaces {
		if _, err := execDialect(ctx, tx, d,
			`INSERT INTO interface_def (name, alias, description, schema_version) VALUES (?,?,?,?) `+ifaceUpsert,
			iface.Name, iface.Alias, iface.Description, version,
		); err != nil {
			return fmt.Errorf("interface %s: %w", iface.Name, err)
		}
		for _, sp := range iface.SharedProperties {
			if _, err := execDialect(ctx, tx, d,
				`INSERT INTO interface_property (interface_name, name, type, struct_ref, semantic_role, required) VALUES (?,?,?,?,?,?) `+propUpsert,
				iface.Name, sp.Name, sp.Type, sp.StructRef, sp.SemanticRole, sp.Required,
			); err != nil {
				return fmt.Errorf("interface_property %s.%s: %w", iface.Name, sp.Name, err)
			}
		}
		for _, impl := range iface.Implementations {
			if _, err := execDialect(ctx, tx, d,
				`INSERT INTO interface_implementation (interface_name, entity_type, property_bindings) VALUES (?,?,?) `+implUpsert,
				iface.Name, impl.EntityType, mustJSON(impl.PropertyBindings),
			); err != nil {
				return fmt.Errorf("interface_implementation %s.%s: %w", iface.Name, impl.EntityType, err)
			}
		}
	}
	return nil
}

func writeMaterialCatalog(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	if len(m.MaterialCatalog) == 0 {
		return nil
	}
	upsert := upsertClause("code", []string{"name", "category", "max_age_days", "authority_level", "description", "schema_version"})
	for _, mat := range m.MaterialCatalog {
		_, err := execDialect(ctx, tx, d,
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

func writeSlotProfiles(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	if len(m.SlotProfiles) == 0 {
		return nil
	}
	upsert := upsertClause("id",
		[]string{"name", "description", "target_kind", "target_ref", "relation_endpoint", "role_filter", "required_materials", "optional_materials", "logic_refs", "schema_version"})
	for _, sp := range m.SlotProfiles {
		_, err := execDialect(ctx, tx, d,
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

func writeStorageBindings(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause("ref",
		[]string{"entity_type", "feature", "connector_ref", "locator", "freshness", "consistency", "capabilities", "schema_version"})
	for _, binding := range m.StorageBindings {
		_, err := execDialect(ctx, tx, d,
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

func writeActions(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	upsert := upsertClause("id",
		[]string{"name", "alias", "description", "skill_ref", "target_entity", "governance", "schema_version"})
	for _, a := range m.Actions {
		target := a.TargetEntity
		if target == "" {
			target = "_global"
		}
		_, err := execDialect(ctx, tx, d,
			`INSERT INTO action_def (id, name, alias, description, skill_ref, target_entity, governance, schema_version)
			 VALUES (?,?,?,?,?,?,?,?) `+upsert,
			a.ID, a.Name, a.Alias, a.Description,
			mustJSON(a.SkillRef), target, mustJSON(a.Governance), version,
		)
		if err != nil {
			return fmt.Errorf("action %s: %w", a.ID, err)
		}
	}
	return nil
}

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

func writeEvidenceNodes(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, m *schema.OntologyModel, version string) error {
	if len(m.EvidenceNodes) == 0 {
		return nil
	}
	upsert := upsertClause("id",
		[]string{"name", "alias", "description", "content_type", "schema_version"})
	for _, en := range m.EvidenceNodes {
		_, err := execDialect(ctx, tx, d,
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
