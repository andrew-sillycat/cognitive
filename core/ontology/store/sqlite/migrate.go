package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Migrate 以"终态建表"创建所有物理表（幂等）。
//
// 与 mysql.Migrate 的区别：主路径直接 CREATE TABLE IF NOT EXISTS 写出最终
// schema；另保留一组只加列的幂等迁移，使已有开发数据库能读取新增联邦字段。
// 不执行 MySQL 的删表重建或复杂值域 reconcile。
//
// 方言转换（相对 mysql migrations）：
//   - ENUM(...) NOT NULL DEFAULT 'x'  → TEXT NOT NULL DEFAULT 'x'  （值域由 Go 层 schema 校验）
//   - BIGINT PRIMARY KEY AUTO_INCREMENT → INTEGER PRIMARY KEY AUTOINCREMENT
//   - 内联 INDEX idx_xx (...)          → 删除，改为表外 CREATE INDEX IF NOT EXISTS
//   - UNIQUE idx_xx (...)              → UNIQUE (col, col) 保留为表约束
//   - ON UPDATE CURRENT_TIMESTAMP      → 去掉，updated_at 由应用层各 store UPDATE 时手填 datetime('now')
//   - DATETIME(3) / DATETIME           → TEXT（RFC3339 字符串）
//   - FLOAT                            → REAL
//   - BOOLEAN                          → INTEGER（0/1）
//   - JSON / BLOB                      → 保留（SQLite 动态类型，JSON 当 TEXT 存）
//   - VARCHAR(n)                       → 保留（SQLite 不强制长度，仅作可读性提示）
func Migrate(ctx context.Context, db *sql.DB) error {
	for _, ddl := range terminalSchema {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("sqlite migrate: %w [ddl=%s]", err, firstLine(ddl))
		}
	}
	for _, alter := range additiveMigrations {
		if _, err := db.ExecContext(ctx, alter); err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate column name") {
			return fmt.Errorf("sqlite migrate alter: %w [ddl=%s]", err, firstLine(alter))
		}
	}
	return nil
}

func firstLine(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			return s[:i]
		}
	}
	return s
}

// additiveMigrations keeps existing developer SQLite databases readable when
// the terminal schema gains optional columns. Fresh databases already contain
// these columns, so duplicate-column errors are intentionally ignored above.
var additiveMigrations = []string{
	`ALTER TABLE entity_type_def ADD COLUMN object_views TEXT`,
	`ALTER TABLE entity_type_def ADD COLUMN projections TEXT`,
	`ALTER TABLE entity_type_def ADD COLUMN property_groups TEXT`,
	`ALTER TABLE property_def ADD COLUMN modality TEXT NOT NULL DEFAULT 'structured'`,
	`ALTER TABLE property_def ADD COLUMN cardinality TEXT NOT NULL DEFAULT 'optional'`,
	`ALTER TABLE property_def ADD COLUMN temporality TEXT`,
	`ALTER TABLE property_def ADD COLUMN binding_ref TEXT`,
	`ALTER TABLE property_def ADD COLUMN projections TEXT`,
	`ALTER TABLE property_def ADD COLUMN struct_ref TEXT`,
	`ALTER TABLE property_def ADD COLUMN truth_policy TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN projections TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN link_kind TEXT NOT NULL DEFAULT 'domain_fact'`,
	`ALTER TABLE relation_type_def ADD COLUMN source_types TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN target_types TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN forward_label TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN reverse_label TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN identity_props TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN truth_policy TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN derivation TEXT`,
	`ALTER TABLE source_mapping_def ADD COLUMN field_proofs TEXT`,
	`ALTER TABLE interface_property ADD COLUMN struct_ref TEXT`,
	`ALTER TABLE entity ADD COLUMN inline_values TEXT`,
	`ALTER TABLE entity ADD COLUMN feature_refs TEXT`,
	`ALTER TABLE entity ADD COLUMN schema_release_ref TEXT`,
	`ALTER TABLE logic_def ADD COLUMN governs_json TEXT`,
	`ALTER TABLE logic_def ADD COLUMN effective_from TEXT`,
	`ALTER TABLE logic_def ADD COLUMN effective_until TEXT`,
	`ALTER TABLE logic_def ADD COLUMN approver_role TEXT`,
	`ALTER TABLE fact_assertion ADD COLUMN graph_ref TEXT NOT NULL DEFAULT 'default'`,
	`ALTER TABLE fact_assertion ADD COLUMN layer TEXT NOT NULL DEFAULT 'abox'`,
	`ALTER TABLE fact_assertion ADD COLUMN value_kind TEXT NOT NULL DEFAULT 'literal'`,
	`ALTER TABLE entity_type_def ADD COLUMN object_kind TEXT NOT NULL DEFAULT 'entity'`,
	`ALTER TABLE op_dd_case ADD COLUMN reviewer_assigned_by TEXT NOT NULL DEFAULT ''`,
}

