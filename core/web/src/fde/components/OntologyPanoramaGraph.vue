<template>
  <div class="panorama-shell">
    <!-- Main Interactive SVG Panorama Canvas -->
    <div ref="canvasWrap" class="panorama-canvas" @dblclick.self="resetCamera">
      <!-- Subtle Left Architectural Layer Watermarks -->
      <div class="tier-guides" aria-hidden="true">
        <span v-if="layers.interface && interfaceNodes.length" class="tier-tag" style="top: 2.5%">多态接口</span>
        <span class="tier-tag" style="top: 19%">实体与属性</span>
        <span v-if="layers.logic && logicNodes.length" class="tier-tag" style="top: 54.5%">规则与函数</span>
        <span v-if="(layers.action && actionNodes.length) || (layers.journey && orchestrationNodes.length)" class="tier-tag" style="top: 76.5%">行动与旅程</span>
      </div>

      <svg
        ref="svgEl"
        class="panorama-svg"
        viewBox="0 0 1320 790"
        preserveAspectRatio="xMidYMid meet"
        role="group"
        aria-label="企业本体全景架构关系图"
        @wheel.prevent="onWheel"
        @pointerdown="onCanvasPointerDown"
      >
        <defs>
          <marker id="om-arr-rel" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto-start-reverse">
            <path d="M0,1 L7,4 L0,7 Z" fill="#64748b" />
          </marker>
          <marker id="om-arr-rel-hi" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M0,1 L7,4 L0,7 Z" fill="#2563eb" />
          </marker>
          <marker id="om-arr-iface" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto-start-reverse">
            <path d="M0,1 L7,4 L0,7 Z" fill="#8b5cf6" />
          </marker>
          <marker id="om-arr-logic" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto-start-reverse">
            <path d="M0,1 L7,4 L0,7 Z" fill="#d97706" />
          </marker>
          <marker id="om-arr-action" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto-start-reverse">
            <path d="M0,1 L7,4 L0,7 Z" fill="#059669" />
          </marker>
          <marker id="om-arr-journey" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto-start-reverse">
            <path d="M0,1 L7,4 L0,7 Z" fill="#db2777" />
          </marker>
        </defs>

        <g :transform="cameraTransform">
          <!-- 1. Cross-Layer & Link-Type Edges -->
          <g class="edges-layer">
            <g
              v-for="edge in renderedEdges"
              :key="edge.id"
              class="p-edge"
              :class="[
                `kind-${edge.kind}`,
                {
                  active: isEdgeActive(edge),
                  dim: hasSpotlight && !isEdgeActive(edge),
                  selected: selectedEdgeId === edge.id,
                },
              ]"
              @click.stop="selectEdge(edge)"
              @mouseenter="hoverEdgeId = edge.id"
              @mouseleave="hoverEdgeId = ''"
            >
              <path class="edge-hit" :d="edge.path" />
              <path
                class="edge-line"
                :d="edge.path"
                :marker-end="edgeMarker(edge)"
              />
              <g v-if="edge.showLabel || isEdgeActive(edge)" :transform="`translate(${edge.lx}, ${edge.ly})`">
                <rect
                  class="edge-pill-bg"
                  :x="-edge.labelWidth / 2"
                  y="-9"
                  :width="edge.labelWidth"
                  height="17"
                  rx="4"
                />
                <text class="edge-pill-text" x="0" y="3" text-anchor="middle">{{ edge.shortLabel }}</text>
              </g>
            </g>
          </g>

          <!-- 2. All Ontology Nodes -->
          <g class="nodes-layer">
            <g
              v-for="node in visibleNodes"
              :key="node.id"
              class="p-node"
              :class="[
                `node-${node.kind}`,
                {
                  selected: selectedNodeId === node.id,
                  matched: searchMatchedIds.has(node.id),
                  dim: hasSpotlight && !isNodeActive(node.id),
                },
              ]"
              :data-panorama-node="node.id"
              :transform="`translate(${node.x - node.w / 2}, ${node.y - node.h / 2})`"
              tabindex="0"
              role="button"
              :aria-label="`${node.kindLabel} ${node.label}`"
              @pointerdown.stop="onNodePointerDown($event, node)"
              @click.stop="selectNode(node)"
              @dblclick.stop="navigateToNode(node)"
              @keydown.enter.prevent="selectNode(node)"
              @mouseenter="hoverNodeId = node.id"
              @mouseleave="hoverNodeId = ''"
            >
              <!-- Outer Card Surface -->
              <rect
                class="node-card-bg"
                x="0"
                y="0"
                :width="node.w"
                :height="node.h"
                :rx="node.kind === 'entity' ? 8 : 7"
                :style="{ '--node-accent': node.color }"
              />

              <!-- ENTITY NODE (With optional embedded Properties list) -->
              <template v-if="node.kind === 'entity'">
                <rect class="entity-top-band" x="1" y="1" :width="node.w - 2" height="44" rx="7" :style="{ '--node-accent': node.color }" />
                <rect class="entity-dot" x="10" y="12" width="20" height="20" rx="5" :fill="node.color" />
                <text class="entity-dot-char" x="20" y="25.5" text-anchor="middle">{{ node.glyph }}</text>

                <text class="node-title" x="37" y="21">{{ truncate(node.label, 10) }}</text>
                <text class="node-code" x="37" y="35">{{ truncate(node.rawKey, 18) }}</text>

                <rect class="count-pill" :x="node.w - 44" y="13" width="35" height="17" rx="4" />
                <text class="count-pill-txt" :x="node.w - 26.5" y="24.5" text-anchor="middle">{{ node.propCount }}属性</text>

                <!-- Embedded Core Properties when layers.property is ON -->
                <template v-if="layers.property && node.previewProps.length">
                  <line class="prop-sep" x1="0" y1="45" :x2="node.w" y2="45" />
                  <g
                    v-for="(prop, pIdx) in node.previewProps"
                    :key="prop.key"
                    :transform="`translate(10, ${59 + pIdx * 18})`"
                  >
                    <rect
                      v-if="prop.matched"
                      class="prop-match-bg"
                      x="-5"
                      y="-11"
                      :width="node.w - 10"
                      height="16"
                      rx="3"
                    />
                    <text class="prop-tag" :class="{ pk: prop.isPk }" x="0" y="0">{{ prop.isPk ? 'PK' : '·' }}</text>
                    <text class="prop-name" x="17" y="0">{{ truncate(prop.label || prop.key, 9) }}</text>
                    <text class="prop-type" :x="node.w - 20" y="0" text-anchor="end">{{ truncate(prop.type, 11) }}</text>
                  </g>
                  <text
                    v-if="node.hiddenPropCount > 0"
                    class="prop-more"
                    x="10"
                    :y="61 + node.previewProps.length * 18"
                  >
                    + 其余 {{ node.hiddenPropCount }} 项属性
                  </text>
                </template>
              </template>

              <!-- INTERFACE NODE -->
              <template v-else-if="node.kind === 'interface'">
                <rect class="kind-pill iface" x="10" y="10" width="38" height="17" rx="4" />
                <text class="kind-pill-txt iface" x="29" y="21.5" text-anchor="middle">◇ 接口</text>
                <text class="node-title" x="54" y="22">{{ truncate(node.label, 11) }}</text>
                <text class="node-code" x="10" y="37">{{ truncate(node.rawKey, 25) }}</text>

                <template v-if="layers.property && node.previewProps.length">
                  <line class="prop-sep" x1="8" y1="45" :x2="node.w - 8" y2="45" />
                  <text class="iface-props-line" x="10" y="61">
                    共享: {{ truncate(node.previewProps.map(p => p.key).join(', '), 27) }}
                  </text>
                </template>
              </template>

              <!-- COMPACT CAPABILITY NODES (Rule / Function / AIP Logic / Action / Skill / Journey) -->
              <template v-else>
                <rect class="kind-pill" :class="node.badgeClass" x="9" y="9" :width="node.badgeWidth" height="17" rx="4" />
                <text class="kind-pill-txt" :class="node.badgeClass" :x="9 + node.badgeWidth / 2" y="20.5" text-anchor="middle">
                  {{ node.kindLabel }}
                </text>
                <text class="node-title" :x="15 + node.badgeWidth" y="21.5">{{ truncate(node.label, node.maxTitleChars) }}</text>
                <text class="node-code" x="10" y="38">{{ truncate(node.subline, 27) }}</text>
              </template>
            </g>
          </g>
        </g>
      </svg>

      <!-- Bottom-Left Floating Camera Controls & Legend -->
      <div class="canvas-hud-left">
        <div class="zoom-bar" role="group" aria-label="画布缩放控制">
          <button type="button" title="放大" aria-label="放大" @click="zoomBy(1.16)">＋</button>
          <button type="button" title="缩小" aria-label="缩小" @click="zoomBy(1 / 1.16)">−</button>
          <button type="button" title="自适应复位" aria-label="自适应复位" @click="resetView">复位</button>
        </div>
        <span class="hud-hint">悬停聚焦上下游血缘 · 单击查看明细 · 双击直达定义 · 拖拽节点调整布局</span>
      </div>
    </div>

    <!-- Slide-In Right Inspector Drawer (Only takes width when an item is clicked) -->
    <aside v-if="selectedNode || selectedEdge" class="panorama-inspector" aria-label="选中本体资产详情">
      <template v-if="selectedNode">
        <header class="insp-head">
          <div class="insp-title-block">
            <span class="insp-kind-tag" :style="{ '--tag-c': selectedNode.color }">{{ selectedNode.kindLabel }}</span>
            <h2>{{ selectedNode.label }}</h2>
            <code>{{ selectedNode.rawKey }}</code>
          </div>
          <button type="button" class="insp-close" aria-label="关闭详情" @click="clearSelection">×</button>
        </header>

        <div class="insp-body">
          <p v-if="selectedNode.description" class="insp-desc">{{ selectedNode.description }}</p>

          <div v-if="selectedNode.facts.length" class="insp-facts">
            <div v-for="f in selectedNode.facts" :key="f.label" class="insp-fact">
              <span>{{ f.label }}</span>
              <b>{{ f.value }}</b>
            </div>
          </div>

          <div v-if="selectedNode.allProps.length" class="insp-section">
            <div class="insp-sec-head">
              <strong>{{ selectedNode.kind === 'interface' ? '共享属性契约' : '全部属性定义' }}</strong>
              <span>{{ selectedNode.allProps.length }} 项</span>
            </div>
            <div class="insp-prop-list">
              <div v-for="p in selectedNode.allProps" :key="p.key" class="insp-prop-row">
                <div class="ip-left">
                  <span v-if="p.isPk" class="mini-pk">PK</span>
                  <span v-else-if="p.required" class="mini-req">必填</span>
                  <strong>{{ p.label || p.key }}</strong>
                  <code v-if="p.label && p.label !== p.key">{{ p.key }}</code>
                </div>
                <code class="ip-type">{{ p.type }}</code>
              </div>
            </div>
          </div>

          <div v-if="selectedNode.detailBullets.length" class="insp-section">
            <div class="insp-sec-head">
              <strong>{{ selectedNode.bulletTitle }}</strong>
              <span>{{ selectedNode.detailBullets.length }} 项</span>
            </div>
            <div class="insp-bullet-list">
              <div v-for="(b, idx) in selectedNode.detailBullets" :key="idx" class="insp-bullet">
                <code>{{ b }}</code>
              </div>
            </div>
          </div>

          <div v-if="connectedNeighbors.length" class="insp-section">
            <div class="insp-sec-head">
              <strong>图谱关联上下游</strong>
              <span>{{ connectedNeighbors.length }} 处</span>
            </div>
            <div class="insp-neighbors">
              <button
                v-for="nb in connectedNeighbors"
                :key="nb.node.id + nb.relation"
                type="button"
                class="nb-row"
                @click="selectNode(nb.node)"
              >
                <span class="nb-dot" :style="{ background: nb.node.color }" />
                <span class="nb-name">{{ nb.node.label }}</span>
                <small>{{ nb.relation }}</small>
              </button>
            </div>
          </div>
        </div>

        <footer class="insp-foot">
          <button type="button" class="oma-btn primary full" @click="navigateToNode(selectedNode)">
            打开{{ selectedNode.kindLabel }}定义详情 →
          </button>
          <button
            v-if="selectedNode.kind === 'entity'"
            type="button"
            class="oma-btn full"
            @click="emit('browseInstances', selectedNode.rawKey)"
          >
            浏览对象实例数据 ↗
          </button>
        </footer>
      </template>

      <template v-else-if="selectedEdge">
        <header class="insp-head">
          <div class="insp-title-block">
            <span class="insp-kind-tag" style="--tag-c: #475569">{{ selectedEdge.kindTitle }}</span>
            <h2>{{ selectedEdge.fullLabel }}</h2>
            <code>{{ selectedEdge.rawKey }}</code>
          </div>
          <button type="button" class="insp-close" aria-label="关闭详情" @click="clearSelection">×</button>
        </header>

        <div class="insp-body">
          <div class="insp-facts">
            <div class="insp-fact">
              <span>起点资产</span>
              <b>{{ nodeLabelById(selectedEdge.source) }}</b>
            </div>
            <div class="insp-fact">
              <span>终点资产</span>
              <b>{{ nodeLabelById(selectedEdge.target) }}</b>
            </div>
            <div v-if="selectedEdge.cardinality" class="insp-fact">
              <span>数量关系</span>
              <b>{{ selectedEdge.cardinality }}</b>
            </div>
            <div v-if="selectedEdge.carrier" class="insp-fact">
              <span>映射承载</span>
              <b>{{ selectedEdge.carrier }}</b>
            </div>
          </div>
          <p v-if="selectedEdge.description" class="insp-desc">{{ selectedEdge.description }}</p>
        </div>

        <footer v-if="selectedEdge.kind === 'relation'" class="insp-foot">
          <button type="button" class="oma-btn primary full" @click="emit('openRelation', selectedEdge.rawKey)">
            打开关系类型定义 →
          </button>
        </footer>
      </template>
    </aside>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import type { OntologyDraft } from '../api/ontologyDesign.api'
