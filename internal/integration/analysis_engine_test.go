package integration

import (
	"context"
	"testing"

	"dintal.io/harvest/aip/recommend"
	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/instances"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	platformcapability "dintal.io/harvest/platform/capability"
	"dintal.io/ontology/oag"
)

func TestAnalysisEngineBuildsWorkbenchViews(t *testing.T) {
	engine := newWorkbenchAnalysisEngine(staticSnapshot{model: newTestModel()}, &fakeOAG{
		objectsByType: map[string][]oag.BusinessObjectView{
			"Brand": {{ObjectID: "brand_1", ObjectType: "Brand", PrimaryProps: map[string]any{"name": "上汽"}}},
		},
		objectsByID: map[string]oag.BusinessObjectView{
			"brand_1": {ObjectID: "brand_1", ObjectType: "Brand", PrimaryProps: map[string]any{"name": "上汽"}},
		},
	})

	home, err := engine.GetHomeTwinView(context.Background(), businessmap.GetHomeTwinViewRequest{TenantID: "tenant_1"})
	if err != nil {
		t.Fatalf("GetHomeTwinView() error = %v", err)
	}
	if home.Stats.EntityTypes != 3 {
		t.Fatalf("home entity types = %d, want 3", home.Stats.EntityTypes)
	}

	scenarios, err := engine.ListScenarios(context.Background(), businessmap.ListScenariosRequest{TenantID: "tenant_1"})
	if err != nil {
		t.Fatalf("ListScenarios() error = %v", err)
	}
	if len(scenarios.Items) == 0 {
		t.Fatal("ListScenarios() returned no scenarios")
	}

	detail, err := engine.GetScenarioDetail(context.Background(), businessmap.GetScenarioDetailRequest{TenantID: "tenant_1", ScenarioID: scenarios.Items[0].ID})
	if err != nil {
		t.Fatalf("GetScenarioDetail() error = %v", err)
	}
	if detail.ID != scenarios.Items[0].ID {
		t.Fatalf("scenario detail id = %q, want %q", detail.ID, scenarios.Items[0].ID)
	}
	if detail.Analysis.Scenario.ScenarioID != detail.ID {
		t.Fatalf("analysis scenario id = %q, want %q", detail.Analysis.Scenario.ScenarioID, detail.ID)
	}
	if detail.Analysis.Algorithm.Name != "scenario_readiness_weighted_score" {
		t.Fatalf("analysis algorithm = %q", detail.Analysis.Algorithm.Name)
	}
	if detail.Analysis.OutputFormat.Format != "application/json" {
		t.Fatalf("analysis output format = %q", detail.Analysis.OutputFormat.Format)
	}
	if detail.Analysis.Schedule.Cycle != "5m" {
		t.Fatalf("analysis schedule cycle = %q", detail.Analysis.Schedule.Cycle)
	}
	if detail.Analysis.Readiness.State == "" {
		t.Fatal("analysis readiness state is empty")
	}
	if len(detail.Analysis.RequiredData) == 0 {
		t.Fatal("analysis required data is empty")
	}

	entity, err := engine.GetEntityDetail(context.Background(), instances.GetEntityDetailRequest{TenantID: "tenant_1", EntityType: "Brand", EntityID: "brand_1"})
	if err != nil {
		t.Fatalf("GetEntityDetail() error = %v", err)
	}
	if entity.Title != "上汽" {
		t.Fatalf("entity title = %q, want 上汽", entity.Title)
	}

	neighborhood, err := engine.GetEntityNeighborhood(context.Background(), instances.GetEntityNeighborhoodRequest{TenantID: "tenant_1", EntityType: "Brand", EntityID: "brand_1"})
	if err != nil {
		t.Fatalf("GetEntityNeighborhood() error = %v", err)
	}
	if neighborhood.Center.EntityID != "brand_1" {
		t.Fatalf("neighborhood center = %q, want brand_1", neighborhood.Center.EntityID)
	}

	evidence, err := engine.GetEntityEvidence(context.Background(), instances.GetEntityEvidenceRequest{TenantID: "tenant_1", EntityType: "Brand", EntityID: "brand_1"})
	if err != nil {
		t.Fatalf("GetEntityEvidence() error = %v", err)
	}
	if len(evidence.Items) == 0 {
		t.Fatal("GetEntityEvidence() returned no evidence")
	}
}

// newWorkbenchAnalysisEngine 保留 cognitive/engine.go 的真实装配路径。
// recommend 属于 AIP，因此这个跨层装配用例位于 internal/integration，
// 不在 foundry 中反向 import AIP，也不以 nil/空 reader 替换平台能力服务。
func newWorkbenchAnalysisEngine(snapshot snapshot.Provider, oagClient foundryoag.Client) businessmap.AnalysisEngine {
	return businessmap.NewAnalysisEngine(snapshot, oagClient,
		platformcapability.NewPlatformCapabilityService(snapshot, oagClient).
			WithRecommendEngine(recommend.NewDefaultEngine(nil)))
}
