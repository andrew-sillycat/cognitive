package oag

import (
	"context"
	"fmt"
	"strings"

	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

type Service struct {
	ontology  *schema.OntologyModel
	registry  registry.RegistryStore
	relations registry.RelationStore
}

func NewService(ontology *schema.OntologyModel, registryStore registry.RegistryStore, relationStore registry.RelationStore) *Service {
	return &Service{ontology: ontology, registry: registryStore, relations: relationStore}
}

func (s *Service) Query(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) {
	req = normalizeRequest(req)
	switch req.QueryType {
	case QueryObjectLookup, QueryObjectSearch, QueryReviewQuery:
		return s.queryObjects(ctx, req)
	case QueryRelationLookup, QueryNeighborhood:
		return s.queryRelations(ctx, req)
	case QueryGraphTraverse:
		return s.queryGraphTraverse(ctx, req)
	case QuerySchemaLookup:
		return s.querySchemaLookup(req)
	case QuerySchemaMeta:
		return s.querySchemaMeta(req)
	case QueryEvidenceLookup, QueryExplain:
		return nil, &QueryError{Code: ErrUnsupportedQuery, Message: string(req.QueryType)}
	default:
		return nil, &QueryError{Code: ErrInvalidQueryType, Message: string(req.QueryType)}
	}
}

func normalizeRequest(req QueryRequest) QueryRequest {
	if req.Constraints.Limit <= 0 {
		req.Constraints.Limit = 20
	}
	if req.Constraints.Limit > 100 {
		req.Constraints.Limit = 100
	}
	if req.Constraints.PermissionScope == "" {
		req.Constraints.PermissionScope = ScopeAgentDefault
	}
	return req
}

func (s *Service) queryObjects(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) {
	states, err := allowedLifecycleStates(req)
	if err != nil {
		return nil, err
	}
	var objects []BusinessObjectView
	entityTypes := req.Target.EntityTypes
	if len(entityTypes) == 0 && req.QueryType == QueryObjectLookup {
		for _, id := range req.Target.ObjectIDs {
			entity, err := s.registry.Get(ctx, id)
			if err != nil {
				continue
			}
			if !lifecycleAllowed(entity.LifecycleState, states) || !tenantAllowed(entity.TenantID, req.Constraints.TenantID) {
				continue
			}
			objects = append(objects, objectView(entity))
		}
		return &OAGQueryResult{Objects: capObjects(objects, req.Constraints.Limit)}, nil
	}
	for _, entityType := range entityTypes {
		for _, state := range states {
			entities, err := s.registry.Query(ctx, registry.EntityFilter{EntityType: entityType, TenantID: req.Constraints.TenantID, LifecycleState: &state, Limit: req.Constraints.Limit})
			if err != nil {
				return nil, &QueryError{Code: ErrRegistryUnavailable, Message: err.Error()}
			}
			for _, entity := range entities {
				if !matchesFilters(entity, req.Query.Filters) {
					continue
				}
				if req.Query.Text != "" && !matchesText(entity, req.Query.Text) {
					continue
				}
				objects = append(objects, objectView(entity))
			}
		}
	}
	return &OAGQueryResult{Objects: capObjects(objects, req.Constraints.Limit)}, nil
}

func (s *Service) queryRelations(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) {
	states, err := allowedLifecycleStates(req)
	if err != nil {
		return nil, err
	}
	var result []BusinessRelationView
	for _, state := range states {
		filter := registry.RelationFilter{TenantID: req.Constraints.TenantID, LifecycleState: &state, Limit: req.Constraints.Limit}
		if len(req.Target.RelationTypes) > 0 {
			filter.RelationType = req.Target.RelationTypes[0]
		}
		if len(req.Target.ObjectIDs) > 0 {
			filter.FromEntityID = req.Target.ObjectIDs[0]
		}
		relations, err := s.relations.QueryRelations(ctx, filter)
		if err != nil {
			return nil, &QueryError{Code: ErrRegistryUnavailable, Message: err.Error()}
		}
		for _, relation := range relations {
			result = append(result, relationView(relation))
		}
	}
	return &OAGQueryResult{Relations: capRelations(result, req.Constraints.Limit)}, nil
}

func allowedLifecycleStates(req QueryRequest) ([]registry.LifecycleState, error) {
	if len(req.Constraints.LifecycleStates) == 0 {
		return []registry.LifecycleState{registry.LifecycleActive}, nil
	}
	if req.Constraints.PermissionScope != ScopeReviewer && req.Constraints.PermissionScope != ScopeAdmin {
		for _, state := range req.Constraints.LifecycleStates {
			if state != registry.LifecycleActive {
				return nil, &QueryError{Code: ErrPermissionDenied, Message: "lifecycle_state requires reviewer/admin scope"}
			}
		}
	}
	return req.Constraints.LifecycleStates, nil
}

func lifecycleAllowed(state registry.LifecycleState, allowed []registry.LifecycleState) bool {
	for _, item := range allowed {
		if state == item {
			return true
		}
	}
	return false
}

func tenantAllowed(entityTenant, requestTenant string) bool {
	return requestTenant == "" || entityTenant == requestTenant
}

func matchesText(entity *registry.Entity, text string) bool {
	text = strings.ToLower(text)
	for _, value := range entity.Props {
		if strings.Contains(strings.ToLower(toString(value)), text) {
			return true
		}
	}
	return false
}

func matchesFilters(entity *registry.Entity, filters map[string]any) bool {
	if len(filters) == 0 {
		return true
	}
	for key, expected := range filters {
		if strings.HasSuffix(key, "__gte") {
			propKey := strings.TrimSuffix(key, "__gte")
			if toString(entity.Props[propKey]) < toString(expected) {
				return false
			}
			continue
		}
		if toString(entity.Props[key]) != toString(expected) {
			return false
		}
	}
	return true
}

func toString(value any) string {
	return strings.ToLower(fmt.Sprint(value))
}

func objectView(entity *registry.Entity) BusinessObjectView {
	return BusinessObjectView{ObjectID: entity.ID, ObjectType: entity.EntityType, PrimaryProps: entity.Props, LifecycleState: entity.LifecycleState}
}

func relationView(relation *registry.RelationInstance) BusinessRelationView {
	return BusinessRelationView{RelationID: relation.ID, RelationType: relation.RelationType, FromObjectID: relation.FromEntityID, ToObjectID: relation.ToEntityID, RunID: relation.RunID, ReviewState: relation.ReviewState, LifecycleState: relation.LifecycleState, Confidence: relation.Confidence, ProvenanceRefs: relation.ProvenanceRefs}
}

func capObjects(objects []BusinessObjectView, limit int) []BusinessObjectView {
	if len(objects) > limit {
		return objects[:limit]
	}
	return objects
}

func capRelations(relations []BusinessRelationView, limit int) []BusinessRelationView {
	if len(relations) > limit {
		return relations[:limit]
	}
	return relations
}

func (s *Service) queryGraphTraverse(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) {
	if req.Traversal == nil {
		return nil, &QueryError{Code: ErrInvalidQueryType, Message: "graph_traverse requires traversal plan"}
	}
	executor := NewTraversalExecutor(s.registry, s.relations)
	traversal, err := executor.Execute(ctx, *req.Traversal, req.Constraints)
	if err != nil {
		return nil, &QueryError{Code: ErrRegistryUnavailable, Message: err.Error()}
	}
	result := &OAGQueryResult{Traversal: traversal}
	if traversal.Truncated {
		result.Warnings = append(result.Warnings, Warning{Code: "traversal_truncated", Message: "result set exceeded fan-out limit"})
	}
	return result, nil
}