import { knownObjectKinds, objectTone } from '../composables/objectTone'
import { cardinalityLabel } from '../composables/relationDesign'

export interface PanoramaLayers {
  property: boolean
  relation: boolean
  interface: boolean
  logic: boolean
  action: boolean
  journey: boolean
}

export interface PanoramaRuleItem {
  id: string
  name: string
  purpose?: string
  hostObject: string
  joinedRelations: string[]
  logicType: string
  expression: string
  activeVersion?: string
}

export interface PanoramaFunctionItem {
  id: string
  name: string
  version: string
  implKind: string
  mode: string
  status: string
  signature: string
  linkedEntities: string[]
}

export interface PanoramaSkillItem {
  id: string
  name: string
  version: string
  category: string
  status: string
  triggers: string[]
  pinnedFunctionId: string
  actionProposalId: string
  linkedEntities: string[]
}

interface PropRow {
  key: string
  label: string
  type: string
  isPk: boolean
  required: boolean
  matched: boolean
}

type NodeKind = 'entity' | 'interface' | 'rule' | 'function' | 'action' | 'skill' | 'journey'
type EdgeKind = 'relation' | 'interface' | 'logic' | 'action' | 'journey'

interface GraphNode {
  id: string
  rawKey: string
  version?: string
  kind: NodeKind
  kindLabel: string
  badgeClass: string
  badgeWidth: number
  maxTitleChars: number
  label: string
  subline: string
  description: string
  glyph: string
  color: string
  x: number
  y: number
  w: number
  h: number
  propCount: number
  previewProps: PropRow[]
  hiddenPropCount: number
  allProps: PropRow[]
  facts: Array<{ label: string; value: string }>
  bulletTitle: string
  detailBullets: string[]
  searchText: string
}

interface RawEdge {
  id: string
  rawKey: string
  kind: EdgeKind
  kindTitle: string
  source: string
  target: string
  shortLabel: string
  fullLabel: string
  cardinality?: string
  carrier?: string
  description?: string
  pairOffset: number
  pairTotal: number
  showLabel: boolean
}

interface RenderedEdge extends RawEdge {
  path: string
  lx: number
  ly: number
  labelWidth: number
}

const props = defineProps<{
  draft: OntologyDraft
  rules: PanoramaRuleItem[]
  functions: PanoramaFunctionItem[]
  skills: PanoramaSkillItem[]
  layers: PanoramaLayers
  searchQuery: string
}>()

const emit = defineEmits<{
  openEntity: [key: string]
  browseInstances: [key: string]
  openRelation: [key: string]
  openInterface: [key: string]
  openRule: [id: string]
  openFunction: [id: string, version: string, isAipLogic: boolean]
  openAction: [key: string]
  openSkill: [id: string, version: string]
  openJourney: [key: string]
}>()

const svgEl = ref<SVGSVGElement | null>(null)
const zoom = ref(1)
const pan = reactive({ x: 0, y: 0 })
const manualOffsets = reactive<Record<string, { dx: number; dy: number }>>({})

const selectedNodeId = ref('')
const selectedEdgeId = ref('')
const hoverNodeId = ref('')
const hoverEdgeId = ref('')
let suppressNextClick = false

const cameraTransform = computed(
  () => `translate(${660 + pan.x}, ${395 + pan.y}) scale(${zoom.value}) translate(-660, -395)`,
)

function zoomBy(factor: number) {
  zoom.value = Math.max(0.48, Math.min(2.3, Number((zoom.value * factor).toFixed(3))))
}

function resetCamera() {
  zoom.value = 1
  pan.x = 0
  pan.y = 0
}

function resetView() {
  resetCamera()
  for (const k of Object.keys(manualOffsets)) {
    delete manualOffsets[k]
  }
}

function clearSelection() {
  selectedNodeId.value = ''
  selectedEdgeId.value = ''
}

function truncate(s: string, maxChars: number): string {
  if (!s) return ''
  return s.length > maxChars ? s.slice(0, maxChars - 1) + '…' : s
}

