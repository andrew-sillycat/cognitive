import { computed, onScopeDispose, reactive, ref, shallowRef, watch } from 'vue'
import {
  graphScenarioInputs, type GraphNode, type GraphQueryRequest, type GraphSavedScenario,
  type GraphScenarioInputs, type GraphShockInput, type SkeletonPropertyMeta
} from '../api/graphReasoning.api'

// 1 万元 = 1,000,000 分. Keep editor text decimal until it can be represented exactly.
const scale = (type: string) => type === 'money_fen' ? 6 : type === 'rate_bps' ? 2 : 0
const unit = (type: string) => type === 'money_fen' ? '万元' : type === 'rate_bps' ? '%' : ''

function parseScaled(text: string, places: number): number | undefined {
  const match = /^([+-]?)(\d+)(?:\.(\d+))?$/.exec(text.trim())
  if (!match || (match[3]?.length ?? 0) > places || match[2]!.length > 16) return
  const value = Number(match[1] + match[2]! + (match[3] ?? '').padEnd(places, '0'))
  return Number.isSafeInteger(value) ? value : undefined
}

function decimal(value: number, places: number) {
  const digits = String(Math.abs(value)).padStart(places + 1, '0')
  if (!places) return String(value)
  return (value < 0 ? '-' : '') + digits.slice(0, -places) + ('.' + digits.slice(-places)).replace(/\.?0+$/, '')
}

export function scenarioValue(value: number, type: string) {
  const text = decimal(value, scale(type))
  return text.replace(/^(-?\d+)/, digits => digits.replace(/\B(?=(\d{3})+(?!\d))/g, ',')) + unit(type)
}

function useNumericChange(
  properties: () => SkeletonPropertyMeta[] | undefined, values: () => Record<string, unknown> | undefined
) {
  const propertyKey = ref('')
  const changeMode = ref<'percent' | 'absolute'>('percent')
  const amount = ref('')
  const property = computed(() => properties()?.find(p => p.key === propertyKey.value))
  const current = computed(() => {
    const raw = values()?.[propertyKey.value]
    if (typeof raw === 'number' && Number.isSafeInteger(raw)) return raw
    if (typeof raw === 'string') return parseScaled(raw, 0)
  })
  const valueType = computed(() => property.value?.type ?? '')
  const valueUnit = computed(() => unit(valueType.value))
  const percent = computed(() => changeMode.value === 'percent')
  const change = computed(() => parseScaled(amount.value, percent.value ? 2 : scale(valueType.value)))
  const next = computed(() => {
    const value = change.value
    if (value === undefined || current.value === undefined) return
    if (percent.value ? value < -10000 : value < 0) return
    const adjusted = percent.value ? Number(BigInt(current.value) * (10000n + BigInt(value)) / 10000n) : value
    if (Number.isSafeInteger(adjusted) && (valueType.value !== 'rate_bps' || adjusted <= 10000)) return adjusted
  })
  const validation = computed(() => {
    if (!property.value) return ''
    if (current.value === undefined) return '当前值无法精确读取，请刷新。'
    if (!amount.value.trim() || next.value !== undefined) return ''
    if (change.value === undefined) {
      const places = percent.value ? 2 : scale(valueType.value)
      return places ? '请输入有效数字，最多 ' + places + ' 位小数。' : '请输入整数。'
    }
    if (percent.value && change.value < -10000) return '降幅不能超过 100%。'
    if (!percent.value && change.value < 0) return '指定值不能小于零。'
    return valueType.value === 'rate_bps' ? '调整后的比率不能超过 100%。' : '结果超出精确计算范围。'
  })
  watch([propertyKey, changeMode], () => { amount.value = '' }, { flush: 'sync' })
  function reset() {
    propertyKey.value = ''
    changeMode.value = 'percent'
    amount.value = ''
  }
  function restore(input: Pick<GraphSavedScenario, 'property' | 'deltaPctBps' | 'overrideValue'>) {
    propertyKey.value = input.property ?? ''
    changeMode.value = input.overrideValue === undefined ? 'percent' : 'absolute'
    const value = input.overrideValue ?? input.deltaPctBps
    if (value !== undefined && Number.isSafeInteger(value)) amount.value = decimal(value, percent.value ? 2 : scale(valueType.value))
  }
  const patch = computed(() => {
    if (!property.value || next.value === undefined || current.value === undefined) return
    return {
      property: property.value.key, expectedValue: current.value,
      ...(percent.value ? { deltaPctBps: change.value } : { overrideValue: change.value })
    }
  })
  return reactive({ propertyKey, property, amount, changeMode, current, valueType, valueUnit, percent, next, validation, patch, reset, restore })
}
export type NumericChange = ReturnType<typeof useNumericChange>

