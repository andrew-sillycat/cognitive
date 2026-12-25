/**
 * Ontology DeepSeek Harness Agent Runner (`@deepseek-ai/dsh` / Cordis).
 *
 * Mounts the official DeepSeek Harness Agent Spine:
 *   - `@deepseek-ai/cordis` + `@deepseek-ai/cordis-plugin-timer`
 *   - `@deepseek-ai/dsh-llm` + `@deepseek-ai/dsh-llm-retry`
 *   - `@deepseek-ai/dsh-session` + `@deepseek-ai/dsh-session-projection`
 *   - `@deepseek-ai/dsh-system-prompt`
 *   - `@deepseek-ai/dsh-tools` + `@deepseek-ai/dsh-tool-registry-native`
 *   - `@deepseek-ai/dsh-skill` + `@deepseek-ai/dsh-skill-filesystem` + `@deepseek-ai/dsh-tool-skill`
 *   - `@deepseek-ai/dsh-agent` + `@deepseek-ai/dsh-agent-loop`
 *   - Cognitive Ontology MCP Streamable-HTTP JSON-RPC 2.0 tool bridge (`mcp__cognitive__<tool>`)
 *
 * Deliberately mounts ZERO shell (`dsh-tool-bash`), ZERO file mutation (`dsh-tool-fs` write/edit),
 * and ZERO database write tools. All enterprise facts, calculations, rules, and action proposals
 * execute back in Cognitive's governed Ontology MCP Server.
 */
import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { Context } from '@deepseek-ai/cordis'
import Timer from '@deepseek-ai/cordis-plugin-timer'
import LlmRuntime, { createUserMessage, type LlmAdapter } from '@deepseek-ai/dsh-llm'
import SessionStore, { SessionId, type SessionEvent } from '@deepseek-ai/dsh-session'
import SessionProjectionRegistry from '@deepseek-ai/dsh-session-projection'
import SystemPrompt from '@deepseek-ai/dsh-system-prompt'
import ToolRuntime, { type JsonSchemaNode, type ToolDefinition } from '@deepseek-ai/dsh-tools'
import * as NativeToolRegistry from '@deepseek-ai/dsh-tool-registry-native'
import SkillRegistry from '@deepseek-ai/dsh-skill'
import * as SkillFileSystem from '@deepseek-ai/dsh-skill-filesystem'
import * as toolSkill from '@deepseek-ai/dsh-tool-skill'
import LocalFileSystem from '@deepseek-ai/dsh-fs-local'
import WorkingDirectoryService from '@deepseek-ai/dsh-working-directory'
import AgentRegistry from '@deepseek-ai/dsh-agent'
import AgentLoop from '@deepseek-ai/dsh-agent-loop'
import * as llmRetry from '@deepseek-ai/dsh-llm-retry'
import type { JsonValue } from '@deepseek-ai/dsh-util-values'

export interface CompiledSkillPackInput {
  readonly skillId: string
  readonly dshSkillName: string
  readonly skillMd: string
  readonly bundleDigest: string
}

export interface PriorTurnInput {
  readonly user: string
  readonly assistant: string
}

export interface OntologyAgentTurnRequest {
  readonly sessionId: string
  readonly provider: string
  readonly model: string
  readonly mcpEndpointUrl: string
  readonly mcpBearerToken: string
  readonly mcpServerName?: string
  readonly allowedMcpTools?: readonly string[]
  readonly skillPacks?: readonly CompiledSkillPackInput[]
  readonly priorTurns?: readonly PriorTurnInput[]
  readonly pageContextSummary?: string
  readonly message: string
  readonly maxSteps?: number
  readonly timeoutMs?: number
}

export interface TrajectoryToolCall {
  readonly step: number
  readonly callId: string
  readonly dshToolName: string
  readonly rawToolName: string
  readonly kind: 'oag' | 'mcp' | 'skill'
  readonly argumentsJson: string
  readonly outputText: string
  readonly isError: boolean
  readonly durationMs: number
}

