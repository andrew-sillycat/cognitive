package lineage

import (
	"context"
	"fmt"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

type ProvenanceReader interface {
	GetByEntity(ctx context.Context, entityID string) ([]*provenance.Provenance, error)
	GetByProperty(ctx context.Context, entityID, propertyName string) (*provenance.Provenance, error)
}

type HealthChecker struct {
	Registry   registry.RegistryStore
	Provenance ProvenanceReader
	Store      Store
}

func (c HealthChecker) CheckVerifiedFacts(ctx context.Context, tenantID string) ([]LineageHealthFinding, error) {
	verified := registry.LifecycleActive
	entities, err := c.Registry.Query(ctx, registry.EntityFilter{TenantID: tenantID, LifecycleState: &verified})
	if err != nil {
		return nil, err
	}

	var findings []LineageHealthFinding
	for _, entity := range entities {
		provs, err := c.Provenance.GetByEntity(ctx, entity.ID)
		if err != nil {
			return nil, err
		}
		if len(provs) == 0 {
			findings = append(findings, c.newFinding(tenantID, entity, FindingMissingFactProvenance, SeverityCritical, []string{"cannot_explain_fact", "should_exclude_from_default_oag"}))
		} else if provenanceMissingEvidence(provs) {
			findings = append(findings, c.newFinding(tenantID, entity, FindingMissingEvidence, SeverityHigh, []string{"cannot_drill_down_evidence"}))
		}
		if entity.SchemaVersion == "" {
			findings = append(findings, c.newFinding(tenantID, entity, FindingSchemaVersionGap, SeverityMedium, []string{"cannot_bind_fact_to_schema_version"}))
		}
	}

	for _, finding := range findings {
		if err := c.Store.UpsertFinding(ctx, finding); err != nil {
			return nil, err
		}
	}
	return findings, nil
}

func (c HealthChecker) newFinding(tenantID string, entity *registry.Entity, findingType FindingType, severity Severity, impact []string) LineageHealthFinding {
	return LineageHealthFinding{
		FindingID:   fmt.Sprintf("%s:%s:%s", tenantID, entity.ID, findingType),
		TenantID:    tenantID,
		FindingType: findingType,
		Severity:    severity,
		TargetRef:   ObjectRef{RefType: RefEntity, RefID: entity.ID, SchemaVersion: entity.SchemaVersion},
		Status:      FindingOpen,
		Impact:      impact,
		DetectedAt:  time.Now(),
	}
}

func provenanceMissingEvidence(provs []*provenance.Provenance) bool {
	for _, p := range provs {
		if p.Origin.SourceID != "" || p.Origin.RawItemID != "" {
			return false
		}
	}
	return true
}
