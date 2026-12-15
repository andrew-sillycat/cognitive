import type {
  BusinessMapEntityContract,
  InstanceGraphNode,
} from '../types'

export interface FormattedPropertyItem {
  rawKey: string
  label: string
  displayValue: string
  rawValue: string
  source?: string
  confidence?: number
  isNumeric: boolean
  numericFen?: number
  historicalHint?: string
}

export interface MergedNeighborItem {
  key: string
  node: InstanceGraphNode
  entityTypeKey: string
  entityTypeLabel: string
  relations: string[]
  directions: Array<'outgoing' | 'incoming' | 'bidirectional'>
  isSelfLoop?: boolean
  relationCategories: Array<'governance' | 'finance' | 'general'>
  primaryMetric?: string
}

export interface NeighborTypeGroup {
  entityTypeKey: string
  entityTypeLabel: string
  count: number
  edgeCount: number
  items: MergedNeighborItem[]
}

export interface PropertyFacetOption {
  value: string
  count: number
}

export interface PropertyFacetGroup {
  propLabel: string
  options: PropertyFacetOption[]
}

export interface EgoGraphPositionedNode {
  key: string
  node: InstanceGraphNode
  entityTypeKey: string
  entityTypeLabel: string
  x: number
  y: number
  labelX: number
  labelY: number
  edgeSummary: string
  categories: Array<'governance' | 'finance' | 'general'>
  isRiskEdge: boolean
  primaryMetric?: string
}

export interface SpotlightCardModel {
  id: string
  title: string
  value: string
  unit?: string
  badge?: string
  badgeTone?: 'neutral' | 'good' | 'warn' | 'blue'
  subtext: string
  kind: 'metric' | 'coverage' | 'segments' | 'signal'
  ratioPct?: number
  segments?: Array<{ label: string; count: number; color: string; pct: number }>
  signalTone?: 'good' | 'warn'
}

export interface EvidenceCardItem {
  id: string
  docTitle: string
  docKind: 'pdf' | 'doc' | 'graph' | 'registry'
  fieldLabel: string
  fieldValue: string
  locator?: string
  confidencePct?: number
}

const KEY_LABELS: Record<string, string> = {
  is_lgfv: '是否政信园区平台',
  legal_name: '企业工商登记全称',
  net_assets_fen: '最近一期净资产',
  track: '所属行业赛道',
  ownership_nature: '所有制性质',
  credit_code: '统一社会信用代码',
  org_id: '机构编号',
  person_id: '人员编号',
  masked_name: '姓名',
  credit_overdue_cnt: '征信逾期次数',
  net_worth_fen: '可核验净值',
  facility_id: '融资项编号',
  scope: '申报范围',
  exposure_amount_fen: '风险敞口',
  nominal_amount_fen: '名义本金',
  margin_ratio_bps: '保证金比例',
  asset_id: '押品编号',
  asset_cert_no: '权证编号',
  collateral_kind: '押品类别',
  appraised_value_fen: '评估净值',
  discount_cap_bps: '折算率上限',
  lien_rank: '抵押顺位',
  contract_id: '合同编号',
  contract_kind: '合同类别',
  amount_fen: '合同金额',
  settlement_mode: '结算方式',
  'lease_info.is_leased': '是否带租约',
  'lease_info.lessee_name': '承租方',
  'lease_info.lease_end_date': '租期截止日',
  'lease_info.has_waiver_letter': '已取破租承诺函',
}

const ENUM_VALUE_LABELS: Record<string, string> = {
  manufacturing: '高端制造实体',
  gov_platform: '政信园区平台',
  trading: '供应链商贸',
  private: '民营企业',
  state_owned: '国有控股',
  apply_this_case: '本笔申报授信',
  existing_stock: '存量授信',
  industrial_plant: '工业厂房不动产',
  commercial_realty: '商业商铺不动产',
  procurement: '采购购销合同',
  guarantee: '担保从合同',
  joint_liability: '连带责任保证',
  equity_and_voting: '股权与表决权控制',
}

const DOMAIN_GROUP_LABELS: Record<string, string> = {
  njcb_corporate_credit_dd: '授信尽调核心实体',
  'economic-analysis': '经济运行',
  'knowledge-engineering': '知识工程',
  'task-collaboration': '任务协同',
}

const ENTITY_BUCKET_BY_KEY: Record<string, string> = {
  Organization: '主体与治理',
  NaturalPerson: '主体与治理',
  Person: '主体与治理',
  CreditFacility: '授信与合同',
  FinancingItem: '授信与合同',
  BusinessContract: '授信与合同',
  CollateralAsset: '增信与押品',
}