// Semantic horizontal ordering of Entities so neighboring domain concepts sit adjacent
const entitySemanticOrder = ['NaturalPerson', 'Organization', 'CreditFacility', 'CollateralAsset', 'BusinessContract']
function entityRank(key: string): number {
  const idx = entitySemanticOrder.indexOf(key)
  if (idx >= 0) return idx
  const kIdx = Object.keys(knownObjectKinds).indexOf(key)
  return kIdx >= 0 ? 10 + kIdx : 50
}

const orderedEntities = computed(() =>
  [...(props.draft.entities ?? [])].sort((a, b) => entityRank(a.key) - entityRank(b.key)),
)

const qLower = computed(() => props.searchQuery.trim().toLowerCase())

// Horizontal slot distributor that keeps nodes centered around their semantic anchor X without overlapping
function distributeHorizontally<T extends { id: string; desiredX: number; w: number }>(
  items: T[],
  minLeft = 34,
  maxRight = 1286,
  gap = 18,
): Map<string, number> {
  const result = new Map<string, number>()
  if (!items.length) return result
  const sorted = [...items].sort((a, b) => a.desiredX - b.desiredX)
  const positions = sorted.map(it =>
    Math.max(minLeft + it.w / 2, Math.min(maxRight - it.w / 2, it.desiredX)),
  )

  // Forward pass: push apart overlaps
  for (let i = 1; i < sorted.length; i++) {
    const prev = sorted[i - 1]!
    const curr = sorted[i]!
    const minDist = (prev.w + curr.w) / 2 + gap
    if (positions[i]! < positions[i - 1]! + minDist) {
      positions[i] = positions[i - 1]! + minDist
    }
  }
  // Backward pass if rightmost overflowed maxRight
  const lastIdx = sorted.length - 1
  const lastOver = positions[lastIdx]! + sorted[lastIdx]!.w / 2 - maxRight
  if (lastOver > 0) {
    positions[lastIdx] = maxRight - sorted[lastIdx]!.w / 2
    for (let i = lastIdx - 1; i >= 0; i--) {
      const next = sorted[i + 1]!
      const curr = sorted[i]!
      const minDist = (next.w + curr.w) / 2 + gap
      if (positions[i]! > positions[i + 1]! - minDist) {
        positions[i] = positions[i + 1]! - minDist
      }
    }
  }
  // If total width exceeds canvas, distribute evenly across minLeft..maxRight
  if (positions[0]! - sorted[0]!.w / 2 < minLeft && sorted.length > 1) {
    const span = maxRight - minLeft - sorted[0]!.w / 2 - sorted[lastIdx]!.w / 2
    for (let i = 0; i < sorted.length; i++) {
      positions[i] = minLeft + sorted[0]!.w / 2 + (span * i) / (sorted.length - 1)
    }
  }
  sorted.forEach((it, idx) => result.set(it.id, positions[idx]!))
  return result
}

function applyOffset(id: string, baseX: number, baseY: number): { x: number; y: number } {
  const off = manualOffsets[id]
  return off ? { x: baseX + off.dx, y: baseY + off.dy } : { x: baseX, y: baseY }
}

// 1. Entity Nodes (Core Layer: y = 266)
const entityBaseXMap = computed(() => {
  const map = new Map<string, number>()
  const list = orderedEntities.value
  if (!list.length) return map
  if (list.length === 1) {
    map.set(list[0]!.key, 660)
    return map
  }
  const left = 146
  const right = 1174
  list.forEach((e, idx) => {
    map.set(e.key, left + ((right - left) * idx) / (list.length - 1))
  })
  return map
})

const entityNodes = computed<GraphNode[]>(() => {
  const q = qLower.value
  const showProps = props.layers.property
  return orderedEntities.value.map(ent => {
    const pks = new Set(ent.primary_keys)
    const allProps: PropRow[] = [
      ...ent.properties.filter(p => pks.has(p.key)),
      ...ent.properties.filter(p => !pks.has(p.key) && p.required),
      ...ent.properties.filter(p => !pks.has(p.key) && !p.required),
    ].map(p => {
      const typeStr = p.struct_ref ? `${p.struct_ref}${p.type === 'struct[]' ? '[]' : ''}` : p.type
      const matched = Boolean(q) && `${p.label} ${p.key} ${typeStr} ${p.term_ref || ''}`.toLowerCase().includes(q)
      return {
        key: p.key,
        label: p.label,
        type: typeStr,
        isPk: pks.has(p.key),
        required: p.required,
        matched,
      }
    })

    // Prioritize PKs + any search-matched properties in the 4-row preview
    const matchedFirst = q
      ? [...allProps.filter(p => p.isPk || p.matched), ...allProps.filter(p => !p.isPk && !p.matched)]
      : allProps
    const previewProps = matchedFirst.slice(0, 4)
    const hiddenPropCount = Math.max(0, allProps.length - previewProps.length)

    const id = `entity:${ent.key}`
    const baseX = entityBaseXMap.value.get(ent.key) ?? 660
    const baseY = showProps ? 268 : 250
    const pos = applyOffset(id, baseX, baseY)
    const h = showProps
      ? 54 + previewProps.length * 18 + (hiddenPropCount > 0 ? 15 : 4)
      : 48

    const glyphMap: Record<string, string> = {
      Organization: '企',
      NaturalPerson: '人',
      CreditFacility: '融',
      CollateralAsset: '押',
      BusinessContract: '合',
    }

    return {
      id,
      rawKey: ent.key,
      kind: 'entity',
      kindLabel: '实体对象',
      badgeClass: 'entity',
      badgeWidth: 40,
      maxTitleChars: 10,
      label: ent.label,
      subline: ent.key,
      description: ent.description || '',
      glyph: glyphMap[ent.key] || ent.label.slice(0, 1) || 'O',
      color: objectTone(ent.key),
      x: pos.x,
      y: pos.y,
      w: 196,
      h,
      propCount: ent.properties.length,
      previewProps,
      hiddenPropCount,
      allProps,
      facts: [
        { label: '主键标识', value: ent.primary_keys.join(' + ') || '未指定' },
        { label: '数据源', value: ent.data_source || '文档/案卷抽取' },
        { label: '属性总数', value: `${ent.properties.length} 项` },
        { label: '实现接口', value: `${ent.implements?.length || 0} 项` },
      ],
      bulletTitle: '实现接口绑定',
      detailBullets: (ent.implements || []).map(im => `${im.label} (${im.key})`),
      searchText: [
        ent.label,
        ent.key,
        ent.description,
        ent.data_source,
        ...allProps.map(p => `${p.label} ${p.key} ${p.type}`),
      ]
        .filter(Boolean)
        .join(' ')
        .toLowerCase(),
    }
  })
})

function centroidForEntities(entityKeys: string[], fallbackX = 620): number {
  const xs = entityKeys
    .map(k => entityBaseXMap.value.get(k))
    .filter((v): v is number => v !== undefined)
  if (!xs.length) return fallbackX
  return xs.reduce((a, b) => a + b, 0) / xs.length
}

// 2. Interface Nodes (Top Layer: y = 66)
const interfaceNodes = computed<GraphNode[]>(() => {
  if (!props.layers.interface) return []
  const ifaces = props.draft.interfaces ?? []
  const showProps = props.layers.property
  const drafts = ifaces.map((iface, idx) => {
    const implKeys = (iface.implementations || []).map(im => im.entity_type)
    // Also check entity.implements reverse bindings
    for (const e of props.draft.entities ?? []) {
      if (e.implements?.some(b => b.key === iface.key) && !implKeys.includes(e.key)) {
        implKeys.push(e.key)
      }
    }
    const desiredX = centroidForEntities(implKeys, 340 + idx * 520)
    return { iface, implKeys, id: `interface:${iface.key}`, desiredX, w: 218 }
  })
  const xMap = distributeHorizontally(drafts, 72, 1248, 32)

  return drafts.map(({ iface, implKeys, id, w }) => {
    const sharedRows: PropRow[] = (iface.shared_properties || []).map(sp => ({
      key: sp.key,
      label: sp.key,
      type: sp.struct_ref || sp.type,
      isPk: false,
      required: sp.required,
      matched: Boolean(qLower.value) && sp.key.toLowerCase().includes(qLower.value),
    }))
    const h = showProps && sharedRows.length ? 70 : 46
    const pos = applyOffset(id, xMap.get(id) ?? 660, showProps ? 56 : 64)
    return {
      id,
      rawKey: iface.key,
      kind: 'interface',
      kindLabel: '接口',
      badgeClass: 'iface',
      badgeWidth: 40,
      maxTitleChars: 11,
      label: iface.label || iface.key,
      subline: iface.key,
      description: iface.description || '跨对象多态共享字段抽象契约。',
      glyph: '◇',
      color: '#7c3aed',
      x: pos.x,
      y: pos.y,
      w,
      h,
      propCount: sharedRows.length,
      previewProps: sharedRows.slice(0, 3),
      hiddenPropCount: Math.max(0, sharedRows.length - 3),
      allProps: sharedRows,
      facts: [
        { label: '共享属性', value: `${sharedRows.length} 项` },
        { label: '实现实体', value: `${implKeys.length} 类对象` },
      ],
      bulletTitle: '多态实现实体',
      detailBullets: implKeys,
      searchText: `${iface.label} ${iface.key} ${iface.description || ''} ${sharedRows.map(s => s.key).join(' ')}`.toLowerCase(),
    }
  })
})

