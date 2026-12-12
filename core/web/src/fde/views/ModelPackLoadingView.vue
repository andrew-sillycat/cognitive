<template>
  <section class="mpl-page">
    <CognitivePageHeader :title="t('cognitive.nav.modelPackLoading')" :subtitle="t('cognitive.modelPackLoading.headerSubtitle')" />

    <!-- 当前装载状态条 -->
    <div class="active-bar">
      <ServiceGapState
        v-if="activeResult.state !== ServiceStateEnum.Ready"
        :state="activeResult.state"
        :message="activeResult.message"
        @retry="loadActive" />
      <template v-else-if="activeResult.data">
        <div class="active-bar-main">
          <span class="ab-label">{{ t('cognitive.modelPackLoading.active') }}</span>
          <span class="ab-name">{{ activeResult.data.name }}<span class="ab-ver">v{{ activeResult.data.version }}</span></span>
          <span class="ab-badge">{{ t('cognitive.modelPackLoading.activeBadge') }}</span>
          <span class="ab-epoch">{{ activeResult.data.metamodel_epoch }}</span>
        </div>
        <div class="active-bar-stats">
          {{ t('cognitive.modelPackLoading.activeStats', {
            entities: dashIfNull(activeResult.data.stats.entities),
            relations: dashIfNull(activeResult.data.stats.relations),
            rules: dashIfNull(activeResult.data.stats.rules),
            orchestrations: dashIfNull(activeResult.data.stats.orchestrations),
            journeys: dashIfNull(activeResult.data.stats.journeys),
            analysis_specs: dashIfNull(activeResult.data.stats.analysis_specs),
            metric_specs: dashIfNull(activeResult.data.stats.metric_specs),
            workflows: dashIfNull(activeResult.data.stats.workflows)
          }) }}
        </div>
      </template>
      <div v-else class="active-bar-empty">{{ t('cognitive.modelPackLoading.noActive') }}</div>
    </div>

    <!-- 01 导入 / 导出 -->
    <div class="zone">
      <div class="zone-head">
        <span class="zone-no">01</span>
        <span class="zone-title">{{ t('cognitive.modelPackLoading.zoneImportExport') }}</span>
      </div>
      <div class="io-grid">
        <!-- 导入 -->
        <div class="io-card">
          <div class="io-card-title">{{ t('cognitive.modelPackLoading.importTitle') }}</div>
          <div class="io-card-desc">{{ t('cognitive.modelPackLoading.importDesc') }}</div>
          <div
            class="dropzone"
            :class="{ dragging: isDragging }"
            @dragover.prevent="isDragging = true"
            @dragleave.prevent="isDragging = false"
            @drop.prevent="onDrop">
            <div class="dz-main">{{ t('cognitive.modelPackLoading.importDropzoneMain') }}</div>
            <div class="dz-sub">{{ t('cognitive.modelPackLoading.importDropzoneSub') }}</div>
            <input
              ref="fileInputEl"
              type="file"
              accept=".zip"
              class="dz-input"
              @change="onFilePicked" />
            <NButton size="small" secondary @click="triggerFilePick">{{ t('cognitive.modelPackLoading.selectZip') }}</NButton>
          </div>
          <div class="path-row">
            <span class="path-label">{{ t('cognitive.modelPackLoading.importPathLabel') }}</span>
            <NInput
              v-model:value="importPath"
              size="small"
              :placeholder="t('cognitive.modelPackLoading.importPathPlaceholder')"
              @keyup.enter="onImportPath" />
            <NButton size="small" type="primary" :loading="importing" :disabled="!importPath.trim()" @click="onImportPath">
              {{ t('cognitive.modelPackLoading.importBtn') }}
            </NButton>
          </div>
        </div>
        <!-- 导出 -->
        <div class="io-card">
          <div class="io-card-title">{{ t('cognitive.modelPackLoading.exportTitle') }}</div>
          <div class="io-card-desc">{{ t('cognitive.modelPackLoading.exportDesc') }}</div>
          <div class="export-row">
            <span class="export-label">{{ t('cognitive.modelPackLoading.exportSelectLabel') }}</span>
            <NSelect
              v-model:value="exportPackId"
              size="small"
              :options="exportOptions"
              :placeholder="t('cognitive.modelPackLoading.exportSelectPlaceholder')" />
          </div>
          <div class="export-row">
            <span class="export-label">{{ t('cognitive.modelPackLoading.exportScopeLabel') }}</span>
            <NRadioGroup v-model:value="exportScope">
              <NRadio :value="ExportScopeEnum.Full">{{ t('cognitive.modelPackLoading.exportScopeFull') }}</NRadio>
              <NRadio :value="ExportScopeEnum.Declarative">{{ t('cognitive.modelPackLoading.exportScopeDeclarative') }}</NRadio>
              <NRadio :value="ExportScopeEnum.Manifest">{{ t('cognitive.modelPackLoading.exportScopeManifest') }}</NRadio>
            </NRadioGroup>
          </div>
          <div class="export-actions">
            <NButton size="small" type="primary" :loading="exporting" :disabled="!exportPackId" @click="onExport">
              {{ t('cognitive.modelPackLoading.exportBtn') }}
            </NButton>
            <span class="last-export">{{ lastExportLabel }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 02 换包测试 -->
    <div class="zone">
      <div class="zone-head">
        <span class="zone-no">02</span>
        <span class="zone-title">{{ t('cognitive.modelPackLoading.zoneSwitchTest') }}</span>
      </div>
      <ServiceGapState
        v-if="listResult.state !== ServiceStateEnum.Ready"
        :state="listResult.state"
        :message="listResult.message"
        @retry="loadList" />
      <template v-else>
        <NEmpty
          v-if="!listResult.data || !listResult.data.items.length"
          :description="t('cognitive.businessTwin.service.emptyDescription')" />
        <div v-else class="switch-table">
          <div class="st-head">
            <span class="st-col st-col-pack">{{ t('cognitive.modelPackLoading.packCol') }}</span>
            <span class="st-col st-col-epoch">{{ t('cognitive.modelPackLoading.epochCol') }}</span>
            <span class="st-col st-col-status">{{ t('cognitive.modelPackLoading.loadStatusCol') }}</span>
            <span class="st-col st-col-stats">{{ t('cognitive.modelPackLoading.statsCol') }}</span>
            <span class="st-col st-col-ops"></span>
          </div>
          <div
            v-for="pack in packPage.items"
            :key="pack.id"
            :class="['st-row', { current: isCurrentPack(pack.id) }]">
            <span class="st-col st-col-pack">
              <span class="pack-name">{{ pack.name }}</span>
              <span class="pack-ver">v{{ pack.version }}</span>
            </span>
            <span class="st-col st-col-epoch">{{ pack.metamodel_epoch }}</span>
            <span class="st-col st-col-status">
              <span :class="['load-tag', loadTagClass(pack.load_status)]">
                {{ loadStatusLabel(pack) }}
              </span>
            </span>
            <span class="st-col st-col-stats">
              {{ dashIfNull(pack.stats.entities) }} / {{ dashIfNull(pack.stats.journeys) }} / {{ dashIfNull(pack.stats.analysis_specs) }} / {{ dashIfNull(pack.stats.metric_specs) }} / {{ dashIfNull(pack.stats.workflows) }}
            </span>
            <span class="st-col st-col-ops">
              <NButton
                v-if="pack.load_status !== LoadStatusEnum.Unloadable"
                size="tiny"
                :type="isCurrentPack(pack.id) ? 'default' : 'primary'"
                :disabled="isCurrentPack(pack.id)"
                @click="openSwitchModal(pack)">
                {{ isCurrentPack(pack.id) ? t('cognitive.modelPackLoading.currentBtn') : t('cognitive.modelPackLoading.switchBtn') }}
              </NButton>
              <NButton
                v-if="pack.load_status === LoadStatusEnum.Unloadable"
                size="tiny"
                type="error"
                ghost
                @click="openReasonModal(pack)">
                {{ t('cognitive.modelPackLoading.viewReasonBtn') }}
              </NButton>
            </span>
          </div>
        </div>

        <ListPagination v-bind="packPage.controls" label="本地模型包分页" />

        <!-- 核对清单 + diff -->
        <div class="verify-wrap">
          <div class="verify-col">
            <div class="verify-col-title">{{ t('cognitive.modelPackLoading.verifyTitle') }}</div>
            <ServiceGapState
              v-if="verifyResult.state !== ServiceStateEnum.Ready && verifyResult.state !== ServiceStateEnum.Empty"
              :state="verifyResult.state"
              :message="verifyResult.state === ServiceStateEnum.Error ? t('cognitive.modelPackLoading.verifyFail') : verifyResult.message" />
            <div v-else-if="!verifyResult.data || !verifyResult.data.items.length" class="verify-empty">
              {{ t('cognitive.modelPackLoading.verifyEmpty') }}
            </div>
            <div v-else class="verify-list">
              <div v-for="(item, i) in verifyPage.items" :key="verifyPage.offset + i" :class="['verify-item', verifyItemClass(item.status)]">
                <span class="verify-mark">{{ verifyItemMark(item.status) }}</span>
                <span class="verify-label">{{ item.item }}</span>
                <span v-if="item.detail" class="verify-detail">{{ item.detail }}</span>
              </div>
            </div>
            <ListPagination v-bind="verifyPage.controls" label="模型包校验结果分页" />
          </div>
          <div class="verify-col">
            <div class="verify-col-title">{{ t('cognitive.modelPackLoading.diffTitle') }}</div>
            <ServiceGapState
              v-if="diffResult.state !== ServiceStateEnum.Ready && diffResult.state !== ServiceStateEnum.Empty"
              :state="diffResult.state"
              :message="diffResult.state === ServiceStateEnum.Error ? t('cognitive.modelPackLoading.diffFail') : diffResult.message" />
            <div v-else-if="!diffResult.data || !diffResult.data.rows.length" class="verify-empty">
              {{ t('cognitive.modelPackLoading.diffEmpty') }}
            </div>
            <div v-else class="diff-table">
              <div class="dt-head">
                <span class="dt-col dt-dim">dimension</span>
                <span class="dt-col dt-from">from</span>
                <span class="dt-col dt-to">to</span>
              </div>
              <div v-for="(row, i) in diffPage.items" :key="diffPage.offset + i" class="dt-row">
                <span class="dt-col dt-dim">{{ row.dimension }}</span>
                <span :class="['dt-col', 'dt-from', diffCellClass(row.from_value, row.to_value)]">{{ dashIfNull(row.from_value) }}</span>
                <span :class="['dt-col', 'dt-to', diffCellClass(row.from_value, row.to_value)]">{{ dashIfNull(row.to_value) }}</span>
              </div>
            </div>
            <ListPagination v-bind="diffPage.controls" label="模型包差异结果分页" />
          </div>
        </div>
      </template>
    </div>

    <!-- 03 缓存兜底 -->
    <div class="zone">
      <div class="zone-head">
        <span class="zone-no">03</span>
        <span class="zone-title">{{ t('cognitive.modelPackLoading.zoneCacheFallback') }}</span>
      </div>
      <div class="cache-intro">{{ t('cognitive.modelPackLoading.cacheIntro') }}</div>
      <div class="cache-rows">
        <div class="cache-row">
          <div class="cache-row-text">
            <div class="cache-row-label">{{ t('cognitive.modelPackLoading.cacheOntologyLabel') }}</div>
            <div class="cache-row-desc">{{ t('cognitive.modelPackLoading.cacheOntologyDesc') }}</div>
          </div>
          <NButton size="small" :loading="resettingOntology" @click="onReset(CacheScopeEnum.Ontology)">{{ t('cognitive.modelPackLoading.resetBtn') }}</NButton>
        </div>
        <div class="cache-row">
          <div class="cache-row-text">
            <div class="cache-row-label">{{ t('cognitive.modelPackLoading.cacheCapabilityLabel') }}</div>
            <div class="cache-row-desc">{{ t('cognitive.modelPackLoading.cacheCapabilityDesc') }}</div>
          </div>
          <NButton size="small" :loading="resettingCapability" @click="onReset(CacheScopeEnum.Capability)">{{ t('cognitive.modelPackLoading.resetBtn') }}</NButton>
        </div>
        <div class="cache-row cache-row-all">
          <div class="cache-row-text">
            <div class="cache-row-label">{{ t('cognitive.modelPackLoading.cacheAllLabel') }}</div>
            <div class="cache-row-desc">{{ t('cognitive.modelPackLoading.cacheAllDesc') }}</div>
          </div>
          <NButton size="small" type="warning" :loading="resettingAll" @click="onReset(CacheScopeEnum.All)">{{ t('cognitive.modelPackLoading.resetBtn') }}</NButton>
        </div>
      </div>
      <div v-if="cacheStatusKey" class="cache-status">
        <span class="cache-status-label">{{ t('cognitive.modelPackLoading.cacheStatusLabel') }}</span>
        <span class="cache-status-value">{{ t(`cognitive.modelPackLoading.${cacheStatusKey}`) }}</span>
      </div>
    </div>

    <!-- 切换确认弹窗 -->
    <NModal
      v-model:show="switchModalShow"
      preset="dialog"
      :title="t('cognitive.modelPackLoading.switchModalTitle')"
      :positive-text="t('cognitive.modelPackLoading.switchConfirm')"
      :negative-text="t('cognitive.modelPackLoading.cancel')"
      :loading="switching"
      @positive-click="confirmSwitch">
      <div class="modal-body">
        <p>{{ t('cognitive.modelPackLoading.switchModalBody') }}</p>
        <p v-if="switchTarget" class="modal-target">
          <span class="modal-target-label">{{ t('cognitive.modelPackLoading.switchModalTarget') }}</span>
          <span class="modal-target-name">{{ switchTarget.name }} v{{ switchTarget.version }} · {{ switchTarget.metamodel_epoch }}</span>
        </p>
      </div>
    </NModal>

    <!-- 不可装载原因弹窗 -->
    <NModal
      v-model:show="reasonModalShow"
      preset="card"
      :title="t('cognitive.modelPackLoading.reasonModalTitle')"
      style="max-width: 520px;">
      <template v-if="reasonPack">
        <div v-if="reasonPack.reason" class="reason-text">{{ reasonPack.reason }}</div>
        <div v-if="reasonPack.gaps.length" class="reason-gaps">
          <div v-for="(g, i) in gapPage.items" :key="gapPage.offset + i" class="reason-gap">
            <span class="reason-gap-field">{{ g.field }}</span>
            <span class="reason-gap-reason">{{ g.reason }}</span>
          </div>
        </div>
        <ListPagination v-bind="gapPage.controls" label="模型包兼容性缺口分页" />
      </template>
    </NModal>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { t } from '@dintal/i18n'
import { createLogger } from '@dintal/common'
import { NButton, NEmpty, NInput, NModal, NRadio, NRadioGroup, NSelect, useMessage } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import ServiceGapState from '../components/ServiceGapState.vue'
import {
  diffPacks,
  exportPack,
  getActivePack,
  importPack,
  importPackZip,
  invalidateCache,
  listPacks,
  switchActivePack,
  verifyActivePack
} from '../api/modelPack.api'
import {
  ServiceStateEnum,
  CacheScopeEnum,
  ExportScopeEnum,
  LoadStatusEnum,
  VerifyItemStatusEnum,
  type ServiceResult,
  type CacheScope,
  type ExportScope,
  type ModelPackActiveContract,
  type ModelPackDiffContract,
  type ModelPackItemContract,
  type ModelPackListContract,
  type ModelPackVerifyResultContract
} from '../types'

const logger = createLogger('ModelPackLoading')
const message = useMessage()

// ── State ──────────────────────────────────────────────────────────────
const GAP_ACTIVE = { state: ServiceStateEnum.Gap, data: null, message: '' } as ServiceResult<ModelPackActiveContract>
const GAP_LIST = { state: ServiceStateEnum.Gap, data: null, message: '' } as ServiceResult<ModelPackListContract>
const GAP_VERIFY = { state: ServiceStateEnum.Gap, data: null, message: '' } as ServiceResult<ModelPackVerifyResultContract>
const GAP_DIFF = { state: ServiceStateEnum.Gap, data: null, message: '' } as ServiceResult<ModelPackDiffContract>

const activeResult = ref<ServiceResult<ModelPackActiveContract>>({ ...GAP_ACTIVE })
const listResult = ref<ServiceResult<ModelPackListContract>>({ ...GAP_LIST })
const packPage = useLocalList(() => listResult.value.data?.items ?? [], () => null)
const verifyResult = ref<ServiceResult<ModelPackVerifyResultContract>>({ ...GAP_VERIFY })
const diffResult = ref<ServiceResult<ModelPackDiffContract>>({ ...GAP_DIFF })

// 导入
const isDragging = ref(false)
const fileInputEl = ref<HTMLInputElement | null>(null)
const importPath = ref('')
const importing = ref(false)

// 导出
const exportPackId = ref<string | null>(null)
const exportScope = ref<ExportScope>(ExportScopeEnum.Full)
const exporting = ref(false)
const lastExportAt = ref<string | null>(null)

// 切换
const switchModalShow = ref(false)
const switchTarget = ref<ModelPackItemContract | null>(null)
const switching = ref(false)

// 原因
const reasonModalShow = ref(false)
const reasonPack = ref<ModelPackItemContract | null>(null)

const verifyPage = useLocalList(() => verifyResult.value.data?.items ?? [], () => activeResult.value.data?.id)
const diffPage = useLocalList(() => diffResult.value.data?.rows ?? [], () => diffResult.value.data)
const gapPage = useLocalList(() => reasonPack.value?.gaps ?? [], () => reasonPack.value?.id)

// 缓存复位
const resettingOntology = ref(false)
const resettingCapability = ref(false)
const resettingAll = ref(false)
const cacheStatusKey = ref<string>('')

// ── Derived ─────────────────────────────────────────────────────────────
const exportOptions = computed(() => {
  if (listResult.value.state !== ServiceStateEnum.Ready || !listResult.value.data) return []
  return listResult.value.data.items.map(p => ({ label: `${p.name} v${p.version}`, value: p.id }))
})

const lastExportLabel = computed(() => {
  if (!lastExportAt.value) return t('cognitive.modelPackLoading.lastExportNone')
  return `${t('cognitive.modelPackLoading.lastExport')} ${lastExportAt.value}`
})

function isCurrentPack(packId: string): boolean {
  return activeResult.value.state === ServiceStateEnum.Ready
    && !!activeResult.value.data
    && activeResult.value.data.id === packId
}

// ── Helpers ─────────────────────────────────────────────────────────────
function dashIfNull(v: string | number | null): string {
  if (v === null || v === undefined || v === '') return t('cognitive.modelPackLoading.activeStatsDash')
  return String(v)
}

function loadTagClass(status: string): string {
  if (status === LoadStatusEnum.NativeCompatible) return 'native'
  if (status === LoadStatusEnum.Converted) return 'converted'
  return 'unloadable'
}

function loadStatusLabel(pack: ModelPackItemContract): string {
  if (pack.load_status === LoadStatusEnum.NativeCompatible) return t('cognitive.modelPackLoading.loadStatusNative')
  if (pack.load_status === LoadStatusEnum.Converted) return t('cognitive.modelPackLoading.loadStatusConverted', { n: pack.gaps.length })
  return t('cognitive.modelPackLoading.loadStatusUnloadable')
}

function verifyItemClass(status: string): string {
  if (status === VerifyItemStatusEnum.Pass) return 'pass'
  if (status === VerifyItemStatusEnum.Fail) return 'fail'
  return 'wait'
}

function verifyItemMark(status: string): string {
  if (status === VerifyItemStatusEnum.Pass) return '✓'
  if (status === VerifyItemStatusEnum.Fail) return '✗'
  return '○'
}

function diffCellClass(from: string | null, to: string | null): string {
  if (from === null && to !== null) return 'diff-add'
  if (from !== null && to === null) return 'diff-del'
  return 'diff-keep'
}

// ── Data loaders ────────────────────────────────────────────────────────
async function loadActive() {
  activeResult.value = await getActivePack()
  logger.info('active pack loaded', { state: activeResult.value.state })
}

async function loadList() {
  listResult.value = await listPacks()
  logger.info('pack list loaded', { state: listResult.value.state, total: listResult.value.data?.total })
}

async function loadVerify() {
  verifyResult.value = await verifyActivePack()
  logger.info('verify loaded', { state: verifyResult.value.state })
}

async function loadDiff(targetId?: string) {
  const active = activeResult.value
  // diff 需要 from=当前 active、to=目标包 两个 id；缺任一则留空，不编造。
  if (active.state !== ServiceStateEnum.Ready || !active.data || !targetId || targetId === active.data.id) {
    diffResult.value = { ...GAP_DIFF }
    return
  }
  diffResult.value = await diffPacks(active.data.id, targetId)
  logger.info('diff loaded', { state: diffResult.value.state, from: active.data.id, to: targetId })
}

// ── 导入 ────────────────────────────────────────────────────────────────
function triggerFilePick() {
  fileInputEl.value?.click()
}

function onFilePicked(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) void doImportZip(file)
  input.value = ''
}

