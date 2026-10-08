<template>
  <section class="projects-page">
    <header class="page-toolbar">
      <div class="page-title"><h1>项目空间</h1><span class="page-hint">选择一个项目继续构建</span></div>
      <div class="hero-actions"><button class="secondary-button" type="button" @click="loadProjects">↻ 刷新</button><button class="primary-button" type="button" @click="openFactory">＋ 新建项目</button></div>
    </header>

    <nav class="project-filters" aria-label="项目筛选">
      <button v-for="filter in filters" :key="filter.key" :class="{ active: activeFilter === filter.key }" type="button" @click="activeFilter = filter.key">{{ filter.label }} <small>{{ filter.count }}</small></button>
    </nav>
    <p v-if="error" class="notice">{{ error }}</p>
    <section class="project-grid" aria-label="项目列表">
      <article v-for="project in visibleProjects" :key="project.id" class="project-card" tabindex="0" @click="openProject(project.id)" @keydown.enter="openProject(project.id)">
        <div class="project-card-head"><span class="project-mark">◈</span><span :class="['status', statusTone(project)]">{{ project.status || (project.progress >= 100 ? '已完成' : '进行中') }}</span></div>
        <h2>{{ project.name }}</h2>
        <p>{{ project.description || '从业务目标开始构建语义工程。' }}</p>
        <div class="project-meta"><span>当前阶段 <b>{{ project.stage }}</b></span><span>更新于 <b>{{ project.updated }}</b></span></div>
        <div class="progress"><i :style="{ width: `${project.progress}%` }" /></div>
        <div class="project-card-foot"><small>Journey 进度 {{ project.progress }}%</small><button type="button" @click.stop="openProject(project.id)">进入 →</button></div>
      </article>
      <div v-if="!visibleProjects.length && !loading" class="empty-state"><strong>{{ projects.length ? '没有符合条件的项目' : '还没有项目' }}</strong><span>{{ projects.length ? '切换筛选条件查看其他项目。' : '从一个业务目标创建第一个工程工作区。' }}</span><button class="primary-button" type="button" @click="openFactory">创建项目</button></div>
      <div v-if="loading" class="empty-state"><strong>正在读取项目</strong><span>从工作区登记表加载最新状态…</span></div>
    </section>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getFactoryWorkspaceJourney, listFactoryWorkspaces, type FactoryWorkspaceJourney, type FactoryWorkspaceRecord } from '../api/factoryWorkspace.api'
import { BackendStateEnum } from '../types'

interface ProjectCard extends FactoryWorkspaceRecord { stage: string; progress: number; updated: string; blocked: boolean; journey?: FactoryWorkspaceJourney }
const router = useRouter()
const projects = ref<ProjectCard[]>([])
const loading = ref(false)
const error = ref('')
const activeFilter = ref<'all' | 'active' | 'completed'>('all')
const filters = computed(() => [
  { key: 'all' as const, label: '全部项目', count: projects.value.length },
  { key: 'active' as const, label: '进行中', count: projects.value.filter(project => project.progress < 100).length },
  { key: 'completed' as const, label: '已完成', count: projects.value.filter(project => project.progress >= 100).length }
])
const visibleProjects = computed(() => activeFilter.value === 'all' ? projects.value : projects.value.filter(project => activeFilter.value === 'completed' ? project.progress >= 100 : project.progress < 100))

async function loadProjects(): Promise<void> {
  loading.value = true; error.value = ''
  const result = await listFactoryWorkspaces()
  if (result.state !== BackendStateEnum.Ready || !result.data) {
    projects.value = []
    error.value = result.message || '项目服务暂时不可用'
    loading.value = false
    return
  }
  projects.value = await Promise.all(result.data.map(async project => {
    const journeyResult = await getFactoryWorkspaceJourney(project.id)
    const journey = journeyResult.state === BackendStateEnum.Ready ? journeyResult.data : undefined
    return { ...project, stage: journey?.stage_label || '立项', progress: journey?.progress || 0, updated: journey?.events?.at(-1)?.created_at ? new Date(journey.events.at(-1)!.created_at).toLocaleDateString('zh-CN') : '尚未更新', blocked: Boolean(journey?.blocked?.length), journey: journey || undefined }
  }))
  loading.value = false
}
function openFactory(): void { void router.push({ name: 'CognitiveFactoryWorkbench' }) }
function openProject(id: string): void { void router.push({ name: 'CognitiveFactoryWorkbench', query: { workspace: id } }) }
function statusTone(project: ProjectCard): string { return project.blocked ? 'blocked' : project.progress >= 100 ? 'published' : 'active' }
onMounted(loadProjects)
</script>

