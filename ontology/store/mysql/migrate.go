package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Migrate 创建所有物理表（幂等）
func Migrate(ctx context.Context, db *sql.DB) error {
	for _, ddl := range dropMigrations {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("migrate drop: %w", err)
		}
	}
	for _, ddl := range migrations {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	for _, alter := range alterMigrations {
		if _, err := db.ExecContext(ctx, alter); err != nil {
			// 已应用过的 ALTER 视为幂等：1060 重复列 / 1061 重复索引。
			if !isAlreadyAppliedErr(err) {
				return fmt.Errorf("migrate alter: %w", err)
			}
		}
	}
	// quality_state → lifecycle_state 收敛：旧库可能停在 quality_state 列或旧值域，
	// 此处补列 / 改值域 / 搬数据 / 删旧列，可重入。
	if err := reconcileLifecycleState(ctx, db); err != nil {
		return fmt.Errorf("migrate reconcile lifecycle_state: %w", err)
	}
	if err := reconcileRenameBindingToMapping(ctx, db); err != nil {
		return fmt.Errorf("migrate reconcile rename binding→mapping: %w", err)
	}
	if err := reconcileDropProviderType(ctx, db); err != nil {
		return fmt.Errorf("migrate reconcile drop provider_type: %w", err)
	}
	return nil
}

// dropMigrations 元模型不兼容变更的删重建（P15：不做在线迁移矩阵）。
// supply 轴取代 semantic_kind、rule_def 改名 logic_def，旧表结构不兼容，建表前先删。
var dropMigrations = []string{
	`DROP TABLE IF EXISTS property_def`,
	`DROP TABLE IF EXISTS rule_def`,
}

func isAlreadyAppliedErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	// 1060: Duplicate column；1061: Duplicate key name（重复索引）。
	return strings.Contains(msg, "Error 1060") || strings.Contains(msg, "Duplicate column") ||
		strings.Contains(msg, "Error 1061") || strings.Contains(msg, "Duplicate key name")
}

// lifecycleEnumDDL 生命周期三态值域；entity 默认 active，relation 默认 active。
const lifecycleEnumDDL = `ENUM('experimental','active','deprecated') NOT NULL DEFAULT 'active'`

// columnExists 用 information_schema 探测列是否存在（连接默认 schema）。
func columnExists(ctx context.Context, db *sql.DB, table, column string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns
		 WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?`,
		table, column).Scan(&n)
	return n > 0, err
}

// tableExists 用 information_schema 探测表是否存在。
func tableExists(ctx context.Context, db *sql.DB, table string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables
		 WHERE table_schema = DATABASE() AND table_name = ?`,
		table).Scan(&n)
	return n > 0, err
}

// columnType 返回列的 COLUMN_TYPE（如 enum('experimental',...)），列不存在时返回空串。
func columnType(ctx context.Context, db *sql.DB, table, column string) (string, error) {
	var t sql.NullString
	err := db.QueryRowContext(ctx,
		`SELECT COLUMN_TYPE FROM information_schema.columns
		 WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?`,
		table, column).Scan(&t)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return t.String, err
}

// reconcileLifecycleState 把 entity / entity_relation 的状态列统一到 lifecycle_state
// （值域 experimental/active/deprecated）。处理三种旧库形态，全程可重入：
//  1. 只有 quality_state 列            → 补 lifecycle_state，搬数据，删 quality_state
//  2. lifecycle_state 列存在但值域是质量四态 → 改值域并按质量态搬到生命周期态
//  3. 已是目标形态                      → 无操作
//
// reconcileRenameBindingToMapping 重命名旧表 source_binding_def → source_mapping_def（可重入）。
// 同时把 ontology_change.change_type 的旧值迁移到新命名。
func reconcileRenameBindingToMapping(ctx context.Context, db *sql.DB) error {
	has, err := tableExists(ctx, db, "source_binding_def")
	if err != nil {
		return err
	}
	if !has {
		return nil
	}
	if _, err := db.ExecContext(ctx, "RENAME TABLE source_binding_def TO source_mapping_def"); err != nil {
		return fmt.Errorf("rename source_binding_def: %w", err)
	}
	for _, pair := range [][2]string{
		{"binding_create", "mapping_create"},
		{"binding_update", "mapping_update"},
		{"binding_delete", "mapping_delete"},
	} {
		db.ExecContext(ctx, "UPDATE ontology_change SET change_type=? WHERE change_type=?", pair[1], pair[0])
	}
	hasCol, _ := columnExists(ctx, db, "source_mapping_def", "binding_key")
	if hasCol {
		db.ExecContext(ctx, "ALTER TABLE source_mapping_def CHANGE COLUMN binding_key mapping_key VARCHAR(64) NOT NULL")
	}
	return nil
}