function onDrop(e: DragEvent) {
  isDragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) void doImportZip(file)
}

async function doImportZip(file: File) {
  importing.value = true
  try {
    const res = await importPackZip(file)
    if (res.state === ServiceStateEnum.Ready) {
      message.success(t('cognitive.modelPackLoading.importSuccess'))
      await loadList()
    } else if (res.state === ServiceStateEnum.Gap) {
      message.warning(t('cognitive.businessTwin.service.gapDescription'))
    } else if (res.state === ServiceStateEnum.Error) {
      message.error(`${t('cognitive.modelPackLoading.importFail')}: ${res.message}`)
    } else {
      message.error(t('cognitive.modelPackLoading.importFail'))
    }
  } catch (err) {
    logger.error('import zip failed', err)
    message.error(t('cognitive.modelPackLoading.importFail'))
  } finally {
    importing.value = false
  }
}

async function onImportPath() {
  const path = importPath.value.trim()
  if (!path || importing.value) return
  importing.value = true
  try {
    const res = await importPack({ path })
    if (res.state === ServiceStateEnum.Ready) {
      message.success(t('cognitive.modelPackLoading.importSuccess'))
      importPath.value = ''
      await loadList()
    } else if (res.state === ServiceStateEnum.Gap) {
      message.warning(t('cognitive.businessTwin.service.gapDescription'))
    } else if (res.state === ServiceStateEnum.Error) {
      message.error(`${t('cognitive.modelPackLoading.importFail')}: ${res.message}`)
    } else {
      message.error(t('cognitive.modelPackLoading.importFail'))
    }
  } catch (err) {
    logger.error('import path failed', err)
    message.error(t('cognitive.modelPackLoading.importFail'))
  } finally {
    importing.value = false
  }
}

