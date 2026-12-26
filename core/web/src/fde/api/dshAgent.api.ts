import { cognitiveFetch } from './cognitiveFetch'
import type { CopilotContext, CopilotConversation, GraphPage, GraphPreview } from './copilot.api'
import type { BlueprintDiagnosticItem, SolutionCritiqueItem } from './ontologyDesign.api'

export type DshSceneReport = NonNullable<CopilotConversation['turns'][number]['scene']>

export interface DshPublicModel {
  provider: string
  id: string
  name: string
  model_ref: string
  context_window?: number
  live: boolean
}

export interface DshMcpToolSummary {
  name: string
  dsh_tool_name: string
  category: string
  description: string
  read_only: boolean
}

export interface DshCompiledSkillPackSummary {
  skill_id: string
  dsh_skill_name: string
  title: string
  version: string
  pinned_function: string
  allowed_mcp_tools: string[]
  bundle_digest: string
}

export interface DshSessionSummary {
  id: string
  title: string
  model_ref?: string
  turn_count: number
  updated_at: string
}

export interface DshTrajectoryStep {
  step: number
  callId: string
  dshToolName: string
  rawToolName: string
  kind: 'oag' | 'mcp' | 'skill' | string
  argumentsJson: string
  outputText: string
  isError: boolean
  durationMs: number
}

export interface DshProposedActionCard {
  action_id: string
  action_name: string
  target_entity?: string
  primary_key?: string
  mode: string
  requires_human_approval: boolean
  can_auto_submit: boolean
  gate_summary?: string
  parameters?: Record<string, unknown>
}

export interface DshTokenUsage {
  inputTokens: number
  outputTokens: number
  totalTokens: number
}

export interface DshAgentTurn {
  id: string
  message: string
  answer: string
  reasoning?: string
  runtime: string
  engine: string
  turn_mode: 'dsh_agent_loop' | 'dsh_mcp_direct' | 'dsh_governance_guard' | string
  model_ref?: string
  turn_end_kind: string
  step_count: number
  page_context?: string
  context?: CopilotContext
  ontology_domain?: string
  ontology_version?: string
  activated_skills?: string[]
  mounted_mcp_count: number
  trajectory: DshTrajectoryStep[]
  proposed_actions?: DshProposedActionCard[]
  scene?: DshSceneReport
  blueprint_items?: BlueprintDiagnosticItem[]
  critique_items?: SolutionCritiqueItem[]
  blueprint_revision?: number
  usage: DshTokenUsage
  duration_ms: number
  created_at: string
}

export interface DshAgentConversation extends DshSessionSummary {
  preview?: GraphPreview
  turns: DshAgentTurn[]
}

export interface DshAgentStatusResponse {
  runtime: string
  engine: string
  dsh_version: string
  dsh_available: boolean
  model_available: boolean
  default_model: string
  models: DshPublicModel[]
  ontology_domain: string
  ontology_version: string
  mcp_tool_count: number
  mcp_tools: DshMcpToolSummary[]
  skill_packs: DshCompiledSkillPackSummary[]
  sessions: DshSessionSummary[]
}

export interface DshAgentTurnPayload {
  journey_instance_id?: string
  dedup_key?: string
  session_id?: string
  model_ref?: string
  message: string
  page_context?: string
  route_name?: string
  context?: CopilotContext
  graph?: GraphPage
  blueprint_id?: string
  direct_mcp_tool?: string
  direct_mcp_args?: Record<string, unknown>
}

export interface JourneyInstance {
  id: string
  tracked_object_ref: string
  subject_ref: string
  stage_ref: string
  status: string
  waiting_for?: string
  revision: number
}

export interface JourneyActivation {
  id: string
  at: string
  proposal_id?: string
  package: {
    instance: JourneyInstance
    goal: string
    package_digest: string
    release_digest: string
    state_snapshot_digest: string
    tools: string[] | null
    skills: string[] | null
  }
  result?: {
    result_kind: string
    supporting_evidence_refs: string[] | null
    counter_evidence_refs: string[] | null
    uncertainties: string[] | null
    action_proposals: {
      action_id: string
      target_id: string
      rule: string
      guard: string
      parameters: { adjusted_exposure_fen: number; supplement_margin_bps: number }
    }[] | null
    trace_refs: string[] | null
  }
}

