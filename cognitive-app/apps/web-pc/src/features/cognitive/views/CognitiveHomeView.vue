<template>
  <section class="gov-home">
    <div class="page-head">
      <h1>{{ t('cognitive.home.title') }}</h1>
      <p class="page-sub">{{ t('cognitive.home.subtitle') }}</p>
    </div>

    <!-- Metrics -->
    <div class="metrics">
      <div class="metric">
        <div class="metric-num blue">{{ stats.objects }}</div>
        <div class="metric-label">{{ t('cognitive.home.metricObjects') }}</div>
      </div>
      <div class="metric">
        <div class="metric-num green">{{ stats.sourceRate }}</div>
        <div class="metric-label">{{ t('cognitive.home.metricSourceRate') }}</div>
      </div>
      <div class="metric">
        <div class="metric-num amber">{{ stats.pendingIngest }}</div>
        <div class="metric-label">{{ t('cognitive.home.metricPendingIngest') }}</div>
      </div>
      <div class="metric">
        <div class="metric-num purple">{{ stats.conflicts }}</div>
        <div class="metric-label">{{ t('cognitive.home.metricConflicts') }}</div>
      </div>
      <div class="metric">
        <div class="metric-num red">{{ stats.collectErrors }}</div>
        <div class="metric-label">{{ t('cognitive.home.metricCollectErrors') }}</div>
      </div>
    </div>

    <!-- Domain cards -->
    <div class="sec-title">{{ t('cognitive.home.sectionDomains') }}</div>
    <div class="domain-grid">
      <div class="domain-card">
        <div class="dc-head"><div class="dc-icon src">⛁</div><div class="dc-name">{{ t('cognitive.nav.dataWorld') }}</div></div>
        <div class="dc-desc">{{ t('cognitive.home.domainPrepDesc') }}</div>
        <div class="dc-stats">
          <div><b>{{ stats.sources }}</b>{{ t('cognitive.home.statSources') }}</div>
          <div><b>{{ stats.mappedFields }}</b>{{ t('cognitive.home.statMappedFields') }}</div>
          <div><b>{{ stats.pendingClassify }}</b>{{ t('cognitive.home.statPendingClassify') }}</div>
        </div>
        <div class="dc-links">
          <router-link class="dc-link" :to="{ name: 'CognitiveResourceCatalog' }">{{ t('cognitive.nav.shell.resourceCatalog') }}</router-link>
          <router-link class="dc-link" :to="{ name: 'CognitiveGlossary' }">{{ t('cognitive.nav.glossary') }}</router-link>
          <router-link class="dc-link" :to="{ name: 'CognitiveMetaGovernance' }">{{ t('cognitive.nav.metaGovernance') }}</router-link>
        </div>
      </div>
      <div class="domain-card">
        <div class="dc-head"><div class="dc-icon know">◈</div><div class="dc-name">{{ t('cognitive.nav.cognitiveWorld') }}</div></div>
        <div class="dc-desc">{{ t('cognitive.home.domainProcessDesc') }}</div>
        <div class="dc-stats">
          <div><b>{{ stats.objects }}</b>{{ t('cognitive.home.statObjects') }}</div>
          <div><b>{{ stats.relations }}</b>{{ t('cognitive.home.statRelations') }}</div>
          <div><b>{{ stats.rules }}</b>{{ t('cognitive.home.statRules') }}</div>
        </div>
        <div class="dc-links">
          <router-link class="dc-link" :to="{ name: 'CognitiveBusinessMap' }">{{ t('cognitive.nav.businessMap') }}</router-link>
          <router-link class="dc-link" :to="{ name: 'CognitiveLineage' }">{{ t('cognitive.nav.lineage') }}</router-link>
          <router-link class="dc-link" :to="{ name: 'CognitiveInstanceGraph' }">{{ t('cognitive.nav.instanceGraph') }}</router-link>
        </div>
      </div>
      <div class="domain-card">
        <div class="dc-head"><div class="dc-icon field">✦</div><div class="dc-name">{{ t('cognitive.nav.explorationWorld') }}</div></div>
        <div class="dc-desc">{{ t('cognitive.home.domainApplyDesc') }}</div>
        <div class="dc-stats">
          <div><b>{{ stats.capabilities }}</b>{{ t('cognitive.home.statCapabilities') }}</div>
          <div><b>{{ stats.skills }}</b>{{ t('cognitive.home.statSkills') }}</div>
          <div><b>{{ stats.scenes }}</b>{{ t('cognitive.home.statScenes') }}</div>
        </div>
        <div class="dc-links">
          <router-link class="dc-link" :to="{ name: 'CognitiveAgentChat' }">{{ t('cognitive.nav.agentChat') }}</router-link>
          <router-link class="dc-link" :to="{ name: 'CognitiveAiWorkbench' }">{{ t('cognitive.nav.aiWorkbench') }}</router-link>
          <router-link class="dc-link" :to="{ name: 'CognitiveCapabilityOrchestration' }">{{ t('cognitive.nav.capabilityOrchestration') }}</router-link>
        </div>
      </div>
    </div>

    <!-- 模型包管理 -->
    <div class="sec-title">{{ t('cognitive.home.sectionModelPack') }}</div>
    <router-link class="domain-card mp-card" :to="{ name: 'CognitiveModelPackLoading' }">
      <div class="dc-icon src mp-icon">📦</div>
      <div class="mp-body">
        <div class="dc-name">{{ t('cognitive.nav.modelPackLoading') }}</div>
        <div class="dc-desc mp-desc">{{ t('cognitive.home.modelPackDesc') }}</div>
      </div>
      <span class="mp-arrow">›</span>
    </router-link>

    <!-- Activity feed -->
    <div class="sec-title">{{ t('cognitive.home.sectionActivity') }}</div>
    <div v-if="activities.length" class="feed">
      <div v-for="(a, i) in activities" :key="i" class="feed-item">
        <span class="feed-time">{{ a.time }}</span>
        <span class="feed-actor">{{ a.actor }}</span>
        <span class="feed-msg">{{ a.message }}</span>
        <span :class="['feed-tag', a.tag]">{{ a.tagLabel }}</span>
      </div>
    </div>
    <div v-else class="feed-empty">{{ t('cognitive.home.noActivity') }}</div>

    <!-- Quick actions -->
    <div class="actions">
      <router-link class="act-btn primary" :to="{ name: 'CognitiveLineage' }">{{ t('cognitive.home.actIngest') }}</router-link>
      <router-link class="act-btn" :to="{ name: 'CognitiveMetaGovernance' }">{{ t('cognitive.home.actClassify') }}</router-link>
      <router-link class="act-btn" :to="{ name: 'CognitiveInstanceGraph' }">{{ t('cognitive.home.actConflict') }}</router-link>
      <router-link class="act-btn" :to="{ name: 'CognitiveBusinessMap' }">{{ t('cognitive.home.actGraph') }}</router-link>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { t } from '@dintal/i18n'