const ENTITY_COLORS: Record<string, string> = {
  Organization: '#2156c2',
  NaturalPerson: '#be185d',
  Person: '#be185d',
  CreditFacility: '#6d28d9',
  FinancingItem: '#6d28d9',
  CollateralAsset: '#147154',
  BusinessContract: '#945406',
  IndicatorObservation: '#2156c2',
  IndicatorDefinition: '#0f766e',
  Industry: '#147154',
  BusinessReport: '#6d28d9',
  CauseClaim: '#945406',
  Task: '#be185d',
}

export function entityColor(typeKey = ''): string {
  if (ENTITY_COLORS[typeKey]) return ENTITY_COLORS[typeKey]!
  const palette = ['#2156c2', '#147154', '#6d28d9', '#945406', '#be185d']
  const hash = Array.from(typeKey).reduce((acc, ch) => acc + ch.charCodeAt(0), 0)
  return palette[Math.abs(hash) % palette.length]!
}

export function compositeNodeKey(entityTypeKey?: string, instanceId?: string): string {
  return JSON.stringify([String(entityTypeKey || ''), String(instanceId || '')])
}

export function nodeKey(node: Pick<InstanceGraphNode, 'entity_type_key' | 'instance_id'>): string {
  return compositeNodeKey(node.entity_type_key, node.instance_id)
}

export function resolveTypeGroupLabel(type: BusinessMapEntityContract): string {
  if (ENTITY_BUCKET_BY_KEY[type.name]) return ENTITY_BUCKET_BY_KEY[type.name]!
  const raw = (type.domain_label || type.domain || '').trim()
  if (!raw) return '其他业务对象'
  return DOMAIN_GROUP_LABELS[raw] || raw
}

export function normalizePropertyLabel(rawKey: string): string {
  const trimmed = String(rawKey || '').trim()
  if (!trimmed) return '未命名字段'
  if (KEY_LABELS[trimmed]) return KEY_LABELS[trimmed]!
  return trimmed
    .replace(/\s*[(\uff08](?:分|bps|BPS|万分比)[)\uff09]\s*$/u, '')
    .replace(/_fen$/i, '')
    .replace(/_bps$/i, '')
    .trim() || trimmed
}

function isMoneyFenKey(rawKey: string): boolean {
  const k = rawKey.trim()
  return (
    /_fen$/i.test(k) ||
    /[(\uff08]分[)\uff09]$/u.test(k) ||
    /(?:净资产|净值|敞口|本金|金额|评估值|出资)[(\uff08]分[)\uff09]/u.test(k)
  )
}

function isRateBpsKey(rawKey: string): boolean {
  const k = rawKey.trim()
  return /_bps$/i.test(k) || /[(\uff08]bps[)\uff09]$/iu.test(k) || k.includes('万分比')
}

export function formatMoneyFen(fenValue: number): string {
  if (!Number.isFinite(fenValue)) return String(fenValue)
  const yuan = fenValue / 100
  if (yuan === 0) return '0.00 元'
  const absYuan = Math.abs(yuan)
  if (absYuan >= 10000) {
    const wan = yuan / 10000
    return `${wan.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} 万元`
  }
  return `${yuan.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} 元`
}

function parseFiniteNumber(raw: unknown): number | null {
  if (typeof raw === 'number') return Number.isFinite(raw) ? raw : null
  if (typeof raw !== 'string') return null
  const cleaned = raw.trim().replace(/,/g, '')
  if (!cleaned) return null
  if (!/^[+-]?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?$/i.test(cleaned)) return null
  const num = Number(cleaned)
  return Number.isFinite(num) ? num : null
}

function tryParseObject(raw: unknown): Record<string, unknown> | null {
  if (raw && typeof raw === 'object' && !Array.isArray(raw)) {
    return raw as Record<string, unknown>
  }
  if (typeof raw === 'string') {
    const s = raw.trim()
    if (s.startsWith('{') && s.endsWith('}')) {
      try {
        const parsed = JSON.parse(s)
        if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
          return parsed as Record<string, unknown>
        }
      } catch {
        return null
      }
    }
  }
  return null
}

