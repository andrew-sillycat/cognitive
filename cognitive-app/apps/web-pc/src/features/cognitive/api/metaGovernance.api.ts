import type {
  BackendResult,
  MetadataGovernanceEntityDetail,
  MetadataGovernanceObjectsContract,
  PatchCognitionRequest,
  PatchCognitionResponse,
  RecommendBizRequest,
  RecommendBizResponse
} from '../types'
import { requestJson, requestJsonWithMethod } from './businessMap.api'

/** T-021: GET /api/cognitive/projections/metadata-governance[?src=<datasource_name>] — 治理对象列表 */
export function getMetadataGovernanceObjects(src?: string): Promise<BackendResult<MetadataGovernanceObjectsContract>> {
  const query = src && src !== 'all' ? `?src=${encodeURIComponent(src)}` : ''
  return requestJson<MetadataGovernanceObjectsContract>(`/api/cognitive/projections/metadata-governance${query}`)
}

/** T-021: GET /api/cognitive/projections/metadata-governance/entities/{id} — 实体字段详情 */
export function getMetadataGovernanceEntity(id: string): Promise<BackendResult<MetadataGovernanceEntityDetail>> {
  return requestJson<MetadataGovernanceEntityDetail>(`/api/cognitive/projections/metadata-governance/entities/${encodeURIComponent(id)}`)
}

/** T-021: PATCH /api/cognitive/projections/entity-workbench/{entityType}/cognitions/{key} — 字段级 alias/synonyms overlay */
export function patchCognition(entityType: string, key: string, body: PatchCognitionRequest): Promise<BackendResult<PatchCognitionResponse>> {
  return requestJsonWithMethod<PatchCognitionResponse>(`/api/cognitive/projections/entity-workbench/${encodeURIComponent(entityType)}/cognitions/${encodeURIComponent(key)}`, 'PATCH', body)
}

/** T-021: POST /api/cognitive/projections/metadata-governance/entities/{id}/recommend-biz — AI 推荐字段中文名（后端待实现，404/501→Gap） */
export function recommendBizNames(entityId: string, body: RecommendBizRequest): Promise<BackendResult<RecommendBizResponse>> {
  return requestJsonWithMethod<RecommendBizResponse>(`/api/cognitive/projections/metadata-governance/entities/${encodeURIComponent(entityId)}/recommend-biz`, 'POST', body)
}