// reconcileDropProviderType 删除已废弃的 source_mapping_def.provider_type 列（可重入）。
// 该字段语义并入属性级 supply.kind；历史库自动清理。
func reconcileDropProviderType(ctx context.Context, db *sql.DB) error {
	has, err := columnExists(ctx, db, "source_mapping_def", "provider_type")
	if err != nil {
		return err
	}
	if !has {
		return nil
	}
	if _, err := db.ExecContext(ctx, "ALTER TABLE source_mapping_def DROP COLUMN provider_type"); err != nil {
		return fmt.Errorf("drop provider_type: %w", err)
	}
	return nil
}

func reconcileLifecycleState(ctx context.Context, db *sql.DB) error {
	for _, table := range []string{"entity", "entity_relation"} {
		if err := reconcileTableLifecycle(ctx, db, table); err != nil {
			return fmt.Errorf("%s: %w", table, err)
		}
	}
	return nil
}

func reconcileTableLifecycle(ctx context.Context, db *sql.DB, table string) error {
	hasLifecycle, err := columnExists(ctx, db, table, "lifecycle_state")
	if err != nil {
		return err
	}
	hasQuality, err := columnExists(ctx, db, table, "quality_state")
	if err != nil {
		return err
	}

	// 1) 缺 lifecycle_state 列：补列。
	if !hasLifecycle {
		if _, err := db.ExecContext(ctx,
			fmt.Sprintf("ALTER TABLE %s ADD COLUMN lifecycle_state %s", table, lifecycleEnumDDL)); err != nil {
			return fmt.Errorf("add lifecycle_state: %w", err)
		}
	} else {
		// 2) 列已存在但值域可能是旧的质量四态。直接 UPDATE 写新值会被旧 ENUM 截断，
		// 因此先放宽成 VARCHAR，再按质量态搬值，最后收窄回生命周期 ENUM。
		lt, err := columnType(ctx, db, table, "lifecycle_state")
		if err != nil {
			return err
		}
		if strings.Contains(lt, "unverified") { // 旧质量值域特征
			if _, err := db.ExecContext(ctx,
				fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN lifecycle_state VARCHAR(32)", table)); err != nil {
				return fmt.Errorf("widen lifecycle_state: %w", err)
			}
			if err := migrateLifecycleValues(ctx, db, table, "lifecycle_state"); err != nil {
				return err
			}
			if _, err := db.ExecContext(ctx,
				fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN lifecycle_state %s", table, lifecycleEnumDDL)); err != nil {
				return fmt.Errorf("modify lifecycle_state enum: %w", err)
			}
		}
	}

	// 3) 残留 quality_state：把其值映射进 lifecycle_state 后删除该列。
	if hasQuality {
		if err := migrateLifecycleValues(ctx, db, table, "quality_state"); err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx,
			fmt.Sprintf("ALTER TABLE %s DROP COLUMN quality_state", table)); err != nil {
			return fmt.Errorf("drop quality_state: %w", err)
		}
	}
	return nil
}

// migrateLifecycleValues 按质量态语义把 srcCol 的值搬进 lifecycle_state：
// verified/active→active，rejected/deprecated→deprecated，其余(unverified/conflict/空)→experimental。
// srcCol 与 lifecycle_state 同列时为「就地改值域前的值搬迁」。
func migrateLifecycleValues(ctx context.Context, db *sql.DB, table, srcCol string) error {
	stmt := fmt.Sprintf(`UPDATE %s SET lifecycle_state = CASE %s
		WHEN 'verified' THEN 'active'
		WHEN 'active' THEN 'active'
		WHEN 'approved' THEN 'active'
		WHEN 'rejected' THEN 'deprecated'
		WHEN 'deprecated' THEN 'deprecated'
		ELSE 'experimental' END`, table, srcCol)
	_, err := db.ExecContext(ctx, stmt)
	return err
}