export function formatSingleScalar(
  rawKey: string,
  rawValue: unknown,
): { displayValue: string; isNumeric: boolean; numericFen?: number } {
  if (rawValue == null || rawValue === '') {
    return { displayValue: '—', isNumeric: false }
  }
  if (typeof rawValue === 'boolean') {
    return { displayValue: rawValue ? '是' : '否', isNumeric: false }
  }
  const str = String(rawValue).trim()
  if (!str) return { displayValue: '—', isNumeric: false }
  const lower = str.toLowerCase()
  if (lower === 'true' || lower === 'false') {
    return { displayValue: lower === 'true' ? '是' : '否', isNumeric: false }
  }

  if (isMoneyFenKey(rawKey)) {
    const num = parseFiniteNumber(rawValue)
    if (num !== null) {
      return {
        displayValue: formatMoneyFen(num),
        isNumeric: true,
        numericFen: num,
      }
    }
  }

  if (isRateBpsKey(rawKey)) {
    const num = parseFiniteNumber(rawValue)
    if (num !== null) {
      return {
        displayValue: `${(num / 100).toFixed(2)}%`,
        isNumeric: true,
      }
    }
  }

  if ((rawKey === 'lien_rank' || rawKey.includes('顺位')) && /^[1-9]\d*$/.test(str)) {
    return { displayValue: `第 ${str} 顺位`, isNumeric: false }
  }

  if (ENUM_VALUE_LABELS[str]) {
    return { displayValue: ENUM_VALUE_LABELS[str]!, isNumeric: false }
  }

  const plainNum = parseFiniteNumber(rawValue)
  if (plainNum !== null && !/^0\d+/.test(str) && str.length < 15) {
    return { displayValue: str, isNumeric: true }
  }

  return { displayValue: str, isNumeric: false }
}

function flattenCompositeEntries(
  obj: Record<string, unknown>,
  prefix: string,
  depth = 0,
  visited: WeakSet<object> = new WeakSet(),
): Array<[string, unknown]> {
  if (visited.has(obj)) return [[prefix, '[循环引用]']]
  visited.add(obj)
  if (depth >= 3) return [[prefix, '…（更多层级已折叠）']]
  const result: Array<[string, unknown]> = []
  for (const [k, v] of Object.entries(obj)) {
    const joined = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      if (visited.has(v as object)) {
        result.push([joined, '[循环引用]'])
      } else {
        result.push(...flattenCompositeEntries(v as Record<string, unknown>, joined, depth + 1, visited))
      }
    } else if (Array.isArray(v)) {
      result.push([joined, v.map((item) => (item && typeof item === 'object' ? '[复合项]' : String(item ?? ''))).join('、')])
    } else {
      result.push([joined, v])
    }
  }
  return result
}

const HIDDEN_PROPERTY_KEYS = new Set(['provenance', 'evidence', 'oag_snapshot', '__typename'])

export function formatBusinessProperty(
  rawKey: string,
  rawValue: unknown,
  instanceLabel?: string,
  instanceId?: string,
): FormattedPropertyItem[] {
  const key = String(rawKey || '').trim()
  if (!key || HIDDEN_PROPERTY_KEYS.has(key.toLowerCase())) return []

  const nested = tryParseObject(rawValue)
  if (nested) {
    const flattened = flattenCompositeEntries(nested, key)
    return flattened.map(([joinedKey, subVal]) => {
      const leafKey = joinedKey.split('.').pop() || joinedKey
      const label = normalizePropertyLabel(KEY_LABELS[joinedKey] ? joinedKey : leafKey)
      const formatted = formatSingleScalar(joinedKey, subVal)
      return {
        rawKey: joinedKey,
        label,
        displayValue: formatted.displayValue,
        rawValue: typeof subVal === 'string' ? subVal : String(subVal ?? ''),
        isNumeric: formatted.isNumeric,
        numericFen: formatted.numericFen,
      }
    })
  }

  const valStr = rawValue == null ? '' : String(rawValue).trim()
  if (key.toLowerCase() === 'name' && instanceLabel != null && valStr === instanceLabel.trim()) {
    return []
  }
  if (
    instanceId != null &&
    valStr !== '' &&
    valStr === instanceId.trim() &&
    (key.endsWith('_id') || key === 'id' || key.includes('实例标识'))
  ) {
    return []
  }

  const label = normalizePropertyLabel(key)
  const formatted = formatSingleScalar(key, rawValue)
  return [
    {
      rawKey: key,
      label,
      displayValue: formatted.displayValue,
      rawValue: valStr,
      isNumeric: formatted.isNumeric,
      numericFen: formatted.numericFen,
    },
  ]
}

export function formatNodeProperties(node?: InstanceGraphNode | null): FormattedPropertyItem[] {
  if (!node?.properties?.length) return []
  const items: FormattedPropertyItem[] = []
  const seenLabels = new Set<string>()

  for (const prop of node.properties) {
    const expanded = formatBusinessProperty(prop.key, prop.value, node.label, node.instance_id)
    for (const entry of expanded) {
      if (seenLabels.has(entry.label)) continue
      seenLabels.add(entry.label)
      items.push({
        ...entry,
        source: prop.source,
        confidence: prop.confidence,
      })
    }
  }
  return items
}

