<template>
  <section class="journey-catalog-page" aria-label="业务旅程">
    <header class="bar">
      <div class="title-group">
        <h1>业务旅程</h1>
        <span class="sub">Journeys · {{ filteredRows.length }} 项生命周期定义</span>
      </div>
      <div class="bar-tools">
        <router-link class="link-btn" :to="{ name: 'CognitiveOntologyDefinitionLibrary', query: context }">本体总览</router-link>
        <button class="btn" type="button" :disabled="loading" @click="load">{{ loading ? '读取中…' : '刷新' }}</button>
      </div>
    </header>
    <p class="intro">围绕长期业务对象推进的生命周期契约。业务旅程串联目标对象、状态事件、规则闸门（Logic）、授权行动（Action）与证据要求。</p>

    <label class="search">
      <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
      <input v-model="search" type="search" placeholder="搜索业务旅程名称、跟踪对象或所属项目…" aria-label="搜索 Journey" />
      <button v-if="search || activeTab !== 'all'" type="button" class="link-btn" @click="search = ''; activeTab = 'all'">清除筛选</button>
    </label>

    <div class="filters" role="group" aria-label="旅程状态筛选">
      <button v-for="tab in tabs" :key="tab.key" type="button" :class="{ active: activeTab === tab.key }" @click="activeTab = tab.key">
        {{ tab.label }} <span class="count">{{ tab.key === 'all' ? rows.length : tab.key === 'published' ? publishedCount : draftCount }}</span>
      </button>
      <span class="meta-summary">已发布 {{ publishedCount }} · 待确认 {{ draftCount }} · 关联项目 {{ projectCount }}</span>
    </div>

    <div v-if="error" class="notice-banner" role="status">{{ error }}</div>

    <div class="catalog">
      <div v-if="loading" class="empty-box" role="status">正在汇总项目草稿与已发布版本中的业务旅程定义…</div>
      <div v-else-if="!filteredRows.length" class="empty-box" role="status">
        <OntologyBadge resource="journey" :size="32" />
        <strong>{{ rows.length ? '没有匹配的业务旅程定义' : '当前范围暂无业务旅程定义' }}</strong>
        <span>{{ rows.length ? '请尝试更换关键词或切换状态筛选。' : '在项目空间创建或发布围绕核心对象的生命周期定义后，将在此集中展示。' }}</span>
      </div>
      <template v-else>
        <div class="columns" aria-hidden="true">
          <span>旅程名称与业务目标</span>
          <span>跟踪对象</span>
          <span>来源项目 / 版本</span>
          <span>状态</span>
        </div>
        <article v-for="row in journeyPage.items" :key="row.key" class="j-row">
          <div class="j-main">
            <OntologyBadge :kind="row.title" resource="journey" :size="28" />
            <div class="j-copy">
              <strong>{{ row.title }}</strong>
              <p>{{ row.reason || '围绕核心业务对象推进长期业务目标。' }}</p>
            </div>
          </div>
          <div class="j-target">
            <template v-if="row.trackedObject && row.trackedObject !== '待补充'">
              <router-link class="obj-chip" :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: row.trackedObject } }">
                <OntologyBadge :kind="row.trackedObject" :size="18" />
                <span>{{ row.trackedObject }}</span>
              </router-link>
            </template>
            <span v-else class="sub">未声明跟踪对象</span>
          </div>
          <div class="j-meta">
            <span>{{ row.projectName }}</span>
            <code>{{ row.revision || 'draft' }} · {{ row.source || '项目目标' }}</code>
          </div>
          <div>
            <span :class="['pill', row.published ? 'pub' : 'draft']">{{ row.published ? '已发布' : '待确认' }}</span>
          </div>
        </article>
        <ListPagination v-bind="journeyPage.controls" label="业务旅程分页" />
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { getFactoryWorkspaceCognition, getFactoryWorkspaceDraft, listFactoryWorkspaceReleases, listFactoryWorkspaces, type FactoryReleaseRecord, type FactoryWorkspaceRecord } from '../api/factoryWorkspace.api'
import { ServiceStateEnum } from '../types'

type JourneyTab = 'all' | 'published' | 'draft'
interface JourneyRow {
  key: string
  title: string
  reason: string
  source: string
  trackedObject: string
  projectName: string
  workspaceId: string
  revision: string
  published: boolean
}

