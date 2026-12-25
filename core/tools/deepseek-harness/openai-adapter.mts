/**
 * OpenAI-compatible Chat Completions LlmAdapter for DeepSeek Harness (`@deepseek-ai/dsh-llm`).
 * Connects DSH's `AgentLoop` to Cognitive's server-approved, non-floating model gateways
 * (e.g. Pangu / DeepSeek / Qwen / GLM local or enterprise gateways) while preserving
 * full `attributionHeaders()`, tool calling, reasoning blocks, and token accounting.
 */
import {
  attributionHeaders,
  LlmAdapter,
  LlmError,
  ToolCallId,
  type ContentBlock,
  type GenerateOptions,
  type LlmModelInfo,
  type LlmProviderInfo,
  type LlmResolvedModelInfo,
  type RequestMessage,
  type StreamChunk,
  type ToolSchema,
} from '@deepseek-ai/dsh-llm'

export interface ApprovedModelConfig {
  readonly provider: string
  readonly id: string
  readonly name: string
  readonly baseURL: string
  readonly apiKey?: string
  readonly contextWindow?: number
  readonly maxTokens?: number
  readonly timeoutMs?: number
  readonly enableThinking?: boolean
}

interface OpenAiToolCall {
  id?: string
  type?: string
  function?: {
    name?: string
    arguments?: string
  }
}

interface OpenAiChatResponse {
  id?: string
  choices?: Array<{
    finish_reason?: string | null
    message?: {
      role?: string
      content?: string | null
      reasoning_content?: string | null
      tool_calls?: OpenAiToolCall[]
    }
  }>
  usage?: {
    prompt_tokens?: number
    completion_tokens?: number
    total_tokens?: number
  }
  error?: {
    message?: string
    code?: string
  }
}

export class CognitiveOpenAiAdapter extends LlmAdapter {
  private readonly routes = new Map<string, Map<string, ApprovedModelConfig>>()
  private readonly providerNames = new Map<string, string>()

  constructor(models: readonly ApprovedModelConfig[]) {
    super()
    this.replaceModels(models)
  }

  replaceModels(models: readonly ApprovedModelConfig[]): string[] {
    this.routes.clear()
    this.providerNames.clear()
    for (const entry of models) {
      if (!entry.provider || !entry.id || !entry.baseURL) continue
      if (/^(auto|latest)$/i.test(entry.id.trim())) continue
      let byModel = this.routes.get(entry.provider)
      if (!byModel) {
        byModel = new Map()
        this.routes.set(entry.provider, byModel)
        this.providerNames.set(entry.provider, entry.provider)
      }
      byModel.set(entry.id, entry)
    }
    return [...this.routes.keys()]
  }

  override providerInfo(provider: string): LlmProviderInfo {
    return {
      id: provider,
      name: this.providerNames.get(provider) ?? provider,
    }
  }

  override async listModels(provider: string): Promise<readonly LlmModelInfo[]> {
    const byModel = this.routes.get(provider)
    if (!byModel) return []
    return [...byModel.values()].map(m => ({
      provider: m.provider,
      id: m.id,
      name: m.name || m.id,
      inputModalities: ['text'],
    }))
  }

  override async resolveModel(provider: string, model: string): Promise<LlmResolvedModelInfo> {
    const found = this.routes.get(provider)?.get(model)
    return {
      provider,
      id: model,
      name: found?.name || model,
      inputModalities: ['text'],
      ...(found?.contextWindow && found.contextWindow > 0
        ? { context: { contextWindow: found.contextWindow } }
        : { context: { contextWindow: 131072 } }),
      ...(found?.maxTokens && found.maxTokens > 0
        ? { defaultMaxTokens: found.maxTokens }
        : { defaultMaxTokens: 4096 }),
    }
  }

