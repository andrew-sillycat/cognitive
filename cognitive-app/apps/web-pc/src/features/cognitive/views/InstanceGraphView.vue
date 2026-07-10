<template>
  <section class="ig-page">
    <CognitivePageHeader
      class="ig-page-header"
      :title="t('cognitive.nav.instanceGraph')"
      subtitle="本体 + 实例 + 属性值 — 力导向知识图谱" />
    <div class="ig-header">
      <div class="ig-filters">
        <input v-model="filterQ" class="ig-input" placeholder="图内搜索" @input="applyFilters">
        <select v-model="filterDomain" class="ig-select" @change="reloadGraph">
          <option value="all">全部认知域</option>
          <option v-for="d in domains" :key="d.name" :value="d.name">{{ d.name }}</option>
        </select>
        <select v-model="filterRelation" class="ig-select relation-select" @change="reloadGraph">
          <option value="all">全部关系</option>
          <option v-for="r in relationFilters" :key="r.key" :value="r.key">{{ r.label }} · {{ r.count }}</option>
        </select>
        <select v-model="filterLevel" class="ig-select" @change="applyFilters">
          <option value="all">全部层级</option>
          <option value="onto">本体</option>
          <option value="inst">实体实例</option>
          <option value="asset">文件集</option>
          <option value="prop">属性值</option>
        </select>
        <select v-model.number="graphLimit" class="ig-select limit-select" @change="reloadGraph">
          <option :value="50">50</option>
          <option :value="80">80</option>
          <option :value="120">120</option>
        </select>
        <button class="timeline-entry" type="button" disabled title="缺少 timeline 事件读取接口">查看 timeline</button>
      </div>
    </div>

    <div class="ig-content">
      <!-- Left detail panel -->
      <aside class="ig-detail">
        <div v-if="graphError" class="nd-empty">{{ graphError }}</div>
        <div v-else-if="isGraphLoading" class="nd-empty">⬢<br><br>实例图谱加载中...</div>
        <div v-else-if="!selectedNode" class="nd-empty">⬢<br><br>点击图谱节点<br>查看 360° 视图</div>
        <template v-else>
          <!-- Onto detail -->
          <template v-if="selectedNode.type === 'onto'">
            <div class="nd-header"><span class="nd-type onto">本体</span><h3>{{ selectedNode.label }}</h3><div class="nd-sub">{{ selectedNode.description }} · {{ selectedNode.domain }}</div></div>
            <div class="nd-section"><h4>统计</h4>
              <div class="nd-prop"><span class="pk">实例数</span><span class="pv">{{ selectedNode.instance_count ?? 0 }}</span></div>
              <div class="nd-prop"><span class="pk">认知定义</span><span class="pv">{{ selectedNode.cognition_count ?? 0 }}</span></div>
              <div class="nd-prop"><span class="pk">技术名</span><span class="pv">{{ selectedNode.api_name || selectedNode.id }}</span></div>
            </div>
            <button class="nd-cta" @click="goToWorkbench(selectedNode.api_name || selectedNode.label)">进入 Entity Workbench →</button>
          </template>
          <!-- Instance detail -->
          <template v-else-if="selectedNode.type === 'inst'">
            <div class="nd-header"><span class="nd-type inst">实体实例</span><h3>{{ selectedNode.label }}</h3><div class="nd-sub">{{ selectedNode.full_name }}</div>
              <div class="nd-sub node-meta"><span :class="['health-dot', healthDotClass(selectedNode.health)]"></span>{{ selectedNode.quality }} · {{ selectedNode.entity_type }} · 健康度 {{ selectedNode.health }}%</div>
            </div>
            <div class="nd-section"><h4>实例标识</h4>
              <div class="nd-prop"><span class="pk">instance_id</span><span class="pv">{{ selectedNode.instance_id || '—' }}</span></div>
              <div class="nd-prop"><span class="pk">entity_type_key</span><span class="pv">{{ selectedNode.entity_type_key || '—' }}</span></div>
            </div>
            <div v-if="selectedNode.properties?.length" class="nd-section"><h4>当前有效认知 ({{ selectedNode.properties.length }})</h4>
              <div v-for="p in selectedNode.properties" :key="p.key" class="nd-prop"><span class="pk">{{ p.key }}</span><span :class="['pv', { warn: p.is_warning }]">{{ p.value }}</span></div>
            </div>
            <div v-if="selectedNode.relations?.length" class="nd-section"><h4>当前有效关系 ({{ selectedNode.relations.length }})</h4>
              <ul class="nd-rels"><li v-for="r in selectedNode.relations" :key="`${r.direction}-${r.target}-${r.name}`"><span class="dir">{{ r.direction === 'incoming' ? '←' : r.direction === 'bidirectional' ? '↔' : '→' }}</span>{{ r.target }}<span class="rname">{{ r.name }}</span></li></ul>
            </div>
          </template>
          <!-- Prop detail -->
          <template v-else-if="selectedNode.type === 'prop'">
            <div class="nd-header"><span class="nd-type prop">属性值</span><h3>{{ selectedNode.property_key }}</h3><div class="nd-sub">归属: {{ selectedNode.owner_label }}</div></div>
            <div class="nd-section"><h4>详情</h4>
              <div class="nd-prop"><span class="pk">当前值</span><span class="pv">{{ selectedNode.value }}</span></div>
              <div class="nd-prop"><span class="pk">来源</span><span class="pv">{{ selectedNode.source }}</span></div>
              <div class="nd-prop"><span class="pk">置信度</span><span class="pv">{{ ((selectedNode.confidence ?? 0) * 100).toFixed(0) }}%</span></div>
              <div class="nd-prop"><span class="pk">状态</span><span class="pv"><span :class="['health-dot', selectedNode.quality === 'verified' ? 'good' : 'warn']"></span>{{ selectedNode.quality }}</span></div>
            </div>
          </template>
          <!-- Asset detail -->
          <template v-else-if="selectedNode.type === 'asset'">
            <div class="nd-header"><span class="nd-type asset">文件集属性 · asset_set</span><h3>{{ selectedNode.label }}</h3><div class="nd-sub">归属: {{ selectedNode.owner_label }} · {{ selectedNode.media_type }} · 覆盖 {{ selectedNode.coverage }}</div></div>
            <div class="nd-section"><h4>文件集 Schema</h4>
              <div class="nd-prop"><span class="pk">属性名</span><span class="pv">{{ selectedNode.property_key }}</span></div>
              <div class="nd-prop"><span class="pk">必需标签</span><span class="pv">{{ selectedNode.required_tags?.join('、') }}</span></div>
              <div class="nd-prop"><span class="pk">覆盖率</span><span class="pv">{{ selectedNode.coverage }}</span></div>
            </div>
            <div v-if="selectedNode.files?.length" class="nd-section"><h4>文件清单 ({{ selectedNode.files.length }})</h4>
              <div class="asset-preview">
                <div v-for="f in selectedNode.files" :key="f.tag" class="asset-item">
                  <span class="asset-thumb">{{ selectedNode.media_type === 'image' ? '🖼️' : selectedNode.media_type === 'audio' ? '🎙️' : '📄' }}</span>
                  <span><b>{{ f.tag }}</b><br><span class="asset-status">{{ f.name }} · {{ f.status }}</span></span>
                </div>
              </div>
              <div class="nd-gap">预览和下载需要后端提供 preview_url / download-url，本期不伪造入口。</div>
            </div>
          </template>
        </template>
      </aside>

      <!-- Right graph -->
      <div ref="graphBoxRef" class="ig-graph-box">
        <div v-if="truncationCopy" class="truncation-banner">
          <b>图谱已截断</b>
          <span>{{ truncationCopy }}</span>
        </div>
        <svg ref="svgRef" class="ig-svg" @pointerdown="onPointerDown" @pointermove="onPointerMove" @pointerup="onPointerUp" @pointercancel="onPointerUp" @pointerleave="onPointerLeave" @wheel.prevent="onWheel"></svg>
        <div class="ig-legend">
          <span><i class="leg-onto"></i>本体</span>
          <span><i class="leg-inst"></i>实体实例</span>
          <span><i class="leg-asset"></i>文件集属性</span>
          <span><i class="leg-prop"></i>普通属性值</span>
          <span><i class="leg-onto-relation"></i>本体关系</span>
          <span class="leg-hint">⟡ 拖动重排 · 滚轮缩放 · 空白平移</span>
        </div>
        <!-- Tooltip -->
        <div v-if="tooltip.visible" class="g-pop" :style="{ left: tooltip.x + 'px', top: tooltip.y + 'px' }">
          <b>{{ tooltip.label }}</b>
          <div class="g-pop-meta">{{ tooltip.meta }}</div>
          <div class="g-pop-hint">点击查看 360° · 拖动重排</div>
        </div>
      </div>
    </div>
  </section>