const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const rows = ref<JourneyRow[]>([])
const projects = ref<FactoryWorkspaceRecord[]>([])
const search = ref('')
const activeTab = ref<JourneyTab>('all')
const loading = ref(false)
const error = ref('')
const tabs: Array<{ key: JourneyTab; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'published', label: '已发布' },
  { key: 'draft', label: '待确认' }
]

const publishedCount = computed(() => rows.value.filter(row => row.published).length)
const draftCount = computed(() => rows.value.filter(row => !row.published).length)
const projectCount = computed(() => new Set(rows.value.map(row => row.workspaceId)).size)
const filteredRows = computed(() => {
  const keyword = search.value.trim().toLowerCase()
  return rows.value.filter(row => {
    if (activeTab.value === 'published' && !row.published) return false
    if (activeTab.value === 'draft' && row.published) return false
    if (!keyword) return true
    return [row.title, row.reason, row.source, row.trackedObject, row.projectName].some(value => value.toLowerCase().includes(keyword))
  })
})

const journeyPage = useLocalList(() => filteredRows.value, () => [search.value, activeTab.value])

function parseCandidates(raw: string | undefined): Array<Record<string, unknown>> {
  if (!raw) return []
  try {
    const parsed = JSON.parse(raw) as { candidates?: Array<Record<string, unknown>>; changes?: Array<Record<string, unknown>> }
    return Array.isArray(parsed.candidates) ? parsed.candidates : Array.isArray(parsed.changes) ? parsed.changes : []
  } catch {
    return []
  }
}

function isJourney(candidate: Record<string, unknown>): boolean {
  return String(candidate.kind || candidate.primitive_kind || '').toLowerCase() === 'journey'
}

function rowFromCandidate(candidate: Record<string, unknown>, project: FactoryWorkspaceRecord, revision: string, published: boolean): JourneyRow | null {
  if (!isJourney(candidate)) return null
  const payload = (candidate.payload && typeof candidate.payload === 'object' ? candidate.payload : {}) as Record<string, unknown>
  const title = String(candidate.title || candidate.name || payload.name || candidate.id || '未命名 Journey')
  return {
    key: `${project.id}:${String(candidate.id || title)}:${revision || 'draft'}:${published ? 'published' : 'draft'}`,
    title,
    reason: String(candidate.reason || candidate.description || payload.goal || '围绕业务对象推进长期目标'),
    source: String(candidate.source || payload.source_ref || '项目目标'),
    trackedObject: String(payload.tracked_object_type || payload.tracked_object_ref || payload.object_type || '待补充'),
    projectName: project.name,
    workspaceId: project.id,
    revision: revision || 'draft',
    published
  }
}

async function loadProjectRows(project: FactoryWorkspaceRecord): Promise<JourneyRow[]> {
  const result = await getFactoryWorkspaceDraft(project.id)
  const draftRaw = result.state === ServiceStateEnum.Ready ? result.data?.cognitions?.find(item => item.key === 'primitive_draft')?.value : undefined
  const draftRevision = draftRaw ? (() => { try { return String((JSON.parse(draftRaw) as { revision?: string }).revision || 'draft') } catch { return 'draft' } })() : 'draft'
  const draftRows = parseCandidates(draftRaw).map(candidate => rowFromCandidate(candidate, project, draftRevision, false)).filter((row): row is JourneyRow => !!row)
  const releaseResult = await listFactoryWorkspaceReleases(project.id)
  if (releaseResult.state !== ServiceStateEnum.Ready || !releaseResult.data) return draftRows
  const releaseRows: JourneyRow[] = []
  for (const release of releaseResult.data as FactoryReleaseRecord[]) {
    const manifest = await getFactoryWorkspaceCognition(project.id, release.release_id)
    if (manifest.state !== ServiceStateEnum.Ready) continue
    const raw = manifest.data?.cognitions?.find(item => item.key === 'release_manifest')?.value
    let candidates: Array<Record<string, unknown>> = []
    if (raw) {
      try { candidates = (JSON.parse(raw) as { candidates?: Array<Record<string, unknown>> }).candidates || [] } catch { candidates = [] }
    }
    releaseRows.push(...candidates.map(candidate => rowFromCandidate(candidate, project, release.revision, true)).filter((row): row is JourneyRow => !!row))
  }
  return [...draftRows, ...releaseRows]
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  const result = await listFactoryWorkspaces()
  if (result.state === ServiceStateEnum.Empty) {
    rows.value = []
    projects.value = []
    loading.value = false
    return
  }
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    rows.value = []
    projects.value = []
    error.value = result.message || ''
    loading.value = false
    return
  }
  projects.value = result.data
  const grouped = await Promise.all(result.data.map(loadProjectRows))
  rows.value = grouped.flat()
  loading.value = false
}

