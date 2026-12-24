<script setup lang="ts">
import { computed, h, onMounted, reactive, ref, watch } from 'vue'
import { cognitiveFetch } from '../../api/cognitiveFetch'
import { publishedBaseline } from './model'
import SkillBoundaryStudio from './SkillBoundaryStudio.vue'
import iconsText from '../../../../../docs/engineering/progress/lucide.json?raw'
import './studio.css'

const props = withDefaults(
  defineProps<{
    embedded?: boolean
    functionId?: string
    functionVersion?: string
    functionName?: string
  }>(),
  {
    embedded: false,
    functionId: 'guarantee_review',
    functionVersion: '',
    functionName: ''
  }
)

const emit = defineEmits<{
  backToCatalog: []
  openSkillsRoute: []
}>()

const baseIcons = JSON.parse(iconsText) as Record<string, string>
const extraIcons: Record<string, string> = {
  Play: '<polygon points="6 3 20 12 6 21 6 3" />',
  Sparkles:
    '<path d="M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z" />',
  Terminal: '<polyline points="4 17 10 11 4 5" /><line x1="12" x2="20" y1="19" y2="19" />',
  Copy: '<rect width="14" height="14" x="8" y="8" rx="2" ry="2" /><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2" />',
  Sliders:
    '<line x1="4" x2="4" y1="21" y2="14" /><line x1="4" x2="4" y1="10" y2="3" /><line x1="12" x2="12" y1="21" y2="12" /><line x1="12" x2="12" y1="8" y2="3" /><line x1="20" x2="20" y1="21" y2="16" /><line x1="20" x2="20" y1="12" y2="3" /><line x1="2" x2="6" y1="14" y2="14" /><line x1="10" x2="14" y1="8" y2="8" /><line x1="18" x2="22" y1="16" y2="16" />',
  CheckSquare: '<path d="m9 11 3 3L22 4" /><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" />',
  Link2:
    '<path d="M9 17H7A5 5 0 0 1 7 7h2" /><path d="M15 7h2a5 5 0 1 1 0 10h-2" /><line x1="8" x2="16" y1="12" y2="12" />',
  Plus: '<path d="M5 12h14" /><path d="M12 5v14" />',
  Trash2:
    '<path d="M3 6h18" /><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6" /><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2" />',
  ArrowLeft: '<path d="m12 19-7-7 7-7" /><path d="M19 12H5" />',
  ArrowUp: '<path d="m5 12 7-7 7 7" /><path d="M12 19V5" />',
  ArrowDown: '<path d="M12 5v14" /><path d="m19 12-7 7-7-7" />',
  ArrowUpRight: '<path d="M7 7h10v10" /><path d="M7 17 17 7" />',
  ChevronsRight: '<path d="m6 17 5-5-5-5" /><path d="m13 17 5-5-5-5" />'
}

const Icon = (p: { name: string; size?: number }) =>
  h('svg', {
    width: p.size || 15,
    height: p.size || 15,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    'stroke-width': 1.8,
    'stroke-linecap': 'round',
    'stroke-linejoin': 'round',
    'aria-hidden': true,
    innerHTML: extraIcons[p.name] || baseIcons[p.name] || baseIcons.CircleDot
  })

// ── Real Backend AIP Logic IR Types ──
export type ScalarPortType =
  | 'string'
  | 'money_fen'
  | 'rate_bps'
  | 'integer'
  | 'decimal'
  | 'boolean'
  | 'date'
  | 'credit_code'

export type DynamicPort = {
  kind: 'value'
  name: string
  type: ScalarPortType
  term_ref?: string
  required: boolean
}

export type DynamicFilter = {
  property: string
  operator: 'eq' | 'neq' | 'gt' | 'gte' | 'lt' | 'lte' | 'contains'
  value: string
}

export type DynamicBlockKind =
  | 'object_query'
  | 'ontology_query'
  | 'call_function'
  | 'expression'
  | 'conditional'
  | 'loop'
  | 'use_llm'
  | 'decision_rule'

export type DynamicBlock = {
  id: string
  kind: DynamicBlockKind
  title: string
  output_var: string
  // object_query & ontology_query
  entity_type?: string
  id_from_input?: string
  filters?: DynamicFilter[]
  extract_fields?: string[]
  aggregate?: '' | 'first' | 'count' | 'sum' | 'max' | 'min'
  metric_field?: string
  return_limit?: number
  // call_function
  function_ref?: string
  function_version?: string
  arg_bindings?: Record<string, string>
  // expression
  expression?: string
  // conditional
  condition_expr?: string
  then_expr?: string
  else_expr?: string
  // loop
  over_var?: string
  item_var?: string
  filter_expr?: string
  map_expr?: string
  reduce_op?: 'count' | 'sum' | 'max' | 'min' | 'any' | 'all'
  // use_llm
  pinned_model?: string
  system_prompt?: string
  task_prompt_variables?: string[]
  evidence_span_limit?: number
  enforce_input_set_ids?: boolean
  fallback_expr?: string
  // decision_rule
  threshold_fen?: number
  inclusive?: boolean
}

export type ServerUnitTestCase = {
  id: string
  name: string
  inputs: Record<string, any>
  expected: Record<string, any>
}

export type ServerStepTrace = {
  block_id: string
  title: string
  kind: string
  output_var: string
  state: string
  duration_ms: number
  output_value?: any
  detail: string
  rendered_prompt?: string
  evidence_refs?: string[]
}

export type ServerTestRow = {
  id: string
  name: string
  inputs: Record<string, any>
  expected: Record<string, any>
  outputs?: Record<string, any>
  passed: boolean
  error?: string
  duration_ms: number
}

export type ServerRunRecord = {
  run_id: string
  function_id: string
  version: string
  inputs: Record<string, any>
  outputs: Record<string, any>
  digest: string
  duration_ms: number
  created_at: string
}

const scalarOptions: { value: ScalarPortType; label: string }[] = [
  { value: 'string', label: 'String (文本/主键)' },
  { value: 'money_fen', label: 'Money_fen (金额·分)' },
  { value: 'rate_bps', label: 'Rate_bps (万分比·bps)' },
  { value: 'integer', label: 'Integer (精确整数)' },
  { value: 'decimal', label: 'Decimal (数值)' },
  { value: 'boolean', label: 'Boolean (布尔)' },
  { value: 'date', label: 'Date (日期 YYYY-MM-DD)' },
  { value: 'credit_code', label: 'Credit_code (统一社会信用代码)' }
]

const blockKindLabel: Record<DynamicBlockKind, string> = {
  object_query: '对象查询',
  ontology_query: '关联核查',
  call_function: '调用函数',
  expression: '公式计算',
  conditional: '条件分支',
  loop: '集合循环',
  use_llm: 'Use LLM',
  decision_rule: '对账裁决'
}

const isLiveHttp = typeof window !== 'undefined' && /^https?:$/.test(window.location.protocol)
const activeFunctionId = computed(() => (props.functionId || 'guarantee_review').replace(/\./g, '_'))

const activeSurface = ref<'logic' | 'skill'>('logic')
const canvasMode = ref<'spine' | 'diff'>('spine')
const rightDrawer = ref<'config' | 'run' | 'tests' | 'runs' | 'uses'>('run')
const showDebugger = ref(false)
const expandedTestId = ref<string>('')
const loadingDef = ref(false)
const savingDraft = ref(false)
const deletingDraft = ref(false)
const status = ref('')
const copyFeedback = ref('')
const exposedAsMcpTool = ref(true)

// ── Live Ontology & Function Catalog Metadata ──
type CatalogObjectMeta = { id: string; name: string; properties: string[]; links: string[] }
type ReadyFnMeta = { id: string; name: string; version: string; inputs: DynamicPort[]; outputs: DynamicPort[] }

const catalogObjects = ref<CatalogObjectMeta[]>([])
const callableFunctions = ref<ReadyFnMeta[]>([])
const knownVersionsForId = ref<string[]>([])

// ── Unified Real Backend Function State (Zero Frontend Simulation) ──
const dynName = ref(props.functionName || '')
const dynDescription = ref('')
const dynVersion = ref(props.functionVersion || '1.0.0')
const dynPublishedVersion = ref('')
const dynRevision = ref(0)
const dynOwner = ref('')
const dynInputs = ref<DynamicPort[]>([])
const dynBlocks = ref<DynamicBlock[]>([])
const dynOutputs = ref<DynamicPort[]>([])
const dynOutputBindings = reactive<Record<string, string>>({})
const dynPreviewInputs = reactive<Record<string, string>>({})
const dynUnitTests = ref<ServerUnitTestCase[]>([])
const baselineVersionLabel = ref('')
const baselineBlocksSnapshot = ref<DynamicBlock[]>([])
const lastSavedDigest = ref('')

// ── Server Runtime Execution, Unit Tests & Persisted Run History ──
const dynStepResults = ref<ServerStepTrace[]>([])
const dynLastOutputs = ref<Record<string, any> | null>(null)
const dynPaused = ref(false)
const dynCurrentStepLimit = ref(0)
const dynRunError = ref('')
const dynTestResults = ref<ServerTestRow[]>([])
const dynRunningPreview = ref(false)
const dynRunningTests = ref(false)
const dynExpandedBlocks = reactive<Record<string, boolean>>({})
const dynBreakpointIdx = ref(-1)

const serverRuns = ref<ServerRunRecord[]>([])
const selectedRunId = ref('')
const runFilter = ref('')

// ── Live API Gateway (OSDK v2 + Ontology MCP) State ──
type OsdkAppRef = { id: string; version: string; revision?: number }
type OsdkAppSummary = {
  appId: string
  name: string
  packageName: string
  description: string
  ontologyDomain: string
  scopedObjectTypes: string[]
  scopedLinkTypes: string[]
  scopedInterfaces: string[]
  scopedActionTypes: string[]
  scopedFunctions: OsdkAppRef[]
  scopedRules: OsdkAppRef[]
  mcpEnabled: boolean
  executionPolicy: { allowActionExecution: boolean; executableActions: string[] }
  revision: number
  status: string
}

const ontologyDomain = ref('njcb_corporate_credit_dd')
const ontologyVersion = ref('2.1.0')
const osdkApps = ref<OsdkAppSummary[]>([])
const selectedAppId = ref('APP_CREDIT_DD_OSDK')
const liveIssuedToken = ref('')
const gatewayTesting = ref(false)
const gatewaySaving = ref(false)
const liveGatewayOutput = ref<string>('')
const liveGatewayError = ref<string>('')

const publishDialog = ref<HTMLDialogElement>()
const publishReason = ref('通过服务端单元测试，冻结版本并发布为 Function API')

const selectedOsdkApp = computed(
  () => osdkApps.value.find(a => a.appId === selectedAppId.value) || osdkApps.value[0] || null
)

const isBoundToSelectedApp = computed(() => {
  const app = selectedOsdkApp.value
  if (!app) return false
  return (app.scopedFunctions || []).some(f => f.id === activeFunctionId.value)
})

function currentStateDigest(): string {
  return JSON.stringify({
    name: dynName.value,
    desc: dynDescription.value,
    ver: dynVersion.value,
    inputs: dynInputs.value,
    blocks: dynBlocks.value,
    outputs: dynOutputs.value,
    bindings: dynOutputBindings,
    tests: dynUnitTests.value
  })
}

const isDirty = computed(() => dynRevision.value === 0 || currentStateDigest() !== lastSavedDigest.value)

const saveValidationHint = computed(() => {
  if (!dynName.value.trim()) return '请填写函数名称'
  if (dynBlocks.value.length === 0) return '至少需要保留或添加 1 个计算块方可保存'
  if (dynOutputs.value.length === 0) return '至少需要配置 1 个返回字段方可保存'
  return ''
})

const canSaveDraft = computed(() => !savingDraft.value && !saveValidationHint.value)

const dynAllTestsPassed = computed(() => {
  if (!dynUnitTests.value.length) return true
  if (dynTestResults.value.length !== dynUnitTests.value.length) return false
  return dynTestResults.value.every(r => r.passed)
})

const canPublishNewVersion = computed(
  () => !savingDraft.value && !gatewaySaving.value && !saveValidationHint.value && dynAllTestsPassed.value
)

const displayPublishedVersion = computed(() => dynPublishedVersion.value || dynVersion.value)

// ── Upstream Scope Variable Discovery ──
function upstreamVariablesAt(upToIdx: number): string[] {
  const vars = new Set<string>()
  for (const inp of dynInputs.value) {
    if (inp.name.trim()) vars.add(inp.name.trim())
  }
  for (let i = 0; i < upToIdx && i < dynBlocks.value.length; i++) {
    const b = dynBlocks.value[i]!
    if (b.output_var?.trim()) vars.add(b.output_var.trim())
    if (b.kind === 'object_query') {
      vars.add(`${b.output_var}_count`)
      for (const ef of b.extract_fields || []) vars.add(ef)
    } else if (b.kind === 'ontology_query') {
      vars.add(`${b.output_var}_count`)
    } else if (b.kind === 'decision_rule') {
      for (const dv of [
        'decision_code',
        'decision_label',
        'coverage',
        'total_guarantee_fen',
        'review_hit_count',
        'clear_count',
        'gap_count',
        'evidence_summary'
      ]) {
        vars.add(dv)
      }
    }
  }
  return Array.from(vars)
}

const allUpstreamVariables = computed(() => upstreamVariablesAt(dynBlocks.value.length))
const collectionVariables = computed(() =>
  dynBlocks.value
    .filter(b => b.kind === 'object_query' || b.kind === 'ontology_query')
    .map(b => b.output_var)
)

function entityProperties(entityType?: string): string[] {
  return catalogObjects.value.find(o => o.id === entityType)?.properties || []
}

// ── Full CRUD on Inputs, Blocks, Outputs, Filters & Unit Tests (Zero Delete Locks!) ──
function addDynInput() {
  let n = dynInputs.value.length + 1
  const existing = new Set(dynInputs.value.map(i => i.name))
  while (existing.has(`param_${n}`)) n++
  const name = `param_${n}`
  dynInputs.value.push({ kind: 'value', name, type: 'string', required: true })
  dynPreviewInputs[name] = ''
}

