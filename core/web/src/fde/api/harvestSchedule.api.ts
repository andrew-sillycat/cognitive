import type { ServiceResult } from '../types'
import { ServiceStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

// 采集调度。契约前缀：/api/harvest/schedule/* 与 /api/harvest/schedules。
// per-source 声明式线性链（采集→画像→入分类），不画 DAG。

const STATS_BASE = '/api/harvest/schedule'
const SCHEDULES_BASE = '/api/harvest/schedules'

// 后端未实现路径回退 SPA index.html（200 + text/html），显式检测非 JSON 映射为 Gap。
async function requestJson<T>(path: string): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/json' } })
    if (response.status === 204) return { state: ServiceStateEnum.Empty, data: null, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) {
      const reason = await response.json().catch(() => null)
      return { state: ServiceStateEnum.Error, data: null, message: reason?.error || '请求失败 ' + response.status, status: response.status }
    }
    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }
    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

async function postJson<T>(path: string, body: unknown): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(body)
    })
    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501 || response.status === 405) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) {
      const reason = await response.json().catch(() => null)
      return { state: ServiceStateEnum.Error, data: null, message: reason?.error || '请求失败 ' + response.status, status: response.status }
    }
    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }
    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export interface HarvestScheduleStats {
  sources: number
  enabled: number
  cron: number
  event_or_manual: number
  today: number
}

export interface HarvestScheduleItem {
  id: string
  src_id: string
  collector_id?: string
  src_name: string
  src_cat: 'db' | 'api' | 'file' | 'mq' | 'upload'
  src_type: string
  host: string
  db?: string
  src_status: 'ok' | 'err' | 'pending'
  task_name: string
  task_type: 'metadata_harvest' | 'source_profile'
  mode: 'cron' | 'event' | 'manual'
  enabled: boolean
  cron?: string
  event?: string
  event_desc?: string
  incr: 'full' | 'incremental' | ''
  cursor?: string
  range: string[]
  scope?: string
  profile: boolean
  drift_check: boolean
  on_fail: 'retry' | 'skip' | 'halt'
  retry_max: number
  next_run: string
  last_run: string
}

export interface HarvestSchedulesData {
  items: HarvestScheduleItem[]
  total: number
}

export interface HarvestScheduleListParams {
  q?: string
  mode?: 'cron' | 'event' | 'manual'
  enabled?: boolean
  offset?: number
  limit?: number
}

export interface HarvestSchedulePayload {
  src_id: string
  collector_id?: string
  task_name: string
  task_type: 'metadata_harvest' | 'source_profile'
  mode: 'cron' | 'event' | 'manual'
  cron?: string
  event?: string
  event_desc?: string
  incr: 'full' | 'incremental'
  cursor?: string
  range: string[]
  scope?: string
  profile: boolean
  drift_check: boolean
  on_fail: 'retry' | 'skip' | 'halt'
  retry_max: number
}

export function getHarvestScheduleStats(): Promise<ServiceResult<HarvestScheduleStats>> {
  return requestJson<HarvestScheduleStats>(`${STATS_BASE}/stats`)
}

export function getHarvestSchedules(params?: HarvestScheduleListParams): Promise<ServiceResult<HarvestSchedulesData>> {
  const query = new URLSearchParams()
  if (params?.q) query.set('q', params.q)
  if (params?.mode) query.set('mode', params.mode)
  if (typeof params?.enabled === 'boolean') query.set('enabled', String(params.enabled))
  if (typeof params?.offset === 'number') query.set('offset', String(params.offset))
  if (typeof params?.limit === 'number') query.set('limit', String(params.limit))
  const qs = query.toString()
  return requestJson<HarvestSchedulesData>(qs ? `${SCHEDULES_BASE}?${qs}` : SCHEDULES_BASE)
}

export function saveHarvestSchedule(payload: HarvestSchedulePayload, scheduleId?: string): Promise<ServiceResult<HarvestScheduleItem>> {
  const path = scheduleId ? `${SCHEDULES_BASE}/${encodeURIComponent(scheduleId)}` : SCHEDULES_BASE
  return postJson<HarvestScheduleItem>(path, payload)
}

export function triggerHarvestSchedule(scheduleId: string): Promise<ServiceResult<unknown>> {
  return postJson<unknown>(`${SCHEDULES_BASE}/${encodeURIComponent(scheduleId)}/trigger`, {})
}

export function toggleHarvestSchedule(scheduleId: string, enabled: boolean): Promise<ServiceResult<HarvestScheduleItem>> {
  return postJson<HarvestScheduleItem>(`${SCHEDULES_BASE}/${encodeURIComponent(scheduleId)}/toggle`, { enabled })
}

export interface DirectoryCollector { id: string; source_id: string; bucket: string; prefix: string }
export function getDirectoryCollectors() {
  return requestJson<{ collectors: DirectoryCollector[] }>('/api/collectors')
}
