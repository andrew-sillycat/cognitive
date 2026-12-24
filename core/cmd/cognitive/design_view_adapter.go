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

func (a designViewStore) ProvisionSolutionViewsDetailed(ctx context.Context, tenant, org string, model *schema.OntologyModel) ([]ontologydesign.SolutionViewReceipt, error) {
	if a.views == nil {
		return nil, nil
	}
	items, err := a.views.ProvisionSolutionViewsDetailed(ctx, sceneview.Scope{Tenant: tenant, Org: org}, model)
	out := make([]ontologydesign.SolutionViewReceipt, 0, len(items))
	for _, it := range items {
		out = append(out, ontologydesign.SolutionViewReceipt{
			BlueprintID:   it.BlueprintID,
			BlueprintName: it.BlueprintName,
			ViewID:        it.ViewID,
			AnchorEntity:  it.AnchorEntity,
			Revision:      it.Revision,
			Status:        string(it.Status),
			ActionsBound:  it.ActionsBound,
			ChecksBound:   it.ChecksBound,
			Reason:        it.Reason,
		})
	}
	return out, err
}

func (a designViewStore) PurgeModelViews(ctx context.Context, tenant, org string, model *schema.OntologyModel) error {
	if a.views == nil {
		return nil
	}
	return a.views.PurgeModelViews(ctx, sceneview.Scope{Tenant: tenant, Org: org}, model)
}
