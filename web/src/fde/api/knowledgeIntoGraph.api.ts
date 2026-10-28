import type {
  ServiceResult,
  CreatePipelineBackfillRequest,
  KnowledgeIntoGraphCreateTaskRequest,
  KnowledgeIntoGraphInboxFilesContract,
  KnowledgeIntoGraphOntologyRelationsContract,
  KnowledgeIntoGraphOntologyTypesContract,
  KnowledgeIntoGraphTaskContract,
  KnowledgeIntoGraphTaskListContract,
  PipelineBackfillContract,
  PipelineBackfillDesignReuseContract,
  PipelineBackfillListContract
} from '../types'
import { requestJson } from './businessMap.api'
import { ServiceStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

const BASE = '/api/ingest'

export function getKnowledgeIntoGraphTasks(): Promise<ServiceResult<KnowledgeIntoGraphTaskListContract>> {
  return requestJson<KnowledgeIntoGraphTaskListContract>(`${BASE}/tasks`)
}

export function getKnowledgeIntoGraphTask(taskId: string): Promise<ServiceResult<KnowledgeIntoGraphTaskContract>> {
  return requestJson<KnowledgeIntoGraphTaskContract>(`${BASE}/tasks/${encodeURIComponent(taskId)}`)
}

export function getKnowledgeIntoGraphInboxFiles(): Promise<ServiceResult<KnowledgeIntoGraphInboxFilesContract>> {
  return requestJson<KnowledgeIntoGraphInboxFilesContract>(`${BASE}/inbox-files`)
}

export function getKnowledgeIntoGraphOntologyTypes(): Promise<ServiceResult<KnowledgeIntoGraphOntologyTypesContract>> {
  return requestJson<KnowledgeIntoGraphOntologyTypesContract>('/api/ontology/model-pack/active/types')
}

export function getKnowledgeIntoGraphOntologyRelations(): Promise<ServiceResult<KnowledgeIntoGraphOntologyRelationsContract>> {
  return requestJson<KnowledgeIntoGraphOntologyRelationsContract>('/api/ontology/model-pack/active/relations')
}

export function getPipelineBackfills(): Promise<ServiceResult<PipelineBackfillListContract>> {
  return requestJson<PipelineBackfillListContract>(`${BASE}/backfills`)
}

export function getPipelineBackfill(backfillId: string): Promise<ServiceResult<PipelineBackfillContract>> {
  return requestJson<PipelineBackfillContract>(`${BASE}/backfills/${encodeURIComponent(backfillId)}`)
}

export function createPipelineBackfill(body: CreatePipelineBackfillRequest): Promise<ServiceResult<PipelineBackfillContract>> {
  return mutateIngest<PipelineBackfillContract>(`${BASE}/backfills`, body)
}

export function advancePipelineBackfill(backfillId: string): Promise<ServiceResult<PipelineBackfillContract>> {
  return mutateIngest<PipelineBackfillContract>(`${BASE}/backfills/${encodeURIComponent(backfillId)}/advance`, {})
}

export function retryPipelineBackfillItem(backfillId: string, itemId: string): Promise<ServiceResult<PipelineBackfillContract>> {
  return mutateIngest<PipelineBackfillContract>(`${BASE}/backfills/${encodeURIComponent(backfillId)}/items/${encodeURIComponent(itemId)}/retry`, {})
}

export function cancelPipelineBackfill(backfillId: string): Promise<ServiceResult<PipelineBackfillContract>> {
  return mutateIngest<PipelineBackfillContract>(`${BASE}/backfills/${encodeURIComponent(backfillId)}/cancel`, {})
}

export function reusePipelineBackfillDesign(backfillId: string, targetItemId: string, sourceItemId: string, sourceRevision?: number): Promise<ServiceResult<PipelineBackfillDesignReuseContract>> {
  return mutateIngest<PipelineBackfillDesignReuseContract>(
    `${BASE}/backfills/${encodeURIComponent(backfillId)}/items/${encodeURIComponent(targetItemId)}/reuse-design`,
    { source_item_id: sourceItemId, source_revision: sourceRevision }
  )
}

export async function createKnowledgeIntoGraphTask(body: KnowledgeIntoGraphCreateTaskRequest): Promise<ServiceResult<KnowledgeIntoGraphTaskContract>> {
  return mutateIngest<KnowledgeIntoGraphTaskContract>(`${BASE}/tasks`, body)
}

async function mutateIngest<T>(path: string, body: unknown): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) {
      const text = await response.text().catch(() => '')
      return { state: ServiceStateEnum.Error, data: null, message: text || `${path} failed with ${response.status}`, status: response.status }
    }
    return { state: ServiceStateEnum.Ready, data: (await response.json()) as T, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}
