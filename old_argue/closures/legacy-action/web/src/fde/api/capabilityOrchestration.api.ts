import type {
  ServiceResult,
  CapabilityOrchestrationDetailContract,
  CapabilityOrchestrationListContract,
  CapabilityOrchestrationStatsContract,
  CapabilityPoolContract,
  CapabilityRunContract,
  OrchestrationDraftContract
} from '../types'
import { requestJson, requestJsonWithMethod } from './businessMap.api'

const BASE = '/api/cognitive/orchestrations'

// --- 读：stats / 列表 / 详情 ---
export function getCapabilityOrchestrationStats(): Promise<ServiceResult<CapabilityOrchestrationStatsContract>> {
  return requestJson<CapabilityOrchestrationStatsContract>(`${BASE}/stats`)
}

export function getCapabilityOrchestrations(): Promise<ServiceResult<CapabilityOrchestrationListContract>> {
  return requestJson<CapabilityOrchestrationListContract>(BASE)
}

export function getCapabilityOrchestrationDetail(orchestrationId: string): Promise<ServiceResult<CapabilityOrchestrationDetailContract>> {
  return requestJson<CapabilityOrchestrationDetailContract>(`${BASE}/${encodeURIComponent(orchestrationId)}`)
}

// --- 能力池：补齐列表语义（后端新增 GET /api/cognitive/capabilities）---
export function getCapabilityPool(
  params: { kind?: string; q?: string } = {}
): Promise<ServiceResult<CapabilityPoolContract>> {
  const qs = new URLSearchParams()
  if (params.kind) qs.set('kind', params.kind)
  if (params.q) qs.set('q', params.q)
  const suffix = qs.toString() ? `?${qs.toString()}` : ''
  return requestJson<CapabilityPoolContract>(`/api/cognitive/capabilities${suffix}`)
}

// --- 写：导入 YAML / 改草稿(PUT) / 发布(走 ChangeProposal) ---
export function importOrchestrationYaml(yamlText: string): Promise<ServiceResult<OrchestrationDraftContract>> {
  return requestJsonWithMethod<OrchestrationDraftContract>(`${BASE}/import`, 'POST', yamlText)
}

export function updateOrchestrationDraft(
  orchestrationId: string,
  spec: unknown
): Promise<ServiceResult<OrchestrationDraftContract>> {
  return requestJsonWithMethod<OrchestrationDraftContract>(
    `${BASE}/drafts/${encodeURIComponent(orchestrationId)}`,
    'PUT',
    spec
  )
}

export function publishOrchestrationDraft(
  orchestrationId: string
): Promise<ServiceResult<{ approval_id: string }>> {
  return requestJsonWithMethod<{ approval_id: string }>(
    `${BASE}/drafts/${encodeURIComponent(orchestrationId)}/publish`,
    'POST'
  )
}

// --- 运行：跑整条(真引擎) / 取运行 / 终止 ---
export function runOrchestration(
  orchestrationId: string,
  input: Record<string, unknown> = {}
): Promise<ServiceResult<CapabilityRunContract>> {
  return requestJsonWithMethod<CapabilityRunContract>(
    `${BASE}/${encodeURIComponent(orchestrationId)}/run`,
    'POST',
    { input }
  )
}

export function getOrchestrationRun(runId: string): Promise<ServiceResult<CapabilityRunContract>> {
  return requestJson<CapabilityRunContract>(`${BASE}/runs/${encodeURIComponent(runId)}`)
}

export function haltOrchestrationRun(runId: string): Promise<ServiceResult<CapabilityRunContract>> {
  return requestJsonWithMethod<CapabilityRunContract>(
    `${BASE}/runs/${encodeURIComponent(runId)}/halt`,
    'POST'
  )
}
