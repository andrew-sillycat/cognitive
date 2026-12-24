package integration

import (
	"context"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 与 foundry/businessmap/skeleton_test.go 的测试 fixture 同源，迁自 cognitive/skeleton_test.go。
// 仅为包内测试保留/复制；模型、快照和 OAG 行为的改动需同步，不扩大生产 API。
// 模型、快照同时与 platform/capability/migration_fixture_test.go 同源；原 cognitive helper 已移除。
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

type fakeOAG struct {
	objectsByType map[string][]oag.BusinessObjectView
	objectsByID   map[string]oag.BusinessObjectView
	relations     []oag.BusinessRelationView
	err           error
}

func (f *fakeOAG) BusinessGraphQuery(ctx context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	switch req.QueryType {
	case oag.QueryObjectLookup:
		var out []oag.BusinessObjectView
		for _, id := range req.Target.ObjectIDs {
			if obj, ok := f.objectsByID[id]; ok {
				out = append(out, obj)
			}
		}
		return &oag.OAGQueryResult{Objects: out}, nil
	case oag.QueryObjectSearch:
		var out []oag.BusinessObjectView
		for _, t := range req.Target.EntityTypes {
			out = append(out, f.objectsByType[t]...)
		}
		return &oag.OAGQueryResult{Objects: out}, nil
	case oag.QueryNeighborhood:
		var out []oag.BusinessObjectView
		for _, id := range req.Target.ObjectIDs {
			if obj, ok := f.objectsByID[id]; ok {
				out = append(out, obj)
			}
		}
		return &oag.OAGQueryResult{Objects: out, Relations: f.relations}, nil
	}
	return &oag.OAGQueryResult{}, nil
}
