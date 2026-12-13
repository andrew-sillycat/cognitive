// Verify end-to-end Ontology Draft Precheck, Reverse Usages (Views + Interfaces),
// Impact Warning, Atomic Publish, and Scene View field propagation against a
// private disposable Cognitive SQLite server (never mutates shared preview).
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { once } from 'node:events'
import { mkdir, mkdtemp, rm } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'

const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const viteOrigin = 'http://127.0.0.1:' + (process.env.VITE_PORT || '5492')
const shots = process.env.PUBLISH_SHOTS
if (shots) await mkdir(shots, { recursive: true })

const work = await mkdtemp(join(tmpdir(), 'cognitive-publish-e2e-'))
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
server.stderr.on('data', chunk => { serverLog += chunk })

let browser
try {
  for (let i = 0; i < 80 && server.exitCode == null && !serverLog.includes(new URL(apiOrigin).host); i++) {
    await delay(100)
  }
  assert.ok(server.exitCode == null, 'Private Cognitive server failed to start: ' + serverLog)

  browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
  const context = await browser.newContext({ locale: 'zh-CN', viewport: { width: 1440, height: 940 }, reducedMotion: 'reduce' })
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

  const shot = async name => {
    if (shots) await page.screenshot({ path: join(shots, name + '.png'), animations: 'disabled' })
  }

  // 1. Verify reverse references (Scene Views + Interfaces) on CollateralAsset
  await page.goto(viteOrigin + '/#/cognitive/ontology/design?category=entity&copilotEntity=CollateralAsset')
  const usagesPanel = page.getByRole('region', { name: '下游引用与能力挂载' })
  await usagesPanel.waitFor()
  await usagesPanel.getByText('押品租赁核查').waitFor()
  await usagesPanel.getByText('押品估值复核').waitFor()
  await page.locator('.ref-badge', { hasText: /视图/ }).first().waitFor()
  await shot('p0-collateral-usages')

  // 2. Add a new property in draft and open Publish Precheck Modal
  await page.getByRole('button', { name: '＋ 新增属性', exact: true }).click()
  const editor = page.getByRole('dialog')
  await editor.getByLabel('属性名称').fill('保险单号')
  await editor.getByLabel('唯一标识').fill('insurance_policy_no')
  await editor.getByRole('button', { name: '保存草稿', exact: true }).click()
  await page.getByText('未发布', { exact: true }).waitFor()

  const publishTrigger = page.getByRole('button', { name: '预检并发布', exact: true })
  await publishTrigger.waitFor()
  await publishTrigger.click()

  const modal = page.getByRole('dialog', { name: '本体草稿发布预检' })
  await modal.waitFor()
  await modal.getByText('全部门禁通过').waitFor()
  await modal.getByText(/新增属性 insurance_policy_no/).waitFor()
  await modal.getByText('自动延续').first().waitFor()
  assert.equal(await modal.getByLabel('目标版本号').inputValue(), '2.1.1')
  await shot('p0-publish-precheck-modal')

  // Check mobile responsive width with modal open
  await page.setViewportSize({ width: 390, height: 844 })
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), '390px modal overflow')
  await page.setViewportSize({ width: 1440, height: 940 })

  // 3. Confirm publish and verify live propagation to Scene Views & Overview Schema Graph
  await modal.getByRole('button', { name: '确认发布为生效本体', exact: true }).click()
  await modal.waitFor({ state: 'hidden' })
  await page.getByText('2.1.1 · 生效模型').waitFor()
  await page.getByText('与生效模型一致', { exact: true }).waitFor()

  await page.getByRole('button', { name: '切换应用', exact: true }).click()
  await page.getByRole('navigation', { name: '应用' }).getByRole('link', { name: '场景视图' }).click()
  await page.getByRole('heading', { name: '场景视图', exact: true }).waitFor()
  await page.getByText(/2\.1\.1/).first().waitFor()
  await page.getByRole('button', { name: '编辑视图', exact: true }).click()
  await page.getByText('insurance_policy_no').waitFor()
  await shot('p0-published-in-scene-views')

  assert.deepEqual(errors, [])
  console.log('PASS P0: reverse usages, property view-badges, precheck gates, atomic publish (2.1.0 → 2.1.1) and scene-view propagation verified.')
} finally {
  await browser?.close()
  server.kill()
  await rm(work, { recursive: true, force: true })
}
