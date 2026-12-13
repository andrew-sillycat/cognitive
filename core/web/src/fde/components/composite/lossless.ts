// Review fixtures carry signed integer tokens. Do not round-trip them through JS Number.
export function validFen(s: string): boolean {
  if (s.length > 20 || !/^-?(?:0|[1-9]\d*)$/.test(s)) return false
  const n = BigInt(s)
  return n >= -9223372036854775808n && n <= 9223372036854775807n
}

// Parse the subset used by the composite examples. JSON.parse is only used for
// string escapes, as a reviver would see already-rounded numbers in older engines.
export function parseExactJson(text: string): unknown {
  if (text.length > 1048576) throw new Error('样本超过 1 MiB。')
  const token = /[ \t\r\n]*("(?:\\.|[^"\\])*"|-?(?:0|[1-9]\d*)|true|false|null|[{}\[\],:])/y
  let offset = 0
  const fail = (): never => { throw new Error('请检查 JSON 格式，分值只接受整数。位置 ' + (offset + 1)) }
  function read() {
    token.lastIndex = offset
    const next = token.exec(text)?.[1]
    if (!next) return fail()
    offset = token.lastIndex
    return next
  }
  function parse(t: string, depth: number): unknown {
    if (depth > 32) throw new Error('样本嵌套层数过多。')
    if (t === '[') {
      const items: unknown[] = []
      let first = read()
      if (first === ']') return items
      while (true) {
        items.push(parse(first, depth + 1))
        const end = read()
        if (end === ']') return items
        if (end !== ',') fail()
        first = read()
      }
    }
    if (t === '{') {
      const fields: Record<string, unknown> = Object.create(null)
      let name = read()
      if (name === '}') return fields
      while (true) {
        if (name[0] !== '"' || read() !== ':') fail()
        const key: string = JSON.parse(name)
        if (Object.hasOwn(fields, key)) throw new Error('字段重复：' + key)
        fields[key] = parse(read(), depth + 1)
        const end = read()
        if (end === '}') return fields
        if (end !== ',') fail()
        name = read()
      }
    }
    if (t[0] === '"' || t === 'true' || t === 'false' || t === 'null') return JSON.parse(t)
    if (!validFen(t)) fail()
    return BigInt(t)
  }
  const value = parse(read(), 0)
  if (!/^[ \t\r\n]*$/.test(text.slice(offset))) fail()
  return value
}

export function stringifyExact(value: unknown): string {
  if (typeof value === 'bigint') return value.toString()
  if (typeof value === 'number' && !Number.isSafeInteger(value)) throw new Error('需要无损整数。')
  if (Array.isArray(value)) return '[' + value.map(stringifyExact).join(',') + ']'
  if (value && typeof value === 'object') {
    return '{' + Object.entries(value).filter(([, v]) => v !== undefined)
      .map(([key, v]) => JSON.stringify(key) + ':' + stringifyExact(v)).join(',') + '}'
  }
  return JSON.stringify(value)
}
