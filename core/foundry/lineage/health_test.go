package lineage

import (
	"context"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

func TestHealthCheckerFindsVerifiedEntityMissingProvenance(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	registryStore := &healthRegistry{entities: []*registry.Entity{{ID: "entity:1", EntityType: "Company", TenantID: "tenant-1", LifecycleState: registry.LifecycleActive, SchemaVersion: "1.0"}}}
	checker := HealthChecker{Registry: registryStore, Provenance: &healthProvenance{}, Store: store}

	findings, err := checker.CheckVerifiedFacts(ctx, "tenant-1")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(findings) != 1 || findings[0].FindingType != FindingMissingFactProvenance || findings[0].Severity != SeverityCritical {
		t.Fatalf("findings = %#v", findings)
	}
	if registryStore.entities[0].LifecycleState != registry.LifecycleActive {
		t.Fatalf("lifecycle_state changed to %s", registryStore.entities[0].LifecycleState)
	}
}

func TestHealthCheckerFindsProvenanceMissingEvidence(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	registryStore := &healthRegistry{entities: []*registry.Entity{{ID: "entity:1", EntityType: "Company", TenantID: "tenant-1", LifecycleState: registry.LifecycleActive, SchemaVersion: "1.0"}}}
	prov := &healthProvenance{byEntity: map[string][]*provenance.Provenance{"entity:1": {{EntityID: "entity:1", CreatedAt: time.Now()}}}}
	checker := HealthChecker{Registry: registryStore, Provenance: prov, Store: store}

	findings, err := checker.CheckVerifiedFacts(ctx, "tenant-1")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(findings) != 1 || findings[0].FindingType != FindingMissingEvidence || findings[0].Severity != SeverityHigh {
		t.Fatalf("findings = %#v", findings)
	}
}

func TestHealthCheckerFindsSchemaVersionGap(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	registryStore := &healthRegistry{entities: []*registry.Entity{{ID: "entity:1", EntityType: "Company", TenantID: "tenant-1", LifecycleState: registry.LifecycleActive}}}
	prov := &healthProvenance{byEntity: map[string][]*provenance.Provenance{"entity:1": {{EntityID: "entity:1", Origin: provenance.Origin{SourceID: "source", RawItemID: "raw"}}}}}
	checker := HealthChecker{Registry: registryStore, Provenance: prov, Store: store}

	findings, err := checker.CheckVerifiedFacts(ctx, "tenant-1")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(findings) != 1 || findings[0].FindingType != FindingSchemaVersionGap || findings[0].Severity != SeverityMedium {
		t.Fatalf("findings = %#v", findings)
	}
}

type healthRegistry struct {
	entities []*registry.Entity
}

func (s *healthRegistry) Get(_ context.Context, id string) (*registry.Entity, error) {
	for _, entity := range s.entities {
		if entity.ID == id {
			return entity, nil
		}
	}
	return nil, nil
}

func (s *healthRegistry) Put(_ context.Context, entity *registry.Entity) error {
	s.entities = append(s.entities, entity)
	return nil
}

func (s *healthRegistry) FindByIdentity(context.Context, string, map[string]any) (*registry.Entity, error) {
	return nil, nil
}

func (s *healthRegistry) Query(_ context.Context, filter registry.EntityFilter) ([]*registry.Entity, error) {
	var out []*registry.Entity
	for _, entity := range s.entities {
		if filter.TenantID != "" && entity.TenantID != filter.TenantID {
			continue
		}
		if filter.LifecycleState != nil && entity.LifecycleState != *filter.LifecycleState {
			continue
		}
		out = append(out, entity)
	}
	return out, nil
}

func (s *healthRegistry) Delete(context.Context, string) error { return nil }

type healthProvenance struct {
	byEntity map[string][]*provenance.Provenance
}

func (s *healthProvenance) GetByEntity(_ context.Context, entityID string) ([]*provenance.Provenance, error) {
	return s.byEntity[entityID], nil
}

func (s *healthProvenance) GetByProperty(context.Context, string, string) (*provenance.Provenance, error) {
	return nil, nil
}
