<template>
  <section class="definition-library-page" aria-label="本体总览">
    <header class="bar">
      <div class="title-group">
        <h1>本体总览</h1>
        <template v-if="draft">
          <span class="sub">{{ draft.domain }} {{ draft.version }} · 基线 <code>{{ draft.base.slice(0, 8) }}</code></span>
          <span class="pill" :class="{ dirty: draft.dirty }">
            {{ draft.can_write ? (draft.dirty ? `草稿修订 ${draft.revision}` : '与生效模型一致') : '只读' }}
          </span>
        </template>
      </div>
      <nav class="tool-links" aria-label="本体定义与工具">
        <router-link v-for="item in tools" :key="item.label"
          :to="{ name: item.name, query: item.page ? { ...context, page: item.page } : context }">{{ item.label }}</router-link>
        <button v-if="draft?.can_write && draft.dirty" type="button" class="publish-link" @click="publishingDraft = true">预检并发布</button>
        <button type="button" class="refresh-btn" :disabled="loading" @click="load">刷新</button>
      </nav>
    </header>

    <label class="search">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.85" stroke-linecap="round" aria-hidden="true">
        <circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" />
      </svg>
      <input
        v-model="query"
        type="search"
        aria-label="搜索本体资源"
        placeholder="跨资源搜索对象类型、属性、关系或结构体（名称 / API 标识）"
      />
      <button v-if="query" type="button" class="clear-btn" @click="query = ''">清除</button>
    </label>

    <div v-if="draft" class="metrics-bar">
      <button type="button" class="metric-chip" @click="goDesign('entity')">
        <OntologyBadge resource="cube" :size="18" />
        <span>对象类型</span><b>{{ draft.entities.length }}</b>
      </button>
      <button type="button" class="metric-chip" @click="router.push({ name: 'CognitiveOntologyProperties', query: context })">
        <OntologyBadge resource="property" :size="18" />
        <span>属性定义</span><b>{{ totalProperties }}</b>
      </button>
      <button type="button" class="metric-chip" @click="goDesign('relation')">
        <OntologyBadge resource="relation" :size="18" />
        <span>关系类型</span><b>{{ draft.relations.length }}</b>
      </button>
      <button type="button" class="metric-chip" @click="goDesign('struct')">
        <OntologyBadge resource="struct" :size="18" />
        <span>结构体</span><b>{{ draft.structs.length }}</b>
      </button>
      <button type="button" class="metric-chip" @click="router.push({ name: 'CognitiveBusinessMap', query: { ...context, page: 'actions' } })">
        <OntologyBadge resource="action" :size="18" />
        <span>行动类型</span><b>{{ draft.actions.length }}</b>
      </button>
      <button type="button" class="metric-chip" @click="router.push({ name: 'CognitiveJourneyDefinitions', query: context })">
        <OntologyBadge resource="journey" :size="18" />
        <span>业务旅程</span><b>{{ draft.journeys.length }}</b>
      </button>
      <button v-if="pendingRelationChecks" type="button" class="metric-chip warn" @click="goDesign('relation')">
        <span>待核查关系来源</span><b>{{ pendingRelationChecks }}</b>
      </button>
      <div class="view-modes" role="group" aria-label="总览视图切换">
        <button v-for="m in viewModes" :key="m.key" type="button" :class="{ active: mode === m.key }" @click="mode = m.key">
          {{ m.label }}
        </button>
      </div>
    </div>

    <section v-if="trimmedQuery && draft" class="panel search-results" aria-label="跨资源检索结果">
      <header class="panel-head">
        <strong>检索结果</strong>
        <span class="sub">匹配 {{ searchHits.length }} 项本体定义</span>
      </header>
      <div v-if="searchHits.length" class="hit-list">
        <button v-for="hit in searchHits" :key="hit.id" type="button" class="hit-row" @click="openHit(hit)">
          <OntologyBadge :kind="hit.badgeKind" :resource="hit.resource" :size="26" />
          <span class="hit-main">
            <b>{{ hit.label }}</b>
            <small>{{ hit.kindLabel }} · <code>{{ hit.code }}</code>{{ hit.meta ? ' · ' + hit.meta : '' }}</small>
          </span>
          <span class="hit-go">查看定义 →</span>
        </button>
      </div>
      <div v-else class="empty-box">没有匹配「{{ trimmedQuery }}」的对象、属性、关系或结构体。</div>
    </section>

    <section v-if="draft && mode !== 'graph' && !trimmedQuery" class="cards-section" aria-label="对象类型概览">
      <header class="section-bar">
        <strong>核心对象类型</strong>
        <span class="sub">{{ draft.entities.length }} 个类型 · 与对象浏览共享色彩标识</span>
        <button v-if="draft.can_write" type="button" class="new-btn" @click="createEntity">＋ 新建对象</button>
      </header>
      <div v-if="orderedEntities.length" class="entity-grid">
        <article v-for="entity in orderedEntities" :key="entity.key" class="entity-card">
          <div class="card-top" @click="openEntity(entity.key)">
            <OntologyBadge :kind="entity.key" :size="36" />
            <div class="card-identity">
              <div class="card-name">
                <b>{{ entity.label }}</b>
                <span v-if="entity.changed" class="pill dirty">已修改</span>
              </div>
              <small>
                <span class="type-tag" :style="{ '--hue': objectTone(entity.key) }">{{ entity.key }}</span>
                <span v-if="entity.primary_keys.length"> · 主键 {{ entity.primary_keys.join(' + ') }}</span>
              </small>
            </div>
          </div>
          <p class="card-desc">{{ entity.description || '已纳入当前本体草稿的核心业务对象类型。' }}</p>
          <div class="card-foot">
            <span class="sub">{{ entity.properties.length }} 属性 · {{ relationCount(entity.key) }} 关系{{ entity.usages?.length ? ` · ${entity.usages.length} 引用` : '' }}</span>
            <div class="card-actions">
              <button type="button" @click="openEntity(entity.key)">定义详情</button>
              <button type="button" @click="browseInstances(entity.key)">浏览实例 ↗</button>
            </div>
          </div>
        </article>
      </div>
      <div v-else class="panel empty-box">
        当前草稿暂无对象类型。
        <button v-if="draft.can_write" type="button" class="link-btn" @click="createEntity">立即新建对象 →</button>
      </div>
    </section>

    <section v-show="mode !== 'cards'" class="panel graph-wrap" aria-label="本体类型图谱">
      <header class="panel-head">
        <strong>类型关系图谱</strong>
        <span class="sub">生效模型 Schema 快照 · 点击节点或连线进入定义</span>
      </header>
      <SchemaGraphPanel :key="graphKey" />
    </section>
    <OntologyPublishModal v-if="publishingDraft && draft" :draft="draft" @close="publishingDraft = false" @published="onPublished" />
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { getOntologyDraft, type OntologyDraft, type PublishOntologyResponse } from '../api/ontologyDesign.api'
import OntologyBadge from '../components/OntologyBadge.vue'
import OntologyPublishModal from '../components/OntologyPublishModal.vue'
import SchemaGraphPanel from '../components/SchemaGraphPanel.vue'
import { knownObjectKinds, objectTone, type OntologyResourceKind } from '../composables/objectTone'
import { definitionCountsKey } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const context = computed(() => workspaceQuery(route.query))
const counts = inject(definitionCountsKey)
const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const publishingDraft = ref(false)
const graphKey = ref(0)
const query = ref('')
const mode = ref<'both' | 'cards' | 'graph'>('both')