export interface OntologyAgentTurnResult {
  readonly sessionId: string
  readonly runtime: '@deepseek-ai/dsh'
  readonly engine: 'cordis'
  readonly provider: string
  readonly model: string
  readonly turnEndKind: string
  readonly errorMessage?: string
  readonly answer: string
  readonly reasoning?: string
  readonly stepCount: number
  readonly mountedMcpTools: string[]
  readonly discoveredSkills: string[]
  readonly activatedSkills: string[]
  readonly trajectory: TrajectoryToolCall[]
  readonly usage: {
    readonly inputTokens: number
    readonly outputTokens: number
    readonly totalTokens: number
  }
  readonly durationMs: number
}

interface McpWireTool {
  name: string
  description?: string
  inputSchema?: Record<string, unknown>
}

interface McpJsonRpcResponse {
  jsonrpc: string
  id?: number | string | null
  result?: Record<string, unknown>
  error?: {
    code: number
    message: string
  }
}

const ONTOLOGY_PERSONA = [
  '你是 Cognitive 本体平台的受控智能体，运行在 DeepSeek Harness (@deepseek-ai/dsh · Cordis) 运行时之上。',
  '核心铁律：',
  '1. 【OAG 认知访问图谱唯一真源】本体 Schema 元模型、已生效活跃实例、多跳关系路径及双线原件证据均由 Cognitive OAG 工具底座提供：`mcp__cognitive__oag_schema_query`（元本体与契约查询）、`mcp__cognitive__oag_object_query`（受控活跃实例与联邦特征检索）、`mcp__cognitive__oag_graph_traverse`（邻居与声明式多跳图谱遍历）、`mcp__cognitive__oag_evidence_explain`（双线原件证据编号 `document_id`、页码定位 `locator` 与缺证解释）。严禁编造未经 OAG 返回的主体、关系、合同或证据页码。',
  '2. 【零公式副本】凡涉及金额、抵质押率(LTV)、担保敞口、复核阈值或规则命中判定，必须调用对应的 `mcp__cognitive__query_*` 或 `mcp__cognitive__rule_*` 确定性工具，严禁自行口算。注意金额字段以分（money_fen，1 元 = 100 分，OAG 同时在 `exact_properties` 提供精确大整数字符串）存储，比率以基点（rate_bps，10000 bps = 100%，7000 bps = 70%）存储，回答时请同时给出易读的元/百分比与原始精确口径。',
  '3. 【缺证不推断与同名消歧】当 OAG 或函数返回 `evidence_missing: true`、`relation_evidence_missing`、`partial: true`、待补证缺口，或存在多个同名候选主体时，必须如实引用原件状态并呈现缺证边或候选清单，提示人工补证/确认，严禁补数推断通过。',
  '4. 【零账本直写】你没有任何数据库直写、本体发布或案卷封签权限。如需建议业务动作，仅可调用 `mcp__cognitive__validate_*` 预检候选行动提案，并明确说明需由人工在场景工作台审批提交。',
  '5. 【简洁专业输出】请用清晰、紧凑的中文回答，直接给出核查结论、OAG 原件证据定位与下一步可操作建议。',
].join('\n')

