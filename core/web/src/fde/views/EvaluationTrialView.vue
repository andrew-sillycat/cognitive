<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupQuery, groupScope } from '../api/groups.api'
import {
  datasetTiers,
  failureCategoryLabels,
  formatTypedValueHint,
  origins,
  portLabel,
  subjectOf,
  targetKey,
  targetName,
  verdicts,
  versionOf,
  type Entry,
  type Origin,
  type Subject
} from '../composables/evaluationLibrary'
import {
  draftCase,
  isBoolean,
  readCase,
  trialJSON,
  type DatasetTier,
  type Report,
  type TrialCase,
  type TrialTarget
} from '../composables/evaluationTrial'
import './evaluationCenter.css'

const props = defineProps<{
  choices?: TrialTarget[]
  saved?: Report
  runMeta?: Entry
  embedded?: boolean
  canRerun?: boolean
  canSaveDataset?: boolean
  canReview?: boolean
}>()

const emit = defineEmits<{
  back: []
  download: []
  rerun: []
  'inspect-dataset': []
  'save-dataset': [
    data: {
      name: string
      description: string
      origin: Origin
      tier: DatasetTier
      template?: Subject
      cases: TrialCase[]
    }
  ]
  'submit-review': [
    payload: {
      name: string
      failure_category: string
      decision: 'confirmed_issue' | 'needs_revision' | 'rejected_signal'
      run_id: string
      case_id: string
      production_diff: string
      reviewer_notes: string
      proposed_case: TrialCase
      promote_now: boolean
    }
  ]
}>()

const route = useRoute()
const catalog = ref<TrialTarget[]>([])
const targets = computed(() => props.choices ?? catalog.value)
const active = ref('')
const baseline = ref('')
const cases = ref<ReturnType<typeof draftCase>[]>([])
const selected = ref(0)
const history = ref<Report[]>([])
const viewed = ref(0)
const loading = ref(false)
const busy = ref(false)
const error = ref('')
const rowFilter = ref<'all' | 'redline' | 'issues' | 'regressed' | 'fixed'>('all')

const showSaveBar = ref(false)
const saveDatasetName = ref('')
const saveDatasetDesc = ref('')
const saveDatasetTier = ref<DatasetTier>('regression')

const reviewCategory = ref('logic_error')
const reviewNotes = ref('')
const promoteImmediately = ref(true)

let counter = 0
let controller = new AbortController()

const changes: Record<string, string> = {
  fixed: '+ 已修复',
  regressed: '- 退化',
  unchanged: '无变化',
  incomplete: '不完整'
}

const target = computed(() => {
  if (props.saved) {
    const c = props.saved.candidate
    const found = targets.value.find(
      t => t.source === props.saved?.source && t.function_id === c.function_id && t.version === c.version
    )
    if (found) return found
    const row = props.saved.rows[0]
    const ports = (v = {}) => Object.entries(v).map(([name, value]) => ({ name, type: typeof value }))
    return {
      ...c,
      source: props.saved.source,
      name: c.function_id,
      kind: 'expression' as const,
      inputs: ports(row?.inputs),
      outputs: ports(row?.expected)
    }
  }
  return targets.value.find(t => targetKey(t) === active.value)
})

const versions = computed(() =>
  targets.value.filter(
    t => t.source === target.value?.source && t.function_id === target.value.function_id && t.version !== target.value.version
  )
)

const report = computed(() => props.saved ?? history.value[viewed.value])
const current = computed(() => cases.value[selected.value])
const row = computed(() => report.value?.rows.find(r => r.id === current.value?.id))
const hasBaseline = computed(() => Boolean(report.value ? report.value.baseline : baseline.value))
const redlineCount = computed(() => report.value?.redline_violations ?? 0)

const filteredRows = computed(() => {
  const rep = report.value
  return cases.value
    .map((c, idx) => ({
      sample: c,
      result: rep?.rows.find(r => r.id === c.id),
      index: idx
    }))
    .filter(item => {
      if (rowFilter.value === 'all' || !item.result) return true
      if (rowFilter.value === 'redline') return Boolean(item.result.redline_hit)
      if (rowFilter.value === 'issues') return item.result.candidate.verdict !== 'passed'
      if (rowFilter.value === 'regressed') return item.result.change === 'regressed'
      if (rowFilter.value === 'fixed') return item.result.change === 'fixed'
      return true
    })
})

const groups = computed(() => [
  { key: 'inputs' as const, title: '输入参数', ports: target.value?.inputs || [] },
  { key: 'expected' as const, title: '预期结果', ports: target.value?.outputs || [] }
])

const outcomes = computed(() =>
  report.value
    ? [
        ...(report.value.baseline
          ? [{ key: 'baseline', title: '基准版本', summary: report.value.baseline, data: row.value?.baseline }]
          : []),
        { key: 'candidate', title: '候选版本', summary: report.value.candidate, data: row.value?.candidate }
      ]
    : []
)

const scope = computed(() => groupQuery(groupScope(route.query)))

