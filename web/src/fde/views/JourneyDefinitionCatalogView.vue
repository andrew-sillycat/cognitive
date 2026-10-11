<template>
  <section class="journey-catalog-page">
    <header class="page-head">
      <div>

        <h1>Journey 定义</h1>
        <p>查看围绕长期业务对象推进的生命周期定义。Journey 只引用对象、事件、Logic、Policy、Action 和 Evidence，不承载工具编排细节。</p>
      </div>
      <div class="head-actions">
        <router-link class="outline-button" :to="{ name: 'CognitiveOntologyDefinitionLibrary' }">返回定义库</router-link>
        <router-link class="primary-button" :to="{ name: 'CognitiveFactoryWorkbench' }">AI 辅助设计</router-link>
      </div>
    </header>

    <section class="summary-grid" aria-label="Journey 统计">
      <article><span>已发现定义</span><strong>{{ rows.length }}</strong><small>来自项目草稿与 Release</small></article>
      <article><span>已发布</span><strong>{{ publishedCount }}</strong><small>不可变版本</small></article>
      <article><span>待确认</span><strong>{{ draftCount }}</strong><small>项目中的候选定义</small></article>
      <article><span>当前项目</span><strong>{{ projectCount }}</strong><small>提供 Journey 上下文</small></article>
    </section>

    <section class="catalog-toolbar" aria-label="Journey 筛选">
      <label class="search-box"><span aria-hidden="true">⌕</span><input v-model="search" type="search" placeholder="搜索 Journey、目标对象或项目" aria-label="搜索 Journey" /></label>
      <div class="status-tabs"><button v-for="tab in tabs" :key="tab.key" type="button" :class="{ active: activeTab === tab.key }" @click="activeTab = tab.key">{{ tab.label }} <b>{{ tab.key === 'all' ? rows.length : tab.key === 'published' ? publishedCount : draftCount }}</b></button></div>
      <button class="refresh-button" type="button" :disabled="loading" @click="load">{{ loading ? '读取中…' : '刷新' }}</button>
    </section>

    <div v-if="error" class="notice" role="status">{{ error }}</div>
    <section v-if="loading" class="empty-state" role="status"><strong>正在读取 Journey 定义</strong><span>从项目草稿和不可变 Release 汇总真实语义资产…</span></section>
    <section v-else-if="!filteredRows.length" class="empty-state"><span class="empty-mark">J</span><strong>还没有 Journey 定义</strong><p>在项目空间提出业务目标，接受一个 Journey 候选并完成发布后，这里会显示真实定义。</p><router-link class="primary-button" :to="{ name: 'CognitiveFactoryWorkbench' }">进入项目空间</router-link></section>
    <section v-else class="journey-list" aria-label="Journey 定义列表">
      <article v-for="row in filteredRows" :key="row.key" class="journey-card">
        <div class="journey-card-mark">J</div>
        <div class="journey-card-main">
          <div class="journey-title"><h2>{{ row.title }}</h2><span :class="['state-badge', row.published ? 'published' : 'draft']">{{ row.published ? '已发布' : '待确认' }}</span></div>
          <p>{{ row.reason || '尚未填写 Journey 目标说明。' }}</p>
          <div class="journey-meta"><span>项目：{{ row.projectName }}</span><span>版本：{{ row.revision || 'draft' }}</span><span>来源：{{ row.source || '项目目标' }}</span></div>
        </div>
        <div class="journey-card-side"><span>{{ row.trackedObject || '未声明跟踪对象' }}</span><router-link :to="{ name: 'CognitiveFactoryWorkbench', query: { workspace: row.workspaceId } }">打开项目 →</router-link></div>
      </article>
    </section>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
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
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    rows.value = []
    projects.value = []
    error.value = result.message || '无法读取项目空间'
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

