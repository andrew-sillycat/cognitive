// Run from core. Vite must proxy the isolated Supabase demo with njcb_credit_dd_sample.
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
  source: 'Organization', target: 'BusinessContract', cardinality: 'M:N', direction: 'directed',
  forward_label: '申报合同', reverse_label: '申报企业',
  forward_api: 'declared_contracts', reverse_api: 'applicant_companies',
  mapping: { mode: 'join_table', dataset: 'credit_contracts', source_field: 'org_id', target_field: 'contract_id' },
  identity_props: ['case_no'], relation_properties: [{ name: 'case_no', type: 'string', required: true }]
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
const quantities = page => page.getByRole('group', { name: '按数量关系筛选' })
const filterQuantity = (page, code) => quantities(page).getByRole('button', { name: new RegExp('^' + code + ' ') }).click()
async function required(page, name) {
  const input = field(dialog(page), name)
  assert.equal(await input.inputValue(), '', name + ' must start empty')
  assert.ok(await input.evaluate(el => el.required && el.validity.valueMissing), name)
  await next(page)
  assert.ok(await input.evaluate(el => el === document.activeElement), 'Expected focus on ' + name)
}

async function shot(page, name) {
  assert.deepEqual(errors, [])
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), name + ' overflows viewport')
  if (!shots) return
  await page.getByText(/^共享草稿已保存/).first().waitFor({ state: 'hidden' })
  await page.screenshot({ path: join(shots, name + '.png'), animations: 'disabled' })
}

function checkDefinition(link, spec) {
  for (const [key, value] of Object.entries(spec)) assert.deepEqual(link[key], value, key)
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
  assert.equal(await field(form, '关系方向').inputValue(), relation.direction)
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

async function openDemo() {
  const writes = []
  let expected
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
  assert.ok(initial.sample_model && initial.relation_design && initial.relation_contract && initial.can_write && !initial.dirty)
  assert.equal(initial.revision, 0)
  assert.equal(initial.relations.length, 12)
  assert.ok(initial.relations.every(r => r.cardinality === 'M:N' && r.key !== relation.key &&
    r.direction === 'directed' && r.label.trim() && r.forward_label.trim() && r.reverse_label.trim()))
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
      checkDefinition(body, write.spec)
      assert.doesNotMatch(req.postData(), /ent_org_|ent_contract_|C10[1-5]/, 'Sample must stay in the browser')
      writes.push(write.method)
      return route.continue()
    } catch (error) {
      errors.push(error.message)
      return route.abort()
    }
  })

  async function save(page, revision, spec, status, policy = false) {
    const method = status === 201 ? 'POST' : 'PATCH'
    const url = root + '/relations' + (method === 'POST' ? '' : '/' + spec.key)
    expected = { page, method, url, revision, spec }
    const [response] = await Promise.all([
      page.waitForResponse(r => r.url() === url && r.request().method() === method),
      (policy ? button(page, '保存核验设置') : button(dialog(page), '保存草稿')).click()
    ])
    assert.deepEqual(errors, [])
    assert.equal(response.status(), status, method + ' ' + url)
    console.log(method, spec.key, 'revision', revision, '→', status)
    if (status === 409) return
    const doc = await response.json()
    assert.equal(doc.base, initial.base)
    assert.equal(doc.revision, revision + 1)
    assert.ok(doc.dirty)
    checkDefinition(doc.relations.find(r => r.key === spec.key), spec)
    await heading(page, spec.label)
    await dialog(page).waitFor({ state: 'hidden' })
  }

  return { context, initial, published, read, writes, save }
}

