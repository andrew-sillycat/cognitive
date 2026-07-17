<template>
  <section class="schedule-page">
    <header class="page-header">
      <div>
        <h1>{{ t('cognitive.harvestSchedule.title') }}</h1>
        <p>{{ t('cognitive.harvestSchedule.subtitle') }}</p>
      </div>
    </header>

    <!-- 子页 tab -->
    <div class="sub-tabs">
      <button
        v-for="tab in subTabs"
        :key="tab.routeName"
        type="button"
        :class="['sub-tab', { active: activeSubTab === tab.routeName }]"
        @click="goSubTab(tab.routeName)">
        {{ t(tab.label) }}
      </button>
    </div>

    <!-- stats -->
    <section class="stats">
      <div class="stat"><strong>{{ stats.sources }}</strong>{{ t('cognitive.harvestSchedule.statSources') }}</div>
      <div class="stat good"><strong>{{ stats.enabled }}</strong>{{ t('cognitive.harvestSchedule.statEnabled') }}</div>
      <div class="stat"><strong>{{ stats.cron }}</strong>{{ t('cognitive.harvestSchedule.statCron') }}</div>
      <div class="stat warn"><strong>{{ stats.event_or_manual }}</strong>{{ t('cognitive.harvestSchedule.statEvent') }}</div>
      <div class="stat"><strong>{{ stats.today }}</strong>{{ t('cognitive.harvestSchedule.statToday') }}</div>
    </section>

    <!-- toolbar -->
    <div class="toolbar">
      <input v-model="searchQ" class="filter-input" :placeholder="t('cognitive.harvestSchedule.searchPlaceholder')">
      <span
        v-for="f in filterChips"
        :key="f.key"
        :class="['filter-chip', { active: filterF === f.key }]"
        @click="filterF = f.key">
        {{ t(f.label) }}
      </span>
      <span class="filter-count">{{ schedulesTotal }} {{ t('cognitive.glossary.totalCountSuffix') }}</span>
      <button class="btn primary sm" style="margin-left:auto" @click="openNewModal">{{ t('cognitive.harvestSchedule.newSchedule') }}</button>
    </div>

    <!-- table -->
    <div class="panel">
      <div class="panel-head">
        <div>
          <div class="panel-title">{{ t('cognitive.harvestSchedule.panelTitle') }}</div>
          <div class="panel-note">{{ t('cognitive.harvestSchedule.panelNote') }}</div>
        </div>
      </div>
      <div class="table-wrap">
        <table class="sched-table">
          <thead>
            <tr>
              <th style="width:20%">{{ t('cognitive.harvestSchedule.colSource') }}</th>
              <th style="width:14%">{{ t('cognitive.harvestSchedule.colTask') }}</th>
              <th style="width:10%">{{ t('cognitive.harvestSchedule.colMode') }}</th>
              <th style="width:16%">{{ t('cognitive.harvestSchedule.colCron') }}</th>
              <th style="width:9%">{{ t('cognitive.harvestSchedule.colIncr') }}</th>
              <th style="width:10%">{{ t('cognitive.harvestSchedule.colStatus') }}</th>
              <th style="width:11%">{{ t('cognitive.harvestSchedule.colNextRun') }}</th>
              <th style="width:15%;text-align:right">{{ t('cognitive.harvestSchedule.colOps') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in schedules" :key="s.id">
              <td>
                <div class="src-cell">
                  <span class="src-ico">{{ catIcon(resolveSrc(s).cat) }}</span>
                  <div>
                    <span class="src-name">{{ resolveSrc(s).name }}</span>
                    <span class="src-host">{{ resolveSrc(s).host }}{{ resolveSrc(s).db ? ' / ' + resolveSrc(s).db : '' }}</span>
                  </div>
                </div>
              </td>
              <td>
                <div class="task-name">{{ s.task_name }}</div>
                <span class="task-type">{{ s.task_type }}</span>
              </td>
              <td><span :class="['mode', s.mode]">{{ modeLabel(s.mode) }}</span></td>
              <td>
                <span v-if="s.mode === 'cron'" class="cron-val">{{ s.cron }}</span>
                <span v-else-if="s.mode === 'event'" class="event-val">{{ s.event_desc || s.event }}</span>
                <span v-else class="dash">—</span>
              </td>
              <td>
                <span v-if="s.incr" :class="['incr-tag', s.incr === 'full' ? 'full' : 'inc']">{{ s.incr === 'full' ? t('cognitive.harvestSchedule.incrFull') : t('cognitive.harvestSchedule.incrIncremental') }}</span>
                <span v-else class="dash">—</span>
              </td>
              <td>
                <div class="status-cell">
                  <span :class="['sdot', statusDot(s)]"></span>{{ statusText(s) }}
                </div>
              </td>
              <td><span class="next-cell">{{ s.next_run }}</span></td>
              <td>
                <div class="row-acts">
                  <button class="btn sm" :disabled="actingId === s.id" @click="runNow(s)">{{ t('cognitive.harvestSchedule.opsRun') }}</button>
                  <button class="btn sm" @click="openEditModal(s)">{{ t('cognitive.harvestSchedule.opsEdit') }}</button>
                  <button class="btn sm" :disabled="actingId === s.id" @click="toggleEnable(s)">{{ s.enabled ? t('cognitive.harvestSchedule.opsPause') : t('cognitive.harvestSchedule.opsEnable') }}</button>
                </div>
              </td>
            </tr>
            <tr v-if="!schedules.length">
              <td colspan="8" class="empty-row">
                <div v-if="schedulesLoading" class="table-loading-inline">
                  <div class="ap-spinner"></div>
                  <span>采集调度加载中...</span>
                </div>
                <span v-else>{{ scheduleEmptyText }}</span>
              </td>
            </tr>
          </tbody>
        </table>
        <ListPagination
          v-model:offset="schedOffset"
          v-model:limit="schedLimit"
          :total="schedulesTotal"
          :count-suffix="t('cognitive.glossary.totalCountSuffix')"
          :page-size-label="t('cognitive.glossary.pageSize')" />
      </div>
    </div>

    <!-- modal -->
    <n-modal v-model:show="modalVisible" preset="card" :title="modalTitle" :theme-overrides="modalThemeOverrides" class="sched-modal" style="width:560px;max-width:96vw">
      <div class="modal-body">
        <div class="field">
          <div class="field-label">{{ t('cognitive.harvestSchedule.fSource') }} <span class="hint">{{ t('cognitive.harvestSchedule.fSourceHint') }}</span></div>
          <select v-if="sourceOptions.length" v-model="draft.src_id" class="field-select" @change="onSourceChange">
            <option v-for="o in sourceOptions" :key="o.id" :value="o.id">{{ catIcon(o.category) }} {{ o.name }} · {{ o.type }}</option>
          </select>
          <div v-else-if="sourcesLoading" class="no-source-hint">数据源加载中...</div>
          <div v-else class="no-source-hint">{{ t('cognitive.harvestSchedule.noSourceForNew') }}</div>
        </div>
        <div class="field-row">
          <div class="field">
            <div class="field-label">{{ t('cognitive.harvestSchedule.fTaskName') }}</div>
            <input v-model="draft.task_name" class="field-input">
          </div>
          <div class="field">
            <div class="field-label">{{ t('cognitive.harvestSchedule.fTaskType') }}</div>
            <select v-model="draft.task_type" class="field-select">
              <option value="metadata_harvest">metadata_harvest</option>
              <option value="source_profile">source_profile</option>
            </select>
          </div>
        </div>
        <div class="field">
          <div class="field-label">{{ t('cognitive.harvestSchedule.fMode') }}</div>
          <div class="seg">
            <div :class="['seg-opt', { active: draft.mode === 'cron' }]" @click="draft.mode = 'cron'">{{ t('cognitive.harvestSchedule.modeCron') }}</div>
            <div :class="['seg-opt', { active: draft.mode === 'event' }]" @click="draft.mode = 'event'">{{ t('cognitive.harvestSchedule.modeEvent') }}</div>
            <div :class="['seg-opt', { active: draft.mode === 'manual' }]" @click="draft.mode = 'manual'">{{ t('cognitive.harvestSchedule.modeManual') }}</div>
          </div>
        </div>
        <div v-if="draft.mode === 'cron'" class="field">
          <div class="field-label">{{ t('cognitive.harvestSchedule.fCron') }} <span class="hint">{{ t('cognitive.harvestSchedule.fCronHint') }}</span></div>
          <input v-model="draft.cron" class="field-input mono">
          <div class="cron-presets">
            <span
              v-for="p in cronPresets"
              :key="p[2]"
              :class="['cron-chip', { active: draft.cron === p[2] }]"
              @click="draft.cron = p[2]">{{ p[1] }}</span>
          </div>
        </div>
        <div v-if="draft.mode === 'event'" class="field">
          <div class="field-label">{{ t('cognitive.harvestSchedule.fEventDesc') }} <span class="hint">{{ t('cognitive.harvestSchedule.fEventHint') }}</span></div>
          <input v-model="draft.event_desc" class="field-input" :placeholder="t('cognitive.harvestSchedule.fEventHint')">
        </div>
        <div v-if="draft.mode === 'manual'" class="manual-hint">{{ t('cognitive.harvestSchedule.fManualHint') }}</div>
        <div class="field">
          <div class="field-label">{{ t('cognitive.harvestSchedule.fIncr') }}</div>
          <div class="seg">
            <div :class="['seg-opt', { active: draft.incr === 'full' }]" @click="draft.incr = 'full'">{{ t('cognitive.harvestSchedule.incrFull') }}</div>
            <div :class="['seg-opt', { active: draft.incr === 'incremental' }]" @click="draft.incr = 'incremental'">{{ t('cognitive.harvestSchedule.incrIncremental') }}</div>
          </div>
        </div>
        <div v-if="draft.incr === 'incremental'" class="field">
          <div class="field-label">{{ t('cognitive.harvestSchedule.fCursor') }}</div>
          <input v-model="draft.cursor" class="field-input mono" placeholder="updated_at / file_mtime">
        </div>
        <div v-if="selectedSourceObjects.length" class="field">
          <div class="field-label">{{ t('cognitive.harvestSchedule.fRange') }} <span class="hint">{{ t('cognitive.harvestSchedule.fRangeHint') }}</span></div>
          <div class="range-grid">
            <label v-for="o in selectedSourceObjects" :key="o" :class="['range-item', { checked: draft.range.includes(o) }]">
              <input type="checkbox" :checked="draft.range.includes(o)" @change="toggleRange(o, ($event.target as HTMLInputElement).checked)">
              <span>{{ o }}</span>
            </label>
          </div>
        </div>
        <div class="field" style="margin-bottom:0">
          <div class="field-label">{{ t('cognitive.harvestSchedule.fOptions') }}</div>
          <div class="toggle-row">
            <div class="toggle-label">{{ t('cognitive.harvestSchedule.optProfile') }}<span class="sub">{{ t('cognitive.harvestSchedule.optProfileSub') }}</span></div>
            <button :class="['switch', { on: draft.profile }]" @click="draft.profile = !draft.profile"></button>
          </div>
          <div class="toggle-row">
            <div class="toggle-label">{{ t('cognitive.harvestSchedule.optDrift') }}<span class="sub">{{ t('cognitive.harvestSchedule.optDriftSub') }}</span></div>
            <button :class="['switch', { on: draft.drift_check }]" @click="draft.drift_check = !draft.drift_check"></button>
          </div>
          <div class="toggle-row">
            <div class="toggle-label">{{ t('cognitive.harvestSchedule.optOnFail') }}</div>
            <select v-model="draft.on_fail" class="field-select" style="width:120px">
              <option value="retry">{{ t('cognitive.harvestSchedule.onFailRetry') }}</option>
              <option value="skip">{{ t('cognitive.harvestSchedule.onFailSkip') }}</option>
              <option value="halt">{{ t('cognitive.harvestSchedule.onFailHalt') }}</option>
            </select>
          </div>
          <div v-if="draft.on_fail === 'retry'" class="toggle-row">
            <div class="toggle-label">{{ t('cognitive.harvestSchedule.optRetryMax') }}</div>
            <input v-model.number="draft.retry_max" type="number" min="0" max="5" class="field-input mono" style="width:80px">
          </div>
        </div>
      </div>
      <template #footer>
        <div class="modal-foot">
          <button class="btn sm" @click="modalVisible = false">{{ t('cognitive.harvestSchedule.cancel') }}</button>
          <button class="btn primary sm" :disabled="saving" @click="saveSchedule">{{ t('cognitive.harvestSchedule.save') }}</button>
        </div>
      </template>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NModal, useMessage } from 'naive-ui'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getDatasourcesList } from '../api/businessMap.api'
