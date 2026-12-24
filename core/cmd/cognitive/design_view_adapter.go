package main

import (
	"context"

	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/sceneview"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type designViewStore struct {
	views *sceneview.Service
}

func (a designViewStore) InspectViews(ctx context.Context, tenant, org string, active, candidate *schema.OntologyModel) ([]ontologydesign.ViewSummary, error) {
	if a.views == nil {
		return nil, nil
	}
	items, err := a.views.InspectModel(ctx, sceneview.Scope{Tenant: tenant, Org: org}, active, candidate)
	if err != nil {
		return nil, err
	}
	out := make([]ontologydesign.ViewSummary, 0, len(items))
	for _, item := range items {
		out = append(out, ontologydesign.ViewSummary{
			ID:           item.ID,
			Name:         item.Name,
			Entity:       item.Entity,
			Published:    item.Published,
			Fields:       item.Fields,
			BrokenFields: item.BrokenFields,
		})
	}
	return out, nil
}

func (a designViewStore) CarryForwardViews(ctx context.Context, tenant, org string, active, candidate *schema.OntologyModel) (int, error) {
	if a.views == nil {
		return 0, nil
	}
	return a.views.CarryForward(ctx, sceneview.Scope{Tenant: tenant, Org: org}, active, candidate)
}

func (a designViewStore) ProvisionSolutionViews(ctx context.Context, tenant, org string, model *schema.OntologyModel) ([]string, error) {
	if a.views == nil {
		return nil, nil
	}
	return a.views.ProvisionSolutionViews(ctx, sceneview.Scope{Tenant: tenant, Org: org}, model)
}