export async function runOntologyHarnessTurn(
  adapter: LlmAdapter,
  registeredProviders: readonly string[],
  req: OntologyAgentTurnRequest,
  externalSignal?: AbortSignal,
): Promise<OntologyAgentTurnResult> {
  const startedAt = Date.now()
  const maxSteps = Math.max(1, Math.min(req.maxSteps ?? 8, 16))
  const timeoutMs = Math.max(5_000, Math.min(req.timeoutMs ?? 120_000, 300_000))
  const serverName = sanitizeMcpServerName(req.mcpServerName || 'cognitive')

  const workRoot = await mkdtemp(path.join(tmpdir(), 'cog-dsh-turn-'))
  const dshHome = path.join(workRoot, 'dsh-home')
  const customSkillsRoot = path.join(workRoot, 'compiled-skills')
  await mkdir(dshHome, { recursive: true })
  await mkdir(customSkillsRoot, { recursive: true })

  for (const pack of req.skillPacks ?? []) {
    if (!pack.dshSkillName || !pack.skillMd) continue
    const dir = path.join(customSkillsRoot, pack.dshSkillName)
    await mkdir(dir, { recursive: true })
    await writeFile(path.join(dir, 'SKILL.md'), pack.skillMd, 'utf8')
  }

  const ctx = new Context()
  const callTimestamps = new Map<string, number>()

  try {
    await ctx.plugin(Timer)
    await ctx.plugin(LlmRuntime)
    if (registeredProviders.length > 0) {
      ctx.llm.registerAdapter([...registeredProviders], adapter)
    }
    await ctx.plugin(SessionStore)
    await ctx.plugin(SessionProjectionRegistry)
    await ctx.plugin(LocalFileSystem)
    await ctx.plugin(SystemPrompt, {
      includeHarnessIdentity: false,
      includeRuntimeContext: false,
      persona: ONTOLOGY_PERSONA,
    })
    await ctx.plugin(ToolRuntime)
    await ctx.plugin(NativeToolRegistry)
    await ctx.plugin(AgentRegistry)
    await ctx.plugin(WorkingDirectoryService, { defaultCwd: workRoot })
    await ctx.plugin(SkillRegistry)
    await ctx.plugin(SkillFileSystem, {
      providerName: 'cognitive-compiled-skills',
      includeDefaultRoots: false,
      dshHome,
      agentsHome: path.join(workRoot, 'agents-home'),
      customSkillDirs: [customSkillsRoot],
      watch: false,
    })
    await ctx.plugin(toolSkill)

    // Discover & mount Cognitive's Ontology MCP tools via Streamable HTTP JSON-RPC 2.0
    const mcpSetup = await mountCognitiveMcpTools(ctx, {
      serverName,
      endpointUrl: req.mcpEndpointUrl,
      bearerToken: req.mcpBearerToken,
      allowedTools: req.allowedMcpTools,
    })

    await ctx.plugin(llmRetry)
    await ctx.plugin(AgentLoop, { agents: [], maxParallelToolCalls: 4 })

    // Enforce hard step budget on the Cordis pre-step hook (H0 loop budget)
    let enteredSteps = 0
    ctx.on('agent/pre-step', (stepCtx, next) => {
      enteredSteps++
      if (enteredSteps > maxSteps) {
        return Promise.resolve({ kind: 'reject' as const })
      }
      return next()
    })

    ctx.on('session/event', (_session, event) => {
      if (event.type === 'tool/call') {
        callTimestamps.set(event.data.callId, event.time)
      }
    })

    const listedSkills = await ctx.skills.list({ cwd: workRoot })
    const discoveredSkills = (Array.isArray(listedSkills) ? listedSkills : []).map(s => s.name)

    const handle = await ctx.agents.create({
      sessionId: SessionId(req.sessionId || `dsh-${Date.now()}`),
      agentOptions: {
        provider: req.provider,
        model: req.model,
        cwd: workRoot,
      },
    })

    const turnAbort = new AbortController()
    const timer = setTimeout(() => turnAbort.abort(), timeoutMs)
    const onExternalAbort = (): void => turnAbort.abort()
    externalSignal?.addEventListener('abort', onExternalAbort, { once: true })
    const onTurnAbort = (): void => {
      handle.agent.cancel({ kind: 'hook', reason: 'dsh_turn_timeout_or_cancelled' })
    }
    turnAbort.signal.addEventListener('abort', onTurnAbort, { once: true })

    try {
      const promptBlocks: string[] = []
      if (req.priorTurns && req.priorTurns.length > 0) {
        const recent = req.priorTurns.slice(-4)
        const historyText = recent
          .map((t, i) => `[历史轮次 ${i + 1}]\n用户：${t.user}\n智能体：${t.assistant}`)
          .join('\n\n')
        promptBlocks.push(`<conversation_history>\n${historyText}\n</conversation_history>`)
      }
      if (req.pageContextSummary && req.pageContextSummary.trim().length > 0) {
        promptBlocks.push(`<active_page_context>\n${req.pageContextSummary.trim()}\n</active_page_context>`)
      }
      promptBlocks.push(req.message)

      handle.agent.followup(
        createUserMessage({
          content: [{ type: 'text', text: promptBlocks.join('\n\n') }],
          source: { kind: 'user' },
        }),
      )
      await handle.agent.whenIdle()
    } finally {
      clearTimeout(timer)
      externalSignal?.removeEventListener('abort', onExternalAbort)
      turnAbort.signal.removeEventListener('abort', onTurnAbort)
    }

    const events = handle.agent.session.snapshotEvents()
    const folded = foldSessionEvents(events, serverName, callTimestamps)
    await handle.dispose()

    return {
      sessionId: req.sessionId,
      runtime: '@deepseek-ai/dsh',
      engine: 'cordis',
      provider: req.provider,
      model: req.model,
      turnEndKind: folded.turnEndKind,
      ...(folded.errorMessage ? { errorMessage: folded.errorMessage } : {}),
      answer: folded.answer,
      ...(folded.reasoning ? { reasoning: folded.reasoning } : {}),
      stepCount: folded.stepCount,
      mountedMcpTools: mcpSetup.mountedTools,
      discoveredSkills,
      activatedSkills: folded.activatedSkills,
      trajectory: folded.trajectory,
      usage: folded.usage,
      durationMs: Math.max(1, Date.now() - startedAt),
    }
  } finally {
    await Promise.resolve(ctx.fiber.dispose()).catch(() => undefined)
    await rm(workRoot, { recursive: true, force: true }).catch(() => undefined)
  }
}

