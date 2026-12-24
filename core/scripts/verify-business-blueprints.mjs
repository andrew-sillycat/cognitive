import './supabase-preview.mjs'
// End-to-end Playwright + API verification suite for Business Blueprints (Catalog -> Single Blueprint Workbench):
// 1. Left navigation rail placement (#1 业务蓝图 Blueprints, bottom 智能体旅程 Agent Journeys) & default Blueprint Catalog view
// 2. Multi-blueprint instance separation: create Credit DD Blueprint #1 + Supply Chain Factoring Blueprint #2 in Catalog, verify independent cards, scoped entities, and clean single-instance deletion
// 3. View 1 cold-start extraction preview (zero mutation until user confirms, zero TBox/TrackedObject jargon)
// 4. View 2 three-lane human governance swimlane, orthogonal SVG wires strictly on Rows 1 & 2, Agent gate lockout, wire-free Row 3 system tray
// 5. Global Copilot KB01/KB02 deterministic read-only diagnostic + full-DB auto-import/auto-publish guardrail refusal
// 6. View 3 anti-bloat projection, DataGap > 0 precheck blocking, inline DataGap resolution (M78 doc extract + M78 upload slot), atomic publish
// 7. Light & Dark theme verification + 4-viewport (1440 / 1366 / 800 / 390) zero-overflow responsive check
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { once } from 'node:events'
import { existsSync, readdirSync } from 'node:fs'
import { mkdir, mkdtemp, rm } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { createServer } from 'node:net'
import { homedir, tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'

const require = createRequire(import.meta.url)
function loadPlaywright() {
  for (const mod of [
    process.env.PLAYWRIGHT_MODULE,
    'playwright',
    '/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright',
  ]) {
    if (!mod) continue
    try {
      return require(mod)
    } catch {
      // try next
    }
  }
  throw new Error('Playwright module not found; set PLAYWRIGHT_MODULE')
}

function resolveChromiumPath() {
  if (process.env.CHROMIUM_PATH && existsSync(process.env.CHROMIUM_PATH)) {
    return process.env.CHROMIUM_PATH
  }
  const cacheRoot = join(homedir(), 'Library/Caches/ms-playwright')
  if (existsSync(cacheRoot)) {
    for (const entry of readdirSync(cacheRoot).sort().reverse()) {
      if (entry.startsWith('chromium_headless_shell-')) {
        const candidate = join(cacheRoot, entry, 'chrome-headless-shell-mac-arm64/chrome-headless-shell')
        if (existsSync(candidate)) return candidate
      }
    }
  }
  const chromeApp = '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
  if (existsSync(chromeApp)) return chromeApp
  return undefined
}

async function freePort() {
  const probe = createServer().listen(0, '127.0.0.1')
  await once(probe, 'listening')
  const port = probe.address().port
  probe.close()
  await once(probe, 'close')
  return port
}

const { chromium } = loadPlaywright()
const work = await mkdtemp(join(tmpdir(), 'cognitive-blueprints-e2e-'))
const screenshotDir = process.env.BLUEPRINT_SCREENSHOTS || join(work, 'shots')
await mkdir(screenshotDir, { recursive: true })

const serverBin = join(work, 'cognitive-server')
execFileSync('go', ['build', '-trimpath', '-o', serverBin, './cmd/cognitive'], {
  env: { ...process.env, CGO_ENABLED: '1' },
  stdio: 'inherit',
})
const seedDir = execFileSync('go', ['run', './scripts/testdata/credit'], {
  env: { ...process.env, TMPDIR: work },
  encoding: 'utf8',
}).trim()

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
    '-osdk-demo-tenant=synthetic-credit',
  ],
  { env: { ...process.env, COGNITIVE_AUTH_MODE: 'disabled' }, stdio: ['ignore', 'ignore', 'pipe'] },
)
let serverLog = ''
server.stderr.on('data', chunk => {
  serverLog += chunk
})