</template>
<!-- SCRIPT_PLACEHOLDER -->
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { t } from '@dintal/i18n'
import { getBusinessMapRelations, getInstanceGraph } from '../api/businessMap.api'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import { BackendStateEnum } from '../types'
import type { BusinessMapRelationContract, InstanceGraphDomain, InstanceGraphLink, InstanceGraphNode, InstanceGraphRelationFilter } from '../types'

const router = useRouter()
const svgRef = ref<SVGSVGElement | null>(null)
const graphBoxRef = ref<HTMLElement | null>(null)

// Data
const domains = ref<InstanceGraphDomain[]>([])
const relationFilters = ref<InstanceGraphRelationFilter[]>([])
const selectedNode = ref<InstanceGraphNode | null>(null)
const tooltip = ref({ visible: false, x: 0, y: 0, label: '', meta: '' })
const filterQ = ref('')
const filterDomain = ref('all')
const filterRelation = ref('all')
const filterLevel = ref('all')
const graphLimit = ref(80)
const effectiveLimit = ref(80)
const visibleNodes = ref(0)
const visibleLinks = ref(0)
const totalNodes = ref(0)
const totalLinks = ref(0)
const isTruncated = ref(false)
const hiddenNodesByType = ref<Partial<Record<InstanceGraphNode['type'], number>>>({})
const isGraphLoading = ref(false)
const graphError = ref('')

