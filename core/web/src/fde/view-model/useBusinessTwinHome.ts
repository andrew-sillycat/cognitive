import { createLogger, useLoading } from '@dintal/common'
import { t } from '@dintal/i18n'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  getBindings,
  getHomeTwin,
  getSourceCoverage
} from '../api/businessMap.api'
import {
  type ServiceState,
  ServiceStateEnum,
  type BusinessTwinHealth,
  BusinessTwinHealthEnum,
  CoverageStatusEnum,
  SourceKindEnum,
  type BusinessTwinEdge,
  type BusinessTwinHomeViewModel,
  type BusinessTwinNode,
  type BusinessTwinScenarioOption,
  type CoverageDrawerRelation,
  type CoverageDrawerSummary,
  type GhostAgentNode,
  type HomeTwinContract,
  type HomeTwinEdgeContract,
  type HomeTwinNodeContract,
  type SourceBindingContract,
  type SourceNode
} from '../types'

const logger = createLogger('BusinessTwinHome')

const NODE_POSITIONS: Record<string, Pick<BusinessTwinNode, 'x' | 'y' | 'size'>> = {
  Customer: { x: 24, y: 48, size: 'small' },
  Order: { x: 44, y: 45, size: 'medium' },
  Product: { x: 62, y: 49, size: 'small' },
  Account: { x: 30, y: 61, size: 'small' },
  Contract: { x: 70, y: 40, size: 'small' },
  SalesOpportunity: { x: 78, y: 58, size: 'small' }
}

const EDGE_PATHS: Record<string, Pick<BusinessTwinEdge, 'path' | 'labelX' | 'labelY'>> = {
  'Customer->Order': { path: 'M386 346 C464 300, 548 300, 640 342', labelX: 510, labelY: 304 },
  'Order->Product': { path: 'M708 372 C762 428, 832 430, 885 374', labelX: 790, labelY: 436 },
  'Customer->Account': { path: 'M350 390 C335 452, 378 480, 460 454', labelX: 342, labelY: 476 },
  'Contract->Order': { path: 'M1030 360 C955 292, 840 286, 680 344', labelX: 850, labelY: 292 }
}

const SOURCE_POSITIONS = [
  { x: 16, y: 86 },
  { x: 33, y: 88 },
  { x: 50, y: 86 },
  { x: 67, y: 88 },
  { x: 82, y: 86 }
]

const scenarioNodes: GhostAgentNode[] = [
  {
    id: 'scenario_sales_growth',
    label: t('cognitive.businessTwin.salesGrowthScenario'),
    meta: t('cognitive.businessTwin.scenarioConsumesSales'),
    x: 22,
    y: 13
  },
  {
    id: 'scenario_order_fulfillment',
    label: t('cognitive.businessTwin.orderFulfillmentScenario'),
    meta: t('cognitive.businessTwin.scenarioConsumesOrder'),
    x: 50,
    y: 11
  },
  {
    id: 'scenario_service_policy',
    label: t('cognitive.businessTwin.servicePolicyScenario'),
    meta: t('cognitive.businessTwin.scenarioConsumesPolicy'),
    x: 75,
    y: 14
  }
]

function toScenarioOptions(scenarios: HomeTwinContract['scenarios']): BusinessTwinScenarioOption[] {
  return [
    { id: 'all', label: t('cognitive.businessTwin.scenarioAll'), entityTypes: [] },
    ...(scenarios ?? []).map((scenario) => ({
      id: scenario.id,
      label: scenario.name,
      entityTypes: scenario.entity_types
    }))
  ]
}

function resolveNodeHealth(node: HomeTwinNodeContract): BusinessTwinHealth {
  if (node.instance_count === 0) return BusinessTwinHealthEnum.StructureDefined
  if (node.quality === 'healthy') return BusinessTwinHealthEnum.Healthy
  if (node.quality === 'degraded') return BusinessTwinHealthEnum.Degraded
  if (node.quality === 'missing') return BusinessTwinHealthEnum.Missing
  if (node.quality === 'structure_defined') return BusinessTwinHealthEnum.StructureDefined
  return BusinessTwinHealthEnum.Healthy
}

