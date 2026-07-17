import type {
  BackendResult,
  KnowledgeIntoGraphInboxFilesContract,
  KnowledgeIntoGraphTaskContract,
  KnowledgeIntoGraphTaskListContract
} from '../types'
import { requestJson } from './businessMap.api'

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

export function getKnowledgeIntoGraphOntologyTypes(): Promise<BackendResult<unknown>> {
  return requestJson<unknown>('/api/ontology/model-pack/active/types')
}

export function getKnowledgeIntoGraphOntologyRelations(): Promise<BackendResult<unknown>> {
  return requestJson<unknown>('/api/ontology/model-pack/active/relations')
}
