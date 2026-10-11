import type { ServiceResult } from '../types'
import { ServiceStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

export interface FactoryWorkspaceRecord {
  id: string
  name: string
  description?: string
  status?: string
  meta?: string
}

export interface FactoryAgentProfile {
  id: string
  name: string
  description?: string
  model?: string
  status: 'draft' | 'active' | 'disabled' | string
  journey_refs?: string[]
  allowed_action_ids?: string[]
  object_scopes?: string[]
  risk_ceiling: 'low' | 'medium' | 'high' | 'critical' | string
  revision: string
  updated_by?: string
  updated_at: string
}

export interface FactoryAgentProfileRequest {
  id?: string
  name: string
  description?: string
  model?: string
  status?: 'draft' | 'active' | 'disabled' | string
  journey_refs?: string[]
  allowed_action_ids?: string[]
  object_scopes?: string[]
  risk_ceiling?: 'low' | 'medium' | 'high' | 'critical' | string
}

export interface FactorySourceEvidence {
  id: string
  source_ref: string
  locator?: string
  excerpt?: string
  digest?: string
  media_type?: string
  created_by?: string
  created_at: string
}

export interface FactoryRepositoryStatus {
  provider: string
  configured: boolean
  base_url?: string
  owner?: string
  repository?: string
  branch?: string
}

export interface FactoryDatasetCatalogItem {
  id: string
  data_source_id: string
  name: string
  kind: string
  status: string
  row_count: number
  field_count: number
  sample_count: number
  evaluation_case_count: number
  revision?: string
  digest?: string
  updated_at?: string
}

export interface FactoryDatasetCatalogResponse {
  items: FactoryDatasetCatalogItem[]
  total: number
  page: number
  page_size: number
}

export interface FactoryDatasetField {
  name: string
  type: string
  suggested_role?: string
  mapped_to?: string
  sample?: string
  semantic_tag?: string
  confidence?: number
}

export interface FactoryDatasetDetail extends FactoryDatasetCatalogItem {
  schema: { fields: FactoryDatasetField[]; error_reason?: string }
  rows?: Array<Record<string, string>>
  provenance?: { datasource_id?: string; kind?: string; acquired_at?: string; blob_ref?: string }
  usage_tags?: string[]
  source_mtime?: string
  source_size?: number
}

export interface FactoryValidationCheck {
  key: string
  label: string
  state: 'passed' | 'warning' | 'failed'
  detail: string
}

export interface FactoryValidationStep {
  id: string
  title: string
  kind: string
  state: string
  detail: string
  external_write: boolean
}

export interface FactoryValidationComparison {
  id: string
  title: string
  before: string
  after: string
  changed: boolean
  detail: string
}

export interface FactoryValidationCaseResult {
  case_id: string
  logic_id: string
  expected?: string
  actual: string
  state: 'passed' | 'failed' | 'review'
  detail: string
}

export interface FactoryValidationEvaluation {
  total: number
  passed: number
  failed: number
  review: number
  results: FactoryValidationCaseResult[]
}

export interface FactoryValidationResponse {
  workspace_id: string
  revision: string
  draft_digest?: string
  mode: 'eval' | 'simulation' | 'what-if'
  status: 'passed' | 'warning' | 'failed'
  candidate_count: number
  dataset_id?: string
  dataset_revision?: string
  dataset_digest?: string
  read_only: boolean
  steps?: FactoryValidationStep[]
  comparisons?: FactoryValidationComparison[]
  evaluation?: FactoryValidationEvaluation
  checked_at: string
  checks: FactoryValidationCheck[]
}

export interface FactoryValidationCase {
  id: string
  input?: string
  facts?: Record<string, string>
  expected_status?: Record<string, string>
}

export interface FactoryDiffItem {
  id: string
  title: string
  kind: string
  status: 'added' | 'changed' | 'removed'
  state?: string
  source?: string
  detail: string
  before?: Record<string, unknown>
  after?: Record<string, unknown>
}

export interface FactoryDiffResponse {
  workspace_id: string
  base_release_id?: string
  target_release_id?: string
  base_commit_id?: string
  target_commit_id?: string
  base_revision?: string
  revision: string
  added: number
  changed: number
  removed: number
  items: FactoryDiffItem[]
}

export interface FactoryCommitRecord {
  commit_id: string
  workspace_id: string
  branch: string
  parent_commit_id?: string
  message: string
  actor?: string
  revision: string
  digest: string
  candidate_count: number
  repository_commit?: string
  created_at: string
}

export interface FactoryMergeConflict {
  candidate_id: string
  reason: string
  base?: Record<string, unknown>
  ours?: Record<string, unknown>
  theirs?: Record<string, unknown>
}

export interface FactoryMergeResponse {
  workspace_id: string
  base_commit_id: string
  ours_commit_id: string
  theirs_commit_id: string
  status: 'clean' | 'conflicted' | string
  applied: boolean
  applied_at?: string
  actor?: string
  merged_candidates?: Array<Record<string, unknown>>
  conflicts?: FactoryMergeConflict[]
}

export interface FactoryReleaseResponse {
  release_id: string
  workspace_id: string
  environment: string
  revision: string
  digest: string
  candidate_count: number
  published_at: string
  repository_commit?: string
  repository_path?: string
  owner?: string
  acceptance_criteria?: string[]
  builder_invocation_id?: string
  runtime_binding: {
    release_id: string
    environment: string
    pack_id?: string
    pack_version?: string
  }
}

export interface FactoryReleaseRecord {
  release_id: string
  workspace_id: string
  workspace_name: string
  environment: string
  revision: string
  digest: string
  candidate_count: number
  published_at: string
  repository_commit?: string
  owner?: string
  acceptance_criteria?: string[]
  builder_invocation_id?: string
  runtime_binding: {
    release_id: string
    environment: string
    pack_id?: string
    pack_version?: string
  }
}

export interface FactoryDeploymentResponse {
  workspace_id: string
  release_id: string
  environment: string
  manifest_environment: string
  status: string
  deployed_at: string
}

export interface FactoryDeploymentRecord {
  workspace_id: string
  workspace_name: string
  release_id: string
  environment: string
  manifest_environment: string
  status: string
  actor?: string
  deployed_at: string
}

export interface FactoryRollbackResponse {
  workspace_id: string
  environment: string
  previous_release_id?: string
  release_id: string
  status: string
  rolled_back_at: string
}

export interface FactorySemanticNode {
  id: string
  title: string
  kind: string
  state: string
  source?: string
  confidence?: number
}

export interface FactorySemanticEdge {
  id: string
  from: string
  to: string
  label: string
}

export interface FactorySemanticProjection {
  workspace_id: string
  revision: string
  nodes: FactorySemanticNode[]
  edges: FactorySemanticEdge[]
  sources: string[]
}

export interface FactoryArtifactRecord {
  artifact_id: string
  workspace_id: string
  release_id: string
  task_id?: string
  format: 'html' | 'ppt' | 'pptx' | string
  title: string
  uri: string
  digest?: string
  evidence_id?: string
  created_at: string
}

export interface FactoryRuntimeFeedbackRequest {
  release_id: string
  task_id?: string
  category: string
  detail: string
  actor?: string
}

export interface FactoryRuntimeFeedback {
  feedback_id: string
  workspace_id: string
  release_id: string
  task_id?: string
  build_task_id?: string
  category: string
  detail: string
  actor?: string
  status: string
  created_at: string
}

export interface FactoryBuildTask {
  build_task_id: string
  workspace_id: string
  feedback_id: string
  release_id: string
  category: string
  title: string
  detail: string
  status: string
  created_at: string
}

export interface FactoryRuntimeEvidence {
  evidence_id: string
  kind: string
  summary: string
  source_ref?: string
  verified: boolean
  created_at: string
}

export interface FactoryRuntimeActionProposal {
  action_id: string
  title: string
  target_object_ref?: string
  guard_status: string
  risk?: string
  external_write: boolean
  status: string
  idempotency_key?: string
}

export interface FactoryRuntimeActionReceipt {
  receipt_id: string
  action_id: string
  decision: string
  status: string
  actor?: string
  note?: string
  created_at: string
}

export interface FactoryRuntimeExecutionReceipt {
  receipt_id: string
  action_id: string
  idempotency_key?: string
  attempts?: number
  status: string
  external_ref?: string
  error?: string
  created_at: string
}

export interface FactoryRuntimeRunEvent {
  event_id: string
  type: string
  summary: string
  evidence_id?: string
  created_at: string
}

export interface FactoryRuntimeRunRecord {
  run_id: string
  workspace_id: string
  workspace_name: string
  release_id: string
  release_digest: string
  environment: string
  journey_id: string
  agent_id?: string
  agent_revision?: string
  journey_state: string
  journey_stage: string
  status: string
  shadow: boolean
  input?: string
  actor?: string
  events: FactoryRuntimeRunEvent[]
  evidence: FactoryRuntimeEvidence[]
  action_proposals: FactoryRuntimeActionProposal[]
  action_receipts?: FactoryRuntimeActionReceipt[]
  execution_receipts?: FactoryRuntimeExecutionReceipt[]
  created_at: string
  completed_at?: string
}

export interface FactoryShadowDifference {
  key: string
  baseline?: string
  candidate?: string
  changed: boolean
  detail: string
}

export interface FactoryShadowRunRecord {
  shadow_run_id: string
  workspace_id: string
  environment: string
  baseline_release_id: string
  candidate_release_id: string
  baseline_digest: string
  candidate_digest: string
  baseline_run_id: string
  candidate_run_id: string
  input?: string
  status: string
  read_only: boolean
  differences: FactoryShadowDifference[]
  evidence: FactoryRuntimeEvidence[]
  created_at: string
}

export interface FactoryShadowSample {
  index: number
  input: string
  shadow_run_id: string
  status: string
  differences: FactoryShadowDifference[]
}

export interface FactoryShadowBatchRecord {
  batch_id: string
  workspace_id: string
  environment: string
  baseline_release_id: string
  candidate_release_id: string
  sample_count: number
  changed_sample_count: number
  samples: FactoryShadowSample[]
  evidence: FactoryRuntimeEvidence[]
  created_at: string
}

export interface FactoryShadowBatchAssessment {
  assessment_id: string
  batch_id: string
  workspace_id: string
  candidate_release_id: string
  sample_count: number
  changed_sample_count: number
  changed_ratio: number
  max_changed_ratio: number
  max_changed_samples?: number
  status: string
  detail: string
  feedback_id?: string
  created_at: string
}

export interface FactoryReviewEvent {
  action: string
  actor?: string
  note?: string
  revision: string
  draft_digest: string
  at: string
}

export interface FactoryReviewState {
  workspace_id: string
  status: 'draft' | 'pending' | 'approved' | 'rejected' | string
  revision?: string
  draft_digest?: string
  current_revision?: string
  current_draft_digest?: string
  stale: boolean
  actor?: string
  note?: string
  updated_at?: string
  history: FactoryReviewEvent[]
}

interface WorkspaceCognitionResponse {
  cognitions: Array<{ workspace_id: string; target_kind: string; target_id: string; key: string; value: string }>
}

export interface FactoryWorkspaceSourcesResponse {
  sources: string[]
}

export interface FactoryRuntimeTask {
  task_id: string
  title: string
  status: string
  created_at?: string
  updated_at?: string
  source?: { text?: string; received_at?: string }
  routing_chain?: Array<{ dept_name?: string; approvers?: Array<{ status?: string; name?: string; person_id?: string }> }>
}

export interface FactoryRuntimeTrace {
  task: FactoryRuntimeTask & { run_id?: string }
  rule_traces: Array<{ trace_id?: string; rule_name?: string; status?: string; reason?: string; occurred_at?: string }>
  action_logs: Array<{ log_id?: string; action_name?: string; status?: string; verdict?: string; reason?: string; occurred_at?: string }>
}

export interface FactoryWorkspaceJourneyEvent {
  id: string
  type: string
  note?: string
  evidence_ref?: string
  created_at: string
}

export interface FactoryWorkspaceJourney {
  journey_id: string
  definition_id: string
  workspace_id: string
  state: string
  stage_label: string
  progress: number
  blocked: string[]
  next_actions: string[]
  revision?: string
  events: FactoryWorkspaceJourneyEvent[]
}

export interface FactorySemanticBuilderCandidate {
  id: string
  title: string
  kind: string
  reason?: string
  source: string
  confidence: number
  impact?: string
  state: 'pending' | 'accepted' | 'rejected' | string
  origin: 'ai' | 'human' | string
  evidence_refs?: string[]
  payload?: Record<string, unknown>
}

export interface FactorySemanticBuilderEvidence {
  id: string
  source_ref: string
  locator?: string
  excerpt?: string
  digest?: string
}

export interface FactorySemanticBuilderResponse {
  workspace_id: string
  resolved_by: string
  invocation_id?: string
  candidates: FactorySemanticBuilderCandidate[]
  warnings?: string[]
}

export interface FactoryCopilotResponse {
  workspace_id: string
  turn_id: string
  message: string
  intent?: string
  next_actions?: string[]
  warnings?: string[]
  resolved_by: string
  evidence_refs?: string[]
}

export interface FactoryCopilotTurn {
  id: string
  workspace_id: string
  message: string
  response: string
  goal_digest?: string
  material_refs?: string[]
  evidence_refs?: string[]
  intent?: string
  next_actions?: string[]
  created_at: string
}

async function request<T>(path: string, init?: RequestInit): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, { ...init, headers: { Accept: 'application/json', ...(init?.headers || {}) } })
    if (response.status === 204) return { state: ServiceStateEnum.Empty, data: null, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }
    return { state: ServiceStateEnum.Ready, data: (await response.json()) as T, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function listFactoryWorkspaces(): Promise<ServiceResult<FactoryWorkspaceRecord[]>> {
  return request<FactoryWorkspaceRecord[]>('/api/workspace')
}

export function getFactoryRepositoryStatus(): Promise<ServiceResult<FactoryRepositoryStatus>> {
  return request<FactoryRepositoryStatus>('/api/cognitive/factory/repository')
}

export function listFactoryDatasets(status = 'parsed'): Promise<ServiceResult<FactoryDatasetCatalogResponse>> {
  const query = new URLSearchParams({ page_size: '200' })
  if (status) query.set('status', status)
  return request<FactoryDatasetCatalogResponse>(`/api/cognitive/datasets?${query.toString()}`)
}

export function getFactoryDataset(datasetId: string): Promise<ServiceResult<FactoryDatasetDetail>> {
  return request<FactoryDatasetDetail>(`/api/cognitive/datasets/${encodeURIComponent(datasetId)}`)
}

export async function importFactoryDataset(file: File, options: { name?: string; dataSourceId?: string; revision?: string } = {}): Promise<ServiceResult<FactoryDatasetDetail>> {
  try {
    const form = new FormData()
    form.append('file', file)
    if (options.name) form.append('name', options.name)
    if (options.dataSourceId) form.append('data_source_id', options.dataSourceId)
    if (options.revision) form.append('revision', options.revision)
    const response = await cognitiveFetch('/api/cognitive/datasets/import', { method: 'POST', headers: { Accept: 'application/json' }, body: form })
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `dataset import failed with ${response.status}`, status: response.status }
    return { state: ServiceStateEnum.Ready, data: (await response.json()) as FactoryDatasetDetail, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function createFactoryWorkspace(name: string, description = ''): Promise<ServiceResult<FactoryWorkspaceRecord>> {
  return request<FactoryWorkspaceRecord>('/api/workspace', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, description })
  })
}