const truncationCopy = computed(() => {
  if (!isTruncated.value) return ''
  const hidden = hiddenNodesByType.value
  const parts = [
    ['本体', hidden.onto],
    ['实例', hidden.inst],
    ['认知', hidden.prop],
    ['文件集', hidden.asset]
  ]
    .filter(([, count]) => Number(count) > 0)
    .map(([label, count]) => `${label} ${count}`)
  const hiddenCopy = parts.length ? `隐藏：${parts.join('、')}` : '存在隐藏节点'
  return `当前 limit=${effectiveLimit.value}，展示 ${visibleNodes.value}/${totalNodes.value || visibleNodes.value} 节点、${visibleLinks.value}/${totalLinks.value || visibleLinks.value} 关系边；${hiddenCopy}。`
})

// Graph state (mutable, non-reactive for perf)
type GraphLinkKind = InstanceGraphLink['kind'] | 'onto_relation'
type GraphLink = Omit<InstanceGraphLink, 'kind'> & { kind: GraphLinkKind; el: SVGLineElement | null; elt: SVGTextElement | null }
interface GN extends InstanceGraphNode { x: number; y: number; vx: number; vy: number; el: SVGGElement | null; elc: SVGCircleElement | null; lw: number }
let gNodes: GN[] = []
let gLinks: GraphLink[] = []
let nodeIndex: Record<string, GN> = {}
let neighbors: Record<string, Set<string>> = {}
let W = 800, H = 560
let alpha = 0, rafId = 0
let dragState: { node: GN; moved: number } | null = null
let panState: { x: number; y: number; vx: number; vy: number } | null = null
let hoverNodeId: string | null = null
let view = { x: 0, y: 0, k: 1 }
let rootGroup: SVGGElement | null = null

const SVGNS = 'http://www.w3.org/2000/svg'
function svgEl<K extends keyof SVGElementTagNameMap>(tag: K, attrs: Record<string, string>): SVGElementTagNameMap[K] {
  const el = document.createElementNS(SVGNS, tag) as SVGElementTagNameMap[K]
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v)
  return el
}

function buildDom() {
  const svg = svgRef.value
  if (!svg) return
  svg.innerHTML = ''
  svg.setAttribute('viewBox', `0 0 ${W} ${H}`)
  rootGroup = svgEl('g', {})
  const linksG = svgEl('g', {})
  const nodesG = svgEl('g', {})

  for (const l of gLinks) {
    const isInstanceRelation = l.kind === 'relation'
    const isOntologyRelation = l.kind === 'onto_relation'
    const stroke = isInstanceRelation ? 'rgba(181, 122, 78,.5)' : isOntologyRelation ? 'rgba(181, 122, 78,.38)' : 'rgba(155,107,61,.2)'
    const sw = isInstanceRelation ? '2' : isOntologyRelation ? '1.7' : '1'
    const dash = isOntologyRelation ? '5 4' : undefined
    const attrs: Record<string, string> = { class: 'glink', stroke, 'stroke-width': sw }
    if (dash) attrs['stroke-dasharray'] = dash
    const line = svgEl('line', attrs)
    l.el = line
    linksG.appendChild(line)
    if (l.label) {
      const txt = svgEl('text', { class: 'glabel-edge', 'font-size': '9', fill: '#6E6862', 'text-anchor': 'middle' })
      txt.textContent = l.label
      l.elt = txt
      linksG.appendChild(txt)
    } else { l.elt = null }
  }

  for (const n of gNodes) {
    const g = svgEl('g', { class: 'gnode', 'data-id': n.id })
    const core = svgEl('g', { class: 'gn-core' })
    const c = svgEl('circle', {
      r: String(n.r || 12),
      fill: n.color || '#B57A4E',
      'fill-opacity': n.type === 'onto' ? '0.92' : '0.78',
      stroke: '#6E6862',
      'stroke-width': n.type === 'onto' ? '2.5' : '1.5'
    })
    core.appendChild(c)
    n.elc = c as unknown as SVGCircleElement
    if (n.type === 'onto') {
      const t = svgEl('text', { 'font-size': '7', 'font-weight': '700', fill: '#fff', 'text-anchor': 'middle', dy: '3' })
      t.textContent = n.label.slice(0, 4)
      core.appendChild(t)
    }
    g.appendChild(core)
    const lb = svgEl('text', { class: 'glabel', 'font-size': n.type === 'onto' ? '8' : n.type === 'inst' ? '8' : '7', 'text-anchor': 'middle', y: String((n.r || 12) + 11) })
    lb.textContent = n.type === 'onto' ? '' : n.label
    g.appendChild(lb)
    n.el = g as unknown as SVGGElement
    nodesG.appendChild(g)
  }

  rootGroup.appendChild(linksG)
  rootGroup.appendChild(nodesG)
  svg.appendChild(rootGroup)
  applyView()
}

