package planner

// QueryStep 单步查询指令
type QueryStep struct {
	ID        string
	Storage   string // registry | graphstore | ragflow | obs | rule_engine
	Operation string // get | traverse | semantic_search | aggregate | hydrate | get_provenance | compare | compute

	EntityType string
	EntityID   string
	Fields     []string
	Relation   string
	Direction  string // outgoing | incoming
	Depth      int
	Filters    map[string]any
	QueryText  string
	AggFunc    string // count | sum | avg | max | min
	GroupBy    []string
	OrderBy    string
	Limit      int
	TopK       int
	RuleID     string

	DependsOn []string // 前序 step ID
	CacheTTL  int      // 秒，0=不缓存
}

// ExecutionPlan 跨存储执行计划
type ExecutionPlan struct {
	Steps []QueryStep
}

// Batches 按依赖关系拓扑排序，返回可并行执行的批次
func (p *ExecutionPlan) Batches() [][]int {
	n := len(p.Steps)
	if n == 0 {
		return nil
	}

	idToIdx := make(map[string]int, n)
	for i, s := range p.Steps {
		idToIdx[s.ID] = i
	}

	inDegree := make([]int, n)
	deps := make([][]int, n)
	for i, s := range p.Steps {
		for _, depID := range s.DependsOn {
			if j, ok := idToIdx[depID]; ok {
				deps[j] = append(deps[j], i)
				inDegree[i]++
			}
		}
	}

	var batches [][]int
	for {
		var batch []int
		for i := 0; i < n; i++ {
			if inDegree[i] == 0 {
				batch = append(batch, i)
				inDegree[i] = -1 // 标记已处理
			}
		}
		if len(batch) == 0 {
			break
		}
		batches = append(batches, batch)
		for _, i := range batch {
			for _, j := range deps[i] {
				inDegree[j]--
			}
		}
	}
	return batches
}

// QueryResult 查询结果
type QueryResult struct {
	Properties map[string]any   `json:"properties,omitempty"`
	Chunks     []TextChunk      `json:"chunks,omitempty"`
	Related    []RelatedEntity  `json:"related,omitempty"`
	Provenance map[string]any   `json:"provenance,omitempty"`
	Freshness  string           `json:"freshness,omitempty"` // fresh | stale
}

// TextChunk RAGFlow 检索结果片段
type TextChunk struct {
	Content  string  `json:"content"`
	Score    float64 `json:"score"`
	SourceID string  `json:"source_id"`
}

// RelatedEntity 图遍历关联实体
type RelatedEntity struct {
	ID         string `json:"id"`
	EntityType string `json:"entity_type"`
	Name       string `json:"name"`
}
