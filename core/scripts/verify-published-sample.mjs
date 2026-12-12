// Use only a fresh, loopback SQLite service with njcb_credit_dd_sample, proxied by a Vite dev-mode build.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { join } from 'node:path'

assert.equal(process.env.VITE_PORT, '5378', 'Only the disposable local sample on port 5378 is allowed')
const origin = 'http://127.0.0.1:5378'
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
try {
  const page = await browser.newPage({ viewport: { width: 1440, height: 960 }, reducedMotion: 'reduce' })
  page.setDefaultTimeout(10000)
  const root = origin + '/api/cognitive/scene-views'
  const assistant = origin + '/api/copilot/conversations'
  const writes = []
  const errors = []
  page.on('pageerror', e => errors.push(e.message))
  let permitCheck = false
  await page.route('**/*', route => {
    const req = route.request()
    if (new URL(req.url()).origin !== origin) return route.abort()
    if (req.method() === 'GET') return route.continue()
    writes.push(req.url())
    if (req.url() !== assistant || !permitCheck || req.method() !== 'POST') return route.abort()
    permitCheck = false
    const body = req.postDataJSON()
    if (body.use_scene_model || body.context?.kind !== 'scene_view' || body.context.record_id !== 'DD-003') return route.abort()
    return route.continue()
  })
  const initial = page.waitForResponse(root)
  await page.goto(origin + '/#/cognitive/scene-views')
  const catalog = await (await initial).json()
  assert.ok((await page.context().cookies(root)).some(c => c.name === 'cognitive_demo_session'))
  assert.equal(catalog.domain, 'njcb_corporate_credit_dd')
  const view = catalog.views.find(v => v.id === 'collateral-lease')
  assert.equal(view.published_revision, 1)
  await page.getByRole('button', { name: /押品租赁核查/ }).click()
  await page.getByRole('link', { name: '打开发布版' }).click()
  const run = page.getByRole('region', { name: '已发布业务视图' })
  await run.getByText('合成示例').waitFor()
  const choose = id => run.getByRole('link').filter({ hasText: id }).click()
  await choose('DD-003')
  const table = run.getByRole('table')
  await table.waitFor()
  assert.match(await table.innerText(), /未提供/)
  assert.match(await table.innerText(), /否/)
  assert.equal(await table.locator('tr.field').count(), view.published_fields.length)
  assert.equal(await run.getByText('编辑视图').count(), 0)
  const response = page.waitForResponse(r => r.url() === assistant && r.request().method() === 'POST')
  permitCheck = true
  await run.getByRole('button', { name: '请 AIP 核对' }).click()
  const answer = await response
  assert.equal(answer.status(), 200)
  const turn = (await answer.json()).turns.at(-1)
  assert.equal(turn.context.record_id, 'DD-003')
  assert.equal(turn.context.id, view.id)
  assert.equal(turn.context.revision, 1)
  assert.equal(turn.source, 'scene')
  assert.ok(turn.scene.facts.length)
  assert.ok(turn.scene.facts.every(f => view.published_fields.includes(f.path)))
  const panel = page.locator('#global-copilot')
  await panel.getByRole('heading', { name: view.published_name }).waitFor()
  if (process.env.UI04_SHOTS) await page.screenshot({ path: join(process.env.UI04_SHOTS, 'local-sample-assistant.png'), fullPage: true })
  await choose('DD-001')
  await panel.locator('.context').waitFor({ state: 'hidden' })
  assert.deepEqual(writes, [assistant])
  assert.deepEqual(errors, [])
  console.log('Local scene sample passed. Server projected', view.published_fields.length, 'fields. Local assistant returned', turn.scene.facts.length, 'facts. No model calls or business writes.')
} finally {
  await browser.close()
}
