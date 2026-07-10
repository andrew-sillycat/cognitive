<template>
  <section class="ai-forge">
    <!-- Top bar -->
    <header class="topbar">
      <div>
        <h1>{{ t('cognitive.aiForge.title') }}</h1>
        <p class="byline">{{ t('cognitive.aiForge.byline') }}</p>
      </div>
      <div class="pills">
        <span class="pill active">{{ t('cognitive.aiForge.currentPack') }}：福田拟办 v0.1</span>
        <span v-if="execCount > 0" class="pill">{{ t('cognitive.aiForge.executed') }} {{ execCount }}</span>
        <span :class="['ctx-toggle', { open: ctxOpen }]" @click="toggleContext">
          <span :class="['ctx-dot', { live: ctxCount > 1 }]" />
          {{ t('cognitive.aiForge.context') }}<span class="ctx-count">{{ ctxCount }}</span>
        </span>
      </div>
    </header>

    <!-- Context tray — full-width, anchored below topbar -->
    <div v-if="ctxOpen" class="ctx-tray">
      <div class="ctx-tray-inner">
        <div v-for="col in ctxColumns" :key="col.key" class="ctx-col">
          <div class="ctx-col-head">
            <span class="ctx-col-icon">{{ col.icon }}</span>
            <span class="ctx-col-label">{{ col.label }}</span>
            <span :class="['ctx-col-count', { zero: col.loadedCount === 0 }]">{{ col.loadedCount }}</span>
            <button class="ctx-col-add" :title="col.addTitle" @click="col.key === 'ontology' ? toast(t('cognitive.aiForge.viewOntology')) : loadDemo(col.key)">
              {{ col.key === 'ontology' ? '↗' : '+' }}
            </button>
          </div>

          <!-- Ontology column: scope strategy + preview -->
          <template v-if="col.key === 'ontology'">
            <div class="ont-scope">
              <div
                v-for="opt in ontScopeOptions"
                :key="opt.key"
                :class="['ont-scope-opt', { selected: ontScope === opt.key }]"
                @click="selectOntScope(opt.key)"
              >
                <div class="ont-scope-radio" />
                <div>
                  <div class="ont-scope-label">{{ opt.label }}</div>
                  <div class="ont-scope-desc">{{ opt.desc }}</div>
                </div>
              </div>
            </div>
            <div class="ont-preview">
              <div class="ont-preview-title">{{ t('cognitive.aiForge.ontIncluded') }}</div>
              <div class="ont-preview-chips">
                <span v-if="ontScope === 'manual'" class="ont-manual-hint">{{ t('cognitive.aiForge.ontManualHint') }}</span>
                <span v-for="chip in ontPreviewChips" v-else :key="chip.name" :class="['ont-chip', chip.kind]">{{ chip.name }}</span>
              </div>
            </div>
          </template>

          <!-- Standard columns: item list -->
          <div v-else class="ctx-col-list">
            <template v-if="col.items.length">
              <div
                v-for="item in col.items"
                :key="item.name"
                :class="['ctx-list-item', { loaded: item.loaded }]"
                @click="toggleItem(col.key, item.name)"
              >
                <span class="cli-icon">{{ item.icon }}</span>
                <span class="cli-name">{{ item.name }}</span>
                <span class="cli-meta">{{ item.meta }}</span>
                <span v-if="item.loaded" class="cli-check">✓</span>
                <span v-if="item.loaded" class="cli-remove">✕</span>
                <span v-if="!item.loaded" class="cli-add-hint">+ {{ t('cognitive.aiForge.enableShort') }}</span>
              </div>
            </template>
            <div v-else class="ctx-list-empty">
              {{ col.emptyText }}<br>
              <span class="ctx-list-empty-hint" @click="loadDemo(col.key)">{{ col.emptyHint }}</span>
            </div>
          </div>
        </div>
      </div>
      <div class="ctx-tray-bar">
        <span class="ctx-tray-summary">{{ ctxTraySummary }}</span>
        <button class="btn" @click="toggleContext">{{ t('cognitive.aiForge.collapse') }}</button>
      </div>
    </div>

    <!-- Workspace: main + right panel -->
    <div class="workspace">
      <!-- Main column -->
      <div class="main-col">
        <!-- Card stream -->
        <div ref="streamEl" class="card-stream">
          <!-- Welcome screen -->
          <div v-if="welcomeVisible" :class="['welcome-screen', { hiding: welcomeHiding }]">
            <div>
              <div class="wc-eyebrow">{{ t('cognitive.aiForge.welcomeEyebrow') }}</div>
              <div class="wc-title">{{ t('cognitive.aiForge.welcomeQuestion') }}</div>
              <div class="wc-sub">{{ t('cognitive.aiForge.welcomeSubtitle') }}</div>
            </div>
            <div class="wi-grid">
              <div class="wi-card" @click="fireIntent('metric')">
                <span class="wi-icon">◈</span>
                <div class="wi-label">{{ t('cognitive.aiForge.quickMetric') }}</div>
                <div class="wi-desc">{{ t('cognitive.aiForge.qiMetricDesc') }}</div>
                <span class="wi-arrow">→</span>
              </div>
              <div class="wi-card" @click="fireIntent('entity')">
                <span class="wi-icon">⊞</span>
                <div class="wi-label">{{ t('cognitive.aiForge.quickEntity') }}</div>
                <div class="wi-desc">{{ t('cognitive.aiForge.qiEntityDesc') }}</div>
                <span class="wi-arrow">→</span>
              </div>
              <div class="wi-card" @click="fireIntent('relation')">
                <span class="wi-icon">⬢</span>
                <div class="wi-label">{{ t('cognitive.aiForge.quickRelation') }}</div>
                <div class="wi-desc">{{ t('cognitive.aiForge.qiRelationDesc') }}</div>
                <span class="wi-arrow">→</span>
              </div>
              <div class="wi-card" @click="fireIntent('rule')">
                <span class="wi-icon">◎</span>
                <div class="wi-label">{{ t('cognitive.aiForge.quickRule') }}</div>
                <div class="wi-desc">{{ t('cognitive.aiForge.qiRuleDesc') }}</div>
                <span class="wi-arrow">→</span>
              </div>
              <div class="wi-card" @click="fireIntent('app')">
                <span class="wi-icon">▣</span>
                <div class="wi-label">{{ t('cognitive.aiForge.quickApp') }}</div>
                <div class="wi-desc">{{ t('cognitive.aiForge.qiAppDesc') }}</div>
                <span class="wi-arrow">→</span>
              </div>
            </div>
            <div class="wc-hint">
              {{ t('cognitive.aiForge.currentPack') }}：<b>福田拟办 v0.1</b>
              <span class="wc-dot">·</span>
              <span class="wc-ready">{{ t('cognitive.aiForge.capReady') }}</span>
            </div>
          </div>

          <template v-for="item in streamItems" :key="item.id">
            <!-- Sender line -->
            <div :class="['sender', { fde: item.speaker === 'FDE' }]">
              <span class="avatar">{{ item.speaker === 'FDE' ? 'F' : 'A' }}</span>
              {{ item.speaker === 'FDE' ? 'FDE' : 'AI' }}
            </div>

            <!-- Text message -->
            <div v-if="item.kind === 'text'" class="ai-msg" v-html="item.html" />

            <!-- FDE bubble -->
            <div v-else-if="item.kind === 'fde-bubble'" class="fde-bubble">{{ item.text }}</div>

            <!-- Step card -->
            <div v-else-if="item.kind === 'step-card'" class="card next-step-card">
              <div class="c-head">
                <div>
                  <div class="c-kicker">{{ t('cognitive.aiForge.stepKicker') }}</div>
                  <div class="c-title">{{ t('cognitive.aiForge.stepTitle') }}</div>
                </div>
                <span class="c-type gold">next_step</span>
              </div>
              <div class="next-step">
                <div :class="['ns-item', { done: selectedEntities.length > 0 }]" @click="showEntitySelector = !showEntitySelector">
                  <span class="ns-icon">◈</span>
                  <div>
                    <div class="ns-label">{{ selectedEntities.length ? t('cognitive.aiForge.confirmed') + '：' + selectedEntities.join('、') : t('cognitive.aiForge.stepSelectEntity') }}</div>
                    <div class="ns-desc">{{ t('cognitive.aiForge.stepSelectEntityDesc') }}</div>
                  </div>
                  <span class="ns-check">✓</span>
                </div>
                <div :class="['ns-item', { done: !!attachedFile }]" @click="attachDoc">
                  <span class="ns-icon">📄</span>
                  <div>
                    <div class="ns-label">{{ attachedFile ? t('cognitive.aiForge.confirmed') + '：' + attachedFile.name : t('cognitive.aiForge.stepAttachDoc') }}</div>
                    <div class="ns-desc">{{ t('cognitive.aiForge.stepAttachDocDesc') }}</div>
                  </div>
                  <span class="ns-check">✓</span>
                </div>
              </div>
              <!-- Entity selector -->
              <div v-if="showEntitySelector" class="ent-selector">
                <div class="ent-chips">
                  <div
                    v-for="ent in availableEntities"
                    :key="ent.name"
                    :class="['ent-chip', { selected: selectedEntities.includes(ent.name) }]"
                    @click="toggleEntity(ent.name)"
                  >
                    {{ ent.icon }} {{ ent.name }}<span class="ent-n">{{ ent.propCount }} prop</span>
                  </div>
                </div>
              </div>
              <!-- File attach display -->
              <div v-if="attachedFile" class="file-attach-row">
                <div class="file-chip">
                  <span class="f-icon">📄</span>
                  <span class="f-name">{{ attachedFile.name }}</span>
                  <span class="f-size">{{ attachedFile.size }}</span>
                </div>
                <span class="file-remove" @click="removeFile">{{ t('cognitive.aiForge.removeFile') }}</span>
              </div>
              <div class="c-actions">
                <button class="btn primary" :disabled="!stepReady" @click="runMetricAnalysis">
                  {{ analyzing ? t('cognitive.aiForge.analyzing') : t('cognitive.aiForge.startAnalysis') }}
                </button>
              </div>
            </div>

            <!-- Loading bar -->
            <div v-else-if="item.kind === 'loading'" class="loading-bar">
              <div class="spinner" />
              <span class="loading-text">{{ item.text }}</span>
            </div>

            <!-- Metric card grid -->
            <div v-else-if="item.kind === 'metric-grid'" class="card-grid">
              <div
                v-for="m in item.metrics"
                :key="m.id"
                :class="['card', { confirmed: m.confirmed, dismissed: m.dismissed }]"
              >
                <div class="c-head">
                  <div>
                    <div class="c-kicker">{{ t('cognitive.aiForge.typeMetric') }} · Metric Caliber</div>
                    <div class="c-title">{{ m.name }}</div>
                  </div>
                  <div class="c-head-badges">
                    <span class="badge" :style="{ background: confBg(m.conf), color: confColor(m.conf) }">
                      {{ confIcon(m.conf) }} {{ t('cognitive.aiForge.confidence') }} {{ m.conf }}
                    </span>
                    <span :class="['c-type', { gold: m.layer !== t('cognitive.aiForge.layerAgg') }]">{{ m.layer }}</span>
                  </div>
                </div>
                <div v-if="!m.dismissed" class="c-body">
                  <div class="calc" v-html="m.calc" />
                  <div class="meta-row">
                    <div class="meta-i"><span class="meta-k">{{ t('cognitive.aiForge.matchBasis') }}</span><span class="meta-v">{{ m.layer }}</span></div>
                    <div class="meta-i"><span class="meta-k">scope</span><span class="meta-v">type</span></div>
                    <div class="meta-i"><span class="meta-k">{{ t('cognitive.aiForge.mainEntity') }}</span><span class="meta-v">{{ m.entity }}</span></div>
                    <div class="meta-i"><span class="meta-k">{{ t('cognitive.aiForge.confidence') }}</span><span class="meta-v">{{ m.conf }}</span></div>
                  </div>
                  <div class="match-line">{{ m.match }}</div>
                  <div v-if="m.warn" class="warn-line">⚠ {{ t('cognitive.aiForge.needReview') }}</div>
                  <div class="source-line">{{ t('cognitive.aiForge.source') }} <span class="src">{{ m.doc }}</span></div>
                  <div class="dim-row">
                    <span class="dim-label">{{ t('cognitive.aiForge.dimension') }}</span>
                    <span v-for="d in m.dims" :key="d" class="dim-chip">{{ d }}</span>
                  </div>
                </div>
                <div v-if="!m.dismissed && !m.confirmed" class="c-actions">
                  <button :class="['btn', m.warn ? 'warn' : 'primary']" @click="confirmMetric(m.id)">{{ t('cognitive.aiForge.confirmWrite') }}</button>
                  <button class="btn" @click="toast(t('cognitive.aiForge.reviseCaliber'))">{{ t('cognitive.aiForge.reviseCaliber') }}</button>
                  <button class="btn" style="color: var(--color-error, #C76B5B)" @click="dismissMetric(m.id)">{{ t('cognitive.aiForge.dismiss') }}</button>
                </div>
              </div>
            </div>
          </template>
        </div>

        <!-- Intent bar at bottom -->
        <div class="intent-bar">
          <div class="intent-tools">
            <span class="tool-chip" @click="quickIntent('metric')"><span class="tc-icon">◈</span>{{ t('cognitive.aiForge.quickMetric') }}</span>
            <span class="tool-chip" @click="quickIntent('entity')"><span class="tc-icon">⊞</span>{{ t('cognitive.aiForge.quickEntity') }}</span>
            <span class="tool-chip" @click="quickIntent('relation')"><span class="tc-icon">⬢</span>{{ t('cognitive.aiForge.quickRelation') }}</span>
            <span class="tool-chip" @click="quickIntent('rule')"><span class="tc-icon">◎</span>{{ t('cognitive.aiForge.quickRule') }}</span>
            <span class="tool-chip" @click="quickIntent('app')"><span class="tc-icon">◈</span>{{ t('cognitive.aiForge.quickApp') }}</span>
            <span class="tool-hint">{{ t('cognitive.aiForge.orFreeDesc') }} ↓</span>
          </div>
          <div class="intent-row">
            <textarea
              v-model="intentText"
              class="intent-input"
              :placeholder="t('cognitive.aiForge.intentPlaceholder')"
              rows="1"
              @keydown.enter.exact.prevent="sendIntent"
            />
            <button class="intent-send" :disabled="!intentText.trim()" @click="sendIntent" title="↑">↑</button>
          </div>
        </div>
      </div>

      <!-- Right panel -->
      <div class="panel">
        <div class="ph">◈ {{ t('cognitive.aiForge.contextPanelTitle') }}</div>
        <div class="pb">
          <!-- Empty state -->
          <div v-if="!panelHasContent" class="panel-empty">
            <div class="panel-empty-icon">◈</div>
            {{ t('cognitive.aiForge.panelEmpty') }}
          </div>

          <!-- Entity block -->
          <div v-if="selectedEntities.length" class="ctx-block">
            <div class="ctx-block-label">
              {{ t('cognitive.aiForge.selectedEntity') }}
              <button class="ctx-block-clear" @click="clearEntities">{{ t('cognitive.aiForge.clear') }}</button>
            </div>
            <div v-for="e in selectedEntities" :key="e" class="ctx-chip">
              ◈ {{ e }}
              <button class="cx-remove" :title="t('cognitive.aiForge.removeEntity')" @click="removeEntity(e)">✕</button>
            </div>
          </div>

          <!-- File block -->
          <div v-if="attachedFile" class="ctx-block">
            <div class="ctx-block-label">
              {{ t('cognitive.aiForge.loadedFile') }}
              <button class="ctx-block-clear" @click="removeFile">{{ t('cognitive.aiForge.removeFile') }}</button>
            </div>
            <div class="ctx-chip">
              📄 {{ attachedFile.name }}
              <span class="f-size-inline">{{ attachedFile.size }}</span>
            </div>
          </div>

          <!-- Exec block -->
          <div v-if="execCount" class="ctx-block">
            <div class="ctx-block-label">{{ t('cognitive.aiForge.execBlock') }}</div>
            <div class="exec-num">{{ execCount }}</div>
            <div class="exec-num-sub">{{ t('cognitive.aiForge.execBlockSub') }}</div>
            <div class="exec-log-list">
              <div v-for="log in execLog" :key="log.id" class="log-item">
                <div class="log-title">{{ log.title }}</div>
                <div class="log-meta">{{ log.detail }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Toast -->
    <div :class="['toast', { show: toastVisible }]">{{ toastMsg }}</div>

    <!-- Hidden file input for document upload -->
    <input ref="fileInputEl" type="file" accept=".csv,.tsv,.xlsx,.xls,.pdf,.doc,.docx,.md" style="display:none" @change="onFilePicked">
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import {
  confirmAiForgeProposal,
  createAiForgeSession,
  discoverAiForgeMetrics,
  listAiForgeEntities,
  postAiForgeMessage,
  uploadAiForgeDocument
} from '../api/aiWorkbench.api'
import { BackendStateEnum } from '../types'

// ── Types ──
interface StreamTextItem {
  id: string
  kind: 'text'
  speaker: 'AI' | 'FDE'
  html: string
}
interface StreamFdeBubble {
  id: string
  kind: 'fde-bubble'
  speaker: 'FDE'
  text: string
}
interface StreamStepCard {
  id: string
  kind: 'step-card'
  speaker: 'AI'
}
interface StreamLoading {
  id: string
  kind: 'loading'
  speaker: 'AI'
  text: string
}
interface MetricData {
  id: string
  name: string
  candidate: string
  layer: string
  conf: number
  calc: string
  entity: string
  doc: string
  dims: string[]
  match: string
  warn: boolean
  confirmed: boolean
  dismissed: boolean
}
interface StreamMetricGrid {
  id: string
  kind: 'metric-grid'
  speaker: 'AI'
  metrics: MetricData[]
}

type StreamItem = StreamTextItem | StreamFdeBubble | StreamStepCard | StreamLoading | StreamMetricGrid

interface AttachedFile {
  name: string
  size: string
  documentId: string
}
interface EntityOption {
  name: string
  icon: string
  propCount: number
}

// ── State ──
const welcomeVisible = ref(true)
const welcomeHiding = ref(false)
const intentText = ref('')
const streamItems = ref<StreamItem[]>([])
const selectedEntities = ref<string[]>([])
const attachedFile = ref<AttachedFile | null>(null)
const showEntitySelector = ref(false)
const analyzing = ref(false)
const execCount = ref(0)
const execLog = ref<{ id: string; title: string; detail: string }[]>([])
const metrics = ref<MetricData[]>([])
const ctxOpen = ref(false)

// ── Forge session + real-API state ──
const sessionId = ref('')
const proposalId = ref('')
const availableEntities = ref<EntityOption[]>([])
const fileInputEl = ref<HTMLInputElement | null>(null)

const toastVisible = ref(false)
const toastMsg = ref('')
let toastTimer: ReturnType<typeof setTimeout> | undefined

const streamEl = ref<HTMLElement | null>(null)

let uidCounter = 0
function uid(prefix: string) {
  return `${prefix}_${++uidCounter}_${Date.now()}`
}

const ENTITY_ICONS = ['◈', '◆', '◇', '⊞', '⬢']

// ── Computed ──
const stepReady = computed(() => selectedEntities.value.length >= 1 && !!attachedFile.value)

const ctxCount = computed(() => {
  let c = 1 // always at least 1 tool
  if (selectedEntities.value.length) c++
  if (attachedFile.value) c++
  return c
})

// Right panel grows with operations; empty until first action
const panelHasContent = computed(() => selectedEntities.value.length > 0 || !!attachedFile.value || execCount.value > 0)

// ── Context tray model ──
interface CtxItem {
  icon: string
  name: string
  meta: string
  loaded: boolean
}
type CtxColKey = 'modelPack' | 'dataLink' | 'tools' | 'docs' | 'ontology' | 'func'

// Demo items per column (mock 占位 · 待接口 9 真实上下文管理后替换)
const DEMO_ITEMS: Record<string, CtxItem[]> = {
  modelPack: [
    { icon: '▣', name: '福田拟办 v0.1', meta: '当前包', loaded: true },
    { icon: '▣', name: '督办管理 v2.3', meta: '市场包', loaded: true },
    { icon: '▣', name: '合同履约 v1.0', meta: '市场包', loaded: true }
  ],
  dataLink: [
    { icon: '⛁', name: 'pg_prod · tasks', meta: 'PostgreSQL', loaded: true },
    { icon: '⛁', name: 'mysql_crm · orders', meta: 'MySQL', loaded: true },
    { icon: '⛁', name: 'sales.csv', meta: '文件', loaded: true }
  ],
  docs: [
    { icon: '📄', name: '指标口径说明.docx', meta: '48 KB', loaded: true },
    { icon: '📄', name: '业务规则手册.pdf', meta: '2.1 MB', loaded: true },
    { icon: '📄', name: '数据字典 v3.xlsx', meta: '180 KB', loaded: true }
  ],
  func: [
    { icon: 'ƒ', name: 'calc_overdue_rate', meta: 'Python', loaded: true },
    { icon: 'ƒ', name: 'normalize_date', meta: 'Python', loaded: true },
    { icon: 'ƒ', name: 'fuzzy_match', meta: 'JS', loaded: true }
  ]
}

const ctxItems = ref<Record<string, CtxItem[]>>({
  modelPack: [],
  dataLink: [],
  // 工具列初始：1 个已启用 + 3 个可启用
  tools: [
    { icon: '◈', name: '指标口径发现', meta: 'v1.0', loaded: true },
    { icon: '⊞', name: '实体建模助手', meta: 'v0.9', loaded: false },
    { icon: '⬢', name: '关系发现', meta: 'v0.8', loaded: false },
    { icon: '◎', name: '规则验证器', meta: 'v1.1', loaded: false }
  ],
  docs: [],
  func: []
})

const ontScope = ref<'all' | 'auto' | 'manual'>('all')
const ontScopeOptions = computed(() => [
  { key: 'all' as const, label: t('cognitive.aiForge.ontScopeAll'), desc: t('cognitive.aiForge.ontScopeAllDesc') },
  { key: 'auto' as const, label: t('cognitive.aiForge.ontScopeAuto'), desc: t('cognitive.aiForge.ontScopeAutoDesc') },
  { key: 'manual' as const, label: t('cognitive.aiForge.ontScopeManual'), desc: t('cognitive.aiForge.ontScopeManualDesc') }
])

const ONT_SCOPE_DATA: Record<string, { kind: string; name: string }[]> = {
  all: [
    { kind: 'entity', name: 'Task' }, { kind: 'entity', name: 'Customer' }, { kind: 'entity', name: 'Contract' },
    { kind: 'entity', name: 'Product' }, { kind: 'entity', name: 'Order' },
    { kind: 'relation', name: 'Task→Contract' }, { kind: 'relation', name: 'Customer→Order' }, { kind: 'relation', name: 'Order→Product' },
    { kind: 'logic', name: '逾期判定' }, { kind: 'logic', name: '风险评级' },
    { kind: 'action', name: '催办' }, { kind: 'action', name: '结案' },
    { kind: 'term', name: '拟办' }, { kind: 'term', name: '督办' }, { kind: 'term', name: '逾期' }
  ],
  auto: [
    { kind: 'entity', name: 'Task' }, { kind: 'entity', name: 'Contract' },
    { kind: 'relation', name: 'Task→Contract' },
    { kind: 'logic', name: '逾期判定' },
    { kind: 'term', name: '逾期' }
  ],
  manual: []
}
const ontPreviewChips = computed(() => ONT_SCOPE_DATA[ontScope.value] ?? [])

function loadedCount(key: CtxColKey) {
  if (key === 'ontology') return ontScope.value === 'manual' ? 0 : ontPreviewChips.value.length
  if (key === 'docs' && attachedFile.value) return Math.max(1, (ctxItems.value.docs ?? []).filter(i => i.loaded).length)
  return (ctxItems.value[key] ?? []).filter(i => i.loaded).length
}

const ctxColumns = computed(() => [
  { key: 'modelPack' as CtxColKey, icon: '▣', label: t('cognitive.aiForge.catModelPack'), items: ctxItems.value.modelPack ?? [], loadedCount: loadedCount('modelPack'), addTitle: t('cognitive.aiForge.loadModelPack'), emptyText: t('cognitive.aiForge.ctxEmptyModel'), emptyHint: t('cognitive.aiForge.ctxEmptyHintSelect') },
  { key: 'dataLink' as CtxColKey, icon: '⛁', label: t('cognitive.aiForge.catDataLink'), items: ctxItems.value.dataLink ?? [], loadedCount: loadedCount('dataLink'), addTitle: t('cognitive.aiForge.addDataLink'), emptyText: t('cognitive.aiForge.ctxEmptyData'), emptyHint: t('cognitive.aiForge.ctxEmptyHintNew') },
  { key: 'tools' as CtxColKey, icon: '✣', label: t('cognitive.aiForge.catTools'), items: ctxItems.value.tools ?? [], loadedCount: loadedCount('tools'), addTitle: t('cognitive.aiForge.enableTool'), emptyText: '', emptyHint: '' },
  { key: 'docs' as CtxColKey, icon: '▤', label: t('cognitive.aiForge.catDocs'), items: docColumnItems.value, loadedCount: loadedCount('docs'), addTitle: t('cognitive.aiForge.uploadDoc'), emptyText: t('cognitive.aiForge.ctxEmptyDoc'), emptyHint: t('cognitive.aiForge.ctxEmptyHintUpload') },
  { key: 'ontology' as CtxColKey, icon: '◎', label: t('cognitive.aiForge.catOntology'), items: [], loadedCount: loadedCount('ontology'), addTitle: t('cognitive.aiForge.viewOntology'), emptyText: '', emptyHint: '' },
  { key: 'func' as CtxColKey, icon: 'ƒ', label: t('cognitive.aiForge.catFunc'), items: ctxItems.value.func ?? [], loadedCount: loadedCount('func'), addTitle: t('cognitive.aiForge.registerFunc'), emptyText: t('cognitive.aiForge.ctxEmptyFunc'), emptyHint: t('cognitive.aiForge.ctxEmptyHintRegister') }
])

// 文档列：真实上传的文件优先合并进列表
const docColumnItems = computed<CtxItem[]>(() => {
  const base = ctxItems.value.docs ?? []
  if (attachedFile.value && !base.some(d => d.name === attachedFile.value?.name)) {
    return [{ icon: '📄', name: attachedFile.value.name, meta: attachedFile.value.size, loaded: true }, ...base]
  }
  return base
})

const ctxTraySummary = computed(() => {
  const parts: string[] = [`1 ${t('cognitive.aiForge.toolUnit')}`]
  if (selectedEntities.value.length) parts.push(`${selectedEntities.value.length} ${t('cognitive.aiForge.entityUnit')}`)
  if (attachedFile.value) parts.push(`1 ${t('cognitive.aiForge.docUnit')}`)
  if (execCount.value) parts.push(`${execCount.value} ${t('cognitive.aiForge.writtenUnit')}`)
  return `${t('cognitive.aiForge.context')}：${parts.join(' · ')}`
})

function toggleContext() {
  ctxOpen.value = !ctxOpen.value
}

function toggleItem(key: CtxColKey, name: string) {
  const list = ctxItems.value[key]
  if (!list) return
  const item = list.find(i => i.name === name)
  if (!item) return
  item.loaded = !item.loaded
  toast((item.loaded ? t('cognitive.aiForge.enabledItem') : t('cognitive.aiForge.removedItem')) + '：' + name)
}

function loadDemo(key: CtxColKey) {
  const demo = DEMO_ITEMS[key]
  if (!demo) {
    toast(t('cognitive.aiForge.comingSoon'))
    return
  }
  ctxItems.value[key] = demo.map(i => ({ ...i }))
  toast(`${t('cognitive.aiForge.loadedN')} ${demo.length}`)
}

function selectOntScope(scope: 'all' | 'auto' | 'manual') {
  ontScope.value = scope
  toast({ all: t('cognitive.aiForge.ontScopeAllToast'), auto: t('cognitive.aiForge.ontScopeAutoToast'), manual: t('cognitive.aiForge.ontScopeManualToast') }[scope])
}

// ── Helpers ──
function toast(msg: string) {
  toastMsg.value = msg
  toastVisible.value = true
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { toastVisible.value = false }, 1800)
}