import { requestJson } from '../api/businessMap.api'
import { BackendStateEnum } from '../types'

interface GovStats {
  objects: number | string
  sourceRate: string
  pendingIngest: number | string
  conflicts: number | string
  collectErrors: number | string
  sources: number | string
  mappedFields: number | string
  pendingClassify: number | string
  relations: number | string
  rules: number | string
  capabilities: number | string
  skills: number | string
  scenes: number | string
}

interface ActivityItem {
  time: string
  actor: string
  message: string
  tag: string
  tagLabel: string
}

const stats = ref<GovStats>({
  objects: '—', sourceRate: '—', pendingIngest: '—', conflicts: '—', collectErrors: '—',
  sources: '—', mappedFields: '—', pendingClassify: '—',
  relations: '—', rules: '—', capabilities: '—', skills: '—', scenes: '—'
})

const activities = ref<ActivityItem[]>([])

onMounted(async () => {
  try {
    const res = await requestJson<{ stats: Partial<GovStats>; activities: ActivityItem[] }>('/api/cognitive/projections/governance-overview')
    if (res.state === BackendStateEnum.Ready && res.data) {
      const s = res.data.stats
      stats.value = { ...stats.value, ...s }
      activities.value = res.data.activities || []
    }
  } catch { /* Gap: overview API not ready yet */ }
})
</script>

<style lang="scss" scoped>
.gov-home {
  --ink: #2E2E2E;
  --muted: #7F8C8D;
  --paper: #FAF9F6;
  --panel: #FFFFFF;
  --line: #D8E1DC;
  --graph: #B57A4E;
  --gap: #E0944B;
  --purple: #A89B8C;
  --danger: #C76B5B;
  padding: 24px 28px 60px;
  color: var(--ink);
}

.page-head { margin-bottom: 24px; }
h1 { font-family: Georgia, serif; font-size: 28px; color: var(--graph); }
.page-sub { font-size: 13px; color: var(--muted); margin-top: 4px; line-height: 1.6; max-width: 700px; }