export interface TypedColumnSpec {
  id: string
  label: string
  isNumeric: boolean
}

export function deriveTypedColumns(
  typeDef: BusinessMapEntityContract | undefined,
  instances: InstanceGraphNode[],
  maxCols = 3,
): TypedColumnSpec[] {
  const candidates: string[] = []
  const configured = [
    ...(typeDef?.display_config?.display_columns || []),
    ...(typeDef?.display_config?.primary_facts || []),
    ...(typeDef?.display_config?.summary_fields || []),
  ]
  for (const raw of configured) {
    if (raw.toLowerCase() === 'name') continue
    const label = normalizePropertyLabel(raw)
    if (!candidates.includes(label)) candidates.push(label)
  }

  const numericByLabel = new Map<string, boolean>()
  const freqByLabel = new Map<string, number>()

  for (const inst of instances) {
    for (const item of formatNodeProperties(inst)) {
      freqByLabel.set(item.label, (freqByLabel.get(item.label) || 0) + 1)
      if (item.isNumeric) numericByLabel.set(item.label, true)
    }
  }

  const rankedLabels = Array.from(freqByLabel.entries())
    .sort((a, b) => b[1] - a[1])
    .map(([label]) => label)

  for (const label of rankedLabels) {
    if (!candidates.includes(label)) candidates.push(label)
  }

  return candidates
    .filter((label) => freqByLabel.has(label) || configured.some((c) => normalizePropertyLabel(c) === label))
    .slice(0, maxCols)
    .map((label) => ({
      id: label,
      label,
      isNumeric: Boolean(numericByLabel.get(label)),
    }))
}

export function getFormattedCellValue(node: InstanceGraphNode, colLabel: string): string {
  const found = formatNodeProperties(node).find((p) => p.label === colLabel)
  return found?.displayValue || '—'
}

export function derivePropertyFacets(
  instances: InstanceGraphNode[],
  columns: TypedColumnSpec[],
): PropertyFacetGroup[] {
  const groups: PropertyFacetGroup[] = []
  const targetLabels = columns.filter((c) => !c.isNumeric).map((c) => c.id)

  for (const inst of instances) {
    for (const p of formatNodeProperties(inst)) {
      if (!p.isNumeric && !targetLabels.includes(p.label) && targetLabels.length < 4) {
        targetLabels.push(p.label)
      }
    }
  }

  for (const label of targetLabels) {
    const counts = new Map<string, number>()
    for (const inst of instances) {
      const v = getFormattedCellValue(inst, label)
      if (v === '—' || v.length > 24) continue
      counts.set(v, (counts.get(v) || 0) + 1)
    }
    if (counts.size >= 1 && counts.size <= 8) {
      groups.push({
        propLabel: label,
        options: Array.from(counts.entries())
          .sort((a, b) => b[1] - a[1])
          .map(([value, count]) => ({ value, count })),
      })
    }
  }
  return groups.slice(0, 4)
}

export function classifyRelationCategory(relName: string): 'governance' | 'finance' | 'general' {
  if (/(?:控制|股权|出资|治理|任职|并表|母公司|股东|法人)/u.test(relName)) return 'governance'
  if (/(?:担保|融资|债务|债权|押品|抵押|质押|增信|合同|购销)/u.test(relName)) return 'finance'
  return 'general'
}

function extractPrimaryMetricSummary(node: InstanceGraphNode): string | undefined {
  const props = formatNodeProperties(node)
  const moneyProp = props.find((p) => p.numericFen !== undefined)
  if (moneyProp) return `${moneyProp.label} ${moneyProp.displayValue}`
  const firstMeaningful = props.find((p) => p.displayValue !== '—' && p.displayValue !== node.label)
  return firstMeaningful ? `${firstMeaningful.label} ${firstMeaningful.displayValue}` : undefined
}

