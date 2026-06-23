<template>
  <section class="mg-page">
    <CognitivePageHeader :title="t('cognitive.nav.metaGovernance')" :subtitle="t('cognitive.metadataGovernance.headerSubtitle')" />

    <!-- Source picker -->
    <div class="src-picker">
      <span class="src-picker-label">{{ t('cognitive.metadataGovernance.dataSource') }}</span>
      <span
        :class="['src-chip', { active: selectedSrc === 'all' }]"
        @click="setSrc('all')">
        <span class="src-chip-icon">◈</span>
        <span>{{ t('cognitive.metadataGovernance.allSources') }}</span>
        <span v-if="objectsResult.state === BackendStateEnum.Ready && objectsResult.data" class="src-chip-cnt">{{ allCount }}</span>
      </span>
      <template v-if="sourcesResult.state === BackendStateEnum.Ready && sourcesResult.data">
        <span
          v-for="src in sourcesResult.data.sources"
          :key="src.name"
          :class="['src-chip', { active: selectedSrc === src.id }]"
          @click="setSrc(src.id)">
          <span class="src-chip-icon">{{ srcIcon(src.category) }}</span>
          <span>{{ src.name }}</span>
          <span class="src-chip-cnt">{{ src.object_count }}</span>
          <span v-if="src.status === 'pending'" class="src-chip-dot" />
        </span>
      </template>
      <router-link :to="{ name: 'CognitiveMetamodel' }" class="src-back">{{ t('cognitive.metadataGovernance.backToDataCenter') }}</router-link>
    </div>

    <!-- Master-detail split -->
    <div class="entity-split">
      <!-- Left: object list -->
      <div class="entity-list">
        <BackendGapState
          v-if="objectsResult.state !== BackendStateEnum.Ready"
          :state="objectsResult.state"
          :message="objectsResult.message"
          @retry="loadObjects" />
        <template v-else>
          <NEmpty
            v-if="!objectsResult.data || !objectsResult.data.items.length"
            :description="t('cognitive.businessTwin.backend.emptyDescription')" />
          <div
            v-for="obj in objectsResult.data!.items"
            v-else
            :key="obj.id"
            :class="['entity-list-item', { active: selectedObjectId === obj.id, pending: !obj.biz }]"
            @click="selectObject(obj.id)">
            <span v-if="!obj.biz" class="eli-pending-badge">{{ t('cognitive.metadataGovernance.unnamed') }}</span>
            <div class="eli-raw">{{ srcIcon(obj.src_type) }} {{ obj.raw }}</div>
            <div :class="['eli-biz', { empty: !obj.biz }]">{{ obj.biz || t('cognitive.metadataGovernance.unnamed') }}</div>
            <div class="eli-meta">
              <span class="eli-fields">{{ obj.field_count }} {{ t('cognitive.metadataGovernance.fieldsUnit') }}</span>
              <div class="eli-bar"><div class="eli-bar-fill" :style="{ width: mappedPct(obj) + '%' }" /></div>
              <span class="eli-pct">{{ mappedPct(obj) }}%</span>
            </div>
          </div>
        </template>
      </div>

      <!-- Right: entity detail -->
      <div class="entity-detail">
        <template v-if="selectedObjectId">
          <BackendGapState
            v-if="entityDetailResult.state !== BackendStateEnum.Ready"
            :state="entityDetailResult.state"
            :message="entityDetailResult.message"
            @retry="loadEntity" />
          <template v-else-if="selectedObject && entityDetailResult.data">
            <!-- Header -->
            <div class="entity-detail-header">
              <div class="entity-detail-left">
                <div class="entity-detail-raw">{{ selectedObject.raw }} · {{ selectedObject.src }}</div>
                <div class="entity-detail-biz-input">
                  {{ selectedObject.biz || t('cognitive.metadataGovernance.unnamed') }}
                </div>
                <div class="entity-detail-badges">
                  <span :class="['fbadge', selectedObject.biz ? 'ok' : 'ai']">
                    {{ selectedObject.biz ? t('cognitive.metadataGovernance.named') : t('cognitive.metadataGovernance.unnamed') }}
                  </span>
                  <span class="fbadge neutral">
                    {{ t('cognitive.metadataGovernance.mappedBadge', { mapped: selectedObject.mapped_count, total: selectedObject.field_count }) }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Alias banner (read-only) -->
            <div class="alias-banner">
              <span class="alias-label">{{ t('cognitive.metadataGovernance.aliases') }}</span>
              <div v-if="selectedObject.aliases.length" class="alias-chips">
                <span v-for="alias in selectedObject.aliases" :key="alias" class="alias-chip">{{ alias }}</span>
              </div>
              <span v-else class="alias-empty">{{ t('cognitive.metadataGovernance.unnamed') }}</span>
            </div>

            <!-- Detail tabs -->
            <NTabs v-model:value="activeDetailTab" type="line" animated class="detail-tabs">
              <NTabPane :name="'fields'" :tab="t('cognitive.metadataGovernance.tabFieldDetail')">
                <NDataTable
                  v-if="entityDetailResult.data.fields.length"
                  :columns="fieldColumns"
                  :data="entityDetailResult.data.fields"
                  :bordered="false"
                  :single-line="false"
                  size="small"
                  :pagination="false" />
                <NEmpty v-else :description="t('cognitive.businessTwin.backend.emptyDescription')" />
              </NTabPane>
              <NTabPane :name="'preview'" :tab="t('cognitive.metadataGovernance.tabDataPreview')">
                <BackendGapState
                  v-if="!hasPreviewRows"
                  :state="BackendStateEnum.Gap"
                  :message="t('cognitive.metadataGovernance.profilingNotConnectedDesc')" />
                <div v-else class="preview-wrap">
                  <table class="preview-table">
                    <thead>
                      <tr>
                        <th class="preview-row-num">#</th>
                        <th v-for="key in previewKeys" :key="key" :title="key">{{ key }}</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(row, ri) in entityDetailResult.data.preview_rows" :key="ri">
                        <td class="preview-row-num">{{ ri + 1 }}</td>
                        <td v-for="key in previewKeys" :key="key">
                          <span v-if="row[key] === null || row[key] === '' || row[key] === undefined" class="preview-null">null</span>
                          <template v-else>{{ row[key] }}</template>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </NTabPane>
              <NTabPane :name="'profile'" :tab="t('cognitive.metadataGovernance.tabDataProfile')">
                <BackendGapState
                  :state="BackendStateEnum.Gap"
                  :message="t('cognitive.metadataGovernance.profilingNotConnectedDesc')" />
              </NTabPane>
            </NTabs>
          </template>
          <NEmpty v-else :description="t('cognitive.metadataGovernance.selectObjectHint')" />
        </template>
        <div v-else class="detail-empty-center">{{ t('cognitive.metadataGovernance.selectObjectHint') }}</div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { createLogger } from '@dintal/common'
import { NDataTable, NEmpty, NTabPane, NTabs, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { computed, h, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getMetadataGovernanceEntity, getMetadataGovernanceObjects, patchCognition } from '../api/metaGovernance.api'
import { getDatasourcesList } from '../api/businessMap.api'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import BackendGapState from '../components/BackendGapState.vue'
import {
  BackendStateEnum,
  MetadataSourceTypeEnum,
  SynonymSourceEnum,
  type BackendResult,
  type MetadataGovernanceField,
  type MetadataGovernanceObject,
  type MetadataGovernanceObjectsContract,
  type DatasourcesListContract,
  type MetadataGovernanceEntityDetail,
  type PatchCognitionRequest
} from '../types'

const logger = createLogger('MetaGovernance')
const message = useMessage()
const route = useRoute()
const router = useRouter()

// ── State ──────────────────────────────────────────────────────────────
const GAP_OBJECTS = { state: BackendStateEnum.Gap, data: null, message: '' } as BackendResult<MetadataGovernanceObjectsContract>
const GAP_DETAIL = { state: BackendStateEnum.Gap, data: null, message: '' } as BackendResult<MetadataGovernanceEntityDetail>
const GAP_SOURCES = { state: BackendStateEnum.Gap, data: null, message: '' } as BackendResult<DatasourcesListContract>

const objectsResult = ref<BackendResult<MetadataGovernanceObjectsContract>>({ ...GAP_OBJECTS })
const entityDetailResult = ref<BackendResult<MetadataGovernanceEntityDetail>>({ ...GAP_DETAIL })
const sourcesResult = ref<BackendResult<DatasourcesListContract>>({ ...GAP_SOURCES })
// selectedSrc holds datasource technical id (e.g. 'ds-ducha-01'), or 'all' for no filter.
// D7: ?src= receives datasource id, not display name (name/id match gap on backend).
const selectedSrc = ref<string>('all')
const selectedObjectId = ref<string | null>(null)
const patching = ref(false)

const activeDetailTab = ref<'fields' | 'preview' | 'profile'>('fields')

// ── Derived ────────────────────────────────────────────────────────────
const allCount = computed(() => {
  if (sourcesResult.value.state !== BackendStateEnum.Ready || !sourcesResult.value.data) return 0
  return sourcesResult.value.data.category_counts.all ?? sourcesResult.value.data.total ?? 0
})

const selectedObject = computed<MetadataGovernanceObject | null>(() => {
  if (objectsResult.value.state !== BackendStateEnum.Ready || !objectsResult.value.data) return null
  return objectsResult.value.data.items.find(o => o.id === selectedObjectId.value) ?? null
})

const hasPreviewRows = computed(() =>
  entityDetailResult.value.state === BackendStateEnum.Ready
  && !!entityDetailResult.value.data
  && entityDetailResult.value.data.preview_rows.length > 0
)

const previewKeys = computed<string[]>(() => {
  if (!hasPreviewRows.value || !entityDetailResult.value.data) return []
  return Object.keys(entityDetailResult.value.data.preview_rows[0] ?? {})
})

// ── Helpers ────────────────────────────────────────────────────────────
function srcIcon(type: string): string {
  switch (type) {
    case MetadataSourceTypeEnum.Db: return '🗄'
    case MetadataSourceTypeEnum.Api: return '🔌'
    case MetadataSourceTypeEnum.File: return '📁'
    case MetadataSourceTypeEnum.Mq: return '📨'
    case MetadataSourceTypeEnum.Upload: return '📤'
    default: return '◈'
  }
}

function mappedPct(o: MetadataGovernanceObject): number {
  return o.field_count ? Math.round((o.mapped_count / o.field_count) * 100) : 0
}

// ── Data loaders ───────────────────────────────────────────────────────
async function loadSources() {
  const res = await getDatasourcesList()
  sourcesResult.value = res
  logger.info('sources loaded', { state: res.state })
}

async function loadObjects(src?: string) {
  const effectiveSrc = src ?? selectedSrc.value
  const res = await getMetadataGovernanceObjects(effectiveSrc === 'all' ? undefined : effectiveSrc)
  objectsResult.value = res
  selectedObjectId.value = null
  entityDetailResult.value = { ...GAP_DETAIL }
  logger.info('objects loaded', { src: effectiveSrc, state: res.state })
  if (res.state === BackendStateEnum.Ready && res.data && res.data.items.length) {
    const first = res.data.items[0]
    if (first) selectObject(first.id)
  }
}

async function loadEntity() {
  if (!selectedObjectId.value) return
  const res = await getMetadataGovernanceEntity(selectedObjectId.value)
  entityDetailResult.value = res
  activeDetailTab.value = 'fields'
  logger.info('entity detail loaded', { id: selectedObjectId.value, state: res.state })
}

// ── Actions ────────────────────────────────────────────────────────────
// src: datasource technical id, or 'all'.
async function setSrc(src: string) {
  if (selectedSrc.value === src && objectsResult.value.state === BackendStateEnum.Ready) return
  selectedSrc.value = src
  await loadObjects(src)
}

async function selectObject(id: string) {
  selectedObjectId.value = id
  activeDetailTab.value = 'fields'
  await loadEntity()
}

// ── Field-level PATCH write (T8) ───────────────────────────────────────
async function patchField(field: MetadataGovernanceField, body: PatchCognitionRequest, successMsg: string) {
  if (!selectedObject.value || patching.value) return
  const entityType = selectedObject.value.id
  const key = field.name
  patching.value = true
  try {
    const res = await patchCognition(entityType, key, body)
    if (res.state === BackendStateEnum.Ready) {
      message.success(successMsg)
      await loadEntity()
    } else if (res.state === BackendStateEnum.Error) {
      message.error(`${t('cognitive.metadataGovernance.saveFailed')}: ${res.message}`)
    } else {
      message.error(t('cognitive.metadataGovernance.saveFailed'))
    }
  } catch (err) {
    logger.error('patch cognition failed', err)
    message.error(t('cognitive.metadataGovernance.saveFailed'))
  } finally {
    patching.value = false
  }
}

function onBizBlur(field: MetadataGovernanceField, value: string) {
  const next = value.trim()
  if (next === field.biz) return
  void patchField(field, { alias: next }, t('cognitive.metadataGovernance.saveBizSuccess'))
}

function onSynonymsBlur(field: MetadataGovernanceField, value: string) {
  const next = value.split(/[、,，]+/).map(s => s.trim()).filter(Boolean)
  const current = field.synonyms.filter(s => !s.locked).map(s => s.value)
  if (next.join(',') === current.join(',')) return
  void patchField(field, { synonyms: next }, t('cognitive.metadataGovernance.saveSynonymsSuccess'))
}

// ── NDataTable columns ─────────────────────────────────────────────────
const fieldColumns = computed<DataTableColumns<MetadataGovernanceField>>(() => [
  {
    title: t('cognitive.metadataGovernance.fieldName'),
    key: 'name',
    width: 150,
    render: (f) => h('span', { class: 'f-raw' }, f.name)
  },
  {
    title: t('cognitive.metadataGovernance.fieldBiz'),
    key: 'biz',
    width: 130,
    render: (f) =>
      h('input', {
        class: 'field-biz-input',
        value: f.biz,
        placeholder: t('cognitive.metadataGovernance.unnamed'),
        onBlur: (e: FocusEvent) => onBizBlur(f, (e.target as HTMLInputElement).value)
      })
  },
  {
    title: t('cognitive.metadataGovernance.fieldType'),
    key: 'type',
    width: 110,
    render: (f) => h('span', { class: 'f-type' }, f.type)
  },
  {
    title: t('cognitive.metadataGovernance.fieldMappedTo'),
    key: 'mapped_to',
    width: 160,
    render: (f) =>
      f.mapped_to
        ? h('span', { class: 'f-mapped' }, `→ ${f.mapped_to}`)
        : h('span', { class: 'f-unmapped' }, '○')
  },
  {
    title: t('cognitive.metadataGovernance.fieldSynonyms'),
    key: 'synonyms',
    render: (f) => {
      if (!f.synonyms.length) return h('span', { class: 'f-none' }, '—')
      const children: ReturnType<typeof h>[] = f.synonyms.map((s) =>
        h('span', {
          class: ['field-syn-chip', { locked: s.locked }],
          title: s.locked ? t('cognitive.metadataGovernance.governanceLocked') : ''
        }, s.value)
      )
      // editable ontology synonyms input
      const ontologySyns = f.synonyms.filter(s => s.source === SynonymSourceEnum.Ontology && !s.locked).map(s => s.value).join('、')
      children.push(
        h('input', {
          class: 'field-syn-input',
          value: ontologySyns,
          placeholder: t('cognitive.metadataGovernance.addSynonym'),
          onBlur: (e: FocusEvent) => onSynonymsBlur(f, (e.target as HTMLInputElement).value)
        })
      )
      return h('div', { class: 'field-syn-chips' }, children)
    }
  },
  {
    title: t('cognitive.metadataGovernance.fieldSample'),
    key: 'sample',
    width: 120,
    render: (f) => {
      const sample = f.top_vals[0]?.v ?? ''
      return h('span', { class: 'f-sample' }, sample || '—')
    }
  },
  {
    title: t('cognitive.metadataGovernance.fieldStatus'),
    key: 'status',
    width: 90,
    // D1: render raw status code, zero display mapping
    render: (f) => h('span', { class: ['fbadge', 'neutral'] }, f.status || '—')
  }
])

// ── Init ───────────────────────────────────────────────────────────────
onMounted(async () => {
  const srcParam = route.query.src as string | undefined
  if (srcParam) {
    selectedSrc.value = srcParam
  }
  await Promise.all([loadSources(), loadObjects(selectedSrc.value)])
  logger.info('mounted', { src: selectedSrc.value })
})

// expose for template retry wiring (router unused elsewhere; keep for future nav)
void router
</script>

<style lang="scss" scoped>
.mg-page {
  padding: var(--spacing-24) var(--spacing-32) var(--spacing-64);
  color: var(--color-text-primary);
}

/* Source picker */
.src-picker {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  margin-bottom: var(--spacing-18);
  flex-wrap: wrap;
}
.src-picker-label {
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-tertiary);
  white-space: nowrap;
}
.src-chip {
  display: flex;
  align-items: center;
  gap: var(--spacing-6);
  padding: var(--spacing-6) var(--spacing-12);
  border-radius: var(--radius-full);
  border: 1px solid var(--color-border-light);
  background: var(--color-bg-container);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-tertiary);
  cursor: pointer;
  transition: all 0.12s;
  white-space: nowrap;
  &:hover {
    border-color: var(--color-primary);
    color: var(--color-text-primary);
  }
  &.active {
    background: color-mix(in srgb, var(--color-primary) 8%, transparent);
    border-color: color-mix(in srgb, var(--color-primary) 30%, transparent);
    color: var(--color-primary);
  }
}
.src-chip-icon {
  font-size: var(--font-size-12);
}
.src-chip-cnt {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  padding: 1px var(--spacing-6);
  border-radius: var(--radius-full);
  background: var(--color-border-light);
  color: var(--color-text-tertiary);
}
.src-chip.active .src-chip-cnt {
  background: color-mix(in srgb, var(--color-primary) 12%, transparent);
  color: var(--color-primary);
}
.src-chip-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--color-warning);
  flex-shrink: 0;
}
.src-back {
  margin-left: auto;
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
  text-decoration: none;
  white-space: nowrap;
  &:hover {
    color: var(--color-primary);
  }
}

