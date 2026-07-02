<template>
  <section class="business-twin-page">
    <header class="twin-header">
      <section class="header-left">
        <div class="eyebrow">Scenario · Ontology Graph · Data Source</div>
        <h1 class="twin-title">{{ t('cognitive.home.overviewTitle') }}</h1>
        <p class="twin-subtitle">企业业务孪生首页：通过业务场景筛选中间业务本体图谱，并在底层展示数据源对本体节点的供给关系。</p>
      </section>
      <aside class="header-right">
        <router-link
          class="mp-entry"
          :to="{ name: 'CognitiveModelPackLoading' }">
          <span class="mp-icon" aria-hidden="true">📦</span>
          <span class="mp-body">
            <span class="mp-title">{{ t('cognitive.home.modelPackEntryTitle') }}</span>
            <span class="mp-sub">{{ t('cognitive.home.modelPackEntrySub') }}</span>
          </span>
          <span class="mp-arrow" aria-hidden="true">›</span>
        </router-link>
      </aside>
    </header>

    <section class="page-body">
      <section class="scenario-layer">
        <div class="layer-title">
          <strong>业务场景</strong>
          <span>{{ activeScenarioLabel }}</span>
        </div>
        <div v-if="scenarios.length" class="chips">
          <span :class="['chip', { strong: !activeScenario }]" @click="activeScenario = ''">全部</span>
          <span
            v-for="sc in scenarios"
            :key="sc.id"
            :class="['chip', { strong: activeScenario === sc.id }]"
            @click="activeScenario = sc.id">{{ sc.name }}</span>
          <span :class="['chip', { strong: activeScenario === '_gap' }]" @click="activeScenario = '_gap'">只看有缺口</span>
        </div>
        <div v-else class="scenario-empty">暂无业务场景</div>
      </section>

      <section ref="boardRef" class="graph-board">
        <div class="graph-title"><strong>业务版图</strong><span>业务对象关系</span></div>
        <div class="source-title"><strong>数据源供给</strong><span>来源连接本体</span></div>
        <div class="bt-hint">⟡ 拖动节点重排 · 滚轮缩放</div>

        <svg ref="svgRef" class="graph-svg" @pointerdown="onPointerDown" @pointermove="onPointerMove" @pointerup="onPointerUp" @pointercancel="onPointerUp" @wheel.prevent="onWheel"></svg>

        <!-- Node card -->
        <aside v-if="selectedSummary" class="node-card" @click.stop>
          <div class="nc-header">
            <span class="nc-health" :style="{ background: healthColor(selectedSummary.health) }"></span>
            <span class="nc-name">{{ selectedSummary.display_name || selectedSummary.entity_type }}</span>
            <span class="nc-domain">{{ selectedSummary.domain }}</span>
          </div>
          <div class="nc-stats">
            <div class="nc-stat"><div class="num">{{ selectedSummary.counts.cognitions }}</div><div class="lbl">认知</div></div>
            <div class="nc-stat"><div class="num">{{ selectedSummary.counts.logics }}</div><div class="lbl">逻辑</div></div>
            <div class="nc-stat"><div class="num">{{ selectedSummary.counts.actions }}</div><div class="lbl">行动</div></div>
            <div class="nc-stat"><div class="num">{{ selectedSummary.counts.relations }}</div><div class="lbl">关系</div></div>
          </div>
          <ul class="nc-rels">
            <li v-for="rel in selectedSummary.top_relations" :key="`${rel.direction}-${rel.target_entity}-${rel.name}`">
              <span class="arrow">{{ rel.direction === 'incoming' ? '←' : '→' }}</span>
              {{ rel.target_entity }}
              <span class="rel-name">{{ rel.name }}</span>
            </li>
          </ul>
          <button class="cta" @click="goToWorkbench(selectedSummary.entity_type)">进入 Entity Workbench →</button>
        </aside>

        <!-- Tooltip -->
        <div v-if="tooltip.visible" class="bt-pop" :style="{ left: tooltip.x + 'px', top: tooltip.y + 'px' }">
          <b>{{ tooltip.label }}</b>
          <div class="bt-pop-meta">{{ tooltip.meta }}</div>
          <div class="bt-pop-hint">点击查看摘要 · 拖动重排</div>
        </div>
      </section>
    </section>
  </section>
