package supabase

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
)

type LineageStore struct{ db *sql.DB }

var _ fact.Lineage = (*LineageStore)(nil)

func NewLineageStore(db *sql.DB) *LineageStore { return &LineageStore{db: db} }

func (s *LineageStore) PutSource(ctx context.Context, v *fact.Source) error {
	if v.ID == "" || v.TenantID == "" {
		return fmt.Errorf("source: id and tenant_id are required")
	}
	_, err := pgExec(ctx, s.db, `INSERT INTO fact_source (id,tenant_id,kind,uri,content_digest,collected_at,authority_level,sensitivity) VALUES (?,?,?,?,?,?,?,?)`, v.ID, v.TenantID, v.Kind, v.URI, v.ContentDigest, v.CollectedAt, v.AuthorityLevel, v.Sensitivity)
	return err
}

func (s *LineageStore) PutEvidence(ctx context.Context, v *fact.Evidence) error {
	if v.ID == "" || v.SourceID == "" || v.TenantID == "" {
		return fmt.Errorf("evidence: id, source_id and tenant_id are required")
	}
	_, err := pgExec(ctx, s.db, `INSERT INTO fact_evidence (id,tenant_id,source_id,locator,content_digest,extractor_version,model_id,prompt_hash,confidence,status) VALUES (?,?,?,?,?,?,?,?,?,?)`, v.ID, v.TenantID, v.SourceID, v.Locator, v.ContentDigest, v.ExtractorVersion, v.ModelID, v.PromptHash, v.Confidence, v.Status)
	return err
}

func (s *LineageStore) LinkEvidence(ctx context.Context, v *fact.EvidenceLink) error {
	if v.ID == "" || v.FactID == "" || v.EvidenceID == "" {
		return fmt.Errorf("evidence link: id, fact_id and evidence_id are required")
	}
	_, err := pgExec(ctx, s.db, `INSERT INTO fact_evidence_link (id,tenant_id,fact_id,evidence_id) VALUES (?,?,?,?)`, v.ID, v.TenantID, v.FactID, v.EvidenceID)
	return err
}

func (s *LineageStore) EvidenceForFact(ctx context.Context, tenantID, factID string) ([]fact.Evidence, error) {
	rows, err := pgQuery(ctx, s.db, `SELECT e.id,e.tenant_id,e.source_id,e.locator,e.content_digest,e.extractor_version,e.model_id,e.prompt_hash,e.confidence,e.status FROM fact_evidence e JOIN fact_evidence_link l ON l.evidence_id=e.id WHERE l.tenant_id=? AND l.fact_id=? ORDER BY e.id`, tenantID, factID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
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

func (s *LineageStore) FactsForEvidence(ctx context.Context, tenantID, evidenceID string) ([]string, error) {
	rows, err := pgQuery(ctx, s.db, `SELECT fact_id FROM fact_evidence_link WHERE tenant_id=? AND evidence_id=? ORDER BY fact_id`, tenantID, evidenceID)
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
