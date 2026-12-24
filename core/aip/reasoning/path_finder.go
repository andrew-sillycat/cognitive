package reasoning

import "github.com/andrew-sillycat/cognitive/core/ontology/schema"

// PathFinder 从本体关系定义中寻找两个 EntityType 之间的最短路径。
// 用于补全 intent 的 TargetObjects 链路——用户只说了起点和终点，中间跳由此推导。
type PathFinder struct {
	model *schema.OntologyModel
}

func NewPathFinder(model *schema.OntologyModel) *PathFinder {
	return &PathFinder{model: model}
}

// PathHop 路径中的一跳
type PathHop struct {
	EntityType   string
	RelationType string
	Direction    string // "out" 或 "in"（反向遍历）
}

// FindPath BFS 查找 fromType → toType 的最短路径（最多 maxHops 跳）。
// 返回中间经过的 EntityType 列表（不含 fromType 自身，含 toType）。
func (pf *PathFinder) FindPath(fromType, toType string, maxHops int) []PathHop {
	if pf.model == nil || fromType == toType {
		return nil
	}
	if maxHops <= 0 {
		maxHops = 4
	}

	// BFS
	type node struct {
		entityType string
		path       []PathHop
	}

	visited := map[string]bool{fromType: true}
	queue := []node{{entityType: fromType, path: nil}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if len(current.path) >= maxHops {
			continue
		}

		// 遍历所有关系，找当前节点能到达的邻居
		for _, rel := range pf.model.Relations {
			var nextType, direction string

			if rel.SourceEntity == current.entityType {
				nextType = rel.TargetEntity
				direction = "out"
			} else if rel.TargetEntity == current.entityType {
				nextType = rel.SourceEntity
				direction = "in"
			} else {
				continue
			}

			if visited[nextType] {
				continue
			}

			newPath := make([]PathHop, len(current.path)+1)
			copy(newPath, current.path)
			newPath[len(current.path)] = PathHop{
				EntityType:   nextType,
				RelationType: rel.Type,
				Direction:    direction,
			}

			// 找到目标
			if nextType == toType {
				return newPath
			}

			visited[nextType] = true
			queue = append(queue, node{entityType: nextType, path: newPath})
		}
	}

	return nil // 不可达
}

// CompleteTargetObjects 给定起点和终点 EntityType，补全中间跳为完整的 TargetObjects 链路。
func (pf *PathFinder) CompleteTargetObjects(startType, startID, endType string) []TargetObject {
	path := pf.FindPath(startType, endType, 4)
	if path == nil {
		return nil
	}

	objects := make([]TargetObject, 0, len(path)+1)
	objects = append(objects, TargetObject{EntityType: startType, ObjectID: startID})
	for _, hop := range path {
		objects = append(objects, TargetObject{EntityType: hop.EntityType})
	}
	return objects
}