/* Master-detail split */
.entity-split {
  display: grid;
  grid-template-columns: 260px 1fr;
  gap: 0;
  min-height: 500px;
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  overflow: hidden;
  background: var(--color-bg-container);
}

/* Object list */
.entity-list {
  border-right: 1px solid var(--color-border-light);
  overflow-y: auto;
  max-height: calc(100vh - 280px);
  display: flex;
  flex-direction: column;
}
.entity-list-item {
  padding: var(--spacing-12) var(--spacing-14);
  cursor: pointer;
  border-bottom: 1px solid var(--color-border-light);
  transition: background 0.1s;
  position: relative;
  &:last-child {
    border-bottom: none;
  }
  &:hover {
    background: color-mix(in srgb, var(--color-primary) 4%, transparent);
  }
  &.active {
    background: color-mix(in srgb, var(--color-primary) 8%, transparent);
    &::before {
      content: '';
      position: absolute;
      left: 0;
      top: 0;
      bottom: 0;
      width: 3px;
      background: var(--color-primary);
    }
  }
}
.eli-pending-badge {
  position: absolute;
  top: 10px;
  right: 10px;
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  color: var(--color-warning);
  background: color-mix(in srgb, var(--color-warning) 12%, transparent);
  padding: 2px var(--spacing-6);
  border-radius: var(--radius-xs);
}
.eli-raw {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  color: var(--color-info);
  margin-bottom: 3px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.eli-biz {
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin-bottom: var(--spacing-6);
  &.empty {
    color: var(--color-warning);
    font-weight: var(--font-weight-regular);
    font-style: italic;
  }
}
.eli-meta {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
}
.eli-fields {
  font-size: var(--font-size-10);
  color: var(--color-text-tertiary);
  white-space: nowrap;
}
.eli-bar {
  flex: 1;
  height: 3px;
  border-radius: var(--radius-xs);
  background: var(--color-border-light);
  overflow: hidden;
}
.eli-bar-fill {
  height: 100%;
  border-radius: var(--radius-xs);
  background: var(--color-primary);
  transition: width 0.3s;
}
.eli-pct {
  font-size: var(--font-size-10);
  color: var(--color-text-tertiary);
  white-space: nowrap;
}

/* Entity detail */
.entity-detail {
  overflow-y: auto;
  max-height: calc(100vh - 280px);
  padding: var(--spacing-20) var(--spacing-22);
}
.detail-empty-center {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  min-height: 300px;
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
}

.entity-detail-header {
  display: flex;
  align-items: flex-start;
  gap: var(--spacing-12);
  margin-bottom: var(--spacing-16);
  padding-bottom: var(--spacing-14);
  border-bottom: 1px solid var(--color-border-light);
}
.entity-detail-left {
  flex: 1;
  min-width: 0;
}
.entity-detail-raw {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-11);
  color: var(--color-info);
  font-weight: var(--font-weight-bold);
  margin-bottom: var(--spacing-4);
}
.entity-detail-biz-input {
  display: block;
  width: 100%;
  font-size: var(--font-size-16);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-primary);
}
.entity-detail-badges {
  display: flex;
  gap: var(--spacing-6);
  flex-wrap: wrap;
  margin-top: var(--spacing-6);
}

