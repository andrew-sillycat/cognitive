import { cognitiveFetch } from './cognitiveFetch'

export type AssetKind = 'terminology' | 'value_type' | 'object_type' | 'logic' | 'link_type' | 'action_type' | 'function'
export interface AssetRef { kind: AssetKind; id: string; version?: string }
export interface AssetGroup { id: string; name: string; description: string; owner: string; revision: number; members: AssetRef[]; counts: Partial<Record<AssetKind, number>> }
export interface GroupChange { name?: string; description?: string; members?: AssetRef[]; revision?: number }
export interface ValueType { id: string; version: string; name: string; base_type: string; constraints: Record<string, unknown>; term_id?: string; source?: string; status: string }
export type GroupScope = { scope: string; workspace_id?: string }
export function groupScope(query: Record<string, unknown>): GroupScope {
  const workspace = String(query.workspace_id || '')
  return { scope: String(query.scope || (workspace ? 'project' : 'enterprise')), ...(workspace ? { workspace_id: workspace } : {}) }
}
export function groupQuery(scope: GroupScope, extra: Record<string, string> = {}): string {
  return new URLSearchParams({ ...scope, ...extra } as Record<string, string>).toString()
}
async function request<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const response = await cognitiveFetch(path, { method, headers: { Accept: 'application/json', ...(body ? { 'Content-Type': 'application/json' } : {}) }, ...(body ? { body: JSON.stringify(body) } : {}) })
  if (!response.ok) {
    const message = await response.text()
    let detail = message
    try { detail = (JSON.parse(message) as { message?: string }).message || message } catch { /* Server may return a text HTTP error. */ }
    throw new Error(detail || `请求失败 (${response.status})`)
  }
  if (response.status === 204) return undefined as T
  if (!response.headers.get('content-type')?.includes('application/json')) throw new Error('Groups Repository 尚未接入')
  return response.json() as Promise<T>
}
const base = '/api/cognitive/groups'
export const listGroups = (scope: GroupScope) => request<{ items: AssetGroup[] }>(`${base}?${groupQuery(scope)}`)
export const createGroup = (scope: GroupScope, change: GroupChange) => request<AssetGroup>(`${base}?${groupQuery(scope)}`, 'POST', change)
export const updateGroup = (scope: GroupScope, id: string, change: GroupChange) => request<AssetGroup>(`${base}/${encodeURIComponent(id)}?${groupQuery(scope)}`, 'PATCH', change)
export const deleteGroup = (scope: GroupScope, group: AssetGroup) => request<void>(`${base}/${encodeURIComponent(group.id)}?${groupQuery(scope, { revision: String(group.revision) })}`, 'DELETE')
export const listValueTypes = (scope: GroupScope, group = '') => request<{ items: ValueType[] }>(`/api/cognitive/value-types?${groupQuery(scope, group ? { group } : {})}`)
export const createValueType = (scope: GroupScope, value: ValueType) => request<ValueType>(`/api/cognitive/value-types?${groupQuery(scope)}`, 'POST', value)
export const sameAsset = (a: AssetRef, b: AssetRef) => a.kind === b.kind && a.id === b.id && (a.version || '') === (b.version || '')
export function groupsChanged(): void { window.dispatchEvent(new Event('cognitive-groups-changed')) }

export const setAssetGroups = (scope: GroupScope, asset: AssetRef, changes: Array<{id:string;revision:number;selected:boolean}>) => request<void>(`${base}/membership?${groupQuery(scope)}`, 'POST', {asset,changes})
