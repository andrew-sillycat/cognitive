//go:build industry

package factory

import (
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// factory_validation_test.go 的真实经济增长方案 fixture；迁自 cognitive/rule_shelf_fixture_test.go。
// cognitive 已无剩余消费者，不保留重复 fixture；加载失败必须 Fatal，不可 skip。
// 与 foundry/catalog/rule_shelf_test.go、aip/logic/economic_growth_solution_test.go 的加载 fixture 同源。
func loadEconomicRuleShelfModel(t *testing.T) *schema.OntologyModel {
	t.Helper()
	root := filepath.Clean(filepath.Join("..", "..", "..", "solutions", "solutions", "futian-economic-analysis"))
	loaded, err := loader.LoadSolution(root)
	if err != nil {
		t.Fatalf("load economic solution: %v", err)
	}
	return loaded.Model
}
