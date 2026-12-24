package oag

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	PlanStepRegistry = "registry"
	PlanStepBinding  = "binding"
)

type FederatedQueryPlan struct {
	ReleaseRef string                   `json:"release_ref"`
	Steps      []FederatedQueryPlanStep `json:"steps"`
}

type FederatedQueryPlanStep struct {
	ID           string         `json:"id"`
	Kind         string         `json:"kind"`
	EntityType   string         `json:"entity_type"`
	Features     []string       `json:"features"`
	BindingRef   string         `json:"binding_ref,omitempty"`
	ConnectorRef string         `json:"connector_ref,omitempty"`
	Filters      map[string]any `json:"filters,omitempty"`
	Freshness    string         `json:"freshness,omitempty"`
	Consistency  string         `json:"consistency,omitempty"`
}

type FeatureResolveRequest struct {
	Step      FederatedQueryPlanStep
	ObjectIDs []string
	TenantID  string
	AsOf      *time.Time
	ValidAt   *time.Time
}

type FeatureResolveResult struct {
	Values           map[string]registry.FeatureValue
	Refs             map[string][]registry.FeatureRef
	MatchedObjectIDs []string
	Warnings         []Warning
}

// FeatureResolver is implemented by TSDB, object-store, vector-store and
// other connector adapters. A resolver must honor Step.Filters when present
// and report matching object IDs; this lets OAG intersect federated predicates
// without knowing the connector's native query language.
type FeatureResolver interface {
	Resolve(ctx context.Context, request FeatureResolveRequest) (*FeatureResolveResult, error)
}

func (s *Service) RegisterFeatureResolver(connectorRef string, resolver FeatureResolver) {
	if connectorRef == "" || resolver == nil {
		return
	}
	if s.resolvers == nil {
		s.resolvers = make(map[string]FeatureResolver)
	}
	s.resolvers[connectorRef] = resolver
}

func (s *Service) BuildQueryPlan(ctx context.Context, request QueryRequest) (*FederatedQueryPlan, error) {
	request = normalizeRequest(request)
	if err := validateQueryConstraints(request.Constraints); err != nil {
		return nil, err
	}
	if s.ontology == nil {
		return nil, &QueryError{Code: ErrRegistryUnavailable, Message: "ontology model not loaded"}
	}
	entityTypes, err := s.resolvePlanEntityTypes(ctx, request)
	if err != nil {
		return nil, err
	}
	if err := s.validateReleaseRef(request.ReleaseRef); err != nil {
		return nil, err
	}
	if err := s.validateRequestedFeatures(request, entityTypes); err != nil {
		return nil, err
	}
	plan := &FederatedQueryPlan{ReleaseRef: s.releaseRef(request.ReleaseRef)}
	bindings := make(map[string]schema.StorageBindingDef, len(s.ontology.StorageBindings))
	for _, binding := range s.ontology.StorageBindings {
		bindings[binding.Ref] = binding
	}

	for _, entityType := range entityTypes {
		entity, ok := s.ontology.EntityTypes[entityType]
		if !ok {
			return nil, &QueryError{Code: ErrInvalidFeature, Message: fmt.Sprintf("entity type %s is not declared", entityType)}
		}
		if err := entity.NormalizeObjectFeatures(); err != nil {
			return nil, &QueryError{Code: ErrInvalidFeature, Message: err.Error()}
		}
		selected := selectedFeaturesForEntity(request, entityType, entity)
		filters := filterFeaturesForEntity(request.Query.Filters, entityType, entity)
		for feature := range filters {
			if _, exists := selected[feature]; !exists {
				selected[feature] = struct{}{}
			}
		}

		var inline []string
		var bindingSteps []FederatedQueryPlanStep
		featureNames := sortedFeatureNames(selected)
		for _, featureName := range featureNames {
			feature, ok := entity.Properties[featureName]
			if !ok {
				return nil, &QueryError{Code: ErrInvalidFeature, Message: fmt.Sprintf("feature %s.%s is not declared", entityType, featureName)}
			}
			feature.NormalizeFederatedFeature()
			if feature.Carrier == schema.CarrierInline {
				inline = append(inline, featureName)
				continue
			}
			if feature.BindingRef == "" {
				return nil, &QueryError{Code: ErrBindingUnavailable, Message: fmt.Sprintf("feature %s.%s has no binding_ref", entityType, featureName)}
			}
			binding, ok := bindings[feature.BindingRef]
			if !ok {
				return nil, &QueryError{Code: ErrBindingUnavailable, Message: fmt.Sprintf("binding %s is not available", feature.BindingRef)}
			}
			if binding.EntityType != entityType || binding.Feature != featureName {
				return nil, &QueryError{Code: ErrBindingUnavailable, Message: fmt.Sprintf("binding %s targets %s.%s, not %s.%s", binding.Ref, binding.EntityType, binding.Feature, entityType, featureName)}
			}
			consistency := firstNonEmpty(request.Constraints.Consistency, binding.Consistency)
			freshness := firstNonEmpty(request.Constraints.Freshness[entityType+"."+featureName], request.Constraints.Freshness[featureName], binding.Freshness)
			bindingSteps = append(bindingSteps, FederatedQueryPlanStep{
				ID: fmt.Sprintf("binding:%s:%s", entityType, featureName), Kind: PlanStepBinding,
				EntityType: entityType, Features: []string{featureName}, BindingRef: binding.Ref,
				ConnectorRef: binding.ConnectorRef, Filters: filters[featureName],
				Freshness: freshness, Consistency: consistency,
			})
		}
		plan.Steps = append(plan.Steps, FederatedQueryPlanStep{
			ID: "registry:" + entityType, Kind: PlanStepRegistry, EntityType: entityType,
			Features: inline, Consistency: request.Constraints.Consistency,
		})
		plan.Steps = append(plan.Steps, bindingSteps...)
	}
	return plan, nil
}

