<template>
  <section class="business-twin-layered-graph" :class="`variant-${variant}`" data-task-pack="T-003-business-twin-home">
    <header class="home-header">
      <section class="hero-copy">
        <div class="eyebrow">Scenario · Ontology Graph · Data Source</div>
        <h1>
          {{ t('cognitive.businessTwin.titlePrefix') }}
          <em>{{ t('cognitive.businessTwin.titleEmphasis') }}</em>
        </h1>
        <p class="subtitle">{{ subtitle }}</p>
      </section>

      <aside class="toolbar" :aria-label="t('cognitive.businessTwin.homeControls')">
        <n-input
          v-model:value="searchKeyword"
          clearable
          :placeholder="t('cognitive.businessTwin.searchPlaceholder')"
          data-contract="home-twin.nodes[].label,id,domain + supplied source labels"
          data-phase="1" />
        <n-switch
          v-model:value="onlyGaps"
          data-contract="home-twin.nodes[].quality"
          data-phase="1">
          <template #checked>{{ t('cognitive.businessTwin.onlyGaps') }}</template>
          <template #unchecked>{{ t('cognitive.businessTwin.allNodes') }}</template>
        </n-switch>
      </aside>

      <section v-if="viewModel" class="summary" :aria-label="t('cognitive.businessTwin.coverageSummary')">
        <article class="metric metric-good" data-contract="home-twin.nodes[].quality" data-phase="1">
          <b>{{ viewModel.metrics.healthy }}</b>
          <span>{{ t('cognitive.businessTwin.metricHealthy') }}</span>
        </article>
        <article class="metric metric-gap" data-contract="home-twin.nodes[].quality" data-phase="1">
          <b>{{ viewModel.metrics.gap }}</b>
          <span>{{ t('cognitive.businessTwin.metricGap') }}</span>
        </article>
        <article class="metric metric-missing" data-contract="home-twin.nodes[].quality" data-phase="1">
          <b>{{ viewModel.metrics.missing }}</b>
          <span>{{ t('cognitive.businessTwin.metricMissing') }}</span>
        </article>
      </section>
    </header>

    <section class="page-body">
      <section class="scenario-layer" aria-label="business scenario filter" data-contract="scenario.entity_types[] or approved scenario config" data-phase="1">
        <div class="layer-title">
          <strong>{{ t('cognitive.businessTwin.scenarioLayerTitle') }}</strong>
          <span>{{ t('cognitive.businessTwin.scenarioLayerMeta') }}</span>
        </div>
        <div class="scenario-chips">
          <n-button
            v-for="scenario in scenarios"
            :key="scenario.id"
            round
            :secondary="selectedScenario !== scenario.id"
            :type="selectedScenario === scenario.id ? 'primary' : 'default'"
            @click="selectedScenario = scenario.id">
            {{ scenario.label }}
          </n-button>
        </div>
      </section>

      <section ref="graphBoardRef" class="graph-board" :aria-label="t('cognitive.businessTwin.layeredGraph')">
        <n-spin v-if="loading" class="graph-loading" :description="t('cognitive.businessTwin.loading')" />

        <BackendGapState
          v-else-if="backendState !== BackendStateEnum.Ready && !viewModel"
          :state="backendState"
          :message="backendMessage"
          @retry="loadHome" />

        <n-result
          v-else-if="errorMessage"
          status="error"
          :title="errorMessage"
          :description="t('cognitive.businessTwin.retryDescription')">
          <template #footer>
            <n-button type="primary" @click="loadHome">{{ t('Retry') }}</n-button>
          </template>
        </n-result>

        <n-result
          v-else-if="hasNoResults || !displayNodes.length"
          status="info"
          :title="t('cognitive.businessTwin.noResults')"
          :description="t('cognitive.businessTwin.noResultsDescription')" />

        <template v-else-if="viewModel">
          <div class="graph-title">
            <strong>{{ t('cognitive.businessTwin.businessMapEntry') }}</strong>
            <span>{{ t('cognitive.businessTwin.businessRelationMeta') }}</span>
          </div>
          <div class="source-title">
            <strong>{{ t('cognitive.businessTwin.datasourceSupply') }}</strong>
            <span>{{ t('cognitive.businessTwin.datasourceSupplyMeta') }}</span>
          </div>
          <div class="source-divider"></div>
          <div v-if="!viewModel.hasRelationContract" class="gap-note" data-contract="home-twin.edges[]" data-phase="1">
            {{ t('cognitive.businessTwin.edgesMissingNote') }}
          </div>

          <div
            v-if="hoveredNodeInfo"
            class="bt-pop"
            :style="getNodePosition(hoveredNodeInfo.x, hoveredNodeInfo.y)">
            <b>{{ hoveredNodeInfo.label }}</b>
            <small>{{ hoveredNodeInfo.detail }}</small>
          </div>

          <svg class="graph-svg" viewBox="0 0 1380 700" preserveAspectRatio="none" aria-hidden="true">
            <defs>
              <marker id="arrow-graph" markerWidth="5" markerHeight="5" refX="3" refY="2" orient="auto" markerUnits="strokeWidth">
                <path d="M0,0 L0,4 L3,2 z" class="arrow-graph" />
              </marker>
              <marker id="arrow-source" markerWidth="5" markerHeight="5" refX="3" refY="2" orient="auto" markerUnits="strokeWidth">
                <path d="M0,0 L0,4 L3,2 z" class="arrow-source" />
              </marker>
            </defs>

            <template v-if="viewModel.hasRelationContract">
              <g v-for="edge in displayEdges" :key="`${edge.source}-${edge.target}`">
                <path
                  :class="['edge-graph', `edge-${edge.health}`, { dim: isEdgeDim(edge.source, edge.target), lit: hoveredNodeId && isEdgeLit(edge.source, edge.target) }]"
                  :d="edge.path"
                  data-contract="home-twin.edges[].label,type,quality"
                  data-phase="1" />
                <text :class="['edge-label', { dim: isEdgeDim(edge.source, edge.target) }]" :x="edge.labelX" :y="edge.labelY">{{ edge.label }}</text>
              </g>
            </template>

            <path
              v-for="feedLine in displayLinesWithEnds"
              :key="feedLine.id"
              :class="['edge-source', `edge-${feedLine.health}`, { selected: feedLine.selected, dim: isEdgeDim(feedLine.sourceId, feedLine.targetId), lit: hoveredNodeId && isEdgeLit(feedLine.sourceId, feedLine.targetId) }]"
              :d="feedLine.path"
              data-contract="binding/source coverage feed line"
              data-phase="1" />
          </svg>

          <button
            v-for="node in displayNodes"
            :key="node.id"
            type="button"
            :class="['node', 'ontology-node', `node-${node.health}`, { muted: node.muted, dim: isNodeDim(node.id), pop: hoveredNodeId === node.id }]"
            :style="getNodePosition(node.x, node.y)"
            data-contract="nodes[].id,label,domain,instance_count,property_count,relation_count,quality"
            data-phase="1"
            @click="handleGraphNodeClick(node)"
            @pointerdown="startDrag($event, node.id)"
            @pointerenter="setHover(node.id)"
            @pointerleave="clearHover">
            <span class="label">{{ node.label }}</span>
          </button>

          <button
            v-for="sourceNode in displaySourceNodes"
            :key="sourceNode.id"
            type="button"
            :class="['node', 'source-node', `node-${sourceNode.health}`, { muted: sourceNode.muted, dim: isNodeDim(sourceNode.id), pop: hoveredNodeId === sourceNode.id }]"
            :style="getNodePosition(sourceNode.x, sourceNode.y)"
            data-contract="bindings[].descriptor.connector_ref / T-002 FileAsset"
            data-phase="1"
            @click="handleSourceClick(sourceNode)"
            @pointerdown="startDrag($event, sourceNode.id)"
            @pointerenter="setHover(sourceNode.id)"
            @pointerleave="clearHover">
            <span class="label">{{ sourceNode.label }}</span>
          </button>
        </template>
      </section>
    </section>

    <div v-if="selectedNodeDetail" class="bt-detail-card">
      <header class="bt-detail-head">
        <b>{{ selectedNodeDetail.label }}</b>
        <button type="button" class="bt-detail-close" :aria-label="t('Close')" @click="clearSelectedNode">×</button>
      </header>
      <dl class="bt-detail-stats">
        <div>
          <dt>{{ t('cognitive.businessTwin.coverage') }}</dt>
          <dd :class="`node-${selectedNodeDetail.health}`">{{ getHealthCopy(selectedNodeDetail.health) }}</dd>
        </div>
        <div>
          <dt>{{ t('cognitive.businessTwin.metricHealthy') }}</dt>
          <dd>{{ formatInstanceCount(selectedNodeDetail.instanceCount) }}</dd>
        </div>
        <div>
          <dt>{{ t('cognitive.entityWorkbench.tabProperties') }}</dt>
          <dd>{{ selectedNodeDetail.propertyCount }}</dd>
        </div>
        <div>
          <dt>{{ t('cognitive.entityWorkbench.tabRelations') }}</dt>
          <dd>{{ selectedNodeDetail.relationCount }}</dd>
        </div>
      </dl>
      <n-button size="small" type="primary" block @click="openSelectedNodeWorkbench">
        {{ t('cognitive.businessTwin.enterWorkbench') }}
      </n-button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { useEventListener, useResizeObserver } from '@vueuse/core'