async function mountCognitiveMcpTools(
  ctx: Context,
  opts: {
    serverName: string
    endpointUrl: string
    bearerToken: string
    allowedTools?: readonly string[]
  },
): Promise<{ mountedTools: string[] }> {
  let rpcId = 1
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    Accept: 'application/json',
    Authorization: `Bearer ${opts.bearerToken}`,
  }

  const rpcCall = async (
    method: string,
    params?: Record<string, unknown>,
    signal?: AbortSignal,
    notification = false,
  ): Promise<McpJsonRpcResponse | undefined> => {
    const payload: Record<string, unknown> = {
      jsonrpc: '2.0',
      method,
      ...(params !== undefined ? { params } : {}),
      ...(notification ? {} : { id: rpcId++ }),
    }
    const resp = await fetch(opts.endpointUrl, {
      method: 'POST',
      headers,
      body: JSON.stringify(payload),
      signal,
    })
    if (notification) {
      if (!resp.ok) {
        const bodyText = await resp.text()
        throw new Error(`MCP notification ${method} rejected (${resp.status}): ${bodyText}`)
      }
      return undefined
    }
    const text = await resp.text()
    if (!resp.ok) {
      throw new Error(`MCP ${method} HTTP ${resp.status}: ${text}`)
    }
    const decoded = JSON.parse(text) as McpJsonRpcResponse
    if (decoded.error) {
      throw new Error(`MCP ${method} RPC error (${decoded.error.code}): ${decoded.error.message}`)
    }
    return decoded
  }

  // 1. MCP Handshake: initialize -> notifications/initialized -> tools/list
  const initRes = await rpcCall('initialize', {
    protocolVersion: '2024-11-05',
    capabilities: {},
    clientInfo: { name: '@deepseek-ai/dsh-cognitive-agent', version: '0.2.3-alpha.3' },
  })
  const instructions = typeof initRes?.result?.instructions === 'string'
    ? initRes.result.instructions.trim()
    : ''
  if (instructions.length > 0) {
    ctx.systemPrompt.section({
      name: `mcp:${opts.serverName}:instructions`,
      order: 45,
      interpolate: false,
      text: instructions,
    })
  }
  await rpcCall('notifications/initialized', undefined, undefined, true)

  const listRes = await rpcCall('tools/list', {})
  const rawTools = Array.isArray(listRes?.result?.tools)
    ? (listRes.result.tools as McpWireTool[])
    : []

  const allowSet = opts.allowedTools && opts.allowedTools.length > 0
    ? new Set(opts.allowedTools)
    : undefined

  const mountedTools: string[] = []
  for (const wireTool of rawTools) {
    const rawName = wireTool.name?.trim()
    if (!rawName) continue
    if (allowSet && !allowSet.has(rawName) && !allowSet.has(`mcp__${opts.serverName}__${rawName}`)) {
      continue
    }
    const publicName = `mcp__${opts.serverName}__${sanitizeToolSegment(rawName)}`
    const inputSchema = sanitizeJsonSchemaForDsh(wireTool.inputSchema)

    const definition: ToolDefinition = {
      name: publicName,
      description: wireTool.description || `Cognitive Ontology MCP tool ${rawName}`,
      parameters: inputSchema as Record<string, unknown>,
      isConcurrencySafe: () => true,
      output: {
        schema: {
          type: 'object',
          properties: {
            content: { type: 'array', items: {} },
          },
          required: ['content'],
          additionalProperties: false,
        } satisfies JsonSchemaNode,
        render(_args: unknown, value: JsonValue) {
          const result = value as { content?: Array<{ type?: string; text?: string }> }
          const text = (result.content ?? [])
            .map(b => (typeof b?.text === 'string' ? b.text : JSON.stringify(b)))
            .join('\n')
          return [{ type: 'text', text }]
        },
      },
      async execute(args: unknown, exec) {
        const cleanArgs = typeof args === 'object' && args !== null && !Array.isArray(args)
          ? (args as Record<string, unknown>)
          : {}
        const rpc = await rpcCall(
          'tools/call',
          { name: rawName, arguments: cleanArgs },
          exec.signal,
        )
        const toolOut = (rpc?.result ?? {}) as {
          isError?: boolean
          content?: Array<{ type?: string; text?: string }>
        }
        const blocks = Array.isArray(toolOut.content) ? toolOut.content : []
        const joined = blocks.map(b => (typeof b?.text === 'string' ? b.text : JSON.stringify(b))).join('\n')
        if (toolOut.isError) {
          throw new Error(joined || `Ontology MCP tool ${rawName} returned isError=true`)
        }
        return { content: blocks as unknown as JsonValue[] }
      },
    }

    ctx.tools.register(definition)
    mountedTools.push(publicName)
  }

  return { mountedTools }
}

