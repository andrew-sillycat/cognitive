import type {
  AiForgeConfirmResponse,
  AiForgeDiscoverMetricsResponse,
  AiForgeDocument,
  AiForgeEntityList,
  AiForgePostMessageResponse,
  AiForgeSessionResponse,
  AiWorkbenchCardsContract,
  AiWorkbenchProposalConfirmResponse,
  AiWorkbenchSessionContract,
  BackendResult
} from '../types'
import { BackendStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

const BASE = '/api/ai-workbench'

function mapStatus<T>(path: string, status: number): BackendResult<T> | null {
  if (status === 204) return { state: BackendStateEnum.Empty, data: null, message: 'empty response', status }
  if (status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status }
  if (status === 404 || status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status }
  return null
}

async function requestJson<T>(path: string): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/json' } })

    if (response.status === 204) return { state: BackendStateEnum.Empty, data: null, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const data = (await response.json()) as T
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

async function requestJsonWithBody<T>(path: string): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { Accept: 'application/json' }
    })

    if (response.status === 204) return { state: BackendStateEnum.Empty, data: null, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const data = (await response.json()) as T
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function getAiWorkbenchSession(sessionId: string): Promise<BackendResult<AiWorkbenchSessionContract>> {
  return requestJson<AiWorkbenchSessionContract>(`/api/ai-workbench/sessions/${encodeURIComponent(sessionId)}`)
}

export function getAiWorkbenchCards(sessionId: string): Promise<BackendResult<AiWorkbenchCardsContract>> {
  return requestJson<AiWorkbenchCardsContract>(`/api/ai-workbench/sessions/${encodeURIComponent(sessionId)}/cards`)
}

export function confirmAiWorkbenchProposal(proposalId: string): Promise<BackendResult<AiWorkbenchProposalConfirmResponse>> {
  return requestJsonWithBody<AiWorkbenchProposalConfirmResponse>(`/api/ai-workbench/proposals/${encodeURIComponent(proposalId)}/confirm`)
}

// ── Capability-driven Forge：发送 JSON body 的通用请求 ──
async function postJson<T>(path: string, body: unknown): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    const mapped = mapStatus<T>(path, response.status)
    if (mapped) return mapped
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }
    const data = (await response.json()) as T
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** POST /sessions — 新建会话（带 scenario） */
export function createAiForgeSession(body: { scenario: string; title?: string; model_pack_id?: string }): Promise<BackendResult<AiForgeSessionResponse>> {
  return postJson<AiForgeSessionResponse>(`${BASE}/sessions`, body)
}

/** POST /sessions/{id}/messages — 发消息→返回消息+意图+卡片 */
export function postAiForgeMessage(sessionId: string, body: { content: string; attachments?: string[] }): Promise<BackendResult<AiForgePostMessageResponse>> {
  return postJson<AiForgePostMessageResponse>(`${BASE}/sessions/${encodeURIComponent(sessionId)}/messages`, body)
}

/** GET /sessions/{id}/entities — 可用实体 */
export function listAiForgeEntities(sessionId: string, params: { keyword?: string; limit?: number } = {}): Promise<BackendResult<AiForgeEntityList>> {
  const q = new URLSearchParams()
  if (params.keyword) q.set('keyword', params.keyword)
  if (typeof params.limit === 'number') q.set('page_size', String(params.limit))
  const suffix = q.toString() ? `?${q.toString()}` : ''
  return requestJson<AiForgeEntityList>(`${BASE}/sessions/${encodeURIComponent(sessionId)}/entities${suffix}`)
}

/** POST /sessions/{id}/documents — multipart 文档上传 */
export async function uploadAiForgeDocument(sessionId: string, file: File): Promise<BackendResult<AiForgeDocument>> {
  const path = `${BASE}/sessions/${encodeURIComponent(sessionId)}/documents`
  try {
    const formData = new FormData()
    formData.append('file', file)
    const response = await cognitiveFetch(path, { method: 'POST', headers: { Accept: 'application/json' }, body: formData })
    if (response.status === 413) return { state: BackendStateEnum.Error, data: null, message: '文件大小超过限制', status: response.status }
    if (response.status === 422) return { state: BackendStateEnum.Error, data: null, message: '无法解析文件', status: response.status }
    const mapped = mapStatus<AiForgeDocument>(path, response.status)
    if (mapped) return mapped
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }
    const data = (await response.json()) as AiForgeDocument
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** POST /sessions/{id}/discover-metrics — 指标口径发现 */
export function discoverAiForgeMetrics(sessionId: string, body: { entity_ids: string[]; document_ids: string[] }): Promise<BackendResult<AiForgeDiscoverMetricsResponse>> {
  return postJson<AiForgeDiscoverMetricsResponse>(`${BASE}/sessions/${encodeURIComponent(sessionId)}/discover-metrics`, body)
}

/** POST /proposals/{id}/confirm — 批量提案确认（按 name 选条） */
export function confirmAiForgeProposal(proposalId: string, body: { decision: string; selected_candidates?: string[] }): Promise<BackendResult<AiForgeConfirmResponse>> {
  return postJson<AiForgeConfirmResponse>(`${BASE}/proposals/${encodeURIComponent(proposalId)}/confirm`, body)
}