import {
  NButton,
  NInput,
  NResult,
  NSpin,
  NSwitch
} from 'naive-ui'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import BackendGapState from './BackendGapState.vue'
import {
  BackendStateEnum,
  SourceKindEnum,
  type BusinessTwinNode,
  type BusinessTwinScenarioOption,
  type SourceNode
} from '../types'
import { useBusinessTwinHome } from '../view-model/useBusinessTwinHome'

type DisplayNode = BusinessTwinNode & { muted: boolean }
type DisplaySourceNode = SourceNode & { muted: boolean }
type GraphVariant = 'home' | 'map'

const props = withDefaults(defineProps<{ variant?: GraphVariant }>(), {
  variant: 'home'
})

const router = useRouter()
const graphBoardRef = ref<HTMLElement | null>(null)
const boardSize = ref({ width: 1380, height: 700 })
const selectedScenario = ref('all')
const selectedGraphNodeId = ref('')
const draggedNodeId = ref('')
const draggedDistance = ref(0)
const nodePositions = ref<Record<string, { x: number; y: number; vx: number; vy: number }>>({})

type SimLink = { source: string; target: string; rest: number }

const simAlpha = ref(0)
const simLinks = ref<SimLink[]>([])
const hoveredNodeId = ref('')
let rafId = 0