function applyView() { if (rootGroup) rootGroup.setAttribute('transform', `translate(${view.x},${view.y}) scale(${view.k})`) }
function kick(a: number) { alpha = Math.max(alpha, a); if (!rafId) rafId = requestAnimationFrame(loop) }

function loop() {
  rafId = 0; step(); draw()
  if (alpha > 0.01 || dragState) rafId = requestAnimationFrame(loop)
}

function step() {
  const a = Math.min(alpha, 1)
  for (const l of gLinks) {
    const s = nodeIndex[l.source], t = nodeIndex[l.target]
    if (!s || !t) continue
    const dx = t.x - s.x, dy = t.y - s.y, d = Math.hypot(dx, dy) || 1
    const rest = l.kind === 'relation' ? 160 : l.kind === 'onto_relation' ? 190 : s.type === 'onto' || t.type === 'onto' ? 110 : 60
    const f = (d - rest) * 0.012 * a
    s.vx += dx / d * f; s.vy += dy / d * f
    t.vx -= dx / d * f; t.vy -= dy / d * f
  }
  for (let i = 0; i < gNodes.length; i++) {
    for (let j = i + 1; j < gNodes.length; j++) {
      const p = gNodes[i]!, q = gNodes[j]!
      let dx = q.x - p.x, dy = q.y - p.y, d2 = dx * dx + dy * dy
      if (d2 < 1) { dx = Math.random() - 0.5; dy = Math.random() - 0.5; d2 = 1 }
      const d = Math.sqrt(d2)
      if (d2 < 20000) { const f = 700 * a / d2; p.vx -= dx / d * f; p.vy -= dy / d * f; q.vx += dx / d * f; q.vy += dy / d * f }
      const minD = (p.r || 12) + (q.r || 12) + 10
      if (d < minD) {
        const push = (minD - d) * 0.4 * Math.min(a * 3, 1), ux = dx / d, uy = dy / d
        if (!(dragState && dragState.node === p)) { p.x -= ux * push; p.y -= uy * push }
        if (!(dragState && dragState.node === q)) { q.x += ux * push; q.y += uy * push }
      }
    }
  }
  for (const n of gNodes) {
    if (dragState && dragState.node === n) { n.vx = 0; n.vy = 0; continue }
    n.vx += (W / 2 - n.x) * 0.003 * a; n.vy += (H / 2 - n.y) * 0.003 * a
    n.x += n.vx *= 0.87; n.y += n.vy *= 0.87
  }
  alpha *= dragState ? 1 : 0.965
}

function draw() {
  for (const l of gLinks) {
    const s = nodeIndex[l.source], t = nodeIndex[l.target]
    if (!s || !t || !l.el) continue
    l.el.setAttribute('x1', s.x.toFixed(1)); l.el.setAttribute('y1', s.y.toFixed(1))
    l.el.setAttribute('x2', t.x.toFixed(1)); l.el.setAttribute('y2', t.y.toFixed(1))
    if (l.elt) { l.elt.setAttribute('x', ((s.x + t.x) / 2).toFixed(1)); l.elt.setAttribute('y', ((s.y + t.y) / 2 - 5).toFixed(1)) }
  }
  for (const n of gNodes) if (n.el) n.el.setAttribute('transform', `translate(${n.x.toFixed(1)},${n.y.toFixed(1)})`)
}

