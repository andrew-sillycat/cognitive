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
export function cardinalityLabel(value: string) {
  const code = cardinalityCode(value)
  return Object.keys(cardinalities).includes(code) ? cardinalities[code] + ' ' + code : code || '未声明'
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
export function relationStatus(r: DesignRelation) {
  return !r.cardinality ? '待补基数' : relationMethod(r) === 'unknown' ? '待定来源' : '已定义'
}
export function endpointKeys(r: DesignRelation, side: 'source' | 'target') {
  const types = side === 'source' ? r.source_types : r.target_types
  return types?.length ? types : r[side].split(' / ').filter(Boolean)
}
export function directedName(r: DesignRelation, reverse: boolean) {
  return (reverse ? r.reverse_label : r.forward_label) || r.label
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