export function listFactoryWorkspaceSources(workspaceId: string): Promise<ServiceResult<FactoryWorkspaceSourcesResponse>> {
  return request<FactoryWorkspaceSourcesResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/sources`)
}

export function addFactoryWorkspaceSource(workspaceId: string, sourceId: string): Promise<ServiceResult<null>> {
  return request<null>(`/api/workspace/${encodeURIComponent(workspaceId)}/sources`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ source_id: sourceId })
  })
}

export function removeFactoryWorkspaceSource(workspaceId: string, sourceId: string): Promise<ServiceResult<null>> {
  return request<null>(`/api/workspace/${encodeURIComponent(workspaceId)}/sources/${encodeURIComponent(sourceId)}`, { method: 'DELETE' })
}

export function getFactoryWorkspaceDraft(workspaceId: string): Promise<ServiceResult<WorkspaceCognitionResponse>> {
  return getFactoryWorkspaceCognition(workspaceId, 'draft')
}

export function getFactoryWorkspaceCognition(workspaceId: string, targetId: string): Promise<ServiceResult<WorkspaceCognitionResponse>> {
  const query = new URLSearchParams({ target_kind: 'solution', target_id: targetId })
  return request<WorkspaceCognitionResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/cognition?${query}`)
}

export function saveFactoryWorkspaceDraft(workspaceId: string, draft: unknown): Promise<ServiceResult<null>> {
  return request<null>(`/api/workspace/${encodeURIComponent(workspaceId)}/cognition`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ target_kind: 'solution', target_id: 'draft', key: 'primitive_draft', value: JSON.stringify(draft) })
  })
}