// 3. Rule Logic & Function / AIP Logic Nodes (Decision Layer: y = 456 / 518)
const logicNodes = computed<GraphNode[]>(() => {
  if (!props.layers.logic) return []
  const rawItems: Array<{
    id: string
    rawKey: string
    version?: string
    kind: 'rule' | 'function'
    kindLabel: string
    badgeClass: string
    badgeWidth: number
    label: string
    subline: string
    description: string
    color: string
    desiredX: number
    facts: Array<{ label: string; value: string }>
    bulletTitle: string
    detailBullets: string[]
    searchText: string
  }> = []

  for (const r of props.rules) {
    rawItems.push({
      id: `rule:${r.id}`,
      rawKey: r.id,
      kind: 'rule',
      kindLabel: '规则',
      badgeClass: 'rule',
      badgeWidth: 34,
      label: r.name,
      subline: `${r.hostObject} · ${r.expression}`,
      description: r.purpose || '围绕本体对象属性构建的确定性校验与风控红线规则。',
      color: '#d97706',
      desiredX: centroidForEntities([r.hostObject]),
      facts: [
        { label: '主评估对象', value: r.hostObject },
        { label: '生效状态', value: r.activeVersion ? `v${r.activeVersion}` : '草稿' },
      ],
      bulletTitle: '编译求值式',
      detailBullets: [r.expression],
      searchText: `${r.name} ${r.id} ${r.purpose || ''} ${r.hostObject} ${r.expression}`.toLowerCase(),
    })
  }

  for (const fn of props.functions) {
    const isAip = fn.implKind === 'aip_logic'
    rawItems.push({
      id: `fn:${fn.id}`,
      rawKey: fn.id,
      version: fn.version,
      kind: 'function',
      kindLabel: isAip ? 'AIP Logic' : '函数',
      badgeClass: isAip ? 'aip' : 'fn',
      badgeWidth: isAip ? 58 : 34,
      label: fn.name,
      subline: fn.signature || `${fn.id}@${fn.version}`,
      description: isAip
        ? '可视化多块业务逻辑编排函数（支持断点调试与 OSDK / MCP 发布）。'
        : '无副作用确定性标量/本体查询函数契约。',
      color: isAip ? '#2563eb' : '#0284c7',
      desiredX: centroidForEntities(fn.linkedEntities, 620),
      facts: [
        { label: '实现方式', value: isAip ? 'AIP Logic 块编排' : fn.mode === 'ontology_query' ? '本体查询' : '纯计算公式' },
        { label: '当前版本', value: `v${fn.version} (${fn.status === 'published' ? '已发布' : '草稿'})` },
      ],
      bulletTitle: '输入 → 输出签名',
      detailBullets: [fn.signature],
      searchText: `${fn.name} ${fn.id} ${fn.signature} ${fn.linkedEntities.join(' ')}`.toLowerCase(),
    })
  }

  // Split into 2 clean sub-rows if > 6 items so cards stay wide & readable without horizontal squeeze
  const sorted = [...rawItems].sort((a, b) => a.desiredX - b.desiredX)
  const useTwoRows = sorted.length > 6
  const rowA = useTwoRows ? sorted.filter((_, i) => i % 2 === 0) : sorted
  const rowB = useTwoRows ? sorted.filter((_, i) => i % 2 === 1) : []

  const w = 196
  const xMapA = distributeHorizontally(rowA.map(it => ({ id: it.id, desiredX: it.desiredX, w })), 44, 1276, 22)
  const xMapB = distributeHorizontally(rowB.map(it => ({ id: it.id, desiredX: it.desiredX, w })), 68, 1252, 22)

  return sorted.map(it => {
    const inRowA = xMapA.has(it.id)
    const baseX = (inRowA ? xMapA.get(it.id) : xMapB.get(it.id)) ?? 660
    const baseY = useTwoRows ? (inRowA ? 470 : 532) : 494
    const pos = applyOffset(it.id, baseX, baseY)
    return {
      ...it,
      glyph: it.kind === 'rule' ? '规' : 'fx',
      x: pos.x,
      y: pos.y,
      w,
      h: 46,
      maxTitleChars: it.badgeWidth > 45 ? 8 : 10,
      propCount: 0,
      previewProps: [],
      hiddenPropCount: 0,
      allProps: [],
    }
  })
})

// 4. Action Type Nodes (Execution Layer: y = 598)
const actionNodes = computed<GraphNode[]>(() => {
  if (!props.layers.action) return []
  const acts = props.draft.actions ?? []
  const w = 204
  const drafts = acts.map(act => ({
    act,
    id: `action:${act.key}`,
    desiredX: centroidForEntities([act.target_entity], 620),
    w,
  }))
  const xMap = distributeHorizontally(drafts, 60, 1260, 28)

  return drafts.map(({ act, id }) => {
    const pos = applyOffset(id, xMap.get(id) ?? 660, 624)
    const editsSummary = [
      ...act.effects.map(ef => `${ef.effect_type}: ${ef.target}`),
      ...act.state_transitions.map(st => `${st.object_type}.${st.property}: ${st.from} → ${st.to}`),
    ]
    return {
      id,
      rawKey: act.key,
      kind: 'action',
      kindLabel: '⚡ 行动',
      badgeClass: 'action',
      badgeWidth: 46,
      maxTitleChars: 9,
      label: act.label,
      subline: `${act.target_entity} · ${act.parameters.length}入参 · ${editsSummary.length}写回`,
      description: act.description || '受控业务变更与原子写回行动契约。',
      glyph: '⚡',
      color: '#059669',
      x: pos.x,
      y: pos.y,
      w,
      h: 48,
      propCount: 0,
      previewProps: [],
      hiddenPropCount: 0,
      allProps: [],
      facts: [
        { label: '目标实体', value: act.target_entity },
        { label: '审批门禁', value: act.requires_approval ? '需人工双签审批' : '规则免批派发' },
        { label: '动作入参', value: `${act.parameters.length} 项` },
        { label: '准入条件', value: `${act.preconditions.length} 项` },
      ],
      bulletTitle: '属性写回与状态流转',
      detailBullets: editsSummary,
      searchText: `${act.label} ${act.key} ${act.description || ''} ${act.target_entity} ${editsSummary.join(' ')}`.toLowerCase(),
    }
  })
})

// 5. Agent Journeys & Skills Nodes (Orchestration Layer: y = 700)
const orchestrationNodes = computed<GraphNode[]>(() => {
  if (!props.layers.journey) return []
  const w = 224
  const items: Array<{
    id: string
    rawKey: string
    version?: string
    kind: 'skill' | 'journey'
    kindLabel: string
    badgeClass: string
    badgeWidth: number
    label: string
    subline: string
    description: string
    color: string
    desiredX: number
    facts: Array<{ label: string; value: string }>
    bulletTitle: string
    detailBullets: string[]
    searchText: string
  }> = []

  for (const sk of props.skills) {
    const fnNode = logicNodes.value.find(n => n.id === `fn:${sk.pinnedFunctionId}`)
    const actNode = sk.actionProposalId ? actionNodes.value.find(n => n.id === `action:${sk.actionProposalId}`) : undefined
    const anchorXs = [fnNode?.x, actNode?.x].filter((v): v is number => v !== undefined)
    const desiredX = anchorXs.length
      ? anchorXs.reduce((a, b) => a + b, 0) / anchorXs.length
      : centroidForEntities(sk.linkedEntities, 360)

    items.push({
      id: `skill:${sk.id}`,
      rawKey: sk.id,
      version: sk.version,
      kind: 'skill',
      kindLabel: '✦ 技能',
      badgeClass: 'skill',
      badgeWidth: 46,
      label: sk.name,
      subline: `调用 ${sk.pinnedFunctionId || '函数'} · ${sk.triggers.length}触发词`,
      description: `智能体专业执业规程（分类：${sk.category || '默认'}），负责消歧补问、调用锁定函数并生成只读行动提案。`,
      color: '#4f46e5',
      desiredX,
      facts: [
        { label: '业务分类', value: sk.category || '未分类' },
        { label: '锁定函数', value: sk.pinnedFunctionId || '—' },
        { label: '候选提案', value: sk.actionProposalId || '仅解读' },
      ],
      bulletTitle: '意图触发词',
      detailBullets: sk.triggers,
      searchText: `${sk.name} ${sk.id} ${sk.category} ${sk.pinnedFunctionId} ${sk.triggers.join(' ')}`.toLowerCase(),
    })
  }

  for (const j of props.draft.journeys ?? []) {
    const actRefs = j.stages.flatMap(s => s.action_refs)
    const actXs = actRefs
      .map(ak => actionNodes.value.find(n => n.id === `action:${ak}`)?.x)
      .filter((v): v is number => v !== undefined)
    const entX = centroidForEntities([j.tracked_object_type, j.subject_type || ''].filter(Boolean), 620)
    const desiredX = actXs.length ? (actXs.reduce((a, b) => a + b, 0) / actXs.length + entX) / 2 : entX

    items.push({
      id: `journey:${j.key}`,
      rawKey: j.key,
      kind: 'journey',
      kindLabel: '⤮ 旅程',
      badgeClass: 'journey',
      badgeWidth: 46,
      label: j.label,
      subline: `追踪 ${j.tracked_object_type} · ${j.stages.length}阶段`,
      description: j.objective || '跨阶段受控智能体业务生命周期契约。',
      color: '#db2777',
      desiredX,
      facts: [
        { label: '追踪核心实体', value: j.tracked_object_type },
        { label: '生命周期阶段', value: `${j.stages.length} 个阶段` },
        { label: '完成判据', value: j.success_field ? `${j.success_field}=${j.success_value || '非空'}` : '终态归档' },
        { label: '门禁策略', value: j.approval_required ? '全阶段人工审批' : '条件流转' },
      ],
      bulletTitle: '生命周期阶段编排',
      detailBullets: j.stages.map((s, idx) => `S${idx + 1} ${s.name}${s.action_refs.length ? ' → ' + s.action_refs.join(', ') : ''}`),
      searchText: `${j.label} ${j.key} ${j.objective} ${j.tracked_object_type} ${actRefs.join(' ')}`.toLowerCase(),
    })
  }

  const xMap = distributeHorizontally(items.map(it => ({ id: it.id, desiredX: it.desiredX, w })), 44, 1276, 22)
  return items.map(it => {
    const pos = applyOffset(it.id, xMap.get(it.id) ?? 660, 728)
    return {
      ...it,
      glyph: it.kind === 'journey' ? '⤮' : '✦',
      x: pos.x,
      y: pos.y,
      w,
      h: 48,
      maxTitleChars: 11,
      propCount: 0,
      previewProps: [],
      hiddenPropCount: 0,
      allProps: [],
    }
  })
})