function scrollStream() {
  void nextTick(() => {
    if (streamEl.value) streamEl.value.scrollTop = streamEl.value.scrollHeight
  })
}

function confColor(c: number) {
  return c >= 0.85 ? '#B57A4E' : c >= 0.7 ? '#A66A2E' : '#C76B5B'
}
function confBg(c: number) {
  return c >= 0.85 ? 'rgba(181, 122, 78, 0.08)' : c >= 0.7 ? 'rgba(166, 106, 46, 0.12)' : 'rgba(199, 107, 91, 0.08)'
}
function confIcon(c: number) {
  return c >= 0.85 ? '●' : c >= 0.7 ? '◐' : '○'
}

// ── Welcome screen dismissal ──
function dismissWelcome(): Promise<void> {
  if (!welcomeVisible.value) return Promise.resolve()
  welcomeHiding.value = true
  return new Promise(resolve => {
    setTimeout(() => {
      welcomeVisible.value = false
      welcomeHiding.value = false
      resolve()
    }, 220)
  })
}

// ── Session bootstrap ──
async function ensureSession(): Promise<string> {
  if (sessionId.value) return sessionId.value
  const res = await createAiForgeSession({ scenario: 'metric_design', title: t('cognitive.aiForge.metricIntentTitle') })
  if (res.state === BackendStateEnum.Ready && res.data?.session_id) {
    sessionId.value = res.data.session_id
    return sessionId.value
  }
  toast(t('cognitive.aiForge.sessionFailed'))
  return ''
}