import {
  getHarvestScheduleStats,
  getHarvestSchedules,
  saveHarvestSchedule,
  toggleHarvestSchedule,
  triggerHarvestSchedule
} from '../api/harvestSchedule.api'
import type { HarvestScheduleItem, HarvestScheduleListParams, HarvestSchedulePayload, HarvestScheduleStats } from '../api/harvestSchedule.api'
import ListPagination from '../components/ListPagination.vue'
import { BackendStateEnum, type BackendResult, type DatasourceItemContract } from '../types'

const message = useMessage()
const route = useRoute()
const router = useRouter()

// modal 深色主题覆盖（弹窗 teleport 到 body 脱离深色 provider，手动设深色背景）
const modalThemeOverrides = {
  color: '#FFFFFF',
  textColor: '#2E2E2E',
  borderColor: '#E5DFD7',
  titleTextColor: '#2E2E2E',
  closeIconColor: '#6E6862',
  closeIconColorHover: '#2E2E2E'
}

const subTabs = [
  { routeName: 'CognitiveMetamodel', label: 'cognitive.nav.dataSupply' },
  { routeName: 'CognitiveCollectionSchedule', label: 'cognitive.nav.collectionSchedule' }
] as const

const activeSubTab = computed(() => route.name as string)

function goSubTab(routeName: string): void {
  if (routeName === activeSubTab.value) return
  void router.push({ name: routeName })
}