.metrics { display: grid; grid-template-columns: repeat(5, 1fr); gap: 12px; margin-bottom: 28px; }
.metric { background: var(--panel); border: 1px solid var(--line); border-radius: 12px; padding: 16px 14px; }
.metric-num { font-family: Georgia, serif; font-size: 26px; font-weight: 700; margin-bottom: 2px;
  &.blue { color: var(--graph); }
  &.green { color: var(--graph); }
  &.amber { color: var(--gap); }
  &.purple { color: var(--purple); }
  &.red { color: var(--danger); }
}
.metric-label { font-size: 11px; color: var(--muted); }

.sec-title { font-size: 13px; font-weight: 700; color: var(--muted); margin: 24px 0 12px; display: flex; align-items: center; gap: 8px;
  &::after { content: ''; flex: 1; height: 1px; background: var(--line); }
}

.domain-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 14px; margin-bottom: 28px; }
.domain-card { background: var(--panel); border: 1px solid var(--line); border-radius: 14px; padding: 18px; transition: 0.15s;
  &:hover { border-color: rgba(181, 122, 78, 0.4); }
}
.dc-head { display: flex; align-items: center; gap: 10px; margin-bottom: 10px; }
.dc-icon { width: 32px; height: 32px; border-radius: 9px; display: flex; align-items: center; justify-content: center; font-size: 16px; flex-shrink: 0;
  &.src { background: rgba(224, 148, 75, 0.12); color: #f59e0b; }
  &.know { background: rgba(181, 122, 78, 0.12); color: var(--graph); }
  &.field { background: rgba(168, 155, 140, 0.12); color: var(--purple); }
}
.dc-name { font-size: 15px; font-weight: 700; }
.dc-desc { font-size: 11px; color: var(--muted); line-height: 1.6; margin-bottom: 12px; }
.dc-stats { display: flex; gap: 14px; font-size: 11px; color: var(--muted);
  b { color: var(--ink); font-size: 14px; display: block; }
}
.dc-links { margin-top: 12px; display: flex; flex-wrap: wrap; gap: 6px; }
.dc-link { font-size: 11px; padding: 4px 10px; border-radius: 6px; background: rgba(181, 122, 78, 0.08); border: 1px solid rgba(181, 122, 78, 0.2); color: var(--graph); text-decoration: none; font-weight: 600; transition: 0.12s;
  &:hover { background: rgba(181, 122, 78, 0.16); }
}

.mp-card { text-decoration: none; display: flex; align-items: center; gap: 16px; max-width: 520px; margin-bottom: 28px; }
.mp-icon { width: 40px; height: 40px; font-size: 20px; }
.mp-body { flex: 1; }
.mp-desc { margin: 4px 0 0; }
.mp-arrow { font-size: 20px; color: var(--muted); }

.feed { display: grid; gap: 8px; }
.feed-item { display: flex; align-items: center; gap: 12px; padding: 10px 14px; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; font-size: 12px; }
.feed-time { color: var(--muted); min-width: 56px; font-size: 11px; }
.feed-actor { color: var(--graph); min-width: 60px; font-weight: 600; }
.feed-msg { color: var(--muted); flex: 1; }
.feed-tag { padding: 2px 8px; border-radius: 99px; font-size: 10px; font-weight: 700;
  &.ingest { background: rgba(181, 122, 78, 0.12); color: var(--graph); }
  &.conflict { background: rgba(224, 148, 75, 0.12); color: var(--gap); }
  &.model { background: rgba(181, 122, 78, 0.12); color: var(--graph); }
  &.govern { background: rgba(168, 155, 140, 0.12); color: var(--purple); }
}
.feed-empty { font-size: 12px; color: var(--muted); padding: 16px 0; }

.actions { display: flex; gap: 10px; flex-wrap: wrap; margin-top: 24px; }
.act-btn { padding: 9px 16px; border-radius: 8px; border: 1px solid var(--line); background: var(--panel); color: var(--ink); font-size: 12px; font-weight: 600; cursor: pointer; text-decoration: none; transition: 0.12s;
  &:hover { border-color: var(--graph); background: rgba(181, 122, 78, 0.08); }
  &.primary { background: var(--graph); border-color: var(--graph); color: #fff;
    &:hover { opacity: 0.9; }
  }
}

@media (max-width: 1100px) { .metrics { grid-template-columns: repeat(3, 1fr); } .domain-grid { grid-template-columns: 1fr; } }
</style>