function renameDynInput(idx: number, nextRaw: string) {
  const port = dynInputs.value[idx]
  if (!port) return
  const prev = port.name
  const next = nextRaw.replace(/[^a-zA-Z0-9_]/g, '')
  port.name = next
  if (prev !== next) {
    if (next && !(next in dynPreviewInputs)) {
      dynPreviewInputs[next] = dynPreviewInputs[prev] ?? ''
    }
    delete dynPreviewInputs[prev]
  }
}

function removeDynInput(idx: number) {
  const removed = dynInputs.value.splice(idx, 1)[0]
  if (removed) {
    delete dynPreviewInputs[removed.name]
    for (const tc of dynUnitTests.value) {
      delete tc.inputs[removed.name]
    }
  }
}

function addDynOutput() {
  let n = dynOutputs.value.length + 1
  const existing = new Set(dynOutputs.value.map(o => o.name))
  while (existing.has(`output_${n}`)) n++
  const name = `output_${n}`
  const fallbackVar = dynBlocks.value[dynBlocks.value.length - 1]?.output_var || allUpstreamVariables.value[0] || ''
  dynOutputs.value.push({ kind: 'value', name, type: 'string', required: true })
  dynOutputBindings[name] = fallbackVar
}

function renameDynOutput(idx: number, nextRaw: string) {
  const port = dynOutputs.value[idx]
  if (!port) return
  const prev = port.name
  const next = nextRaw.replace(/[^a-zA-Z0-9_]/g, '')
  port.name = next
  if (prev !== next) {
    if (next && !(next in dynOutputBindings)) {
      dynOutputBindings[next] = dynOutputBindings[prev] || next
    }
    delete dynOutputBindings[prev]
  }
}

function removeDynOutput(idx: number) {
  const removed = dynOutputs.value.splice(idx, 1)[0]
  if (removed) {
    delete dynOutputBindings[removed.name]
    for (const tc of dynUnitTests.value) {
      delete tc.expected[removed.name]
    }
  }
}

function uniqueBlockName(prefix: string): string {
  let n = dynBlocks.value.length + 1
  const used = new Set(dynBlocks.value.flatMap(b => [b.id, b.output_var]))
  while (used.has(`${prefix}_${n}`) || used.has(`${prefix}_${n}_out`)) n++
  return `${prefix}_${n}`
}

function addDynamicBlock(kind: DynamicBlockKind) {
  const baseId = uniqueBlockName(kind)
  const outVar = `${baseId}_out`
  const firstInput = dynInputs.value[0]?.name || ''
  const firstCol = collectionVariables.value[0] || ''
  let blk: DynamicBlock = {
    id: baseId,
    kind,
    title: `${blockKindLabel[kind]}`,
    output_var: outVar
  }
  if (kind === 'object_query') {
    const obj = catalogObjects.value[0] || { id: 'Organization', name: '企业/机构主体', properties: ['net_assets_fen'] }
    blk = {
      ...blk,
      title: `查询 ${obj.name || obj.id}`,
      entity_type: obj.id,
      id_from_input: firstInput,
      extract_fields: obj.properties.slice(0, 2),
      aggregate: 'first',
      metric_field: obj.properties[0] || '',
      return_limit: 100,
      filters: []
    }
  } else if (kind === 'ontology_query') {
    blk = {
      ...blk,
      title: '查询实控人与关联担保台账',
      return_limit: 500
    }
  } else if (kind === 'call_function') {
    const fn = callableFunctions.value[0]
    const bindings: Record<string, string> = {}
    for (const p of fn?.inputs || []) bindings[p.name] = p.name
    blk = {
      ...blk,
      title: `调用 ${fn?.name || '子函数'}`,
      function_ref: fn?.id || 'calc_collateral_ltv_bps',
      function_version: fn?.version || '1.0.0',
      arg_bindings: bindings
    }
  } else if (kind === 'expression') {
    const v = allUpstreamVariables.value[0] || '0'
    blk = { ...blk, title: '计算衍生指标', expression: `${v}` }
  } else if (kind === 'conditional') {
    const v =
      allUpstreamVariables.value.find(k => k.includes('bps') || k.includes('fen') || k.includes('count')) ||
      allUpstreamVariables.value[0] ||
      '1'
    blk = {
      ...blk,
      title: '条件判断分流',
      condition_expr: `${v} > 0`,
      then_expr: "'命中'",
      else_expr: "'未命中'"
    }
  } else if (kind === 'loop') {
    blk = {
      ...blk,
      title: '集合遍历汇总',
      over_var: firstCol,
      item_var: 'item',
      filter_expr: '',
      map_expr: '',
      reduce_op: 'count'
    }
  } else if (kind === 'use_llm') {
    blk = {
      ...blk,
      title: '受控推理分析',
      pinned_model: 'Qwen-3.8-Max',
      system_prompt: '基于上游已核实结构化变量提取关键条款信号（JSON 格式 {"value":"..."}）。',
      task_prompt_variables: allUpstreamVariables.value.slice(0, 2),
      evidence_span_limit: 20,
      enforce_input_set_ids: true,
      fallback_expr: "'verified_clauses'"
    }
  } else if (kind === 'decision_rule') {
    blk = {
      ...blk,
      title: '关联担保复核对账裁决',
      threshold_fen: 100_000_000,
      inclusive: true
    }
  }
  dynBlocks.value.push(blk)
  dynExpandedBlocks[blk.id] = true
}

function moveDynBlock(idx: number, delta: -1 | 1) {
  const target = idx + delta
  if (target < 0 || target >= dynBlocks.value.length) return
  const arr = [...dynBlocks.value]
  const tmp = arr[idx]!
  arr[idx] = arr[target]!
  arr[target] = tmp
  dynBlocks.value = arr
}

function removeDynBlock(idx: number) {
  const removed = dynBlocks.value.splice(idx, 1)[0]
  if (removed) {
    delete dynExpandedBlocks[removed.id]
    dynStepResults.value = dynStepResults.value.filter(s => s.block_id !== removed.id)
    if (dynBreakpointIdx.value > dynBlocks.value.length) {
      dynBreakpointIdx.value = -1
    }
  }
}

function onSelectCallFn(blk: DynamicBlock, fnId: string) {
  const fn = callableFunctions.value.find(f => f.id === fnId)
  blk.function_ref = fnId
  if (fn) {
    blk.function_version = fn.version
    const nextMap: Record<string, string> = {}
    for (const p of fn.inputs) {
      nextMap[p.name] = blk.arg_bindings?.[p.name] || p.name
    }
    blk.arg_bindings = nextMap
  }
}

function toggleExtractField(blk: DynamicBlock, prop: string) {
  const cur = new Set(blk.extract_fields || [])
  if (cur.has(prop)) cur.delete(prop)
  else cur.add(prop)
  blk.extract_fields = Array.from(cur)
}

function toggleLlmPromptVar(blk: DynamicBlock, v: string) {
  const cur = new Set(blk.task_prompt_variables || [])
  if (cur.has(v)) cur.delete(v)
  else cur.add(v)
  blk.task_prompt_variables = Array.from(cur)
}

function removeLlmPromptVar(blk: DynamicBlock, v: string) {
  blk.task_prompt_variables = (blk.task_prompt_variables || []).filter(item => item !== v)
}

function addBlockFilter(blk: DynamicBlock) {
  if (!blk.filters) blk.filters = []
  const props = entityProperties(blk.entity_type)
  blk.filters.push({ property: props[0] || 'net_assets_fen', operator: 'gte', value: '0' })
}

function formatFenAsWanYuan(fen?: number): string {
  const val = Number(fen || 0)
  return `${(val / 1_000_000).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} 万元`
}

function summarizeDynamicBlock(blk: DynamicBlock): string {
  switch (blk.kind) {
    case 'object_query':
      return `查询 ${blk.entity_type || '对象'}${blk.id_from_input ? ` (主键=${blk.id_from_input})` : ''} · 提取 ${(blk.extract_fields || []).join(', ') || '无附加提取字段'} · 上限 ${blk.return_limit || 100} 条`
    case 'ontology_query':
      return `查询 Organization 实控关系 (actual_control) 与对外担保台账 (external_guarantee) · 上限 ${blk.return_limit || 500} 条`
    case 'call_function':
      return `调用 ${blk.function_ref}@${blk.function_version} (${Object.entries(blk.arg_bindings || {}).map(([k, v]) => `${k}=${v}`).join(', ')})`
    case 'expression':
      return `公式：${blk.expression || ''}`
    case 'conditional':
      return `If (${blk.condition_expr}) → ${blk.then_expr} · Else → ${blk.else_expr}`
    case 'loop':
      return `遍历 ${blk.over_var || '集合'} (${blk.reduce_op}${blk.filter_expr ? ` · 过滤 ${blk.filter_expr}` : ''})`
    case 'use_llm':
      return `模型 ${blk.pinned_model || 'Qwen-3.8-Max'} · 变量 [${(blk.task_prompt_variables || []).join(', ') || '无'}]${blk.enforce_input_set_ids ? ' · 集合ID守卫开启' : ''}`
    case 'decision_rule':
      return `同控担保金额 ${blk.inclusive ? '≥' : '>'} ${formatFenAsWanYuan(blk.threshold_fen)} (${blk.threshold_fen || 0} 分) 触发人工复核；缺证返回待补证`
  }
}

// ── Build Real Server Function Definition & Auto-Derived AllowedReads Ceiling ──
const derivedMode = computed(() => {
  const hasQuery = dynBlocks.value.some(b => b.kind === 'object_query' || b.kind === 'ontology_query')
  const hasLlm = dynBlocks.value.some(b => b.kind === 'use_llm')
  return {
    mode: hasQuery || hasLlm ? 'ontology_query' : 'calculation',
    deterministic: !hasQuery && !hasLlm
  }
})

const derivedAllowedReads = computed(() => {
  const readsByType = new Map<string, { props: Set<string>; links: Set<string> }>()
  for (const b of dynBlocks.value) {
    if (b.kind === 'object_query' && b.entity_type) {
      if (!readsByType.has(b.entity_type)) {
        readsByType.set(b.entity_type, { props: new Set(), links: new Set() })
      }
      const entry = readsByType.get(b.entity_type)!
      const knownProps = entityProperties(b.entity_type)
      for (const p of b.extract_fields || []) {
        if (!knownProps.length || knownProps.includes(p)) entry.props.add(p)
      }
      if (b.metric_field && (!knownProps.length || knownProps.includes(b.metric_field))) {
        entry.props.add(b.metric_field)
      }
      for (const flt of b.filters || []) {
        if (!knownProps.length || knownProps.includes(flt.property)) entry.props.add(flt.property)
      }
    } else if (b.kind === 'ontology_query') {
      if (!readsByType.has('Organization')) {
        readsByType.set('Organization', {
          props: new Set(['credit_code', 'legal_name', 'net_assets_fen']),
          links: new Set()
        })
      }
      const entry = readsByType.get('Organization')!
      entry.links.add('actual_control')
      entry.links.add('external_guarantee')
    }
  }
  if (derivedMode.value.mode === 'ontology_query' && readsByType.size === 0) {
    const fallbackObj = catalogObjects.value[0]?.id || 'Organization'
    readsByType.set(fallbackObj, { props: new Set(), links: new Set() })
  }
  return Array.from(readsByType.entries()).map(([object_type, v]) => ({
    object_type,
    properties: Array.from(v.props),
    links: Array.from(v.links)
  }))
})

function buildDynamicServerDefinition(versionOverride?: string) {
  const ver = versionOverride || dynVersion.value
  const { mode, deterministic } = derivedMode.value
  const allowedReads = derivedAllowedReads.value

  const bindings: Record<string, string> = {}
  for (const out of dynOutputs.value) {
    bindings[out.name] = dynOutputBindings[out.name] || out.name
  }

  const normalizedBlocks = dynBlocks.value.map(b => ({
    ...b,
    filters: (b.filters || []).map(f => {
      const raw = String(f.value ?? '').trim()
      if (raw.startsWith('$') || raw === '') return { ...f, value: raw }
      const n = Number(raw)
      return { ...f, value: !Number.isNaN(n) ? n : raw }
    })
  }))

  return {
    spec: {
      id: activeFunctionId.value,
      name: dynName.value.trim() || '未命名函数',
      version: ver,
      description: dynDescription.value.trim(),
      mode,
      ...(mode === 'ontology_query' ? { ontology_version: ontologyVersion.value, allowed_reads: allowedReads } : {}),
      deterministic,
      inputs: dynInputs.value.map(p => ({ ...p })),
      outputs: dynOutputs.value.map(p => ({ ...p }))
    },
    implementation: {
      kind: 'aip_logic',
      source: '',
      entry_point: '',
      reference: '',
      logic_graph: {
        output_mode: 'value',
        output_bindings: bindings,
        blocks: normalizedBlocks
      }
    },
    unit_tests: dynUnitTests.value.map(tc => ({
      id: tc.id,
      name: tc.name,
      inputs: { ...tc.inputs },
      expected: { ...tc.expected }
    })),
    revision: versionOverride ? 0 : dynRevision.value,
    binding_status: 'ready'
  }
}

function coercePortScalar(rawVal: any, type: ScalarPortType): any {
  const raw = String(rawVal ?? '').trim()
  if (type === 'boolean') return raw === 'true' || rawVal === true
  if (type === 'integer' || type === 'money_fen' || type === 'rate_bps') {
    const n = Number(raw)
    return raw !== '' && !Number.isNaN(n) ? Math.trunc(n) : 0
  }
  if (type === 'decimal') {
    const n = Number(raw)
    return raw !== '' && !Number.isNaN(n) ? n : 0
  }
  return raw
}