// ── 导出 ────────────────────────────────────────────────────────────────
async function onExport() {
  if (!exportPackId.value || exporting.value) return
  exporting.value = true
  try {
    const res = await exportPack(exportPackId.value, exportScope.value)
    if (res.state === ServiceStateEnum.Ready && res.data) {
      const blob = res.data
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `${exportPackId.value}.zip`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
      lastExportAt.value = new Date().toLocaleTimeString()
      message.success(t('cognitive.modelPackLoading.exportSuccess'))
    } else if (res.state === ServiceStateEnum.Gap) {
      message.warning(t('cognitive.businessTwin.service.gapDescription'))
    } else if (res.state === ServiceStateEnum.Error) {
      message.error(`${t('cognitive.modelPackLoading.exportFail')}: ${res.message}`)
    } else {
      message.error(t('cognitive.modelPackLoading.exportFail'))
    }
  } catch (err) {
    logger.error('export failed', err)
    message.error(t('cognitive.modelPackLoading.exportFail'))
  } finally {
    exporting.value = false
  }
}

// ── 切换 ────────────────────────────────────────────────────────────────
function openSwitchModal(pack: ModelPackItemContract) {
  switchTarget.value = pack
  switchModalShow.value = true
  void loadDiff(pack.id)
}

function openReasonModal(pack: ModelPackItemContract) {
  reasonPack.value = pack
  reasonModalShow.value = true
}

