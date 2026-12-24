import { cognitiveFetch } from './cognitiveFetch'
export type Filter = { property: string; operator: string; value: string | number | boolean | unknown[] }
export type Hop = { relationType: string; targetType: string; direction: string; filters?: Filter[] }
export type Catalog = Record<string, { label: string; fields: Record<string, string>; links: Hop[] }>
export interface Definition {
  entityType: string
  ids?: string[] | null
  filters?: Filter[]
  traversals?: Hop[]
  operation?: string
  other?: Definition
  sort?: { property: string; direction: string }[]
  metric?: string
  groupBy?: string
  projection?: string[]
}
export type Asset = {
  id: string
  revision: number
  name: string
  shared: boolean
  mine: boolean
  output: string
  definition: Definition
  modelVersion: string
}
export type Result = {
  total: number
  entityType: string
  plan: string[]
  entities: { primaryKey: string; properties: Record<string, unknown> }[]
  groups?: {
    key: string | null
    count: number
    sum: number | null
    avg: number | null
    exact?: { unit: 'money_fen' | 'rate_bps'; sum: string; avg: string; count: number }
  }[]
}
export type Library = { assets: Asset[]; catalog: Catalog; sample: boolean; canWrite: boolean }
export async function setsRequest<T>(body?: unknown, id = '', signal?: AbortSignal): Promise<T> {
  const res = await cognitiveFetch('/api/cognitive/object-sets' + (id ? '?id=' + encodeURIComponent(id) : ''), {
    signal,
    ...(body
      ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
      : {}),
  })
  const json = await res.json()
  if (!res.ok) throw new Error(json.message || '无法读取对象集')
  return json
}
