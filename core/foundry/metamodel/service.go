// Package metamodel exposes the published ontology metamodel as a read model.
package metamodel

import (
	"context"
	"fmt"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/projection"
)

type Service struct{ snapshot snapshot.Provider }

func NewService(provider snapshot.Provider) *Service { return &Service{snapshot: provider} }

func (s *Service) List(_ context.Context) ([]projection.MetaModelSummary, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("metamodel: ontology snapshot is nil")
	}
	return projection.NewProjector(model).ListMetaModels(), nil
}

func (s *Service) Detail(_ context.Context, name string) (*projection.MetaModelDetailView, error) {
	if name == "" {
		return nil, fmt.Errorf("metamodel: name is required")
	}
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("metamodel: ontology snapshot is nil")
	}
	detail := projection.NewProjector(model).GetMetaModelDetail(name)
	if detail == nil {
		return nil, fmt.Errorf("metamodel: %q not found", name)
	}
	return detail, nil
}

func (s *Service) Topology(_ context.Context) (*projection.MetaModelTopology, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("metamodel: ontology snapshot is nil")
	}
	return projection.NewProjector(model).GetMetaModelTopology(), nil
}
