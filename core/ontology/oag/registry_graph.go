package oag

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	policy "github.com/andrew-sillycat/cognitive/core/ontology/store/graph"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

type registryGraph struct {
	registry  registry.RegistryStore
	reader    query.RelationSource
	tenant    string
	catalog   query.Catalog
	fields    map[string][]string
	objects   map[string]BusinessObjectView
	traversal bool
}

// GraphCatalog intersects the current graph policy with optional application
// grants. Each returned catalog belongs to one query and may be narrowed.
func GraphCatalog(model *schema.OntologyModel, tenant string, allowed query.Catalog) query.Catalog {
	cat := ObjectSets(nil, tenant, model).Catalog
	visible := map[string]bool{}
	if model != nil {
		for _, r := range model.Relations {
			if policy.AllowsRelation(r) {
				visible[r.Type] = true
			}
		}
	}
	for key, t := range cat {
		grant, ok := allowed[key]
		if !policy.AllowsEntity(model, key) || (allowed != nil && !ok) {
			delete(cat, key)
			continue
		}
		if allowed != nil {
			for k := range t.Fields {
				if _, ok := grant.Fields[k]; !ok {
					delete(t.Fields, k)
				}
			}
		}
		t.Links = slices.DeleteFunc(t.Links, func(l query.Traversal) bool {
			if !visible[l.RelationType] || !policy.AllowsEntity(model, l.TargetType) {
				return true
			}
			if allowed == nil {
				return false
			}
			if _, ok := allowed[l.TargetType]; !ok {
				return true
			}
			return !slices.ContainsFunc(grant.Links, func(g query.Traversal) bool {
				return g.RelationType == l.RelationType && g.Direction == l.Direction && g.TargetType == l.TargetType
			})
		})
		cat[key] = t
	}
	return cat
}

func fieldNames(model *schema.OntologyModel) map[string][]string {
	fields := map[string][]string{}
	if model != nil {
		for _, def := range model.Relations {
			for _, field := range def.Properties {
				fields[def.Type] = append(fields[def.Type], field.Name)
			}
			fields[def.Type] = append(fields[def.Type], def.IdentityProps...)
		}
	}
	return fields
}

func registrySource(reg registry.RegistryStore, rel registry.RelationStore, model *schema.OntologyModel, req QueryRequest) (*registryGraph, error) {
	if _, err := allowedLifecycleStates(req); err != nil {
		return nil, err
	}
	for _, st := range req.Constraints.LifecycleStates {
		if st != registry.LifecycleActive {
			return nil, &QueryError{Code: ErrInvalidConstraint, Message: "relations require active facts"}
		}
	}
	if layers := req.Target.Layers; layers != nil && (len(layers) != 1 || layers[0] != "L3_INSTANCE") {
		return nil, &QueryError{Code: ErrInvalidConstraint, Message: "use schema_meta for definitions"}
	}
	reader, ok := rel.(query.RelationSource)
	if !ok {
		return nil, &QueryError{Code: ErrRegistryUnavailable, Message: "OSS relation reader required"}
	}
	return &registryGraph{registry: reg, reader: reader, tenant: req.Constraints.TenantID, fields: fieldNames(model), objects: map[string]BusinessObjectView{}, traversal: req.QueryType == QueryGraphTraverse}, nil
}

func (s *Service) readGraph(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) {
	src, err := registrySource(s.registry, s.relations, s.ontology, req)
	if err != nil {
		return nil, err
	}
	src.catalog = GraphCatalog(s.ontology, src.tenant, s.graphGrant)
	return ReadGraph(ctx, GraphScope{Tenant: src.tenant}, src, req)
}

