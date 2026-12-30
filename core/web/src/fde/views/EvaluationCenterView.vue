<script setup lang="ts">
import { computed, inject, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupQuery, groupScope } from '../api/groups.api'
import EvaluationDatasetEditor from '../components/EvaluationDatasetEditor.vue'
import EvaluationSuiteGovernancePanels from '../components/EvaluationSuiteGovernancePanels.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { useOntologyDetailNav } from '../composables/ontologyDetailNav'
import {
  computeWorldDiffLines,
  datasetTiers,
  emptyEvaluationDirectory,
  evaluationDirectoryKey,
  origins,
  refOf,
  sections,
  subjectKey,
  subjectOf,
  targetKey,
  targetName,
  verdicts,
  versionOf,
  type Entry,
  type Kind,
  type Link,
  type Subject
} from '../composables/evaluationLibrary'
import {
  trialJSON,
  type CaseSpec,
  type Criterion,
  type DatasetTier,
  type EvaluatorSpec,
  type TrialCase,
  type TrialTarget
} from '../composables/evaluationTrial'
import { workspaceQuery } from '../composables/workspaceQuery'
import EvaluationTrialView from './EvaluationTrialView.vue'
import './evaluationCenter.css'

const route = useRoute()
const router = useRouter()
const directoryCounts = inject(evaluationDirectoryKey, emptyEvaluationDirectory())

const tab = ref<Kind>('plans')
const view = ref<'list' | 'plan' | 'dataset' | 'trial' | 'result'>('list')
const suiteTab = ref<'contract' | 'worlds' | 'experiment' | 'gates'>('contract')

const defaultBuiltinEvaluators: EvaluatorSpec[] = [
  {
    id: 'ev_exact_port_match',
    revision: 1,
    name: '标量输出端口精确匹配',
    description: '逐项比对纯计算函数或标量 AIP Logic 的实际输出端口与预期值（严格类型与 64 位整数精度）',
    category: 'deterministic',
    passing_condition: '全部预期输出端口精确相等且无缺答',
    builtin: true,
    implemented: true
  },
  {
    id: 'ev_independent_recalc',
    revision: 1,
    name: '独立纯计算函数交叉复算',
    description: '调用工作区内另一独立纯计算函数对同批输入交叉求值，服务端静态阻断引用被测函数自身自评',
    category: 'function_recalc',
    passing_condition: '独立复算函数输出与候选实际输出一致',
    builtin: true,
    implemented: true
  },
  {
    id: 'ev_redline_port_guard',
    revision: 1,
    name: '布尔输出端口红线门禁',
    description: '监控指定布尔输出端口不得出现禁止值（任一样本命中即整批一票否决）',
    category: 'redline',
    passing_condition: '指定布尔端口命中禁止值次数 == 0',
    builtin: true,
    implemented: true,
    forbidden_bool: true
  },
  {
    id: 'ev_ontology_edits_diff',
    revision: 1,
    name: '本体模拟沙箱对象与行动差分评测器',
    description: '在隔离本体模拟环境中核验智能体或行动对对象的创建、修改、删除及网关拦截回执',
    category: 'ontology_diff',
    passing_condition: '待实现',
    builtin: true,
    implemented: false,
    pending_reason: '待实现：当前求值内核仅执行无外部副作用的标量计算，尚未接入隔离本体对象写沙箱与 Action 回执差分'
  },
  {
    id: 'ev_llm_semantic_judge',
    revision: 1,
    name: '模型语义与多结论一致性评测器',
    description: '对非结构化风险表述、多路径可接受结论与原件引用支持度执行独立模型辅助判分',
    category: 'llm_semantic',
    passing_condition: '待实现',
    builtin: true,
    implemented: false,
    pending_reason: '待实现：当前隔离评测执行器未挂载大模型客户端与原件片段检索核验'
  },
  {
    id: 'ev_double_blind_rubric',
    revision: 1,
    name: '专家双盲标注与第三人分歧裁决器',
    description: '两名业务专家独立盲标标准答案、第三人裁决分歧并按角色物理隔离封存答案',
    category: 'human_rubric',
    passing_condition: '待实现',
    builtin: true,
    implemented: false,
    pending_reason: '待实现：当前仅支持单人登记失败归因与追加回归集，双盲分权标注与仲裁流待建'
  }
]

const items = ref<Entry[]>([])
const catalog = ref<TrialTarget[]>([])
const builtinEvaluators = ref<EvaluatorSpec[]>(defaultBuiltinEvaluators)
const loadedOnce = ref(false)
const busy = ref(false)
const writable = ref(false)
const error = ref('')
const message = ref('')
const query = ref('')
const archived = ref(false)
const suiteVerdictFilter = ref<'all' | 'passed' | 'failed' | 'incomplete'>('all')
const verdictFilter = ref<'all' | 'passed' | 'failed' | 'incomplete'>('all')

const current = ref<Entry>()
const suiteRunDetail = ref<Entry>()
const dataset = ref<Entry>()
const previewDataset = ref<Entry>()
const previewBusy = ref(false)
const readOnly = ref(false)
const inline = ref(false)
const datasetReturnView = ref<'list' | 'plan' | 'result'>('list')
const seedFromTarget = ref(false)

// Suite Form State (100% Real Enforced Contract Fields Only — Zero Mock Text Inputs)
const planName = ref('')
const notes = ref('')
const candidate = ref('')
const baseline = ref('')
const dataRef = ref<Link>()
const criteria = ref<Criterion[]>([])
const activeCriterionIdx = ref(0)

const selected = computed(() => catalog.value.find(t => targetKey(t) === candidate.value))
const previous = computed(() =>
  catalog.value.filter(
    t => t.source === selected.value?.source && t.function_id === selected.value.function_id && t.version !== selected.value.version
  )
)
const base = computed(() => previous.value.find(t => targetKey(t) === baseline.value))
const sets = computed(() => items.value.filter(i => i.kind === 'datasets' && !i.archived))
const customEvaluators = computed(() => items.value.filter(i => i.kind === 'evaluators' && !i.archived))
const reviewsList = computed(() => items.value.filter(i => i.kind === 'reviews'))

const allEvaluatorChoices = computed(() => [
  ...builtinEvaluators.value.map(b => ({
    id: b.id,
    name: b.implemented ? `[内置] ${b.name}` : `[内置] ${b.name}（待实现）`,
    implemented: b.implemented
  })),
  ...customEvaluators.value.map(c => ({
    id: c.id,
    name: `[自定义] ${c.name}`,
    implemented: true
  }))
])

const selectedCriterion = computed(() => criteria.value[activeCriterionIdx.value])

const antiSelfGradeError = computed(() => {
  if (!selected.value) return ''
  for (const c of criteria.value) {
    const builtin = builtinEvaluators.value.find(b => b.id === c.evaluator_id)
    if (builtin && !builtin.implemented) {
      return `${c.id} 所选评测器「${builtin.name}」待实现，当前不可绑定执行`
    }
    if (c.ref_function && c.ref_function.function_id === selected.value.function_id) {
      return `${c.id} 违反防自评约束：独立复算评测器不得引用被测函数 ${selected.value.function_id} 自身`
    }
    const custom = customEvaluators.value.find(e => e.id === c.evaluator_id)
    if (custom?.subject?.function_id === selected.value.function_id) {
      return `${c.id} 违反防自评约束：所选评测器「${custom.name}」引用了被测函数自身`
    }
    if (c.severity === 'redline' && !c.redline_port) {
      return `${c.id} 为红线标准，必须选择一个要监控的布尔输出端口`
    }
  }
  return ''
})

const selectedDatasetMeta = computed(() => {
  if (!dataRef.value) return undefined
  return (
    items.value.find(s => s.kind === 'datasets' && s.id === dataRef.value?.id && s.revision === dataRef.value?.revision) ??
    items.value.find(s => s.kind === 'datasets' && s.id === dataRef.value?.id)
  )
})

const pinned = computed(
  () => dataRef.value && !sets.value.some(s => s.id === dataRef.value?.id && s.revision === dataRef.value?.revision)
)

const lastRuns = computed(() => {
  const latestMap = new Map<string, Entry>()
  for (const item of items.value) {
    if (item.kind === 'runs' && item.plan && !latestMap.has(linkKey(item.plan))) {
      latestMap.set(linkKey(item.plan), item)
    }
  }
  return latestMap
})

const activeSuites = computed(() => items.value.filter(i => i.kind === 'plans' && !i.archived))

const suiteSummaryMetrics = computed(() => {
  let passed = 0
  let failed = 0
  let redlineBlocked = 0
  let incomplete = 0
  for (const s of activeSuites.value) {
    const lr = latest(s)
    if (!lr || lr.verdict === 'incomplete') {
      incomplete++
    } else if (lr.verdict === 'failed') {
      failed++
      if ((lr.redline_violations ?? 0) > 0) redlineBlocked++
    } else if (lr.verdict === 'passed') {
      passed++
    }
  }
  const pendingReviews = reviewsList.value.filter(r => !r.dataset && r.dataset_name === 'confirmed_issue').length
  return {
    total: activeSuites.value.length,
    passed,
    failed,
    redlineBlocked,
    incomplete,
    pendingReviews
  }
})

