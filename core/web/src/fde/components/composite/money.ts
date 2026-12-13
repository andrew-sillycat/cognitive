import { cognitiveFetch } from '../../api/cognitiveFetch'
import { parseExactJson, validFen } from './lossless'

export const property = 'registered_capital'
export const fields = ['currency', 'amount_fen', 'raw_text'] as const
export type Field = typeof fields[number]
export type Binding = { mode: 'parts' | 'whole'; source: Record<Field, string>; column: string }
export type Money = { currency: string; amount_fen: string; raw_text?: string }
export type Problem = { code: string; path: string; message: string }
export type Preview = { value: Money; issue?: never } | { value?: never; issue: Problem }
export const labels = { currency: '币种', amount_fen: '金额（分）', raw_text: '证面原文' }

export function initial(): Binding {
  return { mode: 'parts', source: { currency: 'ccy', amount_fen: 'amt', raw_text: 'raw' }, column: 'money_json' }
}
export function fieldMap(binding: Binding): Record<string, string> {
  if (binding.mode === 'whole') return { [binding.column]: property }
  return Object.fromEntries(fields.filter(k => binding.source[k]).map(k => [binding.source[k], property + '.' + k]))
}
export function configError(binding: Binding): string {
  if (binding.mode === 'whole') return binding.column ? '' : '请指定整列来源。'
  const cols = fields.map(k => binding.source[k]).filter(Boolean)
  if (!binding.source.currency || !binding.source.amount_fen) return '币种和金额都必须绑定来源列。'
  if (new Set(cols).size !== cols.length) return '同一来源列只能绑定一个字段，请重新选择。'
  return ''
}
const invalid = (message: string, field = '', code = 'STRUCT_INVALID'): Preview =>
  ({ issue: { message, code, path: field ? property + '.' + field : property } })
const record = (value: unknown): value is Record<string, unknown> => !!value && typeof value === 'object' && !Array.isArray(value)

function inspect(value: unknown, whole: boolean): Preview {
  if (!record(value)) return invalid('需要完整金额对象，不能使用空值。')
  const { currency, amount_fen: amount, raw_text: raw } = value
  const extra = Object.keys(value).find(k => !fields.some(f => f === k))
  if (extra !== undefined) return invalid('未知金额字段。', extra, 'STRUCT_UNKNOWN')
  if (currency == null || currency === '') return invalid('缺少币种，请补充来源。', 'currency', 'STRUCT_REQUIRED')
  if (amount == null || amount === '') return invalid('缺少金额，请补充来源。', 'amount_fen', 'STRUCT_REQUIRED')
  if (typeof currency !== 'string' || !/^[A-Z]{3}$/.test(currency)) return invalid('币种须为三个大写英文字母。', 'currency')
  if ((whole ? typeof amount !== 'bigint' : typeof amount !== 'string') || !validFen(String(amount))) {
    return invalid('分值须为有符号 64 位整数，整列 JSON 中不要加引号。', 'amount_fen')
  }
  if (raw !== undefined && typeof raw !== 'string') return invalid('原文须为文本。', 'raw_text')
  return { value: { currency, amount_fen: String(amount), ...(raw !== undefined && { raw_text: raw }) } }
}

export function locallyAssemble(binding: Binding, row: Record<string, string>): Preview {
  if (binding.mode === 'whole') {
    try { return inspect(parseExactJson(row[binding.column] || ''), true) }
    catch { return invalid('请检查 JSON 格式、重复字段和整数分值。') }
  }
  return inspect(Object.fromEntries(fields.filter(k => binding.source[k]).map(k => [k, row[binding.source[k]]])), false)
}

const root = '/api/cognitive/model/Organization/mappings'
async function request(suffix: string, signal: AbortSignal, body?: unknown) {
  const response = await cognitiveFetch(root + suffix, {
    signal, cache: 'no-store', method: body === undefined ? 'GET' : 'POST',
    ...(body !== undefined && { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
  })
  if (response.status === 409) throw new Error('HTTP 409 · 模型版本已变，请刷新模型后重新预览。')
  if (!response.ok) throw new Error('HTTP ' + response.status + ' · 接口不可用或配置不匹配，已保留输入。')
  const data: unknown = await response.json()
  if (!record(data)) throw new Error('响应格式不正确，请检查服务。')
  return data
}

export async function previewParts(binding: Binding, row: Record<string, string>, signal: AbortSignal): Promise<Preview> {
  const field_map = fieldMap(binding)
  const data = await request('/preview', signal, {
    domain: 'reference', version: '1.0.0', property, field_map,
    row: Object.fromEntries(Object.keys(field_map).map(col => [col, row[col]]))
  })
  if (data.property !== property || !Array.isArray(data.errors)) throw new Error('预览结果不匹配。')
  if (data.errors.length) {
    const first = data.errors[0]
    if (!record(first) || typeof first.path !== 'string' || typeof first.message !== 'string' || typeof first.code !== 'string') {
      throw new Error('无法识别预览错误。')
    }
    return { issue: { message: first.message, code: first.code, path: first.path } }
  }
  return inspect(data.value, false)
}

function decode(fieldsMap: unknown): Binding {
  if (!record(fieldsMap)) throw new Error('映射未返回。')
  const b = initial()
  b.source = { currency: '', amount_fen: '', raw_text: '' }
  for (const [column, target] of Object.entries(fieldsMap)) {
    if (target === property && Object.keys(fieldsMap).length === 1 && ['money_json', 'capital_json'].includes(column)) {
      return { ...initial(), mode: 'whole', column }
    }
    const field = fields.find(key => target === property + '.' + key)
    if (!field || b.source[field] || !columns.includes(column)) throw new Error('回读的映射存在不支持或重复的字段。')
    b.source[field] = column
  }
  if (configError(b)) throw new Error('回读结果缺少必填绑定。')
  return b
}
export const columns = ['ccy', 'amt', 'raw', 'fen']

// Each review session has its own synthetic key. Never overwrite registry/report.
// The sample row, previous value and draft proposal are never included.
export async function readBinding(key: string, signal: AbortSignal) {
  const result = await request('', signal)
  if (result.entity_type !== 'Organization' || !Array.isArray(result.mappings)) throw new Error('未找到临时映射。')
  const saved = result.mappings.find(m => record(m) && m.key === key)
  if (!saved) throw new Error('未找到本次评审的临时映射。')
  return decode(saved.field_map)
}
export async function saveBinding(binding: Binding, key: string, signal: AbortSignal) {
  if (!import.meta.env.DEV || import.meta.env.VITE_STRUCT_REVIEW_SANDBOX !== '1'
    || location.hostname !== '127.0.0.1' || !/^ux_review_[a-f0-9]{32}$/.test(key) || configError(binding)) {
    throw new Error('当前环境禁止保存测试映射。')
  }
  const config = { key, binds_entity: 'Organization', field_map: fieldMap(binding) }
  const check = await request('/validate', signal, config)
  if (check.ok !== true) throw new Error('服务端拒绝该映射，未保存。')
  const saved = await request('', signal, config)
  if (saved.applied !== true || !record(saved.validation) || saved.validation.ok !== true) {
    throw new Error('服务端未确认保存，请核对映射。')
  }
  const restored = await readBinding(key, signal)
  if (JSON.stringify(fieldMap(restored)) !== JSON.stringify(config.field_map)) {
    throw new Error('回读与本次映射不一致，请重新核对。')
  }
  return restored
}