const visibleNodes = computed<GraphNode[]>(() => [
  ...interfaceNodes.value,
  ...entityNodes.value,
  ...logicNodes.value,
  ...actionNodes.value,
  ...orchestrationNodes.value,
])

const nodeById = computed(() => new Map(visibleNodes.value.map(n => [n.id, n])))
function nodeLabelById(id: string): string {
  return nodeById.value.get(id)?.label || id
}

// Build All Cross-Layer & Entity-Relation Edges from Real Schema Metadata
const rawEdges = computed<RawEdge[]>(() => {
  const map = nodeById.value
  const list: RawEdge[] = []

  // A. Entity ↔ Entity Link Types
  if (props.layers.relation) {
    const pairBuckets = new Map<string, Array<{ rel: OntologyDraft['relations'][number]; src: string; tgt: string }>>()
    for (const rel of props.draft.relations ?? []) {
      const srcs = (rel.source_types?.length ? rel.source_types : rel.source.split(' / ')).map(s => s.trim()).filter(Boolean)
      const tgts = (rel.target_types?.length ? rel.target_types : rel.target.split(' / ')).map(s => s.trim()).filter(Boolean)
      const sKey = srcs[0]
      const tKey = tgts[0]
      if (!sKey || !tKey) continue
      const src = `entity:${sKey}`
      const tgt = `entity:${tKey}`
      if (!map.has(src) || !map.has(tgt)) continue
      const pairKey = [src, tgt].sort().join('::')
      const arr = pairBuckets.get(pairKey) ?? []
      arr.push({ rel, src, tgt })
      pairBuckets.set(pairKey, arr)
    }

    for (const bucket of pairBuckets.values()) {
      bucket.forEach(({ rel, src, tgt }, idx) => {
        const card = cardinalityLabel(rel.cardinality)
        const carrier = rel.mapping?.dataset || rel.mapping?.bridge_entity || ''
        list.push({
          id: `rel:${rel.key}:${src}:${tgt}:${idx}`,
          rawKey: rel.key,
          kind: 'relation',
          kindTitle: '实体关系 (Link Type)',
          source: src,
          target: tgt,
          shortLabel: truncate(rel.label, 5),
          fullLabel: `${rel.label} (${card})`,
          cardinality: card,
          carrier: carrier || undefined,
          description: `连接 ${src.replace('entity:', '')} → ${tgt.replace('entity:', '')}`,
          pairOffset: idx,
          pairTotal: bucket.length,
          showLabel: idx === 0,
        })
      })
    }
  }

  // B. Interface ⇢ Implementing Entities
  if (props.layers.interface) {
    const seenIfaceEdges = new Set<string>()
    for (const iface of props.draft.interfaces ?? []) {
      const ifaceId = `interface:${iface.key}`
      if (!map.has(ifaceId)) continue
      const impls = new Set<string>((iface.implementations || []).map(i => i.entity_type))
      for (const e of props.draft.entities ?? []) {
        if (e.implements?.some(b => b.key === iface.key)) impls.add(e.key)
      }
      for (const entKey of impls) {
        const entId = `entity:${entKey}`
        const edgeKey = `${entId}->${ifaceId}`
        if (!map.has(entId) || seenIfaceEdges.has(edgeKey)) continue
        seenIfaceEdges.add(edgeKey)
        list.push({
          id: `iface-impl:${iface.key}:${entKey}`,
          rawKey: iface.key,
          kind: 'interface',
          kindTitle: '多态接口实现',
          source: entId,
          target: ifaceId,
          shortLabel: '实现接口',
          fullLabel: `${entKey} 实现接口 ${iface.label || iface.key}`,
          pairOffset: 0,
          pairTotal: 1,
          showLabel: false,
        })
      }
    }
  }

  // C. Entity ⇢ Rule Logic & Functions
  if (props.layers.logic) {
    for (const r of props.rules) {
      const ruleId = `rule:${r.id}`
      const hostId = `entity:${r.hostObject}`
      if (map.has(ruleId) && map.has(hostId)) {
        list.push({
          id: `rule-host:${r.id}:${r.hostObject}`,
          rawKey: r.id,
          kind: 'logic',
          kindTitle: '规则评估输入',
          source: hostId,
          target: ruleId,
          shortLabel: '规则校验',
          fullLabel: `评估 ${r.hostObject} · ${r.name}`,
          pairOffset: 0,
          pairTotal: 1,
          showLabel: false,
        })
      }
    }

    for (const fn of props.functions) {
      const fnId = `fn:${fn.id}`
      if (!map.has(fnId)) continue
      for (const entKey of fn.linkedEntities) {
        const entId = `entity:${entKey}`
        if (!map.has(entId)) continue
        list.push({
          id: `fn-read:${fn.id}:${entKey}`,
          rawKey: fn.id,
          kind: 'logic',
          kindTitle: '函数读取计算',
          source: entId,
          target: fnId,
          shortLabel: fn.implKind === 'aip_logic' ? 'AIP读取' : '标量入参',
          fullLabel: `${fn.name} 读取/计算 ${entKey}`,
          pairOffset: 0,
          pairTotal: 1,
          showLabel: false,
        })
      }
    }
  }

  // D. Rule Gates ⇢ Actions & Actions ⇢ Target Entities
  if (props.layers.action) {
    for (const act of props.draft.actions ?? []) {
      const actId = `action:${act.key}`
      const tgtId = `entity:${act.target_entity}`
      if (map.has(actId) && map.has(tgtId)) {
        list.push({
          id: `act-target:${act.key}:${act.target_entity}`,
          rawKey: act.key,
          kind: 'action',
          kindTitle: '行动受控写回',
          source: actId,
          target: tgtId,
          shortLabel: '受控写回',
          fullLabel: `${act.label} 写回变更 ${act.target_entity}`,
          pairOffset: 0,
          pairTotal: 1,
          showLabel: false,
        })
      }

      if (props.layers.logic) {
        for (const cond of act.preconditions) {
          const match = cond.match(/\b(RULE_[A-Z0-9_]+)\b/)
          const ruleKey = match?.[1]
          if (ruleKey && map.has(`rule:${ruleKey}`) && map.has(actId)) {
            list.push({
              id: `rule-gate:${ruleKey}:${act.key}`,
              rawKey: ruleKey,
              kind: 'logic',
              kindTitle: '行动准入门禁',
              source: `rule:${ruleKey}`,
              target: actId,
              shortLabel: '准入门禁',
              fullLabel: `规则 ${ruleKey} 门禁约束 ${act.label}`,
              pairOffset: 0,
              pairTotal: 1,
              showLabel: false,
            })
          }
        }
      }
    }
  }

  // E. Skills & Journeys Orchestration Edges
  if (props.layers.journey) {
    for (const sk of props.skills) {
      const skId = `skill:${sk.id}`
      if (!map.has(skId)) continue
      const fnId = `fn:${sk.pinnedFunctionId}`
      if (sk.pinnedFunctionId && map.has(fnId)) {
        list.push({
          id: `skill-fn:${sk.id}:${sk.pinnedFunctionId}`,
          rawKey: sk.id,
          kind: 'journey',
          kindTitle: '技能调用锁定函数',
          source: skId,
          target: fnId,
          shortLabel: '调用函数',
          fullLabel: `${sk.name} 在线调用 ${sk.pinnedFunctionId}`,
          pairOffset: 0,
          pairTotal: 1,
          showLabel: false,
        })
      }
      const actId = `action:${sk.actionProposalId}`
      if (sk.actionProposalId && map.has(actId)) {
        list.push({
          id: `skill-act:${sk.id}:${sk.actionProposalId}`,
          rawKey: sk.id,
          kind: 'journey',
          kindTitle: '技能生成行动提案',
          source: skId,
          target: actId,
          shortLabel: '候选提案',
          fullLabel: `${sk.name} 提案 ${sk.actionProposalId}`,
          pairOffset: 0,
          pairTotal: 1,
          showLabel: false,
        })
      }
    }

    for (const j of props.draft.journeys ?? []) {
      const jId = `journey:${j.key}`
      if (!map.has(jId)) continue
      const trackedId = `entity:${j.tracked_object_type}`
      if (map.has(trackedId)) {
        list.push({
          id: `journey-track:${j.key}:${j.tracked_object_type}`,
          rawKey: j.key,
          kind: 'journey',
          kindTitle: '旅程追踪核心实体',
          source: jId,
          target: trackedId,
          shortLabel: '追踪对象',
          fullLabel: `${j.label} 追踪生命周期对象 ${j.tracked_object_type}`,
          pairOffset: 0,
          pairTotal: 1,
          showLabel: false,
        })
      }
      const uniqueActions = Array.from(new Set(j.stages.flatMap(s => s.action_refs)))
      for (const actKey of uniqueActions) {
        const actId = `action:${actKey}`
        if (map.has(actId)) {
          list.push({
            id: `journey-act:${j.key}:${actKey}`,
            rawKey: j.key,
            kind: 'journey',
            kindTitle: '旅程阶段挂载行动',
            source: jId,
            target: actId,
            shortLabel: '阶段编排',
            fullLabel: `${j.label} 挂载阶段行动 ${actKey}`,
            pairOffset: 0,
            pairTotal: 1,
            showLabel: false,
          })
        }
      }
    }
  }

  return list
})

