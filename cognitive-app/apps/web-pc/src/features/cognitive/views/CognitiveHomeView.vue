<template>
  <section class="business-twin-page">
    <header class="twin-header">
      <section class="header-left">
        <div class="eyebrow">Scenario · Ontology Graph · Data Source</div>
        <h1 class="twin-title">Dintal <em>Business Twin</em></h1>
        <p class="twin-subtitle">企业业务孪生首页：通过业务场景筛选中间业务本体图谱，并在底层展示数据源对本体节点的供给关系。</p>
      </section>
      <aside class="header-right">
        <div class="search-box">⌕ 搜索业务对象 / 数据源...</div>
        <div class="metrics-row">
          <div class="metric"><strong>{{ metrics.healthy }}</strong><span>正常</span></div>
          <div class="metric"><strong>{{ metrics.gap }}</strong><span>有缺口</span></div>
          <div class="metric"><strong>{{ metrics.missing }}</strong><span>待配置</span></div>
        </div>
      </aside>
    </header>

    <section class="page-body">
      <section class="scenario-layer">
        <div class="layer-title">
          <strong>业务场景</strong>
          <span>{{ activeScenarioLabel }}</span>
        </div>
        <div class="chips">
          <span :class="['chip', { strong: !activeScenario }]" @click="activeScenario = ''">全部</span>
          <span
            v-for="sc in scenarios"
            :key="sc.id"
            :class="['chip', { strong: activeScenario === sc.id }]"
            @click="activeScenario = sc.id">{{ sc.name }}</span>
          <span :class="['chip', { strong: activeScenario === '_gap' }]" @click="activeScenario = '_gap'">只看有缺口</span>
        </div>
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

const metrics = computed(() => {
  let healthy = 0, gap = 0, missing = 0
  for (const n of graphNodes.value) {
    if (n.type !== 'entity') continue
    if (n.health === 'healthy' || n.health === 'good') healthy++
    else if (n.health === 'structure_defined' || n.health === 'degraded' || n.health === 'gap') gap++
    else missing++
  }
  return { healthy, gap, missing }
})

