package cognitive

import (
	"path/filepath"
	"testing"

	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
)

// 保留给 factory_validation_test.go；从原 rule_shelf_test.go 提取，直到所有旧消费者迁移完毕。
// 与 foundry/catalog/rule_shelf_test.go、aip/logic/economic_growth_solution_test.go 的加载 fixture 同源。
func loadEconomicRuleShelfModel(t *testing.T) *schema.OntologyModel {
	t.Helper()
	root := filepath.Clean(filepath.Join("..", "cognitive-solutions", "solutions", "futian-economic-analysis"))
	loaded, err := loader.LoadSolution(root)
	if err != nil {
		t.Fatalf("load economic solution: %v", err)
	}
	return loaded.Model
}