// --- Events ---
function svgPt(ev: PointerEvent | WheelEvent) {
  const box = graphBoxRef.value
  if (!box) return { x: 0, y: 0, px: 0, py: 0 }
  const r = box.getBoundingClientRect(), sx = W / r.width, sy = H / r.height
  const px = (ev.clientX - r.left) * sx, py = (ev.clientY - r.top) * sy
  return { x: (px - view.x) / view.k, y: (py - view.y) / view.k, px, py }
}

function onPointerDown(ev: PointerEvent) {
  const g = (ev.target as SVGElement).closest('.gnode') as SVGGElement | null
  if (g) {
    const id = g.getAttribute('data-id') || ''
    const node = nodeIndex[id]
    if (node) { dragState = { node, moved: 0 }; g.classList.add('dragging'); kick(0.6); hideTooltip(); try { svgRef.value?.setPointerCapture(ev.pointerId) } catch { /* */ } }
  } else {
    panState = { x: ev.clientX, y: ev.clientY, vx: view.x, vy: view.y }
    try { svgRef.value?.setPointerCapture(ev.pointerId) } catch { /* */ }
  }
}

function onPointerMove(ev: PointerEvent) {
  if (dragState) {
    const pt = svgPt(ev); dragState.moved += Math.abs(pt.x - dragState.node.x) + Math.abs(pt.y - dragState.node.y)
    dragState.node.x = pt.x; dragState.node.y = pt.y; dragState.node.vx = 0; dragState.node.vy = 0; kick(0.4)
  } else if (panState) {
    const box = graphBoxRef.value
    if (!box) return
    const r = box.getBoundingClientRect(), sx = W / r.width
    view.x = panState.vx + (ev.clientX - panState.x) * sx
    view.y = panState.vy + (ev.clientY - panState.y) * sx
    applyView()
  } else {
    const g = (ev.target as SVGElement).closest('.gnode') as SVGGElement | null
    setHover(g?.getAttribute('data-id') || null, ev)
  }
}

function onPointerUp() {
  if (dragState) {
    dragState.node.el?.classList.remove('dragging')
    if (dragState.moved < 5) { selectedNode.value = nodeIndex[dragState.node.id] || null; markSelected() }
    dragState = null; kick(0.2)
  }
  panState = null
}

function onPointerLeave() { setHover(null); panState = null }

function onWheel(ev: WheelEvent) {
  const pt = svgPt(ev)
  const k2 = Math.max(0.35, Math.min(2.8, view.k * Math.exp(-ev.deltaY * 0.0016)))
  view.x = pt.px - pt.x * k2; view.y = pt.py - pt.y * k2; view.k = k2; applyView()
}

function markSelected() {
  const selId = selectedNode.value?.id || ''
  for (const n of gNodes) {
    if (n.elc) {
      n.elc.setAttribute('stroke', selId === n.id ? '#2E2E2E' : '#6E6862')
      n.elc.setAttribute('stroke-width', selId === n.id ? '3' : n.type === 'onto' ? '2.5' : '1.5')
    }
  }
}

function setHover(id: string | null, ev?: PointerEvent) {
  if (hoverNodeId === id) { if (id && ev) posTooltip(ev); return }
  hoverNodeId = id
  if (!id) {
    for (const n of gNodes) n.el?.classList.remove('dim', 'pop')
    for (const l of gLinks) { l.el?.classList.remove('dim', 'lit'); l.elt?.classList.remove('dim') }
    hideTooltip(); return
  }
  const nb = neighbors[id] || new Set<string>()
  for (const n of gNodes) { n.el?.classList.toggle('dim', n.id !== id && !nb.has(n.id)); n.el?.classList.toggle('pop', n.id === id) }
  for (const l of gLinks) { const adj = l.source === id || l.target === id; l.el?.classList.toggle('dim', !adj); l.el?.classList.toggle('lit', adj); l.elt?.classList.toggle('dim', !adj) }
  const node = nodeIndex[id]
  if (node && ev) showTooltip(node, ev)
}

function showTooltip(node: GN, ev: PointerEvent) {
  const box = graphBoxRef.value
  if (!box) return
  const r = box.getBoundingClientRect()
  let meta = ''
  if (node.type === 'onto') meta = `${node.description || ''} · ${node.instance_count ?? 0} 实例`
  else if (node.type === 'inst') meta = `${node.entity_type || ''} · ${node.quality || ''} · 健康 ${node.health ?? 0}%`
  else if (node.type === 'asset') meta = `asset_set · ${node.media_type || ''} · 覆盖 ${node.coverage || ''}`
  else meta = `${node.property_key || ''} · ${node.owner_label || ''}`
  tooltip.value = { visible: true, x: ev.clientX - r.left + 14, y: ev.clientY - r.top + 12, label: node.label, meta }
}

