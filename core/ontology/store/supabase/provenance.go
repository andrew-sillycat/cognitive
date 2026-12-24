package supabase

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
)

type ProvenanceStore struct {
	db *sql.DB
}

func NewProvenanceStore(db *sql.DB) *ProvenanceStore {
	return &ProvenanceStore{db: db}
}

func (s *ProvenanceStore) Record(ctx context.Context, p *provenance.Provenance) error {
	originJSON, _ := json.Marshal(p.Origin)
	derivJSON, _ := json.Marshal(p.Derivation)
	return pgQueryRow(ctx, s.db,
		`INSERT INTO entity_provenance (entity_id,property_name,origin,derivation) VALUES (?,?,?,?) RETURNING id`,
		p.EntityID, p.PropertyName, originJSON, derivJSON,
	).Scan(&p.ID)
}

func (s *ProvenanceStore) RecordMutation(ctx context.Context, m *provenance.Mutation) error {
	prevJSON, _ := json.Marshal(m.PreviousValue)
	newJSON, _ := json.Marshal(m.NewValue)
	return pgQueryRow(ctx, s.db,
		`INSERT INTO provenance_mutation (provenance_id,mutation_type,actor,previous_value,new_value,reason,evidence) VALUES (?,?,?,?,?,?,?) RETURNING id`,
		m.ProvenanceID, m.MutationType, m.Actor, prevJSON, newJSON, m.Reason, m.Evidence,
	).Scan(&m.ID)
}

func (s *ProvenanceStore) GetByEntity(ctx context.Context, entityID string) ([]*provenance.Provenance, error) {
	rows, err := pgQuery(ctx, s.db,
		"SELECT id,entity_id,property_name,origin,derivation FROM entity_provenance WHERE entity_id=?", entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*provenance.Provenance
	for rows.Next() {
		var p provenance.Provenance
		var originJSON, derivJSON []byte
		if err := rows.Scan(&p.ID, &p.EntityID, &p.PropertyName, &originJSON, &derivJSON); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(originJSON, &p.Origin)
		_ = json.Unmarshal(derivJSON, &p.Derivation)
		result = append(result, &p)
	}
	return result, rows.Err()
}

func (s *ProvenanceStore) GetByProperty(ctx context.Context, entityID, propertyName string) (*provenance.Provenance, error) {
	row := pgQueryRow(ctx, s.db,
		"SELECT id,entity_id,property_name,origin,derivation FROM entity_provenance WHERE entity_id=? AND property_name=?", entityID, propertyName)
	var p provenance.Provenance
	var originJSON, derivJSON []byte
	if err := row.Scan(&p.ID, &p.EntityID, &p.PropertyName, &originJSON, &derivJSON); err != nil {
		return nil, nil
	}
	_ = json.Unmarshal(originJSON, &p.Origin)
	_ = json.Unmarshal(derivJSON, &p.Derivation)
	return &p, nil
}

func (s *ProvenanceStore) ListMutations(ctx context.Context, provenanceID int64) ([]*provenance.Mutation, error) {
	rows, err := pgQuery(ctx, s.db,
		"SELECT id,provenance_id,mutation_type,actor,COALESCE(reason,''),COALESCE(evidence,'') FROM provenance_mutation WHERE provenance_id=?", provenanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*provenance.Mutation
	for rows.Next() {
		var m provenance.Mutation
		if err := rows.Scan(&m.ID, &m.ProvenanceID, &m.MutationType, &m.Actor, &m.Reason, &m.Evidence); err != nil {
			return nil, err
		}
		result = append(result, &m)
	}
	return result, rows.Err()
}
