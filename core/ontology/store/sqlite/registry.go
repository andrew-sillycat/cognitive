package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"dintal.io/ontology/propjson"
	"dintal.io/ontology/registry"
)

// RegistryStore 镜像 mysql.RegistryStore，逐方法对照移植。
// 与 mysql 版的唯一差异：ON DUPLICATE KEY UPDATE → ON CONFLICT(...) DO UPDATE SET col=excluded.col。
// scanEntity/scanEntityRows/scanRelation/scanRelationRows 保留；relationConfidence、nullStr 已在 helpers.go，此处不重定义。
type RegistryStore struct {
	db *sql.DB
}

func NewRegistryStore(db *sql.DB) *RegistryStore {
	return &RegistryStore{db: db}
}

func (s *RegistryStore) Get(ctx context.Context, id string) (*registry.Entity, error) {
	row := s.db.QueryRowContext(ctx, "SELECT id,entity_type,tenant_id,source_id,identity_fields,props,inline_values,feature_refs,schema_release_ref,content_hash,seq,lifecycle_state,sync_state,business_state,schema_version,oss_refs,rag_refs FROM entity WHERE id=?", id)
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
		result, err = s.db.ExecContext(ctx, `UPDATE entity SET source_id=?,identity_fields=?,props=?,inline_values=?,feature_refs=?,schema_release_ref=?,content_hash=?,seq=?,lifecycle_state=?,sync_state=?,business_state=?,schema_version=?,oss_refs=?,rag_refs=? WHERE id=? AND tenant_id=? AND entity_type=? AND seq=?`,
			nullStr(e.SourceID), identity, props, inlineValues, featureRefs, nullStr(e.SchemaReleaseRef), e.ContentHash, e.Seq, e.LifecycleState, e.SyncState, e.BusinessState, e.SchemaVersion, ossRefs, ragRefs, e.ID, e.TenantID, e.EntityType, *expected)
	} else {
		query :=
			`INSERT INTO entity (id,entity_type,tenant_id,source_id,identity_fields,props,inline_values,feature_refs,schema_release_ref,content_hash,seq,lifecycle_state,sync_state,business_state,schema_version,oss_refs,rag_refs)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
		if expected == nil {
			query += ` ON CONFLICT(id) DO UPDATE SET source_id=excluded.source_id,identity_fields=excluded.identity_fields,props=excluded.props,inline_values=excluded.inline_values,feature_refs=excluded.feature_refs,schema_release_ref=excluded.schema_release_ref,content_hash=excluded.content_hash,seq=excluded.seq,lifecycle_state=excluded.lifecycle_state,sync_state=excluded.sync_state,business_state=excluded.business_state,schema_version=excluded.schema_version,oss_refs=excluded.oss_refs,rag_refs=excluded.rag_refs`
		} else {
			query += ` ON CONFLICT(id) DO NOTHING`
		}
		result, err = s.db.ExecContext(ctx, query, e.ID, e.EntityType, e.TenantID, nullStr(e.SourceID), identity, props, inlineValues, featureRefs, nullStr(e.SchemaReleaseRef), e.ContentHash, e.Seq, e.LifecycleState, e.SyncState, e.BusinessState, e.SchemaVersion, ossRefs, ragRefs)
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

// GetRelation 与 mysql 版保持一致地保留了 SELECT discovery_mode 列（PutRelation/QueryRelations 不查它）。
// 这是 mysql 包里既有的不一致，镜像移植原样保留，不在 sqlite 侧擅自修正。
func (s *RegistryStore) GetRelation(ctx context.Context, id string) (*registry.RelationInstance, error) {
	row := s.db.QueryRowContext(ctx, "SELECT relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,confidence,run_id,review_state,lifecycle_state,schema_version,provenance_refs FROM entity_relation WHERE relation_id=?", id)
	return scanRelation(row)
}

func (s *RegistryStore) PutRelation(ctx context.Context, r *registry.RelationInstance) error {
	if r.ID == "" {
		r.ID = registry.ComputeScopedRelationID(r.RelationType, r.FromEntityID, r.ToEntityID, r.IdentityProps, r.Props)
	}
	props, _ := json.Marshal(r.Props)
	refs, _ := json.Marshal(r.ProvenanceRefs)
	// PutRelation 不写 effective_from，该列取 DEFAULT datetime('now')；故同 relation_id 重写时
	// 仅 PK(relation_id) 冲突，UNIQUE(from_entity_id,relation_type,to_entity_id,effective_from) 因新时间戳不触发。
	// ON CONFLICT 目标锁定 PK relation_id，与 mysql ON DUPLICATE KEY 在此场景下的实际行为等价。
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO entity_relation (relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,confidence,run_id,review_state,lifecycle_state,schema_version,provenance_refs)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		 ON CONFLICT(relation_id) DO UPDATE SET properties=excluded.properties,confidence=excluded.confidence,run_id=excluded.run_id,review_state=excluded.review_state,lifecycle_state=excluded.lifecycle_state,schema_version=excluded.schema_version,provenance_refs=excluded.provenance_refs`,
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
	var identityJSON, propsJSON, inlineValuesJSON, featureRefsJSON []byte
	var ossRefsJSON, ragRefsJSON []byte
	var sourceID, bizState, schemaReleaseRef sql.NullString
	err := row.Scan(&e.ID, &e.EntityType, &e.TenantID, &sourceID, &identityJSON, &propsJSON, &inlineValuesJSON, &featureRefsJSON, &schemaReleaseRef, &e.ContentHash, &e.Seq, &e.LifecycleState, &e.SyncState, &bizState, &e.SchemaVersion, &ossRefsJSON, &ragRefsJSON)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(identityJSON, &e.IdentityFields)
	if err := e.DecodeStoredValues(propsJSON, inlineValuesJSON); err != nil {
		return nil, err
	}
	json.Unmarshal(featureRefsJSON, &e.FeatureRefs)
	json.Unmarshal(ossRefsJSON, &e.OSSRefs)
	json.Unmarshal(ragRefsJSON, &e.RagRefs)
	e.BusinessState = bizState.String
	e.SourceID = sourceID.String
	e.SchemaReleaseRef = schemaReleaseRef.String
	e.NormalizeFeatureStorage()
	return &e, nil
}

