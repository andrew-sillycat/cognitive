// Command sync-ducha 从督查源库（ducha_system Supabase）同步实例数据到认知中心 ontology 库。
//
// 按 model_pack ontology.yaml 的 bound_mappings.field_map 做字段映射，
// 通过 ontology registry 接口写入 entity 表。幂等（基于 GUID 做 UPSERT）。
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/jackc/pgx/v5"
	"log"
	"os"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	pgstore "github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase/connection"
)

const (
	defaultModel  = "model_packs/ducha/ontology.yaml"
	defaultTenant = ""
)

// tableMapping 源库表 → 本体实体类型映射
type tableMapping struct {
	EntityType  string
	SourceTable string
	SourceKey   string            // bound_source key (ds-ducha-01 等)
	IdentityCol string            // 主键列名
	FieldMap    map[string]string // ontology prop key → source column name
}

func main() {
	srcDSN := os.Getenv("SYNC_SOURCE_SUPABASE_DB_URL")
	dstDSN := os.Getenv("SUPABASE_DB_URL")
	modelPath := flag.String("model", envOr("SYNC_MODEL", defaultModel), "Path to ontology.yaml")
	tenantID := flag.String("tenant", envOr("SYNC_TENANT", defaultTenant), "Tenant ID for synced entities")
	dryRun := flag.Bool("dry-run", false, "Print SQL without executing")
	flag.Parse()

	model, err := loader.LoadYAML(*modelPath)
	if err != nil {
		log.Fatalf("load model: %v", err)
	}

	mappings := buildMappings(model)
	log.Printf("resolved %d table mappings from model_pack", len(mappings))

	ctx := context.Background()

	srcDB, err := connection.Open(ctx, srcDSN, "")
	if err != nil {
		log.Fatalf("open source db: %v", err)
	}
	defer srcDB.Close()

	dstDB, err := pgstore.Open(ctx, dstDSN)
	if err != nil {
		log.Fatalf("open dest db: %v", err)
	}
	defer dstDB.Close()

	var totalSynced int
	for _, m := range mappings {
		n, err := syncTable(ctx, srcDB, dstDB, m, *tenantID, *dryRun)
		if err != nil {
			log.Fatalf("sync %s → %s: %v", m.SourceTable, m.EntityType, err)
		}
		if n > 0 {
			log.Printf("synced %s → %s: %d rows", m.SourceTable, m.EntityType, n)
		}
		totalSynced += n
	}

	// 同步关系
	relCount, err := syncRelations(ctx, srcDB, dstDB, model, *tenantID, *dryRun)
	if err != nil {
		log.Fatalf("sync relations: %v", err)
	}

	log.Printf("done: %d entities, %d relations synced", totalSynced, relCount)
}

// buildMappings 从 model_pack 的 bound_mappings 解析所有 ds-ducha-01 的表映射。
// 只同步 ds-ducha-01（督查编码系统本库），其余（组织人事系统、AI审核等）不从本库拉。
func buildMappings(model *schema.OntologyModel) []tableMapping {
	// 源库表名映射（ontology.yaml descriptor.object → Supabase 源表名）
	objectToTable := map[string]string{
		"DC_SPECIAL_ITEM":   "DC_THIRD_SPECIALITEM",
		"DC_TASK":           "DC_THIRD_SPECIALITEMTASK",
		"DC_UNIT_HOLDER":    "DC_THIRD_ADDITION_UNITHOLDER",
		"DC_FEEDBACK_NODE":  "DC_THIRD_FEEDBACKNODE",
		"DC_FEEDBACK":       "DC_THIRD_FEEDBACK",
		"DC_MEASURE":        "DC_THIRD_CUOSHI",
		"DC_IMPLEMENTATION": "DC_THIRD_LUOSHI",
		"DC_CHECK_RECORD":   "DC_THIRD_CHECKRECORD",
		"DC_REMINDER":       "DC_THIRD_TASKREMIND",
		"DC_INSTRUCTION":    "DC_THIRD_INSTRUCTION",
		"DC_OFFICE_MAPPING": "DC_THIRD_TOOFFICEMAPPING",
	}

	// 逻辑列名 → 物理列名（ontology field_map 声明的是语义名，源库实际列名可能不同）
	columnAlias := map[string]string{
		// Measure: CONTENT → CUOSHI
		"DC_THIRD_CUOSHI.CONTENT": "CUOSHI",
		// Implementation: CONTENT → LUOSHI
		"DC_THIRD_LUOSHI.CONTENT": "LUOSHI",
		// Reminder: REMIND_DATE → ASK_DATE
		"DC_THIRD_TASKREMIND.REMIND_DATE": "ASK_DATE",
		// FeedbackNode: NODE_DATE → ZHUBAN_FEEDBACKDATE
		"DC_THIRD_FEEDBACKNODE.NODE_DATE": "ZHUBAN_FEEDBACKDATE",
		// CheckRecord: CHECK_RESULT → CHECK_STATUS, CHECK_REASON → TUIHUI_REASON
		"DC_THIRD_CHECKRECORD.CHECK_RESULT": "CHECK_STATUS",
		"DC_THIRD_CHECKRECORD.CHECK_REASON": "TUIHUI_REASON",
		// UnitHolder: 主键 GUID0 → 用 TASK_GUID 作为主键（复合主键取第一个）
		"DC_THIRD_ADDITION_UNITHOLDER.HOLDER_TYPE": "AIWARNING_ATTENTION",
	}

	var mappings []tableMapping
	for typeName, td := range model.EntityTypes {
		for _, bs := range td.BoundMappings {
			if bs.Key != "ds-ducha-01" {
				continue // 只同步主库
			}
			objectName := ""
			if bs.Descriptor != nil {
				objectName = bs.Descriptor["object"]
			}
			if objectName == "" {
				continue
			}
			tableName, ok := objectToTable[objectName]
			if !ok {
				log.Printf("warning: no table mapping for object %s (entity %s)", objectName, typeName)
				continue
			}

			// 确定主键列
			identityCol := "GUID0"
			if len(td.IdentityFields) > 0 {
				identityCol = td.IdentityFields[0]
			}
			// UnitHolder 特殊处理：无 GUID0，用 TASK_GUID 做主键（后续做合成 ID）
			if tableName == "DC_THIRD_ADDITION_UNITHOLDER" {
				identityCol = "TASK_GUID"
			}

			// field_map: ontology key → source column
			// 应用 columnAlias 将逻辑名转为物理名
			fieldMap := make(map[string]string)
			for ontKey, srcCol := range bs.FieldMap {
				aliasKey := tableName + "." + srcCol
				if physical, ok := columnAlias[aliasKey]; ok {
					fieldMap[ontKey] = physical
				} else {
					fieldMap[ontKey] = srcCol
				}
			}

			mappings = append(mappings, tableMapping{
				EntityType:  typeName,
				SourceTable: tableName,
				SourceKey:   bs.Key,
				IdentityCol: identityCol,
				FieldMap:    fieldMap,
			})
		}
	}
	return mappings
}

