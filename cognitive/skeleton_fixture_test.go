package cognitive

import "dintal.io/ontology/schema"

// 与 foundry/businessmap/skeleton_test.go 的测试 fixture 同源，迁自 cognitive/skeleton_test.go。
// 仅为包内测试保留/复制；模型、快照和 OAG 行为的改动需同步，不扩大生产 API。
// 剩余消费者：lineage_test.go、lineage_view_test.go、ingest_service_test.go（staticSnapshot），
// platform_capability_test.go（staticSnapshot、newTestModel）；无剩余 fakeOAG 消费者，故不保留。
// 测试用 ontology — 三个 EntityType 各占一个 cognitive_domain，
// 一条关系，一条规则，足以覆盖 list / detail / overview 三条路径。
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