/* Alias banner (read-only) */
.alias-banner {
  display: flex;
  align-items: center;
  gap: var(--spacing-10);
  margin-bottom: var(--spacing-12);
  padding: var(--spacing-8) var(--spacing-10);
  border-radius: var(--radius-md);
  background: color-mix(in srgb, var(--color-primary) 4%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-primary) 10%, transparent);
}
.alias-label {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  white-space: nowrap;
}
.alias-chips {
  display: flex;
  gap: var(--spacing-6);
  flex-wrap: wrap;
}
.alias-chip {
  font-size: var(--font-size-11);
  padding: 2px var(--spacing-8);
  border-radius: var(--radius-xs);
  background: var(--color-bg-base);
  color: var(--color-text-secondary);
  border: 1px solid var(--color-border-light);
}
.alias-empty {
  font-size: var(--font-size-11);
  color: var(--color-text-tertiary);
  font-style: italic;
}

/* Detail tabs */
.detail-tabs {
  margin-top: var(--spacing-4);
}

/* Field table cell styles (used via render) */
:deep(.f-raw) {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  color: var(--color-info);
}
:deep(.f-type) {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-10);
  color: var(--color-text-tertiary);
}
:deep(.f-mapped) {
  color: var(--color-primary);
  font-weight: var(--font-weight-bold);
}
:deep(.f-unmapped) {
  color: var(--color-text-tertiary);
}
:deep(.f-sample) {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-10);
  color: var(--color-info);
  max-width: 100px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}
