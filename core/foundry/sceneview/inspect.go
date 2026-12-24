package sceneview

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

// ModelViewCheck reports whether an existing scene view in the caller's
// organisation remains valid against a candidate ontology model.
type ModelViewCheck struct {
	ID           string
	Name         string
	Entity       string
	Published    bool
	Fields       []string
	BrokenFields []string
}

func modelDigest(m *schema.OntologyModel) (string, error) {
	raw, err := yaml.Marshal(m)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}

func availableFieldSet(m *schema.OntologyModel) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	if m == nil {
		return out
	}
	for _, e := range entities(m) {
		fields := make(map[string]bool, len(e.Fields))
		for _, f := range e.Fields {
			fields[f.Path] = true
		}
		out[e.Key] = fields
	}
	return out
}

func brokenViewFields(v View, available map[string]map[string]bool, candidate *schema.OntologyModel) []string {
	entityFields, ok := available[v.Entity]
	checked := []string{}
	seen := map[string]bool{}
	collect := func(paths []string) {
		for _, p := range paths {
			if seen[p] {
				continue
			}
			seen[p] = true
			if !ok || !entityFields[p] {
				checked = append(checked, p)
			}
		}
	}
	collect(v.Fields)
	entity := Entity{Key: v.Entity}
	entity.options(candidate)
	inspect := func(view View) {
		broken := func(path string) {
			if !slices.Contains(checked, path) {
				checked = append(checked, path)
			}
		}
		if view.Source == "sample" && !isSampleModel(candidate) {
			broken("source:sample")
		}
		for _, link := range view.links() {
			if !entity.supports(link) {
				broken("relation:" + link.Relation)
			}
			for _, path := range link.Fields {
				if !available[link.TargetEntity][path] {
					broken("$link." + link.ID + "." + path)
				}
			}
		}
		for _, id := range view.Actions {
			if _, err := entity.actionDefinition(candidate, view, id); err != nil {
				broken("action:" + id)
			}
		}
	}
	inspect(v)
	if v.PublishedRevision > 0 {
		collect(v.PublishedFields)
		inspect(v.published())
	}
	return checked
}

// InspectModel evaluates all visible views of scope on active against candidate.
func (s *Service) InspectModel(ctx context.Context, scope Scope, active, candidate *schema.OntologyModel) ([]ModelViewCheck, error) {
	if strings.TrimSpace(scope.Tenant) == "" || strings.TrimSpace(scope.Org) == "" || active == nil || candidate == nil {
		return nil, nil
	}
	cat, _, err := s.load(ctx, scope, active)
	if err != nil {
		return nil, err
	}
	available := availableFieldSet(candidate)
	out := make([]ModelViewCheck, 0, len(cat.Views))
	for _, v := range cat.Views {
		fields := slices.Clone(v.Fields)
		if v.PublishedRevision > 0 && len(fields) == 0 {
			fields = slices.Clone(v.PublishedFields)
		}
		out = append(out, ModelViewCheck{
			ID:           v.ID,
			Name:         v.Name,
			Entity:       v.Entity,
			Published:    v.PublishedRevision > 0,
			Fields:       fields,
			BrokenFields: brokenViewFields(v, available, candidate),
		})
	}
	return out, nil
}

// CarryForward copies compatible stored views (and tombstones so deleted sample
// views stay deleted) of scope from active's digest to candidate's digest.
func (s *Service) CarryForward(ctx context.Context, scope Scope, active, candidate *schema.OntologyModel) (int, error) {
	if strings.TrimSpace(scope.Tenant) == "" || strings.TrimSpace(scope.Org) == "" || active == nil || candidate == nil {
		return 0, nil
	}
	oldBase, err := modelDigest(active)
	if err != nil {
		return 0, err
	}
	newBase, err := modelDigest(candidate)
	if err != nil || oldBase == newBase {
		return 0, err
	}
	cat, stored, err := s.load(ctx, scope, active)
	if err != nil {
		return 0, err
	}
	available := availableFieldSet(candidate)
	activeViews := map[string]View{}
	for _, v := range cat.Views {
		activeViews[v.ID] = v
	}

	migrated := 0
	for id := range stored {
		v, ok := activeViews[id]
		if !ok {
			// Tombstone row: preserve deletion marker on the new digest.
			_, err := s.db.ExecContext(ctx, `INSERT INTO scene_view (tenant_id,org_id,base_digest,view_id,revision,definition)
				VALUES(?,?,?,?,1,'') ON CONFLICT(tenant_id,org_id,base_digest,view_id) DO NOTHING`,
				scope.Tenant, scope.Org, newBase, id)
			if err != nil {
				return migrated, err
			}
			continue
		}
		if len(brokenViewFields(v, available, candidate)) > 0 {
			continue
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return migrated, err
		}
		res, err := s.db.ExecContext(ctx, `INSERT INTO scene_view (tenant_id,org_id,base_digest,view_id,revision,definition)
			VALUES(?,?,?,?,?,?) ON CONFLICT(tenant_id,org_id,base_digest,view_id) DO NOTHING`,
			scope.Tenant, scope.Org, newBase, v.ID, v.Revision, string(raw))
		if err != nil {
			return migrated, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			migrated++
		}
	}
	// Also count compatible built-in sample views that automatically remain available.
	if isSampleModel(candidate) {
		for _, v := range cat.Views {
			if !stored[v.ID] && len(brokenViewFields(v, available, candidate)) == 0 {
				migrated++
			}
		}
	}
	return migrated, nil
}
