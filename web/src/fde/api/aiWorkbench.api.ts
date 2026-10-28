import type {
  AiForgeConfirmResponse,
  AiForgeContextResponse,
  AiForgeDiscoverMetricsResponse,
  AiForgeDocument,
  AiForgeGenerateCardsResponse,
  AiForgeEntityList,
  AiForgePostMessageResponse,
  AiForgeSessionResponse,
  AiWorkbenchCardsContract,
  AiWorkbenchProposalConfirmResponse,
  AiWorkbenchSessionContract,
  ServiceResult
} from '../types'
import { ServiceStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

const BASE = '/api/ai-workbench'

function mapStatus<T>(path: string, status: number): ServiceResult<T> | null {
  if (status === 204) return { state: ServiceStateEnum.Empty, data: null, message: 'empty response', status }
  if (status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status }
  if (status === 404 || status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status }
  return null
}

async function requestJson<T>(path: string): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/json' } })

    if (response.status === 204) return { state: ServiceStateEnum.Empty, data: null, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

async function requestJsonWithBody<T>(path: string): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { Accept: 'application/json' }
    })

    if (response.status === 204) return { state: ServiceStateEnum.Empty, data: null, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function getAiWorkbenchSession(sessionId: string): Promise<ServiceResult<AiWorkbenchSessionContract>> {
  return requestJson<AiWorkbenchSessionContract>(`/api/ai-workbench/sessions/${encodeURIComponent(sessionId)}`)
}

export function getAiWorkbenchCards(sessionId: string): Promise<ServiceResult<AiWorkbenchCardsContract>> {
  return requestJson<AiWorkbenchCardsContract>(`/api/ai-workbench/sessions/${encodeURIComponent(sessionId)}/cards`)
}

export function confirmAiWorkbenchProposal(proposalId: string): Promise<ServiceResult<AiWorkbenchProposalConfirmResponse>> {
  return requestJsonWithBody<AiWorkbenchProposalConfirmResponse>(`/api/ai-workbench/proposals/${encodeURIComponent(proposalId)}/confirm`)
}

// ── Capability-driven Forge：发送 JSON body 的通用请求 ──
async function postJson<T>(path: string, body: unknown): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    const mapped = mapStatus<T>(path, response.status)
    if (mapped) return mapped
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }
    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** POST /sessions — 新建会话（带 scenario） */
export function createAiForgeSession(body: { scenario: string; title?: string; model_pack_id?: string }): Promise<ServiceResult<AiForgeSessionResponse>> {
  return postJson<AiForgeSessionResponse>(`${BASE}/sessions`, body)
}

/** POST /sessions/{id}/messages — 发消息→返回消息+意图+卡片 */
export function postAiForgeMessage(sessionId: string, body: { content: string; attachments?: string[] }): Promise<ServiceResult<AiForgePostMessageResponse>> {
  return postJson<AiForgePostMessageResponse>(`${BASE}/sessions/${encodeURIComponent(sessionId)}/messages`, body)
}

/** POST /sessions/{id}/cards/generate — 从已确认的业务描述生成可审查卡片。 */
export function generateAiForgeCards(sessionId: string, body: { description: string; context?: Record<string, string> }): Promise<ServiceResult<AiForgeGenerateCardsResponse>> {
  return postJson<AiForgeGenerateCardsResponse>(`${BASE}/sessions/${encodeURIComponent(sessionId)}/cards/generate`, body)
}

/** POST /sessions/{id}/context — 加载真实资源或本体引用到设计会话。 */
export function loadAiForgeContext(sessionId: string, body: { category: string; ref_id: string }): Promise<ServiceResult<AiForgeContextResponse>> {
  return postJson<AiForgeContextResponse>(`${BASE}/sessions/${encodeURIComponent(sessionId)}/context`, body)
}

/** GET /sessions/{id}/entities — 可用实体 */
export function listAiForgeEntities(sessionId: string, params: { keyword?: string; limit?: number } = {}): Promise<ServiceResult<AiForgeEntityList>> {
  const q = new URLSearchParams()
  if (params.keyword) q.set('keyword', params.keyword)
  if (typeof params.limit === 'number') q.set('page_size', String(params.limit))
  const suffix = q.toString() ? `?${q.toString()}` : ''
  return requestJson<AiForgeEntityList>(`${BASE}/sessions/${encodeURIComponent(sessionId)}/entities${suffix}`)
}

/** POST /sessions/{id}/documents — multipart 文档上传 */
export async function uploadAiForgeDocument(sessionId: string, file: File): Promise<ServiceResult<AiForgeDocument>> {
  const path = `${BASE}/sessions/${encodeURIComponent(sessionId)}/documents`
  try {
    const formData = new FormData()
    formData.append('file', file)
    const response = await cognitiveFetch(path, { method: 'POST', headers: { Accept: 'application/json' }, body: formData })
    if (response.status === 413) return { state: ServiceStateEnum.Error, data: null, message: '文件大小超过限制', status: response.status }
    if (response.status === 422) return { state: ServiceStateEnum.Error, data: null, message: '无法解析文件', status: response.status }
    const mapped = mapStatus<AiForgeDocument>(path, response.status)
    if (mapped) return mapped
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }
    const data = (await response.json()) as AiForgeDocument
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** POST /sessions/{id}/discover-metrics — 指标口径发现 */
export function discoverAiForgeMetrics(sessionId: string, body: { entity_ids: string[]; document_ids: string[] }): Promise<ServiceResult<AiForgeDiscoverMetricsResponse>> {
  return postJson<AiForgeDiscoverMetricsResponse>(`${BASE}/sessions/${encodeURIComponent(sessionId)}/discover-metrics`, body)
}

/** POST /proposals/{id}/confirm — 批量提案确认（按 name 选条） */
export function confirmAiForgeProposal(proposalId: string, body: { decision: string; selected_candidates?: string[] }): Promise<ServiceResult<AiForgeConfirmResponse>> {
  return postJson<AiForgeConfirmResponse>(`${BASE}/proposals/${encodeURIComponent(proposalId)}/confirm`, body)
}
