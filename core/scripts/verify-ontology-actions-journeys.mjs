// End-to-end Playwright verification for P1 Action Types & Journeys Contract Editors:
// 1. Create an Action Contract on CreditFacility (parameters, preconditions, property writeback, state transition)
// 2. Create a multi-stage Journey Contract tracking CreditFacility, reading properties, and mounting the Action
// 3. Verify reverse usages & property badges on CreditFacility in OntologyDesignView
// 4. Verify Precheck diff report & Atomic Publish directly from Journeys view, plus 1440px & 390px layout checks.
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
const shots = process.env.P1_SHOTS
if (shots) await mkdir(shots, { recursive: true })

const work = await mkdtemp(join(tmpdir(), 'cognitive-actions-journeys-e2e-'))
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
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), name + ' overflow')
    if (shots) await page.screenshot({ path: join(shots, name + '.png'), animations: 'disabled' })
  }

  // 1. Open Action Types workbench & create Action Contract on CreditFacility
  await page.goto(viteOrigin + '/#/cognitive/business-map?page=actions')
  await page.getByRole('heading', { level: 1, name: '行动类型', exact: true }).waitFor()
  await page.getByRole('button', { name: '＋ 新建行动类型', exact: true }).click()

  const actDialog = page.getByRole('dialog')
  await actDialog.getByLabel('行动名称').fill('批复融资额度')
  await actDialog.getByLabel('行动唯一标识').fill('approve_credit_facility')
  await actDialog.getByLabel('目标对象').selectOption('CreditFacility')
  await actDialog.getByLabel('绑定技能标识').fill('credit.approve_facility')
  await actDialog.getByLabel('行动业务说明').fill('风控终审通过后更新名义授信额度并切换债务范围状态')

  // Parameter
  await actDialog.getByRole('button', { name: '＋ 新增入参', exact: true }).click()
  await actDialog.getByLabel('参数标识 1').fill('approved_amount_fen')
  await actDialog.getByLabel('参数类型 1').selectOption('money_fen')
  await actDialog.getByLabel('参数来源属性 1').selectOption('CreditFacility.nominal_amount_fen')

  // Precondition
  await actDialog.getByRole('button', { name: '＋ 新增条件', exact: true }).click()
  await actDialog.getByLabel('前置条件 1').fill('exposure_amount_fen >= 0')

  // Property Writeback Effect
  await actDialog.getByRole('button', { name: '＋ 新增写回效果', exact: true }).click()
  await actDialog.getByLabel('写回对象属性 1').selectOption('CreditFacility.nominal_amount_fen')
  await actDialog.getByLabel('写回表达式 1').fill('params.approved_amount_fen')

  // State Transition
  await actDialog.getByRole('button', { name: '＋ 新增状态流转', exact: true }).click()
  await actDialog.getByLabel('状态对象 1').selectOption('CreditFacility')
  await actDialog.getByLabel('状态属性 1').selectOption('scope')
  await actDialog.getByLabel('原状态 1').fill('pending')
  await actDialog.getByLabel('目标状态 1').fill('active')

  await shot('01-action-contract-editor')
  await actDialog.getByRole('button', { name: '保存行动草稿', exact: true }).click()
  await actDialog.waitFor({ state: 'hidden' })

  await page.locator('.action-card', { hasText: '批复融资额度' }).waitFor()
  await page.locator('.effect-chip', { hasText: 'CreditFacility.nominal_amount_fen' }).waitFor()
  await page.locator('.state-chip', { hasText: 'CreditFacility.scope' }).waitFor()
  await shot('02-action-types-workbench')

  // 2. Open Journeys view & create multi-stage Journey mounting approve_credit_facility
  await page.goto(viteOrigin + '/#/cognitive/ontology/journeys')
  await page.getByRole('heading', { level: 1, name: '业务旅程', exact: true }).waitFor()
  await page.getByRole('button', { name: '＋ 新建业务旅程', exact: true }).click()

  const jDialog = page.getByRole('dialog')
  await jDialog.getByLabel('旅程名称').fill('对公授信尽调与额度批复旅程')
  await jDialog.getByLabel('旅程唯一标识').fill('corporate_credit_approval')
  await jDialog.getByLabel('跟踪核心对象').selectOption('CreditFacility')
  await jDialog.getByLabel('关联主体对象').selectOption('Organization')
  await jDialog.getByLabel('业务目标').fill('完成对公融资尽职调查、风控审查并落库有效授信额度')

  // Toggle context read property & completion criterion
  await jDialog.locator('.toggle-chip', { hasText: 'exposure_amount_fen' }).click()
  await jDialog.getByLabel('完成判据字段').selectOption('scope')
  await jDialog.getByLabel('期望完成状态值').fill('active')

  // Mount approve_credit_facility on Stage 2
  await jDialog.locator('.stage-editor').nth(1).locator('.toggle-chip', { hasText: '批复融资额度' }).click()
  await shot('03-journey-contract-editor')

  await jDialog.getByRole('button', { name: '保存旅程草稿', exact: true }).click()
  await jDialog.waitFor({ state: 'hidden' })

  await page.locator('.journey-card', { hasText: '对公授信尽调与额度批复旅程' }).waitFor()
  await page.locator('.journey-card .act-chip', { hasText: '批复融资额度' }).waitFor()
  await shot('04-journeys-workbench')

  // Check mobile 390px responsiveness on Journeys workbench
  await page.setViewportSize({ width: 390, height: 844 })
  await shot('05-journeys-mobile-390')
  await page.setViewportSize({ width: 1440, height: 940 })

  // 3. Verify reverse usages on CreditFacility in OntologyDesignView
  await page.goto(viteOrigin + '/#/cognitive/ontology/design?category=entity&copilotEntity=CreditFacility')
  await page.getByRole('heading', { level: 2, name: '融资与债务项', exact: true }).waitFor()
  const usages = page.getByRole('region', { name: '下游引用与能力挂载' })
  await usages.getByText('批复融资额度').waitFor()
  await usages.getByText('对公授信尽调与额度批复旅程').waitFor()
  await shot('06-credit-facility-reverse-usages')

  // 4. Precheck & Atomic Publish directly from Journeys view
  await page.goto(viteOrigin + '/#/cognitive/ontology/journeys')
  await page.getByRole('button', { name: '预检并发布', exact: true }).click()
  const pubModal = page.getByRole('dialog', { name: '本体草稿发布预检' })
  await pubModal.waitFor()
  await pubModal.getByText('全部门禁通过').waitFor()
  await pubModal.getByText('批复融资额度').waitFor()
  await pubModal.getByText('对公授信尽调与额度批复旅程').waitFor()
  await shot('07-precheck-actions-journeys')

  await pubModal.getByRole('button', { name: '确认发布为生效本体', exact: true }).click()
  await pubModal.waitFor({ state: 'hidden' })
  await page.getByText('与生效模型一致', { exact: true }).waitFor()

  // Confirm active BusinessMap actions endpoint reflects published ActionDef
  const actApi = await fetch(apiOrigin + '/api/cognitive/business-map/actions')
  assert.equal(actApi.status, 200)
  const actBody = await actApi.json()
  assert.ok(actBody.items?.some(a => a.name === '批复融资额度' || a.skill === 'credit.approve_facility'), 'business-map/actions missing published action')

  assert.deepEqual(errors, [])
  console.log('PASS P1 Action Types & Journeys E2E: Action Contract -> Journey Stage Binding -> Reverse Property Usages -> Precheck -> Atomic Publish verified at 1440px & 390px.')
} finally {
  await browser?.close()
  if (server.exitCode == null) {
    server.kill('SIGTERM')
    await Promise.race([once(server, 'exit'), delay(3000)])
    if (server.exitCode == null) server.kill('SIGKILL')
  }
  await rm(work, { recursive: true, force: true })
}
