<template>
  <section class="cognitive-home">
    <header class="home-head">
      <div class="home-head-title">
        <h1>工作总览</h1>
        <span v-if="!factoryLoading" class="home-summary">{{ factoryProjects.length }} 个项目 · {{ pendingReviewCount }} 个待评审</span>
      </div>
      <router-link class="home-primary" :to="{ name: 'CognitiveProjects' }">项目空间 →</router-link>
    </header>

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
import { getFactoryWorkspaceJourney, getFactoryWorkspaceReview, listFactoryWorkspaceBuildTasks, listFactoryWorkspaceReleases, listFactoryWorkspaceRuns, listFactoryWorkspaces, type FactoryBuildTask, type FactoryReleaseRecord, type FactoryReviewState, type FactoryRuntimeRunRecord, type FactoryWorkspaceJourney, type FactoryWorkspaceRecord } from '../api/factoryWorkspace.api'
import { BackendStateEnum } from '../types'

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
  runs: FactoryRuntimeRunRecord[]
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
    if (project.runs.some(run => ['failed', 'error', 'blocked'].includes(run.status))) {
      items.push({ id: `${project.workspace.id}:runtime`, title: `交付需关注：${project.workspace.name}`, detail: '外部 Harness 返回了失败或阻塞反馈，需要回到项目空间修订语义资产。', symbol: '↻', tone: 'delete', to: { name: 'CognitiveFactoryWorkbench', query } })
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
    if (res.state === BackendStateEnum.Ready && res.data) {
      activities.value = res.data.activities || []
    }
  } catch { /* overview is allowed to degrade to explicit empty states */ }
  try {
    const projects = await projectsPromise
    if (projects.state === BackendStateEnum.Ready && projects.data) {
      factoryProjects.value = await Promise.all(projects.data.map(async workspace => {
        const [journey, review, releases, runs, tasks] = await Promise.all([
          getFactoryWorkspaceJourney(workspace.id),
          getFactoryWorkspaceReview(workspace.id),
          listFactoryWorkspaceReleases(workspace.id),
          listFactoryWorkspaceRuns(workspace.id),
          listFactoryWorkspaceBuildTasks(workspace.id)
        ])
        return {
          workspace,
          journey: journey.state === BackendStateEnum.Ready ? journey.data || undefined : undefined,
          review: review.state === BackendStateEnum.Ready ? review.data || undefined : undefined,
          releases: releases.state === BackendStateEnum.Ready && releases.data ? releases.data : [],
          runs: runs.state === BackendStateEnum.Ready && runs.data ? runs.data : [],
          buildTasks: tasks.state === BackendStateEnum.Ready && tasks.data ? tasks.data : []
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
.home-head-title h1 { margin: 0; color: var(--ink); font-size: var(--fs-page-title, 16px); font-weight: var(--fw-bold, 700); letter-spacing: -0.01em; }
.home-summary { color: var(--faint); font-size: var(--fs-meta, 11px); white-space: nowrap; }
.home-primary { display: inline-flex; align-items: center; gap: 6px; padding: 6px 11px; border-radius: 6px; background: var(--graph); color: #fff; font-size: var(--fs-meta, 11px); font-weight: var(--fw-semi, 650); text-decoration: none; white-space: nowrap; }
.home-primary:hover { opacity: 0.92; }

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
  .home-columns { grid-template-columns: 1fr; gap: 8px; }
}
@media (max-width: 720px) {
  .cognitive-home { padding: 14px 16px 38px; }
  .home-head { align-items: flex-start; flex-direction: column; gap: 10px; }
  .home-summary { white-space: normal; }
}
</style>