const statsResult = ref<BackendResult<HarvestScheduleStats>>({ state: BackendStateEnum.Empty, data: null, message: '' })
const schedulesResult = ref<BackendResult<{ items: HarvestScheduleItem[]; total: number }>>({ state: BackendStateEnum.Empty, data: null, message: '' })
const sourcesResult = ref<BackendResult<{ sources: DatasourceItemContract[] }>>({ state: BackendStateEnum.Empty, data: null, message: '' })
const schedulesLoading = ref(true)
const sourcesLoading = ref(true)
let statsRequestSeq = 0
let schedulesRequestSeq = 0
let sourcesRequestSeq = 0

const stats = computed<HarvestScheduleStats>(() => statsResult.value.data ?? { sources: 0, enabled: 0, cron: 0, event_or_manual: 0, today: 0 })
const schedules = computed<HarvestScheduleItem[]>(() => schedulesResult.value.data?.items ?? [])
const schedulesTotal = computed(() => schedulesResult.value.data?.total ?? 0)
const sourceOptions = computed<DatasourceItemContract[]>(() => sourcesResult.value.data?.sources ?? [])
const scheduleEmptyText = computed(() => {
  if (schedulesResult.value.state === BackendStateEnum.Error) return '暂时没有拿到调度数据，可稍后刷新或先新建调度'
  return '暂无采集调度任务，可先新建调度'
})