function buildSimLinks() {
  const links: SimLink[] = []
  const edges = viewModel.value?.edges ?? []
  for (const edge of edges) {
    links.push({ source: edge.source, target: edge.target, rest: 270 })
  }
  for (const sourceNode of viewModel.value?.sourceNodes ?? []) {
    const targets = sourceNode.coveredEntityIds?.length
      ? sourceNode.coveredEntityIds
      : sourceNode.targetEntityId ? [sourceNode.targetEntityId] : []
    for (const targetId of targets) {
      links.push({ source: sourceNode.id, target: targetId, rest: 285 })
    }
  }
  simLinks.value = links
}

function resetPositions() {
  const nodes = viewModel.value?.nodes ?? []
  const sourceNodes = viewModel.value?.sourceNodes ?? []
  const positions: Record<string, { x: number; y: number; vx: number; vy: number }> = {}
  nodes.forEach((node, index) => {
    const angle = index * 2.399 + 0.25
    const ring = Math.floor(index / 6)
    const rx = 320 + ring * 120
    const ry = 120 + ring * 60
    positions[node.id] = {
      x: Math.round(690 + Math.cos(angle) * rx),
      y: Math.round(230 + Math.sin(angle) * ry),
      vx: 0,
      vy: 0
    }
  })
  const sourceTotal = sourceNodes.length
  sourceNodes.forEach((node, index) => {
    positions[node.id] = {
      x: Math.round(690 + (index - (sourceTotal - 1) / 2) * 150),
      y: 650,
      vx: 0,
      vy: 0
    }
  })
  nodePositions.value = positions
}

function kickSim(alpha: number) {
  if (alpha > simAlpha.value) simAlpha.value = alpha
  if (rafId) return
  rafId = window.requestAnimationFrame(stepSim)
}

function stepSim() {
  const positions = nodePositions.value
  const ids = Object.keys(positions)
  const links = simLinks.value
  const width = 1380
  const targetEntityY = 255
  const targetSourceY = 650
  const alpha = simAlpha.value

  if (alpha < 0.001) {
    simAlpha.value = 0
    rafId = 0
    return
  }

  for (const link of links) {
    const s = positions[link.source]
    const t = positions[link.target]
    if (!s || !t) continue
    const dx = t.x - s.x
    const dy = t.y - s.y
    const dist = Math.sqrt(dx * dx + dy * dy) || 0.001
    const diff = (dist - link.rest) * 0.008 * alpha
    const ox = (dx / dist) * diff
    const oy = (dy / dist) * diff
    if (draggedNodeId.value !== link.source) {
      s.vx += ox
      s.vy += oy
    }
    if (draggedNodeId.value !== link.target) {
      t.vx -= ox
      t.vy -= oy
    }
  }

  for (let i = 0; i < ids.length; i += 1) {
    const idA = ids[i]
    if (!idA) continue
    const p = positions[idA]
    if (!p || idA === draggedNodeId.value) continue
    for (let j = i + 1; j < ids.length; j += 1) {
      const idB = ids[j]
      if (!idB) continue
      const q = positions[idB]
      if (!q) continue
      const dx = q.x - p.x
      const dy = q.y - p.y
      const d2 = dx * dx + dy * dy
      if (d2 > 140000) continue
      const dist = Math.sqrt(d2) || 0.001
      const force = (2600 * alpha) / d2
      const fx = (dx / dist) * force
      const fy = (dy / dist) * force
      p.vx -= fx
      p.vy -= fy
      q.vx += fx
      q.vy += fy
    }
  }

  for (const id of ids) {
    const p = positions[id]
    if (!p || id === draggedNodeId.value) continue
    const isSource = (viewModel.value?.sourceNodes ?? []).some((n) => n.id === id)
    const targetY = isSource ? targetSourceY : targetEntityY
    p.vx += (width / 2 - p.x) * 0.001 * alpha + (targetY - p.y) * 0.0009 * alpha
    p.vx *= 0.86
    p.vy *= 0.86
    p.x += p.vx
    p.y += p.vy
    if (isSource) {
      p.y = Math.max(615, Math.min(672, p.y))
      p.x = Math.max(80, Math.min(1300, p.x))
    } else {
      p.y = Math.max(60, Math.min(580, p.y))
      p.x = Math.max(80, Math.min(1300, p.x))
    }
  }

  simAlpha.value *= 0.965
  nodePositions.value = { ...positions }
  rafId = window.requestAnimationFrame(stepSim)
}
const {
  loading,
  errorMessage,
  backendState,
  backendMessage,
  searchKeyword,
  onlyGaps,
  viewModel,
  filteredNodes,
  hasNoResults,
  loadHome,
  getHealthCopy
} = useBusinessTwinHome()

