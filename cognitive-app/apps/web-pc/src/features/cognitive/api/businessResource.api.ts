import type { BackendResult, BusinessResourceCatalogContract } from '../types'
import { requestJson } from './businessMap.api'

/** Unified directory: GET /api/cognitive/resources. */
export function getBusinessResources(params?: { type?: string; status?: string; query?: string }): Promise<BackendResult<BusinessResourceCatalogContract>> {
  const query = new URLSearchParams()
  if (params?.type && params.type !== 'all') query.set('type', params.type)
  if (params?.status && params.status !== 'all') query.set('status', params.status)
  if (params?.query?.trim()) query.set('q', params.query.trim())
  const suffix = query.toString() ? `?${query.toString()}` : ''
  return requestJson<BusinessResourceCatalogContract>(`/api/cognitive/resources${suffix}`)
}

export function getBusinessResourceSummary(): Promise<BackendResult<Pick<BusinessResourceCatalogContract, 'total' | 'type_counts' | 'status_counts' | 'sources'>>> {
  return requestJson('/api/cognitive/resources/summary')
}
