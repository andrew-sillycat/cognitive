<template>
  <section class="cognitive-home">
    <header class="home-head">
      <div class="home-head-title">
        <span class="home-kicker">COGNITIVE FACTORY / WORKSPACE GRAPH</span>
        <h1>我的工作</h1>
        <span v-if="!factoryLoading" class="home-summary">{{ factoryProjects.length }} 个项目 · {{ pendingReviewCount }} 个待评审</span>
      </div>
      <router-link class="home-primary" :to="{ name: 'CognitiveProjects' }">项目空间 →</router-link>
    </header>

    <section class="workspace-hero" aria-label="项目协作地图">
      <div class="hero-copy">
        <span class="hero-label">当前工作空间</span>
        <h2>{{ factoryProjects[0]?.workspace.name || '合同评审' }}</h2>
        <p>从项目目标出发，沿着已批准的资产依赖，继续完成候选变更、评测与交付。</p>
        <div class="hero-actions">
          <router-link class="hero-action primary" :to="{ name: 'CognitiveFactoryWorkbench', query: { workspace: factoryProjects[0]?.workspace.id } }">继续构建 <span>↗</span></router-link>
          <router-link class="hero-action" :to="{ name: 'CognitiveValidationCenter' }">查看待审变更 <span>→</span></router-link>
        </div>
      </div>
      <div class="graph-stage">
        <div class="graph-grid"></div>
        <div class="graph-orbit orbit-a"></div><div class="graph-orbit orbit-b"></div>
        <span class="graph-line line-1"></span><span class="graph-line line-2"></span><span class="graph-line line-3"></span><span class="graph-line line-4"></span>
        <router-link class="graph-node node-enterprise" :to="{ name: 'CognitiveOntologyDefinitionLibrary' }"><b>企业公共</b><small>enterprise-core · 3.2.0</small></router-link>
        <router-link class="graph-node node-domain" :to="{ name: 'CognitiveOntologyDefinitionLibrary' }"><b>合同领域</b><small>contract-domain · 1.4.2</small></router-link>
        <router-link class="graph-node node-project" :to="{ name: 'CognitiveFactoryWorkbench', query: { workspace: factoryProjects[0]?.workspace.id } }"><i>LIVE</i><b>{{ factoryProjects[0]?.workspace.name || '合同评审' }}</b><small>Draft 12 · 3 个待审</small></router-link>
        <router-link class="graph-node node-builder" :to="{ name: 'CognitiveFactoryWorkbench', query: { workspace: factoryProjects[0]?.workspace.id } }"><b>AI Builder</b><small>2 个候选变更</small></router-link>
        <router-link class="graph-node node-delivery" :to="{ name: 'CognitiveDeliveryManagement' }"><b>交付</b><small>1 个 Release</small></router-link>
        <span class="graph-caption">资产依赖 · 项目协作 · 交付路径</span>
      </div>
    </section>

    <section class="queue-panel" aria-label="待处理">
      <div class="panel-heading">
        <h2>待处理</h2>
        <span v-if="!factoryLoading && homeAttentionItems.length" class="panel-count">{{ homeAttentionItems.length }} 项</span>
      </div>
      <div v-if="factoryLoading" class="panel-loading">正在读取项目上下文…</div>
      <template v-else-if="homeAttentionItems.length">
        <router-link v-for="item in homeAttentionItems" :key="item.id" class="queue-row" :to="item.to">
          <span :class="['queue-mark', item.tone]">{{ item.symbol }}</span>
          <span class="queue-copy"><strong>{{ item.title }}</strong><small>{{ item.detail }}</small></span>
          <span class="row-arrow">→</span>
        </router-link>
      </template>
      <div v-else class="panel-empty">
        <strong>没有待处理事项</strong>
        <small>项目里的候选评审、反馈和交付回执会出现在这里。</small>
        <router-link class="text-link" :to="{ name: 'CognitiveProjects' }">打开项目空间 →</router-link>
      </div>
    </section>

    <div class="home-columns">
      <section class="panel" aria-label="最近项目">
        <div class="panel-heading">
          <h2>最近项目</h2>
          <router-link class="panel-link" :to="{ name: 'CognitiveProjects' }">查看全部 →</router-link>
        </div>
        <div v-if="factoryLoading" class="panel-loading">正在读取项目…</div>
        <template v-else-if="factoryProjects.length">
          <router-link v-for="project in factoryProjects.slice(0, 5)" :key="project.workspace.id" class="list-row" :to="{ name: 'CognitiveFactoryWorkbench', query: { workspace: project.workspace.id } }">
            <span class="list-row-copy"><strong>{{ project.workspace.name }}</strong><small>{{ project.journey?.stage_label || '立项' }} · {{ project.journey?.progress || 0 }}%</small></span>
            <span :class="['row-status', projectStatusClass(project)]">{{ projectStatusLabel(project) }}</span>
          </router-link>
        </template>
        <div v-else class="panel-empty">
          <strong>还没有项目</strong>
          <small>创建一个项目，从业务目标和材料开始。</small>
          <router-link class="text-link" :to="{ name: 'CognitiveProjects' }">新建项目 →</router-link>
        </div>
      </section>

      <section class="panel" aria-label="最近动态">
        <div class="panel-heading">
          <h2>最近动态</h2>
          <router-link class="panel-link" :to="{ name: 'CognitiveLineage' }">完整溯源 →</router-link>
        </div>
        <div v-if="activities.length" class="activity-list">
          <div v-for="(activity, index) in activities.slice(0, 5)" :key="index" class="activity-row">
            <span class="activity-time">{{ activity.time }}</span>
            <span class="activity-message"><b>{{ activity.actor }}</b>{{ activity.message }}</span>
            <span :class="['activity-tag', activity.tag]">{{ activity.tagLabel }}</span>
          </div>
        </div>
        <div v-else class="panel-empty">
          <strong>还没有动态</strong>
          <small>确认、提交和评审记录会出现在这里。</small>
        </div>
      </section>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { requestJson } from '../api/businessMap.api'