export function groupNeighborsByEntityAndType(
  currentNode: InstanceGraphNode | undefined,
  nodeIndex: Map<string, InstanceGraphNode>,
  types: BusinessMapEntityContract[],
): { mergedList: MergedNeighborItem[]; byType: NeighborTypeGroup[]; totalEdges: number } {
  if (!currentNode?.relations?.length) {
    return { mergedList: [], byType: [], totalEdges: 0 }
  }
  const typeAliasMap = new Map(types.map((t) => [t.name, t.alias || t.name]))
  const currentKey = nodeKey(currentNode)
  const byTargetKey = new Map<string, MergedNeighborItem>()
  let totalEdges = 0

  for (const rel of currentNode.relations) {
    let targetNode: InstanceGraphNode | undefined
    let targetKey = ''
    let isSelfLoop = false
    if (rel.targetType && rel.targetId) {
      targetKey = compositeNodeKey(rel.targetType, rel.targetId)
      isSelfLoop = targetKey === currentKey
      targetNode = isSelfLoop ? currentNode : nodeIndex.get(targetKey)
    } else if (rel.target) {
      if (rel.target === currentNode.label) {
        targetKey = currentKey
        targetNode = currentNode
        isSelfLoop = true
      } else {
        for (const [k, candidate] of nodeIndex.entries()) {
          if (k !== currentKey && candidate.label === rel.target) {
            targetKey = k
            targetNode = candidate
            break
          }
        }
        if (!targetNode) {
          targetKey = `virtual:${rel.target}`
          targetNode = {
            id: targetKey,
            type: 'inst',
            label: rel.target,
            instance_id: '',
            entity_type_key: '',
          }
        }
      }
    }
    if (!targetNode || !targetKey) continue
    totalEdges += 1

    const dir: 'outgoing' | 'incoming' | 'bidirectional' =
      rel.direction === 'incoming' || rel.direction === 'bidirectional' ? rel.direction : 'outgoing'
    const arrow = isSelfLoop ? '↻' : dir === 'incoming' ? '←' : dir === 'bidirectional' ? '↔' : '→'
    const tag = `${arrow} ${rel.name || '关联'}`
    const cat = classifyRelationCategory(rel.name || '')

    const existing = byTargetKey.get(targetKey)
    if (existing) {
      if (!existing.relations.includes(tag)) existing.relations.push(tag)
      if (!existing.directions.includes(dir)) existing.directions.push(dir)
      if (!existing.relationCategories.includes(cat)) existing.relationCategories.push(cat)
    } else {
      const tKey = targetNode.entity_type_key || 'External'
      const tLabel =
        typeAliasMap.get(tKey) || targetNode.entity_type || (tKey === 'External' ? '外部关联项' : tKey)
      byTargetKey.set(targetKey, {
        key: targetKey,
        node: targetNode,
        entityTypeKey: tKey,
        entityTypeLabel: tLabel,
        relations: [tag],
        directions: [dir],
        isSelfLoop,
        relationCategories: [cat],
        primaryMetric: extractPrimaryMetricSummary(targetNode),
      })
    }
  }

  const mergedList = Array.from(byTargetKey.values())
  const groupMap = new Map<string, NeighborTypeGroup>()
  for (const item of mergedList) {
    const grp = groupMap.get(item.entityTypeKey) || {
      entityTypeKey: item.entityTypeKey,
      entityTypeLabel: item.entityTypeLabel,
      count: 0,
      edgeCount: 0,
      items: [],
    }
    grp.count += 1
    grp.edgeCount += item.relations.length
    grp.items.push(item)
    groupMap.set(item.entityTypeKey, grp)
  }

  const byType = Array.from(groupMap.values()).sort((a, b) => b.count - a.count)
  return { mergedList, byType, totalEdges }
}

export interface PivotTargetSummary {
  entityTypeKey: string
  entityTypeLabel: string
  targetKeys: Set<string>
  count: number
}

export function computeCohortPivotTargets(
  cohortNodes: InstanceGraphNode[],
  nodeIndex: Map<string, InstanceGraphNode>,
  types: BusinessMapEntityContract[],
): PivotTargetSummary[] {
  const typeAliasMap = new Map(types.map((t) => [t.name, t.alias || t.name]))
  const map = new Map<string, Set<string>>()

  for (const src of cohortNodes) {
    const srcKey = nodeKey(src)
    for (const rel of src.relations || []) {
      if (!rel.targetType || !rel.targetId) continue
      const tKey = compositeNodeKey(rel.targetType, rel.targetId)
      if (tKey === srcKey || !nodeIndex.has(tKey)) continue
      const bucket = map.get(rel.targetType) || new Set<string>()
      bucket.add(tKey)
      map.set(rel.targetType, bucket)
    }
  }

  return Array.from(map.entries())
    .map(([entityTypeKey, targetKeys]) => ({
      entityTypeKey,
      entityTypeLabel: typeAliasMap.get(entityTypeKey) || entityTypeKey,
      targetKeys,
      count: targetKeys.size,
    }))
    .filter((item) => item.count > 0)
    .sort((a, b) => b.count - a.count)
}