const searchQ = ref('')
const filterF = ref<'all' | 'cron' | 'event' | 'manual' | 'off'>('all')
const actingId = ref('')
const saving = ref(false)
const schedOffset = ref(0)
const schedLimit = ref(10)

const filterChips = [
  { key: 'all', label: 'cognitive.harvestSchedule.filterAll' },
  { key: 'cron', label: 'cognitive.harvestSchedule.filterCron' },
  { key: 'event', label: 'cognitive.harvestSchedule.filterEvent' },
  { key: 'manual', label: 'cognitive.harvestSchedule.filterManual' },
  { key: 'off', label: 'cognitive.harvestSchedule.filterOff' }
] as const

const cronPresets: ReadonlyArray<readonly [string, string, string]> = [
  ['hourly', '每小时 · 0 0 * * * ?', '0 0 * * * ?'],
  ['daily2', '每日 02:00', '0 0 2 * * ?'],
  ['daily6', '每日 06:00', '0 0 6 * * ?'],
  ['weekly', '每周日 03:30', '0 0 3 ? * SUN'],
  ['monthly', '每月 1 日', '0 0 2 1 * ?']
]

// 服务端分页：筛选条件映射成 list 接口的 query 参数
const listParams = computed<HarvestScheduleListParams>(() => ({
  q: searchQ.value.trim() || undefined,
  mode: filterF.value === 'cron' || filterF.value === 'event' || filterF.value === 'manual' ? filterF.value : undefined,
  enabled: filterF.value === 'off' ? false : undefined,
  offset: schedOffset.value,
  limit: schedLimit.value
}))

watch(searchQ, () => { schedOffset.value = 0; void loadSchedules() })
watch(filterF, () => { schedOffset.value = 0; void loadSchedules() })
watch([schedOffset, schedLimit], () => { void loadSchedules() })

