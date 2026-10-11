package businessmap

import (
	"context"

	foundryanalysis "dintal.io/harvest/foundry/analysis"
	"dintal.io/harvest/foundry/instances"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	platformcapability "dintal.io/harvest/platform/capability"
)

// PlatformCapabilityReader 抽象平台能力清单读取。
//
// platform/capability 的服务装配链（WithRecommendEngine）依赖 aip/recommend，
// 而 foundry 不得直接 import aip（分层约束只拦直接引用）。这里只声明读取接口，
// *platformcapability.PlatformCapabilityService 结构化满足它，由调用方完成装配。
type PlatformCapabilityReader interface {
	GetPlatformCapabilities(ctx context.Context, req platformcapability.GetPlatformCapabilitiesRequest) (*platformcapability.PlatformCapabilityListView, error)
}

// AnalysisEngine 聚合业务版图工作台的页面级查询能力。
type AnalysisEngine interface {
	GetHomeTwinView(ctx context.Context, req GetHomeTwinViewRequest) (*HomeTwinView, error)
	ListScenarios(ctx context.Context, req ListScenariosRequest) (*ScenarioListView, error)
	GetScenarioDetail(ctx context.Context, req GetScenarioDetailRequest) (*ScenarioDetailView, error)
	GetEntityDetail(ctx context.Context, req instances.GetEntityDetailRequest) (*instances.EntityDetailView, error)
	GetEntityNeighborhood(ctx context.Context, req instances.GetEntityNeighborhoodRequest) (*instances.EntityNeighborhoodView, error)
	GetEntityEvidence(ctx context.Context, req instances.GetEntityEvidenceRequest) (*instances.EntityEvidenceView, error)
	GetCapabilityHealth(ctx context.Context, req foundryanalysis.GetCapabilityHealthRequest) (*foundryanalysis.CapabilityHealthView, error)
	GetPlatformCapabilities(ctx context.Context, req platformcapability.GetPlatformCapabilitiesRequest) (*platformcapability.PlatformCapabilityListView, error)
}

type analysisEngine struct {
	twin               *TwinService
	scenario           *ScenarioService
	instance           *instances.InstanceService
	capability         *CapabilityService
	platformCapability PlatformCapabilityReader
}

func NewAnalysisEngine(snapshot snapshot.Provider, oagClient foundryoag.Client, platformCapability PlatformCapabilityReader) AnalysisEngine {
	return &analysisEngine{
		twin:               NewTwinService(snapshot, oagClient),
		scenario:           NewScenarioService(snapshot, oagClient),
		instance:           instances.NewInstanceService(snapshot, oagClient),
		capability:         NewCapabilityService(snapshot, oagClient),
		platformCapability: platformCapability,
	}
}

// NewAnalysisEngineWithTwin 允许注入已配置的 TwinService（含 DataSupply/BindingStore）。
func NewAnalysisEngineWithTwin(twin *TwinService, snapshot snapshot.Provider, oagClient foundryoag.Client, platformCapability PlatformCapabilityReader) AnalysisEngine {
	return &analysisEngine{
		twin:               twin,
		scenario:           NewScenarioService(snapshot, oagClient),
		instance:           instances.NewInstanceService(snapshot, oagClient),
		capability:         NewCapabilityService(snapshot, oagClient),
		platformCapability: platformCapability,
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

func (e *analysisEngine) GetEntityDetail(ctx context.Context, req instances.GetEntityDetailRequest) (*instances.EntityDetailView, error) {
	return e.instance.GetEntityDetail(ctx, req)
}

func (e *analysisEngine) GetEntityNeighborhood(ctx context.Context, req instances.GetEntityNeighborhoodRequest) (*instances.EntityNeighborhoodView, error) {
	return e.instance.GetEntityNeighborhood(ctx, req)
}

func (e *analysisEngine) GetEntityEvidence(ctx context.Context, req instances.GetEntityEvidenceRequest) (*instances.EntityEvidenceView, error) {
	return e.instance.GetEntityEvidence(ctx, req)
}

func (e *analysisEngine) GetCapabilityHealth(ctx context.Context, req foundryanalysis.GetCapabilityHealthRequest) (*foundryanalysis.CapabilityHealthView, error) {
	return e.capability.GetCapabilityHealth(ctx, req)
}

func (e *analysisEngine) GetPlatformCapabilities(ctx context.Context, req platformcapability.GetPlatformCapabilitiesRequest) (*platformcapability.PlatformCapabilityListView, error) {
	return e.platformCapability.GetPlatformCapabilities(ctx, req)
}