// Total items existing in the current tab regardless of status filter pills
const totalInTab = computed(() => items.value.filter(i => i.kind === tab.value).length)

const shown = computed(() => {
  const q = query.value.trim().toLowerCase()
  return items.value.filter(i => {
    if (i.kind !== tab.value) return false
    if (tab.value !== 'runs' && i.archived !== archived.value) return false
    if (tab.value === 'plans' && suiteVerdictFilter.value !== 'all') {
      const lr = latest(i)
      const effVerdict = lr?.verdict ?? 'incomplete'
      if (effVerdict !== suiteVerdictFilter.value) return false
    }
    if (tab.value === 'runs' && verdictFilter.value !== 'all' && i.verdict !== verdictFilter.value) return false
    if (!q) return true
    return [i.name, i.description, i.subject?.function_id, i.actor, i.dataset_name, i.id]
      .join(' ')
      .toLowerCase()
      .includes(q)
  })
})

const suiteRunsHistory = computed(() => {
  if (!current.value) return []
  return items.value.filter(i => i.kind === 'runs' && i.plan?.id === current.value?.id)
})

const canSave = computed(() =>
  Boolean(
    planName.value.trim() &&
      selected.value &&
      (!baseline.value || base.value) &&
      dataRef.value &&
      !antiSelfGradeError.value
  )
)

const count = (kind: Kind) => items.value.filter(i => i.kind === kind && !i.archived).length
const isTrulyEmptyTab = computed(() => !busy.value && !error.value && totalInTab.value === 0)

const stamp = (value: string) => new Date(value).toLocaleString('zh-CN', { hour12: false })
const linkKey = (d: Link) => `${d.id}:${d.revision}`

const savedReport = computed(() =>
  current.value?.report && current.value.subject
    ? { ...current.value.report, source: current.value.subject.source }
    : undefined
)

const suiteEmbeddedReport = computed(() =>
  suiteRunDetail.value?.report && suiteRunDetail.value.subject
    ? { ...suiteRunDetail.value.report, source: suiteRunDetail.value.subject.source }
    : undefined
)

const defaultSeedTarget = computed(() =>
  catalog.value.find(t => t.source === 'workspace' && t.cases?.length) ??
  catalog.value.find(t => t.cases?.length) ??
  catalog.value[0]
)

const pendingSuiteCapabilities = [
  { name: 'Rule / Skill / DeepSeek Harness Agent / Journey 被测接入', status: '待实现' },
  { name: '本体模拟环境对象增删改与 Action 403 越权回执断言', status: '待实现' },
  { name: '多路径可接受结论与非结构化语义裁判', status: '待实现' },
  { name: '封存盲测标准答案按角色物理隔离与正式发布门禁拦截', status: '待实现' }
]

function syncDirectoryCounts() {
  directoryCounts.plans = count('plans')
  directoryCounts.datasets = count('datasets')
  directoryCounts.evaluators =
    builtinEvaluators.value.filter(b => b.implemented).length + count('evaluators')
  directoryCounts.reviews = reviewsList.value.length
  directoryCounts.pendingReviews = reviewsList.value.filter(r => !r.dataset && r.dataset_name === 'confirmed_issue').length
  directoryCounts.runs = items.value.filter(i => i.kind === 'runs').length
  directoryCounts.catalog = catalog.value.length
}

watch([items, catalog, builtinEvaluators], syncDirectoryCounts, { deep: true })

let controller = new AbortController()
onBeforeUnmount(() => controller.abort())

async function request<T>(path: string, body?: object, revision?: number): Promise<T> {
  const signal = controller.signal
  const params = groupQuery(groupScope(route.query), revision ? { revision: String(revision) } : {})
  const res = await cognitiveFetch(`/api/cognitive/evaluations/${path}?${params}`, {
    signal,
    ...(body ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {})
  })
  const raw = await res.text()
  signal.throwIfAborted()
  if (!res.ok) {
    if (res.status === 401 || res.status === 403) clear()
    if (res.status === 404 && path === 'library') throw new Error('当前服务尚未启用评测管理，请连接新版服务。')
    throw new Error(res.headers.get('content-type')?.includes('application/json') ? JSON.parse(raw).message : raw)
  }
  return trialJSON<T>(raw)
}

async function action(task: () => Promise<void>) {
  if (busy.value) return
  const signal = controller.signal
  busy.value = true
  error.value = message.value = ''
  try {
    await task()
  } catch (e) {
    if (!signal.aborted) error.value = (e as Error).message
  } finally {
    if (!signal.aborted) busy.value = false
  }
}

function applySectionFromQuery() {
  const sec = String(route.query.section || '')
  if (sec === 'trial') {
    view.value = 'trial'
    current.value = dataset.value = undefined
    error.value = ''
    return
  }
  const nextKind: Kind =
    sec === 'datasets' || sec === 'evaluators' || sec === 'reviews' || sec === 'gates' || sec === 'runs'
      ? sec
      : 'plans'
  tab.value = nextKind
  view.value = 'list'
  archived.value = false
  verdictFilter.value = 'all'
  suiteVerdictFilter.value = 'all'
  current.value = dataset.value = undefined
  query.value = error.value = ''
}

function navigateSection(sec: Kind | 'trial') {
  const ctx = workspaceQuery(route.query)
  const nextQuery = sec === 'plans' ? ctx : { ...ctx, section: sec }
  if (String(route.query.section || 'plans') === sec && !route.query.function_id) {
    if (sec === 'trial') {
      view.value = 'trial'
    } else {
      list(sec)
    }
    return
  }
  void router.push({ name: 'CognitiveEvaluationCenter', query: nextQuery })
}

function list(kind: Kind) {
  tab.value = kind
  view.value = 'list'
  archived.value = false
  verdictFilter.value = 'all'
  suiteVerdictFilter.value = 'all'
  current.value = dataset.value = suiteRunDetail.value = undefined
  seedFromTarget.value = false
  query.value = message.value = error.value = ''
}

function clear() {
  list('plans')
  writable.value = false
  items.value = []
  catalog.value = []
  builtinEvaluators.value = defaultBuiltinEvaluators
  loadedOnce.value = false
  candidate.value = baseline.value = planName.value = notes.value = ''
  dataRef.value = undefined
  previewDataset.value = undefined
  syncDirectoryCounts()
}

function update(item: Entry) {
  items.value = [item, ...items.value.filter(i => !(i.kind === item.kind && i.id === item.id))]
}

async function load(resetState = false) {
  controller.abort()
  controller = new AbortController()
  busy.value = false
  if (resetState) clear()
  await action(async () => {
    const [catRes, library] = await Promise.all([
      request<{ items: TrialTarget[]; builtin_evaluators?: EvaluatorSpec[] }>('catalog'),
      request<{ items: Entry[]; can_write: boolean }>('library')
    ])
    catalog.value = catRes.items
    builtinEvaluators.value = catRes.builtin_evaluators?.length
      ? catRes.builtin_evaluators
      : defaultBuiltinEvaluators
    items.value = library.items.sort((a, b) => b.updated_at.localeCompare(a.updated_at))
    writable.value = library.can_write
    loadedOnce.value = true
    syncDirectoryCounts()

    const q = route.query
    if (q.function_id && writable.value) {
      const t = catRes.items.find(
        item =>
          item.source === 'workspace' &&
          item.function_id === q.function_id &&
          item.version === q.version &&
          (!q.revision || String(item.revision) === q.revision)
      )
      if (!t) throw new Error('指定的函数版本已不可用，请重新选择。')
      await openSuiteWorkbench()
      candidate.value = targetKey(t)
      resetDefaultCriteria()
      return
    }
    applySectionFromQuery()
  })
}

const scopeFingerprint = computed(() => JSON.stringify(groupScope(route.query)))

watch(
  scopeFingerprint,
  () => {
    void load(true)
  },
  { immediate: true }
)

watch(
  () => [route.query.section, route.query.function_id, route.query.version, route.query.revision],
  () => {
    if (!loadedOnce.value) return
    if (route.query.function_id) {
      void load(false)
      return
    }
    applySectionFromQuery()
  }
)

watch(
  dataRef,
  async refLink => {
    previewDataset.value = undefined
    if (!refLink || view.value !== 'plan') return
    previewBusy.value = true
    try {
      const detail = await request<Entry>(`datasets/${refLink.id}`, undefined, refLink.revision)
      if (dataRef.value?.id === refLink.id && dataRef.value?.revision === refLink.revision) {
        previewDataset.value = detail
      }
    } catch {
      previewDataset.value = undefined
    } finally {
      previewBusy.value = false
    }
  },
  { immediate: true }
)