const viewModes = [
  { key: 'both', label: '卡片 + 图谱' },
  { key: 'cards', label: '对象卡片' },
  { key: 'graph', label: '仅看图谱' },
] as const

const tools = [
  { label: '已发布对象', name: 'CognitiveBusinessMap', page: 'entities' },
  { label: '已发布关系', name: 'CognitiveBusinessMap', page: 'relations' },
  { label: '管理分组', name: 'CognitiveGroups' },
]

const rank = (kind = '') => Object.keys(knownObjectKinds).indexOf(kind) + 1 || 99
const orderedEntities = computed(() =>
  [...(draft.value?.entities ?? [])].sort((a, b) => rank(a.key) - rank(b.key)),
)

const totalProperties = computed(() =>
  (draft.value?.entities ?? []).reduce((sum, e) => sum + e.properties.length, 0),
)

const relationMap = computed(() => {
  const map = new Map<string, number>()
  for (const r of draft.value?.relations ?? []) {
    const endpoints = new Set([r.source, r.target, ...(r.source_types ?? []), ...(r.target_types ?? [])].filter(Boolean))
    for (const k of endpoints) map.set(k, (map.get(k) || 0) + 1)
  }
  return map
})

function relationCount(key: string) {
  return relationMap.value.get(key) || 0
}