</template>
<!-- SCRIPT_PLACEHOLDER -->
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { t } from '@dintal/i18n'
import { getEntitySummary, getHomeTwin } from '../api/businessMap.api'
import { BackendStateEnum } from '../types'
import type { EntitySummaryContract, HomeTwinScenarioContract } from '../types'

const router = useRouter()

// --- Refs ---
const svgRef = ref<SVGSVGElement | null>(null)
const boardRef = ref<HTMLElement | null>(null)

// --- Data ---
interface GNode { id: string; label: string; type: 'entity' | 'source'; health: string; color: string; r: number; domain: string; x: number; y: number; vx: number; vy: number; el: SVGGElement | null; cognition?: number; logic?: number; action?: number; meta?: string; rels?: Array<{ dir: string; target: string; name: string }> }
interface GLink { s: string; t: string; label: string; kind: 'rel' | 'gap' | 'source'; el: SVGLineElement | null; elt: SVGTextElement | null }

const graphNodes = ref<GNode[]>([])
const graphLinks = ref<GLink[]>([])
const scenarios = ref<HomeTwinScenarioContract[]>([])
const activeScenario = ref('')
const selectedSummary = ref<EntitySummaryContract | null>(null)
const tooltip = ref({ visible: false, x: 0, y: 0, label: '', meta: '' })

// Simulation state (not reactive for perf)
let W = 1200
let H = 700
let alpha = 0
let rafId = 0
let dragState: { node: GNode; moved: number } | null = null
let hoverNodeId: string | null = null
let view = { x: 0, y: 0, k: 1 }
let rootGroup: SVGGElement | null = null
let nodeIndex: Record<string, GNode> = {}
let neighbors: Record<string, Set<string>> = {}

const activeScenarioLabel = computed(() => {
  if (!activeScenario.value) return '全部'
  if (activeScenario.value === '_gap') return '只看有缺口'
  return scenarios.value.find((s) => s.id === activeScenario.value)?.name || ''
})

// --- Health utilities ---
function healthToColor(quality: string): string {
  if (quality === 'healthy' || quality === 'good') return '#4ade80'
  if (quality === 'degraded' || quality === 'structure_defined' || quality === 'gap') return '#fbbf24'
  if (quality === 'missing') return '#64748b'
  if (quality === 'disconnected' || quality === 'danger') return '#f87171'
  return '#94a3b8'
}

function healthColor(q?: string) { return healthToColor(q || '') }

// --- SVG helpers ---
const SVGNS = 'http://www.w3.org/2000/svg'
function svgEl<K extends keyof SVGElementTagNameMap>(tag: K, attrs: Record<string, string>): SVGElementTagNameMap[K] {
  const el = document.createElementNS(SVGNS, tag) as SVGElementTagNameMap[K]
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v)
  return el
}

