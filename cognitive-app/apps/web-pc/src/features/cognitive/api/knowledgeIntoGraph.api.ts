import type {
  BackendResult,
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
import { BackendStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

const BASE = '/api/ingest'

export function getKnowledgeIntoGraphTasks(): Promise<BackendResult<KnowledgeIntoGraphTaskListContract>> {
  return requestJson<KnowledgeIntoGraphTaskListContract>(`${BASE}/tasks`)
}

export function getKnowledgeIntoGraphTask(taskId: string): Promise<BackendResult<KnowledgeIntoGraphTaskContract>> {
  return requestJson<KnowledgeIntoGraphTaskContract>(`${BASE}/tasks/${encodeURIComponent(taskId)}`)
}

export function getKnowledgeIntoGraphInboxFiles(): Promise<BackendResult<KnowledgeIntoGraphInboxFilesContract>> {
  return requestJson<KnowledgeIntoGraphInboxFilesContract>(`${BASE}/inbox-files`)
}

export function getKnowledgeIntoGraphOntologyTypes(): Promise<BackendResult<KnowledgeIntoGraphOntologyTypesContract>> {
  return requestJson<KnowledgeIntoGraphOntologyTypesContract>('/api/ontology/model-pack/active/types')
}

export function getKnowledgeIntoGraphOntologyRelations(): Promise<BackendResult<KnowledgeIntoGraphOntologyRelationsContract>> {
  return requestJson<KnowledgeIntoGraphOntologyRelationsContract>('/api/ontology/model-pack/active/relations')
}

export function getPipelineBackfills(): Promise<BackendResult<PipelineBackfillListContract>> {
  return requestJson<PipelineBackfillListContract>(`${BASE}/backfills`)
}

export function getPipelineBackfill(backfillId: string): Promise<BackendResult<PipelineBackfillContract>> {
  return requestJson<PipelineBackfillContract>(`${BASE}/backfills/${encodeURIComponent(backfillId)}`)
}

export function createPipelineBackfill(body: CreatePipelineBackfillRequest): Promise<BackendResult<PipelineBackfillContract>> {
  return mutateIngest<PipelineBackfillContract>(`${BASE}/backfills`, body)
}

export function advancePipelineBackfill(backfillId: string): Promise<BackendResult<PipelineBackfillContract>> {
  return mutateIngest<PipelineBackfillContract>(`${BASE}/backfills/${encodeURIComponent(backfillId)}/advance`, {})
}

export function retryPipelineBackfillItem(backfillId: string, itemId: string): Promise<BackendResult<PipelineBackfillContract>> {
  return mutateIngest<PipelineBackfillContract>(`${BASE}/backfills/${encodeURIComponent(backfillId)}/items/${encodeURIComponent(itemId)}/retry`, {})
}

export function cancelPipelineBackfill(backfillId: string): Promise<BackendResult<PipelineBackfillContract>> {
  return mutateIngest<PipelineBackfillContract>(`${BASE}/backfills/${encodeURIComponent(backfillId)}/cancel`, {})
}

export function reusePipelineBackfillDesign(backfillId: string, targetItemId: string, sourceItemId: string, sourceRevision?: number): Promise<BackendResult<PipelineBackfillDesignReuseContract>> {
  return mutateIngest<PipelineBackfillDesignReuseContract>(
    `${BASE}/backfills/${encodeURIComponent(backfillId)}/items/${encodeURIComponent(targetItemId)}/reuse-design`,
    { source_item_id: sourceItemId, source_revision: sourceRevision }
  )
}

export async function createKnowledgeIntoGraphTask(body: KnowledgeIntoGraphCreateTaskRequest): Promise<BackendResult<KnowledgeIntoGraphTaskContract>> {
  return mutateIngest<KnowledgeIntoGraphTaskContract>(`${BASE}/tasks`, body)
}

async function mutateIngest<T>(path: string, body: unknown): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) {
      const text = await response.text().catch(() => '')
      return { state: BackendStateEnum.Error, data: null, message: text || `${path} failed with ${response.status}`, status: response.status }
    }
    return { state: BackendStateEnum.Ready, data: (await response.json()) as T, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}