// ── Intent entry: card / chip / free text all route here ──
const INTENT_TEXT: Record<string, string> = {
  metric: '帮我发现 Task 的逾期相关指标口径',
  entity: '从模型包现有实体中，帮我建模 Customer 的扩展属性',
  relation: '看 Task 和 Contract 之间有没有隐含的业务关系',
  rule: '验证逾期判定规则对近 3 个月事件的命中率',
  app: '把当前的拟办模型投影成应用，发布到 AI 展览坊'
}

async function fireIntent(type: string) {
  await dismissWelcome()
  const text = INTENT_TEXT[type] || type
  streamItems.value.push({ id: uid('fde'), kind: 'fde-bubble', speaker: 'FDE', text })
  scrollStream()
  if (type === 'metric') {
    void handleMetricIntent()
  } else {
    showComingSoon()
  }
}

function quickIntent(type: string) {
  void fireIntent(type)
}

async function sendIntent() {
  const text = intentText.value.trim()
  if (!text) return
  intentText.value = ''
  await dismissWelcome()
  streamItems.value.push({ id: uid('fde'), kind: 'fde-bubble', speaker: 'FDE', text })
  scrollStream()

  if (text.includes('指标口径') || text.includes('逾期')) {
    void handleMetricIntent()
  } else {
    showComingSoon()
  }
}