// --- Health utilities ---
function healthToColor(quality: string): string {
  if (quality === 'healthy' || quality === 'good') return '#16a074'
  if (quality === 'degraded' || quality === 'structure_defined' || quality === 'gap') return '#d89a25'
  if (quality === 'missing') return '#8d948c'
  if (quality === 'disconnected' || quality === 'danger') return '#bd604f'
  return '#64756f'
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
    <marker id="bt-arrow" markerWidth="9" markerHeight="9" refX="8" refY="3.5" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L0,7 L8,3.5 z" fill="rgba(13,76,64,.62)"/></marker>
    <marker id="bt-arrow-gap" markerWidth="9" markerHeight="9" refX="8" refY="3.5" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L0,7 L8,3.5 z" fill="rgba(216,154,37,.76)"/></marker>
    <marker id="bt-arrow-src" markerWidth="9" markerHeight="9" refX="8" refY="3.5" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L0,7 L8,3.5 z" fill="rgba(123,76,44,.22)"/></marker>
  `
  svg.appendChild(defs)

  // Separator line (outside root so unaffected by zoom)
  const sep = svgEl('line', { x1: '0', y1: String(H * 0.72), x2: String(W), y2: String(H * 0.72), stroke: 'rgba(123,76,44,.18)', 'stroke-width': '1' })
  svg.appendChild(sep)

  rootGroup = svgEl('g', { class: 'bt-root' })
  const linksG = svgEl('g', { class: 'bt-links' })
  const nodesG = svgEl('g', { class: 'bt-nodes' })

  // Build links
  for (const l of graphLinks.value) {
    const stroke = l.kind === 'source' ? 'rgba(123,76,44,.22)' : l.kind === 'gap' ? 'rgba(216,154,37,.78)' : 'rgba(13,76,64,.58)'
    const marker = l.kind === 'source' ? 'url(#bt-arrow-src)' : l.kind === 'gap' ? 'url(#bt-arrow-gap)' : 'url(#bt-arrow)'
    const dash = l.kind === 'source' ? '6 4' : l.kind === 'gap' ? '8 6' : ''
    const line = svgEl('line', { stroke, 'stroke-width': l.kind === 'source' ? '1.2' : l.kind === 'gap' ? '2.2' : '2', 'stroke-dasharray': dash, 'marker-end': marker })
    l.el = line
    linksG.appendChild(line)
    const txt = svgEl('text', { 'font-size': '10', fill: '#66756f', 'text-anchor': 'middle' })
    txt.textContent = l.label
    l.elt = txt
    linksG.appendChild(txt)
  }

  // Build nodes
  for (const n of graphNodes.value) {
    const g = svgEl('g', { class: 'bt-gnode', 'data-id': n.id })
    const circle = svgEl('circle', {
      r: String(n.r),
      fill: n.type === 'source' ? '#fffaf0' : n.color,
      'fill-opacity': n.type === 'source' ? '0.95' : '0.18',
      stroke: n.color,
      'stroke-width': n.type === 'source' ? '2' : '3'
    })
    g.appendChild(circle)
    if (n.type === 'entity') {
      const dot = svgEl('circle', { r: '4', cy: '-6', fill: n.color })
      g.appendChild(dot)
    }
    const lb = svgEl('text', { 'font-size': n.type === 'source' ? '10' : '11', 'font-weight': '800', 'text-anchor': 'middle', y: String(n.r + 13) })
    lb.textContent = n.label
    g.appendChild(lb)
    if (n.type === 'entity') {
      const meta = svgEl('text', { 'font-size': '8', 'text-anchor': 'middle', y: String(n.r + 24), fill: n.color })
      meta.textContent = n.health === 'healthy' ? '● 正常' : n.health === 'gap' || n.health === 'degraded' || n.health === 'structure_defined' ? '△ 有缺口' : n.health === 'missing' ? '! 待配置' : '0 实例'
      g.appendChild(meta)
    }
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
      color: s.health === 'disconnected' ? '#bd604f' : s.health === 'gap' ? '#d89a25' : '#7b4c2c',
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
.business-twin-page { color: #10221e; }

.twin-header { display: grid; grid-template-columns: 1fr 430px; gap: 28px; padding: 28px 34px 18px; border-bottom: 1px solid rgba(16, 34, 30, 0.13); background: rgba(255, 255, 255, 0.24); }
.header-left { min-width: 0; }
.eyebrow { color: #66756f; font-size: 12px; font-weight: 900; letter-spacing: 0.22em; text-transform: uppercase; }
.twin-title { margin: 8px 0 9px; color: #0d4c40; font-family: Georgia, serif; font-size: clamp(38px, 5vw, 70px); line-height: 0.94; letter-spacing: -0.06em; em { color: #d89a25; font-weight: 400; } }
.twin-subtitle { max-width: 900px; margin: 0; color: #66756f; font-size: 16px; line-height: 1.65; }
.header-right { display: grid; gap: 11px; align-content: start; }
.search-box { border: 1px solid rgba(13, 76, 64, 0.23); border-radius: 999px; padding: 13px 17px; background: rgba(255, 255, 255, 0.70); color: #66756f; box-shadow: 0 10px 28px rgba(16, 34, 30, 0.07); cursor: pointer; }
.metrics-row { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
.metric { border: 1px solid rgba(16, 34, 30, 0.12); border-radius: 16px; padding: 11px 13px; background: rgba(255, 255, 255, 0.48); strong { display: block; font-size: 24px; line-height: 1; } span { color: #66756f; font-size: 12px; } }

.page-body { padding: 22px 28px 30px; }

.scenario-layer { border: 1px solid rgba(51, 65, 102, 0.16); border-radius: 24px; padding: 16px 18px; background: rgba(255, 255, 255, 0.42); box-shadow: 0 16px 42px rgba(16, 34, 30, 0.08); }
.layer-title { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 12px; strong { color: #334166; font-family: Georgia, serif; font-size: 24px; letter-spacing: -0.04em; } span { color: #66756f; font-size: 12px; font-weight: 800; letter-spacing: 0.12em; text-transform: uppercase; } }
.chips { display: flex; flex-wrap: wrap; gap: 10px; }
.chip { border: 1px solid rgba(16, 34, 30, 0.14); border-radius: 999px; padding: 9px 14px; background: rgba(255, 255, 255, 0.62); color: #10221e; font-size: 13px; font-weight: 800; cursor: pointer; transition: all 0.12s; &:hover { border-color: #334166; } &.strong { background: #334166; color: #fff8e9; border-color: #334166; } }

/* Graph board */
.graph-board { position: relative; min-height: 700px; margin-top: 16px; border: 1px solid rgba(16, 34, 30, 0.12); border-radius: 30px; background: linear-gradient(180deg, rgba(13, 76, 64, 0.055) 0% 72%, rgba(123, 76, 44, 0.06) 72% 100%), rgba(255, 255, 255, 0.28); box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.55), 0 24px 68px rgba(16, 34, 30, 0.10); overflow: hidden; }
.graph-title, .source-title { position: absolute; left: 26px; z-index: 4; display: flex; align-items: baseline; gap: 10px; pointer-events: none; }
.graph-title { top: 22px; strong { color: #0d4c40; font-family: Georgia, serif; font-size: 26px; letter-spacing: -0.04em; } span { color: #66756f; font-size: 12px; font-weight: 900; letter-spacing: 0.12em; text-transform: uppercase; } }
.source-title { bottom: 160px; strong { color: #7b4c2c; font-family: Georgia, serif; font-size: 26px; letter-spacing: -0.04em; } span { color: #66756f; font-size: 12px; font-weight: 900; letter-spacing: 0.12em; text-transform: uppercase; } }
.bt-hint { position: absolute; top: 22px; right: 28px; z-index: 4; padding: 8px 14px; border: 1px dashed rgba(16, 34, 30, 0.18); border-radius: 18px; background: rgba(255, 255, 255, 0.55); color: #66756f; font-size: 12px; pointer-events: none; }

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
.node-card { position: absolute; right: 28px; top: 268px; z-index: 8; width: 320px; border: 1px solid rgba(13, 76, 64, 0.18); border-radius: 20px; padding: 20px; background: rgba(255, 250, 238, 0.92); box-shadow: 0 24px 70px rgba(16, 34, 30, 0.17); backdrop-filter: blur(14px); }
.nc-header { display: flex; align-items: center; gap: 10px; margin-bottom: 14px; }
.nc-health { width: 10px; height: 10px; border-radius: 50%; flex-shrink: 0; }
.nc-name { font-family: Georgia, serif; font-size: 20px; font-weight: 700; letter-spacing: -0.03em; }
.nc-domain { margin-left: auto; font-size: 11px; color: #66756f; background: rgba(13, 76, 64, 0.06); padding: 3px 8px; border-radius: 6px; }
.nc-stats { display: flex; gap: 6px; margin-bottom: 14px; }
.nc-stat { flex: 1; text-align: center; padding: 8px 4px; border-radius: 10px; background: rgba(255, 255, 255, 0.7); border: 1px solid rgba(13, 76, 64, 0.18); .num { font-size: 18px; font-weight: 900; } .lbl { font-size: 9px; color: #66756f; margin-top: 2px; } }
.nc-rels { list-style: none; margin: 0 0 14px; padding: 0; display: grid; gap: 6px; li { display: flex; align-items: center; gap: 8px; padding: 7px 10px; border-radius: 10px; background: rgba(255, 255, 255, 0.56); font-size: 12px; } .arrow { color: #0d4c40; font-weight: 700; } .rel-name { color: #66756f; margin-left: auto; font-size: 10px; } }
.cta { margin-top: 13px; border: 0; border-radius: 999px; padding: 11px 15px; background: #0d4c40; color: #fff8e9; font-weight: 900; cursor: pointer; width: 100%; transition: opacity 0.12s; &:hover { opacity: 0.9; } }

/* Tooltip */
.bt-pop { position: absolute; z-index: 10; padding: 10px 14px; border: 1px solid rgba(16, 34, 30, 0.18); border-radius: 12px; background: rgba(255, 250, 238, 0.92); box-shadow: 0 12px 34px rgba(16, 34, 30, 0.14); backdrop-filter: blur(10px); pointer-events: none; b { font-size: 13px; color: #0d4c40; } }
.bt-pop-meta { color: #66756f; font-size: 11px; margin-top: 3px; }
.bt-pop-hint { color: #66756f; font-size: 10px; margin-top: 5px; }

@media (max-width: 1100px) {
  .twin-header { grid-template-columns: 1fr; }
  .graph-board { min-width: 1080px; }
  .page-body { overflow-x: auto; }
}
</style>
