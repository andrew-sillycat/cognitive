/**
 * Local loopback HTTP bridge hosting the DeepSeek Harness (`@deepseek-ai/dsh`)
 * Ontology Agent Spine for Cognitive's Go server.
 *
 * Security invariants:
 * - Binds strictly to `127.0.0.1` (ephemeral or configured port).
 * - Requires exact `X-DSH-Bridge-Secret` header on every request.
 * - Reads approved LLM gateway credentials from a root-owned/0600 JSON config file
 *   passed via `COGNITIVE_DSH_CONFIG_FILE` (never CLI argv) and never echoes secrets.
 */
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http'
import { readFile } from 'node:fs/promises'
import { timingSafeEqual } from 'node:crypto'
import { CognitiveOpenAiAdapter, type ApprovedModelConfig } from './openai-adapter.mts'
import { runOntologyHarnessTurn, type OntologyAgentTurnRequest } from './ontology-agent.mts'

interface BridgeStartupConfig {
  readonly port?: number
  readonly bridgeSecret: string
  readonly models: readonly ApprovedModelConfig[]
}

function secretsMatch(expected: string, actual: string | undefined): boolean {
  if (!expected || !actual) return false
  const a = Buffer.from(expected, 'utf8')
  const b = Buffer.from(actual, 'utf8')
  if (a.length !== b.length) return false
  return timingSafeEqual(a, b)
}

async function readJsonBody<T>(req: IncomingMessage, maxBytes = 2 * 1024 * 1024): Promise<T> {
  const chunks: Buffer[] = []
  let total = 0
  for await (const chunk of req) {
    const buf = Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk)
    total += buf.length
    if (total > maxBytes) {
      throw new Error('payload_too_large')
    }
    chunks.push(buf)
  }
  return JSON.parse(Buffer.concat(chunks).toString('utf8')) as T
}

function writeJson(res: ServerResponse, status: number, payload: unknown): void {
  res.writeHead(status, {
    'Content-Type': 'application/json; charset=utf-8',
    'Cache-Control': 'no-store',
  })
  res.end(JSON.stringify(payload))
}

export async function startOntologyDshBridgeServer(cfg: BridgeStartupConfig): Promise<{
  port: number
  close: () => Promise<void>
}> {
  const adapter = new CognitiveOpenAiAdapter(cfg.models)
  let providers = [...new Set(cfg.models.map(m => m.provider))]

  const server = createServer(async (req, res) => {
    const headerSecret = typeof req.headers['x-dsh-bridge-secret'] === 'string'
      ? req.headers['x-dsh-bridge-secret']
      : undefined
    if (!secretsMatch(cfg.bridgeSecret, headerSecret)) {
      writeJson(res, 401, { code: 'unauthorized', message: 'invalid bridge secret' })
      return
    }

    if (req.method === 'GET' && req.url === '/v1/health') {
      writeJson(res, 200, {
        ok: true,
        runtime: '@deepseek-ai/dsh',
        engine: 'cordis',
        version: '0.2.3-alpha.3',
        providers,
        modelCount: cfg.models.length,
      })
      return
    }

    if (req.method === 'POST' && req.url === '/v1/models') {
      try {
        const body = await readJsonBody<{ models: ApprovedModelConfig[] }>(req)
        providers = adapter.replaceModels(body.models ?? [])
        writeJson(res, 200, { ok: true, providers })
      } catch (err) {
        writeJson(res, 400, { code: 'bad_request', message: err instanceof Error ? err.message : String(err) })
      }
      return
    }

    if (req.method === 'POST' && req.url === '/v1/turns') {
      const abort = new AbortController()
      res.on('close', () => {
        if (!res.writableEnded) abort.abort()
      })
      try {
        const turnReq = await readJsonBody<OntologyAgentTurnRequest>(req)
        const result = await runOntologyHarnessTurn(adapter, providers, turnReq, abort.signal)
        writeJson(res, 200, result)
      } catch (err) {
        writeJson(res, 500, {
          code: 'dsh_turn_failed',
          message: err instanceof Error ? err.message : String(err),
        })
      }
      return
    }

    writeJson(res, 404, { code: 'not_found', message: 'unknown DSH bridge endpoint' })
  })

  await new Promise<void>((resolve, reject) => {
    server.once('error', reject)
    server.listen(cfg.port ?? 0, '127.0.0.1', () => resolve())
  })

  const addr = server.address()
  if (!addr || typeof addr === 'string') {
    throw new Error('DSH bridge failed to bind loopback TCP port')
  }

  return {
    port: addr.port,
    close: () => new Promise<void>((resolve, reject) => {
      server.close(err => (err ? reject(err) : resolve()))
    }),
  }
}

if (import.meta.main) {
  const cfgPath = process.env.COGNITIVE_DSH_CONFIG_FILE
  if (!cfgPath) {
    process.stderr.write('COGNITIVE_DSH_CONFIG_FILE is required\n')
    process.exit(1)
  }
  const raw = await readFile(cfgPath, 'utf8')
  const parsed = JSON.parse(raw) as BridgeStartupConfig
  const handle = await startOntologyDshBridgeServer(parsed)
  // Print exact JSON handshake line to stdout so the Go parent reads the bound port
  process.stdout.write(JSON.stringify({ ready: true, port: handle.port, runtime: '@deepseek-ai/dsh' }) + '\n')

  const shutdown = (): void => {
    void handle.close().finally(() => process.exit(0))
  }
  process.on('SIGINT', shutdown)
  process.on('SIGTERM', shutdown)
}
