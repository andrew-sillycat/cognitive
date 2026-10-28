// --- T-024: Capability Orchestration ---

export const CapabilityEvalKindEnum = {
  Deterministic: 'deterministic',
  Llm: 'llm',
  Validate: 'validate'
} as const
export type CapabilityEvalKind = (typeof CapabilityEvalKindEnum)[keyof typeof CapabilityEvalKindEnum]

// BO-PRD §4.2 —— 编排 block 类型 / 触发 / 写入闸 / 副作用
export const OrchestrationBlockKindEnum = {
  Input: 'input', Logic: 'logic', Action: 'action',
  Validate: 'validate', Output: 'output'
} as const
export type OrchestrationBlockKind = (typeof OrchestrationBlockKindEnum)[keyof typeof OrchestrationBlockKindEnum]

// write_gate 对齐后端 schema.OrchestrationGovernance.WriteGate
// change_proposal=写操作经 ChangeProposal 确认（红线）；none=纯读/预览编排
export const OrchestrationWriteGateEnum = {
  ChangeProposal: 'change_proposal', None: 'none'
} as const
export type OrchestrationWriteGate = (typeof OrchestrationWriteGateEnum)[keyof typeof OrchestrationWriteGateEnum]

// on_block_fail 对齐后端 OrchestrationDef.OnBlockFail
export const OrchestrationFailModeEnum = {
  Halt: 'halt', Continue: 'continue'
} as const
export type OrchestrationFailMode = (typeof OrchestrationFailModeEnum)[keyof typeof OrchestrationFailModeEnum]

export const OrchestrationSideEffectEnum = {
  None: 'none', InternalState: 'internal_state',
  ExternalApi: 'external_api', Financial: 'financial'
} as const
export type OrchestrationSideEffect = (typeof OrchestrationSideEffectEnum)[keyof typeof OrchestrationSideEffectEnum]

export interface CapabilityOrchestrationStatsContract {
  orchestration_count: number
  capability_count: number
  run_count: number
  success_count: number
}

export interface CapabilityOrchestrationListItemContract {
  id: string
  name: string
  block_count: number
  run_count: number
  trigger: string
  write_gate: string
}

export interface CapabilityOrchestrationListContract {
  items: CapabilityOrchestrationListItemContract[]
  total: number
}

export interface OrchestrationBlockIsolationContract {
  sees_input: true
  data_projection: string
  hides: ('raw_files' | 'other_block_state' | 'chat_history')[]
}

// 对齐后端 OrchestrationBlockView（step/block/label/eval_kind/in_schema/out_schema）。
// 其余字段为可选增补：后端当前不发，前端可从引用的 ActionDef 派生或降级隐藏。
export interface CapabilityOrchestrationBlockContract {
  step: number
  block: string
  label: string
  eval_kind: CapabilityEvalKind
  in_schema?: string
  out_schema?: string
  // --- 以下为增补（后端 OrchestrationBlockView 暂未发，均可选）---
  kind?: OrchestrationBlockKind
  capability_ref?: string
  object_types?: string[]
  policy_ref?: string
  permission_scopes?: string[]
  side_effect?: OrchestrationSideEffect
  isolation?: OrchestrationBlockIsolationContract
}

// 对齐后端 OrchestrationDetailResponse（id/name/trigger/write_gate/blocks）。
export interface CapabilityOrchestrationDetailContract {
  id: string
  name: string
  trigger?: string                    // 触发事件标识（EventTypeDef.Name），自由串
  write_gate?: OrchestrationWriteGate
  blocks: CapabilityOrchestrationBlockContract[]
  on_block_fail?: OrchestrationFailMode
}

// BO-PRD §4.4 —— 能力池列表契约（补齐 /api/cognitive/capabilities）
export interface CapabilityPoolItemContract {
  capability_ref: string
  name: string
  kind: 'logic' | 'action' | 'data' | 'api' | 'mcp' | 'tool' | 'skill'
  version: string
  in_schema?: string
  out_schema?: string
  eval_kind?: CapabilityEvalKind
  side_effect?: OrchestrationSideEffect
  policy_ref?: string
  permission_scopes: string[]
  source: string
}
export interface CapabilityPoolContract {
  items: CapabilityPoolItemContract[]
  total: number
  kind_counts: Record<string, number>
}

// 对齐后端 schema.CapabilityRun（运行记录，run/halt/getRun 返回）
export const CapRunStatusEnum = {
  Completed: 'completed', Failed: 'failed', Running: 'running', Halted: 'halted'
} as const
export type CapRunStatus = (typeof CapRunStatusEnum)[keyof typeof CapRunStatusEnum]

export interface CapabilityRunContract {
  id: string
  capability_id: string
  trigger_event_id?: string
  primary_entity: string
  status: CapRunStatus
  context_snapshot?: Record<string, unknown>
  evidence_refs?: string[]
  created_at: string
  completed_at?: string
}

// 草稿（import / drafts PUT 返回）。后端 OrchestrationDraft.Spec = schema.OrchestrationDef
export interface OrchestrationDraftContract {
  id: string
  spec: {
    id: string
    name: string
    alias?: string
    trigger?: string
    pipeline: { block: string; label?: string }[]
    on_block_fail?: OrchestrationFailMode
    governance?: { write_gate?: OrchestrationWriteGate }
  }
  status?: string
  updated_at?: string
  updated_by?: string
}