func (s *Service) validateRequestedFeatures(request QueryRequest, entityTypes []string) error {
	paths := append(append([]string(nil), request.Target.FeaturePaths...), request.Target.PropertyPaths...)
	for key := range request.Query.Filters {
		paths = append(paths, filterBaseName(key))
	}
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			return &QueryError{Code: ErrInvalidFeature, Message: "feature path cannot be empty"}
		}
		matched := false
		for _, entityType := range entityTypes {
			entity, ok := s.ontology.EntityTypes[entityType]
			if !ok {
				continue
			}
			if err := entity.NormalizeObjectFeatures(); err != nil {
				return &QueryError{Code: ErrInvalidFeature, Message: err.Error()}
			}
			if _, ok := resolveFeaturePath(path, entityType, entity); ok {
				matched = true
				break
			}
		}
		if !matched {
			return &QueryError{Code: ErrInvalidFeature, Message: fmt.Sprintf("feature path %q is not declared on the target entity types", path)}
		}
	}
	return nil
}

func (s *Service) resolvePlanEntityTypes(ctx context.Context, request QueryRequest) ([]string, error) {
	types := append([]string(nil), request.Target.EntityTypes...)
	seen := make(map[string]struct{}, len(types))
	for _, entityType := range types {
		seen[entityType] = struct{}{}
	}
	if len(types) == 0 {
		for _, objectID := range request.Target.ObjectIDs {
			entity, err := s.registry.Get(ctx, objectID)
			if err != nil || entity == nil || !tenantAllowed(entity.TenantID, request.Constraints.TenantID) {
				continue
			}
			if _, duplicate := seen[entity.EntityType]; duplicate {
				continue
			}
			seen[entity.EntityType] = struct{}{}
			types = append(types, entity.EntityType)
		}
	}
	if len(types) == 0 && (len(request.Target.FeaturePaths) > 0 || len(request.Target.PropertyPaths) > 0) {
		return nil, &QueryError{Code: ErrInvalidFeature, Message: "feature selection requires an entity type or resolvable object id"}
	}
	sort.Strings(types)
	return types, nil
}