function computeGridPositions(count: number): Array<{ x: number; y: number; size: 'small' | 'medium' | 'large' }> {
  // Distribute nodes in a grid layout within the ontology region (x: 14~88, y: 30~68)
  const cols = Math.min(count, Math.ceil(Math.sqrt(count * 1.6)))
  const rows = Math.ceil(count / cols)
  const xPadding = 14
  const xRange = 74
  const yStart = 30
  const yRange = 38

  const positions: Array<{ x: number; y: number; size: 'small' | 'medium' | 'large' }> = []
  for (let i = 0; i < count; i++) {
    const row = Math.floor(i / cols)
    const col = i % cols
    const colsInRow = row === rows - 1 ? count - row * cols : cols
    const x = xPadding + (col + 0.5) / colsInRow * xRange
    const y = yStart + (row + 0.5) / rows * yRange
    positions.push({ x: Math.round(x), y: Math.round(y), size: 'small' })
  }
  return positions
}

function toBusinessTwinNodes(nodes: HomeTwinNodeContract[]): BusinessTwinNode[] {
  const gridPositions = computeGridPositions(nodes.length)

  return nodes.map((node, index) => {
    const position = NODE_POSITIONS[node.id] ?? gridPositions[index] ?? { x: 50, y: 50, size: 'small' as const }

    return {
      id: node.id,
      label: node.label,
      domain: node.domain,
      instanceCount: node.instance_count,
      propertyCount: node.property_count,
      relationCount: node.relation_count,
      health: resolveNodeHealth(node),
      ...position
    }
  })
}

function toBusinessTwinEdges(edges: HomeTwinEdgeContract[] | undefined): BusinessTwinEdge[] {
  if (!edges?.length) return []

  return edges.map((edge) => {
    const key = `${edge.source}->${edge.target}`
    const fallback = { path: 'M340 360 C520 330, 640 330, 820 360', labelX: 560, labelY: 326 }
    const edgePath = EDGE_PATHS[key] ?? fallback

    return {
      source: edge.source,
      target: edge.target,
      label: edge.label,
      health: (edge.quality as BusinessTwinHealth) ?? BusinessTwinHealthEnum.Healthy,
      ...edgePath
    }
  })
}

function toSourceNodesFromHomeTwin(sources: HomeTwinContract['sources'], nodeIds: Set<string>): SourceNode[] {
  if (!sources?.length) return []

  const visibleSources = sources.slice(0, 5)
  const sourceCount = visibleSources.length
  const nodes: SourceNode[] = visibleSources.map((source, index) => {
    const covered = source.covered_entity_types ?? []
    const coveredInGraph = covered.filter((id) => nodeIds.has(id))
    const primaryFeed = source.primary_feed ?? coveredInGraph[0]
    const feedCount = coveredInGraph.length

    // Position: distribute evenly in x:12~88, y fixed at 86~88
    const xSpacing = 76 / Math.max(sourceCount - 1, 1)
    const x = sourceCount === 1 ? 50 : Math.round(12 + index * xSpacing)
    const y = index % 2 === 0 ? 86 : 88

    return {
      id: source.id,
      label: source.name,
      meta: feedCount > 0 ? `${t('cognitive.businessTwin.feeds')} ${feedCount} 实体` : '',
      kind: SourceKindEnum.Api,
      health: source.health === 'degraded' ? BusinessTwinHealthEnum.Degraded : source.health === 'gap' ? BusinessTwinHealthEnum.Missing : BusinessTwinHealthEnum.Healthy,
      targetEntityId: primaryFeed ?? undefined,
      coveredEntityIds: coveredInGraph,
      x,
      y
    }
  })

  if (sources.length > 5) {
    nodes.push({
      id: 'source_cluster',
      label: `+${sources.length - 5} ${t('cognitive.businessTwin.sources')}`,
      meta: t('cognitive.businessTwin.collapsed'),
      kind: SourceKindEnum.Cluster,
      health: BusinessTwinHealthEnum.Healthy,
      x: 92,
      y: 87
    })
  }

  return nodes
}

function toSourceNodesFromBindings(bindings: SourceBindingContract[]): SourceNode[] {
  const nodes: SourceNode[] = bindings.slice(0, 4).map((binding, index) => {
    const position = SOURCE_POSITIONS[index] ?? { x: 50, y: 86 }
    const sourceType = binding.descriptor.source_type ?? SourceKindEnum.Api
    const isFile = sourceType === SourceKindEnum.File
    const entityType = binding.entity_type ?? binding.binds_entity

    return {
      id: binding.key,
      label: binding.descriptor.connector_ref,
      meta: isFile ? t('cognitive.businessTwin.fileArtifact') : entityType ? `${t('cognitive.businessTwin.feeds')} ${entityType}` : '',
      kind: sourceType,
      health: BusinessTwinHealthEnum.Healthy,
      targetEntityId: entityType,
      fileAssetId: binding.descriptor.file_asset_id ?? undefined,
      ...position
    }
  })

  if (bindings.length > 4) {
    const position = SOURCE_POSITIONS[4] ?? { x: 82, y: 86 }
    nodes.push({
      id: 'source_cluster',
      label: `+${bindings.length - 4} ${t('cognitive.businessTwin.sources')}`,
      meta: t('cognitive.businessTwin.collapsed'),
      kind: SourceKindEnum.Cluster,
      health: BusinessTwinHealthEnum.Healthy,
      ...position
    })
  }

  return nodes
}