export function publishFactoryWorkspace(workspaceId: string, revision: string, environment = 'staging'): Promise<ServiceResult<FactoryReleaseResponse>> {
  return request<FactoryReleaseResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/release`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ revision, environment, actor: 'cognitive-factory-ui' })
  })
}

export function listFactoryWorkspaceReleases(workspaceId: string): Promise<ServiceResult<FactoryReleaseRecord[]>> {
  return request<FactoryReleaseRecord[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/releases`)
}

export function listFactoryWorkspaceCommits(workspaceId: string, branch = ''): Promise<ServiceResult<FactoryCommitRecord[]>> {
  const query = branch ? `?branch=${encodeURIComponent(branch)}` : ''
  return request<FactoryCommitRecord[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/commits${query}`)
}

export function commitFactoryWorkspaceDraft(workspaceId: string, body: { branch?: string; message?: string; actor?: string } = {}): Promise<ServiceResult<FactoryCommitRecord>> {
  return request<FactoryCommitRecord>(`/api/workspace/${encodeURIComponent(workspaceId)}/commits`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ branch: body.branch || 'main', message: body.message || '保存语义草稿', actor: body.actor || 'cognitive-factory-ui' })
  })
}

export function deployFactoryWorkspaceRelease(workspaceId: string, releaseId: string, environment: string): Promise<ServiceResult<FactoryDeploymentResponse>> {
  return request<FactoryDeploymentResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/deploy`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ release_id: releaseId, environment, actor: 'cognitive-factory-ui' })
  })
}

