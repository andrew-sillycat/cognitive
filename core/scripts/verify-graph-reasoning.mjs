import './supabase-preview.mjs'
// End-to-end Playwright + API + Blind-Spec (MoZi CE-1..CE-8) verification suite for Cognitive Graph Reasoning V2:
// 1. GET-only initial load, Fact Mode visual purity (two-line minimal nodes, micro risk dot, zero text plasters/sticky boxes, zero sandbox bleed, collapsed vacant right rail)
// 2. Progressive 3-section business inspector (clean Chinese banking terms, zero fx/Interface/bps/INT64/分/双签审批 leaks, state reset across nodes, blank-canvas click collapse)
// 3. Vertex incremental canvas editing: right-click Search Around merge, Histogram Filter, Undo / Redo, draggable splitter, canvas pan & node drag
// 4. Progressive research annotation editor + Save Subgraph Branch & v2 to Supabase + historical revision guard + GET-only reload persistence + polymorphic interface template (CreditSubject)
// 5. Toolbar verification (查找路径 / 股权穿透 / 互保闭环) + parameter bar (工具条查证 + 参数条) + idempotent "并入底稿" + cross-app OSS Object Set roundtrip
// 6. Explicit What-If Stress Sandbox boundary (amber dashed frame + watermark banner + before->after delta capsules + action remediation loop + undo stack isolation + 100% zero residual bleed on exit)
// 7. Slide-over SceneViewPanel evidence drawer (inert + Escape focus return) + 4-viewport bounding-box & toolbar non-collision checks (1366, 1366+Copilot, 800, 390)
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

function isSimulation(req) {
  return req.method() === 'POST' && req.url().endsWith('/graph-reasoning/query') && req.postDataJSON().mode === 'simulate'
}

async function verifyManualScenarioInputs(browser, origin, overview) {
  const page = await browser.newPage({ viewport: { width: 1440, height: 920 }, locale: 'zh-CN' })
  page.setDefaultTimeout(10000)
  const errors = []
  page.on('pageerror', e => errors.push(e.message))
  let requests = 0
  page.on('request', req => {
    if (isSimulation(req)) requests++
  })
  const saved = overview.graphs.find(graph => graph.name === '青川集团担保圈与实控核查底稿')
  assert.ok(saved)
  await page.goto(origin + '/#/cognitive/graph?graphId=' + encodeURIComponent(saved.id))
  await page.getByText('v1 · 已保存').waitFor()
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()
  const rail = page.locator('aside.gr-left-rail')
  const run = rail.getByRole('button', { name: /运行情景推演/ })
  const panel = page.locator('section[aria-label="情景三态对比"]')
  const entity = rail.locator('#gr-sim-entity')
  const property = rail.locator('#gr-sim-property')
  const delta = rail.locator('#gr-sim-delta')
  const options = select => select.locator('option').evaluateAll(items => items.map(i => i.value).filter(Boolean))
  const execute = async () => {
    const [response] = await Promise.all([
      page.waitForResponse(r => isSimulation(r.request())),
      run.click()
    ])
    assert.equal(response.status(), 200, await response.text())
    const result = await response.json()
    assert.equal(result.dependencyIncomplete, false)
    assert.equal(result.simulation.readOnly, true)
    assert.equal(result.simulation.state, 'evaluated')
    await panel.waitFor()
    return { request: response.request().postDataJSON(), result }
  }

  assert.equal(await entity.inputValue(), '')
  assert.equal(await property.inputValue(), '')
  assert.ok(await run.isDisabled())
  const asset = overview.initialGraph.nodes.find(n => n.id === 'ASSET-A')
  const assetType = overview.skeleton.entityTypes.find(t => t.key === asset.entityType)
  await entity.selectOption(asset.id)
  assert.equal(await property.inputValue(), '')
  await property.locator('option[value="appraised_value_fen"]').waitFor({ state: 'attached' })
  const available = await options(property)
  assert.ok(available.includes('appraised_value_fen'))
  for (const key of available) {
    assert.ok(assetType.properties.some(p => p.key === key && p.numeric && !p.identity), key)
    assert.ok(Number.isSafeInteger(asset.properties[key]), '不能把缺失的属性当成零值 ' + key)
  }
  await property.selectOption('appraised_value_fen')
  assert.match(await rail.innerText(), /6,?000(?:\.0+)?\s*万/)
  assert.equal(await delta.inputValue(), '')
  assert.notEqual(await delta.getAttribute('type'), 'range')
  assert.ok(await run.isDisabled())
  await delta.fill('-25.49')
  assert.equal(requests, 0, '输入参数不得自动运行情景')
  const relative = await execute()
  assert.deepEqual(relative.request.shock, { expectedValue: asset.properties.appraised_value_fen, entityId: asset.id, property: 'appraised_value_fen', deltaPctBps: -2549 })
  const changed = relative.result.simulation.facilityImpacts.find(f => f.facilityId === 'FIN-A')
  assert.equal(changed.beforeCollateralFen, asset.properties.appraised_value_fen)
  assert.equal(changed.shockedCollateralFen, 4470600000)
  assert.equal(changed.shockedLtvBps, 10066)

  await rail.getByRole('button', { name: '指定金额', exact: true }).click()
  await panel.waitFor({ state: 'hidden' })
  const amount = rail.locator('#gr-sim-value')
  assert.equal(await amount.inputValue(), '')
  assert.ok(await run.isDisabled())
  await amount.fill('4800.000001')
  assert.equal(requests, 1)
  const absolute = await execute()
  assert.deepEqual(absolute.request.shock, { expectedValue: asset.properties.appraised_value_fen, entityId: asset.id, property: 'appraised_value_fen', overrideValue: 4800000001 })
  assert.equal(absolute.result.simulation.facilityImpacts.find(f => f.facilityId === 'FIN-A').shockedCollateralFen, 4800000001)
  await entity.selectOption('FIN-A')
  await panel.waitFor({ state: 'hidden' })
  assert.equal(await property.inputValue(), '')
  assert.ok(!(await options(property)).includes('appraised_value_fen'))
  await property.selectOption('exposure_amount_fen')
  assert.match(await rail.innerText(), /4,?500(?:\.0+)?\s*万/)
  assert.ok(await run.isDisabled(), '更换对象后不能沿用上一个假设')

  const guarantee = overview.initialGraph.edges.find(e =>
    e.relationType === 'external_guarantee' && e.from === 'ORG-B' && e.to === 'ORG-A')
  assert.ok(guarantee)
  await rail.getByRole('button', { name: '关系调整', exact: true }).click()
  const anchor = rail.locator('#gr-sim-relation-entity')
  const relation = rail.locator('#gr-sim-relation')
  assert.equal(await anchor.inputValue(), '')
  await anchor.selectOption(guarantee.from)
  assert.equal(await relation.inputValue(), '')
  assert.ok(await run.isDisabled())
  await relation.selectOption('edge:' + guarantee.id)
  assert.ok(await run.isDisabled(), '选中关系后应明确选择调整或排除')
  assert.equal(requests, 2)
  await rail.getByRole('button', { name: '调整数值' }).click()
  const relationProperty = rail.locator('#gr-sim-relation-property')
  assert.equal(await relationProperty.inputValue(), '')
  await relationProperty.selectOption('amount_fen')
  assert.equal(await relationProperty.locator('option:checked').innerText(), '担保责任金额')
  const relationRatio = rail.locator('#gr-sim-relation-delta')
  assert.equal(await relationRatio.inputValue(), '')
  assert.match(await rail.innerText(), /3,?000万/)
  await relationRatio.fill('-100.01')
  assert.ok(await run.isDisabled())
  await relationRatio.fill('-12.34')
  const reduced = await execute()
  assert.equal(reduced.request.relationShock.deltaPctBps, -1234)
  assert.equal(reduced.result.graph.edges.find(edge => edge.id === guarantee.id).properties.amount_fen, 2629800000)
  await rail.getByRole('button', { name: '指定金额', exact: true }).click()
  const relationAmount = rail.locator('#gr-sim-relation-value')
  assert.equal(await relationAmount.inputValue(), '')
  await relationAmount.fill('2000.0000001')
  assert.ok(await run.isDisabled())
  await relationAmount.fill('2000')
  const changedLink = await execute()
  assert.equal(changedLink.request.disabledEdgeIds, undefined)
  assert.deepEqual(changedLink.request.relationShock, {
    edgeId: guarantee.id, property: 'amount_fen', expectedValue: guarantee.properties.amount_fen, overrideValue: 2000000000
  })
  assert.equal(changedLink.result.graph.edges.find(edge => edge.id === guarantee.id).properties.amount_fen, 2000000000)
  assert.equal(changedLink.result.simulation.cycleAmplified, true, '金额变动应保留原担保关系')
  await rail.getByRole('button', { name: '排除这笔关系' }).click()
  const removed = await execute()
  assert.deepEqual(removed.request.disabledEdgeIds, [guarantee.id])
  assert.equal(removed.request.shock, undefined)
  assert.equal(removed.result.simulation.cycleAmplified, false)
  assert.ok(!removed.result.graph.edges.some(e => e.id === guarantee.id))
  await anchor.selectOption(asset.id)
  await panel.waitFor({ state: 'hidden' })
  assert.equal(await relation.inputValue(), '')
  assert.ok(!(await options(relation)).includes('edge:' + guarantee.id))
  assert.ok(await run.isDisabled())
  assert.equal(requests, 5)

  await rail.getByRole('button', { name: '属性调整', exact: true }).click()
  await rail.getByRole('button', { name: '仅画布对象' }).click()
  assert.ok(!(await options(entity)).includes('ASSET-B'))
  await entity.selectOption(asset.id)
  await property.selectOption('appraised_value_fen')
  await delta.fill('-25')
  await rail.getByRole('checkbox', { name: '同时调整一笔关系' }).check()
  await anchor.selectOption(guarantee.from)
  await relation.selectOption('edge:' + guarantee.id)
  await rail.getByRole('button', { name: '排除这笔关系' }).click()
  const combined = await execute()
  assert.ok(combined.request.scopeNodeIds.includes(asset.id))
  assert.equal(combined.request.shock.deltaPctBps, -2500)
  assert.equal(combined.result.simulation.cycleAmplified, false)
  assert.equal(combined.result.simulation.stages[0].cycleAmplified, true)
  assert.equal(combined.result.simulation.stages[0].cycleCount, 1)
  assert.equal(combined.result.simulation.stages[1].cycleAmplified, false)
  assert.equal(combined.result.simulation.stages[1].cycleCount, 0)
  assert.ok(
    combined.result.simulation.stages[1].changes.some(
      c => c.port === 'cycle_amplified' && c.before?.value === 'true' && c.after?.value === 'false'
    ),
    'Expected topology cycle_detection diff cycle_amplified: true -> false in Stage 2 changes'
  )
  assert.match(await panel.locator('[data-stage="baseline"]').innerText(), /互保环 1 个/)
  assert.match(await panel.locator('[data-stage="shocked"]').innerText(), /互保环已断开/)
  assert.equal(combined.result.simulation.facilityImpacts.find(f => f.facilityId === 'FIN-A').shockedLtvBps, 10000)
  assert.equal(requests, 6)

  // Save inputs only and re-fetch from the server. Reopening must use the
  // selected edge, the correct unit and the scope of the executed scenario.
  const savedEdits = await page.request.post(origin + '/api/cognitive/graph-reasoning/graphs', {
    data: { action: 'save', graph: {
      name: '手工输入与范围重开验证', nodeIds: combined.request.scopeNodeIds,
      scenarios: [
        { name: '单笔金额重开', shockKind: 'relation', entityId: guarantee.from, maxHops: 3,
          relationShock: changedLink.request.relationShock },
        { name: '组合条件重开', shockKind: 'property', entityId: asset.id, maxHops: 3, canvasOnly: true,
          relationAnchorId: guarantee.from, disabledEdgeIds: [guarantee.id], property: 'appraised_value_fen',
          overrideValue: absolute.request.shock.overrideValue }
      ]
    } }
  })
  assert.equal(savedEdits.status(), 200, await savedEdits.text())
  const stored = await savedEdits.json()
  assert.equal(stored.scenarios[0].relationShock.expectedValue, undefined)
  await page.goto(origin + '/#/cognitive/graph?graphId=' + encodeURIComponent(stored.id))
  await page.reload()
  await page.getByText('v1 · 已保存').waitFor()
  await page.locator('.gr-canvas-toolbar button.scenario').click()
  const reopen = async name => {
    const [response] = await Promise.all([
      page.waitForResponse(r => isSimulation(r.request())),
      page.locator('.gr-scenario-pill', { hasText: name }).click()
    ])
    assert.equal(response.status(), 200, await response.text())
    return response.request().postDataJSON()
  }
  assert.deepEqual((await reopen('单笔金额重开')).relationShock, changedLink.request.relationShock)
  assert.equal(await relationAmount.inputValue(), '2000')
  const reopened = await reopen('组合条件重开')
  assert.deepEqual(reopened.shock, absolute.request.shock)
  assert.deepEqual(reopened.disabledEdgeIds, [guarantee.id])
  assert.deepEqual(reopened.scopeNodeIds.sort(), combined.request.scopeNodeIds.sort())
  assert.equal(await amount.inputValue(), '4800.000001')

  const current = await (await page.request.get(origin + '/api/cognitive/graph-reasoning/overview')).json()
  assert.equal(current.initialGraph.nodes.find(n => n.id === asset.id).properties.appraised_value_fen, asset.properties.appraised_value_fen)
  assert.equal(current.initialGraph.edges.find(e => e.id === guarantee.id).properties.amount_fen, guarantee.properties.amount_fen)
  assert.deepEqual(errors, [])
  await page.close()
  console.log('Manual scenario inputs verified against the ontology, real values and guarantee edge')
}

async function verifyScenarioPrecision(browser, origin) {
  const page = await browser.newPage({ viewport: { width: 1440, height: 920 }, locale: 'zh-CN' })
  page.setDefaultTimeout(10000)
  const errors = []
  page.on('pageerror', e => errors.push(e.message))
  const cases = [[-2500, 7000, 'pass'], [-2549, 7046, 'breach'], [0, 5250, 'pass']]
  const scenarios = cases.map(([deltaPctBps]) => ({
    name: '估值变动 ' + deltaPctBps, shockKind: 'property', entityId: 'ASSET-A',
    property: 'appraised_value_fen', deltaPctBps, maxHops: 3,
    actionSimulation: { actionId: 'confirm_collateral_ltv_margin', targetId: 'FIN-A',
      parameters: { adjusted_exposure_fen: 3150000000, supplement_margin_bps: 3700 } }
  }))
  const saved = await page.request.post(origin + '/api/cognitive/graph-reasoning/graphs', {
    data: { action: 'save', graph: { name: '精确基点验证', nodeIds: ['FIN-A', 'ASSET-A'], scenarios } }
  })
  assert.equal(saved.status(), 200, await saved.text())
  await page.goto(origin + '/#/cognitive/graph?graphId=' + encodeURIComponent((await saved.json()).id))
  await page.getByText('v1 · 已保存').waitFor()
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()
  const input = page.locator('#gr-sim-delta')
  for (const [delta, ratio, state] of cases) {
    const response = page.waitForResponse(r => isSimulation(r.request()))
    await page.locator('.gr-scenario-pill', { hasText: '估值变动 ' + delta + ' ' }).click()
    const r = await response
    assert.equal(r.request().postDataJSON().shock.deltaPctBps, delta)
    assert.equal(r.status(), 200)
    const body = await r.json()
    assert.equal(body.dependencyIncomplete, false)
    const f = body.simulation.facilityImpacts[0]
    assert.equal(f.afterLtvBps, ratio)
    assert.equal(f.afterState, state)
    if (delta === -2549) {
      assert.equal(f.shockedLtvBps, 10066)
      assert.equal(body.simulation.stages[1].aggregateLtvBps, f.shockedLtvBps)
    }
    const card = page.locator('.gr-stage-card[data-stage="remediated"]', { hasText: (ratio / 100).toFixed(2) + '%' })
    await card.waitFor()
    const percent = await input.inputValue()
    assert.notEqual(percent, '')
    assert.equal(Number(percent), delta / 100)
    assert.notEqual(await input.getAttribute('type'), 'range')
    await card.locator('details summary').click()
    assert.match(await card.innerText(), /RULE_FACILITY_COLLATERAL_LTV/)
    await card.locator('details summary').click()
    console.log('Reopened', delta, 'bps, LTV', ratio, 'bps, verdict', state)
  }
  assert.deepEqual(errors, [])
}

const { chromium } = loadPlaywright()
const work = await mkdtemp(join(tmpdir(), 'cognitive-graph-reasoning-v2-'))
const screenshotDir = process.env.GRAPH_SCREENSHOTS || join(work, 'screenshots')
await mkdir(screenshotDir, { recursive: true })