const subtitle = computed(() => {
  if (props.variant === 'map') return t('cognitive.businessTwin.mapSubtitle')
  return t('cognitive.businessTwin.subtitle')
})

const scenarios = computed<BusinessTwinScenarioOption[]>(() => viewModel.value?.scenarios ?? [{ id: 'all', label: t('cognitive.businessTwin.scenarioAll'), entityTypes: [] }])

const activeScenario = computed(() => scenarios.value.find((scenario) => scenario.id === selectedScenario.value) ?? scenarios.value[0])

const activeScenarioEntityIds = computed(() => new Set(activeScenario.value?.entityTypes ?? []))
const selectedEntityType = computed(() => selectedGraphNodeId.value)

const displayNodes = computed<DisplayNode[]>(() => {
  return filteredNodes.value.map((node) => {
    const position = nodePositions.value[node.id] ?? { x: node.x * 13.8, y: node.y * 7, vx: 0, vy: 0 }
    const scenarioMatched = selectedScenario.value === 'all' || activeScenarioEntityIds.value.has(node.id)
    return {
      ...node,
      x: position.x,
      y: position.y,
      muted: !scenarioMatched
    }
  })
})

const displayNodeMap = computed(() => new Map(displayNodes.value.map((node) => [node.id, node])))

const displayEdges = computed(() => {
  return (viewModel.value?.edges ?? [])
    .filter((edge) => displayNodeMap.value.has(edge.source) && displayNodeMap.value.has(edge.target))
    .map((edge) => {
      const source = displayNodeMap.value.get(edge.source)
      const target = displayNodeMap.value.get(edge.target)
      if (!source || !target) return edge
      const start = trimEndpoint(target, { x: source.x, y: source.y }, ONTOLOGY_NODE_RADIUS_PX)
      const end = trimEndpoint(source, { x: target.x, y: target.y }, ONTOLOGY_NODE_RADIUS_PX)
      const controlYOffset = Math.abs(end.x - start.x) > 220 ? -70 : 70
      return {
        ...edge,
        path: `M${start.x} ${start.y} C${(start.x + end.x) / 2} ${start.y + controlYOffset}, ${(start.x + end.x) / 2} ${end.y + controlYOffset}, ${end.x} ${end.y}`,
        labelX: (start.x + end.x) / 2,
        labelY: (start.y + end.y) / 2 + controlYOffset / 2
      }
    })
})

const displaySourceNodes = computed<DisplaySourceNode[]>(() => {
  return (viewModel.value?.sourceNodes ?? []).map((sourceNode) => {
    const position = nodePositions.value[sourceNode.id] ?? { x: sourceNode.x * 13.8, y: 595, vx: 0, vy: 0 }
    const coveredIds = sourceNode.coveredEntityIds ?? (sourceNode.targetEntityId ? [sourceNode.targetEntityId] : [])
    const targetVisible = selectedScenario.value === 'all' || coveredIds.some((id) => activeScenarioEntityIds.value.has(id))
    return {
      ...sourceNode,
      x: position.x,
      y: position.y,
      muted: !targetVisible && coveredIds.length > 0
    }
  })
})

const feedLines = computed(() => {
  const lines: Array<{ id: string; sourceId: string; targetId: string; health: string; path: string; selected: boolean }> = []
  for (const sourceNode of displaySourceNodes.value) {
    const targets = sourceNode.coveredEntityIds?.length
      ? sourceNode.coveredEntityIds
      : sourceNode.targetEntityId ? [sourceNode.targetEntityId] : []

    for (const targetId of targets) {
      const target = displayNodeMap.value.get(targetId)
      if (!target) continue
      const start = trimEndpoint({ x: target.x, y: target.y }, { x: sourceNode.x, y: sourceNode.y }, SOURCE_NODE_RADIUS_PX)
      const end = trimEndpoint({ x: sourceNode.x, y: sourceNode.y }, { x: target.x, y: target.y }, ONTOLOGY_NODE_RADIUS_PX)
      lines.push({
        id: `${sourceNode.id}->${targetId}`,
        sourceId: sourceNode.id,
        targetId,
        health: sourceNode.health,
        selected: selectedEntityType.value === targetId,
        path: `M${start.x} ${start.y} C${start.x} ${start.y - 90}, ${end.x} ${end.y + 120}, ${end.x} ${end.y}`
      })
    }
  }
  return lines
})