// Compute smooth, non-cutting SVG paths for every edge
const renderedEdges = computed<RenderedEdge[]>(() => {
  const map = nodeById.value
  const out: RenderedEdge[] = []

  for (const e of rawEdges.value) {
    const a = map.get(e.source)
    const b = map.get(e.target)
    if (!a || !b) continue

    const labelWidth = Math.max(46, e.shortLabel.length * 11 + 14)

    // 1. Self-loop on an Entity (e.g. Organization -> Organization)
    if (a.id === b.id) {
      const k = e.pairOffset
      const rx = a.x + a.w / 2 - 20
      const ty = a.y - a.h / 2
      const loopH = 24 + k * 10
      const loopW = 34 + k * 9
      const path = `M ${rx - 12} ${ty} C ${rx - 12} ${ty - loopH}, ${rx + loopW} ${ty - loopH}, ${rx + 12} ${ty + 8}`
      out.push({
        ...e,
        path,
        lx: rx + loopW * 0.34,
        ly: ty - loopH * 0.78,
        labelWidth,
      })
      continue
    }

    // 2. Entity ↔ Entity Link Types
    if (e.kind === 'relation') {
      const dx = b.x - a.x
      const absDx = Math.abs(dx)
      const isAdjacent = absDx < 295 && Math.abs(b.y - a.y) < 60
      if (isAdjacent) {
        const dir = dx >= 0 ? 1 : -1
        const sx = a.x + (dir * a.w) / 2
        const tx = b.x - (dir * b.w) / 2
        const spread = (e.pairOffset - (e.pairTotal - 1) / 2) * 22
        const sy = a.y - 12 + spread * 0.45
        const ty = b.y - 12 + spread * 0.45
        const cy = (sy + ty) / 2 + spread
        const mx = (sx + tx) / 2
        const path = `M ${sx} ${sy} Q ${mx} ${cy} ${tx} ${ty}`
        out.push({
          ...e,
          path,
          lx: mx,
          ly: 0.25 * sy + 0.5 * cy + 0.25 * ty,
          labelWidth,
        })
      } else {
        // Non-adjacent entities: arch cleanly above or below the Entity row so lines never cut across middle cards!
        const goAbove = e.pairOffset % 2 === 0
        const sideSign = goAbove ? -1 : 1
        const sy = a.y + (sideSign * a.h) / 2
        const ty = b.y + (sideSign * b.h) / 2
        const sx = a.x + (b.x > a.x ? 22 : -22)
        const tx = b.x + (b.x > a.x ? -22 : 22)
        const archDepth = (44 + Math.min(48, absDx * 0.055) + Math.floor(e.pairOffset / 2) * 18) * sideSign
        const cy = (sy + ty) / 2 + archDepth
        const mx = (sx + tx) / 2
        const path = `M ${sx} ${sy} Q ${mx} ${cy} ${tx} ${ty}`
        out.push({
          ...e,
          path,
          lx: mx,
          ly: 0.25 * sy + 0.5 * cy + 0.25 * ty,
          labelWidth,
        })
      }
      continue
    }

    // 3. Cross-Layer Vertical S-Curves
    const goingDown = b.y >= a.y
    const sy = goingDown ? a.y + a.h / 2 : a.y - a.h / 2
    const ty = goingDown ? b.y - b.h / 2 : b.y + b.h / 2
    const sx = a.x + Math.max(-a.w * 0.28, Math.min(a.w * 0.28, (b.x - a.x) * 0.14))
    const tx = b.x + Math.max(-b.w * 0.28, Math.min(b.w * 0.28, (a.x - b.x) * 0.14))
    const midY = sy + (ty - sy) * 0.5
    const path = `M ${sx} ${sy} C ${sx} ${midY}, ${tx} ${midY}, ${tx} ${ty}`
    out.push({
      ...e,
      path,
      lx: (sx + tx) / 2,
      ly: sy + (ty - sy) * 0.48,
      labelWidth,
    })
  }

  return out
})

// Search & Hover / Selection Spotlight Logic
const searchMatchedIds = computed(() => {
  const q = qLower.value
  const set = new Set<string>()
  if (!q) return set
  for (const n of visibleNodes.value) {
    if (n.searchText.includes(q)) set.add(n.id)
  }
  return set
})

const focusNodeId = computed(() => hoverNodeId.value || selectedNodeId.value)
const focusEdgeId = computed(() => hoverEdgeId.value || selectedEdgeId.value)

const hasSpotlight = computed(
  () => Boolean(focusNodeId.value || focusEdgeId.value || qLower.value),
)

const activeNeighborNodeIds = computed(() => {
  const set = new Set<string>()
  if (focusNodeId.value) {
    set.add(focusNodeId.value)
    for (const e of renderedEdges.value) {
      if (e.source === focusNodeId.value || e.target === focusNodeId.value) {
        set.add(e.source)
        set.add(e.target)
      }
    }
    return set
  }
  if (focusEdgeId.value) {
    const edge = renderedEdges.value.find(e => e.id === focusEdgeId.value)
    if (edge) {
      set.add(edge.source)
      set.add(edge.target)
    }
    return set
  }
  if (qLower.value) {
    for (const id of searchMatchedIds.value) set.add(id)
  }
  return set
})

function isNodeActive(nodeId: string): boolean {
  if (!hasSpotlight.value) return true
  return activeNeighborNodeIds.value.has(nodeId)
}

function isEdgeActive(edge: RenderedEdge): boolean {
  if (focusEdgeId.value) return edge.id === focusEdgeId.value
  if (focusNodeId.value) return edge.source === focusNodeId.value || edge.target === focusNodeId.value
  if (qLower.value) return searchMatchedIds.value.has(edge.source) && searchMatchedIds.value.has(edge.target)
  return false
}

function edgeMarker(edge: RenderedEdge): string {
  if (edge.kind === 'relation') {
    return isEdgeActive(edge) ? 'url(#om-arr-rel-hi)' : 'url(#om-arr-rel)'
  }
  if (edge.kind === 'interface') return 'url(#om-arr-iface)'
  if (edge.kind === 'logic') return 'url(#om-arr-logic)'
  if (edge.kind === 'action') return 'url(#om-arr-action)'
  return 'url(#om-arr-journey)'
}

const selectedNode = computed(() =>
  selectedNodeId.value ? nodeById.value.get(selectedNodeId.value) ?? null : null,
)

const selectedEdge = computed(() =>
  selectedEdgeId.value ? renderedEdges.value.find(e => e.id === selectedEdgeId.value) ?? null : null,
)

const connectedNeighbors = computed(() => {
  const cur = selectedNode.value
  if (!cur) return []
  const items: Array<{ node: GraphNode; relation: string }> = []
  const seen = new Set<string>()
  for (const e of renderedEdges.value) {
    if (e.source === cur.id && e.target !== cur.id) {
      const target = nodeById.value.get(e.target)
      const key = `${e.target}:${e.shortLabel}`
      if (target && !seen.has(key)) {
        seen.add(key)
        items.push({ node: target, relation: `→ ${e.shortLabel}` })
      }
    } else if (e.target === cur.id && e.source !== cur.id) {
      const source = nodeById.value.get(e.source)
      const key = `${e.source}:${e.shortLabel}`
      if (source && !seen.has(key)) {
        seen.add(key)
        items.push({ node: source, relation: `← ${e.shortLabel}` })
      }
    }
  }
  return items
})