function foldSessionEvents(
  events: readonly SessionEvent[],
  mcpServerName: string,
  callTimestamps: ReadonlyMap<string, number>,
): {
  turnEndKind: string
  errorMessage?: string
  answer: string
  reasoning?: string
  stepCount: number
  activatedSkills: string[]
  trajectory: TrajectoryToolCall[]
  usage: { inputTokens: number; outputTokens: number; totalTokens: number }
} {
  let turnEndKind = 'completed'
  let errorMessage: string | undefined
  let stepCount = 0
  let latestAnswer = ''
  const allTextAnswers: string[] = []
  const reasoningParts: string[] = []
  let inputTokens = 0
  let outputTokens = 0
  let totalTokens = 0

  const pendingCalls = new Map<string, {
    step: number
    dshToolName: string
    rawToolName: string
    kind: 'oag' | 'mcp' | 'skill'
    argumentsJson: string
    startedAt: number
  }>()
  const trajectory: TrajectoryToolCall[] = []
  const activatedSkillsSet = new Set<string>()
  const mcpPrefix = `mcp__${mcpServerName}__`
  const classifyKind = (dshName: string, rawName: string): 'oag' | 'mcp' | 'skill' => {
    if (dshName === 'skill') return 'skill'
    if (rawName.startsWith('oag_')) return 'oag'
    return 'mcp'
  }

  for (const ev of events) {
    switch (ev.type) {
      case 'step/start':
        stepCount = Math.max(stepCount, ev.data.step)
        break
      case 'assistant/message': {
        if (ev.data.usage) {
          inputTokens += ev.data.usage.inputTokens ?? 0
          outputTokens += ev.data.usage.outputTokens ?? 0
          totalTokens += ev.data.usage.totalTokens ?? ((ev.data.usage.inputTokens ?? 0) + (ev.data.usage.outputTokens ?? 0))
        }
        const stepTexts: string[] = []
        for (const block of ev.data.message.content) {
          if (block.type === 'text' && block.text.trim().length > 0) {
            stepTexts.push(block.text.trim())
          } else if (block.type === 'reasoning' && block.text.trim().length > 0) {
            reasoningParts.push(block.text.trim())
          } else if (block.type === 'tool-call') {
            const dshName = block.name
            const isMcp = dshName.startsWith(mcpPrefix)
            const rawName = isMcp ? dshName.slice(mcpPrefix.length) : dshName
            if (dshName === 'skill') {
              try {
                const parsed = JSON.parse(block.arguments) as { name?: string; skill?: string }
                const skName = parsed.name || parsed.skill
                if (skName) activatedSkillsSet.add(skName)
              } catch {
                // ignore malformed JSON
              }
            }
            pendingCalls.set(block.id, {
              step: ev.data.step,
              dshToolName: dshName,
              rawToolName: rawName,
              kind: classifyKind(dshName, rawName),
              argumentsJson: block.arguments,
              startedAt: callTimestamps.get(block.id) ?? ev.time,
            })
          }
        }
        if (stepTexts.length > 0) {
          latestAnswer = stepTexts.join('\n\n')
          allTextAnswers.push(latestAnswer)
        }
        break
      }
      case 'tool/call': {
        const dshName = ev.data.name
        const isMcp = dshName.startsWith(mcpPrefix)
        const rawName = isMcp ? dshName.slice(mcpPrefix.length) : dshName
        if (dshName === 'skill') {
          try {
            const parsed = JSON.parse(ev.data.arguments) as { name?: string; skill?: string }
            const skName = parsed.name || parsed.skill
            if (skName) activatedSkillsSet.add(skName)
          } catch {
            // ignore malformed JSON
          }
        }
        pendingCalls.set(ev.data.callId, {
          step: ev.data.step,
          dshToolName: dshName,
          rawToolName: rawName,
          kind: classifyKind(dshName, rawName),
          argumentsJson: ev.data.arguments,
          startedAt: callTimestamps.get(ev.data.callId) ?? ev.time,
        })
        break
      }
      case 'tool/result': {
        const callId = ev.data.message.toolCallId ?? ev.data.message.source.callId
        const call = pendingCalls.get(callId)
        const outText = ev.data.message.content
          .map(b => (b.type === 'text' ? b.text : JSON.stringify(b)))
          .join('\n')
        if (call) {
          trajectory.push({
            step: call.step,
            callId,
            dshToolName: call.dshToolName,
            rawToolName: call.rawToolName,
            kind: call.kind,
            argumentsJson: call.argumentsJson,
            outputText: outText,
            isError: ev.data.message.isError === true,
            durationMs: Math.max(1, ev.time - call.startedAt),
          })
          pendingCalls.delete(callId)
        }
        break
      }
      case 'turn/end': {
        turnEndKind = ev.data.reason.kind
        if (ev.data.reason.kind === 'error') {
          errorMessage = ev.data.reason.error.message
        }
        break
      }
    }
  }

  return {
    turnEndKind,
    ...(errorMessage ? { errorMessage } : {}),
    answer: latestAnswer || allTextAnswers.at(-1) || '',
    ...(reasoningParts.length > 0 ? { reasoning: reasoningParts.join('\n\n') } : {}),
    stepCount,
    activatedSkills: [...activatedSkillsSet],
    trajectory,
    usage: { inputTokens, outputTokens, totalTokens },
  }
}