const displayLinesWithEnds = feedLines

watch(
  scenarios,
  (options) => {
    if (!options.some((scenario) => scenario.id === selectedScenario.value)) {
      selectedScenario.value = options[0]?.id ?? 'all'
    }
  },
  { immediate: true }
)

watch(
  () => viewModel.value?.nodes,
  (nodes) => {
    if (!nodes) return
    buildSimLinks()
    resetPositions()
    kickSim(0.7)
  },
  { immediate: true }
)

function getNodePosition(x: number, y: number) {
  return {
    left: `${(x / 1380) * 100}%`,
    top: `${(y / 700) * 100}%`
  }
}

useResizeObserver(graphBoardRef, (entries) => {
  const rect = entries[0]?.contentRect
  if (!rect) return
  boardSize.value = { width: rect.width || 1380, height: rect.height || 700 }
})

const ONTOLOGY_NODE_RADIUS_PX = 23
const SOURCE_NODE_RADIUS_PX = 22

function trimEndpoint(from: { x: number; y: number }, to: { x: number; y: number }, radiusPx: number) {
  const dx = to.x - from.x
  const dy = to.y - from.y
  const dist = Math.sqrt(dx * dx + dy * dy) || 0.001
  const ux = dx / dist
  const uy = dy / dist
  const scaleX = 1380 / boardSize.value.width
  const scaleY = 700 / boardSize.value.height
  const offsetX = (ux * radiusPx) / scaleX
  const offsetY = (uy * radiusPx) / scaleY
  return { x: to.x - offsetX, y: to.y - offsetY }
}

function formatInstanceCount(count: number) {
  if (count === 0) return t('cognitive.businessTwin.zeroInstance')
  return `${count}`
}

function startDrag(event: PointerEvent, nodeId: string) {
  if (!graphBoardRef.value) return
  draggedNodeId.value = nodeId
  draggedDistance.value = 0
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
  event.preventDefault()
}

useEventListener(window, 'pointermove', (event: PointerEvent) => {
  if (!draggedNodeId.value || !graphBoardRef.value) return
  const rect = graphBoardRef.value.getBoundingClientRect()
  const nextX = ((event.clientX - rect.left) / rect.width) * 1380
  const nextY = ((event.clientY - rect.top) / rect.height) * 700
  const isSource = (viewModel.value?.sourceNodes ?? []).some((n) => n.id === draggedNodeId.value)
  const x = Math.min(1340, Math.max(40, nextX))
  const y = isSource
    ? Math.min(672, Math.max(615, nextY))
    : Math.min(580, Math.max(60, nextY))
  const previous = nodePositions.value[draggedNodeId.value]
  if (previous) {
    draggedDistance.value += Math.abs(previous.x - x) + Math.abs(previous.y - y)
  }
  nodePositions.value = {
    ...nodePositions.value,
    [draggedNodeId.value]: { x, y, vx: 0, vy: 0 }
  }
  kickSim(0.5)
})

useEventListener(window, 'pointerup', () => {
  window.setTimeout(() => {
    draggedNodeId.value = ''
    draggedDistance.value = 0
  }, 0)
})

function handleGraphNodeClick(node: BusinessTwinNode) {
  if (draggedDistance.value > 1) return
  selectedGraphNodeId.value = selectedGraphNodeId.value === node.id ? '' : node.id
}

const selectedNodeDetail = computed(() => {
  const id = selectedGraphNodeId.value
  if (!id) return null
  const node = displayNodes.value.find((n) => n.id === id)
  if (!node) return null
  return {
    id: node.id,
    label: node.label,
    health: node.health,
    instanceCount: node.instanceCount,
    propertyCount: node.propertyCount,
    relationCount: node.relationCount
  }
})

function openSelectedNodeWorkbench() {
  const id = selectedGraphNodeId.value
  if (!id) return
  router.push({ name: 'CognitiveEntityWorkbench', params: { entityType: id } })
}

function clearSelectedNode() {
  selectedGraphNodeId.value = ''
}

function handleSourceClick(sourceNode: SourceNode) {
  if (sourceNode.kind === SourceKindEnum.File && sourceNode.fileAssetId && sourceNode.targetEntityId) {
    router.push({
      name: 'CognitiveFileAssetProcessing',
      params: {
        entityType: sourceNode.targetEntityId,
        assetId: sourceNode.fileAssetId
      }
    })
  }
}

const hoveredNeighbors = computed(() => {
  const id = hoveredNodeId.value
  if (!id) return new Set<string>()
  const set = new Set<string>([id])
  for (const link of simLinks.value) {
    if (link.source === id) set.add(link.target)
    else if (link.target === id) set.add(link.source)
  }
  return set
})

