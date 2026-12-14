// End-to-end Playwright + API verification suite for M1 Scene Views:
// Configured Object Views (1-hop Perspectives, 3-state Deterministic Checks, Evidence Anchors, Governed Human Actions) + Published Inbox Workbench.
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { once } from 'node:events'
import { mkdtemp, mkdir, rm } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { createServer } from 'node:net'
import { homedir, tmpdir } from 'node:os'
import { join } from 'node:path'
import { existsSync, readdirSync } from 'node:fs'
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

const { chromium } = loadPlaywright()
const work = await mkdtemp(join(tmpdir(), 'cognitive-sceneviews-m1-'))
const screenshotDir = process.env.SCENE_SCREENSHOTS || join(work, 'screenshots')
await mkdir(screenshotDir, { recursive: true })

const serverBin = join(work, 'cognitive-server')
execFileSync('go', ['build', '-trimpath', '-o', serverBin, './cmd/cognitive'], {
  env: { ...process.env, CGO_ENABLED: '0' },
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
    '-store=sqlite',
    `-sqlite-dsn=${join(seedDir, 'demo.sqlite')}`,
    `-pipeline-artifacts=${join(seedDir, 'pipeline')}`,
    '-document-extractor=disabled',
    `-llm-config=${join(seedDir, 'absent.yml')}`,
    `-model-pack=${join(seedDir, 'ontology.yaml')}`,
    '-osdk-demo-tenant=synthetic-credit'
  ],
  { env: { ...process.env, COGNITIVE_AUTH_MODE: 'disabled' }, stdio: ['ignore', 'ignore', 'pipe'] }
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
      COGNITIVE_LOCAL_SERVICE: apiOrigin
    },
    stdio: ['ignore', 'pipe', 'pipe']
  }
)