// QueryApplicationGraph intersects the current model with an application's
// object, field and link grants. No unscoped object search is exposed here.
func (s *Service) QueryApplicationGraph(ctx context.Context, grant query.Catalog, req QueryRequest) (*OAGQueryResult, error) {
	if grant == nil {
		return nil, &QueryError{Code: ErrPermissionDenied, Message: "catalog required"}
	}
	switch req.QueryType {
	case QueryRelationLookup, QueryNeighborhood, QueryEvidenceLookup, QueryExplain, QueryGraphTraverse:
		scoped := *s
		scoped.graphGrant = grant
		return scoped.Query(ctx, req)
	}
	return nil, &QueryError{Code: ErrUnsupportedQuery, Message: "expected graph query"}
}

func (s *registryGraph) object(e *registry.Entity) (BusinessObjectView, bool) {
	if e == nil || e.TenantID != s.tenant || e.LifecycleState != registry.LifecycleActive {
		return BusinessObjectView{}, false
	}
	props := e.Props
	if s.catalog != nil {
		typ, ok := s.catalog[e.EntityType]
		if !ok {
			return BusinessObjectView{}, false
		}
		props = map[string]any{}
		for field := range typ.Fields {
			if value, ok := e.Props[field]; ok {
				props[field] = value
			}
		}
	}
	return BusinessObjectView{ObjectID: e.ID, ObjectType: e.EntityType, Layer: "L3_INSTANCE", LifecycleState: e.LifecycleState, PrimaryProps: props}, true
}

func (s *registryGraph) get(ctx context.Context, id string) (BusinessObjectView, error) {
	if o, ok := s.objects[id]; ok {
		return o, nil
	}
	obj, err := s.registry.Get(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return BusinessObjectView{}, nil
	}
	if err != nil {
		return BusinessObjectView{}, err
	}
	o, ok := s.object(obj)
	if ok {
		s.objects[id] = o
	}
	return o, nil
}

func (s *registryGraph) Match(o BusinessObjectView, filters map[string]any) bool {
	return matchPropsFilter(o.PrimaryProps, filters)
}

func (s *registryGraph) Seeds(ctx context.Context, seed TraversalSeed, f query.RelationSelection) ([]BusinessObjectView, bool, error) {
	match := func(o BusinessObjectView) bool {
		return o.ObjectID != "" && (f.ObjectIDs == nil || slices.Contains(f.ObjectIDs, o.ObjectID)) &&
			(f.EntityTypes == nil || slices.Contains(f.EntityTypes, o.ObjectType)) && (seed.EntityType == "" || seed.EntityType == o.ObjectType) &&
			(seed.TextMatch == "" || strings.Contains(strings.ToLower(o.ObjectID), strings.ToLower(seed.TextMatch))) && s.Match(o, seed.Filters)
	}
	var rows []BusinessObjectView
	if seed.ObjectIDs != nil {
		for _, id := range seed.ObjectIDs {
			o, err := s.get(ctx, id)
			if err != nil {
				return nil, false, err
			}
			if match(o) {
				rows = append(rows, o)
			}
		}
		return rows, false, nil
	}
	if seed.EntityType == "" {
		return nil, false, &QueryError{Code: ErrInvalidConstraint, Message: "seed requires object_ids or entity_type"}
	}
	if _, ok := s.catalog[seed.EntityType]; s.catalog != nil && !ok {
		return nil, false, nil
	}
	res, err := query.Search(ctx, s.registry, query.SearchPlan{TenantID: s.tenant, EntityTypes: []string{seed.EntityType}, States: []registry.LifecycleState{registry.LifecycleActive}, Limit: defaultMaxPaths + 1, ScanBudget: 10000, Match: func(e *registry.Entity) bool { o, ok := s.object(e); return ok && match(o) }})
	if err != nil {
		return nil, false, err
	}
	for _, e := range res.Entities {
		o, _ := s.object(e)
		s.objects[o.ObjectID] = o
		rows = append(rows, o)
	}
	return rows, res.Truncated, nil
}

