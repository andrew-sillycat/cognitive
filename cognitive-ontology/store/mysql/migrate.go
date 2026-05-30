package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Migrate 创建所有物理表（幂等）
func Migrate(ctx context.Context, db *sql.DB) error {
	for _, ddl := range migrations {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	for _, alter := range alterMigrations {
		if _, err := db.ExecContext(ctx, alter); err != nil {
			// MySQL Error 1060 (Duplicate column) means the column already exists; idempotent path.
			if !isDuplicateColumnErr(err) {
				return fmt.Errorf("migrate alter: %w", err)
			}
		}
	}
	return nil
}

func isDuplicateColumnErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Error 1060") || strings.Contains(msg, "Duplicate column")
}

// alterMigrations 已建表的列演进（每条单独 ALTER，命中 Duplicate column 视为幂等）
var alterMigrations = []string{
	`ALTER TABLE model_pack ADD COLUMN content_hash VARCHAR(64) NOT NULL DEFAULT ''`,
	`ALTER TABLE model_pack ADD COLUMN model_pack_type VARCHAR(32) NOT NULL DEFAULT 'l1_solution_package'`,
	`ALTER TABLE model_pack ADD COLUMN cognitive_domains JSON`,
	`ALTER TABLE model_pack ADD COLUMN entity_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN relation_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN rule_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN action_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE entity_type_def ADD COLUMN nl_definition TEXT`,
	`ALTER TABLE entity_type_def ADD COLUMN alias VARCHAR(128)`,
	`ALTER TABLE property_def ADD COLUMN display_label VARCHAR(128)`,
	`ALTER TABLE relation_type_def ADD COLUMN description TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN direction VARCHAR(16) DEFAULT 'outgoing'`,
	`ALTER TABLE rule_def ADD COLUMN description TEXT`,
	`ALTER TABLE entity_relation ADD COLUMN relation_id VARCHAR(128)`,
	`ALTER TABLE entity_relation ADD COLUMN tenant_id VARCHAR(64) NOT NULL DEFAULT ''`,
	`ALTER TABLE entity_relation ADD COLUMN quality_state ENUM('unverified','verified','rejected','conflict') DEFAULT 'unverified'`,
	`ALTER TABLE entity_relation ADD COLUMN schema_version VARCHAR(20) NOT NULL DEFAULT '1.0'`,
	`ALTER TABLE entity_relation ADD COLUMN provenance_refs JSON`,
	`ALTER TABLE entity_relation ADD COLUMN updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP`,
}