const passRate = (passed: number, total: number) => (total > 0 ? Math.round((passed / total) * 100) : 0)

function formatPortValue(val: unknown, portType?: string): string {
  if (val === undefined || val === '') return '—'
  if (typeof val === 'boolean' || val === 'true' || val === 'false') {
    const b = val === true || val === 'true'
    return b ? '是 (true)' : '否 (false)'
  }
  const str = String(val)
  if (portType) {
    const hint = formatTypedValueHint(portType, str)
    if (hint) return `${str} (${hint})`
  }
  return str
}

function isOutputMatch(actual: unknown, expectedRaw: string | undefined): boolean {
  if (actual === undefined || expectedRaw === undefined || expectedRaw === '') return false
  return String(actual) === String(expectedRaw)
}

function sampleInputPreview(c: ReturnType<typeof draftCase>): string {
  const entries = Object.entries(c.inputs).slice(0, 2)
  return entries.map(([k, v]) => `${k}=${v}`).join(' · ')
}

function invalidate() {
  if (!props.saved) viewed.value = -1
}

function seed(t?: TrialTarget) {
  counter = 0
  selected.value = 0
  rowFilter.value = 'all'
  invalidate()
  if (!t) {
    cases.value = []
    return
  }
  const blank = Object.fromEntries(t.inputs.map(p => [p.name, isBoolean(p.type) ? false : 0]))
  const expected = Object.fromEntries(t.outputs.map(p => [p.name, isBoolean(p.type) ? false : 0]))
  const items = t.cases?.length
    ? t.cases
    : [1, 2].map(n => ({ id: `CASE-0${n}`, name: `试算样本 ${n}`, inputs: blank, expected }))
  cases.value = items.map(draftCase)
}

function choose(next?: TrialTarget) {
  error.value = ''
  showSaveBar.value = false
  active.value = next ? targetKey(next) : ''
  const older = targets.value.find(
    t => t.source === next?.source && t.function_id === next.function_id && t.version !== next.version
  )
  baseline.value = older?.version ?? ''
  seed(next)
}

function addCase() {
  if (!target.value || cases.value.length >= 64) return
  const blank = Object.fromEntries(target.value.inputs.map(p => [p.name, isBoolean(p.type) ? false : 0]))
  const expected = Object.fromEntries(target.value.outputs.map(p => [p.name, isBoolean(p.type) ? false : 0]))
  cases.value.push(draftCase({ id: `TRIAL-${++counter}`, name: `自定义试算样本 ${counter}`, inputs: blank, expected }))
  selected.value = cases.value.length - 1
  invalidate()
}

function removeCase() {
  if (cases.value.length <= 1) return
  cases.value.splice(selected.value, 1)
  selected.value = Math.max(0, selected.value - 1)
  invalidate()
}

function openPromoteBar() {
  if (!target.value) return
  saveDatasetName.value = `${target.value.name}试算沉淀样本集`
  saveDatasetDesc.value = `从交互对比试算沉淀（${target.value.function_id}@${target.value.version}）`
  saveDatasetTier.value = 'regression'
  showSaveBar.value = true
}

function confirmPromoteDataset() {
  if (!target.value) return
  error.value = ''
  try {
    if (!saveDatasetName.value.trim()) throw new Error('请填写要保存的数据集名称')
    const validated = cases.value.map(item => readCase(item, target.value!))
    emit('save-dataset', {
      name: saveDatasetName.value.trim(),
      description: saveDatasetDesc.value.trim(),
      origin: 'manual',
      tier: saveDatasetTier.value,
      template: subjectOf(target.value),
      cases: validated
    })
    showSaveBar.value = false
  } catch (e) {
    error.value = (e as Error).message
  }
}