// --- Build SVG DOM ---
function buildSvgDom() {
  const svg = svgRef.value
  if (!svg) return
  svg.innerHTML = ''
  svg.setAttribute('viewBox', `0 0 ${W} ${H}`)

  const defs = svgEl('defs', {})
  defs.innerHTML = `
    <marker id="bt-arrow" markerWidth="9" markerHeight="9" refX="8" refY="3.5" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L0,7 L8,3.5 z" fill="#60a5fa"/></marker>
    <marker id="bt-arrow-gap" markerWidth="9" markerHeight="9" refX="8" refY="3.5" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L0,7 L8,3.5 z" fill="#fbbf24"/></marker>
    <marker id="bt-arrow-src" markerWidth="9" markerHeight="9" refX="8" refY="3.5" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L0,7 L8,3.5 z" fill="#f59e0b"/></marker>
  `
  svg.appendChild(defs)

  // Separator line (outside root so unaffected by zoom)
  const sep = svgEl('line', { x1: '0', y1: String(H * 0.72), x2: String(W), y2: String(H * 0.72), stroke: '#334155', 'stroke-width': '1' })
  svg.appendChild(sep)

  rootGroup = svgEl('g', { class: 'bt-root' })
  const linksG = svgEl('g', { class: 'bt-links' })
  const nodesG = svgEl('g', { class: 'bt-nodes' })

  // Build links
  for (const l of graphLinks.value) {
    const stroke = l.kind === 'source' ? '#f59e0b' : l.kind === 'gap' ? '#fbbf24' : '#60a5fa'
    const marker = l.kind === 'source' ? 'url(#bt-arrow-src)' : l.kind === 'gap' ? 'url(#bt-arrow-gap)' : 'url(#bt-arrow)'
    const dash = l.kind === 'source' ? '6 4' : l.kind === 'gap' ? '8 6' : ''
    const line = svgEl('line', { stroke, 'stroke-width': l.kind === 'source' ? '0.9' : l.kind === 'gap' ? '1.2' : '1', 'stroke-dasharray': dash, 'marker-end': marker, opacity: l.kind === 'source' ? '0.32' : '0.46' })
    l.el = line
    linksG.appendChild(line)
    const txt = svgEl('text', { 'font-size': '10', fill: '#94a3b8', 'text-anchor': 'middle' })
    txt.textContent = l.label
    l.elt = txt
    linksG.appendChild(txt)
  }

  // Build nodes
  for (const n of graphNodes.value) {
    const g = svgEl('g', { class: 'bt-gnode', 'data-id': n.id })
    if (n.type === 'source') {
      const body = svgEl('path', {
        d: 'M-18,-9 C-18,-16 18,-16 18,-9 L18,10 C18,17 -18,17 -18,10 Z',
        fill: '#1e293b',
        'fill-opacity': '0.72',
        stroke: n.color,
        'stroke-opacity': '0.58',
        'stroke-width': '1.2'
      })
      const top = svgEl('ellipse', {
        cx: '0',
        cy: '-9',
        rx: '18',
        ry: '7',
        fill: '#334155',
        'fill-opacity': '0.42',
        stroke: n.color,
        'stroke-opacity': '0.62',
        'stroke-width': '1.2'
      })
      const mid = svgEl('path', {
        d: 'M-18,1 C-18,8 18,8 18,1',
        fill: 'none',
        stroke: n.color,
        'stroke-opacity': '0.28',
        'stroke-width': '1'
      })
      g.appendChild(body)
      g.appendChild(top)
      g.appendChild(mid)
    } else {
      const circle = svgEl('circle', {
        r: String(n.r),
        fill: n.color,
        'fill-opacity': '0.06',
        stroke: n.color,
        'stroke-opacity': '0.44',
        'stroke-width': '1.4'
      })
      g.appendChild(circle)
      const dot = svgEl('circle', { r: '3', cy: '-6', fill: n.color, 'fill-opacity': '0.72' })
      g.appendChild(dot)
    }
    const lb = svgEl('text', { 'font-size': n.type === 'source' ? '10' : '11', 'font-weight': '900', 'text-anchor': 'middle', 'dominant-baseline': 'middle', y: n.type === 'source' ? '27' : '2', fill: '#ffffff', style: 'fill: #ffffff !important;', 'paint-order': 'stroke', stroke: '#020617', 'stroke-width': '3', 'stroke-linejoin': 'round' })
    lb.textContent = n.label
    g.appendChild(lb)
    n.el = g as unknown as SVGGElement
    nodesG.appendChild(g)
  }

  rootGroup.appendChild(linksG)
  rootGroup.appendChild(nodesG)
  svg.appendChild(rootGroup)
  applyView()
}

// --- Simulation ---
function applyView() { if (rootGroup) rootGroup.setAttribute('transform', `translate(${view.x},${view.y}) scale(${view.k})`) }

let unmounted = false

function kick(a: number) { alpha = Math.max(alpha, a); if (!rafId && !unmounted) rafId = requestAnimationFrame(loop) }

function loop() {
  rafId = 0
  if (unmounted || !graphNodes.value.length) return
  stepSimulation()
  drawFrame()
  if (alpha > 0.01 || dragState) rafId = requestAnimationFrame(loop)
}

