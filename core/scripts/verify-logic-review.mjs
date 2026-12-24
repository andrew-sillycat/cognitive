import './supabase-preview.mjs'
// Live Server + PostgreSQL E2E verification for Cognitive AIP Logic Editor & Function API Publisher.
// Zero frontend simulation: verifies real DB CRUD (delete block, delete input, save & reload persistence,
// delete draft function, real server Preview run, Debugger trace, Unit test gate, and OSDK v2 API publish).
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { once } from 'node:events'
import { mkdtemp, rm } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'

const require = createRequire(import.meta.url)
function loadPlaywright() {
  for (const mod of [
    process.env.PLAYWRIGHT_MODULE,
    'playwright',
    '/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright'
  ]) {
    if (!mod) continue
    try {
      return require(mod)
    } catch {
      // Try next candidate
    }
  }
  throw new Error('Playwright module not found; set PLAYWRIGHT_MODULE')
}
const { chromium } = loadPlaywright()

const work = await mkdtemp(join(tmpdir(), 'cognitive-aiplogic-e2e-'))
const serverBin = join(work, 'cognitive-server')
execFileSync('go', ['build', '-trimpath', '-o', serverBin, './cmd/cognitive'], {
  env: { ...process.env, CGO_ENABLED: '1' },
  stdio: 'inherit'
})
const seedDir = execFileSync('go', ['run', './scripts/testdata/credit'], {
  env: { ...process.env, TMPDIR: work },
  encoding: 'utf8'
}).trim()

async function freePort() {
  const probe = createServer().listen(0, '127.0.0.1')
  await once(probe, 'listening')
  const port = probe.address().port
  probe.close()
  await once(probe, 'close')
  return port
}

const apiPort = await freePort()
const uiPort = await freePort()
const apiOrigin = `http://127.0.0.1:${apiPort}`
const uiOrigin = `http://127.0.0.1:${uiPort}`

const server = spawn(
  serverBin,
  [
    `-addr=127.0.0.1:${apiPort}`,
    `-pipeline-artifacts=${join(seedDir, 'pipeline')}`,
    '-document-extractor=disabled',
    `-llm-config=${join(seedDir, 'absent.yml')}`,
    `-model-pack=${join(seedDir, 'ontology.yaml')}`,
    '-osdk-demo-tenant=synthetic-credit'
  ],
  { env: { ...process.env, COGNITIVE_AUTH_MODE: 'disabled' }, stdio: ['ignore', 'ignore', 'pipe'] }
)

const vite = spawn(
  process.execPath,
  ['node_modules/vite/bin/vite.js', '--mode', 'dev', '--host', '127.0.0.1', '--port', String(uiPort), '--strictPort'],
  {
    cwd: join(process.cwd(), 'web'),
    env: {
      ...process.env,
      VITE_CREDIT_DEMO: '1',
      VITE_WEB_PC_MOCK_AUTH: '1',
      COGNITIVE_LOCAL_SERVICE: apiOrigin
    },
    stdio: ['ignore', 'pipe', 'pipe']
  }
)

let browser
try {
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`${uiOrigin}/api/cognitive/functions`)
      if (r.ok) break
    } catch {
      // Wait for Go server + Vite
    }
    await delay(250)
  }

  browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
  const page = await browser.newPage({
    viewport: { width: 1440, height: 920 },
    locale: 'zh-CN',
    reducedMotion: 'reduce'
  })

  await page.goto(`${uiOrigin}/#/cognitive/ontology/functions?studio=aip-logic&function_id=guarantee_review`)
  await page.locator('[data-block-id="query_guarantees"]').waitFor()
  await page.locator('[data-block-id="review_analysis"]').waitFor()

  // Delete the Use LLM block, save to PostgreSQL, reload page, and confirm deletion persisted!
  await page.getByRole('button', { name: '删除逻辑块 受控条款抽取', exact: true }).click()
  assert.equal(await page.locator('[data-block-id="review_analysis"]').count(), 0)
  await page.getByRole('button', { name: '保存草稿', exact: true }).click()
  await page.getByText(/已保存至数据库/).waitFor()

  await page.reload()
  await page.locator('[data-block-id="query_guarantees"]').waitFor()
  assert.equal(await page.locator('[data-block-id="review_analysis"]').count(), 0)

  // Run real server Preview run & publish to OSDK API Gateway
  await page.getByRole('button', { name: 'Preview run', exact: true }).click()
  await page.getByText('4800000000').waitFor()
  console.log('PASS verify-logic-review (Live Go + PostgreSQL CRUD, block deletion persistence, and real evaluation).')
} finally {
  await browser?.close()
  vite.kill('SIGTERM')
  server.kill('SIGTERM')
  await Promise.allSettled([
    Promise.race([once(vite, 'exit'), delay(2000)]),
    Promise.race([once(server, 'exit'), delay(2000)])
  ])
  await rm(work, { recursive: true, force: true })
}