export function pivotCohortToLinkedType(
  cohortNodes: InstanceGraphNode[],
  targetTypeKey: string,
  nodeIndex: Map<string, InstanceGraphNode>,
): InstanceGraphNode[] {
  if (!targetTypeKey) return []
  const seenKeys = new Set<string>()
  const out: InstanceGraphNode[] = []

  for (const src of cohortNodes) {
    for (const rel of src.relations || []) {
      if (rel.targetType !== targetTypeKey || !rel.targetId) continue
      const cKey = compositeNodeKey(rel.targetType, rel.targetId)
      if (seenKeys.has(cKey)) continue
      const resolved = nodeIndex.get(cKey)
      if (!resolved) continue
      seenKeys.add(cKey)
      out.push(resolved)
    }
  }
  return out
}

export function stepCohortIndex(currentIndex: number, total: number, delta: -1 | 1): number {
  if (total <= 1 || currentIndex < 0 || currentIndex >= total) return 0
  return (currentIndex + delta + total) % total
}

export interface ParsedExplorerRoute {
  mode: 'home' | 'list' | 'profile' | 'invalid'
  typeKey: string
  instanceId: string
  invalidReason: string
}

function firstQueryString(raw: unknown): string {
  if (Array.isArray(raw)) {
    const first = raw.find((item) => typeof item === 'string' && item.trim() !== '')
    return typeof first === 'string' ? first.trim() : ''
  }
  return typeof raw === 'string' ? raw.trim() : ''
}

export function parseExplorerRouteQuery(query: Record<string, unknown>): ParsedExplorerRoute {
  const typeKey = firstQueryString(query.type)
  const instanceId = firstQueryString(query.instance)

  if (instanceId && !typeKey) {
    return {
      mode: 'invalid',
      typeKey: '',
      instanceId,
      invalidReason: '对象链接缺少类型参数，请从全部对象重新选择。',
    }
  }
  if (typeKey && instanceId) {
    return { mode: 'profile', typeKey, instanceId, invalidReason: '' }
  }
  if (typeKey) {
    return { mode: 'list', typeKey, instanceId: '', invalidReason: '' }
  }
  return { mode: 'home', typeKey: '', instanceId: '', invalidReason: '' }
}

export function computeEgoGraphLayout(
  neighbors: MergedNeighborItem[],
  filter: 'all' | 'governance' | 'finance' = 'all',
  maxNodes = 8,
): EgoGraphPositionedNode[] {
  const filtered = neighbors
    .filter((item) => !item.isSelfLoop && (filter === 'all' || item.relationCategories.includes(filter)))
    .slice(0, maxNodes)
  const n = filtered.length
  if (!n) return []

  // Spacious 860 x 380 coordinate system, center at (430, 190)
  const cx = 430
  const cy = 190
  const rx = n <= 2 ? 275 : 300
  const ry = n <= 4 ? 126 : 140
  const startAngle = n === 1 ? 0 : -Math.PI * 0.75

  return filtered.map((item, idx) => {
    const angle = startAngle + (2 * Math.PI * idx) / n
    const x = Math.round(cx + rx * Math.cos(angle))
    const y = Math.round(cy + ry * Math.sin(angle))
    const labelX = Math.round(cx + rx * 0.52 * Math.cos(angle))
    const labelY = Math.round(cy + ry * 0.52 * Math.sin(angle))
    const cleanRels = item.relations.map((r) => r.replace(/^[←→↔↻]\s*/, ''))
    const firstRel = cleanRels[0] || '关联'
    const edgeSummary =
      cleanRels.length <= 1 ? firstRel : `${firstRel} +${cleanRels.length - 1}`
    const isRiskEdge = item.relations.some((r) => r.includes('担保'))
    return {
      key: item.key,
      node: item.node,
      entityTypeKey: item.entityTypeKey,
      entityTypeLabel: item.entityTypeLabel,
      x,
      y,
      labelX,
      labelY,
      edgeSummary,
      categories: item.relationCategories,
      isRiskEdge,
      primaryMetric: item.primaryMetric,
    }
  })
}

