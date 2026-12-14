import { cognitiveFetch } from './cognitiveFetch'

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
  turns: {
    id: string
    message: string
    answer: string
    source: 'model' | 'ontology' | 'help' | 'scene'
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

interface CopilotIndex {
  model_available: boolean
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
  send: (message: string, conversationId: string, context: CopilotContext | undefined, signal: AbortSignal, useSceneModel = false) =>
    request<CopilotConversation>(endpoint, signal, { message, conversation_id: conversationId || undefined, context, use_scene_model: useSceneModel || undefined })
}