const pendingRelationChecks = computed(() =>
  (draft.value?.relations ?? []).filter(r => r.source_check && ['blocked', 'warning'].includes(r.source_check.status)).length,
)

interface SearchHit {
  id: string
  label: string
  code: string
  kindLabel: string
  meta: string
  badgeKind: string
  resource: OntologyResourceKind
  targetRoute?: string
  targetQuery: Record<string, string>
}

const trimmedQuery = computed(() => query.value.trim())

const searchHits = computed<SearchHit[]>(() => {
  const q = trimmedQuery.value.toLowerCase()
  if (!q || !draft.value) return []
  const base = draft.value.base
  const hits: SearchHit[] = []
  for (const e of draft.value.entities) {
    if ([e.label, e.key, e.description].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `entity:${e.key}`,
        label: e.label,
        code: e.key,
        kindLabel: '对象类型',
        meta: `${e.properties.length} 属性`,
        badgeKind: e.key,
        resource: 'object',
        targetQuery: { category: 'entity', copilotEntity: e.key, modelBase: base },
      })
    }
    for (const p of e.properties) {
      if ([p.label, p.key, `${e.key}.${p.key}`, p.struct_ref].some(v => v?.toLowerCase().includes(q))) {
        hits.push({
          id: `prop:${e.key}.${p.key}`,
          label: `${p.label}（${e.label}）`,
          code: `${e.key}.${p.key}`,
          kindLabel: '对象属性',
          meta: p.struct_ref || p.type,
          badgeKind: e.key,
          resource: 'object',
          targetQuery: { category: 'entity', copilotEntity: e.key, focusProperty: p.key, modelBase: base },
        })
      }
    }
  }
  for (const r of draft.value.relations) {
    if ([r.label, r.key, r.source, r.target, r.forward_label, r.reverse_label].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `rel:${r.key}:${r.source}:${r.target}`,
        label: r.label,
        code: r.key,
        kindLabel: '关系类型',
        meta: `${r.source} → ${r.target}`,
        badgeKind: r.key,
        resource: 'relation',
        targetQuery: { category: 'relation', copilotRelation: r.key, modelBase: base },
      })
    }
  }
  for (const s of draft.value.structs) {
    if ([s.label, s.key, s.description].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `struct:${s.key}`,
        label: s.label,
        code: s.key,
        kindLabel: s.builtin ? '内置结构体' : '结构体',
        meta: `${s.fields.length} 字段`,
        badgeKind: s.key,
        resource: 'struct',
        targetQuery: { category: 'struct', struct: s.key, modelBase: base },
      })
    }
  }
  for (const iface of draft.value.interfaces) {
    if ([iface.label, iface.key, iface.description].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `iface:${iface.key}`,
        label: iface.label,
        code: iface.key,
        kindLabel: '接口类型',
        meta: `${iface.shared_properties.length} 共享属性`,
        badgeKind: iface.key,
        resource: 'interface',
        targetRoute: 'CognitiveOntologyInterfaces',
        targetQuery: { interface: iface.key },
      })
    }
  }
  for (const act of draft.value.actions) {
    if ([act.label, act.key, act.description, act.target_entity].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `action:${act.key}`,
        label: act.label,
        code: act.key,
        kindLabel: '行动类型',
        meta: `目标 ${act.target_entity}`,
        badgeKind: act.key,
        resource: 'action',
        targetRoute: 'CognitiveBusinessMap',
        targetQuery: { page: 'actions', action: act.key },
      })
    }
  }
  for (const j of draft.value.journeys) {
    if ([j.label, j.key, j.objective, j.tracked_object_type].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `journey:${j.key}`,
        label: j.label,
        code: j.key,
        kindLabel: '业务旅程',
        meta: `跟踪 ${j.tracked_object_type} · ${j.stages.length} 阶段`,
        badgeKind: j.key,
        resource: 'journey',
        targetRoute: 'CognitiveJourneyDefinitions',
        targetQuery: { journey: j.key },
      })
    }
  }
  return hits.slice(0, 24)
})