<style lang="scss" scoped>
.projects-page { min-height:100vh; padding:34px clamp(22px,4vw,58px) 58px; color:#111827; }
.page-hero { display:flex; justify-content:space-between; gap:28px; align-items:flex-end; padding:28px 31px; border:1px solid #E5E7EB; border-radius:12px; background:linear-gradient(115deg,#FFFFFF,#F9FAFB); }
.eyebrow { color:#2563EB; font-size:10px; font-weight:700; letter-spacing:.14em; }.page-hero h1 { margin:9px 0 8px; font:700 clamp(29px,3vw,40px)/1.1 system-ui,sans-serif; }.page-hero p { margin:0; color:#6B7280; font-size:13px; }.hero-actions { display:flex; gap:9px; white-space:nowrap; }.primary-button,.secondary-button { display:inline-flex; align-items:center; gap:7px; border-radius:7px; padding:10px 13px; font-size:11px; font-weight:700; cursor:pointer; }.primary-button { border:1px solid #2563EB; background:#2563EB; color:#fff; }.secondary-button { border:1px solid #E5E7EB; background:#FFFFFF; color:#2563EB; }
.summary-grid { display:grid; grid-template-columns:repeat(4,1fr); gap:10px; margin:17px 0 24px; }.summary-grid article { padding:15px; border:1px solid #E5E7EB; border-radius:8px; background:#FFFFFF; }.summary-grid span,.summary-grid small { display:block; color:#9CA3AF; font-size:10px; }.summary-grid strong { display:block; margin:4px 0; font:700 26px system-ui,sans-serif; }.notice { margin-bottom:16px; padding:12px 14px; border:1px solid #FDE68A; border-radius:8px; background:#FFFBEB; color:#92400E; font-size:12px; }.project-grid { display:grid; grid-template-columns:repeat(3,1fr); gap:14px; }.project-card,.empty-state { border:1px solid #E5E7EB; border-radius:10px; background:#FFFFFF; }.project-card { padding:18px; box-shadow:0 8px 22px rgba(53,39,29,.035); }.project-card-head,.project-card-foot,.journey-line { display:flex; justify-content:space-between; align-items:center; }.project-mark { display:grid; place-items:center; width:31px; height:31px; border-radius:8px; background:#EFF6FF; color:#2563EB; }.status { padding:4px 8px; border-radius:99px; font-size:10.5px; font-weight:650; background:#eef5ef; color:#16A34A; }.status.blocked { background:#fff1e6; color:#DC2626; }.status.published { background:#eaf1f4; color:#2563EB; }.project-card h2 { margin:19px 0 6px; font-size:16px; }.project-card p { min-height:42px; margin:0 0 18px; color:#6B7280; font-size:11px; line-height:1.65; }.journey-line { color:#6B7280; font-size:10px; }.journey-line b { color:#111827; }.progress { height:7px; margin:7px 0 18px; overflow:hidden; border-radius:99px; background:#E5E7EB; }.progress i { display:block; height:100%; border-radius:inherit; background:linear-gradient(90deg,#2563EB,#16A34A); }.journey-phases { display:flex; justify-content:space-between; gap:4px; margin:-6px 0 14px; }.journey-phases span { position:relative; flex:1; padding-top:8px; color:#9CA3AF; font-size:10px; text-align:center; }.journey-phases span::before { position:absolute; top:0; left:50%; width:5px; height:5px; border:1px solid #D1D5DB; border-radius:50%; background:#FFFFFF; content:""; transform:translateX(-50%); }.journey-phases span.done { color:#16A34A; font-weight:650; }.journey-phases span.done::before { border-color:#16A34A; background:#16A34A; }.journey-phases span.current { color:#2563EB; }.journey-phases span.current::before { border-color:#2563EB; box-shadow:0 0 0 3px rgba(173,116,72,.14); }.project-card-foot { display:flex; justify-content:space-between; align-items:center; border-top:1px solid #E5E7EB; padding-top:13px; }.project-card-foot small { color:#9CA3AF; font-size:10px; }.project-card-foot button { border:0; background:transparent; color:#2563EB; font-size:10px; font-weight:700; cursor:pointer; }.empty-state { display:flex; grid-column:1/-1; flex-direction:column; align-items:center; gap:7px; padding:54px; color:#6B7280; text-align:center; }.empty-state strong { color:#111827; font-size:15px; }.empty-state span { font-size:11px; }.empty-state .primary-button { margin-top:8px; }
@media (max-width:900px) { .project-grid { grid-template-columns:repeat(2,1fr); }.summary-grid { grid-template-columns:repeat(2,1fr); } } @media (max-width:640px) { .page-hero { display:block; }.hero-actions { margin-top:18px; }.project-grid { grid-template-columns:1fr; }.summary-grid { grid-template-columns:repeat(2,1fr); } }
.page-toolbar { display:flex; align-items:center; justify-content:space-between; gap:24px; margin-bottom:18px; padding:2px 0 16px; border-bottom:1px solid #E5E7EB; }
.page-toolbar h1 { margin:5px 0 4px; font-size:var(--fs-page-title,16px); font-weight:var(--fw-bold,700); line-height:1.25; }
.page-toolbar p { margin:0; color:#6B7280; font-size:11px; }
.project-list { border-top:1px solid #E5E7EB; }
.project-list-head,.project-row { display:grid; grid-template-columns:minmax(240px,1.4fr) minmax(180px,1fr) 82px 90px 62px; align-items:center; gap:18px; }
.project-list-head { padding:10px 12px; color:#9CA3AF; font-size:10.5px; }
.project-row { min-height:82px; padding:12px; border-top:1px solid #E5E7EB; }
.project-row:hover { background:#FFFFFF; }
.project-main { display:flex; align-items:center; gap:11px; min-width:0; }
.project-main > div { min-width:0; }
.project-main h2 { margin:0; color:#111827; font-size:13px; }
.project-main p { margin:5px 0 0; overflow:hidden; color:#6B7280; font-size:10.5px; text-overflow:ellipsis; white-space:nowrap; }
.project-progress > div { display:flex; justify-content:space-between; gap:8px; color:#6B7280; font-size:10.5px; }.project-progress b { color:#111827; }.project-progress > i { display:block; height:4px; margin-top:7px; overflow:hidden; border-radius:3px; background:#E5E7EB; }.project-progress em { display:block; height:100%; border-radius:inherit; background:#16A34A; }
.project-row .status { justify-self:start; }.project-updated { color:#9CA3AF; font-size:10.5px; }.row-open { justify-self:end; padding:0; border:0; background:transparent; color:#2563EB; font-size:10px; font-weight:700; cursor:pointer; }
.project-list .empty-state { min-height:220px; border:0; border-top:1px dashed #D1D5DB; border-radius:0; background:transparent; }
@media (max-width: 860px) { .project-list-head { display:none; }.project-row { grid-template-columns:minmax(0,1fr) minmax(140px,.7fr) auto; gap:12px; }.project-row .project-updated { display:none; }.row-open { grid-column:3; grid-row:1; }.project-row .status { grid-column:3; grid-row:2; }.project-progress { grid-column:2; grid-row:1 / span 2; } }
@media (max-width: 620px) { .page-toolbar { align-items:flex-start; flex-direction:column; }.project-row { grid-template-columns:1fr auto; }.project-progress { grid-column:1 / -1; grid-row:auto; }.project-row .status { grid-column:2; grid-row:1; }.row-open { grid-column:2; grid-row:2; }.project-main p { white-space:normal; } }
/* Project space is a compact card index: one-line title, filters, then the workspaces. */
.projects-page { padding:16px var(--content-x,24px) 52px; }
.page-toolbar { margin-bottom:11px; padding:0; border-bottom:0; }
.page-title { display:flex; align-items:baseline; gap:11px; min-width:0; }
.page-title h1 { margin:0; }
.page-title .eyebrow { flex:0 0 auto; }
.page-hint { color:#9CA3AF; font-size:var(--fs-meta,11px); }
.hero-actions { gap:7px; }
.primary-button,.secondary-button { padding:8px 11px; border-radius:6px; }
.project-filters { display:flex; gap:22px; margin:0 0 18px; }
.project-filters button { padding:7px 0; border:0; border-bottom:2px solid transparent; background:transparent; color:#6B7280; font-size:11.5px; font-weight:600; cursor:pointer; }
.project-filters button.active { border-bottom-color:#4386ed; color:#4386ed; }
.project-filters small { margin-left:4px; color:#b0a79d; font-size:10px; font-weight:650; }
.project-filters button.active small { color:#4386ed; }
.notice { margin:0 0 14px; padding:9px 12px; border:0; border-left:3px solid #2563EB; border-radius:0; background:#FFFBEB; font-size:11px; }
.project-grid { display:grid; grid-template-columns:repeat(4,minmax(0,1fr)); gap:14px; }
.project-card { min-height:194px; padding:14px; cursor:pointer; transition:border-color 140ms ease, box-shadow 140ms ease, transform 140ms ease; }
.project-card:hover,.project-card:focus-visible { border-color:#BFDBFE; box-shadow:0 9px 24px rgba(53,39,29,.08); outline:0; transform:translateY(-1px); }
.project-card h2 { margin:12px 0 6px; font-size:14px; font-weight:650; }
.project-card p { min-height:31px; margin-bottom:13px; font-size:11px; }
.project-meta { display:flex; justify-content:space-between; gap:10px; margin-bottom:8px; color:#9CA3AF; font-size:10px; }
.project-meta b { display:block; margin-top:3px; color:#6B7280; font-size:11px; font-weight:600; }
.project-card .progress { height:6px; margin:0 0 15px; }
.project-card-foot { padding-top:11px; }
.project-card-foot button { font-size:11px; font-weight:650; }
.empty-state { grid-column:1/-1; min-height:180px; border:1px dashed #D1D5DB; border-radius:8px; background:transparent; }
@media (max-width: 1120px) { .project-grid { grid-template-columns:repeat(3,minmax(0,1fr)); } }
@media (max-width: 820px) { .project-grid { grid-template-columns:repeat(2,minmax(0,1fr)); } }
@media (max-width: 620px) { .page-toolbar { align-items:flex-start; flex-direction:column; gap:12px; }.page-title { flex-wrap:wrap; gap:5px 10px; }.page-hint { flex-basis:100%; }.project-grid { grid-template-columns:1fr; } }
</style>
