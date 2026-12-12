import type { Adjudication, DesignRelation, RelationMapping } from '../api/ontologyDesign.api'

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

// Keep names editable. Non-Latin display names fall back to the stable relation key.
export function suggestLinkAPI(display: string, key: string, reverse: boolean) {
  const label = display.normalize('NFKC').trim()
  const useLabel = /^[A-Za-z][A-Za-z0-9_ -]*$/.test(label)
  const words = (useLabel ? label : key).split(/[ _-]+/).filter(Boolean)
  if (!words.length || !/^[A-Za-z]/.test(words[0]!)) return ''
  const base = words.map((word, i) => (i ? word[0]!.toUpperCase() : word[0]!.toLowerCase()) + word.slice(1)).join('')
  const suffix = !useLabel && reverse ? 'Reverse' : ''
  return base.slice(0, 100 - suffix.length) + suffix
}

export const methods = { foreign_key: '对象外键', join_table: '关联表', backing_object: '中间对象' } as const
export type LinkMethod = keyof typeof methods
export function linkMethod(r: DesignRelation): LinkMethod | '' {
  const mode = r.mapping?.mode
  return mode && Object.hasOwn(methods, mode) ? mode as LinkMethod : ''
}
export function methodLabel(r: DesignRelation) {
  const mode = linkMethod(r)
  return mode ? methods[mode] : '—'
}
export const sources = {
  unconfigured: '待绑定来源', foreign_key: '外键映射', join_table: '关联数据集', manual: '人工录入',
  api: 'API 写入', derived: '规则推导', backing_object: '通过中间对象', direct: '旧版记录（来源未细分）'
}
export const sourceHelp: Record<keyof typeof sources, string> = {
  unconfigured: '需要指定关联记录的来源。仅有确认机制无法产生记录。',
  manual: '由录入人逐条指定起点和终点，并填写关系属性。',
  api: '由业务系统提交两端对象的标识和关系属性。',
  foreign_key: '一端提供主键，另一端提供与其匹配的单值字段。',
  join_table: '每行记录一对对象标识。一个对象可以在多行中出现。',
  backing_object: '由中间对象分别指向起点和终点，沿两条关系查询。',
  derived: '由模型中已有的规则推导，规则需在完整模型包中维护。',
  direct: '旧版模型声明了独立的关系记录，但没有区分录入渠道。'
}
export const confirmations = {
  unconfigured: '未指定', auto_if_anchored: '满足条件自动生效', human_confirm: '人工复核', human_only: '仅人工认定'
}
export const confirmationHelp: Record<Adjudication, string> = {
  unconfigured: '没有单独指定确认机制，不能据此认定为自动生效。',
  auto_if_anchored: '要求证据锚点齐全、原文回读一致且无冲突。',
  human_confirm: '允许系统提出候选关系，需由人工复核确认。',
  human_only: '必须由人作出认定，系统不能代替认定。'
}
// Discovery describes how an assertion is made. It does not identify an input channel.
export function relationSource(r: DesignRelation): keyof typeof sources {
  if (r.mapping && Object.hasOwn(sources, r.mapping.mode)) return r.mapping.mode
  if (r.link_kind === 'derived_clue' || r.derivation || r.discovery === 'rule' || r.discovery === 'rule_based') return 'derived'
  return 'unconfigured'
}
export function confirmationMode(r: DesignRelation): Adjudication {
  if (r.discovery === 'explicit_human_only') return 'human_only'
  const mode = r.adjudication_mode
  return mode && Object.hasOwn(confirmations, mode) ? mode : 'unconfigured'
}
export function supportsCardinality(mode: RelationMapping['mode'], code: string) {
  if (mode === 'join_table' || mode === 'backing_object') return code === 'M:N'
  return mode !== 'foreign_key' || ['1:1','1:N','N:1'].includes(code)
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
  return r.changed ? '草稿' : '生效版本'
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
