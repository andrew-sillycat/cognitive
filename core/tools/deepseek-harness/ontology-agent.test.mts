import assert from 'node:assert/strict'
import { createServer } from 'node:http'
import test from 'node:test'
import {
  LlmAdapter,
  ToolCallId,
  type GenerateOptions,
  type StreamChunk,
} from '@deepseek-ai/dsh-llm'
import { Client } from '@modelcontextprotocol/sdk/client/index.js'
import { StreamableHTTPClientTransport } from '@modelcontextprotocol/sdk/client/streamableHttp.js'
import { runOntologyHarnessTurn } from './ontology-agent.mts'

/**
 * Offline deterministic LlmAdapter that inspects advertised tools (`skill` + `mcp__cognitive__*`),
 * first loads the compiled Cognitive `SKILL.md` (`skill-guarantee-review`), then invokes
 * Cognitive's MCP tool `mcp__cognitive__query_guarantee_review`, and finally produces a grounded
 * verdict without ever performing arithmetic itself.
 */
class ScriptedOntologyModel extends LlmAdapter {
  step = 0
  seenToolNames: string[] = []

  override async listModels(provider: string) {
    return [{ provider, id: 'deepseek-v4-pro', name: 'DeepSeek V4 Pro' }]
  }

  override async *stream(options: GenerateOptions): AsyncIterable<StreamChunk> {
    this.step++
    this.seenToolNames = (options.tools ?? []).map(t => t.name)

    if (this.step === 1) {
      const id = ToolCallId('call_skill_1')
      const args = JSON.stringify({ name: 'skill-guarantee-review' })
      yield { type: 'block-start', index: 0, blockType: 'tool-call' }
      yield { type: 'tool-call-delta', index: 0, id, name: 'skill', argumentsDelta: args }
      yield { type: 'block-end', index: 0, block: { type: 'tool-call', id, name: 'skill', arguments: args } }
      yield { type: 'usage', usage: { inputTokens: 120, outputTokens: 24, totalTokens: 144 } }
      yield { type: 'finish', reason: { kind: 'tool-calls' } }
      return
    }

    if (this.step === 2) {
      const id = ToolCallId('call_oag_2')
      const args = JSON.stringify({ object_ids: ['ORG-A'], relation_types: ['external_guarantee'], direction: 'both' })
      yield { type: 'block-start', index: 0, blockType: 'tool-call' }
      yield {
        type: 'tool-call-delta',
        index: 0,
        id,
        name: 'mcp__cognitive__oag_evidence_explain',
        argumentsDelta: args,
      }
      yield {
        type: 'block-end',
        index: 0,
        block: { type: 'tool-call', id, name: 'mcp__cognitive__oag_evidence_explain', arguments: args },
      }
      yield { type: 'usage', usage: { inputTokens: 190, outputTokens: 28, totalTokens: 218 } }
      yield { type: 'finish', reason: { kind: 'tool-calls' } }
      return
    }

    if (this.step === 3) {
      const id = ToolCallId('call_mcp_3')
      const args = JSON.stringify({ subject_id: 'ORG-A', as_of: '2026-12-25' })
      yield { type: 'block-start', index: 0, blockType: 'tool-call' }
      yield {
        type: 'tool-call-delta',
        index: 0,
        id,
        name: 'mcp__cognitive__query_guarantee_review',
        argumentsDelta: args,
      }
      yield {
        type: 'block-end',
        index: 0,
        block: { type: 'tool-call', id, name: 'mcp__cognitive__query_guarantee_review', arguments: args },
      }
      yield { type: 'usage', usage: { inputTokens: 260, outputTokens: 32, totalTokens: 292 } }
      yield { type: 'finish', reason: { kind: 'tool-calls' } }
      return
    }

    const answer = '【同控关联担保核查回执】主体 ORG-A（青川制造）担保敞口 4,800.00 万元（4800000000 分），命中复核线（decision_code=review），且存在担保合同缺证，需转人工补证复核。'
    yield { type: 'block-start', index: 0, blockType: 'text' }
    yield { type: 'text-delta', index: 0, text: answer }
    yield { type: 'block-end', index: 0, block: { type: 'text', text: answer } }
    yield { type: 'usage', usage: { inputTokens: 340, outputTokens: 56, totalTokens: 396 } }
    yield { type: 'finish', reason: { kind: 'stop' } }
  }
}

