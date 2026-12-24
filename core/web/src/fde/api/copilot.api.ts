import { cognitiveFetch } from './cognitiveFetch'
import type { GraphQueryRequest, GraphQueryResponse, GraphSkill } from './graphReasoning.api'

type GraphOptions = Pick<GraphQueryRequest, 'sourceId' | 'targetId' | 'preset' | 'direction' | 'relations' | 'maxHops' | 'thresholdBps'>
export interface GraphScenarioContext {
  stage?: string
  request?: GraphQueryRequest
  ruleId?: string
  linkId?: string
}

export interface GraphPage {
  as_of?: string
  domain: string
  version: string
  graphId?: string
  revision?: number
  canvasOnly: boolean
  canvas?: string[]
  selected: string[]
  selectedEdge?: string
  scenario?: GraphScenarioContext
  paths: GraphOptions
  expand: GraphOptions
  analysis: GraphOptions
  objectSet?: GraphQueryRequest['objectSet']
  skill?: string
  preset?: string
  objects?: string[]
}
export interface GraphPreview {
  request: GraphQueryRequest
  result: GraphQueryResponse
  anchor?: string
}

export interface CopilotContext {
  kind: 'entity' | 'relation' | 'draft_entity' | 'draft_relation' | 'scene_view'
  id: string
  base?: string
  revision?: number
  record_id?: string
  perspective?: string
}

export interface CopilotSummary {
  id: string
  title: string
  updated_at: string
}

export interface CopilotConversation extends CopilotSummary {
  preview?: GraphPreview
  turns: {
    id: string
    message: string
    answer: string
    source: 'model' | 'ontology' | 'help' | 'scene' | 'skill'
    skill?: GraphSkill & {
      run?: GraphQueryResponse['functionRun']
      status: 'complete' | 'clarify'
      conditions?: string
      endpoints?: string[]
      truncated?: boolean
      warnings?: string[]
      evidence?: string[]
    }
    model_name?: string
    scene?: {
      view_name: string
      record_label: string
      source_kind?: 'sample' | 'synthetic_seed' | 'tenant_instances' | string
      perspective_name?: string
      findings: string[]
      explanation?: string
      facts: { path: string; label: string; display: string; evidence?: string }[]
    }
    context?: CopilotContext
    domain?: string
    version?: string
    created_at: string
  }[]
}

export interface CopilotModel {
  name: string
  context_window?: number
}

interface CopilotIndex {
  model_available: boolean
  model_name?: string
  models?: CopilotModel[]
  scene_model_available: boolean
  conversations: CopilotSummary[]
}

export class CopilotError extends Error {
  constructor(readonly status: number, message: string, readonly code?: string) {
    super(message)
  }
}

const endpoint = '/api/copilot/conversations'

async function request<T>(url: string, signal: AbortSignal, body?: object): Promise<T> {
  const response = await cognitiveFetch(url, {
    signal,
    cache: 'no-store',
    ...(body && { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
  })
  const result = await response.json().catch(() => null)
  if (!response.ok || !result) {
    const fallback = response.status === 401 ? '请登录后使用全局助手。' : '暂时无法连接助手服务。'
    throw new CopilotError(response.status, result?.message || fallback, result?.code)
  }
  return result as T
}

export const copilotApi = {
  list: (signal: AbortSignal) => request<CopilotIndex>(endpoint, signal),
  detail: (id: string, signal: AbortSignal) =>
    request<CopilotConversation>(`${endpoint}/${encodeURIComponent(id)}`, signal),
  send: (message: string, conversationId: string, context: CopilotContext | undefined, signal: AbortSignal, useSceneModel = false, modelName?: string, graph?: GraphPage) =>
    request<CopilotConversation>(endpoint, signal, {
      message, conversation_id: conversationId || undefined, context, graph,
      use_scene_model: useSceneModel || undefined, model_name: modelName || undefined
    })
}