function selectNode(node: GraphNode) {
  if (suppressNextClick) {
    suppressNextClick = false
    return
  }
  selectedEdgeId.value = ''
  selectedNodeId.value = selectedNodeId.value === node.id ? '' : node.id
}

function selectEdge(edge: RenderedEdge) {
  selectedNodeId.value = ''
  selectedEdgeId.value = selectedEdgeId.value === edge.id ? '' : edge.id
}

function navigateToNode(node: GraphNode) {
  switch (node.kind) {
    case 'entity':
      emit('openEntity', node.rawKey)
      break
    case 'interface':
      emit('openInterface', node.rawKey)
      break
    case 'rule':
      emit('openRule', node.rawKey)
      break
    case 'function':
      emit('openFunction', node.rawKey, node.version || '1.0.0', node.badgeClass === 'aip')
      break
    case 'action':
      emit('openAction', node.rawKey)
      break
    case 'skill':
      emit('openSkill', node.rawKey, node.version || '1.0.0')
      break
    case 'journey':
      emit('openJourney', node.rawKey)
      break
  }
}

// Pointer Dragging (Pan Canvas & Drag Individual Nodes)
function onWheel(e: WheelEvent) {
  zoomBy(e.deltaY < 0 ? 1.09 : 1 / 1.09)
}

function svgScaleFactor(): { sx: number; sy: number } {
  const el = svgEl.value
  if (!el) return { sx: 1, sy: 1 }
  const rect = el.getBoundingClientRect()
  return {
    sx: 1320 / Math.max(1, rect.width),
    sy: 790 / Math.max(1, rect.height),
  }
}

function onCanvasPointerDown(e: PointerEvent) {
  if (e.button !== 0) return
  const el = svgEl.value
  if (!el) return
  const startX = e.clientX
  const startY = e.clientY
  const origPanX = pan.x
  const origPanY = pan.y
  let moved = false
  el.setPointerCapture(e.pointerId)

  const onMove = (ev: PointerEvent) => {
    const dx = ev.clientX - startX
    const dy = ev.clientY - startY
    if (Math.hypot(dx, dy) > 4) moved = true
    const { sx, sy } = svgScaleFactor()
    pan.x = origPanX + dx * sx
    pan.y = origPanY + dy * sy
  }
  const onUp = () => {
    el.removeEventListener('pointermove', onMove)
    el.removeEventListener('pointerup', onUp)
    el.removeEventListener('pointercancel', onUp)
    if (!moved) clearSelection()
  }
  el.addEventListener('pointermove', onMove)
  el.addEventListener('pointerup', onUp)
  el.addEventListener('pointercancel', onUp)
}

function onNodePointerDown(e: PointerEvent, node: GraphNode) {
  if (e.button !== 0) return
  const target = e.currentTarget as SVGGElement
  const startX = e.clientX
  const startY = e.clientY
  const prev = manualOffsets[node.id] || { dx: 0, dy: 0 }
  const origDx = prev.dx
  const origDy = prev.dy
  let dragged = false
  target.setPointerCapture(e.pointerId)

  const onMove = (ev: PointerEvent) => {
    const px = ev.clientX - startX
    const py = ev.clientY - startY
    if (Math.hypot(px, py) > 4) dragged = true
    if (!dragged) return
    const { sx, sy } = svgScaleFactor()
    manualOffsets[node.id] = {
      dx: origDx + (px * sx) / zoom.value,
      dy: origDy + (py * sy) / zoom.value,
    }
  }
  const onUp = () => {
    target.removeEventListener('pointermove', onMove)
    target.removeEventListener('pointerup', onUp)
    target.removeEventListener('pointercancel', onUp)
    if (dragged) {
      suppressNextClick = true
    }
  }
  target.addEventListener('pointermove', onMove)
  target.addEventListener('pointerup', onUp)
  target.addEventListener('pointercancel', onUp)
}

watch(
  () => props.draft.base,
  () => {
    clearSelection()
    resetView()
  },
)
</script>

<style scoped>
.panorama-shell {
  --pg-bg: #fafbfd;
  --pg-dot: #d8e0ec;
  --pg-card: #ffffff;
  --pg-card-2: #f8fafc;
  --pg-border: #dce3ee;
  --pg-ink: #0f172a;
  --pg-sub: #64748b;
  --pg-faint: #94a3b8;
  --pg-blue: #2563eb;
  flex: 1;
  min-height: 0;
  height: 100%;
  display: flex;
  background: var(--pg-bg);
  color: var(--pg-ink);
  overflow: hidden;
  position: relative;
}

:global(html[data-theme='dark']) .panorama-shell {
  --pg-bg: #0b1220;
  --pg-dot: #1f2d42;
  --pg-card: #131d2e;
  --pg-card-2: #182438;
  --pg-border: #28364d;
  --pg-ink: #f1f5f9;
  --pg-sub: #94a3b8;
  --pg-faint: #64748b;
  --pg-blue: #60a5fa;
}

.panorama-canvas {
  flex: 1;
  min-width: 0;
  height: 100%;
  position: relative;
  background-color: var(--pg-bg);
  background-image: radial-gradient(var(--pg-dot) 0.85px, transparent 0.85px);
  background-size: 18px 18px;
  overflow: hidden;
}

.panorama-svg {
  display: block;
  width: 100%;
  height: 100%;
  user-select: none;
  touch-action: none;
  cursor: grab;
}

.panorama-svg:active {
  cursor: grabbing;
}

/* Subtle Architectural Layer Watermarks */
.tier-guides {
  position: absolute;
  inset: 0 auto 0 12px;
  pointer-events: none;
  z-index: 1;
}

.tier-tag {
  position: absolute;
  left: 0;
  transform: translateY(-50%);
  padding: 2px 7px;
  border-radius: 4px;
  background: color-mix(in srgb, var(--pg-bg) 85%, transparent);
  color: var(--pg-faint);
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.04em;
  white-space: nowrap;
}

/* Edges */
.p-edge {
  cursor: pointer;
  transition: opacity 0.14s ease;
}

.p-edge.dim {
  opacity: 0.12;
}

.edge-hit {
  fill: none;
  stroke: transparent;
  stroke-width: 13px;
}

.edge-line {
  fill: none;
  stroke: #94a3b8;
  stroke-width: 1.35px;
  opacity: 0.62;
  transition: stroke-width 0.12s ease, opacity 0.12s ease, stroke 0.12s ease;
}

.p-edge.kind-interface .edge-line {
  stroke: #8b5cf6;
  stroke-dasharray: 4 3;
  opacity: 0.55;
}

.p-edge.kind-logic .edge-line {
  stroke: #d97706;
  stroke-dasharray: 3 2.5;
  opacity: 0.48;
}

.p-edge.kind-action .edge-line {
  stroke: #059669;
  opacity: 0.55;
}

.p-edge.kind-journey .edge-line {
  stroke: #db2777;
  stroke-dasharray: 5 2.5;
  opacity: 0.52;
}

.p-edge.active .edge-line,
.p-edge.selected .edge-line {
  stroke-width: 2.1px;
  opacity: 1;
  stroke-dasharray: none;
}

.p-edge.kind-relation.active .edge-line,
.p-edge.kind-relation.selected .edge-line {
  stroke: var(--pg-blue);
}

.edge-pill-bg {
  fill: var(--pg-card);
  stroke: var(--pg-border);
  stroke-width: 1px;
}

.p-edge.active .edge-pill-bg,
.p-edge.selected .edge-pill-bg {
  stroke: var(--pg-blue);
}

.edge-pill-text {
  fill: var(--pg-sub);
  font-size: 9.5px;
  font-weight: 560;
}

.p-edge.active .edge-pill-text,
.p-edge.selected .edge-pill-text {
  fill: var(--pg-ink);
  font-weight: 640;
}

/* Nodes */
.p-node {
  cursor: pointer;
  transition: opacity 0.14s ease;
}

.p-node:focus-visible {
  outline: none;
}

.p-node.dim {
  opacity: 0.16;
}

