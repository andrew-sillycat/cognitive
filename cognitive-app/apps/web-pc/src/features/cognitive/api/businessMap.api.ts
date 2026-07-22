import type {
  AiBindingListContract,
  AiFoundationSummaryContract,
  AiModelDetailContract,
  AiModelListContract,
  AiTracesTodayContract,
  BackendResult,
  BusinessDomainContract,
  BusinessDomainCreateRequest,
  BusinessMapActionListContract,
  BusinessMapEntityListContract,
  BusinessMapLogicListContract,
  BusinessMapRelationListContract,
  BusinessMapSummaryContract,
  CategoryDetailContract,
  CategoryTreeContract,
  CognitionsGroupedContract,
  DataSourceContract,
  DataSourceSchemaContract,
  DataSupplyBindSourceRequest,
  DataSupplyBindSourceResponse,
  DataSupplyConfirmImportRequest,
  DataSupplyConfirmImportResponse,
  DataSupplyDraftAssetsResponse,
  DataSupplyImportJobResponse,
  DatasourceCreateRequest,
  DatasourceCreateResponse,
  DatasourceAnalyzeResponse,
  DatasourceDeleteResponse,
  DatasourceDetailContract,
  DatasourceImportConfirmRequest,
  DatasourceImportConfirmResponse,
  DatasourcePermissionsContract,
  DatasourceRefreshSchemaResponse,
  DatasourcesListContract,
  DatasourcesSummaryContract,
  DatasourceTestConnectionResponse,
  DatasourceUpdateRequest,
  DatasourceUpdateResponse,
  DomainModelAliasEntity,
  EntityCreateRequest,
  EntityCreateResponse,
  EntitySummaryContract,
  EntityTypeSemanticUpdateRequest,
  EntityValidateResponse,
  EntityWorkbenchProjectionContract,
  FieldMappingRequest,
  FieldMappingResponse,
  FieldUnmappingRequest,
  FieldUnmappingResponse,
  GlossaryTermContract,
  GlossaryTermCreateRequest,
  GlossaryTermPolishRequest,
  GlossaryTermPolishResponse,
  HomeTwinContract,
  InstanceGraphContract,
  InstanceTimelineContract,
  LineageGraphContract,
  MappingTargetsResponse,
  ObjectDetailContract,
  OperationKeyContract,
  PlatformCapabilitiesContract,
  PropertySemanticUpdateRequest,
  RelationCreateRequest,
  RelationCreateResponse,
  RelationSemanticUpdateRequest,
  RelationsExtendedContract,
  SemanticUpdateResponse,
  SourceBindingContract,
  SourceCoverageContract,
  SysMetaGlossaryContract,
  VocabularySummaryItem
} from '../types'
import { BackendStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

interface BindingsResponse {
  entity_type: string
  bindings: SourceBindingContract[]
}

function buildQuery(params: Record<string, string | undefined>) {
  const query = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value && value !== 'all') query.set(key, value)
  })
  const value = query.toString()
  return value ? `?${value}` : ''
}

// withPage 把分页 offset/limit(number)并入 query 参数(string),其余字段原样保留。
function withPage<T extends { offset?: number; limit?: number }>(params: T): Record<string, string | undefined> {
  const { offset, limit, ...rest } = params
  const out: Record<string, string | undefined> = { ...(rest as Record<string, string | undefined>) }
  if (typeof offset === 'number') out.offset = String(offset)
  if (typeof limit === 'number') out.limit = String(limit)
  return out
}

