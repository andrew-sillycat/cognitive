package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"dintal.io/ontology/propjson"
	"dintal.io/ontology/registry"
)

type RegistryStore struct {
	db *sql.DB
}

func NewRegistryStore(db *sql.DB) *RegistryStore {
	return &RegistryStore{db: db}
}

func (s *RegistryStore) Get(ctx context.Context, id string) (*registry.Entity, error) {
	row := pgQueryRow(ctx, s.db, "SELECT id,entity_type,tenant_id,source_id,identity_fields,props,inline_values,feature_refs,schema_release_ref,content_hash,seq,lifecycle_state,sync_state,business_state,schema_version,oss_refs,rag_refs FROM entity WHERE id=?", id)
	return scanEntity(row)
}

func (s *RegistryStore) Put(ctx context.Context, e *registry.Entity) error {
	_, err := s.putEntity(ctx, e, nil)
	return err
}

// PutIfSeq performs the version check and mutation in the same SQL statement.
func (s *RegistryStore) PutIfSeq(ctx context.Context, e *registry.Entity, expected int64) (bool, error) {
	if expected < 0 || e.Seq != expected+1 {
		return false, fmt.Errorf("invalid expected entity version")
	}
	return s.putEntity(ctx, e, &expected)
}

func (s *RegistryStore) putEntity(ctx context.Context, e *registry.Entity, expected *int64) (bool, error) {
	e.NormalizeFeatureStorage()
	identity, _ := json.Marshal(e.IdentityFields)
	props, err := json.Marshal(e.Props)
	if err != nil {
		return false, err
	}
	inlineValues, _ := json.Marshal(e.InlineValues)
	featureRefs, _ := json.Marshal(e.FeatureRefs)
	ossRefs, _ := json.Marshal(e.OSSRefs)
	ragRefs, _ := json.Marshal(e.RagRefs)
	var result sql.Result
	if expected != nil && *expected > 0 {
		result, err = pgExec(ctx, s.db, `UPDATE entity SET source_id=?,identity_fields=?,props=?,inline_values=?,feature_refs=?,schema_release_ref=?,content_hash=?,seq=?,lifecycle_state=?,sync_state=?,business_state=?,schema_version=?,oss_refs=?,rag_refs=?,updated_at=NOW() WHERE id=? AND tenant_id=? AND entity_type=? AND seq=?`,
			nullStr(e.SourceID), identity, props, inlineValues, featureRefs, nullStr(e.SchemaReleaseRef), e.ContentHash, e.Seq, e.LifecycleState, e.SyncState, e.BusinessState, e.SchemaVersion, ossRefs, ragRefs, e.ID, e.TenantID, e.EntityType, *expected)
	} else {
		query :=
			`INSERT INTO entity (id,entity_type,tenant_id,source_id,identity_fields,props,inline_values,feature_refs,schema_release_ref,content_hash,seq,lifecycle_state,sync_state,business_state,schema_version,oss_refs,rag_refs)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
		if expected == nil {
			query += ` ON CONFLICT (id) DO UPDATE SET source_id=EXCLUDED.source_id,identity_fields=EXCLUDED.identity_fields,props=EXCLUDED.props,inline_values=EXCLUDED.inline_values,feature_refs=EXCLUDED.feature_refs,schema_release_ref=EXCLUDED.schema_release_ref,content_hash=EXCLUDED.content_hash,seq=EXCLUDED.seq,lifecycle_state=EXCLUDED.lifecycle_state,sync_state=EXCLUDED.sync_state,business_state=EXCLUDED.business_state,schema_version=EXCLUDED.schema_version,oss_refs=EXCLUDED.oss_refs,rag_refs=EXCLUDED.rag_refs,updated_at=NOW()`
		} else {
			query += ` ON CONFLICT(id) DO NOTHING`
		}
		result, err = pgExec(ctx, s.db, query, e.ID, e.EntityType, e.TenantID, nullStr(e.SourceID), identity, props, inlineValues, featureRefs, nullStr(e.SchemaReleaseRef), e.ContentHash, e.Seq, e.LifecycleState, e.SyncState, e.BusinessState, e.SchemaVersion, ossRefs, ragRefs)
	}
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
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
	q := "SELECT id,entity_type,tenant_id,source_id,identity_fields,props,inline_values,feature_refs,schema_release_ref,content_hash,seq,lifecycle_state,sync_state,business_state,schema_version,oss_refs,rag_refs FROM entity WHERE 1=1"
	var args []any
	if filter.EntityType != "" {
		q += " AND entity_type=?"
		args = append(args, filter.EntityType)
	}
	if filter.TenantID != "" {
		q += " AND tenant_id=?"
		args = append(args, filter.TenantID)
	}
	if filter.LifecycleState != nil {
		q += " AND lifecycle_state=?"
		args = append(args, string(*filter.LifecycleState))
	}
	if filter.Limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}
	rows, err := pgQuery(ctx, s.db, q, args...)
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
	return result, rows.Err()
}

func (s *RegistryStore) Delete(ctx context.Context, id string) error {
	_, err := pgExec(ctx, s.db, "DELETE FROM entity WHERE id=?", id)
	return err
}

func (s *RegistryStore) GetRelation(ctx context.Context, id string) (*registry.RelationInstance, error) {
	row := pgQueryRow(ctx, s.db, "SELECT relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,confidence,run_id,review_state,lifecycle_state,schema_version,provenance_refs FROM entity_relation WHERE relation_id=?", id)
	return scanRelation(row)
}

func (s *RegistryStore) PutRelation(ctx context.Context, r *registry.RelationInstance) error {
	if r.ID == "" {
		r.ID = registry.ComputeScopedRelationID(r.RelationType, r.FromEntityID, r.ToEntityID, r.IdentityProps, r.Props)
	}
	props, _ := json.Marshal(r.Props)
	refs, _ := json.Marshal(r.ProvenanceRefs)
	_, err := pgExec(ctx, s.db,
		`INSERT INTO entity_relation (relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,confidence,run_id,review_state,lifecycle_state,schema_version,provenance_refs)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		 ON CONFLICT (relation_id) DO UPDATE SET properties=EXCLUDED.properties,confidence=EXCLUDED.confidence,run_id=EXCLUDED.run_id,review_state=EXCLUDED.review_state,lifecycle_state=EXCLUDED.lifecycle_state,schema_version=EXCLUDED.schema_version,provenance_refs=EXCLUDED.provenance_refs`,
		r.ID, r.TenantID, r.FromEntityID, r.RelationType, r.ToEntityID, props, r.Confidence, nullStr(r.RunID), nullStr(r.ReviewState), r.LifecycleState, r.SchemaVersion, refs)
	return err
}

func (s *RegistryStore) QueryRelations(ctx context.Context, filter registry.RelationFilter) ([]*registry.RelationInstance, error) {
	q := "SELECT relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,confidence,run_id,review_state,lifecycle_state,schema_version,provenance_refs FROM entity_relation WHERE 1=1"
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
	if filter.LifecycleState != nil {
		q += " AND lifecycle_state=?"
		args = append(args, string(*filter.LifecycleState))
	}
	if filter.ReviewState != "" {
		q += " AND review_state=?"
		args = append(args, filter.ReviewState)
	}
	if filter.RunID != "" {
		q += " AND run_id=?"
		args = append(args, filter.RunID)
	}
	if filter.Limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}
	rows, err := pgQuery(ctx, s.db, q, args...)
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
	return result, rows.Err()
}

func scanEntity(row *sql.Row) (*registry.Entity, error) {
	var e registry.Entity
	var identityJSON, propsJSON, inlineValuesJSON, featureRefsJSON, ossRefsJSON, ragRefsJSON []byte
	var sourceID, bizState, schemaReleaseRef sql.NullString
	err := row.Scan(&e.ID, &e.EntityType, &e.TenantID, &sourceID, &identityJSON, &propsJSON, &inlineValuesJSON, &featureRefsJSON, &schemaReleaseRef, &e.ContentHash, &e.Seq, &e.LifecycleState, &e.SyncState, &bizState, &e.SchemaVersion, &ossRefsJSON, &ragRefsJSON)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(identityJSON, &e.IdentityFields)
	if err := e.DecodeStoredValues(propsJSON, inlineValuesJSON); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(featureRefsJSON, &e.FeatureRefs)
	_ = json.Unmarshal(ossRefsJSON, &e.OSSRefs)
	_ = json.Unmarshal(ragRefsJSON, &e.RagRefs)
	e.BusinessState = bizState.String
	e.SourceID = sourceID.String
	e.SchemaReleaseRef = schemaReleaseRef.String
	e.NormalizeFeatureStorage()
	return &e, nil
}

func scanEntityRows(rows *sql.Rows) (*registry.Entity, error) {
	var e registry.Entity
	var identityJSON, propsJSON, inlineValuesJSON, featureRefsJSON, ossRefsJSON, ragRefsJSON []byte
	var sourceID, bizState, schemaReleaseRef sql.NullString
	err := rows.Scan(&e.ID, &e.EntityType, &e.TenantID, &sourceID, &identityJSON, &propsJSON, &inlineValuesJSON, &featureRefsJSON, &schemaReleaseRef, &e.ContentHash, &e.Seq, &e.LifecycleState, &e.SyncState, &bizState, &e.SchemaVersion, &ossRefsJSON, &ragRefsJSON)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(identityJSON, &e.IdentityFields)
	if err := e.DecodeStoredValues(propsJSON, inlineValuesJSON); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(featureRefsJSON, &e.FeatureRefs)
	_ = json.Unmarshal(ossRefsJSON, &e.OSSRefs)
	_ = json.Unmarshal(ragRefsJSON, &e.RagRefs)
	e.BusinessState = bizState.String
	e.SourceID = sourceID.String
	e.SchemaReleaseRef = schemaReleaseRef.String
	e.NormalizeFeatureStorage()
	return &e, nil
}

func scanRelation(row *sql.Row) (*registry.RelationInstance, error) {
	var relation registry.RelationInstance
	var propsJSON, refsJSON []byte
	var runID, reviewState sql.NullString
	var confidence sql.NullFloat64
	err := row.Scan(&relation.ID, &relation.TenantID, &relation.FromEntityID, &relation.RelationType, &relation.ToEntityID, &propsJSON, &confidence, &runID, &reviewState, &relation.LifecycleState, &relation.SchemaVersion, &refsJSON)
	if err != nil {
		return nil, err
	}
	if len(propsJSON) > 0 {
		if err := json.Unmarshal(propsJSON, (*propjson.Values)(&relation.Props)); err != nil {
			return nil, err
		}
	}
	_ = json.Unmarshal(refsJSON, &relation.ProvenanceRefs)
	relation.Confidence = relationConfidence(confidence)
	relation.RunID = runID.String
	relation.ReviewState = reviewState.String
	return &relation, nil
}

func scanRelationRows(rows *sql.Rows) (*registry.RelationInstance, error) {
	var relation registry.RelationInstance
	var propsJSON, refsJSON []byte
	var runID, reviewState sql.NullString
	var confidence sql.NullFloat64
	err := rows.Scan(&relation.ID, &relation.TenantID, &relation.FromEntityID, &relation.RelationType, &relation.ToEntityID, &propsJSON, &confidence, &runID, &reviewState, &relation.LifecycleState, &relation.SchemaVersion, &refsJSON)
	if err != nil {
		return nil, err
	}
	if len(propsJSON) > 0 {
		if err := json.Unmarshal(propsJSON, (*propjson.Values)(&relation.Props)); err != nil {
			return nil, err
		}
	}
	_ = json.Unmarshal(refsJSON, &relation.ProvenanceRefs)
	relation.Confidence = relationConfidence(confidence)
	relation.RunID = runID.String
	relation.ReviewState = reviewState.String
	return &relation, nil
}

func relationConfidence(c sql.NullFloat64) float64 {
	if !c.Valid {
		return 1.0
	}
	return c.Float64
}

func (s *RegistryStore) UpdateBusinessState(ctx context.Context, entityID, entityType, fromState, toState, changedBy string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err = pgExec(ctx, tx, "UPDATE entity SET business_state=?, updated_at=NOW() WHERE id=?", toState, entityID); err != nil {
		return fmt.Errorf("update business_state: %w", err)
	}
	if _, err = pgExec(ctx, tx,
		"INSERT INTO entity_state_history (entity_id, entity_type, from_state, to_state, changed_by) VALUES (?,?,?,?,?)",
		entityID, entityType, fromState, toState, changedBy); err != nil {
		return fmt.Errorf("insert state history: %w", err)
	}
	return tx.Commit()
}

func (s *RegistryStore) QueryStateHistory(ctx context.Context, entityID string, limit int) ([]StateHistoryRecord, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := pgQuery(ctx, s.db,
		"SELECT id, entity_id, entity_type, from_state, to_state, changed_at::text, changed_by FROM entity_state_history WHERE entity_id=? ORDER BY changed_at DESC LIMIT ?",
		entityID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []StateHistoryRecord
	for rows.Next() {
		var r StateHistoryRecord
		if err := rows.Scan(&r.ID, &r.EntityID, &r.EntityType, &r.FromState, &r.ToState, &r.ChangedAt, &r.ChangedBy); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

type StateHistoryRecord struct {
	ID         int64
	EntityID   string
	EntityType string
	FromState  string
	ToState    string
	ChangedAt  string
	ChangedBy  string
}
