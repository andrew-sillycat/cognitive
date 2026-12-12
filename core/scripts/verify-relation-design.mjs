// Run from core. Vite must proxy the isolated SQLite demo with njcb_credit_dd_sample.
// VITE_PORT=5386 [PLAYWRIGHT_MODULE=...] [CHROMIUM_PATH=...] [RELATION_SCREENSHOTS=...] node scripts/verify-relation-design.mjs
import assert from 'node:assert/strict'
import { mkdir } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { join } from 'node:path'

assert.equal(process.env.VITE_PORT, '5386', 'Use the isolated demo on 127.0.0.1:5386 only')
const origin = 'http://127.0.0.1:5386'
const entry = origin + '/#/cognitive/ontology/design?category=relation'
const root = origin + '/api/cognitive/ontology-design'
const shots = process.env.RELATION_SCREENSHOTS
if (shots) await mkdir(shots, { recursive: true })

const relation = {
  key: 'declared_contract', label: '授信申报合同',
  source: 'Organization', target: 'BusinessContract', cardinality: 'M:N',
  forward_label: '申报合同', reverse_label: '申报企业',
  forward_api: 'declared_contracts', reverse_api: 'applicant_companies',
  mapping: { mode: 'join_table', dataset: 'credit_contracts', source_field: 'org_id', target_field: 'contract_id' },
  identity_props: ['case_no']
}
const rows = [
  'org_id,contract_id,case_no',
  'ent_org_01,ent_contract_01,C101',
  'ent_org_01,ent_contract_01,C101',
  'ent_org_01,ent_contract_01,C102',
  'ent_org_01,ent_contract_02,C103',
  'ent_org_02,ent_contract_01,C104',
  ',ent_contract_02,C105'
].join('\n')

const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const button = (scope, name) => scope.getByRole('button', { name, exact: true })
const field = (scope, name) => scope.getByLabel(name, { exact: true })
const dialog = page => page.getByRole('dialog')
const next = page => button(dialog(page), '下一步').click()
const heading = (page, name) => page.locator('.details').getByRole('heading', { name, exact: true }).waitFor()
const errors = []
const writes = []
let expected

async function shot(page, name) {
  assert.deepEqual(errors, [])
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), name + ' overflows viewport')
  if (!shots) return
  await page.getByText(/^共享草稿已保存/).first().waitFor({ state: 'hidden' })
  await page.screenshot({ path: join(shots, name + '.png'), animations: 'disabled' })
}

function checkDefinition(link, label) {
  for (const [key, value] of Object.entries({ ...relation, label })) assert.deepEqual(link[key], value, key)
  assert.equal(link.relation_properties.length, 1)
  const [property] = link.relation_properties
  assert.equal(property.name, 'case_no')
  assert.equal(property.type, 'string')
  assert.equal(property.required, true)
}

async function checkSample(page, identity) {
  const join = dialog(page).getByRole('region', { name: '关联表映射' })
  const paste = button(join, '粘贴样本')
  if (await paste.isVisible()) await paste.click()
  const sample = field(join, '粘贴关联表样本')
  if (identity) assert.equal(await sample.inputValue(), rows, 'Going back must preserve the pasted preview')
  else await sample.fill(rows)
  await join.getByText('缺键 1 行').waitFor()
  await join.getByText(identity ? '重复 1 行' : '重复 2 行').waitFor()
  if (identity) await join.getByText('同对不同身份 1 对').waitFor()
  const table = join.getByRole('region', { name: '样本逐行检查' })
  await table.getByRole('row', { name: /^3 .*与第 2 行重复/ }).waitFor()
  await table.getByRole('row', { name: /^7 .*缺少 org_id/ }).waitFor()
  const summary = join.locator('summary')
  assert.ok((await summary.innerText()).includes('3 对端点，' + (identity ? 4 : 3) + ' 条候选关系'))
  if (!(await join.locator('details[open]').count())) await summary.click()
  await join.getByRole('button', { name: /^正向 ·/ }).click()
  await join.getByText(/ent_org_01 → ent_contract_01、ent_contract_02/).waitFor()
  await join.getByRole('button', { name: /^反向 ·/ }).click()
  await join.getByText(/ent_contract_01 → ent_org_01、ent_org_02/).waitFor()
}

