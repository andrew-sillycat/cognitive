import { parseExactJson, stringifyExact, validFen } from './lossless'

export const columns = ['asset', 'lease_id', 'name', 'start', 'ccy', 'amount'] as const
export type Column = typeof columns[number]
export type SourceRow = Record<Column, string> & { line: number }
type Lease = {
  lessee: string
  term: { valid_from: string; valid_to?: string }
  rent?: { currency: string; amount_fen: bigint; raw_text?: string }
}
type Item = { line: number; rank: string; lease: Lease }
type Group = { id: string; items: Item[] }
type Issue = { path: string; message: string; line?: number; column?: Column }
type Preview = { groups: Group[]; issue?: Issue }

export function sampleRows(): SourceRow[] {
  const row = (line: number, asset: string, lease_id: string, name: string): SourceRow =>
    ({ line, asset, lease_id, name, start: '2026-01-01', ccy: 'CNY', amount: '9007199254740993' })
  return [row(2, 'A', '02', '乙'), row(3, 'B', '01', '丙'), row(4, 'A', '01', '甲')]
}

function validDate(date: unknown): date is string {
  if (typeof date !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(date)) return false
  const parsed = new Date(date + 'T00:00:00Z')
  return !isNaN(parsed.getTime()) && parsed.toISOString().slice(0, 10) === date
}

const record = (value: unknown): value is Record<string, unknown> =>
  !!value && typeof value === 'object' && !Array.isArray(value)

function checkLease(value: unknown, path: string): Issue | undefined {
  const issue = (field: string, message: string, column?: Column) => ({ path: path + field, message, column })
  if (!record(value)) return issue('', '请提供完整的租约对象。')
  if (typeof value.lessee !== 'string' || !value.lessee.trim()) return issue('.lessee', '请填写承租人。', 'name')
  const { term, rent } = value
  if (!record(term) || !validDate(term.valid_from)) return issue('.term.valid_from', '请填写有效的起始日期，格式为 YYYY-MM-DD。', 'start')
  if (term.valid_to !== undefined) {
    if (!validDate(term.valid_to)) return issue('.term.valid_to', '截止日期无效，长期租约请省略该字段。')
    if (term.valid_to < term.valid_from) return issue('.term.valid_to', 'STRUCT_RANGE 截止日期不能早于起始日期。')
  }
  if (rent !== undefined) {
    if (!record(rent)) return issue('.rent', '请提供完整租金或省略租金。')
    if (typeof rent.currency !== 'string' || !/^[A-Z]{3}$/.test(rent.currency)) return issue('.rent.currency', '币种须为三个大写英文字母。', 'ccy')
    if (typeof rent.amount_fen !== 'bigint' || !validFen(String(rent.amount_fen))) return issue('.rent.amount_fen', '租金须为 64 位整数分值。', 'amount')
    if (rent.raw_text !== undefined && typeof rent.raw_text !== 'string') return issue('.rent.raw_text', '租金原文须为文本。')
  }
  const unknown = (obj: Record<string, unknown>, keys: string[]) => Object.keys(obj).find(k => !keys.includes(k))
  const extra = unknown(value, ['lessee', 'term', 'rent'])
  if (extra !== undefined) return issue('.' + extra, '未声明的租约字段。')
  const extraTerm = unknown(term, ['valid_from', 'valid_to'])
  if (extraTerm !== undefined) return issue('.term.' + extraTerm, '未声明的租期字段。')
  const extraRent = rent && unknown(rent, ['currency', 'amount_fen', 'raw_text'])
  if (extraRent !== undefined) return issue('.rent.' + extraRent, '未声明的租金字段。')
}

// This read-only sample models an entire cell containing an array, never a path patch.
export function previewArray(text: string): Preview {
  let array: unknown
  try {
    array = parseExactJson(text)
  } catch (error) {
    const message = error instanceof Error && !(error instanceof SyntaxError) ? error.message : '请检查 JSON 数组格式。'
    return { groups: [], issue: { path: 'leases', message } }
  }
  if (!Array.isArray(array)) return { groups: [], issue: { path: 'leases', message: '请提供租约数组，不能传 null 或单个对象。' } }
  const items: Item[] = []
  for (const [i, lease] of array.entries()) {
    const issue = checkLease(lease, 'leases[' + i + ']')
    if (issue) return { groups: [], issue }
    items.push({ line: 2, rank: String(i + 1), lease })
  }
  return { groups: [{ id: 'A', items }] }
}

const ascending = (a: string, b: string) => a < b ? -1 : a > b ? 1 : 0
export function previewRows(rows: SourceRow[], identity: Column | '', order: Column | ''): Preview {
  if (!identity) return { groups: [], issue: { path: 'asset_id', message: '请选择资产身份列。' } }
  if (!order) return { groups: [], issue: { path: 'array_order_by', message: '请选择非空且组内唯一的文本排序列。' } }
  const groups = new Map<string, Group>()
  const rawIds = new Map<string, string>()
  for (const row of rows) {
    const { line, name, start, amount, ccy } = row
    const id = row[identity].trim()
    const rank = row[order]
    const fail = (column: Column, path: string, message: string): Preview => ({ groups: [], issue: { column, line, path, message } })
    if (!id) return fail(identity, 'asset_id', '缺少资产身份，无法分组。')
    if (!rank.trim()) return fail(order, order, '排序值不能为空。')
    if (rawIds.has(id) && rawIds.get(id) !== row[identity]) return fail(identity, 'asset_id', '同一资产的身份原文不一致，请核对前后空格。')
    rawIds.set(id, row[identity])
    const group = groups.get(id) ?? { id, items: [] }
    const prior = group.items.find(item => item.rank === rank)
    if (prior) return fail(order, order, '资产 ' + id + ' 的排序值与第 ' + prior.line + ' 行重复。')
    if (!validFen(amount)) return fail('amount', 'leases.rent.amount_fen', '租金须为 64 位整数分值。')
    const lease = { lessee: name, term: { valid_from: start }, rent: { currency: ccy, amount_fen: BigInt(amount) } }
    const issue = checkLease(lease, 'leases')
    if (issue) return { groups: [], issue: { ...issue, line } }
    group.items.push({ line, rank, lease })
    groups.set(id, group)
  }
  for (const group of groups.values()) group.items.sort((a, b) => ascending(a.rank, b.rank))
  return { groups: Array.from(groups.values()).sort((a, b) => ascending(a.id, b.id)) }
}

export function leaseArrayText(group: Group) {
  return stringifyExact(group.items.map(item => item.lease))
}
