// Package cognitive 是过渡兼容层：认知中心各领域实现已按职责迁入
// platform/foundry/aip/fde，本包只保留恒等别名与单行委托，维持旧 API 与测试入口。
// 业务版图读模型的真实实现见 foundry/businessmap 与 foundry/instances（含完整
// L0/L1 数据读取契约文档）；确认无消费者后本包随各领域迁移完成逐步退役。
package cognitive

import (
	foundryanalysis "dintal.io/harvest/foundry/analysis"
	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/instances"
)

// 业务版图读模型类型已迁入 foundry/businessmap 与 foundry/instances，
// 本文件仅保留恒等别名，兼容既有消费方与测试。
// 确认仓内外无消费者后随 cognitive 兼容层整体删除。

type BusinessObjectCard = businessmap.BusinessObjectCard

type EntityTypeDetail = businessmap.EntityTypeDetail

type PropertyView = businessmap.PropertyView

type RelationView = businessmap.RelationView

type LogicView = businessmap.LogicView

type InstancePreview = businessmap.InstancePreview

type GetHomeTwinViewRequest = businessmap.GetHomeTwinViewRequest

type ModelPackView = businessmap.ModelPackView

type HomeTwinStats = businessmap.HomeTwinStats

type HomeTwinDomainStat = businessmap.HomeTwinDomainStat

type HomeTwinQuality = foundryanalysis.HomeTwinQuality

type HomeTwinNode = businessmap.HomeTwinNode

type HomeTwinEdge = businessmap.HomeTwinEdge

type ScenarioMetricView = foundryanalysis.ScenarioMetricView

type ScenarioGapView = foundryanalysis.ScenarioGapView

type HomeScenarioSummary = businessmap.HomeScenarioSummary

type SourceCoverageView = businessmap.SourceCoverageView

type HomeTwinView = businessmap.HomeTwinView

type ListScenariosRequest = businessmap.ListScenariosRequest

type ScenarioListView = businessmap.ScenarioListView

type ScenarioSummaryView = foundryanalysis.ScenarioSummaryView

type GetScenarioDetailRequest = businessmap.GetScenarioDetailRequest

type ScenarioCapabilityView = businessmap.ScenarioCapabilityView

type ScenarioDetailView = businessmap.ScenarioDetailView

type ListBusinessObjectsRequest = businessmap.ListBusinessObjectsRequest

type GetEntityTypeDetailRequest = businessmap.GetEntityTypeDetailRequest

// ── 实例视图（foundry/instances）─────────────────────────────────────────

type InstanceOverview = instances.InstanceOverview

type EntityAttributeView = instances.EntityAttributeView

type EntityProvenanceView = instances.EntityProvenanceView

type GetEntityDetailRequest = instances.GetEntityDetailRequest

type EntityDetailView = instances.EntityDetailView

type GetEntityNeighborhoodRequest = instances.GetEntityNeighborhoodRequest

type EntityNeighborhoodNodeView = instances.EntityNeighborhoodNodeView

type EntityNeighborhoodEdgeView = instances.EntityNeighborhoodEdgeView

type EntityNeighborhoodView = instances.EntityNeighborhoodView

type GetEntityEvidenceRequest = instances.GetEntityEvidenceRequest

type EntityEvidenceItemView = instances.EntityEvidenceItemView

type EntityEvidenceView = instances.EntityEvidenceView

type GetInstanceOverviewRequest = instances.GetInstanceOverviewRequest
