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

func (s *RegistryStore) GetRelation(ctx context.Context, id string) (*registry.RelationInstance, error) {
	row := s.db.QueryRowContext(ctx, "SELECT relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,discovery_mode,quality_state,confidence,schema_version,provenance_refs FROM entity_relation WHERE relation_id=?", id)
	return scanRelation(row)
}

func (s *RegistryStore) PutRelation(ctx context.Context, r *registry.RelationInstance) error {
	if r.ID == "" {
		r.ID = registry.ComputeRelationID(r.RelationType, r.FromEntityID, r.ToEntityID)
	}
	props, _ := json.Marshal(r.Props)
	refs, _ := json.Marshal(r.ProvenanceRefs)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO entity_relation (relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,discovery_mode,quality_state,confidence,schema_version,provenance_refs)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?)
		 ON DUPLICATE KEY UPDATE properties=VALUES(properties),discovery_mode=VALUES(discovery_mode),quality_state=VALUES(quality_state),confidence=VALUES(confidence),schema_version=VALUES(schema_version),provenance_refs=VALUES(provenance_refs)`,
		r.ID, r.TenantID, r.FromEntityID, r.RelationType, r.ToEntityID, props, r.DerivationMode, r.QualityState, r.Confidence, r.SchemaVersion, refs)
	return err
}

func (s *RegistryStore) QueryRelations(ctx context.Context, filter registry.RelationFilter) ([]*registry.RelationInstance, error) {
	q := "SELECT relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,discovery_mode,quality_state,confidence,schema_version,provenance_refs FROM entity_relation WHERE 1=1"
	var args []any
	if filter.TenantID != "" {
		q += " AND tenant_id=?"
		args = append(args, filter.TenantID)
	}
	if filter.RelationType != "" {
		q += " AND relation_type=?"
		args = append(args, filter.RelationType)
	}
	if filter.FromEntityID != "" {
		q += " AND from_entity_id=?"
		args = append(args, filter.FromEntityID)
	}
	if filter.ToEntityID != "" {
		q += " AND to_entity_id=?"
		args = append(args, filter.ToEntityID)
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
	var result []*registry.RelationInstance
	for rows.Next() {
		relation, err := scanRelationRows(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, relation)
	}
	return result, nil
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

func scanRelation(row *sql.Row) (*registry.RelationInstance, error) {
	var relation registry.RelationInstance
	var propsJSON, refsJSON []byte
	err := row.Scan(&relation.ID, &relation.TenantID, &relation.FromEntityID, &relation.RelationType, &relation.ToEntityID, &propsJSON, &relation.DerivationMode, &relation.QualityState, &relation.Confidence, &relation.SchemaVersion, &refsJSON)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(propsJSON, &relation.Props)
	json.Unmarshal(refsJSON, &relation.ProvenanceRefs)
	return &relation, nil
}

func scanRelationRows(rows *sql.Rows) (*registry.RelationInstance, error) {
	var relation registry.RelationInstance
	var propsJSON, refsJSON []byte
	err := rows.Scan(&relation.ID, &relation.TenantID, &relation.FromEntityID, &relation.RelationType, &relation.ToEntityID, &propsJSON, &relation.DerivationMode, &relation.QualityState, &relation.Confidence, &relation.SchemaVersion, &refsJSON)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(propsJSON, &relation.Props)
	json.Unmarshal(refsJSON, &relation.ProvenanceRefs)
	return &relation, nil
}
