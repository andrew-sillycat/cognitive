package businessmap

import (
	"context"
	"errors"
	"testing"

	"dintal.io/harvest/foundry/instances"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 这些 helper 的模型和快照与 foundry/instances、internal/integration 的 skeleton_fixture_test.go
// 及 platform/capability/migration_fixture_test.go 同源；改动需同步。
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

func TestTwinServiceGetHomeTwinView(t *testing.T) {
	model := newTestModel()
	oagClient := &fakeOAG{
		objectsByType: map[string][]oag.BusinessObjectView{
			"Brand":       {{ObjectID: "brand-1", ObjectType: "Brand", LifecycleState: registry.LifecycleActive}},
			"VehicleTrim": {{ObjectID: "trim-1", ObjectType: "VehicleTrim", LifecycleState: registry.LifecycleActive}, {ObjectID: "trim-2", ObjectType: "VehicleTrim", LifecycleState: registry.LifecycleActive}},
		},
	}
	service := NewTwinService(staticSnapshot{model: model}, oagClient)

	view, err := service.GetHomeTwinView(context.Background(), GetHomeTwinViewRequest{
		TenantID:        "tenant-001",
		ModelVersion:    "0.1.0",
		SnapshotVersion: "snapshot-001",
	})

	if err != nil {
		t.Fatalf("GetHomeTwinView() error = %v", err)
	}
	if view.TenantID != "tenant-001" {
		t.Fatalf("TenantID = %q", view.TenantID)
	}
	if view.ModelPack.Version != "0.1.0" {
		t.Fatalf("ModelPack.Version = %q", view.ModelPack.Version)
	}
	if view.SnapshotVersion != "snapshot-001" {
		t.Fatalf("SnapshotVersion = %q", view.SnapshotVersion)
	}
	if len(view.Nodes) != 3 {
		t.Fatalf("len(Nodes) = %d", len(view.Nodes))
	}
	if len(view.Edges) != 2 {
		t.Fatalf("len(Edges) = %d", len(view.Edges))
	}
	if len(view.Domains) == 0 {
		t.Fatal("expected domain stats")
	}
	if len(view.Scenarios) == 0 {
		t.Fatal("expected derived scenario summaries")
	}
	if len(view.Sources) == 0 {
		t.Fatal("expected derived source coverage")
	}
}

func TestSkeletonListBusinessObjects(t *testing.T) {
	model := newTestModel()
	oagClient := &fakeOAG{
		objectsByType: map[string][]oag.BusinessObjectView{
			"Brand":       {{ObjectID: "brand-1", ObjectType: "Brand", LifecycleState: registry.LifecycleActive}},
			"VehicleTrim": {{ObjectID: "trim-1", ObjectType: "VehicleTrim", LifecycleState: registry.LifecycleActive}, {ObjectID: "trim-2", ObjectType: "VehicleTrim", LifecycleState: registry.LifecycleActive}},
		},
	}
	svc := NewSkeletonService(staticSnapshot{model: model}, oagClient)

	cards, err := svc.ListBusinessObjects(context.Background(), ListBusinessObjectsRequest{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(cards) != 3 {
		t.Fatalf("got %d cards, want 3", len(cards))
	}
	// 排序检查 — 按 entity_type 字典序：Brand / Dealer / VehicleTrim
	wantOrder := []string{"Brand", "Dealer", "VehicleTrim"}
	for i, c := range cards {
		if c.EntityType != wantOrder[i] {
			t.Fatalf("cards[%d] = %s, want %s", i, c.EntityType, wantOrder[i])
		}
	}
	// Brand 卡片：source 出现 2 次（→VehicleTrim, →Dealer），所以 RelationCount=2
	if cards[0].RelationCount != 2 {
		t.Fatalf("Brand RelationCount=%d, want 2", cards[0].RelationCount)
	}
	if cards[0].VerifiedInstanceCount != 1 {
		t.Fatalf("Brand instance count=%d, want 1", cards[0].VerifiedInstanceCount)
	}
	if cards[0].CognitiveDomain != "shared_foundation" {
		t.Fatalf("Brand cognitive_domain=%q", cards[0].CognitiveDomain)
	}
	// VehicleTrim 卡片：作为 target 在 produces 中出现 1 次，RuleCount=1
	var vt BusinessObjectCard
	for _, c := range cards {
		if c.EntityType == "VehicleTrim" {
			vt = c
		}
	}
	if vt.RelationCount != 1 || vt.RuleCount != 1 || vt.VerifiedInstanceCount != 2 {
		t.Fatalf("VehicleTrim card = %+v", vt)
	}
}

func TestSkeletonListFiltersByCognitiveDomain(t *testing.T) {
	svc := NewSkeletonService(staticSnapshot{model: newTestModel()}, &fakeOAG{})
	cards, err := svc.ListBusinessObjects(context.Background(), ListBusinessObjectsRequest{
		CognitiveDomain: "business_operation",
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(cards) != 1 || cards[0].EntityType != "VehicleTrim" {
		t.Fatalf("got %+v, want only VehicleTrim", cards)
	}
}

func TestSkeletonGetEntityTypeDetail(t *testing.T) {
	model := newTestModel()
	oagClient := &fakeOAG{
		objectsByType: map[string][]oag.BusinessObjectView{
			"VehicleTrim": {
				{ObjectID: "trim-1", ObjectType: "VehicleTrim", PrimaryProps: map[string]any{"brand": "比亚迪", "model": "汉EV", "price": 25.0}, LifecycleState: registry.LifecycleActive},
				{ObjectID: "trim-2", ObjectType: "VehicleTrim", PrimaryProps: map[string]any{"brand": "蔚来", "model": "ET5"}, LifecycleState: registry.LifecycleActive},
			},
		},
	}
	svc := NewSkeletonService(staticSnapshot{model: model}, oagClient)

	detail, err := svc.GetEntityTypeDetail(context.Background(), GetEntityTypeDetailRequest{
		EntityType:       "VehicleTrim",
		InstancePreviewN: 2,
	})
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.PropertyCount != 3 || len(detail.Properties) != 3 {
		t.Fatalf("properties = %d", detail.PropertyCount)
	}
	if len(detail.Relations) != 1 || detail.Relations[0].Type != "produces" {
		t.Fatalf("relations = %+v", detail.Relations)
	}
	if len(detail.Logic) != 1 || detail.Logic[0].ID != "r1" {
		t.Fatalf("logic = %+v", detail.Logic)
	}
	if len(detail.InstancePreview) != 2 {
		t.Fatalf("instance preview = %d", len(detail.InstancePreview))
	}
	first := detail.InstancePreview[0]
	if first.IdentityFields["brand"] != "比亚迪" || first.IdentityFields["model"] != "汉EV" {
		t.Fatalf("identity fields = %+v", first.IdentityFields)
	}
	if _, ok := first.IdentityFields["price"]; ok {
		t.Fatal("identity should not contain price")
	}
}

func TestSkeletonGetEntityTypeDetailNotFound(t *testing.T) {
	svc := NewSkeletonService(staticSnapshot{model: newTestModel()}, &fakeOAG{})
	_, err := svc.GetEntityTypeDetail(context.Background(), GetEntityTypeDetailRequest{EntityType: "Unknown"})
	if err == nil {
		t.Fatal("expected error for unknown entity_type")
	}
}

func TestInstanceServiceGetOverview(t *testing.T) {
	model := newTestModel()
	oagClient := &fakeOAG{
		objectsByID: map[string]oag.BusinessObjectView{
			"trim-1": {ObjectID: "trim-1", ObjectType: "VehicleTrim", PrimaryProps: map[string]any{"brand": "比亚迪", "model": "汉EV", "price": 25.0}, LifecycleState: registry.LifecycleActive},
		},
	}
	svc := instances.NewInstanceService(staticSnapshot{model: model}, oagClient)

	got, err := svc.GetOverview(context.Background(), instances.GetInstanceOverviewRequest{ObjectID: "trim-1"})
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if got == nil {
		t.Fatal("expected overview, got nil")
	}
	if got.Alias != "车型" {
		t.Fatalf("alias = %q", got.Alias)
	}
	if got.IdentityFields["brand"] != "比亚迪" {
		t.Fatalf("identity = %+v", got.IdentityFields)
	}
	if got.LifecycleState != registry.LifecycleActive {
		t.Fatalf("lifecycle_state = %q", got.LifecycleState)
	}
}

func TestInstanceServiceGetOverviewNotFound(t *testing.T) {
	svc := instances.NewInstanceService(staticSnapshot{model: newTestModel()}, &fakeOAG{})
	got, err := svc.GetOverview(context.Background(), instances.GetInstanceOverviewRequest{ObjectID: "missing"})
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil for missing instance, got %+v", got)
	}
}

func TestInstanceServiceGetOverviewMissingID(t *testing.T) {
	svc := instances.NewInstanceService(staticSnapshot{model: newTestModel()}, &fakeOAG{})
	_, err := svc.GetOverview(context.Background(), instances.GetInstanceOverviewRequest{})
	if err == nil {
		t.Fatal("expected error for missing object_id")
	}
}

func TestInstanceServiceGetEntityDetail(t *testing.T) {
	service := instances.NewInstanceService(staticSnapshot{model: newTestModel()}, &fakeOAG{
		objectsByID: map[string]oag.BusinessObjectView{
			"company-1": {
				ObjectID:       "company-1",
				ObjectType:     "Brand",
				PrimaryProps:   map[string]any{"name": "Acme"},
				LifecycleState: registry.LifecycleActive,
			},
		},
	})

	view, err := service.GetEntityDetail(context.Background(), instances.GetEntityDetailRequest{
		TenantID:   "tenant-001",
		EntityType: "Brand",
		EntityID:   "company-1",
		ContextID:  "scenario-001",
	})

	if err != nil {
		t.Fatalf("GetEntityDetail() error = %v", err)
	}
	if view.EntityType != "Brand" || view.EntityID != "company-1" {
		t.Fatalf("unexpected entity identity: %#v", view)
	}
	if view.Title == "" {
		t.Fatal("expected title")
	}
	if len(view.Attributes) == 0 {
		t.Fatal("expected attributes")
	}
}

func TestInstanceServiceGetEntityNeighborhood(t *testing.T) {
	service := instances.NewInstanceService(staticSnapshot{model: newTestModel()}, &fakeOAG{
		objectsByID: map[string]oag.BusinessObjectView{
			"company-1": {ObjectID: "company-1", ObjectType: "Brand", LifecycleState: registry.LifecycleActive},
		},
		relations: []oag.BusinessRelationView{{RelationID: "rel-1", FromObjectID: "company-1", ToObjectID: "process-1", RelationType: "owns", LifecycleState: registry.LifecycleActive}},
	})

	view, err := service.GetEntityNeighborhood(context.Background(), instances.GetEntityNeighborhoodRequest{
		TenantID:       "tenant-001",
		EntityType:     "Brand",
		EntityID:       "company-1",
		Depth:          1,
		Limit:          50,
		LifecycleState: "verified",
	})

	if err != nil {
		t.Fatalf("GetEntityNeighborhood() error = %v", err)
	}
	if view.Center.EntityID != "company-1" {
		t.Fatalf("Center.EntityID = %q", view.Center.EntityID)
	}
	if len(view.Edges) != 1 {
		t.Fatalf("len(Edges) = %d", len(view.Edges))
	}
}

func TestInstanceServiceGetEntityEvidence(t *testing.T) {
	service := instances.NewInstanceService(staticSnapshot{model: newTestModel()}, &fakeOAG{
		objectsByID: map[string]oag.BusinessObjectView{
			"company-1": {ObjectID: "company-1", ObjectType: "Brand", LifecycleState: registry.LifecycleActive},
		},
	})

	view, err := service.GetEntityEvidence(context.Background(), instances.GetEntityEvidenceRequest{
		TenantID:   "tenant-001",
		EntityType: "Brand",
		EntityID:   "company-1",
		Limit:      20,
	})

	if err != nil {
		t.Fatalf("GetEntityEvidence() error = %v", err)
	}
	if view.EntityID != "company-1" {
		t.Fatalf("EntityID = %q", view.EntityID)
	}
}

func TestScenarioServiceListScenarios(t *testing.T) {
	service := NewScenarioService(staticSnapshot{model: newTestModel()}, &fakeOAG{
		objectsByType: map[string][]oag.BusinessObjectView{
			"Brand": {{ObjectID: "brand-1", ObjectType: "Brand", LifecycleState: registry.LifecycleActive}},
		},
	})

	view, err := service.ListScenarios(context.Background(), ListScenariosRequest{
		TenantID:   "tenant-001",
		Status:     "active",
		TimeWindow: "30d",
		Limit:      50,
	})

	if err != nil {
		t.Fatalf("ListScenarios() error = %v", err)
	}
	if len(view.Items) == 0 {
		t.Fatal("expected scenarios")
	}
	if len(view.Items[0].RelatedEntityTypes) == 0 {
		t.Fatal("expected related entity types")
	}
}

func TestScenarioServiceGetScenarioDetail(t *testing.T) {
	service := NewScenarioService(staticSnapshot{model: newTestModel()}, &fakeOAG{})

	view, err := service.GetScenarioDetail(context.Background(), GetScenarioDetailRequest{
		TenantID:   "tenant-001",
		ScenarioID: "scenario_business_operation",
	})

	if err != nil {
		t.Fatalf("GetScenarioDetail() error = %v", err)
	}
	if view.ID != "scenario_business_operation" {
		t.Fatalf("ID = %q", view.ID)
	}
	if len(view.RelatedEntityTypes) == 0 {
		t.Fatal("expected related entity types")
	}
}

func TestSkeletonOAGErrorPropagates(t *testing.T) {
	svc := NewSkeletonService(staticSnapshot{model: newTestModel()}, &fakeOAG{err: errors.New("oag down")})
	_, err := svc.ListBusinessObjects(context.Background(), ListBusinessObjectsRequest{})
	if err == nil {
		t.Fatal("expected error")
	}
}

// TestEndToEndLoadFromYAML 验证完整通路：
//
//	yaml bytes → loader.Parse → SnapshotProvider → SkeletonService → 卡片包含 cognitive_domain
//
// 这是 cognitive 模块对架构 §1.6 数据读取契约的"L0 通过本体契约接口"那条的端到端验证。
func TestEndToEndLoadFromYAML(t *testing.T) {
	yamlData := []byte(`
version: "1.0"
domain: e2e_test
entity_types:
  Org:
    cognitive_domain: management_architecture
    identity_fields: [code]
    properties:
      code:
        type: string
        required: true
      name:
        type: string
  Product:
    cognitive_domain: business_operation
    identity_fields: [sku]
    properties:
      sku:
        type: string
        required: true
relations:
  - type: owns
    alias: 拥有
    direction: directed
    forward_label: 拥有产品
    reverse_label: 所属组织
    source_entity: Org
    target_entity: Product
    cardinality: one_to_many
`)
	model, err := loader.Parse(yamlData)
	if err != nil {
		t.Fatalf("loader.Parse: %v", err)
	}
	svc := NewSkeletonService(staticSnapshot{model: model}, &fakeOAG{})

	cards, err := svc.ListBusinessObjects(context.Background(), ListBusinessObjectsRequest{
		CognitiveDomain: "management_architecture",
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(cards) != 1 || cards[0].EntityType != "Org" {
		t.Fatalf("expected only Org in management_architecture, got %+v", cards)
	}
	if cards[0].CognitiveDomain != "management_architecture" {
		t.Fatalf("cognitive_domain = %q", cards[0].CognitiveDomain)
	}
}

// I-002（Gemini → Opus）：业务大盘要求哪怕零实例/低覆盖，HomeTwinView 仍返回完整骨架，
// 不塌空态。锁定零实例下 nodes/edges/sources 全非空、source_count 不归零。
func TestHomeTwinViewNeverCollapsesOnEmptyRegistry(t *testing.T) {
	model := newTestModel()
	// 空 fakeOAG：所有 EntityType 实例数为 0。
	service := NewTwinService(staticSnapshot{model: model}, &fakeOAG{})

	view, err := service.GetHomeTwinView(context.Background(), GetHomeTwinViewRequest{TenantID: "t-empty"})
	if err != nil {
		t.Fatalf("GetHomeTwinView() error = %v", err)
	}
	if len(view.Nodes) != len(model.EntityTypes) {
		t.Fatalf("nodes must cover all EntityTypes even at 0 instances: got %d want %d", len(view.Nodes), len(model.EntityTypes))
	}
	if len(view.Edges) != len(model.Relations) {
		t.Fatalf("edges must cover all Relations even at 0 instances: got %d want %d", len(view.Edges), len(model.Relations))
	}
	if view.Stats.Instances != 0 {
		t.Fatalf("expected 0 instances, got %d", view.Stats.Instances)
	}
	// 关键：零实例时 sources 不得塌成 nil/空，本体实例库恒覆盖全部 EntityType。
	if len(view.Sources) == 0 {
		t.Fatal("sources must be non-empty at 0 instances (I-002)")
	}
	if got := len(view.Sources[0].CoveredEntityTypes); got != len(model.EntityTypes) {
		t.Fatalf("ontology-registry source must cover all EntityTypes: got %d want %d", got, len(model.EntityTypes))
	}
	// 每个节点 source_count 恒 >=1，不随零实例归零。
	for _, n := range view.Nodes {
		if n.SourceCount < 1 {
			t.Fatalf("node %s source_count must be >=1 at 0 instances, got %d", n.ID, n.SourceCount)
		}
	}
}