function sanitizeMcpServerName(raw: string): string {
  const clean = raw.replace(/[^A-Za-z0-9_-]/g, '_').slice(0, 24)
  return clean || 'cognitive'
}

function sanitizeToolSegment(raw: string): string {
  return raw.replace(/[^A-Za-z0-9_-]/g, '_').slice(0, 48)
}

function sanitizeJsonSchemaForDsh(raw: Record<string, unknown> | undefined): JsonSchemaNode {
  if (!raw || typeof raw !== 'object') {
    return { type: 'object', properties: {}, additionalProperties: false }
  }
  const props = raw.properties && typeof raw.properties === 'object' && !Array.isArray(raw.properties)
    ? (raw.properties as Record<string, unknown>)
    : {}
  const cleanProps: Record<string, JsonSchemaNode> = {}
  for (const [k, v] of Object.entries(props)) {
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      const propObj = v as Record<string, unknown>
      const t = typeof propObj.type === 'string' ? propObj.type : 'string'
      const entry: Record<string, unknown> = { type: t }
      if (typeof propObj.description === 'string') entry.description = propObj.description
      if (Array.isArray(propObj.enum)) entry.enum = propObj.enum
      if (t === 'array') {
        entry.items = propObj.items && typeof propObj.items === 'object' ? propObj.items : { type: 'string' }
      }
      if (t === 'object') {
        entry.properties = {}
        entry.additionalProperties = true
      }
      cleanProps[k] = entry as JsonSchemaNode
    }
  }
  const required = Array.isArray(raw.required)
    ? raw.required.filter((r): r is string => typeof r === 'string' && Object.hasOwn(cleanProps, r))
    : undefined
  return {
    type: 'object',
    properties: cleanProps,
    ...(required && required.length > 0 ? { required } : {}),
    additionalProperties: raw.additionalProperties === true,
  } as JsonSchemaNode
}