export function useScenarioInputs(context: () => {
  preset: string
  version: string
  scope?: string[]
  nodes: GraphNode[]
}) {
  const kind = ref<'property' | 'relation' | 'contagion'>('property')
  const objectId = ref('')
  const addRelation = ref(false)
  const anchor = ref('')
  const relationKey = ref('')
  const propertyData = shallowRef<GraphScenarioInputs>()
  const relationData = shallowRef<GraphScenarioInputs>()
  const busy = ref(false)
  const error = ref('')
  const wantsRelation = computed(() => kind.value === 'relation' || (kind.value === 'property' && addRelation.value))
  const objectEdit = useNumericChange(() => propertyData.value?.properties, () => propertyData.value?.node.properties)
  const relationMode = ref<'' | 'edit' | 'exclude'>('')
  const relations = computed(() => {
    const graph = relationData.value?.graph
    if (!graph || graph.truncated) return []
    const labels = new Map((graph.nodes ?? []).map(node => [node.id, node.label]))
    return (graph.edges ?? []).filter(e => e.from === anchor.value || e.to === anchor.value).flatMap(edge => {
      const title = [labels.get(edge.from) || edge.from, edge.label || edge.relationType, labels.get(edge.to) || edge.to].join(' → ')
      if (edge.backingSources?.length) {
        return edge.backingSources.map(({ contractId }) => ({
          edge, title, id: contractId, contract: true, key: 'contract:' + contractId
        }))
      }
      return [{ edge, title, id: edge.id, contract: false, key: 'edge:' + edge.id }]
    })
  })
  const selectedRelation = computed(() => relations.value.find(row => row.key === relationKey.value))
  const duplicateContract = computed(() => selectedRelation.value?.contract && selectedRelation.value.id === objectId.value)
  const relationProperties = computed(() => {
    const row = selectedRelation.value
    return row ? relationData.value?.relationProperties?.[row.id] ?? [] : []
  })
  const relationEdit = useNumericChange(() => relationProperties.value, () => {
    const row = selectedRelation.value
    return row?.contract ? relationData.value?.backingObjects?.[row.id]?.properties : row?.edge.properties
  })
  watch(relationKey, () => {
    relationMode.value = ''
    relationEdit.reset()
  }, { flush: 'sync' })
  watch(relationMode, () => relationEdit.reset(), { flush: 'sync' })
  let controller: AbortController | undefined
  function clearData() {
    controller?.abort()
    busy.value = false
    error.value = ''
    propertyData.value = undefined
    relationData.value = undefined
  }
  onScopeDispose(clearData)
  async function refresh() {
    clearData()
    const id = kind.value === 'property' ? objectId.value : ''
    const rel = wantsRelation.value ? anchor.value : ''
    if (!id && !rel) return false
    const { preset, version, scope, nodes } = context()
    const abort = controller = new AbortController()
    busy.value = true
    async function read(key: string, at?: string) {
      if (!preset || (scope && !scope.includes(key))) throw new Error('所选对象已超出当前推演范围。')
      const type = nodes.find(n => n.id === key)?.entityType ?? ''
      const data = await graphScenarioInputs(key, type, preset, scope, at, abort.signal)
      if (!data.as_of || data.node.id !== key || (type && data.node.entityType !== type) || version !== data.modelVersion) {
        throw new Error('对象或本体版本已变化，请重新加载页面。')
      }
      return data
    }
    try {
      const data = id ? await read(id) : undefined
      const related = rel ? (rel === id ? data : await read(rel, data?.as_of)) : undefined
      if (abort.signal.aborted) return false
      propertyData.value = data
      relationData.value = related
      return true
    } catch (err) {
      if (!abort.signal.aborted) error.value = err instanceof Error ? err.message : '读取推演条件失败'
      return false
    } finally {
      if (!abort.signal.aborted) busy.value = false
    }
  }
  function reset() {
    clearData()
    objectId.value = anchor.value = relationKey.value = ''
    addRelation.value = false
    relationMode.value = ''
    objectEdit.reset()
    relationEdit.reset()
  }
  watch(kind, reset, { flush: 'sync' })
  function chooseObject(id: string, relation: boolean) {
    if (relation) {
      anchor.value = id
      relationKey.value = ''
    } else {
      objectId.value = id
      objectEdit.reset()
      anchor.value = relationKey.value = ''
      addRelation.value = false
    }
    void refresh()
  }
  async function restore(saved: GraphSavedScenario) {
    reset()
    kind.value = saved.shockKind === 'collateral' ? 'property' : saved.shockKind
    if (kind.value === 'contagion') return true
    if (kind.value === 'property') objectId.value = saved.entityId ?? ''
    const edges = saved.disabledEdgeIds ?? []
    const contracts = saved.excludedBackingIds ?? []
    const link = saved.relationShock
    addRelation.value = !!link || edges.length + contracts.length > 0
    if (wantsRelation.value) anchor.value = saved.relationAnchorId || saved.entityId || ''
    if (!await refresh()) return false
    if (edges.length + contracts.length > 1) {
      error.value = '此情景包含多笔排除，当前编辑器仅支持单笔。'
      return false
    }
    if (kind.value === 'property') objectEdit.restore(saved)
    if (link) {
      relationKey.value = link.edgeId ? 'edge:' + link.edgeId : 'contract:' + link.contractId
      relationMode.value = 'edit'
      relationEdit.restore(link)
    } else if (edges.length || contracts.length) {
      relationKey.value = edges.length ? 'edge:' + edges[0] : 'contract:' + contracts[0]
      relationMode.value = 'exclude'
    }
    if (!edit.value) error.value = '原情景的属性、值或关系已不可用，请重新选择。'
    return !!edit.value
  }
  const edit = computed<Partial<GraphQueryRequest> | null>(() => {
    if (busy.value || error.value || duplicateContract.value || kind.value === 'contagion') return null
    const seeds = new Set<string>()
    let shock: GraphShockInput | undefined
    if (kind.value === 'property') {
      if (!objectEdit.patch) return null
      seeds.add(objectId.value)
      shock = { entityId: objectId.value, ...objectEdit.patch }
    }
    const rel = wantsRelation.value ? selectedRelation.value : undefined
    if (wantsRelation.value && (!rel || !relationMode.value)) return null
    const req: Partial<GraphQueryRequest> = { shock }
    if (rel) {
      seeds.add(anchor.value)
      if (relationMode.value === 'edit') {
        if (!relationEdit.patch) return null
        const target = rel.contract ? { contractId: rel.id } : { edgeId: rel.id }
        req.relationShock = { ...target, ...relationEdit.patch }
      } else if (rel.contract) req.excludedBackingIds = [rel.id]
      else req.disabledEdgeIds = [rel.id]
    }
    return { ...req, as_of: propertyData.value?.as_of ?? relationData.value?.as_of, seedIds: [...seeds] }
  })
  return { kind, objectId, objectEdit, relationEdit, relationMode, relationProperties, duplicateContract,
    anchor, relationKey, addRelation, propertyData, relationData, wantsRelation, relations, selectedRelation,
    busy, error, reset, refresh, chooseObject, restore, edit }
}
