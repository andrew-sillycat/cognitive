package query

import "context"

// ObjectSet describes membership. A nil IDs slice is dynamic, [] is an empty static set.
type ObjectSet struct {
	EntityType string      `json:"entityType"`
	IDs        []string    `json:"ids"`
	Filters    []Filter    `json:"filters,omitempty"`
	Traversals []Traversal `json:"traversals,omitempty"`
	Operation  string      `json:"operation,omitempty"`
	Other      *ObjectSet  `json:"other,omitempty"`
	Sort       []SortField `json:"sort,omitempty"`
	Limit      int         `json:"limit,omitempty"`
	Offset     int         `json:"offset,omitempty"`
	Projection []string    `json:"projection,omitempty"`
	GroupBy    string      `json:"groupBy,omitempty"`
	Metric     string      `json:"metric,omitempty"`
}
type Filter struct {
	Property string `json:"property"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}
type Traversal struct {
	RelationType string   `json:"relationType"`
	Direction    string   `json:"direction"`
	TargetType   string   `json:"targetType"`
	Depth        int      `json:"depth,omitempty"`
	Filters      []Filter `json:"filters,omitempty"`
}
type SortField struct {
	Property  string `json:"property"`
	Direction string `json:"direction"`
}

// ExactAggregate keeps fixed-unit sums and rational means independent of
// JavaScript number precision. Count excludes null or absent measures.
type ExactAggregate struct {
	Unit  string `json:"unit"`
	Count int64  `json:"count"`
	Sum   string `json:"sum"`
	Avg   string `json:"avg"`
}
type Group struct {
	Exact *ExactAggregate `json:"exact,omitempty"`
	Key   any             `json:"key"`
	Count int             `json:"count"`
	Sum   *float64        `json:"sum"`
	Avg   *float64        `json:"avg"`
}
type Result struct {
	Entities   []map[string]any `json:"entities"`
	Total      int              `json:"total"`
	EntityType string           `json:"entityType"`
	Groups     []Group          `json:"groups,omitempty"`
	Plan       []string         `json:"plan"`
}
type Querier interface {
	Execute(context.Context, *ObjectSet) (*Result, error)
	Count(context.Context, *ObjectSet) (int, error)
}
