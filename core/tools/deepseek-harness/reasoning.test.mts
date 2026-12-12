import assert from 'node:assert/strict'
import test from 'node:test'
import { Context } from '@deepseek-ai/cordis'
import LlmRuntime, { LlmAdapter, type GenerateOptions, type StreamChunk } from '@deepseek-ai/dsh-llm'
import { invokeCandidate } from './reasoning.mts'

const request = {
  releaseRef: 'test-release-1',
  task: 'extract-revenue',
  modelRef: 'test-model-v1',
  input: '合成财报示例，营业收入 100 元。',
}
const binding = {
  releaseRef: request.releaseRef,
  task: request.task,
  modelRef: request.modelRef,
  provider: 'pangu',
  model: 'glm-5.4',
}

class OfflineProvider extends LlmAdapter {
  readonly calls: GenerateOptions[] = []
  catalogReads = 0

  override async listModels(provider: string) {
    this.catalogReads++
    return [{ provider, id: 'glm-5.4', name: 'Test GLM' }]
  }

  async *stream(options: GenerateOptions): AsyncIterable<StreamChunk> {
    this.calls.push(options)
    const text = '{"amount":"100"}'
    yield { type: 'block-start', index: 0, blockType: 'text' }
    yield { type: 'text-delta', index: 0, text }
    yield { type: 'block-end', index: 0, block: { type: 'text', text } }
    yield { type: 'finish', reason: { kind: 'stop' } }
  }
}

async function setup(provider = new OfflineProvider()) {
  const ctx = new Context()
  await ctx.plugin(LlmRuntime)
  const unregister = ctx.llm.registerAdapter(['pangu'], provider)
  return { llm: ctx.llm, provider, unregister }
}

test('DSH dispatches only the bound route and returns an unverified candidate', async t => {
  const { llm, provider, unregister } = await setup()
  t.after(unregister)
  const result = await invokeCandidate(llm, binding, request, new AbortController().signal)
  assert.deepEqual(result, {
    status: 'candidate', requestedRoute: { provider: 'pangu', model: 'glm-5.4' },
    value: { amount: '100' },
  })
  assert.equal(provider.calls.length, 1)
  const [call] = provider.calls
  assert.ok(call)
  assert.equal(call.provider, 'pangu')
  assert.equal(call.model, 'glm-5.4')
  assert.deepEqual(call.messages, [{ role: 'user', content: [{ type: 'text', text: request.input }] }])
  assert.equal(call.tools, undefined)
})

test('a missing, stale or floating grant never reaches provider discovery or inference', async t => {
  const { llm, provider, unregister } = await setup()
  t.after(unregister)
  for (const grant of [
    undefined,
    { ...binding, releaseRef: 'old' },
    { ...binding, task: 'other' },
    { ...binding, modelRef: 'unknown' },
    { ...binding, model: 'auto' },
    { ...binding, model: 'latest' },
    { ...binding, provider: '' },
  ]) {
    const result = await invokeCandidate(llm, grant, request, new AbortController().signal)
    assert.equal(result.status, 'needs_human_review')
  }
  assert.equal(provider.catalogReads, 0)
  assert.equal(provider.calls.length, 0)
})

test('a registered provider cannot serve an unlisted route', async t => {
  const { llm, provider, unregister } = await setup()
  t.after(unregister)
  const result = await invokeCandidate(llm, { ...binding, model: 'unlisted' }, request, new AbortController().signal)
  assert.deepEqual(result, { status: 'needs_human_review', reason: 'model_not_listed' })
  assert.equal(provider.calls.length, 0)
})

test('a stopped task does not perform discovery, and a revoked task drops late output', async t => {
  const stopped = AbortSignal.abort()
  const revoked = new AbortController()
  class LateProvider extends OfflineProvider {
    override async *stream(options: GenerateOptions) {
      revoked.abort()
      yield* super.stream(options)
    }
  }
  const { llm, provider, unregister } = await setup(new LateProvider())
  t.after(unregister)
  const expected = { status: 'needs_human_review', reason: 'cancelled' }
  assert.deepEqual(await invokeCandidate(llm, binding, request, stopped), expected)
  assert.equal(provider.catalogReads, 0)
  assert.equal(provider.calls.length, 0)
  assert.deepEqual(await invokeCandidate(llm, binding, request, revoked.signal), expected)
  assert.equal(provider.calls.length, 1)
  assert.equal(provider.calls[0]?.signal, revoked.signal)
})

test('a plausible JSON prefix is discarded on truncation, tool requests or provider failure', async t => {
  for (const finish of ['max-tokens', 'tool-calls', 'missing', 'error'] as const) {
    class Interrupted extends OfflineProvider {
      override async *stream(options: GenerateOptions): AsyncIterable<StreamChunk> {
        for await (const chunk of super.stream(options)) {
          if (chunk.type !== 'finish') yield chunk
        }
        if (finish === 'error') throw new Error('private provider detail')
        if (finish !== 'missing') yield { type: 'finish', reason: { kind: finish } }
      }
    }
    const { llm, provider, unregister } = await setup(new Interrupted())
    t.after(unregister)
    const result = await invokeCandidate(llm, binding, request, new AbortController().signal)
    assert.equal(result.status, 'needs_human_review', finish)
    assert.ok(!('value' in result))
    assert.ok(!JSON.stringify(result).includes('private provider detail'))
    assert.equal(provider.calls.length, 1)
  }
})

test('delta-only streams must contain one JSON object', async t => {
  for (const text of ['{"amount":"100"}', 'null', '[]', 'not JSON']) {
    class DeltaProvider extends OfflineProvider {
      override async *stream(): AsyncIterable<StreamChunk> {
        yield { type: 'text-delta', index: 0, text }
        yield { type: 'finish', reason: { kind: 'stop' } }
      }
    }
    const { llm, unregister } = await setup(new DeltaProvider())
    t.after(unregister)
    const result = await invokeCandidate(llm, binding, request, new AbortController().signal)
    if (text.startsWith('{')) {
      assert.equal(result.status, 'candidate')
      assert.deepEqual(result.value, { amount: '100' })
    } else {
      assert.deepEqual(result, { status: 'needs_human_review', reason: 'invalid_output' })
    }
  }
})