func scanEntityRows(rows *sql.Rows) (*registry.Entity, error) {
	var e registry.Entity
	var identityJSON, propsJSON, inlineValuesJSON, featureRefsJSON []byte
	var ossRefsJSON, ragRefsJSON []byte
	var sourceID, bizState, schemaReleaseRef sql.NullString
	err := rows.Scan(&e.ID, &e.EntityType, &e.TenantID, &sourceID, &identityJSON, &propsJSON, &inlineValuesJSON, &featureRefsJSON, &schemaReleaseRef, &e.ContentHash, &e.Seq, &e.LifecycleState, &e.SyncState, &bizState, &e.SchemaVersion, &ossRefsJSON, &ragRefsJSON)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(identityJSON, &e.IdentityFields)
	if err := e.DecodeStoredValues(propsJSON, inlineValuesJSON); err != nil {
		return nil, err
	}
	json.Unmarshal(featureRefsJSON, &e.FeatureRefs)
	json.Unmarshal(ossRefsJSON, &e.OSSRefs)
	json.Unmarshal(ragRefsJSON, &e.RagRefs)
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
	json.Unmarshal(refsJSON, &relation.ProvenanceRefs)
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
	json.Unmarshal(refsJSON, &relation.ProvenanceRefs)
	relation.Confidence = relationConfidence(confidence)
	relation.RunID = runID.String
	relation.ReviewState = reviewState.String
	return &relation, nil
}

// UpdateBusinessState 更新实体业务状态并记录迁移历史。
func (s *RegistryStore) UpdateBusinessState(ctx context.Context, entityID, entityType, fromState, toState, changedBy string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "UPDATE entity SET business_state=? WHERE id=?", toState, entityID)
	if err != nil {
		return fmt.Errorf("update business_state: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		"INSERT INTO entity_state_history (entity_id, entity_type, from_state, to_state, changed_by) VALUES (?,?,?,?,?)",
		entityID, entityType, fromState, toState, changedBy)
	if err != nil {
		return fmt.Errorf("insert state history: %w", err)
	}

	return tx.Commit()
}

// QueryStateHistory 查询实体的业务状态迁移历史（按时间倒序）。
func (s *RegistryStore) QueryStateHistory(ctx context.Context, entityID string, limit int) ([]StateHistoryRecord, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, entity_id, entity_type, from_state, to_state, changed_at, changed_by FROM entity_state_history WHERE entity_id=? ORDER BY changed_at DESC LIMIT ?",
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
	return result, nil
}

// StateHistoryRecord 业务状态迁移记录
type StateHistoryRecord struct {
	ID         int64
	EntityID   string
	EntityType string
	FromState  string
	ToState    string
	ChangedAt  string
	ChangedBy  string
}
