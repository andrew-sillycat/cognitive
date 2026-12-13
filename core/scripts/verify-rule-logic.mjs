// End-to-end verification for Foundry Rules 3-stage Rule Logic Workbench against the live synthetic credit service.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'

const require = createRequire(import.meta.url)
const { chromium } = require(
  process.env.PLAYWRIGHT_MODULE ||
    '/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright',
)

const origin = 'http://127.0.0.1:' + (process.env.VITE_PORT || '5492')
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })

try {
  const page = await browser.newPage({
    viewport: { width: 1440, height: 960 },
    locale: 'zh-CN',
    colorScheme: 'light',
    reducedMotion: 'reduce',
  })
  page.setDefaultTimeout(10000)

  const pageErrors = []
  page.on('pageerror', (e) => pageErrors.push(e.message))

  await page.goto(origin + '/#/cognitive/business-map?page=logic')

  // 1. Sidebar naming & seeded catalog load
  const rail = page.getByRole('navigation', { name: '本体功能', exact: true })
  const ruleNav = rail.getByRole('link', { name: '规则逻辑', exact: true })
  await ruleNav.waitFor()
  assert.equal(await ruleNav.getAttribute('aria-current'), 'page')
  await ruleNav.getByText('Rule logic', { exact: true }).waitFor()

  await page.getByRole('heading', { name: '规则逻辑', exact: true }).waitFor()
  await page.getByText('4 条规则 · 3 条已生效').waitFor()
  assert.equal(await page.locator('.rule-card').count(), 4)

  // 2. Default selected rule: RULE_CORP_LGFV_REDLINE (Nested ALL + ANY Filter Group + 3 Organization instances)
  await page.locator('.contract-head h2', { hasText: '政信平台隐性债务红线拦截' }).waitFor()
  await page.locator('.compiled-strip code', {
    hasText: "is_lgfv == true && (track == 'gov_platform' || net_assets_fen < 5000000000)",
  }).waitFor()

  const previewTable = page.getByRole('table', { name: '实时样例对象命中预览' })
  await previewTable.waitFor()
  assert.equal(await previewTable.locator('tbody tr').count(), 3)
  await previewTable.locator('tr', { hasText: '样例·青川集团' }).getByText('命中 · HIGH_REDLINE').waitFor()
  await previewTable.locator('tr', { hasText: '样例·青川制造' }).getByText('未命中 Pass').waitFor()
  await previewTable.locator('tr', { hasText: '样例·星桥供应链' }).getByText('未命中 Pass').waitFor()

  // 3. Server Dry-run JSON execution against active v1.0.0 rule
  await page.getByRole('button', { name: '▷ Dry-run JSON 测试' }).click()
  const dryRunArea = page.getByLabel('试算输入 JSON')
  await dryRunArea.fill(JSON.stringify({ is_lgfv: true, track: 'gov_platform', net_assets_fen: 3200000000 }, null, 2))
  await page.getByRole('button', { name: '执行求值' }).click()
  const dryRunRes = page.locator('[data-dryrun-result]')
  await dryRunRes.getByText('服务端命中 · HIGH_REDLINE').waitFor()
  await dryRunRes.getByText(/v1\.0\.0/).waitFor()

  // 4. Cross-object joined expression evaluation: RULE_FACILITY_COLLATERAL_LTV
  await page.locator('[data-rule-id="RULE_FACILITY_COLLATERAL_LTV"]').click()
  await page.locator('.contract-head h2', { hasText: '押品评估净值敞口覆盖率 (LTV) 校验' }).waitFor()
  await previewTable.locator('tr', { hasText: '样例·一号厂房' }).getByText('命中 · BLOCK_APPROVAL').waitFor()

  // 5. Draft editing -> Proposal Snapshot v1.0.0 -> Further draft edit -> Proposal Diff
  await page.locator('[data-rule-id="RULE_LEASE_WAIVER_TRIGGER"]').click()
  await page.locator('.contract-head h2', { hasText: '工业厂房抵质押触发破租承诺核查' }).waitFor()
  const thresholdInput = page.getByLabel('条件 2 比较值')
  assert.equal(await thresholdInput.inputValue(), '6500')
  await thresholdInput.fill('6800')
  await page.getByRole('button', { name: '保存草稿' }).click()
  await page.getByText(/规则草稿已保存 · 修订 r2/).waitFor()

  await page.getByRole('button', { name: '提交版本快照 (Proposal)' }).click()
  const verInput = page.getByLabel('快照版本号')
  assert.equal(await verInput.inputValue(), '1.0.0')
  await page.getByRole('button', { name: '确认提交快照' }).click()
  await page.getByText('4 条规则 · 4 条已生效').waitFor()

  await thresholdInput.fill('6900')
  await page.getByRole('button', { name: '保存草稿' }).click()
  await page.getByText(/规则草稿已保存 · 修订 r3/).waitFor()
  await page.getByRole('button', { name: '与当前草稿对比 Diff' }).click()
  const diffBox = page.locator('[data-proposal-diff]')
  await diffBox.waitFor()
  await diffBox.getByText(/6800/).waitFor()
  await diffBox.getByText(/6900/).waitFor()

  // 6. Category filter & create brand-new Rule Logic
  await page.getByRole('group', { name: '按规则类型筛选' }).getByRole('button', { name: /风险预警/ }).click()
  assert.equal(await page.locator('.rule-card').count(), 1)
  await page.getByRole('group', { name: '按规则类型筛选' }).getByRole('button', { name: /^全部/ }).click()
  assert.equal(await page.locator('.rule-card').count(), 4)

  await page.getByRole('button', { name: '＋ 新建规则逻辑' }).click()
  await page.getByLabel('新规则名称').fill('采购合同大额结算复核')
  await page.getByLabel('新规则主评估对象').selectOption('BusinessContract')
  await page.getByLabel('新规则分类').selectOption('validation')
  const generatedId = await page.locator('[data-generated-rule-id]').textContent()
  assert.equal(generatedId?.trim(), 'RULE_CONTRACT_GATE_001')
  await page.getByRole('button', { name: '创建并配置条件组' }).click()
  await page.locator('.contract-head h2', { hasText: '采购合同大额结算复核' }).waitFor()
  await page.locator('.contract-head .id-chip', { hasText: 'RULE_CONTRACT_GATE_001' }).waitFor()
  await previewTable.locator('tr', { hasText: '样例·采购合同' }).waitFor()

  // 7. Layout overflow checks across 1440px, 800px tablet, and 390px mobile
  for (const vp of [
    { width: 1440, height: 960 },
    { width: 800, height: 1204 },
    { width: 390, height: 844 },
  ]) {
    await page.setViewportSize(vp)
    const noOverflow = await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)
    assert.ok(noOverflow, `Horizontal overflow detected at viewport width ${vp.width}`)
  }

  assert.deepEqual(pageErrors, [])
  console.log('PASS verify-rule-logic: catalog, nested filter groups, cross-object LTV preview, proposal snapshot/diff, server dry-run, and responsive layout verified.')
} finally {
  await browser.close()
}
