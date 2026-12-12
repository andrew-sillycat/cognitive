package businessmap

import (
	"context"
	"fmt"

	foundryanalysis "dintal.io/harvest/foundry/analysis"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
)

type ScenarioService struct {
	snapshot snapshot.Provider
	oag      foundryoag.Client
}

func NewScenarioService(snapshot snapshot.Provider, oagClient foundryoag.Client) *ScenarioService {
	return &ScenarioService{snapshot: snapshot, oag: oagClient}
}

func (s *ScenarioService) ListScenarios(ctx context.Context, req ListScenariosRequest) (*ScenarioListView, error) {
	graph, err := NewTwinService(s.snapshot, s.oag).GetTwinGraph(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	homeScenarios := deriveHomeScenarios(graph)
	items := make([]ScenarioSummaryView, 0, len(homeScenarios))
	for _, scenario := range homeScenarios {
		items = append(items, ScenarioSummaryView{
			ID:                   scenario.ID,
			Title:                scenario.Title,
			Description:          scenario.Description,
			Status:               firstNonEmptyRaw(req.Status, "active"),
			RelatedEntityTypes:   scenario.RelatedEntityTypes,
			RelatedRelationTypes: scenario.RelatedRelationTypes,
			Metrics:              scenario.Metrics,
			Gaps:                 scenario.Gaps,
		})
	}
	return &ScenarioListView{Items: items}, nil
}

func (s *ScenarioService) GetScenarioDetail(ctx context.Context, req GetScenarioDetailRequest) (*ScenarioDetailView, error) {
	list, err := s.ListScenarios(ctx, ListScenariosRequest{TenantID: req.TenantID, Status: "active", TimeWindow: req.TimeWindow})
	if err != nil {
		return nil, err
	}
	for _, item := range list.Items {
		if item.ID == req.ScenarioID {
			quality := foundryanalysis.CalculateQualitySummary(foundryanalysis.HomeTwinQuality{Verified: item.Metrics.Instances})
			gaps := foundryanalysis.DeriveScenarioGaps(item.Metrics)
			return &ScenarioDetailView{
				ID:                   item.ID,
				Title:                item.Title,
				Description:          item.Description,
				Status:               item.Status,
				RelatedEntityTypes:   item.RelatedEntityTypes,
				RelatedRelationTypes: item.RelatedRelationTypes,
				Metrics:              item.Metrics,
				Gaps:                 item.Gaps,
				Capabilities: []ScenarioCapabilityView{
					{Name: "业务版图筛选", Status: "ready"},
					{Name: "实例预览", Status: "ready"},
					{Name: "缺口提示", Status: "ready"},
				},
				Analysis: foundryanalysis.BuildAnalysisSummary(item, quality, gaps),
			}, nil
		}
	}
	return nil, fmt.Errorf("businessmap: scenario not found: %s", req.ScenarioID)
}