// terminalSchema 是 migrations + alterMigrations 合并后的最终建表 DDL，已做 SQLite 方言转换。
// 表顺序与 mysql/migrate.go 的 migrations 保持一致，便于对照。
var terminalSchema = []string{
	`CREATE TABLE IF NOT EXISTS fact_assertion (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL,
		graph_ref TEXT NOT NULL DEFAULT 'default',
		layer TEXT NOT NULL DEFAULT 'abox',
		object_ref TEXT NOT NULL,
		property_ref TEXT NOT NULL,
		value_json TEXT NOT NULL,
		value_kind TEXT NOT NULL DEFAULT 'literal',
		valid_from TEXT NOT NULL,
		valid_to TEXT,
		recorded_at TEXT NOT NULL,
		source_refs TEXT NOT NULL DEFAULT '[]',
		evidence_refs TEXT NOT NULL DEFAULT '[]',
		status TEXT NOT NULL DEFAULT 'confirmed',
		supersedes_id TEXT,
		content_digest TEXT
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_lookup ON fact_assertion (tenant_id, graph_ref, layer, object_ref, property_ref, recorded_at)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_valid ON fact_assertion (tenant_id, graph_ref, layer, object_ref, property_ref, valid_from, valid_to)`,
	`CREATE TABLE IF NOT EXISTS fact_change (
		id TEXT PRIMARY KEY,
		fact_id TEXT NOT NULL,
		previous_id TEXT,
		reason TEXT,
		actor TEXT NOT NULL,
		recorded_at TEXT NOT NULL,
		evidence_refs TEXT NOT NULL DEFAULT '[]'
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_change_fact ON fact_change (fact_id, recorded_at)`,
	`CREATE TABLE IF NOT EXISTS fact_snapshot (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL,
		scope_ref TEXT,
		source_watermark TEXT NOT NULL DEFAULT '{}',
		observed_at TEXT,
		recorded_at TEXT NOT NULL,
		fact_digest TEXT,
		evidence_digest TEXT
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_snapshot_tenant_time ON fact_snapshot (tenant_id, recorded_at)`,
	`CREATE TABLE IF NOT EXISTS fact_source (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL,
		kind TEXT NOT NULL,
		uri TEXT NOT NULL,
		content_digest TEXT,
		collected_at TEXT,
		authority_level TEXT,
		sensitivity TEXT
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_source_tenant ON fact_source (tenant_id, collected_at)`,
	`CREATE TABLE IF NOT EXISTS fact_evidence (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL,
		source_id TEXT NOT NULL,
		locator TEXT,
		content_digest TEXT,
		extractor_version TEXT,
		model_id TEXT,
		prompt_hash TEXT,
		confidence REAL,
		status TEXT NOT NULL DEFAULT 'valid'
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_evidence_source ON fact_evidence (tenant_id, source_id)`,
	`CREATE TABLE IF NOT EXISTS fact_evidence_link (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL,
		fact_id TEXT NOT NULL,
		evidence_id TEXT NOT NULL,
		UNIQUE (tenant_id, fact_id, evidence_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_evidence_link_fact ON fact_evidence_link (tenant_id, fact_id)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_evidence_link_evidence ON fact_evidence_link (tenant_id, evidence_id)`,
	// ── L0 本体定义层 ──────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS schema_version (
		version         TEXT PRIMARY KEY,
		domain          TEXT NOT NULL,
		ontology_hash   TEXT NOT NULL,
		compatible_from TEXT,
		loaded_at       TEXT NOT NULL DEFAULT (datetime('now')),
		changes_summary TEXT
	)`,
	`CREATE TABLE IF NOT EXISTS model_pack (
		id               TEXT PRIMARY KEY,
		name             TEXT NOT NULL,
		domain           TEXT NOT NULL,
		version          TEXT NOT NULL,
		status           TEXT DEFAULT 'installed',
		installed_at     TEXT NOT NULL DEFAULT (datetime('now')),
		-- alterMigrations 折进：
		content_hash     TEXT NOT NULL DEFAULT '',
		model_pack_type  TEXT NOT NULL DEFAULT 'l1_solution_package',
		cognitive_domains TEXT,
		entity_count     INTEGER NOT NULL DEFAULT 0,
		relation_count   INTEGER NOT NULL DEFAULT 0,
		rule_count       INTEGER NOT NULL DEFAULT 0,
		action_count     INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE INDEX IF NOT EXISTS idx_model_pack_domain ON model_pack (domain)`,

	`CREATE TABLE IF NOT EXISTS entity_type_def (
		name            TEXT PRIMARY KEY,
		object_kind     TEXT NOT NULL DEFAULT 'entity',
		alias           TEXT,
		description     TEXT,
		nl_definition   TEXT,
		domain          TEXT NOT NULL,
		identity_fields TEXT NOT NULL,
		lifecycle       TEXT,
		invariants      TEXT,
		conflict_strategy TEXT,
		storage_primary TEXT,
			storage_attachments TEXT,
			object_views    TEXT,
			projections     TEXT,
			property_groups TEXT,
			embedding_vec   BLOB,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_type_def_domain ON entity_type_def (domain)`,

	`CREATE TABLE IF NOT EXISTS property_def (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		entity_type     TEXT NOT NULL,
		name            TEXT NOT NULL,
		type            TEXT NOT NULL,
		struct_ref      TEXT,
		supply_kind     TEXT NOT NULL DEFAULT 'declared',
		supply_descriptor TEXT,
		truth_policy    TEXT,
		carrier         TEXT,
			shape           TEXT,
			modality        TEXT NOT NULL DEFAULT 'structured',
			cardinality     TEXT NOT NULL DEFAULT 'optional',
			temporality     TEXT,
			binding_ref     TEXT,
			projections     TEXT,
			required        INTEGER DEFAULT 0,
		description     TEXT,
		display_label   TEXT,
		storage         TEXT,
		validation      TEXT,
		display         TEXT,
		index_hint      TEXT DEFAULT 'none',
		embedding_vec   BLOB,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		UNIQUE (entity_type, name)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_property_def_entity_type ON property_def (entity_type)`,
	`CREATE INDEX IF NOT EXISTS idx_property_def_supply ON property_def (supply_kind)`,

	`CREATE TABLE IF NOT EXISTS relation_type_def (
		type            TEXT PRIMARY KEY,
		alias           TEXT,
		description     TEXT,
		link_kind       TEXT NOT NULL DEFAULT 'domain_fact',
		source_entity   TEXT NOT NULL,
		source_types    TEXT,
		target_entity   TEXT NOT NULL,
		target_types    TEXT,
		cardinality     TEXT NOT NULL,
		direction       TEXT NOT NULL,
		forward_label   TEXT NOT NULL,
		reverse_label   TEXT NOT NULL,
		identity_props  TEXT,
		truth_policy    TEXT,
		discovery_mode  TEXT NOT NULL,
		discovery_rule  TEXT,
		derivation      TEXT,
		confidence_threshold REAL,
		properties      TEXT,
			sync_config     TEXT,
			projections     TEXT,
			embedding_vec   BLOB,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_relation_type_def_source ON relation_type_def (source_entity)`,
	`CREATE INDEX IF NOT EXISTS idx_relation_type_def_target ON relation_type_def (target_entity)`,

	`CREATE TABLE IF NOT EXISTS logic_def (
		id              TEXT PRIMARY KEY,
		name            TEXT NOT NULL,
		description     TEXT,
		intent          TEXT,
		logic_type      TEXT NOT NULL DEFAULT 'validation',
		resolution_kind TEXT NOT NULL DEFAULT 'reasoning',
		supply_kind     TEXT NOT NULL DEFAULT 'declared',
		supply_descriptor TEXT,
		expression      TEXT,
		model_ref       TEXT,
		workflow_ref    TEXT,
		applies_to      TEXT NOT NULL,
		trigger_on      TEXT DEFAULT 'on_write',
		on_conflict     TEXT,
		anomaly_config  TEXT,
		priority        INTEGER NOT NULL DEFAULT 0,
		strength        TEXT DEFAULT '',
		scope_json      TEXT,
		reads_json      TEXT,
		writes_json     TEXT,
		condition_json  TEXT,
		evidence_json   TEXT,
		trace_json      TEXT,
		governs_json    TEXT,
		effective_from  TEXT,
		effective_until TEXT,
		approver_role   TEXT,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_logic_def_applies ON logic_def (applies_to)`,
	`CREATE INDEX IF NOT EXISTS idx_logic_def_type ON logic_def (logic_type)`,
	`CREATE INDEX IF NOT EXISTS idx_logic_def_resolution ON logic_def (resolution_kind)`,

	`CREATE TABLE IF NOT EXISTS source_mapping_def (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		entity_type     TEXT NOT NULL,
		mapping_key     TEXT NOT NULL,
		binds_entity    TEXT NOT NULL,
		descriptor      TEXT,
		field_map       TEXT,
		field_proofs    TEXT,
		identity_map    TEXT,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now')),
		UNIQUE (entity_type, mapping_key)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_source_mapping_def_binds ON source_mapping_def (binds_entity)`,

	`CREATE TABLE IF NOT EXISTS struct_type_def (
		name            TEXT PRIMARY KEY,
		alias           TEXT NOT NULL,
		description     TEXT,
		fields          TEXT NOT NULL,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,

	`CREATE TABLE IF NOT EXISTS material_spec_def (
		code            TEXT PRIMARY KEY,
		name            TEXT NOT NULL,
		category        TEXT,
		max_age_days    INTEGER NOT NULL DEFAULT 0,
		authority_level TEXT,
		description     TEXT,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,

	`CREATE TABLE IF NOT EXISTS slot_profile_def (
		id                 TEXT PRIMARY KEY,
		name               TEXT NOT NULL,
		description        TEXT,
		target_kind        TEXT NOT NULL,
		target_ref         TEXT NOT NULL,
		relation_endpoint  TEXT,
		role_filter        TEXT,
		required_materials TEXT,
		optional_materials TEXT,
		logic_refs         TEXT,
		schema_version     TEXT NOT NULL,
		created_at         TEXT NOT NULL DEFAULT (datetime('now'))
	)`,

	`CREATE TABLE IF NOT EXISTS operational_spec_def (
		domain          TEXT PRIMARY KEY,
		case_policy     TEXT NOT NULL,
		artifact_policy TEXT NOT NULL,
		issue_policy    TEXT NOT NULL,
		proposal_policy TEXT NOT NULL,
		schema_version  TEXT NOT NULL,
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,

	`CREATE TABLE IF NOT EXISTS storage_binding_def (
			ref             TEXT PRIMARY KEY,
			entity_type     TEXT NOT NULL,
			feature         TEXT NOT NULL,
			connector_ref   TEXT NOT NULL,
			locator         TEXT,
			freshness       TEXT,
			consistency     TEXT,
			capabilities    TEXT,
			schema_version  TEXT NOT NULL,
			created_at      TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at      TEXT NOT NULL DEFAULT (datetime('now')),
			UNIQUE (entity_type, feature)
		)`,
	`CREATE INDEX IF NOT EXISTS idx_storage_binding_connector ON storage_binding_def (connector_ref)`,

	// declared 自审批坍缩流的审计账（建模平台写回）
	`CREATE TABLE IF NOT EXISTS ontology_change (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		change_type     TEXT NOT NULL,
		entity_type     TEXT NOT NULL,
		target_key      TEXT NOT NULL,
		supply          TEXT NOT NULL DEFAULT 'declared',
		before_value    TEXT,
		after_value     TEXT,
		applied_by      TEXT NOT NULL,
		approved_by     TEXT NOT NULL,
		status          TEXT NOT NULL DEFAULT 'applied',
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ontology_change_entity ON ontology_change (entity_type)`,
	`CREATE INDEX IF NOT EXISTS idx_ontology_change_type_time ON ontology_change (change_type, created_at)`,

	`CREATE TABLE IF NOT EXISTS action_def (
		id              TEXT PRIMARY KEY,
		name            TEXT NOT NULL,
		alias           TEXT,
		description     TEXT,
		skill_ref       TEXT NOT NULL,
		target_entity   TEXT NOT NULL,
		target_scope    TEXT DEFAULT 'single',
		parameters      TEXT,
		preconditions   TEXT,
		effects         TEXT,
		verification    TEXT,
		governance      TEXT,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_action_def_target ON action_def (target_entity)`,

	`CREATE TABLE IF NOT EXISTS event_type_def (
		name            TEXT PRIMARY KEY,
		alias           TEXT,
		description     TEXT,
		category        TEXT NOT NULL,
		temporal        TEXT,
		related_entities TEXT,
		properties      TEXT,
		source_config   TEXT,
		state_projections TEXT,
		triggers        TEXT,
		provenance_level TEXT DEFAULT 'origin_only',
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_event_type_def_category ON event_type_def (category)`,

	`CREATE TABLE IF NOT EXISTS interface_def (
		name            TEXT PRIMARY KEY,
		alias           TEXT,
		description     TEXT,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE TABLE IF NOT EXISTS interface_property (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		interface_name  TEXT NOT NULL,
		name            TEXT NOT NULL,
		type            TEXT NOT NULL,
		struct_ref      TEXT,
		semantic_role   TEXT,
		required        INTEGER DEFAULT 0,
		UNIQUE (interface_name, name)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_interface_property_interface ON interface_property (interface_name)`,
	`CREATE TABLE IF NOT EXISTS interface_implementation (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		interface_name  TEXT NOT NULL,
		entity_type     TEXT NOT NULL,
		property_bindings TEXT NOT NULL,
		UNIQUE (interface_name, entity_type)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_interface_implementation_entity ON interface_implementation (entity_type)`,

	// ── L1 实例数据层 ──────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS source_registry (
		id              TEXT PRIMARY KEY,
		name            TEXT NOT NULL,
		url             TEXT,
		source_type     TEXT NOT NULL,
		trust_level     TEXT NOT NULL,
		freshness_class TEXT NOT NULL,
		connector_type  TEXT NOT NULL,
		target_entity   TEXT NOT NULL,
		site_config     TEXT,
		rules_override  TEXT,
		health_state    TEXT DEFAULT 'healthy',
		fail_count      INTEGER DEFAULT 0,
		state           TEXT DEFAULT 'active',
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_source_registry_type_state ON source_registry (source_type, state)`,
	`CREATE INDEX IF NOT EXISTS idx_source_registry_target ON source_registry (target_entity)`,

	`CREATE TABLE IF NOT EXISTS entity (
		id              TEXT PRIMARY KEY,
		entity_type     TEXT NOT NULL,
		tenant_id       TEXT NOT NULL,
		source_id       TEXT,
		identity_fields TEXT NOT NULL,
		props           TEXT NOT NULL,
		inline_values   TEXT,
		feature_refs    TEXT,
		schema_release_ref TEXT,
		content_hash    TEXT NOT NULL DEFAULT '',
		seq             INTEGER NOT NULL DEFAULT 0,
		lifecycle_state TEXT DEFAULT 'experimental',
		sync_state      TEXT DEFAULT 'pending',
		business_state  TEXT,
		schema_version  TEXT NOT NULL DEFAULT '1.0',
		graph_node_id   TEXT,
		rag_refs        TEXT,
		oss_refs        TEXT,
		fetched_at      TEXT,
		expires_at      TEXT,
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_type_tenant ON entity (entity_type, tenant_id)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_type_quality ON entity (entity_type, lifecycle_state)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_content_hash ON entity (content_hash)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_schema_ver ON entity (schema_version)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_source ON entity (source_id)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_expires ON entity (expires_at)`,

	`CREATE TABLE IF NOT EXISTS entity_provenance (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		entity_id       TEXT NOT NULL,
		property_name   TEXT DEFAULT '',
		origin          TEXT NOT NULL,
		derivation      TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_provenance_entity ON entity_provenance (entity_id)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_provenance_entity_prop ON entity_provenance (entity_id, property_name)`,

	// L1 — 属性 cell 主脊
	`CREATE TABLE IF NOT EXISTS property_cell (
		entity_id         TEXT NOT NULL,
		prop              TEXT NOT NULL,
		value             TEXT,
		carrier           TEXT NOT NULL DEFAULT 'inline',
		first_written_at  TEXT NOT NULL DEFAULT (datetime('now')),
		last_refreshed_at TEXT NOT NULL DEFAULT (datetime('now')),
		revision          INTEGER NOT NULL DEFAULT 1,
		provenance_id     INTEGER,
		lifecycle_state   TEXT DEFAULT 'unverified',
		PRIMARY KEY (entity_id, prop)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_property_cell_refresh ON property_cell (last_refreshed_at)`,
	`CREATE INDEX IF NOT EXISTS idx_property_cell_quality ON property_cell (lifecycle_state)`,

	// L1 — 时序观测
	`CREATE TABLE IF NOT EXISTS property_observation (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		entity_id   TEXT NOT NULL,
		prop        TEXT NOT NULL,
		value       TEXT NOT NULL,
		source_id   TEXT,
		observed_at TEXT NOT NULL,
		trust_score REAL,
		created_at  TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_property_observation_series ON property_observation (entity_id, prop, observed_at)`,
	`CREATE INDEX IF NOT EXISTS idx_property_observation_source ON property_observation (source_id)`,

	`CREATE TABLE IF NOT EXISTS provenance_mutation (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		provenance_id   INTEGER NOT NULL,
		mutation_type   TEXT NOT NULL,
		actor           TEXT NOT NULL,
		previous_value  TEXT,
		new_value       TEXT,
		reason          TEXT,
		evidence        TEXT,
		mutated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_provenance_mutation_provenance ON provenance_mutation (provenance_id)`,
	`CREATE INDEX IF NOT EXISTS idx_provenance_mutation_actor ON provenance_mutation (actor)`,
	`CREATE INDEX IF NOT EXISTS idx_provenance_mutation_time ON provenance_mutation (mutated_at)`,

	`CREATE TABLE IF NOT EXISTS entity_relation (
		relation_id     TEXT PRIMARY KEY,
		tenant_id       TEXT NOT NULL DEFAULT '',
		from_entity_id  TEXT NOT NULL,
		relation_type   TEXT NOT NULL,
		to_entity_id    TEXT NOT NULL,
		properties      TEXT,
		confidence      REAL NOT NULL DEFAULT 1.0,
		run_id          TEXT,
		review_state    TEXT,
		reviewed_at     TEXT,
		lifecycle_state TEXT NOT NULL DEFAULT 'active',
		schema_version  TEXT NOT NULL DEFAULT '1.0',
		provenance_refs TEXT,
		effective_from  TEXT NOT NULL DEFAULT (datetime('now')),
		effective_to    TEXT,
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now')),
		UNIQUE (from_entity_id, relation_type, to_entity_id, effective_from)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_from ON entity_relation (from_entity_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_to ON entity_relation (to_entity_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_tenant_type ON entity_relation (tenant_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_run ON entity_relation (run_id)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_review ON entity_relation (review_state, created_at)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_effective ON entity_relation (from_entity_id, relation_type, to_entity_id, effective_from)`,

	`CREATE TABLE IF NOT EXISTS business_event (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		event_type      TEXT NOT NULL,
		occurred_at     TEXT NOT NULL,
		detected_at     TEXT NOT NULL,
		source_mode     TEXT,
		confidence      REAL,
		properties      TEXT NOT NULL,
		related_entities TEXT NOT NULL,
		provenance_id   INTEGER,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_business_event_type_time ON business_event (event_type, occurred_at)`,
	`CREATE INDEX IF NOT EXISTS idx_business_event_occurred ON business_event (occurred_at)`,

	`CREATE TABLE IF NOT EXISTS hypothesis (
		id              TEXT PRIMARY KEY,
		statement       TEXT NOT NULL,
		status          TEXT DEFAULT 'draft',
		based_on        TEXT,
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_hypothesis_status ON hypothesis (status)`,

	`CREATE TABLE IF NOT EXISTS hypothesis_verification (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		hypothesis_id   TEXT NOT NULL,
		method          TEXT NOT NULL,
		action_id       TEXT,
		expected        TEXT,
		actual          TEXT,
		result          TEXT,
		evidence_id     TEXT,
		verified_at     TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_hypothesis_verification_hypothesis ON hypothesis_verification (hypothesis_id)`,

	// L0 — 模型版本登记
	`CREATE TABLE IF NOT EXISTS model_version (
		id                  TEXT PRIMARY KEY,
		name                TEXT NOT NULL,
		alias               TEXT,
		provider            TEXT NOT NULL,
		model_type          TEXT NOT NULL,
		version             TEXT,
		artifact_uri        TEXT,
		external_platform   TEXT,
		capability_profiles TEXT,
		evaluation_evidence TEXT,
		status              TEXT DEFAULT 'candidate',
		schema_version      TEXT NOT NULL,
		created_at          TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at          TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_model_version_provider ON model_version (provider)`,
	`CREATE INDEX IF NOT EXISTS idx_model_version_type_status ON model_version (model_type, status)`,

	`CREATE TABLE IF NOT EXISTS qa_entity_index (
		trace_id        TEXT NOT NULL,
		tenant_id       TEXT NOT NULL,
		entity_type     TEXT NOT NULL,
		entity_id       TEXT NOT NULL,
		intent          TEXT,
		user_id         TEXT,
		occurred_at     TEXT NOT NULL,
		PRIMARY KEY (entity_type, entity_id, trace_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_qa_entity_index_trace ON qa_entity_index (trace_id)`,
	`CREATE INDEX IF NOT EXISTS idx_qa_entity_index_tenant_time ON qa_entity_index (tenant_id, occurred_at)`,

	// ── 数据供给注册表 ─────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS data_source (
		id              TEXT PRIMARY KEY,
		name            TEXT NOT NULL,
		category        TEXT NOT NULL,
		type            TEXT NOT NULL,
		level           TEXT NOT NULL DEFAULT 'read',
		status          TEXT NOT NULL DEFAULT 'pending',
		connection      TEXT,
		connector_ref   TEXT,
		directory       TEXT,
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_category ON data_source (category)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_status ON data_source (status)`,

	`CREATE TABLE IF NOT EXISTS data_source_object (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		source_id       TEXT NOT NULL,
		name            TEXT NOT NULL,
		label           TEXT,
		extract_path    TEXT,
		schema_format   TEXT,
		consumer_groups TEXT
	)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_object_source ON data_source_object (source_id)`,

	`CREATE TABLE IF NOT EXISTS data_source_field (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		object_id       INTEGER NOT NULL,
		source_id       TEXT NOT NULL,
		name            TEXT NOT NULL,
		type            TEXT NOT NULL,
		mapped_to       TEXT
	)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_field_object ON data_source_field (object_id)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_field_source ON data_source_field (source_id)`,

	`CREATE TABLE IF NOT EXISTS data_source_permission (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		source_id       TEXT NOT NULL,
		role            TEXT NOT NULL,
		level           TEXT NOT NULL,
		granted_by      TEXT,
		expires         TEXT
	)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_permission_source ON data_source_permission (source_id)`,

	// ── 术语子页 ──────────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS glossary_term (
		id              TEXT PRIMARY KEY,
		tenant_id       TEXT NOT NULL DEFAULT 'default',
		term            TEXT NOT NULL,
		definition      TEXT,
		tags            TEXT,
		status          TEXT NOT NULL DEFAULT 'draft',
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_glossary_term_tenant_status ON glossary_term (tenant_id, status)`,

	`CREATE TABLE IF NOT EXISTS business_domain (
		id              TEXT PRIMARY KEY,
		tenant_id       TEXT NOT NULL DEFAULT 'default',
		name            TEXT NOT NULL,
		description     TEXT,
		entity_type_ids TEXT,
		created_at      TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_business_domain_tenant ON business_domain (tenant_id)`,

	// L1 — 业务状态迁移历史
	`CREATE TABLE IF NOT EXISTS entity_state_history (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		entity_id       TEXT NOT NULL,
		entity_type     TEXT NOT NULL,
		from_state      TEXT NOT NULL,
		to_state        TEXT NOT NULL,
		changed_at      TEXT NOT NULL DEFAULT (datetime('now')),
		changed_by      TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_state_history_entity_time ON entity_state_history (entity_id, changed_at)`,

	// 运行时 — 能力执行规则留痕
	`CREATE TABLE IF NOT EXISTS rule_trace (
		trace_id          TEXT PRIMARY KEY,
		rule_id           TEXT NOT NULL,
		rule_name         TEXT NOT NULL DEFAULT '',
		capability_id     TEXT NOT NULL,
		capability_run_id TEXT NOT NULL,
		matched           INTEGER NOT NULL DEFAULT 0,
		status            TEXT NOT NULL,
		resolution_kind   TEXT NOT NULL DEFAULT '',
		reason            TEXT,
		"reads"           TEXT,
		read_values       TEXT,
		written_values    TEXT,
		action_ref        TEXT NOT NULL DEFAULT '',
		evidence_refs     TEXT,
		priority          INTEGER NOT NULL DEFAULT 0,
		strength          TEXT NOT NULL DEFAULT '',
		confidence        REAL NOT NULL DEFAULT 0,
		overridden_by     TEXT NOT NULL DEFAULT '',
		review_flags      TEXT,
		occurred_at       TEXT NOT NULL,
		created_at        TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_rule_trace_run ON rule_trace (capability_run_id, occurred_at)`,

	// 运行时 — 能力执行动作留痕
	`CREATE TABLE IF NOT EXISTS action_log (
		log_id            TEXT PRIMARY KEY,
		action_id         TEXT NOT NULL,
		action_name       TEXT NOT NULL DEFAULT '',
		capability_id     TEXT NOT NULL,
		capability_run_id TEXT NOT NULL,
		triggered_by_rule TEXT NOT NULL DEFAULT '',
		status            TEXT NOT NULL,
		verdict           TEXT NOT NULL DEFAULT '',
		reason            TEXT,
		approver          TEXT NOT NULL DEFAULT '',
		effects_intent    TEXT,
		evidence_refs     TEXT,
		occurred_at       TEXT NOT NULL,
		created_at        TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_action_log_run ON action_log (capability_run_id, occurred_at)`,

	// 运行时 — 能力运行实例
	`CREATE TABLE IF NOT EXISTS capability_run (
		id               TEXT PRIMARY KEY,
		capability_id    TEXT NOT NULL,
		trigger_event_id TEXT NOT NULL DEFAULT '',
		primary_entity   TEXT NOT NULL DEFAULT '',
		status           TEXT NOT NULL,
		context_snapshot TEXT,
		evidence_refs    TEXT,
		created_at       TEXT NOT NULL,
		completed_at     TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE INDEX IF NOT EXISTS idx_capability_run_status ON capability_run (status)`,
	`CREATE INDEX IF NOT EXISTS idx_capability_run_capability ON capability_run (capability_id, created_at)`,

	// ── Workspace 层 ─────────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS workspace (
		id          TEXT PRIMARY KEY,
		name        TEXT NOT NULL,
		description TEXT,
		status      TEXT NOT NULL DEFAULT 'active',
		created_at  TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE TABLE IF NOT EXISTS workspace_source_ref (
		workspace_id TEXT NOT NULL,
		source_id    TEXT NOT NULL,
		added_at     TEXT NOT NULL DEFAULT (datetime('now')),
		PRIMARY KEY (workspace_id, source_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_source_ref_ws ON workspace_source_ref (workspace_id)`,
	`CREATE TABLE IF NOT EXISTS workspace_cognition (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id TEXT NOT NULL,
		target_kind  TEXT NOT NULL,
		target_id    TEXT NOT NULL,
		key          TEXT NOT NULL,
		value        TEXT NOT NULL,
		updated_at   TEXT NOT NULL DEFAULT (datetime('now')),
		UNIQUE (workspace_id, target_kind, target_id, key)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_cognition_ws ON workspace_cognition (workspace_id)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_cognition_target ON workspace_cognition (target_kind, target_id)`,

	// ── 证据节点（EvidenceNode）──────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS evidence_node_def (
		id              TEXT PRIMARY KEY,
		name            TEXT NOT NULL,
		alias           TEXT,
		description     TEXT,
		content_type    TEXT NOT NULL DEFAULT 'text',
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE TABLE IF NOT EXISTS evidence_node (
		id              TEXT PRIMARY KEY,
		def_id          TEXT NOT NULL REFERENCES evidence_node_def(id),
		source_uri      TEXT NOT NULL,
		chunk_index     INTEGER,
		content_hash    TEXT,
		schema_version  TEXT NOT NULL,
		created_at      TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_evidence_node_def ON evidence_node (def_id)`,
	`CREATE INDEX IF NOT EXISTS idx_evidence_node_source ON evidence_node (source_uri)`,
	`CREATE TABLE IF NOT EXISTS entity_evidence_ref (
		id               TEXT PRIMARY KEY,
		entity_type      TEXT NOT NULL,
		entity_id        TEXT NOT NULL,
		property_key     TEXT,
		evidence_node_id TEXT NOT NULL REFERENCES evidence_node(id),
		confidence       REAL DEFAULT 1.0,
		created_at       TEXT NOT NULL DEFAULT (datetime('now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_evidence ON entity_evidence_ref (entity_type, entity_id)`,
	`CREATE INDEX IF NOT EXISTS idx_evidence_ref_node ON entity_evidence_ref (evidence_node_id)`,

	// ── 作业运营对象独立命名空间（Operational Namespace，与客户商业图谱物理分仓）──
	`CREATE TABLE IF NOT EXISTS op_dd_case (
		id                     TEXT NOT NULL,
		tenant_id              TEXT NOT NULL,
		branch_org_id          TEXT NOT NULL DEFAULT '',
		subject_entity_id      TEXT NOT NULL,
		title                  TEXT NOT NULL DEFAULT '',
		owner_actor_id         TEXT NOT NULL,
		reviewer_actor_id      TEXT NOT NULL DEFAULT '',
		reviewer_assigned_by   TEXT NOT NULL DEFAULT '',
		status                 TEXT NOT NULL CHECK (status IN ('Draft','InReview','Mitigating','ReadyToSeal','Sealed')),
		sealed_snapshot_digest TEXT NOT NULL DEFAULT '',
		sealed_at              TEXT,
		created_at             TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at             TEXT NOT NULL DEFAULT (datetime('now')),
		PRIMARY KEY (tenant_id, id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_op_dd_case_tenant_branch ON op_dd_case (tenant_id, branch_org_id, status)`,
	`CREATE INDEX IF NOT EXISTS idx_op_dd_case_subject ON op_dd_case (tenant_id, subject_entity_id)`,

	`CREATE TABLE IF NOT EXISTS op_document_artifact (
		id                     TEXT NOT NULL,
		tenant_id              TEXT NOT NULL,
		case_id                TEXT NOT NULL,
		material_code          TEXT NOT NULL,
		content_hash           TEXT NOT NULL,
		storage_uri            TEXT NOT NULL,
		collected_at           TEXT NOT NULL,
		expires_at             TEXT,
		status                 TEXT NOT NULL CHECK (status IN ('Uploaded','Parsed','Valid','Expired','Superseded')),
		metadata_json          TEXT,
		reuse_authorized_cases TEXT,
		created_at             TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at             TEXT NOT NULL DEFAULT (datetime('now')),
		PRIMARY KEY (tenant_id, id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_op_artifact_case ON op_document_artifact (tenant_id, case_id, material_code)`,
	`CREATE INDEX IF NOT EXISTS idx_op_artifact_hash ON op_document_artifact (tenant_id, content_hash)`,

	`CREATE TABLE IF NOT EXISTS op_issue_alert (
		id                TEXT NOT NULL,
		tenant_id         TEXT NOT NULL,
		case_id           TEXT NOT NULL,
		gap_kind          TEXT NOT NULL CHECK (gap_kind IN ('DataGap','ConflictGap','RiskAlert','DecisionGap')),
		severity          TEXT NOT NULL DEFAULT 'medium',
		blocking          INTEGER NOT NULL DEFAULT 1,
		rule_id           TEXT NOT NULL DEFAULT '',
		subject_entity_id TEXT NOT NULL DEFAULT '',
		description       TEXT NOT NULL,
		status            TEXT NOT NULL CHECK (status IN ('Open','Investigating','Resolved','Waived')),
		mitigation_json   TEXT,
		resolved_by_kind  TEXT NOT NULL DEFAULT '',
		resolved_by_actor TEXT NOT NULL DEFAULT '',
		waiver_reason     TEXT NOT NULL DEFAULT '',
		waived_by_actor   TEXT NOT NULL DEFAULT '',
		waived_by_role    TEXT NOT NULL DEFAULT '',
		created_at        TEXT NOT NULL DEFAULT (datetime('now')),
		resolved_at       TEXT,
		PRIMARY KEY (tenant_id, id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_op_issue_case_status ON op_issue_alert (tenant_id, case_id, status)`,
	`CREATE INDEX IF NOT EXISTS idx_op_issue_rule ON op_issue_alert (tenant_id, rule_id, status)`,

	`CREATE TABLE IF NOT EXISTS op_change_proposal (
		id                  TEXT NOT NULL,
		tenant_id           TEXT NOT NULL,
		case_id             TEXT NOT NULL,
		target_kind         TEXT NOT NULL CHECK (target_kind IN ('entity','relation')),
		target_type         TEXT NOT NULL,
		target_entity_id    TEXT NOT NULL DEFAULT '',
		identity_fields     TEXT,
		relation_from_id    TEXT NOT NULL DEFAULT '',
		relation_to_id      TEXT NOT NULL DEFAULT '',
		patch_props         TEXT NOT NULL,
		source_anchors      TEXT,
		artifact_ids        TEXT,
		blocking            INTEGER NOT NULL DEFAULT 1,
		proposed_by_kind    TEXT NOT NULL,
		proposed_by_id      TEXT NOT NULL,
		status              TEXT NOT NULL CHECK (status IN ('Pending','Applying','Accepted','Rejected','Superseded')),
		adjudicated_by_kind TEXT NOT NULL DEFAULT '',
		adjudicated_by_id   TEXT NOT NULL DEFAULT '',
		adjudication_note   TEXT NOT NULL DEFAULT '',
		applied_object_id   TEXT NOT NULL DEFAULT '',
		applied_version     INTEGER NOT NULL DEFAULT 0,
		created_at          TEXT NOT NULL DEFAULT (datetime('now')),
		adjudicated_at      TEXT,
		PRIMARY KEY (tenant_id, id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_op_proposal_case_status ON op_change_proposal (tenant_id, case_id, status)`,
}
