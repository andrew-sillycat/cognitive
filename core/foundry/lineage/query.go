package lineage

import (
	"context"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

type TraceQueryService struct {
	Registry   EntityReader
	Provenance ProvenanceReader
	Store      Store
}

type EntityReader interface {
	Get(ctx context.Context, id string) (*registry.Entity, error)
}

func (s TraceQueryService) Query(ctx context.Context, query TraceQuery) (TraceQueryResult, error) {
	switch query.QueryType {
	case TraceQueryFactLineage:
		return s.queryFactLineage(ctx, query)
	case TraceQueryLineageHealth:
		return s.queryLineageHealth(ctx, query)
	default:
		return TraceQueryResult{}, fmt.Errorf("unsupported trace query type %s", query.QueryType)
	}
}

func (s TraceQueryService) queryFactLineage(ctx context.Context, query TraceQuery) (TraceQueryResult, error) {
	entity, err := s.Registry.Get(ctx, query.Target.Ref.RefID)
	if err != nil {
		return TraceQueryResult{}, err
	}
	provs, err := s.Provenance.GetByEntity(ctx, query.Target.Ref.RefID)
	if err != nil {
		return TraceQueryResult{}, err
	}
	edges, err := s.Store.ListEdgesByRef(ctx, query.Target.Ref)
	if err != nil {
		return TraceQueryResult{}, err
	}
	traces, err := s.Store.ListTracesByRef(ctx, query.Target.Ref)
	if err != nil {
		return TraceQueryResult{}, err
	}
	audits, err := s.Store.ListAuditsByRef(ctx, query.Target.Ref)
	if err != nil {
		return TraceQueryResult{}, err
	}
	findings, err := s.Store.ListFindings(ctx, FindingFilter{TenantID: query.TenantID, TargetRef: query.Target.Ref})
	if err != nil {
		return TraceQueryResult{}, err
	}

	return TraceQueryResult{
		RootRef:           query.Target.Ref,
		Entity:            entity,
		EvidenceSummaries: evidenceSummaries(provs),
		Edges:             edges,
		Traces:            traces,
		Audits:            audits,
		HealthFindings:    findings,
	}, nil
}

func (s TraceQueryService) queryLineageHealth(ctx context.Context, query TraceQuery) (TraceQueryResult, error) {
	findings, err := s.Store.ListFindings(ctx, FindingFilter{TenantID: query.TenantID})
	if err != nil {
		return TraceQueryResult{}, err
	}
	return TraceQueryResult{HealthFindings: findings}, nil
}

func evidenceSummaries(provs []*provenance.Provenance) []EvidenceSummary {
	out := make([]EvidenceSummary, 0, len(provs))
	for _, p := range provs {
		out = append(out, EvidenceSummary{
			SourceID:        p.Origin.SourceID,
			RawItemID:       p.Origin.RawItemID,
			EvidenceLocator: p.Origin.EvidenceLocator,
			CollectedAt:     p.Origin.CollectedAt,
			Confidence:      p.Derivation.Confidence,
		})
	}
	return out
}