function posTooltip(ev: PointerEvent) {
  const box = graphBoxRef.value
  if (!box || !tooltip.value.visible) return
  const r = box.getBoundingClientRect()
  tooltip.value.x = ev.clientX - r.left + 14; tooltip.value.y = ev.clientY - r.top + 12
}

function hideTooltip() { tooltip.value.visible = false }

function applyFilters() {
  const q = filterQ.value.trim().toLowerCase()
  const domain = filterDomain.value
  const level = filterLevel.value
  const filterOn = !!q || domain !== 'all' || level !== 'all'
  const keep = new Set<string>()
  for (const n of gNodes) {
    const text = [n.label, n.full_name, n.description, n.value, n.owner_label, n.entity_type, n.domain, n.api_name].filter(Boolean).join(' ').toLowerCase()
    const okQ = !q || text.includes(q)
    const okD = domain === 'all' || (n.domain || '') === domain
    const okL = level === 'all' || n.type === level
    if (okQ && okD && okL) keep.add(n.id)
  }
  for (const n of gNodes) n.el?.classList.toggle('filtered', filterOn && !keep.has(n.id))
  for (const l of gLinks) {
    const vis = !filterOn || (keep.has(l.source) && keep.has(l.target))
    l.el?.classList.toggle('filtered', !vis)
    l.elt?.classList.toggle('filtered', !vis)
  }
}

function getOntologyRelationLinks(relations: BusinessMapRelationContract[]) {
  const ontoNodes = gNodes.filter((node) => node.type === 'onto')
  const byKey = new Map<string, GN>()
  for (const node of ontoNodes) {
    const keys = [node.api_name, node.label, node.id].filter(Boolean) as string[]
    for (const key of keys) byKey.set(key, node)
  }
  const existing = new Set(gLinks.filter((link) => link.kind !== 'onto_relation').map((link) => `${link.source}-${link.label || link.kind}-${link.target}`))
  const links: GraphLink[] = []
  for (const relation of relations) {
    const sourceNode = byKey.get(relation.source)
    const targetNode = byKey.get(relation.target)
    if (!sourceNode || !targetNode) continue
    const linkKey = `${sourceNode.id}-${relation.name}-${targetNode.id}`
    if (existing.has(linkKey)) continue
    existing.add(linkKey)
    links.push({
      source: sourceNode.id,
      target: targetNode.id,
      label: relation.name,
      kind: 'onto_relation',
      el: null,
      elt: null
    })
  }
  return links
}

async function loadOntologyRelations() {
  const res = await getBusinessMapRelations({})
  if (res.state !== BackendStateEnum.Ready || !res.data) return []
  return res.data.items
}

function healthDotClass(health?: number) {
  if (!health) return 'miss'
  if (health >= 80) return 'good'
  if (health >= 60) return 'warn'
  return 'miss'
}

function goToWorkbench(entityType: string) { router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } }) }
function reloadGraph() { void loadGraph() }

async function loadGraph() {
  isGraphLoading.value = true
  graphError.value = ''
  selectedNode.value = null
  hideTooltip()
  const [res, ontologyRelations] = await Promise.all([
    getInstanceGraph({ domain: filterDomain.value, relation: filterRelation.value, limit: graphLimit.value }),
    loadOntologyRelations()
  ])
  isGraphLoading.value = false
  if (res.state !== BackendStateEnum.Ready || !res.data) {
    graphError.value = res.message || '实例图谱暂不可用'
    gNodes = []
    gLinks = []
    nodeIndex = {}
    neighbors = {}
    visibleNodes.value = 0
    visibleLinks.value = 0
    buildDom()
    return
  }
  const d = res.data
  domains.value = d.domains || []
  relationFilters.value = d.relation_filters || []
  effectiveLimit.value = d.limit ?? graphLimit.value
  totalNodes.value = d.total_nodes ?? d.nodes.length
  totalLinks.value = d.total_links ?? d.links.length
  visibleNodes.value = d.nodes.length
  visibleLinks.value = d.links.length
  isTruncated.value = !!d.truncated
  hiddenNodesByType.value = d.hidden_nodes_by_type || {}

  gNodes = (d.nodes || []).map((n, i) => {
    const a = i * 2.399 + 0.5, rr = 80 + Math.sqrt(i + 1) * 42
    return { ...n, x: W / 2 + Math.cos(a) * rr, y: H / 2 + Math.sin(a) * rr * 0.65, vx: 0, vy: 0, el: null, elc: null, lw: Math.min((n.label || '').length, 6) * 12 + 10 }
  })
  gLinks = (d.links || []).map((l) => ({ ...l, el: null, elt: null }))

  nodeIndex = Object.fromEntries(gNodes.map((n) => [n.id, n]))
  const ontologyLinks = getOntologyRelationLinks(ontologyRelations)
  gLinks = [...gLinks, ...ontologyLinks]
  visibleLinks.value = d.links.length + ontologyLinks.length
  totalLinks.value = (d.total_links ?? d.links.length) + ontologyLinks.length
  neighbors = {}
  for (const l of gLinks) {
    if (!neighbors[l.source]) neighbors[l.source] = new Set()
    if (!neighbors[l.target]) neighbors[l.target] = new Set()
    neighbors[l.source]!.add(l.target)
    neighbors[l.target]!.add(l.source)
  }

  const box = graphBoxRef.value
  if (box) { W = Math.max(box.clientWidth || 0, 600); H = Math.max(box.clientHeight || 0, 500) }
  buildDom()
  applyFilters()
  kick(1)
}