// 数据源对象列表（用于采集范围勾选）。后端 DatasourceItemContract 没有对象列表字段，
// 用 type/name 作为可选项占位；真实对象需后端补 objects 字段。
const selectedSourceObjects = computed<string[]>(() => {
  const src = sourceOptions.value.find(o => o.id === draft.src_id)
  if (!src) return []
  // DatasourceItemContract 无 objects 字段，暂以 host/type 生成占位项
  return [src.type, src.host].filter(Boolean)
})

// ── modal draft ──
const modalVisible = ref(false)
const editingId = ref<string | null>(null)
const modalTitle = computed(() => editingId.value ? t('cognitive.harvestSchedule.modalTitleEdit') : t('cognitive.harvestSchedule.modalTitleNew'))
const draft = reactive<HarvestSchedulePayload>({
  src_id: '',
  task_name: '元数据采集',
  task_type: 'metadata_harvest',
  mode: 'cron',
  cron: '0 0 2 * * ?',
  event: 'object_created',
  event_desc: '',
  incr: 'incremental',
  cursor: 'updated_at',
  range: [],
  profile: true,
  drift_check: true,
  on_fail: 'retry',
  retry_max: 3
})

function resetDraft(): void {
  Object.assign(draft, {
    src_id: '', task_name: '元数据采集', task_type: 'metadata_harvest', mode: 'cron',
    cron: '0 0 2 * * ?', event: 'object_created', event_desc: '', incr: 'incremental',
    cursor: 'updated_at', range: [], profile: true, drift_check: true, on_fail: 'retry', retry_max: 3
  })
}

function onSourceChange(): void {
  draft.range = []
}

function toggleRange(obj: string, checked: boolean): void {
  if (checked) { if (!draft.range.includes(obj)) draft.range.push(obj) }
  else { draft.range = draft.range.filter(x => x !== obj) }
}

function openNewModal(): void {
  if (!sourceOptions.value.length) {
    message.warning(t('cognitive.harvestSchedule.noSourceForNew'))
    return
  }
  editingId.value = null
  resetDraft()
  modalVisible.value = true
}

function openEditModal(s: HarvestScheduleItem): void {
  editingId.value = s.id
  Object.assign(draft, {
    src_id: s.src_id, task_name: s.task_name, task_type: s.task_type, mode: s.mode,
    cron: s.cron ?? '0 0 2 * * ?', event: s.event ?? 'object_created', event_desc: s.event_desc ?? '',
    incr: (s.incr || 'incremental') as 'full' | 'incremental', cursor: s.cursor ?? 'updated_at',
    range: [...s.range], profile: s.profile, drift_check: s.drift_check, on_fail: s.on_fail, retry_max: s.retry_max
  })
  modalVisible.value = true
}

async function saveSchedule(): Promise<void> {
  if (!draft.src_id) { message.warning(t('cognitive.harvestSchedule.selectSourceFirst')); return }
  if (draft.mode === 'cron' && !draft.cron) { message.warning(t('cognitive.harvestSchedule.fillCron')); return }
  saving.value = true
  const res = await saveHarvestSchedule({ ...draft }, editingId.value ?? undefined)
  saving.value = false
  if (res.state === BackendStateEnum.Ready) {
    message.success(editingId.value ? '调度已更新' : '调度已创建')
    modalVisible.value = false
    await loadSchedules()
    await loadStats()
  } else if (res.state === BackendStateEnum.Gap) {
    message.warning('当前功能暂不可用')
  } else {
    message.error(res.message || '保存失败')
  }
}

async function runNow(s: HarvestScheduleItem): Promise<void> {
  actingId.value = s.id
  const res = await triggerHarvestSchedule(s.id)
  actingId.value = ''
  if (res.state === BackendStateEnum.Ready) {
    message.success(t('cognitive.harvestSchedule.runTriggered'))
  } else if (res.state === BackendStateEnum.Gap) {
    message.warning('当前功能暂不可用')
  } else {
    message.error(res.message || '触发失败')
  }
}

async function toggleEnable(s: HarvestScheduleItem): Promise<void> {
  actingId.value = s.id
  const res = await toggleHarvestSchedule(s.id, !s.enabled)
  actingId.value = ''
  if (res.state === BackendStateEnum.Ready) {
    await loadStats()
    await loadSchedules()
  } else if (res.state === BackendStateEnum.Gap) {
    message.warning('当前功能暂不可用')
  } else {
    message.error(res.message || '操作失败')
  }
}