export function rollbackFactoryWorkspaceRelease(workspaceId: string, releaseId: string, environment: string): Promise<ServiceResult<FactoryRollbackResponse>> {
  return request<FactoryRollbackResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/rollback`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ release_id: releaseId, environment, actor: 'cognitive-factory-ui' })
  })
}

export function listFactoryWorkspaceDeployments(workspaceId: string): Promise<ServiceResult<FactoryDeploymentRecord[]>> {
  return request<FactoryDeploymentRecord[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/deployments`)
}

export function getFactoryWorkspaceSemantic(workspaceId: string): Promise<ServiceResult<FactorySemanticProjection>> {
  return request<FactorySemanticProjection>(`/api/workspace/${encodeURIComponent(workspaceId)}/semantic`)
}

export function listFactoryWorkspaceArtifacts(workspaceId: string): Promise<ServiceResult<FactoryArtifactRecord[]>> {
  return request<FactoryArtifactRecord[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/artifacts`)
}

export function registerFactoryWorkspaceArtifact(workspaceId: string, body: { release_id: string; task_id?: string; format: string; title: string; uri: string; digest?: string }): Promise<ServiceResult<FactoryArtifactRecord>> {
  return request<FactoryArtifactRecord>(`/api/workspace/${encodeURIComponent(workspaceId)}/artifacts`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body)
  })
}

export function submitFactoryRuntimeFeedback(workspaceId: string, body: FactoryRuntimeFeedbackRequest): Promise<ServiceResult<FactoryRuntimeFeedback>> {
  return request<FactoryRuntimeFeedback>(`/api/workspace/${encodeURIComponent(workspaceId)}/feedback`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...body, actor: body.actor || 'cognitive-factory-ui' })
  })
}

export function listFactoryWorkspaceRuns(workspaceId: string): Promise<ServiceResult<FactoryRuntimeRunRecord[]>> {
  return request<FactoryRuntimeRunRecord[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/runs`)
}