async function editTitle(page, label) {
  await button(page, '编辑关系').click()
  const form = dialog(page)
  await form.getByRole('heading', { name: '编辑关系' }).waitFor()
  await next(page)
  await next(page)
  assert.ok(await field(form, '唯一标识').isDisabled())
  assert.equal(await field(form, '关系名称').inputValue(), relation.label)
  assert.equal(await field(form, '正向 API').inputValue(), relation.forward_api)
  assert.equal(await field(form, '反向 API').inputValue(), relation.reverse_api)
  assert.equal(await field(form, '属性标识 1').inputValue(), 'case_no')
  assert.ok(await field(form, '身份 1').isChecked())
  assert.ok(await field(form, '必填 1').isChecked())
  await field(form, '关系名称').fill(label)
  await next(page)
}

try {
  const context = await browser.newContext({
    locale: 'zh-CN', reducedMotion: 'reduce', serviceWorkers: 'block', viewport: { width: 1440, height: 960 }
  })
  context.setDefaultTimeout(10000)
  context.on('page', page => page.on('pageerror', error => errors.push(error.message)))
  const read = async url => {
    const response = await context.request.get(url, { maxRedirects: 0 })
    assert.equal(response.status(), 200, url)
    return response.json()
  }

  // Let the demo server issue a fresh, anonymous cookie before either tab starts.
  assert.deepEqual(await context.cookies(), [])
  const initial = await read(root)
  const session = (await context.cookies(root)).find(c => c.name === 'cognitive_demo_session')
  assert.ok(session?.httpOnly && session.domain === '127.0.0.1', 'Expected isolated loopback demo session')
  assert.equal(initial.domain, 'njcb_corporate_credit_dd')
  assert.equal(initial.version, '2.1.0')
  assert.ok(initial.sample_model && initial.relation_design && initial.can_write && !initial.dirty)
  assert.equal(initial.revision, 0)
  assert.equal(initial.relations.length, 12)
  assert.ok(initial.relations.every(r => !r.cardinality && r.key !== relation.key))
  assert.equal(initial.relations.filter(r => r.readonly).length, 8)
  const published = origin + '/api/cognitive/scene-views'
  assert.equal((await read(published)).base, initial.base)

  // No stubbed replies. Allow only one deliberate draft operation per click.
  await context.routeWebSocket('**/*', socket => {
    if (new URL(socket.url()).origin === 'ws://127.0.0.1:5386') socket.connectToServer()
    else socket.close()
  })
  await context.route('**/*', async route => {
    const req = route.request()
    try {
      assert.equal(new URL(req.url()).origin, origin)
      if (req.method() === 'GET') return route.continue()
      const write = expected
      expected = undefined
      assert.ok(write, 'Unexpected ' + req.method() + ' ' + req.url())
      assert.ok(req.frame().page() === write.page, 'Unexpected editor')
      assert.equal(req.method(), write.method)
      assert.equal(req.url(), write.url)
      const headers = await req.allHeaders()
      assert.equal(headers.authorization, undefined)
      assert.ok(headers.cookie?.split('; ').includes(session.name + '=' + session.value))
      const body = req.postDataJSON()
      assert.equal(body.kind, 'relation')
      assert.equal(body.action, write.method === 'POST' ? 'create' : 'update')
      assert.equal(body.base, initial.base)
      assert.equal(body.revision, write.revision)
      checkDefinition(body, write.label)
      assert.doesNotMatch(req.postData(), /ent_org_|ent_contract_|C10[1-5]/, 'Sample must stay in the browser')
      writes.push(write.method)
      return route.continue()
    } catch (error) {
      errors.push(error.message)
      return route.abort()
    }
  })

  async function save(page, revision, label, status) {
    const method = revision ? 'PATCH' : 'POST'
    const url = root + '/relations' + (revision ? '/' + relation.key : '')
    expected = { page, method, url, revision, label }
    const [response] = await Promise.all([
      page.waitForResponse(r => r.url() === url && r.request().method() === method),
      button(dialog(page), '保存草稿').click()
    ])
    assert.deepEqual(errors, [])
    assert.equal(response.status(), status, method + ' ' + url)
    console.log(method, 'revision', revision, '→', status)
    if (status === 409) return
    const doc = await response.json()
    assert.equal(doc.base, initial.base)
    assert.equal(doc.revision, revision + 1)
    assert.ok(doc.dirty)
    checkDefinition(doc.relations.find(r => r.key === relation.key), label)
    await heading(page, label)
    await dialog(page).waitFor({ state: 'hidden' })
  }

  const page = await context.newPage()
  await page.goto(entry)
  const studio = page.locator('.studio')
  const items = studio.locator('.catalog .item')
  const details = studio.locator('.details')
  const search = field(studio, '搜索名称或标识')
  const byCard = field(studio, '按关系基数筛选')
  const byMethod = field(studio, '按建立方式筛选')
  const byState = field(studio, '按关系状态筛选')
  const pager = studio.getByRole('navigation', { name: '关系目录分页' })
  const keys = () => items.locator('.name code').allTextContents()
  await byCard.selectOption('unset')
  await field(pager, '每页条数').selectOption('10')
  assert.equal(await items.count(), 10)
  const first = await keys()
  await button(pager, '下一页').click()
  assert.equal(await items.count(), 2)
  assert.deepEqual([...first, ...await keys()].sort(), initial.relations.map(r => r.key).sort())
  await byState.selectOption('可编辑')
  assert.deepEqual((await keys()).sort(), initial.relations.filter(r => !r.readonly).map(r => r.key).sort())
  await byState.selectOption('只读')
  assert.equal(await items.count(), 8)
  await shot(page, '01-relation-catalog')
  await search.fill('融资增信担保')
  assert.deepEqual(await keys(), ['facility_mitigation'])
  await items.click()
  await heading(page, '融资增信担保')
  assert.equal(await button(details, '编辑关系').count(), 0)
  await details.getByText(/端点类型的数量不代表关系基数/).waitFor()
  await details.getByRole('heading', { name: '路径预览' }).waitFor()
  const path = details.locator('.route')
  assert.match(await path.innerText(), /抵质押物.*融资增信担保.*融资与债务项/s)
  await details.locator('.hop', { hasText: 'credit_obligation' }).waitFor()
  await button(details, '反向').click()
  assert.match(await path.innerText(), /融资与债务项.*融资增信担保.*抵质押物/s)
  await shot(page, '02-reverse-path')
  await button(studio, '← 返回关系列表').click()
  await button(studio, '清除筛选').click()
  await byCard.selectOption('M:N')
  await studio.getByText('没有匹配的定义。').waitFor()
  await button(studio, '清除筛选').click()

  const form = dialog(page)
  const input = name => field(form, name)
  await button(studio, '＋ 新建关系').click()
  await form.getByRole('heading', { name: '新建关系' }).waitFor()
  await form.getByRole('button', { name: /关联表/ }).click()
  await input('起点对象').selectOption(relation.source)
  await input('终点对象').selectOption(relation.target)
  assert.equal(await input('关系基数').inputValue(), relation.cardinality)
  await shot(page, '03-join-endpoints')
  await next(page)
  const mapping = form.getByRole('region', { name: '关联表映射' })
  await mapping.waitFor()
  await mapping.getByText('正在读取数据集目录…').waitFor({ state: 'hidden' })
  const manual = button(mapping, '手动输入')
  if (await manual.isVisible()) await manual.click()
  await input('数据集 ID').fill(relation.mapping.dataset)
  await mapping.getByLabel(/^起点 ID 列/).fill(relation.mapping.source_field)
  const targetColumn = mapping.getByLabel(/^终点 ID 列/)
  await targetColumn.fill(relation.mapping.source_field)
  await mapping.getByText(/须使用不同的列/).waitFor()
  assert.ok(await button(form, '下一步').isDisabled())
  await targetColumn.fill(relation.mapping.target_field)
  await checkSample(page, false)
  await next(page)

  await input('关系名称').fill(relation.label)
  await input('唯一标识').fill(relation.key)
  await input('正向名称').fill(relation.forward_label)
  await input('反向名称').fill(relation.reverse_label)
  await input('正向 API').fill(relation.forward_api)
  await input('反向 API').fill(relation.reverse_api)
  await button(form, '＋ 添加属性').click()
  await input('属性标识 1').fill('case_no')
  assert.ok(await input('身份 1').isDisabled())
  await input('必填 1').check()
  await input('身份 1').check()
  assert.ok(await input('必填 1').isDisabled())
  await shot(page, '04-relation-identity')
  await button(form, '上一步').click()
  await checkSample(page, true)
  await shot(page, '05-join-preview')
  await button(mapping, '仅看问题行').click()
  assert.deepEqual(await mapping.getByRole('rowheader').allTextContents(), ['3', '7'])
  await shot(page, '05-join-issues')
  await next(page)
  await next(page)
  await form.getByText(relation.label).first().waitFor()
  await shot(page, '06-relation-review')
  assert.deepEqual(writes, [])
  await save(page, 0, relation.label, 201)
  await page.waitForURL(/copilotRelation=declared_contract/)
  await page.reload()
  await heading(page, relation.label)
  for (const value of [relation.mapping.dataset, relation.mapping.source_field, relation.mapping.target_field,
    relation.forward_api, relation.reverse_api, '多对多 M:N', '必填 · 身份']) {
    await details.getByText(value, { exact: true }).waitFor()
  }
  assert.match(await path.innerText(), /企业\/机构主体.*申报合同.*业务合同/s)
  await shot(page, '07-relation-saved')
  await button(details, '反向').click()
  assert.match(await path.innerText(), /业务合同.*申报企业.*企业\/机构主体/s)
  await button(studio, '← 返回关系列表').click()
  await byCard.selectOption('M:N')
  assert.deepEqual(await keys(), [relation.key])
  await byMethod.selectOption('join_table')
  await byState.selectOption('可编辑')
  await search.fill(relation.reverse_api)
  assert.deepEqual(await keys(), [relation.key])
  await shot(page, '08-join-filter')
  await items.click()
  await heading(page, relation.label)

  // Two tabs share this disposable session. Neither observes the other's edits before saving.
  const second = await context.newPage()
  await second.goto(page.url())
  await heading(second, relation.label)
  const local = '拟申报的授信合同'
  const latest = '授信申请关联的合同'
  await editTitle(page, local)
  await editTitle(second, latest)
  await save(second, 1, latest, 200)
  await save(page, 1, local, 409)
  const review = form.getByRole('region', { name: '核对草稿修订' })
  await review.getByRole('alert').waitFor()
  assert.equal(await button(form, '保存草稿').count(), 0)
  await button(review, '核对最新修订').click()
  await review.getByText(/服务端 · 修订 2/).waitFor()
  await review.getByText(new RegExp(latest)).waitFor()
  await form.getByText(local).first().waitFor()
  await review.getByText(/此关系已被其他人修改/).waitFor()
  assert.equal(await form.getByRole('button', { name: /已核对|保存草稿/ }).count(), 0)
  await shot(page, '09-stale-draft')
  const result = await read(root)
  assert.equal(result.revision, 2)
  assert.equal(result.base, initial.base)
  checkDefinition(result.relations.find(r => r.key === relation.key), latest)
  assert.deepEqual(result.relations.filter(r => r.key !== relation.key), initial.relations)
  assert.equal((await read(published)).base, initial.base)
  const isolated = await browser.newContext()
  const independent = await isolated.request.get(root, { maxRedirects: 0 })
  assert.equal(independent.status(), 200)
  assert.deepEqual(await independent.json(), initial, 'A second session must see the unmodified sample')
  await isolated.close()
  assert.deepEqual(writes, ['POST', 'PATCH', 'PATCH'])
  assert.deepEqual(errors, [])
  console.log('Relation filters, paging, paths, join mapping, identity, draft reload and 409 protection passed.')
} catch (error) {
  if (errors.length) console.error(errors)
  throw error
} finally {
  await browser.close()
}
