export type Values = Record<string, string | number | boolean>
export type TrialCase = { id: string; name: string; inputs: Values; expected: Values }
export type Port = { name: string; type: string; required?: boolean }
export type Version = { version: string; revision: number }

export type DatasetTier = 'development' | 'regression'

export type CaseSpec = {
  base_case_id?: string
  note?: string
}

export type SubjectRef = {
  source: 'example' | 'workspace'
  function_id: string
  candidate: Version
  baseline?: Version
}

export type Criterion = {
  id: string
  title: string
  evaluator_id: string
  severity: 'must' | 'redline'
  redline_port?: string
  forbidden_bool?: boolean
  ref_function?: SubjectRef
}

export type EvaluatorSpec = {
  id: string
  revision: number
  name: string
  description?: string
  category: 'deterministic' | 'redline' | 'function_recalc' | 'ontology_diff' | 'llm_semantic' | 'human_rubric'
  passing_condition: string
  builtin: boolean
  implemented: boolean
  pending_reason?: string
  redline_port?: string
  forbidden_bool?: boolean
  ref_function?: SubjectRef
}

export type TrialTarget = Version & {
  source: 'example' | 'workspace'
  function_id: string
  name: string
  kind: 'expression' | 'aip_logic'
  inputs: Port[]
  outputs: Port[]
  cases?: TrialCase[]
}

export type Verdict = 'passed' | 'failed' | 'incomplete'

export type DimensionSummary = {
  key: string
  label: string
  metric: string
  detail?: string
  verdict: Verdict
  redline?: boolean
}

type Summary = Version & {
  function_id: string
  digest: string
  verdict: Verdict
  passed: number
  failed: number
  incomplete: number
}

type Step = {
  block_id: string
  title: string
  output_var: string
  output_value?: unknown
  detail: string
}

export type Outcome = {
  verdict: Verdict
  reason?: string
  outputs?: Values
  steps?: Step[]
}

export type ReportRow = TrialCase & {
  base_case_id?: string
  redline_hit?: string
  candidate: Outcome
  baseline?: Outcome
  change?: 'fixed' | 'regressed' | 'unchanged' | 'incomplete'
}

export type Report = {
  id: string
  mode?: string
  source: TrialTarget['source']
  dataset_digest: string
  dataset_tier?: DatasetTier
  config_hash?: string
  redline_violations?: number
  started_at: string
  candidate: Summary
  baseline?: Summary
  fixed: number
  regressed: number
  dimensions?: DimensionSummary[]
  rows: ReportRow[]
}

export function trialJSON<T>(text: string): T {
  return JSON.parse(text, (_, value) => {
    if (Number.isInteger(value) && !Number.isSafeInteger(value)) {
      throw new Error('数字超出浏览器精度范围，已停止读取')
    }
    return value
  })
}

function fields(values: Values): Record<string, string> {
  return Object.fromEntries(Object.entries(values).map(([k, v]) => [k, String(v)]))
}

export function draftCase(item: TrialCase) {
  return { id: item.id, name: item.name, inputs: fields(item.inputs), expected: fields(item.expected) }
}

export function isBoolean(type: string) {
  return type === 'boolean' || type === 'bool'
}

function readFields(ports: Port[], values: Record<string, string>): Values {
  const out: Values = {}
  for (const { type, name } of ports) {
    const value = values[name]
    if (value === '' || value === undefined) continue
    if (isBoolean(type)) {
      if (value !== 'true' && value !== 'false') throw new Error(`${name} 需要布尔值`)
      out[name] = value === 'true'
    } else if (['int', 'int64', 'integer', 'long', 'money_fen', 'rate_bps'].includes(type)) {
      if (!/^-?\d+$/.test(value) || !Number.isSafeInteger(Number(value))) throw new Error(`${name} 需要精度范围内的整数`)
      out[name] = Number(value)
    } else if (['float', 'double', 'number', 'decimal'].includes(type)) {
      if (!value.trim() || !Number.isFinite(Number(value)) || Math.abs(Number(value)) > Number.MAX_SAFE_INTEGER) {
        throw new Error(`${name} 需要有效数字`)
      }
      out[name] = Number(value)
    } else {
      out[name] = value
    }
  }
  return out
}

export function readCase(item: ReturnType<typeof draftCase>, target: TrialTarget): TrialCase {
  try {
    return {
      id: item.id,
      name: item.name,
      inputs: readFields(target.inputs, item.inputs),
      expected: readFields(target.outputs, item.expected)
    }
  } catch (error) {
    throw new Error(`${item.id} · ${(error as Error).message}`)
  }
}
