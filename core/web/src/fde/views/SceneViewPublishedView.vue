<template>
  <section class="pub-workbench" aria-label="已发布场景工作台">
    <header class="pub-topbar">
      <div class="pub-title-group">
        <nav class="pub-breadcrumb" aria-label="场景位置">
          <router-link :to="{ name: 'CognitiveSceneViews', query: workspaceQuery(route.query) }">场景视图</router-link>
          <span aria-hidden="true">/</span>
          <h1>{{ publishedView?.published_name || publishedView?.name || '场景工作台' }}</h1>
        </nav>
        <span v-if="publishedView" class="pub-status-badge">● 已发布 · v{{ publishedView.published_revision || revisionParam }}</span>
        <span v-if="publishedView" class="pub-meta-tag">
          {{ sourceLabel }} · <code>{{ publishedView.entity }}</code>
        </span>
      </div>

      <div class="pub-actions">
        <router-link v-if="route.query.setId" :to="{name:'CognitiveObjectSets'}">对象集筛选 · v{{ route.query.setRevision }}</router-link>
        <button type="button" :disabled="loading" @click="reloadAll">刷新</button>
        <button
          v-if="selectedDetail?.record"
          type="button"
          @click="openSelfPanel"
        >
          摘要抽屉
        </button>
        <button
          v-if="publishedView && selectedDetail?.record"
          type="button"
          class="ask-btn"
          :disabled="loading"
          @click="askCopilot"
        >
          ✦ 请 AIP 核对
        </button>
      </div>
    </header>

    <div v-if="fatalError" role="alert" class="pub-banner error">
      <div>
        <strong>{{ staleConflict ? '发布链接版本已过期（409）' : '无法打开已发布视图' }}</strong>
        <p>{{ fatalError }}</p>
      </div>
      <router-link class="pub-back-link" :to="{ name: 'CognitiveSceneViews', query: workspaceQuery(route.query) }">
        前往场景视图目录核对 →
      </router-link>
    </div>

    <p v-else-if="loading && !publishedView" role="status" class="pub-banner">正在加载已发布工作台…</p>

    <div v-else-if="publishedView" class="pub-grid">
      <!-- Left Inbox Queue -->
      <aside class="pub-queue" aria-label="待办对象队列">
        <div class="pub-queue-filters">
          <div class="pub-search-row">
            <input
              v-model="searchInput"
              type="search"
              placeholder="筛选可见字段或标识…"
              aria-label="筛选队列记录"
              @keydown.enter.prevent="applyQueueFilter"
            />
            <button type="button" @click="applyQueueFilter">筛选</button>
          </div>

          <div v-if="queueControls.length" class="pub-control-list">
            <label v-for="ctrl in queueControls" :key="ctrl.path" class="pub-control-item">
              <span>{{ ctrl.label }}</span>
              <select :value="activeControls[ctrl.path] || ''" @change="onControlChange(ctrl.path, ($event.target as HTMLSelectElement).value)">
                <option value="">全部</option>
                <option v-for="opt in controlOptions(ctrl.path)" :key="opt" :value="opt">{{ opt }}</option>
              </select>
            </label>
          </div>
        </div>

        <div v-if="queueError" role="alert" class="pub-queue-notice error">{{ queueError }}</div>
        <p v-else-if="queueLoading" role="status" class="pub-queue-notice">正在读取队列…</p>
        <p v-else-if="!queueRecords.length" class="pub-queue-notice">当前筛选条件下暂无可用记录。</p>

        <div v-else class="pub-queue-table-wrap">
          <table class="pub-queue-table" aria-label="待办记录列表">
            <thead>
              <tr>
                <th>对象</th>
                <th v-for="col in displayQueueColumns" :key="col">{{ fieldLabel(col) }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="item in queueRecords"
                :key="item.id"
                :ref="el => setRowRef(item.id, el as HTMLElement | null)"
                class="pub-queue-row"
                :class="{ selected: selectedRecordId === item.id }"
                :aria-selected="selectedRecordId === item.id"
                tabindex="0"
                @click="chooseRecord(item.id)"
                @keydown.enter.prevent="chooseRecord(item.id)"
                @keydown.space.prevent="chooseRecord(item.id)"
              >
                <td>
                  <strong>{{ item.label || item.id }}</strong>
                  <code v-if="item.label && item.label !== item.id">{{ item.id }}</code>
                </td>
                <td v-for="col in displayQueueColumns" :key="col" class="num">
                  {{ compactCellValue(col, item.values[col]) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <footer class="pub-queue-foot">
          <div class="pub-page-info">
            <span>第 {{ pageIndex + 1 }} 页 · 当前 {{ queueRecords.length }} 条</span>
            <small v-if="hasMore">已加载部分范围，可继续翻页</small>
          </div>
          <div class="pub-page-controls">
            <label class="sr-only" for="pub-page-size">每页条数</label>
            <select id="pub-page-size" :value="pageSize" aria-label="每页条数" @change="onPageSizeChange(Number(($event.target as HTMLSelectElement).value))">
              <option :value="10">10 / 页</option>
              <option :value="20">20 / 页</option>
              <option :value="50">50 / 页</option>
            </select>
            <button type="button" :disabled="pageIndex === 0 || queueLoading" aria-label="上一页" @click="prevPage">‹</button>
            <button type="button" :disabled="!hasMore || queueLoading" aria-label="下一页" @click="nextPage">›</button>
          </div>
        </footer>
      </aside>

      <!-- Center & Right Configured Object View -->
      <main class="pub-detail">
        <div v-if="missingRequestedId" role="alert" class="pub-banner warn">
          <div>
            <strong>未找到指定记录 <code>{{ missingRequestedId }}</code></strong>
            <p>链接中的记录不存在或不在当前授权范围内，系统未自动跳转其他记录，请从左侧待办队列明确选择。</p>
          </div>
        </div>
        <div v-else-if="detailError" role="alert" class="pub-banner error">
          <div>
            <strong>读取记录详情失败</strong>
            <p>{{ detailError }}</p>
          </div>
        </div>

        <div v-if="!selectedRecordId && !missingRequestedId" class="pub-empty-detail" role="status">
          <h2>请从左侧队列选择待核对记录</h2>
          <p>选择一条记录后，此处按已发布视角展示主对象事实、1 跳关联分列、确定性三态体检及受控业务行动。</p>
        </div>

        <SceneViewPanel
          v-else-if="selectedRecordId"
          v-model:active-perspective-id="activePerspectiveId"
          :view="publishedView"
          :base="baseParam"
          :entity-meta="entityMeta"
          :related-entities="relatedEntities"
          :record="selectedDetail?.record ?? selectedQueueRecord"
          :linked="selectedDetail?.linked"
          :check-results="selectedDetail?.check_results"
          :source-kind="selectedDetail?.source_kind ?? queueSourceKind"
          :sample="queueSample"
          :can-execute-actions="canExecuteActions"
          :detail-loading="detailLoading"
          :handoff-action="handoffProposal"
          mode="full"
          :use-published="true"
          :show-builder-links="false"
          @inspect-linked="openLinkedDrawer"
          @action-updated="onActionUpdated"
        />
      </main>
    </div>

    <!-- Reusable Panel Form Slide-Over Drawer -->
    <Teleport to="body">
      <div v-if="drawerTarget" class="pub-drawer-shade" @click.self="closeDrawer">
        <aside class="pub-drawer" role="dialog" aria-modal="true" :aria-label="drawerTarget.title">
          <header class="pub-drawer-head">
            <div>
              <small>对象摘要预览</small>
              <h2>{{ drawerTarget.title }}</h2>
            </div>
            <button type="button" aria-label="关闭对象面板" @click="closeDrawer">×</button>
          </header>
          <div class="pub-drawer-body">
            <SceneViewPanel
              :view="drawerTarget.view"
              :base="baseParam"
              :entity-meta="drawerTarget.entityMeta"
              :related-entities="relatedEntities"
              :record="drawerTarget.record"
              :linked="drawerTarget.linked"
              :check-results="drawerTarget.checkResults"
              :source-kind="selectedDetail?.source_kind ?? queueSourceKind"
              :sample="queueSample"
              :can-execute-actions="false"
              mode="panel"
              :use-published="true"
              :show-builder-links="false"
            />
          </div>
        </aside>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import SceneViewPanel from '../components/SceneViewPanel.vue'
import { sanitizeHandoffParameters } from '../composables/sceneNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'
import {
  SceneError,
  effectivePerspectives,
  sceneCatalog,
  scenePublishedView,
  sceneRecordDetail,
  sceneRecords,
  type CheckResult,
  type LinkedSectionData,
  type LinkSectionSpec,
  type SceneEntityMeta,
  type SceneRecord,
  type SceneRecordDetail,
  type SceneSourceKind,
  type SceneView
} from '../api/sceneViews.api'

const route = useRoute()
const router = useRouter()

const viewId = computed(() => String(route.params.viewId || ''))
const baseParam = computed(() => String(route.query.base || ''))
const revisionParam = computed(() => Number(route.query.revision || 0))
const requestedRecordParam = computed(() => typeof route.query.record === 'string' ? route.query.record.trim() : '')

const handoffProposal = computed(() => {
  const actionId = typeof route.query.handoffAction === 'string' ? route.query.handoffAction.trim() : ''
  if (!actionId) return undefined
  let parameters: Record<string, string | number | boolean> = {}
  if (typeof route.query.handoffParams === 'string' && route.query.handoffParams.trim()) {
    try {
      const parsed = JSON.parse(route.query.handoffParams)
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        parameters = sanitizeHandoffParameters(parsed as Record<string, unknown>)
      }
    } catch {
      parameters = {}
    }
  }
  const sourceGraphId = typeof route.query.sourceGraphId === 'string' ? route.query.sourceGraphId.trim() : undefined
  const sourceRevision = typeof route.query.sourceRevision === 'string' ? route.query.sourceRevision.trim() : undefined
  return { actionId, parameters, sourceGraphId, sourceRevision }
})

const loading = ref(false)
const fatalError = ref('')
const staleConflict = ref(false)
const publishedView = shallowRef<SceneView>()
const entityMeta = shallowRef<SceneEntityMeta>()
const relatedEntities = shallowRef<Record<string, SceneEntityMeta>>({})
const canExecuteActions = ref(false)

// Queue State
const searchInput = ref('')
const appliedSearch = ref('')
const activeControls = reactive<Record<string, string>>({})
const pageSize = ref<10 | 20 | 50>(20)
const tokenStack = ref<string[]>([''])
const pageIndex = computed(() => Math.max(0, tokenStack.value.length - 1))
const nextPageToken = ref('')
const hasMore = ref(false)
const queueLoading = ref(false)
const queueError = ref('')
const queueRecords = shallowRef<SceneRecord[]>([])
const queueSample = ref(false)
const queueSourceKind = ref<SceneSourceKind>()

// Detail State
const selectedRecordId = ref('')
const missingRequestedId = ref('')
const detailLoading = ref(false)
const detailError = ref('')
const selectedDetail = shallowRef<SceneRecordDetail>()
const activePerspectiveId = ref('')

// Panel Drawer State
const drawerTarget = shallowRef<{
  title: string
  view: SceneView
  entityMeta?: SceneEntityMeta
  record: SceneRecord
  linked?: Record<string, LinkedSectionData>
  checkResults?: CheckResult[]
}>()

const rowRefs = new Map<string, HTMLElement>()
function setRowRef(id: string, el: HTMLElement | null) {
  if (el) rowRefs.set(id, el)
  else rowRefs.delete(id)
}

const selectedQueueRecord = computed(() => queueRecords.value.find(r => r.id === selectedRecordId.value))

const sourceLabel = computed(() => {
  const kind = selectedDetail.value?.source_kind ?? queueSourceKind.value
  if (kind === 'tenant_instances') return '租户实例'
  if (kind === 'synthetic_seed') return '合成种子实例'
  const src = publishedView.value?.published_source ?? publishedView.value?.source
  if (src === 'instances') return '业务实例'
  if (queueSample.value || src === 'sample') return '合成示例'
  return '已发布快照'
})

const fieldMap = computed(() => new Map((entityMeta.value?.fields ?? []).map(f => [f.path, f])))
function fieldLabel(path: string) {
  return fieldMap.value.get(path)?.label || path
}

const displayQueueColumns = computed(() => {
  const q = publishedView.value?.published_queue ?? publishedView.value?.queue
  const raw = q?.columns?.length
    ? q.columns
    : (publishedView.value?.published_fields ?? publishedView.value?.fields ?? [])
  const nonRedundant = raw.filter(col => {
    if (!queueRecords.value.length) return true
    return !queueRecords.value.every(r => String(r.values[col] ?? '') === r.id)
  })
  return (nonRedundant.length ? nonRedundant : raw).slice(0, 2)
})

const queueControls = computed(() => {
  const q = publishedView.value?.published_queue ?? publishedView.value?.queue
  const paths = q?.controls ?? []
  return paths.map(path => ({ path, label: fieldLabel(path) }))
})

function controlOptions(path: string): string[] {
  const vals = new Set<string>()
  for (const r of queueRecords.value) {
    const v = r.values[path]
    if (v !== null && v !== undefined && v !== '') vals.add(String(v))
  }
  const cur = activeControls[path]
  if (cur) vals.add(cur)
  return Array.from(vals)
}

function compactCellValue(path: string, val: unknown): string {
  if (val === null || val === undefined || val === '') return '—'
  if (typeof val === 'boolean') return val ? '是' : '否'
  const type = fieldMap.value.get(path)?.type
  if (typeof val === 'number' && Number.isSafeInteger(val)) {
    if (type === 'money_fen' || path.endsWith('_fen')) {
      const wan = val / 1000000
      return Math.abs(wan) >= 1
        ? wan.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) + ' 万元'
        : (val / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) + ' 元'
    }
    if (type === 'rate_bps' || path.endsWith('_bps')) {
      return (val / 100).toFixed(2) + '%'
    }
  }
  return String(val)
}

let bootController: AbortController | undefined
let queueController: AbortController | undefined
let detailController: AbortController | undefined
let queueSeq = 0
let detailSeq = 0

function clearCopilot() {
  window.dispatchEvent(new CustomEvent('cognitive:clear-view'))
}

async function loadPublishedDefinition() {
  if (!viewId.value || !baseParam.value || revisionParam.value <= 0) {
    fatalError.value = '独立办案链接缺少有效的模型基线（base）或发布修订号（revision）。'
    staleConflict.value = false
    return false
  }
  bootController?.abort()
  bootController = new AbortController()
  const { signal } = bootController
  loading.value = true
  fatalError.value = ''
  staleConflict.value = false
  try {
    const env = await scenePublishedView(signal, viewId.value, baseParam.value, revisionParam.value)
    if (signal.aborted) return false
    publishedView.value = env.view
    canExecuteActions.value = Boolean(env.can_execute_actions)
    const initialPersp = typeof route.query.perspective === 'string' && route.query.perspective
      ? route.query.perspective
      : effectivePerspectives(env.view, true)[0]?.id || ''
    activePerspectiveId.value = initialPersp
    if (env.entity) entityMeta.value = env.entity
    if (env.entities?.length) {
      const map: Record<string, SceneEntityMeta> = {}
      for (const e of env.entities) map[e.key] = e
      relatedEntities.value = map
      if (!entityMeta.value) entityMeta.value = map[env.view.entity]
    } else if (env.related_entities) {
      relatedEntities.value = env.related_entities
    } else if (!env.entity) {
      // Optional enrichment from read-only catalog if published endpoint didn't embed entities.
      const cat = await sceneCatalog(signal).catch(() => null)
      if (cat && !signal.aborted) {
        const map: Record<string, SceneEntityMeta> = {}
        for (const e of cat.entities) map[e.key] = e
        relatedEntities.value = { ...map, ...relatedEntities.value }
        if (!entityMeta.value) entityMeta.value = map[env.view.entity]
      }
    }
    return true
  } catch (err) {
    if (signal.aborted) return false
    staleConflict.value = err instanceof SceneError && err.status === 409
    fatalError.value = err instanceof Error ? err.message : '未能读取已发布视图。'
    publishedView.value = undefined
    return false
  } finally {
    if (!signal.aborted) loading.value = false
  }
}

async function loadQueuePage(preserveSelection = true) {
  if (!publishedView.value) return
  const seq = ++queueSeq
  queueController?.abort()
  queueController = new AbortController()
  const { signal } = queueController
  queueLoading.value = true
  queueError.value = ''
  try {
    const pageToken = tokenStack.value[tokenStack.value.length - 1] || undefined
    const page = await sceneRecords(signal, baseParam.value, {
      id: publishedView.value.id,
      published_revision: publishedView.value.published_revision || revisionParam.value
    }, {
      setId: route.query.setId === undefined && route.query.setRevision === undefined ? undefined : String(route.query.setId || ''),
      setRevision: Number(route.query.setRevision),
      q: appliedSearch.value || undefined,
      limit: pageSize.value,
      pageToken,
      controls: { ...activeControls }
    })
    if (signal.aborted || seq !== queueSeq) return
    queueRecords.value = page.records
    queueSample.value = page.sample
    queueSourceKind.value = page.source_kind
    nextPageToken.value = page.next_page_token || ''
    hasMore.value = Boolean(page.has_more && page.next_page_token)

    if (requestedRecordParam.value && !preserveSelection) {
      await hydrateRecord(requestedRecordParam.value, true)
    } else if (preserveSelection && selectedRecordId.value) {
      if (page.records.some(r => r.id === selectedRecordId.value)) {
        await hydrateRecord(selectedRecordId.value, false)
      } else {
        await hydrateRecord(selectedRecordId.value, true)
      }
    } else if (!requestedRecordParam.value && page.records[0]) {
      await chooseRecord(page.records[0].id, false)
    } else if (requestedRecordParam.value) {
      await hydrateRecord(requestedRecordParam.value, true)
    }
  } catch (err) {
    if (signal.aborted || seq !== queueSeq) return
    if (err instanceof SceneError && err.status === 409) {
      staleConflict.value = true
      fatalError.value = err.message
    } else {
      queueError.value = err instanceof Error ? err.message : '读取待办队列失败。'
    }
  } finally {
    if (!signal.aborted && seq === queueSeq) queueLoading.value = false
  }
}

async function hydrateRecord(recordId: string, strictRequested = false) {
  if (!publishedView.value || !recordId) return
  const seq = ++detailSeq
  const expectedViewId = publishedView.value.id
  const expectedRev = publishedView.value.published_revision || revisionParam.value
  detailController?.abort()
  detailController = new AbortController()
  const { signal } = detailController
  detailLoading.value = true
  detailError.value = ''
  missingRequestedId.value = ''
  try {
    const fallback = queueRecords.value.find(r => r.id === recordId)
    const detail = await sceneRecordDetail(
      signal,
      baseParam.value,
      expectedViewId,
      expectedRev,
      recordId,
      fallback
    )
    if (signal.aborted || seq !== detailSeq || publishedView.value?.id !== expectedViewId) return
    selectedRecordId.value = detail.record.id
    selectedDetail.value = detail
  } catch (err) {
    if (signal.aborted || seq !== detailSeq) return
    if (err instanceof SceneError && err.status === 404) {
      // UI-03: missing record identifier MUST NOT point to the first record!
      selectedRecordId.value = ''
      selectedDetail.value = undefined
      if (strictRequested) {
        missingRequestedId.value = recordId
      } else {
        detailError.value = `记录 ${recordId} 已不存在或无权访问。`
      }
    } else if (err instanceof SceneError && err.status === 409) {
      staleConflict.value = true
      fatalError.value = err.message
    } else {
      detailError.value = err instanceof Error ? err.message : '读取记录详情失败。'
    }
  } finally {
    if (!signal.aborted && seq === detailSeq) detailLoading.value = false
  }
}

async function chooseRecord(recordId: string, syncUrl = true) {
  if (!recordId) return
  if (recordId !== selectedRecordId.value) {
    clearCopilot()
    selectedDetail.value = undefined
  }
  missingRequestedId.value = ''
  selectedRecordId.value = recordId
  if (syncUrl && route.query.record !== recordId) {
    void router.replace({ query: { ...route.query, record: recordId } })
  }
  await hydrateRecord(recordId, false)
  await nextTick()
  rowRefs.get(recordId)?.focus({ preventScroll: true })
}

function applyQueueFilter() {
  appliedSearch.value = searchInput.value.trim()
  tokenStack.value = ['']
  clearCopilot()
  void loadQueuePage(false)
}

function onControlChange(path: string, val: string) {
  if (val) activeControls[path] = val
  else delete activeControls[path]
  tokenStack.value = ['']
  clearCopilot()
  void loadQueuePage(false)
}

function onPageSizeChange(size: number) {
  if (size === 10 || size === 20 || size === 50) {
    pageSize.value = size
    tokenStack.value = ['']
    void loadQueuePage(true)
  }
}

function nextPage() {
  if (!hasMore.value || !nextPageToken.value) return
  tokenStack.value = [...tokenStack.value, nextPageToken.value]
  void loadQueuePage(true)
}

function prevPage() {
  if (tokenStack.value.length <= 1) return
  tokenStack.value = tokenStack.value.slice(0, -1)
  void loadQueuePage(true)
}

async function reloadAll() {
  clearCopilot()
  drawerTarget.value = undefined
  const ok = await loadPublishedDefinition()
  if (ok) await loadQueuePage(false)
}

function askCopilot() {
  if (!publishedView.value || !selectedRecordId.value) return
  const resolvedPerspective = activePerspectiveId.value || effectivePerspectives(publishedView.value, true)[0]?.id || undefined
  window.dispatchEvent(new CustomEvent('cognitive:ask-view', {
    detail: {
      base: baseParam.value,
      viewId: publishedView.value.id,
      revision: publishedView.value.published_revision || revisionParam.value,
      recordId: selectedRecordId.value,
      perspective: resolvedPerspective,
      question: '列出当前视图视角中需要核对的事项、关联事实和证据。'
    }
  }))
}

function openSelfPanel() {
  if (!publishedView.value || !selectedDetail.value?.record) return
  drawerTarget.value = {
    title: `${selectedDetail.value.record.label || selectedDetail.value.record.id} · ${publishedView.value.published_name || publishedView.value.name}`,
    view: publishedView.value,
    entityMeta: entityMeta.value,
    record: selectedDetail.value.record,
    linked: selectedDetail.value.linked,
    checkResults: selectedDetail.value.check_results
  }
}

function openLinkedDrawer(payload: { link: LinkSectionSpec; record: SceneRecord }) {
  const targetMeta = relatedEntities.value[payload.link.target_entity]
  const syntheticPanelView: SceneView = {
    id: `${publishedView.value?.id || 'panel'}__${payload.link.id}`,
    name: payload.link.label || targetMeta?.label || payload.link.target_entity,
    entity: payload.link.target_entity,
    fields: payload.link.fields,
    revision: 1,
    published_revision: 1,
    published_name: payload.link.label || targetMeta?.label || payload.link.target_entity,
    published_fields: payload.link.fields,
    published_perspectives: [{
      id: 'panel-overview',
      name: '关联摘要',
      fields: payload.link.fields,
      links: []
    }]
  }
  drawerTarget.value = {
    title: `${payload.record.label || payload.record.id}（1 跳关联对象预览）`,
    view: syntheticPanelView,
    entityMeta: targetMeta,
    record: payload.record
  }
}

function closeDrawer() {
  drawerTarget.value = undefined
}

function onActionUpdated() {
  if (selectedRecordId.value) {
    void hydrateRecord(selectedRecordId.value, false)
  }
}

function onEsc(e: KeyboardEvent) {
  if (e.key === 'Escape' && drawerTarget.value) {
    e.stopPropagation()
    closeDrawer()
  }
}

function onViewInvalidated() {
  staleConflict.value = true
  fatalError.value = '当前视图或记录引用已失效，请从场景视图目录重新打开最新版本。'
}

watch([() => route.params.viewId, () => route.query.base, () => route.query.revision, () => route.query.setId, () => route.query.setRevision], () => {
  searchInput.value = ''
  appliedSearch.value = ''
  for (const key of Object.keys(activeControls)) delete activeControls[key]
  tokenStack.value = ['']
  selectedRecordId.value = ''
  selectedDetail.value = undefined
  void reloadAll()
})

watch(() => route.query.perspective, p => {
  if (typeof p === 'string' && p && p !== activePerspectiveId.value) {
    activePerspectiveId.value = p
  }
})

onMounted(() => {
  window.addEventListener('keydown', onEsc)
  window.addEventListener('cognitive:view-invalidated', onViewInvalidated)
  void reloadAll()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onEsc)
  window.removeEventListener('cognitive:view-invalidated', onViewInvalidated)
  bootController?.abort()
  queueController?.abort()
  detailController?.abort()
  clearCopilot()
})
</script>