function stepSimulation() {
  const a = Math.min(alpha, 1)
  const N = graphNodes.value

  // Link spring
  for (const l of graphLinks.value) {
    const s = nodeIndex[l.s], t = nodeIndex[l.t]
    if (!s || !t) continue
    const dx = t.x - s.x, dy = t.y - s.y, d = Math.hypot(dx, dy) || 1
    const rest = l.kind === 'source' ? 285 : 270
    const f = (d - rest) * 0.008 * a
    // Source links: only apply horizontal force, never pull source nodes up or entity nodes down
    if (l.kind === 'source') {
      s.vx += dx / d * f * 0.3
      t.vx -= dx / d * f * 0.3
    } else {
      s.vx += dx / d * f; s.vy += dy / d * f
      t.vx -= dx / d * f; t.vy -= dy / d * f
    }
  }

  // Node repulsion + overlap
  for (let i = 0; i < N.length; i++) {
    for (let j = i + 1; j < N.length; j++) {
      const p = N[i]!, q = N[j]!
      let dx = q.x - p.x, dy = q.y - p.y, d2 = dx * dx + dy * dy
      if (d2 < 1) { dx = 0.5; dy = 0.5; d2 = 1 }
      const d = Math.sqrt(d2)
      if (d2 < 76000) {
        const f = 1900 * a / d2
        p.vx -= dx / d * f; p.vy -= dy / d * f
        q.vx += dx / d * f; q.vy += dy / d * f
      }
      const minD = p.r + q.r + 78
      if (d < minD) {
        const push = (minD - d) * 0.55 * Math.min(a * 3, 1)
        const ux = dx / d, uy = dy / d
        if (!(dragState && dragState.node === p)) { p.x -= ux * push; p.y -= uy * push }
        if (!(dragState && dragState.node === q)) { q.x += ux * push; q.y += uy * push }
      }
    }
  }

  // Y-axis layering + center gravity + damping + boundary
  const sourceMinY = H * 0.72 + 34
  const sourceMaxY = H - 40
  const entityMaxY = H * 0.72 - 48
  for (const n of N) {
    if (dragState && dragState.node === n) { n.vx = 0; n.vy = 0; continue }
    const targetY = n.type === 'source' ? H - 95 : 260
    n.vx += (W / 2 - n.x) * 0.0015 * a
    n.vy += (targetY - n.y) * 0.002 * a
    n.x += n.vx *= 0.86
    n.y += n.vy *= 0.86
    // Hard clamp: sources stay in bottom band, entities stay in top band
    if (n.type === 'source') {
      n.y = Math.max(sourceMinY, Math.min(sourceMaxY, n.y))
      n.vy = 0
    }
    if (n.type === 'entity') {
      if (n.y > entityMaxY) { n.y = entityMaxY; n.vy = Math.min(0, n.vy) }
      if (n.y < 60) { n.y = 60; n.vy = Math.max(0, n.vy) }
    }
    // Horizontal boundary
    n.x = Math.max(40, Math.min(W - 40, n.x))
    // NaN guard
    if (Number.isNaN(n.x) || Number.isNaN(n.y)) { n.x = W / 2; n.y = n.type === 'source' ? H - 95 : 260; n.vx = 0; n.vy = 0 }
  }

  alpha *= dragState ? 1 : 0.965
}

function drawFrame() {
  for (const l of graphLinks.value) {
    const s = nodeIndex[l.s], t = nodeIndex[l.t]
    if (!s || !t || !l.el || !l.elt) continue
    // Shorten line to stop at node border
    const dx = t.x - s.x, dy = t.y - s.y, d = Math.hypot(dx, dy) || 1
    const ux = dx / d, uy = dy / d
    const x1 = s.x + ux * s.r, y1 = s.y + uy * s.r
    const x2 = t.x - ux * t.r, y2 = t.y - uy * t.r
    l.el.setAttribute('x1', x1.toFixed(1)); l.el.setAttribute('y1', y1.toFixed(1))
    l.el.setAttribute('x2', x2.toFixed(1)); l.el.setAttribute('y2', y2.toFixed(1))
    l.elt.setAttribute('x', ((s.x + t.x) / 2).toFixed(1))
    l.elt.setAttribute('y', ((s.y + t.y) / 2 - 5).toFixed(1))
  }
  for (const n of graphNodes.value) {
    if (n.el) n.el.setAttribute('transform', `translate(${n.x.toFixed(1)},${n.y.toFixed(1)})`)
  }
}

