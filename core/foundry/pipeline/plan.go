package pipeline

import (
	"sort"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// PlannedNode 是已解析 Registry 契约的执行节点。
type PlannedNode struct {
	Node       DefinitionNode     `json:"node"`
	Descriptor OperatorDescriptor `json:"descriptor"`
}

// ExecutionStage 中的节点互不依赖，可由运行时并行调度。
type ExecutionStage struct {
	Index int           `json:"index"`
	Nodes []PlannedNode `json:"nodes"`
}

// ExecutionPlan 是 Definition 的确定性拓扑编译结果；它不包含凭据和运行状态。
type ExecutionPlan struct {
	DefinitionID string           `json:"definition_id"`
	Revision     int              `json:"revision"`
	Stages       []ExecutionStage `json:"stages"`
}

// CompileDefinition 先执行完整发布校验，再把 typed DAG 编译为稳定的拓扑 stage。
// 具体 Operator 实例由运行时按 Descriptor.Implementation 注入。
func CompileDefinition(def Definition, registry OperatorRegistry, model *schema.OntologyModel) (*ExecutionPlan, ValidationResult) {
	validation := ValidateDefinition(def, registry, model)
	if !validation.Valid {
		return nil, validation
	}
	byID := make(map[string]DefinitionNode, len(def.Spec.Nodes))
	inDegree := make(map[string]int, len(def.Spec.Nodes))
	adj := make(map[string][]string, len(def.Spec.Nodes))
	for _, node := range def.Spec.Nodes {
		byID[node.ID] = node
		inDegree[node.ID] = 0
	}
	for _, edge := range def.Spec.Edges {
		adj[edge.From.Node] = append(adj[edge.From.Node], edge.To.Node)
		inDegree[edge.To.Node]++
	}
	ready := make([]string, 0)
	for id, degree := range inDegree {
		if degree == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	stages := make([]ExecutionStage, 0)
	processed := 0
	for len(ready) > 0 {
		current := append([]string(nil), ready...)
		ready = ready[:0]
		stage := ExecutionStage{Index: len(stages), Nodes: make([]PlannedNode, 0, len(current))}
		for _, id := range current {
			node := byID[id]
			descriptor, _ := registry.Resolve(node.OperatorRef)
			stage.Nodes = append(stage.Nodes, PlannedNode{Node: node, Descriptor: descriptor})
			processed++
			for _, next := range adj[id] {
				inDegree[next]--
				if inDegree[next] == 0 {
					ready = append(ready, next)
				}
			}
		}
		sort.Strings(ready)
		stages = append(stages, stage)
	}
	if processed != len(def.Spec.Nodes) {
		// 理论上由 ValidateDefinition 的 cycle 校验提前捕获；保留 fail-closed 防线。
		validation.Valid = false
		validation.Issues = append(validation.Issues, ValidationIssue{Code: "definition.compile_incomplete", Severity: "error", Path: "spec.edges", Message: "DAG 无法完整编译"})
		return nil, validation
	}
	return &ExecutionPlan{DefinitionID: def.Metadata.ID, Revision: def.Metadata.Revision, Stages: stages}, validation
}
