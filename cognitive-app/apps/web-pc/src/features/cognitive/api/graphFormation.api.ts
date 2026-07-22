import type { BackendResult } from '../types'
import { BackendStateEnum } from '../types'
import { requestJson } from './businessMap.api'
import { cognitiveFetch } from './cognitiveFetch'

export interface OperatorPortContract {
  name: string
  type: string
  required?: boolean
  multiple?: boolean
}

export interface OperatorConfigFieldContract {
  key: string
  label: string
  type: 'text' | 'textarea' | 'select' | 'boolean' | 'number' | 'resource'
  required?: boolean
  default?: unknown
  options?: string[]
  placeholder?: string
  help?: string
}

export interface OperatorDescriptorContract {
  ref: string
  name: string
  kind: 'source' | 'transform' | 'mapping' | 'gate' | 'sink' | 'quarantine'
  category: string
  description: string
  implementation: string
  schema_ref: string
  profiles?: Array<'structured' | 'document'>
  inputs: OperatorPortContract[]
  outputs: OperatorPortContract[]
  config_fields?: OperatorConfigFieldContract[]
}

export interface OperatorRegistryResponse {
  items: OperatorDescriptorContract[]
  total: number
  availability?: Record<string, OperatorAvailabilityContract>
}

export interface OperatorAvailabilityContract {
  state: 'ready' | 'conditional' | 'unavailable'
  runtime_available: boolean
  sample_available: boolean
  note?: string
}

export interface PipelinePositionContract {
  x: number
  y: number
}

export interface PipelineNodeContract {
  id: string
  operator_ref: string
  config: Record<string, unknown>
  position: PipelinePositionContract
}

export interface PipelineEdgeEndpointContract {
  node: string
  port: string
}

export interface PipelineEdgeContract {
  id: string
  from: PipelineEdgeEndpointContract
  to: PipelineEdgeEndpointContract
}

export interface PipelineDefinitionContract {
  api_version: 'cognitive.pipeline/v1'
  kind: 'PipelineDefinition'
  metadata: {
    id: string
    name: string
    revision: number
    status: 'draft' | 'published'
    derived_from?: string
  }
  spec: {
    profile?: 'structured' | 'document'
    target: {
      kind: 'entity' | 'relation'
      ref: string
	  domain?: string
      model_version?: string
    }
    targets?: Array<{
      kind: 'entity' | 'relation'
      ref: string
      domain?: string
      model_version?: string
    }>
    supporting_targets?: Array<{
      kind: 'entity' | 'relation'
      ref: string
      domain?: string
      model_version?: string
    }>
    nodes: PipelineNodeContract[]
    edges: PipelineEdgeContract[]
  }
}

export interface PipelineValidationIssueContract {
  code: string
  severity: 'error' | 'warning'
  path: string
  message: string
}

export interface PipelineValidationContract {
  valid: boolean
  issues: PipelineValidationIssueContract[]
}

export interface PipelineSaveResponse {
  definition: PipelineDefinitionContract
  validation: PipelineValidationContract
}

export interface PipelineExecutionPlanContract {
  definition_id: string
  revision: number
  stages: Array<{
    index: number
    nodes: Array<{
      node: PipelineNodeContract
      descriptor: OperatorDescriptorContract
    }>
  }>
}

export interface PipelineVersionContract {
  id: string
  task_id: string
  tenant_id: string
  revision: number
  definition: PipelineDefinitionContract
  plan: PipelineExecutionPlanContract
  digest: string
  published_at: string
  published_by?: string
}

export interface PipelinePublishResponse {
  definition: PipelineDefinitionContract
  validation: PipelineValidationContract
  version?: PipelineVersionContract
}

export interface PipelineVersionsResponse {
  items: PipelineVersionContract[]
  total: number
}

export interface PipelineSampleNodeResultContract {
  node_id: string
  operator_ref: string
  status: 'success' | 'failed'
  input_rows: number
  output_rows: Record<string, number>
  preview_port?: string
  preview?: Array<Record<string, unknown>>
  diagnostics?: {
    total_rows: number
    page_count?: number
    page_start?: number
    page_end?: number
    evidence_rows?: number
    issue_rows?: number
    block_kinds?: Record<string, number>
    ocr_statuses?: Record<string, number>
    ocr_providers?: Record<string, number>
    candidate_kinds?: Record<string, number>
    redacted_fields?: string[]
  }
  duration_ms: number
  error_message?: string
}

