import type { InjectionKey } from 'vue'
import {
  trialJSON,
  type CaseSpec,
  type Criterion,
  type DatasetTier,
  type EvaluatorSpec,
  type Report,
  type TrialCase,
  type TrialTarget,
  type Values,
  type Verdict
} from './evaluationTrial'

export const sections = {
  plans: '评测套件',
  datasets: '评测数据集',
  evaluators: '评测器',
  reviews: '复核与回归沉淀',
  runs: '运行记录',
  gates: '发布准入门禁'
}

export const origins: Record<string, string> = {
  manual: '手工录入',
  json: 'JSON 导入',
  example: '内置合成标量示例',
  unit_tests: '函数单元测试提取'
}

export const datasetTiers: Record<DatasetTier, { label: string; badge: string; hint: string }> = {
  development: {
    label: 'Development 开发集',
    badge: '开发集',
    hint: '开发者可见，用于日常调测与版本对照'
  },
  regression: {
    label: 'Regression 回归集',
    badge: '回归集',
    hint: '版本化留存的历史修复样本集，用于防止后续改动退化'
  }
}

export const failureCategoryLabels: Record<string, string> = {
  data_missing: '供数或输入缺失 (data_missing)',
  ontology_gap: '本体定义缺失 (ontology_gap)',
  logic_error: '规则条件或计算错误 (logic_error)',
  mapping_error: '字段或口径映射错误 (mapping_error)',
  model_variance: '模型输出分歧 (model_variance)',
  tool_error: '工具或权限错误 (tool_error)',
  contract_error: '输出契约或门禁缺失 (contract_error)',
  human_review: '人工复核修正 (human_review)'
}

export const portLabels: Record<string, string> = {
  audit_fen: '审计收入（分）',
  reported_fen: '申报收入（分）',
  has_original: '原件齐全',
  review: '需人工复核'
}

export const verdicts = { passed: '通过', failed: '失败', incomplete: '不完整' }
export type Kind = keyof typeof sections
export type EvaluationNavSection = Kind | 'trial'
export type Origin = 'manual' | 'json' | 'example' | 'unit_tests' | string
export type Link = { id: string; revision: number }
type Version = Pick<TrialTarget, 'version' | 'revision'>
export type Subject = Pick<TrialTarget, 'source' | 'function_id'> & { candidate: Version; baseline?: Version }

export type ReviewDetail = {
  failure_category: string
  decision: 'confirmed_issue' | 'needs_revision' | 'rejected_signal'
  run_id?: string
  case_id?: string
  production_diff?: string
  reviewer_notes?: string
  proposed_case?: TrialCase
  case_spec?: CaseSpec
  promoted_dataset?: Link
}

export type Entry = Link & {
  kind: Kind
  name: string
  description?: string
  archived: boolean
  actor: string
  updated_at: string
  origin: Origin
  tier?: DatasetTier
  count: number
  subject?: Subject
  template?: Subject
  dataset?: Link
  dataset_name?: string
  plan?: Link
  passed: number
  verdict?: Verdict
  redline_violations?: number
  criteria_count?: number
  cases?: TrialCase[]
  case_specs?: Record<string, CaseSpec>
  criteria?: Criterion[]
  evaluator?: EvaluatorSpec
  review?: ReviewDetail
  report?: Report
}

export interface EvaluationDirectoryState {
  plans?: number
  datasets?: number
  evaluators?: number
  reviews?: number
  pendingReviews?: number
  runs?: number
  catalog?: number
}

export const evaluationDirectoryKey: InjectionKey<EvaluationDirectoryState> = Symbol('evaluationDirectory')

export function emptyEvaluationDirectory(): EvaluationDirectoryState {
  return {
    plans: undefined,
    datasets: undefined,
    evaluators: undefined,
    reviews: undefined,
    pendingReviews: undefined,
    runs: undefined,
    catalog: undefined
  }
}

export function portLabel(name: string): string {
  return portLabels[name] || name
}