onMounted(load)
</script>

<style scoped>
.journey-catalog-page {
  --soft: #f3f5f8;
  --surface: #ffffff;
  --surface-2: #f7f9fc;
  --ink-main: #18263b;
  --ink-sub: #54667a;
  --border: #dee4eb;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(12px, 1.8vw, 24px);
  color: var(--ink-main);
  background: var(--soft);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .journey-catalog-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151e2c;
  --ink-main: #e6edf6;
  --ink-sub: #a3b2c7;
  --border: #313e52;
  --accent: #8cb4ff;
}
* { box-sizing: border-box; }
h1, p { margin: 0; }
h1 { font-size: 18px; font-weight: 680; }
.bar, .title-group, .bar-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.sub, .intro, .meta-summary { color: var(--ink-sub); font-size: 12px; }
.intro { margin: 6px 0 11px; }
.btn {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  border-radius: 6px;
  padding: 6px 12px;
  font: 550 12.5px/1.4 inherit;
  cursor: pointer;
}
.btn:hover:enabled { border-color: var(--accent); color: var(--accent); }
.link-btn {
  border: 0;
  background: none;
  color: var(--accent);
  font: 12.5px/1.4 inherit;
  text-decoration: none;
  cursor: pointer;
  padding: 4px 6px;
}
.link-btn:hover { text-decoration: underline; }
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
.search:focus-within { border-color: var(--accent); }
.search svg { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 1.85; flex: none; }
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
.search input::placeholder { color: var(--ink-sub); }
.filters {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 10px;
}
.filters button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 9px;
  border: 1px solid transparent;
  border-radius: 5px;
  background: transparent;
  color: var(--ink-main);
  font: 12px/1.3 inherit;
  cursor: pointer;
}
.filters button.active {
  background: var(--wash);
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 22%, transparent);
  font-weight: 650;
}
.count { font-size: 11px; color: var(--ink-sub); }
.filters button.active .count { color: inherit; }
.meta-summary { margin-left: auto; }
.notice-banner {
  margin-top: 10px;
  padding: 9px 13px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
  font-size: 12px;
}
.catalog {
  margin-top: 10px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
}
.columns, .j-row {
  display: grid;
  grid-template-columns: minmax(0, 1.8fr) minmax(0, 1fr) minmax(0, 1fr) 80px;
  gap: 14px;
  align-items: center;
  padding: 11px 16px;
}
.columns { background: var(--surface-2); color: var(--ink-sub); font-size: 11.5px; font-weight: 600; padding-block: 8px; }
.j-row { border-top: 1px solid var(--border); }
.j-row:hover { background: var(--wash); }
.j-main { display: flex; align-items: flex-start; gap: 10px; min-width: 0; }
.j-copy { min-width: 0; }
.j-copy strong { font-size: 13.5px; font-weight: 650; }
.j-copy p { font-size: 12px; color: var(--ink-sub); margin-top: 2px; }
.obj-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font-size: 12px;
  text-decoration: none;
}
.obj-chip:hover { border-color: var(--accent); color: var(--accent); }
.j-meta span { display: block; font-size: 12.5px; }
code { display: block; font: 11.5px/1.5 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--ink-sub); }
.pill {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 5px;
  font-size: 11.5px;
  font-weight: 600;
}
.pill.pub { background: color-mix(in srgb, #16a34a 14%, var(--surface)); color: #15803d; }
html[data-theme='dark'] .pill.pub { color: #4ade80; }
.pill.draft { background: var(--wash); color: var(--accent); }
.empty-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 40px 16px;
  text-align: center;
  color: var(--ink-sub);
}
.empty-box strong { color: var(--ink-main); font-size: 14px; }
.empty-box span { max-width: 420px; font-size: 12px; }
:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
@container (max-width: 680px) {
  .columns { display: none; }
  .j-row { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  .meta-summary { margin-left: 0; width: 100%; }
}
</style>