export interface PipelineSampleRunContract {
  id: string
  task_id: string
  revision: number
  result: {
    status: 'success' | 'failed'
    revision: number
    sample_size: number
    started_at: string
    finished_at: string
    duration_ms: number
    nodes: PipelineSampleNodeResultContract[]
    issues: string[]
  }
}

export interface GraphFormationRunsResponse {
  items: PipelineSampleRunContract[]
  total: number
}

export interface PipelineSampleRunResponse {
  validation: PipelineValidationContract
  run?: PipelineSampleRunContract
}

export type PipelineProductionRunStatus = 'pending' | 'running' | 'awaiting_write_grant' | 'succeeded' | 'failed' | 'cancelled'

export interface PipelineArtifactRefContract {
  uri: string
  type: string
  digest: string
  count?: number
  metadata?: Record<string, unknown>
}

export interface PipelineRuntimeNodeResultContract {
  node_id: string
  operator_ref: string
  implementation: string
  status: PipelineProductionRunStatus
  started_at: string
  finished_at?: string
  duration_ms: number
  outputs?: Record<string, PipelineArtifactRefContract[]>
  error_message?: string
}

export interface PipelineProductionRunContract {
  id: string
  task_id: string
  version_id: string
  revision: number
  version_digest: string
  triggered_by?: string
  attempts: number
  status: PipelineProductionRunStatus
  write_grant?: {
    approved: boolean
    approved_by: string
    approved_at: string
    version_digest: string
    selection_digest?: string
  }
  result: {
    status: PipelineProductionRunStatus
    started_at: string
    finished_at?: string
    duration_ms: number
    current_node?: string
    nodes: PipelineRuntimeNodeResultContract[]
    checkpoint: {
      run_id: string
      version_digest: string
      completed_nodes: string[]
      outputs: Record<string, PipelineArtifactRefContract[]>
      updated_at: string
    }
    issues: string[]
  }
  created_at: string
  updated_at: string
}

export interface PipelineProductionRunsResponse {
  items: PipelineProductionRunContract[]
  total: number
}

export interface PipelineCandidateDecisionContract {
	event_id: string
  verdict: 'confirmed' | 'rejected'
  reason?: string
  decided_by: string
  decided_at: string
}

export interface PipelineCandidateDecisionInputContract {
  candidate_id: string
  verdict: 'confirmed' | 'rejected'
  reason?: string
}

export interface PipelineCandidateDecisionEventContract extends PipelineCandidateDecisionContract {
	candidate_id: string
	previous_verdict?: 'confirmed' | 'rejected'
}

export interface PipelineCandidateWriteReceiptContract {
	kind: 'entity' | 'relation'
	object_id?: string
	relation_id?: string
	run_id: string
	candidate_id: string
	review_event_id?: string
	selection_digest?: string
	approved_by: string
	source_ref: string
}

export interface PipelineReviewCandidateContract {
  id: string
  target_kind: 'entity' | 'relation'
  target_ref: string
  properties: Record<string, unknown>
  from_entity_id?: string
  to_entity_id?: string
  confidence: number
  source_ref: string
  evidence_span?: string
  quality_issue?: string
  decision?: PipelineCandidateDecisionContract
	history?: PipelineCandidateDecisionEventContract[]
	write_receipt?: PipelineCandidateWriteReceiptContract
}

export interface PipelineRunReviewContract {
  run_id: string
  task_id: string
  requires_review: boolean
  ready_for_write: boolean
  pending: number
  confirmed: number
  rejected: number
  quality_issues: number
  items: PipelineReviewCandidateContract[]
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

// FieldMapTable 仍作为映射字段的专用投影组件保留；通用节点编辑器以 config 字段承载它。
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

async function requestPipelineJson<T>(path: string, init: RequestInit): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      ...init,
      headers: { Accept: 'application/json', 'Content-Type': 'application/json', ...init.headers }
    })
    if (response.status === 204) return { state: BackendStateEnum.Empty, data: null, message: 'empty response', status: response.status }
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