onMounted(() => { void loadGraph() })
onBeforeUnmount(() => { if (rafId) cancelAnimationFrame(rafId) })
</script>
<!-- STYLE_PLACEHOLDER -->
<style lang="scss" scoped>
.ig-page { display: flex; flex-direction: column; height: calc(100vh - 36px); color: var(--color-text-primary); }
.ig-page-header { margin: 0; padding: var(--spacing-20) var(--spacing-24) var(--spacing-16); }
.ig-header { display: flex; align-items: center; gap: var(--spacing-16); padding: var(--spacing-12) var(--spacing-24); border-bottom: 1px solid var(--color-border-default); background: var(--color-bg-container); }
.ig-filters { margin-left: auto; display: flex; gap: var(--spacing-8); align-items: center; }
.ig-input, .ig-select { padding: var(--spacing-6) var(--spacing-10); border: 1px solid var(--color-border-default); border-radius: var(--radius-md); background: var(--color-bg-container); font-size: var(--font-size-12); color: var(--color-text-primary); font-family: inherit; }
.ig-input { width: 130px; }
.relation-select { width: 170px; }
.limit-select { width: 76px; }
.timeline-entry { padding: var(--spacing-6) var(--spacing-10); border: 1px solid var(--color-border-default); border-radius: var(--radius-md); background: var(--color-bg-layout); color: var(--color-text-disabled); font-size: var(--font-size-12); cursor: not-allowed; }
.ig-content { flex: 1; display: flex; overflow: hidden; }