<style lang="scss" scoped>
.journey-catalog-page { min-height:100vh; padding:30px clamp(18px,3.5vw,46px) 56px; color:#111827; background:#f5f1eb; }
.page-head { display:flex; align-items:flex-end; justify-content:space-between; gap:24px; max-width:1160px; margin:0 auto 22px; padding:24px 26px; border:1px solid #E5E7EB; border-radius:10px; background:linear-gradient(115deg,#FFFFFF,#f6eee5); }.eyebrow { color:#2563EB; font-size:10px; font-weight:700; letter-spacing:.14em; }.page-head h1 { margin:8px 0 7px; font:700 31px/1.15 system-ui,sans-serif; }.page-head p { max-width:700px; margin:0; color:#6B7280; font-size:12px; line-height:1.7; }.head-actions { display:flex; gap:8px; white-space:nowrap; }.primary-button,.outline-button,.refresh-button { display:inline-flex; align-items:center; justify-content:center; padding:9px 12px; border-radius:6px; font-size:10px; font-weight:700; text-decoration:none; cursor:pointer; }.primary-button { border:1px solid #2563EB; background:#2563EB; color:white; }.outline-button,.refresh-button { border:1px solid #d9cbbd; background:#FFFFFF; color:#2563EB; }.refresh-button:disabled { opacity:.55; cursor:wait; }
.summary-grid { display:grid; grid-template-columns:repeat(4,1fr); gap:8px; max-width:1160px; margin:0 auto 13px; }.summary-grid article { padding:14px 16px; border:1px solid #E5E7EB; border-radius:7px; background:#FFFFFF; }.summary-grid span,.summary-grid small { display:block; color:#9CA3AF; font-size:10px; }.summary-grid strong { display:block; margin:5px 0 3px; font:700 24px system-ui, sans-serif; color:#111827; }
.catalog-toolbar { display:flex; align-items:center; gap:10px; max-width:1160px; margin:0 auto 13px; padding:8px; border:1px solid #E5E7EB; border-radius:7px; background:#FFFFFF; }.search-box { display:flex; align-items:center; gap:7px; flex:1; padding:0 8px; color:#a49a90; }.search-box input { width:100%; border:0; outline:0; background:transparent; color:#111827; font-size:11px; }.status-tabs { display:flex; gap:2px; }.status-tabs button { padding:7px 9px; border:0; border-radius:5px; background:transparent; color:#81776e; font-size:10px; cursor:pointer; }.status-tabs button.active { background:#f4e9dd; color:#2563EB; }.status-tabs b { margin-left:3px; font-size:10.5px; }
.journey-list { display:grid; gap:8px; max-width:1160px; margin:0 auto; }.journey-card { display:grid; grid-template-columns:32px minmax(0,1fr) auto; gap:12px; align-items:center; padding:15px 17px; border:1px solid #E5E7EB; border-radius:8px; background:#fff; }.journey-card-mark { display:grid; place-items:center; width:30px; height:30px; border-radius:8px; background:#e8eee9; color:#4d7160; font:900 12px system-ui, sans-serif; }.journey-card-main { min-width:0; }.journey-title { display:flex; align-items:center; gap:8px; }.journey-title h2 { margin:0; font:700 16px system-ui,sans-serif; }.state-badge { padding:4px 6px; border-radius:4px; font-size:10px; font-weight:700; }.state-badge.published { background:#DCFCE7; color:#16A34A; }.state-badge.draft { background:#f6eadc; color:#946740; }.journey-card-main p { margin:5px 0 8px; color:#6B7280; font-size:10px; line-height:1.5; }.journey-meta { display:flex; flex-wrap:wrap; gap:6px 14px; color:#9b938b; font-size:10.5px; }.journey-card-side { display:flex; flex-direction:column; align-items:flex-end; gap:8px; color:#2563EB; font-size:10.5px; }.journey-card-side span { padding:5px 7px; border-radius:4px; background:#f3eee9; color:#6B7280; }.journey-card-side a { color:#2563EB; font-weight:700; text-decoration:none; }.empty-state { display:flex; flex-direction:column; align-items:center; justify-content:center; min-height:260px; max-width:1160px; margin:0 auto; padding:30px; border:1px dashed #D1D5DB; border-radius:8px; background:#FFFFFF; text-align:center; }.empty-state strong { font:700 18px system-ui,sans-serif; }.empty-state span,.empty-state p { color:#8f857c; font-size:10px; }.empty-state p { max-width:360px; line-height:1.6; }.empty-mark { display:grid; place-items:center; width:45px; height:45px; margin-bottom:9px; border:1px solid #c8d8d0; border-radius:50%; color:#4d7160; font:700 20px system-ui, sans-serif; }.notice { max-width:1160px; margin:0 auto 12px; padding:10px 12px; border:1px solid #ead0c4; border-radius:6px; background:#fff6f2; color:#DC2626; font-size:10px; }
@media (max-width:720px) { .page-head { align-items:flex-start; flex-direction:column; }.head-actions { width:100%; }.head-actions > * { flex:1; }.summary-grid { grid-template-columns:repeat(2,1fr); }.catalog-toolbar { align-items:stretch; flex-wrap:wrap; }.search-box { min-width:100%; }.status-tabs { flex:1; }.status-tabs button { flex:1; }.journey-card { grid-template-columns:30px minmax(0,1fr); }.journey-card-side { grid-column:2; align-items:flex-start; flex-direction:row; }.journey-card-side a { margin-left:auto; } }
</style>
