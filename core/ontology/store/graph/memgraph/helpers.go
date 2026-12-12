package memgraph

import (
	"context"
	"fmt"
	"strings"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j/dbtype"

	"dintal.io/ontology/store/graph"
)

// escapeCypherLabel 确保 label 名安全（只允许字母数字下划线）
func escapeCypherLabel(label string) string {
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, label)
	if safe == "" {
		return "Unknown"
	}
	return safe
}

// flattenProps 将 map[string]any 展平为图库可存的基本类型
// 图库不能存嵌套 map/slice，复杂值序列化为 JSON 字符串
func flattenProps(props map[string]any) map[string]any {
	if props == nil {
		return map[string]any{}
	}
	flat := make(map[string]any, len(props))
	for k, v := range props {
		switch v.(type) {
		case string, int, int64, float64, bool:
			flat[k] = v
		case nil:
			// skip nil
		default:
			// 复杂类型转 JSON string
			flat[k] = fmt.Sprintf("%v", v)
		}
	}
	return flat
}

// buildRelPattern 构建 Cypher 关系模式
func buildRelPattern(relTypes []string, dir graph.Direction) string {
	relSpec := ""
	if len(relTypes) > 0 {
		escaped := make([]string, len(relTypes))
		for i, t := range relTypes {
			escaped[i] = escapeCypherLabel(t)
		}
		relSpec = ":" + strings.Join(escaped, "|")
	}

	switch dir {
	case graph.DirectionOut:
		return fmt.Sprintf("-[%s]->", relSpec)
	case graph.DirectionIn:
		return fmt.Sprintf("<-[%s]-", relSpec)
	default:
		return fmt.Sprintf("-[%s]-", relSpec)
	}
}

// nodeFromNeo4j 从 neo4j 返回值转换为 graph.Node
func nodeFromNeo4j(val any) *graph.Node {
	n, ok := val.(dbtype.Node)
	if !ok {
		return nil
	}
	node := &graph.Node{
		Props: make(map[string]any),
	}
	for k, v := range n.Props {
		switch k {
		case "entity_id":
			node.EntityID, _ = v.(string)
		case "entity_type":
			node.EntityType, _ = v.(string)
		case "tenant_id":
			node.TenantID, _ = v.(string)
		default:
			node.Props[k] = v
		}
	}
	if node.EntityType == "" && len(n.Labels) > 0 {
		node.EntityType = n.Labels[0]
	}
	return node
}

// edgeFromNeo4j 从 neo4j 返回值转换为 graph.Edge
func edgeFromNeo4j(val any) *graph.Edge {
	r, ok := val.(dbtype.Relationship)
	if !ok {
		return nil
	}
	edge := &graph.Edge{
		RelationType: r.Type,
		Props:        make(map[string]any),
	}
	for k, v := range r.Props {
		switch k {
		case "relation_id":
			edge.RelationID, _ = v.(string)
		case "confidence":
			edge.Confidence, _ = v.(float64)
		case "discovery_mode":
			edge.DiscoveryMode, _ = v.(string)
		default:
			edge.Props[k] = v
		}
	}
	return edge
}

// collectTraversalResult 从查询结果中收集节点和边
func collectTraversalResult(ctx context.Context, result neo4j.ResultWithContext) (*graph.TraversalResult, error) {
	tr := &graph.TraversalResult{}
	seen := make(map[string]bool)

	for result.Next(ctx) {
		record := result.Record()
		for _, val := range record.Values {
			switch v := val.(type) {
			case dbtype.Node:
				node := nodeFromNeo4j(v)
				if node != nil && !seen["n:"+node.EntityID] {
					seen["n:"+node.EntityID] = true
					tr.Nodes = append(tr.Nodes, *node)
				}
			case dbtype.Relationship:
				edge := edgeFromNeo4j(v)
				if edge != nil && !seen["e:"+edge.RelationID] {
					seen["e:"+edge.RelationID] = true
					tr.Edges = append(tr.Edges, *edge)
				}
			case dbtype.Path:
				path := graph.Path{}
				for _, pn := range v.Nodes {
					node := nodeFromNeo4j(pn)
					if node != nil {
						path.Nodes = append(path.Nodes, *node)
						if !seen["n:"+node.EntityID] {
							seen["n:"+node.EntityID] = true
							tr.Nodes = append(tr.Nodes, *node)
						}
					}
				}
				for _, pr := range v.Relationships {
					edge := edgeFromNeo4j(pr)
					if edge != nil {
						path.Edges = append(path.Edges, *edge)
						if !seen["e:"+edge.RelationID] {
							seen["e:"+edge.RelationID] = true
							tr.Edges = append(tr.Edges, *edge)
						}
					}
				}
				tr.Paths = append(tr.Paths, path)
			}
		}
	}

	if err := result.Err(); err != nil {
		return nil, err
	}
	return tr, nil
}