test('Ontology DSH Agent discovers compiled SKILL.md and executes Cognitive MCP JSON-RPC tools with zero shell/write exposure', async (t) => {
  const observedMcpMethods: string[] = []
  const observedBearer: string[] = []

  const mcpServer = createServer(async (req, res) => {
    observedBearer.push(req.headers.authorization ?? '')
    const chunks: Buffer[] = []
    for await (const c of req) chunks.push(Buffer.isBuffer(c) ? c : Buffer.from(c))
    const rpc = JSON.parse(Buffer.concat(chunks).toString('utf8')) as {
      id?: number
      method: string
      params?: { name?: string; arguments?: Record<string, unknown> }
    }
    observedMcpMethods.push(rpc.method)

    if (rpc.method === 'initialize') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({
        jsonrpc: '2.0',
        id: rpc.id,
        result: {
          protocolVersion: '2024-11-05',
          serverInfo: { name: 'cognitive-ontology-mcp', version: '2.1.0' },
          instructions: '只读本体 MCP 契约：严禁越权写入。',
          capabilities: { tools: {} },
        },
      }))
      return
    }

    if (rpc.method === 'notifications/initialized') {
      res.writeHead(202).end()
      return
    }

    if (rpc.method === 'tools/list') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({
        jsonrpc: '2.0',
        id: rpc.id,
        result: {
          tools: [
            {
              name: 'oag_evidence_explain',
              description: '通过 OAG 溯源关系原件证据定位与采信解释',
              inputSchema: {
                type: 'object',
                properties: {
                  object_ids: { type: 'array', items: { type: 'string' } },
                  relation_types: { type: 'array', items: { type: 'string' } },
                  direction: { type: 'string' },
                },
              },
            },
            {
              name: 'query_guarantee_review',
              description: '执行同控关联担保复核 (guarantee_review@1.1.0)',
              inputSchema: {
                type: 'object',
                properties: {
                  subject_id: { type: 'string' },
                  as_of: { type: 'string' },
                },
                required: ['subject_id', 'as_of'],
              },
            },
            {
              name: 'unlisted_tool_filtered_out',
              description: '不应暴露给受限技能作用域',
              inputSchema: { type: 'object', properties: {} },
            },
          ],
        },
      }))
      return
    }

    if (rpc.method === 'tools/call') {
      if (rpc.params?.name === 'oag_evidence_explain') {
        res.writeHead(200, { 'Content-Type': 'application/json' })
        res.end(JSON.stringify({
          jsonrpc: '2.0',
          id: rpc.id,
          result: {
            isError: false,
            content: [
              {
                type: 'text',
                text: JSON.stringify({
                  data_scope: { origin: 'central', range: 'authorized_tenant' },
                  evidence: [{ evidence_id: 'provenance:8', document_id: 'M28-GUAR-ORG-B-A', locator: '第 3 页 第 2 段' }],
                }),
              },
            ],
          },
        }))
        return
      }
      assert.equal(rpc.params?.name, 'query_guarantee_review')
      assert.deepEqual(rpc.params?.arguments, { subject_id: 'ORG-A', as_of: '2026-12-25' })
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({
        jsonrpc: '2.0',
        id: rpc.id,
        result: {
          isError: false,
          content: [
            {
              type: 'text',
              text: JSON.stringify({
                apiName: 'guarantee_review',
                version: '1.1.0',
                outputs: { decision_code: 'review', total_guarantee_fen: 4800000000, evidence_gap: 'M28_MISSING' },
              }),
            },
          ],
        },
      }))
      return
    }

    res.writeHead(404).end()
  })

  await new Promise<void>(resolve => mcpServer.listen(0, '127.0.0.1', () => resolve()))
  t.after(() => new Promise<void>(resolve => mcpServer.close(() => resolve())))
  const addr = mcpServer.address()
  assert.ok(addr && typeof addr !== 'string')

  const skillMd = [
    '---',
    'name: skill-guarantee-review',
    'description: "核查企业同控关联对外担保敞口与缺证情况"',
    'whenToUse: "关联担保 / 同控担保核查"',
    'metadata:',
    '  skill_id: "skill_guarantee_review"',
    '  target_runtime: "@deepseek-ai/dsh"',
    '---',
    '',
    '# 关联担保核查技能',
    '必须调用 `mcp__cognitive__query_guarantee_review`，零公式副本。',
  ].join('\n')

  const model = new ScriptedOntologyModel()
  const result = await runOntologyHarnessTurn(model, ['pangu'], {
    sessionId: 'test-onto-dsh-1',
    provider: 'pangu',
    model: 'deepseek-v4-pro',
    mcpEndpointUrl: `http://127.0.0.1:${addr.port}/mcp`,
    mcpBearerToken: 'grant-token-xyz',
    mcpServerName: 'cognitive',
    allowedMcpTools: ['oag_evidence_explain', 'query_guarantee_review'],
    skillPacks: [
      {
        skillId: 'skill_guarantee_review',
        dshSkillName: 'skill-guarantee-review',
        skillMd,
        bundleDigest: 'sha256:abc',
      },
    ],
    pageContextSummary: '当前页面：对象探索 · 选中实例 ORG-A（样例·青川制造）',
    message: '请核查青川制造的同控关联担保情况',
  })

  assert.equal(result.runtime, '@deepseek-ai/dsh')
  assert.equal(result.engine, 'cordis')
  assert.equal(result.turnEndKind, 'completed')
  assert.equal(result.stepCount, 4)
  assert.deepEqual(result.discoveredSkills, ['skill-guarantee-review'])
  assert.deepEqual(result.activatedSkills, ['skill-guarantee-review'])
  assert.deepEqual(result.mountedMcpTools, [
    'mcp__cognitive__oag_evidence_explain',
    'mcp__cognitive__query_guarantee_review',
  ])
  // Verify zero bash / fs write / unlisted tools leaked to the model
  assert.ok(!model.seenToolNames.includes('bash'))
  assert.ok(!model.seenToolNames.includes('write'))
  assert.ok(!model.seenToolNames.includes('mcp__cognitive__unlisted_tool_filtered_out'))
  assert.ok(model.seenToolNames.includes('skill'))
  assert.ok(model.seenToolNames.includes('mcp__cognitive__oag_evidence_explain'))
  assert.ok(model.seenToolNames.includes('mcp__cognitive__query_guarantee_review'))

  assert.equal(result.trajectory.length, 3)
  assert.equal(result.trajectory[0]?.kind, 'skill')
  assert.equal(result.trajectory[0]?.dshToolName, 'skill')
  assert.equal(result.trajectory[1]?.kind, 'oag')
  assert.equal(result.trajectory[1]?.dshToolName, 'mcp__cognitive__oag_evidence_explain')
  assert.ok(result.trajectory[1]?.outputText.includes('M28-GUAR-ORG-B-A'))
  assert.equal(result.trajectory[2]?.kind, 'mcp')
  assert.equal(result.trajectory[2]?.dshToolName, 'mcp__cognitive__query_guarantee_review')
  assert.equal(result.trajectory[2]?.isError, false)
  assert.ok(result.trajectory[2]?.outputText.includes('4800000000'))
  assert.ok(result.answer.includes('4,800.00 万元'))
  assert.equal(result.usage.totalTokens, 1050)
  assert.deepEqual(observedMcpMethods, ['initialize', 'notifications/initialized', 'tools/list', 'tools/call', 'tools/call'])
  assert.ok(observedBearer.every(h => h === 'Bearer grant-token-xyz'))
})