// syncTable 从源表读取全量数据，UPSERT 到 ontology entity 表。
func syncTable(ctx context.Context, srcDB, dstDB *sql.DB, m tableMapping, tenantID string, dryRun bool) (int, error) {
	// 构建 SELECT 列列表（主键 + field_map 中的源列）
	cols := []string{m.IdentityCol}
	colSet := map[string]bool{m.IdentityCol: true}
	for _, srcCol := range m.FieldMap {
		if !colSet[srcCol] {
			cols = append(cols, srcCol)
			colSet[srcCol] = true
		}
	}
	// UnitHolder 需要 UNIT_GUID 来合成主键
	if m.EntityType == "UnitHolder" && !colSet["UNIT_GUID"] {
		cols = append(cols, "UNIT_GUID")
		colSet["UNIT_GUID"] = true
	}

	// Supabase folds unquoted column names to lower case. Keep the
	// original model names for rowMap and quote all source identifiers.
	quoted := make([]string, len(cols))
	for i, name := range cols {
		quoted[i] = pgx.Identifier{strings.ToLower(name)}.Sanitize()
	}
	query := fmt.Sprintf("SELECT %s FROM %s", strings.Join(quoted, ", "), pgx.Identifier{strings.ToLower(m.SourceTable)}.Sanitize())
	rows, err := srcDB.QueryContext(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("query %s: %w", m.SourceTable, err)
	}
	defer rows.Close()

	columns := cols
	count := 0

	for rows.Next() {
		// 动态扫描所有列
		values := make([]any, len(columns))
		ptrs := make([]any, len(columns))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return count, fmt.Errorf("scan: %w", err)
		}

		// 构建 column name → value map
		rowMap := make(map[string]any, len(columns))
		for i, col := range columns {
			rowMap[col] = values[i]
		}

		// 提取主键
		id := toString(rowMap[m.IdentityCol])
		if id == "" {
			continue
		}
		// UnitHolder 复合主键：TASK_GUID+UNIT_GUID 合成
		if m.EntityType == "UnitHolder" {
			unitGUID := toString(rowMap["UNIT_GUID"])
			id = id + "_" + unitGUID
		}

		// 构建 props（按 field_map 映射）
		props := make(map[string]any)
		for ontKey, srcCol := range m.FieldMap {
			v := rowMap[srcCol]
			props[ontKey] = normalizeValue(v)
		}
		// 加 name 字段（取第一个有意义的字段）
		if props["name"] == nil || props["name"] == "" {
			for _, candidate := range []string{"ITEM_NAME", "TASK_NAME", "UNIT_NAME", "CONTENT", "INSTRUCTION_CONTENT", "LEADER_NAME"} {
				if v := props[candidate]; v != nil && v != "" {
					props["name"] = v
					break
				}
			}
		}

		// identity fields
		identityFields := map[string]any{m.IdentityCol: id}

		propsJSON, err := json.Marshal(props)
		if err != nil {
			return count, err
		}
		identJSON, _ := json.Marshal(identityFields)
		contentHash := fmt.Sprintf("%x", sha256.Sum256(propsJSON))[:16]

		if dryRun {
			log.Printf("[dry-run] UPSERT %s id=%s props=%s", m.EntityType, id, string(propsJSON))
			count++
			continue
		}

		// UPSERT
		res, err := sqlutil.ExecPostgres(ctx, dstDB, `
			INSERT INTO entity (id, entity_type, tenant_id, source_id, identity_fields, props, content_hash, seq, lifecycle_state, schema_version, fetched_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 0, 'active', '1.0', ?)
			ON CONFLICT (id) DO UPDATE SET
				props = EXCLUDED.props,
				content_hash = EXCLUDED.content_hash,
				lifecycle_state = 'active',
				fetched_at = EXCLUDED.fetched_at,
				updated_at = NOW()
            WHERE entity.tenant_id = EXCLUDED.tenant_id AND entity.entity_type = EXCLUDED.entity_type
		`, id, m.EntityType, tenantID, m.SourceKey, identJSON, propsJSON, contentHash, time.Now())
		if err != nil {
			return count, fmt.Errorf("upsert %s id=%s: %w", m.EntityType, id, err)
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return count, fmt.Errorf("upsert %s rejected: object identity outside target scope", m.EntityType)
		}
		count++
	}
	return count, rows.Err()
}

