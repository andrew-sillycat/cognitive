import type { DesignRelation, RelationMapping } from '../api/ontologyDesign.api'

export const cardinalities: Record<string, string> = {
  '1:1': '一对一', '1:N': '一对多', 'N:1': '多对一', 'M:N': '多对多'
}
const aliases = new Map(Object.entries({
  one_to_one: '1:1', one_to_many: '1:N', many_to_one: 'N:1', many_to_many: 'M:N', 'N:M': 'M:N', '1:M': '1:N', 'M:1': 'N:1'
}))

export function cardinalityCode(value: string) {
  return aliases.get(value) ?? value
}
export function cardinalityFilterKey(value: string) {
  const code = cardinalityCode(value)
  return Object.keys(cardinalities).includes(code) ? code : 'unset'
}
export function cardinalityLabel(value: string) {
  const code = cardinalityCode(value)
  return Object.keys(cardinalities).includes(code) ? code + ' ' + cardinalities[code] : code || '未填写'
}
export function cardinalityDescription(value: string, source: string, target: string) {
  const code = cardinalityCode(value)
  if (!Object.keys(cardinalities).includes(code)) return ''
  if (source === target) {
    source = '起点对象'
    target = '终点对象'
  }
  return '每个' + source + (code.endsWith(':1') ? '最多关联一个' : '可关联多个') + target +
    '，每个' + target + (code.startsWith('1:') ? '最多关联一个' : '可关联多个') + source + '。'
}

export function directionLabel(direction?: string) {
  if (direction === 'directed') return '有向'
  if (direction === 'undirected') return '无向'
  if (direction === 'bidirectional') return '双向'
  return direction || '未填写方向'
}

export function directionSymbol(direction?: string) {
  if (direction === 'directed') return '→'
  if (direction === 'undirected') return '—'
  if (direction === 'bidirectional') return '↔'
  return '·'
}

export const methods: Record<RelationMapping['mode'], string> = {
  direct: '直接关系', foreign_key: '外键', join_table: '关联表', backing_object: '中间对象'
}
export function relationMethod(r: DesignRelation) {
  if (r.mapping) return r.mapping.mode
  if (r.link_kind === 'derived_clue' || r.derivation || r.discovery === 'rule' || r.discovery === 'rule_based') return 'derived'
  if (r.discovery === 'explicit' || r.discovery === 'explicit_human_only') return 'direct'
  return 'unknown'
}
export const sources = { ...methods, derived: '规则派生', unknown: '未指定' }
export const methodHelp = {
  direct: '由系统或人工直接提供两端对象的关联记录。',
  foreign_key: '将一端的主键与另一端的字段按值匹配。',
  join_table: '用同一行中的两列对象 ID 关联起点和终点。',
  backing_object: '通过同一中间对象的两条 N:1 关系连接两端。',
  derived: '由本体中已有的规则推导出两端的关系。',
  unknown: '当前模型没有说明两端如何关联。'
}
export function relationStatus(r: DesignRelation) {
  if (cardinalityFilterKey(r.cardinality) === 'unset') return '待补数量关系'
  const complete = [r.key, r.label, r.forward_label, r.reverse_label].every(value => value?.trim()) &&
    ['directed', 'undirected', 'bidirectional'].includes(r.direction ?? '') &&
    (['source', 'target'] as const).every(side => {
      const keys = endpointKeys(r, side)
      return keys.length > 0 && keys.every(key => key.trim()) && new Set(keys).size === keys.length
    })
  if (!complete) return '待补定义'
  return relationMethod(r) === 'unknown' ? '待定来源' : '已定义'
}
export function endpointKeys(r: DesignRelation, side: 'source' | 'target') {
  const types = side === 'source' ? r.source_types : r.target_types
  return types?.length ? types : (r[side] || '').split(' / ').filter(Boolean)
}
export function directedName(r: DesignRelation, reverse: boolean) {
  return (reverse ? r.reverse_label : r.forward_label) || (reverse ? '未填写反向名称' : '未填写正向名称')
}

// Follow the declared endpoints only. A matching type is a possible next hop,
// never evidence that two instances actually share a relationship.
export function nextHops(r: DesignRelation, reverse: boolean, relations: DesignRelation[]) {
  const via = new Set(endpointKeys(r, reverse ? 'source' : 'target'))
  return relations.flatMap(next => [false, true].flatMap(back => {
    if (next === r && back !== reverse) return []
    const common = endpointKeys(next, back ? 'target' : 'source').filter(k => via.has(k))
    if (!common.length) return []
    return [{ via: common, link: next, reverse: back, to: endpointKeys(next, back ? 'source' : 'target') }]
  }))
}