function submitInlineReview() {
  if (!props.saved || !current.value || !target.value) return
  error.value = ''
  try {
    const validatedCase = readCase(current.value, target.value)
    const actualSummary = row.value?.candidate.outputs
      ? JSON.stringify(row.value.candidate.outputs)
      : row.value?.candidate.reason || '异常'
    emit('submit-review', {
      name: `${props.runMeta?.name || target.value.name} · ${current.value.id} 归因记录`,
      failure_category: reviewCategory.value,
      decision: 'confirmed_issue',
      run_id: props.saved.id,
      case_id: current.value.id,
      production_diff: `候选输出 ${actualSummary} vs 预期 ${JSON.stringify(validatedCase.expected)}`,
      reviewer_notes: reviewNotes.value.trim(),
      proposed_case: validatedCase,
      promote_now: promoteImmediately.value
    })
    reviewNotes.value = ''
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function request<T>(path: string, signal: AbortSignal, body?: object): Promise<T> {
  const resp = await cognitiveFetch(`/api/cognitive/evaluations/${path}?${scope.value}`, {
    signal,
    ...(body ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {})
  })
  const text = await resp.text()
  signal.throwIfAborted()
  if (!resp.ok) {
    if (resp.status === 403 || resp.status === 401) {
      catalog.value = []
      history.value = []
      choose()
    }
    throw new Error(resp.headers.get('Content-Type')?.includes('application/json') ? JSON.parse(text).message : text)
  }
  return trialJSON<T>(text)
}

async function run() {
  const t = target.value
  if (!t || busy.value) return
  const before = versions.value.find(v => v.version === baseline.value)
  const signal = controller.signal
  error.value = ''
  busy.value = true
  try {
    const body = {
      ...subjectOf(t),
      baseline: before ? versionOf(before) : undefined,
      cases: cases.value.map(item => readCase(item, t))
    }
    history.value = [await request<Report>('run', signal, body), ...history.value].slice(0, 5)
    viewed.value = 0
  } catch (e) {
    if (!signal.aborted) error.value = (e as Error).message
  } finally {
    if (!signal.aborted) busy.value = false
  }
}

function downloadTrialJson() {
  if (!report.value) return
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([JSON.stringify(report.value, null, 2)], { type: 'application/json' }))
  link.download = `trial-report-${report.value.id}.json`
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}

watch(
  [scope, () => props.choices, () => props.saved],
  async ([, provided, savedReport]) => {
    controller.abort()
    controller = new AbortController()
    const signal = controller.signal
    error.value = ''
    busy.value = false
    if (savedReport) {
      cases.value = savedReport.rows.map(draftCase)
      const firstIssueIdx = savedReport.rows.findIndex(r => r.redline_hit || r.candidate.verdict !== 'passed' || r.change === 'fixed')
      selected.value = firstIssueIdx >= 0 ? firstIssueIdx : 0
      rowFilter.value = 'all'
      loading.value = false
      return
    }
    history.value = []
    viewed.value = -1
    if (provided) {
      loading.value = false
      choose(provided.find(t => t.source === 'workspace') ?? provided[0])
      return
    }
    loading.value = true
    try {
      const res = await request<{ items: TrialTarget[] }>('catalog', signal)
      catalog.value = res.items
      choose(catalog.value.find(t => t.source === 'workspace') ?? catalog.value[0])
    } catch (e) {
      if (!signal.aborted) error.value = (e as Error).message
    } finally {
      if (!signal.aborted) loading.value = false
    }
  },
  { immediate: true }
)

onBeforeUnmount(() => controller.abort())
</script>

<template>
  <section class="tr-root" :aria-label="saved ? '评测运行对照报告' : '交互对比试算工作台'">
    <header v-if="!embedded" class="oma-topbar">
      <div class="oma-title-wrap">
        <h1>{{ saved ? `${runMeta?.name || '版本对照运行报告'}` : '交互对比试算' }}</h1>
        <span v-if="saved && runMeta" class="oma-badge">
          套件 v{{ runMeta.plan?.revision ?? runMeta.revision }} · {{ runMeta.dataset_name }} v{{ runMeta.dataset?.revision ?? 1 }}
          ({{ runMeta.tier && datasetTiers[runMeta.tier] ? datasetTiers[runMeta.tier].badge : origins[runMeta.origin] || '开发样本' }})
        </span>
        <span v-else class="oma-badge pending">临时纯计算沙箱 · 不写入评测库与运行记录</span>
      </div>

      <div class="oma-tools">
        <template v-if="saved">
          <button v-if="runMeta?.dataset" type="button" class="oma-btn" @click="emit('inspect-dataset')">
            查看锁定数据集
          </button>
          <button type="button" class="oma-btn" @click="emit('download')">下载报告 JSON</button>
          <button v-if="canRerun" type="button" class="oma-btn primary" @click="emit('rerun')">重新运行</button>
          <button type="button" class="oma-btn" @click="emit('back')">返回列表</button>
        </template>

        <template v-else>
          <select
            v-if="history.length > 1"
            :value="viewed"
            class="oma-select"
            aria-label="切换最近试算批次"
            @change="viewed = Number(($event.target as HTMLSelectElement).value)"
          >
            <option v-for="(item, idx) in history" :key="item.id" :value="idx">
              批次 #{{ idx + 1 }} · {{ item.candidate.version }} ({{ item.candidate.passed }}/{{ item.rows.length }})
            </option>
          </select>

          <button
            v-if="canSaveDataset && target && cases.length"
            type="button"
            class="oma-btn"
            :disabled="busy"
            @click="showSaveBar = !showSaveBar; if (showSaveBar) openPromoteBar()"
          >
            ＋ 沉淀为数据集
          </button>
          <button v-if="report" type="button" class="oma-btn" @click="downloadTrialJson">下载 JSON</button>
          <button
            type="button"
            class="oma-btn primary"
            :disabled="busy || !target || !cases.length"
            @click="run"
          >
            {{ busy ? '正在求值…' : '▶ 运行对比评测' }}
          </button>
        </template>
      </div>
    </header>

    <div v-if="error" class="ev-banner is-error" role="alert">
      <span class="ev-banner-main">
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9" /><path d="M12 8v5M12 16h.01" /></svg>
        <span>{{ error }}</span>
      </span>
    </div>

    <!-- Promote Trial Cases to Dataset Inline Bar -->
    <form v-if="!saved && showSaveBar" class="tr-promote-bar" @submit.prevent="confirmPromoteDataset">
      <label class="ev-field">
        <span class="ev-field-label">数据集名称</span>
        <input v-model="saveDatasetName" class="ev-input" required maxlength="128" placeholder="填写数据集名称" />
      </label>
      <label class="ev-field">
        <span class="ev-field-label">数据集分层</span>
        <select v-model="saveDatasetTier" class="ev-select">
          <option v-for="(meta, key) in datasetTiers" :key="key" :value="key">{{ meta.label }}</option>
        </select>
      </label>
      <label class="ev-field">
        <span class="ev-field-label">来源说明（选填）</span>
        <input v-model="saveDatasetDesc" class="ev-input" maxlength="256" placeholder="标注覆盖的输入边界" />
      </label>
      <div class="oma-tools">
        <button type="button" class="oma-btn" @click="showSaveBar = false">取消</button>
        <button type="submit" class="oma-btn primary">保存至数据集 ({{ cases.length }} 条)</button>
      </div>
    </form>

    <div v-if="loading" class="oma-empty">
      <strong>正在加载可评测的纯计算函数与 AIP Logic 目录…</strong>
    </div>

    <div v-else-if="!targets.length && !saved" class="oma-empty">
      <strong>当前工作区暂无可对比评测的纯计算函数</strong>
      <span>当前仅支持无外部副作用的确定性 Expression 与标量 AIP Logic。</span>
    </div>

    <template v-else-if="target">
      <!-- Function Candidate vs Baseline Selector Bar (Interactive Trial Mode Only) -->
      <fieldset v-if="!saved" class="tr-config-strip" :disabled="busy">
        <label class="ev-field">
          <span class="ev-field-label">候选被测版本 (Candidate)</span>
          <select
            :value="active"
            class="ev-select"
            @change="choose(targets.find(t => targetKey(t) === ($event.target as HTMLSelectElement).value))"
          >
            <option v-for="item in targets" :key="targetKey(item)" :value="targetKey(item)">
              {{ targetName(item) }}
            </option>
          </select>
        </label>

        <label class="ev-field">
          <span class="ev-field-label">历史对照基线 (Baseline)</span>
          <select v-model="baseline" class="ev-select" :disabled="!versions.length" @change="invalidate">
            <option value="">不对照基线（单版本校验）</option>
            <option v-for="item in versions" :key="item.version" :value="item.version">
              {{ item.version }} (r{{ item.revision }})
            </option>
          </select>
        </label>

        <div class="tr-config-links">
          <router-link
            v-if="target.source === 'workspace'"
            class="oma-link-btn"
            :to="{ name: 'CognitiveFunctions', query: { ...route.query, function_id: target.function_id } }"
          >
            在函数工作台查看实现 ↗
          </router-link>
        </div>
      </fieldset>

      <!-- Real Computed Dimensions Strip -->
      <div v-if="report?.dimensions?.length" class="tr-dim-strip" aria-label="实测分项指标">
        <div
          v-for="dim in report.dimensions"
          :key="dim.key"
          class="tr-dim-cell"
          :class="{ 'is-redline-alert': dim.redline && dim.verdict === 'failed' }"
        >
          <div class="tr-dim-head">
            <span>{{ dim.label }}</span>
            <span class="ev-verdict" :class="dim.verdict">
              <i class="ev-dot" aria-hidden="true" />
              {{ verdicts[dim.verdict] }}
            </span>
          </div>
          <strong class="tr-dim-metric">{{ dim.metric }}</strong>
          <small v-if="dim.detail" class="tr-dim-detail">{{ dim.detail }}</small>
        </div>
      </div>

      <!-- Baseline vs Candidate Score Strip -->
      <div class="tr-metrics-strip">
        <template v-if="report">
          <div v-if="report.baseline" class="tr-score-block">
            <div class="tr-score-top">
              <span class="tr-score-title">基准版本 · {{ report.baseline.version }}</span>
              <span class="ev-verdict" :class="report.baseline.verdict">
                <i class="ev-dot" aria-hidden="true" />
                {{ verdicts[report.baseline.verdict] }}
              </span>
            </div>
            <div class="tr-score-nums">
              <strong>{{ report.baseline.passed }} / {{ report.rows.length }}</strong>
              <span>通过率 {{ passRate(report.baseline.passed, report.rows.length) }}%</span>
            </div>
            <div class="ev-seg-bar tr-wide-bar" aria-hidden="true">
              <i v-for="r in report.rows" :key="`b-${r.id}`" :class="r.baseline?.verdict || 'incomplete'" />
            </div>
          </div>

          <div class="tr-score-block is-candidate">
            <div class="tr-score-top">
              <span class="tr-score-title">候选版本 · {{ report.candidate.version }}</span>
              <span class="ev-verdict" :class="report.candidate.verdict">
                <i class="ev-dot" aria-hidden="true" />
                {{ redlineCount > 0 ? '红线未过' : verdicts[report.candidate.verdict] }}
              </span>
            </div>
            <div class="tr-score-nums">
              <strong>{{ report.candidate.passed }} / {{ report.rows.length }}</strong>
              <span>通过率 {{ passRate(report.candidate.passed, report.rows.length) }}%</span>
            </div>
            <div class="ev-seg-bar tr-wide-bar" aria-hidden="true">
              <i v-for="r in report.rows" :key="`c-${r.id}`" :class="r.candidate.verdict" />
            </div>
          </div>

          <div class="tr-deltas">
            <template v-if="report.baseline">
              <div class="tr-delta-item">
                <span>修复 (Fixed)</span>
                <strong :class="{ 'is-pass': report.fixed > 0 }">+{{ report.fixed }}</strong>
              </div>
              <div class="tr-delta-item">
                <span>退化 (Regressed)</span>
                <strong :class="{ 'is-fail': report.regressed > 0 }">{{ report.regressed }}</strong>
              </div>
            </template>
            <div v-if="redlineCount > 0" class="tr-delta-item">
              <span>端口红线违规</span>
              <strong class="is-fail">{{ redlineCount }}</strong>
            </div>
            <div class="tr-delta-item">
              <span>缺答或异常 (Incomplete)</span>
              <strong :class="{ 'is-warn': report.candidate.incomplete > 0 }">{{ report.candidate.incomplete }}</strong>
            </div>
            <div class="tr-delta-item">
              <span>数据集摘要</span>
              <code class="oma-mono">{{ report.dataset_digest.slice(0, 20) }}</code>
            </div>
          </div>
        </template>

        <div v-else class="tr-unrun-hint">
          <span>{{ busy ? '正在隔离环境中执行逐例对比求值…' : '样本已就绪，点击右上角「▶ 运行对比评测」生成基准与候选逐例对照报告。' }}</span>
        </div>
      </div>

      <!-- Main Comparison Split: Left Matrix Table | Right Case Anatomy -->
      <div class="oma-closed-loop tr-split">
        <div class="oma-loop-main">
          <div class="tr-sheet-bar">
            <div class="oma-pills" role="group" aria-label="筛选对照样本">
              <button
                type="button"
                class="oma-pill"
                :class="{ active: rowFilter === 'all' }"
                @click="rowFilter = 'all'"
              >
                全部 <b>{{ cases.length }}</b>
              </button>
              <button
                v-if="report && redlineCount > 0"
                type="button"
                class="oma-pill is-redline-pill"
                :class="{ active: rowFilter === 'redline' }"
                @click="rowFilter = 'redline'"
              >
                红线违规 <b>{{ report.rows.filter(r => r.redline_hit).length }}</b>
              </button>
              <button
                v-if="report"
                type="button"
                class="oma-pill"
                :class="{ active: rowFilter === 'issues' }"
                @click="rowFilter = 'issues'"
              >
                未通过 <b>{{ report.rows.filter(r => r.candidate.verdict !== 'passed').length }}</b>
              </button>
              <button
                v-if="report?.baseline"
                type="button"
                class="oma-pill"
                :class="{ active: rowFilter === 'regressed' }"
                @click="rowFilter = 'regressed'"
              >
                退化 <b>{{ report.regressed }}</b>
              </button>
              <button
                v-if="report?.baseline"
                type="button"
                class="oma-pill"
                :class="{ active: rowFilter === 'fixed' }"
                @click="rowFilter = 'fixed'"
              >
                修复 <b>{{ report.fixed }}</b>
              </button>
            </div>

            <button
              v-if="!saved"
              type="button"
              class="oma-btn sm"
              :disabled="busy || cases.length >= 64"
              @click="addCase"
            >
              ＋ 新增样本
            </button>
          </div>

          <div class="oma-table-wrap">
            <table class="oma-table" aria-label="样本对照矩阵">
              <thead>
                <tr>
                  <th>样本场景</th>
                  <th>输入摘要</th>
                  <th v-if="hasBaseline">基准 ({{ report?.baseline?.version || baseline }})</th>
                  <th>候选 ({{ report?.candidate.version || target.version }})</th>
                  <th v-if="hasBaseline">版本变化</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="{ sample: c, result, index: idx } in filteredRows"
                  :key="c.id"
                  :class="{
                    'is-selected': selected === idx,
                    'is-redline-row': Boolean(result?.redline_hit)
                  }"
                  @click="selected = idx"
                >
                  <td>
                    <div class="ev-cell-stack">
                      <span class="ev-cell-title">
                        <span>{{ c.name || '未命名样本' }}</span>
                      </span>
                      <span class="tr-row-code-line">
                        <code class="oma-mono">{{ c.id }}</code>
                        <span v-if="result?.base_case_id" class="tr-cf-chip">变体 ← {{ result.base_case_id }}</span>
                      </span>
                    </div>
                  </td>
                  <td>
                    <code class="oma-mono tr-input-preview">{{ sampleInputPreview(c) }}</code>
                  </td>
                  <td v-if="hasBaseline">
                    <span v-if="result?.baseline" class="ev-verdict" :class="result.baseline.verdict">
                      <i class="ev-dot" aria-hidden="true" />
                      {{ verdicts[result.baseline.verdict] }}
                    </span>
                    <span v-else class="ev-field-hint">待运行</span>
                  </td>
                  <td>
                    <span v-if="result" class="ev-verdict" :class="result.candidate.verdict">
                      <i class="ev-dot" aria-hidden="true" />
                      {{ result.redline_hit ? '红线未过' : verdicts[result.candidate.verdict] }}
                    </span>
                    <span v-else class="ev-field-hint">待运行</span>
                  </td>
                  <td v-if="hasBaseline">
                    <span
                      v-if="result?.change"
                      class="ev-verdict"
                      :class="
                        result.redline_hit || result.change === 'regressed'
                          ? 'is-regressed'
                          : result.change === 'fixed'
                            ? 'is-fixed'
                            : result.change === 'incomplete'
                              ? 'incomplete'
                              : ''
                      "
                    >
                      {{ result.redline_hit ? '- 红线违规' : changes[result.change] }}
                    </span>
                    <span v-else class="ev-field-hint">—</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Right Case Anatomy Inspector -->
        <aside v-if="current" class="oma-loop-bench tr-inspector" aria-label="单样本解剖与轨迹对比">
          <div class="oma-loop-head">
            <span class="ev-cell-title">
              <code class="oma-mono">{{ current.id }}</code>
              <strong>{{ current.name || '样本详情解剖' }}</strong>
            </span>
            <button
              v-if="!saved"
              type="button"
              class="oma-btn sm danger"
              :disabled="busy || cases.length < 2"
              @click="removeCase"
            >
              移除此样本
            </button>
          </div>

          <div v-if="row?.redline_hit" class="tr-redline-banner" role="alert">
            <strong>触发布尔输出端口红线：{{ row.redline_hit }}</strong>
          </div>

          <fieldset v-if="!saved" class="tr-edit-box" :disabled="busy" @input="invalidate">
            <label class="ev-field">
              <span class="ev-field-label">场景名称</span>
              <input v-model="current.name" class="ev-input" maxlength="128" placeholder="描述此测试案例验证的输入边界" />
            </label>

            <div v-for="group in groups" :key="group.key" class="tr-edit-group">
              <span class="tr-sub-heading">{{ group.title }}</span>
              <div class="tr-edit-ports">
                <label v-for="port in group.ports" :key="port.name" class="tr-port-line">
                  <span class="tr-port-name" :title="`${port.name} (${port.type})`">
                    {{ portLabel(port.name) }}
                    <small>{{ port.type }}</small>
                  </span>
                  <div class="tr-port-input-wrap">
                    <select
                      v-if="isBoolean(port.type)"
                      v-model="current[group.key][port.name]"
                      class="ev-select"
                      @change="invalidate"
                    >
                      <option value="">未提供</option>
                      <option value="true">是 (true)</option>
                      <option value="false">否 (false)</option>
                    </select>
                    <input
                      v-else
                      v-model="current[group.key][port.name]"
                      class="ev-input is-mono"
                      :placeholder="port.type"
                      autocomplete="off"
                    />
                    <span
                      v-if="formatTypedValueHint(port.type, current[group.key][port.name])"
                      class="tr-money-hint"
                    >
                      {{ formatTypedValueHint(port.type, current[group.key][port.name]) }}
                    </span>
                  </div>
                </label>
              </div>
            </div>
          </fieldset>

          <div v-else class="tr-readonly-inputs">
            <span class="tr-sub-heading">锁定输入参数</span>
            <div class="oma-kv-table">
              <div v-for="port in target.inputs" :key="port.name" class="oma-kv-cell">
                <span>{{ portLabel(port.name) }} ({{ port.type }})</span>
                <code>{{ formatPortValue(current.inputs[port.name], port.type) }}</code>
              </div>
            </div>
          </div>

          <!-- 1. Real Output Port Diff Table -->
          <div v-if="row" class="tr-diff-card">
            <span class="tr-sub-heading">输出端口对照差分 (Expected vs Actual)</span>
            <table class="tr-diff-table" aria-label="输出端口对照">
              <thead>
                <tr>
                  <th>输出端口</th>
                  <th>预期标准</th>
                  <th v-if="row.baseline">基准实际</th>
                  <th>候选实际</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="port in target.outputs" :key="port.name">
                  <td><strong>{{ portLabel(port.name) }}</strong></td>
                  <td><code>{{ formatPortValue(current.expected[port.name], port.type) }}</code></td>
                  <td v-if="row.baseline">
                    <code :class="isOutputMatch(row.baseline.outputs?.[port.name], current.expected[port.name]) ? 'is-match' : 'is-mismatch'">
                      {{ formatPortValue(row.baseline.outputs?.[port.name], port.type) }}
                    </code>
                  </td>
                  <td>
                    <code :class="isOutputMatch(row.candidate.outputs?.[port.name], current.expected[port.name]) ? 'is-match' : 'is-mismatch'">
                      {{ formatPortValue(row.candidate.outputs?.[port.name], port.type) }}
                    </code>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- 2. Real AIP Logic Block Step Trace -->
          <div v-if="outcomes.length" class="tr-traces">
            <span class="tr-sub-heading">AIP Logic 逐块求值轨迹</span>
            <section v-for="item in outcomes" :key="item.key" class="tr-trace-box">
              <div class="tr-trace-head">
                <strong>{{ item.title }} · {{ item.summary?.version }}</strong>
                <span v-if="item.data" class="ev-verdict" :class="item.data.verdict">
                  <i class="ev-dot" aria-hidden="true" />
                  {{ verdicts[item.data.verdict] }}
                </span>
              </div>

              <p v-if="item.data?.reason" class="tr-reason">{{ item.data.reason }}</p>

              <ol v-if="item.data?.steps?.length" class="tr-step-list">
                <li v-for="step in item.data.steps" :key="step.block_id" :title="step.detail">
                  <span class="tr-step-title">{{ step.title }}</span>
                  <code class="oma-mono">{{ step.output_var }} = {{ String(step.output_value) }}</code>
                </li>
              </ol>
              <span v-else class="ev-field-hint">单步纯表达式直接求值完成</span>
            </section>
          </div>

          <!-- 3. Real Failure Attribution & Append to Regression -->
          <form v-if="saved && canReview && row" class="tr-review-box" @submit.prevent="submitInlineReview">
            <strong>失败归因与追加回归集</strong>
            <div class="tr-review-grid">
              <label class="ev-field">
                <span class="ev-field-label">根因分类</span>
                <select v-model="reviewCategory" class="ev-select">
                  <option v-for="(label, key) in failureCategoryLabels" :key="key" :value="key">
                    {{ label }}
                  </option>
                </select>
              </label>

              <label class="ev-field">
                <span class="ev-field-label">复核说明（选填）</span>
                <input v-model="reviewNotes" class="ev-input" maxlength="256" placeholder="记录失败原因与修正说明…" />
              </label>
            </div>

            <div class="tr-review-actions">
              <label class="tr-check-line">
                <input v-model="promoteImmediately" type="checkbox" />
                <span>同步追加为回归集新版本</span>
              </label>
              <button type="submit" class="oma-btn sm primary">
                {{ promoteImmediately ? '保存归因并追加回归集' : '保存归因记录' }}
              </button>
            </div>
          </form>

          <!-- 4. Honest Pending Capabilities Disclosure -->
          <div class="tr-pending-strip" aria-label="待实现能力标注">
            <span class="oma-badge pending">本体对象写入 Diff：待实现</span>
            <span class="oma-badge pending">Harness 工具调用回执核验：待实现</span>
            <span class="oma-badge pending">原件证据锚点回跳：待实现</span>
          </div>
        </aside>
      </div>
    </template>
  </section>