// syncRelations 根据模型中声明的关系和实例数据的外键自动建立关系。
func syncRelations(ctx context.Context, srcDB, dstDB *sql.DB, model *schema.OntologyModel, tenantID string, dryRun bool) (int, error) {
	// 关系通过外键字段推导：
	// Task.ITEM_GUID → SpecialItem (contains)
	// UnitHolder.TASK_GUID → Task (assigned_to)
	// FeedbackNode.TASK_GUID → Task (has_node)
	// Feedback.TASK_GUID → Task (receives)
	// Measure.FEEDBACK_GUID → Feedback (includes_measure)
	// Implementation.FEEDBACK_GUID → Feedback (includes_impl)
	// CheckRecord.FEEDBACK_GUID → Feedback (checked_by)
	// Reminder.TASK_GUID → Task (reminded_by)
	// Instruction.TASK_GUID → Task (instructed_by)

	type relSpec struct {
		relType    string
		fromType   string // 被关联方（parent）
		toType     string // 实际持有 FK 的（child）
		fkField    string // child 表中的 FK 字段
		childTable string // entity 表中的 entity_type
	}

	specs := []relSpec{
		{"contains", "SpecialItem", "Task", "ITEM_GUID", "Task"},
		{"assigned_to", "Task", "UnitHolder", "TASK_GUID", "UnitHolder"},
		{"has_node", "Task", "FeedbackNode", "TASK_GUID", "FeedbackNode"},
		{"receives", "Task", "Feedback", "TASK_GUID", "Feedback"},
		{"includes_measure", "Feedback", "Measure", "FEEDBACK_GUID", "Measure"},
		{"includes_impl", "Feedback", "Implementation", "FEEDBACK_GUID", "Implementation"},
		{"checked_by", "Feedback", "CheckRecord", "FEEDBACK_GUID", "CheckRecord"},
		{"reminded_by", "Task", "Reminder", "TASK_GUID", "Reminder"},
		{"instructed_by", "Task", "Instruction", "TASK_GUID", "Instruction"},
	}

	count := 0
	for _, spec := range specs {
		rows, err := sqlutil.QueryPostgres(ctx, dstDB, `
			SELECT id, props->>CAST(? AS text) as fk_val
			FROM entity
			WHERE entity_type = ? AND tenant_id = ?
			  AND props->>CAST(? AS text) IS NOT NULL
		`, spec.fkField, spec.toType, tenantID, spec.fkField)
		if err != nil {
			return count, fmt.Errorf("query relations for %s: %w", spec.relType, err)
		}

		for rows.Next() {
			var childID, parentID string
			if err := rows.Scan(&childID, &parentID); err != nil {
				rows.Close()
				return count, err
			}
			if parentID == "" || parentID == "null" {
				continue
			}

			relID := fmt.Sprintf("rel-%s-%s-%s", spec.relType, parentID, childID)

			if dryRun {
				log.Printf("[dry-run] RELATION %s: %s → %s", spec.relType, parentID, childID)
				count++
				continue
			}

			_, err := sqlutil.ExecPostgres(ctx, dstDB, `
				INSERT INTO entity_relation (relation_id, tenant_id, from_entity_id, relation_type, to_entity_id, lifecycle_state, confidence, schema_version)
				VALUES (?, ?, ?, ?, ?, 'active', 1.0, '1.0')
				ON CONFLICT (relation_id) DO NOTHING
			`, relID, tenantID, parentID, spec.relType, childID)
			if err != nil {
				rows.Close()
				return count, fmt.Errorf("upsert relation %s: %w", relID, err)
			}
			count++
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return count, err
		}
		rows.Close()
	}
	return count, nil
}

func normalizeValue(v any) any {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case []byte:
		return string(val)
	case time.Time:
		if val.IsZero() {
			return ""
		}
		return val.Format("2006-01-02 15:04:05")
	default:
		return val
	}
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	default:
		return fmt.Sprint(val)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
