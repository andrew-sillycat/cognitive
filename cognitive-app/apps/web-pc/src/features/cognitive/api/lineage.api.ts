import type { BackendResult } from '../types'
import { BackendStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

// 知识溯源 3 端点契约(后端 LineageViewService 投影层)
export interface LineageFieldSource {
  name: string
  source: string
  rule: string
}

export interface LineageDesignMaterial {
  name: string
  content: string
}

export interface LineageFactAssetContract {
  id: string
  type: string
  status: string
  name: string
  description: string
  chips: string[]
  asset: string
  summary: string
  origin: string
  pipeline: string
  confirm: string
  projection: string
  fields: LineageFieldSource[]
}

export interface LineageDesignAssetContract {
  id: string
  type: string
  status: string
  name: string
  description: string
  chips: string[]
  asset: string
  summary: string
  origin: string
  contexts: string
  proposal: string
  confirm: string
  usedBy: string
  materials: LineageDesignMaterial[]
}

export interface LineageReasoningFact {
  name: string
  value: string
  source: string
  assetId: string
}

export interface LineageReasoningRule {
  status: string
  name: string
  reason: string
  score: string
}

export interface LineageReasoningTraceContract {
  id: string
  status: string
  name: string
  description: string
  chips: string[]
  capability: string
  confidence: string
  input: string
  marks: string[]
  facts: LineageReasoningFact[]
  rules: LineageReasoningRule[]
  conflict: string
  routing: string
  opinion: string
  review: string
}

// 分页响应包装 { items, total }
export interface LineagePage<T> {
  items: T[]
  total: number
}

interface LineagePageParams {
  keyword?: string
  type?: string
  status?: string
  offset?: number
  limit?: number
}

function buildLineageQuery(params?: LineagePageParams): string {
  if (!params) return ''
  const q = new URLSearchParams()
  if (params.keyword) q.set('keyword', params.keyword)
  if (params.type && params.type !== 'all') q.set('type', params.type)
  if (params.status && params.status !== 'all') q.set('status', params.status)
  if (typeof params.offset === 'number') q.set('offset', String(params.offset))
  if (typeof params.limit === 'number') q.set('limit', String(params.limit))
  const s = q.toString()
  return s ? `?${s}` : ''
}

// 后端返回 { items, total },沿用 BackendResult 状态约定
async function requestPage<T>(path: string): Promise<BackendResult<LineagePage<T>>> {
  try {
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/json' } })

    if (response.status === 204) return { state: BackendStateEnum.Empty, data: { items: [], total: 0 }, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const raw = (await response.json()) as { items?: T[]; total?: number } | null
    const items = Array.isArray(raw?.items) ? raw.items : []
    const total = typeof raw?.total === 'number' ? raw.total : items.length
    return { state: BackendStateEnum.Ready, data: { items, total }, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function getLineageFactAssets(params?: LineagePageParams): Promise<BackendResult<LineagePage<LineageFactAssetContract>>> {
  return requestPage<LineageFactAssetContract>(`/api/cognitive/lineage/fact-assets${buildLineageQuery(params)}`)
}

export function getLineageDesignAssets(params?: LineagePageParams): Promise<BackendResult<LineagePage<LineageDesignAssetContract>>> {
  return requestPage<LineageDesignAssetContract>(`/api/cognitive/lineage/design-assets${buildLineageQuery(params)}`)
}

export function getLineageReasoningTraces(params?: LineagePageParams): Promise<BackendResult<LineagePage<LineageReasoningTraceContract>>> {
  return requestPage<LineageReasoningTraceContract>(`/api/cognitive/lineage/reasoning-traces${buildLineageQuery(params)}`)
}