test('Official @deepseek-ai/dsh-mcp-manager connects via streamable-http to Cognitive OSDK MCP grammar', async (t) => {
  const osdkMcpServer = createServer(async (req, res) => {
    if (req.headers.authorization !== 'Bearer osdk_demo.secret') {
      res.writeHead(401, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({ code: 'OSDK_UNAUTHORIZED' }))
      return
    }
    if (req.method !== 'POST') {
      res.writeHead(405).end('mcp endpoint accepts POST only')
      return
    }
    const chunks: Buffer[] = []
    for await (const c of req) chunks.push(Buffer.isBuffer(c) ? c : Buffer.from(c))
    const rpc = JSON.parse(Buffer.concat(chunks).toString('utf8')) as {
      id?: number
      method: string
      params?: { protocolVersion?: string; name?: string }
    }
    if (rpc.id === undefined) {
      res.writeHead(202).end()
      return
    }
    if (rpc.method === 'initialize') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({
        jsonrpc: '2.0',
        id: rpc.id,
        result: {
          protocolVersion: rpc.params?.protocolVersion || '2024-11-05',
          serverInfo: { name: 'APP_CREDIT_DD_OSDK', version: '1.0' },
          instructions: 'Cognitive OSDK OAG MCP Gateway',
          capabilities: { tools: { listChanged: true }, resources: {} },
        },
      }))
      return
    }
    if (rpc.method === 'tools/list') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({
        jsonrpc: '2.0',
        id: rpc.id,
        result: {
          tools: [
            {
              name: 'oag_object_query',
              description: '通过 OAG 检索已生效本体对象',
              inputSchema: {
                type: 'object',
                additionalProperties: false,
                properties: { entity_type: { type: 'string' }, text: { type: 'string' } },
                required: ['entity_type'],
              },
            },
          ],
        },
      }))
      return
    }
    if (rpc.method === 'resources/list') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({ jsonrpc: '2.0', id: rpc.id, result: { resources: [] } }))
      return
    }
    if (rpc.method === 'resources/templates/list') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({ jsonrpc: '2.0', id: rpc.id, result: { resourceTemplates: [] } }))
      return
    }
    res.writeHead(404).end()
  })

  await new Promise<void>(resolve => osdkMcpServer.listen(0, '127.0.0.1', () => resolve()))
  t.after(() => new Promise<void>(resolve => osdkMcpServer.close(() => resolve())))
  const addr = osdkMcpServer.address()
  assert.ok(addr && typeof addr !== 'string')

  const client = new Client({ name: 'dsh-mcp-client', version: '0.2.3' }, { capabilities: {} })
  const transport = new StreamableHTTPClientTransport(
    new URL(`http://127.0.0.1:${addr.port}/api/osdk/v2/apps/APP_CREDIT_DD_OSDK/mcp`),
    { requestInit: { headers: { Authorization: 'Bearer osdk_demo.secret' } } },
  )
  try {
    await client.connect(transport)
    assert.equal(client.getInstructions(), 'Cognitive OSDK OAG MCP Gateway')
    const listed = await client.listTools()
    assert.equal(listed.tools.length, 1)
    assert.equal(listed.tools[0]?.name, 'oag_object_query')
    const resList = await client.listResources()
    assert.deepEqual(resList.resources, [])
    const tmplList = await client.listResourceTemplates()
    assert.deepEqual(tmplList.resourceTemplates, [])
  } finally {
    await client.close()
  }
})
