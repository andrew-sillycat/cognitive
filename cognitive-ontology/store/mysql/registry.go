package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"dintal.io/ontology/registry"
)

type RegistryStore struct {
	db *sql.DB
}

func NewRegistryStore(db *sql.DB) *RegistryStore {
	return &RegistryStore{db: db}
}

func (s *RegistryStore) Get(ctx context.Context, id string) (*registry.Entity, error) {
	row := s.db.QueryRowContext(ctx, "SELECT id,entity_type,tenant_id,identity_fields,props,quality_state,sync_state,business_state,schema_version FROM entity WHERE id=?", id)
	return scanEntity(row)
}

func (s *RegistryStore) Put(ctx context.Context, e *registry.Entity) error {
	identity, _ := json.Marshal(e.IdentityFields)
	props, _ := json.Marshal(e.Props)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO entity (id,entity_type,tenant_id,identity_fields,props,quality_state,sync_state,business_state,schema_version)
		 VALUES (?,?,?,?,?,?,?,?,?)
		 ON DUPLICATE KEY UPDATE props=VALUES(props),quality_state=VALUES(quality_state),sync_state=VALUES(sync_state),business_state=VALUES(business_state),schema_version=VALUES(schema_version)`,
		e.ID, e.EntityType, e.TenantID, identity, props, e.QualityState, e.SyncState, e.BusinessState, e.SchemaVersion)
	return err
}

func (s *RegistryStore) FindByIdentity(ctx context.Context, entityType string, identity map[string]any) (*registry.Entity, error) {
	id := registry.ComputeEntityID(entityType, identity)
	e, err := s.Get(ctx, id)
	if err != nil {
		return nil, nil
	}
	return e, nil
}

func (s *RegistryStore) Query(ctx context.Context, filter registry.EntityFilter) ([]*registry.Entity, error) {
	q := "SELECT id,entity_type,tenant_id,identity_fields,props,quality_state,sync_state,business_state,schema_version FROM entity WHERE 1=1"
	var args []any
	if filter.EntityType != "" {
		q += " AND entity_type=?"
		args = append(args, filter.EntityType)
	}
	if filter.TenantID != "" {
		q += " AND tenant_id=?"
		args = append(args, filter.TenantID)
	}
	if filter.QualityState != nil {
		q += " AND quality_state=?"
		args = append(args, string(*filter.QualityState))
	}
	if filter.Limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*registry.Entity
	for rows.Next() {
		e, err := scanEntityRows(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (s *RegistryStore) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM entity WHERE id=?", id)
	return err
}

func scanEntity(row *sql.Row) (*registry.Entity, error) {
	var e registry.Entity
	var identityJSON, propsJSON []byte
	var bizState sql.NullString
	err := row.Scan(&e.ID, &e.EntityType, &e.TenantID, &identityJSON, &propsJSON, &e.QualityState, &e.SyncState, &bizState, &e.SchemaVersion)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(identityJSON, &e.IdentityFields)
	json.Unmarshal(propsJSON, &e.Props)
	e.BusinessState = bizState.String
	return &e, nil
}

func scanEntityRows(rows *sql.Rows) (*registry.Entity, error) {
	var e registry.Entity
	var identityJSON, propsJSON []byte
	var bizState sql.NullString
	err := rows.Scan(&e.ID, &e.EntityType, &e.TenantID, &identityJSON, &propsJSON, &e.QualityState, &e.SyncState, &bizState, &e.SchemaVersion)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(identityJSON, &e.IdentityFields)
	json.Unmarshal(propsJSON, &e.Props)
	e.BusinessState = bizState.String
	return &e, nil
}