:deep(.f-none) {
  font-size: var(--font-size-10);
  color: var(--color-text-tertiary);
}
:deep(.field-syn-chips) {
  display: flex;
  gap: var(--spacing-4);
  flex-wrap: wrap;
  align-items: center;
}
:deep(.field-syn-chip) {
  font-size: var(--font-size-10);
  padding: 1px var(--spacing-6);
  border-radius: var(--radius-xs);
  border: 1px solid color-mix(in srgb, var(--color-warning) 35%, transparent);
  color: var(--color-warning);
  background: color-mix(in srgb, var(--color-warning) 7%, transparent);
  white-space: nowrap;
  &.locked {
    border-color: var(--color-border-default);
    color: var(--color-text-tertiary);
    background: var(--color-bg-subtle);
    cursor: not-allowed;
  }
}
:deep(.field-syn-input) {
  border: 1px solid transparent;
  border-radius: var(--radius-xs);
  padding: 2px var(--spacing-6);
  font-size: var(--font-size-10);
  font-family: inherit;
  color: var(--color-text-primary);
  background: transparent;
  width: 120px;
  transition: all 0.12s;
  &:hover {
    border-color: var(--color-border-light);
    background: var(--color-bg-base);
  }
  &:focus {
    outline: none;
    border-color: var(--color-primary);
    background: var(--color-bg-base);
  }
  &::placeholder {
    color: var(--color-text-tertiary);
  }
}
:deep(.field-biz-input) {
  border: 1px solid transparent;
  border-radius: var(--radius-xs);
  padding: 3px var(--spacing-6);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-medium);
  font-family: inherit;
  color: var(--color-text-primary);
  background: transparent;
  width: 110px;
  transition: all 0.12s;
  &:hover {
    border-color: var(--color-border-light);
    background: var(--color-bg-base);
  }
  &:focus {
    outline: none;
    border-color: var(--color-primary);
    background: var(--color-bg-base);
  }
  &::placeholder {
    color: var(--color-warning);
    font-weight: var(--font-weight-regular);
    font-style: italic;
  }
}