async function verifyJoin() {
  const { context, initial, read, writes, save, published } = await openDemo()
  const page = await context.newPage()
  await page.goto(entry)
  const studio = page.locator('.studio')
  const items = studio.locator('.catalog .item')
  const details = studio.locator('.details')
  const search = field(studio, '搜索名称或标识')
  const byMethod = field(studio, '按关联方式筛选')
  const byState = field(studio, '按关系状态筛选')
  const pager = studio.getByRole('navigation', { name: '关系目录分页' })
  const keys = () => items.locator('.name code').allTextContents()
  await quantities(page).waitFor()
  for (const name of ['1:1 一对一 0', '1:N 一对多 0', 'N:1 多对一 0', 'M:N 多对多 12']) {
    await button(quantities(page), name).waitFor()
  }
  await filterQuantity(page, 'M:N')
  assert.equal(await items.count(), 12)
  assert.deepEqual(await items.locator('.multiplicity').allTextContents(), Array(12).fill('M:N 多对多'))
  assert.doesNotMatch((await items.allInnerTexts()).join(' '), /未声明|待补基数|待补数量关系/)
  assert.ok(initial.relations.every(r => r.can_bind_source && r.source_check?.status === 'blocked'))
  assert.doesNotMatch(await studio.innerText(), /配置关联表|来源检查未通过|阻止发布|确认机制|普通关系/)
  assert.deepEqual(await items.locator('.method').allTextContents(), Array(12).fill('—'))
  await button(page, '变更检查').click()
  assert.equal(await studio.locator('.review-item').count(), 12)
  await button(page, '变更检查').click()
  await shot(page, '01-relation-catalog')
  assert.ok(initial.relation_axes && initial.relation_policy_enabled)
  await byMethod.selectOption('other')
  assert.equal(await items.count(), 12)
  assert.doesNotMatch(await items.first().innerText(), /直接关系|直接提供记录/)
  await search.fill('actual_control')
  assert.deepEqual(await keys(), ['actual_control'])
  await items.click()
  await heading(page, '实际控制')
  assert.doesNotMatch(await details.innerText(), /直接关系|普通关系|确认机制|仅人工认定/)
  await shot(page, '01-actual-control')
  await button(details, '证据与核验').click()
  await details.getByText('仅人工认定',{exact:true}).waitFor()
  assert.equal(await field(details, '确认机制').count(),0)
  await shot(page, '01-governance')
  await button(details, '数据来源').click()
  await button(details, '配置关联表').click()
  const setup = details.getByRole('form', { name: '配置多对多数据' })
  await setup.locator('summary',{hasText:'使用 CSV'}).click()
  assert.match(await setup.innerText(), /credit_code/)
  assert.match(await setup.innerText(), /id_hash/)
  assert.ok(await button(setup,'校验并保存来源').isDisabled())
  const download = page.waitForEvent('download')
  await button(setup, '下载 CSV 模板').click()
  const template = await download
  assert.equal(template.suggestedFilename(),'actual_control.csv')
  const { readFile } = await import('node:fs/promises')
  assert.equal((await readFile(await template.path(),'utf8')).trim(),'from_entity_id,to_entity_id,control_kind,control_basis,beneficial_bps')
  await setup.scrollIntoViewIfNeeded()
  await shot(page,'01-configure-source')
  await button(details, '收起配置').click()
  await button(studio, '← 返回关系列表').click()
  await search.fill('')
  await byMethod.selectOption('')
  await field(pager, '每页条数').selectOption('10')
  assert.equal(await items.count(), 10)
  const first = await keys()
  await button(pager, '下一页').click()
  assert.equal(await items.count(), 2)
  assert.deepEqual([...first, ...await keys()].sort(), initial.relations.map(r => r.key).sort())
  await byState.selectOption('草稿')
  assert.deepEqual(await keys(), [])
  await byState.selectOption('生效版本')
  assert.equal(await items.count(), 10)
  await field(pager, '每页条数').selectOption('20')
  await search.fill('融资增信担保')
  assert.deepEqual(await keys(), ['facility_mitigation'])
  await items.click()
  await heading(page, '融资增信担保')
  assert.equal(await button(details, '编辑关系').count(), 0)
  await details.getByText('M:N 多对多', { exact: true }).waitFor()
  await details.getByText(/每个起点对象可关联多个终点对象/).waitFor()
  assert.equal(await details.locator('.endpoint').first().getByRole('button').count(), 3)
  await button(details, '权限').click()
  await details.getByText(/联合类型/).waitFor()
  await button(details, '使用情况').click()
  await details.getByRole('heading', { name: '路径预览' }).waitFor()
  await shot(page, '02-polymorphic-detail')
  const path = details.locator('.route')
  assert.match(await path.innerText(), /抵质押物.*获增信的融资项.*融资与债务项/s)
  await details.locator('.hop', { hasText: 'credit_obligation' }).waitFor()
  await button(details, '反向').click()
  assert.match(await path.innerText(), /融资与债务项.*增信主体或押品.*抵质押物/s)
  await shot(page, '02-reverse-path')
  await button(studio, '← 返回关系列表').click()
  await button(studio, '清除筛选').click()
  await filterQuantity(page, '1:1')
  await studio.getByText('没有匹配的定义。').waitFor()

  const form = dialog(page)
  const input = name => field(form, name)
  await button(studio, '＋ 新建关系').click()
  await form.getByRole('heading', { name: '新建关系' }).waitFor()
  assert.ok(await button(form,'下一步').isDisabled())
  assert.deepEqual(await form.locator('.choices strong').allTextContents(),['对象外键','关联表','中间对象'])
  assert.equal(await form.locator('ol li').count(),4)
  await form.getByRole('button',{name:/^关联表/}).click()
  await shot(page,'03-methods')
  await next(page)
  await required(page, '起点对象')
  await input('起点对象').selectOption(relation.source)
  await required(page, '终点对象')
  await input('终点对象').selectOption(relation.target)
  await required(page, '关系方向')
  await input('关系方向').selectOption(relation.direction)
  assert.ok(await input('数量关系').isDisabled())
  assert.equal(await input('数量关系').inputValue(),'M:N')
  assert.equal(await input('确认机制').count(),0)
  await shot(page, '03-join-endpoints')
  const mapping = form.getByRole('region', { name: '关联表映射' })
  await mapping.waitFor()
  await mapping.getByText('正在读取数据集目录…').waitFor({ state: 'hidden' })
  const manual = button(mapping, '手动输入')
  if (await manual.isVisible()) await manual.click()
  await input('数据集 ID').fill(relation.mapping.dataset)
  await mapping.getByLabel(/^起点列/).fill(relation.mapping.source_field)
  const targetColumn = mapping.getByLabel(/^终点列/)
  await targetColumn.fill(relation.mapping.source_field)
  await mapping.getByText(/须使用不同的列/).waitFor()
  assert.ok(await button(form, '下一步').isDisabled())
  await targetColumn.fill(relation.mapping.target_field)
  await checkSample(page, false)
  await next(page)

  await required(page, '关系名称')
  await input('关系名称').fill(relation.label)
  await required(page, '唯一标识')
  await input('唯一标识').fill(relation.key)
  await required(page, '正向名称')
  await input('正向名称').fill(relation.forward_label)
  await required(page, '反向名称')
  await input('反向名称').fill('   ')
  await next(page)
  assert.ok(await input('反向名称').isVisible(), 'Blank names must not pass validation')
  await input('反向名称').fill(relation.reverse_label)
  assert.equal(await input('正向 API').inputValue(),'declaredContract')
  assert.equal(await input('反向 API').inputValue(),'declaredContractReverse')
  await input('正向 API').fill(relation.forward_api)
  await input('正向名称').fill('Assigned Contracts')
  assert.equal(await input('正向 API').inputValue(),relation.forward_api)
  await input('正向名称').fill(relation.forward_label)
  await input('反向 API').fill(relation.reverse_api)
  await form.locator('summary',{hasText:'关系属性与时间线'}).click()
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
  await form.getByText(/当前租户.*本体共享草稿/).waitFor()
  await form.getByText(relation.label).first().waitFor()
  await shot(page, '06-relation-review')
  assert.deepEqual(writes, [])
  await save(page, 0, relation, 201)
  await page.waitForURL(/copilotRelation=declared_contract/)
  await page.reload()
  await heading(page, relation.label)
  for (const value of [relation.forward_api, relation.reverse_api, 'M:N 多对多', '必填 · 身份']) {
    await details.getByText(value).first().waitFor()
  }
  await shot(page, '07-overview')
  await button(details, '数据来源').click()
  for (const value of [relation.mapping.dataset, relation.mapping.source_field, relation.mapping.target_field]) {
    await details.getByText(value,{exact:true}).waitFor()
  }
  await button(details,'使用情况').click()
  assert.match(await path.innerText(), /企业\/机构主体.*申报合同.*业务合同/s)
  await shot(page, '07-relation-saved')
  await button(details, '反向').click()
  assert.match(await path.innerText(), /业务合同.*申报企业.*企业\/机构主体/s)
  await button(studio, '← 返回关系列表').click()
  await filterQuantity(page, 'M:N')
  assert.equal(await items.count(), 13)
  await byMethod.selectOption('join_table')
  await byState.selectOption('草稿')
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
  await save(second, 1, { ...relation, label: latest }, 200)
  await save(page, 1, { ...relation, label: local }, 409)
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
  checkDefinition(result.relations.find(r => r.key === relation.key), { ...relation, label: latest })
  assert.deepEqual(result.relations.filter(r => r.key !== relation.key), initial.relations)
  assert.equal((await read(published)).base, initial.base)
  assert.deepEqual(writes, ['POST', 'PATCH', 'PATCH'])
  assert.deepEqual(errors, [])
  await context.close()
  return initial
}