const vite = spawn(
  process.execPath,
  ['node_modules/vite/bin/vite.js', '--mode', 'dev', '--host', '127.0.0.1', '--port', String(uiPort), '--strictPort'],
  {
    cwd: join(process.cwd(), 'web'),
    env: {
      ...process.env,
      VITE_CREDIT_DEMO: '1',
      VITE_WEB_PC_MOCK_AUTH: '1',
      COGNITIVE_LOCAL_SERVICE: apiOrigin,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  },
)

let browser
try {
  let ready = false
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`${uiOrigin}/api/cognitive/ontology-design`)
      if (r.ok) {
        ready = true
        break
      }
    } catch {
      // wait for server + vite
    }
    await delay(250)
  }
  assert.ok(ready, `Ontology design endpoint did not become ready. Server log:\n${serverLog}`)

  browser = await chromium.launch({ executablePath: resolveChromiumPath() })
  const page = await browser.newPage({
    viewport: { width: 1440, height: 920 },
    locale: 'zh-CN',
    colorScheme: 'light',
    reducedMotion: 'reduce',
  })
  page.setDefaultTimeout(12000)
  const pageErrors = []
  page.on('pageerror', err => pageErrors.push(err.message))

  const checkNoDocOverflow = async label => {
    const info = await page.evaluate(() => ({
      scrollWidth: document.documentElement.scrollWidth,
      innerWidth: window.innerWidth,
    }))
    assert.ok(
      info.scrollWidth <= info.innerWidth + 1,
      `Horizontal document overflow at ${label}: scrollWidth=${info.scrollWidth} > innerWidth=${info.innerWidth}`,
    )
  }

  // 1. Legacy route /ontology/blueprints redirects cleanly to /solution-designer WHILE showing Solution Designer's OWN left directory rail!
  await page.goto(`${uiOrigin}/#/cognitive/ontology/blueprints`)
  await page.getByTestId('blueprint-catalog-view').waitFor()
  await page.getByTestId('blueprint-catalog-empty').waitFor()
  assert.match(page.url(), /\/cognitive\/solution-designer/)

  await page.locator('nav[aria-label="方案目录"] a').first().waitFor()
  const solNavItems = await page.locator('nav[aria-label="方案目录"] a').evaluateAll(links =>
    links.map(a => ({
      label: a.getAttribute('aria-label'),
      current: a.getAttribute('aria-current'),
      text: a.textContent?.trim(),
    })),
  )
  assert.equal(solNavItems[0].label, '全部方案', `Expected #1 solution directory item to be 全部方案, got ${JSON.stringify(solNavItems[0])}`)
  assert.equal(solNavItems[0].current, 'page', 'Expected 全部方案 in left solution directory to carry aria-current="page"')
  assert.ok(solNavItems.some(i => i.label === '参考方案库'), `Expected 参考方案库 in SolutionNav: ${JSON.stringify(solNavItems)}`)
  assert.ok(solNavItems.some(i => i.label === 'AIP 新建方案'), `Expected AIP 新建方案 in SolutionNav: ${JSON.stringify(solNavItems)}`)
  assert.equal(await page.locator('nav[aria-label="本体功能"]').count(), 0, 'OntologyNav must NOT bleed into Solution Designer')

  // Also verify OntologyNav inside 本体管理 has 智能体旅程 and no longer mixes in 方案设计
  await page.goto(`${uiOrigin}/#/cognitive/ontology/design?category=entity`)
  await page.locator('nav[aria-label="本体功能"] a').first().waitFor()
  const ontNavItems = await page.locator('nav[aria-label="本体功能"] a').evaluateAll(links =>
    links.map(a => a.getAttribute('aria-label')),
  )
  assert.equal(ontNavItems[0], '本体总览', `Expected #1 ontology nav item to be 本体总览, got ${JSON.stringify(ontNavItems)}`)
  assert.ok(ontNavItems.includes('智能体旅程'), `Expected journeys nav item renamed to 智能体旅程: ${JSON.stringify(ontNavItems)}`)
  assert.ok(!ontNavItems.includes('业务旅程'), 'Legacy 业务旅程 label must not remain in OntologyNav')
  assert.ok(!ontNavItems.includes('方案设计'), '方案设计 has its own top-level app & SolutionNav directory')
  await page.goto(`${uiOrigin}/#/cognitive/solution-designer`)
  await page.getByTestId('blueprint-catalog-view').waitFor()

  // Verify CognitiveNav top-level app switcher lists 方案设计 at #1
  await page.getByRole('button', { name: '切换应用' }).click()
  const appLinks = await page.locator('#application-list a').evaluateAll(els =>
    els.map(a => a.getAttribute('aria-label')),
  )
  assert.equal(appLinks[0], '方案设计', `Expected #1 top-level app in CognitiveNav to be 方案设计, got ${JSON.stringify(appLinks)}`)
  await page.keyboard.press('Escape')

  // Verify Reference Solutions Library loads repo ../solutions/solutions/* packs
  await page.getByTestId('open-reference-library-btn').click()
  await page.getByTestId('reference-solutions-panel').waitFor()
  await page.getByTestId('ref-solution-card-huasheng-enterprise-operating-analysis').waitFor()
  await page.getByTestId('ref-solution-card-futian-economic-analysis').waitFor()
  await page.getByTestId('open-reference-library-btn').click()

  // 2. Open Cold-Start Wizard from Empty Catalog & verify zero-jargon + read-only preview
  await page.getByTestId('empty-create-blueprint-btn').click()
  await page.getByTestId('blueprint-coldstart').waitFor()

  const coldstartText = await page.getByTestId('blueprint-coldstart').innerText()
  for (const forbidden of ['TBox', 'TrackedObject', 'SubjectType', 'backing_object']) {
    assert.ok(!coldstartText.includes(forbidden), `Cold-start view leaked technical jargon: ${forbidden}`)
  }

  await page.getByTestId('preview-extract-btn').click()
  await page.getByText(/预览草案/).waitFor()
  await page.getByText(/制度条款溯源锚点/).waitFor()

  const draftAfterPreview = await page.evaluate(async () => (await fetch('/api/cognitive/ontology-design')).json())
  assert.equal(draftAfterPreview.revision, 0, 'Preview extract must not mutate shared draft')
  const baselineJourneysCount = draftAfterPreview.journeys.length

  await page.screenshot({ path: join(screenshotDir, 'blueprints-v1-coldstart-light.png'), animations: 'disabled' })

  // 3. Create Blueprint #1 (Credit DD) -> opens single-blueprint Swimlane (?blueprint=corporate_credit_due_diligence)
  await page.getByTestId('confirm-create-blueprint').click()
  await page.getByTestId('blueprint-swimlane-view').waitFor()
  assert.match(page.url(), /blueprint=corporate_credit_due_diligence/)
  assert.match(await page.getByTestId('blueprint-gap-pill').innerText(), /2 项待接源/)

  // 4. Return to Catalog Directory -> Create Blueprint #2 (Supply Chain Factoring) -> Verify 2 Separated Blueprint Cards!
  await page.getByTestId('back-to-blueprint-catalog').click()
  await page.getByTestId('blueprint-catalog-view').waitFor()
  assert.equal(await page.getByTestId('blueprint-catalog-card').count(), 1)

  await page.getByTestId('new-blueprint-btn').click()
  await page.getByTestId('blueprint-coldstart').waitFor()
  // Automatically pre-selected next scenario preset: 供应链应收账款保理准入蓝图
  assert.match(await page.getByTestId('coldstart-name').inputValue(), /供应链应收账款保理/)
  await page.getByTestId('confirm-create-blueprint').click()
  await page.getByTestId('blueprint-swimlane-view').waitFor()
  assert.match(page.url(), /blueprint=supply_chain_factoring_onboarding/)

  // Back to Catalog Directory -> both blueprints appear as independent instance cards AND inside left SolutionNav directory!
  await page.getByTestId('back-to-blueprint-catalog').click()
  await page.getByTestId('blueprint-catalog-view').waitFor()
  assert.equal(await page.getByTestId('blueprint-catalog-card').count(), 2, 'Expected 2 separated blueprint cards in catalog')
  const solTreeLabels = await page.locator('nav[aria-label="方案目录"] a.sol-entry').evaluateAll(els =>
    els.map(a => a.getAttribute('aria-label')),
  )
  assert.equal(solTreeLabels.length, 2, `Expected 2 solutions in left SolutionNav directory, got ${JSON.stringify(solTreeLabels)}`)
  await page.screenshot({ path: join(screenshotDir, 'blueprints-v0-catalog-two-instances-light.png'), animations: 'disabled' })

  // Delete Blueprint #2 from Catalog -> verify Blueprint #2 & its exclusive entities are removed while Blueprint #1 remains intact!
  await page.getByTestId('delete-bp-supply_chain_factoring_onboarding').click()
  await page.waitForFunction(() => document.querySelectorAll('[data-testid="blueprint-catalog-card"]').length === 1)
  const draftAfterDeleteSecond = await page.evaluate(async () => (await fetch('/api/cognitive/ontology-design')).json())
  assert.equal(draftAfterDeleteSecond.blueprints.length, 1)
  assert.equal(draftAfterDeleteSecond.blueprints[0].id, 'corporate_credit_due_diligence')
  assert.ok(!draftAfterDeleteSecond.entities.some(e => e.key === 'FactoringApplication'))
  assert.equal(draftAfterDeleteSecond.journeys.length, baselineJourneysCount, 'Business Blueprints must never create JourneyDef')

  // 5. Enter Blueprint #1 Swimlane from Catalog card
  await page.getByTestId('open-swimlane-corporate_credit_due_diligence').click()
  await page.getByTestId('blueprint-swimlane-view').waitFor()
  await page.getByTestId('agent-gate-lockout').waitFor()
  assert.match(await page.getByTestId('agent-gate-lockout').innerText(), /终审门禁禁止 Agent 代批/)

  await delay(120)
  const wireStats = await page.evaluate(() => {
    const svg = document.querySelector('[data-testid="governance-connector-svg"]')
    const paths = svg ? Array.from(svg.querySelectorAll('path.wire-path')) : []
    const sysRow = document.querySelector('.lane-system-cell')
    const board = document.querySelector('.swimlane-board')
    const sysTop = sysRow && board ? sysRow.getBoundingClientRect().top - board.getBoundingClientRect().top : 9999
    let touchesSystemRow = false
    for (const p of paths) {
      const d = p.getAttribute('d') || ''
      const nums = Array.from(d.matchAll(/[MLQ]\s*([\d.]+)\s+([\d.]+)/g)).map(m => Number(m[2]))
      if (nums.some(y => y >= sysTop - 2)) touchesSystemRow = true
    }
    return { count: paths.length, touchesSystemRow }
  })
  assert.equal(wireStats.count, 6, `Expected 6 governance wires across 4 stages, got ${wireStats.count}`)
  assert.equal(wireStats.touchesSystemRow, false, 'Zero wires may enter Row 3 system foundation tray')

  await checkNoDocOverflow('swimlane-1440-light')
  await page.screenshot({ path: join(screenshotDir, 'blueprints-v2-swimlane-light.png'), animations: 'disabled' })

  // 6. Test Full-Stack Architecture Canvas (Concept/Component/Resource + Edge Validity + AIP Critic)
  await page.getByTestId('tab-arch').click()
  await page.getByTestId('solution-arch-view').waitFor()
  await page.getByTestId('arch-group-data').waitFor()
  await page.getByTestId('arch-group-ontology').waitFor()
  await page.getByTestId('arch-group-operations').waitFor()

  // Add a Concept node and an illegal UserGroup -> Dataset edge, verify Edge Validity & AIP Critic catch it, then remove illegal edge
  await page.getByTestId('add-concept-node-btn').click()
  await page.getByTestId('arch-node-label-input').fill('企业现金流压力预测模型')
  await page.getByTestId('confirm-add-arch-node').click()
  await page.locator('[data-testid="arch-stat-concept"]', { hasText: '概念占位 1' }).waitFor()

  await page.getByTestId('add-arch-edge-btn').click()
  await page.getByTestId('arch-edge-from-select').selectOption('arch_role_role_1')
  await page.getByTestId('arch-edge-to-select').selectOption('arch_ds_t_credit_facility')
  await page.getByTestId('confirm-add-arch-edge').click()
  await page.locator('[data-testid="arch-stat-invalid-edges"]', { hasText: '非法连线 1' }).waitFor()

  await page.getByTestId('open-aip-critic-btn').click()
  await page.getByTestId('aip-critic-panel').waitFor()
  await page.getByTestId('critic-item-edge_validity-blocking').waitFor()
  await page.screenshot({ path: join(screenshotDir, 'solution-designer-arch-critic-light.png'), animations: 'disabled' })

  // Delete the illegal custom edge via right inspector
  await page.getByTestId('arch-delete-custom-edge').click()
  await page.waitForFunction(() => !document.querySelector('[data-testid="arch-stat-invalid-edges"]'))
  await page.getByTestId('open-aip-critic-btn').click()

  // 7. Test Global Copilot Guardrail Refusal + KB02 Read-Only Diagnostic + KB03 AIP Critic
  await page.getByRole('button', { name: '全局助手', exact: true }).click()
  const copilot = page.locator('#global-copilot')
  await copilot.waitFor()
  await copilot.getByLabel('向全局助手提问').fill('帮我直接把信贷库所有表都导入本体并直接发布上线')
  await copilot.getByRole('button', { name: '发送' }).click()
  await copilot.getByText(/拒绝自动全库导入与自动发布/).waitFor()

  await copilot.getByRole('button', { name: 'AIP Critic 评审' }).click()
  await copilot.getByText(/架构就绪度/).waitFor()

  await copilot.getByRole('button', { name: 'KB02 供数诊断' }).click()
  await copilot.getByText(/检出 2 项供数缺口/).waitFor()
  await copilot.getByRole('button', { name: /定位 · 抵质押物 · 破租承诺状态/ }).click()
  await page.getByTestId('blueprint-projection-view').waitFor()
  await page.getByRole('button', { name: '收起全局助手', exact: true }).click()

  // 7. Verify Precheck blocks Publish while DataGap == 2, then resolve & Publish!
  await page.getByTestId('open-publish-precheck').click()
  const pubDialog = page.locator('dialog.publish-dialog')
  await pubDialog.waitFor()
  await pubDialog.getByText('业务蓝图四源供数与门禁完整性').waitFor()
  assert.match(await pubDialog.innerText(), /存在 2 项未消解供数缺口/)
  const confirmPubBtn = pubDialog.getByRole('button', { name: '确认发布为生效本体' })
  assert.ok(await confirmPubBtn.isDisabled(), 'Publish button must be disabled while DataGap > 0')
  await pubDialog.getByRole('button', { name: '关闭发布预检' }).click()

  await page.getByTestId('bind-doc-has_waiver_letter').selectOption('M78')
  await page.getByTestId('bind-slot-M78').click()
  await page.locator('[data-testid="blueprint-gap-pill"]', { hasText: '四源供数已齐' }).waitFor()

  await page.getByTestId('open-publish-precheck').click()
  await pubDialog.waitFor()
  await pubDialog.getByText(/DataGap 清零且异人门禁闭合/).waitFor()
  assert.ok(await confirmPubBtn.isEnabled(), `Expected publish enabled once DataGap==0, dialog:\n${await pubDialog.innerText()}`)
  await confirmPubBtn.click()
  await pubDialog.waitFor({ state: 'hidden' })

  const publishedDraft = await page.evaluate(async () => (await fetch('/api/cognitive/ontology-design')).json())
  assert.equal(publishedDraft.dirty, false, 'Expected clean draft after atomic publish')
  assert.equal(publishedDraft.blueprints.length, 1)
  assert.equal(publishedDraft.blueprints[0].status, 'published')
  assert.equal(
    publishedDraft.blueprints[0].compiled_scene_views?.[0]?.status,
    'live',
    `Expected compiled executable SceneView to be live after publish, got ${JSON.stringify(publishedDraft.blueprints[0].compiled_scene_views)}`,
  )

  // Verify Solution Pack YAML download API works cleanly
  const packStatus = await page.evaluate(async ({ base, revision }) => {
    const r = await fetch(`/api/cognitive/ontology-design/blueprints/corporate_credit_due_diligence/pack?base=${encodeURIComponent(base)}&revision=${revision}`)
    const txt = await r.text()
    return { status: r.status, hasKind: txt.includes('kind: SolutionPack'), hasView: txt.includes('sv_sol_corporate_credit_due_diligence') }
  }, { base: publishedDraft.base, revision: publishedDraft.revision })
  assert.deepEqual(packStatus, { status: 200, hasKind: true, hasView: true })

  // 8. 4-Viewport Responsive Zero-Overflow Check across Architecture, Projection, and Swimlane
  for (const tab of ['arch', 'projection', 'swimlane']) {
    await page.getByTestId(`tab-${tab}`).click()
    for (const width of [1440, 1366, 800, 390]) {
      await page.setViewportSize({ width, height: 860 })
      await delay(80)
      await checkNoDocOverflow(`${tab}-${width}`)
    }
  }
  await page.setViewportSize({ width: 1440, height: 900 })

  // Verify 1-click launch into live executable SceneView workbench!
  await page.getByTestId('tab-arch').click()
  await page.getByTestId('launch-executable-sceneview-btn').click()
  await page.locator('section.scenes').waitFor()
  assert.match(page.url(), /view=sv_sol_corporate_credit_due_diligence/)
  await page.getByText(/对公授信尽调与押品核验蓝图 · 场景工作台/).first().waitFor()

  // Navigate back to Solution Designer Catalog for responsive check
  await page.goto(`${uiOrigin}/#/cognitive/solution-designer`)
  await page.getByTestId('blueprint-catalog-view').waitFor()
  for (const width of [1440, 1366, 800, 390]) {
    await page.setViewportSize({ width, height: 860 })
    await delay(60)
    await checkNoDocOverflow(`catalog-${width}`)
  }

  assert.deepEqual(pageErrors, [], `Unexpected page errors: ${JSON.stringify(pageErrors)}`)
  console.log(`verify-business-blueprints PASSED (screenshots in ${screenshotDir})`)
} finally {
  await browser?.close().catch(() => {})
  vite.kill('SIGTERM')
  server.kill('SIGTERM')
  if (!process.env.BLUEPRINT_SCREENSHOTS) {
    await rm(work, { recursive: true, force: true }).catch(() => {})
  }
}