// ── helpers ──
// 后端 schedules 可能不回填数据源信息，用数据源列表按 src_id join 补全。
function resolveSrc(s: HarvestScheduleItem): { name: string; cat: string; type: string; host: string; db?: string } {
  const src = sourceOptions.value.find(o => o.id === s.src_id)
  return {
    name: s.src_name || src?.name || s.src_id,
    cat: s.src_cat || src?.category || '',
    type: s.src_type || src?.type || '',
    host: s.host || src?.host || '',
    db: s.db || src?.database || undefined
  }
}
function catIcon(cat: string): string {
  return { db: '🗄️', api: '🔌', file: '📁', mq: '📨', upload: '📤' }[cat] ?? '◈'
}
function modeLabel(mode: 'cron' | 'event' | 'manual'): string {
  return {
    cron: t('cognitive.harvestSchedule.modeCron'),
    event: t('cognitive.harvestSchedule.modeEvent'),
    manual: t('cognitive.harvestSchedule.modeManual')
  }[mode]
}
function statusDot(s: HarvestScheduleItem): string {
  return !s.enabled ? 'off' : (s.src_status === 'err' ? 'err' : 'on')
}
function statusText(s: HarvestScheduleItem): string {
  if (!s.enabled) return t('cognitive.harvestSchedule.statusOff')
  if (s.src_status === 'err') return t('cognitive.harvestSchedule.statusErr')
  return t('cognitive.harvestSchedule.statusOn')
}

// ── loaders ──
async function loadStats(): Promise<void> {
  const seq = ++statsRequestSeq
  const result = (await getHarvestScheduleStats()) as BackendResult<HarvestScheduleStats>
  if (seq === statsRequestSeq) {
    statsResult.value = result
  }
}
async function loadSchedules(): Promise<void> {
  const seq = ++schedulesRequestSeq
  schedulesLoading.value = true
  const result = (await getHarvestSchedules(listParams.value)) as BackendResult<{ items: HarvestScheduleItem[]; total: number }>
  if (seq === schedulesRequestSeq) {
    schedulesResult.value = result
    schedulesLoading.value = false
  }
}
async function loadSources(): Promise<void> {
  const seq = ++sourcesRequestSeq
  sourcesLoading.value = true
  const result = (await getDatasourcesList('all') as BackendResult<{ sources: DatasourceItemContract[] }>)
  if (seq === sourcesRequestSeq) {
    sourcesResult.value = result
    sourcesLoading.value = false
  }
}

onMounted(() => {
  void loadStats()
  void loadSchedules()
  void loadSources()
})
</script>

<style lang="scss" scoped>
.schedule-page { padding: 24px 32px 60px; color: var(--ink); }

.page-header { display: flex; align-items: flex-end; justify-content: space-between; gap: 18px; margin-bottom: 20px;
  h1 { font-family: Georgia, serif; font-size: 26px; line-height: 1.1; margin: 0; color: var(--ink); }
  p { font-size: 12px; color: var(--muted); max-width: 780px; line-height: 1.7; margin-top: 6px; margin-bottom: 0; }
}

.sub-tabs { display: flex; gap: 0; border-bottom: 2px solid rgba(127, 140, 141, 0.14); margin-bottom: 18px; }
.sub-tab { padding: 10px 18px; border: 0; background: none; color: var(--muted); font-size: 13px; font-weight: 700; cursor: pointer; border-bottom: 2px solid transparent; margin-bottom: -2px; font-family: inherit; transition: color 0.12s;
  &:hover { color: var(--graph); }
  &.active { color: var(--graph); border-bottom-color: var(--graph); }
}

/* stats — 横向 1 行紧凑式，对齐数据注册页 summary-bar */
.stats { display: flex; align-items: center; gap: 16px; padding: 14px 20px; border-radius: 12px; background: var(--panel); border: 1px solid rgba(127, 140, 141, 0.1); margin-bottom: 20px; flex-wrap: wrap; }
.stat { font-size: 13px; color: var(--muted); white-space: nowrap;
  strong { font-size: 18px; font-weight: 800; color: var(--ink); margin-right: 4px; }
  &.good strong { color: var(--good); }
  &.warn strong { color: var(--gap); }
}
/* toolbar */
.toolbar { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 14px; }
.filter-input { background: var(--panel); border: 1px solid var(--line); border-radius: 10px; color: var(--ink); font-size: 12px; padding: 8px 12px; font-family: inherit; outline: none; min-width: 220px; transition: 0.12s;
  &:focus { border-color: var(--graph); }
}
.filter-chip { font-size: 11px; font-weight: 700; padding: 7px 12px; border-radius: 8px; border: 1px solid var(--line); background: var(--panel); color: var(--faint); cursor: pointer; transition: 0.12s; white-space: nowrap;
  &:hover { color: var(--ink); border-color: rgba(181, 122, 78, 0.3); }
  &.active { background: rgba(181, 122, 78, 0.1); border-color: rgba(181, 122, 78, 0.3); color: var(--graph); }
}
.filter-count { font-size: 11px; color: var(--faint); }

