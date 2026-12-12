package modelpack

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"dintal.io/ontology/store/sqlutil"
	"gopkg.in/yaml.v3"
)

// SeedFile 对应 ontology/seed/*.yaml — 包内自带的种子数据
type SeedFile struct {
	SeedEntities  []SeedEntity   `yaml:"seed_entities"`
	SeedRelations []SeedRelation `yaml:"seed_relations"`
}

type SeedEntity struct {
	ID                        string         `yaml:"id"`
	EntityType                string         `yaml:"entity_type"`
	EntityTypeContractVersion string         `yaml:"entity_type_contract_version"`
	LifecycleState            string         `yaml:"lifecycle_state"`
	Props                     map[string]any `yaml:"props"`
}

type SeedRelation struct {
	ID           string         `yaml:"id"`
	RelationType string         `yaml:"relation_type"`
	Source       string         `yaml:"source"`
	Target       string         `yaml:"target"`
	Props        map[string]any `yaml:"props,omitempty"`
}

// SeedReport 灌种子的结果
type SeedReport struct {
	PackName        string
	EntitiesLoaded  int
	RelationsLoaded int
	Files           []string
	DryRun          bool
}

// LoadSeedFiles 解析 manifest.seed_data 引用的 yaml 文件
func LoadSeedFiles(rootPath string, manifest *Manifest) ([]*SeedFile, []string, error) {
	var seeds []*SeedFile
	var files []string
	for _, rel := range manifest.SeedData {
		path := filepath.Join(rootPath, rel)
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, fmt.Errorf("read seed %s: %w", rel, err)
		}
		var sf SeedFile
		if err := yaml.Unmarshal(b, &sf); err != nil {
			return nil, nil, fmt.Errorf("parse seed %s: %w", rel, err)
		}
		seeds = append(seeds, &sf)
		files = append(files, rel)
	}
	return seeds, files, nil
}

// Seed 把 SeedFile 集合写入 entity / entity_relation 表
//
// 边界提示：这是 [事实入库] 模块的最小占位实现。正式版本中种子数据应该通过
// 候选事实 + TrustGate 流程入库，而不是直接写 L1。当前实现允许 model_pack 自带
// 的种子数据以 source_id="model_pack:{name}:{version}" 直接以 verified 状态入库，
// 用于解决方案首次安装时的引导数据。
func Seed(ctx context.Context, db *sql.DB, manifest *Manifest, seeds []*SeedFile, dryRun bool) (*SeedReport, error) {
	report := &SeedReport{
		PackName: manifest.Name,
		DryRun:   dryRun,
	}
	for _, sf := range seeds {
		report.EntitiesLoaded += len(sf.SeedEntities)
		report.RelationsLoaded += len(sf.SeedRelations)
	}
	if dryRun {
		return report, nil
	}

	d := sqlutil.DetectDialect(db)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	sourceID := fmt.Sprintf("model_pack:%s:%s", manifest.Name, manifest.Version)

	for _, sf := range seeds {
		for _, e := range sf.SeedEntities {
			if err := writeSeedEntity(ctx, tx, d, e, sourceID, manifest.Version); err != nil {
				return nil, fmt.Errorf("entity %s: %w", e.ID, err)
			}
		}
		for _, r := range sf.SeedRelations {
			if err := writeSeedRelation(ctx, tx, d, r, manifest.Version); err != nil {
				return nil, fmt.Errorf("relation %s: %w", r.ID, err)
			}
		}
	}

	return report, tx.Commit()
}

func writeSeedEntity(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, e SeedEntity, sourceID, version string) error {
	identity := extractIdentity(e.Props)
	identityJSON, _ := json.Marshal(identity)
	propsJSON, _ := json.Marshal(e.Props)
	contentHash := computeEntityHash(e.EntityType, e.Props)
	lifecycle := mapLifecycleState(e.LifecycleState)

	_, err := execDialect(ctx, tx, d,
		`INSERT INTO entity (id, entity_type, tenant_id, source_id, identity_fields, props,
		                     content_hash, lifecycle_state, sync_state, business_state, schema_version)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'synced', '', ?)
		 ON CONFLICT (id) DO UPDATE SET
		   props=EXCLUDED.props,
		   content_hash=EXCLUDED.content_hash,
		   lifecycle_state=EXCLUDED.lifecycle_state,
		   sync_state=EXCLUDED.sync_state,
		   schema_version=EXCLUDED.schema_version`,
		e.ID, e.EntityType, "default", sourceID, identityJSON, propsJSON,
		contentHash, lifecycle, version,
	)
	return err
}

func writeSeedRelation(ctx context.Context, tx *sql.Tx, d sqlutil.Dialect, r SeedRelation, version string) error {
	propsJSON, _ := json.Marshal(r.Props)
	_, err := execDialect(ctx, tx, d,
		`INSERT INTO entity_relation (relation_id, tenant_id, from_entity_id, relation_type, to_entity_id,
		                              properties, lifecycle_state, schema_version)
		 VALUES (?, 'default', ?, ?, ?, ?, 'active', ?)
		 ON CONFLICT (relation_id) DO UPDATE SET
		   properties=EXCLUDED.properties,
		   lifecycle_state=EXCLUDED.lifecycle_state,
		   schema_version=EXCLUDED.schema_version`,
		r.ID, r.Source, r.RelationType, r.Target, propsJSON, version,
	)
	return err
}

// extractIdentity 从 props 中挑出常见的身份字段
// 真实事实入库会按 EntityType.identity_fields 精确选取；这里是 seed 的最小实现，
// 选 code/id/name 中存在的字段做身份摘要，足以让查询用 identity_fields 显示。
func extractIdentity(props map[string]any) map[string]any {
	out := map[string]any{}
	for _, k := range []string{"code", "id", "name", "doc_no", "clause_id", "dept_code"} {
		if v, ok := props[k]; ok && v != nil {
			out[k] = v
		}
	}
	if len(out) == 0 {
		// 兜底：把所有 string/number 字段都放进去
		for k, v := range props {
			switch v.(type) {
			case string, int, float64, bool:
				out[k] = v
			}
		}
	}
	return out
}

func computeEntityHash(entityType string, props map[string]any) string {
	b, _ := json.Marshal(props)
	h := sha1.Sum(append([]byte(entityType+"\x00"), b...))
	return hex.EncodeToString(h[:])
}

// mapLifecycleState seed yaml 用业务化状态名映射到 lifecycle_state 枚举
func mapLifecycleState(s string) string {
	switch s {
	case "active", "approved", "verified":
		return "active"
	case "deprecated", "rejected":
		return "deprecated"
	default:
		return "experimental"
	}
}