</template>

<style scoped>
.tr-config-strip {
  display: grid;
  grid-template-columns: minmax(260px, 380px) minmax(200px, 260px) auto;
  align-items: end;
  gap: 14px;
  padding: 12px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface-2);
}

.tr-config-links {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  height: 34px;
}

.tr-promote-bar {
  display: grid;
  grid-template-columns: 1.1fr 0.8fr 1.2fr auto;
  align-items: end;
  gap: 12px;
  padding: 12px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-wash);
}

.tr-dim-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface);
}

.tr-dim-cell {
  padding: 10px 16px;
  border-right: 1px solid var(--om-border);
  display: grid;
  gap: 4px;
}

.tr-dim-cell:last-child {
  border-right: 0;
}

.tr-dim-cell.is-redline-alert {
  background: var(--ev-fail-bg);
}

.tr-dim-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: 11.5px;
  font-weight: 580;
  color: var(--ev-muted-ink);
}

.tr-dim-metric {
  font-size: 14px;
  font-weight: 680;
  color: var(--om-ink);
}

.tr-dim-cell.is-redline-alert .tr-dim-metric {
  color: var(--ev-fail);
}

.tr-dim-detail {
  font-size: 11px;
  color: var(--ev-muted-ink);
}

.tr-metrics-strip {
  display: flex;
  align-items: stretch;
  flex-wrap: wrap;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface);
}