function parsePreviewInputsMap(): Record<string, any> {
  const out: Record<string, any> = {}
  for (const p of dynInputs.value) {
    out[p.name] = coercePortScalar(dynPreviewInputs[p.name], p.type)
  }
  return out
}

// ── Real HTTP Client Helpers ──
async function liveJson(url: string, init?: RequestInit) {
  const res = await cognitiveFetch(url, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init?.headers || {})
    }
  })
  if (res.status === 204) return {}
  const text = await res.text()
  const data = text ? JSON.parse(text) : {}
  if (!res.ok) {
    throw new Error(data?.message || `HTTP ${res.status}`)
  }
  return data
}

function nextAvailableVersion(baseVer: string, used: string[]): string {
  const usedSet = new Set(used)
  const parts = baseVer.split('.').map(n => Number(n))
  let major = 1
  let minor = 0
  let patch = 1
  if (parts.length === 3 && parts.every(n => !Number.isNaN(n))) {
    major = parts[0] || 1
    minor = parts[1] || 0
    patch = (parts[2] || 0) + 1
  }
  while (usedSet.has(`${major}.${minor}.${patch}`)) {
    patch++
  }
  return `${major}.${minor}.${patch}`
}

function defaultPreviewValueForPort(p: DynamicPort, unitTests: ServerUnitTestCase[]): string {
  const firstTestVal = unitTests[0]?.inputs?.[p.name]
  if (firstTestVal !== undefined && firstTestVal !== null) {
    return String(firstTestVal)
  }
  if (p.type === 'date') return '2026-12-24'
  if (p.type === 'boolean') return 'false'
  if (p.type === 'integer' || p.type === 'money_fen' || p.type === 'rate_bps' || p.type === 'decimal') return '0'
  if (p.name.includes('facility')) return 'FIN-A'
  if (p.name.includes('collateral')) return 'ASSET-A'
  if (p.name.includes('subject') || p.name.includes('org')) return 'ORG-A'
  return ''
}

function hydrateFromBackendDefinition(def: any, publishedDef: any | null, allVersions: string[]) {
  knownVersionsForId.value = allVersions
  const isImmutableOrForeign =
    def.spec?.status === 'published' ||
    (def.spec?.owner && def.spec.owner !== 'local-developer')

  dynName.value = def.spec?.name || props.functionName || activeFunctionId.value
  dynDescription.value = def.spec?.description || ''
  dynOwner.value = def.spec?.owner || 'local-developer'

  if (publishedDef?.spec?.version) {
    dynPublishedVersion.value = publishedDef.spec.version
  } else if (def.spec?.status === 'published') {
    dynPublishedVersion.value = def.spec.version
  } else {
    dynPublishedVersion.value = ''
  }

  if (isImmutableOrForeign) {
    dynVersion.value = nextAvailableVersion(def.spec?.version || '1.0.0', allVersions)
    dynRevision.value = 0
  } else {
    dynVersion.value = def.spec?.version || '1.0.0'
    dynRevision.value = def.revision || 0
  }

  const loadedTests: ServerUnitTestCase[] = Array.isArray(def.unit_tests)
    ? JSON.parse(JSON.stringify(def.unit_tests))
    : []
  dynUnitTests.value = loadedTests
  expandedTestId.value = loadedTests[0]?.id || ''

  const rawInputs = Array.isArray(def.spec?.inputs) ? def.spec.inputs : []
  dynInputs.value = rawInputs.map((p: any) => ({
    kind: 'value',
    name: p.name,
    type: (p.type || 'string') as ScalarPortType,
    ...(p.term_ref ? { term_ref: p.term_ref } : {}),
    required: p.required !== false
  }))

  for (const k of Object.keys(dynPreviewInputs)) delete dynPreviewInputs[k]
  for (const p of dynInputs.value) {
    dynPreviewInputs[p.name] = defaultPreviewValueForPort(p, loadedTests)
  }

  const rawOutputs = Array.isArray(def.spec?.outputs) ? def.spec.outputs : []
  dynOutputs.value = rawOutputs.map((p: any) => ({
    kind: 'value',
    name: p.name,
    type: (p.type || 'string') as ScalarPortType,
    ...(p.term_ref ? { term_ref: p.term_ref } : {}),
    required: true
  }))

  const g = def.implementation?.logic_graph
  const blocks: DynamicBlock[] = g && Array.isArray(g.blocks) ? JSON.parse(JSON.stringify(g.blocks)) : []
  dynBlocks.value = blocks
  for (const k of Object.keys(dynExpandedBlocks)) delete dynExpandedBlocks[k]
  if (blocks[0]) dynExpandedBlocks[blocks[0].id] = true

  for (const k of Object.keys(dynOutputBindings)) delete dynOutputBindings[k]
  for (const out of dynOutputs.value) {
    dynOutputBindings[out.name] = g?.output_bindings?.[out.name] || out.name
  }

  const baseSource = publishedDef || def
  baselineVersionLabel.value = baseSource?.spec?.version
    ? `v${baseSource.spec.version} (${baseSource.spec?.status === 'published' ? '线上已发布' : '已存基线'})`
    : '初始基线'
  baselineBlocksSnapshot.value = Array.isArray(baseSource?.implementation?.logic_graph?.blocks)
    ? JSON.parse(JSON.stringify(baseSource.implementation.logic_graph.blocks))
    : JSON.parse(JSON.stringify(blocks))

  lastSavedDigest.value = currentStateDigest()
}

async function loadServerRuns() {
  if (!isLiveHttp) return
  try {
    const res = await liveJson(`/api/cognitive/functions/${encodeURIComponent(activeFunctionId.value)}/runs`)
    serverRuns.value = Array.isArray(res?.items) ? res.items : []
    if (!selectedRunId.value && serverRuns.value[0]) {
      selectedRunId.value = serverRuns.value[0].run_id
    } else if (selectedRunId.value && !serverRuns.value.some(r => r.run_id === selectedRunId.value)) {
      selectedRunId.value = serverRuns.value[0]?.run_id || ''
    }
  } catch {
    serverRuns.value = []
  }
}

async function loadWorkspaceAndFunction() {
  if (!isLiveHttp) return
  loadingDef.value = true
  dynRunError.value = ''
  try {
    const [cat, appsRes, fnList] = await Promise.allSettled([
      liveJson('/api/cognitive/functions/catalog'),
      liveJson('/api/cognitive/osdk/apps'),
      liveJson('/api/cognitive/functions')
    ])
    if (cat.status === 'fulfilled') {
      if (cat.value?.version) ontologyVersion.value = String(cat.value.version)
      if (Array.isArray(cat.value?.objects)) {
        catalogObjects.value = cat.value.objects
      }
    }
    if (appsRes.status === 'fulfilled' && Array.isArray(appsRes.value?.apps)) {
      osdkApps.value = appsRes.value.apps
      const first = osdkApps.value[0]
      if (first) {
        selectedAppId.value = first.appId
        ontologyDomain.value = first.ontologyDomain || ontologyDomain.value
        exposedAsMcpTool.value = Boolean(first.mcpEnabled)
      }
    }
    if (fnList.status === 'fulfilled' && Array.isArray(fnList.value?.items)) {
      const allItems: any[] = fnList.value.items
      callableFunctions.value = allItems
        .filter((f: any) => f?.binding_status === 'ready' && f?.spec?.id !== activeFunctionId.value)
        .map((f: any) => ({
          id: f.spec.id,
          name: f.spec.name,
          version: f.spec.version,
          inputs: f.spec.inputs || [],
          outputs: f.spec.outputs || []
        }))

      const matching = allItems
        .filter((f: any) => f?.spec?.id === activeFunctionId.value && f?.implementation?.kind === 'aip_logic')
        .sort((a: any, b: any) => String(b.spec.version).localeCompare(String(a.spec.version)))

      const allVers = matching.map((f: any) => String(f.spec.version))
      const publishedDef = matching.find((f: any) => f?.spec?.status === 'published') || null
      const exactRequested = props.functionVersion
        ? matching.find((f: any) => f?.spec?.version === props.functionVersion)
        : null
      const editableDraft = matching.find((f: any) => f?.spec?.status !== 'published')
      const target = exactRequested || editableDraft || publishedDef || null

      if (target) {
        hydrateFromBackendDefinition(target, publishedDef, allVers)
      } else {
        // Brand-new unsaved draft
        dynName.value = props.functionName || activeFunctionId.value
        dynDescription.value = ''
        dynVersion.value = props.functionVersion || '1.0.0'
        dynPublishedVersion.value = ''
        dynRevision.value = 0
        dynInputs.value = []
        dynBlocks.value = []
        dynOutputs.value = []
        dynUnitTests.value = []
        baselineVersionLabel.value = '新建空白草稿'
        baselineBlocksSnapshot.value = []
        lastSavedDigest.value = ''
      }
    }

    await loadServerRuns()
    if (dynBlocks.value.length > 0 && dynOutputs.value.length > 0) {
      await runDynamicPreview(false)
      if (dynUnitTests.value.length > 0) {
        await runDynamicUnitTests()
      }
    }
  } catch (e) {
    dynRunError.value = e instanceof Error ? e.message : '读取服务端函数定义失败'
  } finally {
    loadingDef.value = false
  }
}

watch(
  () => [props.functionId, props.functionVersion],
  () => {
    void loadWorkspaceAndFunction()
  }
)

onMounted(() => {
  void loadWorkspaceAndFunction()
})

// ── Real Server Preview, Step Debugger, Save, Delete, Unit Tests & Runs ──
async function runDynamicPreview(singleStep = false) {
  if (!isLiveHttp || dynRunningPreview.value) return
  if (saveValidationHint.value) {
    dynRunError.value = saveValidationHint.value
    return
  }
  dynRunningPreview.value = true
  dynRunError.value = ''
  try {
    let maxSteps = 0
    if (singleStep) {
      maxSteps = dynPaused.value ? Math.min(dynBlocks.value.length, dynCurrentStepLimit.value + 1) : 1
    } else if (dynBreakpointIdx.value > 0 && !dynPaused.value) {
      maxSteps = dynBreakpointIdx.value
    }
    const defPayload = buildDynamicServerDefinition()
    const res = await liveJson('/api/cognitive/functions/test', {
      method: 'POST',
      body: JSON.stringify({
        definition: defPayload,
        inputs: parsePreviewInputsMap(),
        ...(maxSteps > 0 && maxSteps < dynBlocks.value.length ? { max_steps: maxSteps } : {})
      })
    })
    dynStepResults.value = Array.isArray(res.steps) ? res.steps : []
    dynPaused.value = Boolean(res.paused)
    dynCurrentStepLimit.value = dynPaused.value ? maxSteps : dynBlocks.value.length
    dynLastOutputs.value = dynPaused.value ? null : res.outputs || null
    if (dynPaused.value) showDebugger.value = true
    status.value = dynPaused.value
      ? `断点暂停 (${maxSteps}/${dynBlocks.value.length})`
      : `服务端求值完成 (${Math.round(res.duration_ms || 0)}ms)`
    if (!dynPaused.value) {
      await loadServerRuns()
    }
  } catch (e) {
    dynRunError.value = e instanceof Error ? e.message : '服务端试跑失败'
  } finally {
    dynRunningPreview.value = false
  }
}

function stopDebug() {
  dynPaused.value = false
  dynCurrentStepLimit.value = 0
  status.value = '已停止单步调试'
}

async function saveDynamicDraft() {
  if (!isLiveHttp || !canSaveDraft.value) return
  savingDraft.value = true
  dynRunError.value = ''
  try {
    const payload = buildDynamicServerDefinition()
    const isNew = dynRevision.value === 0
    const url = isNew
      ? '/api/cognitive/functions'
      : `/api/cognitive/functions/${encodeURIComponent(activeFunctionId.value)}`
    const savedDef = await liveJson(url, {
      method: isNew ? 'POST' : 'PATCH',
      body: JSON.stringify(payload)
    })
    dynRevision.value = savedDef.revision
    dynOwner.value = savedDef.spec?.owner || 'local-developer'
    if (!knownVersionsForId.value.includes(dynVersion.value)) {
      knownVersionsForId.value.push(dynVersion.value)
    }
    lastSavedDigest.value = currentStateDigest()
    status.value = `已保存至数据库 (v${dynVersion.value} · r${savedDef.revision})`
  } catch (e) {
    dynRunError.value = e instanceof Error ? `保存失败：${e.message}` : '保存失败'
  } finally {
    savingDraft.value = false
  }
}

async function deleteCurrentDraftVersion() {
  if (!isLiveHttp || deletingDraft.value || dynRevision.value === 0) return
  deletingDraft.value = true
  dynRunError.value = ''
  try {
    await liveJson(
      `/api/cognitive/functions/${encodeURIComponent(activeFunctionId.value)}?version=${encodeURIComponent(dynVersion.value)}`,
      { method: 'DELETE' }
    )
    status.value = `已从数据库删除草稿 ${activeFunctionId.value}@${dynVersion.value}`
    emit('backToCatalog')
  } catch (e) {
    dynRunError.value = e instanceof Error ? `删除草稿失败：${e.message}` : '删除草稿失败'
  } finally {
    deletingDraft.value = false
  }
}

function createBlankOrCurrentUnitTest() {
  let seq = dynUnitTests.value.length + 1
  const existingIds = new Set(dynUnitTests.value.map(t => t.id))
  while (existingIds.has(`UT${String(seq).padStart(2, '0')}`)) seq++
  const id = `UT${String(seq).padStart(2, '0')}`
  const inp = parsePreviewInputsMap()
  const exp: Record<string, any> = {}
  if (dynLastOutputs.value) {
    Object.assign(exp, JSON.parse(JSON.stringify(dynLastOutputs.value)))
  } else {
    for (const out of dynOutputs.value) {
      exp[out.name] = coercePortScalar('', out.type)
    }
  }
  dynUnitTests.value.push({
    id,
    name: Object.keys(inp).length ? `${Object.values(inp).join(' · ')} 用例` : `测试用例 ${seq}`,
    inputs: inp,
    expected: exp
  })
  expandedTestId.value = id
  rightDrawer.value = 'tests'
  status.value = `已添加测试用例 ${id}（点击保存草稿持久化）`
}