async function confirmSwitch() {
  if (!switchTarget.value || switching.value) return false
  switching.value = true
  try {
    const res = await switchActivePack({ pack_id: switchTarget.value.id })
    if (res.state === ServiceStateEnum.Ready) {
      message.success(t('cognitive.modelPackLoading.activeBadge'))
      await Promise.all([loadActive(), loadList(), loadVerify()])
      cacheStatusKey.value = 'cacheStatusDefault'
      return true
    }
    if (res.state === ServiceStateEnum.Gap) {
      message.warning(t('cognitive.businessTwin.service.gapDescription'))
    } else if (res.state === ServiceStateEnum.Error) {
      message.error(`${t('cognitive.modelPackLoading.verifyFail')}: ${res.message}`)
    } else {
      message.error(t('cognitive.modelPackLoading.verifyFail'))
    }
    return false
  } catch (err) {
    logger.error('switch failed', err)
    message.error(t('cognitive.modelPackLoading.verifyFail'))
    return false
  } finally {
    switching.value = false
  }
}

// ── 缓存复位 ────────────────────────────────────────────────────────────
async function onReset(scope: CacheScope) {
  const flagMap = {
    [CacheScopeEnum.Ontology]: resettingOntology,
    [CacheScopeEnum.Capability]: resettingCapability,
    [CacheScopeEnum.All]: resettingAll
  } as const
  const flag = flagMap[scope]
  if (flag.value) return
  flag.value = true
  try {
    const res = await invalidateCache({ scope })
    if (res.state === ServiceStateEnum.Ready) {
      const keyMap: Record<string, string> = {
        [CacheScopeEnum.Ontology]: 'cacheStatusOntology',
        [CacheScopeEnum.Capability]: 'cacheStatusCapability',
        [CacheScopeEnum.All]: 'cacheStatusAll'
      }
      cacheStatusKey.value = keyMap[scope] ?? 'cacheStatusDefault'
      message.success(t(`cognitive.modelPackLoading.${cacheStatusKey.value}`))
    } else if (res.state === ServiceStateEnum.Gap) {
      message.warning(t('cognitive.businessTwin.service.gapDescription'))
    } else if (res.state === ServiceStateEnum.Error) {
      message.error(`${t('cognitive.modelPackLoading.cacheResetFail')}: ${res.message}`)
    } else {
      message.error(t('cognitive.modelPackLoading.cacheResetFail'))
    }
  } catch (err) {
    logger.error('cache reset failed', err)
    message.error(t('cognitive.modelPackLoading.cacheResetFail'))
  } finally {
    flag.value = false
  }
}