  override async *stream(options: GenerateOptions): AsyncIterable<StreamChunk> {
    const cfg = this.routes.get(options.provider)?.get(options.model)
    if (!cfg) {
      throw new LlmError(
        `Model route "${options.provider}/${options.model}" is not in Cognitive's approved model catalog`,
        'UNKNOWN_MODEL',
      )
    }
    options.signal?.throwIfAborted()

    const wireMessages = buildOpenAiMessages(options.messages, options.system)
    const wireTools = buildOpenAiTools(options.tools)

    const body: Record<string, unknown> = {
      model: cfg.id,
      messages: wireMessages,
      stream: false,
      max_tokens: options.maxTokens ?? cfg.maxTokens ?? 4096,
    }
    if (options.temperature !== undefined) {
      body.temperature = options.temperature
    } else {
      body.temperature = 0.1
    }
    if (wireTools.length > 0) {
      body.tools = wireTools
      body.tool_choice = 'auto'
    }

    const headers: Record<string, string> = {
      ...attributionHeaders(),
      'Content-Type': 'application/json',
      Accept: 'application/json',
    }
    if (cfg.apiKey && cfg.apiKey.trim().length > 0) {
      headers.Authorization = `Bearer ${cfg.apiKey.trim()}`
    }

    const timeoutSignal = AbortSignal.timeout(cfg.timeoutMs && cfg.timeoutMs > 0 ? cfg.timeoutMs : 120_000)
    const combinedSignal = options.signal
      ? AbortSignal.any([options.signal, timeoutSignal])
      : timeoutSignal

    const endpoint = `${cfg.baseURL.replace(/\/+$/, '')}/chat/completions`
    let response: Response
    try {
      response = await fetch(endpoint, {
        method: 'POST',
        headers,
        body: JSON.stringify(body),
        signal: combinedSignal,
      })
    } catch (error) {
      if (options.signal?.aborted) {
        options.signal.throwIfAborted()
      }
      throw new LlmError(
        `LLM gateway connection failed (${cfg.provider}/${cfg.id}): ${error instanceof Error ? error.message : String(error)}`,
        'NETWORK',
      )
    }

    const rawText = await response.text()
    options.signal?.throwIfAborted()

    let payload: OpenAiChatResponse
    try {
      payload = JSON.parse(rawText) as OpenAiChatResponse
    } catch {
      throw new LlmError(
        `LLM gateway (${cfg.provider}/${cfg.id}) returned non-JSON HTTP ${response.status}`,
        'PROVIDER_ERROR',
        response.status >= 100 && response.status <= 599 ? { status: response.status } : undefined,
      )
    }

    if (!response.ok) {
      const msg = payload.error?.message || `HTTP ${response.status} from LLM gateway`
      const statusOpt = response.status >= 100 && response.status <= 599 ? { status: response.status } : undefined
      if (response.status === 401 || response.status === 403) {
        throw new LlmError(msg, 'AUTH', statusOpt)
      }
      if (response.status === 429) {
        throw new LlmError(msg, 'RATE_LIMIT', statusOpt)
      }
      if (response.status >= 400 && response.status < 500) {
        throw new LlmError(msg, 'INVALID_REQUEST', statusOpt)
      }
      throw new LlmError(msg, 'PROVIDER_ERROR', statusOpt)
    }

    const choice = payload.choices?.[0]
    const msg = choice?.message
    if (!msg) {
      throw new LlmError(`LLM gateway (${cfg.provider}/${cfg.id}) returned empty choices`, 'PROVIDER_ERROR')
    }

    let blockIndex = 0

    if (typeof msg.reasoning_content === 'string' && msg.reasoning_content.trim().length > 0) {
      const text = msg.reasoning_content
      const block: ContentBlock = { type: 'reasoning', text }
      yield { type: 'block-start', index: blockIndex, blockType: 'reasoning' }
      yield { type: 'reasoning-delta', index: blockIndex, text }
      yield { type: 'block-end', index: blockIndex, block }
      blockIndex++
    }

    if (typeof msg.content === 'string' && msg.content.length > 0) {
      const text = msg.content
      const block: ContentBlock = { type: 'text', text }
      yield { type: 'block-start', index: blockIndex, blockType: 'text' }
      yield { type: 'text-delta', index: blockIndex, text }
      yield { type: 'block-end', index: blockIndex, block }
      blockIndex++
    }

    const toolCalls = Array.isArray(msg.tool_calls) ? msg.tool_calls : []
    let emittedToolCalls = 0
    for (const tc of toolCalls) {
      const fnName = tc.function?.name?.trim()
      if (!fnName) continue
      const rawArgs = typeof tc.function?.arguments === 'string' && tc.function.arguments.trim().length > 0
        ? tc.function.arguments
        : '{}'
      const callId = ToolCallId(tc.id && tc.id.trim().length > 0 ? tc.id : `call_${blockIndex}_${Date.now()}`)
      const block: ContentBlock = {
        type: 'tool-call',
        id: callId,
        name: fnName,
        arguments: rawArgs,
      }
      yield { type: 'block-start', index: blockIndex, blockType: 'tool-call' }
      yield { type: 'tool-call-delta', index: blockIndex, id: callId, name: fnName, argumentsDelta: rawArgs }
      yield { type: 'block-end', index: blockIndex, block }
      blockIndex++
      emittedToolCalls++
    }

    if (blockIndex === 0) {
      const emptyText = ''
      yield { type: 'block-start', index: 0, blockType: 'text' }
      yield { type: 'block-end', index: 0, block: { type: 'text', text: emptyText } }
    }

    if (payload.usage) {
      const inputTokens = Math.max(0, Number(payload.usage.prompt_tokens ?? 0))
      const outputTokens = Math.max(0, Number(payload.usage.completion_tokens ?? 0))
      const totalTokens = Math.max(inputTokens + outputTokens, Number(payload.usage.total_tokens ?? 0))
      yield {
        type: 'usage',
        usage: { inputTokens, outputTokens, totalTokens },
      }
    }

    const finishKind = emittedToolCalls > 0
      ? 'tool-calls'
      : choice?.finish_reason === 'length'
        ? 'max-tokens'
        : 'stop'

    yield { type: 'finish', reason: { kind: finishKind } }
  }
}