export function listFactoryWorkspaceAgents(workspaceId: string): Promise<ServiceResult<FactoryAgentProfile[]>> {
  return request<FactoryAgentProfile[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/agents`)
}

export function createFactoryWorkspaceAgent(workspaceId: string, body: FactoryAgentProfileRequest): Promise<ServiceResult<FactoryAgentProfile>> {
  return request<FactoryAgentProfile>(`/api/workspace/${encodeURIComponent(workspaceId)}/agents`, { method: 'POST', body: JSON.stringify(body) })
}

export function updateFactoryWorkspaceAgent(workspaceId: string, agentId: string, body: FactoryAgentProfileRequest): Promise<ServiceResult<FactoryAgentProfile>> {
  return request<FactoryAgentProfile>(`/api/workspace/${encodeURIComponent(workspaceId)}/agents/${encodeURIComponent(agentId)}`, { method: 'PUT', body: JSON.stringify(body) })
}

export function listFactoryWorkspaceEvidence(workspaceId: string): Promise<ServiceResult<FactorySourceEvidence[]>> {
  return request<FactorySourceEvidence[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/evidence`)
}

export function addFactoryWorkspaceEvidence(workspaceId: string, body: Omit<FactorySourceEvidence, 'id' | 'created_at'> & { id?: string }): Promise<ServiceResult<FactorySourceEvidence>> {
  return request<FactorySourceEvidence>(`/api/workspace/${encodeURIComponent(workspaceId)}/evidence`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
}

export function extractFactoryWorkspaceEvidence(workspaceId: string, body: { source_ref: string; content: string; media_type?: string; digest?: string; max_anchors?: number }): Promise<ServiceResult<FactorySourceEvidence[]>> {
  return request<FactorySourceEvidence[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/evidence/extract`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
}

export function parseFactoryWorkspaceEvidence(workspaceId: string, body: { source_ref: string; media_type: string; content_base64: string; digest?: string; max_anchors?: number }): Promise<ServiceResult<FactorySourceEvidence[]>> {
  return request<FactorySourceEvidence[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/evidence/parse`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
}

export function listFactoryWorkspaceBuildTasks(workspaceId: string): Promise<ServiceResult<FactoryBuildTask[]>> {
  return request<FactoryBuildTask[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/tasks`)
}

export function runFactoryWorkspaceRelease(workspaceId: string, body: { release_id: string; environment?: string; input?: string; actor?: string; agent_id?: string }): Promise<ServiceResult<FactoryRuntimeRunRecord>> {
  return request<FactoryRuntimeRunRecord>(`/api/workspace/${encodeURIComponent(workspaceId)}/runs`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...body, actor: body.actor || 'cognitive-factory-ui' })
  })
}

export function getFactoryWorkspaceRun(workspaceId: string, runId: string): Promise<ServiceResult<FactoryRuntimeRunRecord>> {
  return request<FactoryRuntimeRunRecord>(`/api/workspace/${encodeURIComponent(workspaceId)}/runs/${encodeURIComponent(runId)}`)
}

export function decideFactoryRuntimeAction(workspaceId: string, runId: string, actionId: string, body: { decision: 'approve' | 'reject'; actor?: string; note?: string }): Promise<ServiceResult<FactoryRuntimeRunRecord>> {
  return request<FactoryRuntimeRunRecord>(`/api/workspace/${encodeURIComponent(workspaceId)}/runs/${encodeURIComponent(runId)}/actions/${encodeURIComponent(actionId)}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...body, actor: body.actor || 'cognitive-factory-ui' })
  })
}