func selectedFeaturesForEntity(request QueryRequest, entityType string, entity schema.EntityTypeDef) map[string]struct{} {
	selected := map[string]struct{}{}
	paths := append(append([]string(nil), request.Target.FeaturePaths...), request.Target.PropertyPaths...)
	for _, path := range paths {
		if feature, ok := resolveFeaturePath(path, entityType, entity); ok {
			selected[feature] = struct{}{}
		}
	}
	return selected
}

func filterFeaturesForEntity(filters map[string]any, entityType string, entity schema.EntityTypeDef) map[string]map[string]any {
	result := map[string]map[string]any{}
	for key, value := range filters {
		base := filterBaseName(key)
		featureName, ok := resolveFeaturePath(base, entityType, entity)
		if !ok {
			continue
		}
		if result[featureName] == nil {
			result[featureName] = map[string]any{}
		}
		result[featureName][key] = value
	}
	return result
}

func resolveFeaturePath(path, entityType string, entity schema.EntityTypeDef) (string, bool) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", false
	}
	parts := strings.Split(path, ".")
	if len(parts) > 1 && parts[0] == entityType {
		parts = parts[1:]
	} else if len(parts) > 1 {
		if _, declared := entity.Properties[parts[0]]; !declared {
			return "", false
		}
	}
	feature := parts[0]
	_, ok := entity.Properties[feature]
	return feature, ok
}

func filterBaseName(key string) string {
	for _, suffix := range []string{"__gte", "__lte", "__gt", "__lt", "__neq", "__in", "__contains"} {
		if strings.HasSuffix(key, suffix) {
			return strings.TrimSuffix(key, suffix)
		}
	}
	return key
}

func sortedFeatureNames(features map[string]struct{}) []string {
	result := make([]string, 0, len(features))
	for feature := range features {
		result = append(result, feature)
	}
	sort.Strings(result)
	return result
}

func (s *Service) releaseRef(requested string) string {
	if requested != "" {
		return requested
	}
	if s.ontology.Source != nil && s.ontology.Source.SolutionID != "" {
		return fmt.Sprintf("solution://%s@%s", s.ontology.Source.SolutionID, s.ontology.Source.SolutionVersion)
	}
	return fmt.Sprintf("ontology://%s@%s", s.ontology.Domain, s.ontology.Version)
}

