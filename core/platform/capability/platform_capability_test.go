package capability

import (
	"context"
	"testing"

	"dintal.io/ontology/oag"
	"dintal.io/ontology/registry"
)

// probeFakeOAG 模拟真实 oag.Service 的可用性面：
//   - object_lookup/object_search/review_query → objects
//   - relation_lookup/neighborhood             → relations
//   - evidence_lookup/explain                  → ErrUnsupportedQuery（声明未实现）
type probeFakeOAG struct{}

func (probeFakeOAG) BusinessGraphQuery(_ context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error) {
	switch req.QueryType {
	case oag.QueryObjectLookup, oag.QueryObjectSearch, oag.QueryReviewQuery:
		return &oag.OAGQueryResult{Objects: []oag.BusinessObjectView{
			{ObjectID: "o1", ObjectType: "Brand", LifecycleState: registry.LifecycleActive},
		}}, nil
	case oag.QueryRelationLookup, oag.QueryNeighborhood:
		return &oag.OAGQueryResult{Relations: []oag.BusinessRelationView{
			{RelationID: "r1", RelationType: "produces"},
		}}, nil
	case oag.QueryEvidenceLookup, oag.QueryExplain:
		return nil, &oag.QueryError{Code: oag.ErrUnsupportedQuery, Message: string(req.QueryType)}
	}
	return nil, &oag.QueryError{Code: oag.ErrInvalidQueryType, Message: string(req.QueryType)}
}

func TestPlatformCapabilitiesUnprobedWhenNoOAG(t *testing.T) {
	svc := NewPlatformCapabilityService(staticSnapshot{model: newTestModel()}, nil)

	view, err := svc.GetPlatformCapabilities(context.Background(), GetPlatformCapabilitiesRequest{TenantID: "t1"})
	if err != nil {
		t.Fatalf("GetPlatformCapabilities() error = %v", err)
	}

	if view.Probed {
		t.Fatal("Probed should be false when oag is nil")
	}
	if view.TotalDeclared != len(oagCapabilitySpecs) {
		t.Fatalf("TotalDeclared = %d, want %d", view.TotalDeclared, len(oagCapabilitySpecs))
	}
	if view.Source != "oag_query_surface" {
		t.Fatalf("Source = %q, want oag_query_surface", view.Source)
	}
	for _, c := range view.Capabilities {
		if c.Status != PlatformCapabilityUnprobed {
			t.Fatalf("capability %s status = %s, want unprobed when oag is nil", c.ID, c.Status)
		}
		if c.ProbeMeasured {
			t.Fatalf("capability %s ProbeMeasured should be false when unprobed", c.ID)
		}
		if c.ProbeSampleCount != 0 {
			t.Fatalf("capability %s ProbeSampleCount = %d, want 0 (must not fabricate)", c.ID, c.ProbeSampleCount)
		}
	}
}

func TestPlatformCapabilitiesProbedExposesUnsupported(t *testing.T) {
	svc := NewPlatformCapabilityService(staticSnapshot{model: newTestModel()}, probeFakeOAG{})

	view, err := svc.GetPlatformCapabilities(context.Background(), GetPlatformCapabilitiesRequest{TenantID: "t1"})
	if err != nil {
		t.Fatalf("GetPlatformCapabilities() error = %v", err)
	}
	if !view.Probed {
		t.Fatal("Probed should be true when oag is wired")
	}

	byID := map[string]PlatformCapabilityView{}
	for _, c := range view.Capabilities {
		byID[c.ID] = c
	}

	// evidence_lookup / explain：OAG 声明但未实现 → 实测必须如实标 unsupported。
	for _, id := range []string{string(oag.QueryEvidenceLookup), string(oag.QueryExplain)} {
		if byID[id].Status != PlatformCapabilityUnsupported {
			t.Fatalf("%s status = %s, want unsupported", id, byID[id].Status)
		}
	}

	// object_search：实测可用并返回样本。
	search := byID[string(oag.QueryObjectSearch)]
	if search.Status != PlatformCapabilityAvailable {
		t.Fatalf("object_search status = %s, want available", search.Status)
	}
	if !search.ProbeMeasured || search.ProbeSampleCount != 1 {
		t.Fatalf("object_search probe = (%v, %d), want (true, 1)", search.ProbeMeasured, search.ProbeSampleCount)
	}

	// neighborhood：关系类能力实测可用。
	nb := byID[string(oag.QueryNeighborhood)]
	if nb.Status != PlatformCapabilityAvailable || nb.ProbeSampleCount != 1 {
		t.Fatalf("neighborhood probe = (%s, %d), want (available, 1)", nb.Status, nb.ProbeSampleCount)
	}

	// 5 个实现的原语应计入 TotalAvailable。
	if view.TotalAvailable != 5 {
		t.Fatalf("TotalAvailable = %d, want 5", view.TotalAvailable)
	}
}

func TestPlatformCapabilitiesGrounding(t *testing.T) {
	svc := NewPlatformCapabilityService(staticSnapshot{model: newTestModel()}, nil)
	view, err := svc.GetPlatformCapabilities(context.Background(), GetPlatformCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("GetPlatformCapabilities() error = %v", err)
	}

	byID := map[string]PlatformCapabilityView{}
	for _, c := range view.Capabilities {
		byID[c.ID] = c
	}

	// 对象类能力 grounding 到 EntityType（newTestModel 有 Brand/Dealer/VehicleTrim）。
	search := byID[string(oag.QueryObjectSearch)]
	if len(search.ServesEntityTypes) != 3 {
		t.Fatalf("object_search ServesEntityTypes = %v, want 3 entity types", search.ServesEntityTypes)
	}
	if len(search.ServesRelationTypes) != 0 {
		t.Fatalf("object_search should not carry relation types, got %v", search.ServesRelationTypes)
	}

	// 关系类能力 grounding 到 RelationType（produces/authorizes）。
	nb := byID[string(oag.QueryNeighborhood)]
	if len(nb.ServesRelationTypes) != 2 {
		t.Fatalf("neighborhood ServesRelationTypes = %v, want 2 relation types", nb.ServesRelationTypes)
	}
}
