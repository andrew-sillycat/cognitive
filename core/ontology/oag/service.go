package oag

import (
	"context"
	"fmt"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Service struct {
	graphGrant   query.Catalog
	currentModel func() *schema.OntologyModel
	ontology     *schema.OntologyModel
	registry     registry.RegistryStore
	relations    registry.RelationStore
	resolvers    map[string]FeatureResolver
}

func NewService(ontology *schema.OntologyModel, registryStore registry.RegistryStore, relationStore registry.RelationStore) *Service {
	return &Service{ontology: ontology, registry: registryStore, relations: relationStore, resolvers: map[string]FeatureResolver{}}
}

// NewLiveService captures the active package once per request, including hot swaps.
func NewLiveService(current func() *schema.OntologyModel, reg registry.RegistryStore, rel registry.RelationStore) *Service {
	s := NewService(current(), reg, rel)
	s.currentModel = current
	return s
}

func (s *Service) Query(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) {
	if s.currentModel != nil {
		bound := *s
		bound.ontology = s.currentModel()
		s = &bound
	}
	if req.Target.CaseID != "" || req.Target.EnterpriseID != "" || req.Constraints.AsOfMs != 0 || req.Constraints.ValidAtEpoch != "" || req.Query.Cypher != "" || req.Query.CypherParams != nil {
		return nil, &QueryError{Code: ErrInvalidConstraint, Message: "scope requires a domain adapter"}
	}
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
	case QueryRelationLookup, QueryNeighborhood, QueryEvidenceLookup, QueryExplain, QueryGraphTraverse:
		return s.readGraph(ctx, req)
	case QuerySchemaLookup:
		return s.querySchemaLookup(req)
	case QuerySchemaMeta:
		return s.querySchemaMeta(req)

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
	if req.Target.EntityTypes != nil && len(req.Target.EntityTypes) == 0 || req.Target.ObjectIDs != nil && len(req.Target.ObjectIDs) == 0 {
		return &OAGQueryResult{}, nil
	}
	if req.QueryType == QueryObjectLookup && req.Target.ObjectIDs != nil {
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
			return s.matchesInlineFilters(entity, req.Query.Filters) && (req.Query.Text == "" || s.matchesText(entity, req.Query.Text))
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

func (s *Service) matchesText(entity *registry.Entity, text string) bool {
	text = strings.ToLower(text)
	def := s.ontology.EntityTypes[entity.EntityType]
	for field, value := range entity.Props {
		if s.currentModel != nil {
			prop, ok := def.Properties[field]
			if !ok {
				prop, ok = def.Features[field]
			}
			prop.NormalizeFederatedFeature()
			if !ok || prop.Carrier != schema.CarrierInline || prop.Scope == "type" {
				continue
			}
		}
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
		ObjectID: entity.ID, ObjectType: entity.EntityType, Layer: "L3_INSTANCE", LifecycleState: entity.LifecycleState,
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

func capObjects(objects []BusinessObjectView, limit int) []BusinessObjectView {
	if len(objects) > limit {
		return objects[:limit]
	}
	return objects
}
