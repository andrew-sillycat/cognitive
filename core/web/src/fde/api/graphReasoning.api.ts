import { cognitiveFetch } from './cognitiveFetch'
import type { Asset as ObjectSetAsset } from './objectSets'

export type GraphReasoningMode = 'expand' | 'paths' | 'cycles' | 'penetrate' | 'simulate'
export type GraphDirection = 'both' | 'outbound' | 'inbound'

export interface GraphEntityTypeSummary {
  key: string
  label: string
  count: number
}

export interface GraphRelationTypeSummary {
  key: string
  label: string
  sourceTypes: string[]
  targetTypes: string[]
  count: number
  weightFields: string[]
}

export interface GraphNode {
  id: string
  entityType: string
  typeLabel?: string
  label: string
  hop?: number
  isSeed?: boolean
  properties: Record<string, unknown>
}

export interface GraphEdge {
  id: string
  relationType: string
  label: string
  from: string
  to: string
  confidence?: number
  properties: Record<string, unknown>
}

export interface GraphData {
  nodes: GraphNode[]
  edges: GraphEdge[]
  truncated: boolean
}

export interface GraphNodePosition {
  x: number
  y: number
}

export interface GraphAnnotation {
  targetId: string
  targetKind: 'node' | 'edge'
  label: string
  tone?: 'info' | 'warn' | 'danger' | string
  updatedAt?: string
}

export interface GraphSavedScenario {
  id: string
  name: string
  shockKind: 'collateral' | 'contagion'
  entityId: string
  property?: string
  deltaPctBps?: number
  maxHops: number
}

export interface GraphTemplateSpec {
  rootEntityType: string
  maxHops: number
  relations: string[]
  direction: GraphDirection
}

export interface GraphInstance {
  id: string
  revision: number
  name: string
  description?: string
  kind: 'instance' | 'template'
  shared: boolean
  mine: boolean
  nodeIds: string[]
  edgeIds: string[]
  positions?: Record<string, GraphNodePosition>
  annotations: GraphAnnotation[]
  scenarios: GraphSavedScenario[]
  template?: GraphTemplateSpec
  nodeCount: number
  edgeCount: number
  modelVersion: string
  updatedAt: string
}

export interface HydratedGraphResponse {
  instance: GraphInstance
  history: GraphInstance[]
  hydrated: GraphData
  staleNodeIds: string[]
  staleEdgeIds: string[]
}

export interface GraphOverview {
  domain: string
  modelVersion: string
  base: string
  sample: boolean
  canWriteSets: boolean
  canWriteGraphs: boolean
  entityTypes: GraphEntityTypeSummary[]
  relationTypes: GraphRelationTypeSummary[]
  objectSets: ObjectSetAsset[]
  graphs: GraphInstance[]
  seedNodes: GraphNode[]
  initialGraph: GraphData
}

export interface GraphPathResult {
  hops: number
  nodeIds: string[]
  edgeIds: string[]
  summary: string
}

export interface GraphCycleResult {
  length: number
  nodeIds: string[]
  edgeIds: string[]
  relations: string[]
  minAmountFen: number
  totalAmountFen: number
  riskLevel: string
  summary: string
}

export interface GraphPenetrationPath {
  nodeIds: string[]
  edgeIds: string[]
  stepWeightsBps: number[]
  effectiveBps: number
  formula: string
}

export interface GraphPenetrationHolder {
  holderId: string
  holderLabel: string
  holderType: string
  directBps: number
  indirectBps: number
  totalBps: number
  exceedsControlThreshold: boolean
  paths: GraphPenetrationPath[]
}

export interface GraphPenetrationReport {
  targetId: string
  targetLabel: string
  thresholdBps: number
  holders: GraphPenetrationHolder[]
}

export interface GraphShockInput {
  entityId: string
  property: string
  deltaPctBps?: number
  overrideValue?: number
}

export interface GraphFacilityImpact {
  facilityId: string
  facilityLabel: string
  exposureAmountFen: number
  beforeCollateralFen: number
  afterCollateralFen: number
  beforeLtvBps: number
  afterLtvBps: number
  beforeState: string
  afterState: string
}

export interface GraphContagionNodeImpact {
  nodeId: string
  label: string
  entityType: string
  hop: number
  severity: string
  reason: string
  viaPath: string[]
  atRiskExposureFen: number
}

export interface GraphSimulationReport {
  readOnly: boolean
  shockSummary: string
  totalAtRiskExposureFen: number
  impactedCount: number
  cycleAmplified: boolean
  facilityImpacts: GraphFacilityImpact[]
  impactedNodes: GraphContagionNodeImpact[]
  impactedByType: Record<string, string[]>
}

export interface GraphQueryRequest {
  mode: GraphReasoningMode
  seedIds?: string[]
  scopeNodeIds?: string[]
  objectSet?: {
    id: string
    revision: number
  }
  sourceId?: string
  targetId?: string
  relations?: string[]
  direction?: GraphDirection
  maxHops?: number
  weightField?: string
  thresholdBps?: number
  shock?: GraphShockInput
}