function showComingSoon() {
  const loadingId = uid('load')
  streamItems.value.push({ id: loadingId, kind: 'loading', speaker: 'AI', text: t('cognitive.aiForge.understanding') })
  scrollStream()
  setTimeout(() => {
    streamItems.value = streamItems.value.filter(i => i.id !== loadingId)
    streamItems.value.push({ id: uid('ai'), kind: 'text', speaker: 'AI', html: t('cognitive.aiForge.comingSoon') })
    scrollStream()
  }, 700)
}

// ── Metric intent flow (real API) ──
async function handleMetricIntent() {
  const sid = await ensureSession()
  if (!sid) return
  // 真实发消息 → 引导卡
  const res = await postAiForgeMessage(sid, { content: '帮我发现指标口径' })
  if (res.state === BackendStateEnum.Ready && res.data) {
    streamItems.value.push({ id: uid('ai'), kind: 'text', speaker: 'AI', html: escapeHtml(res.data.message.content) })
  } else {
    streamItems.value.push({ id: uid('ai'), kind: 'text', speaker: 'AI', html: `好的。进行 <b>${t('cognitive.aiForge.metricIntentTitle')}</b>，需要两步准备：` })
  }
  scrollStream()
  await loadEntities(sid)
  streamItems.value.push({ id: uid('step'), kind: 'step-card', speaker: 'AI' })
  scrollStream()
}

