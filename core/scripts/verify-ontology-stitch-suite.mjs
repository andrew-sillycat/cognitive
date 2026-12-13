// End-to-end Playwright suite verifying the upgraded Ontology Manager modules:
// Action Types, Interfaces, Shared Properties, Value Types, Functions, and Journeys.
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
const { chromium } = require(
  process.env.PLAYWRIGHT_MODULE ||
    '/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright',
)
const viteOrigin = 'http://127.0.0.1:' + (process.env.VITE_PORT || '5492')

const work = await mkdtemp(join(tmpdir(), 'cognitive-stitch-suite-'))
const serverBin = join(work, 'cognitive-server')
execFileSync('go', ['build', '-trimpath', '-o', serverBin, './cmd/cognitive'], {
  env: { ...process.env, CGO_ENABLED: '0' },
  stdio: 'inherit',
})
const seedDir = execFileSync('go', ['run', './scripts/testdata/credit'], {
  env: { ...process.env, TMPDIR: work },
  encoding: 'utf8',
}).trim()

const probe = createServer().listen(0, '127.0.0.1')
await once(probe, 'listening')
const apiOrigin = 'http://127.0.0.1:' + probe.address().port
probe.close()
await once(probe, 'close')

const server = spawn(
  serverBin,
  [
    '-addr=' + new URL(apiOrigin).host,
    '-store=sqlite',
    '-sqlite-dsn=' + join(seedDir, 'demo.sqlite'),
    '-pipeline-artifacts=' + join(seedDir, 'pipeline'),
    '-document-extractor=disabled',
    '-llm-config=' + join(seedDir, 'absent.yml'),
    '-model-pack=' + join(seedDir, 'ontology.yaml'),
  ],
  { env: { ...process.env, COGNITIVE_AUTH_MODE: 'disabled' }, stdio: ['ignore', 'ignore', 'pipe'] },
)
let serverLog = ''
server.stderr.on('data', chunk => {
  serverLog += chunk
})