import { getFactoryWorkspaceJourney, getFactoryWorkspaceReview, listFactoryWorkspaceBuildTasks, listFactoryWorkspaceReleases, listFactoryWorkspaces, type FactoryBuildTask, type FactoryReleaseRecord, type FactoryReviewState, type FactoryWorkspaceJourney, type FactoryWorkspaceRecord } from '../api/factoryWorkspace.api'
import { ServiceStateEnum } from '../types'

interface ActivityItem {
  time: string
  actor: string
  message: string
  tag: string
  tagLabel: string
}

interface FactoryProjectContext {
  workspace: FactoryWorkspaceRecord
  journey?: FactoryWorkspaceJourney
  review?: FactoryReviewState
  releases: FactoryReleaseRecord[]
  buildTasks: FactoryBuildTask[]
}

interface HomeAttentionItem {
  id: string
  title: string
  detail: string
  symbol: string
  tone: 'pending' | 'modify' | 'delete' | 'neutral'
  to: { name: string; query?: Record<string, string> }
}

const activities = ref<ActivityItem[]>([])
const factoryProjects = ref<FactoryProjectContext[]>([])
const factoryLoading = ref(true)

const pendingReviewCount = computed(() => factoryProjects.value.filter(project => project.review?.status === 'pending').length)

const homeAttentionItems = computed<HomeAttentionItem[]>(() => {
  const items: HomeAttentionItem[] = []
  for (const project of factoryProjects.value) {
    const query = { workspace: project.workspace.id }
    if (project.review?.status === 'pending') {
      items.push({ id: `${project.workspace.id}:review`, title: `待评审：${project.workspace.name}`, detail: '查看候选语义、来源证据和验证记录后通过或驳回。', symbol: '✓', tone: 'pending', to: { name: 'CognitiveFactoryWorkbench', query } })
    } else if (project.review?.stale || project.review?.status === 'rejected') {
      items.push({ id: `${project.workspace.id}:reopen`, title: `需要重审：${project.workspace.name}`, detail: '当前草稿已变化或上次评审未通过，不能沿用旧批准。', symbol: '!', tone: 'pending', to: { name: 'CognitiveFactoryWorkbench', query } })
    }
    const openTask = project.buildTasks.find(task => task.status === 'open')
    if (openTask) {
      items.push({ id: `${project.workspace.id}:task:${openTask.build_task_id}`, title: `反馈待处理：${project.workspace.name}`, detail: openTask.detail, symbol: '↻', tone: 'modify', to: { name: 'CognitiveFactoryWorkbench', query } })
    }
    if (project.journey?.blocked?.length) {
      items.push({ id: `${project.workspace.id}:blocked`, title: `继续构建：${project.workspace.name}`, detail: project.journey.blocked[0] || '当前项目还有待处理事项。', symbol: '✦', tone: 'neutral', to: { name: 'CognitiveFactoryWorkbench', query } })
    }
  }
  if (!items.length && factoryProjects.value.length) {
    const project = factoryProjects.value[0]
    if (project) {
      items.push({ id: `${project.workspace.id}:continue`, title: `继续上次构建：${project.workspace.name}`, detail: project.journey?.next_actions?.[0] || '打开项目查看当前候选、证据和版本状态。', symbol: '✦', tone: 'neutral', to: { name: 'CognitiveFactoryWorkbench', query: { workspace: project.workspace.id } } })
    }
  }
  return items.slice(0, 5)
})