function toViewModel(homeTwin: HomeTwinContract, bindingsByEntity: SourceBindingContract[]): BusinessTwinHomeViewModel {
  const nodes = toBusinessTwinNodes(homeTwin.nodes)
  const edges = toBusinessTwinEdges(homeTwin.edges)
  const nodeIds = new Set(nodes.map((node) => node.id))
  const metrics = nodes.reduce(
    (result, node) => {
      if (node.health === BusinessTwinHealthEnum.Healthy) result.healthy += 1
      if (node.health === BusinessTwinHealthEnum.Degraded) result.gap += 1
      if (node.health === BusinessTwinHealthEnum.Missing) result.missing += 1
      if (node.health === BusinessTwinHealthEnum.StructureDefined) result.structureDefined += 1
      return result
    },
    { healthy: 0, gap: 0, missing: 0, structureDefined: 0 }
  )

  // Prefer homeTwin.sources (real datasources) over bindings when available
  const sourceNodes = homeTwin.sources?.length
    ? toSourceNodesFromHomeTwin(homeTwin.sources, nodeIds)
    : toSourceNodesFromBindings(bindingsByEntity)

  return {
    nodes,
    edges,
    hasRelationContract: Boolean(homeTwin.edges?.length),
    sourceNodes,
    agentGhostNodes: scenarioNodes,
    scenarios: toScenarioOptions(homeTwin.scenarios),
    domains: Array.from(new Set(nodes.map((node) => node.domain))),
    metrics
  }
}

function getHealthCopy(health: string) {
  const copyMap: Record<string, string> = {
    [BusinessTwinHealthEnum.Healthy]: t('cognitive.businessTwin.healthy'),
    [BusinessTwinHealthEnum.Degraded]: t('cognitive.businessTwin.degraded'),
    [BusinessTwinHealthEnum.Missing]: t('cognitive.businessTwin.missing'),
    [BusinessTwinHealthEnum.StructureDefined]: t('cognitive.businessTwin.structureDefined')
  }
  return copyMap[health] ?? t('cognitive.businessTwin.missing')
}

function getCoverageStatusCopy(status: string) {
  const copyMap: Record<string, string> = {
    [CoverageStatusEnum.Covered]: t('cognitive.businessTwin.covered'),
    [CoverageStatusEnum.Missing]: t('cognitive.businessTwin.missing'),
    [CoverageStatusEnum.NotRequired]: t('cognitive.businessTwin.notRequired'),
    phase_2: t('cognitive.businessTwin.phase2')
  }
  return copyMap[status] ?? t('cognitive.businessTwin.missing')
}

