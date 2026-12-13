// End-to-end Playwright + Data-Plane REST/MCP verification suite for Cognitive Developer Console (OSDK & Ontology MCP).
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

const work = await mkdtemp(join(tmpdir(), 'cognitive-osdk-e2e-'))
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
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`${uiOrigin}/api/cognitive/osdk/apps`)
      if (r.ok) break
    } catch {
      // Wait for server + Vite
    }
    await delay(250)
  }

  browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
  const page = await browser.newPage({
    viewport: { width: 1440, height: 920 },
    locale: 'zh-CN',
    reducedMotion: 'reduce'
  })
  page.setDefaultTimeout(12000)

  const pageErrors = []
  let initialMutations = 0
  let guardInitialLoad = true
  page.on('pageerror', e => pageErrors.push(e.message))
  page.on('request', req => {
    if (guardInitialLoad && req.url().includes('/api/') && req.method() !== 'GET') {
      initialMutations++
    }
  })

  // 1. First-screen GET-only load & pre-seeded credit OSDK application
  await page.goto(`${uiOrigin}/#/cognitive/developer-console`)
  await page.getByRole('heading', { name: '开发者控制台', exact: true }).waitFor()
  await page.getByRole('heading', { name: '对公授信尽调套件', exact: true }).waitFor()
  await delay(300)
  assert.equal(initialMutations, 0, 'Initial Developer Console open must not perform non-GET mutations')
  guardInitialLoad = false
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), '1440px overflow')

  // 2. Closure validation check: uncheck CollateralAsset while confirm_collateral_ltv_margin remains checked
  const collateralCheckbox = page.locator('.entity-row', { hasText: 'CollateralAsset' }).locator('input[type="checkbox"]')
  await collateralCheckbox.click()
  await page.getByRole('button', { name: /保存范围配置/ }).click()
  await page.getByText(/范围闭包校验未通过/).waitFor()
  await page.getByRole('button', { name: '一键补齐勾选' }).click()
  assert.equal(await collateralCheckbox.isChecked(), true, 'Missing dependency CollateralAsset must be re-checked')

  // Toggle MCP off -> save r2 -> toggle MCP back on -> save r3
  const mcpQuickToggle = page.getByLabel('开启或关闭应用级 Ontology MCP')
  await mcpQuickToggle.click()
  await page.getByRole('button', { name: /保存范围配置/ }).click()
  await page.getByText(/已保存范围与策略配置.*r2/).waitFor()
  await mcpQuickToggle.click()
  await page.getByRole('button', { name: /保存范围配置/ }).click()
  await page.getByText(/已保存范围与策略配置.*r3/).waitFor()

  // 3. SDK Generation & deterministic SHA-256 + actual download verification (no duplicate type declarations)
  await page.getByRole('button', { name: /SDK 生成与下载/ }).click()
  await page.getByText('强类型 SDK 生成与 OpenAPI 3.1 制品').waitFor()
  const tsArt1 = await (await fetch(`${apiOrigin}/api/cognitive/osdk/apps/APP_CREDIT_DD_OSDK/artifacts/typescript`)).json()
  const tsArt2 = await (await fetch(`${apiOrigin}/api/cognitive/osdk/apps/APP_CREDIT_DD_OSDK/artifacts/typescript`)).json()
  assert.ok(tsArt1.sha256 && tsArt1.sha256 === tsArt2.sha256, 'SDK artifact generation must be byte-deterministic')
  assert.ok(!tsArt1.indexDts.includes('BusinessContract'), 'Unscoped BusinessContract must not leak into TypeScript SDK')
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.getByRole('button', { name: `下载 ${tsArt1.filename}` }).click()
  ])
  const { createHash } = await import('node:crypto')
  const { readFile } = await import('node:fs/promises')
  const downloadedCode = await readFile(await download.path(), 'utf8')
  const downloadedSha = createHash('sha256').update(downloadedCode).digest('hex')
  assert.equal(downloadedSha, tsArt1.sha256, 'Downloaded TypeScript SDK file SHA-256 must match artifact digest')
  assert.equal((downloadedCode.match(/export type Row\b/g) || []).length, 1, 'Downloaded SDK must not duplicate type exports')

  // 4. Live API & SDK Docs across all 6 categories
  await page.getByRole('button', { name: /实时 API 与 SDK 文档/ }).click()
  await page.getByText('实时 API 与 SDK 文档 · Scoped Ontology Reference').waitFor()
  for (const label of ['对象 Object', '关系 Link', '函数 Function', '规则 Rule', '行动 Action']) {
    await page.locator('.cat-pills button', { hasText: label }).click()
    assert.ok((await page.locator('.doc-op-card').count()) >= 1, `Expected docs for ${label}`)
  }

  // 5. Scoped Sandbox Playground (Function, L3 Action VALIDATE_ONLY, and 403 Unscoped Object)
  await page.getByRole('button', { name: /在线试调沙箱/ }).click()
  await page.getByRole('button', { name: '计算押品 LTV 函数' }).click()
  await page.getByRole('button', { name: /运行沙箱试调/ }).click()
  await page.locator('.preview-output', { hasText: '7500' }).waitFor()

  await page.getByRole('button', { name: '预演补保证金行动' }).click()
  await page.getByRole('button', { name: /运行沙箱试调/ }).click()
  await page.locator('.approval-callout', { hasText: '202 PENDING_APPROVAL' }).waitFor()

  await page.getByRole('button', { name: /越权探测未选对象/ }).click()
  await page.getByRole('button', { name: /运行沙箱试调/ }).click()
  await page.locator('[role="alert"]', { hasText: 'OSDK_SCOPE_DENIED' }).waitFor()

  // 6. Ontology MCP View + Issue Credentials (MCP Safe Token vs Full Service Token)
  await page.getByRole('button', { name: /Ontology MCP 服务/ }).click()
  await page.getByText('应用级 Ontology MCP 服务 · Scoped Agent Tools').waitFor()
  await page.getByRole('button', { name: /签发 MCP 专用凭据/ }).click()

  await page.getByRole('button', { name: '＋ 签发一次性 Bearer 凭据' }).click()
  const tokenEl = page.locator('[data-testid="issued-osdk-token"]')
  await tokenEl.waitFor()
  const mcpToken = (await tokenEl.textContent()).trim()
  assert.match(mcpToken, /^osdk_[A-Za-z0-9_]+\./)

  // Issue a second service token with actions:execute
  await page.getByRole('button', { name: '受控服务端全预设' }).click()
  await page.locator('input[placeholder*="Claude Code"]').fill('FDE Workbench 受控后端凭据')
  await page.getByRole('button', { name: '＋ 签发一次性 Bearer 凭据' }).click()
  await delay(250)
  const serviceToken = (await tokenEl.textContent()).trim()
  assert.notEqual(serviceToken, mcpToken)

  // 7. Verify Scoped Ontology MCP endpoint directly with mcpToken
  const mcpUrl = `${apiOrigin}/api/osdk/v2/apps/APP_CREDIT_DD_OSDK/mcp`
  const initResp = await fetch(mcpUrl, {
    method: 'POST',
    headers: { Authorization: `Bearer ${mcpToken}`, 'Content-Type': 'application/json' },
    body: JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'initialize', params: {} })
  })
  assert.equal(initResp.status, 200, 'MCP initialize should succeed when mcpEnabled=true')

  const listResp = await (
    await fetch(mcpUrl, {
      method: 'POST',
      headers: { Authorization: `Bearer ${mcpToken}`, 'Content-Type': 'application/json' },
      body: JSON.stringify({ jsonrpc: '2.0', id: 2, method: 'tools/list', params: {} })
    })
  ).json()
  const toolNames = listResp.result.tools.map(t => t.name)
  assert.ok(toolNames.includes('query_calc_collateral_ltv_bps'), 'Expected query_calc_collateral_ltv_bps in MCP tools')
  assert.ok(toolNames.includes('validate_confirm_collateral_ltv_margin'), 'Expected validate_confirm_collateral_ltv_margin in MCP tools')
  assert.ok(!toolNames.some(n => n.includes('BusinessContract')), 'Unscoped BusinessContract must not appear in MCP tools')
  assert.ok(!toolNames.some(n => n.startsWith('submit_')), 'v1 MCP must not expose submit_<Action> tools')

  const callResp = await (
    await fetch(mcpUrl, {
      method: 'POST',
      headers: { Authorization: `Bearer ${mcpToken}`, 'Content-Type': 'application/json' },
      body: JSON.stringify({
        jsonrpc: '2.0',
        id: 3,
        method: 'tools/call',
        params: {
          name: 'query_calc_collateral_ltv_bps',
          arguments: { exposure_amount_fen: 4500000000, appraised_value_fen: 6000000000 }
        }
      })
    })
  ).json()
  assert.ok(JSON.stringify(callResp).includes('7500'), 'MCP function tool call must compute 7500 bps')

  // 8. Security Negative Check: MCP token (without actions:execute) trying to call REST VALIDATE_AND_EXECUTE -> 403!
  const bypassAttempt = await fetch(
    `${apiOrigin}/api/osdk/v2/ontologies/njcb_corporate_credit_dd/actions/confirm_collateral_ltv_margin/apply`,
    {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${mcpToken}`,
        'Content-Type': 'application/json',
        'Idempotency-Key': 'idem-bypass-attempt'
      },
      body: JSON.stringify({
        mode: 'VALIDATE_AND_EXECUTE',
        target: { primaryKey: 'FIN-A' },
        parameters: { supplement_margin_bps: 2500, adjusted_exposure_fen: 4000000000 }
      })
    }
  )
  assert.equal(bypassAttempt.status, 403, 'MCP token without actions:execute must be rejected on REST VALIDATE_AND_EXECUTE')

  // 9. Data-Plane REST checks with serviceToken (Pagination, Reverse Link, Anti-Enumeration 403, Path Clean 401, L3 202 + Status Query)
  const noAuthDoubleSlash = await fetch(`${apiOrigin}//api/osdk/v2/ontologies/njcb_corporate_credit_dd/metadata`)
  assert.equal(noAuthDoubleSlash.status, 401, 'Double-slash path must not bypass outer Bearer auth')

  const unscopedResp = await fetch(`${apiOrigin}/api/osdk/v2/ontologies/njcb_corporate_credit_dd/objects/BusinessContract`, {
    headers: { Authorization: `Bearer ${serviceToken}` }
  })
  const nonExistentResp = await fetch(`${apiOrigin}/api/osdk/v2/ontologies/njcb_corporate_credit_dd/objects/TotallyFakeEntity`, {
    headers: { Authorization: `Bearer ${serviceToken}` }
  })
  assert.equal(unscopedResp.status, 403)
  assert.equal(nonExistentResp.status, 403)

  const orgPage1 = await (
    await fetch(`${apiOrigin}/api/osdk/v2/ontologies/njcb_corporate_credit_dd/objects/Organization?pageSize=1`, {
      headers: { Authorization: `Bearer ${serviceToken}` }
    })
  ).json()
  assert.equal(orgPage1.data.length, 1)
  assert.ok(orgPage1.nextPageToken, 'Expected cursor nextPageToken when more Organizations exist')

  const revAssets = await (
    await fetch(
      `${apiOrigin}/api/osdk/v2/ontologies/njcb_corporate_credit_dd/objects/CreditFacility/FIN-A/links/facility_mitigation_inverse`,
      { headers: { Authorization: `Bearer ${serviceToken}` } }
    )
  ).json()
  assert.ok(JSON.stringify(revAssets).includes('ASSET-A'), 'Reverse link traversal must find collateral ASSET-A')

  const execActionResp = await fetch(
    `${apiOrigin}/api/osdk/v2/ontologies/njcb_corporate_credit_dd/actions/confirm_collateral_ltv_margin/apply`,
    {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${serviceToken}`,
        'Content-Type': 'application/json',
        'Idempotency-Key': 'idem-credit-001'
      },
      body: JSON.stringify({
        mode: 'VALIDATE_AND_EXECUTE',
        target: { primaryKey: 'FIN-A' },
        parameters: { supplement_margin_bps: 2500, adjusted_exposure_fen: 4000000000 }
      })
    }
  )
  assert.equal(execActionResp.status, 202, 'L3 credit action must return 202 PENDING_APPROVAL')
  const execBody = await execActionResp.json()
  assert.equal(execBody.status, 'PENDING_APPROVAL')

  const conflictActionResp = await fetch(
    `${apiOrigin}/api/osdk/v2/ontologies/njcb_corporate_credit_dd/actions/confirm_collateral_ltv_margin/apply`,
    {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${serviceToken}`,
        'Content-Type': 'application/json',
        'Idempotency-Key': 'idem-credit-001'
      },
      body: JSON.stringify({
        mode: 'VALIDATE_AND_EXECUTE',
        target: { primaryKey: 'FIN-A' },
        parameters: { supplement_margin_bps: 9999, adjusted_exposure_fen: 4000000000 }
      })
    }
  )
  assert.equal(conflictActionResp.status, 409, 'Same Idempotency-Key with different payload must return 409')

  const statusPollResp = await (
    await fetch(`${apiOrigin}/api/osdk/v2/ontologies/njcb_corporate_credit_dd/actions/requests/idem-credit-001`, {
      headers: { Authorization: `Bearer ${serviceToken}` }
    })
  ).json()
  assert.equal(statusPollResp.status, 'PENDING_APPROVAL')

  // 10. Revoke mcpToken via Two-Step Modal in UI -> verify 401
  const mcpRow = page.locator('tbody tr', { hasText: 'MCP Agent 凭据' })
  await mcpRow.getByRole('button', { name: '撤销' }).click()
  await page.getByRole('button', { name: '确认立即撤销' }).click()
  await page.getByText(/已成功撤销/).waitFor()

  const revokedCheck = await fetch(mcpUrl, {
    method: 'POST',
    headers: { Authorization: `Bearer ${mcpToken}`, 'Content-Type': 'application/json' },
    body: JSON.stringify({ jsonrpc: '2.0', id: 9, method: 'tools/list', params: {} })
  })
  assert.equal(revokedCheck.status, 401, 'Revoked credential must immediately fail with 401')

  // 11. Create a brand new OSDK App via UI (System auto-generated App ID)
  await page.getByRole('button', { name: '＋ 新建应用' }).click()
  await page.locator('[role="dialog"] input[placeholder*="供应链风控"]').fill('供应链穿透核查服务')
  await page.locator('[role="dialog"] input[placeholder*="@cognitive/"]').fill('@cognitive/supply-chain-osdk')
  await page.getByRole('button', { name: '创建并配置范围' }).click()
  await page.getByRole('heading', { name: '供应链穿透核查服务', exact: true }).waitFor()

  // 12. Responsive checks on 800px and 390px
  for (const vp of [
    { width: 800, height: 1024 },
    { width: 390, height: 844 }
  ]) {
    await page.setViewportSize(vp)
    await delay(150)
    assert.ok(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      `Horizontal overflow at ${vp.width}px`
    )
  }

  assert.deepEqual(pageErrors, [], `Unexpected page errors: ${pageErrors.join('; ')}`)
  console.log('PASS Developer Console OSDK & Scoped Ontology MCP E2E (1440px / 800px / 390px + REST v2 + MCP + Security Gates)')
} catch (err) {
  console.error('Server stderr:\n', serverLog.slice(-4000))
  throw err
} finally {
  await browser?.close()
  vite.kill('SIGTERM')
  server.kill('SIGTERM')
  await rm(work, { recursive: true, force: true })
}