const serverBin = join(work, 'cognitive-server')
execFileSync('go', ['build', '-trimpath', '-o', serverBin, './cmd/cognitive'], {
  env: { ...process.env, CGO_ENABLED: '1' },
  stdio: 'inherit'
})
const seedDir = execFileSync('go', ['run', './scripts/testdata/credit', '-test-saved-scenarios'], {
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
  let overview
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`${uiOrigin}/api/cognitive/graph-reasoning/overview`)
      if (r.ok) {
        overview = await r.json()
        break
      }
    } catch {
      // Wait for server + Vite proxy
    }
    await delay(250)
  }
  assert.ok(overview?.domain, `Graph overview did not become ready. Server stderr:\n${serverLog}`)
  assert.ok(Array.isArray(overview.graphs) && overview.graphs.length >= 2, 'Expected seeded subgraph instance + template in overview.graphs')

  // API negative guard: unknown JSON field rejected with 400
  const unknownRes = await fetch(`${uiOrigin}/api/cognitive/graph-reasoning/query`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ mode: 'cycles', unexpectedField: true })
  })
  assert.equal(unknownRes.status, 400, 'Expected DisallowUnknownFields 400 on unexpectedField')

  // API remote node search check
  const nodeSearchRes = await fetch(`${uiOrigin}/api/cognitive/graph-reasoning/nodes?q=${encodeURIComponent('青川')}&entityType=Organization`)
  assert.equal(nodeSearchRes.status, 200)
  const nodeSearchJson = await nodeSearchRes.json()
  assert.ok(nodeSearchJson.nodes?.length >= 2, `Expected >=2 Organization matches for 青川, got ${JSON.stringify(nodeSearchJson)}`)

  browser = await chromium.launch({ executablePath: resolveChromiumPath() })
  await verifyManualScenarioInputs(browser, uiOrigin, overview)
  if (process.argv.includes('--scenario-precision')) {
    await verifyScenarioPrecision(browser, uiOrigin)
  } else {
    await verifyGraph(browser, overview)
  }
} finally {
  await browser?.close().catch(() => {})
  vite.kill('SIGTERM')
  server.kill('SIGTERM')
  if (!process.env.GRAPH_SCREENSHOTS) {
    await rm(work, { recursive: true, force: true }).catch(() => {})
  }
}

