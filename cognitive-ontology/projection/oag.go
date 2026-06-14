package projection

import "dintal.io/ontology/registry"

type QueryField struct {
	Name        string
	Type        string
	Label       string
	VectorIndex string
}

type QueryView struct {
	EntityType       string
	DisplayField     string
	SearchableFields []QueryField
	FilterableFields []QueryField
	SortableFields   []string
	VectorizedFields []QueryField
	PrimaryProps     []string
	DefaultQuality   []registry.LifecycleState
}

type RelationViewDef struct {
	RelationType   string
	SourceEntity   string
	TargetEntity   string
	Direction      string
	DerivationMode string
	SourceProperty string
	TargetProperty string
}

func (p *Projector) QueryView(entityType string) *QueryView {
	et, ok := p.ontology.EntityTypes[entityType]
	if !ok {
		return nil
	}
	view := &QueryView{
		EntityType:     entityType,
		DefaultQuality: []registry.LifecycleState{registry.LifecycleActive},
	}
	for name, prop := range et.Properties {
		field := QueryField{Name: name, Type: prop.Type, Label: prop.DisplayLabel, VectorIndex: prop.VectorIndex}
		if prop.Searchable {
			view.SearchableFields = append(view.SearchableFields, field)
		}
		if prop.Filterable {
			view.FilterableFields = append(view.FilterableFields, field)
		}
		if prop.Sortable {
			view.SortableFields = append(view.SortableFields, name)
		}
		if prop.Vectorized {
			view.VectorizedFields = append(view.VectorizedFields, field)
		}
		if prop.DisplayLabel != "" && view.DisplayField == "" {
			view.DisplayField = name
		}
	}
	return view
}

func (p *Projector) RelationViews(entityType string) []RelationViewDef {
	var views []RelationViewDef
	for _, rel := range p.ontology.Relations {
		if rel.SourceEntity != entityType && rel.TargetEntity != entityType {
			continue
		}
		mode := rel.Derivation.Mode
		if mode == "" {
			mode = rel.Discovery.Mode
		}
		views = append(views, RelationViewDef{
			RelationType:   rel.Type,
			SourceEntity:   rel.SourceEntity,
			TargetEntity:   rel.TargetEntity,
			Direction:      rel.Direction,
			DerivationMode: mode,
			SourceProperty: rel.Derivation.SourceProperty,
			TargetProperty: rel.Derivation.TargetProperty,
		})
	}
	return views
}