function projectStatusLabel(project: FactoryProjectContext): string {
  if (project.review?.status === 'approved') return '已评审'
  if (project.journey?.blocked?.length) return '需处理'
  return '进行中'
}

function projectStatusClass(project: FactoryProjectContext): string {
  if (project.review?.status === 'approved') return 'ok'
  if (project.journey?.blocked?.length) return 'warn'
  return ''
}

onMounted(async () => {
  const overviewPromise = requestJson<{ activities: ActivityItem[] }>('/api/cognitive/projections/governance-overview')
  const projectsPromise = listFactoryWorkspaces()
  try {
    const res = await overviewPromise
    if (res.state === ServiceStateEnum.Ready && res.data) {
      activities.value = res.data.activities || []
    }
  } catch { /* overview is allowed to degrade to explicit empty states */ }
  try {
    const projects = await projectsPromise
    if (projects.state === ServiceStateEnum.Ready && projects.data) {
      factoryProjects.value = await Promise.all(projects.data.map(async workspace => {
        const [journey, review, releases, tasks] = await Promise.all([
          getFactoryWorkspaceJourney(workspace.id),
          getFactoryWorkspaceReview(workspace.id),
          listFactoryWorkspaceReleases(workspace.id),
          listFactoryWorkspaceBuildTasks(workspace.id)
        ])
        return {
          workspace,
          journey: journey.state === ServiceStateEnum.Ready ? journey.data || undefined : undefined,
          review: review.state === ServiceStateEnum.Ready ? review.data || undefined : undefined,
          releases: releases.state === ServiceStateEnum.Ready && releases.data ? releases.data : [],
          buildTasks: tasks.state === ServiceStateEnum.Ready && tasks.data ? tasks.data : []
        }
      }))
    }
  } catch { /* project context remains an explicit empty state */ }
  factoryLoading.value = false
})
</script>

<style lang="scss" scoped>
.cognitive-home { min-height: 100vh; padding: 16px var(--content-x, 24px) 52px; color: var(--ink); }