let browser
try {
  let catalog
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`${uiOrigin}/api/cognitive/scene-views`)
      if (r.ok) {
        catalog = await r.json()
        break
      }
    } catch {
      // Wait for Go backend + Vite proxy
    }
    await delay(250)
  }
  assert.ok(catalog?.base, `Scene catalog failed to load; serverLog=${serverLog}`)

  const facilityView = catalog.views.find(v => v.id === 'credit-facility-review')
  const collateralView = catalog.views.find(v => v.id === 'collateral-instance-review')
  assert.ok(facilityView?.published_revision, 'credit-facility-review must be seeded and published')
  assert.ok(collateralView?.published_revision, 'collateral-instance-review must be seeded and published')

  // API Contract Check: Compile-time closure guard rejects publishing a view missing fields required by checks/actions
  const badPublishRes = await fetch(`${apiOrigin}/api/cognitive/scene-views`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      action: 'publish',
      base: catalog.base,
      id: facilityView.id,
      name: facilityView.name,
      entity: facilityView.entity,
      revision: facilityView.revision,
      source: 'instances',
      fields: ['facility_id'],
      perspectives: [{
        id: 'overview',
        name: '仅主键',
        fact_lens: 'current',
        fields: ['facility_id']
      }],
      checks: facilityView.published_checks || facilityView.checks,
      actions: facilityView.published_actions || facilityView.actions
    })
  })
  assert.equal(badPublishRes.status, 422, 'Publishing view without check/action required fields must fail with 422')

  browser = await chromium.launch({ executablePath: resolveChromiumPath() })
  const page = await browser.newPage({
    viewport: { width: 1366, height: 820 },
    locale: 'zh-CN',
    colorScheme: 'light',
    reducedMotion: 'reduce'
  })
  page.setDefaultTimeout(12000)

  const pageErrors = []
  let guardGetOnly = true
  let unexpectedMutations = 0
  page.on('pageerror', e => pageErrors.push(e.message))
  page.on('request', req => {
    if (guardGetOnly && req.url().includes('/api/') && req.method() !== 'GET') {
      unexpectedMutations++
    }
  })

  // 1. Studio View & Solutions Declarative YAML View Diagnostics (GET-only initial load)
  await page.goto(`${uiOrigin}/#/cognitive/scene-views`)
  await page.getByRole('heading', { name: '场景视图', exact: true }).waitFor()
  await delay(250)
  assert.equal(unexpectedMutations, 0, 'Studio initial open must perform zero non-GET requests')

  if (catalog.solution_views?.length) {
    const diagBtn = page.getByRole('button', { name: /方案视图诊断/ })
    await diagBtn.click()
    await page.getByText(/futian-cross-year-economic-analysis|福田跨年度经济分析/).waitFor()
    await page.getByText(/huasheng-operating-review-view|华盛经营复核/).waitFor()
    await page.getByRole('button', { name: '收起', exact: true }).click()
  }

  // 2. Standalone Zero-Builder-Chrome Published Operational Workbench (GET-only initial load)
  const publishedUrl =
    `${uiOrigin}/#/cognitive/scene-views/${facilityView.id}/published` +
    `?base=${encodeURIComponent(catalog.base)}&revision=${facilityView.published_revision}`
  await page.goto(publishedUrl)
  await page.getByRole('heading', { name: facilityView.published_name || facilityView.name }).waitFor()
  await page.getByText('FIN-A').first().waitFor()
  await delay(300)
  assert.equal(unexpectedMutations, 0, 'Published workbench initial load must perform zero non-GET mutations')

  // Assert zero builder/edit chrome leaks onto the published operational route
  for (const forbiddenBtn of ['编辑视图', '＋ 新建视图', '保存草稿', '发布视图']) {
    assert.equal(
      await page.getByRole('button', { name: forbiddenBtn, exact: true }).count(),
      0,
      `Builder control "${forbiddenBtn}" must never appear on standalone published route`
    )
  }
  assert.equal(await page.getByText('查看结构体草稿').count(), 0, 'Builder struct draft links must not appear on published route')

  // Verify App Switcher highlights "场景视图" with 8 flat top-level apps
  await page.getByRole('button', { name: '切换应用', exact: true }).click()
  const nav = page.locator('nav.cognitive-nav')
  await nav.waitFor()
  assert.equal(await nav.getByRole('link').count(), 8, 'Top-level app switcher must stay flat at 8 apps')
  assert.equal(
    await nav.getByRole('link', { name: '场景视图', exact: true }).getAttribute('aria-current'),
    'page',
    'Published scene view route must highlight 场景视图 in CognitiveNav'
  )
  await page.keyboard.press('Escape')

  // 3. KPI Strip, Perspective Tabs, 1-Hop Linked Objects, Panel Slide-Over Drawer & Evidence Anchor Modal
  await page.getByText(/4,500\.00\s*万元|75\.00%|7500/).first().waitFor()

  // Switch perspectives if multiple tabs exist
  const tabs = page.locator('[role="tablist"] [role="tab"]')
  const tabCount = await tabs.count()
  if (tabCount > 1) {
    await tabs.nth(1).click()
  }
  // Find perspective containing 1-hop linked object ASSET-A
  for (let i = 0; i < Math.max(1, tabCount); i++) {
    if (tabCount > 1) await tabs.nth(i).click()
    if (await page.locator('.svp-linked-card').count() > 0) break
  }
  await page.getByText('分列展示 · 不自动求和').first().waitFor()
  await page.getByText('ASSET-A').first().waitFor()

  // Open 1-hop Linked Object in Slide-Over Panel mode
  await page.getByRole('button', { name: /抽屉预览/ }).first().click()
  const drawer = page.locator('.pub-drawer')
  await drawer.waitFor()
  assert.ok((await drawer.textContent())?.includes('ASSET-A'), 'Panel drawer must display linked ASSET-A facts')
  await drawer.getByRole('button', { name: '关闭对象面板' }).click()
  await drawer.waitFor({ state: 'hidden' })

  // Evidence anchor pill inspection (if evidence anchor exists on current or first perspective)
  if (tabCount > 1) await tabs.first().click()
  const anchorPill = page.locator('.svp-evidence-pill').first()
  if ((await anchorPill.count()) > 0) {
    await anchorPill.click()
    const modal = page.locator('.svp-anchor-dialog')
    await modal.waitFor()
    await modal.getByRole('button', { name: '关闭证据详情' }).click()
    await modal.waitFor({ state: 'hidden' })
  }

  // 4. Deterministic 3-State Checks: FORMULA LTV check on FIN-A & blocked_missing_evidence on Collateral view
  await page.getByText('FORMULA').first().waitFor()
  await page.getByText(/75\.00%|7500/).first().waitFor()

  // Navigate to collateral-instance-review to verify blocked_missing_evidence ("缺证停算") & no queue reload on row click
  const collateralUrl =
    `${uiOrigin}/#/cognitive/scene-views/${collateralView.id}/published` +
    `?base=${encodeURIComponent(catalog.base)}&revision=${collateralView.published_revision}`
  await page.goto(collateralUrl)
  await page.getByRole('heading', { name: collateralView.published_name || collateralView.name }).waitFor()
  const queueRows = page.locator('.pub-queue-row')
  await queueRows.first().waitFor()
  await delay(200)

  let pubDefinitionReads = 0
  let queueListReads = 0
  const trackRowClickReads = req => {
    const u = req.url()
    if (u.includes(`/${collateralView.id}/published`)) pubDefinitionReads++
    if (u.includes(`/${collateralView.id}/records?`)) queueListReads++
  }
  page.on('request', trackRowClickReads)

  const qCount = await queueRows.count()
  assert.ok(qCount >= 2, 'collateral-instance-review must list at least 2 seeded collateral records')
  let sawBlocked = false
  for (let i = 0; i < qCount; i++) {
    await queueRows.nth(i).click()
    await delay(200)
    if ((await page.getByText('缺证停算').count()) > 0) {
      sawBlocked = true
    }
  }
  page.off('request', trackRowClickReads)
  assert.equal(pubDefinitionReads, 0, 'Selecting a queue row must not reload published view definition')
  assert.equal(queueListReads, 0, 'Selecting a queue row must not reload or reset the paginated queue list')
  assert.equal(sawBlocked, true, 'collateral-instance-review must surface 缺证停算 (blocked_missing_evidence) without fabricating values')

  // 5. UI-03 Non-Fallback for Missing Record & 409 Stale Revision Gate
  await page.goto(`${publishedUrl}&record=RECORD_DOES_NOT_EXIST`)
  await page.getByText(/未找到指定记录/).waitFor()
  assert.equal(await page.locator('.svp-root').count(), 0, 'Missing record must not render fallback detail panel')

  await page.goto(
    `${uiOrigin}/#/cognitive/scene-views/${facilityView.id}/published?base=${encodeURIComponent(catalog.base)}&revision=999`
  )
  await page.getByText(/新版本|修订|过期|409/).first().waitFor()

  // Return to valid FIN-A published workbench for action & responsive checks
  guardGetOnly = false
  await page.goto(`${publishedUrl}&record=FIN-A`)
  await page.getByRole('heading', { name: facilityView.published_name || facilityView.name }).waitFor()
  await page.getByText('FIN-A').first().waitFor()

  // 6. Governed Human Action Initiation (Failure Path Preserves Input + Normal Preflight -> 202 PENDING_APPROVAL)
  const actionSection = page.locator('.svp-action-card').first()
  await actionSection.waitFor()
  if ((await actionSection.count()) > 0) {
    // Snapshot FIN-A before action apply
    const beforeDetailRes = await fetch(
      `${apiOrigin}/api/cognitive/scene-views/${facilityView.id}/records/FIN-A?base=${encodeURIComponent(catalog.base)}&revision=${facilityView.published_revision}`
    )
    assert.equal(beforeDetailRes.status, 200)
    const beforeDetail = await beforeDetailRes.json()
    const beforeMargin = beforeDetail.record?.values?.margin_ratio_bps

    // Failure path: enter invalid negative number (-100) -> preflight rejects/blocks, preserving typed input
    const numInputs = actionSection.locator('input[type="number"]')
    const nCount = await numInputs.count()
    assert.ok(nCount >= 2, 'confirm_collateral_ltv_margin must render both numeric parameter inputs')
    await numInputs.nth(0).fill('-100')
    await numInputs.nth(1).fill('3600000000')
    await actionSection.getByRole('button', { name: '1. 预检门禁与后果' }).first().click()
    await actionSection.getByText('门禁拦截 · 未通过预检').waitFor()
    assert.equal(await numInputs.nth(0).inputValue(), '-100', 'Failed preflight must preserve user input')

    // Normal path: fill valid supplement_margin_bps (2500) & adjusted_exposure_fen (3600000000)
    await numInputs.nth(0).fill('2500')
    await numInputs.nth(1).fill('3600000000')
    const textInputs = actionSection.locator('input:not([type="number"])')
    const tCount = await textInputs.count()
    for (let i = 0; i < tCount; i++) {
      const val = await textInputs.nth(i).inputValue()
      if (!val) await textInputs.nth(i).fill('LTV 达 75%，提请增补保证金比例至 25%')
    }

    // Preflight -> verify before -> value diff -> test real HTTP 409 preserving user inputs -> re-preflight & 202 apply
    await actionSection.getByRole('button', { name: '1. 预检门禁与后果' }).first().click()
    await actionSection.getByText('预检通过', { exact: false }).waitFor()
    const editsText = (await actionSection.locator('.svp-edits').textContent()) || ''
    assert.ok(editsText.includes('→'), `Preflight plannedEdits must display before -> after diff: ${editsText}`)

    let intercept409Once = true
    const conflictRoute = async route => {
      if (intercept409Once && route.request().method() === 'POST') {
        intercept409Once = false
        await route.fulfill({
          status: 409,
          contentType: 'application/json',
          body: JSON.stringify({ message: '记录在预检后已发生变更，请重新预检后再提交' })
        })
        return
      }
      await route.continue()
    }
    await page.route(url => url.pathname.endsWith('/apply'), conflictRoute)
    await actionSection.getByRole('button', { name: '2. 提交变更提案' }).click()
    await actionSection.getByText(/记录在预检后已发生变更/).waitFor()
    assert.equal(await numInputs.nth(0).inputValue(), '2500', 'HTTP 409 on apply must preserve user input 0')
    assert.equal(await numInputs.nth(1).inputValue(), '3600000000', 'HTTP 409 on apply must preserve user input 1')
    await page.unroute(url => url.pathname.endsWith('/apply'), conflictRoute)

    // Re-preflight and submit real L3 proposal -> 202 PENDING_APPROVAL
    await actionSection.getByRole('button', { name: '1. 预检门禁与后果' }).first().click()
    await actionSection.getByText('预检通过', { exact: false }).waitFor()
    const submitBtn = actionSection.getByRole('button', { name: '2. 提交变更提案' })
    await submitBtn.waitFor()
    const applyRespPromise = page.waitForResponse(r => r.url().includes('/apply') && r.request().method() === 'POST')
    await submitBtn.click()
    const applyResp = await applyRespPromise
    const applyBody = await applyResp.text()
    assert.equal(applyResp.status(), 202, `expected 202 PENDING_APPROVAL, got ${applyResp.status()}: ${applyBody}`)
    const applyJson = JSON.parse(applyBody)
    assert.equal(applyJson.status, 'PENDING_APPROVAL')
    assert.ok(applyJson.proposalId?.startsWith('PROP_'), `missing proposalId: ${applyBody}`)

    // Wait past post-submit detail refresh to guarantee banner & proposalId are NEVER wiped by watcher re-hydration
    await delay(400)
    await actionSection.getByText('已提交 L3 提案 · 待审批').waitFor()
    await actionSection.getByText(applyJson.proposalId).waitFor()
    const pollBtn = actionSection.getByRole('button', { name: '刷新提案审批状态' })
    await pollBtn.waitFor()
    const pollRespPromise = page.waitForResponse(r => r.url().includes('/action-requests/') && r.request().method() === 'GET')
    await pollBtn.click()
    const pollResp = await pollRespPromise
    assert.equal(pollResp.status(), 200)
    await delay(300)
    await actionSection.getByText('已提交 L3 提案 · 待审批').waitFor()
    await actionSection.getByText(applyJson.proposalId).waitFor()

    // Verify underlying FIN-A instance was NOT directly mutated prior to L3 approval
    const afterDetail = await (
      await fetch(
        `${apiOrigin}/api/cognitive/scene-views/${facilityView.id}/records/FIN-A?base=${encodeURIComponent(catalog.base)}&revision=${facilityView.published_revision}`
      )
    ).json()
    assert.equal(
      afterDetail.record?.values?.margin_ratio_bps,
      beforeMargin,
      'Submitting L3 proposal must return 202 PENDING_APPROVAL without prematurely mutating active instance'
    )
  }

  // 7. Global Copilot Focused Context & Four-Viewport Visual/Overflow Verification
  await page.screenshot({ path: join(screenshotDir, 'm1-desktop-1366.png'), animations: 'disabled' })
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), '1366px overflow')

  // Docked Copilot viewport check + clickable citation roundtrip
  await page.getByRole('button', { name: /请 AIP 核对/ }).click()
  const copilot = page.locator('#global-copilot')
  await copilot.waitFor()
  await copilot.locator('.context').waitFor()
  const ctxText = (await copilot.locator('.context').textContent()) || ''
  assert.ok(!ctxText.includes('合成示例'), `Instance-backed view must not hardcode "合成示例" in Copilot context: ${ctxText}`)
  const citationLink = copilot.locator('.scene-ref-link').first()
  await citationLink.waitFor()
  const citationHref = await citationLink.getAttribute('href')
  assert.ok(citationHref?.includes(`/scene-views/${facilityView.id}/published`), `Copilot citation must link back to published view: ${citationHref}`)
  assert.ok(citationHref?.includes('perspective='), `Copilot citation must preserve active perspective on initial open: ${citationHref}`)
  const reportText = (await copilot.locator('.report').first().textContent()) || ''
  assert.ok(reportText.includes('合成种子实例'), `Synthetic-seed Copilot report must explicitly display "合成种子实例": ${reportText}`)
  assert.ok(!reportText.includes('合成示例'), `Instance-backed Copilot report must not say "合成示例": ${reportText}`)
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), '1366px + Copilot overflow')
  await page.screenshot({ path: join(screenshotDir, 'm1-desktop-copilot.png'), animations: 'disabled' })
  await page.getByRole('button', { name: '收起全局助手' }).click()

  // Tablet 800px
  await page.setViewportSize({ width: 800, height: 1204 })
  await delay(150)
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), '800px tablet overflow')
  await page.screenshot({ path: join(screenshotDir, 'm1-tablet-800.png'), animations: 'disabled' })

  // Mobile 390px
  await page.setViewportSize({ width: 390, height: 844 })
  await delay(150)
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), '390px mobile overflow')
  await page.screenshot({ path: join(screenshotDir, 'm1-mobile-390.png'), animations: 'disabled' })

  assert.deepEqual(pageErrors, [], `Unexpected page errors: ${pageErrors.join('; ')}`)
  console.log(`M1 Scene Views E2E suite passed across 4 viewports. Screenshots: ${screenshotDir}`)
} finally {
  await browser?.close().catch(() => {})
  vite.kill('SIGTERM')
  server.kill('SIGTERM')
  if (!process.env.SCENE_SCREENSHOTS) {
    await rm(work, { recursive: true, force: true }).catch(() => {})
  }
}