function goDesign(category: 'entity' | 'relation' | 'struct') {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...context.value, category, ...(draft.value ? { modelBase: draft.value.base } : {}) },
  })
}

function openEntity(key: string) {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...context.value, category: 'entity', copilotEntity: key, ...(draft.value ? { modelBase: draft.value.base } : {}) },
  })
}

function createEntity() {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...context.value, category: 'entity', add: 'entity', ...(draft.value ? { modelBase: draft.value.base } : {}) },
  })
}

function browseInstances(key: string) {
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, type: key },
  })
}

function openHit(hit: SearchHit) {
  void router.push({
    name: hit.targetRoute || 'CognitiveOntologyDesign',
    query: { ...context.value, ...hit.targetQuery },
  })
}

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  draft.value = next
  if (counts) counts.value = { entity: next.entities.length, relation: next.relations.length, struct: next.structs.length }
  graphKey.value++
  message.success(`生效本体已更新至 ${next.version} · 基线 ${next.base.slice(0, 8)}`)
}

let ticket = 0
async function load() {
  const id = ++ticket
  loading.value = true
  try {
    const doc = await getOntologyDraft()
    if (id !== ticket) return
    draft.value = doc
    if (counts) counts.value = { entity: doc.entities.length, relation: doc.relations.length, struct: doc.structs.length }
  } catch {
    if (id === ticket) draft.value = undefined
  } finally {
    if (id === ticket) loading.value = false
  }
}

watch(() => JSON.stringify(context.value), () => {
  if (route.name === 'CognitiveOntologyDefinitionLibrary') void load()
})
onMounted(load)
onBeforeUnmount(() => { ticket++ })
</script>