export interface GraphQueryResponse {
  mode: GraphReasoningMode
  graph: GraphData
  paths: GraphPathResult[]
  cycles: GraphCycleResult[]
  penetration?: GraphPenetrationReport
  simulation?: GraphSimulationReport
  truncated: boolean
  warnings: string[]
}

export class GraphReasoningError extends Error {
  status: number
  code?: string

  constructor(message: string, status: number, code?: string) {
    super(message)
    this.name = 'GraphReasoningError'
    this.status = status
    this.code = code
  }
}

async function parseGraphJson<T>(res: Response, fallbackMsg: string): Promise<T> {
  const text = await res.text()
  let payload: Record<string, unknown> = {}
  if (text) {
    try {
      payload = JSON.parse(text) as Record<string, unknown>
    } catch {
      if (!res.ok) {
        throw new GraphReasoningError(text || fallbackMsg, res.status)
      }
    }
  }
  if (!res.ok) {
    const msg =
      (typeof payload.message === 'string' && payload.message) ||
      (typeof payload.error === 'string' && payload.error) ||
      fallbackMsg
    const code = typeof payload.code === 'string' ? payload.code : undefined
    throw new GraphReasoningError(msg, res.status, code)
  }
  return payload as unknown as T
}

export async function graphOverview(signal?: AbortSignal): Promise<GraphOverview> {
  const res = await cognitiveFetch('/api/cognitive/graph-reasoning/overview', {
    method: 'GET',
    signal
  })
  return parseGraphJson<GraphOverview>(res, '无法加载图谱推演总览')
}

export async function graphQuery(body: GraphQueryRequest, signal?: AbortSignal): Promise<GraphQueryResponse> {
  const res = await cognitiveFetch('/api/cognitive/graph-reasoning/query', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
    signal
  })
  return parseGraphJson<GraphQueryResponse>(res, '图谱推演执行失败')
}

export async function graphHydrate(
  id: string,
  options?: { revision?: number; rootId?: string },
  signal?: AbortSignal
): Promise<HydratedGraphResponse> {
  const params = new URLSearchParams({ id })
  if (options?.revision && options.revision > 0) {
    params.set('revision', String(options.revision))
  }
  if (options?.rootId?.trim()) {
    params.set('rootId', options.rootId.trim())
  }
  const res = await cognitiveFetch(`/api/cognitive/graph-reasoning/graphs?${params.toString()}`, {
    method: 'GET',
    signal
  })
  return parseGraphJson<HydratedGraphResponse>(res, '无法加载子图实例')
}

export async function graphSave(
  action: 'save' | 'archive',
  graph: Partial<GraphInstance> & { name: string },
  signal?: AbortSignal
): Promise<GraphInstance> {
  const res = await cognitiveFetch('/api/cognitive/graph-reasoning/graphs', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ action, graph }),
    signal
  })
  return parseGraphJson<GraphInstance>(res, action === 'archive' ? '归档子图失败' : '保存子图失败')
}

export async function graphSearchNodes(
  q = '',
  entityType = '',
  signal?: AbortSignal
): Promise<{ nodes: GraphNode[] }> {
  const params = new URLSearchParams()
  if (q.trim()) params.set('q', q.trim())
  if (entityType.trim()) params.set('entityType', entityType.trim())
  const suffix = params.toString() ? `?${params.toString()}` : ''
  const res = await cognitiveFetch(`/api/cognitive/graph-reasoning/nodes${suffix}`, {
    method: 'GET',
    signal
  })
  return parseGraphJson<{ nodes: GraphNode[] }>(res, '检索实体节点失败')
}

export function formatBps(bps: number | undefined | null): string {
  if (bps === undefined || bps === null || !Number.isFinite(bps)) return '—'
  const sign = bps < 0 ? '-' : ''
  const abs = Math.round(Math.abs(bps))
  const whole = Math.floor(abs / 100)
  const frac = String(abs % 100).padStart(2, '0')
  return `${sign}${whole}.${frac}%`
}

export function formatFenToWan(fen: number | undefined | null): string {
  if (fen === undefined || fen === null || !Number.isFinite(fen)) return '—'
  const sign = fen < 0 ? '-' : ''
  const abs = Math.round(Math.abs(fen))
  const wanCents = Math.round(abs / 10000)
  const whole = Math.floor(wanCents / 100).toLocaleString('zh-CN')
  const frac = String(wanCents % 100).padStart(2, '0')
  return `${sign}${whole}.${frac} 万元`
}

export function formatGraphValue(key: string, val: unknown): string {
  if (val === undefined || val === null || val === '') return '—'
  if (typeof val === 'boolean') return val ? '是' : '否'
  if (typeof val === 'number') {
    if (key.endsWith('_fen') || key.endsWith('Fen')) {
      return formatFenToWan(val)
    }
    if (key.endsWith('_bps') || key.endsWith('Bps')) {
      return `${formatBps(val)} (${val} bps)`
    }
    return val.toLocaleString('zh-CN')
  }
  if (typeof val === 'object') {
    try {
      return JSON.stringify(val)
    } catch {
      return String(val)
    }
  }
  return String(val)
}