export function getOperatorRegistry(): Promise<BackendResult<OperatorRegistryResponse>> {
  return requestJson<OperatorRegistryResponse>('/api/ingest/operator-registry')
}

export function getGraphFormationConfig(taskId: string): Promise<BackendResult<PipelineDefinitionContract>> {
  return requestJson<PipelineDefinitionContract>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline`)
}

export function saveGraphFormationConfig(taskId: string, definition: PipelineDefinitionContract, baseRevision: number): Promise<BackendResult<PipelineSaveResponse>> {
  return requestPipelineJson<PipelineSaveResponse>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline`, {
    method: 'PUT',
    body: JSON.stringify({ definition, base_revision: baseRevision })
  })
}

export function validateGraphFormationConfig(taskId: string, definition: PipelineDefinitionContract): Promise<BackendResult<PipelineValidationContract>> {
  return requestPipelineJson<PipelineValidationContract>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/validate`, {
    method: 'POST',
    body: JSON.stringify({ definition })
  })
}

export function publishGraphFormationConfig(taskId: string, revision: number): Promise<BackendResult<PipelinePublishResponse>> {
  return requestPipelineJson<PipelinePublishResponse>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/publish`, {
    method: 'POST',
    body: JSON.stringify({ revision })
  })
}

export function getGraphFormationVersions(taskId: string): Promise<BackendResult<PipelineVersionsResponse>> {
  return requestJson<PipelineVersionsResponse>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/versions`)
}

export function getGraphFormationRuns(taskId: string): Promise<BackendResult<GraphFormationRunsResponse>> {
  return requestJson<GraphFormationRunsResponse>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/sample-runs`)
}

export function runGraphFormationSample(taskId: string, revision: number, limit = 50): Promise<BackendResult<PipelineSampleRunResponse>> {
  return requestPipelineJson<PipelineSampleRunResponse>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/sample-runs`, {
    method: 'POST',
    body: JSON.stringify({ revision, limit })
  })
}

export function getPipelineProductionRuns(taskId: string): Promise<BackendResult<PipelineProductionRunsResponse>> {
  return requestJson<PipelineProductionRunsResponse>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/runs`)
}

export function getPipelineRunReview(taskId: string, runId: string): Promise<BackendResult<PipelineRunReviewContract>> {
  return requestJson<PipelineRunReviewContract>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/runs/${encodeURIComponent(runId)}/review`)
}

export function decidePipelineRunCandidate(taskId: string, runId: string, candidateId: string, verdict: 'confirmed' | 'rejected', reason = ''): Promise<BackendResult<PipelineRunReviewContract>> {
  return requestPipelineJson<PipelineRunReviewContract>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/runs/${encodeURIComponent(runId)}/review/candidates/${encodeURIComponent(candidateId)}`, {
    method: 'POST',
    body: JSON.stringify({ verdict, reason })
  })
}

export function decidePipelineRunCandidates(taskId: string, runId: string, decisions: PipelineCandidateDecisionInputContract[]): Promise<BackendResult<PipelineRunReviewContract>> {
  return requestPipelineJson<PipelineRunReviewContract>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/runs/${encodeURIComponent(runId)}/review/candidates`, {
    method: 'POST',
    body: JSON.stringify({ decisions })
  })
}

export function startPipelineProductionRun(taskId: string, revision: number): Promise<BackendResult<PipelineProductionRunContract>> {
  return requestPipelineJson<PipelineProductionRunContract>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/runs`, {
    method: 'POST',
    body: JSON.stringify({ revision, approve_write: false })
  })
}

export function resumePipelineProductionRun(taskId: string, runId: string, approveWrite: boolean): Promise<BackendResult<PipelineProductionRunContract>> {
  return requestPipelineJson<PipelineProductionRunContract>(`/api/ingest/tasks/${encodeURIComponent(taskId)}/pipeline/runs/${encodeURIComponent(runId)}/resume`, {
    method: 'POST',
    body: JSON.stringify({ approve_write: approveWrite })
  })
}

export function getOnboardedDatasets(): Promise<BackendResult<OnboardedDatasetsResponse>> {
  return requestJson<OnboardedDatasetsResponse>('/api/cognitive/datasets?onboarded=true')
}
