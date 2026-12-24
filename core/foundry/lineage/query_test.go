package lineage

import (
	"context"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

func TestTraceQueryServiceReturnsFactLineage(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	entityRef := ObjectRef{RefType: RefEntity, RefID: "entity:1"}
	evidenceRef := ObjectRef{RefType: RefRawEvidence, RefID: "raw:1"}
	registryStore := &queryRegistry{entities: map[string]*registry.Entity{"entity:1": {ID: "entity:1", EntityType: "Company", TenantID: "tenant-1", LifecycleState: registry.LifecycleActive, SchemaVersion: "1.0"}}}
	prov := &queryProvenance{byEntity: map[string][]*provenance.Provenance{"entity:1": {{EntityID: "entity:1", Origin: provenance.Origin{SourceID: "source", RawItemID: "raw:1", EvidenceLocator: "$.name", CollectedAt: time.Unix(10, 0)}, Derivation: provenance.Derivation{Confidence: 0.91}}}}}

	if err := store.AppendTrace(ctx, TraceRecord{TraceID: "trace_1", TenantID: "tenant-1", EventType: EventEntityUpserted, Subject: entityRef, InputRefs: []ObjectRef{evidenceRef}, OutputRefs: []ObjectRef{entityRef}, Status: TraceStatusSuccess}); err != nil {
		t.Fatalf("append trace: %v", err)
	}
	if err := store.AppendEdge(ctx, LineageEdge{EdgeID: "edge_1", TenantID: "tenant-1", FromRef: evidenceRef, ToRef: entityRef, RelationType: RelationDerivedFrom, TraceID: "trace_1"}); err != nil {
		t.Fatalf("append edge: %v", err)
	}
	if err := store.UpsertFinding(ctx, LineageHealthFinding{FindingID: "finding_1", TenantID: "tenant-1", FindingType: FindingMissingEvidence, Severity: SeverityHigh, TargetRef: entityRef, Status: FindingOpen}); err != nil {
		t.Fatalf("upsert finding: %v", err)
	}

	service := TraceQueryService{Registry: registryStore, Provenance: prov, Store: store}
	result, err := service.Query(ctx, TraceQuery{TenantID: "tenant-1", QueryType: TraceQueryFactLineage, Target: TraceQueryTarget{Ref: entityRef}})
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if result.RootRef != entityRef {
		t.Fatalf("root_ref = %#v", result.RootRef)
	}
	if len(result.EvidenceSummaries) != 1 || result.EvidenceSummaries[0].RawItemID != "raw:1" || result.EvidenceSummaries[0].Confidence != 0.91 {
		t.Fatalf("evidence_summaries = %#v", result.EvidenceSummaries)
	}
	if len(result.Traces) != 1 || len(result.Edges) != 1 || len(result.HealthFindings) != 1 {
		t.Fatalf("result = %#v", result)
	}
}

func TestTraceQueryServiceReturnsLineageHealth(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	if err := store.UpsertFinding(ctx, LineageHealthFinding{FindingID: "finding_1", TenantID: "tenant-1", FindingType: FindingMissingFactProvenance, Severity: SeverityCritical, TargetRef: ObjectRef{RefType: RefEntity, RefID: "entity:1"}, Status: FindingOpen}); err != nil {
		t.Fatalf("upsert finding: %v", err)
	}

	service := TraceQueryService{Store: store}
	result, err := service.Query(ctx, TraceQuery{TenantID: "tenant-1", QueryType: TraceQueryLineageHealth})
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(result.HealthFindings) != 1 || result.HealthFindings[0].FindingID != "finding_1" {
		t.Fatalf("health_findings = %#v", result.HealthFindings)
	}
}

type queryRegistry struct {
	entities map[string]*registry.Entity
}

func (s *queryRegistry) Get(_ context.Context, id string) (*registry.Entity, error) {
	return s.entities[id], nil
}

func (s *queryRegistry) Put(_ context.Context, entity *registry.Entity) error {
	s.entities[entity.ID] = entity
	return nil
}

func (s *queryRegistry) FindByIdentity(context.Context, string, map[string]any) (*registry.Entity, error) {
	return nil, nil
}

func (s *queryRegistry) Query(_ context.Context, filter registry.EntityFilter) ([]*registry.Entity, error) {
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

func (s *queryRegistry) Delete(context.Context, string) error { return nil }

type queryProvenance struct {
	byEntity map[string][]*provenance.Provenance
}

func (s *queryProvenance) GetByEntity(_ context.Context, entityID string) ([]*provenance.Provenance, error) {
	return s.byEntity[entityID], nil
}

func (s *queryProvenance) GetByProperty(context.Context, string, string) (*provenance.Provenance, error) {
	return nil, nil
}