async function loadEntities(sid: string) {
  const res = await listAiForgeEntities(sid, { limit: 20 })
  if (res.state === BackendStateEnum.Ready && res.data?.data?.length) {
    availableEntities.value = res.data.data.map((e, i) => ({
      name: e.name || e.id || e.label || `entity_${i}`,
      icon: ENTITY_ICONS[i % ENTITY_ICONS.length] ?? '◈',
      propCount: e.property_count ?? 0
    }))
  } else {
    availableEntities.value = []
  }
}

// ── Entity selection ──
function toggleEntity(name: string) {
  const idx = selectedEntities.value.indexOf(name)
  if (idx >= 0) {
    selectedEntities.value.splice(idx, 1)
  } else {
    if (selectedEntities.value.length >= 2) {
      toast(t('cognitive.aiForge.maxEntities'))
      return
    }
    selectedEntities.value.push(name)
  }
}

function removeEntity(name: string) {
  selectedEntities.value = selectedEntities.value.filter(e => e !== name)
  toast(t('cognitive.aiForge.removeEntity') + ': ' + name)
}

function clearEntities() {
  selectedEntities.value = []
  toast(t('cognitive.aiForge.entitiesCleared'))
}

// ── File attach (real upload) ──
function attachDoc() {
  fileInputEl.value?.click()
}

async function onFilePicked(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  const sid = await ensureSession()
  if (!sid) return
  const res = await uploadAiForgeDocument(sid, file)
  if (res.state === BackendStateEnum.Ready && res.data) {
    attachedFile.value = { name: res.data.filename, size: formatSize(file.size), documentId: res.data.document_id }
  } else {
    toast(res.message || t('cognitive.aiForge.discoverFailed'))
  }
}

function removeFile() {
  attachedFile.value = null
  toast(t('cognitive.aiForge.removeFile'))
}

function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function escapeHtml(s: string) {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

// ── Run analysis (real discover-metrics) ──
async function runMetricAnalysis() {
  if (!stepReady.value || !attachedFile.value || !sessionId.value) return
  analyzing.value = true
  const loadingId = uid('load')
  streamItems.value.push({ id: loadingId, kind: 'loading', speaker: 'AI', text: t('cognitive.aiForge.analysisLoading') })
  scrollStream()

  const res = await discoverAiForgeMetrics(sessionId.value, {
    entity_ids: [...selectedEntities.value],
    document_ids: [attachedFile.value.documentId]
  })
  streamItems.value = streamItems.value.filter(i => i.id !== loadingId)
  analyzing.value = false

  if (res.state !== BackendStateEnum.Ready || !res.data) {
    streamItems.value.push({ id: uid('ai'), kind: 'text', speaker: 'AI', html: escapeHtml(res.message || t('cognitive.aiForge.discoverFailed')) })
    scrollStream()
    return
  }

  proposalId.value = res.data.proposal_id
  const candidates = res.data.candidates || []
  if (!candidates.length) {
    streamItems.value.push({ id: uid('ai'), kind: 'text', speaker: 'AI', html: t('cognitive.aiForge.noMetrics') })
    scrollStream()
    return
  }

  const entityNames = selectedEntities.value.join('、')
  streamItems.value.push({ id: uid('ai'), kind: 'text', speaker: 'AI', html: `${t('cognitive.aiForge.analysisResult')} <b>${escapeHtml(entityNames)}</b>。` })

  metrics.value = candidates.map((c, i) => ({
    id: `m_${i}_${Date.now()}`,
    name: c.name,
    candidate: c.name,
    layer: c.layer,
    conf: c.confidence,
    calc: c.calc ? escapeHtml(c.calc) : '',
    entity: c.bound_entity || '',
    doc: c.source_doc || attachedFile.value?.name || '',
    dims: c.dimensions || [],
    match: c.match || '',
    warn: c.confidence < 0.7,
    confirmed: false,
    dismissed: false
  }))
  streamItems.value.push({ id: uid('grid'), kind: 'metric-grid', speaker: 'AI', metrics: metrics.value })
  scrollStream()
}

// ── Metric actions (real confirm) ──
async function confirmMetric(id: string) {
  const m = metrics.value.find(x => x.id === id)
  if (!m || !proposalId.value) return
  const res = await confirmAiForgeProposal(proposalId.value, { decision: 'confirm', selected_candidates: [m.candidate] })
  if (res.state !== BackendStateEnum.Ready || res.data?.status !== 'written') {
    toast(res.message || t('cognitive.aiForge.discoverFailed'))
    return
  }
  m.confirmed = true
  execCount.value++
  addLog(t('cognitive.aiForge.confirmed'), `${m.entity}.${m.name} (scope=type, derived)`)
  toast(t('cognitive.aiForge.confirmed'))
}

function dismissMetric(id: string) {
  const m = metrics.value.find(x => x.id === id)
  if (!m) return
  m.dismissed = true
  toast(t('cognitive.aiForge.dismissed'))
}

function addLog(title: string, detail: string) {
  execLog.value.unshift({ id: uid('log'), title, detail })
}

// ── Close context tray on outside click ──
function onDocumentClick(e: MouseEvent) {
  const tray = document.querySelector('.ctx-tray')
  const toggle = document.querySelector('.ctx-toggle')
  if (ctxOpen.value && toggle && !toggle.contains(e.target as Node) && (!tray || !tray.contains(e.target as Node))) {
    ctxOpen.value = false
  }
}

// Register / cleanup document click listener
onMounted(() => document.addEventListener('click', onDocumentClick))
onUnmounted(() => document.removeEventListener('click', onDocumentClick))
</script>

<style lang="scss" scoped>
$green: #B57A4E;
$green2: rgba(181, 122, 78, 0.07);
$ink: #2E2E2E;
$muted: #6E6862;
$faint: #8A847C;
$paper: #FFFFFF;
$gold: #A66A2E;
$gold-soft: rgba(166, 106, 46, 0.12);
$blue: #B57A4E;
$blue-soft: rgba(181, 122, 78, 0.1);
$purple: #a78bfa;
$purple-soft: rgba(167, 139, 250, 0.1);
$red: #C76B5B;
$red-soft: rgba(199, 107, 91, 0.08);
$line: rgba(127, 140, 141, 0.1);
$shadow-sm: 0 4px 14px rgba(0, 0, 0, 0.3);

.ai-forge {
  height: 100%;
  min-height: calc(100vh - var(--spacing-36));
  display: grid;
  grid-template-rows: auto 1fr;
  overflow: hidden;
  background: radial-gradient(circle at 78% -12%, rgba(181, 122, 78, 0.12), transparent 35%), linear-gradient(135deg, var(--paper), var(--paper-2));
  color: $ink;
  font-family: 'Avenir Next', system-ui, -apple-system, sans-serif;
}

/* Top bar */
.topbar {
  padding: 16px 24px 10px;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  border-bottom: 1px solid $line;
  background: rgba(255, 255, 255, 0.5);

  h1 {
    font-family: Georgia, 'Times New Roman', serif;
    font-size: 26px;
    color: $green;
    line-height: 1;
    margin: 0;
  }
}

.byline {
  font-size: 11px;
  color: $muted;
  margin-top: 3px;
}

.pills {
  display: flex;
  gap: 6px;
  align-items: center;
}

.pill {
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.8);
  border: 1px solid $line;
  padding: 5px 10px;
  font-size: 11px;
  font-weight: 900;
  color: #6E6862;

  &.active {
    background: $green;
    color: #FAF9F6;
    border-color: $green;
  }
}