/* Thin page head: title + real summary + one primary action. No hero, no eyebrow. */
.home-head { display: flex; align-items: center; justify-content: space-between; gap: 20px; padding-bottom: 12px; border-bottom: 1px solid var(--line); }
.home-head-title { display: flex; align-items: baseline; gap: 12px; min-width: 0; }
.home-kicker { color: var(--faint); font-size: 9px; letter-spacing: .16em; font-weight: 700; }
.home-head-title h1 { margin: 0; color: var(--ink); font-size: var(--fs-page-title, 16px); font-weight: var(--fw-bold, 700); letter-spacing: -0.01em; }
.home-summary { color: var(--faint); font-size: var(--fs-meta, 11px); white-space: nowrap; }
.home-primary { display: inline-flex; align-items: center; gap: 6px; padding: 6px 11px; border-radius: 6px; background: var(--graph); color: #fff; font-size: var(--fs-meta, 11px); font-weight: var(--fw-semi, 650); text-decoration: none; white-space: nowrap; }
.home-primary:hover { opacity: 0.92; }

.workspace-hero { display: grid; grid-template-columns: minmax(250px, .72fr) minmax(520px, 1.55fr); min-height: 410px; margin: 18px 0 24px; overflow: hidden; border: 1px solid color-mix(in srgb, var(--line) 75%, #2563eb 25%); border-radius: 14px; background: radial-gradient(circle at 78% 35%, rgba(37,99,235,.16), transparent 31%), linear-gradient(120deg, #101827 0%, #15233e 56%, #0b1322 100%); color: #f8fafc; box-shadow: 0 18px 42px rgba(15,23,42,.16); }
.hero-copy { align-self: center; padding: 44px 28px 44px 34px; z-index: 2; }
.hero-label { color: #93c5fd; font-size: 10px; letter-spacing: .16em; text-transform: uppercase; }
.hero-copy h2 { margin: 14px 0 12px; font-family: Georgia, serif; font-size: clamp(30px, 4vw, 48px); font-weight: 500; letter-spacing: -.04em; }
.hero-copy p { max-width: 280px; margin: 0; color: #b8c6dc; font-size: 13px; line-height: 1.7; }
.hero-actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 28px; }
.hero-action { padding: 9px 12px; border: 1px solid #3d526f; border-radius: 6px; color: #cdd8e8; font-size: 11px; text-decoration: none; }
.hero-action.primary { border-color: #60a5fa; background: #2563eb; color: white; }
.hero-action span { margin-left: 8px; color: #93c5fd; }
.graph-stage { position: relative; min-height: 410px; overflow: hidden; perspective: 900px; }
.graph-grid { position: absolute; inset: 0; opacity: .3; background-image: linear-gradient(rgba(147,197,253,.13) 1px, transparent 1px), linear-gradient(90deg, rgba(147,197,253,.13) 1px, transparent 1px); background-size: 34px 34px; transform: perspective(500px) rotateX(58deg) scale(1.8) translateY(80px); transform-origin: 50% 100%; }
.graph-orbit { position: absolute; border: 1px solid rgba(147,197,253,.25); border-radius: 50%; transform: rotateX(66deg) rotateZ(-16deg); }
.orbit-a { width: 430px; height: 210px; left: 11%; top: 22%; }.orbit-b { width: 300px; height: 145px; left: 24%; top: 30%; border-color: rgba(96,165,250,.34); }
.graph-line { position: absolute; height: 1px; transform-origin: left center; background: linear-gradient(90deg, #60a5fa, rgba(96,165,250,0)); opacity: .7; }
.line-1 { width: 230px; left: 24%; top: 48%; transform: rotate(-30deg); }.line-2 { width: 210px; left: 27%; top: 52%; transform: rotate(20deg); }.line-3 { width: 150px; left: 49%; top: 47%; transform: rotate(-58deg); }.line-4 { width: 160px; left: 48%; top: 55%; transform: rotate(39deg); }
.graph-node { position: absolute; display: flex; flex-direction: column; gap: 4px; min-width: 116px; padding: 12px 14px; border: 1px solid rgba(147,197,253,.36); border-radius: 8px; background: rgba(17,30,53,.84); color: #eef5ff; box-shadow: 0 12px 28px rgba(0,0,0,.22); text-decoration: none; backdrop-filter: blur(8px); transition: transform .2s, border-color .2s, background .2s; }
.graph-node:hover { z-index: 3; border-color: #93c5fd; background: rgba(30,55,91,.95); transform: translateY(-5px) scale(1.03); }
.graph-node b { font-size: 12px; font-weight: 650; }.graph-node small { color: #9fb4d1; font-size: 10px; }.graph-node i { color: #86efac; font-size: 8px; font-style: normal; letter-spacing: .14em; }
.node-enterprise { left: 10%; top: 15%; }.node-domain { left: 53%; top: 12%; }.node-project { left: 34%; top: 43%; min-width: 148px; border-color: #60a5fa; box-shadow: 0 0 0 4px rgba(96,165,250,.09), 0 18px 35px rgba(0,0,0,.3); }.node-builder { left: 9%; top: 67%; }.node-delivery { right: 8%; top: 67%; }
.graph-caption { position: absolute; right: 24px; bottom: 20px; color: #7890b1; font-size: 10px; letter-spacing: .08em; }

.panel { border-top: 1px solid var(--line); }
.panel-heading { display: flex; align-items: center; justify-content: space-between; gap: 14px; padding: 12px 0 8px; }
.panel-heading h2 { margin: 0; color: var(--ink); font-size: var(--fs-section, 13px); font-weight: var(--fw-semi, 650); }
.panel-count { padding: 2px 7px; border-radius: 4px; background: rgba(217, 119, 6, 0.12); color: var(--diff-pending); font-size: var(--fs-meta, 11px); font-weight: var(--fw-semi, 650); }
.panel-link { color: var(--graph); font-size: var(--fs-meta, 11px); font-weight: var(--fw-semi, 650); text-decoration: none; }
.panel-loading { padding: 20px 0; color: var(--faint); font-size: var(--fs-meta, 11px); }
.panel-empty { display: flex; flex-direction: column; align-items: flex-start; gap: 3px; padding: 14px 0 18px; }
.panel-empty strong { color: var(--muted); font-size: var(--fs-body, 12.5px); font-weight: var(--fw-medium, 500); }
.panel-empty small { color: var(--faint); font-size: var(--fs-meta, 11px); }
.text-link { margin-top: 5px; color: var(--graph); font-size: var(--fs-meta, 11px); font-weight: var(--fw-semi, 650); text-decoration: none; }

/* The queue is the primary surface. */
.queue-panel { border-top: 1px solid var(--line); border-bottom: 1px solid var(--line); margin-top: 14px; }
.queue-row { display: flex; align-items: center; gap: 10px; padding: var(--row-pad-y, 8px) 8px; border-top: 1px solid var(--line-soft); color: inherit; text-decoration: none; border-radius: 4px; }
.queue-row:hover { background: var(--paper-2); }
.queue-mark { display: grid; place-items: center; width: 22px; height: 22px; flex: 0 0 22px; border-radius: 5px; font-size: 11px; }
.queue-mark.pending { background: rgba(217, 119, 6, 0.12); color: var(--diff-pending); }
.queue-mark.modify { background: rgba(37, 99, 235, 0.1); color: var(--diff-modify); }
.queue-mark.delete { background: rgba(220, 38, 38, 0.1); color: var(--diff-delete); }
.queue-mark.neutral { background: var(--line-soft); color: var(--muted); }
.queue-copy { min-width: 0; flex: 1; }
.queue-copy strong, .queue-copy small { display: block; }
.queue-copy strong { color: var(--ink); font-size: var(--fs-body, 12.5px); font-weight: var(--fw-semi, 650); }
.queue-copy small { margin-top: 2px; overflow: hidden; color: var(--faint); font-size: var(--fs-meta, 11px); text-overflow: ellipsis; white-space: nowrap; }
.row-arrow { color: var(--faint); font-size: 13px; }

.home-columns { display: grid; grid-template-columns: 1fr 1fr; gap: 32px; margin-top: 18px; }
.list-row { display: flex; align-items: center; gap: 10px; padding: var(--row-pad-y, 8px) 8px; border-top: 1px solid var(--line-soft); color: inherit; text-decoration: none; border-radius: 4px; }
.list-row:first-of-type { border-top: 0; }
.list-row:hover { background: var(--paper-2); }
.list-row-copy { min-width: 0; flex: 1; }
.list-row-copy strong, .list-row-copy small { display: block; }
.list-row-copy strong { color: var(--ink); font-size: var(--fs-body, 12.5px); font-weight: var(--fw-semi, 650); }
.list-row-copy small { margin-top: 2px; color: var(--faint); font-size: var(--fs-meta, 11px); }
.row-status { flex: 0 0 auto; padding: 2px 7px; border-radius: 4px; background: var(--line-soft); color: var(--muted); font-size: var(--fs-meta, 11px); font-weight: var(--fw-medium, 500); }
.row-status.ok { background: rgba(22, 163, 74, 0.1); color: var(--diff-add); }
.row-status.warn { background: rgba(217, 119, 6, 0.12); color: var(--diff-pending); }

.activity-list { display: flex; flex-direction: column; }
.activity-row { display: flex; align-items: center; gap: 10px; padding: var(--row-pad-y, 8px) 8px; border-top: 1px solid var(--line-soft); font-size: var(--fs-body, 12.5px); }
.activity-row:first-child { border-top: 0; }
.activity-time { flex: 0 0 44px; color: var(--faint); font-size: var(--fs-meta, 11px); }
.activity-message { min-width: 0; flex: 1; overflow: hidden; color: var(--muted); text-overflow: ellipsis; white-space: nowrap; }
.activity-message b { margin-right: 5px; color: var(--ink); font-weight: var(--fw-semi, 650); }
.activity-tag { flex: 0 0 auto; padding: 2px 6px; border-radius: 4px; background: var(--line-soft); color: var(--muted); font-size: var(--fs-meta, 11px); font-weight: var(--fw-medium, 500); }
.activity-tag.conflict { background: rgba(217, 119, 6, 0.12); color: var(--diff-pending); }

@media (max-width: 900px) {
  .workspace-hero { grid-template-columns: 1fr; }.hero-copy { padding-bottom: 16px; }.graph-stage { min-height: 330px; }.node-enterprise { left: 5%; }.node-domain { left: 56%; }
  .home-columns { grid-template-columns: 1fr; gap: 8px; }
}
@media (max-width: 720px) {
  .cognitive-home { padding: 14px 16px 38px; }
  .home-head { align-items: flex-start; flex-direction: column; gap: 10px; }
  .home-summary { white-space: normal; }
  .workspace-hero { margin-top: 12px; }.hero-copy { padding: 28px 22px 10px; }.graph-stage { min-height: 300px; transform: scale(.94); transform-origin: top center; margin-bottom: -18px; }.node-project { left: 29%; }.graph-caption { display: none; }
}
</style>
