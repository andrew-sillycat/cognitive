<template>
  <section class="collector-page">
    <a class="back-link" @click="router.push({ name: 'CognitiveDataSourceAccess' })">← 数据源接入</a>

    <div class="page-header">
      <h1>文件目录采集器 · {{ header.prefix }}</h1>
      <div class="hdr-meta">
        <span>桶 <b>{{ header.bucket }}</b></span>
        <span>前缀 <b>{{ header.prefix }}</b></span>
        <span>文件 <b>{{ header.totalFiles.toLocaleString() }}</b></span>
        <span>类型 <b>{{ header.fileTypes }}</b></span>
        <span v-if="header.locked">🔒 锁定目录</span>
      </div>
    </div>

    <div class="mode-tabs">
      <button :class="['mode-tab', { active: mode === CollectorModeEnum.Design }]" @click="mode = CollectorModeEnum.Design">⚙ 设计态 · 配规则</button>
      <button :class="['mode-tab', { active: mode === CollectorModeEnum.Run }]" @click="mode = CollectorModeEnum.Run">📊 执行态 · 治理 report</button>
      <span class="mode-hint">{{ mode === CollectorModeEnum.Design ? '建任务时配规则；保存后进执行态看 report。规则只在设计态改。' : '规则只读，改规则回设计态。状态树是 report：文件治理到哪了一目了然。' }}</span>
    </div>

    <template v-if="mode === CollectorModeEnum.Design">
      <CollectorDesignMode :config="config" @save="handleSave" @save-and-run="handleSaveAndRun" />
    </template>
    <template v-else>
      <CollectorRunMode :dashboard="dashboard" :files="files" :domains="dashboard.byDomain" @go-design="mode = CollectorModeEnum.Design" />
    </template>
  </section>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getCollectorConfig, getCollectorDashboard, getCollectorFiles, getCollectorHeader } from '../api/collector.mock'
import { CollectorModeEnum } from '../types'
import CollectorDesignMode from '../components/collector/CollectorDesignMode.vue'
import CollectorRunMode from '../components/collector/CollectorRunMode.vue'

const route = useRoute()
const router = useRouter()
const collectorId = (route.params.collectorId as string) || 'col-001'

const header = getCollectorHeader(collectorId)
const config = ref(getCollectorConfig(collectorId))
const dashboard = getCollectorDashboard(collectorId)
const files = getCollectorFiles(collectorId)

const initialMode = route.query.mode === 'run' ? CollectorModeEnum.Run : CollectorModeEnum.Design
const mode = ref(initialMode)

function handleSave() {
  // mock: no-op
}

function handleSaveAndRun() {
  mode.value = CollectorModeEnum.Run
}
</script>

<style lang="scss" scoped>
.collector-page {
  padding: var(--spacing-24) var(--spacing-32) var(--spacing-48);
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--graph);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  margin-bottom: var(--spacing-20);
  cursor: pointer;

  &:hover {
    text-decoration: underline;
  }
}

.page-header {
  margin-bottom: var(--spacing-20);

  h1 {
    font-family: system-ui, sans-serif;
    font-size: 22px;
    color: var(--ink);
    margin: 0 0 var(--spacing-8);
  }
}

.hdr-meta {
  display: flex;
  gap: 22px;
  flex-wrap: wrap;
  font-size: var(--font-size-12);
  color: var(--muted);

  b {
    color: var(--ink);
    font-weight: var(--font-weight-bold);
  }
}

.mode-tabs {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  margin-bottom: var(--spacing-16);
  border-bottom: 1px solid var(--line);
  padding-bottom: var(--spacing-12);
}

.mode-tab {
  padding: var(--spacing-8) var(--spacing-16);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  color: var(--muted);
  background: none;
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  cursor: pointer;
  font-family: inherit;

  &:hover {
    color: var(--ink);
  }

  &.active {
    color: var(--graph);
    background: rgba(181, 122, 78, 0.1);
    border-color: rgba(181, 122, 78, 0.3);
  }
}

.mode-hint {
  margin-left: var(--spacing-12);
  font-size: var(--font-size-10);
  color: var(--faint);
}
</style>