/* Workspace */
.workspace {
  flex: 1;
  display: grid;
  grid-template-columns: 1fr 280px;
  overflow: hidden;
  min-height: 0;
}

/* Main column */
.main-col {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-width: 0;
}

/* Card stream */
.card-stream {
  flex: 1;
  overflow: auto;
  padding: 18px 20px 24px;
  display: grid;
  gap: 14px;
  align-content: start;
}

/* Sender */
.sender {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  font-weight: 900;
  color: $green;
  margin-bottom: -8px;

  &.fde {
    justify-content: flex-end;
    color: $muted;
  }
}

.avatar {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 10px;
  background: $green;
  color: #FAF9F6;

  .fde & {
    background: #d8c29c;
    color: #302411;
  }
}

/* AI message */
.ai-msg {
  max-width: 760px;
  font-size: 13px;
  color: $ink;
  line-height: 1.7;
  padding: 0;
}

/* FDE bubble */
.fde-bubble {
  max-width: 600px;
  margin-left: auto;
  background: $green;
  color: #FAF9F6;
  border-radius: 16px;
  padding: 10px 14px;
  font-size: 13px;
  line-height: 1.6;
}

/* Cards */
.card {
  border: 1px solid $line;
  border-radius: 18px;
  background: $paper;
  box-shadow: $shadow-sm;
  overflow: hidden;
  max-width: 680px;
  animation: cardIn 0.35s ease;

  &.confirmed {
    opacity: 0.78;
    border-color: rgba(181, 122, 78, 0.15);
  }

  &.dismissed {
    opacity: 0.55;
  }
}

@keyframes cardIn {
  from { opacity: 0; transform: translateY(14px); }
}

.c-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 18px 10px;
  align-items: flex-start;
}

.c-kicker {
  font-size: 9px;
  font-weight: 900;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: $faint;
  margin-bottom: 3px;
}

.c-type {
  font-size: 9px;
  font-weight: 900;
  padding: 2px 7px;
  border-radius: 999px;
  background: $green2;
  color: $green;

  &.gold {
    background: $gold-soft;
    color: $gold;
  }

  &.blue {
    background: $blue-soft;
    color: $blue;
  }

  &.purple {
    background: $purple-soft;
    color: $purple;
  }
}

.c-title {
  font-family: Georgia, 'Times New Roman', serif;
  font-size: 19px;
  color: $green;
  line-height: 1.2;
}

.c-head-badges {
  display: flex;
  gap: 5px;
  align-items: flex-start;
}

.badge {
  font-size: 9px;
  font-weight: 900;
  padding: 2px 7px;
  border-radius: 999px;
}

.c-body {
  padding: 4px 18px 12px;
  display: grid;
  gap: 8px;
}

.calc {
  background: rgba(181, 122, 78, 0.04);
  border: 1px solid rgba(181, 122, 78, 0.07);
  border-radius: 9px;
  padding: 8px 11px;
  font: 12px / 1.6 'SF Mono', Menlo, monospace;
  color: #2E2E2E;

  :deep(.match) {
    background: rgba(181, 122, 78, 0.12);
    padding: 1px 4px;
    border-radius: 3px;
    font-weight: 900;
  }

  :deep(.kw) {
    color: $green;
    font-weight: 900;
  }
}

.meta-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

.meta-i {
  display: flex;
  gap: 6px;
  font-size: 11px;
  padding: 4px 8px;
  border-radius: 6px;
  background: rgba(243, 239, 234, 0.5);
}

.meta-k {
  color: $faint;
  font-size: 9px;
  font-weight: 900;
}

.meta-v {
  font-weight: 700;
}

.match-line {
  font-size: 11px;
  color: $muted;
  line-height: 1.55;
  padding: 6px 8px;
  border-radius: 7px;
  background: rgba(181, 122, 78, 0.025);
}

.warn-line {
  font-size: 11px;
  font-weight: 800;
  color: #A66A2E;
  padding: 5px 8px;
  border-radius: 7px;
  background: $gold-soft;
}

.source-line {
  display: flex;
  gap: 8px;
  font-size: 11px;
  color: $muted;
}

.src {
  font-weight: 900;
  color: $green;
  font-family: 'SF Mono', Menlo, monospace;
}

.dim-row {
  display: flex;
  gap: 6px;
  align-items: center;
  flex-wrap: wrap;
}

.dim-label {
  font-size: 9px;
  font-weight: 900;
  color: $faint;
}

.dim-chip {
  font-size: 10px;
  font-weight: 800;
  padding: 3px 8px;
  border: 1px solid $line;
  border-radius: 999px;
  background: var(--panel);
  color: $muted;
}

/* Card grid */
.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 12px;
  max-width: 940px;
  animation: gridIn 0.5s ease;

  .card {
    max-width: none;
    animation: cardPop 0.4s ease backwards;

    &:nth-child(1) { animation-delay: 0.05s; }
    &:nth-child(2) { animation-delay: 0.15s; }
    &:nth-child(3) { animation-delay: 0.25s; }
  }

  .c-head { padding: 12px 14px 8px; }
  .c-title { font-size: 16px; }
  .c-body { padding: 4px 14px 10px; gap: 6px; }
  .calc { font-size: 11px; padding: 6px 9px; }
  .meta-row { grid-template-columns: 1fr 1fr; gap: 4px; }
  .meta-i { font-size: 10px; padding: 3px 6px; }
  .match-line { font-size: 10px; }
  .c-actions { padding: 8px 14px; }
  .btn { font-size: 10px; padding: 5px 8px; }
}