const hoveredNodeInfo = computed(() => {
  const id = hoveredNodeId.value
  if (!id) return null
  const node = displayNodes.value.find((n) => n.id === id)
  if (node) {
    return {
      x: node.x,
      y: node.y,
      label: node.label,
      detail: `${getHealthCopy(node.health)} · ${formatInstanceCount(node.instanceCount)}`
    }
  }
  const source = displaySourceNodes.value.find((n) => n.id === id)
  if (source) {
    return { x: source.x, y: source.y, label: source.label, detail: source.meta }
  }
  return null
})

function setHover(nodeId: string) {
  hoveredNodeId.value = nodeId
}

function clearHover() {
  hoveredNodeId.value = ''
}

function isNodeDim(nodeId: string) {
  if (!hoveredNodeId.value) return false
  return !hoveredNeighbors.value.has(nodeId)
}

function isEdgeDim(sourceId: string, targetId: string) {
  if (!hoveredNodeId.value) return false
  return !(hoveredNeighbors.value.has(sourceId) && hoveredNeighbors.value.has(targetId))
}

function isEdgeLit(sourceId: string, targetId: string) {
  if (!hoveredNodeId.value) return false
  return hoveredNeighbors.value.has(sourceId) && hoveredNeighbors.value.has(targetId)
}

onBeforeUnmount(() => {
  if (rafId) window.cancelAnimationFrame(rafId)
})

void loadHome()
</script>

<style lang="scss" scoped>
.business-twin-layered-graph {
  --twin-ink: var(--warm-grey-10);
  --twin-muted: var(--warm-grey-7);
  --twin-scene: var(--deepblue-8);
  --twin-ontology: var(--teal-9);
  --twin-source: var(--orange-8);
  --twin-good: var(--color-success);
  --twin-gap: var(--color-warning);
  --twin-missing: var(--color-text-quaternary);
  --twin-danger: var(--color-danger);

  color: var(--twin-ink);
}

.home-header {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--spacing-10) var(--spacing-16);
  padding: var(--spacing-10) var(--spacing-20);
  border-bottom: 1px solid color-mix(in srgb, var(--twin-ink), transparent 88%);
  background: color-mix(in srgb, var(--color-bg-container), transparent 72%);
}

.hero-copy {
  display: flex;
  align-items: baseline;
  gap: var(--spacing-10);
  min-width: 0;
}

.eyebrow {
  display: none;
}

h1 {
  margin: 0;
  color: var(--twin-ontology);
  font-family: Georgia, 'Times New Roman', serif;
  font-size: var(--font-size-16);
  font-weight: var(--font-weight-bold);
  line-height: 1.2;
  letter-spacing: -0.02em;
  white-space: nowrap;

  em {
    color: var(--twin-gap);
    font-weight: var(--font-weight-regular);
  }
}

.subtitle {
  display: none;
}

.toolbar {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-8);
  margin-left: auto;
  min-width: 0;

  :deep(.n-input) {
    width: 200px;
  }
}

.summary {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-8);
}

.metric {
  @apply f-row;
  align-items: baseline;
  gap: var(--spacing-4);
  border: 1px solid color-mix(in srgb, var(--twin-ink), transparent 88%);
  border-radius: var(--radius-full);
  padding: var(--spacing-2) var(--spacing-10);
  background: color-mix(in srgb, var(--color-bg-container), transparent 52%);

  b {
    font-size: var(--font-size-12);
    line-height: 1;
    font-weight: var(--font-weight-bold);
  }

  span {
    color: var(--twin-muted);
    font-size: var(--font-size-10);
    white-space: nowrap;
  }
}

.metric-good b {
  color: var(--twin-good);
}

.metric-gap b {
  color: var(--twin-gap);
}

.metric-missing b {
  color: var(--twin-missing);
}

.page-body {
  padding: var(--spacing-22) var(--spacing-28) var(--spacing-30);
}

.scenario-layer {
  border: 1px solid color-mix(in srgb, var(--twin-scene), transparent 84%);
  border-radius: var(--radius-md);
  padding: var(--spacing-8) var(--spacing-12);
  background: color-mix(in srgb, var(--color-bg-container), transparent 58%);
  box-shadow: var(--shadow-sm);
}

.layer-title {
  @apply f-row-between;
  align-items: baseline;
  gap: var(--spacing-12);
  margin-bottom: var(--spacing-6);

  strong {
    color: var(--twin-scene);
    font-family: Georgia, 'Times New Roman', serif;
    font-size: var(--font-size-14);
    letter-spacing: -0.02em;
  }

  span {
    color: var(--twin-muted);
    font-size: var(--font-size-10);
    font-weight: var(--font-weight-bold);
    letter-spacing: 0.12em;
    text-transform: uppercase;
  }
}

.scenario-chips {
  @apply f-row;
  gap: var(--spacing-8);
}