function resetDefaultCriteria() {
  criteria.value = [
    { id: 'C01', title: '全部输出端口强类型精确匹配预期标准', evaluator_id: 'ev_exact_port_match', severity: 'must' }
  ]
  activeCriterionIdx.value = 0
}

function onPickCandidate(newKey: string) {
  candidate.value = newKey
  const t = catalog.value.find(item => targetKey(item) === newKey)
  const older = catalog.value.find(
    item => item.source === t?.source && item.function_id === t.function_id && item.version !== t.version
  )
  baseline.value = older ? targetKey(older) : ''
}

async function openSuiteWorkbench(
  item?: Entry,
  sourceDataset?: Entry,
  initialSubTab: 'contract' | 'worlds' | 'experiment' | 'gates' = 'contract'
) {
  error.value = message.value = ''
  tab.value = 'plans'
  suiteTab.value = initialSubTab
  suiteRunDetail.value = undefined

  let detail = item
  if (item) {
    await action(async () => {
      detail = await request<Entry>(`plans/${item.id}`, undefined, item.revision)
      const lr = latest(item)
      if (lr) {
        suiteRunDetail.value = await request<Entry>(`runs/${lr.id}`)
      }
    })
  }

  current.value = detail
  planName.value = detail?.name ?? (sourceDataset ? `${sourceDataset.name}评测套件` : '')
  notes.value = detail?.description ?? ''

  const s = detail?.subject ?? sourceDataset?.template
  if (s) {
    candidate.value = subjectKey(s)
    baseline.value = detail?.subject?.baseline ? subjectKey(detail.subject, detail.subject.baseline) : ''
    if (!baseline.value && !detail) {
      const candT = catalog.value.find(t => targetKey(t) === candidate.value)
      const older = catalog.value.find(
        t => t.source === candT?.source && t.function_id === candT.function_id && t.version !== candT.version
      )
      if (older) baseline.value = targetKey(older)
    }
  } else {
    const preferred = catalog.value.find(t => t.source === 'workspace') ?? catalog.value[0]
    candidate.value = preferred ? targetKey(preferred) : ''
    baseline.value = ''
    if (preferred) {
      const older = catalog.value.find(
        t => t.source === preferred.source && t.function_id === preferred.function_id && t.version !== preferred.version
      )
      if (older) baseline.value = targetKey(older)
    }
  }

  if (detail?.criteria?.length) {
    criteria.value = JSON.parse(JSON.stringify(detail.criteria))
  } else {
    resetDefaultCriteria()
  }
  activeCriterionIdx.value = 0

  dataRef.value = detail?.dataset ?? (sourceDataset ? refOf(sourceDataset) : sets.value[0] ? refOf(sets.value[0]) : undefined)
  view.value = 'plan'
}

function addCriterion(severity: 'must' | 'redline' = 'must') {
  const nextNum = String(criteria.value.length + 1).padStart(2, '0')
  const boolOut = selected.value?.outputs.find(p => p.type === 'boolean' || p.type === 'bool')
  criteria.value.push({
    id: `C${nextNum}`,
    title: severity === 'redline' ? '布尔输出端口红线检查' : '独立纯计算函数交叉复算',
    evaluator_id: severity === 'redline' ? 'ev_redline_port_guard' : 'ev_independent_recalc',
    severity,
    ...(severity === 'redline' && boolOut ? { redline_port: boolOut.name, forbidden_bool: true } : {})
  })
  activeCriterionIdx.value = criteria.value.length - 1
}

function removeCriterion(idx: number) {
  if (criteria.value.length <= 1) return
  criteria.value.splice(idx, 1)
  activeCriterionIdx.value = Math.max(0, Math.min(activeCriterionIdx.value, criteria.value.length - 1))
}

function savePlan(runImmediately = false) {
  if (!canSave.value || !selected.value) return
  const t = selected.value
  const payload = {
    ...(current.value && refOf(current.value)),
    name: planName.value,
    description: notes.value,
    ...subjectOf(t),
    baseline: base.value ? versionOf(base.value) : undefined,
    dataset: dataRef.value,
    criteria: criteria.value
  }
  void action(async () => {
    const saved = await request<Entry>('plans', payload)
    update(saved)
    current.value = saved
    if (runImmediately) {
      const runRecord = await request<Entry>(`plans/${saved.id}/run`, { revision: saved.revision })
      const { report, ...meta } = runRecord
      if (!report) throw new Error('缺少运行报告')
      update(meta)
      suiteRunDetail.value = runRecord
      suiteTab.value = 'experiment'
      message.value = `已保存套件 v${saved.revision} 并完成隔离对照运行`
      return
    }
    message.value = `已保存评测套件「${saved.name}」v${saved.revision}（尚未自动运行）`
  })
}

function loadSuiteHistoricalRun(runId: string) {
  void action(async () => {
    suiteRunDetail.value = await request<Entry>(`runs/${runId}`)
  })
}

function openDataset(item?: Link, inspect = false, autoSeed = false) {
  datasetReturnView.value = view.value === 'plan' || view.value === 'result' ? view.value : 'list'
  inline.value = view.value === 'plan'
  readOnly.value = inspect
  seedFromTarget.value = autoSeed
  void action(async () => {
    dataset.value = item ? await request<Entry>(`datasets/${item.id}`, undefined, item.revision) : undefined
    view.value = 'dataset'
  })
}

function closeDataset() {
  error.value = ''
  dataset.value = undefined
  seedFromTarget.value = false
  view.value = datasetReturnView.value
}

function saveDataset(data: {
  name: string
  description: string
  origin: Entry['origin']
  tier: DatasetTier
  template?: Subject
  cases: TrialCase[]
  case_specs?: Record<string, CaseSpec>
}) {
  void action(async () => {
    const saved = await request<Entry>('datasets', { ...(dataset.value && refOf(dataset.value)), ...data })
    update(saved)
    if (inline.value) {
      dataRef.value = refOf(saved)
      previewDataset.value = saved
      closeDataset()
    } else {
      closeDataset()
      navigateSection('datasets')
    }
    message.value = `已保存数据集「${saved.name}」v${saved.revision}（${datasetTiers[saved.tier || 'development'].badge} · ${saved.count} 条）`
  })
}

function saveTrialAsDataset(data: {
  name: string
  description: string
  origin: Entry['origin']
  tier: DatasetTier
  template?: Subject
  cases: TrialCase[]
}) {
  void action(async () => {
    const saved = await request<Entry>('datasets', data)
    update(saved)
    message.value = `已将试算样本沉淀为「${saved.name}」v${saved.revision}`
  })
}

function saveCustomEvaluator(payload: Omit<EvaluatorSpec, 'id' | 'revision' | 'builtin' | 'implemented'>) {
  void action(async () => {
    const saved = await request<Entry>('evaluators', payload)
    update(saved)
    message.value = `已注册评测器「${saved.name}」v${saved.revision}`
  })
}

function createReviewRecord(payload: {
  name: string
  failure_category: string
  decision: 'confirmed_issue' | 'needs_revision' | 'rejected_signal'
  run_id?: string
  case_id?: string
  production_diff: string
  reviewer_notes: string
  subject?: Subject
  proposed_case?: TrialCase
  promote_now?: boolean
}) {
  void action(async () => {
    const { promote_now, ...req } = payload
    const savedRev = await request<Entry>('reviews', {
      ...req,
      ...(current.value?.kind === 'plans' ? { plan: refOf(current.value), subject: current.value.subject } : {})
    })
    update(savedRev)
    if (promote_now && savedRev.review?.proposed_case) {
      const targetDS =
        current.value?.dataset && selectedDatasetMeta.value && !selectedDatasetMeta.value.archived
          ? refOf(selectedDatasetMeta.value)
          : undefined
      const promoted = await request<Entry>(`reviews/${savedRev.id}/promote`, {
        revision: savedRev.revision,
        ...(targetDS ? { target_dataset: targetDS } : { dataset_name: `${planName.value || savedRev.name} · 回归集` })
      })
      update(promoted)
      if (promoted.dataset) {
        const freshDS = await request<Entry>(`datasets/${promoted.dataset.id}`, undefined, promoted.dataset.revision)
        update(freshDS)
      }
      message.value = `已保存归因并追加生成回归数据集 v${promoted.dataset?.revision ?? 1}`
      return
    }
    message.value = `已保存归因记录「${savedRev.name}」`
  })
}

function promoteExistingReview(payload: { review: Entry; target_dataset?: Link; dataset_name?: string }) {
  void action(async () => {
    const promoted = await request<Entry>(`reviews/${payload.review.id}/promote`, {
      revision: payload.review.revision,
      target_dataset: payload.target_dataset,
      dataset_name: payload.dataset_name
    })
    update(promoted)
    if (promoted.dataset) {
      const freshDS = await request<Entry>(`datasets/${promoted.dataset.id}`, undefined, promoted.dataset.revision)
      update(freshDS)
    }
    message.value = `已追加生成回归数据集 v${promoted.dataset?.revision ?? 1}`
  })
}