// ── Init ────────────────────────────────────────────────────────────────
onMounted(async () => {
  await Promise.all([loadActive(), loadList()])
  await loadVerify()
  logger.info('mounted', { active: activeResult.value.state, list: listResult.value.state })
})
</script>

<style lang="scss" scoped>
.mpl-page {
  padding: var(--spacing-24) var(--spacing-32) var(--spacing-64);
  color: var(--color-text-primary);
}

/* 当前装载状态条 */
.active-bar {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  background: var(--color-bg-container);
  padding: var(--spacing-16) var(--spacing-20);
  margin-bottom: var(--spacing-24);
}
.active-bar-main {
  display: flex;
  align-items: center;
  gap: var(--spacing-12);
  flex-wrap: wrap;
}
.ab-label {
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-tertiary);
}
.ab-name {
  font-size: var(--font-size-16);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-primary);
}
.ab-ver {
  margin-left: var(--spacing-6);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-regular);
  color: var(--color-text-tertiary);
}
.ab-badge {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  padding: 2px var(--spacing-8);
  border-radius: var(--radius-full);
  background: color-mix(in srgb, var(--color-success) 12%, transparent);
  color: var(--color-success);
}
.ab-epoch {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-11);
  color: var(--color-info);
}
.active-bar-stats {
  margin-top: var(--spacing-8);
  font-size: var(--font-size-12);
  color: var(--color-text-secondary);
}
.active-bar-empty {
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
  font-style: italic;
}

