import { cognitiveFetch } from './cognitiveFetch'

export interface SceneField {
  path: string
  label: string
  type: string
  required: boolean
  group?: string
}

export interface SceneView {
  id: string
  name: string
  entity: string
  fields: string[]
  revision: number
  published_revision: number
  published_fields?: string[]
  published_name?: string
}

export interface SceneCatalog {
  base: string
  domain: string
  version: string
  can_write: boolean
  entities: { key: string; label: string; fields: SceneField[] }[]
  views: SceneView[]
  changed_id?: string
}

export interface SceneRecord {
  id: string
  label: string
  values: Record<string, string | number | boolean | null>
  evidence: Record<string, string>
}

export type ViewAction = 'save' | 'publish' | 'delete'
export type ViewDraft = Pick<SceneView, 'id' | 'name' | 'entity' | 'fields' | 'revision'>

export class SceneError extends Error {
  constructor(readonly status: number, message: string) {
    super(message)
  }
}

const root = '/api/cognitive/scene-views'

async function request(path: string, signal: AbortSignal, body?: object) {
  const response = await cognitiveFetch(root + path, {
    signal, cache: 'no-store',
    ...(body && {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
  })
  const data = await response.json().catch(() => null)
  if (!response.ok || !data) {
    throw new SceneError(response.status, data?.message || '未能读取场景视图，请刷新重试。')
  }
  return data
}

export async function sceneCatalog(signal: AbortSignal, change?: ViewDraft & { action: ViewAction; base: string }): Promise<SceneCatalog> {
  const data = await request('', signal, change)
  if (!data.base || !Array.isArray(data.views) || !Array.isArray(data.entities)) throw new Error('视图目录响应不完整。')
  return data
}

export async function sceneRecords(signal: AbortSignal, base: string, view: SceneView): Promise<{ sample: boolean; records: SceneRecord[] }> {
  const query = new URLSearchParams({ base, revision: String(view.published_revision) })
  const data = await request('/' + encodeURIComponent(view.id) + '/records?' + query, signal)
  if (!Array.isArray(data.records)) throw new Error('视图记录响应不完整。')
  return data
}
