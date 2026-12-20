package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"dintal.io/ontology/fact"
)

type FactStore struct{ db *sql.DB }

var _ fact.Store = (*FactStore)(nil)
var _ fact.StatementStore = (*FactStore)(nil)

func NewFactStore(db *sql.DB) *FactStore { return &FactStore{db: db} }

func (s *FactStore) Append(ctx context.Context, f *fact.Assertion) error {
	f.Normalize()
	if err := f.Validate(); err != nil {
		return err
	}
	if f.RecordedAt.IsZero() {
		f.RecordedAt = time.Now().UTC()
	}
	value, err := json.Marshal(f.Value)
	if err != nil {
		return fmt.Errorf("fact value: %w", err)
	}
	sources, _ := json.Marshal(f.SourceRefs)
	evidence, _ := json.Marshal(f.EvidenceRefs)
	_, err = s.db.ExecContext(ctx, `INSERT INTO fact_assertion
		(id,tenant_id,graph_ref,layer,object_ref,property_ref,value_json,value_kind,valid_from,valid_to,recorded_at,source_refs,evidence_refs,status,supersedes_id,content_digest)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, f.ID, f.TenantID, f.GraphRef, f.Layer, f.ObjectRef, f.PropertyRef, value, f.ValueKind,
		f.ValidFrom, f.ValidTo, f.RecordedAt, sources, evidence, f.Status, f.SupersedesID, f.ContentDigest)
	return err
}

func (s *FactStore) History(ctx context.Context, tenantID, objectRef, propertyRef string) ([]fact.Assertion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,tenant_id,graph_ref,layer,object_ref,property_ref,value_json,value_kind,valid_from,valid_to,recorded_at,source_refs,evidence_refs,status,supersedes_id,content_digest
		FROM fact_assertion WHERE tenant_id=? AND graph_ref=? AND layer=? AND object_ref=? AND property_ref=? ORDER BY recorded_at,id`, tenantID, "default", fact.LayerABox, objectRef, propertyRef)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []fact.Assertion
	for rows.Next() {
		var f fact.Assertion
		var value, sources, evidence []byte
		var validFrom, recordedAt string
		var validTo sql.NullString
		if err := rows.Scan(&f.ID, &f.TenantID, &f.GraphRef, &f.Layer, &f.ObjectRef, &f.PropertyRef, &value, &f.ValueKind, &validFrom, &validTo, &recordedAt, &sources, &evidence, &f.Status, &f.SupersedesID, &f.ContentDigest); err != nil {
			return nil, err
		}
		var err error
		f.ValidFrom, err = parseFactTime(validFrom)
		if err != nil {
			return nil, err
		}
		f.RecordedAt, err = parseFactTime(recordedAt)
		if err != nil {
			return nil, err
		}
		if validTo.Valid && validTo.String != "" {
			parsed, err := parseFactTime(validTo.String)
			if err != nil {
				return nil, err
			}
			f.ValidTo = &parsed
		}
		if err := json.Unmarshal(value, &f.Value); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(sources, &f.SourceRefs)
		_ = json.Unmarshal(evidence, &f.EvidenceRefs)
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *FactStore) At(ctx context.Context, tenantID, objectRef, propertyRef string, at time.Time) (*fact.Assertion, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,tenant_id,graph_ref,layer,object_ref,property_ref,value_json,value_kind,valid_from,valid_to,recorded_at,source_refs,evidence_refs,status,supersedes_id,content_digest
		FROM fact_assertion WHERE tenant_id=? AND graph_ref=? AND layer=? AND object_ref=? AND property_ref=?
		AND valid_from <= ? AND (valid_to IS NULL OR valid_to > ?)
		ORDER BY valid_from DESC, recorded_at DESC, id DESC LIMIT 1`, tenantID, "default", fact.LayerABox, objectRef, propertyRef, at, at)
	var f fact.Assertion
	var value, sources, evidence []byte
	var validFrom, recordedAt string
	var validTo sql.NullString
	if err := row.Scan(&f.ID, &f.TenantID, &f.GraphRef, &f.Layer, &f.ObjectRef, &f.PropertyRef, &value, &f.ValueKind, &validFrom, &validTo, &recordedAt, &sources, &evidence, &f.Status, &f.SupersedesID, &f.ContentDigest); err != nil {
		return nil, err
	}
	var err error
	f.ValidFrom, err = parseFactTime(validFrom)
	if err != nil {
		return nil, err
	}
	f.RecordedAt, err = parseFactTime(recordedAt)
	if err != nil {
		return nil, err
	}
	if validTo.Valid && validTo.String != "" {
		parsed, err := parseFactTime(validTo.String)
		if err != nil {
			return nil, err
		}
		f.ValidTo = &parsed
	}
	if err := json.Unmarshal(value, &f.Value); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(sources, &f.SourceRefs)
	_ = json.Unmarshal(evidence, &f.EvidenceRefs)
	return &f, nil
}

// QueryStatements returns a graph slice across TBox and ABox without exposing
// SQL details to Foundry. Empty graph filters mean any graph/layer.
func (s *FactStore) QueryStatements(ctx context.Context, q fact.StatementQuery) ([]fact.Assertion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,tenant_id,graph_ref,layer,object_ref,property_ref,value_json,value_kind,valid_from,valid_to,recorded_at,source_refs,evidence_refs,status,supersedes_id,content_digest
		FROM fact_assertion
		WHERE tenant_id=? AND (?='' OR graph_ref=?) AND (?='' OR layer=?) AND (?='' OR object_ref=?) AND (?='' OR property_ref=?)
		ORDER BY recorded_at,id`, q.TenantID, q.GraphRef, q.GraphRef, q.Layer, q.Layer, q.SubjectRef, q.SubjectRef, q.PredicateRef, q.PredicateRef)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []fact.Assertion
	for rows.Next() {
		var f fact.Assertion
		var value, sources, evidence []byte
		var validFrom, recordedAt string
		var validTo sql.NullString
		if err := rows.Scan(&f.ID, &f.TenantID, &f.GraphRef, &f.Layer, &f.ObjectRef, &f.PropertyRef, &value, &f.ValueKind, &validFrom, &validTo, &recordedAt, &sources, &evidence, &f.Status, &f.SupersedesID, &f.ContentDigest); err != nil {
			return nil, err
		}
		f.ValidFrom, err = parseFactTime(validFrom)
		if err != nil {
			return nil, err
		}
		f.RecordedAt, err = parseFactTime(recordedAt)
		if err != nil {
			return nil, err
		}
		if validTo.Valid && validTo.String != "" {
			parsed, err := parseFactTime(validTo.String)
			if err != nil {
				return nil, err
			}
			f.ValidTo = &parsed
		}
		if err := json.Unmarshal(value, &f.Value); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(sources, &f.SourceRefs)
		_ = json.Unmarshal(evidence, &f.EvidenceRefs)
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *FactStore) RecordChange(ctx context.Context, change *fact.Change) error {
	if change.ID == "" || change.FactID == "" || change.Actor == "" {
		return fmt.Errorf("fact change: id, fact_id and actor are required")
	}
	if change.RecordedAt.IsZero() {
		change.RecordedAt = time.Now().UTC()
	}
	evidence, _ := json.Marshal(change.EvidenceRefs)
	_, err := s.db.ExecContext(ctx, `INSERT INTO fact_change (id,fact_id,previous_id,reason,actor,recorded_at,evidence_refs) VALUES (?,?,?,?,?,?,?)`, change.ID, change.FactID, change.PreviousID, change.Reason, change.Actor, change.RecordedAt, evidence)
	return err
}

func (s *FactStore) Changes(ctx context.Context, factID string) ([]fact.Change, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,fact_id,previous_id,reason,actor,recorded_at,evidence_refs FROM fact_change WHERE fact_id=? ORDER BY recorded_at,id`, factID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []fact.Change
	for rows.Next() {
		var c fact.Change
		var recorded string
		var evidence []byte
		if err := rows.Scan(&c.ID, &c.FactID, &c.PreviousID, &c.Reason, &c.Actor, &recorded, &evidence); err != nil {
			return nil, err
		}
		c.RecordedAt, err = parseFactTime(recorded)
		if err != nil {
			return nil, err
		}
		_ = json.Unmarshal(evidence, &c.EvidenceRefs)
		out = append(out, c)
	}
	return out, rows.Err()
}

func parseFactTime(value string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05 -0700 MST", "2006-01-02 15:04:05", time.DateOnly} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid fact time %q", value)
}