@keyframes gridIn {
  from { opacity: 0; transform: translateY(10px); }
}

@keyframes cardPop {
  from { opacity: 0; transform: scale(0.95) translateY(8px); }
}

/* Next step card */
.next-step-card {
  .next-step {
    display: grid;
    gap: 8px;
    padding: 12px 16px;
  }
}

.ns-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border: 1.5px dashed rgba(181, 122, 78, 0.18);
  border-radius: 14px;
  background: rgba(243, 239, 234, 0.6);
  cursor: pointer;
  transition: 0.12s;

  &:hover {
    border-color: rgba(181, 122, 78, 0.35);
    background: rgba(181, 122, 78, 0.04);
  }

  &.done {
    border-style: solid;
    border-color: rgba(181, 122, 78, 0.2);
    background: rgba(181, 122, 78, 0.04);
  }
}

.ns-icon {
  font-size: 20px;
  flex: none;
}

.ns-label {
  font-weight: 800;
  font-size: 13px;
  color: $ink;
}

.ns-desc {
  font-size: 11px;
  color: $faint;
  margin-top: 1px;
}

.ns-check {
  color: #B57A4E;
  font-size: 16px;
  font-weight: 900;
  margin-left: auto;
  display: none;

  .ns-item.done & { display: block; }
}

/* Entity selector */
.ent-selector {
  padding: 0 16px 8px;
}

.ent-chips {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  padding: 4px 0;
}

.ent-chip {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 11px;
  border: 1.5px solid rgba(127, 140, 141, 0.1);
  border-radius: 999px;
  background: var(--panel);
  font-size: 12px;
  font-weight: 800;
  color: $muted;
  cursor: pointer;
  transition: 0.12s;

  &:hover { border-color: rgba(181, 122, 78, 0.28); }

  &.selected {
    background: $green;
    border-color: $green;
    color: #FAF9F6;
  }
}

.ent-n {
  font-size: 9px;
  opacity: 0.65;
}

/* File attach */
.file-attach-row {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 0 16px 8px;
}

.file-chip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: var(--panel);
  border: 1.5px solid rgba(181, 122, 78, 0.12);
  border-radius: 12px;
  font-size: 12px;
}

.f-icon { font-size: 18px; }
.f-name { font-weight: 800; }
.f-size { font-size: 10px; color: $faint; }
.f-size-inline { font-size: 9px; color: $faint; font-weight: 400; }

.file-remove {
  font-size: 10px;
  color: $faint;
  cursor: pointer;

  &:hover { color: $red; }
}

/* Card actions */
.c-actions {
  display: flex;
  gap: 6px;
  padding: 10px 18px;
  border-top: 1px solid $line;
  background: rgba(255, 255, 255, 0.45);
}

.btn {
  border: 1px solid rgba(127, 140, 141, 0.13);
  border-radius: 9px;
  background: var(--panel);
  color: #6E6862;
  font-size: 11px;
  font-weight: 900;
  padding: 7px 11px;
  cursor: pointer;
  font-family: inherit;
  transition: 0.12s;

  &:hover {
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(181, 122, 78, 0.06);
  }

  &.primary {
    background: $green;
    border-color: $green;
    color: #FAF9F6;
  }

  &:disabled {
    opacity: 0.35;
    pointer-events: none;
  }
}

/* Intent bar */
.intent-bar {
  padding: 12px 20px;
  border-top: 1px solid $line;
  background: rgba(255, 255, 255, 0.5);
}

.intent-tools {
  display: flex;
  gap: 6px;
  margin-bottom: 8px;
  align-items: center;
}

.tool-chip {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border: 1px solid $line;
  border-radius: 999px;
  background: var(--panel);
  font-size: 10px;
  font-weight: 800;
  color: $muted;
  cursor: pointer;
  transition: 0.1s;

  &:hover {
    border-color: rgba(181, 122, 78, 0.25);
    color: $green;
  }
}

.tc-icon { font-size: 12px; }

.tool-hint {
  font-size: 10px;
  color: $faint;
  margin-left: auto;
}

.intent-row {
  display: flex;
  gap: 10px;
  align-items: stretch;
}

.intent-input {
  flex: 1;
  border: 2px solid rgba(127, 140, 141, 0.08);
  border-radius: 14px;
  padding: 10px 14px;
  font-size: 14px;
  background: var(--panel);
  color: $ink;
  outline: none;
  font-family: inherit;
  resize: none;
  min-height: 46px;
  max-height: 90px;
  line-height: 1.6;
  transition: 0.15s;

  &:focus {
    border-color: rgba(181, 122, 78, 0.3);
    box-shadow: 0 0 0 3px rgba(181, 122, 78, 0.06);
  }

  &::placeholder { color: $faint; }
}

.intent-send {
  flex: none;
  min-width: 46px;
  height: 46px;
  border-radius: 14px;
  border: none;
  background: $green;
  color: #FAF9F6;
  font-size: 18px;
  cursor: pointer;
  transition: 0.12s;
  display: flex;
  align-items: center;
  justify-content: center;

  &:hover { box-shadow: 0 4px 16px rgba(181, 122, 78, 0.25); }
  &:disabled { opacity: 0.35; pointer-events: none; }
}

/* Loading */
.loading-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-radius: 14px;
  background: rgba(243, 239, 234, 0.7);
  border: 1px solid $line;
  max-width: 680px;
}

.spinner {
  width: 22px;
  height: 22px;
  border: 3px solid rgba(127, 140, 141, 0.06);
  border-top-color: $green;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-text {
  font-size: 13px;
  color: $muted;
}

/* Right panel */
.panel {
  border-left: 1px solid $line;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.4);
}

.ph {
  padding: 14px 16px 10px;
  border-bottom: 1px solid $line;
  font-size: 12px;
  font-weight: 950;
  color: $green;
  display: flex;
  align-items: center;
  gap: 6px;
}

.pb {
  overflow: auto;
  padding: 12px 14px;
  display: grid;
  gap: 10px;
  align-content: start;
}

.stat {
  border-radius: 14px;
  background: var(--panel);
  border: 1px solid rgba(127, 140, 141, 0.06);
  padding: 12px 14px;
}

.stat-label {
  font-size: 9px;
  font-weight: 900;
  color: $faint;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  margin-bottom: 4px;
}

.stat-val {
  font-family: Georgia, 'Times New Roman', serif;
  font-size: 20px;
  color: $green;
  line-height: 1.2;
}

.stat-sub {
  font-size: 10px;
  color: $muted;
  margin-top: 3px;
}

/* Context chips in right panel */
.ctx-ent-chips {
  display: grid;
  gap: 2px;
  margin-top: 4px;
}

.ctx-chip {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  border-radius: 7px;
  background: rgba(181, 122, 78, 0.04);
  font-size: 11px;
  font-weight: 700;
  color: $ink;
  margin-top: 3px;
}

.cx-remove {
  flex: none;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 10px;
  color: $faint;
  cursor: pointer;
  transition: 0.1s;
  border: none;
  background: transparent;
  margin-left: auto;

  &:hover {
    background: rgba(199, 107, 91, 0.15);
    color: $red;
  }
}

/* Execution log */
.exec-log-section {
  margin-top: 6px;
}