<style scoped>
.definition-library-page {
  --soft: #f3f5f8;
  --surface: #ffffff;
  --ink-main: #18263b;
  --ink-sub: #54667a;
  --border: #dee4eb;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(12px, 1.8vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .definition-library-page {
  --soft: #111827;
  --surface: #1b2433;
  --ink-main: #e6edf6;
  --ink-sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
}
* { box-sizing: border-box; }
h1, p { margin: 0; }
code {
  font: 11.5px/1.4 ui-monospace, SFMono-Regular, Consolas, monospace;
  color: var(--ink-sub);
}
.bar, .title-group, .tool-links, .metrics-bar, .section-bar, .panel-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.bar {
  justify-content: space-between;
  margin-bottom: 11px;
}
h1 {
  font-size: 17px;
  font-weight: 680;
}
.sub {
  color: var(--ink-sub);
  font-size: 12px;
}
.pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 5px;
  font-size: 11.5px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
}
.pill.dirty {
  color: var(--accent);
  background: var(--wash);
  border-color: transparent;
  font-weight: 600;
}
.tool-links {
  gap: 6px 14px;
}
.tool-links a, .refresh-btn, .link-btn {
  color: var(--accent);
  font-size: 12.5px;
  text-decoration: none;
  background: none;
  border: 0;
  padding: 4px 2px;
  cursor: pointer;
  font-family: inherit;
}
.tool-links a:hover, .refresh-btn:hover, .link-btn:hover {
  text-decoration: underline;
}
.publish-link {
  border: 1px solid var(--accent);
  background: var(--accent);
  color: #fff;
  border-radius: 5px;
  padding: 4px 10px;
  font: 600 12px/1.3 inherit;
  cursor: pointer;
}
.publish-link:hover {
  filter: brightness(0.94);
}
.search {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 40px;
  padding: 0 11px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--ink-sub);
}
.search:focus-within {
  border-color: var(--accent);
}
.search svg {
  width: 16px;
  height: 16px;
  flex: none;
}
.search input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink-main);
  font: inherit;
}
.search input::placeholder {
  color: var(--ink-sub);
}
.clear-btn {
  border: 0;
  background: none;
  color: var(--accent);
  font: 12px/1 inherit;
  cursor: pointer;
  padding: 4px 6px;
}
.metrics-bar {
  margin-top: 10px;
  gap: 6px;
}
.metric-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--ink-main);
  font: 12px/1.3 inherit;
  cursor: pointer;
}
.metric-chip:hover {
  border-color: var(--accent);
  background: var(--wash);
}
.metric-chip b {
  font-weight: 680;
  color: var(--accent);
}
.metric-chip.warn {
  border-color: color-mix(in srgb, #d97706 45%, var(--border));
  color: #b45309;
}
html[data-theme='dark'] .metric-chip.warn {
  color: #fbbf24;
}
.metric-chip.warn b {
  color: inherit;
}
.view-modes {
  margin-left: auto;
  display: inline-flex;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 6px;
  overflow: hidden;
}
.view-modes button {
  border: 0;
  background: transparent;
  color: var(--ink-sub);
  font: 12px/1.2 inherit;
  padding: 6px 10px;
  cursor: pointer;
}
.view-modes button.active {
  background: var(--wash);
  color: var(--accent);
  font-weight: 600;
}
.cards-section, .panel {
  margin-top: 12px;
}
.section-bar {
  margin-bottom: 9px;
}
.new-btn {
  margin-left: auto;
  border: 1px solid var(--accent);
  background: var(--accent);
  color: #fff;
  border-radius: 6px;
  padding: 5px 11px;
  font: 600 12px/1.3 inherit;
  cursor: pointer;
}
.new-btn:hover {
  filter: brightness(0.95);
}
.entity-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(262px, 1fr));
  gap: 10px;
}
.entity-card {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 13px 14px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  transition: border-color 0.14s ease;
}
.entity-card:hover {
  border-color: var(--accent);
}
.card-top {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  min-width: 0;
}
.card-identity {
  min-width: 0;
  flex: 1;
}
.card-name {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.card-name b {
  font-size: 14px;
  font-weight: 650;
}
.card-identity small {
  display: block;
  margin-top: 2px;
  color: var(--ink-sub);
  font-size: 11.5px;
  overflow-wrap: anywhere;
}
.type-tag {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 4px;
  background: color-mix(in srgb, var(--hue) 13%, var(--surface));
  color: var(--ink-main);
  font: 550 11px/1.4 ui-monospace, SFMono-Regular, Consolas, monospace;
}
.card-desc {
  color: var(--ink-sub);
  font-size: 12px;
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  min-height: 36px;
}
.card-foot {
  margin-top: auto;
  padding-top: 8px;
  border-top: 1px solid var(--border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.card-actions {
  display: flex;
  gap: 8px;
}
.card-actions button {
  border: 0;
  background: none;
  color: var(--accent);
  font: 550 12px/1.3 inherit;
  padding: 2px 4px;
  border-radius: 4px;
  cursor: pointer;
}
.card-actions button:hover {
  background: var(--wash);
}
.panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
}
.panel-head {
  padding: 10px 14px;
  border-bottom: 1px solid var(--border);
}
.hit-list {
  max-height: 340px;
  overflow: auto;
}
.hit-row {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border: 0;
  border-bottom: 1px solid var(--border);
  background: transparent;
  color: inherit;
  text-align: left;
  font: inherit;
  cursor: pointer;
}
.hit-row:last-child {
  border-bottom: 0;
}
.hit-row:hover {
  background: var(--wash);
}
.hit-main {
  min-width: 0;
  flex: 1;
}
.hit-main b, .hit-main small {
  display: block;
  overflow-wrap: anywhere;
}
.hit-main small {
  color: var(--ink-sub);
  font-size: 11.5px;
}
.hit-go {
  color: var(--accent);
  font-size: 12px;
  flex: none;
}
.empty-box {
  padding: 26px 16px;
  text-align: center;
  color: var(--ink-sub);
  font-size: 12.5px;
}
:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
@media (max-width: 680px) {
  .view-modes {
    margin-left: 0;
  }
  .entity-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
