<template>
  <section class="ds-workbench">
    <header class="wb-header">
      <div class="wb-heading">
        <h1>{{ t('cognitive.nav.shell.dataSourceWorkbench') }}</h1>
        <p>接入、采集调度与元数据画像三段合一，同一数据源上下文内切换，不再拆成平级导航。</p>
      </div>
      <div class="wb-context" :class="{ scoped: !!activeDatasourceId }">
        <span class="ctx-label">当前数据源</span>
        <code v-if="activeDatasourceId">{{ activeDatasourceId }}</code>
        <span v-else class="ctx-all">全部数据源</span>
        <button v-if="activeDatasourceId" type="button" class="ctx-clear" title="清除数据源范围" @click="clearDatasource">清除</button>
      </div>
    </header>

    <nav class="wb-segments" role="tablist" aria-label="数据源工作台分段">
      <button
        v-for="seg in segments"
        :key="seg.key"
        type="button"
        role="tab"
        :aria-selected="activeSegment === seg.key"
        :class="{ active: activeSegment === seg.key }"
        @click="switchSegment(seg.key)">
        <b>{{ seg.label }}</b>
        <small>{{ seg.hint }}</small>
      </button>
    </nav>

    <div class="wb-body">
      <MetamodelBaseView v-if="activeSegment === DataSourceWorkbenchSegmentEnum.Connect" :key="`connect-${activeDatasourceId}`" />
      <CollectionScheduleView v-else-if="activeSegment === DataSourceWorkbenchSegmentEnum.Schedule" :key="`schedule-${activeDatasourceId}`" />
      <MetaGovernanceView v-else-if="activeSegment === DataSourceWorkbenchSegmentEnum.Profile" :key="`profile-${activeDatasourceId}`" />
      <DatasetCatalogView v-else :key="`datasets-${activeDatasourceId}`" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { DataSourceWorkbenchSegmentEnum, type DataSourceWorkbenchSegment } from '../types'
import CollectionScheduleView from './CollectionScheduleView.vue'
import MetaGovernanceView from './MetaGovernanceView.vue'
import MetamodelBaseView from './MetamodelBaseView.vue'
import DatasetCatalogView from './DatasetCatalogView.vue'

const route = useRoute()
const router = useRouter()

const segments: Array<{ key: DataSourceWorkbenchSegment; label: string; hint: string }> = [
  { key: DataSourceWorkbenchSegmentEnum.Connect, label: '接入', hint: 'Connector / 凭据 / 扫描范围' },
  { key: DataSourceWorkbenchSegmentEnum.Schedule, label: '采集调度', hint: '采集→画像→入分类' },
  { key: DataSourceWorkbenchSegmentEnum.Profile, label: '元数据画像', hint: '实体字段 / 质量 / 血缘' },
  { key: DataSourceWorkbenchSegmentEnum.Datasets, label: '数据集', hint: '批次 / 版本 / 评测样例' }
]

// 三段共享同一 datasource_id 上下文（PRD §3.3 / AC-B2）；同时写 src 供画像段沿用既有过滤契约。
const activeDatasourceId = computed(() => {
  const raw = route.query.datasource_id ?? route.query.src
  return typeof raw === 'string' ? raw : ''
})

const activeSegment = computed<DataSourceWorkbenchSegment>(() => {
  const seg = route.query.seg
  if (seg === DataSourceWorkbenchSegmentEnum.Schedule || seg === DataSourceWorkbenchSegmentEnum.Profile || seg === DataSourceWorkbenchSegmentEnum.Datasets) return seg
  return DataSourceWorkbenchSegmentEnum.Connect
})

function switchSegment(seg: DataSourceWorkbenchSegment): void {
  if (seg === activeSegment.value) return
  const query: Record<string, string> = { ...(route.query as Record<string, string>), seg }
  // 保持 datasource_id 与 src 同步，切段不丢上下文。
  if (activeDatasourceId.value) {
    query.datasource_id = activeDatasourceId.value
    query.src = activeDatasourceId.value
  }
  void router.replace({ name: 'CognitiveDataSourceWorkbench', query })
}

function clearDatasource(): void {
  const query = { ...(route.query as Record<string, string>) }
  delete query.datasource_id
  delete query.src
  void router.replace({ name: 'CognitiveDataSourceWorkbench', query })
}
</script>

<style lang="scss" scoped>
.ds-workbench {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: 20px 28px 16px;
  color: var(--ink);
}
.wb-header { display: flex; align-items: flex-start; justify-content: space-between; gap: 20px; margin-bottom: 14px; }
.wb-header h1 { margin: 0 0 4px; color: var(--ink); font: 700 22px/1.2 system-ui, sans-serif; }
.wb-header p { max-width: 680px; margin: 0; color: var(--muted); font-size: 12.5px; line-height: 1.55; }
.wb-context { display: flex; align-items: center; gap: 8px; flex: 0 0 auto; padding: 8px 12px; border: 1px solid var(--line, #dce3e6); border-radius: 8px; background: var(--panel, #fff); }
.wb-context.scoped { border-color: rgba(37, 99, 235, 0.35); background: rgba(37, 99, 235, 0.06); }
.ctx-label { color: var(--muted); font-size: 11px; font-weight: 650; white-space: nowrap; }
.wb-context code { max-width: 220px; overflow: hidden; color: #2563EB; font-size: 11.5px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.ctx-all { color: var(--muted); font-size: 11.5px; }
.ctx-clear { padding: 2px 8px; border: 1px solid var(--line); border-radius: 5px; background: var(--panel); color: #2563EB; font-size: 11px; font-weight: 650; cursor: pointer; }
.ctx-clear:hover { border-color: #2563EB; }

.wb-segments { align-self: flex-start; display: inline-flex; gap: 3px; margin-bottom: 10px; padding: 4px; border: 1px solid var(--line, #E5E7EB); border-radius: 10px; background: rgba(148, 163, 184, 0.12); }
.wb-segments button { min-width: 150px; display: flex; flex-direction: column; align-items: flex-start; gap: 2px; padding: 7px 14px; border: 0; border-radius: 7px; background: transparent; color: var(--muted); text-align: left; cursor: pointer; transition: background 120ms ease, color 120ms ease; }
.wb-segments button b { font-size: 12.5px; font-weight: 700; }
.wb-segments button small { color: var(--muted); font-size: 11px; }
.wb-segments button:hover { background: var(--panel, #fff); color: var(--ink); }
.wb-segments button.active { background: var(--panel, #fff); color: #2563EB; }
.wb-segments button.active small { color: var(--muted); }

.wb-body { flex: 1; display: flex; flex-direction: column; margin: 0 -28px; }

@media (max-width: 720px) {
  .ds-workbench { padding: 16px 14px 8px; }
  .wb-header { flex-direction: column; }
  .wb-segments { display: grid; grid-template-columns: repeat(4, 1fr); width: 100%; }
  .wb-segments button { min-width: 0; align-items: center; text-align: center; padding: 7px 6px; }
  .wb-segments button small { display: none; }
  .wb-body { margin: 0 -14px; }
}
</style>