// --- Interaction ---
function svgPoint(ev: PointerEvent | WheelEvent): { x: number; y: number; px: number; py: number } {
  const board = boardRef.value
  if (!board) return { x: 0, y: 0, px: 0, py: 0 }
  const r = board.getBoundingClientRect()
  const sx = W / r.width, sy = H / r.height
  const px = (ev.clientX - r.left) * sx, py = (ev.clientY - r.top) * sy
  return { x: (px - view.x) / view.k, y: (py - view.y) / view.k, px, py }
}

function onPointerDown(ev: PointerEvent) {
  const target = (ev.target as SVGElement).closest('.bt-gnode') as SVGGElement | null
  if (target) {
    const id = target.getAttribute('data-id') || ''
    const node = nodeIndex[id]
    if (node) {
      dragState = { node, moved: 0 }
      target.classList.add('dragging')
      kick(0.7)
      hideTooltip()
      try { svgRef.value?.setPointerCapture(ev.pointerId) } catch { /* noop */ }
    }
  }
}

function onPointerMove(ev: PointerEvent) {
  if (dragState) {
    const pt = svgPoint(ev)
    const n = dragState.node
    const sourceMinY = H * 0.72 + 34
    const entityMaxY = H * 0.72 - 48
    dragState.moved += Math.abs(pt.x - n.x) + Math.abs(pt.y - n.y)
    n.x = pt.x
    n.y = n.type === 'source' ? Math.max(sourceMinY, pt.y) : n.type === 'entity' ? Math.min(entityMaxY, pt.y) : pt.y
    n.vx = 0; n.vy = 0
    kick(0.5)
  } else {
    const target = (ev.target as SVGElement).closest('.bt-gnode') as SVGGElement | null
    const id = target?.getAttribute('data-id') || null
    setHover(id, ev)
  }
}

function onPointerUp() {
  if (dragState) {
    dragState.node.el?.classList.remove('dragging')
    if (dragState.moved < 5) void selectNode(dragState.node)
    dragState = null
    kick(0.2)
  }
}

function onWheel(ev: WheelEvent) {
  const pt = svgPoint(ev)
  const k2 = Math.max(0.38, Math.min(2.6, view.k * Math.exp(-ev.deltaY * 0.0016)))
  view.x = pt.px - pt.x * k2
  view.y = pt.py - pt.y * k2
  view.k = k2
  applyView()
}

// --- Hover ---
function setHover(id: string | null, ev?: PointerEvent) {
  if (hoverNodeId === id) {
    if (id && ev) positionTooltip(ev)
    return
  }
  hoverNodeId = id
  if (!id) {
    for (const n of graphNodes.value) n.el?.classList.remove('dim', 'pop')
    for (const l of graphLinks.value) { l.el?.classList.remove('dim', 'lit'); l.elt?.classList.remove('dim') }
    hideTooltip()
    return
  }
  const nb = neighbors[id] || new Set<string>()
  for (const n of graphNodes.value) {
    const on = n.id === id || nb.has(n.id)
    n.el?.classList.toggle('dim', !on)
    n.el?.classList.toggle('pop', n.id === id)
  }
  for (const l of graphLinks.value) {
    const adj = l.s === id || l.t === id
    l.el?.classList.toggle('dim', !adj)
    l.el?.classList.toggle('lit', adj)
    l.elt?.classList.toggle('dim', !adj)
  }
  const node = nodeIndex[id]
  if (node && ev) showTooltip(node, ev)
}

function showTooltip(node: GNode, ev: PointerEvent) {
  const board = boardRef.value
  if (!board) return
  const r = board.getBoundingClientRect()
  tooltip.value = {
    visible: true,
    x: ev.clientX - r.left + 14,
    y: ev.clientY - r.top + 12,
    label: node.label,
    meta: node.type === 'source' ? (node.meta || '') : `${node.domain} · ${node.health}`
  }
}

function positionTooltip(ev: PointerEvent) {
  const board = boardRef.value
  if (!board || !tooltip.value.visible) return
  const r = board.getBoundingClientRect()
  tooltip.value.x = ev.clientX - r.left + 14
  tooltip.value.y = ev.clientY - r.top + 12
}