/* Zone */
.zone {
  margin-bottom: var(--spacing-28);
}
.zone-head {
  display: flex;
  align-items: center;
  gap: var(--spacing-10);
  margin-bottom: var(--spacing-14);
}
.zone-no {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  color: var(--color-primary);
  padding: 2px var(--spacing-8);
  border-radius: var(--radius-xs);
  background: color-mix(in srgb, var(--color-primary) 8%, transparent);
}
.zone-title {
  font-size: var(--font-size-15);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

/* 01 导入导出 */
.io-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--spacing-16);
}
.io-card {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  background: var(--color-bg-container);
  padding: var(--spacing-16) var(--spacing-18);
}
.io-card-title {
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin-bottom: var(--spacing-4);
}
.io-card-desc {
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
  line-height: 1.5;
  margin-bottom: var(--spacing-12);
}
.dropzone {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--spacing-8);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--radius-md);
  padding: var(--spacing-20);
  text-align: center;
  transition: border-color 0.12s, background 0.12s;
  &.dragging {
    border-color: var(--color-primary);
    background: color-mix(in srgb, var(--color-primary) 4%, transparent);
  }
}
.dz-main {
  font-size: var(--font-size-13);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}
.dz-sub {
  font-size: var(--font-size-11);
  color: var(--color-text-tertiary);
}
.dz-input {
  display: none;
}
.path-row {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  margin-top: var(--spacing-12);
}
.path-label {
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
  white-space: nowrap;
}
.export-row {
  display: flex;
  align-items: center;
  gap: var(--spacing-12);
  margin-bottom: var(--spacing-12);
}
.export-label {
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
  white-space: nowrap;
  flex-shrink: 0;
}
.export-actions {
  display: flex;
  align-items: center;
  gap: var(--spacing-12);
  margin-top: var(--spacing-8);
}
.last-export {
  font-size: var(--font-size-11);
  color: var(--color-text-tertiary);
}