export function executeFactoryRuntimeAction(workspaceId: string, runId: string, actionId: string): Promise<ServiceResult<FactoryRuntimeRunRecord>> {
  return request<FactoryRuntimeRunRecord>(`/api/workspace/${encodeURIComponent(workspaceId)}/runs/${encodeURIComponent(runId)}/actions/${encodeURIComponent(actionId)}/execute`, { method: 'POST' })
}

export function listFactoryWorkspaceShadowRuns(workspaceId: string): Promise<ServiceResult<FactoryShadowRunRecord[]>> {
  return request<FactoryShadowRunRecord[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/shadow-runs`)
}

export function runFactoryWorkspaceShadow(workspaceId: string, body: { baseline_release_id: string; candidate_release_id: string; environment?: string; input?: string; actor?: string; agent_id?: string }): Promise<ServiceResult<FactoryShadowRunRecord>> {
  return request<FactoryShadowRunRecord>(`/api/workspace/${encodeURIComponent(workspaceId)}/shadow-runs`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...body, actor: body.actor || 'cognitive-factory-ui' })
  })
}

export function runFactoryWorkspaceShadowBatch(workspaceId: string, body: { baseline_release_id: string; candidate_release_id: string; environment?: string; inputs: string[]; actor?: string; agent_id?: string }): Promise<ServiceResult<FactoryShadowBatchRecord>> {
  return request<FactoryShadowBatchRecord>(`/api/workspace/${encodeURIComponent(workspaceId)}/shadow-runs/batch`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...body, actor: body.actor || 'cognitive-factory-ui' })
  })
}

export function listFactoryWorkspaceShadowBatches(workspaceId: string): Promise<ServiceResult<FactoryShadowBatchRecord[]>> {
  return request<FactoryShadowBatchRecord[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/shadow-runs/batch`)
}