function hideTooltip() { tooltip.value.visible = false }

// --- Node card ---
async function selectNode(node: GNode) {
  if (node.type !== 'entity') return
  selectedSummary.value = null
  try {
    const res = await getEntitySummary(node.id)
    if (res.state === BackendStateEnum.Ready && res.data) {
      selectedSummary.value = res.data
    } else {
      selectedSummary.value = {
        entity_type: node.id, display_name: node.label, domain: node.domain, health: node.health,
        counts: { cognitions: node.cognition || 0, logics: node.logic || 0, actions: node.action || 0, relations: 0, instances: 0 },
        top_relations: node.rels?.map((r) => ({ direction: r.dir === '←' ? 'incoming' as const : 'outgoing' as const, target_entity: r.target, name: r.name })) || [],
        gaps: []
      }
    }
  } catch { /* prevent app crash */ }
}

function goToWorkbench(entityType: string) { router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } }) }

// --- Data loading ---
async function loadData() {
  try {
    const res = await getHomeTwin()
    if (res.state !== BackendStateEnum.Ready || !res.data) return
    const d = res.data
    scenarios.value = d.scenarios || []

  const gNodes: GNode[] = []
  const gLinks: GLink[] = []

  // Entity nodes
  for (let i = 0; i < (d.nodes || []).length; i++) {
    const n = d.nodes![i]!
    const angle = i * 2.399 + 0.25
    const rr = 260 + Math.sqrt(i + 1) * 58
    gNodes.push({
      id: n.id, label: n.label, type: 'entity', health: n.quality || 'missing',
      color: healthToColor(n.quality || 'missing'), r: Math.min(30, Math.max(20, 18 + (n.property_count || 0) * 0.8)),
      domain: n.domain || '', x: W / 2 + Math.cos(angle) * rr, y: 255 + Math.sin(angle) * rr * 0.68,
      vx: 0, vy: 0, el: null, cognition: n.property_count, logic: 0, action: 0
    })
  }

  // Source nodes
  const srcList = d.sources || []
  for (let i = 0; i < srcList.length; i++) {
    const s = srcList[i]!
    const angle = i * 2.399 + 0.25
    const rr = 360
    gNodes.push({
      id: s.id, label: s.name, type: 'source', health: s.health || 'healthy',
      color: s.health === 'disconnected' ? '#f87171' : s.health === 'gap' ? '#fbbf24' : '#f59e0b',
      r: 16, domain: '', x: W / 2 + Math.cos(angle) * rr, y: H - 105 + Math.sin(angle) * rr * 0.68,
      vx: 0, vy: 0, el: null, meta: s.primary_feed ? `feeds ${s.primary_feed}` : ''
    })
  }

  // Entity-entity edges
  for (const e of d.edges || []) {
    gLinks.push({ s: e.source, t: e.target, label: e.label || '', kind: e.quality === 'gap' ? 'gap' : 'rel', el: null, elt: null })
  }

  // Source-entity feed links
  const entityIds = new Set(gNodes.filter((n) => n.type === 'entity').map((n) => n.id))
  for (const s of d.sources || []) {
    const covered = s.covered_entity_types || []
    if (covered.length > 0) {
      for (const entityId of covered) {
        if (entityIds.has(entityId)) {
          gLinks.push({ s: s.id, t: entityId, label: '', kind: 'source', el: null, elt: null })
        }
      }
    } else if (s.primary_feed && entityIds.has(s.primary_feed)) {
      gLinks.push({ s: s.id, t: s.primary_feed, label: '供给', kind: 'source', el: null, elt: null })
    }
  }

  graphNodes.value = gNodes
  graphLinks.value = gLinks

  // Build indices
  nodeIndex = Object.fromEntries(gNodes.map((n) => [n.id, n]))
  neighbors = {}
  for (const l of gLinks) {
    if (!neighbors[l.s]) neighbors[l.s] = new Set()
    if (!neighbors[l.t]) neighbors[l.t] = new Set()
    neighbors[l.s]!.add(l.t)
    neighbors[l.t]!.add(l.s)
  }

  await nextTick()
  const board = boardRef.value
  if (board) { W = Math.max(board.clientWidth || 0, 900); H = 700 }
  buildSvgDom()
  kick(1)
  } catch { /* prevent app crash on data load */ }
}