.exec-log-title {
  font-size: 9px;
  font-weight: 900;
  color: $faint;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  margin-bottom: 6px;
}

.exec-log-list {
  display: grid;
  gap: 6px;
}

.exec-log-empty {
  font-size: 11px;
  color: $faint;
}

.log-item {
  padding: 8px 10px;
  border-radius: 10px;
  background: rgba(181, 122, 78, 0.03);
  font-size: 11px;
}

.log-title {
  font-weight: 800;
  color: $green;
  margin-bottom: 2px;
}

.log-meta {
  font-size: 10px;
  color: $faint;
}

/* Context toggle & dropdown */
.ctx-toggle-wrap {
  position: relative;
}

.ctx-toggle {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border: 1px solid $line;
  border-radius: 999px;
  background: var(--panel);
  font-size: 11px;
  font-weight: 800;
  color: $muted;
  cursor: pointer;
  transition: 0.12s;

  &:hover {
    border-color: rgba(181, 122, 78, 0.28);
    color: $green;
  }

  &.open {
    background: $green;
    border-color: $green;
    color: #FAF9F6;
  }
}

.ctx-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: $faint;

  .ctx-toggle.open & { background: #FAF9F6; }
  &.live { background: $green; }
  .ctx-toggle.open &.live { background: #FAF9F6; }
}

.ctx-count {
  font-size: 10px;
  color: $faint;

  .ctx-toggle.open & { color: rgba(244, 247, 246, 0.7); }
}

.ctx-panel {
  display: none;
  position: absolute;
  top: 100%;
  right: 0;
  width: 320px;
  margin-top: 8px;
  background: $paper;
  border: 1px solid $line;
  border-radius: 18px;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.5);
  z-index: 50;
  overflow: hidden;

  &.open {
    display: block;
    animation: ctxIn 0.18s ease;
  }
}

@keyframes ctxIn {
  from { opacity: 0; transform: translateY(-8px); }
}

.ctx-panel-body {
  padding: 14px 16px;
  display: grid;
  gap: 10px;
}

.ctx-cat {
  display: grid;
  gap: 0;

  &.open .ctx-cat-caret { transform: rotate(90deg); }
  &.open .ctx-cat-drawer { display: block; }
}

.ctx-cat-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 10px;
  background: rgba(243, 239, 234, 0.5);
  border: 1px solid rgba(127, 140, 141, 0.04);
  font-size: 12px;
  cursor: pointer;
  transition: 0.12s;
  user-select: none;

  &:hover {
    background: rgba(243, 239, 234, 0.85);
    border-color: rgba(127, 140, 141, 0.1);
  }
}

.ctx-cat-icon { font-size: 15px; flex: none; }

.ctx-cat-label {
  font-weight: 800;
  color: $ink;
  flex: 1;
}

.ctx-cat-val {
  font-size: 10px;
  color: $faint;
  text-align: right;
}

.ctx-cat-caret {
  font-size: 8px;
  color: $faint;
  transition: transform 0.2s;
  flex: none;
}

.ctx-cat-bar {
  height: 3px;
  border-radius: 999px;
  background: rgba(127, 140, 141, 0.06);
  overflow: hidden;
  margin: 0 10px 6px;

  span {
    display: block;
    height: 100%;
    border-radius: 999px;
    background: $green;
    transition: width 0.3s;
  }
}

.ctx-cat-drawer {
  display: none;
  padding: 2px 10px 8px 36px;
}

.ctx-cat-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 8px;
  border-radius: 8px;
  background: rgba(243, 239, 234, 0.5);
  font-size: 11px;
  margin: 2px 0;
}

.ci-icon { font-size: 12px; flex: none; }
.ci-name { font-weight: 700; color: $ink; flex: 1; }
.ci-meta { font-size: 9px; color: $faint; }

.ci-action {
  font-size: 9px;
  font-weight: 900;
  color: $green;
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 4px;
  transition: 0.1s;

  &:hover { background: $green2; }
}

.ctx-cat-empty {
  font-size: 10px;
  color: $faint;
  padding: 4px 8px;
}

.ctx-cat-actions {
  display: flex;
  gap: 6px;
  padding: 6px 0 0;

  .btn { font-size: 10px; padding: 4px 8px; }
}

.ctx-bottom {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  padding: 10px 16px;
  border-top: 1px solid $line;
  background: rgba(255, 255, 255, 0.5);

  .btn { font-size: 10px; padding: 5px 9px; }
}

/* Toast */
.toast {
  position: fixed;
  right: 22px;
  bottom: 22px;
  background: $green;
  color: #FAF9F6;
  border-radius: 12px;
  padding: 10px 14px;
  font-size: 12px;
  font-weight: 800;
  box-shadow: 0 12px 30px rgba(0, 0, 0, 0.4);
  opacity: 0;
  transform: translateY(8px);
  transition: 0.2s;
  z-index: 60;

  &.show {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Welcome screen */
.welcome-screen {
  padding: 24px 0 8px;
  display: grid;
  gap: 18px;
  animation: wsIn 0.5s ease;

  &.hiding {
    animation: wsOut 0.22s ease forwards;
    pointer-events: none;
  }
}

@keyframes wsIn {
  from { opacity: 0; transform: translateY(14px); }
}

@keyframes wsOut {
  to { opacity: 0; transform: translateY(-10px); }
}

.wc-eyebrow {
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: $faint;
}

.wc-title {
  font-family: Georgia, 'Times New Roman', serif;
  font-size: 28px;
  color: $green;
  line-height: 1.15;
  margin-top: 4px;
}

.wc-sub {
  font-size: 12px;
  color: $muted;
  margin-top: 4px;
}

.wi-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
  max-width: 700px;
}

.wi-card {
  padding: 16px 16px 14px;
  border: 1.5px solid rgba(127, 140, 141, 0.09);
  border-radius: 18px;
  background: rgba(243, 239, 234, 0.72);
  cursor: pointer;
  transition: 0.16s;
  display: grid;
  gap: 5px;
  position: relative;
  overflow: hidden;

  &::before {
    content: '';
    position: absolute;
    inset: 0;
    background: radial-gradient(circle at 80% 0%, rgba(181, 122, 78, 0.04), transparent 60%);
    pointer-events: none;
  }

  &:hover {
    border-color: rgba(181, 122, 78, 0.28);
    background: var(--panel);
    transform: translateY(-3px);
    box-shadow: 0 8px 24px rgba(181, 122, 78, 0.1);

    .wi-arrow {
      opacity: 1;
      color: $green;
    }
  }

  &:active {
    transform: translateY(-1px);
  }
}

.wi-icon {
  font-size: 22px;
  line-height: 1;
}

.wi-label {
  font-weight: 900;
  font-size: 13px;
  color: $ink;
  margin-top: 3px;
}

.wi-desc {
  font-size: 10px;
  color: $faint;
  line-height: 1.5;
}

.wi-arrow {
  position: absolute;
  bottom: 12px;
  right: 14px;
  font-size: 14px;
  color: $faint;
  opacity: 0;
  transition: 0.16s;
}

.wc-hint {
  font-size: 11px;
  color: $faint;
  display: flex;
  align-items: center;
  gap: 6px;

  b {
    color: $ink;
  }
}

.wc-dot {
  color: rgba(127, 140, 141, 0.15);
}

.wc-ready {
  color: $green;
  font-weight: 800;
}

/* Responsive */
@media (max-width: 960px) {
  .workspace {
    grid-template-columns: 1fr;
  }

  .panel {
    display: none;
  }

  .card-grid {
    grid-template-columns: 1fr;
  }
}
</style>
