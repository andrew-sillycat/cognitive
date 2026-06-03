package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"dintal.io/ontology/schema"
)

// BindingStore SourceBinding 定义表的写回 CRUD（declared 自审批坍缩流）。
//
// 每次写改删都在同一事务里：写 source_binding_def + 记 ontology_change 审计，
// approved_by=applied_by=actor，status=applied。审批 gate 坍缩，审计不坍缩。
type BindingStore struct {
	db *sql.DB
}

func NewBindingStore(db *sql.DB) *BindingStore {
	return &BindingStore{db: db}
}

// GetBinding 读单条；不存在返回 (nil, nil)。
func (s *BindingStore) GetBinding(ctx context.Context, entityType, key string) (*schema.SourceBindingDef, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT binding_key,provider_type,binds_entity,descriptor,field_map,identity_map FROM source_binding_def WHERE entity_type=? AND binding_key=?",
		entityType, key)
	var b schema.SourceBindingDef
	var desc, fm, im []byte
	if err := row.Scan(&b.Key, &b.ProviderType, &b.BindsEntity, &desc, &fm, &im); err != nil {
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

// ListBindings 列出某实体全部 binding。
func (s *BindingStore) ListBindings(ctx context.Context, entityType string) ([]*schema.SourceBindingDef, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT binding_key,provider_type,binds_entity,descriptor,field_map,identity_map FROM source_binding_def WHERE entity_type=? ORDER BY binding_key",
		entityType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*schema.SourceBindingDef
	for rows.Next() {
		var b schema.SourceBindingDef
		var desc, fm, im []byte
		if err := rows.Scan(&b.Key, &b.ProviderType, &b.BindsEntity, &desc, &fm, &im); err != nil {
			return nil, err
		}
		unmarshalMap(desc, &b.Descriptor)
		unmarshalMap(fm, &b.FieldMap)
		unmarshalMap(im, &b.IdentityMap)
		out = append(out, &b)
	}
	return out, rows.Err()
}

// UpsertBinding 创建或更新一条 binding，并记审计。created 标识是否为新建。
func (s *BindingStore) UpsertBinding(ctx context.Context, entityType, version, actor string, b *schema.SourceBindingDef) (created bool, err error) {
	before, err := s.GetBinding(ctx, entityType, b.Key)
	if err != nil {
		return false, fmt.Errorf("binding upsert: load before: %w", err)
	}
	changeType := "binding_update"
	if before == nil {
		changeType = "binding_create"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO source_binding_def (entity_type,binding_key,provider_type,binds_entity,descriptor,field_map,identity_map,schema_version)
		 VALUES (?,?,?,?,?,?,?,?)
		 ON DUPLICATE KEY UPDATE provider_type=VALUES(provider_type),binds_entity=VALUES(binds_entity),descriptor=VALUES(descriptor),field_map=VALUES(field_map),identity_map=VALUES(identity_map),schema_version=VALUES(schema_version)`,
		entityType, b.Key, b.ProviderType, defaultStr(b.BindsEntity, entityType),
		mustJSON(b.Descriptor), mustJSON(b.FieldMap), mustJSON(b.IdentityMap), version,
	); err != nil {
		return false, fmt.Errorf("binding upsert: write def: %w", err)
	}

	if err := writeChangeAudit(ctx, tx, changeType, entityType, b.Key, version, actor, before, b); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return before == nil, nil
}

// DeleteBinding 删除一条 binding 并记审计；不存在返回 (false, nil)。
func (s *BindingStore) DeleteBinding(ctx context.Context, entityType, version, actor, key string) (deleted bool, err error) {
	before, err := s.GetBinding(ctx, entityType, key)
	if err != nil {
		return false, fmt.Errorf("binding delete: load before: %w", err)
	}
	if before == nil {
		return false, nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM source_binding_def WHERE entity_type=? AND binding_key=?", entityType, key); err != nil {
		return false, fmt.Errorf("binding delete: %w", err)
	}
	if err := writeChangeAudit(ctx, tx, "binding_delete", entityType, key, version, actor, before, nil); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func writeChangeAudit(ctx context.Context, tx *sql.Tx, changeType, entityType, key, version, actor string, before, after *schema.SourceBindingDef) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO ontology_change (change_type,entity_type,target_key,supply,before_value,after_value,applied_by,approved_by,status,schema_version)
		 VALUES (?,?,?,?,?,?,?,?, 'applied', ?)`,
		changeType, entityType, key, schema.SupplyDeclared,
		mustJSONOrNull(before), mustJSONOrNull(after), actor, actor, version,
	)
	if err != nil {
		return fmt.Errorf("binding audit: %w", err)
	}
	return nil
}

func unmarshalMap(b []byte, dst *map[string]string) {
	if len(b) > 0 {
		json.Unmarshal(b, dst)
	}
}

func mustJSONOrNull(v *schema.SourceBindingDef) []byte {
	if v == nil {
		return []byte("null")
	}
	return mustJSON(v)
}
