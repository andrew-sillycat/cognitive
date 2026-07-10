import type { BackendResult } from '../types'
import { requestJson } from './businessMap.api'

export interface GraphFormationConfigContract {
  task_id: string
  name: string
  target_type: 'entity' | 'relation'
  target: string
  status: string
  trigger_mode: string
  sources: GraphFormationSource[]
  operators: GraphFormationOperator[]
  edges: GraphFormationEdge[]
  field_map: FieldMapEntry[]
  join_keys: JoinKeyPair[]
  load_strategy: string
}

export interface GraphFormationSource {
  id: string
  name: string
  type: string
  table_name: string
  row_count: number
  last_sync: string
  health: string
}

export interface GraphFormationOperator {
  id: string
  type: 'extract' | 'join' | 'filter' | 'dedup' | 'map' | 'load'
  config: Record<string, unknown>
}

export interface GraphFormationEdge {
  from: string
  to: string
  style: 'flow' | 'merge'
}

export interface FieldMapEntry {
  source_field: string
  target_property: string
  type: string
  enum_values: string[] | null
  required: boolean
  status: 'ok' | 'ai_pending' | 'blind_spot'
  preview_before: string
  preview_after: string
  enum_normalization: { from: string; to: string }[] | null
}

export interface JoinKeyPair {
  source_a_field: string
  source_b_field: string
  join_type: 'inner' | 'left' | 'right' | 'full'
}

export interface GraphFormationRunContract {
  id: string
  started_at: string
  status: 'success' | 'failed' | 'running' | 'queued'
  description: string
  duration_ms: number
}

export interface GraphFormationRunsResponse {
  items: GraphFormationRunContract[]
}

export interface OnboardedDataset {
  id: string
  name: string
  type: string
  row_count: number
  onboarded: boolean
}

export interface OnboardedDatasetsResponse {
  items: OnboardedDataset[]
}

export function getGraphFormationConfig(taskId: string): Promise<BackendResult<GraphFormationConfigContract>> {
  return requestJson<GraphFormationConfigContract>(`/api/cognitive/graph-formation/tasks/${encodeURIComponent(taskId)}/config`)
}

export function getGraphFormationRuns(taskId: string): Promise<BackendResult<GraphFormationRunsResponse>> {
  return requestJson<GraphFormationRunsResponse>(`/api/cognitive/graph-formation/tasks/${encodeURIComponent(taskId)}/runs`)
}

export function getOnboardedDatasets(): Promise<BackendResult<OnboardedDatasetsResponse>> {
  return requestJson<OnboardedDatasetsResponse>('/api/cognitive/datasets?onboarded=true')
}
