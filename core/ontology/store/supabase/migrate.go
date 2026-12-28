package supabase

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/actionlog"
)

// Migrate 在单个数据库事务内创建并演进所有 PostgreSQL 物理表（幂等）。
func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("supabase migrate begin tx: %w", err)
	}
	defer tx.Rollback()

	for _, ddl := range migrations {
		if _, err := tx.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("supabase migrate: %w", err)
		}
	}
	for _, alter := range alterMigrations {
		if _, err := tx.ExecContext(ctx, alter); err != nil {

			return fmt.Errorf("supabase migrate alter: %w", err)
		}
	}
	if err := actionlog.Migrate(ctx, tx); err != nil {
		return err
	}
	if err := logobject.Migrate(ctx, tx, true); err != nil {
		return err
	}
	return tx.Commit()
}

var alterMigrations = []string{
	`ALTER TABLE entity ADD COLUMN IF NOT EXISTS inline_values JSONB`,
	`ALTER TABLE entity ADD COLUMN IF NOT EXISTS feature_refs JSONB`,
	`ALTER TABLE entity ADD COLUMN IF NOT EXISTS schema_release_ref VARCHAR(256)`,
	`ALTER TABLE model_pack ADD COLUMN IF NOT EXISTS content_hash VARCHAR(64) NOT NULL DEFAULT ''`,
	`ALTER TABLE model_pack ADD COLUMN IF NOT EXISTS model_pack_type VARCHAR(32) NOT NULL DEFAULT 'l1_solution_package'`,
	`ALTER TABLE model_pack ADD COLUMN IF NOT EXISTS cognitive_domains JSONB`,
	`ALTER TABLE model_pack ADD COLUMN IF NOT EXISTS entity_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN IF NOT EXISTS relation_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN IF NOT EXISTS rule_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN IF NOT EXISTS action_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE entity_type_def ADD COLUMN IF NOT EXISTS object_kind VARCHAR(32) NOT NULL DEFAULT 'entity'`,
	`ALTER TABLE entity_type_def ADD COLUMN IF NOT EXISTS object_views JSONB`,
	`ALTER TABLE entity_type_def ADD COLUMN IF NOT EXISTS projections JSONB`,
	`ALTER TABLE entity_type_def ADD COLUMN IF NOT EXISTS property_groups JSONB`,
	`ALTER TABLE property_def ADD COLUMN IF NOT EXISTS struct_ref VARCHAR(128)`,
	`ALTER TABLE property_def ADD COLUMN IF NOT EXISTS truth_policy JSONB`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS projections JSONB`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS sync_config JSONB`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS link_kind VARCHAR(32) NOT NULL DEFAULT 'domain_fact'`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS source_types JSONB`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS target_types JSONB`,
	`ALTER TABLE relation_type_def ALTER COLUMN direction DROP DEFAULT`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS forward_label TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS reverse_label TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS identity_props JSONB`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS truth_policy JSONB`,
	`ALTER TABLE relation_type_def ADD COLUMN IF NOT EXISTS derivation JSONB`,
	`ALTER TABLE source_mapping_def ADD COLUMN IF NOT EXISTS field_proofs JSONB`,
	`ALTER TABLE interface_property ADD COLUMN IF NOT EXISTS struct_ref VARCHAR(128)`,
	// Parallel contracts are identified by relation_id (including IdentityProps).
	// Retire only the historical four-column constraint in this schema.
	`DO $$ DECLARE old_constraint name;
    BEGIN
      FOR old_constraint IN
        SELECT conname FROM pg_constraint
        WHERE conrelid='entity_relation'::regclass AND contype='u'
          AND pg_get_constraintdef(oid)='UNIQUE (from_entity_id, relation_type, to_entity_id, effective_from)'
      LOOP
        EXECUTE format('ALTER TABLE entity_relation DROP CONSTRAINT %I',old_constraint);
      END LOOP;
    END $$`,
	`DROP INDEX IF EXISTS uq_entity_relation_effective`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_review ON entity_relation (review_state, created_at)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_effective ON entity_relation (from_entity_id, relation_type, to_entity_id, effective_from)`,
	`ALTER TABLE op_dd_case ADD COLUMN IF NOT EXISTS reviewer_assigned_by VARCHAR(128) NOT NULL DEFAULT ''`,
	`ALTER TABLE op_dd_case ADD COLUMN IF NOT EXISTS sealed_model_version VARCHAR(64) NOT NULL DEFAULT ''`,
	`ALTER TABLE op_dd_case ALTER COLUMN title TYPE TEXT`,
	// Existing rows predate logging. Only new inserts expect an initial event.
	`ALTER TABLE op_dd_case ADD COLUMN IF NOT EXISTS history_from_creation BOOLEAN NOT NULL DEFAULT FALSE`,
	`ALTER TABLE op_dd_case ALTER COLUMN history_from_creation SET DEFAULT TRUE`,
}

