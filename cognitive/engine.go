package cognitive

import (
	"context"

	"dintal.io/harvest/aip/recommend"
	platformcapability "dintal.io/harvest/platform/capability"
)

// AnalysisEngine 聚合认知中心工作台的页面级查询能力。
type AnalysisEngine interface {
	GetHomeTwinView(ctx context.Context, req GetHomeTwinViewRequest) (*HomeTwinView, error)
	ListScenarios(ctx context.Context, req ListScenariosRequest) (*ScenarioListView, error)
	GetScenarioDetail(ctx context.Context, req GetScenarioDetailRequest) (*ScenarioDetailView, error)
	GetEntityDetail(ctx context.Context, req GetEntityDetailRequest) (*EntityDetailView, error)
	GetEntityNeighborhood(ctx context.Context, req GetEntityNeighborhoodRequest) (*EntityNeighborhoodView, error)
	GetEntityEvidence(ctx context.Context, req GetEntityEvidenceRequest) (*EntityEvidenceView, error)
	GetCapabilityHealth(ctx context.Context, req GetCapabilityHealthRequest) (*CapabilityHealthView, error)
	GetPlatformCapabilities(ctx context.Context, req GetPlatformCapabilitiesRequest) (*PlatformCapabilityListView, error)
}

type analysisEngine struct {
	twin               *TwinService
	scenario           *ScenarioService
	instance           *InstanceService
	capability         *CapabilityService
	platformCapability *platformcapability.PlatformCapabilityService
}

func NewAnalysisEngine(snapshot SnapshotProvider, oagClient OAGClient) AnalysisEngine {
	return &analysisEngine{
		twin:               NewTwinService(snapshot, oagClient),
		scenario:           NewScenarioService(snapshot, oagClient),
		instance:           NewInstanceService(snapshot, oagClient),
		capability:         NewCapabilityService(snapshot, oagClient),
		platformCapability: platformcapability.NewPlatformCapabilityService(snapshot, oagClient).WithRecommendEngine(recommend.NewDefaultEngine(nil)),
	}
}

// NewAnalysisEngineWithTwin 允许注入已配置的 TwinService（含 DataSupply/BindingStore）。
func NewAnalysisEngineWithTwin(twin *TwinService, snapshot SnapshotProvider, oagClient OAGClient) AnalysisEngine {
	return &analysisEngine{
		twin:               twin,
		scenario:           NewScenarioService(snapshot, oagClient),
		instance:           NewInstanceService(snapshot, oagClient),
		capability:         NewCapabilityService(snapshot, oagClient),
		platformCapability: platformcapability.NewPlatformCapabilityService(snapshot, oagClient).WithRecommendEngine(recommend.NewDefaultEngine(nil)),
	}
}

func (e *analysisEngine) GetHomeTwinView(ctx context.Context, req GetHomeTwinViewRequest) (*HomeTwinView, error) {
	return e.twin.GetHomeTwinView(ctx, req)
}

func (e *analysisEngine) ListScenarios(ctx context.Context, req ListScenariosRequest) (*ScenarioListView, error) {
	return e.scenario.ListScenarios(ctx, req)
}

func (e *analysisEngine) GetScenarioDetail(ctx context.Context, req GetScenarioDetailRequest) (*ScenarioDetailView, error) {
	return e.scenario.GetScenarioDetail(ctx, req)
}

func (e *analysisEngine) GetEntityDetail(ctx context.Context, req GetEntityDetailRequest) (*EntityDetailView, error) {
	return e.instance.GetEntityDetail(ctx, req)
}

func (e *analysisEngine) GetEntityNeighborhood(ctx context.Context, req GetEntityNeighborhoodRequest) (*EntityNeighborhoodView, error) {
	return e.instance.GetEntityNeighborhood(ctx, req)
}

func (e *analysisEngine) GetEntityEvidence(ctx context.Context, req GetEntityEvidenceRequest) (*EntityEvidenceView, error) {
	return e.instance.GetEntityEvidence(ctx, req)
}

func (e *analysisEngine) GetCapabilityHealth(ctx context.Context, req GetCapabilityHealthRequest) (*CapabilityHealthView, error) {
	return e.capability.GetCapabilityHealth(ctx, req)
}

func (e *analysisEngine) GetPlatformCapabilities(ctx context.Context, req GetPlatformCapabilitiesRequest) (*PlatformCapabilityListView, error) {
	return e.platformCapability.GetPlatformCapabilities(ctx, req)
}
