package graph

import "context"

// Node 图节点 — 对应一个 verified 实体实例在图库中的投影
type Node struct {
	EntityID   string         // 与 MySQL entity.id 一致，全局唯一
	EntityType string         // 作为图节点 Label
	TenantID   string         // 租户隔离
	Props      map[string]any // 只含 identity_fields + searchable 属性（轻量子集）
}

// Edge 图边 — 对应一条 entity_relation
type Edge struct {
	RelationID    string         // 与 MySQL entity_relation.relation_id 一致
	RelationType  string         // 作为图边 Type
	FromEntityID  string         // 起点 entity_id
	ToEntityID    string         // 终点 entity_id
	Props         map[string]any // confidence, discovery_mode 等
	Confidence    float64
	DiscoveryMode string // explicit / rule_based / llm_inferred
}

// TraversalResult 遍历结果
type TraversalResult struct {
	Nodes []Node
	Edges []Edge
	Paths []Path
}

// Path 一条遍历路径
type Path struct {
	Nodes []Node
	Edges []Edge
}

// TraversalOpts 遍历选项
type TraversalOpts struct {
	StartEntityID  string
	RelationTypes  []string // 为空则不限制边类型
	Direction      Direction
	MaxDepth       int     // 最大跳数
	MinConfidence  float64 // 置信度下限过滤
	Limit          int
}

// Direction 遍历方向
type Direction string

const (
	DirectionOut  Direction = "out"
	DirectionIn   Direction = "in"
	DirectionBoth Direction = "both"
)

// PatternMatch 图模式匹配请求
type PatternMatch struct {
	Cypher string         // 原生 Cypher 查询（高级用法）
	Params map[string]any // Cypher 参数
	Limit  int
}

// Store 图存储接口 — 具体实现由 memgraph 包提供
type Store interface {
	// 节点操作
	UpsertNode(ctx context.Context, node *Node) error
	DeleteNode(ctx context.Context, entityID string) error
	GetNode(ctx context.Context, entityID string) (*Node, error)

	// 边操作
	UpsertEdge(ctx context.Context, edge *Edge) error
	DeleteEdge(ctx context.Context, relationID string) error

	// 图遍历
	Traverse(ctx context.Context, opts TraversalOpts) (*TraversalResult, error)

	// 图模式匹配（原生 Cypher）
	Query(ctx context.Context, match PatternMatch) (*TraversalResult, error)

	// 批量操作
	BulkUpsertNodes(ctx context.Context, nodes []*Node) error
	BulkUpsertEdges(ctx context.Context, edges []*Edge) error

	// 生命周期
	Ping(ctx context.Context) error
	Close(ctx context.Context) error
}