export function extractEvidenceCards(
  node: InstanceGraphNode | undefined,
  formattedProps: FormattedPropertyItem[],
): EvidenceCardItem[] {
  if (!node) return []
  const cards: EvidenceCardItem[] = []
  const seen = new Set<string>()

  // 1. Check explicit property.source fields
  for (const prop of formattedProps) {
    if (!prop.source) continue
    const sig = `${prop.source}::${prop.label}`
    if (seen.has(sig)) continue
    seen.add(sig)
    const lower = prop.source.toLowerCase()
    const docKind: EvidenceCardItem['docKind'] = lower.includes('.pdf') || prop.source.includes('报告')
      ? 'pdf'
      : prop.source.includes('工商') || prop.source.includes('证书') || prop.source.includes('登记')
        ? 'registry'
        : 'doc'
    cards.push({
      id: `ev-${cards.length + 1}`,
      docTitle: prop.source,
      docKind,
      fieldLabel: prop.label,
      fieldValue: prop.displayValue,
      confidencePct: prop.confidence != null ? Math.round(prop.confidence * 100) : undefined,
    })
  }

  // 2. Check embedded provenance / evidence map property from credit demo
  for (const rawProp of node.properties || []) {
    const k = String(rawProp.key || '').toLowerCase()
    if (k !== 'provenance' && k !== 'evidence') continue
    const obj = tryParseObject(rawProp.value)
    if (!obj) continue
    for (const [fieldKey, anchor] of Object.entries(obj)) {
      const label = normalizePropertyLabel(fieldKey)
      const matchedVal = formattedProps.find((p) => p.label === label)?.displayValue || '已核验字段'
      if (typeof anchor === 'string' && anchor.trim()) {
        const sig = `${anchor}::${label}`
        if (seen.has(sig)) continue
        seen.add(sig)
        cards.push({
          id: `ev-${cards.length + 1}`,
          docTitle: anchor.trim(),
          docKind: anchor.includes('评估') || anchor.includes('测算') ? 'pdf' : 'registry',
          fieldLabel: label,
          fieldValue: matchedVal,
        })
      } else if (anchor && typeof anchor === 'object') {
        const rec = anchor as Record<string, unknown>
        const title = [rec.code || rec.Code, rec.title || rec.Title].filter(Boolean).join(' · ') || '原件底稿'
        const locator = [
          rec.page || rec.Page ? `第 ${rec.page || rec.Page} 页` : '',
          rec.locator || rec.Locator || '',
        ]
          .filter(Boolean)
          .join(' / ')
        const sig = `${title}::${label}`
        if (seen.has(sig)) continue
        seen.add(sig)
        cards.push({
          id: `ev-${cards.length + 1}`,
          docTitle: title,
          docKind: 'pdf',
          fieldLabel: label,
          fieldValue: String(rec.quote || rec.Quote || matchedVal),
          locator: locator || undefined,
        })
      }
    }
  }

  return cards
}