var migrations = []string{
	// L0 — 本体定义层
	`CREATE TABLE IF NOT EXISTS schema_version (
		version         VARCHAR(20) PRIMARY KEY,
		domain          VARCHAR(64) NOT NULL,
		ontology_hash   VARCHAR(64) NOT NULL,
		compatible_from VARCHAR(20),
		loaded_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		changes_summary JSON
	)`,
	`CREATE TABLE IF NOT EXISTS model_pack (
		id              VARCHAR(64) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		domain          VARCHAR(64) NOT NULL,
		version         VARCHAR(20) NOT NULL,
		status          ENUM('installed','disabled') DEFAULT 'installed',
		installed_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_domain (domain)
	)`,
	`CREATE TABLE IF NOT EXISTS entity_type_def (
		name            VARCHAR(64) PRIMARY KEY,
		alias           VARCHAR(128),
		description     TEXT,
		nl_definition   TEXT,
		domain          VARCHAR(64) NOT NULL,
		identity_fields JSON NOT NULL,
		lifecycle       JSON,
		invariants      JSON,
		conflict_strategy VARCHAR(32),
		storage_primary VARCHAR(32),
		storage_attachments VARCHAR(32),
		embedding_vec   BLOB,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_domain (domain)
	)`,
	`CREATE TABLE IF NOT EXISTS property_def (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		entity_type     VARCHAR(64) NOT NULL,
		name            VARCHAR(128) NOT NULL,
		type            VARCHAR(32) NOT NULL,
		semantic_kind   ENUM('structural','stateful','relational','derived','temporal'),
		required        BOOLEAN DEFAULT FALSE,
		description     TEXT,
		display_label   VARCHAR(128),
		relates_to      VARCHAR(64),
		derived_by      VARCHAR(64),
		source_id       VARCHAR(64),
		pipeline        VARCHAR(32),
		freshness       VARCHAR(16),
		storage         VARCHAR(32),
		validation      JSON,
		trust           JSON,
		display         JSON,
		inference       JSON,
		index_hint      ENUM('none','virtual_column','range','fulltext') DEFAULT 'none',
		provenance_level ENUM('full','origin_only','none') DEFAULT 'origin_only',
		embedding_vec   BLOB,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE idx_entity_prop (entity_type, name),
		INDEX idx_entity_type (entity_type),
		INDEX idx_semantic (semantic_kind)
	)`,
	`CREATE TABLE IF NOT EXISTS relation_type_def (
		type            VARCHAR(64) PRIMARY KEY,
		alias           VARCHAR(128),
		description     TEXT,
		source_entity   VARCHAR(64) NOT NULL,
		target_entity   VARCHAR(64) NOT NULL,
		cardinality     ENUM('one_to_one','one_to_many','many_to_one','many_to_many') NOT NULL,
		direction       VARCHAR(16) DEFAULT 'outgoing',
		discovery_mode  ENUM('explicit','rule_based','llm_inferred') NOT NULL,
		discovery_rule  TEXT,
		confidence_threshold FLOAT,
		properties      JSON,
		sync_config     JSON,
		embedding_vec   BLOB,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_source (source_entity),
		INDEX idx_target (target_entity)
	)`,
	`CREATE TABLE IF NOT EXISTS rule_def (
		id              VARCHAR(64) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		description     TEXT,
		rule_type       ENUM('validation','calculation','inference','risk','trigger') NOT NULL,
		execution_mode  ENUM('engine_only','llm_only','llm_with_verify') NOT NULL,
		applies_to      VARCHAR(64) NOT NULL,
		trigger_on      ENUM('on_write','on_query','on_schedule','manual') DEFAULT 'on_write',
		condition_expression TEXT,
		ai_assert_template TEXT,
		expression      TEXT,
		on_conflict     VARCHAR(32),
		anomaly_config  JSON,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_applies (applies_to),
		INDEX idx_type (rule_type)
	)`,
	`CREATE TABLE IF NOT EXISTS action_def (
		id              VARCHAR(64) PRIMARY KEY,
		name            VARCHAR(64) NOT NULL,
		alias           VARCHAR(128),
		description     TEXT,
		skill_ref       JSON NOT NULL,
		target_entity   VARCHAR(64) NOT NULL,
		target_scope    ENUM('single','batch','filtered') DEFAULT 'single',
		parameters      JSON,
		preconditions   JSON,
		effects         JSON,
		verification    JSON,
		governance      JSON,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_target (target_entity)
	)`,
	`CREATE TABLE IF NOT EXISTS event_type_def (
		name            VARCHAR(64) PRIMARY KEY,
		alias           VARCHAR(128),
		description     TEXT,
		category        ENUM('world','data','tool','reasoning','review','learning') NOT NULL,
		temporal        JSON,
		related_entities JSON,
		properties      JSON,
		source_config   JSON,
		state_projections JSON,
		triggers        JSON,
		provenance_level ENUM('full','origin_only','none') DEFAULT 'origin_only',
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_category (category)
	)`,
	`CREATE TABLE IF NOT EXISTS interface_def (
		name            VARCHAR(64) PRIMARY KEY,
		alias           VARCHAR(128),
		description     TEXT,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS interface_property (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		interface_name  VARCHAR(64) NOT NULL,
		name            VARCHAR(128) NOT NULL,
		type            VARCHAR(32) NOT NULL,
		semantic_role   VARCHAR(128),
		required        BOOLEAN DEFAULT FALSE,
		UNIQUE idx_iface_prop (interface_name, name),
		INDEX idx_interface (interface_name)
	)`,
	`CREATE TABLE IF NOT EXISTS interface_implementation (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		interface_name  VARCHAR(64) NOT NULL,
		entity_type     VARCHAR(64) NOT NULL,
		property_bindings JSON NOT NULL,
		UNIQUE idx_impl (interface_name, entity_type),
		INDEX idx_entity (entity_type)
	)`,
	// L1 — 实例数据层
	`CREATE TABLE IF NOT EXISTS source_registry (
		id              VARCHAR(64) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		url             VARCHAR(512),
		source_type     ENUM('web_static','api','dynamic','social','video','doc') NOT NULL,
		trust_level     ENUM('official','industry','ugc') NOT NULL,
		freshness_class ENUM('1h','6h','24h','7d','30d') NOT NULL,
		connector_type  VARCHAR(32) NOT NULL,
		target_entity   VARCHAR(64) NOT NULL,
		site_config     JSON,
		rules_override  JSON,
		health_state    ENUM('healthy','degraded','down') DEFAULT 'healthy',
		fail_count      INT DEFAULT 0,
		state           ENUM('active','paused','disabled') DEFAULT 'active',
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_type_state (source_type, state),
		INDEX idx_target (target_entity)
	)`,
	`CREATE TABLE IF NOT EXISTS entity (
		id              VARCHAR(64) PRIMARY KEY,
		entity_type     VARCHAR(64) NOT NULL,
		tenant_id       VARCHAR(64) NOT NULL,
		source_id       VARCHAR(64),
		identity_fields JSON NOT NULL,
		props           JSON NOT NULL,
		content_hash    VARCHAR(64) NOT NULL DEFAULT '',
		seq             BIGINT NOT NULL DEFAULT 0,
		quality_state   ENUM('unverified','verified','rejected','conflict') DEFAULT 'unverified',
		sync_state      ENUM('pending','synced','stale') DEFAULT 'pending',
		business_state  VARCHAR(32),
		schema_version  VARCHAR(20) NOT NULL DEFAULT '1.0',
		graph_node_id   VARCHAR(64),
		rag_refs        JSON,
		oss_refs        JSON,
		fetched_at      DATETIME,
		expires_at      DATETIME,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_type_tenant (entity_type, tenant_id),
		INDEX idx_type_quality (entity_type, quality_state),
		INDEX idx_content_hash (content_hash),
		INDEX idx_schema_ver (schema_version),
		INDEX idx_source (source_id),
		INDEX idx_expires (expires_at)
	)`,
	`CREATE TABLE IF NOT EXISTS entity_provenance (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		entity_id       VARCHAR(64) NOT NULL,
		property_name   VARCHAR(128) DEFAULT '',
		origin          JSON NOT NULL,
		derivation      JSON NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_entity (entity_id),
		INDEX idx_entity_prop (entity_id, property_name)
	)`,
	`CREATE TABLE IF NOT EXISTS provenance_mutation (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		provenance_id   BIGINT NOT NULL,
		mutation_type   ENUM('conflict_override','manual_review','re_extraction','inference','correction','restore') NOT NULL,
		actor           VARCHAR(128) NOT NULL,
		previous_value  JSON,
		new_value       JSON,
		reason          TEXT,
		evidence        TEXT,
		mutated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_provenance (provenance_id),
		INDEX idx_actor (actor),
		INDEX idx_time (mutated_at)
	)`,
	`CREATE TABLE IF NOT EXISTS entity_relation (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		relation_id     VARCHAR(128) NOT NULL,
		tenant_id       VARCHAR(64) NOT NULL DEFAULT '',
		from_entity_id  VARCHAR(64) NOT NULL,
		relation_type   VARCHAR(64) NOT NULL,
		to_entity_id    VARCHAR(64) NOT NULL,
		properties      JSON,
		discovery_mode  ENUM('explicit','rule_based','llm_inferred') NOT NULL,
		quality_state   ENUM('unverified','verified','rejected','conflict') DEFAULT 'unverified',
		confidence      FLOAT,
		schema_version  VARCHAR(20) NOT NULL DEFAULT '1.0',
		provenance_refs JSON,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_from (from_entity_id, relation_type),
		INDEX idx_to (to_entity_id, relation_type),
		INDEX idx_tenant_type (tenant_id, relation_type),
		UNIQUE idx_relation_id (relation_id),
		UNIQUE idx_unique_rel (from_entity_id, relation_type, to_entity_id)
	)`,
	`CREATE TABLE IF NOT EXISTS business_event (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		event_type      VARCHAR(64) NOT NULL,
		occurred_at     DATETIME NOT NULL,
		detected_at     DATETIME NOT NULL,
		source_mode     ENUM('explicit','rule_detected','llm_inferred','action_emitted'),
		confidence      FLOAT,
		properties      JSON NOT NULL,
		related_entities JSON NOT NULL,
		provenance_id   BIGINT,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_type_time (event_type, occurred_at),
		INDEX idx_occurred (occurred_at)
	)`,
	`CREATE TABLE IF NOT EXISTS hypothesis (
		id              VARCHAR(64) PRIMARY KEY,
		statement       TEXT NOT NULL,
		status          ENUM('draft','testing','verified','rejected','inconclusive') DEFAULT 'draft',
		based_on        JSON,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_status (status)
	)`,
	`CREATE TABLE IF NOT EXISTS hypothesis_verification (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		hypothesis_id   VARCHAR(64) NOT NULL,
		method          ENUM('rule_check','query_check','tool_result','human_review') NOT NULL,
		action_id       VARCHAR(64),
		expected        TEXT,
		actual          TEXT,
		result          ENUM('pass','fail','inconclusive'),
		evidence_id     VARCHAR(64),
		verified_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_hypothesis (hypothesis_id)
	)`,
	// L0 — 模型版本登记
	`CREATE TABLE IF NOT EXISTS model_version (
		id                  VARCHAR(64) PRIMARY KEY,
		name                VARCHAR(128) NOT NULL,
		alias               VARCHAR(128),
		provider            VARCHAR(64) NOT NULL,
		model_type          ENUM('llm','embedding','reranker','vision','tts','stt') NOT NULL,
		version             VARCHAR(32),
		artifact_uri        VARCHAR(512),
		external_platform   VARCHAR(128),
		capability_profiles JSON,
		evaluation_evidence JSON,
		status              ENUM('candidate','verified','deprecated','disabled') DEFAULT 'candidate',
		schema_version      VARCHAR(20) NOT NULL,
		created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_provider (provider),
		INDEX idx_type_status (model_type, status)
	)`,
	`CREATE TABLE IF NOT EXISTS qa_entity_index (
		trace_id        VARCHAR(64)  NOT NULL,
		tenant_id       VARCHAR(64)  NOT NULL,
		entity_type     VARCHAR(128) NOT NULL,
		entity_id       VARCHAR(128) NOT NULL,
		intent          VARCHAR(64),
		user_id         VARCHAR(64),
		occurred_at     DATETIME(3)  NOT NULL,
		PRIMARY KEY (entity_type, entity_id, trace_id),
		INDEX idx_trace (trace_id),
		INDEX idx_tenant_time (tenant_id, occurred_at)
	)`,
}