.graph-board {
  position: relative;
  min-height: 700px;
  margin-top: var(--spacing-16);
  border: 1px solid color-mix(in srgb, var(--twin-ink), transparent 88%);
  border-radius: var(--radius-2xl);
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--twin-ontology), transparent 94%) 0 87%, color-mix(in srgb, var(--twin-source), transparent 94%) 87% 100%),
    color-mix(in srgb, var(--color-bg-container), transparent 74%);
  box-shadow: inset 0 1px 0 var(--white-60), var(--shadow-xl);
  overflow: hidden;

  &::before {
    content: '';
    position: absolute;
    inset: 0;
    pointer-events: none;
    background-image:
      linear-gradient(color-mix(in srgb, var(--twin-ontology), transparent 94%) 1px, transparent 1px),
      linear-gradient(90deg, color-mix(in srgb, var(--twin-ontology), transparent 94%) 1px, transparent 1px);
    background-size: 34px 34px;
  }
}

.graph-loading {
  position: absolute;
  inset: 0;
  @apply f-center;
}

.graph-title,
.source-title {
  position: absolute;
  left: var(--spacing-16);
  z-index: 4;
  display: flex;
  align-items: baseline;
  gap: var(--spacing-8);

  strong {
    font-family: Georgia, 'Times New Roman', serif;
    font-size: var(--font-size-14);
    letter-spacing: -0.02em;
  }

  span {
    color: var(--twin-muted);
    font-size: var(--font-size-10);
    font-weight: var(--font-weight-bold);
    letter-spacing: 0.12em;
    text-transform: uppercase;
  }
}

.graph-title {
  top: var(--spacing-12);

  strong {
    color: var(--twin-ontology);
  }
}

.source-title {
  bottom: 68px;

  strong {
    color: var(--twin-source);
  }
}

.source-divider {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 92px;
  z-index: 1;
  border-top: 1px solid color-mix(in srgb, var(--twin-source), transparent 82%);
}

.gap-note {
  position: absolute;
  top: 112px;
  right: var(--spacing-28);
  z-index: 7;
  max-width: 360px;
  border: 1px dashed color-mix(in srgb, var(--twin-gap), transparent 56%);
  border-radius: var(--radius-xl);
  padding: var(--spacing-12) var(--spacing-14);
  background: color-mix(in srgb, var(--color-bg-container), transparent 45%);
  color: var(--twin-muted);
  font-size: var(--font-size-12);
  line-height: var(--line-height-12);
}

.graph-svg {
  position: absolute;
  inset: 0;
  z-index: 2;
  width: 100%;
  height: 100%;
}

.edge-label {
  fill: var(--twin-muted);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
}

.arrow-graph,
.edge-graph {
  fill: none;
  stroke: color-mix(in srgb, var(--twin-ontology), transparent 38%);
}

.arrow-source,
.edge-source {
  fill: none;
  stroke: color-mix(in srgb, var(--twin-source), transparent 48%);
}

.edge-graph,
.edge-source {
  stroke-width: 1.1;
}

.edge-graph {
  marker-end: url('#arrow-graph');
}

.edge-source {
  marker-end: url('#arrow-source');
}

.edge-degraded,
.edge-missing,
.edge-structure_defined {
  stroke-dasharray: 9 7;
}

.edge-source.selected {
  stroke: var(--twin-source);
  stroke-dasharray: none;
  stroke-width: 4;
  stroke-opacity: 1;
}

.edge-graph.dim,
.edge-source.dim {
  stroke-opacity: 0.06;
}

.edge-label.dim {
  fill-opacity: 0.06;
}

.edge-graph.lit {
  stroke: var(--twin-ontology);
  stroke-opacity: 1;
  stroke-width: 3.4;
}

.edge-source.lit {
  stroke: var(--twin-source);
  stroke-opacity: 1;
  stroke-width: 3.4;
}

.node {
  position: absolute;
  z-index: 5;
  display: grid;
  place-items: center;
  text-align: center;
  color: var(--twin-ink);
  transform: translate(-50%, -50%);
  transition: opacity var(--duration-normal) var(--ease-out), filter var(--duration-normal) var(--ease-out), box-shadow var(--duration-normal) var(--ease-out), transform var(--duration-fast) cubic-bezier(0.34, 1.56, 0.64, 1);

  &.muted {
    opacity: 0.28;
    filter: grayscale(0.5);
  }

  &.dim {
    opacity: 0.1;
  }

  &.pop {
    transform: translate(-50%, -50%) scale(1.28);
    z-index: 8;
  }
}

