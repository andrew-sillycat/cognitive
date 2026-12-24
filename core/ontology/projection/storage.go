package projection

import (
	"sort"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type FeatureStorageRoute struct {
	Feature      string                 `json:"feature"`
	Modality     string                 `json:"modality"`
	Carrier      string                 `json:"carrier"`
	BindingRef   string                 `json:"binding_ref,omitempty"`
	ConnectorRef string                 `json:"connector_ref,omitempty"`
	Locator      map[string]string      `json:"locator,omitempty"`
	Freshness    string                 `json:"freshness,omitempty"`
	Consistency  string                 `json:"consistency,omitempty"`
	Projections  []schema.ProjectionDef `json:"projections,omitempty"`
	Status       string                 `json:"status"` // inline / bound / unbound
}

// StorageView 生成存储路由视图
func (p *Projector) StorageView(entityType string) *StorageRouterView {
	et, ok := p.ontology.EntityTypes[entityType]
	if !ok {
		return nil
	}
	if err := et.NormalizeObjectFeatures(); err != nil {
		return nil
	}
	view := &StorageRouterView{
		EntityType:       entityType,
		Primary:          et.Storage.Primary,
		Attachments:      et.Storage.Attachments,
		ConflictStrategy: et.ConflictStrategy,
	}
	bindings := make(map[string]schema.StorageBindingDef, len(p.ontology.StorageBindings))
	for _, binding := range p.ontology.StorageBindings {
		bindings[binding.Ref] = binding
	}
	featureNames := make([]string, 0, len(et.Properties))
	for name := range et.Properties {
		featureNames = append(featureNames, name)
	}
	sort.Strings(featureNames)
	for _, name := range featureNames {
		feature := et.Properties[name]
		feature.NormalizeFederatedFeature()
		route := FeatureStorageRoute{
			Feature: name, Modality: feature.Modality, Carrier: feature.Carrier,
			BindingRef: feature.BindingRef, Projections: feature.Projections,
		}
		switch {
		case feature.Carrier == schema.CarrierInline:
			route.Status = "inline"
			route.ConnectorRef = "registry://inline"
		case feature.BindingRef == "":
			route.Status = "unbound"
		default:
			binding, ok := bindings[feature.BindingRef]
			if !ok {
				route.Status = "unbound"
				break
			}
			route.Status = "bound"
			route.ConnectorRef = binding.ConnectorRef
			route.Locator = binding.Locator
			route.Freshness = binding.Freshness
			route.Consistency = binding.Consistency
		}
		view.FeatureRoutes = append(view.FeatureRoutes, route)
	}
	return view
}
