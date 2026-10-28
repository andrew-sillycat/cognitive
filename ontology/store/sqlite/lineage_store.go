package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"dintal.io/ontology/fact"
)

type LineageStore struct{ db *sql.DB }

var _ fact.Lineage = (*LineageStore)(nil)

func NewLineageStore(db *sql.DB) *LineageStore { return &LineageStore{db: db} }

func (s *LineageStore) PutSource(ctx context.Context, source *fact.Source) error {
	if source.ID == "" || source.TenantID == "" {
		return fmt.Errorf("source: id and tenant_id are required")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO fact_source
		(id,tenant_id,kind,uri,content_digest,collected_at,authority_level,sensitivity)
		VALUES (?,?,?,?,?,?,?,?)`, source.ID, source.TenantID, source.Kind, source.URI,
		source.ContentDigest, source.CollectedAt, source.AuthorityLevel, source.Sensitivity)
	return err
}

func (s *LineageStore) PutEvidence(ctx context.Context, evidence *fact.Evidence) error {
	if evidence.ID == "" || evidence.SourceID == "" || evidence.TenantID == "" {
		return fmt.Errorf("evidence: id, source_id and tenant_id are required")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO fact_evidence
		(id,tenant_id,source_id,locator,content_digest,extractor_version,model_id,prompt_hash,confidence,status)
		VALUES (?,?,?,?,?,?,?,?,?,?)`, evidence.ID, evidence.TenantID, evidence.SourceID, evidence.Locator,
		evidence.ContentDigest, evidence.ExtractorVersion, evidence.ModelID, evidence.PromptHash, evidence.Confidence, evidence.Status)
	return err
}

func (s *LineageStore) LinkEvidence(ctx context.Context, link *fact.EvidenceLink) error {
	if link.ID == "" || link.FactID == "" || link.EvidenceID == "" {
		return fmt.Errorf("evidence link: id, fact_id and evidence_id are required")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO fact_evidence_link (id,tenant_id,fact_id,evidence_id) VALUES (?,?,?,?)`, link.ID, link.TenantID, link.FactID, link.EvidenceID)
	return err
}

func (s *LineageStore) EvidenceForFact(ctx context.Context, tenantID, factID string) ([]fact.Evidence, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT e.id,e.tenant_id,e.source_id,e.locator,e.content_digest,e.extractor_version,e.model_id,e.prompt_hash,e.confidence,e.status
		FROM fact_evidence e JOIN fact_evidence_link l ON l.evidence_id=e.id
		WHERE l.tenant_id=? AND l.fact_id=? ORDER BY e.id`, tenantID, factID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEvidence(rows)
}

func (s *LineageStore) FactsForEvidence(ctx context.Context, tenantID, evidenceID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT fact_id FROM fact_evidence_link WHERE tenant_id=? AND evidence_id=? ORDER BY fact_id`, tenantID, evidenceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func scanEvidence(rows *sql.Rows) ([]fact.Evidence, error) {
	var out []fact.Evidence
	for rows.Next() {
		var e fact.Evidence
		if err := rows.Scan(&e.ID, &e.TenantID, &e.SourceID, &e.Locator, &e.ContentDigest, &e.ExtractorVersion, &e.ModelID, &e.PromptHash, &e.Confidence, &e.Status); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
