package ontologydesign

import (
	"context"
	"reflect"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func (s *Service) designDocument(ctx context.Context, d *draft) *Document {
	return s.designDocumentForScope(ctx, d, "", "")
}

func (s *Service) designDocumentForScope(ctx context.Context, d *draft, tenant, org string) *Document {
	doc := d.document()
	liveViewMap := map[string]ViewSummary{}
	var inspectedViews []ViewSummary
	if s.views != nil && tenant != "" && org != "" {
		if views, err := s.views.InspectViews(ctx, tenant, org, d.published, d.model); err == nil && len(views) > 0 {
			inspectedViews = views
			for _, v := range views {
				liveViewMap[v.ID] = v
			}
		}
	}
	s.describeBlueprints(ctx, d, doc, liveViewMap)
	_, doc.CanGenerateJoinTable = s.catalog.(datasetWriter)
	checks := snapshot.CheckRelationSources(ctx, d.model, s.catalog)
	for i, r := range doc.Relations {
		if check, ok := checks[r.Key]; ok {
			doc.Relations[i].SourceCheck = &check
		}
	}
	if len(inspectedViews) > 0 {
		byEntity := map[string][]EntityUsage{}
		for _, v := range inspectedViews {
			role := "视图草稿"
			if v.Published {
				role = "已发布视图"
			}
			if len(v.BrokenFields) > 0 {
				role += " · 字段受影响"
			}
			byEntity[v.Entity] = append(byEntity[v.Entity], EntityUsage{
				Kind:   "view",
				Key:    v.ID,
				Label:  v.Name,
				Role:   role,
				Fields: v.Fields,
				Broken: v.BrokenFields,
			})
		}
		for i := range doc.Entities {
			if vu := byEntity[doc.Entities[i].Key]; len(vu) > 0 {
				doc.Entities[i].Usages = append(vu, doc.Entities[i].Usages...)
			}
		}
	}
	return doc
}

// Permit an initial dataset binding even for union endpoints. Published
// mappings, inference rules, and all non-mapping fields stay protected.
func canBindSource(r, original schema.RelationDef, count int) bool {
	return count == 1 && schema.RelationCardinalityCode(r.Cardinality) == "M:N" &&
		(original.Mapping == nil || original.Mapping.Mode == "direct") &&
		(r.Mapping == nil || r.Mapping.Mode == "join_table" || r.Mapping.Mode == "direct") &&
		r.LinkKind != schema.LinkKindDerivedClue && r.Derivation == (schema.RelationDerivationDef{}) &&
		r.Discovery.Rule == "" && (r.Discovery.Mode == "" || r.Discovery.Mode == "explicit" || r.Discovery.Mode == "explicit_human_only")
}

func (d *draft) bindSource(c Change) error {
	allowed := Change{Kind: "relation_source", Action: "update", Base: c.Base, Revision: c.Revision, Key: c.Key, Mapping: c.Mapping}
	if !reflect.DeepEqual(c, allowed) || c.Mapping == nil || c.Mapping.Mode != "join_table" {
		return invalid("绑定来源只允许提交关联表映射")
	}
	i, count := findRelation(d.model, c.Key)
	if i < 0 {
		return ErrNotFound
	}
	var original schema.RelationDef
	if j, n := findRelation(d.published, c.Key); n == 1 {
		original = d.published.Relations[j]
	}
	r := d.model.Relations[i]
	if !canBindSource(r, original, count) {
		return invalid("该关系不可单独绑定来源，请核对模型包")
	}
	r.Mapping = c.Mapping
	if err := validateMapping(d.model, r); err != nil {
		return err
	}
	d.model.Relations[i] = r
	return nil
}