let browser
try {
  for (let i = 0; i < 80 && server.exitCode == null && !serverLog.includes(new URL(apiOrigin).host); i++) {
    await delay(100)
  }
  assert.ok(server.exitCode == null, 'Private Cognitive server failed to start: ' + serverLog)

  browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
  const context = await browser.newContext({
    locale: 'zh-CN',
    viewport: { width: 1440, height: 960 },
    reducedMotion: 'reduce',
  })
  await context.route('**/*', async route => {
    const req = route.request()
    const url = new URL(req.url())
    if (url.origin !== viteOrigin) return route.abort()
    if (!url.pathname.startsWith('/api/')) return route.continue()
    const response = await route.fetch({ url: apiOrigin + url.pathname + url.search, maxRedirects: 0 })
    await route.fulfill({ response })
  })

  const page = await context.newPage()
  page.setDefaultTimeout(10000)
  const errors = []
  page.on('pageerror', e => errors.push(e.message))

  const checkResponsive = async label => {
    for (const width of [1440, 800, 390]) {
      await page.setViewportSize({ width, height: width === 390 ? 844 : 960 })
      const ok = await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)
      assert.ok(ok, `Horizontal overflow on ${label} at ${width}px`)
    }
    await page.setViewportSize({ width: 1440, height: 960 })
  }

  // 1. Action Types (4-stage workbench + Rule Gate jump + Sandbox Dry-Run)
  await page.goto(viteOrigin + '/#/cognitive/business-map?page=actions')
  await page.getByRole('heading', { level: 1, name: '行动类型', exact: true }).waitFor()
  await page.locator('.status-pill', { hasText: '3 项行动契约' }).waitFor()
  await page.locator('.detail-head h2', { hasText: '核定押品增信与保证金补足' }).waitFor()
  await page.getByRole('link', { name: /查看规则逻辑 RULE_FACILITY_COLLATERAL_LTV/ }).waitFor()

  await page.getByRole('button', { name: '模拟试运行', exact: true }).click()
  await page.getByRole('button', { name: '执行沙箱预演', exact: true }).click()
  await page.locator('[data-action-sim-result]', { hasText: '预检通过' }).waitFor()
  await checkResponsive('actions')

  // 2. Interfaces & Shared Properties
  await page.goto(viteOrigin + '/#/cognitive/ontology/interfaces')
  await page.getByRole('heading', { level: 1, name: '接口类型', exact: true }).waitFor()
  assert.equal(await page.locator('section.contracts article').count(), 2)
  await page.locator('section.contracts article', { hasText: '授信关联主体' }).getByText('subject_identity_code').waitFor()
  await checkResponsive('interfaces')

  await page.goto(viteOrigin + '/#/cognitive/ontology/shared-properties')
  await page.getByRole('heading', { level: 1, name: '共享属性', exact: true }).waitFor()
  assert.equal(await page.locator('section.contracts article').count(), 5)
  await page.locator('section.contracts article', { hasText: 'guarantee_capacity_fen' }).waitFor()
  await checkResponsive('shared-properties')

  // 3. Value Types
  await page.goto(viteOrigin + '/#/cognitive/data-standards')
  await page.getByRole('heading', { level: 1, name: '值类型', exact: true }).waitFor()
  await page.getByText('4 / 4 项值类型定义').waitFor()
  await page.locator('table', { hasText: 'MoneyAmountFen' }).waitFor()
  await page.locator('table', { hasText: 'BasisPointRate' }).waitFor()
  await checkResponsive('value-types')

  // 4. Functions (3 seeded functions + real server POST /api/cognitive/functions/test + auto-ID create)
  await page.goto(viteOrigin + '/#/cognitive/ontology/functions')
  await page.getByRole('heading', { level: 1, name: '函数', exact: true }).waitFor()
  await page.getByText('3 项函数契约 · 2 项可服务端求值').waitFor()
  await page.locator('.detail-head h2', { hasText: '计算押品风险敞口抵质押率(bps)' }).waitFor()

  await page.getByRole('button', { name: '▷ 运行服务端测试', exact: true }).click()
  const fnRes = page.locator('[data-fn-test-result]')
  await fnRes.getByText('服务端求值通过 · Value Type 校验一致').waitFor()
  await fnRes.getByText('7500').waitFor()

  await page.locator('[data-fn-id="query_group_guarantee_exposure"]').click()
  await page.getByText('显式本体读取白名单 (Allowed Reads Ceiling)：').waitFor()
  await page.getByText('ObjectRef<Organization>').waitFor()

  await page.getByRole('button', { name: '＋ 新建函数', exact: true }).click()
  await page.getByLabel('新函数名称').fill('净资产风险缓冲折算')
  assert.equal((await page.locator('[data-generated-fn-id]').textContent())?.trim(), 'calc_credit_metric_01@1.0.0')
  await page.getByRole('button', { name: '创建并打开测试台', exact: true }).click()
  await page.locator('.detail-head h2', { hasText: '净资产风险缓冲折算' }).waitFor()
  await checkResponsive('functions')

  // 5. Journeys (2 seeded multi-stage state machines with mounted Actions)
  await page.goto(viteOrigin + '/#/cognitive/ontology/journeys')
  await page.getByRole('heading', { level: 1, name: '业务旅程', exact: true }).waitFor()
  await page.locator('.status-pill', { hasText: '2 项生命周期契约' }).waitFor()
  await page.locator('.journey-card', { hasText: '对公授信风险尽调与押品核查旅程' }).waitFor()
  await page.locator('.journey-card .act-chip', { hasText: '核定押品增信与保证金补足' }).waitFor()
  await checkResponsive('journeys')

  assert.deepEqual(errors, [])
  console.log('PASS verify-ontology-stitch-suite: Actions, Interfaces, Shared Properties, Value Types, Functions (live server eval), and Journeys verified across 1440/800/390px.')
} finally {
  await browser?.close()
  if (server.exitCode == null) {
    server.kill('SIGTERM')
    await Promise.race([once(server, 'exit'), delay(3000)])
    if (server.exitCode == null) server.kill('SIGKILL')
  }
  await rm(work, { recursive: true, force: true })
}