.bt-pop {
  position: absolute;
  z-index: 9;
  transform: translate(-50%, calc(-50% - 56px));
  display: grid;
  gap: var(--spacing-2);
  min-width: 120px;
  border: 1px solid color-mix(in srgb, var(--twin-ink), transparent 78%);
  border-radius: var(--radius-lg);
  padding: var(--spacing-6) var(--spacing-10);
  background: color-mix(in srgb, var(--color-bg-container), transparent 12%);
  box-shadow: var(--shadow-lg);
  pointer-events: none;
  animation: btpop var(--duration-fast) var(--ease-out);

  b {
    font-size: var(--font-size-14);
    font-weight: var(--font-weight-bold);
  }

  small {
    color: var(--twin-muted);
    font-size: var(--font-size-11);
  }
}

@keyframes btpop {
  from {
    opacity: 0;
    transform: translate(-50%, calc(-50% - 48px));
  }

  to {
    opacity: 1;
    transform: translate(-50%, calc(-50% - 56px));
  }
}

.ontology-node {
  width: 46px;
  height: 46px;
  border: 2px solid var(--node-state);
  border-radius: var(--radius-full);
  background:
    radial-gradient(circle at 35% 22%, var(--white-80), transparent 34%),
    var(--warm-grey-1);
  box-shadow: var(--shadow-sm), 0 0 0 var(--spacing-4) color-mix(in srgb, var(--node-state), transparent 86%);
  cursor: grab;
  user-select: none;

  &:hover {
    box-shadow: var(--shadow-md), 0 0 0 var(--spacing-4) color-mix(in srgb, var(--node-state), transparent 78%);
  }

  &:active {
    cursor: grabbing;
  }

  .label,
  .code,
  .meta {
    display: block;
  }

  .label {
    font-size: var(--font-size-10);
    font-weight: var(--font-weight-bold);
    line-height: var(--line-height-10);
  }

  .code {
    color: var(--twin-muted);
    font-size: var(--font-size-10);
  }

  .meta {
    color: var(--node-state);
    font-size: var(--font-size-10);
    font-weight: var(--font-weight-bold);
  }
}

.source-node {
  min-width: 96px;
  min-height: var(--spacing-34);
  border: 1px solid color-mix(in srgb, var(--node-state), transparent 50%);
  border-radius: var(--radius-full);
  padding: var(--spacing-6) var(--spacing-12);
  background: color-mix(in srgb, var(--warm-grey-1), transparent 16%);
  box-shadow: var(--shadow-sm);
  cursor: pointer;

  .label,
  .meta {
    display: block;
  }

  .label {
    font-size: var(--font-size-12);
    font-weight: var(--font-weight-bold);
    line-height: var(--line-height-12);
  }

  .meta {
    margin-top: var(--spacing-4);
    color: var(--twin-muted);
    font-size: var(--font-size-10);
  }
}

.node-healthy {
  --node-state: var(--twin-good);
}

.node-degraded {
  --node-state: var(--twin-gap);
}

.node-missing {
  --node-state: var(--twin-missing);
}

.node-structure_defined {
  --node-state: var(--twin-muted);
}

.bt-detail-card {
  position: absolute;
  right: var(--spacing-16);
  bottom: 100px;
  z-index: 6;
  width: 220px;
  display: flex;
  flex-direction: column;
  gap: var(--spacing-10);
  padding: var(--spacing-12) var(--spacing-14);
  border: 1px solid color-mix(in srgb, var(--twin-ink), transparent 82%);
  border-radius: var(--radius-lg);
  background: color-mix(in srgb, var(--color-bg-base), transparent 8%);
  box-shadow: var(--shadow-lg);
  backdrop-filter: blur(6px);
}

.bt-detail-head {
  @apply f-row-between;
  align-items: center;
  gap: var(--spacing-8);

  b {
    color: var(--twin-ink);
    font-size: var(--font-size-14);
    font-weight: var(--font-weight-semibold);
  }
}

.bt-detail-close {
  flex: 0 0 auto;
  width: var(--spacing-20);
  height: var(--spacing-20);
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--twin-muted);
  font-size: var(--font-size-16);
  line-height: 1;
  cursor: pointer;

  &:hover {
    background: color-mix(in srgb, var(--twin-ink), transparent 90%);
    color: var(--twin-ink);
  }
}

.bt-detail-stats {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--spacing-6) var(--spacing-10);
  margin: 0;

  dt {
    color: var(--twin-muted);
    font-size: var(--font-size-10);
    line-height: var(--line-height-12);
  }

  dd {
    margin: 0;
    color: var(--twin-ink);
    font-size: var(--font-size-12);
    font-weight: var(--font-weight-semibold);
  }

  .node-healthy {
    color: var(--twin-good);
  }

  .node-degraded {
    color: var(--twin-gap);
  }

  .node-missing {
    color: var(--twin-missing);
  }

  .node-structure_defined {
    color: var(--twin-muted);
  }
}

@media (max-width: 1100px) {
  .toolbar {
    margin-left: 0;
    width: 100%;

    :deep(.n-input) {
      width: 100%;
    }
  }

  .page-body {
    overflow-x: auto;
  }

  .graph-board {
    min-width: 1080px;
  }
}
</style>