.node-card-bg {
  fill: var(--pg-card);
  stroke: color-mix(in srgb, var(--node-accent, #2563eb) 36%, var(--pg-border));
  stroke-width: 1.35px;
  filter: drop-shadow(0 2px 5px rgba(15, 23, 42, 0.045));
  transition: stroke 0.12s ease, stroke-width 0.12s ease;
}

.node-interface .node-card-bg {
  stroke-dasharray: 5 2.5;
  fill: color-mix(in srgb, #8b5cf6 4%, var(--pg-card));
}

.p-node:hover .node-card-bg,
.p-node.selected .node-card-bg,
.p-node.matched .node-card-bg {
  stroke: var(--node-accent, var(--pg-blue));
  stroke-width: 2.1px;
}

.entity-top-band {
  fill: color-mix(in srgb, var(--node-accent, #2563eb) 7%, var(--pg-card));
}

.entity-dot-char {
  fill: #ffffff;
  font-size: 11px;
  font-weight: 700;
}

.node-title {
  fill: var(--pg-ink);
  font-size: 12px;
  font-weight: 660;
}

.node-code {
  fill: var(--pg-sub);
  font: 10px/1.2 ui-monospace, SFMono-Regular, Consolas, monospace;
}

.count-pill {
  fill: var(--pg-card);
  stroke: var(--pg-border);
  stroke-width: 1px;
}

.count-pill-txt {
  fill: var(--pg-sub);
  font-size: 9.5px;
  font-weight: 600;
}

.prop-sep {
  stroke: var(--pg-border);
  stroke-width: 1px;
}

.prop-match-bg {
  fill: rgba(37, 99, 235, 0.12);
}

.prop-tag {
  fill: var(--pg-faint);
  font: 700 9.5px ui-monospace, SFMono-Regular, monospace;
}

.prop-tag.pk {
  fill: #2563eb;
}

.prop-name {
  fill: var(--pg-ink);
  font-size: 10.5px;
  font-weight: 530;
}

.prop-type {
  fill: var(--pg-sub);
  font: 9.5px ui-monospace, SFMono-Regular, Consolas, monospace;
}

.prop-more {
  fill: var(--pg-blue);
  font-size: 10px;
  font-weight: 580;
}

.iface-props-line {
  fill: var(--pg-sub);
  font: 10px ui-monospace, SFMono-Regular, Consolas, monospace;
}

/* Capability Kind Badges */
.kind-pill.iface { fill: rgba(124, 58, 237, 0.12); }
.kind-pill-txt.iface { fill: #7c3aed; font-size: 9.5px; font-weight: 680; }

.kind-pill.rule { fill: rgba(217, 119, 6, 0.13); }
.kind-pill-txt.rule { fill: #b45309; font-size: 9.5px; font-weight: 680; }

.kind-pill.aip { fill: rgba(37, 99, 235, 0.13); }
.kind-pill-txt.aip { fill: #1d4ed8; font: 700 9.5px ui-monospace, monospace; }

.kind-pill.fn { fill: rgba(2, 132, 199, 0.13); }
.kind-pill-txt.fn { fill: #0369a1; font-size: 9.5px; font-weight: 680; }

.kind-pill.action { fill: rgba(5, 150, 105, 0.13); }
.kind-pill-txt.action { fill: #047857; font-size: 9.5px; font-weight: 680; }

.kind-pill.skill { fill: rgba(79, 70, 229, 0.13); }
.kind-pill-txt.skill { fill: #4338ca; font-size: 9.5px; font-weight: 680; }

.kind-pill.journey { fill: rgba(219, 39, 119, 0.12); }
.kind-pill-txt.journey { fill: #be185d; font-size: 9.5px; font-weight: 680; }

:global(html[data-theme='dark']) .kind-pill-txt.iface { fill: #c4b5fd; }
:global(html[data-theme='dark']) .kind-pill-txt.rule { fill: #fcd34d; }
:global(html[data-theme='dark']) .kind-pill-txt.aip { fill: #93c5fd; }
:global(html[data-theme='dark']) .kind-pill-txt.fn { fill: #7dd3fc; }
:global(html[data-theme='dark']) .kind-pill-txt.action { fill: #6ee7b7; }
:global(html[data-theme='dark']) .kind-pill-txt.skill { fill: #a5b4fc; }
:global(html[data-theme='dark']) .kind-pill-txt.journey { fill: #f9a8d4; }

/* Bottom HUD */
.canvas-hud-left {
  position: absolute;
  left: 14px;
  bottom: 12px;
  display: flex;
  align-items: center;
  gap: 10px;
  z-index: 2;
  pointer-events: none;
}

.zoom-bar {
  pointer-events: auto;
  display: inline-flex;
  border: 1px solid var(--pg-border);
  border-radius: 6px;
  background: var(--pg-card);
  overflow: hidden;
}

.zoom-bar button {
  height: 28px;
  min-width: 30px;
  padding: 0 8px;
  border: 0;
  border-right: 1px solid var(--pg-border);
  background: transparent;
  color: var(--pg-ink);
  font: 600 12px/1 inherit;
  cursor: pointer;
}

.zoom-bar button:last-child {
  border-right: 0;
  font-weight: 560;
  color: var(--pg-sub);
}

.zoom-bar button:hover {
  background: var(--pg-card-2);
  color: var(--pg-blue);
}

.hud-hint {
  padding: 4px 10px;
  border-radius: 5px;
  background: color-mix(in srgb, var(--pg-card) 88%, transparent);
  border: 1px solid var(--pg-border);
  color: var(--pg-sub);
  font-size: 11.5px;
}

/* Slide-In Right Inspector Drawer */
.panorama-inspector {
  width: 316px;
  flex: none;
  height: 100%;
  border-left: 1px solid var(--pg-border);
  background: var(--pg-card);
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.insp-head {
  padding: 14px 16px;
  border-bottom: 1px solid var(--pg-border);
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.insp-title-block {
  display: grid;
  gap: 3px;
  min-width: 0;
}

.insp-kind-tag {
  justify-self: start;
  padding: 2px 7px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 640;
  color: var(--tag-c, var(--pg-blue));
  background: color-mix(in srgb, var(--tag-c, var(--pg-blue)) 12%, var(--pg-card));
}

.insp-title-block h2 {
  margin: 2px 0 0;
  font-size: 15px !important;
  font-weight: 680 !important;
  color: var(--pg-ink);
}

.insp-title-block code {
  font: 11.5px/1.35 ui-monospace, SFMono-Regular, Consolas, monospace;
  color: var(--pg-sub);
  overflow: hidden;
  text-overflow: ellipsis;
}

.insp-close {
  width: 26px;
  height: 26px;
  border: 1px solid var(--pg-border);
  border-radius: 5px;
  background: var(--pg-card-2);
  color: var(--pg-sub);
  font-size: 15px;
  line-height: 1;
  cursor: pointer;
}

.insp-body {
  flex: 1;
  overflow-y: auto;
  padding: 14px 16px;
  display: grid;
  align-content: start;
  gap: 14px;
}

.insp-desc {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--pg-sub);
}

.insp-facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  border-top: 1px solid var(--pg-border);
  border-left: 1px solid var(--pg-border);
}

.insp-fact {
  padding: 8px 10px;
  border-right: 1px solid var(--pg-border);
  border-bottom: 1px solid var(--pg-border);
  display: grid;
  gap: 2px;
}

.insp-fact span {
  font-size: 11px;
  color: var(--pg-sub);
}

.insp-fact b {
  font-size: 12px;
  font-weight: 620;
  color: var(--pg-ink);
  overflow-wrap: anywhere;
}

.insp-section {
  display: grid;
  gap: 7px;
}

.insp-sec-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
}

.insp-sec-head span {
  color: var(--pg-sub);
  font-size: 11.5px;
}

.insp-prop-list,
.insp-bullet-list,
.insp-neighbors {
  display: grid;
  border: 1px solid var(--pg-border);
  border-radius: 6px;
  overflow: hidden;
}

.insp-prop-row,
.insp-bullet {
  padding: 6px 10px;
  border-bottom: 1px solid var(--pg-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
}

.insp-prop-row:last-child,
.insp-bullet:last-child {
  border-bottom: 0;
}

.insp-bullet code {
  font: 11.5px/1.4 ui-monospace, SFMono-Regular, Consolas, monospace;
  color: var(--pg-ink);
  overflow-wrap: anywhere;
}

.ip-left {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
  min-width: 0;
}

.ip-left strong {
  font-weight: 580;
}

.ip-left code,
.ip-type {
  font: 11px ui-monospace, SFMono-Regular, Consolas, monospace;
  color: var(--pg-sub);
}

.mini-pk,
.mini-req {
  padding: 1px 5px;
  border-radius: 3px;
  font-size: 10px;
  font-weight: 680;
}

.mini-pk {
  background: rgba(37, 99, 235, 0.12);
  color: #2563eb;
}

.mini-req {
  background: rgba(217, 119, 6, 0.12);
  color: #b45309;
}

.nb-row {
  width: 100%;
  padding: 7px 10px;
  border: 0;
  border-bottom: 1px solid var(--pg-border);
  background: transparent;
  color: var(--pg-ink);
  display: flex;
  align-items: center;
  gap: 7px;
  text-align: left;
  font: 12px/1.3 inherit;
  cursor: pointer;
}

.nb-row:last-child {
  border-bottom: 0;
}

.nb-row:hover {
  background: var(--pg-card-2);
}

.nb-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  flex: none;
}

.nb-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 560;
}

.nb-row small {
  color: var(--pg-sub);
  font-size: 11px;
  white-space: nowrap;
}

.insp-foot {
  padding: 12px 16px;
  border-top: 1px solid var(--pg-border);
  display: grid;
  gap: 8px;
}

.full {
  width: 100%;
}

@media (max-width: 900px) {
  .hud-hint {
    display: none;
  }
  .panorama-inspector {
    position: absolute;
    inset: 0 0 0 auto;
    z-index: 5;
    width: min(320px, 90vw);
  }
}
</style>