var migrations = []string{
	// ── Fact & Lineage 层 ──────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS fact_assertion (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		graph_ref VARCHAR(255) NOT NULL DEFAULT 'default',
		layer VARCHAR(16) NOT NULL DEFAULT 'abox',
		object_ref VARCHAR(255) NOT NULL,
		property_ref VARCHAR(255) NOT NULL,
		value_json JSONB NOT NULL,
		value_kind VARCHAR(16) NOT NULL DEFAULT 'literal',
		valid_from TIMESTAMPTZ NOT NULL,
		valid_to TIMESTAMPTZ NULL,
		recorded_at TIMESTAMPTZ NOT NULL,
		source_refs JSONB NOT NULL,
		evidence_refs JSONB NOT NULL,
		status VARCHAR(32) NOT NULL DEFAULT 'confirmed',
		supersedes_id VARCHAR(191),
		content_digest VARCHAR(255)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_assertion_lookup ON fact_assertion (tenant_id, graph_ref, layer, object_ref, property_ref, recorded_at)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_assertion_valid ON fact_assertion (tenant_id, graph_ref, layer, object_ref, property_ref, valid_from, valid_to)`,

	`CREATE TABLE IF NOT EXISTS fact_change (
		id VARCHAR(191) PRIMARY KEY,
		fact_id VARCHAR(191) NOT NULL,
		previous_id VARCHAR(191),
		reason TEXT,
		actor VARCHAR(191) NOT NULL,
		recorded_at TIMESTAMPTZ NOT NULL,
		evidence_refs JSONB NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_change_fact ON fact_change (fact_id, recorded_at)`,

	`CREATE TABLE IF NOT EXISTS fact_snapshot (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		scope_ref VARCHAR(255),
		source_watermark JSONB NOT NULL,
		observed_at TIMESTAMPTZ NULL,
		recorded_at TIMESTAMPTZ NOT NULL,
		fact_digest VARCHAR(255),
		evidence_digest VARCHAR(255)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_snapshot_tenant_time ON fact_snapshot (tenant_id, recorded_at)`,

	`CREATE TABLE IF NOT EXISTS fact_source (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		kind VARCHAR(64) NOT NULL,
		uri TEXT NOT NULL,
		content_digest VARCHAR(255),
		collected_at TIMESTAMPTZ,
		authority_level VARCHAR(64),
		sensitivity VARCHAR(64)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_source_tenant ON fact_source (tenant_id, collected_at)`,

	`CREATE TABLE IF NOT EXISTS fact_evidence (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		source_id VARCHAR(191) NOT NULL,
		locator TEXT,
		content_digest VARCHAR(255),
		extractor_version VARCHAR(191),
		model_id VARCHAR(191),
		prompt_hash VARCHAR(255),
		confidence DOUBLE PRECISION,
		status VARCHAR(32) NOT NULL DEFAULT 'valid'
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_evidence_source ON fact_evidence (tenant_id, source_id)`,

	`CREATE TABLE IF NOT EXISTS fact_evidence_link (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		fact_id VARCHAR(191) NOT NULL,
		evidence_id VARCHAR(191) NOT NULL,
		UNIQUE (tenant_id, fact_id, evidence_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_evidence_link_fact ON fact_evidence_link (tenant_id, fact_id)`,
	`CREATE INDEX IF NOT EXISTS idx_fact_evidence_link_evidence ON fact_evidence_link (tenant_id, evidence_id)`,

	// ── L0 本体定义层 ───────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS schema_version (
		version         VARCHAR(32) PRIMARY KEY,
		domain          VARCHAR(64) NOT NULL,
		ontology_hash   VARCHAR(64) NOT NULL,
		compatible_from VARCHAR(32),
		loaded_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		changes_summary JSONB
	)`,

	`CREATE TABLE IF NOT EXISTS model_pack (
		id                VARCHAR(64) PRIMARY KEY,
		name              VARCHAR(128) NOT NULL,
		domain            VARCHAR(64) NOT NULL,
		version           VARCHAR(32) NOT NULL,
		status            VARCHAR(20) NOT NULL DEFAULT 'installed' CHECK (status IN ('installed','disabled')),
		content_hash      VARCHAR(64) NOT NULL DEFAULT '',
		model_pack_type   VARCHAR(32) NOT NULL DEFAULT 'l1_solution_package',
		cognitive_domains JSONB,
		entity_count      INT NOT NULL DEFAULT 0,
		relation_count    INT NOT NULL DEFAULT 0,
		rule_count        INT NOT NULL DEFAULT 0,
		action_count      INT NOT NULL DEFAULT 0,
		installed_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_model_pack_domain ON model_pack (domain)`,

	`CREATE TABLE IF NOT EXISTS entity_type_def (
		name                VARCHAR(64) PRIMARY KEY,
		object_kind         VARCHAR(32) NOT NULL DEFAULT 'entity',
		alias               VARCHAR(128),
		description         TEXT,
		nl_definition       TEXT,
		domain              VARCHAR(64) NOT NULL,
		identity_fields     JSONB NOT NULL,
		lifecycle           JSONB,
		invariants          JSONB,
		conflict_strategy   VARCHAR(32),
		storage_primary     VARCHAR(32),
		storage_attachments VARCHAR(32),
		object_views        JSONB,
		projections         JSONB,
		property_groups     JSONB,
		embedding_vec       BYTEA,
		schema_version      VARCHAR(32) NOT NULL,
		created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_type_def_domain ON entity_type_def (domain)`,

	`CREATE TABLE IF NOT EXISTS property_def (
		id                BIGSERIAL PRIMARY KEY,
		entity_type       VARCHAR(64) NOT NULL,
		name              VARCHAR(128) NOT NULL,
		type              VARCHAR(32) NOT NULL,
		struct_ref        VARCHAR(128),
		supply_kind       VARCHAR(32) NOT NULL DEFAULT 'declared',
		supply_descriptor JSONB,
		truth_policy      JSONB,
		carrier           VARCHAR(16) NOT NULL DEFAULT 'inline',
		shape             VARCHAR(32) NOT NULL DEFAULT 'point',
		modality          VARCHAR(32) NOT NULL DEFAULT 'structured',
		cardinality       VARCHAR(16) NOT NULL DEFAULT 'optional',
		temporality       JSONB,
		binding_ref       VARCHAR(128),
		projections       JSONB,
		required          BOOLEAN NOT NULL DEFAULT FALSE,
		description       TEXT,
		display_label     VARCHAR(128),
		storage           VARCHAR(32),
		validation        JSONB,
		embedding_vec     BYTEA,
		schema_version    VARCHAR(32) NOT NULL,
		created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE (entity_type, name)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_property_def_entity ON property_def (entity_type)`,
	`CREATE INDEX IF NOT EXISTS idx_property_def_supply ON property_def (supply_kind)`,

	`CREATE TABLE IF NOT EXISTS relation_type_def (
		type                 VARCHAR(64) PRIMARY KEY,
		alias                VARCHAR(128),
		description          TEXT,
		link_kind            VARCHAR(32) NOT NULL DEFAULT 'domain_fact',
		source_entity        VARCHAR(64) NOT NULL,
		source_types         JSONB,
		target_entity        VARCHAR(64) NOT NULL,
		target_types         JSONB,
		cardinality          VARCHAR(16) NOT NULL,
		direction            VARCHAR(16) NOT NULL,
		forward_label        TEXT NOT NULL,
		reverse_label        TEXT NOT NULL,
		identity_props       JSONB,
		truth_policy         JSONB,
		discovery_mode       VARCHAR(32) NOT NULL,
		discovery_rule       TEXT,
		derivation           JSONB,
		confidence_threshold DOUBLE PRECISION,
		properties           JSONB,
		sync_config          JSONB,
		projections          JSONB,
		embedding_vec        BYTEA,
		schema_version       VARCHAR(32) NOT NULL,
		created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_relation_type_def_source ON relation_type_def (source_entity)`,
	`CREATE INDEX IF NOT EXISTS idx_relation_type_def_target ON relation_type_def (target_entity)`,

	`CREATE TABLE IF NOT EXISTS logic_def (
		id                VARCHAR(128) PRIMARY KEY,
		name              VARCHAR(255) NOT NULL,
		description       TEXT,
		intent            TEXT,
		logic_type        VARCHAR(32) NOT NULL DEFAULT 'validation',
		resolution_kind   VARCHAR(32) NOT NULL DEFAULT 'reasoning',
		supply_kind       VARCHAR(32) NOT NULL DEFAULT 'declared',
		supply_descriptor JSONB,
		expression        TEXT,
		model_ref         VARCHAR(128),
		workflow_ref      VARCHAR(128),
		applies_to        VARCHAR(128) NOT NULL,
		trigger_on        VARCHAR(64) DEFAULT 'on_write',
		on_conflict       VARCHAR(32),
		anomaly_config    JSONB,
		priority          INT NOT NULL DEFAULT 0,
		strength          VARCHAR(32) DEFAULT '',
		scope_json        JSONB,
		reads_json        JSONB,
		writes_json       JSONB,
		condition_json    JSONB,
		evidence_json     JSONB,
		trace_json        JSONB,
		governs_json      JSONB,
		effective_from    VARCHAR(64),
		effective_until   VARCHAR(64),
		approver_role     VARCHAR(128),
		schema_version    VARCHAR(32) NOT NULL,
		created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_logic_def_applies ON logic_def (applies_to)`,
	`CREATE INDEX IF NOT EXISTS idx_logic_def_type ON logic_def (logic_type)`,
	`CREATE INDEX IF NOT EXISTS idx_logic_def_resolution ON logic_def (resolution_kind)`,

	`CREATE TABLE IF NOT EXISTS source_mapping_def (
		id             BIGSERIAL PRIMARY KEY,
		entity_type    VARCHAR(64) NOT NULL,
		mapping_key    VARCHAR(64) NOT NULL,
		binds_entity   VARCHAR(64) NOT NULL,
		descriptor     JSONB,
		field_map      JSONB,
		field_proofs   JSONB,
		identity_map   JSONB,
		schema_version VARCHAR(32) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE (entity_type, mapping_key)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_source_mapping_def_binds ON source_mapping_def (binds_entity)`,

	`CREATE TABLE IF NOT EXISTS struct_type_def (
		name           VARCHAR(128) PRIMARY KEY,
		alias          VARCHAR(128) NOT NULL,
		description    TEXT,
		fields         JSONB NOT NULL,
		schema_version VARCHAR(32) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS material_spec_def (
		code            VARCHAR(32) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		category        VARCHAR(64),
		max_age_days    INT NOT NULL DEFAULT 0,
		authority_level VARCHAR(32),
		description     TEXT,
		schema_version  VARCHAR(32) NOT NULL,
		created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS slot_profile_def (
		id                 VARCHAR(128) PRIMARY KEY,
		name               VARCHAR(128) NOT NULL,
		description        TEXT,
		target_kind        VARCHAR(32) NOT NULL,
		target_ref         VARCHAR(128) NOT NULL,
		relation_endpoint  VARCHAR(16),
		role_filter        TEXT,
		required_materials JSONB,
		optional_materials JSONB,
		logic_refs         JSONB,
		schema_version     VARCHAR(32) NOT NULL,
		created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS operational_spec_def (
		domain          VARCHAR(64) PRIMARY KEY,
		case_policy     JSONB NOT NULL,
		artifact_policy JSONB NOT NULL,
		issue_policy    JSONB NOT NULL,
		proposal_policy JSONB NOT NULL,
		schema_version  VARCHAR(32) NOT NULL,
		updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS storage_binding_def (
		ref            VARCHAR(128) PRIMARY KEY,
		entity_type    VARCHAR(64) NOT NULL,
		feature        VARCHAR(128) NOT NULL,
		connector_ref  VARCHAR(256) NOT NULL,
		locator        JSONB,
		freshness      VARCHAR(32),
		consistency    VARCHAR(16),
		capabilities   JSONB,
		schema_version VARCHAR(32) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE (entity_type, feature)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_storage_binding_connector ON storage_binding_def (connector_ref)`,

	`CREATE TABLE IF NOT EXISTS ontology_change (
		id             BIGSERIAL PRIMARY KEY,
		change_type    VARCHAR(32) NOT NULL CHECK (change_type IN ('mapping_create','mapping_update','mapping_delete')),
		entity_type    VARCHAR(64) NOT NULL,
		target_key     VARCHAR(64) NOT NULL,
		supply         VARCHAR(16) NOT NULL DEFAULT 'declared',
		before_value   JSONB,
		after_value    JSONB,
		applied_by     VARCHAR(128) NOT NULL,
		approved_by    VARCHAR(128) NOT NULL,
		status         VARCHAR(16) NOT NULL DEFAULT 'applied',
		schema_version VARCHAR(32) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ontology_change_entity ON ontology_change (entity_type)`,
	`CREATE INDEX IF NOT EXISTS idx_ontology_change_type_time ON ontology_change (change_type, created_at)`,

	`CREATE TABLE IF NOT EXISTS action_def (
		id             VARCHAR(64) PRIMARY KEY,
		name           VARCHAR(64) NOT NULL,
		alias          VARCHAR(128),
		description    TEXT,
		skill_ref      JSONB NOT NULL,
		target_entity  VARCHAR(64) NOT NULL,
		target_scope   VARCHAR(16) DEFAULT 'single',
		parameters     JSONB,
		preconditions  JSONB,
		effects        JSONB,
		verification   JSONB,
		governance     JSONB,
		schema_version VARCHAR(32) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_action_def_target ON action_def (target_entity)`,

	`CREATE TABLE IF NOT EXISTS event_type_def (
		name              VARCHAR(64) PRIMARY KEY,
		alias             VARCHAR(128),
		description       TEXT,
		category          VARCHAR(32) NOT NULL,
		temporal          JSONB,
		related_entities  JSONB,
		properties        JSONB,
		source_config     JSONB,
		state_projections JSONB,
		triggers          JSONB,
		provenance_level  VARCHAR(32) DEFAULT 'origin_only',
		schema_version    VARCHAR(32) NOT NULL,
		created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_event_type_def_category ON event_type_def (category)`,

	`CREATE TABLE IF NOT EXISTS interface_def (
		name           VARCHAR(64) PRIMARY KEY,
		alias          VARCHAR(128),
		description    TEXT,
		schema_version VARCHAR(32) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS interface_property (
		id             BIGSERIAL PRIMARY KEY,
		interface_name VARCHAR(64) NOT NULL,
		name           VARCHAR(128) NOT NULL,
		type           VARCHAR(32) NOT NULL,
		struct_ref     VARCHAR(128),
		semantic_role  VARCHAR(128),
		required       BOOLEAN DEFAULT FALSE,
		UNIQUE (interface_name, name)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_interface_property_iface ON interface_property (interface_name)`,

	`CREATE TABLE IF NOT EXISTS interface_implementation (
		id                BIGSERIAL PRIMARY KEY,
		interface_name    VARCHAR(64) NOT NULL,
		entity_type       VARCHAR(64) NOT NULL,
		property_bindings JSONB NOT NULL,
		UNIQUE (interface_name, entity_type)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_interface_impl_entity ON interface_implementation (entity_type)`,

	// ── L1 商业事实实例数据层 ───────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS source_registry (
		id              VARCHAR(64) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		url             VARCHAR(512),
		source_type     VARCHAR(32) NOT NULL,
		trust_level     VARCHAR(32) NOT NULL,
		freshness_class VARCHAR(16) NOT NULL,
		connector_type  VARCHAR(32) NOT NULL,
		target_entity   VARCHAR(64) NOT NULL,
		site_config     JSONB,
		rules_override  JSONB,
		health_state    VARCHAR(16) DEFAULT 'healthy',
		fail_count      INT DEFAULT 0,
		state           VARCHAR(16) DEFAULT 'active',
		created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_source_registry_type_state ON source_registry (source_type, state)`,
	`CREATE INDEX IF NOT EXISTS idx_source_registry_target ON source_registry (target_entity)`,

	`CREATE TABLE IF NOT EXISTS entity (
		id                 VARCHAR(128) PRIMARY KEY,
		entity_type        VARCHAR(64) NOT NULL,
		tenant_id          VARCHAR(64) NOT NULL,
		source_id          VARCHAR(64),
		identity_fields    JSONB NOT NULL,
		props              JSONB NOT NULL,
		inline_values      JSONB,
		feature_refs       JSONB,
		schema_release_ref VARCHAR(256),
		content_hash       VARCHAR(64) NOT NULL DEFAULT '',
		seq                BIGINT NOT NULL DEFAULT 0,
		lifecycle_state    VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (lifecycle_state IN ('experimental','active','deprecated')),
		sync_state         VARCHAR(20) DEFAULT 'pending',
		business_state     VARCHAR(32),
		schema_version     VARCHAR(32) NOT NULL DEFAULT '1.0',
		graph_node_id      VARCHAR(64),
		rag_refs           JSONB,
		oss_refs           JSONB,
		fetched_at         TIMESTAMPTZ,
		expires_at         TIMESTAMPTZ,
		created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_type_tenant ON entity (entity_type, tenant_id)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_type_lifecycle ON entity (entity_type, lifecycle_state)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_content_hash ON entity (content_hash)`,

	`CREATE TABLE IF NOT EXISTS entity_provenance (
		id            BIGSERIAL PRIMARY KEY,
		entity_id     VARCHAR(128) NOT NULL,
		property_name VARCHAR(128) DEFAULT '',
		origin        JSONB NOT NULL,
		derivation    JSONB NOT NULL,
		created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_provenance_entity ON entity_provenance (entity_id, property_name)`,

	`CREATE TABLE IF NOT EXISTS property_cell (
		entity_id         VARCHAR(128) NOT NULL,
		prop              VARCHAR(128) NOT NULL,
		value             JSONB,
		carrier           VARCHAR(16) NOT NULL DEFAULT 'inline',
		first_written_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		last_refreshed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		revision          INT NOT NULL DEFAULT 1,
		provenance_id     BIGINT,
		lifecycle_state   VARCHAR(32) DEFAULT 'unverified',
		PRIMARY KEY (entity_id, prop)
	)`,

	`CREATE TABLE IF NOT EXISTS property_observation (
		id          BIGSERIAL PRIMARY KEY,
		entity_id   VARCHAR(128) NOT NULL,
		prop        VARCHAR(128) NOT NULL,
		value       JSONB NOT NULL,
		source_id   VARCHAR(64),
		observed_at TIMESTAMPTZ NOT NULL,
		trust_score DOUBLE PRECISION,
		created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_property_observation_series ON property_observation (entity_id, prop, observed_at)`,

	`CREATE TABLE IF NOT EXISTS provenance_mutation (
		id             BIGSERIAL PRIMARY KEY,
		provenance_id  BIGINT NOT NULL,
		mutation_type  VARCHAR(32) NOT NULL,
		actor          VARCHAR(128) NOT NULL,
		previous_value JSONB,
		new_value      JSONB,
		reason         TEXT,
		evidence       TEXT,
		mutated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_provenance_mutation_prov ON provenance_mutation (provenance_id)`,

	`CREATE TABLE IF NOT EXISTS entity_relation (
		relation_id     VARCHAR(128) PRIMARY KEY,
		tenant_id       VARCHAR(64) NOT NULL DEFAULT '',
		from_entity_id  VARCHAR(128) NOT NULL,
		relation_type   VARCHAR(64) NOT NULL,
		to_entity_id    VARCHAR(128) NOT NULL,
		properties      JSONB,
		confidence      DOUBLE PRECISION NOT NULL DEFAULT 1.0,
		run_id          VARCHAR(64),
		review_state    VARCHAR(32),
		reviewed_at     TIMESTAMPTZ,
		lifecycle_state VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (lifecycle_state IN ('experimental','active','deprecated')),
		schema_version  VARCHAR(32) NOT NULL DEFAULT '1.0',
		provenance_refs JSONB,
		effective_from  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		effective_to    TIMESTAMPTZ,
		created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_from ON entity_relation (from_entity_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_to ON entity_relation (to_entity_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_tenant_type ON entity_relation (tenant_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_run ON entity_relation (run_id)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_review ON entity_relation (review_state, created_at)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_relation_effective ON entity_relation (from_entity_id, relation_type, to_entity_id, effective_from)`,

	`CREATE TABLE IF NOT EXISTS business_event (
		id               BIGSERIAL PRIMARY KEY,
		event_type       VARCHAR(64) NOT NULL,
		occurred_at      TIMESTAMPTZ NOT NULL,
		detected_at      TIMESTAMPTZ NOT NULL,
		source_mode      VARCHAR(32),
		confidence       DOUBLE PRECISION,
		properties       JSONB NOT NULL,
		related_entities JSONB NOT NULL,
		provenance_id    BIGINT,
		created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_business_event_type_time ON business_event (event_type, occurred_at)`,

	`CREATE TABLE IF NOT EXISTS hypothesis (
		id         VARCHAR(64) PRIMARY KEY,
		statement  TEXT NOT NULL,
		status     VARCHAR(32) DEFAULT 'draft',
		based_on   JSONB,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS hypothesis_verification (
		id            BIGSERIAL PRIMARY KEY,
		hypothesis_id VARCHAR(64) NOT NULL,
		method        VARCHAR(32) NOT NULL,
		action_id     VARCHAR(64),
		expected      TEXT,
		actual        TEXT,
		result        VARCHAR(32),
		evidence_id   VARCHAR(64),
		verified_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS model_version (
		id                  VARCHAR(64) PRIMARY KEY,
		name                VARCHAR(128) NOT NULL,
		alias               VARCHAR(128),
		provider            VARCHAR(64) NOT NULL,
		model_type          VARCHAR(32) NOT NULL,
		version             VARCHAR(32),
		artifact_uri        VARCHAR(512),
		external_platform   VARCHAR(128),
		capability_profiles JSONB,
		evaluation_evidence JSONB,
		status              VARCHAR(32) DEFAULT 'candidate',
		schema_version      VARCHAR(32) NOT NULL,
		created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS qa_entity_index (
		trace_id    VARCHAR(64) NOT NULL,
		tenant_id   VARCHAR(64) NOT NULL,
		entity_type VARCHAR(128) NOT NULL,
		entity_id   VARCHAR(128) NOT NULL,
		intent      VARCHAR(64),
		user_id     VARCHAR(64),
		occurred_at TIMESTAMPTZ NOT NULL,
		PRIMARY KEY (entity_type, entity_id, trace_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_qa_entity_index_trace ON qa_entity_index (trace_id)`,
	`CREATE INDEX IF NOT EXISTS idx_qa_entity_index_tenant_time ON qa_entity_index (tenant_id, occurred_at)`,

	// ── 数据供给与术语表 ────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS data_source (
		id            VARCHAR(64) PRIMARY KEY,
		name          VARCHAR(128) NOT NULL,
		category      VARCHAR(16) NOT NULL,
		type          VARCHAR(32) NOT NULL,
		level         VARCHAR(16) NOT NULL DEFAULT 'read',
		status        VARCHAR(16) NOT NULL DEFAULT 'pending',
		connection    JSONB,
		connector_ref VARCHAR(128),
		directory     JSONB,
		created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS data_source_object (
		id              BIGSERIAL PRIMARY KEY,
		source_id       VARCHAR(64) NOT NULL,
		name            VARCHAR(256) NOT NULL,
		label           VARCHAR(256),
		extract_path    VARCHAR(256),
		schema_format   VARCHAR(32),
		consumer_groups JSONB
	)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_object_source ON data_source_object (source_id)`,

	`CREATE TABLE IF NOT EXISTS data_source_field (
		id        BIGSERIAL PRIMARY KEY,
		object_id BIGINT NOT NULL,
		source_id VARCHAR(64) NOT NULL,
		name      VARCHAR(128) NOT NULL,
		type      VARCHAR(64) NOT NULL,
		mapped_to VARCHAR(256)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_field_object ON data_source_field (object_id)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_field_source ON data_source_field (source_id)`,

	`CREATE TABLE IF NOT EXISTS data_source_permission (
		id         BIGSERIAL PRIMARY KEY,
		source_id  VARCHAR(64) NOT NULL,
		role       VARCHAR(128) NOT NULL,
		level      VARCHAR(64) NOT NULL,
		granted_by VARCHAR(128),
		expires    VARCHAR(64)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_data_source_permission_source ON data_source_permission (source_id)`,

	`CREATE TABLE IF NOT EXISTS glossary_term (
		id         VARCHAR(64) PRIMARY KEY,
		tenant_id  VARCHAR(64) NOT NULL DEFAULT 'default',
		term       VARCHAR(256) NOT NULL,
		definition TEXT,
		tags       JSONB,
		status     VARCHAR(32) NOT NULL DEFAULT 'draft',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_glossary_term_tenant_status ON glossary_term (tenant_id, status)`,

	`CREATE TABLE IF NOT EXISTS business_domain (
		id              VARCHAR(64) PRIMARY KEY,
		tenant_id       VARCHAR(64) NOT NULL DEFAULT 'default',
		name            VARCHAR(256) NOT NULL,
		description     TEXT,
		entity_type_ids JSONB,
		created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_business_domain_tenant ON business_domain (tenant_id)`,

	`CREATE TABLE IF NOT EXISTS entity_state_history (
		id          BIGSERIAL PRIMARY KEY,
		entity_id   VARCHAR(128) NOT NULL,
		entity_type VARCHAR(64) NOT NULL,
		from_state  VARCHAR(32) NOT NULL,
		to_state    VARCHAR(32) NOT NULL,
		changed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		changed_by  VARCHAR(64) NOT NULL DEFAULT ''
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_state_history_entity ON entity_state_history (entity_id, changed_at)`,

	`CREATE TABLE IF NOT EXISTS rule_trace (
		trace_id          VARCHAR(64) PRIMARY KEY,
		rule_id           VARCHAR(128) NOT NULL,
		rule_name         VARCHAR(255) NOT NULL DEFAULT '',
		capability_id     VARCHAR(128) NOT NULL,
		capability_run_id VARCHAR(64) NOT NULL,
		matched           BOOLEAN NOT NULL DEFAULT FALSE,
		status            VARCHAR(32) NOT NULL,
		resolution_kind   VARCHAR(32) NOT NULL DEFAULT '',
		reason            TEXT,
		"reads"           JSONB,
		read_values       JSONB,
		written_values    JSONB,
		action_ref        VARCHAR(128) NOT NULL DEFAULT '',
		evidence_refs     JSONB,
		priority          INT NOT NULL DEFAULT 0,
		strength          VARCHAR(16) NOT NULL DEFAULT '',
		confidence        DOUBLE PRECISION NOT NULL DEFAULT 0,
		overridden_by     VARCHAR(128) NOT NULL DEFAULT '',
		review_flags      JSONB,
		occurred_at       VARCHAR(40) NOT NULL,
		created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_rule_trace_run ON rule_trace (capability_run_id, occurred_at)`,

	`CREATE TABLE IF NOT EXISTS action_log (
		log_id            VARCHAR(64) PRIMARY KEY,
		action_id         VARCHAR(128) NOT NULL,
		action_name       VARCHAR(255) NOT NULL DEFAULT '',
		capability_id     VARCHAR(128) NOT NULL,
		capability_run_id VARCHAR(64) NOT NULL,
		triggered_by_rule VARCHAR(128) NOT NULL DEFAULT '',
		status            VARCHAR(32) NOT NULL,
		verdict           VARCHAR(32) NOT NULL DEFAULT '',
		reason            TEXT,
		approver          VARCHAR(64) NOT NULL DEFAULT '',
		effects_intent    JSONB,
		evidence_refs     JSONB,
		occurred_at       VARCHAR(40) NOT NULL,
		created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_action_log_run ON action_log (capability_run_id, occurred_at)`,

	`CREATE TABLE IF NOT EXISTS capability_run (
		id               VARCHAR(64) PRIMARY KEY,
		capability_id    VARCHAR(128) NOT NULL,
		trigger_event_id VARCHAR(64) NOT NULL DEFAULT '',
		primary_entity   VARCHAR(255) NOT NULL DEFAULT '',
		status           VARCHAR(32) NOT NULL,
		context_snapshot JSONB,
		evidence_refs    JSONB,
		created_at       VARCHAR(40) NOT NULL,
		completed_at     VARCHAR(40) NOT NULL DEFAULT ''
	)`,
	`CREATE INDEX IF NOT EXISTS idx_capability_run_status ON capability_run (status)`,

	// ── Workspace 层 ────────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS workspace (
		id          VARCHAR(64) PRIMARY KEY,
		name        VARCHAR(200) NOT NULL,
		description TEXT,
		status      VARCHAR(20) NOT NULL DEFAULT 'active',
		created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS workspace_source_ref (
		workspace_id VARCHAR(64) NOT NULL,
		source_id    VARCHAR(64) NOT NULL,
		added_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (workspace_id, source_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_source_ref_ws ON workspace_source_ref (workspace_id)`,

	`CREATE TABLE IF NOT EXISTS workspace_cognition (
		id           BIGSERIAL PRIMARY KEY,
		workspace_id VARCHAR(64) NOT NULL,
		target_kind  VARCHAR(20) NOT NULL,
		target_id    VARCHAR(200) NOT NULL,
		"key"        VARCHAR(50) NOT NULL,
		value        TEXT NOT NULL,
		updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE (workspace_id, target_kind, target_id, "key")
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_cognition_ws ON workspace_cognition (workspace_id)`,
	`CREATE INDEX IF NOT EXISTS idx_ws_cognition_target ON workspace_cognition (target_kind, target_id)`,

	// ── EvidenceNode (Deprecated compatibility tables) ─────────────────────
	`CREATE TABLE IF NOT EXISTS evidence_node_def (
		id             VARCHAR(64) PRIMARY KEY,
		name           VARCHAR(128) NOT NULL,
		alias          VARCHAR(128),
		description    TEXT,
		content_type   VARCHAR(32) NOT NULL DEFAULT 'text',
		schema_version VARCHAR(32) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS evidence_node (
		id             VARCHAR(64) PRIMARY KEY,
		def_id         VARCHAR(64) NOT NULL REFERENCES evidence_node_def(id),
		source_uri     TEXT NOT NULL,
		chunk_index    INT,
		content_hash   VARCHAR(64),
		schema_version VARCHAR(32) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_evidence_node_def ON evidence_node (def_id)`,
	`CREATE INDEX IF NOT EXISTS idx_evidence_node_source ON evidence_node (source_uri)`,

	`CREATE TABLE IF NOT EXISTS entity_evidence_ref (
		id               VARCHAR(64) PRIMARY KEY,
		entity_type      VARCHAR(64) NOT NULL,
		entity_id        VARCHAR(128) NOT NULL,
		property_key     VARCHAR(64),
		evidence_node_id VARCHAR(64) NOT NULL REFERENCES evidence_node(id),
		confidence       DOUBLE PRECISION DEFAULT 1.0,
		created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_entity_evidence_ref_entity ON entity_evidence_ref (entity_type, entity_id)`,

	// ── 作业运营对象独立命名空间（Operational Namespace，与客户商业图谱物理分仓）──
	`CREATE TABLE IF NOT EXISTS op_dd_case (
		id                     VARCHAR(128) NOT NULL,
		tenant_id              VARCHAR(64) NOT NULL,
		branch_org_id          VARCHAR(64) NOT NULL DEFAULT '',
		subject_entity_id      VARCHAR(128) NOT NULL,
		title                  TEXT NOT NULL DEFAULT '',
		owner_actor_id         VARCHAR(128) NOT NULL,
		reviewer_actor_id      VARCHAR(128) NOT NULL DEFAULT '',
		reviewer_assigned_by   VARCHAR(128) NOT NULL DEFAULT '',
		status                 VARCHAR(32) NOT NULL CHECK (status IN ('Draft','InReview','Mitigating','ReadyToSeal','Sealed')),
		sealed_snapshot_digest VARCHAR(128) NOT NULL DEFAULT '',
		sealed_model_version   VARCHAR(64) NOT NULL DEFAULT '',
		sealed_at              TIMESTAMPTZ,
		created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (tenant_id, id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_op_dd_case_tenant_branch ON op_dd_case (tenant_id, branch_org_id, status)`,
	`CREATE INDEX IF NOT EXISTS idx_op_dd_case_subject ON op_dd_case (tenant_id, subject_entity_id)`,
	`CREATE TABLE IF NOT EXISTS op_state_event (
		tenant_id VARCHAR(64) NOT NULL,
		case_id VARCHAR(128) NOT NULL,
		branch_org_id VARCHAR(64) NOT NULL,
		dimension TEXT NOT NULL DEFAULT 'status' CHECK (dimension='status'),
		revision BIGINT NOT NULL CHECK (revision > 0),
		prev_state_rev BIGINT NOT NULL CHECK (prev_state_rev >= 0 AND prev_state_rev < revision),
		from_status TEXT NOT NULL,
		to_status TEXT NOT NULL CHECK (to_status <> from_status),
		actor_id VARCHAR(128) NOT NULL CHECK (actor_id <> ''),
		operation TEXT NOT NULL CHECK (operation IN ('create','advance','seal')),
		raw_at TIMESTAMPTZ NOT NULL,
		effective_at TIMESTAMPTZ NOT NULL CHECK (effective_at >= raw_at),
		time_quality TEXT NOT NULL CHECK (time_quality IN ('exact','adjusted','unreliable')),
		command_id TEXT NOT NULL,
		request_digest BYTEA NOT NULL,
		response_digest BYTEA NOT NULL,
		sealed_snapshot_digest TEXT NOT NULL,
		sealed_model_version TEXT NOT NULL,
		reviewer_actor_id VARCHAR(128) NOT NULL,
		reviewer_assigned_by VARCHAR(128) NOT NULL,
		PRIMARY KEY (tenant_id, case_id, revision),
		UNIQUE (tenant_id, command_id),
		FOREIGN KEY (tenant_id, case_id) REFERENCES op_dd_case(tenant_id, id)
	)`,

	`CREATE TABLE IF NOT EXISTS op_document_artifact (
		id                      VARCHAR(128) NOT NULL,
		tenant_id               VARCHAR(64) NOT NULL,
		case_id                 VARCHAR(128) NOT NULL,
		material_code           VARCHAR(32) NOT NULL,
		content_hash            VARCHAR(128) NOT NULL,
		storage_uri             TEXT NOT NULL,
		collected_at            TIMESTAMPTZ NOT NULL,
		expires_at              TIMESTAMPTZ,
		status                  VARCHAR(32) NOT NULL CHECK (status IN ('Uploaded','Parsed','Valid','Expired','Superseded')),
		metadata_json           JSONB,
		reuse_authorized_cases  JSONB,
		created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (tenant_id, id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_op_artifact_case ON op_document_artifact (tenant_id, case_id, material_code)`,
	`CREATE INDEX IF NOT EXISTS idx_op_artifact_hash ON op_document_artifact (tenant_id, content_hash)`,
	`CREATE INDEX IF NOT EXISTS idx_op_artifact_source ON op_document_artifact (storage_uri)`,

	`CREATE TABLE IF NOT EXISTS op_issue_alert (
		id                VARCHAR(128) NOT NULL,
		tenant_id         VARCHAR(64) NOT NULL,
		case_id           VARCHAR(128) NOT NULL,
		gap_kind          VARCHAR(32) NOT NULL CHECK (gap_kind IN ('DataGap','ConflictGap','RiskAlert','DecisionGap')),
		severity          VARCHAR(32) NOT NULL DEFAULT 'medium',
		blocking          BOOLEAN NOT NULL DEFAULT TRUE,
		rule_id           VARCHAR(128) NOT NULL DEFAULT '',
		subject_entity_id VARCHAR(128) NOT NULL DEFAULT '',
		description       TEXT NOT NULL,
		status            VARCHAR(32) NOT NULL CHECK (status IN ('Open','Investigating','Resolved','Waived')),
		mitigation_json   JSONB,
		resolved_by_kind  VARCHAR(32) NOT NULL DEFAULT '',
		resolved_by_actor VARCHAR(128) NOT NULL DEFAULT '',
		waiver_reason     TEXT NOT NULL DEFAULT '',
		waived_by_actor   VARCHAR(128) NOT NULL DEFAULT '',
		waived_by_role    VARCHAR(128) NOT NULL DEFAULT '',
		created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		resolved_at       TIMESTAMPTZ,
		PRIMARY KEY (tenant_id, id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_op_issue_case_status ON op_issue_alert (tenant_id, case_id, status)`,
	`CREATE INDEX IF NOT EXISTS idx_op_issue_rule ON op_issue_alert (tenant_id, rule_id, status)`,

	`CREATE TABLE IF NOT EXISTS op_change_proposal (
		id                  VARCHAR(128) NOT NULL,
		tenant_id           VARCHAR(64) NOT NULL,
		case_id             VARCHAR(128) NOT NULL,
		target_kind         VARCHAR(16) NOT NULL CHECK (target_kind IN ('entity','relation')),
		target_type         VARCHAR(64) NOT NULL,
		target_entity_id    VARCHAR(128) NOT NULL DEFAULT '',
		identity_fields     JSONB,
		relation_from_id    VARCHAR(128) NOT NULL DEFAULT '',
		relation_to_id      VARCHAR(128) NOT NULL DEFAULT '',
		patch_props         JSONB NOT NULL,
		source_anchors      JSONB,
		artifact_ids        JSONB,
		blocking            BOOLEAN NOT NULL DEFAULT TRUE,
		proposed_by_kind    VARCHAR(32) NOT NULL,
		proposed_by_id      VARCHAR(128) NOT NULL,
		status              VARCHAR(32) NOT NULL CHECK (status IN ('Pending','Applying','Accepted','Rejected','Superseded')),
		adjudicated_by_kind VARCHAR(32) NOT NULL DEFAULT '',
		adjudicated_by_id   VARCHAR(128) NOT NULL DEFAULT '',
		adjudication_note   TEXT NOT NULL DEFAULT '',
		applied_object_id   VARCHAR(128) NOT NULL DEFAULT '',
		applied_version     BIGINT NOT NULL DEFAULT 0,
		created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		adjudicated_at      TIMESTAMPTZ,
		PRIMARY KEY (tenant_id, id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_op_proposal_case_status ON op_change_proposal (tenant_id, case_id, status)`,
}