export function assessFactoryWorkspaceShadowBatch(workspaceId: string, batchId: string, body?: { max_changed_ratio?: number; max_changed_samples?: number; actor?: string }): Promise<ServiceResult<FactoryShadowBatchAssessment>> {
  return request<FactoryShadowBatchAssessment>(`/api/workspace/${encodeURIComponent(workspaceId)}/shadow-runs/batch/${encodeURIComponent(batchId)}/assess`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...body, actor: body?.actor || 'cognitive-factory-ui' })
  })
}

export function getFactoryWorkspaceReview(workspaceId: string): Promise<ServiceResult<FactoryReviewState>> {
  return request<FactoryReviewState>(`/api/workspace/${encodeURIComponent(workspaceId)}/review`)
}

export function actFactoryWorkspaceReview(workspaceId: string, body: { action: 'submit' | 'approve' | 'reject' | 'reopen'; note?: string; actor?: string }): Promise<ServiceResult<FactoryReviewState>> {
  return request<FactoryReviewState>(`/api/workspace/${encodeURIComponent(workspaceId)}/review`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...body, actor: body.actor || 'cognitive-factory-ui' })
  })
}

export interface FactoryValidationOptions {
  revision?: string
  datasetId?: string
  datasetRevision?: string
  datasetDigest?: string
  input?: string
  facts?: Record<string, string>
  baselineFacts?: Record<string, string>
}

export function validateFactoryWorkspace(workspaceId: string, mode: FactoryValidationResponse['mode'], options: FactoryValidationOptions = {}): Promise<ServiceResult<FactoryValidationResponse>> {
  return request<FactoryValidationResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/validate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      mode,
      revision: options.revision || '',
      dataset_id: options.datasetId || '',
      dataset_revision: options.datasetRevision || '',
      dataset_digest: options.datasetDigest || '',
      input: options.input || '',
      facts: options.facts || {},
      baseline_facts: options.baselineFacts || {}
    })
  })
}