export function useBusinessTwinHome() {
  const router = useRouter()
  const { loading, startLoading, stopLoading } = useLoading(true)
  const errorMessage = ref('')
  const serviceState = ref<ServiceState>(ServiceStateEnum.Ready)
  const serviceMessage = ref('')
  const searchKeyword = ref('')
  const selectedDomain = ref('all')
  const onlyGaps = ref(false)
  const viewModel = ref<BusinessTwinHomeViewModel | null>(null)
  const selectedCoverage = ref<CoverageDrawerSummary | null>(null)

  const filteredNodes = computed(() => {
    const keyword = searchKeyword.value.trim().toLowerCase()
    return (viewModel.value?.nodes ?? []).filter((node) => {
      const matchesKeyword = [node.id, node.label, node.domain].some((value) => value.toLowerCase().includes(keyword))
      const matchesDomain = selectedDomain.value === 'all' || node.domain === selectedDomain.value
      const matchesGap = !onlyGaps.value || node.health !== BusinessTwinHealthEnum.Healthy
      return matchesKeyword && matchesDomain && matchesGap
    })
  })

  const filteredNodeIds = computed(() => new Set(filteredNodes.value.map((node) => node.id)))

  const filteredEdges = computed(() => {
    return (viewModel.value?.edges ?? []).filter((edge) => {
      return filteredNodeIds.value.has(edge.source) && filteredNodeIds.value.has(edge.target)
    })
  })

  const hasNoResults = computed(() => !loading.value && Boolean(viewModel.value) && !filteredNodes.value.length)

  async function loadHome() {
    startLoading()
    errorMessage.value = ''
    serviceState.value = ServiceStateEnum.Ready
    serviceMessage.value = ''

    try {
      const homeTwinResult = await getHomeTwin()
      if (homeTwinResult.state !== ServiceStateEnum.Ready || !homeTwinResult.data) {
        serviceState.value = homeTwinResult.state
        serviceMessage.value = homeTwinResult.message
        viewModel.value = null
        return
      }
      const bindingResults = await Promise.all(homeTwinResult.data.nodes.map((node) => getBindings(node.id)))
      const bindings = bindingResults.flatMap((result) => (result.state === ServiceStateEnum.Ready && result.data ? result.data : []))
      viewModel.value = toViewModel(homeTwinResult.data, bindings)
      const firstGap = bindingResults.find((result) => result.state === ServiceStateEnum.Gap)
      if (firstGap) {
        serviceState.value = ServiceStateEnum.Gap
        serviceMessage.value = firstGap.message
      }
    } catch (error) {
      logger.error('Failed to load business twin home', error)
      serviceState.value = ServiceStateEnum.Error
      serviceMessage.value = t('cognitive.businessTwin.loadFailed')
    } finally {
      stopLoading()
    }
  }

  async function openCoverageDrawer(node: BusinessTwinNode) {
    try {
      const coverageResult = await getSourceCoverage(node.id)
      if (coverageResult.state !== ServiceStateEnum.Ready || !coverageResult.data) {
        selectedCoverage.value = null
        errorMessage.value = coverageResult.message || t('cognitive.businessTwin.coverageLoadFailed')
        return
      }
      const coverage = coverageResult.data

      const bindingsResult = await getBindings(node.id)
      const bindings = bindingsResult.state === ServiceStateEnum.Ready && bindingsResult.data ? bindingsResult.data : []
      const bindingMap = new Map(bindings.map((binding) => [binding.key, binding]))
      const relations: CoverageDrawerRelation[] = (viewModel.value?.edges ?? [])
        .filter((edge) => edge.source === node.id || edge.target === node.id)
        .map((edge) => ({
          id: `${edge.source}-${edge.target}`,
          label: `${edge.source} → ${edge.target}`,
          status: edge.health === BusinessTwinHealthEnum.Healthy ? CoverageStatusEnum.Covered : 'phase_2',
          meta: edge.label
        }))

      selectedCoverage.value = {
        entityType: node.id,
        label: node.label,
        health: coverage.health.status,
        relations,
        properties: coverage.properties.map((property) => ({
          key: property.key,
          label: property.label,
          status: property.coverage_status,
          supplyKind: property.supply_kind,
          sourceSummary: property.source_binding_keys
            .map((key) => bindingMap.get(key)?.descriptor.connector_ref ?? key)
            .join(' · ') || t('cognitive.businessTwin.configureSource')
        }))
      }
    } catch (error) {
      logger.error('Failed to load source coverage', error)
      errorMessage.value = t('cognitive.businessTwin.coverageLoadFailed')
    }
  }

  function closeCoverageDrawer() {
    selectedCoverage.value = null
  }

  function openEntityWorkbench(entityType: string) {
    router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } })
  }

  function handleNodeClick(node: BusinessTwinNode) {
    if (node.health === BusinessTwinHealthEnum.Healthy || node.health === BusinessTwinHealthEnum.StructureDefined) {
      openEntityWorkbench(node.id)
      return
    }

    void openCoverageDrawer(node)
  }

  function openSelectedEntityWorkbench() {
    if (!selectedCoverage.value) return
    openEntityWorkbench(selectedCoverage.value.entityType)
  }

  return {
    loading,
    errorMessage,
    serviceState,
    serviceMessage,
    searchKeyword,
    selectedDomain,
    onlyGaps,
    viewModel,
    selectedCoverage,
    filteredNodes,
    filteredEdges,
    hasNoResults,
    loadHome,
    closeCoverageDrawer,
    handleNodeClick,
    openEntityWorkbench,
    openSelectedEntityWorkbench,
    getHealthCopy,
    getCoverageStatusCopy
  }
}