<style scoped>
.pub-workbench {
  --sv-paper: #fff;
  --sv-ground: #f5f7fa;
  --sv-line: #dfe4eb;
  --sv-stroke: #bbc5d2;
  --sv-ink: #172235;
  --sv-body: #344156;
  --sv-sub: #5b687b;
  --sv-blue: #2156c2;
  --sv-selected: #e6eeff;
  --sv-on: #fff;
  --sv-danger: #b52e37;
  background: var(--sv-ground);
  color: var(--sv-body);
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  font-size: 14px;
  line-height: 1.55;
  container-type: inline-size;
}
:global(html[data-theme='dark'] .pub-workbench) {
  --sv-paper: #171f2c;
  --sv-ground: #101722;
  --sv-line: #303d50;
  --sv-stroke: #52657e;
  --sv-ink: #f0f4fa;
  --sv-body: #d4dde9;
  --sv-sub: #a4b2c7;
  --sv-blue: #92b7ff;
  --sv-selected: #213758;
  --sv-on: #102342;
  --sv-danger: #ff9d9f;
  color-scheme: dark;
}
.pub-workbench * {
  box-sizing: border-box;
  min-width: 0;
}
.pub-topbar {
  min-height: 60px;
  padding: 12px clamp(16px, 2vw, 28px);
  background: var(--sv-paper);
  border-bottom: 1px solid var(--sv-line);
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}
.pub-title-group {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}
.pub-breadcrumb {
  display: flex;
  align-items: center;
  gap: 8px;
}
.pub-breadcrumb a {
  color: var(--sv-sub);
  text-decoration: none;
  font-weight: 500;
}
.pub-breadcrumb a:hover {
  color: var(--sv-blue);
  text-decoration: underline;
}
.pub-breadcrumb h1 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--sv-ink);
}
.pub-status-badge {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 9px;
  border-radius: 999px;
  background: rgba(20, 113, 84, 0.12);
  color: #147154;
}
.pub-meta-tag {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
  border: 1px solid var(--sv-line);
  background: var(--sv-ground);
  color: var(--sv-sub);
}
.pub-meta-tag code {
  font-family: "SFMono-Regular", Consolas, monospace;
}
.pub-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.pub-actions button, .pub-search-row button, .pub-page-controls button,
.pub-search-row input, .pub-control-item select, .pub-page-controls select {
  font: inherit;
  font-size: 13px;
  min-height: 34px;
  padding: 5px 11px;
  border: 1px solid var(--sv-stroke);
  border-radius: 6px;
  background: var(--sv-paper);
  color: var(--sv-body);
}
.pub-actions button, .pub-search-row button, .pub-page-controls button {
  cursor: pointer;
  font-weight: 500;
}
.pub-actions button.ask-btn {
  background: var(--sv-selected);
  color: var(--sv-blue);
  border-color: transparent;
}
.pub-banner {
  margin: 16px clamp(16px, 2vw, 28px) 0;
  padding: 14px 16px;
  border-radius: 8px;
  border: 1px solid var(--sv-line);
  background: var(--sv-paper);
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}
.pub-banner.error {
  border-color: rgba(181, 46, 55, 0.36);
  color: var(--sv-danger);
}
.pub-banner.warn {
  border-color: rgba(148, 84, 6, 0.36);
  color: #945406;
}
.pub-banner p {
  margin: 4px 0 0;
  font-size: 13px;
}
.pub-back-link {
  color: var(--sv-blue);
  font-weight: 600;
  text-decoration: none;
}
.pub-grid {
  flex: 1;
  display: grid;
  grid-template-columns: 310px minmax(0, 1fr);
  min-height: calc(100vh - 61px);
}
.pub-queue {
  background: var(--sv-paper);
  border-right: 1px solid var(--sv-line);
  display: flex;
  flex-direction: column;
}
.pub-queue-filters {
  padding: 14px;
  border-bottom: 1px solid var(--sv-line);
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.pub-search-row {
  display: flex;
  gap: 6px;
}
.pub-search-row input {
  flex: 1;
}
.pub-control-list {
  display: grid;
  gap: 8px;
}
.pub-control-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12.5px;
  color: var(--sv-sub);
}
.pub-control-item select {
  max-width: 170px;
  min-height: 30px;
  padding: 3px 8px;
}
.pub-queue-notice {
  padding: 16px 14px;
  margin: 0;
  font-size: 13px;
  color: var(--sv-sub);
}
.pub-queue-notice.error {
  color: var(--sv-danger);
}
.pub-queue-table-wrap {
  flex: 1;
  overflow: auto;
}
.pub-queue-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 13px;
}
.pub-queue-table th, .pub-queue-table td {
  padding: 9px 10px;
  border-bottom: 1px solid var(--sv-line);
  overflow-wrap: anywhere;
}
.pub-queue-table th:first-child, .pub-queue-table td:first-child {
  white-space: nowrap;
}
.pub-queue-table th {
  font-size: 11.5px;
  font-weight: 500;
  color: var(--sv-sub);
  background: var(--sv-ground);
}
.pub-queue-row {
  cursor: pointer;
}
.pub-queue-row:hover {
  background: var(--sv-ground);
}
.pub-queue-row.selected {
  background: var(--sv-selected);
}
.pub-queue-row strong {
  display: block;
  color: var(--sv-ink);
  font-weight: 600;
}
.pub-queue-row.selected strong {
  color: var(--sv-blue);
}
.pub-queue-row code {
  display: block;
  font-size: 11.5px;
  color: var(--sv-sub);
  font-family: "SFMono-Regular", Consolas, monospace;
}
.pub-queue-row td.num {
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.pub-queue-foot {
  padding: 10px 12px;
  border-top: 1px solid var(--sv-line);
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12px;
  color: var(--sv-sub);
}
.pub-page-info small {
  display: block;
  color: #945406;
}
.pub-page-controls {
  display: flex;
  align-items: center;
  gap: 5px;
}
.pub-page-controls select, .pub-page-controls button {
  min-height: 30px;
  padding: 3px 8px;
  font-size: 12px;
}
.pub-detail {
  padding: 20px clamp(16px, 2vw, 28px) 36px;
  min-width: 0;
}
.pub-empty-detail {
  padding: 40px 24px;
  border: 1px solid var(--sv-line);
  border-radius: 8px;
  background: var(--sv-paper);
}
.pub-empty-detail h2 {
  margin: 0 0 8px;
  font-size: 18px;
  color: var(--sv-ink);
}
.pub-empty-detail p {
  margin: 0;
  color: var(--sv-sub);
}
.pub-drawer-shade {
  --sv-paper: #ffffff;
  --sv-ground: #f5f7fa;
  --sv-line: #dfe4eb;
  --sv-stroke: #bbc5d2;
  --sv-ink: #172235;
  --sv-body: #344156;
  --sv-sub: #5b687b;
  --sv-blue: #2156c2;
  --sv-selected: #e6eeff;
  --sv-on: #ffffff;
  position: fixed;
  inset: 0;
  z-index: 1400;
  background: rgba(15, 23, 42, 0.36);
  display: flex;
  justify-content: flex-end;
  color: var(--sv-body);
  font: 400 14px/1.45 -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif;
}
:global(html[data-theme='dark']) .pub-drawer-shade {
  --sv-paper: #171f2c;
  --sv-ground: #111823;
  --sv-line: #2d3a4d;
  --sv-stroke: #46576f;
  --sv-ink: #f0f4fa;
  --sv-body: #d4dde9;
  --sv-sub: #9fb0c7;
  --sv-blue: #92b7ff;
  --sv-selected: #213758;
  --sv-on: #0d1626;
}
.pub-drawer {
  width: min(460px, 100vw);
  height: 100dvh;
  background: var(--sv-ground);
  border-left: 1px solid var(--sv-line);
  display: flex;
  flex-direction: column;
}
.pub-drawer-head {
  padding: 14px 18px;
  background: var(--sv-paper);
  border-bottom: 1px solid var(--sv-line);
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}
.pub-drawer-head small {
  font-size: 11.5px;
  color: var(--sv-blue);
  font-weight: 600;
}
.pub-drawer-head h2 {
  margin: 3px 0 0;
  font-size: 16px;
  color: var(--sv-ink);
}
.pub-drawer-head button {
  min-width: 32px;
  min-height: 32px;
  border: 1px solid var(--sv-line);
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  font-size: 18px;
}
.pub-drawer-body {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
}
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(100%);
}
@container (max-width: 860px) {
  .pub-grid {
    grid-template-columns: 1fr;
  }
  .pub-queue {
    border-right: none;
    border-bottom: 1px solid var(--sv-line);
    max-height: 340px;
  }
}
@media (pointer: coarse) {
  .pub-actions button, .pub-search-row button, .pub-search-row input,
  .pub-control-item select, .pub-page-controls select, .pub-page-controls button {
    min-height: 44px;
  }
}
</style>
