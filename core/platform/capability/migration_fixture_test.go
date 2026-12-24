package capability

import "github.com/andrew-sillycat/cognitive/core/ontology/schema"

// 模型和快照迁自 cognitive/skeleton_fixture_test.go；仅为包内测试保留。
// 与 foundry/businessmap、foundry/instances、internal/integration 的模型和快照 fixture 同源；改动需同步。
// containsString 保持原 cognitive/business_map_compat.go 的行为，不扩大生产 API。
func newTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0",
		Domain:  "test_domain",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Brand": {
				Alias:           "品牌",
				NLDefinition:    "汽车品牌",
				CognitiveDomain: "shared_foundation",
				IdentityFields:  []string{"name"},
				Properties: map[string]schema.PropertyDef{
					"name":    {Type: "string", Required: true, Description: "品牌名"},
					"country": {Type: "string"},
				},
			},
			"VehicleTrim": {
				Alias:           "车型",
				CognitiveDomain: "business_operation",
				IdentityFields:  []string{"brand", "model"},
				Properties: map[string]schema.PropertyDef{
					"brand": {Type: "string", Required: true},
					"model": {Type: "string", Required: true},
					"price": {Type: "float"},
				},
			},
			"Dealer": {
				Alias:           "经销商",
				CognitiveDomain: "management_architecture",
				IdentityFields:  []string{"code"},
				Properties: map[string]schema.PropertyDef{
					"code": {Type: "string", Required: true},
					"city": {Type: "string"},
				},
			},
		},
		Relations: []schema.RelationDef{
			{Type: "produces", SourceEntity: "Brand", TargetEntity: "VehicleTrim", Cardinality: "one_to_many"},
			{Type: "authorizes", SourceEntity: "Brand", TargetEntity: "Dealer", Cardinality: "one_to_many"},
		},
		Logic: []schema.LogicDef{
			{ID: "r1", Name: "价格区间", LogicType: "validation", Intent: "校验价格区间合法", Resolution: schema.ResolutionDef{Kind: "reasoning"}, AppliesTo: "VehicleTrim"},
		},
	}
}

type staticSnapshot struct{ model *schema.OntologyModel }

func (s staticSnapshot) CurrentModel() *schema.OntologyModel { return s.model }

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