function removeUnitTest(idx: number) {
  const removed = dynUnitTests.value.splice(idx, 1)[0]
  dynTestResults.value.splice(idx, 1)
  if (removed && expandedTestId.value === removed.id) {
    expandedTestId.value = dynUnitTests.value[0]?.id || ''
  }
}

function updateUnitTestInput(tc: ServerUnitTestCase, port: DynamicPort, raw: string) {
  tc.inputs[port.name] = coercePortScalar(raw, port.type)
}

function updateUnitTestExpected(tc: ServerUnitTestCase, port: DynamicPort, raw: string) {
  tc.expected[port.name] = coercePortScalar(raw, port.type)
}

function removeExpectedField(tc: ServerUnitTestCase, key: string) {
  delete tc.expected[key]
}

function loadTestCaseIntoPreview(tc: ServerUnitTestCase) {
  for (const p of dynInputs.value) {
    if (tc.inputs[p.name] !== undefined) {
      dynPreviewInputs[p.name] = String(tc.inputs[p.name])
    }
  }
  rightDrawer.value = 'run'
  void runDynamicPreview(false)
}

async function runDynamicUnitTests() {
  if (!isLiveHttp || dynRunningTests.value) return
  if (saveValidationHint.value) {
    dynRunError.value = saveValidationHint.value
    return
  }
  dynRunningTests.value = true
  dynRunError.value = ''
  try {
    const res = await liveJson('/api/cognitive/functions/run-tests', {
      method: 'POST',
      body: JSON.stringify({ definition: buildDynamicServerDefinition() })
    })
    dynTestResults.value = Array.isArray(res.results) ? res.results : []
    status.value = res.all_passed
      ? `服务端单元测试 ${dynTestResults.value.length}/${dynTestResults.value.length} 全部通过`
      : '存在未通过的单元测试，Publish 已阻断'
  } catch (e) {
    dynRunError.value = e instanceof Error ? e.message : '运行单元测试失败'
  } finally {
    dynRunningTests.value = false
  }
}

// ── Persisted Run Records Management ──
const visibleServerRuns = computed(() => {
  const q = runFilter.value.trim().toLowerCase()
  if (!q) return serverRuns.value
  return serverRuns.value.filter(r =>
    `${r.run_id} ${r.version} ${JSON.stringify(r.inputs)} ${JSON.stringify(r.outputs)}`
      .toLowerCase()
      .includes(q)
  )
})

const currentServerRun = computed(
  () => visibleServerRuns.value.find(r => r.run_id === selectedRunId.value) || visibleServerRuns.value[0] || null
)

function replayServerRunInPreview(rec: ServerRunRecord) {
  for (const p of dynInputs.value) {
    if (rec.inputs[p.name] !== undefined) {
      dynPreviewInputs[p.name] = String(rec.inputs[p.name])
    }
  }
  rightDrawer.value = 'run'
  void runDynamicPreview(false)
}

async function deleteServerRun(rec: ServerRunRecord) {
  if (!isLiveHttp) return
  try {
    await liveJson(
      `/api/cognitive/functions/${encodeURIComponent(activeFunctionId.value)}/runs/${encodeURIComponent(rec.run_id)}`,
      { method: 'DELETE' }
    )
    serverRuns.value = serverRuns.value.filter(r => r.run_id !== rec.run_id)
    if (selectedRunId.value === rec.run_id) {
      selectedRunId.value = serverRuns.value[0]?.run_id || ''
    }
    status.value = `已删除运行记录 ${rec.run_id}`
  } catch (e) {
    dynRunError.value = e instanceof Error ? `删除运行记录失败：${e.message}` : '删除运行记录失败'
  }
}

