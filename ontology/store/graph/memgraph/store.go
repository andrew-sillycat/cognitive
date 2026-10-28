package memgraph

import (
	"context"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"dintal.io/ontology/store/graph"
)

// Config Memgraph 连接配置
type Config struct {
	URI string // bolt://localhost:7687
}

// Store Memgraph 图存储实现
type Store struct {
	driver neo4j.DriverWithContext
}

// New 创建 Memgraph Store 实例
func New(cfg Config) (*Store, error) {
	driver, err := neo4j.NewDriverWithContext(cfg.URI, neo4j.NoAuth())
	if err != nil {
		return nil, fmt.Errorf("memgraph: new driver: %w", err)
	}
	return &Store{driver: driver}, nil
}

func (s *Store) Ping(ctx context.Context) error {
	return s.driver.VerifyConnectivity(ctx)
}

func (s *Store) Close(ctx context.Context) error {
	return s.driver.Close(ctx)
}

// --- 节点操作 ---

func (s *Store) UpsertNode(ctx context.Context, node *graph.Node) error {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	// MERGE on entity_id, SET label + props
	cypher := fmt.Sprintf(
		`MERGE (n {entity_id: $entity_id})
		 SET n:%s, n.entity_type = $entity_type, n.tenant_id = $tenant_id
		 SET n += $props`,
		escapeCypherLabel(node.EntityType),
	)
	params := map[string]any{
		"entity_id":   node.EntityID,
		"entity_type": node.EntityType,
		"tenant_id":   node.TenantID,
		"props":       flattenProps(node.Props),
	}

	_, err := session.Run(ctx, cypher, params)
	return err
}

func (s *Store) DeleteNode(ctx context.Context, entityID string) error {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx,
		`MATCH (n {entity_id: $entity_id}) DETACH DELETE n`,
		map[string]any{"entity_id": entityID},
	)
	return err
}

func (s *Store) GetNode(ctx context.Context, entityID string) (*graph.Node, error) {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.Run(ctx,
		`MATCH (n {entity_id: $entity_id}) RETURN n`,
		map[string]any{"entity_id": entityID},
	)
	if err != nil {
		return nil, err
	}

	if result.Next(ctx) {
		record := result.Record()
		nodeVal, _ := record.Get("n")
		return nodeFromNeo4j(nodeVal), nil
	}
	return nil, nil
}

// --- 边操作 ---

func (s *Store) UpsertEdge(ctx context.Context, edge *graph.Edge) error {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	cypher := fmt.Sprintf(
		`MATCH (a {entity_id: $from_id})
		 MATCH (b {entity_id: $to_id})
		 MERGE (a)-[r:%s {relation_id: $relation_id}]->(b)
		 SET r.confidence = $confidence, r.discovery_mode = $discovery_mode
		 SET r += $props`,
		escapeCypherLabel(edge.RelationType),
	)
	params := map[string]any{
		"from_id":        edge.FromEntityID,
		"to_id":          edge.ToEntityID,
		"relation_id":    edge.RelationID,
		"confidence":     edge.Confidence,
		"discovery_mode": edge.DiscoveryMode,
		"props":          flattenProps(edge.Props),
	}

	_, err := session.Run(ctx, cypher, params)
	return err
}

func (s *Store) DeleteEdge(ctx context.Context, relationID string) error {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx,
		`MATCH ()-[r {relation_id: $relation_id}]-() DELETE r`,
		map[string]any{"relation_id": relationID},
	)
	return err
}

// --- 遍历 ---

func (s *Store) Traverse(ctx context.Context, opts graph.TraversalOpts) (*graph.TraversalResult, error) {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	// 构建方向和关系类型约束
	relPattern := buildRelPattern(opts.RelationTypes, opts.Direction)
	depth := opts.MaxDepth
	if depth <= 0 {
		depth = 3
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 100
	}

	cypher := fmt.Sprintf(
		`MATCH path = (start {entity_id: $start_id})%s*1..%d(end)
		 WHERE ALL(r IN relationships(path) WHERE r.confidence >= $min_conf)
		 RETURN path
		 LIMIT %d`,
		relPattern, depth, limit,
	)
	params := map[string]any{
		"start_id": opts.StartEntityID,
		"min_conf": opts.MinConfidence,
	}

	result, err := session.Run(ctx, cypher, params)
	if err != nil {
		return nil, err
	}

	return collectTraversalResult(ctx, result)
}

// --- 原生查询 ---

func (s *Store) Query(ctx context.Context, match graph.PatternMatch) (*graph.TraversalResult, error) {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.Run(ctx, match.Cypher, match.Params)
	if err != nil {
		return nil, err
	}

	return collectTraversalResult(ctx, result)
}

// --- 批量操作 ---

func (s *Store) BulkUpsertNodes(ctx context.Context, nodes []*graph.Node) error {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	// 使用 UNWIND 批量写入
	cypher := `UNWIND $batch AS item
		MERGE (n {entity_id: item.entity_id})
		SET n.entity_type = item.entity_type, n.tenant_id = item.tenant_id
		SET n += item.props`
	batch := make([]map[string]any, 0, len(nodes))
	for _, node := range nodes {
		batch = append(batch, map[string]any{
			"entity_id":   node.EntityID,
			"entity_type": node.EntityType,
			"tenant_id":   node.TenantID,
			"props":       flattenProps(node.Props),
		})
	}

	_, err := session.Run(ctx, cypher, map[string]any{"batch": batch})
	if err != nil {
		return err
	}

	// 逐类型设置 Label（UNWIND 里不能动态 SET label）
	for _, node := range nodes {
		labelCypher := fmt.Sprintf(
			`MATCH (n {entity_id: $entity_id}) SET n:%s`,
			escapeCypherLabel(node.EntityType),
		)
		if _, err := session.Run(ctx, labelCypher, map[string]any{"entity_id": node.EntityID}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) BulkUpsertEdges(ctx context.Context, edges []*graph.Edge) error {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	// 边的批量写入需要逐条（因为关系类型是动态的）
	for _, edge := range edges {
		if err := s.UpsertEdge(ctx, edge); err != nil {
			return err
		}
	}
	return nil
}