export function formatTypedValueHint(type: string, raw: string | number | boolean | undefined): string {
  if (raw === '' || raw === undefined || typeof raw === 'boolean') return ''
  const text = String(raw).trim()
  if (!text) return ''
  if (type === 'money_fen' && /^-?\d+$/.test(text)) {
    const num = Number(text)
    if (!Number.isSafeInteger(num)) return ''
    const yuan = num / 100
    const absYuan = Math.abs(yuan)
    if (absYuan >= 1e8) {
      return `¥${yuan.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}（${(yuan / 1e8).toFixed(2)} 亿元）`
    }
    if (absYuan >= 1e4) {
      return `¥${yuan.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}（${(yuan / 1e4).toFixed(2)} 万元）`
    }
    return `¥${yuan.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
  }
  if (type === 'rate_bps' && /^-?\d+$/.test(text)) {
    const bps = Number(text)
    if (!Number.isSafeInteger(bps)) return ''
    return `${(bps / 100).toFixed(2)}%`
  }
  return ''
}

export function computeWorldDiffLines(
  baseInputs: Record<string, string | number | boolean> | undefined,
  childInputs: Record<string, string | number | boolean> | undefined,
  note?: string
): Array<{ tone: 'remove' | 'add' | 'change'; text: string }> {
  const lines: Array<{ tone: 'remove' | 'add' | 'change'; text: string }> = []
  if (note?.trim()) {
    lines.push({ tone: 'change', text: note.trim() })
  }
  if (!baseInputs || !childInputs) return lines
  const keys = Array.from(new Set([...Object.keys(baseInputs), ...Object.keys(childInputs)]))
  for (const key of keys) {
    const b = baseInputs[key]
    const c = childInputs[key]
    if (String(b) === String(c)) continue
    if (b !== undefined && (c === undefined || c === '' || c === 'false' || c === false)) {
      lines.push({ tone: 'remove', text: `${portLabel(key)} (${key}): ${String(b)} → ${String(c ?? '未提供')}` })
    } else if ((b === undefined || b === 'false' || b === false || b === 0 || b === '0') && c !== undefined) {
      lines.push({ tone: 'add', text: `${portLabel(key)} (${key}): ${String(b ?? '未设')} → ${String(c)}` })
    } else {
      lines.push({ tone: 'change', text: `${portLabel(key)} (${key}): ${String(b)} → ${String(c)}` })
    }
  }
  return lines
}

export function importSamples(text: string): TrialCase[] {
  const parsed = trialJSON<TrialCase[] | { cases?: TrialCase[] }>(text)
  const items = Array.isArray(parsed) ? parsed : parsed?.cases
  if (!Array.isArray(items) || !items.length || items.length > 64) throw new Error('需要 1 至 64 条样本')
  const ids = new Set<string>()
  const fields = (value: Values) =>
    value &&
    typeof value === 'object' &&
    !Array.isArray(value) &&
    Object.values(value).every(v => ['number', 'string', 'boolean'].includes(typeof v))
  return items.map((item, index) => {
    if (typeof item?.id !== 'string' || !item.id.trim() || ids.has(item.id.trim())) {
      throw new Error(`第 ${index + 1} 条样本缺少编号或编号重复`)
    }
    ids.add(item.id.trim())
    if (Object.keys(item).some(key => !['id', 'name', 'inputs', 'expected'].includes(key))) {
      throw new Error(`${item.id} 含有未知字段`)
    }
    if (!fields(item.inputs) || !fields(item.expected) || !Object.keys(item.expected).length) {
      throw new Error(`${item.id} 输入或预期结果无效`)
    }
    return { id: item.id.trim(), name: String(item.name ?? ''), inputs: item.inputs, expected: item.expected }
  })
}

export const targetKey = (t: Pick<TrialTarget, 'source' | 'function_id' | 'version' | 'revision'>) =>
  `${t.source}:${t.function_id}@${t.version}:${t.revision}`
export const targetName = (t: Pick<TrialTarget, 'source' | 'name' | 'version' | 'revision'>) =>
  `${t.source === 'example' ? '示例 · ' : ''}${t.name} · ${t.version} (r${t.revision})`
export const versionOf = (t: Pick<TrialTarget, 'version' | 'revision'>) => ({ version: t.version, revision: t.revision })
export const subjectOf = (t: Pick<TrialTarget, 'source' | 'function_id' | 'version' | 'revision'>): Subject => ({
  source: t.source,
  function_id: t.function_id,
  candidate: versionOf(t)
})
export const subjectKey = (s: Subject, version = s.candidate) => targetKey({ ...s, ...version })
export const refOf = (item: Link) => ({ id: item.id, revision: item.revision })