/* 02 换包表 */
.switch-table {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  background: var(--color-bg-container);
  overflow: hidden;
}
.st-head,
.st-row {
  display: grid;
  grid-template-columns: 2fr 1fr 1.3fr 1.4fr 1fr;
  align-items: center;
  gap: var(--spacing-8);
  padding: var(--spacing-10) var(--spacing-16);
}
.st-head {
  background: var(--color-bg-subtle);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.st-row {
  border-top: 1px solid var(--color-border-light);
  font-size: var(--font-size-12);
  &.current {
    background: color-mix(in srgb, var(--color-primary) 5%, transparent);
  }
}
.pack-name {
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}
.pack-ver {
  margin-left: var(--spacing-6);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-11);
  color: var(--color-text-tertiary);
}
.st-col-epoch {
  font-family: 'SF Mono', Menlo, monospace;
  color: var(--color-info);
}
.st-col-stats {
  font-family: 'SF Mono', Menlo, monospace;
  color: var(--color-text-secondary);
}
.load-tag {
  display: inline-block;
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  padding: 2px var(--spacing-8);
  border-radius: var(--radius-xs);
  &.native {
    background: color-mix(in srgb, var(--color-success) 10%, transparent);
    color: var(--color-success);
  }
  &.converted {
    background: color-mix(in srgb, var(--color-warning) 12%, transparent);
    color: var(--color-warning);
  }
  &.unloadable {
    background: color-mix(in srgb, var(--color-error) 10%, transparent);
    color: var(--color-error);
  }
}
.st-col-ops {
  display: flex;
  justify-content: flex-end;
  gap: var(--spacing-6);
}