function exportServerRunReceipt(rec: ServerRunRecord) {
  const blob = new Blob([JSON.stringify(rec, null, 2)], { type: 'application/json' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `${rec.run_id}-receipt.json`
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 1000)
}

// ── Side-by-Side L/R Version Diff (Includes Added, Modified & Deleted Blocks!) ──
type BlockDiffItem = {
  blockId: string
  index: string
  title: string
  status: 'unchanged' | 'modified' | 'added' | 'removed'
  leftSummary: string
  rightSummary: string
}

const blockDiffs = computed<BlockDiffItem[]>(() => {
  const base = baselineBlocksSnapshot.value
  const current = dynBlocks.value
  const rows: BlockDiffItem[] = []
  const seenIds = new Set<string>()

  current.forEach((b, idx) => {
    seenIds.add(b.id)
    const old = base.find(o => o.id === b.id)
    if (!old) {
      rows.push({
        blockId: b.id,
        index: String(idx + 1),
        title: `${b.title} (${b.output_var})`,
        status: 'added',
        leftSummary: '（基线版本无此计算块）',
        rightSummary: summarizeDynamicBlock(b)
      })
      return
    }
    const leftSum = summarizeDynamicBlock(old)
    const rightSum = summarizeDynamicBlock(b)
    rows.push({
      blockId: b.id,
      index: String(idx + 1),
      title: `${b.title} (${b.output_var})`,
      status: leftSum === rightSum ? 'unchanged' : 'modified',
      leftSummary: leftSum,
      rightSummary: rightSum
    })
  })

  base.forEach(old => {
    if (!seenIds.has(old.id)) {
      rows.push({
        blockId: old.id,
        index: '−',
        title: `${old.title} (${old.output_var})`,
        status: 'removed',
        leftSummary: summarizeDynamicBlock(old),
        rightSummary: '（当前草稿已删除此计算块）'
      })
    }
  })

  return rows
})

const modifiedDiffCount = computed(() => blockDiffs.value.filter(d => d.status !== 'unchanged').length)

// ── OSDK v2 REST & Ontology MCP API Gateway Contract & Publishing ──
const apiContract = computed(() => {
  const dom = selectedOsdkApp.value?.ontologyDomain || ontologyDomain.value
  const appId = selectedOsdkApp.value?.appId || selectedAppId.value
  const apiName = activeFunctionId.value
  const endpointPath = `/api/osdk/v2/ontologies/${dom}/queries/${apiName}/execute`
  const mcpEndpointPath = `/api/osdk/v2/apps/${appId}/mcp`
  const mcpToolName = `query_${apiName}`
  const host = isLiveHttp ? window.location.origin : '$COGNITIVE_HOST'
  const tok = liveIssuedToken.value || '$COGNITIVE_OSDK_TOKEN'
  const paramsObj = parsePreviewInputsMap()
  const paramsJson = JSON.stringify({ parameters: paramsObj })
  return {
    apiName,
    endpointPath,
    mcpEndpointPath,
    mcpToolName,
    curlCommand: [
      `curl -X POST "${host}${endpointPath}" \\`,
      `  -H "Authorization: Bearer ${tok}" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${paramsJson}'`
    ].join('\n'),
    osdkSnippet: `const res = await client.executeQuery("${apiName}", ${JSON.stringify(paramsObj, null, 2)}); // @v${displayPublishedVersion.value}`
  }
})

async function bindFunctionToOsdkApp(
  version: string,
  revision: number,
  defPayload: any,
  mcpEnabled = exposedAsMcpTool.value
) {
  const app = selectedOsdkApp.value
  if (!isLiveHttp || !app) return
  const fresh: OsdkAppSummary = await liveJson(`/api/cognitive/osdk/apps/${encodeURIComponent(app.appId)}`)
  const neededObjects = (defPayload?.spec?.allowed_reads || []).map((r: any) => r.object_type).filter(Boolean)
  const rawLinks: string[] = (defPayload?.spec?.allowed_reads || []).flatMap((r: any) => r.links || [])
  const normalizedLinks = rawLinks.map(l => (l === 'external_guarantee' ? 'guarantee' : l))
  const objects = Array.from(new Set([...(fresh.scopedObjectTypes || []), ...neededObjects]))
  const links = Array.from(new Set([...(fresh.scopedLinkTypes || []), ...normalizedLinks]))
  const otherFns = (fresh.scopedFunctions || []).filter(f => f.id !== activeFunctionId.value)
  const updatedPayload = {
    ...fresh,
    scopedObjectTypes: objects,
    scopedLinkTypes: links,
    scopedFunctions: [...otherFns, { id: activeFunctionId.value, version, revision }],
    mcpEnabled
  }
  const savedApp: OsdkAppSummary = await liveJson(`/api/cognitive/osdk/apps/${encodeURIComponent(app.appId)}`, {
    method: 'PUT',
    body: JSON.stringify(updatedPayload)
  })
  osdkApps.value = osdkApps.value.map(item => (item.appId === savedApp.appId ? savedApp : item))
}

async function toggleMcpExposure() {
  const next = !exposedAsMcpTool.value
  exposedAsMcpTool.value = next
  const app = selectedOsdkApp.value
  if (!isLiveHttp || !app) return
  gatewaySaving.value = true
  liveGatewayError.value = ''
  try {
    const fresh: OsdkAppSummary = await liveJson(`/api/cognitive/osdk/apps/${encodeURIComponent(app.appId)}`)
    const savedApp: OsdkAppSummary = await liveJson(`/api/cognitive/osdk/apps/${encodeURIComponent(app.appId)}`, {
      method: 'PUT',
      body: JSON.stringify({ ...fresh, mcpEnabled: next })
    })
    osdkApps.value = osdkApps.value.map(item => (item.appId === savedApp.appId ? savedApp : item))
  } catch (e) {
    liveGatewayError.value = e instanceof Error ? e.message : '更新 MCP 状态失败'
  } finally {
    gatewaySaving.value = false
  }
}

function openReleaseModal() {
  if (!canPublishNewVersion.value) return
  publishReason.value = `通过服务端单元测试，冻结并发布 Function API v${dynVersion.value}`
  publishDialog.value?.showModal()
}

async function confirmPublishAction() {
  if (!publishReason.value.trim() || !canPublishNewVersion.value) return
  const targetVer = dynVersion.value
  gatewaySaving.value = true
  liveGatewayError.value = ''
  liveGatewayOutput.value = ''
  dynRunError.value = ''
  try {
    const payload = buildDynamicServerDefinition(dynRevision.value > 0 ? undefined : targetVer)
    let savedDef: any
    if (dynRevision.value > 0) {
      savedDef = await liveJson(`/api/cognitive/functions/${encodeURIComponent(activeFunctionId.value)}`, {
        method: 'PATCH',
        body: JSON.stringify({ ...payload, revision: dynRevision.value })
      })
    } else {
      savedDef = await liveJson('/api/cognitive/functions', {
        method: 'POST',
        body: JSON.stringify(payload)
      })
    }
    const publishedDef = await liveJson(
      `/api/cognitive/functions/${encodeURIComponent(activeFunctionId.value)}/publish`,
      {
        method: 'POST',
        body: JSON.stringify({ version: targetVer })
      }
    )
    await bindFunctionToOsdkApp(
      targetVer,
      publishedDef.revision ?? savedDef.revision,
      publishedDef,
      exposedAsMcpTool.value
    )
    if (!knownVersionsForId.value.includes(targetVer)) {
      knownVersionsForId.value.push(targetVer)
    }
    dynPublishedVersion.value = targetVer
    baselineVersionLabel.value = `v${targetVer} (线上已发布)`
    baselineBlocksSnapshot.value = JSON.parse(JSON.stringify(dynBlocks.value))
    dynVersion.value = nextAvailableVersion(targetVer, knownVersionsForId.value)
    dynRevision.value = 0
    lastSavedDigest.value = currentStateDigest()
    status.value = `已发布 Function API v${targetVer}`
    canvasMode.value = 'spine'
    rightDrawer.value = 'uses'
    publishDialog.value?.close()
  } catch (e) {
    const msg = e instanceof Error ? e.message : '发布失败'
    liveGatewayError.value = msg
    dynRunError.value = msg
    publishDialog.value?.close()
  } finally {
    gatewaySaving.value = false
  }
}

async function testLiveOsdkGateway() {
  if (!isLiveHttp || gatewayTesting.value) return
  const app = selectedOsdkApp.value
  if (!app) {
    liveGatewayError.value = '当前工作区暂无 OSDK 网关应用，请先在开发者控制台创建应用'
    return
  }
  gatewayTesting.value = true
  liveGatewayError.value = ''
  liveGatewayOutput.value = ''
  try {
    let targetVer = dynPublishedVersion.value
    let fnDef: any
    if (targetVer) {
      fnDef = await liveJson(
        `/api/cognitive/functions/${encodeURIComponent(activeFunctionId.value)}?version=${encodeURIComponent(targetVer)}`
      )
    } else {
      targetVer = dynVersion.value
      if (dynRevision.value === 0 || isDirty.value) {
        await saveDynamicDraft()
      }
      fnDef = await liveJson(`/api/cognitive/functions/${encodeURIComponent(activeFunctionId.value)}/publish`, {
        method: 'POST',
        body: JSON.stringify({ version: targetVer })
      })
      if (!knownVersionsForId.value.includes(targetVer)) {
        knownVersionsForId.value.push(targetVer)
      }
      dynPublishedVersion.value = targetVer
      dynVersion.value = nextAvailableVersion(targetVer, knownVersionsForId.value)
      dynRevision.value = 0
    }
    await bindFunctionToOsdkApp(targetVer, fnDef.revision, fnDef, exposedAsMcpTool.value)

    if (!liveIssuedToken.value) {
      const credRes = await liveJson(`/api/cognitive/osdk/apps/${encodeURIComponent(app.appId)}/credentials`, {
        method: 'POST',
        body: JSON.stringify({
          name: `aip-logic-gateway-${Date.now()}`,
          permissions: ['objects:read', 'queries:execute', 'mcp:connect'],
          expiresInHours: 1
        })
      })
      liveIssuedToken.value = String(credRes.token || '')
    }

    const gwRes = await fetch(apiContract.value.endpointPath, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${liveIssuedToken.value}`,
        'Content-Type': 'application/json',
        Accept: 'application/json'
      },
      body: JSON.stringify({ parameters: parsePreviewInputsMap() })
    })
    const gwJson = await gwRes.json()
    if (!gwRes.ok) {
      throw new Error(gwJson?.message || `网关返回 ${gwRes.status}`)
    }
    liveGatewayOutput.value = JSON.stringify(gwJson, null, 2)
  } catch (e) {
    liveGatewayError.value = e instanceof Error ? e.message : '调用 OSDK 网关失败'
  } finally {
    gatewayTesting.value = false
  }
}

async function copyTextSnippet(text: string, label: string) {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
    }
  } catch {
    // clipboard unavailable
  }
  copyFeedback.value = `已复制 ${label}`
  setTimeout(() => {
    if (copyFeedback.value === `已复制 ${label}`) copyFeedback.value = ''
  }, 2400)
}

function toggleCompareVersions() {
  if (canvasMode.value === 'diff') {
    canvasMode.value = 'spine'
  } else {
    canvasMode.value = 'diff'
    showDebugger.value = false
    rightDrawer.value = 'tests'
  }
}

function openSkillSurface() {
  if (props.embedded) {
    emit('openSkillsRoute')
  } else {
    activeSurface.value = 'skill'
  }
}

const skillPinnedMeta = computed(() => ({
  ...publishedBaseline,
  name: dynName.value || publishedBaseline.name,
  version: displayPublishedVersion.value
}))
</script>

<template>
  <!-- Surface B: Skill Playbook & Boundary Studio (Standalone Mode) -->
  <SkillBoundaryStudio
    v-if="activeSurface === 'skill'"
    :embedded="embedded"
    :pinned-draft="skillPinnedMeta"
    :candidate-blocked="!dynAllTestsPassed"
    @open-logic="activeSurface = 'logic'; canvasMode = 'spine'"
  />

  <!-- Surface A: 1:1 Palantir Minimalist AIP Logic Editor (100% Real Backend Engine) -->
  <section
    v-else
    class="als-shell als-minimal"
    :class="{ 'is-embedded': embedded }"
    aria-label="AIP Logic 函数编辑器"
  >
    <!-- 1. Quiet 48px Minimalist Topbar -->
    <header class="als-topbar">
      <button
        v-if="embedded"
        type="button"
        class="als-btn ghost"
        @click="emit('backToCatalog')"
      >
        <Icon name="ArrowLeft" :size="14" />
        函数列表
      </button>
      <span v-else class="als-brand">
        <span class="als-brand-logo"><Icon name="Network" :size="14" /></span>
        Cognitive
      </span>

      <nav class="als-crumb" aria-label="函数路径">
        <template v-if="!embedded">
          <span>本体管理</span>
          <span>/</span>
          <span>函数</span>
          <span>/</span>
        </template>
        <strong>{{ dynName || '未命名函数' }}</strong>
        <code class="als-fn-slug">{{ activeFunctionId }}@{{ dynVersion }}</code>
      </nav>

      <span class="als-save-hint" :class="{ published: Boolean(dynPublishedVersion) && !isDirty }">
        <Icon name="CircleCheck" :size="13" />
        {{
          loadingDef
            ? '正在读取数据库…'
            : dynRevision > 0
              ? isDirty
                ? `草稿 v${dynVersion} · 未保存改动`
                : `已存数据库 · v${dynVersion} (r${dynRevision})`
              : dynPublishedVersion
                ? `线上 v${dynPublishedVersion} · 编辑新草稿 v${dynVersion}`
                : `新建草稿 v${dynVersion}`
        }}
      </span>

      <span v-if="status" class="als-status-note" role="status">{{ status }}</span>

      <span class="als-grow" />

      <div class="als-topbar-tools">
        <button
          v-if="dynRevision > 0"
          type="button"
          class="als-btn danger"
          aria-label="删除草稿版本"
          :disabled="deletingDraft || savingDraft"
          @click="deleteCurrentDraftVersion"
        >
          <Icon name="Trash2" :size="13" />
          {{ deletingDraft ? '删除中…' : '删除草稿' }}
        </button>

        <button
          type="button"
          class="als-btn"
          aria-label="保存草稿"
          :disabled="!canSaveDraft"
          :title="saveValidationHint || '保存草稿至数据库'"
          @click="saveDynamicDraft"
        >
          <Icon name="CircleCheck" :size="13" />
          {{ savingDraft ? '保存中…' : isDirty ? '保存草稿' : '已保存' }}
        </button>

        <button
          type="button"
          class="als-btn primary"
          :disabled="!canPublishNewVersion"
          :title="
            saveValidationHint
              ? saveValidationHint
              : !dynAllTestsPassed
                ? '单元测试存在未通过项，禁止发布'
                : '冻结版本并发布为 Function API'
          "
          @click="openReleaseModal"
        >
          {{ !dynAllTestsPassed ? '发布已阻断' : 'Publish' }}
        </button>
      </div>
    </header>

    <!-- 2. Minimalist Workspace Body -->
    <div
      class="als-workspace"
      :class="{
        'is-embedded': embedded,
        'is-diff': canvasMode === 'diff',
        'has-debugger': showDebugger && canvasMode === 'spine'
      }"
    >
      <!-- Left Unified Ontology Rail (Standalone Mode) -->
      <aside v-if="!embedded" class="als-leftrail" aria-label="本体管理功能栏">
        <span class="als-rail-item"><span>方案设计</span><small>4</small></span>
        <span class="als-rail-item"><span>本体总览</span></span>
        <hr class="als-rail-divider" />
        <span class="als-rail-item"><span>对象类型</span><small>{{ catalogObjects.length || 5 }}</small></span>
        <span class="als-rail-item"><span>属性目录</span></span>
        <span class="als-rail-item"><span>共享属性</span></span>
        <span class="als-rail-item"><span>关系类型</span></span>
        <span class="als-rail-item"><span>接口类型</span></span>
        <span class="als-rail-item"><span>结构体</span></span>
        <hr class="als-rail-divider" />
        <span class="als-rail-item"><span>规则逻辑</span></span>
        <span class="als-rail-item"><span>行动类型</span></span>
        <button
          type="button"
          class="als-rail-item active"
          aria-current="page"
          @click="canvasMode = 'spine'"
        >
          <span>fx 函数</span>
        </button>
        <button
          type="button"
          class="als-rail-item"
          @click="openSkillSurface"
        >
          <span>智能体技能</span>
        </button>
        <hr class="als-rail-divider" />
        <span class="als-rail-item"><span>术语词典</span></span>
        <span class="als-rail-item"><span>资产分组</span></span>
        <div class="als-rail-foot">收起功能栏</div>
      </aside>

      <!-- ========================================================================= -->
      <!-- CENTER CANVAS A: UNIFIED REAL BACKEND BLOCK EDITOR (All Functions!)       -->
      <!-- ========================================================================= -->
      <main v-if="canvasMode === 'spine'" class="als-canvas" aria-label="AIP Logic 块编辑器">
        <div class="als-spine-centered">
          <p v-if="dynRunError" class="als-refusal-box" role="alert" style="margin-bottom: 12px">
            {{ dynRunError }}
          </p>

          <!-- 1. Real Editable & Deletable Inputs Card -->
          <article class="als-card" aria-label="Inputs 函数入参">
            <div class="als-card-head">
              <span class="als-card-badge">↓</span>
              <strong class="als-card-title">Inputs</strong>
              <span class="als-grow" />
              <span class="als-quiet-meta">{{ dynInputs.length }} 个输入参数</span>
              <button type="button" class="als-text-btn" @click="addDynInput">
                + 添加入参
              </button>
            </div>

            <p v-if="!dynInputs.length" class="als-empty-hint">
              当前无输入参数（无参函数），点击右上角「+ 添加入参」可新增。
            </p>

            <div v-else class="als-input-list">
              <div v-for="(inp, idx) in dynInputs" :key="idx" class="als-dyn-port-row">
                <input
                  :value="inp.name"
                  :aria-label="`入参名 ${idx + 1}`"
                  placeholder="param_name"
                  class="als-mono"
                  @input="renameDynInput(idx, ($event.target as HTMLInputElement).value)"
                />
                <span class="als-arrow">→</span>
                <select v-model="inp.type" :aria-label="`入参类型 ${idx + 1}`">
                  <option v-for="opt in scalarOptions" :key="opt.value" :value="opt.value">
                    {{ opt.label }}
                  </option>
                </select>
                <button
                  type="button"
                  class="als-text-btn danger"
                  :aria-label="`删除入参 ${inp.name || idx + 1}`"
                  title="删除此入参"
                  @click="removeDynInput(idx)"
                >
                  删除 ×
                </button>
              </div>
            </div>
          </article>

          <!-- Empty State When All Blocks Are Deleted -->
          <template v-if="!dynBlocks.length">
            <div class="als-vline" />
            <article class="als-card als-empty-block-card">
              <strong>当前暂无计算块</strong>
              <p class="als-quiet-meta">所有旧逻辑块已清空，请点击下方 Add a block 添加新的计算步骤。</p>
            </article>
          </template>

          <!-- 2. Real Multi-Block Stack (Every Block Editable, Reorderable & Deletable) -->
          <template v-for="(blk, bIdx) in dynBlocks" :key="blk.id">
            <div class="als-vline" />

            <article
              class="als-card"
              :class="{ selected: Boolean(dynExpandedBlocks[blk.id]) }"
              :data-block-id="blk.id"
            >
              <div class="als-card-head">
                <span class="als-card-badge" :class="{ accent: blk.kind === 'use_llm' }">
                  <Icon v-if="blk.kind === 'use_llm'" name="Sparkles" :size="13" />
                  <template v-else>{{ bIdx + 1 }}</template>
                </span>
                <button
                  type="button"
                  class="als-card-title-btn"
                  @click="dynExpandedBlocks[blk.id] = !dynExpandedBlocks[blk.id]"
                >
                  {{ blk.title || blk.id }}
                </button>
                <span class="als-chip" :class="{ blue: blk.kind === 'use_llm' || blk.kind === 'call_function' }">
                  {{ blockKindLabel[blk.kind] }}
                </span>
                <span class="als-grow" />
                <span
                  v-if="dynStepResults[bIdx]"
                  class="als-chip mono stepstate"
                  :class="
                    dynStepResults[bIdx]!.state === '完成'
                      ? 'green'
                      : dynStepResults[bIdx]!.state === '等待'
                        ? ''
                        : 'amber'
                  "
                >
                  {{ dynStepResults[bIdx]!.state }}
                </span>

                <button
                  v-if="bIdx > 0"
                  type="button"
                  class="als-icon-btn"
                  title="上移此块"
                  :aria-label="`上移块 ${bIdx + 1}`"
                  @click="moveDynBlock(bIdx, -1)"
                >
                  <Icon name="ArrowUp" :size="13" />
                </button>
                <button
                  v-if="bIdx < dynBlocks.length - 1"
                  type="button"
                  class="als-icon-btn"
                  title="下移此块"
                  :aria-label="`下移块 ${bIdx + 1}`"
                  @click="moveDynBlock(bIdx, 1)"
                >
                  <Icon name="ArrowDown" :size="13" />
                </button>
                <button
                  type="button"
                  class="als-text-btn"
                  @click="dynExpandedBlocks[blk.id] = !dynExpandedBlocks[blk.id]"
                >
                  {{ dynExpandedBlocks[blk.id] ? '收起' : '展开' }}
                </button>
                <button
                  type="button"
                  class="als-text-btn danger"
                  :aria-label="`删除逻辑块 ${blk.title || blk.id}`"
                  title="删除此逻辑块"
                  @click.stop="removeDynBlock(bIdx)"
                >
                  删除 ×
                </button>
              </div>

              <!-- Collapsed Summary -->
              <div v-if="!dynExpandedBlocks[blk.id]" class="als-collapsed-summary">
                <p class="als-summary-desc">{{ summarizeDynamicBlock(blk) }}</p>
                <div class="als-summary-io">
                  <span>Block ID: <code>{{ blk.id }}</code></span>
                  <span>Output: <code class="als-out-pill">(x) {{ blk.output_var }}</code></span>
                </div>
              </div>

              <!-- Expanded Block Editor (Supports All 8 Backend Block Kinds) -->
              <div v-else class="als-expanded-body">
                <div class="als-two-cols">
                  <label class="als-form-group">
                    <span class="als-form-label">步骤名称</span>
                    <input v-model="blk.title" :aria-label="`块标题 ${bIdx + 1}`" />
                  </label>
                  <label class="als-form-group">
                    <span class="als-form-label">输出变量名 (Output variable)</span>
                    <input v-model="blk.output_var" :aria-label="`块输出变量 ${bIdx + 1}`" class="als-mono" />
                  </label>
                </div>

                <!-- Kind 1: object_query -->
                <template v-if="blk.kind === 'object_query'">
                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">查询本体对象 (Object Type)</span>
                      <select v-model="blk.entity_type" :aria-label="`选择对象类型 ${bIdx + 1}`">
                        <option v-for="obj in catalogObjects" :key="obj.id" :value="obj.id">
                          {{ obj.name }} ({{ obj.id }})
                        </option>
                      </select>
                    </label>
                    <label class="als-form-group">
                      <span class="als-form-label">按入参定位主键（留空则查对象集）</span>
                      <select v-model="blk.id_from_input" :aria-label="`主键来源 ${bIdx + 1}`">
                        <option value="">不限主键（按过滤条件查集合）</option>
                        <option v-for="v in upstreamVariablesAt(bIdx)" :key="v" :value="v">
                          (x) {{ v }}
                        </option>
                      </select>
                    </label>
                  </div>

                  <div class="als-form-group">
                    <div class="als-label-split">
                      <span class="als-form-label">提取到下游作用域的属性字段</span>
                      <button
                        v-if="blk.extract_fields?.length"
                        type="button"
                        class="als-text-btn danger"
                        @click="blk.extract_fields = []"
                      >
                        清空字段
                      </button>
                    </div>
                    <div class="als-var-strip">
                      <button
                        v-for="prop in entityProperties(blk.entity_type)"
                        :key="prop"
                        type="button"
                        class="als-btn small"
                        :aria-pressed="(blk.extract_fields || []).includes(prop)"
                        @click="toggleExtractField(blk, prop)"
                      >
                        {{ (blk.extract_fields || []).includes(prop) ? '✓ ' : '+ ' }}{{ prop }}
                      </button>
                    </div>
                  </div>

                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">返回值聚合方式</span>
                      <select v-model="blk.aggregate">
                        <option value="first">首条对象度量字段 / 主键</option>
                        <option value="count">集合计数 (count)</option>
                        <option value="sum">精确求和 (sum)</option>
                        <option value="max">最大值 (max)</option>
                        <option value="min">最小值 (min)</option>
                      </select>
                    </label>
                    <label class="als-form-group">
                      <span class="als-form-label">度量字段 (Metric field)</span>
                      <select v-model="blk.metric_field">
                        <option value="">默认主键 / 数量</option>
                        <option v-for="prop in entityProperties(blk.entity_type)" :key="prop" :value="prop">
                          {{ prop }}
                        </option>
                      </select>
                    </label>
                  </div>

                  <div class="als-form-group">
                    <div class="als-label-split">
                      <span class="als-form-label">过滤条件 (Filters · 支持 `$变量名`)</span>
                      <button type="button" class="als-text-btn" @click="addBlockFilter(blk)">
                        + 添加过滤条件
                      </button>
                    </div>
                    <div v-for="(flt, fIdx) in blk.filters || []" :key="fIdx" class="als-filter-row">
                      <select v-model="flt.property">
                        <option v-for="prop in entityProperties(blk.entity_type)" :key="prop" :value="prop">
                          {{ prop }}
                        </option>
                      </select>
                      <select v-model="flt.operator">
                        <option value="eq">=</option>
                        <option value="neq">!=</option>
                        <option value="gt">&gt;</option>
                        <option value="gte">&gt;=</option>
                        <option value="lt">&lt;</option>
                        <option value="lte">&lt;=</option>
                        <option value="contains">包含</option>
                      </select>
                      <input v-model="flt.value" placeholder="值 或 $param" class="als-mono" />
                      <button
                        type="button"
                        class="als-text-btn danger"
                        :aria-label="`删除过滤条件 ${fIdx + 1}`"
                        @click="blk.filters?.splice(fIdx, 1)"
                      >
                        删除 ×
                      </button>
                    </div>
                  </div>
                </template>

                <!-- Kind 2: ontology_query -->
                <template v-else-if="blk.kind === 'ontology_query'">
                  <p class="als-summary-desc">
                    基于入参 <code>subject_id</code> 与 <code>as_of</code> 真实穿透数据库中的 <code>Organization</code> 共同控制关系（<code>actual_control</code>）与对外担保关系（<code>external_guarantee</code>），输出关联担保集合与证据锚点。
                  </p>
                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">最大返回条数 (Return limit: 1–5000)</span>
                      <input
                        v-model.number="blk.return_limit"
                        type="number"
                        min="1"
                        max="5000"
                        :aria-label="`关联核查返回上限 ${bIdx + 1}`"
                        class="als-mono"
                      />
                    </label>
                    <div class="als-form-group">
                      <span class="als-form-label">截断安全策略 (INV-06)</span>
                      <div class="als-codebox">触及返回上限自动标记缺证并跳过下游模型推断</div>
                    </div>
                  </div>
                </template>

                <!-- Kind 3: call_function -->
                <template v-else-if="blk.kind === 'call_function'">
                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">选择已就绪函数</span>
                      <select
                        :value="blk.function_ref"
                        :aria-label="`选择调用函数 ${bIdx + 1}`"
                        @change="onSelectCallFn(blk, ($event.target as HTMLSelectElement).value)"
                      >
                        <option v-for="fn in callableFunctions" :key="fn.id" :value="fn.id">
                          {{ fn.name }} ({{ fn.id }}@{{ fn.version }})
                        </option>
                      </select>
                    </label>
                    <label class="als-form-group">
                      <span class="als-form-label">锁定版本</span>
                      <input v-model="blk.function_version" class="als-mono" />
                    </label>
                  </div>

                  <div v-if="blk.arg_bindings" class="als-form-group">
                    <span class="als-form-label">参数绑定（填上游变量名或算术表达式）</span>
                    <div v-for="argKey in Object.keys(blk.arg_bindings)" :key="argKey" class="als-dyn-port-row">
                      <code class="als-var-name">{{ argKey }}</code>
                      <span class="als-arrow">←</span>
                      <input
                        v-model="blk.arg_bindings[argKey]"
                        :aria-label="`参数绑定 ${argKey}`"
                        class="als-mono"
                        list="als-upstream-vars"
                      />
                    </div>
                  </div>
                </template>

                <!-- Kind 4: expression -->
                <template v-else-if="blk.kind === 'expression'">
                  <label class="als-form-group">
                    <span class="als-form-label">确定性求值表达式（支持 + - * / round / min / max / abs / date_diff）</span>
                    <input
                      v-model="blk.expression"
                      :aria-label="`块表达式 ${bIdx + 1}`"
                      class="als-mono"
                      placeholder="如 round(exposure_amount_fen * 10000 / max(1, appraised_value_fen), 0)"
                    />
                  </label>
                  <div v-if="upstreamVariablesAt(bIdx).length" class="als-var-strip">
                    <span class="als-quiet-meta">插入上游变量：</span>
                    <button
                      v-for="v in upstreamVariablesAt(bIdx)"
                      :key="v"
                      type="button"
                      class="als-btn small"
                      @click="blk.expression = blk.expression ? `${blk.expression} ${v}` : v"
                    >
                      (x) {{ v }}
                    </button>
                  </div>
                </template>

                <!-- Kind 5: conditional -->
                <template v-else-if="blk.kind === 'conditional'">
                  <label class="als-form-group">
                    <span class="als-form-label">If 判断条件 (布尔表达式)</span>
                    <input
                      v-model="blk.condition_expr"
                      :aria-label="`条件表达式 ${bIdx + 1}`"
                      class="als-mono"
                      placeholder="如 ltv_bps > 7000"
                    />
                  </label>
                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">Then 命中返回值 / 表达式</span>
                      <input
                        v-model="blk.then_expr"
                        :aria-label="`Then 分支 ${bIdx + 1}`"
                        class="als-mono"
                        placeholder="如 '需追加保证金'"
                      />
                    </label>
                    <label class="als-form-group">
                      <span class="als-form-label">Else 未命中返回值 / 表达式</span>
                      <input
                        v-model="blk.else_expr"
                        :aria-label="`Else 分支 ${bIdx + 1}`"
                        class="als-mono"
                        placeholder="如 '抵质押率合规'"
                      />
                    </label>
                  </div>
                </template>

                <!-- Kind 6: loop -->
                <template v-else-if="blk.kind === 'loop'">
                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">遍历上游集合 (Over collection)</span>
                      <select v-model="blk.over_var">
                        <option v-for="cv in collectionVariables" :key="cv" :value="cv">
                          (x) {{ cv }}
                        </option>
                      </select>
                    </label>
                    <label class="als-form-group">
                      <span class="als-form-label">元素变量前缀 (Item alias)</span>
                      <input v-model="blk.item_var" class="als-mono" placeholder="item" />
                    </label>
                  </div>
                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">过滤表达式（可选，如 item_amount_fen &gt;= 100000000）</span>
                      <input v-model="blk.filter_expr" class="als-mono" />
                    </label>
                    <label class="als-form-group">
                      <span class="als-form-label">归约聚合 (Reduce)</span>
                      <select v-model="blk.reduce_op">
                        <option value="count">满足条件数量 (count)</option>
                        <option value="sum">精确整数求和 (sum)</option>
                        <option value="max">最大值 (max)</option>
                        <option value="min">最小值 (min)</option>
                        <option value="any">任一满足 (any)</option>
                        <option value="all">全部满足 (all)</option>
                      </select>
                    </label>
                  </div>
                  <label
                    v-if="blk.reduce_op === 'sum' || blk.reduce_op === 'max' || blk.reduce_op === 'min'"
                    class="als-form-group"
                  >
                    <span class="als-form-label">映射数值字段 / 表达式 (Map expression)</span>
                    <input v-model="blk.map_expr" class="als-mono" placeholder="如 item_amount_fen" />
                  </label>
                </template>

                <!-- Kind 7: use_llm -->
                <template v-else-if="blk.kind === 'use_llm'">
                  <label class="als-form-group">
                    <span class="als-form-label">Prompt → Instructions (System prompt)</span>
                    <textarea v-model="blk.system_prompt" rows="2" :aria-label="`系统提示词 ${bIdx + 1}`" />
                  </label>

                  <div class="als-form-group">
                    <span class="als-form-label">已绑定输入变量（点击 × 可随时删除任意变量）</span>
                    <div class="als-var-strip">
                      <span v-if="!(blk.task_prompt_variables || []).length" class="als-quiet-meta">
                        当前未绑定任何变量
                      </span>
                      <span v-for="pv in blk.task_prompt_variables || []" :key="pv" class="als-out-pill">
                        (x) {{ pv }}
                        <button
                          type="button"
                          class="als-pill-x"
                          :aria-label="`移除提示词变量 ${pv}`"
                          @click.stop="removeLlmPromptVar(blk, pv)"
                        >
                          ×
                        </button>
                      </span>
                    </div>
                    <div v-if="upstreamVariablesAt(bIdx).length" class="als-var-strip" style="margin-top: 6px">
                      <span class="als-quiet-meta">可选上游变量：</span>
                      <button
                        v-for="v in upstreamVariablesAt(bIdx)"
                        :key="v"
                        type="button"
                        class="als-btn small"
                        :aria-pressed="(blk.task_prompt_variables || []).includes(v)"
                        @click="toggleLlmPromptVar(blk, v)"
                      >
                        {{ (blk.task_prompt_variables || []).includes(v) ? '✓ ' : '+ ' }}(x) {{ v }}
                      </button>
                    </div>
                  </div>

                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">模型路由</span>
                      <select v-model="blk.pinned_model">
                        <option value="Qwen-3.8-Max">Qwen-3.8-Max</option>
                        <option value="DeepSeek-V4-Pro">DeepSeek-V4-Pro</option>
                        <option value="GLM-5.4">GLM-5.4</option>
                      </select>
                    </label>
                    <label class="als-form-group">
                      <span class="als-form-label">模型离线确定性兜底表达式 (INV-09)</span>
                      <input v-model="blk.fallback_expr" class="als-mono" placeholder="'verified_clauses'" />
                    </label>
                  </div>

                  <div class="als-inline-controls">
                    <label class="als-guard-toggle">
                      <input v-model="blk.enforce_input_set_ids" type="checkbox" />
                      <span>仅允许引用上游输入集合内实体/合同 ID（拦截越界幻觉标识）</span>
                    </label>
                  </div>
                </template>

                <!-- Kind 8: decision_rule -->
                <template v-else-if="blk.kind === 'decision_rule'">
                  <div class="als-two-cols">
                    <label class="als-form-group">
                      <span class="als-form-label">
                        复核线阈值（分 / int64） · 折合 {{ formatFenAsWanYuan(blk.threshold_fen) }}
                      </span>
                      <input
                        v-model.number="blk.threshold_fen"
                        type="number"
                        min="0"
                        step="1000000"
                        :aria-label="`裁决阈值分 ${bIdx + 1}`"
                        class="als-mono"
                      />
                    </label>
                    <div class="als-form-group">
                      <span class="als-form-label">临界比较规则</span>
                      <label class="als-guard-toggle" style="margin-top: 8px">
                        <input v-model="blk.inclusive" type="checkbox" />
                        <span>包含临界金额（≥ 触发复核；关闭则为 &gt;）</span>
                      </label>
                    </div>
                  </div>
                  <div class="als-codebox">
                    产出作用域变量：decision_code, decision_label, coverage, total_guarantee_fen, review_hit_count, gap_count, evidence_summary
                  </div>
                </template>

                <div class="als-block-foot">
                  <button
                    type="button"
                    class="als-break-btn"
                    :aria-pressed="dynBreakpointIdx === bIdx + 1"
                    @click="dynBreakpointIdx = dynBreakpointIdx === bIdx + 1 ? -1 : bIdx + 1"
                  >
                    {{ dynBreakpointIdx === bIdx + 1 ? '已设断点' : '在此块后设断点' }}
                  </button>
                  <span class="als-grow" />
                  <button
                    type="button"
                    class="als-text-btn danger"
                    @click="removeDynBlock(bIdx)"
                  >
                    删除此块
                  </button>
                </div>
              </div>
            </article>
          </template>

          <datalist id="als-upstream-vars">
            <option v-for="v in allUpstreamVariables" :key="v" :value="v" />
          </datalist>

          <div class="als-vline" />

          <!-- 3. Add a Block Toolbar (All 8 Real Server Block Kinds) -->
          <div class="als-add-section" role="toolbar" aria-label="添加逻辑块">
            <span class="als-add-caption">Add a block</span>
            <div class="als-add-pills">
              <button type="button" class="als-add-pill" @click="addDynamicBlock('object_query')">
                <Icon name="Search" :size="13" />
                + 对象查询
              </button>
              <button type="button" class="als-add-pill" @click="addDynamicBlock('ontology_query')">
                <Icon name="Network" :size="13" />
                + 关联核查
              </button>
              <button type="button" class="als-add-pill" @click="addDynamicBlock('call_function')">
                <Icon name="Link2" :size="13" />
                + 调用函数
              </button>
              <button type="button" class="als-add-pill" @click="addDynamicBlock('expression')">
                <Icon name="Plus" :size="13" />
                + 公式计算
              </button>
              <button type="button" class="als-add-pill" @click="addDynamicBlock('conditional')">
                <Icon name="Layers3" :size="13" />
                + 条件分支
              </button>
              <button type="button" class="als-add-pill" @click="addDynamicBlock('loop')">
                <Icon name="ListTree" :size="13" />
                + 集合循环
              </button>
              <button type="button" class="als-add-pill" @click="addDynamicBlock('use_llm')">
                <Icon name="Sparkles" :size="13" />
                + Use LLM
              </button>
              <button type="button" class="als-add-pill" @click="addDynamicBlock('decision_rule')">
                <Icon name="CheckSquare" :size="13" />
                + 对账裁决
              </button>
            </div>
          </div>

          <div class="als-vline" />

          <!-- 4. Real Editable & Deletable Output Card -->
          <article class="als-card als-output-card" aria-label="Output 返回输出">
            <div class="als-card-head">
              <span class="als-card-badge"><Icon name="ArrowUpRight" :size="13" /></span>
              <strong class="als-card-title">Output</strong>
              <span class="als-grow" />
              <span class="als-quiet-meta">{{ dynOutputs.length }} 个返回字段 · 0 次业务写入</span>
              <button type="button" class="als-text-btn" @click="addDynOutput">
                + 添加返回字段
              </button>
            </div>

            <p v-if="!dynOutputs.length" class="als-empty-hint">
              当前未配置返回字段，请点击右上角「+ 添加返回字段」（保存草稿需至少 1 个返回字段）。
            </p>

            <div v-else class="als-input-list">
              <div v-for="(out, idx) in dynOutputs" :key="idx" class="als-dyn-output-row">
                <input
                  :value="out.name"
                  :aria-label="`返回字段名 ${idx + 1}`"
                  class="als-mono"
                  placeholder="output_field"
                  @input="renameDynOutput(idx, ($event.target as HTMLInputElement).value)"
                />
                <select v-model="out.type" :aria-label="`返回字段类型 ${idx + 1}`">
                  <option v-for="opt in scalarOptions" :key="opt.value" :value="opt.value">
                    {{ opt.label }}
                  </option>
                </select>
                <span class="als-arrow">←</span>
                <input
                  v-model="dynOutputBindings[out.name]"
                  :aria-label="`返回绑定 ${out.name || idx + 1}`"
                  class="als-mono"
                  list="als-upstream-vars"
                  placeholder="绑定上游变量或表达式"
                />
                <button
                  type="button"
                  class="als-text-btn danger"
                  :aria-label="`删除返回字段 ${out.name || idx + 1}`"
                  title="删除此返回字段"
                  @click="removeDynOutput(idx)"
                >
                  删除 ×
                </button>
              </div>
            </div>
          </article>
        </div>
      </main>

      <!-- ========================================================================= -->
      <!-- CENTER CANVAS B: REAL SIDE-BY-SIDE VERSION COMPARE                        -->
      <!-- ========================================================================= -->
      <main v-else class="als-canvas" aria-label="历史版本左右对比">
        <div class="als-compare-banner">
          <Icon name="History" :size="14" />
          <span>
            正在对比：
            <strong>{{ baselineVersionLabel }}</strong> →
            <strong>v{{ dynVersion }} (当前编辑态)</strong>
          </span>
          <span class="als-grow" />
          <button type="button" class="als-text-btn" @click="canvasMode = 'spine'">
            退出对比 ×
          </button>
        </div>

        <div class="als-compare-wrap">
          <div class="als-compare-col">
            <div class="als-compare-head">
              <span class="als-col-badge">[L]</span>
              <strong>{{ baselineVersionLabel }}</strong>
            </div>

            <article
              v-for="d in blockDiffs"
              :key="'L:' + d.blockId"
              class="als-compare-card"
              :class="{ muted: d.status === 'unchanged' }"
            >
              <div class="als-card-head">
                <span class="als-card-badge mono">{{ d.index }}</span>
                <strong class="als-card-title">{{ d.title }}</strong>
                <span class="als-grow" />
                <span class="als-quiet-meta">
                  {{ d.status === 'added' ? '无此块' : d.status === 'unchanged' ? '一致' : '基线快照' }}
                </span>
              </div>
              <p class="als-compare-summary">{{ d.leftSummary }}</p>
            </article>
          </div>

          <div class="als-compare-col">
            <div class="als-compare-head">
              <span class="als-col-badge blue">[R]</span>
              <strong>v{{ dynVersion }} · 当前草稿</strong>
              <span class="als-grow" />
              <span class="als-chip" :class="!dynAllTestsPassed ? 'red' : 'blue'">
                {{ !dynAllTestsPassed ? '存在失败单测' : `${modifiedDiffCount} 处结构变更` }}
              </span>
            </div>

            <article
              v-for="d in blockDiffs"
              :key="'R:' + d.blockId"
              class="als-compare-card"
              :class="{
                muted: d.status === 'unchanged',
                changed: d.status === 'modified' || d.status === 'added',
                regressed: d.status === 'removed'
              }"
            >
              <div class="als-card-head">
                <span class="als-card-badge mono" :class="{ accent: d.status !== 'unchanged' }">{{ d.index }}</span>
                <strong class="als-card-title">{{ d.title }}</strong>
                <span class="als-grow" />
                <span
                  v-if="d.status !== 'unchanged'"
                  class="als-chip"
                  :class="d.status === 'removed' ? 'red' : 'blue'"
                >
                  {{ d.status === 'added' ? '新增块' : d.status === 'removed' ? '已删除' : '已修改' }}
                </span>
                <span v-else class="als-quiet-meta">一致</span>
              </div>
              <p class="als-compare-summary">{{ d.rightSummary }}</p>
            </article>
          </div>
        </div>
      </main>

      <!-- ========================================================================= -->
      <!-- ON-DEMAND SERVER DEBUGGER DRAWER                                          -->
      <!-- ========================================================================= -->
      <aside
        v-if="showDebugger && canvasMode === 'spine'"
        class="als-pane als-debugger-pane"
        aria-label="调试轨迹 Debugger"
      >
        <div class="als-pane-head">
          <strong>调试轨迹 Debugger</strong>
          <div class="als-debug-controls">
            <button
              type="button"
              class="als-btn small"
              :disabled="dynRunningPreview || !!saveValidationHint"
              @click="runDynamicPreview(true)"
            >
              单步
            </button>
            <button
              v-if="dynPaused"
              type="button"
              class="als-btn small"
              @click="runDynamicPreview(false)"
            >
              继续
            </button>
            <button
              v-if="dynPaused"
              type="button"
              class="als-btn small danger"
              @click="stopDebug"
            >
              停止
            </button>
            <button
              type="button"
              class="als-icon-btn"
              aria-label="关闭调试轨迹"
              title="收起调试轨迹"
              @click="showDebugger = false"
            >
              <Icon name="ChevronsRight" :size="15" />
            </button>
          </div>
        </div>

        <div class="als-pane-body">
          <p v-if="dynRunError" class="als-refusal-box" role="alert">{{ dynRunError }}</p>
          <p v-else-if="!dynStepResults.length" class="als-quiet-helper">
            点击右侧 Preview run 获取服务端逐块真实执行轨迹。
          </p>
          <article
            v-for="(st, idx) in dynStepResults"
            :key="st.block_id + ':' + idx"
            class="als-step-card"
            :data-state="st.state"
          >
            <div class="als-step-top">
              <strong>{{ idx + 1 }} · {{ st.title }}</strong>
              <span
                class="als-chip mono"
                :class="st.state === '完成' ? 'green' : st.state === '等待' ? '' : 'amber'"
              >
                {{ st.state }}{{ st.duration_ms ? ` · ${st.duration_ms.toFixed(1)}ms` : '' }}
              </span>
            </div>
            <p class="als-step-detail">{{ st.detail }}</p>
            <div v-if="st.rendered_prompt" class="als-codebox">
              <div class="als-quiet-meta">Prompt 输入</div>
              {{ st.rendered_prompt }}
            </div>
            <div v-if="st.output_value !== undefined" class="als-codebox">
              (x) {{ st.output_var }} = {{ JSON.stringify(st.output_value) }}
            </div>
            <div v-if="st.evidence_refs?.length" class="als-ev-row">
              <span v-for="ev in st.evidence_refs" :key="ev" class="als-chip blue mono">{{ ev }}</span>
            </div>
          </article>
        </div>
      </aside>

      <!-- ========================================================================= -->
      <!-- RIGHT CONTEXTUAL DRAWER (100% Real Server Operations)                     -->
      <!-- ========================================================================= -->
      <aside class="als-pane als-utility-pane" aria-label="函数辅助工作栏">
        <!-- Drawer 1: Preview run -->
        <template v-if="rightDrawer === 'run'">
          <div class="als-pane-head">
            <strong>Preview run</strong>
            <span class="als-quiet-meta">{{ dynRunningPreview ? '服务端求值中…' : '真实数据库求值' }}</span>
          </div>

          <div class="als-pane-body">
            <p class="als-quiet-helper">
              直接请求后端通用多块执行器对数据库真实本体实例与关系求值，不产生任何业务落账副作用。
            </p>

            <div class="als-section-label">Function inputs</div>
            <p v-if="!dynInputs.length" class="als-quiet-meta">当前函数无输入参数，可直接运行试跑。</p>
            <label v-for="inp in dynInputs" :key="inp.name" class="als-field">
              <span>{{ inp.name }} <small>{{ inp.type }}</small></span>
              <input
                v-model="dynPreviewInputs[inp.name]"
                :aria-label="`试跑入参 ${inp.name}`"
                class="als-mono"
                :placeholder="`输入 ${inp.name}`"
              />
            </label>

            <div class="als-output-preview">
              <div class="als-label-split">
                <strong>Function output</strong>
                <span class="als-chip" :class="dynLastOutputs ? 'green' : dynPaused ? 'amber' : ''">
                  {{ dynPaused ? '断点已暂停' : dynLastOutputs ? '求值成功' : '待试跑' }}
                </span>
              </div>

              <pre v-if="dynLastOutputs" class="als-curl-box" aria-label="函数试跑输出">{{ JSON.stringify(dynLastOutputs, null, 2) }}</pre>

              <button
                type="button"
                class="als-link-btn"
                @click="canvasMode = 'spine'; showDebugger = !showDebugger"
              >
                {{ showDebugger ? '收起 Debugger 执行日志' : '打开 Debugger 查看服务端逐块执行日志 →' }}
              </button>
            </div>

            <div class="als-run-actions">
              <button
                type="button"
                class="als-btn primary full"
                :disabled="dynRunningPreview || !!saveValidationHint"
                @click="runDynamicPreview(false)"
              >
                <Icon name="Play" :size="13" />
                {{ dynRunningPreview ? '求值中…' : 'Preview run' }}
              </button>

              <button
                type="button"
                class="als-btn full"
                :disabled="!dynLastOutputs"
                @click="createBlankOrCurrentUnitTest"
              >
                + 存为单元测试用例 (Add as test case)
              </button>
            </div>
          </div>
        </template>

        <!-- Drawer 2: Real Persisted Unit Tests -->
        <template v-else-if="rightDrawer === 'tests'">
          <div class="als-pane-head">
            <strong>单元测试 (Unit tests)</strong>
            <div class="als-debug-controls">
              <button type="button" class="als-btn small" @click="createBlankOrCurrentUnitTest">
                + 新建用例
              </button>
              <button
                type="button"
                class="als-btn small primary"
                :disabled="dynRunningTests || !dynUnitTests.length || !!saveValidationHint"
                @click="runDynamicUnitTests"
              >
                <Icon name="Play" :size="12" />
                {{ dynRunningTests ? '运行中…' : '全部运行' }}
              </button>
            </div>
          </div>

          <div class="als-pane-body">
            <span class="als-quiet-meta">
              共 {{ dynUnitTests.length }} 条持久化测试 · 服务端 Publish 时强制全量校验
            </span>

            <p v-if="!dynUnitTests.length" class="als-empty-hint">
              当前暂无单元测试用例。可在试跑后点击「存为单元测试用例」或右上角「+ 新建用例」。
            </p>

            <div v-else class="als-ut-list" role="list" aria-label="单元测试列表">
              <article
                v-for="(tc, tIdx) in dynUnitTests"
                :key="tc.id"
                role="listitem"
                class="als-ut-card"
                :class="{ failed: dynTestResults[tIdx] && !dynTestResults[tIdx]!.passed }"
              >
                <div class="als-ut-head-row">
                  <button
                    type="button"
                    class="als-ut-head"
                    @click="expandedTestId = expandedTestId === tc.id ? '' : tc.id"
                  >
                    <Icon :name="!dynTestResults[tIdx] || dynTestResults[tIdx]!.passed ? 'CircleCheck' : 'CircleAlert'" :size="14" />
                    <span class="als-ut-title">{{ tc.id }} · {{ tc.name }}</span>
                    <span
                      class="als-chip mono"
                      :class="!dynTestResults[tIdx] ? '' : dynTestResults[tIdx]!.passed ? 'green' : 'red'"
                    >
                      {{ !dynTestResults[tIdx] ? '待运行' : dynTestResults[tIdx]!.passed ? '通过' : '未过' }}
                    </span>
                  </button>
                  <button
                    type="button"
                    class="als-text-btn danger"
                    :aria-label="`删除测试用例 ${tc.id}`"
                    title="删除此测试用例"
                    @click.stop="removeUnitTest(tIdx)"
                  >
                    ×
                  </button>
                </div>

                <div v-if="expandedTestId === tc.id" class="als-ut-detail">
                  <label class="als-field">
                    <span>用例名称</span>
                    <input v-model="tc.name" :aria-label="`用例名称 ${tc.id}`" />
                  </label>

                  <div class="als-quiet-meta">输入参数</div>
                  <label v-for="inp in dynInputs" :key="'ut-in:' + inp.name" class="als-field">
                    <span><code>{{ inp.name }}</code> ({{ inp.type }})</span>
                    <input
                      :value="tc.inputs[inp.name] ?? ''"
                      class="als-mono"
                      @input="updateUnitTestInput(tc, inp, ($event.target as HTMLInputElement).value)"
                    />
                  </label>

                  <div class="als-quiet-meta">预期输出断言</div>
                  <div v-for="out in dynOutputs" :key="'ut-out:' + out.name" class="als-ut-expect-row">
                    <code>{{ out.name }}</code>
                    <input
                      :value="tc.expected[out.name] ?? ''"
                      placeholder="留空或点击 × 不校验此字段"
                      class="als-mono"
                      @input="updateUnitTestExpected(tc, out, ($event.target as HTMLInputElement).value)"
                    />
                    <button
                      v-if="out.name in tc.expected"
                      type="button"
                      class="als-text-btn danger"
                      :title="`取消断言 ${out.name}`"
                      @click="removeExpectedField(tc, out.name)"
                    >
                      ×
                    </button>
                  </div>

                  <div v-if="dynTestResults[tIdx]" class="als-ut-row">
                    <span>服务端实测</span>
                    <span class="als-chip mono" :class="dynTestResults[tIdx]!.passed ? 'green' : 'red'">
                      {{ dynTestResults[tIdx]!.error || JSON.stringify(dynTestResults[tIdx]!.outputs) }}
                    </span>
                  </div>

                  <div class="als-inline-controls">
                    <button type="button" class="als-btn small" @click="loadTestCaseIntoPreview(tc)">
                      载入试跑
                    </button>
                    <span class="als-grow" />
                    <button type="button" class="als-text-btn danger" @click="removeUnitTest(tIdx)">
                      删除此用例
                    </button>
                  </div>
                </div>
              </article>
            </div>
          </div>
        </template>

        <!-- Drawer 3: API & Consumption Bindings (Uses) -->
        <template v-else-if="rightDrawer === 'uses'">
          <div class="als-pane-head">
            <strong>API 与消费绑定 (Uses)</strong>
            <span class="als-chip green mono">v{{ displayPublishedVersion }}</span>
          </div>

          <div class="als-pane-body">
            <div class="als-api-status">
              <span class="als-live-dot" aria-hidden="true" />
              <span>{{ dynPublishedVersion ? 'Ontology Function API 已发布' : '发布后生成网关端点' }}</span>
              <span class="als-grow" />
              <code class="als-mono">{{ apiContract.apiName }}</code>
            </div>

            <div v-if="selectedOsdkApp" class="als-gateway-app">
              <div class="als-label-split">
                <span class="als-quiet-meta">API Gateway 绑定应用</span>
                <span class="als-chip" :class="isBoundToSelectedApp ? 'green' : 'amber'">
                  {{ isBoundToSelectedApp ? '已授权接入' : '待发布绑定' }}
                </span>
              </div>
              <strong>{{ selectedOsdkApp.name }}</strong>
              <code class="als-quiet-meta">{{ selectedOsdkApp.appId }} · {{ selectedOsdkApp.ontologyDomain }}</code>
            </div>

            <div class="als-section-label">直接 API 调用</div>
            <div class="als-codebox">POST {{ apiContract.endpointPath }}</div>
            <pre class="als-curl-box" aria-label="curl 请求示例">{{ apiContract.curlCommand }}</pre>

            <div class="als-two-btns">
              <button
                type="button"
                class="als-btn primary"
                @click="copyTextSnippet(apiContract.curlCommand, 'curl / API 请求')"
              >
                <Icon name="Terminal" :size="13" />
                复制 curl / API 请求
              </button>
              <button
                type="button"
                class="als-btn"
                @click="copyTextSnippet(apiContract.osdkSnippet, 'OSDK 调用代码')"
              >
                <Icon name="Copy" :size="13" />
                复制 OSDK 调用
              </button>
            </div>

            <button
              v-if="isLiveHttp"
              type="button"
              class="als-btn full"
              :disabled="gatewayTesting || gatewaySaving || !!saveValidationHint"
              @click="testLiveOsdkGateway"
            >
              <Icon name="Play" :size="13" />
              {{ gatewayTesting ? '正在调用 OSDK API Gateway…' : '在线实测网关 API (当前试跑参数)' }}
            </button>

            <p v-if="copyFeedback" class="als-copy-toast" role="status">{{ copyFeedback }}</p>
            <p v-if="liveGatewayError" class="als-refusal-box" role="alert">{{ liveGatewayError }}</p>
            <pre v-if="liveGatewayOutput" class="als-curl-box" aria-label="网关真实响应">{{ liveGatewayOutput }}</pre>

            <div class="als-section-label">一键消费渠道（同一 API 免二次开发）</div>
            <div class="als-channel-list">
              <div class="als-channel-row">
                <div>
                  <strong>REST API / OSDK</strong>
                  <small>TypeScript &amp; Python 类型化客户端直调</small>
                </div>
                <span class="als-chip green">已就绪</span>
              </div>

              <div class="als-channel-row">
                <div>
                  <strong>暴露为 Skill / Ontology MCP 工具</strong>
                  <small>
                    工具名 <code>{{ apiContract.mcpToolName }}</code> · 端点 <code>{{ apiContract.mcpEndpointPath }}</code>
                  </small>
                </div>
                <button
                  type="button"
                  role="switch"
                  class="als-switch"
                  :class="{ on: exposedAsMcpTool }"
                  :aria-checked="exposedAsMcpTool"
                  aria-label="暴露为 Skill 与 Ontology MCP 工具"
                  :disabled="gatewaySaving"
                  @click="toggleMcpExposure"
                >
                  <span class="als-switch-knob" />
                </button>
              </div>

              <div class="als-channel-row">
                <div>
                  <strong>场景视图组件 (SceneView)</strong>
                  <small>业务页面直调同一函数版本</small>
                </div>
                <button type="button" class="als-text-btn" @click="openSkillSurface">
                  查看 Skill 规程 ↗
                </button>
              </div>

              <div class="als-channel-row">
                <div>
                  <strong>本体行动 (Action) 前置计算</strong>
                  <small>仅输出候选提案，落账走 Action 独立鉴权审批</small>
                </div>
                <span class="als-quiet-meta">零直写</span>
              </div>
            </div>
          </div>
        </template>

        <!-- Drawer 4: Real Database Persisted Run History -->
        <template v-else-if="rightDrawer === 'runs'">
          <div class="als-pane-head">
            <strong>历史运行记录 (Runs)</strong>
            <span class="als-chip mono">{{ visibleServerRuns.length }} 条</span>
          </div>
          <div class="als-pane-body">
            <input
              v-model="runFilter"
              type="search"
              aria-label="搜索运行"
              placeholder="按运行号、版本或输入参数筛选…"
            />

            <p v-if="!visibleServerRuns.length" class="als-empty-hint">
              当前暂无服务端运行记录。执行 Preview run 试跑后将自动记录在数据库中，并支持随时删除。
            </p>

            <template v-else>
              <div class="als-recent-list">
                <button
                  v-for="r in visibleServerRuns"
                  :key="r.run_id"
                  type="button"
                  class="als-recent-item"
                  :aria-pressed="currentServerRun?.run_id === r.run_id"
                  @click="selectedRunId = r.run_id"
                >
                  <span class="als-mono">{{ r.run_id.slice(0, 16) }} · v{{ r.version }}</span>
                  <span class="als-chip mono">{{ Math.round(r.duration_ms || 0) }}ms</span>
                </button>
              </div>

              <div v-if="currentServerRun" class="als-step-card">
                <div class="als-label-split">
                  <strong class="als-mono">{{ currentServerRun.run_id }}</strong>
                  <button
                    type="button"
                    class="als-text-btn danger"
                    :aria-label="`删除运行记录 ${currentServerRun.run_id}`"
                    @click="deleteServerRun(currentServerRun)"
                  >
                    删除记录 ×
                  </button>
                </div>
                <dl class="als-kv">
                  <dt>版本</dt>
                  <dd class="als-mono">v{{ currentServerRun.version }}</dd>
                  <dt>时间</dt>
                  <dd class="als-mono">{{ currentServerRun.created_at.slice(0, 19).replace('T', ' ') }}</dd>
                  <dt>摘要</dt>
                  <dd class="als-mono">{{ (currentServerRun.digest || '').slice(0, 16) || '—' }}</dd>
                </dl>

                <div class="als-codebox">
                  <div class="als-quiet-meta">输入参数</div>
                  {{ JSON.stringify(currentServerRun.inputs) }}
                </div>
                <div class="als-codebox">
                  <div class="als-quiet-meta">输出结果</div>
                  {{ JSON.stringify(currentServerRun.outputs) }}
                </div>

                <div class="als-inline-controls">
                  <button type="button" class="als-btn small" @click="replayServerRunInPreview(currentServerRun)">
                    载入此输入重跑
                  </button>
                  <button type="button" class="als-btn small" @click="exportServerRunReceipt(currentServerRun)">
                    导出回执 JSON
                  </button>
                </div>
              </div>
            </template>
          </div>
        </template>

        <!-- Drawer 5: Real Function Config & Draft Deletion -->
        <template v-else>
          <div class="als-pane-head">
            <strong>函数配置 (Config)</strong>
            <code class="als-mono">v{{ dynVersion }}</code>
          </div>
          <div class="als-pane-body">
            <label class="als-field">
              <span>函数名称</span>
              <input v-model="dynName" aria-label="函数名" maxlength="64" />
            </label>

            <label class="als-field">
              <span>业务说明</span>
              <textarea
                v-model="dynDescription"
                rows="2"
                aria-label="函数说明"
                placeholder="说明函数计算口径、适用对象与消费契约…"
              />
            </label>

            <label class="als-field">
              <span>目标语义版本号</span>
              <input v-model="dynVersion" aria-label="目标版本号" class="als-mono" />
            </label>

            <div class="als-codebox">
              <div class="als-quiet-meta">自动推导执行契约</div>
              <div>模式：<code>{{ derivedMode.mode }}</code> · 确定性：<code>{{ derivedMode.deterministic }}</code></div>
              <div v-if="derivedMode.mode === 'ontology_query'">
                读取白名单：
                <code>{{ derivedAllowedReads.map(r => r.object_type).join(', ') || '无' }}</code>
              </div>
            </div>

            <div v-if="dynRevision > 0" class="als-danger-zone">
              <div>
                <strong>删除当前草稿版本</strong>
                <small>从数据库永久移除草稿 {{ activeFunctionId }}@{{ dynVersion }}（不影响已发布版本）</small>
              </div>
              <button
                type="button"
                class="als-btn danger full"
                :disabled="deletingDraft"
                @click="deleteCurrentDraftVersion"
              >
                <Icon name="Trash2" :size="13" />
                {{ deletingDraft ? '正在删除…' : `删除草稿 v${dynVersion}` }}
              </button>
            </div>
          </div>
        </template>
      </aside>

      <!-- Far-Right 42px Minimalist Vertical Icon Strip -->
      <nav class="als-rightrail" aria-label="编辑器辅助面板切换">
        <button
          type="button"
          class="als-rail-btn"
          title="函数配置"
          aria-label="函数配置"
          :aria-pressed="rightDrawer === 'config'"
          @click="rightDrawer = 'config'"
        >
          <Icon name="Sliders" :size="15" />
        </button>
        <button
          type="button"
          class="als-rail-btn"
          title="Preview run 试跑"
          aria-label="试跑面板"
          :aria-pressed="rightDrawer === 'run' && canvasMode === 'spine'"
          @click="canvasMode = 'spine'; rightDrawer = 'run'"
        >
          <Icon name="Play" :size="15" />
        </button>
        <button
          type="button"
          class="als-rail-btn"
          title="单元测试 Unit tests"
          aria-label="单元测试面板"
          :aria-pressed="rightDrawer === 'tests'"
          @click="rightDrawer = 'tests'"
        >
          <Icon name="CheckSquare" :size="15" />
        </button>
        <button
          type="button"
          class="als-rail-btn"
          title="历史版本对比 Versions"
          aria-label="版本对比"
          :aria-pressed="canvasMode === 'diff'"
          @click="toggleCompareVersions"
        >
          <Icon name="Layers3" :size="15" />
        </button>
        <button
          type="button"
          class="als-rail-btn"
          title="历史运行记录 Runs"
          aria-label="运行记录面板"
          :aria-pressed="rightDrawer === 'runs'"
          @click="canvasMode = 'spine'; rightDrawer = 'runs'; loadServerRuns()"
        >
          <Icon name="History" :size="15" />
        </button>
        <button
          type="button"
          class="als-rail-btn"
          title="API 与消费绑定 Uses"
          aria-label="API 与消费绑定"
          :aria-pressed="rightDrawer === 'uses'"
          @click="canvasMode = 'spine'; rightDrawer = 'uses'"
        >
          <Icon name="Link2" :size="15" />
        </button>
      </nav>
    </div>

    <!-- Lightweight Publish Confirmation Dialog -->
    <dialog ref="publishDialog" aria-label="发布 Function API 确认">
      <header class="als-dialog-head">
        <strong>Publish Function API · v{{ dynVersion }}</strong>
        <button type="button" class="als-btn small" @click="publishDialog?.close()">关闭</button>
      </header>
      <p class="als-dialog-desc">
        服务端将执行持久化单元测试门禁，冻结不可变版本并自动授权绑定至 API Gateway ({{ apiContract.endpointPath }}) 与 Ontology MCP 工具 ({{ apiContract.mcpToolName }})。
      </p>
      <label class="als-field">
        <span>版本发布说明</span>
        <textarea v-model="publishReason" rows="2" aria-label="操作原因" placeholder="输入简短版本变更说明…" />
      </label>
      <footer class="als-dialog-foot">
        <button type="button" class="als-btn" @click="publishDialog?.close()">取消</button>
        <button
          type="button"
          class="als-btn primary"
          :disabled="!publishReason.trim() || gatewaySaving"
          @click="confirmPublishAction"
        >
          {{ gatewaySaving ? '发布中…' : '确认发布 API' }}
        </button>
      </footer>
    </dialog>
  </section>
</template>
