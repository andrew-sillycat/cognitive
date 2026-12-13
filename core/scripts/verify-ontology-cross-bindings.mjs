// End-to-end Playwright verification for P0 Cross-Resource Type Bindings:
// 1. Create reusable Value Type in DataStandardsView (/api/cognitive/value-types)
// 2. Bind Object Type property to Value Type in OntologyDesignEditor + verify in Property Catalog
// 3. Create Interface Contract + bind Object Type shared properties in EntityInterfaceModal
// 4. Verify Precheck diff report, Atomic Publish, Interfaces/Shared Properties live views, and 1440px/390px responsiveness.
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
const shots = process.env.BINDING_SHOTS
if (shots) await mkdir(shots, { recursive: true })

const work = await mkdtemp(join(tmpdir(), 'cognitive-cross-bindings-e2e-'))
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

  // 1. Create UnifiedCreditCode Value Type in 值类型
  await page.goto(viteOrigin + '/#/cognitive/data-standards')
  await page.getByRole('heading', { level: 1, name: '值类型', exact: true }).waitFor()
  await page.getByRole('button', { name: '＋ 新建值类型', exact: true }).click()
  await page.getByPlaceholder('如 UnifiedCreditCode').fill('UnifiedCreditCode')
  await page.getByPlaceholder('如 统一社会信用代码').fill('统一社会信用代码')
  await page.getByPlaceholder('{"regex":"^[0-9A-Z]{18}$"}').fill('{"regex":"^[0-9A-HJ-NPQRTUWXY]{18}$","min_length":18,"max_length":18}')
  await page.getByRole('button', { name: '保存草稿', exact: true }).click()
  await page.locator('table').getByText('统一社会信用代码').waitFor()
  await page.locator('table').getByText('UnifiedCreditCode').waitFor()
  await shot('01-value-type-created')

  // 2. Bind new Organization property to UnifiedCreditCode@0.1.0
  await page.goto(viteOrigin + '/#/cognitive/ontology/design?category=entity&copilotEntity=Organization')
  await page.getByRole('heading', { level: 2, name: '企业/机构主体', exact: true }).waitFor()
  await page.getByRole('button', { name: '＋ 新增属性', exact: true }).click()
  const propDialog = page.getByRole('dialog')
  await propDialog.getByLabel('属性名称').fill('统一社会信用代码')
  await propDialog.getByLabel('唯一标识').fill('unified_credit_code')
  const vtSelect = propDialog.getByLabel('绑定值类型')
  await vtSelect.waitFor()
  await vtSelect.selectOption('UnifiedCreditCode@0.1.0')
  await propDialog.getByText(/正则 \^\[0-9A-HJ-NPQRTUWXY\]\{18\}\$/).waitFor()
  await propDialog.getByRole('button', { name: '保存草稿', exact: true }).click()
  await propDialog.waitFor({ state: 'hidden' })
  await page.locator('.vt-chip', { hasText: 'UnifiedCreditCode' }).waitFor()
  await shot('02-property-bound-value-type')

  // 3. Create Interface Contract LegalSubject & bind Organization properties
  await page.getByRole('button', { name: '＋ 绑定实现接口', exact: true }).click()
  const ifaceDialog = page.getByRole('dialog')
  const createBtn = ifaceDialog.getByRole('button', { name: /新建接口/ })
  await createBtn.click()
  await ifaceDialog.getByLabel('接口名称').fill('商事登记主体')
  await ifaceDialog.getByLabel('接口唯一标识').fill('LegalSubject')
  await ifaceDialog.getByLabel('接口业务说明').fill('具备统一社会信用代码与法定名称的法人或非法人组织')
  await ifaceDialog.getByLabel('共享属性标识 1').fill('registration_no')
  await ifaceDialog.getByRole('button', { name: '＋ 新增共享属性', exact: true }).click()
  await ifaceDialog.getByLabel('共享属性标识 2').fill('legal_name')
  await ifaceDialog.locator('.sp-editor-row').nth(1).locator('input[type="checkbox"]').check()
  await ifaceDialog.getByRole('button', { name: '创建接口契约', exact: true }).click()

  // Auto-returned to bind view for Organization with LegalSubject selected
  await ifaceDialog.getByLabel('映射共享属性 registration_no').selectOption('unified_credit_code')
  // legal_name is auto-matched to Organization.legal_name (text <-> string compatible)!
  assert.equal(await ifaceDialog.getByLabel('映射共享属性 legal_name').inputValue(), 'legal_name')
  await shot('03-interface-shared-property-mapping')
  await ifaceDialog.getByRole('button', { name: '确认绑定接口', exact: true }).click()
  await ifaceDialog.waitFor({ state: 'hidden' })

  await page.locator('.iface-card', { hasText: '商事登记主体' }).waitFor()
  await page.locator('.binding-pill', { hasText: /registration_no.*unified_credit_code/ }).waitFor()
  await page.getByRole('region', { name: '下游引用与能力挂载' }).getByText('商事登记主体').waitFor()
  await shot('04-entity-detail-with-interface')

  // Mobile 390px layout check on upgraded Entity detail
  await page.setViewportSize({ width: 390, height: 844 })
  await shot('05-entity-detail-mobile-390')
  await page.setViewportSize({ width: 1440, height: 940 })

  // 4. Verify Property Catalog projects and searches Value Type bindings
  await page.goto(viteOrigin + '/#/cognitive/ontology/properties')
  const propSearch = page.getByRole('searchbox', { name: '搜索属性名称、标识、对象或类型' })
  await propSearch.waitFor()
  await propSearch.fill('UnifiedCreditCode')
  await page.locator('.vt-tag', { hasText: 'UnifiedCreditCode' }).waitFor()
  await shot('06-property-catalog-value-type')

  // 5. Run Precheck & Atomic Publish, then verify live Interfaces & Shared Properties views
  await page.goto(viteOrigin + '/#/cognitive/ontology/design?category=entity&copilotEntity=Organization')
  await page.getByRole('button', { name: '预检并发布', exact: true }).click()
  const pubModal = page.getByRole('dialog', { name: '本体草稿发布预检' })
  await pubModal.waitFor()
  await pubModal.getByText('全部门禁通过').waitFor()
  await pubModal.getByText(/UnifiedCreditCode@0\.1\.0/).waitFor()
  await pubModal.getByText('商事登记主体').waitFor()
  await shot('07-precheck-cross-resource-diffs')

  await pubModal.getByRole('button', { name: '确认发布为生效本体', exact: true }).click()
  await pubModal.waitFor({ state: 'hidden' })
  await page.getByText('2.1.1 · 生效模型').waitFor()

  // Check active runtime Interfaces & Shared Properties pages
  await page.goto(viteOrigin + '/#/cognitive/ontology/interfaces')
  await page.locator('section.contracts article', { hasText: '商事登记主体' }).waitFor()
  await page.locator('section.contracts article', { hasText: '商事登记主体' }).getByText('企业/机构主体').waitFor()
  await shot('08-published-interfaces-view')

  await page.goto(viteOrigin + '/#/cognitive/ontology/shared-properties?interface=LegalSubject')
  await page.locator('section.contracts article', { hasText: 'registration_no' }).waitFor()
  await page.locator('section.contracts article', { hasText: 'legal_name' }).waitFor()

  // Verify Schema Graph JSON projection includes value_types & interfaces on Organization
  const graphRes = await fetch(apiOrigin + '/api/cognitive/ontology/schema-graph')
  assert.equal(graphRes.status, 200)
  const graphJson = await graphRes.json()
  const orgNode = graphJson.nodes.find(n => n.id === 'Organization')
  assert.ok(orgNode?.value_types?.includes('UnifiedCreditCode@0.1.0'), 'schema-graph missing UnifiedCreditCode@0.1.0')
  assert.ok(orgNode?.interfaces?.includes('LegalSubject'), 'schema-graph missing LegalSubject')

  assert.deepEqual(errors, [])
  console.log('PASS P0 Cross-Resource Bindings E2E: Value Type -> Property -> Interface -> Shared Property -> Precheck -> Publish -> Schema Graph verified at 1440px & 390px.')
} finally {
  await browser?.close()
  if (server.exitCode == null) {
    server.kill('SIGTERM')
    await Promise.race([once(server, 'exit'), delay(3000)])
    if (server.exitCode == null) server.kill('SIGKILL')
  }
  await rm(work, { recursive: true, force: true })
}