/* buttons */
.btn { border: 1px solid var(--line); border-radius: 10px; background: var(--panel); color: var(--muted); font-size: 12px; font-weight: 800; padding: 8px 13px; cursor: pointer; font-family: inherit; white-space: nowrap;
  &:hover { border-color: var(--graph); color: var(--graph); }
  &.primary { background: linear-gradient(135deg, #B57A4E, #8A5A3A); border-color: #8A5A3A; color: #f1f5f9;
    &:hover { opacity: 0.9; color: #f1f5f9; border-color: #8A5A3A; } }
  &.sm { padding: 5px 9px; font-size: 11px; }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

/* panel + table */
.panel { background: var(--panel); border: 1px solid var(--line); border-radius: 12px; overflow: hidden; }
.panel-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 11px 13px; border-bottom: 1px solid var(--line); background: var(--paper); }
.panel-title { font-size: 12px; font-weight: 900; color: var(--ink); }
.panel-note { font-size: 10px; color: var(--faint); margin-top: 2px; }
.table-wrap { overflow-x: auto; }
.table-loading-inline { display: inline-flex; align-items: center; justify-content: center; gap: 10px; color: var(--muted); font-size: 12px; }
.ap-spinner { width: 18px; height: 18px; border: 2px solid rgba(127, 140, 141, 0.14); border-top-color: var(--graph); border-radius: 50%; animation: spin 0.8s linear infinite; }
.sched-table { width: 100%; border-collapse: collapse;
  th { text-align: left; padding: 10px 14px; font-size: 10px; font-weight: 900; color: var(--faint); text-transform: uppercase; letter-spacing: 0.05em; border-bottom: 1px solid var(--line); background: rgba(255, 255, 255, 0.02); white-space: nowrap; }
  td { padding: 11px 14px; border-bottom: 1px solid rgba(216, 225, 220, 0.45); font-size: 12px; vertical-align: middle; }
  tbody tr:last-child td { border-bottom: none; }
  tbody tr:hover { background: rgba(181, 122, 78, 0.04); }
}
.src-cell { display: flex; align-items: center; gap: 8px; }
.src-ico { font-size: 14px; }
.src-name { font-weight: 800; color: var(--ink); }
.src-host { font-size: 10px; color: var(--faint); font-family: 'SF Mono', Menlo, monospace; display: block; margin-top: 2px; }
.task-name { font-weight: 700; color: var(--ink); }
.task-type { font-size: 9px; font-weight: 800; font-family: 'SF Mono', Menlo, monospace; color: var(--graph); background: rgba(181, 122, 78, 0.1); padding: 2px 7px; border-radius: 4px; display: inline-block; margin-top: 3px; }
.mode { font-size: 10px; font-weight: 900; border-radius: 999px; padding: 3px 10px; white-space: nowrap;
  &.cron { background: rgba(181, 122, 78, 0.12); color: var(--good); }
  &.event { background: rgba(167, 139, 250, 0.14); color: #a78bfa; }
  &.manual { background: rgba(166, 106, 46, 0.14); color: var(--gap); }
}
.cron-val { font-family: 'SF Mono', Menlo, monospace; font-size: 11px; color: var(--graph); }
.event-val { font-size: 11px; color: #a78bfa; }
.dash { color: var(--faint); }
.incr-tag { font-size: 10px; font-weight: 700; padding: 3px 9px; border-radius: 6px;
  &.full { background: rgba(127, 140, 141, 0.14); color: var(--muted); }
  &.inc { background: rgba(181, 122, 78, 0.1); color: var(--graph); }
}
.status-cell { display: flex; align-items: center; gap: 6px; font-size: 11px; }
.sdot { width: 7px; height: 7px; border-radius: 50%; flex-shrink: 0;
  &.on { background: var(--good); }
  &.off { background: var(--faint); }
  &.err { background: var(--danger); }
}
.next-cell { font-family: 'SF Mono', Menlo, monospace; font-size: 11px; color: var(--ink); }
.row-acts { display: flex; gap: 5px; justify-content: flex-end; }
.empty-row { padding: 48px 14px; text-align: center; color: var(--faint); font-size: 13px; }

/* modal body */
.modal-body { display: flex; flex-direction: column; gap: 0; }
.field { margin-bottom: 16px; }
.field-label { font-size: 11px; font-weight: 800; color: var(--ink); margin-bottom: 6px; display: flex; align-items: center; gap: 6px;
  .hint { font-size: 10px; color: var(--faint); font-weight: 500; }
}
.field-input, .field-select { width: 100%; background: var(--paper); border: 1px solid var(--line); border-radius: 8px; color: var(--ink); font-size: 12px; padding: 9px 11px; font-family: inherit; outline: none; transition: 0.12s;
  &:focus { border-color: var(--graph); }
  &.mono { font-family: 'SF Mono', Menlo, monospace; font-size: 11px; }
}
.field-row { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.seg { display: flex; gap: 4px; background: var(--paper); border: 1px solid var(--line); border-radius: 9px; padding: 3px; }
.seg-opt { flex: 1; text-align: center; padding: 8px 4px; font-size: 11px; font-weight: 700; color: var(--faint); border-radius: 6px; cursor: pointer; transition: 0.12s;
  &:hover { color: var(--ink); }
  &.active { background: rgba(181, 122, 78, 0.14); color: var(--graph); }
}
.cron-presets { display: flex; gap: 5px; flex-wrap: wrap; margin-top: 6px; }
.cron-chip { font-size: 10px; font-weight: 700; padding: 4px 9px; border-radius: 6px; border: 1px solid var(--line); background: var(--paper); color: var(--faint); cursor: pointer; transition: 0.12s;
  &:hover { border-color: rgba(181, 122, 78, 0.3); color: var(--ink); }
  &.active { border-color: var(--graph); background: rgba(181, 122, 78, 0.1); color: var(--graph); }
}
.range-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px; }
.range-item { display: flex; align-items: center; gap: 7px; padding: 8px 10px; border: 1px solid var(--line); border-radius: 8px; background: var(--paper); cursor: pointer; transition: 0.12s; font-size: 11px;
  &:hover { border-color: rgba(181, 122, 78, 0.3); }
  &.checked { border-color: var(--graph); background: rgba(181, 122, 78, 0.08); }
  input { accent-color: var(--graph); }
  span { font-family: 'SF Mono', Menlo, monospace; font-size: 10px; color: var(--graph); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
}
.toggle-row { display: flex; align-items: center; justify-content: space-between; padding: 9px 0; border-top: 1px solid rgba(216, 225, 220, 0.4);
  &:first-child { border-top: none; }
}
.toggle-label { font-size: 12px; font-weight: 700; color: var(--ink);
  .sub { display: block; font-size: 10px; color: var(--faint); font-weight: 500; margin-top: 2px; }
}
.switch { position: relative; width: 36px; height: 20px; background: var(--line); border: 0; border-radius: 999px; cursor: pointer; transition: 0.15s; flex-shrink: 0;
  &.on { background: var(--graph); }
  &::after { content: ''; position: absolute; top: 2px; left: 2px; width: 16px; height: 16px; border-radius: 50%; background: var(--paper); transition: 0.15s; }
  &.on::after { left: 18px; background: var(--paper); }
}
.manual-hint { font-size: 11px; color: var(--faint); padding: 6px 0; line-height: 1.7; }
.no-source-hint { font-size: 11px; color: var(--gap); padding: 8px 0; }
.modal-foot { display: flex; gap: 8px; justify-content: flex-end; }
@keyframes spin { to { transform: rotate(360deg); } }

/* warning */
</style>

<style>
/* 采集调度新建弹窗深色覆盖（modal teleport 到 body，需全局样式） */
.sched-modal.n-card,
.sched-modal .n-card {
  background-color: #FFFFFF !important;
  color: #2E2E2E !important;
  border: 1px solid #E5DFD7 !important;
}
.sched-modal .n-card-header,
.sched-modal .n-card-header__main {
  color: #2E2E2E !important;
}
.sched-modal .n-card-header {
  border-bottom: 1px solid #E5DFD7 !important;
}
.sched-modal .n-card__footer {
  border-top: 1px solid #E5DFD7 !important;
}
.sched-modal .n-base-selection-label,
.sched-modal .n-base-selection-input {
  background-color: #F3EFEA !important;
  color: #2E2E2E !important;
}
</style>
