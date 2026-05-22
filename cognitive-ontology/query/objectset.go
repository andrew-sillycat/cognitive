package query

import "context"

// ObjectSet 可组合查询语义
type ObjectSet struct {
	EntityType string
	Filters    []Filter
	Traversals []Traversal
	Sort       []SortField
	Limit      int
	Offset     int
	Projection []string
}

// Filter 过滤条件
type Filter struct {
	Property string
	Operator string // eq, neq, gt, lt, gte, lte, in, between, contains
	Value    any
}

// Traversal 关系遍历
type Traversal struct {
	RelationType string
	Direction    string // outgoing | incoming
	TargetType   string
	Depth        int
}

// SortField 排序字段
type SortField struct {
	Property  string
	Direction string // asc | desc
}

// Result 查询结果
type Result struct {
	Entities []map[string]any
	Total    int
}

// Querier 查询接口
type Querier interface {
	Execute(ctx context.Context, set *ObjectSet) (*Result, error)
	Count(ctx context.Context, set *ObjectSet) (int, error)
}