export function listFactoryValidationCases(workspaceId: string): Promise<ServiceResult<FactoryValidationCase[]>> {
  return request<FactoryValidationCase[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/validate/cases`)
}

export function appendFactoryValidationCase(workspaceId: string, item: FactoryValidationCase): Promise<ServiceResult<FactoryValidationCase[]>> {
  return request<FactoryValidationCase[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/validate/cases`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ cases: [item] })
  })
}

export function getFactoryWorkspaceDiff(workspaceId: string, baseReleaseId = '', targetReleaseId = '', baseCommitId = '', targetCommitId = ''): Promise<ServiceResult<FactoryDiffResponse>> {
  const params = new URLSearchParams()
  if (baseReleaseId) params.set('base_release_id', baseReleaseId)
  if (targetReleaseId) params.set('target_release_id', targetReleaseId)
  if (baseCommitId) params.set('base_commit_id', baseCommitId)
  if (targetCommitId) params.set('target_commit_id', targetCommitId)
  return request<FactoryDiffResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/diff${params.size ? `?${params}` : ''}`)
}

export function mergeFactoryWorkspaceCommits(workspaceId: string, body: { base_commit_id: string; ours_commit_id: string; theirs_commit_id: string; apply?: boolean; actor?: string }): Promise<ServiceResult<FactoryMergeResponse>> {
  return request<FactoryMergeResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/merge`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...body, apply: body.apply || false, actor: body.actor || 'cognitive-factory-ui' })
  })
}

export function listFactoryRuntimeTasks(): Promise<ServiceResult<FactoryRuntimeTask[]>> {
  return request<FactoryRuntimeTask[]>('/api/cognitive/drafting/tasks')
}

export function getFactoryRuntimeTrace(taskId: string): Promise<ServiceResult<FactoryRuntimeTrace>> {
  return request<FactoryRuntimeTrace>(`/api/cognitive/drafting/tasks/${encodeURIComponent(taskId)}/trace`)
}

export function getFactoryWorkspaceJourney(workspaceId: string): Promise<ServiceResult<FactoryWorkspaceJourney>> {
  return request<FactoryWorkspaceJourney>(`/api/workspace/${encodeURIComponent(workspaceId)}/journey`)
}

export function generateFactoryWorkspaceCandidates(workspaceId: string, body: { goal: string; materials?: string[]; evidence?: FactorySemanticBuilderEvidence[]; dataset_id?: string; dataset_revision?: string; dataset_digest?: string }): Promise<ServiceResult<FactorySemanticBuilderResponse>> {
  return request<FactorySemanticBuilderResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/candidates`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body)
  })
}

export function postFactoryWorkspaceCopilotMessage(workspaceId: string, body: { message: string; goal?: string; materials?: string[]; evidence?: FactorySemanticBuilderEvidence[] }): Promise<ServiceResult<FactoryCopilotResponse>> {
  return request<FactoryCopilotResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/copilot`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body)
  })
}

export function listFactoryWorkspaceCopilotTurns(workspaceId: string): Promise<ServiceResult<FactoryCopilotTurn[]>> {
  return request<FactoryCopilotTurn[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/copilot`)
}

export interface FactoryPackImportResponse {
  workspace_id: string
  pack_id: string
  pack_revision: string
  revision: string
  candidate_count: number
  counts: Record<string, number>
  sources: string[]
}

export function importFactoryWorkspacePack(workspaceId: string, packId: string, replace = false): Promise<ServiceResult<FactoryPackImportResponse>> {
  return request<FactoryPackImportResponse>(`/api/workspace/${encodeURIComponent(workspaceId)}/import-pack`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ pack_id: packId, replace, actor: 'cognitive-factory-ui' })
  })
}

export function recordFactoryWorkspaceJourneyEvent(workspaceId: string, body: { type: string; note?: string; evidence_ref?: string }): Promise<ServiceResult<FactoryWorkspaceJourney>> {
  return request<FactoryWorkspaceJourney>(`/api/workspace/${encodeURIComponent(workspaceId)}/journey/events`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body)
  })
}