// alterMigrations 已建表的列演进（每条单独 ALTER，命中 Duplicate column 视为幂等）
var alterMigrations = []string{
	`ALTER TABLE fact_assertion ADD COLUMN graph_ref VARCHAR(255) NOT NULL DEFAULT 'default' AFTER tenant_id`,
	`ALTER TABLE fact_assertion ADD COLUMN layer VARCHAR(16) NOT NULL DEFAULT 'abox' AFTER graph_ref`,
	`ALTER TABLE fact_assertion ADD COLUMN value_kind VARCHAR(16) NOT NULL DEFAULT 'literal' AFTER value_json`,
	`ALTER TABLE model_pack ADD COLUMN content_hash VARCHAR(64) NOT NULL DEFAULT ''`,
	`ALTER TABLE model_pack ADD COLUMN model_pack_type VARCHAR(32) NOT NULL DEFAULT 'l1_solution_package'`,
	`ALTER TABLE model_pack ADD COLUMN cognitive_domains JSON`,
	`ALTER TABLE model_pack ADD COLUMN entity_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN relation_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN rule_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE model_pack ADD COLUMN action_count INT NOT NULL DEFAULT 0`,
	`ALTER TABLE entity_type_def ADD COLUMN nl_definition TEXT`,
	`ALTER TABLE entity_type_def ADD COLUMN alias VARCHAR(128)`,
	`ALTER TABLE entity_type_def ADD COLUMN object_views JSON`,
	`ALTER TABLE entity_type_def ADD COLUMN projections JSON`,
	`ALTER TABLE entity_type_def ADD COLUMN property_groups JSON`,
	`ALTER TABLE property_def ADD COLUMN display_label VARCHAR(128)`,
	`ALTER TABLE property_def ADD COLUMN modality VARCHAR(32) NOT NULL DEFAULT 'structured'`,
	`ALTER TABLE property_def ADD COLUMN cardinality VARCHAR(16) NOT NULL DEFAULT 'optional'`,
	`ALTER TABLE property_def ADD COLUMN temporality JSON`,
	`ALTER TABLE property_def ADD COLUMN binding_ref VARCHAR(128)`,
	`ALTER TABLE property_def ADD COLUMN projections JSON`,
	`ALTER TABLE property_def ADD COLUMN struct_ref VARCHAR(128)`,
	`ALTER TABLE property_def ADD COLUMN truth_policy JSON`,
	`ALTER TABLE relation_type_def ADD COLUMN description TEXT`,
	`ALTER TABLE relation_type_def ADD COLUMN direction VARCHAR(16) DEFAULT 'outgoing'`,
	`ALTER TABLE relation_type_def ADD COLUMN projections JSON`,
	`ALTER TABLE relation_type_def ADD COLUMN link_kind VARCHAR(32) NOT NULL DEFAULT 'domain_fact'`,
	`ALTER TABLE relation_type_def ADD COLUMN source_types JSON`,
	`ALTER TABLE relation_type_def ADD COLUMN target_types JSON`,
	`ALTER TABLE relation_type_def ADD COLUMN identity_props JSON`,
	`ALTER TABLE relation_type_def ADD COLUMN truth_policy JSON`,
	`ALTER TABLE relation_type_def ADD COLUMN derivation JSON`,
	`ALTER TABLE source_mapping_def ADD COLUMN field_proofs JSON`,
	`ALTER TABLE interface_property ADD COLUMN struct_ref VARCHAR(128)`,
	`ALTER TABLE entity_relation ADD COLUMN relation_id VARCHAR(128)`,
	`ALTER TABLE entity_relation ADD COLUMN tenant_id VARCHAR(64) NOT NULL DEFAULT ''`,
	// lifecycle_state 列由 reconcileLifecycleState 统一管理（值域 experimental/active/deprecated），
	// 不在此处 ADD，避免建成旧的质量四态值域再回纠。
	`ALTER TABLE entity_relation ADD COLUMN schema_version VARCHAR(20) NOT NULL DEFAULT '1.0'`,
	`ALTER TABLE entity_relation ADD COLUMN provenance_refs JSON`,
	`ALTER TABLE entity_relation ADD COLUMN updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP`,
	`ALTER TABLE entity ADD COLUMN schema_release_ref VARCHAR(256)`,
	`ALTER TABLE entity ADD COLUMN inline_values JSON`,
	`ALTER TABLE entity ADD COLUMN feature_refs JSON`,
	// T-005-B: E-03 补充 label 字段
	`ALTER TABLE data_source_object ADD COLUMN label VARCHAR(256) AFTER name`,
	// entity_relation 演进：去掉 discovery_mode/updated_at，加 run_id/review_state/reviewed_at
	`ALTER TABLE entity_relation ADD COLUMN run_id VARCHAR(64)`,
	`ALTER TABLE entity_relation ADD COLUMN review_state ENUM('pending','approved','rejected')`,
	`ALTER TABLE entity_relation ADD COLUMN reviewed_at DATETIME`,
	`ALTER TABLE entity_relation ADD COLUMN effective_from DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP`,
	`ALTER TABLE entity_relation ADD COLUMN effective_to DATETIME`,
	`ALTER TABLE entity_relation ADD INDEX idx_run (run_id)`,
	`ALTER TABLE entity_relation ADD INDEX idx_review (review_state, created_at)`,
	`ALTER TABLE entity_relation ADD INDEX idx_effective (from_entity_id, relation_type, to_entity_id, effective_from)`,
	// logic_def 一等事理字段演进（旧库 logic_def 停在精简版，补齐 SyncModelToDB 写入所需列）
	`ALTER TABLE logic_def ADD COLUMN priority INT NOT NULL DEFAULT 0`,
	`ALTER TABLE logic_def ADD COLUMN strength VARCHAR(32) DEFAULT ''`,
	`ALTER TABLE logic_def ADD COLUMN scope_json JSON`,
	`ALTER TABLE logic_def ADD COLUMN reads_json JSON`,
	`ALTER TABLE logic_def ADD COLUMN writes_json JSON`,
	`ALTER TABLE logic_def ADD COLUMN condition_json JSON`,
	`ALTER TABLE logic_def ADD COLUMN evidence_json JSON`,
	`ALTER TABLE logic_def ADD COLUMN trace_json JSON`,
	`ALTER TABLE logic_def ADD COLUMN governs_json JSON`,
	`ALTER TABLE logic_def ADD COLUMN effective_from VARCHAR(64)`,
	`ALTER TABLE logic_def ADD COLUMN effective_until VARCHAR(64)`,
	`ALTER TABLE logic_def ADD COLUMN approver_role VARCHAR(128)`,
	// logic_type / trigger_on 旧库停在窄 ENUM；建表已放宽为 VARCHAR（trigger_on 承载触发事件/动作名，
	// logic_type 容纳 constraint 等新类），旧库 MODIFY 对齐。MODIFY 幂等。
	`ALTER TABLE logic_def MODIFY COLUMN logic_type VARCHAR(32) NOT NULL DEFAULT 'validation'`,
	`ALTER TABLE logic_def MODIFY COLUMN trigger_on VARCHAR(64) DEFAULT 'on_write'`,
}

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS fact_assertion (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		graph_ref VARCHAR(255) NOT NULL DEFAULT 'default',
		layer VARCHAR(16) NOT NULL DEFAULT 'abox',
		object_ref VARCHAR(255) NOT NULL,
		property_ref VARCHAR(255) NOT NULL,
		value_json JSON NOT NULL,
		value_kind VARCHAR(16) NOT NULL DEFAULT 'literal',
		valid_from DATETIME(6) NOT NULL,
		valid_to DATETIME(6) NULL,
		recorded_at DATETIME(6) NOT NULL,
		source_refs JSON NOT NULL,
		evidence_refs JSON NOT NULL,
		status VARCHAR(32) NOT NULL DEFAULT 'confirmed',
		supersedes_id VARCHAR(191),
		content_digest VARCHAR(255),
		INDEX idx_fact_lookup (tenant_id, graph_ref, layer, object_ref, property_ref, recorded_at),
		INDEX idx_fact_valid (tenant_id, graph_ref, layer, object_ref, property_ref, valid_from, valid_to)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS fact_change (
		id VARCHAR(191) PRIMARY KEY,
		fact_id VARCHAR(191) NOT NULL,
		previous_id VARCHAR(191),
		reason TEXT,
		actor VARCHAR(191) NOT NULL,
		recorded_at DATETIME(6) NOT NULL,
		evidence_refs JSON NOT NULL,
		INDEX idx_fact_change_fact (fact_id, recorded_at)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS fact_snapshot (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		scope_ref VARCHAR(255),
		source_watermark JSON NOT NULL,
		observed_at DATETIME(6) NULL,
		recorded_at DATETIME(6) NOT NULL,
		fact_digest VARCHAR(255),
		evidence_digest VARCHAR(255),
		INDEX idx_fact_snapshot_tenant_time (tenant_id, recorded_at)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS fact_source (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		kind VARCHAR(64) NOT NULL,
		uri TEXT NOT NULL,
		content_digest VARCHAR(255),
		collected_at DATETIME(6),
		authority_level VARCHAR(64),
		sensitivity VARCHAR(64),
		INDEX idx_fact_source_tenant (tenant_id, collected_at)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS fact_evidence (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		source_id VARCHAR(191) NOT NULL,
		locator TEXT,
		content_digest VARCHAR(255),
		extractor_version VARCHAR(191),
		model_id VARCHAR(191),
		prompt_hash VARCHAR(255),
		confidence DOUBLE,
		status VARCHAR(32) NOT NULL DEFAULT 'valid',
		INDEX idx_fact_evidence_source (tenant_id, source_id)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS fact_evidence_link (
		id VARCHAR(191) PRIMARY KEY,
		tenant_id VARCHAR(191) NOT NULL,
		fact_id VARCHAR(191) NOT NULL,
		evidence_id VARCHAR(191) NOT NULL,
		UNIQUE KEY uq_fact_evidence (tenant_id, fact_id, evidence_id),
		INDEX idx_fact_evidence_link_fact (tenant_id, fact_id),
		INDEX idx_fact_evidence_link_evidence (tenant_id, evidence_id)
	) ENGINE=InnoDB`,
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
		object_views    JSON,
		projections     JSON,
		property_groups JSON,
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
		struct_ref      VARCHAR(128),
		supply_kind     ENUM('declared','sourced','derived','relational','stateful','none') NOT NULL DEFAULT 'declared',
		supply_descriptor JSON,
		truth_policy    JSON,
		carrier         VARCHAR(16),
		shape           VARCHAR(16),
		modality        VARCHAR(32) NOT NULL DEFAULT 'structured',
		cardinality     VARCHAR(16) NOT NULL DEFAULT 'optional',
		temporality     JSON,
		binding_ref     VARCHAR(128),
		projections     JSON,
		required        BOOLEAN DEFAULT FALSE,
		description     TEXT,
		display_label   VARCHAR(128),
		storage         VARCHAR(32),
		validation      JSON,
		display         JSON,
		index_hint      ENUM('none','virtual_column','range','fulltext') DEFAULT 'none',
		embedding_vec   BLOB,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE idx_entity_prop (entity_type, name),
		INDEX idx_entity_type (entity_type),
		INDEX idx_supply (supply_kind)
	)`,
	`CREATE TABLE IF NOT EXISTS relation_type_def (
		type            VARCHAR(64) PRIMARY KEY,
		alias           VARCHAR(128),
		description     TEXT,
		link_kind       VARCHAR(32) NOT NULL DEFAULT 'domain_fact',
		source_entity   VARCHAR(64) NOT NULL,
		source_types    JSON,
		target_entity   VARCHAR(64) NOT NULL,
		target_types    JSON,
		cardinality     VARCHAR(32) NOT NULL,
		direction       VARCHAR(16) DEFAULT 'outgoing',
		identity_props  JSON,
		truth_policy    JSON,
		discovery_mode  VARCHAR(32) NOT NULL,
		discovery_rule  TEXT,
		derivation      JSON,
		confidence_threshold FLOAT,
		properties      JSON,
		sync_config     JSON,
		projections     JSON,
		embedding_vec   BLOB,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_source (source_entity),
		INDEX idx_target (target_entity)
	)`,
	`CREATE TABLE IF NOT EXISTS logic_def (
		id              VARCHAR(64) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		description     TEXT,
		intent          TEXT,
		logic_type      VARCHAR(32) NOT NULL DEFAULT 'validation',
		resolution_kind ENUM('reasoning','deterministic','hybrid','model','orchestrated') NOT NULL DEFAULT 'reasoning',
		supply_kind     ENUM('declared','expert','learned','sourced') NOT NULL DEFAULT 'declared',
		supply_descriptor JSON,
		expression      TEXT,
		model_ref       VARCHAR(64),
		workflow_ref    VARCHAR(64),
		applies_to      VARCHAR(64) NOT NULL,
		trigger_on      VARCHAR(64) DEFAULT 'on_write',
		on_conflict     VARCHAR(32),
		anomaly_config  JSON,
		priority        INT NOT NULL DEFAULT 0,
		strength        VARCHAR(32) DEFAULT '',
		scope_json      JSON,
		reads_json      JSON,
		writes_json     JSON,
		condition_json  JSON,
		evidence_json   JSON,
		trace_json      JSON,
		governs_json    JSON,
		effective_from  VARCHAR(64),
		effective_until VARCHAR(64),
		approver_role   VARCHAR(128),
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_applies (applies_to),
		INDEX idx_type (logic_type),
		INDEX idx_resolution (resolution_kind)
	)`,
	`CREATE TABLE IF NOT EXISTS source_mapping_def (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		entity_type     VARCHAR(64) NOT NULL,
		mapping_key     VARCHAR(64) NOT NULL,
		binds_entity    VARCHAR(64) NOT NULL,
		descriptor      JSON,
		field_map       JSON,
		field_proofs    JSON,
		identity_map    JSON,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE idx_entity_key (entity_type, mapping_key),
		INDEX idx_binds (binds_entity)
	)`,
	`CREATE TABLE IF NOT EXISTS struct_type_def (
		name            VARCHAR(128) PRIMARY KEY,
		alias           VARCHAR(128) NOT NULL,
		description     TEXT,
		fields          JSON NOT NULL,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS material_spec_def (
		code            VARCHAR(32) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		category        VARCHAR(64),
		max_age_days    INT NOT NULL DEFAULT 0,
		authority_level VARCHAR(32),
		description     TEXT,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS slot_profile_def (
		id                 VARCHAR(128) PRIMARY KEY,
		name               VARCHAR(128) NOT NULL,
		description        TEXT,
		target_kind        VARCHAR(32) NOT NULL,
		target_ref         VARCHAR(128) NOT NULL,
		relation_endpoint  VARCHAR(16),
		role_filter        TEXT,
		required_materials JSON,
		optional_materials JSON,
		logic_refs         JSON,
		schema_version     VARCHAR(20) NOT NULL,
		created_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS storage_binding_def (
		ref             VARCHAR(128) PRIMARY KEY,
		entity_type     VARCHAR(64) NOT NULL,
		feature         VARCHAR(128) NOT NULL,
		connector_ref   VARCHAR(256) NOT NULL,
		locator         JSON,
		freshness       VARCHAR(32),
		consistency     VARCHAR(16),
		capabilities    JSON,
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE idx_storage_binding_target (entity_type, feature),
		INDEX idx_storage_binding_connector (connector_ref)
	)`,
	// declared 自审批坍缩流的审计账（建模平台写回）：approved_by=applied_by=FDE，
	// 不走审批 gate 但留完整审计与版本痕迹。change_type 覆盖 mapping 写回的增改删。
	`CREATE TABLE IF NOT EXISTS ontology_change (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		change_type     ENUM('mapping_create','mapping_update','mapping_delete') NOT NULL,
		entity_type     VARCHAR(64) NOT NULL,
		target_key      VARCHAR(64) NOT NULL,
		supply          VARCHAR(16) NOT NULL DEFAULT 'declared',
		before_value    JSON,
		after_value     JSON,
		applied_by      VARCHAR(128) NOT NULL,
		approved_by     VARCHAR(128) NOT NULL,
		status          ENUM('applied') NOT NULL DEFAULT 'applied',
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_entity (entity_type),
		INDEX idx_type_time (change_type, created_at)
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
		struct_ref      VARCHAR(128),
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
		inline_values   JSON,
		feature_refs    JSON,
		schema_release_ref VARCHAR(256),
		content_hash    VARCHAR(64) NOT NULL DEFAULT '',
		seq             BIGINT NOT NULL DEFAULT 0,
		lifecycle_state   ENUM('experimental','active','deprecated') DEFAULT 'experimental',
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
		INDEX idx_type_quality (entity_type, lifecycle_state),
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
	// L1 — 属性 cell 主脊：一属性一行，自带独立刷新/首写时间。
	// value JSON 承载点值/指针/vector_ref/状态当前值；carrier 冗余自 PropertyDef 便于读路由。
	// 时序进 property_observation，关系进 entity_relation，大对象进 OBS/向量库，cell 只存指针。
	`CREATE TABLE IF NOT EXISTS property_cell (
		entity_id         VARCHAR(64) NOT NULL,
		prop              VARCHAR(128) NOT NULL,
		value             JSON,
		carrier           VARCHAR(16) NOT NULL DEFAULT 'inline',
		first_written_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		last_refreshed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		revision          INT NOT NULL DEFAULT 1,
		provenance_id     BIGINT,
		lifecycle_state     ENUM('unverified','verified','rejected','conflict') DEFAULT 'unverified',
		PRIMARY KEY (entity_id, prop),
		INDEX idx_refresh (last_refreshed_at),
		INDEX idx_quality (lifecycle_state)
	)`,
	// L1 — 时序观测：报价/库存等带历史的属性，按 (entity_id, prop, observed_at) 时间轴留 last-N。
	`CREATE TABLE IF NOT EXISTS property_observation (
		id          BIGINT PRIMARY KEY AUTO_INCREMENT,
		entity_id   VARCHAR(64) NOT NULL,
		prop        VARCHAR(128) NOT NULL,
		value       JSON NOT NULL,
		source_id   VARCHAR(64),
		observed_at DATETIME NOT NULL,
		trust_score FLOAT,
		created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_series (entity_id, prop, observed_at),
		INDEX idx_source (source_id)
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
		relation_id     VARCHAR(64) PRIMARY KEY,
		tenant_id       VARCHAR(64) NOT NULL DEFAULT '',
		from_entity_id  VARCHAR(64) NOT NULL,
		relation_type   VARCHAR(64) NOT NULL,
		to_entity_id    VARCHAR(64) NOT NULL,
		properties      JSON,
		confidence      FLOAT NOT NULL DEFAULT 1.0,
		run_id          VARCHAR(64),
		review_state    ENUM('pending','approved','rejected'),
		reviewed_at     DATETIME,
		lifecycle_state ENUM('experimental','active','deprecated') NOT NULL DEFAULT 'active',
		schema_version  VARCHAR(20) NOT NULL DEFAULT '1.0',
		provenance_refs JSON,
		effective_from  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		effective_to    DATETIME,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_from (from_entity_id, relation_type),
		INDEX idx_to (to_entity_id, relation_type),
		INDEX idx_tenant_type (tenant_id, relation_type),
		INDEX idx_run (run_id),
		INDEX idx_review (review_state, created_at),
		INDEX idx_effective (from_entity_id, relation_type, to_entity_id, effective_from),
		UNIQUE idx_unique_rel (from_entity_id, relation_type, to_entity_id, effective_from)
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
	// --- 数据供给注册表 ---
	`CREATE TABLE IF NOT EXISTS data_source (
		id              VARCHAR(64) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		category        ENUM('db','api','mq','file') NOT NULL,
		type            VARCHAR(32) NOT NULL,
		level           VARCHAR(16) NOT NULL DEFAULT 'read',
		status          ENUM('ok','err','pending') NOT NULL DEFAULT 'pending',
		connection      JSON,
		connector_ref   VARCHAR(128),
		directory       JSON,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_category (category),
		INDEX idx_status (status)
	)`,
	`CREATE TABLE IF NOT EXISTS data_source_object (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		source_id       VARCHAR(64) NOT NULL,
		name            VARCHAR(256) NOT NULL,
		extract_path    VARCHAR(256),
		schema_format   VARCHAR(32),
		consumer_groups JSON,
		INDEX idx_source (source_id)
	)`,
	`CREATE TABLE IF NOT EXISTS data_source_field (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		object_id       BIGINT NOT NULL,
		source_id       VARCHAR(64) NOT NULL,
		name            VARCHAR(128) NOT NULL,
		type            VARCHAR(64) NOT NULL,
		mapped_to       VARCHAR(256),
		INDEX idx_object (object_id),
		INDEX idx_source (source_id)
	)`,
	`CREATE TABLE IF NOT EXISTS data_source_permission (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		source_id       VARCHAR(64) NOT NULL,
		role            VARCHAR(128) NOT NULL,
		level           VARCHAR(64) NOT NULL,
		granted_by      VARCHAR(128),
		expires         VARCHAR(64),
		INDEX idx_source (source_id)
	)`,
	// --- 术语子页 ---
	`CREATE TABLE IF NOT EXISTS glossary_term (
		id              VARCHAR(64) PRIMARY KEY,
		tenant_id       VARCHAR(64) NOT NULL DEFAULT 'default',
		term            VARCHAR(256) NOT NULL,
		definition      TEXT,
		tags            JSON,
		status          ENUM('draft','active','disabled') NOT NULL DEFAULT 'draft',
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_tenant_status (tenant_id, status)
	)`,
	`CREATE TABLE IF NOT EXISTS business_domain (
		id              VARCHAR(64) PRIMARY KEY,
		tenant_id       VARCHAR(64) NOT NULL DEFAULT 'default',
		name            VARCHAR(256) NOT NULL,
		description     TEXT,
		entity_type_ids JSON,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_tenant (tenant_id)
	)`,
	// L1 — 业务状态迁移历史：仅记录 business_state 变化，不记录普通属性修改。
	`CREATE TABLE IF NOT EXISTS entity_state_history (
		id              BIGINT PRIMARY KEY AUTO_INCREMENT,
		entity_id       VARCHAR(64) NOT NULL,
		entity_type     VARCHAR(64) NOT NULL,
		from_state      VARCHAR(32) NOT NULL,
		to_state        VARCHAR(32) NOT NULL,
		changed_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		changed_by      VARCHAR(64) NOT NULL DEFAULT '',
		INDEX idx_entity_time (entity_id, changed_at)
	)`,
	// 运行时 — 能力执行规则留痕（T-020 Phase 2）。一次 CapabilityRun 对 rule_set 每条规则产一行。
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
		` + "`reads`" + `             JSON,
		read_values       JSON,
		written_values    JSON,
		action_ref        VARCHAR(128) NOT NULL DEFAULT '',
		evidence_refs      JSON,
		priority          INT NOT NULL DEFAULT 0,
		strength          VARCHAR(16) NOT NULL DEFAULT '',
		confidence        FLOAT NOT NULL DEFAULT 0,
		overridden_by     VARCHAR(128) NOT NULL DEFAULT '',
		review_flags       JSON,
		occurred_at       VARCHAR(40) NOT NULL,
		created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_run (capability_run_id, occurred_at)
	)`,
	// 运行时 — 能力执行动作留痕（T-020 Phase 2）。命中规则的 action_ref 经门禁裁决后产一行。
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
		effects_intent     JSON,
		evidence_refs      JSON,
		occurred_at       VARCHAR(40) NOT NULL,
		created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_run (capability_run_id, occurred_at)
	)`,
	// 运行时 — 能力运行实例（T-020 Phase 2）。一次能力激活产一行，状态机随执行推进。
	`CREATE TABLE IF NOT EXISTS capability_run (
		id               VARCHAR(64) PRIMARY KEY,
		capability_id    VARCHAR(128) NOT NULL,
		trigger_event_id VARCHAR(64) NOT NULL DEFAULT '',
		primary_entity   VARCHAR(255) NOT NULL DEFAULT '',
		status           VARCHAR(32) NOT NULL,
		context_snapshot JSON,
		evidence_refs     JSON,
		created_at       VARCHAR(40) NOT NULL,
		completed_at     VARCHAR(40) NOT NULL DEFAULT '',
		INDEX idx_status (status),
		INDEX idx_capability (capability_id, created_at)
	)`,

	// ── Workspace 层 ─────────────────────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS workspace (
		id          VARCHAR(64) PRIMARY KEY,
		name        VARCHAR(200) NOT NULL,
		description TEXT,
		status      VARCHAR(20) NOT NULL DEFAULT 'active',
		created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS workspace_source_ref (
		workspace_id VARCHAR(64) NOT NULL,
		source_id    VARCHAR(64) NOT NULL,
		added_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (workspace_id, source_id),
		INDEX idx_ws_source_ref_ws (workspace_id)
	)`,
	"CREATE TABLE IF NOT EXISTS workspace_cognition (" +
		"id           BIGINT PRIMARY KEY AUTO_INCREMENT," +
		"workspace_id VARCHAR(64) NOT NULL," +
		"target_kind  VARCHAR(20) NOT NULL," +
		"target_id    VARCHAR(200) NOT NULL," +
		"`key`        VARCHAR(50) NOT NULL," +
		"value        TEXT NOT NULL," +
		"updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP," +
		"UNIQUE KEY uq_ws_cognition (workspace_id, target_kind, target_id, `key`)," +
		"INDEX idx_ws_cognition_ws (workspace_id)," +
		"INDEX idx_ws_cognition_target (target_kind, target_id)" +
		")",

	// ── 证据节点（EvidenceNode）─────────────────────────────────────────
	`CREATE TABLE IF NOT EXISTS evidence_node_def (
		id              VARCHAR(64) PRIMARY KEY,
		name            VARCHAR(128) NOT NULL,
		alias           VARCHAR(128),
		description     TEXT,
		content_type    VARCHAR(32) NOT NULL DEFAULT 'text',
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_content_type (content_type)
	)`,
	`CREATE TABLE IF NOT EXISTS evidence_node (
		id              VARCHAR(64) PRIMARY KEY,
		def_id          VARCHAR(64) NOT NULL,
		source_uri      VARCHAR(512) NOT NULL,
		chunk_index     INT,
		content_hash    VARCHAR(64),
		schema_version  VARCHAR(20) NOT NULL,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_def (def_id),
		INDEX idx_source (source_uri(255)),
		CONSTRAINT fk_evidence_node_def FOREIGN KEY (def_id) REFERENCES evidence_node_def(id)
	)`,
	`CREATE TABLE IF NOT EXISTS entity_evidence_ref (
		id               VARCHAR(64) PRIMARY KEY,
		entity_type      VARCHAR(64) NOT NULL,
		entity_id        VARCHAR(64) NOT NULL,
		property_key     VARCHAR(64),
		evidence_node_id VARCHAR(64) NOT NULL,
		confidence       FLOAT DEFAULT 1.0,
		created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_entity (entity_type, entity_id),
		INDEX idx_evidence (evidence_node_id),
		CONSTRAINT fk_entity_evidence_node FOREIGN KEY (evidence_node_id) REFERENCES evidence_node(id)
	)`,
}