export async function requestJson<T>(path: string): Promise<BackendResult<T>> {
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

export function getHomeTwin(): Promise<BackendResult<HomeTwinContract>> {
  return requestJson<HomeTwinContract>('/api/cognitive/home-twin')
}

export function getObjectDetail(entityType: string): Promise<BackendResult<ObjectDetailContract>> {
  return requestJson<ObjectDetailContract>(`/api/cognitive/objects/${encodeURIComponent(entityType)}`)
}

/** Projection: GET /api/cognitive/projections/entity-workbench/{entityType} */
export function getEntityWorkbenchProjection(entityType: string): Promise<BackendResult<EntityWorkbenchProjectionContract>> {
  return requestJson<EntityWorkbenchProjectionContract>(`/api/cognitive/projections/entity-workbench/${encodeURIComponent(entityType)}`)
}

export async function getBindings(entityType: string): Promise<BackendResult<SourceBindingContract[]>> {
  const path = `/api/cognitive/model/${encodeURIComponent(entityType)}/bindings`
  const result = await requestJson<BindingsResponse>(path)
  return { ...result, data: result.data?.bindings ?? null }
}

export function getSourceCoverage(entityType: string): Promise<BackendResult<SourceCoverageContract>> {
  return requestJson<SourceCoverageContract>(`/api/cognitive/entity-types/${encodeURIComponent(entityType)}/source-coverage`)
}

export function getBusinessMapSummary(): Promise<BackendResult<BusinessMapSummaryContract>> {
  return requestJson<BusinessMapSummaryContract>('/api/cognitive/business-map/summary')
}

export function getBusinessMapEntities(params: { keyword?: string; domain?: string; status?: string; lifecycle?: string; capability?: string; offset?: number; limit?: number }): Promise<BackendResult<BusinessMapEntityListContract>> {
  return requestJson<BusinessMapEntityListContract>(`/api/cognitive/business-map/entities${buildQuery(withPage(params))}`)
}

export function getBusinessMapRelations(params: { keyword?: string; mode?: string; offset?: number; limit?: number }): Promise<BackendResult<BusinessMapRelationListContract>> {
  return requestJson<BusinessMapRelationListContract>(`/api/cognitive/business-map/relations${buildQuery(withPage(params))}`)
}

export function getBusinessMapLogics(params: { keyword?: string; status?: string; strength?: string; supply?: string; offset?: number; limit?: number }): Promise<BackendResult<BusinessMapLogicListContract>> {
  return requestJson<BusinessMapLogicListContract>(`/api/cognitive/logic${buildQuery(withPage(params))}`)
}

export function getBusinessMapActions(params: { keyword?: string; status?: string; offset?: number; limit?: number }): Promise<BackendResult<BusinessMapActionListContract>> {
  return requestJson<BusinessMapActionListContract>(`/api/cognitive/business-map/actions${buildQuery(withPage(params))}`)
}

export function getPlatformCapabilities(): Promise<BackendResult<PlatformCapabilitiesContract>> {
  return requestJson<PlatformCapabilitiesContract>('/api/cognitive/platform-capabilities')
}

// --- T-001-B: Create Entity & Preview APIs ---

export async function requestJsonWithBody<T>(path: string, body: unknown): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(body)
    })

    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) {
      const text = await response.text().catch(() => '')
      return { state: BackendStateEnum.Error, data: null, message: text || `${path} failed with ${response.status}`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** B-01: GET /api/cognitive/data-sources */
export function getDataSources(): Promise<BackendResult<DataSourceContract>> {
  return requestJson<DataSourceContract>('/api/cognitive/data-sources')
}

/** B-02: GET /api/cognitive/data-sources/{key}/schema */
export function getDataSourceSchema(sourceKey: string): Promise<BackendResult<DataSourceSchemaContract>> {
  return requestJson<DataSourceSchemaContract>(`/api/cognitive/data-sources/${encodeURIComponent(sourceKey)}/schema`)
}

/** B-03: POST /api/cognitive/entity-types */
export function createEntityType(body: EntityCreateRequest): Promise<BackendResult<EntityCreateResponse>> {
  return requestJsonWithBody<EntityCreateResponse>('/api/cognitive/entity-types', body)
}

/** B-04: POST /api/cognitive/entity-types/{type}/validate */
export function validateEntityType(entityType: string, body: EntityCreateRequest): Promise<BackendResult<EntityValidateResponse>> {
  return requestJsonWithBody<EntityValidateResponse>(`/api/cognitive/entity-types/${encodeURIComponent(entityType)}/validate`, body)
}

/** B-05: GET /api/cognitive/entity-types/{type}/cognitions?group_by=source */
export function getCognitionsGrouped(entityType: string): Promise<BackendResult<CognitionsGroupedContract>> {
  return requestJson<CognitionsGroupedContract>(`/api/cognitive/entity-types/${encodeURIComponent(entityType)}/cognitions?group_by=source`)
}

/** B-06: GET /api/cognitive/entity-types/{type}/relations (extended) */
export function getRelationsExtended(entityType: string): Promise<BackendResult<RelationsExtendedContract>> {
  return requestJson<RelationsExtendedContract>(`/api/cognitive/entity-types/${encodeURIComponent(entityType)}/relations`)
}

/** B-07: GET /api/cognitive/entity-types/{type}/lineage-graph */
export function getLineageGraph(entityType: string): Promise<BackendResult<LineageGraphContract>> {
  return requestJson<LineageGraphContract>(`/api/cognitive/entity-types/${encodeURIComponent(entityType)}/lineage-graph`)
}

/** C-02: GET /api/cognitive/entity-types/{type}/summary */
export function getEntitySummary(entityType: string): Promise<BackendResult<EntitySummaryContract>> {
  return requestJson<EntitySummaryContract>(`/api/cognitive/entity-types/${encodeURIComponent(entityType)}/summary`)
}

/** D-01: GET /api/cognitive/instance-graph */
export function getInstanceGraph(params?: { domain?: string; entity_type?: string; depth?: number; limit?: number; relation?: string }): Promise<BackendResult<InstanceGraphContract>> {
  const query = buildQuery({
    domain: params?.domain,
    entity_type: params?.entity_type,
    depth: params?.depth != null ? String(params.depth) : undefined,
    limit: params?.limit != null ? String(params.limit) : undefined,
    relation: params?.relation
  })
  return requestJson<InstanceGraphContract>(`/api/cognitive/instance-graph${query}`)
}

/** D-02: GET /api/cognitive/instance-graph/timeline */
export function getInstanceTimeline(params: { instance_id: string; entity_type_key: string; event_type?: string; limit?: number }): Promise<BackendResult<InstanceTimelineContract>> {
  const query = buildQuery({
    instance_id: params.instance_id,
    entity_type_key: params.entity_type_key,
    event_type: params.event_type,
    limit: params.limit != null ? String(params.limit) : undefined
  })
  return requestJson<InstanceTimelineContract>(`/api/cognitive/instance-graph/timeline${query}`)
}

// --- T-005: Data Supply APIs ---

/** E-01: GET /api/cognitive/datasources/summary */
export function getDatasourcesSummary(): Promise<BackendResult<DatasourcesSummaryContract>> {
  return requestJson<DatasourcesSummaryContract>('/api/cognitive/datasources/summary')
}

/** E-02: GET /api/cognitive/datasources */
export function getDatasourcesList(category?: string): Promise<BackendResult<DatasourcesListContract>> {
  const query = category && category !== 'all' ? `?category=${encodeURIComponent(category)}` : ''
  return requestJson<DatasourcesListContract>(`/api/cognitive/datasources${query}`)
}

/** E-03: GET /api/cognitive/datasources/{id}/detail */
export function getDatasourceDetail(id: string): Promise<BackendResult<DatasourceDetailContract>> {
  return requestJson<DatasourceDetailContract>(`/api/cognitive/datasources/${encodeURIComponent(id)}/detail`)
}

/** E-04: GET /api/cognitive/datasources/{id}/permissions */
export function getDatasourcePermissions(id: string): Promise<BackendResult<DatasourcePermissionsContract>> {
  return requestJson<DatasourcePermissionsContract>(`/api/cognitive/datasources/${encodeURIComponent(id)}/permissions`)
}

/** E-05: POST /api/cognitive/datasources — register new datasource */
export function createDatasource(body: DatasourceCreateRequest): Promise<BackendResult<DatasourceCreateResponse>> {
  return requestJsonWithBody<DatasourceCreateResponse>('/api/cognitive/datasources', body)
}

/** E-06: POST /api/cognitive/datasources/{id}/test-connection */
export function testDatasourceConnection(id: string): Promise<BackendResult<DatasourceTestConnectionResponse>> {
  return requestJsonWithBody<DatasourceTestConnectionResponse>(`/api/cognitive/datasources/${encodeURIComponent(id)}/test-connection`, {})
}

/** E-07: POST /api/cognitive/datasources/{id}/refresh-schema */
export function refreshDatasourceSchema(id: string): Promise<BackendResult<DatasourceRefreshSchemaResponse>> {
  return requestJsonWithBody<DatasourceRefreshSchemaResponse>(`/api/cognitive/datasources/${encodeURIComponent(id)}/refresh-schema`, {})
}

/** E-13: POST /api/cognitive/datasources/analyze-file (multipart) */
export async function analyzeDatasourceFile(file: File, name?: string): Promise<BackendResult<DatasourceAnalyzeResponse>> {
  try {
    const formData = new FormData()
    formData.append('file', file)
    if (name) formData.append('name', name)
    const response = await cognitiveFetch('/api/cognitive/datasources/analyze-file', {
      method: 'POST',
      headers: { Accept: 'application/json' },
      body: formData
    })

    if (response.status === 413) return { state: BackendStateEnum.Error, data: null, message: '文件大小超过 10MB 限制', status: response.status }
    if (response.status === 422) return { state: BackendStateEnum.Error, data: null, message: '无法识别文件格式', status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `analyze failed with ${response.status}`, status: response.status }

    const data = (await response.json()) as DatasourceAnalyzeResponse
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** E-14: POST /api/cognitive/datasources/import-confirm */
export function confirmDatasourceImport(body: DatasourceImportConfirmRequest): Promise<BackendResult<DatasourceImportConfirmResponse>> {
  return requestJsonWithBody<DatasourceImportConfirmResponse>('/api/cognitive/datasources/import-confirm', body)
}

// --- T-005-B: Data Supply Supplement APIs (E-08 ~ E-12) ---

export async function requestJsonWithMethod<T>(path: string, method: string, body?: unknown): Promise<BackendResult<T>> {
  try {
    const options: RequestInit = {
      method,
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' }
    }
    if (body !== undefined) options.body = JSON.stringify(body)

    const response = await cognitiveFetch(path, options)

    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (response.status === 409) {
      const data = await response.json().catch(() => null)
      return { state: BackendStateEnum.Error, data: data as T, message: data?.message || 'conflict', status: response.status }
    }
    if (!response.ok) {
      const text = await response.text().catch(() => '')
      return { state: BackendStateEnum.Error, data: null, message: text || `${path} failed with ${response.status}`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** E-08: PATCH /api/cognitive/datasources/{id} — edit datasource */
export function updateDatasource(id: string, body: DatasourceUpdateRequest): Promise<BackendResult<DatasourceUpdateResponse>> {
  return requestJsonWithMethod<DatasourceUpdateResponse>(`/api/cognitive/datasources/${encodeURIComponent(id)}`, 'PATCH', body)
}

/** E-09: DELETE /api/cognitive/datasources/{id} — delete datasource */
export function deleteDatasource(id: string): Promise<BackendResult<DatasourceDeleteResponse>> {
  return requestJsonWithMethod<DatasourceDeleteResponse>(`/api/cognitive/datasources/${encodeURIComponent(id)}`, 'DELETE')
}

/** E-10: POST /api/cognitive/datasources/{id}/field-mapping — batch map fields */
export function createFieldMapping(id: string, body: FieldMappingRequest): Promise<BackendResult<FieldMappingResponse>> {
  return requestJsonWithBody<FieldMappingResponse>(`/api/cognitive/datasources/${encodeURIComponent(id)}/field-mapping`, body)
}

/** E-11: DELETE /api/cognitive/datasources/{id}/field-mapping — batch unmap fields */
export function deleteFieldMapping(id: string, body: FieldUnmappingRequest): Promise<BackendResult<FieldUnmappingResponse>> {
  return requestJsonWithMethod<FieldUnmappingResponse>(`/api/cognitive/datasources/${encodeURIComponent(id)}/field-mapping`, 'DELETE', body)
}

/** E-12: GET /api/cognitive/datasources/{id}/mapping-targets — available mapping targets */
export function getMappingTargets(id: string, keyword?: string): Promise<BackendResult<MappingTargetsResponse>> {
  const query = keyword ? `?keyword=${encodeURIComponent(keyword)}` : ''
  return requestJson<MappingTargetsResponse>(`/api/cognitive/datasources/${encodeURIComponent(id)}/mapping-targets${query}`)
}

/** T-007: GET /api/cognitive/data-supply/draft-assets */
export function getDataSupplyDraftAssets(status = 'pending_source_binding'): Promise<BackendResult<DataSupplyDraftAssetsResponse>> {
  return requestJson<DataSupplyDraftAssetsResponse>(`/api/cognitive/data-supply/draft-assets?status=${encodeURIComponent(status)}`)
}

/** T-007: POST /api/cognitive/data-supply/import-jobs */
export async function createDataSupplyImportJob(files: File[]): Promise<BackendResult<DataSupplyImportJobResponse>> {
  try {
    const formData = new FormData()
    files.forEach(file => formData.append('files', file))
    const response = await cognitiveFetch('/api/cognitive/data-supply/import-jobs', {
      method: 'POST',
      headers: { Accept: 'application/json' },
      body: formData
    })

    if (response.status === 413) return { state: BackendStateEnum.Error, data: null, message: '文件大小超过限制', status: response.status }
    if (response.status === 422) return { state: BackendStateEnum.Error, data: null, message: '无法识别文件格式', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: '/api/cognitive/data-supply/import-jobs is not implemented', status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `import job failed with ${response.status}`, status: response.status }

    const data = (await response.json()) as DataSupplyImportJobResponse
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** T-007: POST /api/cognitive/data-supply/draft-assets/{id}/bind-source */
export function bindDataSupplyDraftSource(id: string, body: DataSupplyBindSourceRequest): Promise<BackendResult<DataSupplyBindSourceResponse>> {
  return requestJsonWithBody<DataSupplyBindSourceResponse>(`/api/cognitive/data-supply/draft-assets/${encodeURIComponent(id)}/bind-source`, body)
}

/** T-007: POST /api/cognitive/data-supply/draft-assets/{id}/confirm-import */
export function confirmDataSupplyDraftImport(id: string, body: DataSupplyConfirmImportRequest): Promise<BackendResult<DataSupplyConfirmImportResponse>> {
  return requestJsonWithBody<DataSupplyConfirmImportResponse>(`/api/cognitive/data-supply/draft-assets/${encodeURIComponent(id)}/confirm-import`, body)
}

// --- T-001 semantic annotation APIs ---

export function updateEntityTypeSemantics(entityType: string, body: EntityTypeSemanticUpdateRequest): Promise<BackendResult<SemanticUpdateResponse>> {
  return requestJsonWithMethod<SemanticUpdateResponse>(`/api/cognitive/entity-types/${encodeURIComponent(entityType)}`, 'PATCH', body)
}

export function updatePropertySemantics(entityType: string, propertyKey: string, body: PropertySemanticUpdateRequest): Promise<BackendResult<SemanticUpdateResponse>> {
  return requestJsonWithMethod<SemanticUpdateResponse>(`/api/cognitive/entity-types/${encodeURIComponent(entityType)}/properties/${encodeURIComponent(propertyKey)}`, 'PATCH', body)
}

export function createRelation(body: RelationCreateRequest): Promise<BackendResult<RelationCreateResponse>> {
  return requestJsonWithBody<RelationCreateResponse>('/api/cognitive/relations', body)
}

export function updateRelationSemantics(relationId: string, body: RelationSemanticUpdateRequest): Promise<BackendResult<SemanticUpdateResponse>> {
  return requestJsonWithMethod<SemanticUpdateResponse>(`/api/cognitive/relations/${encodeURIComponent(relationId)}`, 'PATCH', body)
}

// --- T-005E: Vocabulary / Term APIs ---

/** Unwrap { items: T[] } envelope from vocabulary endpoints */
async function requestJsonItems<T>(path: string): Promise<BackendResult<T[]>> {
  const result = await requestJson<{ items: T[] | null }>(path)
  return { ...result, data: result.data?.items ?? [] }
}

/** V-01: GET /api/cognitive/vocabulary/summary */
export function getVocabularySummary(): Promise<BackendResult<VocabularySummaryItem[]>> {
  return requestJsonItems<VocabularySummaryItem>('/api/cognitive/vocabulary/summary')
}

/** V-02: GET /api/cognitive/vocabulary?kind={kind} — generic vocabulary query */
export function getVocabularyByKind(kind: string): Promise<BackendResult<unknown[]>> {
  return requestJsonItems<unknown>(`/api/cognitive/vocabulary?kind=${encodeURIComponent(kind)}`)
}

/** V-03: GET /api/cognitive/terms */
export function getGlossaryTerms(): Promise<BackendResult<GlossaryTermContract[]>> {
  return requestJsonItems<GlossaryTermContract>('/api/cognitive/terms')
}

/** V-04: POST /api/cognitive/terms */
export function createGlossaryTerm(body: GlossaryTermCreateRequest): Promise<BackendResult<GlossaryTermContract>> {
  return requestJsonWithBody<GlossaryTermContract>('/api/cognitive/terms', body)
}

/** V-05: PATCH /api/cognitive/terms/{id} */
export function updateGlossaryTerm(id: string, body: Partial<GlossaryTermCreateRequest>): Promise<BackendResult<GlossaryTermContract>> {
  return requestJsonWithMethod<GlossaryTermContract>(`/api/cognitive/terms/${encodeURIComponent(id)}`, 'PATCH', body)
}

/** V-06: POST /api/cognitive/terms/polish */
export function polishGlossaryTerm(body: GlossaryTermPolishRequest): Promise<BackendResult<GlossaryTermPolishResponse>> {
  return requestJsonWithBody<GlossaryTermPolishResponse>('/api/cognitive/terms/polish', body)
}

/** V-07: GET /api/cognitive/business-domains */
export function getBusinessDomains(): Promise<BackendResult<BusinessDomainContract[]>> {
  return requestJsonItems<BusinessDomainContract>('/api/cognitive/business-domains')
}

/** V-08: POST /api/cognitive/business-domains */
export function createBusinessDomain(body: BusinessDomainCreateRequest): Promise<BackendResult<BusinessDomainContract>> {
  return requestJsonWithBody<BusinessDomainContract>('/api/cognitive/business-domains', body)
}

/** V-09: GET /api/cognitive/vocabulary?kind=alias */
export function getDomainModelAliases(): Promise<BackendResult<DomainModelAliasEntity[]>> {
  return requestJsonItems<DomainModelAliasEntity>('/api/cognitive/vocabulary?kind=alias')
}

/** V-10: GET /api/cognitive/vocabulary?kind=sys_meta */
export function getSysMetaGlossary(): Promise<BackendResult<SysMetaGlossaryContract[]>> {
  return requestJsonItems<SysMetaGlossaryContract>('/api/cognitive/vocabulary?kind=sys_meta')
}

/** V-11: GET /api/cognitive/vocabulary?kind=operation */
export function getOperationKeys(): Promise<BackendResult<OperationKeyContract[]>> {
  return requestJsonItems<OperationKeyContract>('/api/cognitive/vocabulary?kind=operation')
}

// --- T-011: AI Foundation APIs ---

/** F-01: GET /api/cognitive/ai-foundation/summary */
export function getAiFoundationSummary(): Promise<BackendResult<AiFoundationSummaryContract>> {
  return requestJson<AiFoundationSummaryContract>('/api/cognitive/ai-foundation/summary')
}

/** F-02: GET /api/cognitive/ai-foundation/models */
export function getAiFoundationModels(): Promise<BackendResult<AiModelListContract>> {
  return requestJson<AiModelListContract>('/api/cognitive/ai-foundation/models')
}

/** F-03: GET /api/cognitive/ai-foundation/models/{id} */
export function getAiFoundationModelDetail(id: string): Promise<BackendResult<AiModelDetailContract>> {
  return requestJson<AiModelDetailContract>(`/api/cognitive/ai-foundation/models/${encodeURIComponent(id)}`)
}

/** F-04: GET /api/cognitive/ai-foundation/bindings */
export function getAiFoundationBindings(): Promise<BackendResult<AiBindingListContract>> {
  return requestJson<AiBindingListContract>('/api/cognitive/ai-foundation/bindings')
}

/** F-05: GET /api/cognitive/ai-foundation/traces/today */
export function getAiFoundationTracesToday(): Promise<BackendResult<AiTracesTodayContract>> {
  return requestJson<AiTracesTodayContract>('/api/cognitive/ai-foundation/traces/today')
}

// --- Category (分类) APIs ---

/** CAT-01: GET /api/cognitive/categories */
export function getCategoryTree(): Promise<BackendResult<CategoryTreeContract>> {
  return requestJson<CategoryTreeContract>('/api/cognitive/categories')
}

/** CAT-02: GET /api/cognitive/categories/{id} */
export function getCategoryDetail(catId: string): Promise<BackendResult<CategoryDetailContract>> {
  return requestJson<CategoryDetailContract>(`/api/cognitive/categories/${encodeURIComponent(catId)}`)
}