export interface JourneyDetail {
  instance: JourneyInstance
  activations: JourneyActivation[] | null
  can_activate: boolean
  outcome: {
    receipt: {
      approver: string
      command_id: string
      log_id: string
      readback: { exposure_amount_fen: number; margin_ratio_bps: number }
    }
  } | null
}

const journeys = '/api/cognitive/journey-instances'

export class DshAgentError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code?: string,
  ) {
    super(message)
    this.name = 'DshAgentError'
  }
}

async function requestDshJson<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await cognitiveFetch(url, {
    ...init,
    credentials: 'same-origin',
    headers: {
      Accept: 'application/json',
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init?.headers || {}),
    },
  })
  const raw = await response.text()
  let parsed: any = {}
  if (raw) {
    try {
      parsed = JSON.parse(raw)
    } catch {
      parsed = { message: raw }
    }
  }
  if (!response.ok) {
    throw new DshAgentError(
      parsed?.message || `本体智能体请求失败 (${response.status})`,
      response.status,
      parsed?.code,
    )
  }
  return parsed as T
}

function buildScopeQuery(scopeQuery?: Record<string, string>): string {
  if (!scopeQuery) return ''
  const params = new URLSearchParams()
  for (const [k, v] of Object.entries(scopeQuery)) {
    if (v) params.set(k, v)
  }
  const s = params.toString()
  return s ? `?${s}` : ''
}

export const dshAgentApi = {
  journeys(signal: AbortSignal) {
    return requestDshJson<JourneyInstance[]>(journeys, { signal })
  },
  resolveJourney(caseId: string, assetId: string, signal: AbortSignal) {
    return requestDshJson<JourneyInstance>(journeys, {
      method: 'POST', signal,
      body: JSON.stringify({ definition_id: 'collateral_review', case_id: caseId, asset_id: assetId }),
    })
  },
  journey(id: string, signal: AbortSignal) {
    return requestDshJson<JourneyDetail>(`${journeys}/${encodeURIComponent(id)}`, { signal })
  },
  activateJourney(id: string, signal: AbortSignal) {
    return requestDshJson<JourneyActivation>(`${journeys}/${encodeURIComponent(id)}/activations`, {
      method: 'POST', signal, body: JSON.stringify({ dedup_key: crypto.randomUUID() }),
    })
  },
  submitJourneyProposal(id: string, activation: string, signal: AbortSignal) {
    return requestDshJson(`${journeys}/${encodeURIComponent(id)}/activations/${encodeURIComponent(activation)}/proposals`, {
      method: 'POST', signal, body: '{}',
    })
  },
  status(signal?: AbortSignal, scopeQuery?: Record<string, string>): Promise<DshAgentStatusResponse> {
    return requestDshJson<DshAgentStatusResponse>(
      `/api/cognitive/dsh/agent/status${buildScopeQuery(scopeQuery)}`,
      { signal },
    )
  },

  sessionDetail(
    sessionId: string,
    signal?: AbortSignal,
    scopeQuery?: Record<string, string>,
  ): Promise<DshAgentConversation> {
    return requestDshJson<DshAgentConversation>(
      `/api/cognitive/dsh/agent/sessions/${encodeURIComponent(sessionId)}${buildScopeQuery(scopeQuery)}`,
      { signal },
    )
  },

  sendTurn(
    payload: DshAgentTurnPayload,
    signal?: AbortSignal,
    scopeQuery?: Record<string, string>,
  ): Promise<DshAgentConversation> {
    return requestDshJson<DshAgentConversation>(
      `/api/cognitive/dsh/agent/turns${buildScopeQuery(scopeQuery)}`,
      {
        method: 'POST',
        body: JSON.stringify(payload),
        signal,
      },
    )
  },
}
