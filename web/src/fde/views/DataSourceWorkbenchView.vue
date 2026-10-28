<template>
  <section class="ds-workbench">
    <header class="wb-header">
      <div class="wb-heading">
        <span class="wb-kicker">{{ t('cognitive.nav.shell.businessResources') }}</span>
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
.ds-workbench { min-height: 100vh; padding: 24px 32px 12px; color: var(--ink); }
.wb-header { display: flex; align-items: flex-start; justify-content: space-between; gap: 20px; margin-bottom: 14px; }
.wb-kicker { color: var(--source); font-size: 9px; font-weight: 900; letter-spacing: 0; }
.wb-header h1 { margin: 4px 0 3px; color: #3f5c6b; font: 700 26px/1.15 system-ui, sans-serif; }
.wb-header p { max-width: 680px; margin: 0; color: var(--muted); font-size: 12px; line-height: 1.6; }
.wb-context { display: flex; align-items: center; gap: 8px; flex: 0 0 auto; padding: 8px 12px; border: 1px solid #dce3e6; border-radius: 7px; background: rgba(255, 255, 255, .72); }
.wb-context.scoped { border-color: #cdbfa8; background: #fbf6ee; }
.ctx-label { color: var(--faint); font-size: 9px; font-weight: 900; white-space: nowrap; }
.wb-context code { max-width: 220px; overflow: hidden; color: #2563EB; font-size: 10px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.ctx-all { color: #7f8c92; font-size: 10px; }
.ctx-clear { padding: 2px 8px; border: 1px solid #ddd2c2; border-radius: 5px; background: #fff; color: #2563EB; font-size: 9px; font-weight: 800; cursor: pointer; }
.ctx-clear:hover { background: #EFF6FF; }

.wb-segments { display: inline-flex; gap: 2px; margin-bottom: 8px; padding: 4px; border: 1px solid #E5E7EB; border-radius: 9px; background: #F3F4F6; }
.wb-segments button { min-width: 150px; display: flex; flex-direction: column; align-items: flex-start; gap: 2px; padding: 7px 14px; border: 0; border-radius: 6px; background: transparent; color: #6B7280; text-align: left; cursor: pointer; transition: background 120ms ease, color 120ms ease; }
.wb-segments button b { font-size: 12px; font-weight: 850; }
.wb-segments button small { color: #9b948c; font-size: 8px; }
.wb-segments button:hover { background: #fff; color: #456b7d; }
.wb-segments button.active { background: #fff; color: #456b7d; box-shadow: 0 2px 8px rgba(55, 42, 31, .07); }
.wb-segments button.active small { color: #7d97a6; }

.wb-body { margin: 0 -32px; }

@media (max-width: 720px) {
  .ds-workbench { padding: 16px 14px 8px; }
  .wb-header { flex-direction: column; }
  .wb-segments { display: grid; grid-template-columns: repeat(4, 1fr); width: 100%; }
  .wb-segments button { min-width: 0; align-items: center; text-align: center; padding: 7px 6px; }
  .wb-segments button small { display: none; }
  .wb-body { margin: 0 -14px; }
}
</style>