func (s *Service) validateReleaseRef(requested string) error {
	if requested == "" || requested == s.ontology.Version || requested == s.releaseRef("") {
		return nil
	}
	return &QueryError{Code: ErrReleaseMismatch, Message: fmt.Sprintf("requested release %q does not match %q", requested, s.releaseRef(""))}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (s *Service) executeFederatedPlan(ctx context.Context, request QueryRequest, plan *FederatedQueryPlan, entities []*registry.Entity) ([]BusinessObjectView, []Warning, error) {
	explicitSelection := len(request.Target.FeaturePaths)+len(request.Target.PropertyPaths) > 0
	selectedInline := map[string]map[string]struct{}{}
	for _, step := range plan.Steps {
		if step.Kind != PlanStepRegistry {
			continue
		}
		if selectedInline[step.EntityType] == nil {
			selectedInline[step.EntityType] = map[string]struct{}{}
		}
		if s.currentModel != nil && !explicitSelection {
			// An active release may drop an inline field while older data is
			// still in the ledger. Resolve the visible fields once per type.
			def := s.ontology.EntityTypes[step.EntityType]
			if err := def.NormalizeObjectFeatures(); err != nil {
				return nil, nil, err
			}
			for name, prop := range def.Properties {
				prop.NormalizeFederatedFeature()
				if prop.Carrier == schema.CarrierInline && prop.Scope != "type" {
					selectedInline[step.EntityType][name] = struct{}{}
				}
			}
			continue
		}
		for _, feature := range step.Features {
			selectedInline[step.EntityType][feature] = struct{}{}
		}
	}

	entityByID := make(map[string]*registry.Entity, len(entities))
	viewByID := make(map[string]*BusinessObjectView, len(entities))
	order := make([]string, 0, len(entities))
	for _, entity := range entities {
		entity.NormalizeFeatureStorage()
		view := objectView(entity, selectedInline[entity.EntityType], explicitSelection || s.currentModel != nil)
		view.SchemaReleaseRef = firstNonEmpty(entity.SchemaReleaseRef, plan.ReleaseRef)
		entityByID[entity.ID] = entity
		viewByID[entity.ID] = &view
		order = append(order, entity.ID)
	}
	allowed := make(map[string]bool, len(entities))
	for _, id := range order {
		allowed[id] = true
	}
	var warnings []Warning

	for _, step := range plan.Steps {
		if step.Kind != PlanStepBinding || len(step.Features) == 0 {
			continue
		}
		feature := step.Features[0]
		var objectIDs []string
		for _, id := range order {
			if entityByID[id].EntityType == step.EntityType {
				objectIDs = append(objectIDs, id)
			}
		}
		if len(objectIDs) == 0 {
			continue
		}

		resolver := s.resolvers[step.ConnectorRef]
		if resolver == nil {
			if len(step.Filters) > 0 || request.Constraints.PartialResultPolicy == PartialRequireComplete {
				return nil, warnings, &QueryError{Code: ErrResolverUnavailable, Message: fmt.Sprintf("no resolver registered for %s", step.ConnectorRef)}
			}
			for _, objectID := range objectIDs {
				entity := entityByID[objectID]
				if refs := entity.FeatureRefs[feature]; len(refs) > 0 {
					ensureFeatureRefs(viewByID[objectID])[feature] = refs
				}
				viewByID[objectID].Partial = true
			}
			warnings = append(warnings, Warning{Code: "feature_resolver_unavailable", Message: fmt.Sprintf("%s returned references only; resolver %s is not registered", step.EntityType+"."+feature, step.ConnectorRef)})
			continue
		}

		resolved, err := resolver.Resolve(ctx, FeatureResolveRequest{
			Step: step, ObjectIDs: objectIDs, TenantID: request.Constraints.TenantID,
			AsOf: request.Constraints.AsOf, ValidAt: request.Constraints.ValidAt,
		})
		if err != nil {
			if len(step.Filters) > 0 || request.Constraints.PartialResultPolicy == PartialRequireComplete {
				return nil, warnings, &QueryError{Code: ErrBindingUnavailable, Message: fmt.Sprintf("resolve %s: %v", step.BindingRef, err)}
			}
			for _, objectID := range objectIDs {
				viewByID[objectID].Partial = true
			}
			warnings = append(warnings, Warning{Code: "feature_resolve_failed", Message: fmt.Sprintf("binding %s failed: %v", step.BindingRef, err)})
			continue
		}
		if resolved == nil {
			resolved = &FeatureResolveResult{}
		}
		warnings = append(warnings, resolved.Warnings...)
		for objectID, value := range resolved.Values {
			if view := viewByID[objectID]; view != nil {
				ensureFeatures(view)[feature] = value
				view.PrimaryProps[feature] = value.Value
			}
		}
		for objectID, refs := range resolved.Refs {
			if view := viewByID[objectID]; view != nil {
				ensureFeatureRefs(view)[feature] = refs
			}
		}

		if len(step.Filters) > 0 {
			matched := make(map[string]struct{})
			if resolved.MatchedObjectIDs != nil {
				for _, id := range resolved.MatchedObjectIDs {
					matched[id] = struct{}{}
				}
			} else {
				for id, value := range resolved.Values {
					if matchesValueFilters(value.Value, step.Filters) {
						matched[id] = struct{}{}
					}
				}
			}
			for _, id := range objectIDs {
				if _, ok := matched[id]; !ok {
					allowed[id] = false
				}
			}
		}
	}

	views := make([]BusinessObjectView, 0, len(order))
	for _, id := range order {
		if allowed[id] {
			views = append(views, *viewByID[id])
		}
	}
	return views, warnings, nil
}

func ensureFeatures(view *BusinessObjectView) map[string]registry.FeatureValue {
	if view.Features == nil {
		view.Features = map[string]registry.FeatureValue{}
	}
	return view.Features
}

func ensureFeatureRefs(view *BusinessObjectView) map[string][]registry.FeatureRef {
	if view.FeatureRefs == nil {
		view.FeatureRefs = map[string][]registry.FeatureRef{}
	}
	return view.FeatureRefs
}

func (s *Service) hasExternalFilters(request QueryRequest) bool {
	for _, entityType := range request.Target.EntityTypes {
		entity, ok := s.ontology.EntityTypes[entityType]
		if !ok {
			continue
		}
		_ = entity.NormalizeObjectFeatures()
		for key := range request.Query.Filters {
			featureName, ok := resolveFeaturePath(filterBaseName(key), entityType, entity)
			if !ok {
				continue
			}
			feature := entity.Properties[featureName]
			feature.NormalizeFederatedFeature()
			if feature.Carrier != schema.CarrierInline {
				return true
			}
		}
	}
	return false
}

func (s *Service) matchesInlineFilters(entity *registry.Entity, filters map[string]any) bool {
	definition, declaredType := s.ontology.EntityTypes[entity.EntityType]
	if declaredType {
		_ = definition.NormalizeObjectFeatures()
	}
	for key, expected := range filters {
		base := filterBaseName(key)
		featureName := base
		if declaredType {
			if resolved, ok := resolveFeaturePath(base, entity.EntityType, definition); ok {
				featureName = resolved
				feature := definition.Properties[featureName]
				feature.NormalizeFederatedFeature()
				if feature.Carrier != schema.CarrierInline {
					continue
				}
			}
		}
		value, exists := entity.InlineFeature(featureName)
		if !exists || !matchesFilter(value.Value, key, expected) {
			return false
		}
	}
	return true
}

func matchesValueFilters(value any, filters map[string]any) bool {
	for key, expected := range filters {
		if !matchesFilter(value, key, expected) {
			return false
		}
	}
	return true
}

func matchesFilter(actual any, key string, expected any) bool {
	operator := "eq"
	for suffix, op := range map[string]string{
		"__gte": "gte", "__lte": "lte", "__gt": "gt", "__lt": "lt",
		"__neq": "neq", "__in": "in", "__contains": "contains",
	} {
		if strings.HasSuffix(key, suffix) {
			operator = op
			break
		}
	}
	switch operator {
	case "eq":
		return valuesEqual(actual, expected)
	case "neq":
		return !valuesEqual(actual, expected)
	case "gte", "lte", "gt", "lt":
		comparison, ok := compareValues(actual, expected)
		if !ok {
			return false
		}
		switch operator {
		case "gte":
			return comparison >= 0
		case "lte":
			return comparison <= 0
		case "gt":
			return comparison > 0
		default:
			return comparison < 0
		}
	case "contains":
		return strings.Contains(strings.ToLower(fmt.Sprint(actual)), strings.ToLower(fmt.Sprint(expected)))
	case "in":
		value := reflect.ValueOf(expected)
		if value.Kind() != reflect.Array && value.Kind() != reflect.Slice {
			return false
		}
		for index := 0; index < value.Len(); index++ {
			if valuesEqual(actual, value.Index(index).Interface()) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func valuesEqual(left, right any) bool {
	if l, ok := numericValue(left); ok {
		if r, ok := numericValue(right); ok {
			return l == r
		}
	}
	return reflect.DeepEqual(left, right) || fmt.Sprint(left) == fmt.Sprint(right)
}

func compareValues(left, right any) (int, bool) {
	if l, ok := numericValue(left); ok {
		if r, ok := numericValue(right); ok {
			switch {
			case l < r:
				return -1, true
			case l > r:
				return 1, true
			default:
				return 0, true
			}
		}
	}
	l, lok := left.(string)
	r, rok := right.(string)
	if !lok || !rok {
		return 0, false
	}
	return strings.Compare(l, r), true
}

func numericValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case int:
		return float64(typed), true
	case int8:
		return float64(typed), true
	case int16:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case uint:
		return float64(typed), true
	case uint8:
		return float64(typed), true
	case uint16:
		return float64(typed), true
	case uint32:
		return float64(typed), true
	case uint64:
		return float64(typed), true
	case float32:
		return float64(typed), true
	case float64:
		return typed, true
	case string:
		parsed, err := strconv.ParseFloat(typed, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}