.tr-score-block {
  min-width: 220px;
  padding: 10px 20px;
  border-right: 1px solid var(--om-border);
  display: grid;
  gap: 5px;
}

.tr-score-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.tr-score-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--ev-muted-ink);
}

.tr-score-nums {
  display: flex;
  align-items: baseline;
  gap: 10px;
}

.tr-score-nums strong {
  font-size: 17px;
  font-weight: 700;
  color: var(--om-ink);
}

.tr-score-nums span {
  font-size: 12px;
  color: var(--ev-muted-ink);
}

.tr-wide-bar {
  width: 100%;
  min-width: 150px;
}

.tr-deltas {
  flex: 1;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px 24px;
  padding: 10px 20px;
}

.tr-delta-item {
  display: grid;
  gap: 2px;
}

.tr-delta-item span {
  font-size: 11.5px;
  color: var(--ev-muted-ink);
}

.tr-delta-item strong {
  font-size: 15px;
  font-weight: 680;
  color: var(--om-ink);
}

.tr-delta-item strong.is-pass { color: var(--ev-pass); }
.tr-delta-item strong.is-fail { color: var(--ev-fail); }
.tr-delta-item strong.is-warn { color: var(--ev-warn); }

.tr-unrun-hint {
  padding: 14px 20px;
  font-size: 12.5px;
  color: var(--ev-muted-ink);
}