function archive(item: Entry) {
  if (!item.archived && !window.confirm(`归档「${item.name}」？已有历史修订与运行记录会完整保留。`)) return
  void action(async () => {
    update(await request<Entry>(`${item.kind}/${item.id}/archive`, { revision: item.revision, archived: !item.archived }))
    message.value = item.archived ? `已恢复「${item.name}」` : `已归档「${item.name}」`
  })
}

function runSuiteNow(item: Entry) {
  void action(async () => {
    const planDetail = await request<Entry>(`plans/${item.id}`, undefined, item.revision)
    const record = await request<Entry>(`plans/${item.id}/run`, { revision: item.revision })
    const { report, ...meta } = record
    if (!report) throw new Error('缺少运行报告')
    update(meta)
    await openSuiteWorkbench(planDetail, undefined, 'experiment')
    suiteRunDetail.value = record
  })
}

function openStandaloneRun(item: Entry) {
  void action(async () => {
    const record = await request<Entry>(`runs/${item.id}`)
    if (!record.report) throw new Error('缺少运行报告')
    current.value = record
    view.value = 'result'
  })
}

function rerunFromReport() {
  const planId = view.value === 'plan' ? current.value?.id : current.value?.plan?.id
  if (!planId) return
  const planEntry = items.value.find(i => i.kind === 'plans' && i.id === planId)
  if (!planEntry || planEntry.archived) return
  runSuiteNow(planEntry)
}

function download(item: Entry) {
  void action(async () => {
    const record = item.kind === 'runs' ? item : await request<Entry>(`datasets/${item.id}`, undefined, item.revision)
    const link = document.createElement('a')
    link.href = URL.createObjectURL(new Blob([JSON.stringify(record, null, 2)], { type: 'application/json' }))
    link.download = `${item.kind}-${item.id}-v${item.revision}.json`
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 1000)
  })
}

function latest(item: Entry) {
  return lastRuns.value.get(linkKey(item))
}

function targetDisplayName(functionId?: string): string {
  if (!functionId) return '—'
  const found = catalog.value.find(t => t.function_id === functionId)
  return found ? found.name : functionId
}

function targetKindLabel(functionId?: string): string {
  const found = catalog.value.find(t => t.function_id === functionId)
  if (!found) return 'Function'
  return found.kind === 'aip_logic' ? 'AIP Logic' : '纯计算表达式'
}

function summarizeSampleValues(values: Record<string, unknown>): string {
  return Object.entries(values)
    .map(([k, v]) => `${k}=${typeof v === 'boolean' ? (v ? 'true' : 'false') : String(v)}`)
    .join(', ')
}

function previewVariantDiff(sample: TrialCase) {
  const sp = previewDataset.value?.case_specs?.[sample.id]
  if (!sp?.base_case_id) return []
  const baseSample = previewDataset.value?.cases?.find(c => c.id === sp.base_case_id)
  return computeWorldDiffLines(baseSample?.inputs, sample.inputs, sp.note)
}

function cancelDetailView() {
  if (route.query.function_id || String(route.query.section || 'plans') !== tab.value) {
    navigateSection(tab.value)
    return
  }
  list(tab.value)
}

useOntologyDetailNav(() => {
  if (view.value === 'plan') {
    const lr = suiteRunDetail.value
    const statusTone = lr
      ? lr.verdict === 'passed'
        ? 'ok'
        : lr.verdict === 'failed'
          ? 'err'
          : 'pending'
      : canSave.value
        ? 'ok'
        : 'pending'
    const statusLabel = lr
      ? (lr.redline_violations ?? 0) > 0
        ? '红线未过'
        : `${verdicts[lr.verdict || 'incomplete']} · ${lr.passed}/${lr.count}`
      : current.value
        ? `v${current.value.revision}`
        : '新建草稿'

    return {
      backLabel: `返回${sections.plans}`,
      title: planName.value.trim() || (current.value ? current.value.name : '新建评测套件'),
      subtitle: selected.value ? `${selected.value.function_id}@${selected.value.version}` : '待选被测函数',
      badgeKind: selected.value?.function_id || 'eval_suite',
      badgeResource: 'function',
      statusLabel,
      statusTone,
      tabs: [
        {
          id: 'contract',
          label: '1. 套件契约与判分器',
          count: criteria.value.length,
          icon: 'M9 5H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-4M9 3h6v4H9z'
        },
        {
          id: 'worlds',
          label: '2. 绑定数据集样本',
          count: previewDataset.value?.cases?.length ?? selectedDatasetMeta.value?.count,
          icon: 'M4 5h16v14H4zM4 9.5h16M9.5 9.5V19'
        },
        {
          id: 'experiment',
          label: '3. 运行对照报告',
          count: suiteRunsHistory.value.length || undefined,
          icon: 'M4 19h16M7 15V9m5 6V5m5 10v-4'
        },
        {
          id: 'gates',
          label: '4. 发布门禁 (待实现)',
          icon: 'M7 11V8a5 5 0 0 1 10 0v3M5 11h14v9H5z'
        }
      ],
      activeTab: suiteTab.value,
      summary: [
        {
          label: '版本对照',
          value: selected.value
            ? base.value
              ? `${base.value.version} → ${selected.value.version}`
              : `${selected.value.version} (单版本)`
            : '未选择'
        },
        {
          label: '锁定数据集',
          value:
            selectedDatasetMeta.value && dataRef.value
              ? `${selectedDatasetMeta.value.name} · v${dataRef.value.revision} (${datasetTiers[selectedDatasetMeta.value.tier || 'development'].badge})`
              : '未绑定'
        },
        {
          label: '生效判分项',
          value: `${criteria.value.length} 项（红线 ${criteria.value.filter(c => c.severity === 'redline').length} 项）`
        }
      ],
      onBack: cancelDetailView,
      onSelectTab: id => {
        if (id === 'contract' || id === 'worlds' || id === 'experiment' || id === 'gates') {
          suiteTab.value = id
        }
      }
    }
  }

  if (view.value === 'dataset') {
    return {
      backLabel:
        datasetReturnView.value === 'plan'
          ? '返回评测套件'
          : datasetReturnView.value === 'result'
            ? '返回运行报告'
            : `返回${sections.datasets}`,
      title: dataset.value?.name || '新建评测数据集',
      subtitle: dataset.value ? `${dataset.value.id.slice(0, 10)} · v${dataset.value.revision}` : '版本化标量样本集',
      badgeKind: dataset.value?.id || 'dataset',
      badgeResource: 'property',
      statusLabel: readOnly.value ? '只读快照' : dataset.value ? `编辑 v${dataset.value.revision}` : '新建草稿',
      statusTone: readOnly.value ? 'ok' : 'pending',
      summary: [
        {
          label: '当前分层',
          value: dataset.value?.tier ? datasetTiers[dataset.value.tier].label : 'Regression 回归集'
        },
        { label: '封存盲测分权', value: '待实现' }
      ],
      tabs: [],
      activeTab: 'dataset',
      onBack: closeDataset,
      onSelectTab: () => {}
    }
  }

  if (view.value === 'result' && current.value && savedReport.value) {
    const rep = savedReport.value
    const tone = rep.candidate.verdict === 'passed' ? 'ok' : rep.candidate.verdict === 'failed' ? 'err' : 'pending'
    return {
      backLabel: `返回${sections[tab.value]}`,
      title: current.value.name,
      subtitle: `运行 #${rep.id.slice(0, 10)}`,
      badgeKind: rep.candidate.function_id,
      badgeResource: 'function',
      statusLabel: `${(rep.redline_violations ?? 0) > 0 ? '红线未过' : verdicts[rep.candidate.verdict]} · ${rep.candidate.passed}/${rep.rows.length}`,
      statusTone: tone,
      summary: [
        { label: '被测函数', value: `${targetDisplayName(rep.candidate.function_id)} (${rep.candidate.function_id})` },
        {
          label: '版本对照',
          value: rep.baseline ? `${rep.baseline.version} → ${rep.candidate.version}` : rep.candidate.version
        },
        { label: '锁定数据集', value: `${current.value.dataset_name || '数据集'} · v${current.value.dataset?.revision ?? 1}` },
        { label: '数据集摘要', value: rep.dataset_digest.slice(0, 20) }
      ],
      tabs: [],
      activeTab: 'report',
      onBack: cancelDetailView,
      onSelectTab: () => {}
    }
  }

  return null
})
</script>