/* fbadge */
:deep(.fbadge),
.fbadge {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  padding: 2px var(--spacing-6);
  border-radius: var(--radius-xs);
  display: inline-block;
  &.ok {
    background: color-mix(in srgb, var(--color-success) 10%, transparent);
    color: var(--color-success);
  }
  &.ai {
    background: color-mix(in srgb, var(--color-warning) 12%, transparent);
    color: var(--color-warning);
  }
  &.neutral {
    background: var(--color-border-light);
    color: var(--color-text-tertiary);
  }
}

/* Preview */
.preview-wrap {
  overflow-x: auto;
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-md);
  background: var(--color-bg-container);
}
.preview-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-11);
  font-family: 'SF Mono', Menlo, monospace;
  white-space: nowrap;
  th {
    padding: var(--spacing-6) var(--spacing-12);
    font-size: var(--font-size-10);
    font-weight: var(--font-weight-bold);
    color: var(--color-text-tertiary);
    background: var(--color-bg-subtle);
    border-bottom: 1px solid var(--color-border-light);
    text-align: left;
    font-family: inherit;
  }
  td {
    padding: var(--spacing-6) var(--spacing-12);
    border-bottom: 1px solid var(--color-border-light);
    color: var(--color-text-secondary);
  }
  tr:last-child td {
    border-bottom: none;
  }
}
.preview-row-num {
  color: var(--color-text-tertiary);
  font-size: var(--font-size-10);
  user-select: none;
  text-align: right;
  padding-right: var(--spacing-8);
}
.preview-null {
  color: var(--color-text-tertiary);
  font-style: italic;
  font-size: var(--font-size-10);
}

@media (max-width: 860px) {
  .entity-split {
    grid-template-columns: 1fr;
  }
  .entity-list {
    border-right: none;
    border-bottom: 1px solid var(--color-border-light);
    max-height: 200px;
  }
}
</style>
