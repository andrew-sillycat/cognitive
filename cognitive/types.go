// Package cognitive 实现认知中心 业务版图工作台 的服务层。
//
// 业务版图承担四象中的"理"（骨架视图）和"事"（实例视图）。本包**只**通过
// [本体契约] 的 schema/Snapshot 接口读 L0 骨架，**只**通过 [事实消费] OAG
// business_graph_query 读 L1 事实，绝不直连 MySQL Registry。
//
// 与 [认知中心] §1.5 / §1.6 数据读取契约对齐：
//   - L0 EntityTypeDef / PropertyDef / RelationDef / RuleDef → 本体契约接口
//   - L1 Entity / RelationInstance                          → OAG object_lookup / object_search
package cognitive

import (
	foundryanalysis "dintal.io/harvest/foundry/analysis"
	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/instances"
)

// 业务版图读模型类型已迁入 foundry/businessmap 与 foundry/instances，
// 本文件仅保留恒等别名，兼容既有消费方与测试。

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