/* Detail panel */
.ig-detail { width: 340px; min-width: 340px; border-right: 1px solid var(--line); overflow-y: auto; padding: 20px; background: rgba(243, 239, 234, 0.3); }
.nd-empty { color: var(--faint); text-align: center; padding: 60px 14px; font-size: 12.5px; }
.nd-header { margin-bottom: 14px; h3 { font-family: Georgia, serif; font-size: 17px; font-weight: 700; margin: 3px 0; } }
.nd-sub { font-size: 12px; color: var(--muted); }
.nd-type { display: inline-block; font-size: 9px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.05em; padding: 3px 8px; border-radius: 5px; margin-bottom: 5px; &.onto { background: rgba(181, 122, 78, 0.1); color: var(--graph); } &.inst { background: rgba(181, 122, 78, 0.08); color: var(--graph); } &.prop { background: rgba(155, 107, 61, 0.08); color: #9b6b3d; } &.asset { background: rgba(124, 58, 237, 0.09); color: #7c3aed; } }
.nd-section { margin-bottom: 14px; h4 { font-size: 10px; font-weight: 700; color: var(--muted); text-transform: uppercase; letter-spacing: 0.04em; margin-bottom: 6px; padding-bottom: 4px; border-bottom: 1px solid var(--line); } }
.nd-prop { display: flex; justify-content: space-between; padding: 6px 0; border-bottom: 1px solid rgba(0, 0, 0, 0.04); font-size: 12px; gap: 8px; .pk { color: var(--muted); white-space: nowrap; } .pv { font-weight: 600; text-align: right; word-break: break-all; &.warn { color: var(--gap); } } }
.nd-rels { list-style: none; padding: 0; li { display: flex; align-items: center; gap: 6px; padding: 5px 8px; border-radius: 7px; background: rgba(255, 255, 255, 0.5); margin-bottom: 3px; font-size: 11px; } .dir { font-weight: 700; color: var(--graph); } .rname { margin-left: auto; font-size: 9px; color: var(--muted); } }
.nd-cta { display: block; width: 100%; margin-top: 12px; padding: 9px; border: 0; border-radius: 9px; background: var(--graph); color: #FAF9F6; font-size: 12px; font-weight: 700; cursor: pointer; text-align: center; &:hover { opacity: 0.9; } &:disabled { background: var(--color-bg-layout); color: var(--color-text-disabled); cursor: not-allowed; opacity: 1; } }
.nd-gap { margin-top: var(--spacing-8); color: var(--color-text-tertiary); font-size: var(--font-size-12); line-height: 1.6; }
.node-meta { margin-top: var(--spacing-4); }
.health-dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 3px; &.good { background: var(--good); } &.warn { background: var(--gap); } &.miss { background: var(--faint); } }
.asset-preview { display: grid; gap: 6px; }
.asset-item { display: grid; grid-template-columns: 28px 1fr; gap: 8px; align-items: center; padding: 7px 8px; border-radius: 8px; background: rgba(255, 255, 255, 0.55); font-size: 11px; }
.asset-thumb { width: 28px; height: 28px; border-radius: 7px; background: rgba(124, 58, 237, 0.1); display: flex; align-items: center; justify-content: center; color: #7c3aed; }
.asset-status { font-size: 9px; color: var(--muted); }

/* Graph box */
.ig-graph-box { flex: 1; position: relative; overflow: hidden; background: radial-gradient(circle at 30% 35%, rgba(181, 122, 78, 0.05), transparent 40%), radial-gradient(circle at 75% 65%, rgba(181, 122, 78, 0.04), transparent 40%), var(--paper-2); }
.truncation-banner { position: absolute; top: var(--spacing-14); left: var(--spacing-14); z-index: 4; max-width: 520px; display: flex; gap: var(--spacing-8); align-items: flex-start; padding: var(--spacing-10) var(--spacing-12); border: 1px solid var(--color-border-default); border-radius: var(--radius-lg); background: var(--color-bg-container); box-shadow: var(--shadow-sm); color: var(--color-text-secondary); font-size: var(--font-size-12); line-height: 1.5; b { color: var(--color-text-primary); white-space: nowrap; } }
.ig-svg { width: 100%; height: 100%; display: block; cursor: grab; &:active { cursor: grabbing; } }

/* SVG node states */
:deep(.gnode) { cursor: pointer; transition: opacity 0.22s; }
:deep(.gnode.dim) { opacity: 0.08; }
:deep(.gnode.filtered) { opacity: 0.1; }
:deep(.gnode.dragging) { cursor: grabbing; }
:deep(.gn-core) { transition: transform 0.2s cubic-bezier(0.34, 1.56, 0.64, 1); transform-box: fill-box; transform-origin: center; }
:deep(.gnode.pop .gn-core) { transform: scale(1.35); }
:deep(.glabel) { fill: var(--muted); paint-order: stroke; stroke: var(--paper-2); stroke-width: 3px; stroke-linejoin: round; }
:deep(.glink) { transition: opacity 0.22s; }
:deep(.glink.dim) { opacity: 0.04; }
:deep(.glink.filtered) { opacity: 0.05; }
:deep(.glink.lit) { stroke: var(--graph) !important; stroke-width: 2.5 !important; }
:deep(.glabel-edge) { transition: opacity 0.22s; }
:deep(.glabel-edge.dim) { opacity: 0.04; }
:deep(.glabel-edge.filtered) { opacity: 0.05; }

/* Legend */
.ig-legend { position: absolute; bottom: 14px; right: 14px; width: 210px; background: rgba(255, 255, 255, 0.94); border: 1px solid var(--line); border-radius: 10px; padding: 10px 14px; font-size: 11px; display: flex; flex-direction: column; gap: 5px; span { display: flex; align-items: center; gap: 7px; } i { width: 10px; height: 10px; border-radius: 50%; display: inline-block; } .leg-onto { background: var(--graph); } .leg-inst { background: var(--graph); } .leg-asset { background: #7c3aed; } .leg-prop { background: #9b6b3d; } .leg-onto-relation { width: 16px; height: 0; border-top: 2px dashed var(--graph); border-radius: 0; background: transparent; } .leg-hint { color: var(--muted); font-size: 10px; margin-top: 3px; } }

/* Tooltip */
.g-pop { position: absolute; z-index: 5; background: var(--panel); border: 1px solid var(--line); border-radius: 11px; box-shadow: 0 8px 30px rgba(0, 0, 0, 0.4); padding: 10px 14px; font-size: 12px; pointer-events: none; max-width: 240px; b { color: var(--ink); } }
.g-pop-meta { color: var(--muted); margin-top: 3px; }
.g-pop-hint { color: var(--muted); font-size: 10px; margin-top: 5px; }
</style>