async function verifyGraph(browser, overview) {
  const page = await browser.newPage({
    viewport: { width: 1366, height: 860 },
    locale: 'zh-CN',
    colorScheme: 'light',
    reducedMotion: 'reduce'
  })
  page.setDefaultTimeout(12000)

  const pageErrors = []
  const guardedMutations = []
  let queryRequestCount = 0
  const queryRequestBodies = []
  let guardGetOnly = true
  page.on('pageerror', err => pageErrors.push(err.message))
  page.on('request', req => {
    if (req.method() === 'POST' && req.url().includes('/graph-reasoning/query')) {
      queryRequestCount++
      try {
        queryRequestBodies.push(JSON.parse(req.postData() || '{}'))
      } catch {
        queryRequestBodies.push(null)
      }
    }
    if (guardGetOnly && req.url().includes('/api/') && req.method() !== 'GET') {
      guardedMutations.push(`${req.method()} ${req.url()}`)
    }
  })

  // CE-1: Check zero horizontal overflow AND zero left/right canvas toolbar bounding-box collision
  const checkNoOverflow = async label => {
    const report = await page.evaluate(() => {
      const docOverflow = document.documentElement.scrollWidth > window.innerWidth
      const offenders = []
      for (const sel of ['.gr-topbar', '.gr-canvas-toolbar', '.gr-param-bar', '.gr-results', '.gr-right-rail']) {
        const el = document.querySelector(sel)
        if (!el) continue
        const rect = el.getBoundingClientRect()
        if (rect.width > 0 && (rect.right > window.innerWidth + 1.5 || rect.left < -1.5)) {
          offenders.push(`${sel}(left=${Math.round(rect.left)},right=${Math.round(rect.right)},vw=${window.innerWidth})`)
        }
      }
      const editGrp = document.querySelector('.gr-canvas-edit-group')?.getBoundingClientRect()
      const viewGrp = document.querySelector('.gr-canvas-view-group')?.getBoundingClientRect()
      let toolbarOverlap = false
      if (editGrp && viewGrp && editGrp.width > 0 && viewGrp.width > 0) {
        const horizOverlap = Math.min(editGrp.right, viewGrp.right) - Math.max(editGrp.left, viewGrp.left) > 1
        const vertOverlap = Math.min(editGrp.bottom, viewGrp.bottom) - Math.max(editGrp.top, viewGrp.top) > 1
        toolbarOverlap = horizOverlap && vertOverlap
      }
      return { docOverflow, offenders, toolbarOverlap }
    })
    assert.ok(
      !report.docOverflow && report.offenders.length === 0 && !report.toolbarOverlap,
      `Layout overflow or toolbar collision at ${label}: ${JSON.stringify(report)}`
    )
  }

  // A preview is not a selection. A selected object survives a round trip within this workspace.
  const objectHome = `${uiOrigin}/#/cognitive/object-explorer?workspace_id=credit`
  const exploration = page.getByRole('navigation', { name: '业务探索', exact: true })
  const graphTab = exploration.getByRole('link', { name: '关系探索' })
  const objectTab = exploration.getByRole('link', { name: '对象探索' })
  const homeSearch = page.getByRole('searchbox', { name: '按名称、编号、类型或属性搜索对象' })
  const inlineSearch = page.getByRole('searchbox', { name: '输入关键词过滤' })
  await page.goto(objectHome)
  await homeSearch.waitFor()
  for (const width of [390, 800, 1366]) {
    await page.setViewportSize({ width, height: 860 })
    await checkNoOverflow('explore-' + width)
    const tabs = await exploration.boundingBox()
    const searchBox = await homeSearch.boundingBox()
    assert.ok(tabs.x >= 0 && tabs.x + tabs.width <= width && tabs.y + tabs.height <= searchBox.y)
  }
  await homeSearch.click()
  await page.keyboard.type('ORG-')
  assert.equal(await inlineSearch.inputValue(), 'ORG-', 'Typing must continue as the home search becomes a filter')
  assert.equal(await inlineSearch.evaluate(el => el === document.activeElement), true)
  assert.doesNotMatch(await graphTab.getAttribute('href'), /focus=/)
  await page.getByRole('row', { name: /青川集团 ORG-B/ }).click()
  const targetQuery = new URLSearchParams((await graphTab.getAttribute('href')).split('?')[1])
  assert.equal(targetQuery.get('focus'), 'ORG-B')
  assert.equal(targetQuery.get('focusType'), 'Organization')
  assert.equal(targetQuery.get('workspace_id'), 'credit')
  await graphTab.click()
  await page.getByRole('heading', { name: '样例·青川集团' }).waitFor()
  assert.equal(await page.getByRole('button', { name: '预览场景' }).count(), 0)
  const connected = new Set(['ORG-B'])
  for (const edge of overview.initialGraph.edges) {
    if (edge.from === 'ORG-B') connected.add(edge.to)
    if (edge.to === 'ORG-B') connected.add(edge.from)
  }
  const rendered = await page.locator('.gr-svg .gr-node-card').evaluateAll(nodes => nodes.map(n => n.dataset.nodeId))
  assert.deepEqual(new Set(rendered), connected)
  await objectTab.click()
  await inlineSearch.waitFor()
  assert.equal(await inlineSearch.inputValue(), 'ORG-')
  assert.equal(await page.locator('tr.selected').getAttribute('data-instance'), 'ORG-B')
  await page.getByRole('button', { name: '在关系探索中打开 →' }).click()
  await page.getByRole('link', { name: '查看档案 →' }).click()
  await page.getByRole('heading', { name: '样例·青川集团', level: 1 }).waitFor()
  assert.equal(await page.locator('.ov-actions-bar a').count(), 0)
  await page.goto(`${uiOrigin}/#/cognitive/scene-views?entity=Organization&record=ORG-B`)
  await page.getByText('当前对象类型暂无可用的已发布场景视图。').waitFor()
  await page.getByRole('link', { name: '查看对象档案' }).click()
  await page.getByRole('heading', { name: '样例·青川集团', level: 1 }).waitFor()
  await page.goto(objectHome)
  await homeSearch.fill('FIN-A')
  await page.getByRole('button', { name: '查看档案', exact: true }).click()
  await page.getByRole('link', { name: '授信押品与敞口复核台 →' }).click()
  await page.getByRole('region', { name: '已发布场景工作台' }).waitFor()
  assert.match(page.url(), /credit-facility-review\/published.*revision=\d+.*record=FIN-A/)
  await page.goto(objectHome)
  await homeSearch.fill('ORG-B')
  await inlineSearch.waitFor()
  await page.goto(objectHome + '-other')
  await homeSearch.waitFor()
  assert.equal(await homeSearch.inputValue(), '')
  assert.doesNotMatch(await graphTab.getAttribute('href'), /focus=/)
  await page.goto(`${uiOrigin}/#/cognitive/graph?focus=ORG-B&focusType=CreditFacility`)
  await page.getByText(/未找到指定对象/).waitFor()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 0)
  await page.goto(objectHome)
  await homeSearch.waitFor()
  assert.deepEqual(guardedMutations, [], 'Exploring real object links should only require reads')

  // Use a separate browser workspace for a real second publication on the temporary server.
  const reviewer = await browser.newPage()
  try {
    const catalogUrl = `${uiOrigin}/api/cognitive/scene-views`
    const catalog = await (await reviewer.request.get(catalogUrl)).json()
    const alternate = await reviewer.request.post(catalogUrl, {
      data: {
        action: 'publish', base: catalog.base, revision: 0, id: 'facility-reference',
        entity: 'CreditFacility', source: 'instances', name: '授信编号核对', fields: ['facility_id']
      }
    })
    assert.equal(alternate.status(), 200)
    await reviewer.goto(objectHome + '&type=CreditFacility&instance=FIN-A')
    await reviewer.getByRole('link', { name: /选择场景视图/ }).click()
    const choices = reviewer.getByRole('region', { name: '适用的场景视图' })
    await choices.getByRole('link', { name: /授信押品与敞口复核台/ }).waitFor({ timeout: 5000 })
    await choices.getByRole('link', { name: /授信编号核对/ }).click()
    await reviewer.getByRole('heading', { name: '授信编号核对', exact: true }).waitFor()
    assert.match(reviewer.url(), /facility-reference\/published.*workspace_id=credit.*revision=1.*record=FIN-A/)
  } finally {
    await reviewer.close()
  }

  // On a separate page, compare direct questions and manual skills without an LLM.
  const assistantPage = await browser.newPage({ viewport: { width: 1600, height: 900 }, locale: 'zh-CN' })
  assistantPage.setDefaultTimeout(12000)
  assistantPage.on('pageerror', err => pageErrors.push(err.message))
  try {
    await assistantPage.goto(`${uiOrigin}/#/cognitive/graph`)
    await assistantPage.locator('.gr-svg .gr-node-card').first().waitFor()
    await assistantPage.getByRole('button', { name: '全局助手', exact: true }).click()
    const panel = assistantPage.locator('#global-copilot')
    const skills = panel.getByLabel('助手技能')
    await skills.waitFor()
    assert.deepEqual(await skills.locator('option').allTextContents(), ['技能 · 自动', '查找路径', '展开关联', '股权穿透', '互保闭环', '解释规则命中', '核查关系依据'])
    const query = panel.getByLabel('向全局助手提问')
    const messages = panel.locator('.graph-report')
    const results = assistantPage.locator('.gr-result-card')
    let queryCount = 0
    assistantPage.on('request', r => {
      if (r.url().includes('/graph-reasoning/query') || r.url().endsWith('/copilot/conversations') && r.method() === 'POST') queryCount++
    })
    const ask = async (question, expected) => {
      const before = await messages.count()
      if (question) await query.fill(question)
      await panel.locator('button.send').click()
      await messages.nth(before).getByText(expected, { exact: false }).first().waitFor()
    }
    await ask('查找林甲的路径', '请指定终点')
    assert.match(await panel.getByLabel('技能起点').inputValue(), /PER-A/)
    await ask('一号厂房', '17 条路径')
    assert.equal(await results.count(), 17)
    await panel.getByRole('button', { name: '路径 3', exact: true }).click()
    await assistantPage.locator('.gr-result-card.active', { hasText: '路径 #3' }).waitFor()
    await query.fill('只看最短的')
    await panel.locator('button.send').click()
    await assistantPage.getByRole('button', { name: '查看全部 17 条' }).waitFor()
    assert.equal(await results.count(), 3)
    assert.equal(queryCount, 2, '定位与筛选应复用同一次结果')
    await ask('改成正向还有几条', '9 条路径')
    await ask('林甲在青川制造的 73% 怎么来的', '合计 73.00%')
    await ask('青川集团卷入了哪些互保环', '1 个闭环')
    await ask('林甲涉及哪些互保闭环', '0 个闭环')
    assert.equal(await results.count(), 0)
    await ask('看青川集团对外担保了谁', '2 个对象、1 条关系')
    await assistantPage.getByRole('button', { name: '取消预览' }).click()
    await skills.selectOption({ label: '查找路径' })
    await panel.getByLabel('技能起点').fill('林甲')
    await panel.locator('.matches button').filter({ hasText: 'PER-A' }).click()
    await panel.getByLabel('技能终点').fill('一号厂房')
    await panel.locator('.matches button').filter({ hasText: 'ASSET-A' }).click()
    await ask('', '9 条路径')
    assert.equal(queryCount, 8, '每次回答只请求一次，画布不重复查图')
    // S3.1: K05 & K06 read-only deterministic basis skills in Fact Mode and Scenario Mode
    await ask('FIN-A为什么标红', '75.00%')
    await assistantPage.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()
    await assistantPage.locator('.gr-canvas-area.is-sandbox').waitFor()
    assert.deepEqual(await skills.locator('option').allTextContents(), ['技能 · 自动', '解释规则命中', '核查关系依据'])
    await assistantPage.locator('.gr-scenarios-strip').getByRole('button', { name: /情景 1：一号厂房估值折价 -25%/ }).click()
    await assistantPage.locator('section[aria-label="情景三态对比"] [data-stage="shocked"]', { hasText: 'LTV 100.00%' }).waitFor()
    await ask('查找林甲到一号厂房的路径', '仅支持「解释规则命中」与「核查关系依据」')
    await ask('FIN-A为什么标红', '试算假设阶段 · 未写入正式账本')
    assert.match(await messages.last().innerText(), /100\.00%/)
    await assistantPage.goto(objectHome)
    await skills.waitFor({ state: 'detached' })
  } finally {
    await assistantPage.close()
  }

  // 1. Initial GET-only load & Fact Mode Visual Purity (CE-4, CE-6)
  await page.goto(`${uiOrigin}/#/cognitive/graph`)
  await page.getByRole('heading', { name: '关系探索', exact: true }).waitFor()
  await page.getByText('v1 · 已保存').waitFor()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').waitFor()
  await page.locator('.gr-svg .gr-node-risk-dot').first().waitFor()
  await page.locator('.gr-svg .gr-node-note-icon').first().waitFor()

  // CE-4 & Contract 1/3/4: Zero text plasters, zero yellow sticky boxes, zero TBox tab, zero Sandbox UI bleed in Fact Mode
  assert.equal(await page.locator('.gr-svg .gr-node-delta-pill').count(), 0, 'Fact Mode must render zero text plaster capsules on nodes')
  assert.equal(await page.locator('.gr-svg .gr-node-note-text').count(), 0, 'Fact Mode must render zero bulky sticky note boxes below nodes')
  assert.equal(await page.getByRole('button', { name: '本体推理骨架' }).count(), 0, 'TBox skeleton tab must be removed from Graph Reasoning')
  assert.equal(await page.locator('.gr-sandbox-banner').count(), 0, 'Sandbox banner must not exist in Fact Mode')
  assert.equal(await page.locator('.gr-canvas-area.is-sandbox').count(), 0, 'Sandbox dashed border must not exist in Fact Mode')
  assert.equal(await page.locator('.gr-scenarios-strip').count(), 0, 'Sandbox scenarios strip must be hidden in Fact Mode')
  assert.equal(await page.locator('aside.gr-right-rail').count(), 0, 'Right inspector must start collapsed when no node is selected')
  assert.equal(await page.getByText('隔离合成授信样例 · 非生产').count(), 0, 'Database-backed graph must never show sample/non-prod badge')
  assert.equal(await page.getByRole('tab', { name: '分析', exact: true }).count(), 0, '左栏不得再存在名为「分析」的页签')
  assert.equal(await page.getByRole('button', { name: '展开一跳', exact: true }).count(), 0, '页面不得再存在旧的「展开一跳」按钮')

  // Risk dot toggle works cleanly in Fact Mode
  const riskToggle = page.getByRole('button', { name: '风险角标', exact: true })
  assert.ok((await page.locator('.gr-svg .gr-node-risk-dot').count()) >= 2, 'Expected >=2 risk dot indicators in Fact Mode')
  await riskToggle.click()
  assert.equal(await page.locator('.gr-svg .gr-node-risk-dot').count(), 0, 'Toggling off 风险角标 must hide node risk dots')
  await riskToggle.click()
  assert.ok((await page.locator('.gr-svg .gr-node-risk-dot').count()) >= 2, 'Toggling on 风险角标 must restore node risk dots')

  const pageBodyText = await page.locator('section.gr-page').innerText()
  for (const banned of ['数据库实时属性', '实时水合', '全库检索', 'paid_in_fen', 'asset_cert_no', 'joint_liability', 'INT64 BPS']) {
    assert.ok(!pageBodyText.includes(banned), `Business UI must not render raw technical token "${banned}"`)
  }
  assert.deepEqual(guardedMutations, [], 'Initial load of /#/cognitive/graph must be strictly GET-only')
  guardGetOnly = false

  // 1a. Progressive 3-Section Right Inspector + Business Language + State Reset & Blank-Canvas Collapse (CE-3, CE-4, CE-6)
  await page.locator('.gr-svg .gr-node-card[data-node-id="FIN-A"]').click()
  const rightRail = page.locator('aside.gr-right-rail')
  await rightRail.waitFor()
  const factsBlock = rightRail.locator('section[aria-label="核心事实属性"]')
  await factsBlock.waitFor()
  const factsText = await factsBlock.innerText()
  assert.ok(factsText.includes('4,500.00 万元') && factsText.includes('75.00%'), `Expected clean financial facts for FIN-A, got: ${factsText}`)

  const ruleBlock = rightRail.locator('section[aria-label="风险规则命中"]')
  await ruleBlock.waitFor()
  const ruleSummaryBtn = ruleBlock.locator('.gr-rule-summary-btn')
  assert.equal(await ruleSummaryBtn.getAttribute('aria-expanded'), 'false', 'Risk rule section must default to 1-line collapsed summary')
  await ruleSummaryBtn.click()
  assert.equal(await ruleSummaryBtn.getAttribute('aria-expanded'), 'true', 'Clicking risk rule summary must expand clause basis')
  assert.ok((await ruleBlock.innerText()).includes('押品评估净值敞口覆盖率 (LTV) 校验'), 'Expected LTV rule name in progressive inspector')

  // CE-3 & CE-4: Zero raw fx / Interface / bps / 分 / 双签审批 in right inspector; handoff link carries viewId, revision & record
  const railText = await rightRail.innerText()
  for (const bannedToken of ['Interface', 'INT64', 'bps', '（分）', '(分)', '双签审批']) {
    assert.ok(!railText.includes(bannedToken), `Right inspector must not leak technical/approval token "${bannedToken}", got:\n${railText}`)
  }
  assert.ok(!/\bfx\b/i.test(railText), `Right inspector must not leak raw "fx" token, got:\n${railText}`)
  const handoffHref = await ruleBlock.getByRole('link', { name: '打开场景视图 →' }).getAttribute('href')
  assert.ok(
    handoffHref?.includes('credit-facility-review') && handoffHref.includes('revision=') && handoffHref.includes('record=FIN-A'),
    `Expected deep-link handoff with viewId, revision & record=FIN-A, got: ${handoffHref}`
  )
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-subgraph.png'), animations: 'disabled' })

  // CE-6: Switching to another node resets rule disclosure state (no cross-node state bleed)
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-C"]').click()
  assert.equal(
    await rightRail.locator('section[aria-label="风险规则命中"] .gr-rule-summary-btn').getAttribute('aria-expanded'),
    'false',
    'Switching from FIN-A to ORG-C must reset rule disclosure back to collapsed'
  )

  // CE-6: Clicking blank SVG canvas background deselects node and collapses right rail
  const initialSvgBox = await page.locator('.gr-svg-scroll').boundingBox()
  assert.ok(initialSvgBox, 'Expected SVG scroll container')
  await page.mouse.click(initialSvgBox.x + 14, initialSvgBox.y + 14)
  assert.equal(await page.locator('aside.gr-right-rail').count(), 0, 'Clicking blank canvas must collapse right inspector')

  await page.getByRole('button', { name: '切换应用', exact: true }).click()
  const nav = page.locator('nav.cognitive-nav')
  await nav.waitFor()
  assert.equal(await nav.getByRole('link', { name: '业务探索', exact: true }).getAttribute('aria-current'), 'page')
  await page.keyboard.press('Escape')
  await nav.waitFor({ state: 'hidden' })
  await checkNoOverflow('desktop-1366-initial')

  // 1b. Viewport-Locked Height, Toolbar Verification Visibility, Draggable Split Resizer, Canvas Pan & Expand Redraw
  const assertViewportFit = async label => {
    const fit = await page.evaluate(() => {
      const btn = Array.from(document.querySelectorAll('.gr-verify-group button')).find(b => b.textContent?.trim() === '查找路径')
      const svg = document.querySelector('svg.gr-svg')
      const btnRect = btn?.getBoundingClientRect()
      const svgRect = svg?.getBoundingClientRect()
      return {
        docScrollH: document.documentElement.scrollHeight,
        winH: window.innerHeight,
        btnTop: btnRect ? Math.round(btnRect.top) : -1,
        btnBottom: btnRect ? Math.round(btnRect.bottom) : -1,
        svgTop: svgRect ? Math.round(svgRect.top) : -1,
        svgH: svgRect ? Math.round(svgRect.height) : -1
      }
    })
    assert.ok(
      fit.docScrollH <= fit.winH + 2 &&
        fit.btnTop >= 0 &&
        fit.btnBottom > 0 &&
        fit.btnBottom <= fit.winH &&
        fit.svgH >= 160,
      `Expected viewport-locked layout with toolbar 查找路径 & SVG canvas simultaneously visible at ${label}: ${JSON.stringify(fit)}`
    )
  }
  await assertViewportFit('1366x860')
  await page.setViewportSize({ width: 1366, height: 768 })
  await delay(150)
  await assertViewportFit('1366x768')
  await page.setViewportSize({ width: 1366, height: 860 })
  await delay(150)

  // Instant redraw on ▷ 展开 from the toolbar explore menu + parameter bar when changing hops/mode + Undo restore
  await page.locator('.gr-svg .gr-node-card[data-node-id="FIN-A"]').click()
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: '探索关联', exact: true }).click()
  await page.locator('.gr-around').getByRole('button', { name: '按关系与跳数展开…', exact: true }).click()
  const expandParamBar = page.locator('.gr-param-bar')
  await expandParamBar.getByRole('group', { name: '展开跳数上限' }).waitFor()
  await expandParamBar.getByRole('group', { name: '展开跳数上限' }).getByRole('button', { name: '1', exact: true }).click()
  await expandParamBar.getByRole('button', { name: '按条件重绘', exact: true }).click()
  await expandParamBar.getByRole('button', { name: '▷ 展开', exact: true }).click()
  await page.getByText(/邻域构图已重绘（起点 FIN-A · 1 跳/).waitFor()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 4, 'FIN-A 1-hop redraw should yield 4 nodes')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-expand-redraw.png'), animations: 'disabled' })
  await page.getByRole('button', { name: '撤销', exact: true }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 6, 'Undo should restore 6-node subgraph')
  await expandParamBar.getByRole('button', { name: '关闭探索参数', exact: true }).click()
  await expandParamBar.waitFor({ state: 'hidden' })
  await page.getByRole('button', { name: '收起详情面板', exact: true }).click()

  // Draggable horizontal splitter resize & collapse back + SVG canvas drag-to-pan
  const beforeResultsH = await page.locator('#gr-results-panel').evaluate(el => Math.round(el.getBoundingClientRect().height))
  const splitterBox = await page.getByRole('separator', { name: '上下拖拽调整底部明细面板高度' }).boundingBox()
  assert.ok(splitterBox, 'Expected draggable horizontal split resizer')
  await page.mouse.move(splitterBox.x + splitterBox.width / 2, splitterBox.y + splitterBox.height / 2)
  await page.mouse.down()
  await page.mouse.move(splitterBox.x + splitterBox.width / 2, splitterBox.y - 60, { steps: 5 })
  await page.mouse.up()
  const afterResultsH = await page.locator('#gr-results-panel').evaluate(el => Math.round(el.getBoundingClientRect().height))
  assert.ok(afterResultsH >= beforeResultsH + 45, `Expected draggable splitter to expand bottom panel (${beforeResultsH} -> ${afterResultsH})`)
  await page.getByRole('button', { name: '▼ 收起明细', exact: true }).click()

  const beforeViewBox = await page.locator('svg.gr-svg').getAttribute('viewBox')
  const svgBox = await page.locator('.gr-svg-scroll').boundingBox()
  assert.ok(svgBox, 'Expected draggable svg viewport')
  await page.mouse.move(svgBox.x + 24, svgBox.y + 24)
  await page.mouse.down()
  await page.mouse.move(svgBox.x + 114, svgBox.y + 74, { steps: 5 })
  await page.mouse.up()
  const afterViewBox = await page.locator('svg.gr-svg').getAttribute('viewBox')
  assert.notEqual(afterViewBox, beforeViewBox, 'Expected dragging SVG canvas background to pan viewBox')

  // Drag individual node card on SVG canvas + reset via ⊡ 复位
  const orgNode = page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]')
  const beforeTransform = await orgNode.getAttribute('transform')
  const nodeBox = await orgNode.boundingBox()
  assert.ok(nodeBox, 'Expected ORG-A node card bounding box')
  await page.mouse.move(nodeBox.x + 40, nodeBox.y + 20)
  await page.mouse.down()
  await page.mouse.move(nodeBox.x + 110, nodeBox.y - 25, { steps: 6 })
  await page.mouse.up()
  const afterTransform = await orgNode.getAttribute('transform')
  assert.notEqual(afterTransform, beforeTransform, 'Expected dragging node card to update SVG transform position')

  await page.getByRole('button', { name: '复位画布视图', exact: true }).click()
  assert.equal(await page.locator('svg.gr-svg').getAttribute('viewBox'), beforeViewBox)
  assert.equal(await orgNode.getAttribute('transform'), beforeTransform)

  // New Blank Subgraph starts truly empty (0 nodes, 0 edges) and supports batch picker + right-click Search Around
  await page.getByRole('button', { name: '＋ 新建子图', exact: true }).click()
  await page.getByRole('heading', { name: '开始图谱探索', exact: true }).waitFor()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 0, 'New blank subgraph must start with 0 nodes')
  for (const verifyName of ['查找路径', '股权穿透', '互保闭环']) {
    assert.ok(
      await page.locator('.gr-verify-group').getByRole('button', { name: verifyName, exact: true }).isDisabled(),
      `Verify button ${verifyName} must be disabled on an empty canvas`
    )
  }
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-empty-new.png'), animations: 'disabled' })
  const picker = page.getByRole('dialog', { name: '添加到图谱' })
  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  const search = picker.getByLabel('检索本体实体')
  assert.ok(await search.evaluate(el => el === document.activeElement))
  await search.fill('ORG-A')
  await picker.getByRole('checkbox', { name: /ORG-A/ }).check()
  await search.fill('missing-cg-id-12345')
  await picker.getByText(/没有匹配的对象/).waitFor()
  assert.equal(await picker.getByRole('checkbox').count(), 0)
  await search.fill('PER-A')
  await picker.getByRole('checkbox', { name: /PER-A/ }).check()
  await page.screenshot({ path: join(screenshotDir, 'graph-picker.png') })
  await picker.getByRole('button', { name: '添加到图谱（2）' }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 2)
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click({ button: 'right' })
  await page.locator('.gr-around button span').first().waitFor()
  await page.screenshot({ path: join(screenshotDir, 'graph-around.png') })
  await page.locator('.gr-around button span').first().click()
  assert.ok((await page.locator('.gr-svg .gr-edge-group').count()) > 0)
  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await page.locator('.gr-seed-quick-chip').first().click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 1, 'Quick root chip should drop exactly 1 node onto blank canvas')

  // Return to seeded 6-node subgraph
  let acceptTempDiscard = true
  const onTempDialog = async dlg => {
    if (acceptTempDiscard) await dlg.accept()
  }
  page.on('dialog', onTempDialog)
  await page.getByRole('tab', { name: /底稿/ }).click()
  await page.locator('.gr-lib-card', { hasText: '青川集团担保圈与实控核查底稿' }).click()
  await page.getByText('v1 · 已保存').waitFor()
  acceptTempDiscard = false
  page.off('dialog', onTempDialog)

  // 2. Vertex Incremental Canvas Operations: Right-Click / Toolbar Search Around merge, Histogram Filter, Undo / Redo
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: '探索关联', exact: true }).click()
  await page.locator('.gr-around button span').first().click()
  await page.getByText('v1 · 已修改').waitFor()
  assert.ok((await page.locator('.gr-svg .gr-node-card').count()) >= 7, 'Expected >=7 nodes after Search Around incremental merge')

  // Histogram Filter out + Undo / Redo
  await page.getByRole('tab', { name: '筛选', exact: true }).click()
  const relationFilter = page.locator('.gr-hist-group', { hasText: '关系两端的对象' })
  const relation = relationFilter.locator('.gr-hist-row').first()
  const endpointCount = Number(await relation.locator('.gr-hist-count').innerText())
  await relation.click()
  await page.getByRole('button', { name: '仅保留', exact: true }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), endpointCount)
  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await page.locator('.gr-hist-row', { hasText: '自然人' }).click()
  await page.getByRole('button', { name: '移出画布', exact: true }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').count(), 0, 'PER-A should be filtered out')
  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').waitFor()
  await page.getByRole('button', { name: '重做', exact: true }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').count(), 0)
  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').waitFor()

  // 3. CE-8 Polymorphic Interface Search + Progressive Research Annotation + Save Subgraph Copy & v2 + Historical Revision Guard + Reload
  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await page.getByLabel('按本体类型或接口筛选').selectOption('iface:CreditSubject')
  await page.getByLabel('检索本体实体').fill('青川')
  await page.locator('dialog label.existing', { hasText: 'ORG-A' }).waitFor()
  await page.keyboard.press('Escape')

  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  const noteSection = page.locator('section[aria-label="研判批注"]')
  await noteSection.waitFor()
  assert.equal(await page.getByLabel('节点研判批注内容').count(), 0, 'Annotation textarea must be progressively collapsed until user clicks edit/add')
  await noteSection.getByRole('button', { name: /编辑|＋ 添加批注/ }).click()
  await page.getByLabel('节点研判批注内容').fill('核心授信申请人，关注互保环传导')
  await page.getByRole('button', { name: '应用批注至子图', exact: true }).click()
  await noteSection.locator('.gr-note-summary-card', { hasText: '核心授信申请人，关注互保环传导' }).waitFor()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"] .gr-node-note-icon').waitFor()

  await page.getByRole('button', { name: '另存副本', exact: true }).click()
  await page.getByLabel('子图名称').fill('青川专案核查分支底稿')
  await page.getByRole('button', { name: '确认保存子图', exact: true }).click()
  await page.getByText(/已持久化保存子图实例「青川专案核查分支底稿 · v1」/).waitFor()

  // Modify & save v2, then switch to historical v1 and verify 保存版本 is hidden to prevent 409 trap
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await noteSection.getByRole('button', { name: '编辑', exact: true }).click()
  await page.getByLabel('节点研判批注内容').fill('核心授信申请人 v2 核查通过')
  await page.getByRole('button', { name: '应用批注至子图', exact: true }).click()
  await page.getByRole('button', { name: '保存版本', exact: true }).click()
  await page.getByText(/已保存子图「青川专案核查分支底稿」新版本 v2/).waitFor()

  await page.getByRole('tab', { name: /底稿/ }).click()
  await page.locator('#gr-inst-rev').selectOption('1')
  await page.getByText('v1 · 历史快照 (最新 v2)').waitFor()
  assert.equal(await page.getByRole('button', { name: '保存版本', exact: true }).count(), 0, '保存版本 must be hidden on historical revision')

  // Full page reload must remain GET-only and persist in Supabase (not localStorage)
  guardedMutations.length = 0
  guardGetOnly = true
  await page.reload()
  await page.getByRole('heading', { name: '关系探索', exact: true }).waitFor()
  assert.deepEqual(guardedMutations, [], 'Reloading /#/cognitive/graph must be strictly GET-only')
  guardGetOnly = false

  await page.getByRole('tab', { name: /底稿/ }).click()
  await page.locator('.gr-lib-card', { hasText: '青川专案核查分支底稿' }).click()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"] .gr-node-note-icon').waitFor()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await page.locator('section[aria-label="研判批注"] .gr-note-summary-card', { hasText: '核心授信申请人 v2 核查通过' }).waitFor()

  // Dirty guard & Archive confirmation dialog checks
  const observedDialogs = []
  page.on('dialog', async dlg => {
    observedDialogs.push(dlg.message())
    await dlg.accept()
  })

  // 4. CE-8 Parameterized Polymorphic Interface Template Instantiation (CreditSubject) + Restore Seeded Subgraph
  const tplCard = page.locator('.gr-tpl-card', { hasText: '授信主体 3 跳担保与实控标准模板' })
  await tplCard.getByRole('combobox').selectOption('ORG-B')
  await tplCard.getByRole('button', { name: '套用', exact: true }).click()
  await page.getByText(/已按模板「授信主体 3 跳担保与实控标准模板」围绕 ORG-B/).waitFor()

  // Template instantiation marks canvas dirty; switching back triggers dirty confirmation dialog
  await page.locator('.gr-lib-card', { hasText: '青川集团担保圈与实控核查底稿' }).click()
  await page.getByText('v1 · 已保存').waitFor()
  assert.ok(observedDialogs.some(m => m.includes('未保存')), `Expected unsaved changes confirmation dialog, got ${JSON.stringify(observedDialogs)}`)

  // 4b. Unified 探索关联 entry: toolbar, expand parameter bar, right inspector, detail table (S2b step 4)
  const toolbarExplore = page.locator('.gr-canvas-toolbar').getByRole('button', { name: '探索关联', exact: true })

  // No selection: forced click keeps the menu closed and shows a reason hint below the toolbar
  const seededBox = await page.locator('.gr-svg-scroll').boundingBox()
  assert.ok(seededBox, 'Expected SVG scroll container before explore entry checks')
  await page.mouse.click(seededBox.x + 14, seededBox.y + 14)
  assert.equal(await page.locator('aside.gr-right-rail').count(), 0, 'Explore entry checks must start with no selected node')
  await toolbarExplore.click({ force: true })
  await page.locator('#gr-verify-hint', { hasText: '请先在画布上单击选中一个对象' }).waitFor()
  assert.equal(await page.locator('.gr-around').isVisible(), false, '探索关联 must not open its menu without a selected node')

  // Selected FIN-A: 按关系与跳数展开… opens the expand parameter bar and merges explored neighbors into the canvas
  await page.locator('.gr-svg .gr-node-card[data-node-id="FIN-A"]').click()
  await toolbarExplore.click()
  await page.locator('.gr-around').getByRole('button', { name: '按关系与跳数展开…', exact: true }).click()
  const exploreParamBar = page.locator('.gr-param-bar')
  await exploreParamBar.getByRole('group', { name: '展开跳数上限' }).waitFor()
  await exploreParamBar.getByRole('group', { name: '展开跳数上限' }).getByRole('button', { name: '4', exact: true }).click()
  assert.equal(await exploreParamBar.getByRole('button', { name: '并入画布', exact: true }).getAttribute('aria-pressed'), 'true', 'Expand parameter bar must default to 并入画布')
  const beforeExploreIds = await page.locator('.gr-svg .gr-node-card').evaluateAll(els => els.map(el => el.getAttribute('data-node-id')))
  const beforeExploreCount = beforeExploreIds.length
  await exploreParamBar.getByRole('button', { name: '▷ 展开', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card').nth(beforeExploreCount).waitFor()
  const afterExploreIds = await page.locator('.gr-svg .gr-node-card').evaluateAll(els => els.map(el => el.getAttribute('data-node-id')))
  assert.ok(afterExploreIds.length > beforeExploreCount, `Explore parameter bar must merge nodes by default (${beforeExploreCount} -> ${afterExploreIds.length})`)
  for (const id of beforeExploreIds) {
    assert.ok(afterExploreIds.includes(id), `Original node ${id} must remain after merging explored neighbors`)
  }
  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await exploreParamBar.getByRole('button', { name: '关闭探索参数', exact: true }).click()
  await exploreParamBar.waitFor({ state: 'hidden' })

  // Right inspector 探索关联 ▾ opens the same menu and 展开全部直接关联 still expands direct neighbors
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  const rightExplore = page.locator('aside.gr-right-rail').getByRole('button', { name: '探索关联 ▾', exact: true })
  await rightExplore.waitFor()
  const beforeRightCount = await page.locator('.gr-svg .gr-node-card').count()
  await rightExplore.click()
  await page.locator('.gr-around').getByRole('button', { name: '展开全部直接关联', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card').nth(beforeRightCount).waitFor()
  assert.ok((await page.locator('.gr-svg .gr-node-card').count()) > beforeRightCount, 'Right inspector explore menu must expand direct neighbors')
  await page.getByRole('button', { name: '撤销', exact: true }).click()

  // Detail table 增量展开 opens the shared 探索关联 menu for that row instead of expanding immediately
  const beforeTableOpenIds = await page.locator('.gr-svg .gr-node-card').evaluateAll(els => els.map(el => el.getAttribute('data-node-id')))
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: '明细清单', exact: true }).click()
  const queryCountBeforeTableOpen = queryRequestCount
  const exploreTableRow = page.locator('.gr-table tbody tr', { hasText: 'FIN-A' }).first()
  await exploreTableRow.getByRole('button', { name: '增量展开', exact: true }).click()
  await page.locator('.gr-around').waitFor()
  assert.equal(await page.locator('.gr-around').isVisible(), true, '增量展开 must open the 探索关联 menu')
  assert.equal(await page.locator('.gr-around').getByRole('button', { name: '按关系与跳数展开…', exact: true }).count(), 1, '增量展开 must open the shared 探索关联 menu')
  assert.equal(queryRequestCount, queryCountBeforeTableOpen, 'Opening the 探索关联 menu from a detail row must not issue a query request')
  await page.keyboard.press('Escape')
  await page.locator('.gr-around').waitFor({ state: 'hidden' })
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: '关系画布', exact: true }).click()
  const afterTableOpenIds = await page.locator('.gr-svg .gr-node-card').evaluateAll(els => els.map(el => el.getAttribute('data-node-id')))
  assert.deepEqual(afterTableOpenIds, beforeTableOpenIds, 'Opening the 探索关联 menu from a detail row must not change canvas nodes')

  // 5. Toolbar Verification Buttons + Parameter Bar (Deterministic Modes + Per-Mode Response Preservation)
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').click()
  await page.locator('.gr-verify-group').getByRole('button', { name: '查找路径', exact: true }).click()
  await page.locator('.gr-pb-picking', { hasText: '作为终点' }).waitFor()
  await page.locator('.gr-svg .gr-node-card[data-node-id="FIN-A"]').click()
  await page.locator('.gr-result-card', { hasText: '路径 #1 ·' }).waitFor()
  assert.equal(
    await page.locator('.gr-verify-group').getByRole('button', { name: '查找路径', exact: true }).getAttribute('aria-pressed'),
    'true',
    '工具条「查找路径」按钮必须处于按下状态'
  )

  // Cycles + Save Ring as OSS Object Set
  await page.locator('.gr-verify-group').getByRole('button', { name: '互保闭环', exact: true }).click()
  await page.locator('.gr-param-bar').getByRole('button', { name: '全部闭环', exact: true }).click()
  const ringCard = page.locator('.gr-result-card', { hasText: '闭环 #1 ·' })
  await ringCard.waitFor()
  const ringText = await ringCard.textContent()
  assert.ok(ringText.includes('ORG-A') && ringText.includes('ORG-B') && ringText.includes('ORG-C'), `Expected ORG-A/B/C in ring: ${ringText}`)
  assert.ok(ringText.includes('1,800.00 万元'), `Expected 1,800.00 万元 min lock-in exposure: ${ringText}`)
  assert.ok(ringText.includes('7,000.00 万元'), `Expected 7,000.00 万元 cumulative guarantee: ${ringText}`)
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-cycles.png'), animations: 'disabled' })

  const untouchedCycleBody = queryRequestBodies.filter(b => b?.mode === 'cycles').at(-1)
  assert.ok(untouchedCycleBody, 'Expected at least one cycles query request body')
  assert.ok(
    untouchedCycleBody.relations === undefined,
    `未改动关系时互保闭环请求不得携带 relations: ${JSON.stringify(untouchedCycleBody)}`
  )
  const cycleParamBar = page.locator('.gr-param-bar')
  const firstRelChip = cycleParamBar.locator('.gr-pb-relations .gr-pb-rel input[type="checkbox"]').first()
  await firstRelChip.waitFor()
  await firstRelChip.click()
  await cycleParamBar.getByRole('button', { name: '重新计算', exact: true }).click()
  await delay(500)
  const touchedCycleBody = queryRequestBodies.filter(b => b?.mode === 'cycles').at(-1)
  assert.ok(
    Array.isArray(touchedCycleBody?.relations),
    `用户改动关系后互保闭环请求必须携带 relations 列表: ${JSON.stringify(touchedCycleBody)}`
  )
  await firstRelChip.click()
  await cycleParamBar.getByRole('button', { name: '重新计算', exact: true }).click()
  await page.locator('.gr-result-card', { hasText: '闭环 #1 ·' }).waitFor()

  // Re-clicking toolbar 查找路径 preserves its executed result without issuing a new query
  const queryCountBeforeRepath = queryRequestCount
  await page.locator('.gr-verify-group').getByRole('button', { name: '查找路径', exact: true }).click()
  await page.getByRole('button', { name: '▼ 收起明细', exact: true }).waitFor()
  await page.locator('.gr-result-card', { hasText: '路径 #1 ·' }).waitFor()
  assert.equal(queryRequestCount, queryCountBeforeRepath, '再次点击工具条「查找路径」必须命中上次结果，不得重复发查询')
  await page.locator('.gr-verify-group').getByRole('button', { name: '互保闭环', exact: true }).click()

  await cycleParamBar.getByRole('button', { name: '全部闭环', exact: true }).click()
  await page.getByRole('button', { name: '另存环内主体为对象集', exact: true }).click()
  await page.getByRole('button', { name: '确认保存对象集', exact: true }).click()
  await page.getByText(/已保存固定成员对象集「互保闭环风险主体集 · v1」/).waitFor()

  // 6. Cross-App Object Set Handoff + CE-5 Global Query "+ 并入底稿" Deduplication Check
  await page.getByRole('link', { name: /前往对象集工作台查看/ }).click()
  await page.getByRole('heading', { name: '对象集', exact: true }).waitFor()
  await page.getByText('查询结果 · 3 条').waitFor()

  guardedMutations.length = 0
  guardGetOnly = true
  await page.getByRole('link', { name: '在关系探索中打开', exact: true }).click()
  await page.getByText(/已从对象集工作台带入：互保闭环风险主体集 · v1/).waitFor()
  assert.deepEqual(guardedMutations, [], 'Navigating from Object Sets to Graph Reasoning must remain GET-only until user runs expand')
  guardGetOnly = false

  const handoffParamBar = page.locator('.gr-param-bar')
  await handoffParamBar.waitFor()
  assert.equal(
    await handoffParamBar.getByRole('group', { name: '展开来源' }).getByRole('button', { name: '对象集', exact: true }).getAttribute('aria-pressed'),
    'true',
    '从对象集工作台带入后探索参数条「来源」必须停在「对象集」'
  )
  assert.equal(
    await handoffParamBar.getByRole('group', { name: '画布合成策略' }).getByRole('button', { name: '并入画布', exact: true }).getAttribute('aria-pressed'),
    'true',
    '从对象集工作台带入后探索参数条必须默认并入画布'
  )
  const beforeHandoffIds = await page.locator('.gr-svg .gr-node-card').evaluateAll(els => els.map(el => el.getAttribute('data-node-id')))
  assert.ok(beforeHandoffIds.length >= 1, '对象集带入前画布必须已有节点以验证并入而非替换')
  await handoffParamBar.getByRole('button', { name: '▷ 展开', exact: true }).click()
  await page.getByText(/增量(并入完成|查询完成)/).waitFor()
  const afterHandoffIds = await page.locator('.gr-svg .gr-node-card').evaluateAll(els => els.map(el => el.getAttribute('data-node-id')))
  for (const id of beforeHandoffIds) {
    assert.ok(afterHandoffIds.includes(id), `对象集带入后「▷ 展开」必须并入画布，原节点 ${id} 不得被替换`)
  }

  await page.getByRole('button', { name: '载入对象集构图', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-C"]').waitFor()

  // Start from 1-node canvas (ORG-A only) to verify CE-5: Global Penetration discovers unmerged upstream shareholders and "并入底稿" merges idempotently!
  await page.getByRole('button', { name: '＋ 新建子图', exact: true }).click()
  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await picker.getByLabel('检索本体实体').fill('ORG-A')
  await picker.getByRole('checkbox', { name: /ORG-A/ }).check()
  await picker.getByRole('button', { name: '添加到图谱（1）' }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 1)

  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await page.locator('.gr-verify-group').getByRole('button', { name: '股权穿透', exact: true }).click()
  const perRow = page.locator('.gr-results tbody tr', { hasText: 'PER-A' })
  await perRow.waitFor()
  const perText = await perRow.textContent()
  assert.ok(
    perText.includes('73.00%') && !perText.includes('bps') && perText.includes('穿透达阈值 · 与人工实控一致'),
    `Expected clean 73.00% penetration row without raw bps leak: ${perText}`
  )
  const mergeBtn = page.locator('.gr-param-bar').getByRole('button', { name: /并入底稿/ })
  await mergeBtn.waitFor()
  await mergeBtn.click()
  assert.equal(
    await page.getByRole('button', { name: /并入底稿/ }).count(),
    0,
    'After merging global query nodes into canvas, 并入底稿 buttons must disappear'
  )
  await page.getByRole('button', { name: '返回画布', exact: true }).click()
  const mergedIds = await page.locator('.gr-svg .gr-node-card').evaluateAll(els => els.map(el => el.getAttribute('data-node-id')))
  assert.equal(new Set(mergedIds).size, mergedIds.length, `Merged canvas node IDs must be strictly deduplicated: ${JSON.stringify(mergedIds)}`)
  assert.ok(mergedIds.includes('ORG-A') && mergedIds.includes('PER-A'), 'Merged canvas must contain both ORG-A and discovered PER-A')

  await page.getByRole('button', { name: '＋ 新建子图', exact: true }).click()
  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await picker.getByLabel('检索本体实体').fill('ORG-A')
  await picker.getByRole('checkbox', { name: /ORG-A/ }).check()
  await picker.getByRole('button', { name: '添加到图谱（1）' }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 1, '保存前确认用例必须从单节点画布开始')
  await page.getByRole('button', { name: '保存子图', exact: true }).click()
  await page.getByLabel('子图名称').fill('闪光并入底稿查证底稿')
  await page.getByRole('button', { name: '确认保存子图', exact: true }).click()
  await page.getByText(/已持久化保存子图实例「闪光并入底稿查证底稿 · v1」/).waitFor()

  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await page.locator('.gr-verify-group').getByRole('button', { name: '股权穿透', exact: true }).click()
  await page.locator('.gr-results tbody tr', { hasText: 'PER-A' }).waitFor()

  const saveConfirm = page.locator('[aria-label="保存前确认"]')
  await page.getByRole('button', { name: '保存版本', exact: true }).click()
  await saveConfirm.waitFor()
  await page.waitForFunction(() => document.activeElement?.textContent?.trim() === '并入并保存')
  await saveConfirm.getByRole('button', { name: '并入并保存', exact: true }).click()
  await page.getByText(/已保存子图「闪光并入底稿查证底稿」新版本 v2/).waitFor()
  assert.equal(await saveConfirm.count(), 0, '并入并保存完成后保存前确认提示必须关闭')
  await page.getByRole('button', { name: '返回画布', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').waitFor()
  assert.ok(
    (await page.locator('.gr-svg .gr-node-card').count()) > 1,
    '并入并保存后重新打开的底稿画布必须包含查出的股东节点'
  )

  await page.getByRole('button', { name: '＋ 新建子图', exact: true }).click()
  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await picker.getByLabel('检索本体实体').fill('ORG-A')
  await picker.getByRole('checkbox', { name: /ORG-A/ }).check()
  await picker.getByRole('button', { name: '添加到图谱（1）' }).click()
  await page.getByRole('button', { name: '保存子图', exact: true }).click()
  await page.getByLabel('子图名称').fill('闪光仅存底稿查证底稿')
  await page.getByRole('button', { name: '确认保存子图', exact: true }).click()
  await page.getByText(/已持久化保存子图实例「闪光仅存底稿查证底稿 · v1」/).waitFor()

  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await page.locator('.gr-verify-group').getByRole('button', { name: '股权穿透', exact: true }).click()
  await page.locator('.gr-results tbody tr', { hasText: 'PER-A' }).waitFor()
  await page.getByRole('button', { name: '保存版本', exact: true }).click()
  await saveConfirm.waitFor()
  assert.ok(
    await saveConfirm.getByRole('button', { name: '仅保存底稿', exact: true }).isDisabled(),
    '底稿无改动时仅保存底稿必须禁用，避免反复保存相同内容'
  )
  await page.keyboard.press('Escape')
  await saveConfirm.waitFor({ state: 'hidden' })
  await page.waitForFunction(() => document.activeElement?.textContent?.trim() === '保存版本')
  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await picker.waitFor()
  await picker.getByLabel('检索本体实体').fill('ORG-B')
  await picker.getByRole('checkbox', { name: /ORG-B/ }).check()
  await picker.getByRole('button', { name: '添加到图谱（1）' }).click()
  await page.getByRole('button', { name: '保存版本', exact: true }).click()
  await saveConfirm.waitFor()
  assert.ok(
    await saveConfirm.getByRole('button', { name: '仅保存底稿', exact: true }).isEnabled(),
    '底稿有改动时仅保存底稿应可用'
  )
  await saveConfirm.getByRole('button', { name: '仅保存底稿', exact: true }).click()
  await page.getByText(/已保存子图「闪光仅存底稿查证底稿」新版本 v2/).waitFor()
  assert.equal(await saveConfirm.count(), 0, '仅保存底稿完成后保存前确认提示必须关闭')
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await page.locator('.gr-verify-group').getByRole('button', { name: '股权穿透', exact: true }).click()
  await page.locator('.gr-results tbody tr', { hasText: 'PER-A' }).waitFor()

  // E1: 推演中即使有未并入结果，「保存版本」也不可点
  assert.ok(
    await page.getByRole('button', { name: '保存版本', exact: true }).isEnabled(),
    '存在未并入结果且不在推演中时保存版本应可用'
  )
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()
  await page.locator('.gr-canvas-area.is-sandbox').waitFor()
  assert.ok(
    await page.getByRole('button', { name: '保存版本', exact: true }).isDisabled(),
    '情景推演中即使有未并入结果，保存版本也必须不可点'
  )
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()
  await page.locator('.gr-canvas-area.is-sandbox').waitFor({ state: 'hidden' })

  // S3: Explicit Query Scope Switch (全库 vs 仅画布对象) & Single-Canvas Result Overlay (never replaces existing canvas nodes!)
  await page.getByRole('button', { name: '＋ 新建子图', exact: true }).click()
  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await picker.getByLabel('检索本体实体').fill('')
  await picker.getByRole('checkbox', { name: /ORG-A/ }).check()
  await picker.getByRole('checkbox', { name: /CON-A/ }).check()
  await picker.getByRole('button', { name: '添加到图谱（2）' }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 2, 'S3 overlay test must start with ORG-A + CON-A on canvas')

  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await page.locator('.gr-verify-group').getByRole('button', { name: '互保闭环', exact: true }).click()
  await page.locator('.gr-result-card', { hasText: '闭环 #1 ·' }).waitFor()
  assert.equal(
    (await page.locator('[data-testid="verify-scope-badge"]').innerText()).trim(),
    '范围：全库',
    'Default verification scope badge must be 范围：全库'
  )
  // Unrelated base canvas node CON-A MUST remain on canvas (no canvas replacement!), while ORG-B & ORG-C overlay as preview nodes
  assert.equal(
    await page.locator('.gr-svg .gr-node-card[data-node-id="CON-A"]').count(),
    1,
    'S3 Single-Canvas Overlay: existing unrelated canvas node CON-A must never be replaced when cycles result arrives'
  )
  assert.equal(
    await page.locator('.gr-svg .gr-node-card.is-preview[data-node-id="ORG-B"]').count(),
    1,
    'Out-of-canvas ring member ORG-B must render as dashed preview node (.is-preview)'
  )
  assert.equal(
    await page.locator('.gr-svg .gr-node-card.is-preview[data-node-id="ORG-C"]').count(),
    1,
    'Out-of-canvas ring member ORG-C must render as dashed preview node (.is-preview)'
  )
  await page.screenshot({ path: join(screenshotDir, 'graph-s3-1366-overlay-preview.png'), animations: 'disabled' })

  // Switch scope to 仅画布对象 -> ORG-B & ORG-C are not in canvas, so 0 cycles within canvas objects and preview overlay clears
  const scopeGroup = page.locator('.gr-param-bar').getByRole('group', { name: '查询数据范围' })
  await scopeGroup.getByRole('button', { name: '仅画布对象', exact: true }).click()
  await page.locator('[data-testid="verify-scope-badge"]', { hasText: '范围：仅画布对象（2）' }).waitFor()
  assert.equal(await page.locator('.gr-result-card', { hasText: '闭环 #1 ·' }).count(), 0, '2-node canvas without ORG-B/ORG-C must report 0 cycles under 仅画布对象')
  assert.equal(await page.locator('.gr-svg .gr-node-card.is-preview').count(), 0, 'Preview nodes must clear under 仅画布对象')
  assert.equal(await page.locator('.gr-svg .gr-node-card[data-node-id="CON-A"]').count(), 1, 'CON-A must remain on canvas under 仅画布对象')

  // Switch back to 全库 -> merge discovered ring members into draft -> re-verify 仅画布对象 now finds the ring!
  await scopeGroup.getByRole('button', { name: '全库', exact: true }).click()
  await page.locator('.gr-result-card', { hasText: '闭环 #1 ·' }).waitFor()
  await page.locator('.gr-param-bar').getByRole('button', { name: /并入底稿/ }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card.is-preview').count(), 0, 'After 并入底稿, preview dashed classes must clear')
  await scopeGroup.getByRole('button', { name: '仅画布对象', exact: true }).click()
  await page.locator('[data-testid="verify-scope-badge"]', { hasText: '范围：仅画布对象（4）' }).waitFor()
  await page.locator('.gr-result-card', { hasText: '闭环 #1 ·' }).waitFor()
  await scopeGroup.getByRole('button', { name: '全库', exact: true }).click()
  await page.locator('.gr-param-bar').getByRole('button', { name: '返回画布', exact: true }).click()

  // Re-open seeded 6-node subgraph for Penetration screenshot & Explicit What-If Stress Sandbox verification
  await page.getByLabel('切换当前子图实例').selectOption('GRAPH_QINGCHUAN_RING_DD')
  await page.getByText('v1 · 已保存').waitFor()
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').waitFor()

  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await page.locator('.gr-verify-group').getByRole('button', { name: '股权穿透', exact: true }).click()
  await perRow.waitFor()
  await page.screenshot({ path: join(screenshotDir, 'graph-v3-1366-penetrate.png'), animations: 'disabled' })
  await page.locator('.gr-param-bar').getByRole('button', { name: '返回画布', exact: true }).click()
  const postPenetrateCanvasBox = await page.locator('.gr-svg-scroll').boundingBox()
  assert.ok(postPenetrateCanvasBox, 'Expected SVG canvas after returning from penetration')
  await page.mouse.click(postPenetrateCanvasBox.x + 14, postPenetrateCanvasBox.y + 14)

  // 6b. Relationship verification toolbar buttons + parameter bar + picking flows (S2b step 3)
  const verifyGroup = page.locator('.gr-verify-group')
  const verifyPathsBtn = verifyGroup.getByRole('button', { name: '查找路径', exact: true })
  const verifyCycleBtn = verifyGroup.getByRole('button', { name: '互保闭环', exact: true })

  // No selection: 查找路径 → click PER-A → click FIN-A → path result
  assert.equal(await page.locator('aside.gr-right-rail').count(), 0, 'Picking flow must start with no selected node / collapsed inspector')
  await verifyPathsBtn.click()
  await page.locator('.gr-pb-picking', { hasText: '作为起点' }).waitFor()
  const pathRow = page.locator('.gr-pb-path')
  const pathRelations = pathRow.getByRole('button', { name: /^关系，/ })
  const relationPanel = pathRow.getByRole('group', { name: '路径关系多选' })
  const checkPathRow = async () => {
    const sizes = await pathRow.evaluate(row => ({
      height: row.clientHeight, width: row.clientWidth, content: row.scrollWidth
    }))
    assert.ok(sizes.height <= 30 && sizes.content <= sizes.width + 1, `路径参数必须单行且无遮挡 ${JSON.stringify(sizes)}`)
  }
  await checkPathRow()
  await pathRelations.click()
  const pathCheckboxes = relationPanel.getByRole('checkbox')
  assert.equal(await pathCheckboxes.count(), overview.relationTypes.length)
  assert.equal(await relationPanel.locator('input:checked').count(), overview.relationTypes.length)
  await relationPanel.getByRole('button', { name: '清空' }).click()
  assert.equal(await relationPanel.locator('input:checked').count(), 0)
  await page.keyboard.press('Escape')
  await relationPanel.waitFor({ state: 'hidden' })
  assert.ok(await page.locator('.gr-pb-picking', { hasText: '作为起点' }).isVisible(), '清空后 Esc 只应收起关系菜单')
  await pathRelations.click()
  await relationPanel.getByRole('checkbox', { name: '股权出资' }).check()
  await relationPanel.getByRole('checkbox', { name: '融资债权债务' }).check()
  assert.match(await pathRelations.innerText(), /已选 2 项/)
  await page.keyboard.press('Escape')
  await relationPanel.waitFor({ state: 'hidden' })
  assert.ok(await page.locator('.gr-pb-picking', { hasText: '作为起点' }).isVisible(), '关闭关系菜单不应取消选点')
  const filteredPathQuery = page.waitForRequest(req =>
    req.url().endsWith('/graph-reasoning/query') && req.method() === 'POST' && req.postDataJSON().mode === 'paths'
  )
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').click()
  assert.equal(await page.locator('aside.gr-right-rail').count(), 0, 'Picking a node must not jump the right inspector')
  await page.locator('.gr-svg .gr-node-card[data-node-id="FIN-A"]').click()
  assert.deepEqual((await filteredPathQuery).postDataJSON().relations.sort(), ['credit_obligation', 'equity_ownership'])
  await page.locator('.gr-result-card', { hasText: '路径 #1 ·' }).waitFor()
  assert.equal(await page.locator('.gr-param-bar').count(), 1, 'Paths parameter bar must stay visible in the active mode')
  await checkPathRow()
  await pathRelations.click()
  await relationPanel.getByRole('button', { name: '清空' }).click()
  assert.ok(await page.getByRole('button', { name: '重新计算', exact: true }).isDisabled(), '空关系不可按全库关系查询')
  await relationPanel.getByRole('button', { name: '全选' }).click()
  await pathRow.getByText('起点', { exact: true }).click()
  await relationPanel.waitFor({ state: 'hidden' })
  await page.locator('.gr-param-bar').getByRole('button', { name: '重新计算', exact: true }).click()
  await page.locator('.gr-pb-dirty').waitFor({ state: 'hidden' })

  // Esc cancels picking, hides the hint, and never issues a query request
  const queryCountBeforeEsc = queryRequestCount
  await verifyPathsBtn.click()
  await page.locator('.gr-pb-picking', { hasText: '作为起点' }).waitFor()
  await page.keyboard.press('Escape')
  await page.locator('.gr-pb-picking').waitFor({ state: 'hidden' })
  await delay(300)
  assert.equal(queryRequestCount, queryCountBeforeEsc, 'Pressing Esc in picking mode must not trigger a query request')

  // 选点中点「返回画布」必须取消选点，随后单击节点是正常选中（右栏出现），而不是继续选点
  await page.locator('.gr-param-bar').getByRole('button', { name: '返回画布', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await verifyPathsBtn.click()
  await page.locator('.gr-pb-picking', { hasText: '作为终点' }).waitFor()
  assert.equal(await page.locator('.gr-svg-scroll.is-picking').count(), 1, '查找路径 must put canvas into picking state')
  await page.locator('.gr-param-bar').getByRole('button', { name: '返回画布', exact: true }).click()
  assert.equal(await page.locator('.gr-svg-scroll.is-picking').count(), 0, '返回画布 during picking must clear picking state')
  assert.equal(await page.locator('.gr-svg .gr-node-pick-origin').count(), 0, '返回画布 during picking must remove the path origin badge')
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').click()
  await rightRail.waitFor()
  assert.ok((await rightRail.innerText()).includes('PER-A'), 'Clicking a node after cancelling picking must select it normally instead of continuing picking')

  // Select PER-A → 查找路径 (命中上次结果) → 重新选点 → 选 PER-A 为起点 → 在终点组合框输入 FIN → 选 FIN-A → 结果
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').click()
  await verifyPathsBtn.click()
  await page.locator('.gr-param-bar').getByRole('button', { name: '重新选点', exact: true }).click()
  await page.locator('.gr-pb-picking', { hasText: '作为起点' }).waitFor()
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').click()
  await page.locator('.gr-pb-picking', { hasText: '作为终点' }).waitFor()
  await page.locator('#gr-pb-path-target').fill('FIN')
  await page.locator('.gr-pb-listbox').getByRole('option', { name: /FIN-A/ }).first().click()
  await page.locator('.gr-result-card', { hasText: '路径 #1 ·' }).waitFor()

  // Cycles must not silently widen the requested scope when the anchor has no match
  await page.locator('.gr-param-bar').getByRole('button', { name: '返回画布', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  await verifyCycleBtn.click()
  const anchorScopeBtn = page.locator('.gr-param-bar').getByRole('button', { name: '仅看选中主体相关', exact: true })
  await anchorScopeBtn.waitFor()
  assert.equal(await anchorScopeBtn.getAttribute('aria-pressed'), 'true', 'Anchor scope must be pressed after 互保闭环 with ORG-A selected')
  const anchoredCycleCard = page.locator('.gr-result-card', { hasText: '闭环 #1 ·' })
  await anchoredCycleCard.waitFor()
  assert.ok((await anchoredCycleCard.innerText()).includes('ORG-A'), 'Anchored cycle card must include ORG-A')

  await page.locator('.gr-param-bar').getByRole('button', { name: '返回画布', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card[data-node-id="PER-A"]').click()
  await verifyCycleBtn.click()
  await page.locator('#gr-verify-hint', { hasText: '未发现包含' }).waitFor()
  assert.equal(await anchorScopeBtn.getAttribute('aria-pressed'), 'true')
  assert.equal(await anchoredCycleCard.count(), 0, '选中主体不在任何闭环里，不能显示无关的闭环')

  // 7. Explicit What-If Scenario Simulation Boundary + Undo Isolation + Zero Residual Bleed (CE-2, CE-7)
  assert.ok(await page.getByRole('button', { name: '撤销', exact: true }).isDisabled(), 'Clean saved subgraph should have empty undo stack before sandbox')
  assert.ok(await page.getByRole('button', { name: '重做', exact: true }).isDisabled(), 'Clean saved subgraph should have empty redo stack before sandbox')
  await page.getByRole('tab', { name: /底稿/ }).click()
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()

  // Amber dashed sandbox boundary + watermark banner + bottom scenarios strip appear immediately; entering sandbox must NOT auto-run the simulation, user must click a scenario explicitly
  await page.locator('.gr-canvas-area.is-sandbox').waitFor()
  await page.locator('.gr-sandbox-banner', { hasText: '情景推演中' }).waitFor()
  const scenarioRailTab = page.getByRole('tab', { name: '情景参数', exact: true })
  await scenarioRailTab.waitFor()
  assert.equal(await scenarioRailTab.getAttribute('aria-selected'), 'true', '进入情景推演后左栏必须自动切换到「情景参数」')
  assert.equal(
    await page.getByRole('heading', { name: '情景参数', exact: true }).count(),
    1,
    'S2: 左栏展开「情景参数」时只允许存在唯一一个「情景参数」标题，不得重复'
  )
  assert.ok(
    (await page.locator('aside.gr-left-rail:not(.is-collapsed)').count()) >= 1,
    '进入情景推演后左栏必须自动展开'
  )
  assert.ok(
    (await page.locator('.gr-canvas-toolbar .gr-tool-pill.scenario').getAttribute('aria-pressed')) === 'true',
    '进入情景推演后工具条情景推演按钮必须处于按下状态'
  )
  assert.equal(await page.locator('table[aria-label="授信设施抵质押率重算表"]').count(), 0, 'Entering sandbox must not auto-run the simulation')
  const firstScenario = page.locator('.gr-scenarios-strip').getByRole('button', { name: /情景 1：一号厂房估值折价 -25%/ })
  await firstScenario.waitFor()
  await firstScenario.click()
  const finImpactRow = page.locator('table[aria-label="授信设施抵质押率重算表"] tbody tr', { hasText: 'FIN-A' })
  await finImpactRow.waitFor()
  const finImpactText = await finImpactRow.textContent()
  assert.ok(finImpactText.includes('75.00%') && finImpactText.includes('100.00%') && finImpactText.includes('突破红线'), `Unexpected LTV row: ${finImpactText}`)

  // S4: Three-state comparison panel before action (① 75.00% -> ② 100.00% -> ③ 待叠加缓释行动)
  const threeStagePanel = page.locator('section[aria-label="情景三态对比"]')
  await threeStagePanel.waitFor()
  assert.ok((await threeStagePanel.locator('[data-stage="baseline"]').innerText()).includes('LTV 75.00%'), 'Stage 1 baseline must show LTV 75.00%')
  const shockedBeforeAction = await threeStagePanel.locator('[data-stage="shocked"]').innerText()
  assert.ok(shockedBeforeAction.includes('LTV 100.00%') && shockedBeforeAction.includes('+25.00%'), `Stage 2 shocked must show LTV 100.00% (+25.00%): ${shockedBeforeAction}`)
  assert.ok((await threeStagePanel.locator('[data-stage="remediated"]').innerText()).includes('待叠加缓释行动'), 'Stage 3 before action must show 待叠加缓释行动')

  // Before -> After delta capsules render on impacted nodes in Sandbox Mode
  await page.locator('.gr-svg .gr-node-status-text', { hasText: '冲击源 -25%' }).waitFor()
  await page.locator('.gr-svg .gr-node-status-text', { hasText: 'LTV 75.00% → 100.00%' }).waitFor()

  // Right inspector in Sandbox Mode pins "本情景推演影响" at top and collapses baseline facts by default
  await page.locator('.gr-svg .gr-node-card[data-node-id="FIN-A"]').click()
  const sandboxImpactBox = page.locator('section[aria-label="本情景推演影响"]')
  await sandboxImpactBox.waitFor()
  assert.ok((await sandboxImpactBox.innerText()).includes('75.00% → 100.00%'), 'Expected 75.00% -> 100.00% delta in right inspector sandbox impact box')
  assert.equal(
    await page.locator('section[aria-label="核心事实属性"] .gr-accordion-head').getAttribute('aria-expanded'),
    'false',
    'Baseline fact attributes should default to collapsed while viewing Sandbox impact'
  )

  // S2b: During simulation the right inspector 探索关联 ▾ must be blocked with a hint, must not open the menu, and must keep the sandbox banner
  await page.locator('.gr-sandbox-banner', { hasText: '情景推演中' }).waitFor()
  await page.locator('aside.gr-right-rail').getByRole('button', { name: '探索关联 ▾', exact: true }).click()
  await page.locator('#gr-verify-hint', { hasText: '情景推演中不可展开关联' }).waitFor()
  assert.equal(await page.locator('.gr-around').isVisible(), false, '情景推演中探索关联菜单不得打开')
  await page.locator('.gr-sandbox-banner', { hasText: '情景推演中' }).waitFor()

  await page.locator('.gr-svg .gr-node-card[data-node-id="FIN-A"]').click({ button: 'right' })
  await page.locator('#gr-verify-hint', { hasText: '情景推演中不可展开关联' }).waitFor()
  assert.equal(await page.locator('.gr-around').isVisible(), false, '情景推演中右键节点不得打开探索关联菜单')
  assert.equal(await page.locator('.gr-canvas-area.is-sandbox').count(), 1, '右键拦截后推演虚线框必须保留')

  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: '明细清单', exact: true }).click()
  const sandboxRow = page.locator('.gr-table tbody tr', { hasText: 'FIN-A' }).first()
  await sandboxRow.getByRole('button', { name: '增量展开', exact: true }).click()
  await page.locator('#gr-verify-hint', { hasText: '情景推演中不可展开关联' }).waitFor()
  assert.equal(await page.locator('.gr-around').isVisible(), false, '情景推演中明细清单行不得打开探索关联菜单')
  assert.equal(await page.locator('.gr-canvas-area.is-sandbox').count(), 1, '明细行拦截后推演虚线框必须保留')
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: '关系画布', exact: true }).click()

  // Changing a draft invalidates every result from the previous run.
  await page.locator('#gr-sim-delta').fill('-50')
  await threeStagePanel.waitFor({ state: 'hidden' })
  assert.equal(await page.locator('.gr-svg .gr-node-status-text', { hasText: '冲击源' }).count(), 0)
  assert.equal(await page.locator('.gr-action-prop-card').count(), 0)
  await page.locator('#gr-sim-delta').fill('-25')
  await page.locator('aside.gr-left-rail').getByRole('button', { name: /运行情景推演/ }).click()
  await threeStagePanel.waitFor()
  await page.locator('.gr-svg .gr-node-status-text', { hasText: '冲击源 -25%' }).waitFor()

  // Execute Ontology Action confirm_collateral_ltv_margin in-memory -> LTV drops 100.00% -> 70.00% (规则通过)!
  const ltvActionCard = page.locator('.gr-action-prop-card', { hasText: '核定押品增信与保证金补足' })
  await ltvActionCard.getByRole('button', { name: '⚡ 模拟执行行动验证修复', exact: true }).click()
  await ltvActionCard.getByText('✓ 模拟已消除阻断').waitFor()
  const remediatedText = await finImpactRow.textContent()
  assert.ok(remediatedText.includes('3,150.00 万元') && remediatedText.includes('70.00%') && remediatedText.includes('规则通过'), `Expected simulated action to remediate FIN-A LTV to 70.00% 规则通过: ${remediatedText}`)
  // S4: Three-state comparison panel after action simultaneously preserves ① 75.00%, ② 100.00%, and ③ 70.00% (✓ 恢复合规)
  assert.ok((await threeStagePanel.locator('[data-stage="baseline"]').innerText()).includes('LTV 75.00%'), 'Stage 1 baseline must remain LTV 75.00% after action')
  assert.ok((await threeStagePanel.locator('[data-stage="shocked"]').innerText()).includes('LTV 100.00%'), 'Stage 2 shocked must preserve intermediate LTV 100.00% after action')
  const remStageText = await threeStagePanel.locator('[data-stage="remediated"]').innerText()
  assert.ok(remStageText.includes('LTV 70.00%') && remStageText.includes('恢复合规') && remStageText.includes('-30.00%'), `Stage 3 remediated must show LTV 70.00% (-30.00% 恢复合规): ${remStageText}`)
  assert.ok((await ltvActionCard.getByRole('link', { name: '打开场景视图 →' }).getAttribute('href'))?.includes('credit-facility-review'), 'Expected deep link to published credit-facility-review scene view')
  // S3.2: Scenario proposed action handoff strips shock assumptions and auto-runs read-only live-ledger preflight
  {
    const actionHandoffHref = await ltvActionCard.getByTestId('handoff-formal-preflight').getAttribute('href')
    assert.ok(actionHandoffHref?.includes('credit-facility-review') && actionHandoffHref.includes('handoffAction=confirm_collateral_ltv_margin'), `Expected handoff link to carry confirm_collateral_ltv_margin, got ${actionHandoffHref}`)
    assert.ok(!actionHandoffHref.includes('deltaPctBps') && !actionHandoffHref.includes('appraised_value_fen'), `Handoff link must strip shock parameters: ${actionHandoffHref}`)
    const handoffPage = await browser.newPage({ viewport: { width: 1440, height: 900 }, locale: 'zh-CN' })
    handoffPage.setDefaultTimeout(12000)
    handoffPage.on('pageerror', err => pageErrors.push(err.message))
    try {
      await handoffPage.goto(new URL(actionHandoffHref, uiOrigin).toString())
      await handoffPage.getByTestId('handoff-live-preflight-notice').waitFor()
      const actionCard = handoffPage.locator('.svp-action-card', { hasText: 'confirm_collateral_ltv_margin' })
      await actionCard.getByText('预检通过').waitFor()
      assert.match(await actionCard.innerText(), /3,150,000,000/)
      assert.equal(await actionCard.getByRole('button', { name: '2. 提交变更提案', exact: true }).isEnabled(), true, 'Read-only live preflight should enable manual apply without auto-submitting')
      assert.equal(await actionCard.getByText('提案编号').count(), 0, 'Handoff must never auto-submit an action proposal')
    } finally {
      await handoffPage.close()
    }
  }
  await page.screenshot({ path: join(screenshotDir, 'graph-v3-1366-simulate-action.png'), animations: 'disabled' })

  // Revert simulated action -> restores 100.00% breach state cleanly
  await ltvActionCard.getByRole('button', { name: '↺ 还原行动前冲击态', exact: true }).click()
  await ltvActionCard.getByRole('button', { name: '⚡ 模拟执行行动验证修复', exact: true }).waitFor()
  assert.ok((await finImpactRow.textContent()).includes('100.00%'), 'Expected reverting simulated action to restore 100.00% LTV breach')

  // CE-7: Read-only sandbox shock & action simulation must NEVER pollute canvas dirty state or undoStack
  await page.getByText('v1 · 已保存').waitFor()
  assert.ok(await page.getByRole('button', { name: '撤销', exact: true }).isDisabled(), 'Sandbox simulation must never push temporary shocks onto undoStack')
  assert.ok(await page.getByRole('button', { name: '重做', exact: true }).isDisabled(), 'Sandbox simulation must never push temporary shocks onto redoStack')

  // Verify database was NOT mutated by read-only simulation or simulated action
  const afterSimRes = await fetch(`${uiOrigin}/api/cognitive/graph-reasoning/overview`)
  const afterSimOv = await afterSimRes.json()
  const assetAfter = afterSimOv.initialGraph.nodes.find(n => n.id === 'ASSET-A')
  const finAfter = afterSimOv.initialGraph.nodes.find(n => n.id === 'FIN-A')
  assert.equal(assetAfter?.properties?.appraised_value_fen, 6000000000, 'Read-only simulation must never mutate stored ASSET-A appraised_value_fen')
  assert.equal(finAfter?.properties?.exposure_amount_fen, 4500000000, 'Simulated action must never mutate stored FIN-A exposure_amount_fen')

  // CE-2: Exiting Sandbox clears 100% of temporary sandbox borders, banners, delta capsules, scenario strip, and inspector impact box
  await page.getByRole('button', { name: '× 退出情景推演', exact: true }).click()
  assert.equal(await page.locator('.gr-canvas-area.is-sandbox').count(), 0, 'Exiting sandbox must remove amber dashed border')
  assert.equal(await page.locator('.gr-sandbox-banner').count(), 0, 'Exiting sandbox must remove sandbox watermark banner')
  assert.equal(await page.locator('.gr-scenarios-strip').count(), 0, 'Exiting sandbox must hide scenarios strip')
  assert.equal(await page.locator('.gr-svg .gr-node-delta-pill').count(), 0, 'Exiting sandbox must clear all node delta capsules')
  assert.equal(await page.locator('section[aria-label="本情景推演影响"]').count(), 0, 'Exiting sandbox must remove sandbox impact box from right inspector')
  assert.equal(await page.getByRole('tab', { name: '情景参数', exact: true }).count(), 0, '退出情景推演后「情景参数」页签必须消失')
  assert.equal(
    await page.getByRole('tab', { name: /底稿/ }).getAttribute('aria-selected'),
    'true',
    '退出情景推演后左栏必须恢复到进入前的「底稿」页签'
  )
  assert.equal(
    await page.locator('#gr-verify-hint', { hasText: '情景推演中不可' }).count(),
    0,
    '退出情景推演后不得残留「情景推演中不可…」提示'
  )

  // 8. Slide-over SceneViewPanel Evidence Drawer + inert background + Escape Key Close + Focus Return
  const drawerTrigger = page.getByRole('button', { name: '预览场景', exact: true })
  await drawerTrigger.click()
  const dialog = page.getByRole('dialog')
  await dialog.waitFor()
  await dialog.getByText('FIN-A').first().waitFor()
  const bgInert = await page.locator('section.gr-page').evaluate(el => el.hasAttribute('inert') || el.inert === true)
  assert.ok(bgInert, 'Expected section.gr-page to be inert while modal drawer is open')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-drawer.png'), animations: 'disabled' })
  await page.keyboard.press('Escape')
  await dialog.waitFor({ state: 'hidden' })
  const restoredFocusText = await page.evaluate(() => document.activeElement?.textContent?.trim() || '')
  assert.equal(restoredFocusText, '预览场景', 'Expected focus to return to 预览场景 button after Escape')

  // Archive user-created subgraph branch with confirmation dialog
  await page.getByRole('tab', { name: /底稿/ }).click()
  await page.locator('.gr-lib-card', { hasText: '青川专案核查分支底稿' }).click()

  // S4: Unified one-click persistence of ALL scenarios (including overlaid ActionSimulation) on user-owned draft!
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()
  await page.locator('.gr-canvas-area.is-sandbox').waitFor()
  const branchScen1 = page.locator('.gr-scenarios-strip').getByRole('button', { name: /情景 1：一号厂房估值折价 -25%/ })
  await branchScen1.click()
  await page.locator('.gr-action-prop-card', { hasText: '核定押品增信与保证金补足' }).getByRole('button', { name: '⚡ 模拟执行行动验证修复', exact: true }).click()
  await page.locator('section[aria-label="情景三态对比"] [data-stage="remediated"]', { hasText: 'LTV 70.00%' }).waitFor()
  await page.locator('.gr-scenarios-strip').getByRole('button', { name: '更新当前情景', exact: true }).click()
  await page.locator('.gr-scenarios-strip').getByRole('button', { name: '一次保存全部情景', exact: true }).click()
  await page.getByText(/已保存子图「青川专案核查分支底稿」新版本/).waitFor()
  await page.getByRole('button', { name: '× 退出情景推演', exact: true }).click()

  // Re-enter sandbox from persisted draft and verify Scenario 1 carries 含行动 tag and replays full 3-state 75% -> 100% -> 70%
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()
  const persistedRemediatedPill = page.locator('.gr-scenarios-strip').getByRole('button', { name: /情景 1：.*含行动/ })
  await persistedRemediatedPill.waitFor()
  await persistedRemediatedPill.click()
  await page.locator('section[aria-label="情景三态对比"] [data-stage="remediated"]', { hasText: 'LTV 70.00%' }).waitFor()
  await page.screenshot({ path: join(screenshotDir, 'graph-s4-1366-three-stage-light.png'), animations: 'disabled' })

  // Dark Mode visual & computed-style verification (html[data-theme="dark"])
  await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'dark'))
  await delay(120)
  const darkPageBg = await page.locator('section.gr-page').evaluate(el => getComputedStyle(el).backgroundColor)
  assert.notEqual(darkPageBg, 'rgb(245, 247, 250)', `Expected dark-mode background on .gr-page, got ${darkPageBg}`)
  await page.screenshot({ path: join(screenshotDir, 'graph-s4-1366-three-stage-dark.png'), animations: 'disabled' })
  await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'))
  await delay(80)

  await page.getByRole('button', { name: '× 退出情景推演', exact: true }).click()

  await page.getByRole('tab', { name: /底稿/ }).click()
  await page.getByRole('button', { name: '归档此子图', exact: true }).click()
  await page.getByText(/已归档子图「青川专案核查分支底稿」/).waitFor()
  assert.ok(observedDialogs.some(m => m.includes('确定归档子图')), `Expected archive confirmation dialog, got ${JSON.stringify(observedDialogs)}`)

  // 9. CE-1 4-Viewport Responsive Bounding-Box & Toolbar Non-Collision Checks (1366+Copilot, 800, 390)
  await page.getByRole('button', { name: '全局助手', exact: true }).click()
  await page.locator('#global-copilot').waitFor()
  await checkNoOverflow('1366-copilot-docked')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-copilot.png'), animations: 'disabled' })
  await page.getByRole('button', { name: '收起全局助手', exact: true }).click()

  // CE-1: Canvas toolbar must stay single-line with vertically aligned buttons at desktop widths
  const assertToolbarSingleRow = async label => {
    const report = await page.evaluate(() => {
      const toolbar = document.querySelector('.gr-canvas-toolbar')
      if (!toolbar) return { ok: false, reason: 'toolbar missing' }
      const tbRect = toolbar.getBoundingClientRect()
      const tops = []
      for (const btn of Array.from(toolbar.querySelectorAll('button'))) {
        const r = btn.getBoundingClientRect()
        if (r.width > 0 && r.height > 0 && btn.offsetParent !== null) tops.push(r.top)
      }
      const spread = tops.length ? Math.max(...tops) - Math.min(...tops) : 999
      return {
        ok: true,
        buttons: tops.length,
        spread: Math.round(spread * 10) / 10,
        height: Math.round(tbRect.height * 10) / 10,
        scrollWidth: toolbar.scrollWidth,
        clientWidth: toolbar.clientWidth
      }
    })
    assert.ok(
      report.ok && report.buttons >= 4,
      `Toolbar probe found too few visible buttons at ${label}: ${JSON.stringify(report)}`
    )
    assert.ok(report.spread <= 2, `Toolbar button top edges must align within 2px at ${label}: ${JSON.stringify(report)}`)
    assert.ok(report.height <= 40, `Toolbar height must not exceed 40px at ${label}: ${JSON.stringify(report)}`)
    assert.ok(
      report.scrollWidth <= report.clientWidth + 1,
      `Toolbar must not scroll horizontally at ${label}: ${JSON.stringify(report)}`
    )
  }

  const assertToolbarIconButtons = async label => {
    const report = await page.evaluate(() => {
      const toolbar = document.querySelector('.gr-canvas-toolbar')
      if (!toolbar) return { ok: false, reason: 'toolbar missing' }
      const toolbarHeight = toolbar.getBoundingClientRect().height
      const buttons = Array.from(
        toolbar.querySelectorAll('.gr-undo-group button, .gr-view-toggle button, .gr-add-btn')
      )
      const tops = []
      const sizes = buttons.map(btn => {
        const r = btn.getBoundingClientRect()
        if (r.width > 0 && r.height > 0) tops.push(r.top)
        return {
          label: btn.getAttribute('aria-label') || btn.textContent.trim(),
          width: Math.round(r.width * 10) / 10,
          height: Math.round(r.height * 10) / 10
        }
      })
      const spread = tops.length ? Math.max(...tops) - Math.min(...tops) : 999
      return {
        ok: true,
        toolbarHeight: Math.round(toolbarHeight * 10) / 10,
        spread: Math.round(spread * 10) / 10,
        sizes
      }
    })
    assert.ok(
      report.ok && report.sizes.length >= 4,
      `Toolbar icon probe found too few icon buttons at ${label}: ${JSON.stringify(report)}`
    )
    assert.ok(report.toolbarHeight <= 40, `Toolbar height must not exceed 40px at ${label}: ${JSON.stringify(report)}`)
    assert.ok(report.spread <= 2, `Toolbar icon buttons must align within 2px at ${label}: ${JSON.stringify(report)}`)
    for (const icon of report.sizes) {
      assert.ok(
        icon.height >= 24,
        `Toolbar icon button "${icon.label}" must be at least 24px tall at ${label}: ${JSON.stringify(icon)}`
      )
      assert.ok(
        icon.width >= 24,
        `Toolbar icon button "${icon.label}" must be at least 24px wide at ${label}: ${JSON.stringify(icon)}`
      )
      assert.ok(
        icon.height <= report.toolbarHeight,
        `Toolbar icon button "${icon.label}" must not exceed toolbar height at ${label}: ${JSON.stringify({
          icon,
          toolbarHeight: report.toolbarHeight
        })}`
      )
    }
  }

  await page.goto(`${uiOrigin}/#/cognitive/graph`)
  await page.locator('.gr-svg .gr-node-card').first().waitFor()
  await page.getByLabel('切换当前子图实例').selectOption('GRAPH_QINGCHUAN_RING_DD')
  await page.getByText('v1 · 已保存').waitFor()
  await page.locator('.gr-svg .gr-node-card').first().waitFor()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').click()
  assert.ok(
    (await page.locator('aside.gr-left-rail:not(.is-collapsed)').count()) >= 1,
    'Left rail must be expanded for toolbar layout check'
  )
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: '探索关联', exact: true }).waitFor()
  const scenarioCountBadge = page.locator('.gr-canvas-toolbar .gr-tool-pill.scenario .gr-scenario-count')
  await scenarioCountBadge.waitFor()
  assert.ok(
    Number((await scenarioCountBadge.innerText()).trim()) >= 1,
    'Toolbar 情景推演 button must show a saved-scenario count badge for the single-row layout check'
  )
  const toolbarScenarioBtn = page.locator('.gr-canvas-toolbar .gr-tool-pill.scenario')
  const desktopViewports = [
    { width: 1366, height: 768 },
    { width: 1440, height: 900 }
  ]
  for (const vp of desktopViewports) {
    await page.setViewportSize(vp)
    await delay(150)
    assert.ok(
      await page.locator('.gr-canvas-toolbar').getByRole('button', { name: '探索关联', exact: true }).isVisible(),
      `Toolbar layout check must run with a node selected at ${vp.width}x${vp.height}`
    )
    await assertToolbarSingleRow(`${vp.width}x${vp.height}-selected`)
  }

  await toolbarScenarioBtn.click()
  await page.locator('.gr-canvas-area.is-sandbox').waitFor()
  for (const vp of desktopViewports) {
    await page.setViewportSize(vp)
    await delay(150)
    await assertToolbarSingleRow(`${vp.width}x${vp.height}-sandbox`)
  }
  for (const vp of desktopViewports) {
    await page.setViewportSize(vp)
    await delay(150)
    assert.ok(
      await scenarioCountBadge.isVisible(),
      `Saved scenario count badge must stay visible at ${vp.width}x${vp.height}`
    )
    await assertToolbarSingleRow(`${vp.width}x${vp.height}-sandbox-saved-scenarios`)
  }
  await toolbarScenarioBtn.click()
  await page.locator('.gr-canvas-area.is-sandbox').waitFor({ state: 'hidden' })

  await page.setViewportSize({ width: 800, height: 1100 })
  await delay(150)
  await checkNoOverflow('800-tablet')
  assert.equal(await page.locator('.gr-verify-fold-group').isVisible(), false, '800 宽下工具条无需折叠查证按钮')
  assert.equal(await page.locator('.gr-verify-group').isVisible(), true, '800 宽下工具条必须完整显示三个查证按钮')
  await assertToolbarIconButtons('800-tablet')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-800.png'), animations: 'disabled' })

  await page.setViewportSize({ width: 390, height: 844 })
  await delay(150)
  await checkNoOverflow('390-mobile')
  const verifyFoldBtn = page.locator('.gr-verify-fold-group').getByRole('button', { name: /查证/ })
  assert.equal(await verifyFoldBtn.isVisible(), true, '390 宽下必须出现「查证 ▾」折叠按钮')
  assert.equal(await page.locator('.gr-verify-group').isVisible(), false, '390 宽下三个查证按钮必须折叠进「查证 ▾」')
  await verifyFoldBtn.click()
  const verifyFoldMenu = page.locator('.gr-verify-menu')
  await verifyFoldMenu.waitFor()
  assert.equal(await verifyFoldBtn.getAttribute('aria-expanded'), 'true', '390 宽下打开「查证 ▾」菜单后 aria-expanded 必须为 true')
  for (const verifyName of ['查找路径', '股权穿透', '互保闭环']) {
    assert.equal(
      await verifyFoldMenu.getByRole('button', { name: verifyName, exact: true }).count(),
      1,
      `390 宽下「查证 ▾」菜单必须包含「${verifyName}」`
    )
  }
  await verifyFoldBtn.click()
  await verifyFoldMenu.waitFor({ state: 'hidden' })
  assert.equal(await verifyFoldBtn.getAttribute('aria-expanded'), 'false', '390 宽下再次点击「查证 ▾」必须关闭菜单且 aria-expanded 变为 false')
  await verifyFoldBtn.click()
  await verifyFoldMenu.waitFor()
  assert.equal(await verifyFoldBtn.getAttribute('aria-expanded'), 'true', '390 宽下重新打开「查证 ▾」菜单后 aria-expanded 必须恢复为 true')
  await page.keyboard.press('Escape')
  await verifyFoldMenu.waitFor({ state: 'hidden' })
  assert.equal(await verifyFoldBtn.getAttribute('aria-expanded'), 'false', '390 宽下 Esc 关闭「查证 ▾」菜单后 aria-expanded 必须为 false')
  await assertToolbarIconButtons('390-mobile')
  const scenarioHit = await page.evaluate(() => {
    const btn = document.querySelector('.gr-canvas-toolbar .gr-tool-pill.scenario')
    if (!btn) return { inView: false, hit: false }
    const r = btn.getBoundingClientRect()
    const el = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
    return {
      inView: r.left >= 0 && r.right <= window.innerWidth && r.top >= 0 && r.bottom <= window.innerHeight,
      hit: !!el && (el === btn || btn.contains(el))
    }
  })
  assert.ok(scenarioHit.inView && scenarioHit.hit, `390 宽下「情景推演」按钮必须在视口内可见且可点：${JSON.stringify(scenarioHit)}`)
  await page.locator('.gr-canvas-toolbar').evaluate(el => {
    el.scrollLeft = 0
  })
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-390.png'), animations: 'disabled' })

  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await picker.getByRole('button', { name: '对象集', exact: true }).click()
  await picker.getByRole('radio', { name: /互保闭环风险主体集/ }).check()
  const box = await picker.boundingBox()
  assert.ok(box && box.x >= 0 && box.x + box.width <= 390 && Math.abs(box.x + box.width / 2 - 195) < 2)
  await picker.getByRole('button', { name: '加入对象集成员', exact: true }).click()
  await page.getByText(/已加入「互保闭环风险主体集」的 3 个成员/).waitFor()
  assert.equal(await page.locator('.gr-svg .gr-node-card.selected').count(), 3, '对象集默认导入后成员必须处于选中状态')

  // 10. S2c-1 Canvas multi-select: Shift 加选/减选、浮动操作条、双对象直查路径、三对象拦截、批量移出撤销、工具条单行
  await page.setViewportSize({ width: 1366, height: 860 })
  await page.goto(`${uiOrigin}/#/cognitive/graph`)
  await page.reload()
  await page.getByRole('heading', { name: '关系探索', exact: true }).waitFor()
  await page.getByLabel('切换当前子图实例').selectOption('GRAPH_QINGCHUAN_RING_DD')
  await page.getByText('v1 · 已保存').waitFor()
  await page.locator('.gr-svg .gr-node-card[data-node-id="ORG-A"]').waitFor()
  const grNode = id => page.locator(`.gr-svg .gr-node-card[data-node-id="${id}"]`)
  const grBlankBox = await page.locator('.gr-svg-scroll').boundingBox()
  assert.ok(grBlankBox, 'Expected SVG canvas for multi-select tests')
  await page.mouse.click(grBlankBox.x + 14, grBlankBox.y + 14)
  assert.equal(await page.locator('aside.gr-right-rail').count(), 0, '多选用例必须从无选中开始')

  // 10.1 单击 PER-A + Shift 单击 FIN-A → 两节点选中、主选中为 FIN-A、浮动操作条出现；普通单击 ORG-A → 单选且操作条消失
  const nodeIsPrimary = id => grNode(id).evaluate(el => el.classList.contains('primary'))
  const nodeIsSelected = id => grNode(id).evaluate(el => el.classList.contains('selected'))
  await grNode('PER-A').click()
  await grNode('FIN-A').click({ modifiers: ['Shift'] })
  assert.equal(await page.locator('.gr-svg .gr-node-card.selected').count(), 2, 'Shift 加选后 PER-A 与 FIN-A 都必须带选中样式')
  assert.ok(await nodeIsSelected('PER-A'), 'PER-A 必须处于选中状态')
  assert.ok(await nodeIsSelected('FIN-A'), 'FIN-A 必须处于选中状态')
  assert.ok(await nodeIsPrimary('FIN-A'), '后加入的 FIN-A 必须是主选中对象')
  assert.equal(await nodeIsPrimary('PER-A'), false, '先选中的 PER-A 不得是主选中对象')
  await page.locator('.gr-bulk-bar', { hasText: '已选 2 个对象' }).waitFor()
  await grNode('ORG-A').click()
  assert.equal(await page.locator('.gr-svg .gr-node-card.selected').count(), 1, '普通单击必须回到单选')
  assert.ok(await nodeIsPrimary('ORG-A'), '普通单击的 ORG-A 必须是主选中对象')
  await page.locator('.gr-bulk-bar').waitFor({ state: 'hidden' })

  // 10.2 选中 PER-A + FIN-A 后点击查找路径 → 直接出结果，不进入选点状态
  await grNode('PER-A').click()
  await grNode('FIN-A').click({ modifiers: ['Shift'] })
  const queryCountBeforeMultiPath = queryRequestCount
  await verifyPathsBtn.click()
  await page.locator('.gr-result-card', { hasText: '路径 #1 ·' }).waitFor()
  assert.equal(await page.locator('.gr-svg-scroll.is-picking').count(), 0, '双对象查找路径不得进入选点状态')
  assert.equal(await page.locator('.gr-pb-picking.is-idle').count(), 1, '双对象查找路径必须处于空闲（非选点）状态')
  assert.equal(await page.locator('.gr-pb-picking', { hasText: '作为起点' }).count(), 0, '双对象查找路径不得显示起点选点提示')
  assert.equal(await page.locator('.gr-param-bar').count(), 1, '双对象查找路径必须显示参数条')
  assert.ok(queryRequestCount > queryCountBeforeMultiPath, '双对象查找路径必须直接发起查询')

  // 10.3 选中 3 个对象时查找路径不可用，强制点击只提示、不发查询
  await grNode('PER-A').click()
  await grNode('FIN-A').click({ modifiers: ['Shift'] })
  await grNode('ORG-A').click({ modifiers: ['Shift'] })
  assert.equal(await page.locator('.gr-svg .gr-node-card.selected').count(), 3, 'Shift 连选必须累计 3 个选中对象')
  assert.equal(await verifyPathsBtn.getAttribute('aria-disabled'), 'true', '选中 3 个对象时查找路径必须标记为不可用')
  const queryCountBeforeBlockedPath = queryRequestCount
  await verifyPathsBtn.click({ force: true })
  await page.locator('#gr-verify-hint', { hasText: '查找路径只需 2 个对象，当前选中 3 个' }).waitFor()
  await delay(200)
  assert.equal(queryRequestCount, queryCountBeforeBlockedPath, '三对象查找路径不得发出查询请求')

  // 10.4 选中 2 个对象后批量移出子图 → 两节点消失，撤销一次两个都恢复
  if (await page.locator('.gr-param-bar').count()) {
    await page.locator('.gr-param-bar').getByRole('button', { name: '返回画布', exact: true }).click()
  }
  await grNode('PER-A').click()
  await grNode('FIN-A').click({ modifiers: ['Shift'] })
  await page.locator('.gr-bulk-bar').getByRole('button', { name: '移出子图', exact: true }).click()
  assert.equal(await grNode('PER-A').count(), 0, '批量移出后 PER-A 必须从画布消失')
  assert.equal(await grNode('FIN-A').count(), 0, '批量移出后 FIN-A 必须从画布消失')
  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await grNode('PER-A').waitFor()
  await grNode('FIN-A').waitFor()

  // 10.5 浮动操作条显示时，1366×768 与 1440×900 下工具条仍保持单行且无横向滚动
  await grNode('PER-A').click()
  await grNode('FIN-A').click({ modifiers: ['Shift'] })
  await page.locator('.gr-bulk-bar', { hasText: '已选 2 个对象' }).waitFor()
  for (const vp of [
    { width: 1366, height: 768 },
    { width: 1440, height: 900 }
  ]) {
    await page.setViewportSize(vp)
    await delay(150)
    await assertToolbarSingleRow(`${vp.width}x${vp.height}-multi-select`)
  }
  await page.setViewportSize({ width: 1366, height: 860 })
  await delay(120)

  // 10.6 情景推演中浮动操作条不得显示「移出子图」，退出后多选仍保留时该按钮必须恢复
  await page.locator('.gr-canvas-toolbar').getByRole('button', { name: /^情景推演/ }).click()
  await page.locator('.gr-canvas-area.is-sandbox').waitFor()
  await page.locator('.gr-bulk-bar', { hasText: '已选 2 个对象' }).waitFor()
  assert.equal(
    await page.locator('.gr-bulk-bar').getByRole('button', { name: '移出子图', exact: true }).count(),
    0,
    '情景推演中浮动操作条不得显示「移出子图」'
  )
  assert.equal(
    await page.locator('.gr-bulk-bar').getByRole('button', { name: '取消选择', exact: true }).count(),
    1,
    '情景推演中浮动操作条必须保留「取消选择」'
  )
  await page.getByRole('button', { name: '× 退出情景推演', exact: true }).click()
  await page.locator('.gr-canvas-area.is-sandbox').waitFor({ state: 'hidden' })
  assert.equal(await page.locator('.gr-svg .gr-node-card.selected').count(), 2, '退出情景推演后多选必须保留')
  await page.locator('.gr-bulk-bar', { hasText: '已选 2 个对象' }).waitFor()
  assert.equal(
    await page.locator('.gr-bulk-bar').getByRole('button', { name: '移出子图', exact: true }).count(),
    1,
    '退出情景推演后仍多选时「移出子图」必须恢复显示'
  )

  // 10.7 暗色主题下多选浮动操作条截图，供人工核对文字与背景对比度
  await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'dark'))
  await delay(120)
  await page.locator('.gr-bulk-bar', { hasText: '已选 2 个对象' }).waitFor()
  await page.screenshot({ path: join(screenshotDir, 'graph-s2c1-1366-multi-select-dark.png'), animations: 'disabled' })
  const darkBulkBarBg = await page.locator('.gr-bulk-bar').evaluate(el => getComputedStyle(el).backgroundColor)
  assert.notEqual(darkBulkBarBg, 'rgb(255, 255, 255)', `暗色主题下浮动操作条背景不得保持白色，实际为 ${darkBulkBarBg}`)
  await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'))
  await delay(80)

  await page.setViewportSize({ width: 1366, height: 860 })
  await page.goto(`${uiOrigin}/#/cognitive/graph`)
  await page.reload()
  await page.getByRole('heading', { name: '关系探索', exact: true }).waitFor()
  await page.getByLabel('切换当前子图实例').selectOption('GRAPH_QINGCHUAN_RING_DD')
  await page.getByText('v1 · 已保存').waitFor()
  await grNode('ORG-A').waitFor()
  const exploreToolbarBtn = page.locator('.gr-canvas-toolbar').getByRole('button', { name: '探索关联', exact: true })
  const isQueryPost = req => req.method() === 'POST' && req.url().includes('/graph-reasoning/query')
  const waitNodeGrowthBeyond = async previous => {
    await page.waitForFunction(
      count => document.querySelectorAll('.gr-svg .gr-node-card').length > count,
      previous
    )
  }
  const clearCanvasSelection = async () => {
    const box = await page.locator('.gr-svg-scroll').boundingBox()
    assert.ok(box, 'Expected SVG canvas before S2c-2 selection reset')
    await page.mouse.click(box.x + 14, box.y + 14)
  }

  await clearCanvasSelection()
  await grNode('ORG-A').click()
  await exploreToolbarBtn.click()
  await page.locator('.gr-around').waitFor()
  assert.equal(
    await page.locator('.gr-around strong', { hasText: '已选' }).count(),
    0,
    '单选探索关联菜单不得出现「已选 N 个对象」标题'
  )
  assert.equal(
    await page.locator('.gr-around').getByRole('button', { name: '展开全部直接关联', exact: true }).count(),
    1,
    '单选探索关联菜单必须保留「展开全部直接关联」'
  )
  await page.keyboard.press('Escape')
  await page.locator('.gr-around').waitFor({ state: 'hidden' })

  await grNode('ORG-B').click({ modifiers: ['Shift'] })
  assert.equal(await page.locator('.gr-svg .gr-node-card.selected').count(), 2, 'S2c-2 多选用例必须选中两个对象')
  const probeReqPromise = page.waitForRequest(isQueryPost)
  const probeRespPromise = page.waitForResponse(r => r.request().method() === 'POST' && r.url().includes('/graph-reasoning/query'))
  await exploreToolbarBtn.click()
  const probeBody = (await probeReqPromise).postDataJSON()
  await probeRespPromise
  assert.deepEqual(
    [...(probeBody?.seedIds ?? [])].sort(),
    ['ORG-A', 'ORG-B'],
    '多选菜单关系分组统计必须一次查询覆盖全部选中对象'
  )
  assert.equal(probeBody?.maxHops, 1, '多选菜单关系分组统计必须使用 1 跳')
  await page.locator('.gr-around strong', { hasText: '已选 2 个对象' }).waitFor()
  const expandAllBtn = page.locator('.gr-around').getByRole('button', { name: '展开全部直接关联（2 个起点 · 1 跳）', exact: true })
  await expandAllBtn.waitFor()
  const beforeExpandCount = await page.locator('.gr-svg .gr-node-card').count()
  const bodiesBeforeExpand = queryRequestBodies.length
  const expandReqPromise = page.waitForRequest(isQueryPost)
  await expandAllBtn.click()
  const expandBody = (await expandReqPromise).postDataJSON()
  await waitNodeGrowthBeyond(beforeExpandCount)
  assert.deepEqual(
    [...(expandBody?.seedIds ?? [])].sort(),
    ['ORG-A', 'ORG-B'],
    '多选展开全部直接关联必须把全部选中对象作为起点'
  )
  assert.equal(queryRequestBodies.length - bodiesBeforeExpand, 1, '多选展开全部直接关联只能发一次查询请求')
  assert.equal(await page.locator('.gr-svg .gr-node-card.selected').count(), 2, '展开后原来选中的两个对象必须保持选中')
  assert.ok(await nodeIsSelected('ORG-A'), '展开后 ORG-A 必须仍处于选中状态')
  assert.ok(await nodeIsSelected('ORG-B'), '展开后 ORG-B 必须仍处于选中状态')

  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await page.waitForFunction(
    count => document.querySelectorAll('.gr-svg .gr-node-card').length === count,
    beforeExpandCount
  )
  const hydratedRes = await fetch(`${uiOrigin}/api/cognitive/graph-reasoning/graphs?id=GRAPH_QINGCHUAN_RING_DD`)
  assert.equal(hydratedRes.status, 200, 'S2c-2 用例必须能读取当前子图实例')
  const hydratedJson = await hydratedRes.json()
  const oracleRes = await fetch(`${uiOrigin}/api/cognitive/graph-reasoning/query`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ mode: 'expand', seedIds: ['ORG-A', 'ORG-B'], maxHops: 1, direction: 'both' })
  })
  assert.equal(oracleRes.status, 200, 'S2c-2 用例必须能独立查询多起点邻域')
  const oracleGraph = await oracleRes.json()
  const oracleSeedSet = new Set(['ORG-A', 'ORG-B'])
  const hydratedNodeIds = new Set((hydratedJson.hydrated?.nodes ?? []).map(n => n.id))
  const hydratedEdgeIds = new Set((hydratedJson.hydrated?.edges ?? []).map(e => e.id))
  const oracleGroups = new Map()
  for (const edge of oracleGraph.graph?.edges ?? []) {
    if (!oracleSeedSet.has(edge.from) && !oracleSeedSet.has(edge.to)) continue
    if (hydratedEdgeIds.has(edge.id)) continue
    const peer = oracleSeedSet.has(edge.from) ? edge.to : edge.from
    const group = oracleGroups.get(edge.relationType) ?? {
      label: edge.label || edge.relationType,
      peers: new Set()
    }
    group.peers.add(peer)
    oracleGroups.set(edge.relationType, group)
  }
  const focusGroup = Array.from(oracleGroups.values())
    .map(group => ({ ...group, newPeers: Array.from(group.peers).filter(id => !hydratedNodeIds.has(id)) }))
    .find(group => group.peers.size > 0 && group.newPeers.length > 0)
  assert.ok(focusGroup, '多起点邻域必须存在包含新对象的关系分组用于校验')
  await exploreToolbarBtn.click()
  await page.locator('.gr-around strong', { hasText: '已选 2 个对象' }).waitFor()
  const focusGroupBtn = page.locator('.gr-around button').filter({ hasText: focusGroup.label }).first()
  await focusGroupBtn.waitFor()
  assert.ok(
    (await focusGroupBtn.innerText()).includes(`${focusGroup.peers.size} 条`),
    `关系分组「${focusGroup.label}」数量必须等于两个起点在该关系上去重后的关联数 ${focusGroup.peers.size}`
  )
  const beforeGroupMerge = await page.locator('.gr-svg .gr-node-card').count()
  await focusGroupBtn.click()
  await waitNodeGrowthBeyond(beforeGroupMerge)
  for (const id of focusGroup.newPeers) {
    assert.ok(await grNode(id).count(), `点击关系分组后新关联对象 ${id} 必须并入画布`)
  }

  await page.getByRole('button', { name: '撤销', exact: true }).click()
  await page.waitForFunction(
    count => document.querySelectorAll('.gr-svg .gr-node-card').length === count,
    beforeGroupMerge
  )
  await exploreToolbarBtn.click()
  await page.locator('.gr-around strong', { hasText: '已选 2 个对象' }).waitFor()
  await page.locator('.gr-around').getByRole('button', { name: '按关系与跳数展开…', exact: true }).click()
  const multiSeedBar = page.locator('.gr-param-bar')
  await multiSeedBar.getByRole('group', { name: '展开跳数上限' }).waitFor()
  assert.equal(await multiSeedBar.locator('.gr-pb-seed-chip').count(), 2, '多选参数条起点必须显示两个标签')
  await multiSeedBar.getByRole('button', { name: '移除起点 ORG-A', exact: true }).click()
  assert.equal(await multiSeedBar.locator('.gr-pb-seed-chip').count(), 1, '移除一个起点标签后必须只剩一个')
  const bodiesBeforeParamExpand = queryRequestBodies.length
  const paramExpandReqPromise = page.waitForRequest(isQueryPost)
  await multiSeedBar.getByRole('button', { name: '▷ 展开', exact: true }).click()
  const paramExpandBody = (await paramExpandReqPromise).postDataJSON()
  assert.deepEqual(paramExpandBody?.seedIds, ['ORG-B'], '移除 ORG-A 标签后参数条展开只能以剩余起点查询')
  assert.equal(queryRequestBodies.length - bodiesBeforeParamExpand, 1, '参数条多起点展开只能发一次查询请求')

  // 11. S2c-3 Object set import loads members only by default, records selection, restores 1-hop on demand, and blocks expand without seeds
  await page.setViewportSize({ width: 1366, height: 860 })
  await page.goto(`${uiOrigin}/#/cognitive/graph`)
  await page.reload()
  await page.getByRole('heading', { name: '关系探索', exact: true }).waitFor()
  await page.getByLabel('切换当前子图实例').selectOption('GRAPH_QINGCHUAN_RING_DD')
  await page.getByText('v1 · 已保存').waitFor()
  await grNode('ORG-A').waitFor()
  const setMembers = ['ORG-A', 'ORG-B', 'ORG-C']
  const oneHopOnly = ['PER-A', 'FIN-A', 'ASSET-A', 'CON-A']
  {
    const openBlankCanvas = async () => {
      await page.getByRole('button', { name: /新建子图/ }).click()
      await page.waitForFunction(() => document.querySelectorAll('.gr-svg .gr-node-card').length === 0)
    }
    const importObjectSet = async expandAll => {
      await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
      await picker.getByRole('button', { name: '对象集', exact: true }).click()
      await picker.getByRole('radio', { name: /互保闭环风险主体集/ }).check()
      if (expandAll) {
        await picker.getByRole('checkbox', { name: /同时展开 1 跳全部关联/ }).check()
      }
      await picker
        .getByRole('button', { name: expandAll ? '加入对象集及关联' : '加入对象集成员', exact: true })
        .click()
    }

    await openBlankCanvas()
    await importObjectSet(false)
    await page.getByText(/已加入「互保闭环风险主体集」的 3 个成员/).waitFor()
    assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 3, '默认导入只载入对象集成员，不得带入一跳关联对象')
    for (const id of setMembers) {
      assert.equal(await grNode(id).count(), 1, `默认导入必须包含成员 ${id}`)
    }
    for (const id of oneHopOnly) {
      assert.equal(await grNode(id).count(), 0, `默认导入不得带入一跳关联对象 ${id}`)
    }
    assert.equal(await page.locator('.gr-svg .gr-node-card.selected').count(), 3, '默认导入后成员必须全部处于选中状态')
    for (const id of setMembers) {
      assert.ok(await nodeIsSelected(id), `默认导入后成员 ${id} 必须处于选中状态`)
    }
    await page.locator('.gr-bulk-bar', { hasText: '已选 3 个对象' }).waitFor()
    await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-set-members-only.png'), animations: 'disabled' })

    await openBlankCanvas()
    await importObjectSet(true)
    await page.getByText(/已加入「互保闭环风险主体集」及其直接关联/).waitFor()
    assert.ok((await page.locator('.gr-svg .gr-node-card').count()) > 3, '勾选同时展开后必须并入一跳关联对象')
    for (const id of [...setMembers, ...oneHopOnly]) {
      assert.equal(await grNode(id).count(), 1, `勾选同时展开后画布必须包含 ${id}`)
    }

    const grCanvasBox = await page.locator('.gr-svg-scroll').boundingBox()
    assert.ok(grCanvasBox, 'Expected SVG canvas for expand-without-seed test')
    await page.mouse.click(grCanvasBox.x + 14, grCanvasBox.y + 14)
    await grNode('ORG-A').click()
    await grNode('ORG-B').click({ modifiers: ['Shift'] })
    await exploreToolbarBtn.click()
    await page.locator('.gr-around').getByRole('button', { name: '按关系与跳数展开…', exact: true }).click()
    const noSeedBar = page.locator('.gr-param-bar')
    await noSeedBar.getByRole('group', { name: '展开跳数上限' }).waitFor()
    assert.equal(await noSeedBar.locator('.gr-pb-seed-chip').count(), 2, '多选参数条起点必须显示两个标签')
    await noSeedBar.getByRole('button', { name: '移除起点 ORG-A', exact: true }).click()
    await noSeedBar.getByRole('button', { name: '移除起点 ORG-B', exact: true }).click()
    const noSeedExpandBtn = noSeedBar.getByRole('button', { name: '▷ 展开', exact: true })
    assert.equal(await noSeedExpandBtn.isDisabled(), true, '移除全部起点后「▷ 展开」必须禁用')
    const bodiesBeforeNoSeedExpand = queryRequestBodies.length
    await noSeedExpandBtn.click({ force: true })
    await delay(200)
    assert.equal(queryRequestBodies.length, bodiesBeforeNoSeedExpand, '无起点时点击「▷ 展开」不得发出查询请求')
  }

  // 11b. Conditional (filter-based) object set default import must paginate at the backend page size and load only members
  {
    const condSetName = '按类型筛选对象集'
    const createCond = await page.evaluate(async name => {
      const res = await fetch('/api/cognitive/object-sets', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'save', asset: { name, definition: { entityType: 'Organization' } } })
      })
      return { ok: res.ok, status: res.status, body: await res.text() }
    }, condSetName)
    assert.ok(createCond.ok, `创建按条件筛选对象集失败: ${createCond.status} ${createCond.body}`)

    await page.goto(`${uiOrigin}/#/cognitive/graph`)
    await page.reload()
    await page.getByRole('heading', { name: '关系探索', exact: true }).waitFor()
    await page.getByLabel('切换当前子图实例').selectOption('GRAPH_QINGCHUAN_RING_DD')
    await page.getByText('v1 · 已保存').waitFor()
    await grNode('ORG-A').waitFor()
    await page.getByRole('button', { name: /新建子图/ }).click()
    await page.waitForFunction(() => document.querySelectorAll('.gr-svg .gr-node-card').length === 0)
    await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
    await picker.getByRole('button', { name: '对象集', exact: true }).click()
    await picker.getByRole('radio', { name: new RegExp(condSetName) }).check()
    const condExecReqPromise = page.waitForRequest(
      req =>
        req.method() === 'POST' &&
        req.url().includes('/api/cognitive/object-sets') &&
        (req.postData() || '').includes('"execute"')
    )
    await picker.getByRole('button', { name: '加入对象集成员', exact: true }).click()
    const condExecBody = (await condExecReqPromise).postDataJSON()
    assert.ok(
      condExecBody?.limit > 0 && condExecBody.limit <= 100,
      `按条件筛选对象集求值单页上限不得超过后端 100，实际 ${JSON.stringify(condExecBody)}`
    )
    assert.equal(condExecBody?.offset, 0, '对象集成员分页必须从 offset 0 开始累计')
    await page.getByText(new RegExp(`已加入「${condSetName}」的 3 个成员`)).waitFor()
    assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 3, '按条件筛选的对象集默认导入必须只载入 3 个成员')
    for (const id of setMembers) {
      assert.equal(await grNode(id).count(), 1, `按条件筛选导入必须包含成员 ${id}`)
      assert.ok(await nodeIsSelected(id), `按条件筛选导入后成员 ${id} 必须处于选中状态`)
    }
    for (const id of oneHopOnly) {
      assert.equal(await grNode(id).count(), 0, `按条件筛选导入不得带入一跳关联对象 ${id}`)
    }
    await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-conditional-set-members.png'), animations: 'disabled' })
  }

  // Real shared-draft lifecycle on the isolated test server. Preserve the current canvas.
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.getByRole('tab', { name: '模板', exact: true }).click()
  const manage = page.getByRole('button', { name: '管理模板', exact: true })
  const manager = page.getByRole('dialog', { name: '分析模板管理', exact: true })
  const templateRow = manager.getByRole('row').filter({ hasText: '持股循环测试' })
  const publishChanges = async () => {
    await manager.getByRole('button', { name: '预检并发布' }).click()
    const confirm = page.getByRole('button', { name: '确认发布为生效本体' })
    await confirm.waitFor()
    assert.ok(await confirm.isEnabled(), await page.locator('.publish-dialog').innerText())
    await confirm.click()
    await manager.waitFor({ state: 'hidden' })
  }
  await manage.click()
  await manager.getByRole('row').filter({ hasText: '互保闭环' }).waitFor()
  await page.screenshot({ path: join(screenshotDir, 'graph-template-manager.png'), animations: 'disabled' })
  await manager.getByRole('button', { name: /新建模板/ }).click()
  const editor = page.getByRole('dialog', { name: '新建分析模板' })
  await editor.getByLabel('模板名称').fill('持股循环测试')
  await editor.getByLabel('模板标识').fill('ownership_cycles')
  await editor.getByLabel('股权出资', { exact: true }).check()
  await editor.getByLabel('固定关系').check()
  await editor.getByLabel('对象右键菜单').check()
  await editor.getByLabel('对象详情').check()
  await editor.getByLabel('子图模板').check()
  await editor.getByRole('button', { name: '试运行' }).click()
  await editor.getByText(/试运行结果/).waitFor()
  await page.screenshot({ path: join(screenshotDir, 'graph-template-editor.png'), animations: 'disabled' })
  await editor.getByRole('button', { name: '保存草稿' }).click()
  await templateRow.getByText('待发布').waitFor()
  const fetchPresets = () => page.evaluate(async () => (await (await fetch('/api/cognitive/graph-reasoning/overview')).json()).reasoningPresets)
  assert.ok(!(await fetchPresets()).some(p => p.id === 'ownership_cycles'))
  await publishChanges()
  const more = page.getByRole('button', { name: /更多分析/ })
  await more.waitFor()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 3, '发布模板不应覆盖未保存的画布')
  await more.click()
  const runTemplate = page.locator('.gr-verify-menu').getByRole('button', { name: '持股循环测试' })
  const cycleReq = page.waitForRequest(req => req.url().endsWith('/graph-reasoning/query') && req.postDataJSON()?.preset === 'ownership_cycles')
  await runTemplate.click()
  assert.equal((await cycleReq).postDataJSON().mode, 'cycles')
  assert.ok(await page.locator('.gr-pb-relations input').first().isDisabled())
  await page.getByRole('button', { name: '返回画布', exact: true }).click()
  const menuAction = page.locator('.gr-around').getByRole('button', { name: '持股循环测试' })
  const firstObject = page.locator('.gr-svg .gr-node-card').first()
  await firstObject.click({ button: 'right' })
  await page.locator('.gr-around').getByText(/已选 3 个对象/).waitFor()
  assert.ok(!(await menuAction.isVisible()))
  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: '取消选择', exact: true }).click()
  await firstObject.click({ button: 'right' })
  await menuAction.waitFor()
  await page.keyboard.press('Escape')
  await page.locator('.gr-inspector-presets').getByText('持股循环测试').waitFor()
  await page.getByRole('button', {name: '存为模板', exact: true}).click()
  await page.getByLabel('子图名称').fill('自动查证测试')
  await page.getByLabel('套用后自动分析').selectOption('ownership_cycles')
  await page.getByRole('button', {name: '确认保存模板'}).click()
  const linked = page.locator('.gr-tpl-card', {hasText: '自动查证测试'})
  await linked.getByRole('combobox').selectOption('ORG-A')
  const autoQuery = page.waitForRequest(req => req.url().endsWith('/graph-reasoning/query') && req.postDataJSON()?.preset === 'ownership_cycles')
  await linked.getByRole('button', {name: '套用'}).click()
  assert.ok((await autoQuery).postDataJSON().scopeNodeIds.includes('ORG-A'), '套用后仅在生成的子图内分析')
  await page.getByRole('button', {name: '返回画布', exact: true}).click()
  await page.getByRole('tab', {name: '模板', exact: true}).click()
  await manage.click()
  await templateRow.getByRole('button', { name: '下架' }).click()
  await templateRow.getByText('待下架').waitFor()
  assert.ok((await fetchPresets()).some(p => p.id === 'ownership_cycles'))
  await publishChanges()
  await more.waitFor({state: 'hidden'})
  assert.ok(!(await fetchPresets()).some(p => p.id === 'ownership_cycles'))
  assert.equal(await page.evaluate(async () => (await fetch('/api/cognitive/graph-reasoning/query', {
    method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({mode:'cycles', preset:'ownership_cycles'})
  })).status), 400, '下架后不得通过查询接口执行模板')

  const traceButton = page.locator('.gr-verify-group').getByRole('button', { name: '股权穿透', exact: true })
  await traceButton.waitFor()
  await manage.click()
  const traceRow = manager.getByRole('row').filter({ hasText: '股权穿透' })
  await traceRow.getByRole('button', { name: '编辑' }).click()
  const traceEditor = page.getByRole('dialog', { name: '编辑分析模板' })
  await traceEditor.getByLabel('更多分析').check()
  assert.ok(!(await traceEditor.getByLabel('画布工具栏').isChecked()))
  const inCopilot = traceEditor.getByLabel('允许全局助手调用')
  const hasTraceSkill = () => page.evaluate(async () => {
    const data = await (await fetch('/api/cognitive/graph-reasoning/overview')).json()
    return data.skills.some(s => s.id === 'graph.penetrate' && s.preset === 'equity_penetration')
  })
  assert.ok(await inCopilot.isChecked())
  await inCopilot.uncheck()
  await traceEditor.getByLabel('固定阈值').check()
  await traceEditor.getByRole('button', { name: '试运行' }).click()
  await traceEditor.getByText(/找到 \d+ 个来源/).waitFor()
  await traceEditor.getByRole('button', { name: '保存草稿' }).click()
  await traceRow.getByText('待发布').waitFor()
  assert.equal(await traceButton.count(), 1, '保存草稿不改变当前入口')
  assert.ok(await hasTraceSkill(), '草稿操作不应提前关闭助手技能')
  await publishChanges()
  assert.equal(await hasTraceSkill(), false, '已取消授权的技能不得继续在助手中出现')
  await more.click()
  await page.locator('.gr-verify-menu').getByRole('button', { name: '股权穿透', exact: true }).waitFor()
  assert.equal(await traceButton.count(), 0, '发布后股权穿透仅在更多分析中展示')
  assert.deepEqual((await fetchPresets()).find(p => p.label === '股权穿透').lockedParameters, ['threshold_bps'])

  assert.deepEqual(pageErrors, [], `Unexpected page errors: ${pageErrors.join('; ')}`)
  console.log('Graph Reasoning V2 (渐进减负 + 现状查证/情景推演三态隔离 + 墨子 CE-1..CE-8) E2E passed across all modes and 4 viewports.')
  console.log('Screenshots saved to:', screenshotDir)
}