async function checkLayout(page, name) {
  const clipped = await page.locator([
    '.cognitive-topbar', '.ontology-rail', '.studio', '.catalog', '.catalog-bar', '.item',
    '.details', '.relation-details section', '.hop', 'dialog[open]', 'dialog .body', 'dialog fieldset'
  ].join(',')).evaluateAll(elements => elements.flatMap(el => {
    const { left, right } = el.getBoundingClientRect()
    if (!el.clientWidth || (left >= -1 && right <= innerWidth + 1 && el.scrollWidth <= el.clientWidth + 1)) return []
    return [el.className || el.tagName]
  }))
  assert.deepEqual(clipped, [], name + ' horizontal clipping')
  await shot(page, name)
}

async function verifyMethods(base) {
  // A fresh cookie starts at revision zero even after the two-tab conflict above.
  const { context, initial, read, writes, save, published } = await openDemo()
  assert.deepEqual(initial, base)
  const page = await context.newPage()
  const form = dialog(page)
  const input = name => field(form, name)
  const details = page.locator('.details')
  const back = () => button(page, '← 返回关系列表').click()
  const role = initial.relations.find(r => r.key === 'governance_role')
  const direct = {
    key: 'contract_applicant', label: '合同申报企业', source: 'BusinessContract',
    target: 'Organization', cardinality: 'N:1', direction: 'directed',
    mapping: { mode: 'foreign_key', source_field: 'contract_no', target_field: 'credit_code' },
    forward_label: '申报企业', reverse_label: '已申报合同'
  }
  // This is a schema-only example for contracts and facilities that share an identifier.
  const foreign = {
    key: 'matching_facility', label: '同号融资契约', source: 'BusinessContract',
    target: 'CreditFacility', cardinality: 'N:1', direction: 'directed',
    forward_label: '同号融资', reverse_label: '同号合同',
    mapping: { mode: 'foreign_key', source_field: 'contract_no', target_field: 'facility_id' }
  }
  const bridge = {
    key: 'facility_via_contract', label: '通过合同关联融资', source: direct.target,
    target: foreign.target, cardinality: 'M:N', direction: 'directed',
    forward_label: '合同关联融资', reverse_label: '合同关联企业',
    mapping: { mode: 'backing_object', bridge_entity: direct.source, source_link: direct.key, target_link: foreign.key }
  }
  const begin = async (method, link) => {
    await button(page, '＋ 新建关系').click()
    const backing = method === '中间对象'
    await form.getByRole('button', { name: backing ? /^中间对象/ : /^对象外键/ }).click()
    await next(page)
    await input('起点对象').selectOption(link.source)
    await input('终点对象').selectOption(link.target)
    await input('关系方向').selectOption(link.direction)
    if (backing) assert.ok(await input('数量关系').isDisabled())
    else await input('数量关系').selectOption(link.cardinality)
    assert.equal(await input('数量关系').inputValue(), link.cardinality)
    if (!backing) assert.deepEqual(await input('数量关系').locator('option:enabled').allTextContents(),
      ['1:1 一对一', '1:N 一对多', 'N:1 多对一'])
  }
  const finish = async (link, revision) => {
    await next(page)
    await input('关系名称').fill(link.label)
    await input('唯一标识').fill(link.key)
    await input('正向名称').fill(link.forward_label)
    await input('反向名称').fill(link.reverse_label)
    await next(page)
    await save(page, revision, link, 201)
    await page.waitForURL(url => url.hash.includes('copilotRelation=' + link.key))
    await page.reload()
    await heading(page, link.label)
    checkDefinition((await read(root)).relations.find(r => r.key === link.key), link)
  }

  await page.setViewportSize({ width: 800, height: 940 })
  await page.goto(entry)
  await page.locator('.catalog .item').first().waitFor()
  const rail = page.locator('aside.ontology-rail')
  await rail.getByRole('link', { name: '关系类型' }).waitFor()
  assert.ok((await rail.boundingBox()).width > 100)
  assert.ok(await page.locator('.studio').evaluate(el =>
    el.getBoundingClientRect().left >= document.querySelector('aside.ontology-rail').getBoundingClientRect().right))
  await checkLayout(page, '10-sidebar-800')
  await button(page, '收起本体功能栏').click()
  await button(page, '展开本体功能栏').waitFor()
  assert.ok((await rail.boundingBox()).width < 100)
  await button(page, '展开本体功能栏').click()

  await page.setViewportSize({ width: 390, height: 844 })
  await button(page, '本体功能').waitFor()
  await button(page, '切换到夜间模式').click()
  await page.locator('html[data-theme="dark"]').waitFor()
  await checkLayout(page, '11-dark-catalog-390')
  await page.locator('.catalog .item', { hasText: role.key }).click()
  await heading(page, role.label)
  await button(page, '选择关联方式 →').click()
  await checkLayout(page, '12-dark-methods-390')
  await button(form,'取消').click()
  await button(page, '编辑关系').click()
  assert.equal(await input('数量关系').inputValue(), 'M:N')
  assert.equal(await input('关系方向').inputValue(), role.direction)
  await input('数量关系').selectOption('1:N')
  await checkLayout(page, '12-dark-wizard-390')
  await next(page)
  await form.locator('summary',{hasText:'关系属性与时间线'}).click()
  for (const [i, prop] of role.relation_properties.entries()) {
    assert.equal(await input('属性标识 ' + (i + 1)).inputValue(), prop.name)
  }
  await input('属性标识 3').scrollIntoViewIfNeeded()
  await checkLayout(page, '13-dark-properties-390')
  await next(page)
  const { key, label, source, target, direction, forward_label, reverse_label } = role
  await save(page, 0, { key, label, source, target, direction, forward_label, reverse_label, cardinality: '1:N' }, 200)
  await page.reload()
  await heading(page, role.label)
  await details.getByText('1:N 一对多', { exact: true }).waitFor()
  await page.locator('html[data-theme="dark"]').waitFor()
  await checkLayout(page, '14-dark-saved-390')
  const { can_bind_source, source_check, ...nonSourceFields } = role
  assert.ok(can_bind_source && source_check.status === 'blocked')
  const edited = { ...nonSourceFields, changed: true, cardinality: '1:N' }
  assert.deepEqual((await read(root)).relations.find(r => r.key === role.key), edited)
  await button(page, '切换到日间模式').click()
  await page.setViewportSize({ width: 1440, height: 960 })
  await back()

  // No bridge is possible until two distinct, correctly oriented N:1 relationships exist.
  await begin('中间对象', bridge)
  await form.getByText(/没有满足条件的中间对象/).waitFor()
  assert.equal(await input('中间对象').locator('option:enabled').count(), 0)
  await button(form, '取消').click()
  await begin('外键', direct)
  await input('起点字段').selectOption(direct.mapping.source_field)
  await finish(direct, 1)
  await details.getByRole('heading',{name:/关联方式.*对象外键/}).waitFor()
  await shot(page, '15-foreign-saved')
  await back()
  await begin('外键', foreign)
  assert.equal(await input('终点字段').inputValue(), foreign.mapping.target_field)
  await input('起点字段').selectOption('amount_fen')
  await next(page)
  await form.getByRole('alert').filter({ hasText: /类型相同/ }).waitFor()
  assert.deepEqual(writes, ['PATCH', 'POST'])
  await shot(page, '15-invalid-foreign-key')
  await input('起点字段').selectOption(foreign.mapping.source_field)
  await finish(foreign, 2)
  await button(details,'数据来源').click()
  await details.getByText('BusinessContract.contract_no', { exact: true }).waitFor()
  await details.getByText('CreditFacility.facility_id', { exact: true }).waitFor()
  await shot(page, '16-foreign-key')
  await back()
  await begin('中间对象', bridge)
  await input('中间对象').selectOption(bridge.mapping.bridge_entity)
  assert.deepEqual(await input('起点关系').locator('option:enabled').evaluateAll(opts => opts.map(o => o.value)), [direct.key])
  assert.deepEqual(await input('终点关系').locator('option:enabled').evaluateAll(opts => opts.map(o => o.value)), [foreign.key])
  await input('起点关系').selectOption(bridge.mapping.source_link)
  await input('终点关系').selectOption(bridge.mapping.target_link)
  await shot(page, '17-bridge-links')
  await finish(bridge, 3)
  await details.getByRole('heading',{name:/关联方式.*中间对象/}).waitFor()
  await button(details,'数据来源').click()
  await details.getByText(/中间对象和两条 N:1 关系有效/).waitFor()
  for (const leg of [direct, foreign]) await details.getByText(leg.key).waitFor()
  await shot(page, '18-bridge-saved')
  await back()
  const results = () => page.locator('.catalog .item code').allTextContents()
  await filterQuantity(page, '1:N')
  assert.deepEqual(await results(), [role.key])
  await filterQuantity(page, 'N:1')
  assert.deepEqual((await results()).sort(), [direct.key, foreign.key].sort())
  await filterQuantity(page, 'M:N')
  assert.deepEqual((await results()).sort(), [bridge.key, ...initial.relations.filter(r => r.key !== role.key).map(r => r.key)].sort())
  await field(page, '按关联方式筛选').selectOption('backing_object')
  assert.deepEqual(await results(), [bridge.key])
  await button(page, '清除筛选').click()
  await field(page, '按关联方式筛选').selectOption('foreign_key')
  assert.deepEqual((await results()).sort(), [direct.key, foreign.key].sort())
  await page.locator('.catalog .item').filter({ hasText: foreign.key }).click()
  await button(details,'权限').click()
  await details.getByText(/结构已锁定/).waitFor()
  assert.equal(await button(details, '删除').count(), 0)
  await button(details, '编辑关系').click()
  for (const name of ['起点对象', '终点对象', '关系方向', '数量关系']) assert.ok(await input(name).isDisabled())
  assert.ok(await input('起点字段').isDisabled())
  await next(page)
  assert.ok(await input('正向 API').isDisabled())
  assert.ok(await input('正向名称').isEnabled())
  await button(form, '取消').click()
  const final = await read(root)
  assert.equal(final.revision, 4)
  assert.equal(final.relations.length, initial.relations.length + 3)
  for (const link of [edited, direct, foreign, bridge]) {
    checkDefinition(final.relations.find(r => r.key === link.key), link)
  }
  assert.deepEqual(final.relations.filter(r => !r.changed), base.relations.filter(r => r.key !== role.key))
  assert.deepEqual(writes, ['PATCH', 'POST', 'POST', 'POST'])
  assert.equal((await read(published)).base, initial.base)
  assert.deepEqual(errors, [])
  await context.close()
}