onMounted(() => { unmounted = false; void loadData() })
onBeforeUnmount(() => { unmounted = true; if (rafId) { cancelAnimationFrame(rafId); rafId = 0 } })
</script>
<!-- STYLE_PLACEHOLDER -->
<style lang="scss" scoped>
.business-twin-page {
  --ink: #e2e8f0;
  --muted: #94a3b8;
  --faint: #64748b;
  --paper: #0f172a;
  --paper-2: #0a0f18;
  --panel: #1e293b;
  --line: #334155;
  --line-soft: #1e293b;
  --grid: rgba(148, 163, 184, 0.06);
  --graph: #60a5fa;
  --source: #f59e0b;
  --good: #4ade80;
  --gap: #fbbf24;
  --missing: #64748b;
  --danger: #f87171;
  color: var(--ink);
}

.twin-header { display: grid; grid-template-columns: 1fr 260px; gap: 28px; padding: 22px 34px 16px; border-bottom: 1px solid var(--line-soft); background: rgba(15, 23, 42, 0.55); align-items: center; }
.header-left { min-width: 0; }
.eyebrow { color: var(--muted); font-size: 12px; font-weight: 900; letter-spacing: 0.22em; text-transform: uppercase; }
.twin-title { margin: 4px 0 5px; color: var(--graph); font-family: Georgia, serif; font-size: clamp(22px, 2.6vw, 30px); line-height: 1.05; letter-spacing: -0.03em; em { color: var(--gap); font-weight: 400; } }
.twin-subtitle { max-width: 900px; margin: 0; color: var(--muted); font-size: 13px; line-height: 1.5; }
.header-right { display: grid; align-content: start; }
.mp-entry { display: flex; align-items: center; gap: 12px; border: 1px solid #2563eb; border-radius: 16px; padding: 14px 16px; background: linear-gradient(135deg, #2563eb 0%, #1d4ed8 100%); color: #f1f5f9; box-shadow: 0 14px 32px rgba(37, 99, 235, 0.30); text-decoration: none; transition: transform 0.15s ease, box-shadow 0.15s ease;
  &:hover { transform: translateY(-2px); box-shadow: 0 18px 40px rgba(37, 99, 235, 0.40); }
  .mp-icon { flex: 0 0 auto; font-size: 24px; line-height: 1; }
  .mp-body { flex: 1 1 auto; min-width: 0; display: flex; flex-direction: column; gap: 2px; }
  .mp-title { font-size: 15px; font-weight: 900; letter-spacing: -0.01em; }
  .mp-sub { color: rgba(241, 245, 249, 0.65); font-size: 11px; line-height: 1.4; }
  .mp-arrow { flex: 0 0 auto; color: rgba(241, 245, 249, 0.5); font-size: 22px; font-weight: 700; line-height: 1; }
}

.page-body { padding: 22px 28px 30px; }

.scenario-layer { border: 1px solid var(--line); border-radius: 24px; padding: 16px 18px; background: var(--panel); }
.layer-title { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 12px; strong { color: var(--graph); font-family: Georgia, serif; font-size: 24px; letter-spacing: -0.04em; } span { color: var(--muted); font-size: 12px; font-weight: 800; letter-spacing: 0.12em; text-transform: uppercase; } }
.chips { display: flex; flex-wrap: wrap; gap: 10px; }
.chip { border: 1px solid var(--line); border-radius: 999px; padding: 9px 14px; background: var(--panel); color: var(--ink); font-size: 13px; font-weight: 800; cursor: pointer; transition: all 0.12s; &:hover { border-color: var(--graph); } &.strong { background: var(--graph); color: var(--paper-2); border-color: var(--graph); } }
.scenario-empty { color: var(--faint); font-size: 12px; }

