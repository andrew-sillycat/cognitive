package cognitive

import (
	"context"

	"dintal.io/harvest/foundry/metamodel"
	"dintal.io/ontology/projection"
)

// Compatibility adapter. Metamodel browsing is owned by Foundry.
type MetaModelService struct{ service *metamodel.Service }

func NewMetaModelService(snapshot SnapshotProvider) *MetaModelService {
	return &MetaModelService{service: metamodel.NewService(snapshot)}
}

func (s *MetaModelService) ListMetaModels(ctx context.Context) ([]projection.MetaModelSummary, error) {
	return s.service.List(ctx)
}

func (s *MetaModelService) GetMetaModelDetail(ctx context.Context, name string) (*projection.MetaModelDetailView, error) {
	return s.service.Detail(ctx, name)
}

func (s *MetaModelService) GetMetaModelTopology(ctx context.Context) (*projection.MetaModelTopology, error) {
	return s.service.Topology(ctx)
}
