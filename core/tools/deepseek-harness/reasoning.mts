import type LlmRuntime from '@deepseek-ai/dsh-llm'
import { BlockAssembler } from '@deepseek-ai/dsh-llm'

interface Task {
  readonly releaseRef: string
  readonly task: string
  readonly modelRef: string
}

/** Per-request decision from a trusted policy source, never supplied by a model or a form. */
export interface ApprovedBinding extends Task {
  readonly provider: string
  readonly model: string
}

type Outcome =
  | { status: 'candidate', requestedRoute: { provider: string, model: string }, value: Record<string, unknown> }
  | { status: 'needs_human_review', reason: string }

function review(reason: string): Outcome {
  return { status: 'needs_human_review', reason }
}

// The route identifies what DSH was asked to run. It cannot attest the upstream deployment.
export async function invokeCandidate(
  llm: LlmRuntime,
  binding: ApprovedBinding | undefined,
  request: Task & { readonly input: string },
  signal: AbortSignal,
): Promise<Outcome> {
  if (!binding || binding.releaseRef !== request.releaseRef || binding.task !== request.task
    || binding.modelRef !== request.modelRef) return review('binding_mismatch')
  const { provider, model } = binding
  const fields = [provider, model, binding.releaseRef, binding.task, binding.modelRef]
  if (fields.some(v => typeof v !== 'string' || !v || v.trim() !== v || /^(auto|latest)$/i.test(v))) {
    return review('invalid_binding')
  }
  const { input } = request
  try {
    signal.throwIfAborted()
    const listed = await llm.isModelInCatalog(provider, model)
    signal.throwIfAborted()
    if (!listed) return review('model_not_listed')
    const call = await llm.prepareCall({ provider, model }, signal)
    signal.throwIfAborted()
    const stream = call.stream({
      ...call.config,
      messages: [{ role: 'user', content: [{ type: 'text', text: input }] }],
      signal,
    })
    const reply = new BlockAssembler()
    let stopped = false
    for await (const chunk of stream) {
      signal.throwIfAborted()
      if (stopped) return review('invalid_output')
      if (chunk.type === 'finish') {
        if (chunk.reason.kind !== 'stop') return review('incomplete_response')
        stopped = true
      }
      reply.push(chunk)
    }
    signal.throwIfAborted()
    // BlockAssembler defaults to stop even without a finish chunk. Require an explicit stop.
    if (!stopped) return review('incomplete_response')
    const blocks = reply.blocks().filter(block => block.type !== 'reasoning')
    if (blocks.length !== 1 || blocks[0]?.type !== 'text') return review('invalid_output')
    let value: unknown
    try {
      value = JSON.parse(blocks[0].text)
    } catch {
      return review('invalid_output')
    }
    if (!value || typeof value !== 'object' || Array.isArray(value)) return review('invalid_output')
    return { status: 'candidate', requestedRoute: { provider, model }, value: value as Record<string, unknown> }
  } catch {
    // Provider exception messages can contain request material.
    return review(signal.aborted ? 'cancelled' : 'provider_error')
  }
}