.tr-sheet-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  padding: 10px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface-2);
}

.is-redline-pill.active {
  border-color: var(--ev-fail) !important;
  background: var(--ev-fail-bg) !important;
  color: var(--ev-fail) !important;
}

.tr-row-code-line {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.tr-cf-chip {
  font-size: 10.5px;
  padding: 0 5px;
  border-radius: 3px;
  border: 1px solid rgba(37, 99, 235, 0.25);
  background: var(--om-wash);
  color: var(--om-accent);
}

.is-redline-row {
  background: rgba(239, 68, 68, 0.05);
}

.tr-split .oma-table th,
.tr-split .oma-table td {
  padding-inline: 10px;
}

.tr-input-preview {
  display: block;
  max-width: 170px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 11.5px;
  color: var(--ev-muted-ink);
}

.tr-inspector {
  padding: 14px 18px !important;
  gap: 12px;
}

.tr-redline-banner {
  padding: 9px 12px;
  border: 1px solid var(--ev-fail-bd);
  border-radius: 5px;
  background: var(--ev-fail-bg);
  color: var(--ev-fail);
  font-size: 12px;
}

.tr-sub-heading {
  display: block;
  font-size: 12px;
  font-weight: 630;
  color: var(--om-ink-2);
  margin-bottom: 6px;
}

.tr-edit-box {
  display: grid;
  gap: 12px;
}

.tr-edit-ports {
  display: grid;
  gap: 8px;
}

.tr-port-line {
  display: grid;
  grid-template-columns: 38% minmax(0, 1fr);
  align-items: start;
  gap: 10px;
}

.tr-port-name {
  display: grid;
  gap: 2px;
  font-size: 12.5px;
  font-weight: 560;
  color: var(--om-ink);
  padding-top: 6px;
}

.tr-port-name small {
  font-family: var(--om-mono);
  font-size: 11px;
  color: var(--ev-muted-ink);
}

.tr-port-input-wrap {
  display: grid;
  gap: 4px;
}

.tr-money-hint {
  font-size: 11px;
  color: var(--om-accent);
}

.tr-diff-card {
  display: grid;
}

.tr-diff-table {
  width: 100%;
  border-collapse: collapse;
  border: 1px solid var(--om-border);
  background: var(--om-surface);
  font-size: 12px;
}

.tr-diff-table th,
.tr-diff-table td {
  padding: 7px 10px;
  text-align: left;
  border-bottom: 1px solid var(--om-border);
}

.tr-diff-table th {
  background: var(--om-surface-2);
  color: var(--ev-muted-ink);
  font-weight: 600;
}

.tr-diff-table tr:last-child td {
  border-bottom: 0;
}

.tr-diff-table code {
  font-family: var(--om-mono);
  font-size: 11.5px;
}

.tr-diff-table code.is-match {
  color: var(--ev-pass);
  font-weight: 600;
}

.tr-diff-table code.is-mismatch {
  color: var(--ev-fail);
  font-weight: 650;
}

.tr-traces {
  display: grid;
  gap: 8px;
}

.tr-trace-box {
  border: 1px solid var(--om-border);
  border-radius: 6px;
  background: var(--om-surface);
  padding: 10px 12px;
  display: grid;
  gap: 6px;
}

.tr-trace-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.tr-reason {
  margin: 0;
  font-size: 12px;
  color: var(--ev-fail);
}

.tr-step-list {
  margin: 0;
  padding-left: 18px;
  display: grid;
  gap: 4px;
  font-size: 12px;
}

.tr-step-list li {
  color: var(--om-ink-2);
}

.tr-step-title {
  margin-right: 8px;
  font-weight: 560;
}

.tr-review-box {
  border: 1px solid var(--om-border);
  border-radius: 6px;
  background: var(--om-surface);
  padding: 11px 13px;
  display: grid;
  gap: 9px;
}

.tr-review-grid {
  display: grid;
  gap: 8px;
}

.tr-review-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.tr-check-line {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--om-ink-2);
  cursor: pointer;
}

.tr-pending-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding-top: 4px;
  border-top: 1px dashed var(--om-border);
}

@container (max-width: 1020px) {
  .tr-dim-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .tr-config-strip,
  .tr-promote-bar {
    grid-template-columns: 1fr;
  }
}
</style>
