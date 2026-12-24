package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

const timeLayoutMicro = "2006-01-02T15:04:05.000000Z"

func formatMicroUTC(t time.Time) string {
	return t.UTC().Truncate(time.Microsecond).Format(timeLayoutMicro)
}

func parseMicroUTC(raw string) (time.Time, error) {
	for _, layout := range []string{timeLayoutMicro, time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid sqlite timestamp %q", raw)
}

func nullStr(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

type RegistryStore struct {
	db *sql.DB
}

var (
	_ registry.RegistryStore = (*RegistryStore)(nil)
	_ registry.RelationStore = (*RegistryStore)(nil)
	_ query.RelationSource   = (*RegistryStore)(nil)
)

func NewRegistryStore(db *sql.DB) *RegistryStore {
	return &RegistryStore{db: db}
}

func (s *RegistryStore) Get(ctx context.Context, id string) (*registry.Entity, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id,entity_type,tenant_id,source_id,identity_fields,props,inline_values,feature_refs,schema_release_ref,content_hash,seq,lifecycle_state,sync_state,business_state,schema_version,oss_refs,rag_refs FROM entity WHERE id=?`,
		id,
	)
	return scanEntity(row)
}

func (s *RegistryStore) Put(ctx context.Context, e *registry.Entity) error {
	if e == nil {
		return fmt.Errorf("nil entity")
	}
	e.NormalizeFeatureStorage()
	lifecycle := e.LifecycleState
	if lifecycle == "" {
		lifecycle = registry.LifecycleActive
	}
	schemaVer := e.SchemaVersion
	if schemaVer == "" {
		schemaVer = "1.0"
	}
	identity, _ := json.Marshal(e.IdentityFields)
	props, _ := json.Marshal(e.Props)
	inlineValues, _ := json.Marshal(e.InlineValues)
	featureRefs, _ := json.Marshal(e.FeatureRefs)
	ossRefs, _ := json.Marshal(e.OSSRefs)
	ragRefs, _ := json.Marshal(e.RagRefs)
	now := formatMicroUTC(time.Now())
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO entity (id,entity_type,tenant_id,source_id,identity_fields,props,inline_values,feature_refs,schema_release_ref,content_hash,seq,lifecycle_state,sync_state,business_state,schema_version,oss_refs,rag_refs,created_at,updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		 ON CONFLICT(id) DO UPDATE SET
		   source_id=excluded.source_id,
		   identity_fields=excluded.identity_fields,
		   props=excluded.props,
		   inline_values=excluded.inline_values,
		   feature_refs=excluded.feature_refs,
		   schema_release_ref=excluded.schema_release_ref,
		   content_hash=excluded.content_hash,
		   seq=excluded.seq,
		   instance_rev=entity.instance_rev+1,
		   lifecycle_state=excluded.lifecycle_state,
		   sync_state=excluded.sync_state,
		   business_state=excluded.business_state,
		   schema_version=excluded.schema_version,
		   oss_refs=excluded.oss_refs,
		   rag_refs=excluded.rag_refs,
		   updated_at=excluded.updated_at`,
		e.ID, e.EntityType, e.TenantID, nullStr(e.SourceID),
		string(identity), string(props), string(inlineValues), string(featureRefs),
		nullStr(e.SchemaReleaseRef), e.ContentHash, e.Seq, lifecycle, e.SyncState,
		nullStr(e.BusinessState), schemaVer, string(ossRefs), string(ragRefs), now, now,
	)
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
	q := `SELECT id,entity_type,tenant_id,source_id,identity_fields,props,inline_values,feature_refs,schema_release_ref,content_hash,seq,lifecycle_state,sync_state,business_state,schema_version,oss_refs,rag_refs FROM entity WHERE 1=1`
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
	if filter.AfterID != nil {
		q += " AND id>?"
		args = append(args, *filter.AfterID)
	}
	q += " ORDER BY id"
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
		e, err := scanEntity(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (s *RegistryStore) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM entity WHERE id=?", id)
	return err
}

func (s *RegistryStore) GetRelation(ctx context.Context, id string) (*registry.RelationInstance, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,confidence,run_id,review_state,lifecycle_state,schema_version,provenance_refs,effective_from,effective_to FROM entity_relation WHERE relation_id=?`,
		id,
	)
	return scanRelation(row)
}

func (s *RegistryStore) PutRelation(ctx context.Context, r *registry.RelationInstance) error {
	if r == nil {
		return fmt.Errorf("nil relation")
	}
	if r.ID == "" {
		r.ID = registry.ComputeScopedRelationID(r.RelationType, r.FromEntityID, r.ToEntityID, r.IdentityProps, r.Props)
	}
	lifecycle := r.LifecycleState
	if lifecycle == "" {
		lifecycle = registry.LifecycleActive
	}
	schemaVer := r.SchemaVersion
	if schemaVer == "" {
		schemaVer = "1.0"
	}
	props, err := json.Marshal(r.Props)
	if err != nil {
		return err
	}
	refs, _ := json.Marshal(r.ProvenanceRefs)
	from, until, err := r.WriteInterval(time.Now())
	if err != nil {
		return err
	}
	var untilArg any
	if until != nil {
		untilArg = formatMicroUTC(*until)
	}
	preserveInterval := r.EffectiveFrom.IsZero()
	result, err := s.db.ExecContext(ctx,
		`INSERT INTO entity_relation (relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,confidence,run_id,review_state,lifecycle_state,schema_version,provenance_refs,effective_from,effective_to,created_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		 ON CONFLICT(relation_id) DO UPDATE SET
		   properties=excluded.properties,
		   confidence=excluded.confidence,
		   run_id=excluded.run_id,
		   review_state=excluded.review_state,
		   lifecycle_state=excluded.lifecycle_state,
		   schema_version=excluded.schema_version,
		   provenance_refs=excluded.provenance_refs,
		   instance_rev=entity_relation.instance_rev+1,
		   effective_from=CASE WHEN ? THEN entity_relation.effective_from ELSE excluded.effective_from END,
		   effective_to=CASE WHEN ? THEN entity_relation.effective_to ELSE excluded.effective_to END
		 WHERE entity_relation.tenant_id=excluded.tenant_id
		   AND entity_relation.from_entity_id=excluded.from_entity_id
		   AND entity_relation.to_entity_id=excluded.to_entity_id
		   AND entity_relation.relation_type=excluded.relation_type`,
		r.ID, r.TenantID, r.FromEntityID, r.RelationType, r.ToEntityID,
		string(props), r.Confidence, nullStr(r.RunID), nullStr(r.ReviewState),
		lifecycle, schemaVer, string(refs), formatMicroUTC(from), untilArg, formatMicroUTC(time.Now()),
		preserveInterval, preserveInterval,
	)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return fmt.Errorf("relation identity conflict")
	}
	return nil
}

func (s *RegistryStore) QueryRelations(ctx context.Context, filter registry.RelationFilter) ([]*registry.RelationInstance, error) {
	q := `SELECT relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,confidence,run_id,review_state,lifecycle_state,schema_version,provenance_refs,effective_from,effective_to FROM entity_relation WHERE 1=1`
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
	q += " ORDER BY relation_id"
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
		rel, err := scanRelation(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, rel)
	}
	return result, rows.Err()
}

// ReadRelations implements query.RelationSource on SQLite with the exact same
// catalog, tenant, active+approved half-open temporal predicate, UseNumber()
// integer fidelity, and relation-owned provenance check as Supabase.
func (s *RegistryStore) ReadRelations(ctx context.Context, p query.RelationPlan) ([]query.Link, error) {
	f, limit, evidence := p.Selection, p.Limit, p.Evidence
	if s == nil || s.db == nil || strings.TrimSpace(p.Tenant) == "" || f.At.IsZero() || limit <= 0 || limit > 10002 {
		return nil, query.ErrInvalid
	}
	if f.Direction != "out" && f.Direction != "in" && f.Direction != "both" {
		return nil, query.ErrInvalid
	}
	filter, args, empty := sqliteRelationFilter(p)
	if empty {
		return nil, nil
	}
	stmt := `SELECT rel.relation_id,rel.relation_type,rel.from_entity_id,rel.to_entity_id,COALESCE(rel.properties,''),
 COALESCE(rel.run_id,''),COALESCE(rel.confidence,0),COALESCE(rel.provenance_refs,''),rel.effective_from,rel.effective_to,
 src.entity_type,dst.entity_type` + filter + ` ORDER BY rel.relation_id LIMIT ?`
	rows, err := s.db.QueryContext(ctx, stmt, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []query.Link
	for rows.Next() {
		var item query.Link
		r := &item.Relation
		var propsRaw, refsRaw, fromRaw string
		var untilRaw sql.NullString
		if err := rows.Scan(
			&r.ID, &r.RelationType, &r.FromEntityID, &r.ToEntityID, &propsRaw,
			&r.RunID, &r.Confidence, &refsRaw, &fromRaw, &untilRaw,
			&item.FromType, &item.ToType,
		); err != nil {
			return nil, err
		}
		fromTime, err := parseMicroUTC(fromRaw)
		if err != nil {
			return nil, err
		}
		r.EffectiveFrom = fromTime
		if untilRaw.Valid && untilRaw.String != "" {
			toTime, err := parseMicroUTC(untilRaw.String)
			if err != nil {
				return nil, err
			}
			r.EffectiveTo = &toTime
		}
		r.TenantID = p.Tenant
		r.ReviewState = registry.ReviewApproved
		r.LifecycleState = registry.LifecycleActive
		if propsRaw != "" && propsRaw != "null" {
			dec := json.NewDecoder(strings.NewReader(propsRaw))
			dec.UseNumber()
			if err := dec.Decode(&r.Props); err != nil {
				return nil, err
			}
		}
		if refsRaw != "" && refsRaw != "null" {
			if err := json.Unmarshal([]byte(refsRaw), &r.ProvenanceRefs); err != nil {
				return nil, err
			}
		}
		item.Evidence = []query.LinkSource{}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if evidence && len(out) > 0 {
		for i := range out {
			refs := out[i].Relation.ProvenanceRefs
			if len(refs) == 0 {
				continue
			}
			srcs, err := s.loadOwnedRelationEvidence(ctx, out[i].Relation.ID, refs)
			if err != nil {
				return nil, err
			}
			out[i].Evidence = srcs
		}
	}
	return out, nil
}

func (s *RegistryStore) loadOwnedRelationEvidence(ctx context.Context, relationID string, refs []int64) ([]query.LinkSource, error) {
	placeholders := inPlaceholders(len(refs))
	args := make([]any, 0, 1+len(refs))
	args = append(args, relationID)
	for _, id := range refs {
		args = append(args, id)
	}
	// Never trust a provenance_id alone: enforce p.entity_id = relationID so a
	// forged cross-relation reference cannot read another edge's document anchor.
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,origin FROM entity_provenance WHERE entity_id=? AND id IN (`+placeholders+`) ORDER BY id`,
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []query.LinkSource{}
	for rows.Next() {
		var id int64
		var originRaw string
		if err := rows.Scan(&id, &originRaw); err != nil {
			return nil, err
		}
		var origin struct {
			SourceID   string `json:"source_id"`
			RawItemID  string `json:"raw_item_id"`
			Locator    string `json:"evidence_location"`
		}
		if err := json.Unmarshal([]byte(originRaw), &origin); err != nil {
			return nil, err
		}
		out = append(out, query.LinkSource{
			ID:         id,
			SourceID:   origin.SourceID,
			DocumentID: origin.RawItemID,
			Locator:    origin.Locator,
		})
	}
	return out, rows.Err()
}

// RelationBoundary reports authorized in-scope anchor IDs that have an eligible
// link crossing outside ids, matching query.RelationBoundary on Supabase so
// local Claw subset downloads mark partial scope completeness without leaking
// external endpoint identifiers.
func (s *RegistryStore) RelationBoundary(ctx context.Context, tenant string, catalog query.Catalog, ids []string, kind string, at time.Time) ([]string, error) {
	if s == nil || s.db == nil || tenant == "" || catalog == nil || at.IsZero() || kind == "" || len(ids) == 0 {
		return nil, query.ErrInvalid
	}
	filter, filterArgs, empty := sqliteRelationFilter(query.RelationPlan{
		Tenant:  tenant,
		Catalog: catalog,
		Selection: query.RelationSelection{
			Direction:     "both",
			ObjectIDs:     ids,
			At:            at,
			RelationTypes: []string{kind},
		},
	})
	if empty {
		return nil, nil
	}
	ph := inPlaceholders(len(ids))
	idArgs := toAnySlice(ids)
	stmt := `SELECT DISTINCT CASE WHEN rel.from_entity_id IN (` + ph + `) THEN rel.from_entity_id ELSE rel.to_entity_id END` +
		filter +
		` AND ((rel.from_entity_id IN (` + ph + `)) <> (rel.to_entity_id IN (` + ph + `))) ORDER BY 1`
	args := make([]any, 0, len(idArgs)*3+len(filterArgs))
	args = append(args, idArgs...)
	args = append(args, filterArgs...)
	args = append(args, idArgs...)
	args = append(args, idArgs...)

	rows, err := s.db.QueryContext(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func sqliteRelationFilter(p query.RelationPlan) (string, []any, bool) {
	f := p.Selection
	at := formatMicroUTC(f.At)
	stmt := ` FROM entity_relation rel
 JOIN entity src ON src.id=rel.from_entity_id AND src.tenant_id=rel.tenant_id AND src.lifecycle_state='active'
 JOIN entity dst ON dst.id=rel.to_entity_id AND dst.tenant_id=rel.tenant_id AND dst.lifecycle_state='active'
 WHERE rel.tenant_id=? AND rel.lifecycle_state='active' AND rel.review_state='approved'
 AND rel.effective_from<=? AND (rel.effective_to IS NULL OR rel.effective_to>?)`
	args := []any{p.Tenant, at, at}

	if f.Within != nil {
		if len(f.Within) == 0 {
			return "", nil, true
		}
		ph := inPlaceholders(len(f.Within))
		wArgs := toAnySlice(f.Within)
		stmt += ` AND rel.from_entity_id IN (` + ph + `) AND rel.to_entity_id IN (` + ph + `)`
		args = append(args, wArgs...)
		args = append(args, wArgs...)
	}
	if p.Catalog != nil {
		var triples []string
		for name, t := range p.Catalog {
			for _, l := range t.Links {
				if l.Direction != "outgoing" || (f.RelationTypes != nil && !slices.Contains(f.RelationTypes, l.RelationType)) {
					continue
				}
				triples = append(triples, "(src.entity_type=? AND rel.relation_type=? AND dst.entity_type=?)")
				args = append(args, name, l.RelationType, l.TargetType)
			}
		}
		if len(triples) == 0 {
			return "", nil, true
		}
		stmt += " AND (" + strings.Join(triples, " OR ") + ")"
	}
	if f.RelationIDs != nil {
		if len(f.RelationIDs) == 0 {
			return "", nil, true
		}
		stmt += ` AND rel.relation_id IN (` + inPlaceholders(len(f.RelationIDs)) + `)`
		args = append(args, toAnySlice(f.RelationIDs)...)
	}
	if f.RelationTypes != nil {
		if len(f.RelationTypes) == 0 {
			return "", nil, true
		}
		stmt += ` AND rel.relation_type IN (` + inPlaceholders(len(f.RelationTypes)) + `)`
		args = append(args, toAnySlice(f.RelationTypes)...)
	}
	if f.ObjectIDs != nil || f.EntityTypes != nil || f.TargetType != "" {
		if (f.ObjectIDs != nil && len(f.ObjectIDs) == 0) || (f.EntityTypes != nil && len(f.EntityTypes) == 0) {
			return "", nil, true
		}
		side := func(idCol, anchor, other string) string {
			var tests []string
			if f.ObjectIDs != nil {
				tests = append(tests, idCol+` IN (`+inPlaceholders(len(f.ObjectIDs))+`)`)
				args = append(args, toAnySlice(f.ObjectIDs)...)
			}
			if f.EntityTypes != nil {
				tests = append(tests, anchor+`.entity_type IN (`+inPlaceholders(len(f.EntityTypes))+`)`)
				args = append(args, toAnySlice(f.EntityTypes)...)
			}
			if f.TargetType != "" {
				tests = append(tests, other+`.entity_type=?`)
				args = append(args, f.TargetType)
			}
			return "(" + strings.Join(tests, " AND ") + ")"
		}
		var where []string
		if f.Direction != "in" {
			where = append(where, side("rel.from_entity_id", "src", "dst"))
		}
		if f.Direction != "out" {
			where = append(where, side("rel.to_entity_id", "dst", "src"))
		}
		stmt += " AND (" + strings.Join(where, " OR ") + ")"
	}
	return stmt, args, false
}

func inPlaceholders(n int) string {
	if n <= 0 {
		return "NULL"
	}
	return "?" + strings.Repeat(",?", n-1)
}

func toAnySlice(items []string) []any {
	out := make([]any, len(items))
	for i, s := range items {
		out[i] = s
	}
	return out
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEntity(row rowScanner) (*registry.Entity, error) {
	var e registry.Entity
	var identityJSON, propsJSON string
	var inlineValuesJSON, featureRefsJSON, ossRefsJSON, ragRefsJSON sql.NullString
	var sourceID, bizState, schemaReleaseRef sql.NullString
	err := row.Scan(
		&e.ID, &e.EntityType, &e.TenantID, &sourceID,
		&identityJSON, &propsJSON, &inlineValuesJSON, &featureRefsJSON,
		&schemaReleaseRef, &e.ContentHash, &e.Seq, &e.LifecycleState,
		&e.SyncState, &bizState, &e.SchemaVersion, &ossRefsJSON, &ragRefsJSON,
	)
	if err != nil {
		return nil, err
	}
	_ = decodeJSONUseNumber(identityJSON, &e.IdentityFields)
	_ = decodeJSONUseNumber(propsJSON, &e.Props)
	if inlineValuesJSON.Valid {
		_ = decodeJSONUseNumber(inlineValuesJSON.String, &e.InlineValues)
	}
	if featureRefsJSON.Valid {
		_ = decodeJSONUseNumber(featureRefsJSON.String, &e.FeatureRefs)
	}
	if ossRefsJSON.Valid {
		_ = json.Unmarshal([]byte(ossRefsJSON.String), &e.OSSRefs)
	}
	if ragRefsJSON.Valid {
		_ = json.Unmarshal([]byte(ragRefsJSON.String), &e.RagRefs)
	}
	e.BusinessState = bizState.String
	e.SourceID = sourceID.String
	e.SchemaReleaseRef = schemaReleaseRef.String
	e.NormalizeFeatureStorage()
	return &e, nil
}

func scanRelation(row rowScanner) (*registry.RelationInstance, error) {
	var relation registry.RelationInstance
	var propsJSON, refsJSON, runID, reviewState, untilRaw sql.NullString
	var fromRaw string
	var confidence sql.NullFloat64
	err := row.Scan(
		&relation.ID, &relation.TenantID, &relation.FromEntityID, &relation.RelationType,
		&relation.ToEntityID, &propsJSON, &confidence, &runID, &reviewState,
		&relation.LifecycleState, &relation.SchemaVersion, &refsJSON, &fromRaw, &untilRaw,
	)
	if err != nil {
		return nil, err
	}
	fromTime, err := parseMicroUTC(fromRaw)
	if err != nil {
		return nil, err
	}
	relation.EffectiveFrom = fromTime
	if untilRaw.Valid && untilRaw.String != "" {
		toTime, err := parseMicroUTC(untilRaw.String)
		if err != nil {
			return nil, err
		}
		relation.EffectiveTo = &toTime
	}
	if propsJSON.Valid {
		_ = decodeJSONUseNumber(propsJSON.String, &relation.Props)
	}
	if refsJSON.Valid {
		_ = json.Unmarshal([]byte(refsJSON.String), &relation.ProvenanceRefs)
	}
	if !confidence.Valid {
		relation.Confidence = 1.0
	} else {
		relation.Confidence = confidence.Float64
	}
	relation.RunID = runID.String
	relation.ReviewState = reviewState.String
	return &relation, nil
}

func decodeJSONUseNumber(raw string, target any) error {
	if raw == "" || raw == "null" {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.UseNumber()
	return dec.Decode(target)
}