/* 核对 + diff */
.verify-wrap {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--spacing-16);
  margin-top: var(--spacing-16);
}
.verify-col {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  background: var(--color-bg-container);
  padding: var(--spacing-14) var(--spacing-16);
}
.verify-col-title {
  font-size: var(--font-size-13);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin-bottom: var(--spacing-12);
}
.verify-empty {
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
}
.verify-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-8);
}
.verify-item {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  font-size: var(--font-size-12);
  &.pass .verify-mark { color: var(--color-success); }
  &.fail .verify-mark { color: var(--color-error); font-weight: var(--font-weight-bold); }
  &.wait .verify-mark { color: var(--color-text-tertiary); }
}
.verify-mark {
  font-family: 'SF Mono', Menlo, monospace;
  flex-shrink: 0;
}
.verify-label {
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}
.verify-detail {
  color: var(--color-text-tertiary);
  font-size: var(--font-size-11);
}

.diff-table {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xs);
  overflow: hidden;
}
.dt-head,
.dt-row {
  display: grid;
  grid-template-columns: 1.2fr 1fr 1fr;
  gap: var(--spacing-8);
  padding: var(--spacing-6) var(--spacing-10);
  font-size: var(--font-size-11);
}
.dt-head {
  background: var(--color-bg-subtle);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-tertiary);
  font-family: inherit;
}
.dt-row {
  border-top: 1px solid var(--color-border-light);
  font-family: 'SF Mono', Menlo, monospace;
}
.dt-dim {
  color: var(--color-text-secondary);
  font-family: inherit;
  font-weight: var(--font-weight-medium);
}
.dt-from,
.dt-to {
  color: var(--color-text-secondary);
  &.diff-add { color: var(--color-success); font-weight: var(--font-weight-bold); }
  &.diff-del { color: var(--color-error); font-weight: var(--font-weight-bold); text-decoration: line-through; }
  &.diff-keep { color: var(--color-text-tertiary); }
}

/* 03 缓存 */
.cache-intro {
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
  margin-bottom: var(--spacing-12);
}
.cache-rows {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-10);
}
.cache-row {
  display: flex;
  align-items: center;
  gap: var(--spacing-16);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-md);
  background: var(--color-bg-container);
  padding: var(--spacing-12) var(--spacing-16);
}
.cache-row-all {
  border-color: color-mix(in srgb, var(--color-warning) 40%, transparent);
  background: color-mix(in srgb, var(--color-warning) 4%, transparent);
}
.cache-row-text {
  flex: 1;
  min-width: 0;
}
.cache-row-label {
  font-size: var(--font-size-13);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}
.cache-row-desc {
  margin-top: 2px;
  font-size: var(--font-size-11);
  color: var(--color-text-tertiary);
  line-height: 1.5;
}
.cache-status {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  margin-top: var(--spacing-12);
  font-size: var(--font-size-12);
}
.cache-status-label {
  color: var(--color-text-tertiary);
}
.cache-status-value {
  color: var(--color-text-secondary);
  font-weight: var(--font-weight-medium);
}

/* 弹窗 */
.modal-body {
  font-size: var(--font-size-13);
  line-height: 1.6;
  color: var(--color-text-secondary);
}
.modal-target {
  margin-top: var(--spacing-10);
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
}
.modal-target-label {
  font-size: var(--font-size-12);
  color: var(--color-text-tertiary);
}
.modal-target-name {
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}
.reason-text {
  font-size: var(--font-size-13);
  color: var(--color-text-secondary);
  line-height: 1.6;
  margin-bottom: var(--spacing-12);
}
.reason-gaps {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-8);
}
.reason-gap {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--spacing-8) var(--spacing-10);
  border-radius: var(--radius-xs);
  background: var(--color-bg-subtle);
}
.reason-gap-field {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  color: var(--color-info);
}
.reason-gap-reason {
  font-size: var(--font-size-12);
  color: var(--color-text-secondary);
}

@media (max-width: 960px) {
  .io-grid,
  .verify-wrap {
    grid-template-columns: 1fr;
  }
  .st-head,
  .st-row {
    grid-template-columns: 1.5fr 1fr 1.2fr;
  }
  .st-col-stats,
  .st-col-ops {
    grid-column: 1 / -1;
  }
}
</style>
