import type {
  BackendResult,
  CapabilityOrchestrationDetailContract,
  CapabilityOrchestrationListContract,
  CapabilityOrchestrationStatsContract
} from '../types'
import { requestJson } from './businessMap.api'

const BASE = '/api/cognitive/orchestrations'

export function getCapabilityOrchestrationStats(): Promise<BackendResult<CapabilityOrchestrationStatsContract>> {
  return requestJson<CapabilityOrchestrationStatsContract>(`${BASE}/stats`)
}

export function getCapabilityOrchestrations(): Promise<BackendResult<CapabilityOrchestrationListContract>> {
  return requestJson<CapabilityOrchestrationListContract>(BASE)
}

export function getCapabilityOrchestrationDetail(orchestrationId: string): Promise<BackendResult<CapabilityOrchestrationDetailContract>> {
  return requestJson<CapabilityOrchestrationDetailContract>(`${BASE}/${encodeURIComponent(orchestrationId)}`)
}

export function getCapabilityPool(): Promise<BackendResult<never>> {
  return requestJson<never>('/api/cognitive/capabilities')
}
