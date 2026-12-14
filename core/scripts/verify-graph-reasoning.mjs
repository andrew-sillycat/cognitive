// End-to-end Playwright + API verification suite for Cognitive Graph Reasoning V2 (图谱推演 / Palantir Vertex):
// 1. GET-only initial load, zero sample badge, auto-hydrated seeded subgraph instance (nodes + sticky annotations + saved scenarios)
// 2. Vertex incremental canvas editing: Search Around unmerged neighbor merge, Histogram Filter out, Undo / Redo
// 3. Node annotation persistence + Save Subgraph Branch to SQLite + full page reload persistence check
// 4. Parameterized Graph Template instantiation (授信客户 3 跳担保与实控标准模板)
// 5. Keyboard mode tablist (ArrowRight) + per-mode state preservation + all 5 deterministic modes (expand / paths / cycles / penetrate 7300 bps / simulate 75%->100% LTV & saved scenario pill & zero DB mutation)
// 6. Cross-app OSS Object Set roundtrip (auto-selecting ?id= in ObjectSetsView -> GET-only handoff back to Graph)
// 7. Slide-over SceneViewPanel drawer Escape close + 4-viewport real bounding-box overflow checks (1366, 1366+Copilot, 800, 390)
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

const { chromium } = loadPlaywright()
const work = await mkdtemp(join(tmpdir(), 'cognitive-graph-reasoning-v2-'))
const screenshotDir = process.env.GRAPH_SCREENSHOTS || join(work, 'screenshots')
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
  const page = await browser.newPage({
    viewport: { width: 1366, height: 860 },
    locale: 'zh-CN',
    colorScheme: 'light',
    reducedMotion: 'reduce'
  })
  page.setDefaultTimeout(12000)

  const pageErrors = []
  const guardedMutations = []
  let guardGetOnly = true
  page.on('pageerror', err => pageErrors.push(err.message))
  page.on('request', req => {
    if (guardGetOnly && req.url().includes('/api/') && req.method() !== 'GET') {
      guardedMutations.push(`${req.method()} ${req.url()}`)
    }
  })

  const checkNoOverflow = async label => {
    const report = await page.evaluate(() => {
      const docOverflow = document.documentElement.scrollWidth > window.innerWidth
      const offenders = []
      for (const sel of ['.gr-topbar', '.gr-mode-switcher', '.gr-canvas-toolbar', '.gr-results', '.gr-skeleton-stage']) {
        const el = document.querySelector(sel)
        if (!el) continue
        const rect = el.getBoundingClientRect()
        if (rect.width > 0 && (rect.right > window.innerWidth + 1.5 || rect.left < -1.5)) {
          offenders.push(`${sel}(left=${Math.round(rect.left)},right=${Math.round(rect.right)},vw=${window.innerWidth})`)
        }
      }
      return { docOverflow, offenders }
    })
    assert.ok(!report.docOverflow && report.offenders.length === 0, `Overflow at ${label}: ${JSON.stringify(report)}`)
  }

  // 1. Initial GET-only load, zero sample badge, auto-hydrated seeded subgraph, live Ontology rule evaluation & nav highlight
  await page.goto(`${uiOrigin}/#/cognitive/graph`)
  await page.getByRole('heading', { name: '图谱推演', exact: true }).waitFor()
  await page.getByText('v1 · 已保存').waitFor()
  await page.locator('.gr-stats-pill .breach-stat').waitFor()
  await page.locator('.gr-svg .gr-node-card', { hasText: 'ORG-A' }).waitFor()
  await page.locator('.gr-svg .gr-node-status-text', { hasText: '阻断: LTV 75%' }).first().waitFor()
  await page.locator('.gr-svg .gr-node-status-text', { hasText: '红线: 政信隐债' }).waitFor()
  await page.locator('.gr-svg .gr-node-note-text', { hasText: '📌' }).first().waitFor()
  await page.getByRole('button', { name: /情景 1：一号厂房估值折价 -25%/ }).waitFor()
  assert.equal(await page.getByText('隔离合成授信样例 · 非生产').count(), 0, 'Database-backed graph must never show sample/non-prod badge')
  const pageBodyText = await page.locator('section.gr-page').innerText()
  for (const banned of ['数据库实时属性', '实时水合', '全库检索', 'paid_in_fen', 'asset_cert_no', 'joint_liability']) {
    assert.ok(!pageBodyText.includes(banned), `De-database Ontology UI must not render raw DB token "${banned}"`)
  }
  assert.deepEqual(guardedMutations, [], 'Initial load of /#/cognitive/graph must be strictly GET-only')
  guardGetOnly = false

  // 1a. Dual-Layer T-Box Ontology Reasoning Skeleton View + Right-Hand Ontology Inspector Check
  await page.locator('.gr-svg .gr-node-card', { hasText: 'FIN-A' }).click()
  const ruleBlock = page.locator('section[aria-label="本体规则实时判决"]')
  await ruleBlock.waitFor()
  assert.ok((await ruleBlock.innerText()).includes('押品评估净值敞口覆盖率 (LTV) 校验'), 'Expected RULE_FACILITY_COLLATERAL_LTV in inspector')
  const actionBlock = page.locator('section[aria-label="可执行本体行动"]')
  await actionBlock.waitFor()
  assert.ok((await actionBlock.innerText()).includes('核定押品增信与保证金补足'), 'Expected confirm_collateral_ltv_margin in inspector')

  await page.getByRole('group', { name: '画布展示形式' }).getByRole('button', { name: '本体推理骨架', exact: true }).click()
  const skStage = page.locator('.gr-skeleton-stage')
  await skStage.waitFor()
  // Instance -> Type sync: clicking FIN-A (CreditFacility) before opening skeleton auto-focuses CreditFacility!
  const skText = await skStage.innerText()
  assert.ok(skText.includes('CreditSubject') && skText.includes('GuaranteeProvider') && skText.includes('融资与债务项') && skText.includes('风险敞口/存续余额'), `Unexpected T-Box skeleton content: ${skText}`)
  // Click Polymorphic Interface CreditSubject -> verify interface detail + interface->instance filter link!
  await page.getByRole('button', { name: '检视多态本体接口 授信关联主体', exact: true }).click()
  await page.locator('aside[aria-label="多态接口推理契约"]').waitFor()
  await page.screenshot({ path: join(screenshotDir, 'graph-v3-1366-skeleton.png'), animations: 'disabled' })
  await page.getByRole('button', { name: '检索此接口实例 →', exact: true }).click()
  await page.locator('dialog[aria-label="添加到图谱"]').waitFor()
  await page.keyboard.press('Escape')

  await page.getByRole('button', { name: '切换应用', exact: true }).click()
  const nav = page.locator('nav.cognitive-nav')
  await nav.waitFor()
  assert.equal(await nav.getByRole('link', { name: '图谱推演', exact: true }).getAttribute('aria-current'), 'page')
  await page.keyboard.press('Escape')
  await nav.waitFor({ state: 'hidden' })
  await checkNoOverflow('desktop-1366-initial')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-subgraph.png'), animations: 'disabled' })

  // 1b. Viewport-Locked Height, Left CTA Visibility, Draggable Split Resizer, Canvas Pan, & Instant Expand Redraw
  await page.getByRole('tab', { name: '分析', exact: true }).click()
  const expandBtn = page.getByRole('button', { name: '▷ 执行邻域构图', exact: true })
  await expandBtn.waitFor()
  const desktopFit = await page.evaluate(() => {
    const btn = Array.from(document.querySelectorAll('button')).find(b => b.textContent?.includes('执行邻域构图'))
    const svg = document.querySelector('svg.gr-svg')
    const btnRect = btn?.getBoundingClientRect()
    const svgRect = svg?.getBoundingClientRect()
    return {
      docScrollH: document.documentElement.scrollHeight,
      winH: window.innerHeight,
      btnBottom: btnRect ? Math.round(btnRect.bottom) : -1,
      svgTop: svgRect ? Math.round(svgRect.top) : -1,
      svgH: svgRect ? Math.round(svgRect.height) : -1
    }
  })
  assert.ok(
    desktopFit.docScrollH <= desktopFit.winH + 2 &&
      desktopFit.btnBottom > 0 &&
      desktopFit.btnBottom <= desktopFit.winH &&
      desktopFit.svgH >= 160,
    `Expected viewport-locked desktop layout with left CTA & SVG canvas simultaneously visible: ${JSON.stringify(desktopFit)}`
  )

  // Instant redraw on ▷ 执行邻域构图 when changing seed & hops + Undo restore
  await page.locator('#gr-expand-seed').selectOption('FIN-A')
  await page.getByRole('group', { name: '展开跳数上限' }).getByRole('button', { name: '1 跳', exact: true }).click()
  await expandBtn.click()
  await page.getByText(/邻域构图已重绘（起点 FIN-A · 1 跳/).waitFor()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 4, 'FIN-A 1-hop redraw should yield 4 nodes')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-expand-redraw.png'), animations: 'disabled' })
  await page.getByRole('button', { name: '↶ 撤销', exact: true }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 6, 'Undo should restore 6-node subgraph')

  // Draggable horizontal splitter resize & SVG canvas drag-to-pan
  const beforeResultsH = await page.locator('#gr-results-panel').evaluate(el => Math.round(el.getBoundingClientRect().height))
  const splitterBox = await page.getByRole('separator', { name: '上下拖拽调整底部明细面板高度' }).boundingBox()
  assert.ok(splitterBox, 'Expected draggable horizontal split resizer')
  await page.mouse.move(splitterBox.x + splitterBox.width / 2, splitterBox.y + splitterBox.height / 2)
  await page.mouse.down()
  await page.mouse.move(splitterBox.x + splitterBox.width / 2, splitterBox.y - 60, { steps: 5 })
  await page.mouse.up()
  const afterResultsH = await page.locator('#gr-results-panel').evaluate(el => Math.round(el.getBoundingClientRect().height))
  assert.ok(afterResultsH >= beforeResultsH + 45, `Expected draggable splitter to increase bottom panel height (${beforeResultsH} -> ${afterResultsH})`)
  await page.getByRole('separator', { name: '上下拖拽调整底部明细面板高度' }).dblclick()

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
  const orgNode = page.locator('.gr-svg .gr-node-card', { hasText: 'ORG-A' })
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

  // New Blank Subgraph starts truly empty (0 nodes, 0 edges) and supports 1-node root start
  await page.getByRole('button', { name: '＋ 新建子图', exact: true }).click()
  await page.getByRole('heading', { name: '开始图谱探索', exact: true }).waitFor()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 0, 'New blank subgraph must start with 0 nodes')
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
  await page.locator('.gr-svg .gr-node-card', { hasText: 'ORG-A' }).click({ button: 'right' })
  await page.locator('.gr-around button span').first().waitFor()
  await page.screenshot({ path: join(screenshotDir, 'graph-around.png') })
  await page.locator('.gr-around button span').first().click()
  assert.ok(await page.locator('.gr-svg .gr-edge-group').count() > 0)
  await page.getByRole('button', { name: '↶ 撤销', exact: true }).click()
  await page.getByRole('button', { name: '↶ 撤销', exact: true }).click()
  await page.locator('.gr-seed-quick-chip').first().click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), 1, 'Quick root chip should drop exactly 1 node onto blank canvas')

  // Return to seeded 6-node subgraph
  let acceptTempDiscard = true
  const onTempDialog = async dlg => {
    if (acceptTempDiscard) await dlg.accept()
  }
  page.on('dialog', onTempDialog)
  await page.getByRole('tab', { name: /子图库/ }).click()
  await page.locator('.gr-lib-card', { hasText: '青川集团担保圈与实控核查底稿' }).click()
  await page.getByText('v1 · 已保存').waitFor()
  acceptTempDiscard = false
  page.off('dialog', onTempDialog)

  // 2. Vertex Incremental Canvas Operations: Search Around (+ merge unmerged relation), Histogram Filter out, Undo / Redo
  await page.locator('.gr-svg .gr-node-card', { hasText: 'ORG-A' }).click()
  const searchAroundSection = page.locator('section[aria-label="可增量展开的邻接关系"]')
  await searchAroundSection.getByRole('button', { name: '＋ 并入' }).first().click()
  await page.getByText('v1 · 已修改').waitFor()
  assert.ok(await page.locator('.gr-svg .gr-node-card').count() >= 7, 'Expected >=7 nodes after Search Around incremental merge')

  // Histogram Filter out + Undo / Redo
  await page.getByRole('tab', { name: '筛选', exact: true }).click()
  const relationFilter = page.locator('.gr-hist-group', { hasText: '关系两端的对象' })
  const relation = relationFilter.locator('.gr-hist-row').first()
  const endpointCount = Number(await relation.locator('.gr-hist-count').innerText())
  await relation.click()
  await page.getByRole('button', { name: '仅保留', exact: true }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card').count(), endpointCount)
  await page.getByRole('button', { name: '↶ 撤销', exact: true }).click()
  await page.locator('.gr-hist-row', { hasText: '自然人' }).click()
  await page.getByRole('button', { name: '移出画布', exact: true }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card', { hasText: 'PER-A' }).count(), 0, 'PER-A should be filtered out')
  await page.getByRole('button', { name: '↶ 撤销', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card', { hasText: 'PER-A' }).waitFor()
  await page.getByRole('button', { name: '↷ 重做', exact: true }).click()
  assert.equal(await page.locator('.gr-svg .gr-node-card', { hasText: 'PER-A' }).count(), 0)
  await page.getByRole('button', { name: '↶ 撤销', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card', { hasText: 'PER-A' }).waitFor()

  // 3. UI Remote Node Search (by Polymorphic Ontology Interface + Keyword) + Node Annotation + Save Subgraph Copy & Version v2 + Historical Revision Guard + Reload
  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await page.getByLabel('按本体类型或接口筛选').selectOption('iface:CreditSubject')
  await page.getByLabel('检索本体实体').fill('青川')
  await page.locator('dialog label.existing', { hasText: 'ORG-A' }).waitFor()
  await page.keyboard.press('Escape')

  await page.locator('.gr-svg .gr-node-card', { hasText: 'ORG-A' }).click()
  await page.getByLabel('节点研判批注内容').fill('核心授信申请人，关注互保环传导')
  await page.getByRole('button', { name: '应用批注至子图', exact: true }).click()
  await page.locator('.gr-svg .gr-node-note-text', { hasText: '核心授信申请人' }).waitFor()

  await page.getByRole('button', { name: '另存副本', exact: true }).click()
  await page.getByLabel('子图名称').fill('青川专案核查分支底稿')
  await page.getByRole('button', { name: '确认保存子图', exact: true }).click()
  await page.getByText(/已持久化保存子图实例「青川专案核查分支底稿 · v1」/).waitFor()

  // Modify & save v2, then switch to historical v1 and verify 保存版本 is hidden to prevent 409 trap
  await page.getByLabel('节点研判批注内容').fill('核心授信申请人 v2 核查通过')
  await page.getByRole('button', { name: '应用批注至子图', exact: true }).click()
  await page.getByRole('button', { name: '保存版本', exact: true }).click()
  await page.getByText(/已保存子图「青川专案核查分支底稿」新版本 v2/).waitFor()

  await page.getByRole('tab', { name: /子图库/ }).click()
  await page.locator('#gr-inst-rev').selectOption('1')
  await page.getByText('v1 · 历史快照 (最新 v2)').waitFor()
  assert.equal(await page.getByRole('button', { name: '保存版本', exact: true }).count(), 0, '保存版本 must be hidden on historical revision')

  // Full page reload must remain GET-only and persist in SQLite (not localStorage)
  guardedMutations.length = 0
  guardGetOnly = true
  await page.reload()
  await page.getByRole('heading', { name: '图谱推演', exact: true }).waitFor()
  assert.deepEqual(guardedMutations, [], 'Reloading /#/cognitive/graph must be strictly GET-only')
  guardGetOnly = false

  await page.getByRole('tab', { name: /子图库/ }).click()
  await page.locator('.gr-lib-card', { hasText: '青川专案核查分支底稿' }).click()
  await page.locator('.gr-svg .gr-node-note-text', { hasText: '核心授信申请人 v2' }).waitFor()
  await page.locator('.gr-svg .gr-node-card', { hasText: 'ORG-A' }).click()
  assert.equal(await page.getByLabel('节点研判批注内容').inputValue(), '核心授信申请人 v2 核查通过')

  // Dirty guard & Archive confirmation dialog checks
  const observedDialogs = []
  page.on('dialog', async dlg => {
    observedDialogs.push(dlg.message())
    await dlg.accept()
  })

  // 4. Parameterized Polymorphic Ontology Interface Template Instantiation (CreditSubject) + Restore Seeded Subgraph
  const tplCard = page.locator('.gr-tpl-card', { hasText: '授信主体 3 跳担保与实控标准模板' })
  await tplCard.getByRole('combobox').selectOption('ORG-B')
  await tplCard.getByRole('button', { name: '套用', exact: true }).click()
  await page.getByText(/已按模板「授信主体 3 跳担保与实控标准模板」围绕 ORG-B/).waitFor()

  // Template instantiation marks canvas dirty; switching back triggers dirty confirmation dialog
  await page.locator('.gr-lib-card', { hasText: '青川集团担保圈与实控核查底稿' }).click()
  await page.getByText('v1 · 已保存').waitFor()
  assert.ok(observedDialogs.some(m => m.includes('未保存')), `Expected unsaved changes confirmation dialog, got ${JSON.stringify(observedDialogs)}`)

  // 5. Keyboard Mode Switcher (ArrowRight) + All Deterministic Modes + Per-Mode Response Preservation
  await page.getByRole('tab', { name: '分析', exact: true }).click()
  const exploreTab = page.getByRole('tab', { name: '画布探索', exact: true })
  await exploreTab.focus()
  await page.keyboard.press('ArrowRight')
  const pathsTab = page.getByRole('tab', { name: '多跳寻径', exact: true })
  assert.equal(await pathsTab.getAttribute('aria-selected'), 'true', 'ArrowRight on mode tablist must activate 多跳寻径')

  await page.getByRole('tab', { name: '分析', exact: true }).click()
  await page.locator('#gr-path-source').selectOption('PER-A')
  await page.locator('#gr-path-target').selectOption('FIN-A')
  await page.getByRole('button', { name: /查找多跳路径/ }).click()
  await page.locator('.gr-result-card', { hasText: '路径 #1 ·' }).waitFor()

  // Cycles + Save Ring as OSS Object Set
  await page.getByRole('tab', { name: '互保闭环', exact: true }).click()
  await page.getByRole('button', { name: /扫描闭环与互保环/ }).click()
  const ringCard = page.locator('.gr-result-card', { hasText: '闭环 #1 ·' })
  await ringCard.waitFor()
  const ringText = await ringCard.textContent()
  assert.ok(ringText.includes('ORG-A') && ringText.includes('ORG-B') && ringText.includes('ORG-C'), `Expected ORG-A/B/C in ring: ${ringText}`)
  assert.ok(ringText.includes('1,800.00 万元'), `Expected 1,800.00 万元 min lock-in exposure: ${ringText}`)
  assert.ok(ringText.includes('7,000.00 万元'), `Expected 7,000.00 万元 cumulative guarantee: ${ringText}`)
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-cycles.png'), animations: 'disabled' })

  // Switching back to 多跳寻径 preserves its executed result (GLM P2-1 regression check)
  await pathsTab.click()
  await page.locator('.gr-result-card', { hasText: '路径 #1 ·' }).waitFor()
  await page.getByRole('tab', { name: '互保闭环', exact: true }).click()

  await page.getByRole('button', { name: '另存环内主体为对象集', exact: true }).click()
  await page.getByRole('button', { name: '确认保存对象集', exact: true }).click()
  await page.getByText(/已保存固定成员对象集「互保闭环风险主体集 · v1」/).waitFor()

  // 6. Cross-App Object Set Handoff (ObjectSetsView auto-opens ?id=...!)
  await page.getByRole('link', { name: /前往对象集工作台查看/ }).click()
  await page.getByRole('heading', { name: '对象集', exact: true }).waitFor()
  await page.getByText('查询结果 · 3 条').waitFor()

  guardedMutations.length = 0
  guardGetOnly = true
  await page.getByRole('link', { name: '在图谱推演分析', exact: true }).click()
  await page.getByText(/已从对象集工作台带入：互保闭环风险主体集 · v1/).waitFor()
  assert.deepEqual(guardedMutations, [], 'Navigating from Object Sets to Graph Reasoning must remain GET-only until user runs expand')
  guardGetOnly = false

  await page.getByRole('button', { name: '载入对象集构图', exact: true }).click()
  await page.locator('.gr-svg .gr-node-card', { hasText: 'ORG-C' }).waitFor()

  // Re-open seeded 6-node subgraph for exact Penetration & Saved Scenario What-If
  await page.getByLabel('切换当前子图实例').selectOption('GRAPH_QINGCHUAN_RING_DD')
  await page.locator('.gr-svg .gr-node-card', { hasText: 'PER-A' }).waitFor()

  // Penetration: 73.00% (7300 bps) cross-verified against explicit_human_only actual_control
  await page.getByRole('tab', { name: '分析', exact: true }).click()
  await page.getByRole('tab', { name: '股权穿透', exact: true }).click()
  await page.locator('#gr-pen-target').selectOption('ORG-A')
  await page.getByRole('button', { name: /计算精确 bps 穿透/ }).click()
  const perRow = page.locator('.gr-results tbody tr', { hasText: 'PER-A' })
  await perRow.waitFor()
  const perText = await perRow.textContent()
  assert.ok(perText.includes('73.00%') && perText.includes('7300 bps') && perText.includes('穿透达阈值 · 与人工实控一致'), `Unexpected penetration row: ${perText}`)
  await page.screenshot({ path: join(screenshotDir, 'graph-v3-1366-penetrate.png'), animations: 'disabled' })

  // Simulation via Saved Subgraph Scenario Pill + Snapshot Badge Consistency + 1-Click Ontology Action Remediation Loop
  await page.getByRole('button', { name: /情景 1：一号厂房估值折价 -25%/ }).click()
  const finImpactRow = page.locator('table[aria-label="授信设施抵质押率重算表"] tbody tr', { hasText: 'FIN-A' })
  await finImpactRow.waitFor()
  const finImpactText = await finImpactRow.textContent()
  assert.ok(finImpactText.includes('75.00%') && finImpactText.includes('100.00%') && finImpactText.includes('突破红线'), `Unexpected LTV row: ${finImpactText}`)

  // Changing slider without executing must NOT falsify the executed shock badge on canvas (GLM P2-2 regression check)
  await page.locator('#gr-sim-delta').fill('-50')
  assert.equal(await page.locator('.gr-svg .gr-node-status-text', { hasText: '冲击源 -50%' }).count(), 0, 'Un-executed slider change must not alter canvas shock badge')
  await page.locator('.gr-svg .gr-node-status-text', { hasText: '冲击源 -25%' }).waitFor()
  await page.locator('#gr-sim-delta').fill('-25')

  // Execute Ontology Action confirm_collateral_ltv_margin in-memory -> LTV drops 100.00% -> 70.00% (规则通过)!
  const ltvActionCard = page.locator('.gr-action-prop-card', { hasText: '核定押品增信与保证金补足' })
  await ltvActionCard.getByRole('button', { name: '⚡ 模拟执行行动验证修复', exact: true }).click()
  await ltvActionCard.getByText('✓ 模拟已消除阻断').waitFor()
  const remediatedText = await finImpactRow.textContent()
  assert.ok(remediatedText.includes('3,150.00 万元') && remediatedText.includes('70.00%') && remediatedText.includes('规则通过'), `Expected simulated action to remediate FIN-A LTV to 70.00% 规则通过: ${remediatedText}`)
  assert.ok((await ltvActionCard.getByRole('link', { name: '前往办案台发起审批 →' }).getAttribute('href'))?.includes('credit-facility-review'), 'Expected deep link to published credit-facility-review scene view')
  await page.screenshot({ path: join(screenshotDir, 'graph-v3-1366-simulate-action.png'), animations: 'disabled' })

  // Revert simulated action -> restores 100.00% breach state cleanly
  await ltvActionCard.getByRole('button', { name: '↺ 还原行动前冲击态', exact: true }).click()
  await ltvActionCard.getByRole('button', { name: '⚡ 模拟执行行动验证修复', exact: true }).waitFor()
  assert.ok((await finImpactRow.textContent()).includes('100.00%'), 'Expected reverting simulated action to restore 100.00% LTV breach')

  // Verify database was NOT mutated by read-only simulation or simulated action
  const afterSimRes = await fetch(`${uiOrigin}/api/cognitive/graph-reasoning/overview`)
  const afterSimOv = await afterSimRes.json()
  const assetAfter = afterSimOv.initialGraph.nodes.find(n => n.id === 'ASSET-A')
  const finAfter = afterSimOv.initialGraph.nodes.find(n => n.id === 'FIN-A')
  assert.equal(assetAfter?.properties?.appraised_value_fen, 6000000000, 'Read-only simulation must never mutate stored ASSET-A appraised_value_fen')
  assert.equal(finAfter?.properties?.exposure_amount_fen, 4500000000, 'Simulated action must never mutate stored FIN-A exposure_amount_fen')

  // 7. Slide-over SceneViewPanel Drawer + inert background + Escape Key Close + Focus Return
  await finImpactRow.click()
  const drawerTrigger = page.getByRole('button', { name: '场景摘要抽屉', exact: true })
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
  assert.equal(restoredFocusText, '场景摘要抽屉', 'Expected focus to return to drawer trigger button after Escape')

  // Archive user-created subgraph branch with confirmation dialog
  await page.getByRole('tab', { name: /子图库/ }).click()
  await page.locator('.gr-lib-card', { hasText: '青川专案核查分支底稿' }).click()
  await page.getByRole('button', { name: '归档此子图', exact: true }).click()
  await page.getByText(/已归档子图「青川专案核查分支底稿」/).waitFor()
  assert.ok(observedDialogs.some(m => m.includes('确定归档子图')), `Expected archive confirmation dialog, got ${JSON.stringify(observedDialogs)}`)

  // 8. 4-Viewport Responsive Bounding-Box Checks (1366+Copilot, 800, 390)
  await page.getByRole('button', { name: '全局助手', exact: true }).click()
  await page.locator('#global-copilot').waitFor()
  await checkNoOverflow('1366-copilot-docked')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-1366-copilot.png'), animations: 'disabled' })
  await page.getByRole('button', { name: '收起全局助手', exact: true }).click()

  await page.setViewportSize({ width: 800, height: 1100 })
  await delay(150)
  await checkNoOverflow('800-tablet')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-800.png'), animations: 'disabled' })

  await page.setViewportSize({ width: 390, height: 844 })
  await delay(150)
  await checkNoOverflow('390-mobile')
  await page.screenshot({ path: join(screenshotDir, 'graph-v2-390.png'), animations: 'disabled' })

  await page.getByRole('button', { name: '＋ 添加对象', exact: true }).click()
  await picker.getByRole('button', { name: '对象集', exact: true }).click()
  await picker.getByRole('radio', { name: /互保闭环风险主体集/ }).check()
  const box = await picker.boundingBox()
  assert.ok(box && box.x >= 0 && box.x + box.width <= 390 && Math.abs(box.x + box.width / 2 - 195) < 2)
  await picker.getByRole('button', { name: '加入对象集及关联' }).click()
  await page.getByText(/已加入「互保闭环风险主体集」及其直接关联/).waitFor()
  assert.deepEqual(pageErrors, [], `Unexpected page errors: ${pageErrors.join('; ')}`)
  console.log('Graph Reasoning V2 (图谱推演 · 子图实例管理工作台) E2E passed across stateful subgraphs, templates, histogram, Search Around, 5 modes, OSS Object Sets, and 4 viewports.')
  console.log('Screenshots saved to:', screenshotDir)
} finally {
  await browser?.close().catch(() => {})
  vite.kill('SIGTERM')
  server.kill('SIGTERM')
  if (!process.env.GRAPH_SCREENSHOTS) {
    await rm(work, { recursive: true, force: true }).catch(() => {})
  }
}