function buildOpenAiTools(tools: readonly ToolSchema[] | undefined): Array<Record<string, unknown>> {
  if (!tools || tools.length === 0) return []
  return tools.map(t => ({
    type: 'function',
    function: {
      name: t.name,
      description: t.description,
      parameters: normalizeJsonSchemaParameters(t.parameters),
    },
  }))
}

function normalizeJsonSchemaParameters(schema: Record<string, unknown> | undefined): Record<string, unknown> {
  if (!schema || typeof schema !== 'object') {
    return { type: 'object', properties: {} }
  }
  const clone: Record<string, unknown> = { ...schema }
  if (!clone.type) {
    clone.type = 'object'
  }
  if (clone.type === 'object' && !clone.properties) {
    clone.properties = {}
  }
  return clone
}

function buildOpenAiMessages(
  messages: readonly RequestMessage[],
  oneShotSystem?: string,
): Array<Record<string, unknown>> {
  const out: Array<Record<string, unknown>> = []
  if (oneShotSystem && oneShotSystem.trim().length > 0) {
    out.push({ role: 'system', content: oneShotSystem.trim() })
  }

  for (const msg of messages) {
    switch (msg.role) {
      case 'system': {
        const text = extractBlocksText(msg.content)
        if (text.trim().length > 0) {
          out.push({ role: 'system', content: text })
        }
        break
      }
      case 'developer': {
        const text = extractBlocksText(msg.content)
        if (text.trim().length > 0) {
          out.push({ role: 'system', content: text })
        }
        break
      }
      case 'user': {
        const text = extractBlocksText(msg.content)
        out.push({ role: 'user', content: text || ' ' })
        break
      }
      case 'assistant': {
        let text = ''
        let reasoning = ''
        const toolCalls: Array<Record<string, unknown>> = []
        for (const block of msg.content) {
          if (block.type === 'text') {
            text += (text ? '\n' : '') + block.text
          } else if (block.type === 'reasoning') {
            reasoning += (reasoning ? '\n' : '') + block.text
          } else if (block.type === 'tool-call') {
            toolCalls.push({
              id: block.id,
              type: 'function',
              function: {
                name: block.name,
                arguments: block.arguments || '{}',
              },
            })
          }
        }
        const wireAssistant: Record<string, unknown> = {
          role: 'assistant',
          content: text.length > 0 ? text : (toolCalls.length > 0 ? null : ''),
        }
        if (reasoning.length > 0) {
          wireAssistant.reasoning_content = reasoning
        }
        if (toolCalls.length > 0) {
          wireAssistant.tool_calls = toolCalls
        }
        out.push(wireAssistant)
        break
      }
      case 'tool': {
        const text = extractBlocksText(msg.content)
        out.push({
          role: 'tool',
          tool_call_id: msg.toolCallId ?? msg.source.callId,
          content: text || '{}',
        })
        break
      }
    }
  }
  return out
}

function extractBlocksText(blocks: readonly ContentBlock[]): string {
  const parts: string[] = []
  for (const block of blocks) {
    if (block.type === 'text' && block.text.length > 0) {
      parts.push(block.text)
    }
  }
  return parts.join('\n')
}
