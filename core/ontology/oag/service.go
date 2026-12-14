package oag

import (
	"context"
	"fmt"
	"strings"

	"dintal.io/ontology/query"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

type Service struct {
	ontology  *schema.OntologyModel
	registry  registry.RegistryStore
	relations registry.RelationStore
	resolvers map[string]FeatureResolver
}

func NewService(ontology *schema.OntologyModel, registryStore registry.RegistryStore, relationStore registry.RelationStore) *Service {
	return &Service{ontology: ontology, registry: registryStore, relations: relationStore, resolvers: map[string]FeatureResolver{}}
}

func (s *Service) Query(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) {
	req = normalizeRequest(req)
	if err := validateQueryConstraints(req.Constraints); err != nil {
		return nil, err
	}
	if req.ReleaseRef != "" && s.ontology != nil {
		if err := s.validateReleaseRef(req.ReleaseRef); err != nil {
			return nil, err
		}
	}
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

func validateQueryConstraints(constraints Constraints) error {
	switch constraints.PartialResultPolicy {
	case PartialAllowWithWarnings, PartialRequireComplete:
	default:
		return &QueryError{Code: ErrInvalidConstraint, Message: fmt.Sprintf("partial_result_policy %q is invalid", constraints.PartialResultPolicy)}
	}
	switch constraints.Consistency {
	case schema.ConsistencyStrong, schema.ConsistencySnapshot, schema.ConsistencyEventual:
	default:
		return &QueryError{Code: ErrInvalidConstraint, Message: fmt.Sprintf("consistency %q is invalid", constraints.Consistency)}
	}
	return nil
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
	if req.Constraints.PartialResultPolicy == "" {
		req.Constraints.PartialResultPolicy = PartialAllowWithWarnings
	}
	if req.Constraints.Consistency == "" {
		req.Constraints.Consistency = schema.ConsistencySnapshot
	}
	return req
}

func (s *Service) queryObjects(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) {
	states, err := allowedLifecycleStates(req)
	if err != nil {
		return nil, err
	}
	plan, err := s.BuildQueryPlan(ctx, req)
	if err != nil {
		return nil, err
	}
	var entities []*registry.Entity
	var warnings []Warning
	resultSetPartial := false
	entityTypes := req.Target.EntityTypes
	if req.QueryType == QueryObjectLookup && len(req.Target.ObjectIDs) > 0 {
		for _, id := range req.Target.ObjectIDs {
			entity, err := s.registry.Get(ctx, id)
			if err != nil {
				continue
			}
			if !lifecycleAllowed(entity.LifecycleState, states) || !tenantAllowed(entity.TenantID, req.Constraints.TenantID) {
				continue
			}
			if len(entityTypes) > 0 && !containsString(entityTypes, entity.EntityType) {
				continue
			}
			if !s.matchesInlineFilters(entity, req.Query.Filters) {
				continue
			}
			entities = append(entities, entity)
		}
	} else {
		match := func(entity *registry.Entity) bool {
			return s.matchesInlineFilters(entity, req.Query.Filters) && (req.Query.Text == "" || matchesText(entity, req.Query.Text))
		}
		if s.hasExternalFilters(req) {
			// External predicates are evaluated later, after resolving feature values.
			candidateLimit := max(100, req.Constraints.Limit*10)
			for _, entityType := range entityTypes {
				for _, state := range states {
					candidates, err := s.registry.Query(ctx, registry.EntityFilter{EntityType: entityType, TenantID: req.Constraints.TenantID, LifecycleState: &state, Limit: candidateLimit + 1})
					if err != nil {
						return nil, &QueryError{Code: ErrRegistryUnavailable, Message: err.Error()}
					}
					if len(candidates) > candidateLimit {
						if req.Constraints.PartialResultPolicy == PartialRequireComplete {
							return nil, &QueryError{Code: ErrLimitExceeded, Message: fmt.Sprintf("external filters require more than %d registry candidates for %s/%s", candidateLimit, entityType, state)}
						}
						candidates = candidates[:candidateLimit]
						resultSetPartial = true
					}
					for _, entity := range candidates {
						if match(entity) {
							entities = append(entities, entity)
						}
					}
				}
			}
			if resultSetPartial {
				warnings = append(warnings, Warning{Code: "federated_filter_candidate_window", Message: fmt.Sprintf("external filters evaluated over at most %d registry candidates per type/state", candidateLimit)})
			}
		} else {
			const scanBudget = 10000
			result, err := query.Search(ctx, s.registry, query.SearchPlan{
				TenantID: req.Constraints.TenantID, EntityTypes: entityTypes, States: states,
				Limit: req.Constraints.Limit, ScanBudget: scanBudget, Match: match,
			})
			if err != nil {
				return nil, &QueryError{Code: ErrRegistryUnavailable, Message: err.Error()}
			}
			entities = result.Entities
			if result.Truncated {
				message := fmt.Sprintf("object search stopped after %d registry candidates", scanBudget)
				if req.Constraints.PartialResultPolicy == PartialRequireComplete {
					return nil, &QueryError{Code: ErrLimitExceeded, Message: message}
				}
				resultSetPartial = true
				warnings = append(warnings, Warning{Code: "object_set_scan_budget", Message: message})
			}
		}
	}

	objects, federationWarnings, err := s.executeFederatedPlan(ctx, req, plan, entities)
	if err != nil {
		return nil, err
	}
	warnings = append(warnings, federationWarnings...)
	objects = capObjects(objects, req.Constraints.Limit)
	for _, object := range objects {
		if object.Partial {
			resultSetPartial = true
			break
		}
	}
	result := &OAGQueryResult{Objects: objects, Warnings: warnings, Partial: resultSetPartial}
	if req.Output.IncludeQueryPlan {
		result.QueryPlan = plan
	}
	return result, nil
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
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

func toString(value any) string {
	return strings.ToLower(fmt.Sprint(value))
}

func objectView(entity *registry.Entity, selected map[string]struct{}, explicitSelection bool) BusinessObjectView {
	view := BusinessObjectView{
		ObjectID: entity.ID, ObjectType: entity.EntityType, LifecycleState: entity.LifecycleState,
		PrimaryProps: map[string]any{}, SchemaReleaseRef: entity.SchemaReleaseRef,
	}
	if !explicitSelection {
		for name, value := range entity.InlineValues {
			view.PrimaryProps[name] = value.Value
			ensureFeatures(&view)[name] = value
		}
		return view
	}
	for name := range selected {
		if value, ok := entity.InlineFeature(name); ok {
			view.PrimaryProps[name] = value.Value
			ensureFeatures(&view)[name] = value
		}
	}
	return view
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