async function verifyDirection(base) {
  // Use a third disposable session to exercise an undirected definition and an explicit edit.
  const { context, initial, writes, save, read, published } = await openDemo()
  assert.deepEqual(initial, base)
  const page = await context.newPage()
  const form = dialog(page)
  const input = name => field(form, name)
  const pair = { key: 'person_pair', label: '人员配对', source: 'NaturalPerson', target: 'NaturalPerson',
    direction: 'undirected', cardinality: '1:1', forward_label: '配对人', reverse_label: '配对人',
    mapping: { mode: 'foreign_key', source_field: 'id_hash', target_field: 'id_hash' } }
  await page.goto(entry)
  await button(page, '＋ 新建关系').click()
  await form.getByRole('button',{name:/^对象外键/}).click()
  await next(page)
  assert.equal(await input('关系方向').locator('option[value="bidirectional"]').count(), 0)
  await input('起点对象').selectOption(pair.source)
  await input('终点对象').selectOption(pair.target)
  await input('关系方向').selectOption(pair.direction)
  await input('数量关系').selectOption(pair.cardinality)
  await input('起点字段').selectOption('id_hash')
  await input('终点字段').selectOption('id_hash')
  await next(page)
  await input('关系名称').fill(pair.label)
  await input('唯一标识').fill(pair.key)
  await input('正向名称').fill(pair.forward_label)
  await input('反向名称').fill(pair.reverse_label)
  await next(page)
  await save(page, 0, pair, 201)
  await page.waitForURL(/copilotRelation=person_pair/)
  await page.reload()
  await heading(page, pair.label)
  const details = page.locator('.details')
  await details.getByText('1:1 一对一', { exact: true }).waitFor()
  await details.getByText('无向', { exact: true }).waitFor()
  assert.equal(await details.locator('.connector svg path').count(), 1)
  await shot(page, '19-undirected-pair')
  await button(page, '编辑关系').click()
  assert.equal(await input('关系方向').inputValue(), 'undirected')
  await input('关系方向').selectOption('directed')
  await next(page)
  assert.equal(await input('确认机制').count(),0)
  await input('正向名称').fill('受邀人')
  await input('反向名称').fill('邀请人')
  await next(page)
  const changed = { ...pair, direction: 'directed', forward_label: '受邀人', reverse_label: '邀请人' }
  await save(page, 1, changed, 200)
  await details.getByText('有向', { exact: true }).waitFor()
  assert.equal(await details.locator('.connector svg path').count(), 2)
  await button(details,'证据与核验').click()
  await field(details,'确认机制').selectOption('human_confirm')
  await shot(page,'20-governance')
  await save(page, 2, { key:pair.key, label:pair.label, adjudication_mode:'human_confirm' }, 200, true)
  await page.reload()
  await heading(page,pair.label)
  await button(details,'证据与核验').click()
  assert.equal(await field(details,'确认机制').inputValue(),'human_confirm')
  checkDefinition((await read(root)).relations.find(r=>r.key===pair.key),{...changed,adjudication_mode:'human_confirm'})
  await button(page, '← 返回关系列表').click()
  await filterQuantity(page, '1:1')
  await field(page,'按关联方式筛选').selectOption('foreign_key')
  assert.deepEqual(await page.locator('.catalog .item code').allTextContents(), [pair.key])
  assert.deepEqual(writes, ['POST', 'PATCH', 'PATCH'])
  assert.equal((await read(published)).base, initial.base)
  assert.deepEqual(errors, [])
  await context.close()
}

try {
  const base = await verifyJoin()
  await verifyMethods(base)
  await verifyDirection(base)
  console.log('Modeling, sources, policies, all four cardinalities, required fields, direction edits, locks, 409 protection, draft isolation and responsive layouts passed.')
} catch (error) {
  if (errors.length) console.error(errors)
  throw error
} finally {
  await browser.close()
}