func (s *registryGraph) Links(ctx context.Context, f query.RelationSelection, limit int, evidence bool) ([]GraphLink, error) {
	links, err := s.reader.ReadRelations(ctx, query.RelationPlan{Tenant: s.tenant, Catalog: s.catalog, Selection: f, Limit: limit, Evidence: evidence})
	if err != nil {
		return nil, &QueryError{Code: ErrRegistryUnavailable, Message: err.Error()}
	}
	out := make([]GraphLink, 0, len(links))
	for _, item := range links {
		r := item.Relation
		l := GraphLink{Expected: max(1, len(r.ProvenanceRefs))}
		l.From = BusinessObjectView{ObjectID: r.FromEntityID, ObjectType: item.FromType, Layer: "L3_INSTANCE", LifecycleState: registry.LifecycleActive}
		l.To = BusinessObjectView{ObjectID: r.ToEntityID, ObjectType: item.ToType, Layer: "L3_INSTANCE", LifecycleState: registry.LifecycleActive}
		if s.traversal {
			l.From, err = s.get(ctx, r.FromEntityID)
			if err != nil {
				return nil, err
			}
			l.To, err = s.get(ctx, r.ToEntityID)
			if err != nil {
				return nil, err
			}
			if l.From.ObjectType != item.FromType || l.To.ObjectType != item.ToType {
				return nil, &QueryError{Code: ErrRegistryUnavailable, Message: "graph changed during read"}
			}
		}
		l.Relation = BusinessRelationView{RelationID: r.ID, RelationType: r.RelationType, FromObjectID: r.FromEntityID, ToObjectID: r.ToEntityID, EdgeLayer: "L3_TO_L3", RunID: r.RunID, ReviewState: r.ReviewState, LifecycleState: r.LifecycleState, Confidence: r.Confidence, EffectiveFrom: &r.EffectiveFrom, EffectiveTo: r.EffectiveTo, Properties: map[string]any{}}
		for _, k := range s.fields[r.RelationType] {
			if v, ok := r.Props[k]; ok {
				l.Relation.Properties[k] = v
			}
		}
		if evidence {
			for _, src := range item.Evidence {
				l.Evidence = append(l.Evidence, EvidenceSummary{EvidenceID: fmt.Sprintf("provenance:%d", src.ID), RelationID: r.ID, SourceID: src.SourceID, DocumentID: src.DocumentID, Locator: src.Locator, ProvenanceRefs: []int64{src.ID}})
			}
		}
		out = append(out, l)
	}
	return out, nil
}

// LiveProjection reads explicit links inside the graph's existing transaction.
// A canvas constrains both endpoints. Incident reads are for one-hop rules.
type LiveProjection struct {
	Tenant       string
	Model        *schema.OntologyModel
	At           time.Time
	Nodes, Kinds []string
	Incident     bool
	Limit        int
}

type transactionReader struct{ tx *sqlutil.Tx }

func (r transactionReader) ReadRelations(ctx context.Context, p query.RelationPlan) ([]query.Link, error) {
	return query.ReadRelations(ctx, r.tx, p)
}

func (p LiveProjection) Read(ctx context.Context, tx *sqlutil.Tx) (*OAGQueryResult, error) {
	if tx == nil || p.Model == nil || p.At.IsZero() || p.Limit < 1 || p.Limit > 10001 {
		return nil, query.ErrInvalid
	}
	scope := GraphScope{Tenant: p.Tenant, DefaultTime: p.At}
	src := &registryGraph{tenant: p.Tenant, reader: transactionReader{tx}, catalog: GraphCatalog(p.Model, p.Tenant, nil), fields: fieldNames(p.Model)}
	req := normalizeRequest(QueryRequest{QueryType: QueryRelationLookup, Target: Target{RelationTypes: p.Kinds, Direction: "both"}, Output: Output{IncludeEvidence: true}})
	req.Constraints.Limit = p.Limit
	within := p.Nodes
	if p.Incident {
		req.Target.ObjectIDs = p.Nodes
		within = nil
	}
	return readGraph(ctx, scope, src, req, within)
}
