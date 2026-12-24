package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

type oagTool struct {
	service *oag.Service
}

func (t oagTool) Name() string { return "business_graph_query" }

func (t oagTool) Description() string {
	return "Query trusted business objects, relations, neighborhoods, evidence, and review views through OAG."
}

func (t oagTool) Execute(ctx context.Context, params map[string]any) (string, error) {
	req, err := parseOAGQueryRequest(params)
	if err != nil {
		return "", err
	}
	result, err := t.service.Query(ctx, req)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func RegisterOAGTools(registry ToolRegistry, service *oag.Service) error {
	return registry.Register(oagTool{service: service})
}

func parseOAGQueryRequest(params map[string]any) (oag.QueryRequest, error) {
	queryType := stringParam(params, "query_type")
	if queryType == "" {
		return oag.QueryRequest{}, fmt.Errorf("query_type is required")
	}
	return oag.QueryRequest{
		QueryType:   oag.QueryType(queryType),
		Target:      parseOAGTarget(mapParam(params, "target")),
		Query:       parseOAGQuery(mapParam(params, "query")),
		Constraints: parseOAGConstraints(mapParam(params, "constraints")),
		Output:      parseOAGOutput(mapParam(params, "output")),
	}, nil
}

func parseOAGTarget(params map[string]any) oag.Target {
	return oag.Target{
		ObjectIDs:     stringSliceParam(params, "object_ids"),
		RelationIDs:   stringSliceParam(params, "relation_ids"),
		EntityTypes:   stringSliceParam(params, "entity_types"),
		RelationTypes: stringSliceParam(params, "relation_types"),
		PropertyPaths: stringSliceParam(params, "property_paths"),
	}
}

func parseOAGQuery(params map[string]any) oag.Query {
	return oag.Query{
		Text:          stringParam(params, "text"),
		RetrievalMode: stringParam(params, "retrieval_mode"),
		VectorFields:  stringSliceParam(params, "vector_fields"),
		Filters:       mapParam(params, "filters"),
	}
}

func parseOAGConstraints(params map[string]any) oag.Constraints {
	return oag.Constraints{
		TenantID:             stringParam(params, "tenant_id"),
		LifecycleStates:        qualityStatesParam(params, "lifecycle_states"),
		PermissionScope:      stringParam(params, "permission_scope"),
		MaxDepth:             intParam(params, "max_depth"),
		Limit:                intParam(params, "limit"),
		RelationLimitPerNode: intParam(params, "relation_limit_per_node"),
	}
}

func parseOAGOutput(params map[string]any) oag.Output {
	return oag.Output{
		Evidence:             stringParam(params, "evidence"),
		IncludeSourceSummary: boolParam(params, "include_source_summary"),
		IncludeExplanation:   boolParam(params, "include_explanation"),
	}
}

func mapParam(params map[string]any, key string) map[string]any {
	v, _ := params[key].(map[string]any)
	return v
}

func stringSliceParam(params map[string]any, key string) []string {
	values, ok := params[key].([]any)
	if !ok {
		strings, _ := params[key].([]string)
		return strings
	}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if s, ok := value.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

func qualityStatesParam(params map[string]any, key string) []registry.LifecycleState {
	values := stringSliceParam(params, key)
	states := make([]registry.LifecycleState, 0, len(values))
	for _, value := range values {
		states = append(states, registry.LifecycleState(value))
	}
	return states
}

func intParam(params map[string]any, key string) int {
	switch value := params[key].(type) {
	case int:
		return value
	case float64:
		return int(value)
	default:
		return 0
	}
}

func boolParam(params map[string]any, key string) bool {
	v, _ := params[key].(bool)
	return v
}