export function build360SpotlightCards(
  node: InstanceGraphNode,
  typeLabel: string,
  formattedProps: FormattedPropertyItem[],
  neighborGroups: NeighborTypeGroup[],
  totalEdges: number,
  evidenceCount: number,
): SpotlightCardModel[] {
  // Card 1: Primary Financial or Spotlight Metric
  const primaryMoney = formattedProps.find((p) => p.numericFen !== undefined)
  const primaryProp = primaryMoney || formattedProps[0]
  const card1: SpotlightCardModel = primaryProp
    ? {
        id: 'primary-metric',
        title: primaryProp.label,
        value: primaryProp.displayValue,
        badge: primaryProp.source ? primaryProp.source.slice(0, 12) : typeLabel,
        badgeTone: 'blue',
        subtext:
          primaryProp.confidence != null
            ? `数据置信度 ${Math.round(primaryProp.confidence * 100)}%`
            : `实例标识 ${node.instance_id || node.id}`,
        kind: 'metric',
      }
    : {
        id: 'primary-metric',
        title: '对象标识',
        value: node.instance_id || node.id,
        badge: typeLabel,
        badgeTone: 'neutral',
        subtext: node.label,
        kind: 'metric',
      }

  // Card 2: Exposure vs Collateral Coverage (if linked financing/collateral exists) OR Property & Evidence Coverage
  let exposureFen = 0
  let collateralFen = 0
  for (const p of formattedProps) {
    if (p.numericFen && p.label.includes('敞口')) exposureFen += p.numericFen
    if (p.numericFen && p.label.includes('评估净值')) collateralFen += p.numericFen
  }
  for (const grp of neighborGroups) {
    for (const item of grp.items) {
      for (const np of formatNodeProperties(item.node)) {
        if (np.numericFen && np.label.includes('敞口')) exposureFen += np.numericFen
        if (np.numericFen && np.label.includes('评估净值')) collateralFen += np.numericFen
      }
    }
  }

  let card2: SpotlightCardModel
  if (exposureFen > 0 || collateralFen > 0) {
    const coveragePct =
      exposureFen > 0 && collateralFen > 0 ? Math.round((collateralFen / exposureFen) * 100) : collateralFen > 0 ? 100 : 0
    card2 = {
      id: 'coverage',
      title: '关联敞口 / 押品覆盖',
      value: `${exposureFen > 0 ? formatMoneyFen(exposureFen) : '0 元'} / ${collateralFen > 0 ? formatMoneyFen(collateralFen) : '0 元'}`,
      badge: exposureFen > 0 && collateralFen > 0 ? `覆盖率 ${coveragePct}%` : '分项统计',
      badgeTone: coveragePct >= 100 ? 'good' : 'warn',
      subtext:
        exposureFen > 0 && collateralFen > 0
          ? coveragePct >= 100
            ? '押品评估净值足额覆盖关联敞口'
            : '押品评估净值低于关联授信敞口'
          : '含直接与 1 跳关联融资/押品规模',
      kind: 'coverage',
      ratioPct: Math.max(8, Math.min(100, coveragePct)),
    }
  } else {
    const totalProps = Math.max(formattedProps.length, 1)
    const sourced = evidenceCount > 0 ? Math.min(100, Math.round((evidenceCount / totalProps) * 100)) : node.health ?? 85
    card2 = {
      id: 'coverage',
      title: '属性完整度与证据覆盖',
      value: `${formattedProps.length} 项属性 · ${evidenceCount} 项溯源`,
      badge: `${sourced}%`,
      badgeTone: sourced >= 80 ? 'good' : 'neutral',
      subtext: evidenceCount > 0 ? '字段级来源凭证已挂载' : '当前基于已发布实例快照展示',
      kind: 'coverage',
      ratioPct: Math.max(10, Math.min(100, sourced)),
    }
  }

  // Card 3: 360° Network Radius & Segmented Entity Distribution
  const totalNeighbors = neighborGroups.reduce((sum, g) => sum + g.count, 0)
  const segments = neighborGroups.slice(0, 4).map((g) => ({
    label: `${g.count} ${g.entityTypeLabel}`,
    count: g.count,
    color: entityColor(g.entityTypeKey),
    pct: totalNeighbors > 0 ? Math.max(12, Math.round((g.count / totalNeighbors) * 100)) : 0,
  }))
  const card3: SpotlightCardModel = {
    id: 'network-radius',
    title: '关联网络半径',
    value: `${totalNeighbors} 个对象 · ${totalEdges} 条边`,
    badge: '1-Hop 拓扑',
    badgeTone: 'neutral',
    subtext: segments.length ? segments.map((s) => s.label).join(' · ') : '当前范围内暂无关联边',
    kind: 'segments',
    segments,
  }

  // Card 4: Regulatory / Risk & Governance Signal
  const lgfvProp = formattedProps.find((p) => p.label.includes('政信'))
  const guaranteeEdges = neighborGroups
    .flatMap((g) => g.items)
    .filter((item) => item.relations.some((r) => r.includes('担保'))).length
  const qualityText = qualityDisplayLabel(node.quality)
  let signalValue = lgfvProp
    ? lgfvProp.displayValue === '是'
      ? '政信园区平台主体'
      : '非政信园区平台'
    : `${qualityText}${node.health != null ? ` · 健康度 ${node.health}%` : ''}`
  const isWarn =
    lgfvProp?.displayValue === '是' ||
    guaranteeEdges > 0 ||
    String(node.quality || '').toLowerCase().includes('pending')
  const signalSub =
    lgfvProp?.displayValue === '是'
      ? '命中政信隐债核查关注标签'
      : guaranteeEdges > 0
        ? `关联 ${guaranteeEdges} 个担保相关主体`
        : `${typeLabel} · 状态${qualityText}`

  const card4: SpotlightCardModel = {
    id: 'signal',
    title: '状态与风险定性',
    value: signalValue,
    badge: qualityText,
    badgeTone: isWarn ? 'warn' : 'good',
    subtext: signalSub,
    kind: 'signal',
    signalTone: isWarn ? 'warn' : 'good',
  }

  return [card1, card2, card3, card4]
}

export function qualityDisplayLabel(quality?: string): string {
  const key = String(quality || '').toLowerCase()
  const map: Record<string, string> = {
    verified: '已核验',
    pending_review: '待复核',
    active: '有效',
    published: '已发布',
    draft: '草稿',
  }
  return map[key] || quality || '有效'
}

export function qualityToneClass(quality?: string): 'good' | 'warn' | 'neutral' {
  const value = String(quality || '').toLowerCase()
  if (!value || value === 'active' || value === 'verified' || value === 'published' || value.includes('确认')) {
    return 'good'
  }
  if (value.includes('draft') || value.includes('pending') || value.includes('候选')) {
    return 'warn'
  }
  return 'neutral'
}
