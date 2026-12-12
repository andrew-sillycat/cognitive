package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"

	"dintal.io/ontology/provenance"
)

// ProvenanceStore 镜像 mysql/provenance.go，无 MySQL 专有 DML，逐字搬运。
type ProvenanceStore struct {
	db *sql.DB
}

func NewProvenanceStore(db *sql.DB) *ProvenanceStore {
	return &ProvenanceStore{db: db}
}

func (s *ProvenanceStore) Record(ctx context.Context, p *provenance.Provenance) error {
	originJSON, _ := json.Marshal(p.Origin)
	derivJSON, _ := json.Marshal(p.Derivation)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO entity_provenance (entity_id,property_name,origin,derivation) VALUES (?,?,?,?)`,
		p.EntityID, p.PropertyName, originJSON, derivJSON)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	p.ID = id
	return nil
}

func (s *ProvenanceStore) RecordMutation(ctx context.Context, m *provenance.Mutation) error {
	prevJSON, _ := json.Marshal(m.PreviousValue)
	newJSON, _ := json.Marshal(m.NewValue)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO provenance_mutation (provenance_id,mutation_type,actor,previous_value,new_value,reason,evidence) VALUES (?,?,?,?,?,?,?)`,
		m.ProvenanceID, m.MutationType, m.Actor, prevJSON, newJSON, m.Reason, m.Evidence)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	m.ID = id
	return nil
}

func (s *ProvenanceStore) GetByEntity(ctx context.Context, entityID string) ([]*provenance.Provenance, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id,entity_id,property_name,origin,derivation FROM entity_provenance WHERE entity_id=?", entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*provenance.Provenance
	for rows.Next() {
		var p provenance.Provenance
		var originJSON, derivJSON []byte
		rows.Scan(&p.ID, &p.EntityID, &p.PropertyName, &originJSON, &derivJSON)
		json.Unmarshal(originJSON, &p.Origin)
		json.Unmarshal(derivJSON, &p.Derivation)
		result = append(result, &p)
	}
	return result, nil
}

func (s *ProvenanceStore) GetByProperty(ctx context.Context, entityID, propertyName string) (*provenance.Provenance, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT id,entity_id,property_name,origin,derivation FROM entity_provenance WHERE entity_id=? AND property_name=?", entityID, propertyName)
	var p provenance.Provenance
	var originJSON, derivJSON []byte
	err := row.Scan(&p.ID, &p.EntityID, &p.PropertyName, &originJSON, &derivJSON)
	if err != nil {
		return nil, nil
	}
	json.Unmarshal(originJSON, &p.Origin)
	json.Unmarshal(derivJSON, &p.Derivation)
	return &p, nil
}

func (s *ProvenanceStore) ListMutations(ctx context.Context, provenanceID int64) ([]*provenance.Mutation, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id,provenance_id,mutation_type,actor,reason,evidence FROM provenance_mutation WHERE provenance_id=?", provenanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*provenance.Mutation
	for rows.Next() {
		var m provenance.Mutation
		rows.Scan(&m.ID, &m.ProvenanceID, &m.MutationType, &m.Actor, &m.Reason, &m.Evidence)
		result = append(result, &m)
	}
	return result, nil
}