/* Graph board */
.graph-board { position: relative; min-height: 700px; margin-top: 16px; border: 1px solid var(--line); border-radius: 30px; background: var(--paper-2); overflow: hidden; }
.graph-title, .source-title { position: absolute; left: 26px; z-index: 4; display: flex; align-items: baseline; gap: 10px; pointer-events: none; }
.graph-title { top: 22px; strong { color: var(--graph); font-family: Georgia, serif; font-size: 26px; letter-spacing: -0.04em; } span { color: var(--muted); font-size: 12px; font-weight: 900; letter-spacing: 0.12em; text-transform: uppercase; } }
.source-title { bottom: 160px; strong { color: var(--source); font-family: Georgia, serif; font-size: 26px; letter-spacing: -0.04em; } span { color: var(--muted); font-size: 12px; font-weight: 900; letter-spacing: 0.12em; text-transform: uppercase; } }
.bt-hint { position: absolute; top: 22px; right: 28px; z-index: 4; padding: 8px 14px; border: 1px dashed var(--line); border-radius: 18px; background: var(--panel); color: var(--muted); font-size: 12px; pointer-events: none; }

/* SVG */
.graph-svg { position: absolute; inset: 0; width: 100%; height: 100%; z-index: 2; cursor: grab; &:active { cursor: grabbing; } }

/* SVG node states (applied via JS classList) */
:deep(.bt-gnode) { cursor: pointer; transition: opacity 0.2s, filter 0.2s; }
:deep(.bt-gnode.dim) { opacity: 0.2; filter: grayscale(0.6); }
:deep(.bt-gnode.pop) { filter: saturate(1.2) brightness(1.05); }
:deep(.bt-gnode.dragging) { cursor: grabbing; }
:deep(.bt-glink.dim) { opacity: 0.1; }
:deep(.bt-glink.lit) { stroke-width: 3 !important; }
:deep(.bt-glabel-edge.dim) { opacity: 0.1; }

/* Node card */
.node-card { position: absolute; right: 28px; top: 268px; z-index: 8; width: 320px; border: 1px solid var(--line); border-radius: 20px; padding: 20px; background: var(--panel); box-shadow: 0 24px 70px rgba(0, 0, 0, 0.45); backdrop-filter: blur(14px); }
.nc-header { display: flex; align-items: center; gap: 10px; margin-bottom: 14px; }
.nc-health { width: 10px; height: 10px; border-radius: 50%; flex-shrink: 0; }
.nc-name { font-family: Georgia, serif; font-size: 20px; font-weight: 700; letter-spacing: -0.03em; color: var(--ink); }
.nc-domain { margin-left: auto; font-size: 11px; color: var(--muted); background: var(--line-soft); padding: 3px 8px; border-radius: 6px; }
.nc-stats { display: flex; gap: 6px; margin-bottom: 14px; }
.nc-stat { flex: 1; text-align: center; padding: 8px 4px; border-radius: 10px; background: var(--line-soft); border: 1px solid var(--line); .num { font-size: 18px; font-weight: 900; color: var(--ink); } .lbl { font-size: 9px; color: var(--muted); margin-top: 2px; } }
.nc-rels { list-style: none; margin: 0 0 14px; padding: 0; display: grid; gap: 6px; li { display: flex; align-items: center; gap: 8px; padding: 7px 10px; border-radius: 10px; background: var(--line-soft); font-size: 12px; color: var(--ink); } .arrow { color: var(--graph); font-weight: 700; } .rel-name { color: var(--muted); margin-left: auto; font-size: 10px; } }
.cta { margin-top: 13px; border: 0; border-radius: 999px; padding: 11px 15px; background: var(--graph); color: var(--paper-2); font-weight: 900; cursor: pointer; width: 100%; transition: opacity 0.12s; &:hover { opacity: 0.9; } }

/* Tooltip */
.bt-pop { position: absolute; z-index: 10; padding: 10px 14px; border: 1px solid var(--line); border-radius: 12px; background: var(--panel); box-shadow: 0 12px 34px rgba(0, 0, 0, 0.45); backdrop-filter: blur(10px); pointer-events: none; b { font-size: 13px; color: var(--graph); } }
.bt-pop-meta { color: var(--muted); font-size: 11px; margin-top: 3px; }
.bt-pop-hint { color: var(--muted); font-size: 10px; margin-top: 5px; }

@media (max-width: 1100px) {
  .twin-header { grid-template-columns: 1fr; }
  .graph-board { min-width: 1080px; }
  .page-body { overflow-x: auto; }
}
</style>
