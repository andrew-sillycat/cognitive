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
export function listFactoryWorkspaceRuns(workspaceId: string): Promise<ServiceResult<FactoryRuntimeRunRecord[]>> {
  return request<FactoryRuntimeRunRecord[]>(`/api/workspace/${encodeURIComponent(workspaceId)}/runs`)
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
