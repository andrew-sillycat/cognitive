import type { RelationMapping } from '../api/ontologyDesign.api'

export const datasetID = /^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$/
const sourceColumn = /^[\p{L}\p{N}\p{M}_. ()（）%\-]{1,128}$/u

export function validateJoinMapping(mapping: RelationMapping, fields: string[] = []): string {
  const id = mapping.dataset
  const source = mapping.source_field
  const target = mapping.target_field
  if (!id?.trim()) return '请选择关联表或填写数据集 ID。'
  if (!datasetID.test(id)) return '数据集 ID 限 128 位字母、数字、下划线、点和短横线，不能以点或短横线开头。'
  if (!source?.trim() || !target?.trim()) return '请为起点和终点分别指定实体 ID 列。'
  if (source.trim() === target.trim()) return '起点和终点须使用不同的列。'
  for (const column of [source, target]) {
    if (!sourceColumn.test(column)) return '列名「' + column + '」含有不支持的字符或超过 128 个字符。'
    if (fields.length && !fields.includes(column)) return '数据集中没有列「' + column + '」，请重新选择。'
  }
  return ''
}

export interface JoinSampleRow {
  line: number
  values: Record<string, string>
}

interface JoinSample {
  columns: string[]
  rows: JoinSampleRow[]
  error: string
}

// One physical line per record so every reported issue has a stable line number.
// Never trim the entire input. A leading/trailing tab may represent an absent ID.
function splitLine(line: string, separator: string): string[] | null {
  if (!line.includes('"')) return line.split(separator)
  const fields: string[] = []
  let start = 0
  while (start <= line.length) {
    if (line[start] === '"') {
      const match = /^"((?:[^"]|"")*)"/.exec(line.slice(start))
      if (!match) return null
      fields.push(match[1]!.replaceAll('""', '"'))
      start += match[0].length
      if (start < line.length && line[start] !== separator) return null
    } else {
      const next = line.indexOf(separator, start)
      const value = line.slice(start, next === -1 ? line.length : next)
      if (value.includes('"')) return null
      fields.push(value)
      if (next === -1) break
      start = next
    }
    start++
  }
  return fields
}

export function parseJoinSample(text: string): JoinSample {
  const fail = (error: string): JoinSample => ({ columns: [], rows: [], error })
  if (text.length > 100_000) return fail('样本超过 10 万字符，请缩小范围。')
  if (!text.trim()) return fail('')
  const lines = text.replace(/^\uFEFF/, '').split(/\r\n?|\n/)
  const header = lines[0]!
  const separator = header.includes('\t') ? '\t' : ','
  const columns = splitLine(header, separator)?.map(key => key.trim())
  if (!columns || columns.length < 2 || columns.includes('') || new Set(columns).size !== columns.length) {
    return fail('首行至少需要两个列名，不能留空或重名。')
  }
  const rows: JoinSampleRow[] = []
  for (let i = 1; i < lines.length; i++) {
    const line = lines[i]!
    if (!line.length) continue
    if (rows.length >= 200) return fail('一次最多检查 200 行，请缩小范围。')
    const values = splitLine(line, separator)
    if (!values) return fail('第 ' + (i + 1) + ' 行引号格式有误，暂不支持跨行单元格。')
    if (values.length > columns.length) return fail('第 ' + (i + 1) + ' 行的列数超过表头。')
    rows.push({ line: i + 1, values: Object.fromEntries(values.map((v, j) => [columns[j], v])) })
  }
  return { columns, rows, error: rows.length ? '' : '请在表头下方粘贴数据行。' }
}

function addNeighbor(index: Map<string, Set<string>>, from: string, to: string) {
  const neighbors = index.get(from) ?? new Set<string>()
  neighbors.add(to)
  index.set(from, neighbors)
}

export function inspectJoinRows(rows: JoinSampleRow[], source: string, target: string, identityProps: string[]) {
  const fields = [...new Set(identityProps.map(key => key.trim()).filter(Boolean))]
  const firstLine = new Map<string, number>()
  const pairs = new Set<string>()
  const multi = new Set<string>()
  const forward = new Map<string, Set<string>>()
  const reverse = new Map<string, Set<string>>()
  let incomplete = 0
  let duplicates = 0
  const inspected = rows.map(({ line, values }) => {
    const read = (key: string) => values && Object.hasOwn(values, key) ? values[key] ?? '' : ''
    const from = read(source).trim()
    const to = read(target).trim()
    // Endpoints are trimmed in the pipeline. Identity strings keep their exact
    // values. Use tuples to avoid collisions when values contain delimiters.
    const identity = fields.map(read)
    const missing = fields.filter(key => key !== source && key !== target && !read(key).trim())
    if (!from || from === '<nil>') missing.push(source)
    if (!to || to === '<nil>') missing.push(target)
    const pair = JSON.stringify([from, to])
    const key = JSON.stringify([from, to, ...identity])
    const duplicateOf = firstLine.get(key)
    if (missing.length) {
      incomplete++
    } else if (duplicateOf !== undefined) {
      duplicates++
    } else {
      firstLine.set(key, line)
      if (pairs.has(pair)) multi.add(pair)
      pairs.add(pair)
      addNeighbor(forward, from, to)
      addNeighbor(reverse, to, from)
    }
    return { line, from, to, identity, missing, duplicateOf, pair }
  })
  return {
    rows: inspected.map(row => ({ ...row, multi: !row.missing.length && multi.has(row.pair) })),
    incomplete, duplicates, multiplePairs: multi.size, pairs: pairs.size, relations: firstLine.size,
    forward, reverse
  }
}
