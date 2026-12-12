// Run from core after make check, with the development UI on loopback:5386.
// Source setup persists datasets, so start a private API and fresh SQLite file.
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { mkdtemp } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'

const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const tmp = await mkdtemp(join(tmpdir(), 'cognitive-relation-check-'))
const listener = createServer().listen(0, '127.0.0.1')
await once(listener, 'listening')
const api = 'http://127.0.0.1:' + listener.address().port
listener.close()
await once(listener, 'close')
const server = spawn('./bin/cognitive-server', ['-addr=' + new URL(api).host, '-store=sqlite',
  '-sqlite-dsn=' + join(tmp, 'demo.sqlite'), '-pipeline-artifacts=' + join(tmp,'pipeline'),
  '-document-extractor=disabled', '-llm-config=' + join(tmp, 'absent.yml'),
  '-model-pack=ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml'],
  { env: { ...process.env, COGNITIVE_AUTH_MODE: 'disabled' }, stdio: ['ignore','ignore','pipe'] })
let log = ''
server.stderr.on('data', chunk => { log += chunk })
const origin = 'http://127.0.0.1:5386'
const root = '/api/cognitive/ontology-design'
const write = root + '/relations/actual_control/source'
const upload = '/api/cognitive/datasets/import'
const statuses = []
const errors = []
let browser
try {
  for (let i = 0; i < 100 && server.exitCode == null && !log.includes(api); i++) await delay(100)
  assert.ok(log.includes(api) && server.exitCode == null, 'Private server did not start')
  browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
  const context = await browser.newContext({ locale:'zh-CN', viewport:{width:1440,height:960}, serviceWorkers:'block' })
  const read = async () => (await context.request.get(api + root)).json()
  const initial = await read()
  assert.ok(initial.can_write && initial.sample_model && !initial.revision && initial.relations.length === 12)
  assert.equal((await (await context.request.get(api + '/api/cognitive/datasets')).json()).total,0)
  await context.route('**/*',async route => {
    const req = route.request()
    const url = new URL(req.url())
    if (url.origin !== origin) return route.abort()
    if (req.method() !== 'GET' && !(req.method() === 'PATCH' && url.pathname === write || req.method() === 'POST' && [upload,root+'/join-tables',root+'/relations'].includes(url.pathname))) {
      errors.push(req.method() + ' ' + url.pathname)
      return route.abort()
    }
    if (!url.pathname.startsWith('/api/')) return route.continue()
    const response = await route.fetch({ url:api + url.pathname + url.search, maxRedirects:0 })
    if (req.method() !== 'GET') statuses.push(response.status())
    await route.fulfill({response})
  })
  const page = await context.newPage()
  page.setDefaultTimeout(7000)
  page.on('pageerror', err => errors.push(err.message))
  const btn = name => page.getByRole('button',{ name,exact:true })
  const setup = page.getByRole('form', { name:'配置多对多数据' })
  const header = 'from_entity_id,to_entity_id,control_kind,control_basis,beneficial_bps\r\n'
  async function bind(name, rows, status) {
    await btn('从 CSV 新建数据集').click()
    await setup.getByLabel('选择关联表 CSV').setInputFiles({
      name:name+'.csv', mimeType:'text/csv', buffer:Buffer.from(header+rows)
    })
    await btn('上传到目录').click()
    await setup.locator('select option:checked',{hasText:'from_entity_id'}).waitFor({state:'attached'})
    await setup.locator('select option:checked',{hasText:'to_entity_id'}).waitFor({state:'attached'})
    const saved = page.waitForResponse(r => r.url().endsWith(write))
    await btn('校验并保存来源').click()
    const res = await saved
    assert.equal(res.status(),status,await res.text())
  }
  await page.goto(origin+'/#/cognitive/ontology/design?category=relation')
  await page.locator('.catalog .item',{hasText:'actual_control'}).click()
  await btn('数据来源').click()
  await btn('配置关联表').click()
  await setup.locator('summary',{hasText:'使用 CSV'}).click()
  assert.equal(await btn('生成空关联表').count(),0)
  await setup.waitFor()
  const row = 'entity1,entity2,test,test,10\r\n'
  await bind('duplicates', row+row, 422)
  await setup.getByRole('alert').filter({hasText:'重复'}).waitFor()
  assert.equal((await read()).revision,0)
  await bind('header', '', 200)
  await page.getByText(/列映射有效，来源为 0 行/).waitFor()
  await page.reload()
  await btn('数据来源').click()
  await page.getByText(/列映射有效，来源为 0 行/).waitFor()
  await btn('调整关联表').click()
  await setup.locator('summary',{hasText:'使用 CSV'}).click()
  await page.setViewportSize({width:390,height:844})
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
  await bind('checked',row+'entity1,entity3,test,test,10\r\nentity4,entity2,test,test,10\r\n',200)
  await page.getByText(/来源共 3 行/).waitFor()
  await page.setViewportSize({width:1440,height:960})
  await page.reload()
  await btn('数据来源').click()
  await page.getByText(/来源共 3 行/).waitFor()
  const doc = await read()
  assert.equal(doc.base,initial.base)
  assert.equal(doc.revision,2)
  const control = doc.relations.find(r => r.key==='actual_control')
  assert.ok(control.readonly && control.adjudication_mode==='human_only' && control.source_types.length===2)
  assert.equal(control.source_check.status,'checked')
  assert.equal(doc.relations.filter(r => r.source_check.status==='blocked').length,11)
  assert.deepEqual(statuses,[201,422,201,200,201,200])
  await btn('← 返回关系列表').click()
  await btn('＋ 新建关系').click()
  const wizard = page.getByRole('dialog')
  await wizard.getByRole('button',{name:/^关联表/}).click()
  await btn('下一步').click()
  await wizard.getByLabel('起点对象').selectOption('Organization')
  await wizard.getByLabel('终点对象').selectOption('Organization')
  await wizard.getByLabel('关系方向').selectOption('directed')
  const result = page.waitForResponse(r => r.url().endsWith('/join-tables'))
  await btn('生成空关联表').click()
  const generated = await (await result).json()
  assert.match(generated.dataset,/^join-/)
  assert.equal(generated.source_field,'from_credit_code')
  assert.equal(generated.target_field,'to_credit_code')
  await wizard.getByText(/0 行。保存映射/).waitFor()
  assert.equal((await read()).revision,2)
  if (process.env.RELATION_SCREENSHOTS) await page.screenshot({path:join(process.env.RELATION_SCREENSHOTS,'generated.png')})
  await btn('下一步').click()
  for (const [name,value] of [['关系名称','企业协作'],['唯一标识','collaborates'],['正向名称','合作方'],['反向名称','合作企业']]) {
    await wizard.getByLabel(name,{exact:true}).fill(value)
  }
  await btn('下一步').click()
  await btn('保存草稿').click()
  await wizard.waitFor({state:'hidden'})
  await page.reload()
  await btn('数据来源').click()
  await page.getByText(/列映射有效，来源为 0 行/).waitFor()
  const linked = (await read()).relations.find(r => r.key === 'collaborates')
  assert.deepEqual(linked.mapping,generated)
  assert.equal(linked.source_check.status,'empty')
  assert.deepEqual(statuses,[201,422,201,200,201,200,201,201])
  assert.deepEqual(errors,[])
  console.log('Source setup passed. Duplicate rejected, header-only and three-row profiles saved. Confirmed after reload. No relation instance writes.')
} finally {
  await browser?.close()
  if (server.exitCode == null) server.kill('SIGTERM')
}
