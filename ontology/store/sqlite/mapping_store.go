package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"dintal.io/ontology/schema"
)

// MappingStore SourceMapping 定义表的写回 CRUD（declared 自审批坍缩流）。
// 镜像 mysql.MappingStore；ON DUPLICATE KEY UPDATE → ON CONFLICT(entity_type,mapping_key) DO UPDATE SET col=excluded.col。
type MappingStore struct {
	db *sql.DB
}

func NewMappingStore(db *sql.DB) *MappingStore {
	return &MappingStore{db: db}
}

// GetMapping 读单条；不存在返回 (nil, nil)。
func (s *MappingStore) GetMapping(ctx context.Context, entityType, key string) (*schema.SourceMappingDef, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT mapping_key,binds_entity,descriptor,field_map,identity_map FROM source_mapping_def WHERE entity_type=? AND mapping_key=?",
		entityType, key)
	var b schema.SourceMappingDef
	var desc, fm, im []byte
	if err := row.Scan(&b.Key, &b.BindsEntity, &desc, &fm, &im); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	unmarshalMap(desc, &b.Descriptor)
	unmarshalMap(fm, &b.FieldMap)
	unmarshalMap(im, &b.IdentityMap)
	return &b, nil
}

// ListMappings 列出某实体全部 mapping。
func (s *MappingStore) ListMappings(ctx context.Context, entityType string) ([]*schema.SourceMappingDef, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT mapping_key,binds_entity,descriptor,field_map,identity_map FROM source_mapping_def WHERE entity_type=? ORDER BY mapping_key",
		entityType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*schema.SourceMappingDef
	for rows.Next() {
		var b schema.SourceMappingDef
		var desc, fm, im []byte
		if err := rows.Scan(&b.Key, &b.BindsEntity, &desc, &fm, &im); err != nil {
			return nil, err
		}
		unmarshalMap(desc, &b.Descriptor)
		unmarshalMap(fm, &b.FieldMap)
		unmarshalMap(im, &b.IdentityMap)
		out = append(out, &b)
	}
	return out, rows.Err()
}

// UpsertMapping 创建或更新一条 mapping，并记审计。created 标识是否为新建。
func (s *MappingStore) UpsertMapping(ctx context.Context, entityType, version, actor string, b *schema.SourceMappingDef) (created bool, err error) {
	before, err := s.GetMapping(ctx, entityType, b.Key)
	if err != nil {
		return false, fmt.Errorf("mapping upsert: load before: %w", err)
	}
	changeType := "mapping_update"
	if before == nil {
		changeType = "mapping_create"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO source_mapping_def (entity_type,mapping_key,binds_entity,descriptor,field_map,identity_map,schema_version)
		 VALUES (?,?,?,?,?,?,?)
		 ON CONFLICT(entity_type,mapping_key) DO UPDATE SET binds_entity=excluded.binds_entity,descriptor=excluded.descriptor,field_map=excluded.field_map,identity_map=excluded.identity_map,schema_version=excluded.schema_version`,
		entityType, b.Key, defaultStr(b.BindsEntity, entityType),
		mustJSON(b.Descriptor), mustJSON(b.FieldMap), mustJSON(b.IdentityMap), version,
	); err != nil {
		return false, fmt.Errorf("mapping upsert: write def: %w", err)
	}

	if err := writeChangeAudit(ctx, tx, changeType, entityType, b.Key, version, actor, before, b); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return before == nil, nil
}

// DeleteMapping 删除一条 mapping 并记审计；不存在返回 (false, nil)。
func (s *MappingStore) DeleteMapping(ctx context.Context, entityType, version, actor, key string) (deleted bool, err error) {
	before, err := s.GetMapping(ctx, entityType, key)
	if err != nil {
		return false, fmt.Errorf("mapping delete: load before: %w", err)
	}
	if before == nil {
		return false, nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM source_mapping_def WHERE entity_type=? AND mapping_key=?", entityType, key); err != nil {
		return false, fmt.Errorf("mapping delete: %w", err)
	}
	if err := writeChangeAudit(ctx, tx, "mapping_delete", entityType, key, version, actor, before, nil); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func writeChangeAudit(ctx context.Context, tx *sql.Tx, changeType, entityType, key, version, actor string, before, after *schema.SourceMappingDef) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO ontology_change (change_type,entity_type,target_key,supply,before_value,after_value,applied_by,approved_by,status,schema_version)
		 VALUES (?,?,?,?,?,?,?,?, 'applied', ?)`,
		changeType, entityType, key, schema.SupplyDeclared,
		mustJSONOrNull(before), mustJSONOrNull(after), actor, actor, version,
	)
	if err != nil {
		return fmt.Errorf("mapping audit: %w", err)
	}
	return nil
}

func unmarshalMap(b []byte, dst *map[string]string) {
	if len(b) > 0 {
		json.Unmarshal(b, dst)
	}
}

func mustJSONOrNull(v *schema.SourceMappingDef) []byte {
	if v == nil {
		return []byte("null")
	}
	return mustJSON(v)
}