<template>
  <section class="ev-workbench oma-page" aria-label="评测中心" :aria-busy="busy">
    <div v-if="error && view === 'list'" class="ev-banner is-error" role="alert">
      <span class="ev-banner-main">
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9" /><path d="M12 8v5M12 16h.01" /></svg>
        <span>{{ error }}</span>
      </span>
      <button type="button" class="oma-btn sm" @click="load(false)">重试加载</button>
    </div>

    <div v-if="message && view === 'list'" class="ev-banner is-ok" role="status">
      <span class="ev-banner-main">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12 4.5 4.5L19 7" /></svg>
        <span>{{ message }}</span>
      </span>
    </div>

    <!-- ===================================================================== -->
    <!-- GOVERNANCE SECTIONS (评测器 / 复核与回归沉淀 / 发布准入门禁[待实现])     -->
    <!-- ===================================================================== -->
    <EvaluationSuiteGovernancePanels
      v-if="view === 'list' && (tab === 'evaluators' || tab === 'reviews' || tab === 'gates')"
      :mode="tab"
      :writable="writable"
      :busy="busy"
      :builtin-evaluators="builtinEvaluators"
      :custom-evaluators="items.filter(i => i.kind === 'evaluators')"
      :reviews="reviewsList"
      :datasets="sets"
      :catalog="catalog"
      @save-evaluator="saveCustomEvaluator"
      @archive-evaluator="archive"
      @create-review="createReviewRecord"
      @promote-review="promoteExistingReview"
      @open-dataset="link => openDataset(link, true)"
    />

    <!-- ===================================================================== -->
    <!-- DIRECTORY: SUITES / DATASETS / RUNS (Zero Hardcoded Industry Tree!)   -->
    <!-- ===================================================================== -->
    <template v-else-if="view === 'list'">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>{{ sections[tab] }}</h1>
          <span class="oma-count">({{ shown.length }})</span>
          <span class="oma-badge">纯计算隔离沙箱 · 确定性 Expression & 标量 AIP Logic</span>
        </div>

        <div class="oma-tools">
          <div v-if="tab === 'plans' && activeSuites.length > 0 && !archived" class="oma-pills" role="group" aria-label="按运行结果筛选套件">
            <button type="button" class="oma-pill" :class="{ active: suiteVerdictFilter === 'all' }" @click="suiteVerdictFilter = 'all'">
              全部 <b>{{ activeSuites.length }}</b>
            </button>
            <button type="button" class="oma-pill" :class="{ active: suiteVerdictFilter === 'passed' }" @click="suiteVerdictFilter = 'passed'">
              通过 <b>{{ suiteSummaryMetrics.passed }}</b>
            </button>
            <button type="button" class="oma-pill" :class="{ active: suiteVerdictFilter === 'failed' }" @click="suiteVerdictFilter = 'failed'">
              失败 <b>{{ suiteSummaryMetrics.failed }}</b>
            </button>
            <button
              type="button"
              class="oma-pill"
              :class="{ active: suiteVerdictFilter === 'incomplete' }"
              @click="suiteVerdictFilter = 'incomplete'"
            >
              待运行/不完整 <b>{{ suiteSummaryMetrics.incomplete }}</b>
            </button>
          </div>

          <div v-if="tab === 'runs' && totalInTab > 0" class="oma-pills" role="group" aria-label="按运行结论筛选">
            <button type="button" class="oma-pill" :class="{ active: verdictFilter === 'all' }" @click="verdictFilter = 'all'">
              全部 <b>{{ totalInTab }}</b>
            </button>
            <button type="button" class="oma-pill" :class="{ active: verdictFilter === 'passed' }" @click="verdictFilter = 'passed'">
              通过 <b>{{ items.filter(i => i.kind === 'runs' && i.verdict === 'passed').length }}</b>
            </button>
            <button type="button" class="oma-pill" :class="{ active: verdictFilter === 'failed' }" @click="verdictFilter = 'failed'">
              失败 <b>{{ items.filter(i => i.kind === 'runs' && i.verdict === 'failed').length }}</b>
            </button>
            <button
              type="button"
              class="oma-pill"
              :class="{ active: verdictFilter === 'incomplete' }"
              @click="verdictFilter = 'incomplete'"
            >
              不完整 <b>{{ items.filter(i => i.kind === 'runs' && i.verdict === 'incomplete').length }}</b>
            </button>
          </div>

          <div v-if="tab !== 'runs' && totalInTab > 0" class="oma-pills" role="group" aria-label="归档状态">
            <button type="button" class="oma-pill" :class="{ active: !archived }" @click="archived = false">
              使用中 <b>{{ count(tab) }}</b>
            </button>
            <button type="button" class="oma-pill" :class="{ active: archived }" @click="archived = true">
              已归档 <b>{{ items.filter(i => i.kind === tab && i.archived).length }}</b>
            </button>
          </div>

          <label v-if="totalInTab > 0" class="oma-search">
            <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model="query"
              type="search"
              aria-label="搜索评测记录"
              :placeholder="`搜索${sections[tab]}名称、函数或操作人…`"
            />
          </label>

          <button type="button" class="oma-btn" :disabled="busy" @click="load(false)">刷新</button>
          <button
            v-if="writable && tab !== 'runs'"
            type="button"
            class="oma-btn primary"
            :disabled="busy"
            @click="tab === 'datasets' ? openDataset() : openSuiteWorkbench()"
          >
            {{ tab === 'datasets' ? '＋ 新建数据集' : '＋ 新建评测套件' }}
          </button>
        </div>
      </header>

      <!-- Real Workspace Summary Strip (Only shown when real suites exist) -->
      <div v-if="tab === 'plans' && activeSuites.length > 0" class="ev-health-strip" aria-label="当前工作区套件运行统计">
        <div class="ev-health-cell">
          <span>使用中评测套件</span>
          <strong>{{ suiteSummaryMetrics.total }} 套</strong>
        </div>
        <div class="ev-health-cell">
          <span>最新运行通过</span>
          <strong class="is-pass">{{ suiteSummaryMetrics.passed }} 套</strong>
        </div>
        <div class="ev-health-cell">
          <span>最新运行未通过</span>
          <strong :class="{ 'is-fail': suiteSummaryMetrics.failed > 0 }">
            {{ suiteSummaryMetrics.failed }} 套
            <template v-if="suiteSummaryMetrics.redlineBlocked > 0">（含 {{ suiteSummaryMetrics.redlineBlocked }} 套红线违规）</template>
          </strong>
        </div>
        <div class="ev-health-cell">
          <span>尚未运行或不完整</span>
          <strong :class="{ 'is-warn': suiteSummaryMetrics.incomplete > 0 }">{{ suiteSummaryMetrics.incomplete }} 套</strong>
        </div>
        <div class="ev-health-cell">
          <span>待沉淀归因记录</span>
          <button type="button" class="oma-link-btn ev-health-link" @click="navigateSection('reviews')">
            {{ suiteSummaryMetrics.pendingReviews }} 条 →
          </button>
        </div>
      </div>

      <!-- Loading -->
      <div v-if="busy && !loadedOnce" class="oma-empty">
        <strong>正在同步当前工作区的评测目录与函数契约…</strong>
      </div>

      <!-- Honest Empty State (Shown whenever workspace has 0 items in this tab) -->
      <div v-else-if="isTrulyEmptyTab" class="ev-onboarding">
        <div class="ev-onboarding-head">
          <h2>
            {{
              tab === 'plans'
                ? '当前工作区暂无评测套件'
                : tab === 'datasets'
                  ? '当前工作区暂无评测数据集'
                  : '当前工作区暂无运行记录'
            }}
          </h2>
          <p>
            {{
              tab === 'plans'
                ? '新工作区默认为空，不会自动写入任何模拟数据。当前支持对确定性 Expression 与标量 AIP Logic 绑定版本化数据集执行对照评测；智能体会话轨迹、本体对象写沙箱与正式发布门禁拦截均为待实现状态。'
                : tab === 'datasets'
                  ? '支持手工录入标量样本、导入导出标准 JSON、或主动从现有函数单元测试/内置标量示例中复制生成不可变版本；封存盲测集标准答案物理分权待实现。'
                  : '保存评测套件不会自动执行求值。创建套件后主动点击「运行」，每次执行均会留存独立可回看的对照报告。'
            }}
          </p>
        </div>

        <div class="ev-workflow-strip" aria-label="开发与回归评测操作流程">
          <div class="ev-workflow-step">
            <div class="ev-step-head">
              <span class="ev-step-num">1</span>
              <strong>创建评测数据集</strong>
            </div>
            <p>录入或导入强类型标量输入与预期输出；每次修改自动追加新修订号 v(N+1)，既有评测保持原锁定版本。</p>
          </div>
          <div class="ev-workflow-step">
            <div class="ev-step-head">
              <span class="ev-step-num">2</span>
              <strong>配置套件与判分规则</strong>
            </div>
            <p>绑定候选版本与历史基线，可配置输出端口精确匹配、独立纯计算函数复算（防自评校验）与布尔输出红线。</p>
          </div>
          <div class="ev-workflow-step">
            <div class="ev-step-head">
              <span class="ev-step-num">3</span>
              <strong>对照运行与失败沉淀</strong>
            </div>
            <p>逐例核对输出差分与 AIP Logic 步骤轨迹，对失败样本登记归因并一键追加生成回归数据集新版本。</p>
          </div>
        </div>

        <div v-if="writable" class="ev-onboarding-actions">
          <template v-if="tab === 'plans'">
            <button v-if="sets.length" type="button" class="oma-btn primary" @click="openSuiteWorkbench()">
              ＋ 新建评测套件
            </button>
            <button v-else type="button" class="oma-btn primary" @click="openDataset()">
              ＋ 新建空白数据集
            </button>
            <button
              v-if="!sets.length && defaultSeedTarget?.cases?.length"
              type="button"
              class="oma-btn"
              @click="openDataset(undefined, false, true)"
            >
              从「{{ defaultSeedTarget.name }}」用例新建数据集
            </button>
            <button v-if="catalog.length" type="button" class="oma-btn" @click="navigateSection('trial')">
              打开交互对比试算 →
            </button>
          </template>

          <template v-else-if="tab === 'datasets'">
            <button type="button" class="oma-btn primary" @click="openDataset()">＋ 新建空白数据集</button>
            <button
              v-if="defaultSeedTarget?.cases?.length"
              type="button"
              class="oma-btn"
              @click="openDataset(undefined, false, true)"
            >
              从「{{ defaultSeedTarget.name }}」用例复制新建
            </button>
          </template>

          <template v-else>
            <button type="button" class="oma-btn primary" @click="navigateSection('plans')">
              前往评测套件
            </button>
          </template>
        </div>
      </div>

      <!-- Filtered Empty State (Only when items exist in DB, just filtered to 0) -->
      <div v-else-if="!shown.length" class="oma-empty">
        <strong>没有匹配当前筛选条件的{{ sections[tab] }}</strong>
        <button
          type="button"
          class="oma-btn"
          @click="query = ''; suiteVerdictFilter = 'all'; verdictFilter = 'all'; archived = false"
        >
          清除筛选条件
        </button>
      </div>

      <!-- Full-Width Clean OMA Table -->
      <div v-else class="oma-table-wrap">
        <table class="oma-table" :aria-label="`${sections[tab]}列表`">
          <thead>
            <tr>
              <th>{{ tab === 'runs' ? '所属套件与运行编号' : `${sections[tab]}名称` }}</th>
              <th>{{ tab === 'datasets' ? '来源与端口契约模板' : '被测函数与版本对照' }}</th>
              <th>{{ tab === 'datasets' ? '样本数与分层' : '锁定数据集' }}</th>
              <th v-if="tab !== 'datasets'">{{ tab === 'plans' ? '最新运行结果' : '结论与通过数' }}</th>
              <th>操作人 / 时间</th>
              <th class="col-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in shown"
              :key="`${item.kind}-${item.id}-${item.revision}`"
              :class="{ 'is-redline-row': (latest(item)?.redline_violations ?? item.redline_violations ?? 0) > 0 }"
              @click="
                item.kind === 'runs'
                  ? openStandaloneRun(item)
                  : item.kind === 'datasets'
                    ? openDataset(item, !writable || item.archived)
                    : openSuiteWorkbench(item, undefined, latest(item) ? 'experiment' : 'contract')
              "
            >
              <td class="ev-col-primary">
                <div class="oma-name-cell">
                  <OntologyBadge
                    :kind="item.subject?.function_id || item.id"
                    :resource="item.kind === 'datasets' ? 'property' : 'function'"
                    :size="22"
                  />
                  <div class="ev-cell-stack">
                    <strong class="ev-suite-name-text">{{ item.name }}</strong>
                    <span class="ev-cell-title">
                      <span class="oma-badge">v{{ item.plan?.revision ?? item.revision }}</span>
                      <code v-if="item.kind === 'runs'" class="oma-mono">{{ item.id.slice(0, 12) }}</code>
                      <span v-else-if="item.description" class="ev-cell-desc">{{ item.description }}</span>
                    </span>
                  </div>
                </div>
              </td>

              <td>
                <div v-if="item.subject" class="ev-cell-stack">
                  <span class="ev-cell-title">
                    <span>{{ targetDisplayName(item.subject.function_id) }}</span>
                    <span class="oma-badge">{{ targetKindLabel(item.subject.function_id) }}</span>
                  </span>
                  <div class="ev-version-flow">
                    <span>{{ item.subject.function_id }}</span>
                    <template v-if="item.subject.baseline">
                      <span class="ev-version-chip">{{ item.subject.baseline.version }}</span>
                      <span aria-hidden="true">→</span>
                    </template>
                    <span class="ev-version-chip is-candidate">{{ item.subject.candidate.version }}</span>
                  </div>
                </div>
                <div v-else class="ev-cell-stack">
                  <span>{{ origins[item.origin] || item.origin }}</span>
                  <code v-if="item.template" class="oma-mono">
                    模板: {{ item.template.function_id }}@{{ item.template.candidate.version }}
                  </code>
                </div>
              </td>

              <td @click.stop>
                <div v-if="item.dataset" class="ev-cell-stack">
                  <button
                    type="button"
                    class="ev-dataset-link"
                    :disabled="busy"
                    @click="openDataset(item.dataset, true)"
                  >
                    <span>{{ item.dataset_name }} · v{{ item.dataset.revision }}</span>
                  </button>
                  <span class="ev-field-hint ev-nowrap">
                    {{ datasetTiers[item.tier || 'development'].badge }} · {{ item.count }} 条
                  </span>
                </div>
                <div v-else class="ev-cell-stack">
                  <span class="ev-nowrap"><strong>{{ item.count }}</strong> 条样本</span>
                  <span class="oma-badge">{{ datasetTiers[item.tier || 'development'].badge }}</span>
                </div>
              </td>

              <td v-if="item.kind === 'plans'" class="ev-nowrap" @click.stop>
                <button
                  v-if="latest(item)"
                  type="button"
                  class="ev-verdict"
                  :class="latest(item)!.verdict"
                  :disabled="busy"
                  @click="openSuiteWorkbench(item, undefined, 'experiment')"
                >
                  <i class="ev-dot" aria-hidden="true" />
                  <template v-if="(latest(item)!.redline_violations ?? 0) > 0">
                    红线未过 · {{ latest(item)!.redline_violations }}次
                  </template>
                  <template v-else>
                    {{ verdicts[latest(item)!.verdict!] }} · {{ latest(item)!.passed }}/{{ latest(item)!.count }}
                  </template>
                </button>
                <span v-else class="ev-verdict incomplete">
                  <i class="ev-dot" aria-hidden="true" />
                  尚未运行
                </span>
              </td>

              <td v-else-if="item.kind === 'runs'" class="ev-nowrap">
                <span v-if="item.verdict" class="ev-verdict" :class="item.verdict">
                  <i class="ev-dot" aria-hidden="true" />
                  {{ (item.redline_violations ?? 0) > 0 ? '红线未过' : verdicts[item.verdict] }} · {{ item.passed }}/{{ item.count }}
                </span>
              </td>

              <td class="ev-nowrap">
                <div class="ev-cell-stack">
                  <span>{{ item.actor }}</span>
                  <small class="ev-field-hint">{{ stamp(item.updated_at) }}</small>
                </div>
              </td>

              <td class="col-right" @click.stop>
                <div class="oma-row-actions">
                  <button
                    v-if="item.kind === 'runs'"
                    type="button"
                    class="oma-btn sm"
                    :disabled="busy"
                    @click="openStandaloneRun(item)"
                  >
                    查看报告 →
                  </button>
                  <button
                    v-if="item.kind === 'datasets'"
                    type="button"
                    class="oma-btn sm"
                    :disabled="busy"
                    @click="openDataset(item, true)"
                  >
                    查看
                  </button>
                  <template v-if="writable && item.kind !== 'runs'">
                    <template v-if="!item.archived">
                      <button
                        v-if="item.kind === 'plans'"
                        type="button"
                        class="oma-btn sm primary"
                        :disabled="busy"
                        @click="runSuiteNow(item)"
                      >
                        运行
                      </button>
                      <button
                        v-else
                        type="button"
                        class="oma-btn sm primary"
                        :disabled="busy"
                        @click="openSuiteWorkbench(undefined, item)"
                      >
                        创建套件
                      </button>
                      <button
                        type="button"
                        class="oma-btn sm"
                        :disabled="busy"
                        @click="item.kind === 'plans' ? openSuiteWorkbench(item, undefined, 'contract') : openDataset(item)"
                      >
                        编辑
                      </button>
                    </template>
                    <button type="button" class="oma-btn sm" :disabled="busy" @click="archive(item)">
                      {{ item.archived ? '恢复' : '归档' }}
                    </button>
                  </template>
                  <button
                    v-if="item.kind === 'datasets'"
                    type="button"
                    class="oma-btn sm"
                    @click="download(item)"
                  >
                    导出
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ===================================================================== -->
    <!-- IN-SUITE 4-TAB WORKBENCH (Only Real Enforced Controls + 待实现 Badges) -->
    <!-- ===================================================================== -->
    <div v-else-if="view === 'plan'" class="ev-suite-host">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>{{ planName.trim() || (current ? current.name : '新建评测套件') }}</h1>
          <span class="oma-badge" :class="current ? 'ok' : 'pending'">
            {{ current ? `契约 v${current.revision}` : '草稿编辑中' }}
          </span>
        </div>

        <div class="oma-tools">
          <button type="button" class="oma-btn" :disabled="busy" @click="cancelDetailView">返回列表</button>
          <button
            v-if="writable"
            type="button"
            class="oma-btn"
            :disabled="busy || !canSave"
            @click="savePlan(false)"
          >
            {{ current ? '保存套件修订' : '保存套件（不运行）' }}
          </button>
          <button
            v-if="writable"
            type="button"
            class="oma-btn primary"
            :disabled="busy || !canSave"
            @click="savePlan(true)"
          >
            保存并立即运行 ▶
          </button>
        </div>
      </header>

      <div v-if="error || antiSelfGradeError" class="ev-banner is-error" role="alert">
        <span class="ev-banner-main">
          <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9" /><path d="M12 8v5M12 16h.01" /></svg>
          <span>{{ error || antiSelfGradeError }}</span>
        </span>
      </div>

      <div v-if="message" class="ev-banner is-ok" role="status">
        <span class="ev-banner-main">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12 4.5 4.5L19 7" /></svg>
          <span>{{ message }}</span>
        </span>
      </div>

      <!-- SUITE TAB 1: 套件契约与判分器 -->
      <fieldset v-if="suiteTab === 'contract'" class="oma-closed-loop" :disabled="busy || !writable">
        <div class="oma-loop-main oma-form-stack">
          <section class="oma-card">
            <div class="oma-card-head">
              <strong>套件基本定义与锁定数据集</strong>
              <span class="ev-field-hint">保存仅校验契约，不会自动执行或改动原函数</span>
            </div>
            <div class="oma-card-body">
              <div class="ev-field-grid">
                <label class="ev-field">
                  <span class="ev-field-label">评测套件名称</span>
                  <input v-model="planName" class="ev-input" required maxlength="128" placeholder="填写评测套件名称" />
                </label>
                <label class="ev-field">
                  <span class="ev-field-label">
                    <span>锁定数据集修订版</span>
                    <button type="button" class="oma-link-btn" @click="openDataset()">＋ 内联新建数据集</button>
                  </span>
                  <select
                    :value="dataRef ? linkKey(dataRef) : ''"
                    class="ev-select"
                    required
                    @change="
                      ($event.target as HTMLSelectElement).value
                        ? (dataRef = sets.find(s => linkKey(s) === ($event.target as HTMLSelectElement).value) &&
                            refOf(sets.find(s => linkKey(s) === ($event.target as HTMLSelectElement).value)!))
                        : (dataRef = undefined)
                    "
                  >
                    <option value="">请选择已保存的数据集版本…</option>
                    <option v-if="pinned && dataRef" :value="linkKey(dataRef)">
                      已锁定历史修订 (v{{ dataRef.revision }})
                    </option>
                    <option v-for="s in sets" :key="linkKey(s)" :value="linkKey(s)">
                      {{ s.name }} · v{{ s.revision }} · {{ datasetTiers[s.tier || 'development'].badge }} ({{ s.count }} 条)
                    </option>
                  </select>
                </label>
              </div>

              <label class="ev-field">
                <span class="ev-field-label">评测目的与边界说明（选填）</span>
                <input v-model="notes" class="ev-input" maxlength="512" placeholder="说明本次版本对照要验证的逻辑变更点" />
              </label>
            </div>
          </section>

          <section class="oma-card">
            <div class="oma-card-head">
              <strong>被测函数与版本对照 (Candidate vs Baseline)</strong>
              <span class="oma-badge pending">Rule / Skill / Agent / Journey 被测接入：待实现</span>
            </div>
            <div class="oma-card-body">
              <div class="ev-field-grid">
                <label class="ev-field">
                  <span class="ev-field-label">候选版本 (Candidate · 仅无副作用纯计算函数)</span>
                  <select :value="candidate" class="ev-select" required @change="onPickCandidate(($event.target as HTMLSelectElement).value)">
                    <option value="" disabled>选择候选函数版本…</option>
                    <option v-for="t in catalog" :key="targetKey(t)" :value="targetKey(t)">{{ targetName(t) }}</option>
                  </select>
                </label>
                <label class="ev-field">
                  <span class="ev-field-label">对照基线版本 (Baseline)</span>
                  <select v-model="baseline" class="ev-select" :disabled="!previous.length">
                    <option value="">不对照基线（单版本求值）</option>
                    <option v-for="t in previous" :key="targetKey(t)" :value="targetKey(t)">{{ targetName(t) }}</option>
                  </select>
                </label>
              </div>

              <div v-if="selected" class="ev-port-strip">
                <div class="ev-port-col">
                  <span>输入端口签名 ({{ selected.inputs.length }})</span>
                  <div class="ev-port-tags">
                    <span v-for="p in selected.inputs" :key="p.name" class="ev-port-tag">
                      {{ p.name }}: <em>{{ p.type }}</em>
                    </span>
                  </div>
                </div>
                <div class="ev-port-col">
                  <span>输出端口签名 ({{ selected.outputs.length }})</span>
                  <div class="ev-port-tags">
                    <span v-for="p in selected.outputs" :key="p.name" class="ev-port-tag">
                      {{ p.name }}: <em>{{ p.type }}</em>
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </section>

          <section class="oma-card">
            <div class="oma-card-head">
              <strong>生效判分规则（真实参与服务端求值 · 点击行在右侧配置）</strong>
              <div class="oma-tools">
                <button type="button" class="oma-btn sm" @click="addCriterion('must')">＋ 独立复算标准</button>
                <button
                  type="button"
                  class="oma-btn sm"
                  :disabled="!selected?.outputs.some(o => o.type === 'boolean' || o.type === 'bool')"
                  title="当被测函数含有布尔输出端口时可添加布尔禁值红线"
                  @click="addCriterion('redline')"
                >
                  ＋ 布尔端口红线
                </button>
              </div>
            </div>
            <div class="oma-table-wrap">
              <table class="oma-table" aria-label="生效判分规则表">
                <thead>
                  <tr>
                    <th>编号</th>
                    <th>规则说明</th>
                    <th>绑定评测器</th>
                    <th>性质</th>
                    <th class="col-right">操作</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="(crit, cIdx) in criteria"
                    :key="cIdx"
                    :class="{ 'is-selected': activeCriterionIdx === cIdx }"
                    @click="activeCriterionIdx = cIdx"
                  >
                    <td class="ev-nowrap"><code class="oma-mono">{{ crit.id }}</code></td>
                    <td><strong>{{ crit.title }}</strong></td>
                    <td><code class="oma-mono">{{ crit.evaluator_id }}</code></td>
                    <td class="ev-nowrap">
                      <span v-if="crit.severity === 'redline'" class="ev-verdict is-regressed">
                        布尔红线 ({{ crit.redline_port || '未选端口' }})
                      </span>
                      <span v-else class="ev-verdict passed">必达匹配</span>
                    </td>
                    <td class="col-right" @click.stop>
                      <button
                        type="button"
                        class="oma-btn sm"
                        :disabled="criteria.length <= 1"
                        @click="removeCriterion(cIdx)"
                      >
                        移除
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <!-- Honest Pending Roadmap Disclosure (Zero Mock Form Inputs) -->
          <section class="oma-card">
            <div class="oma-card-head">
              <strong>后续规划能力边界（当前未接入运行，不提供模拟配置）</strong>
            </div>
            <div class="oma-card-body">
              <div class="ev-pending-grid">
                <div v-for="p in pendingSuiteCapabilities" :key="p.name" class="ev-pending-item">
                  <span>{{ p.name }}</span>
                  <span class="ev-verdict incomplete">{{ p.status }}</span>
                </div>
              </div>
            </div>
          </section>
        </div>

        <!-- Right Evaluator Configuration Inspector -->
        <aside class="oma-loop-bench" aria-label="当前判分器参数配置">
          <template v-if="selectedCriterion">
            <div class="oma-loop-head">
              <strong>{{ selectedCriterion.id }} · 判分器参数</strong>
              <span class="ev-verdict" :class="antiSelfGradeError ? 'is-regressed' : 'passed'">
                {{ antiSelfGradeError ? '配置待修正' : '契约校验就绪' }}
              </span>
            </div>

            <div class="oma-card">
              <div class="oma-card-body">
                <label class="ev-field">
                  <span class="ev-field-label">编号与规则名称</span>
                  <div class="ev-id-title-row">
                    <input v-model="selectedCriterion.id" class="ev-input is-mono" maxlength="16" />
                    <input v-model="selectedCriterion.title" class="ev-input" maxlength="128" />
                  </div>
                </label>

                <label class="ev-field">
                  <span class="ev-field-label">选择评测器（未实现项已禁用）</span>
                  <select v-model="selectedCriterion.evaluator_id" class="ev-select">
                    <option
                      v-for="ev in allEvaluatorChoices"
                      :key="ev.id"
                      :value="ev.id"
                      :disabled="!ev.implemented"
                    >
                      {{ ev.name }}
                    </option>
                  </select>
                </label>

                <label class="ev-field">
                  <span class="ev-field-label">判定性质</span>
                  <select v-model="selectedCriterion.severity" class="ev-select">
                    <option value="must">必达标准（全样本输出一致）</option>
                    <option value="redline">布尔输出红线（命中即一票否决）</option>
                  </select>
                </label>

                <label
                  v-if="selectedCriterion.severity === 'redline' || selectedCriterion.evaluator_id === 'ev_redline_port_guard'"
                  class="ev-field"
                >
                  <span class="ev-field-label">选择监控的布尔输出端口（输出 true 判违规）</span>
                  <select
                    :value="selectedCriterion.redline_port || ''"
                    class="ev-select is-mono"
                    @change="
                      selectedCriterion.redline_port = ($event.target as HTMLSelectElement).value || undefined;
                      selectedCriterion.forbidden_bool = true
                    "
                  >
                    <option value="">请选择布尔输出端口…</option>
                    <option
                      v-for="p in (selected?.outputs ?? []).filter(o => o.type === 'boolean' || o.type === 'bool')"
                      :key="p.name"
                      :value="p.name"
                    >
                      {{ p.name }} (禁止输出 true)
                    </option>
                  </select>
                </label>

                <label
                  v-if="selectedCriterion.evaluator_id === 'ev_independent_recalc'"
                  class="ev-field"
                >
                  <span class="ev-field-label">绑定独立复算函数（服务端禁止引用被测函数自身）</span>
                  <select
                    :value="selectedCriterion.ref_function ? subjectKey(selectedCriterion.ref_function) : ''"
                    class="ev-select"
                    @change="
                      ($event.target as HTMLSelectElement).value
                        ? (selectedCriterion.ref_function = subjectOf(
                            catalog.find(t => targetKey(t) === ($event.target as HTMLSelectElement).value)!
                          ))
                        : (selectedCriterion.ref_function = undefined)
                    "
                  >
                    <option value="">请选择相同端口契约的独立纯计算函数…</option>
                    <option v-for="t in catalog" :key="targetKey(t)" :value="targetKey(t)">
                      {{ targetName(t) }}
                    </option>
                  </select>
                </label>
              </div>
            </div>
          </template>
        </aside>
      </fieldset>

      <!-- SUITE TAB 2: 绑定数据集样本 -->
      <div v-else-if="suiteTab === 'worlds'" class="ev-worlds-tab">
        <div class="ev-worlds-bar">
          <div class="ev-worlds-meta">
            <strong>绑定数据集：{{ previewDataset?.name || selectedDatasetMeta?.name || '未绑定' }}</strong>
            <span v-if="previewDataset || selectedDatasetMeta" class="oma-badge">
              v{{ (previewDataset || selectedDatasetMeta)?.revision }} ·
              {{ datasetTiers[(previewDataset || selectedDatasetMeta)?.tier || 'development'].label }}
            </span>
          </div>
          <div class="oma-tools">
            <button
              v-if="dataRef"
              type="button"
              class="oma-btn primary"
              @click="openDataset(dataRef, !writable)"
            >
              {{ writable ? '编辑数据集（保存为新版本）→' : '查看数据集快照 →' }}
            </button>
          </div>
        </div>

        <div v-if="previewBusy" class="oma-empty">
          <strong>正在读取数据集样本快照…</strong>
        </div>

        <div v-else-if="!previewDataset?.cases?.length" class="oma-empty">
          <strong>尚未绑定数据集</strong>
          <span>请先在「1. 套件契约与判分器」中选择或新建数据集。</span>
        </div>

        <div v-else class="oma-table-wrap">
          <table class="oma-table" aria-label="锁定数据集样本预览">
            <thead>
              <tr>
                <th>样本编号</th>
                <th>场景名称</th>
                <th>输入参数 / 与关联基准的实际参数差异</th>
                <th>预期输出</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="sample in previewDataset.cases" :key="sample.id">
                <td class="ev-nowrap">
                  <code class="oma-mono">{{ sample.id }}</code>
                  <span v-if="previewDataset.case_specs?.[sample.id]?.base_case_id" class="oma-badge">
                    对照 {{ previewDataset.case_specs?.[sample.id]?.base_case_id }}
                  </span>
                </td>
                <td><strong>{{ sample.name || '未命名样本' }}</strong></td>
                <td>
                  <div v-if="previewVariantDiff(sample).length" class="ev-inline-diffs">
                    <code
                      v-for="(dLine, dIdx) in previewVariantDiff(sample)"
                      :key="dIdx"
                      class="ev-inline-diff-chip"
                      :class="`is-${dLine.tone}`"
                    >
                      {{ dLine.text }}
                    </code>
                  </div>
                  <code v-else class="oma-mono">{{ summarizeSampleValues(sample.inputs) }}</code>
                </td>
                <td><code class="oma-mono">{{ summarizeSampleValues(sample.expected) }}</code></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- SUITE TAB 3: 运行对照报告 -->
      <div v-else-if="suiteTab === 'experiment'" class="ev-exp-tab">
        <div v-if="suiteRunsHistory.length > 1" class="ev-worlds-bar">
          <span class="ev-field-hint">切换该套件历史运行记录：</span>
          <select
            :value="suiteRunDetail?.id || ''"
            class="oma-select"
            @change="loadSuiteHistoricalRun(($event.target as HTMLSelectElement).value)"
          >
            <option v-for="r in suiteRunsHistory" :key="r.id" :value="r.id">
              运行 #{{ r.id.slice(0, 10) }} · {{ stamp(r.updated_at) }} ({{ verdicts[r.verdict || 'incomplete'] }} {{ r.passed }}/{{ r.count }})
            </option>
          </select>
        </div>

        <EvaluationTrialView
          v-if="suiteRunDetail && suiteEmbeddedReport"
          embedded
          :choices="catalog"
          :saved="suiteEmbeddedReport"
          :run-meta="suiteRunDetail"
          :can-rerun="writable && Boolean(current && !current.archived)"
          :can-review="writable"
          @download="download(suiteRunDetail)"
          @rerun="rerunFromReport"
          @inspect-dataset="suiteRunDetail.dataset && openDataset(suiteRunDetail.dataset, true)"
          @submit-review="createReviewRecord"
        />

        <div v-else class="oma-empty">
          <strong>当前评测套件尚未运行</strong>
          <span>点击右上角「保存并立即运行 ▶」执行隔离求值。</span>
        </div>
      </div>

      <!-- SUITE TAB 4: 发布门禁（待实现） -->
      <EvaluationSuiteGovernancePanels
        v-else-if="suiteTab === 'gates'"
        mode="gates"
        embedded
        :writable="writable"
        :busy="busy"
        :builtin-evaluators="builtinEvaluators"
        :custom-evaluators="customEvaluators"
        :reviews="reviewsList"
        :datasets="sets"
        :catalog="catalog"
        :current-suite="current"
        :latest-run="suiteRunDetail"
        :latest-report="suiteEmbeddedReport"
      />
    </div>

    <!-- ===================================================================== -->
    <!-- DATASET EDITOR                                                        -->
    <!-- ===================================================================== -->
    <EvaluationDatasetEditor
      v-else-if="view === 'dataset'"
      :item="dataset"
      :targets="catalog"
      :initial="inline ? selected : defaultSeedTarget"
      :auto-seed="seedFromTarget && !dataset"
      :readonly="readOnly"
      :busy="busy"
      @cancel="closeDataset"
      @save="saveDataset"
    />

    <!-- ===================================================================== -->
    <!-- STANDALONE RUN REPORT                                                 -->
    <!-- ===================================================================== -->
    <template v-else-if="view === 'result' && current && savedReport">
      <EvaluationTrialView
        :choices="catalog"
        :saved="savedReport"
        :run-meta="current"
        :can-rerun="writable && Boolean(current.plan)"
        :can-review="writable"
        @back="cancelDetailView"
        @download="download(current)"
        @rerun="rerunFromReport"
        @inspect-dataset="current.dataset && openDataset(current.dataset, true)"
        @submit-review="createReviewRecord"
      />
    </template>

    <!-- ===================================================================== -->
    <!-- INTERACTIVE COMPARISON TRIAL                                          -->
    <!-- ===================================================================== -->
    <EvaluationTrialView
      v-else-if="view === 'trial'"
      :choices="catalog"
      :can-save-dataset="writable"
      @save-dataset="saveTrialAsDataset"
    />
  </section>
</template>
