// Run from core against the isolated UI-02 Vite preview. All API replies are synthetic.
// VITE_PORT=5372 PLAYWRIGHT_MODULE=... CHROMIUM_PATH=... UI02_SHOTS=... node scripts/verify-ontology-crud.mjs
import assert from 'node:assert/strict'
import { mkdir } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { join } from 'node:path'

const port = process.env.VITE_PORT ?? '5372'
assert.equal(port, '5372', 'Only the isolated UI-02 preview on 127.0.0.1:5372 is allowed')
const origin = 'http://127.0.0.1:' + port
const root = '/api/cognitive/ontology-design'
const entry = origin + '/#/cognitive/ontology/design'
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const shots = process.env.UI02_SHOTS
if (shots) await mkdir(shots, { recursive: true })

const money = {
  key: 'Money', label: '多币种精确金额结构体', description: '同时保留原币种证面原文与精确到分的整数金额，严禁浮点近似',
  builtin: true, changed: false, references: [],
  fields: [
    { key: 'amount_fen', type: 'money_fen', required: true, description: '折算或原币精确金额（单位：分，int64）' },
    { key: 'currency', type: 'string', required: true, description: 'ISO 4217 币种代码（如 CNY/USD/HKD）' },
    { key: 'raw_text', type: 'string', required: false, description: '证面原始金额表述（如 5,000万元人民币）' }
  ]
}
const person = {
  key: 'Person', label: '负责人', description: '', changed: false, primary_keys: ['id'],
  data_source: 'staff_directory', properties: [
    { key: 'id', label: '员工编号', type: 'string', required: true, description: '', source_column: '工号' },
    { key: 'team', label: '部门', type: 'string', required: false, description: '', source_column: '所属部门' }
  ]
}
const draft = {
  domain: 'njcb_corporate_credit_dd', version: '1.0.0', object_wizard: true, sample_model: true,
  base: 'a8c70fe1'.repeat(8), can_write: true, revision: 7, dirty: false,
  entities: [person], relations: [], structs: [money],
  removed_entities: [], removed_relations: [], removed_structs: []
}
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const page = await browser.newPage({
  serviceWorkers: 'block', locale: 'zh-CN', reducedMotion: 'reduce', colorScheme: 'light',
  viewport: { width: 1366, height: 900 }
})
page.setDefaultTimeout(8000)
const errors = []
page.on('pageerror', error => errors.push(error.message))
let pending
let reads = 0
let writes = 0

// Require an explicit one-shot expectation for every mutation, including DELETE.
// Only local, non-API GETs can reach Vite. Never forward even an unknown API.
await page.context().route('**/*', async route => {
  const req = route.request()
  const url = new URL(req.url())
  const method = req.method()
  const path = url.pathname
  if (url.origin !== origin) return route.abort()
  if (method === 'GET') {
    if (!/^\/api(?:\/|$)/.test(path)) return route.continue()
    if (path === root) {
      reads++
      return route.fulfill({ json: draft })
    }
    if (!path.startsWith(root + '/')) return route.fulfill({ json: { items: [] } })
  }
  try {
    writes++
    assert.ok(draft.can_write && pending, 'Unexpected ' + method + ' ' + path)
    const { routeName, status, expected, apply } = pending
    pending = undefined
    assert.equal(method + ' ' + path + url.search, routeName)
    assert.match(req.headers()['content-type'], /^application\/json/)
    const body = req.postDataJSON()
    assert.equal(body.base, draft.base)
    assert.equal(body.revision, draft.revision)
    for (const [key, value] of Object.entries(expected)) assert.deepEqual(body[key], value, key)
    if (status === 422) {
      return route.fulfill({ status, json: { message: '本体设计校验失败: 标识与接口 EquipmentRecord 重名' } })
    }
    // A second editor saves immediately before the server checks the revision.
    if (status === 409) {
      apply()
      draft.revision++
    }
    if (body.base !== draft.base || body.revision !== draft.revision) {
      return route.fulfill({ status: 409, json: { message: '其他人已保存修改或切换了本体版本。请刷新并核对后重试。' } })
    }
    apply(body)
    draft.revision++
    draft.dirty = draft.entities.length > 1 || draft.relations.length > 0 || draft.structs.length > 1
    for (const s of draft.structs) {
      s.references = draft.entities.flatMap(e => e.properties.filter(p => p.struct_ref === s.key).map(p => '对象 ' + e.key + '.' + p.key))
    }
    return route.fulfill({ status, json: draft })
  } catch (error) {
    errors.push(error.message)
    return route.fulfill({ status: 500, json: { message: error.message } })
  }
})

const studio = page.locator('.studio')
const dialog = studio.getByRole('dialog')
const details = studio.locator('.details')
const button = (name, scope = studio) => scope.getByRole('button', { name, exact: true })
const input = name => dialog.getByLabel(name, { exact: true })
const absent = async locator => assert.equal(await locator.count(), 0, String(locator))
const disabled = async locator => assert.ok(await locator.isDisabled(), String(locator))
const heading = name => details.getByRole('heading', { name, exact: true }).waitFor()
const item = key => studio.locator('.catalog .item', { hasText: key })
const next = () => button('下一步', dialog).click()
const fillDefinition = async (name, label, key) => {
  await input(name + '名称').fill(label)
  await input('唯一标识').fill(key)
}
async function open(name, key) {
  await page.getByRole('navigation', { name: '本体功能' }).getByRole('link', { name, exact: true }).click()
  await item(key).click()
  await details.getByText(key, { exact: true }).first().waitFor()
}
async function shot(name) {
  assert.deepEqual(errors, [])
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), name + ' overflows viewport')
  if (shots) {
    await page.getByText(/^共享草稿已保存/).first().waitFor({ state: 'hidden' })
    await page.screenshot({ path: join(shots, name + '.png'), animations: 'disabled' })
  }
}
async function save(method, path, expected, apply, status = method === 'POST' ? 201 : 200) {
  const action = { POST: 'create', PATCH: 'update', DELETE: 'delete' }[method]
  const routeName = method + ' ' + root + path
  const revision = draft.revision
  pending = { routeName, status, expected: { action, ...expected }, apply }
  const name = method === 'DELETE' ? '确认删除' : path === '/entities' ? '保存到草稿' : '保存草稿'
  await button(name, dialog).click()
  await page.locator('.studio dialog[open] [role=alert], .studio:not(:has(dialog[open]))').first().waitFor()
  assert.deepEqual(errors, [])
  assert.equal(pending, undefined, 'Missing ' + routeName)
  assert.equal(draft.revision, revision + Number(status !== 422))
  if (status >= 400) await dialog.getByRole('alert').waitFor()
  else {
    await dialog.waitFor({ state: 'hidden' })
    await studio.locator('.status').getByText(String(draft.revision), { exact: true }).waitFor()
  }
  console.log(status, routeName, 'revision', revision)
}
async function checkMoney(scope, required) {
  const section = scope.getByRole('region', { name: 'Money 子字段', exact: true })
  await section.getByText(required ? /此属性必填/ : /此属性可选/).waitFor()
  assert.equal(await section.getByRole('listitem').count(), 3)
  for (const f of money.fields) {
    const row = section.getByRole('listitem').filter({ has: page.getByText(f.key, { exact: true }) })
    await row.getByText(f.type, { exact: true }).waitFor()
    await row.getByText(f.required ? '必填' : '可选', { exact: true }).waitFor()
  }
}

try {
  await page.goto(entry)
  await item(person.key).click()
  await heading(person.label)
  await absent(button('删除属性 team'))
  await button('编辑属性 team').click()
  await disabled(input('属性类型'))
  await dialog.getByText(/所属部门/).waitFor()
  await button('取消', dialog).click()
  await button('← 返回对象列表').click()

  await button('＋ 新建对象').click()
  await next()
  await next()
  await input('主键').selectOption('asset_no')
  await dialog.getByRole('alert').filter({ hasText: /主键重复.*第\s*1\s*条.*第\s*2\s*条.*押品权证号/ }).waitFor()
  await disabled(button('下一步', dialog))
  await shot('01-duplicate-key')
  await button('上一步', dialog).click()
  await button('上一步', dialog).click()
  assert.equal(writes, 0)

  await dialog.getByRole('button', { name: /暂不绑定来源/ }).click()
  await next()
  await input('对象名称').fill('设备')
  await input('类型标识').fill('EquipmentRecord')
  await next()
  await input('属性名称 1').fill('设备编号')
  await input('属性标识 1').fill('equipment_id')
  await input('属性名称 2').fill('设备名称')
  assert.equal(await input('主键').inputValue(), 'equipment_id')
  assert.equal(await input('标题属性').inputValue(), 'name')
  await disabled(input('必填 1'))
  await button('＋ 添加属性', dialog).click()
  await input('属性名称 3').fill('采购价')
  await input('属性标识 3').fill('purchase_price')
  await input('属性类型 3').selectOption('struct:Money')
  await checkMoney(dialog, false)
  await input('必填 3').check()
  await checkMoney(dialog, true)
  await shot('02-equipment-money')
  await next()
  const identity = {
    kind: 'entity', label: '设备', primary_key: 'equipment_id', primary_display: 'name',
    properties: [
      { key: 'equipment_id', label: '设备编号', type: 'string', required: true, description: '' },
      { key: 'name', label: '设备名称', type: 'string', required: false, description: '' },
      { key: 'purchase_price', label: '采购价', type: 'struct', struct_ref: 'Money', required: true, description: '' }
    ]
  }
  await save('POST', '/entities', { ...identity, key: 'EquipmentRecord' }, null, 422)
  await dialog.getByRole('alert').filter({ hasText: 'EquipmentRecord' }).waitFor()
  await shot('03-wizard-422')
  await button('上一步', dialog).click()
  await checkMoney(dialog, true)
  await button('上一步', dialog).click()
  assert.equal(await input('类型标识').inputValue(), 'EquipmentRecord')
  await input('类型标识').fill('Equipment')
  await next()
  await next()
  const entity = { kind: 'entity', key: 'Equipment' }
  await save('POST', '/entities', { ...identity, ...entity }, body => {
    assert.equal(body.data_source, undefined)
    draft.entities.unshift({
      key: body.key, label: body.label, description: body.description, changed: true,
      primary_keys: [body.primary_key], primary_display: body.primary_display, properties: body.properties
    })
  })
  const equipment = draft.entities[0]
  await heading('设备')
  assert.equal(await button('Money 子字段 · purchase_price').getAttribute('aria-expanded'), 'true')
  await checkMoney(details, true)
  await shot('03-equipment-saved')
  await absent(button('删除属性 equipment_id'))
  await absent(button('删除属性 name'))
  await button('编辑属性 equipment_id').click()
  for (const field of ['唯一标识', '属性类型', '属性必填']) await disabled(input(field))
  assert.ok(await input('属性必填').isChecked())
  await button('取消', dialog).click()

  await button('编辑属性 name').click()
  await disabled(input('属性类型'))
  await button('取消', dialog).click()
  await button('编辑对象').click()
  await disabled(input('唯一标识'))
  await input('对象名称').fill('生产设备')
  const update = { ...entity, label: '生产设备' }
  const entityPath = '/entities/Equipment'
  await save('PATCH', entityPath, update, () => { equipment.label = '设备（同事修订）' }, 409)
  assert.equal(await input('对象名称').inputValue(), update.label)
  await absent(button('保存草稿', dialog))
  const before = writes
  const previousReads = reads
  await button('核对最新修订', dialog).click()
  const confirm = button('已核对，使用修订 ' + draft.revision, dialog)
  await confirm.waitFor()
  assert.ok(reads > previousReads)
  await dialog.getByText(/设备（同事修订）/).first().waitFor()
  await shot('04-conflict-review')
  await confirm.click()
  assert.equal(await input('对象名称').inputValue(), update.label)
  assert.equal(writes, before, 'Comparing or accepting a revision must not save')
  await save('PATCH', entityPath, update, body => { equipment.label = body.label })
  await heading(update.label)

  const properties = entityPath + '/properties'
  const price = { kind: 'property', owner: equipment.key, key: 'repair_cost', type: 'struct', struct_ref: 'Money' }
  await button('＋ 新增属性').click()
  await fillDefinition('属性', '维修费', price.key)
  await input('属性类型').selectOption('struct:Money')
  await checkMoney(dialog, false)
  await input('属性类型').selectOption('struct')
  await absent(dialog.getByRole('region', { name: 'Money 子字段' }))
  await disabled(button('保存草稿', dialog))
  await input('引用结构体').selectOption('Money')
  await checkMoney(dialog, false)
  await input('属性必填').check()
  await checkMoney(dialog, true)
  await shot('05-property-money')
  function addProperty({ key, label, type, struct_ref, required, description }) {
    equipment.properties.push({ key, label, type, struct_ref, required, description })
  }
  await save('POST', properties, { ...price, label: '维修费', required: true }, addProperty)
  await checkMoney(details, true)
  await button('编辑属性 repair_cost').click()
  await disabled(input('属性类型'))
  await input('属性名称').fill('预计维修费')
  await input('属性必填').uncheck()
  await checkMoney(dialog, false)
  await save('PATCH', properties + '/repair_cost', { ...price, label: '预计维修费', required: false }, body => {
    Object.assign(equipment.properties.at(-1), { label: body.label, required: body.required })
  })
  await page.reload()
  await heading(update.label)
  await details.getByText('预计维修费', { exact: true }).waitFor()
  const toggle = button('Money 子字段 · repair_cost')
  await toggle.click()
  assert.equal(await toggle.getAttribute('aria-expanded'), 'true')
  await checkMoney(details, false)
  await shot('06-money-reloaded')
  await toggle.click()
  assert.equal(await toggle.getAttribute('aria-expanded'), 'false')
  await page.setViewportSize({ width: 390, height: 844 })
  await toggle.click()
  await checkMoney(details, false)
  const fields = details.getByRole('region', { name: 'Money 子字段' })
  const box = await fields.boundingBox()
  assert.ok(box.y >= 0 && box.y + box.height <= page.viewportSize().height + 1, 'Expanded fields must be in view on mobile')
  await shot('06-money-mobile')
  await page.setViewportSize({ width: 1366, height: 900 })
  await button('删除属性 repair_cost').click()
  await save('DELETE', properties + '/repair_cost', { kind: price.kind, key: price.key, owner: price.owner }, () => equipment.properties.pop())
  await absent(button('编辑属性 repair_cost'))

  // Neither of the old service versions can create a complete relation.
  const writesBeforeLink = writes
  await disabled(button('＋ 新建关系'))
  await details.getByText(/请升级本体服务后再新建关系/).waitFor()
  draft.relation_design = true
  await page.goto(entry + '?category=relation&add=relation')
  await studio.getByRole('heading', { name: '关系类型' }).waitFor()
  await disabled(button('＋ 新建关系'))
  await absent(dialog)
  assert.equal(writes, writesBeforeLink)

  draft.relation_contract = true
  await open('对象类型', equipment.key)
  await button('刷新').click()
  await heading(update.label)
  await button('＋ 新建关系').click()
  await dialog.getByRole('button',{name:/^对象外键/}).click()
  await next()
  assert.equal(await input('起点对象').inputValue(), equipment.key)
  await input('终点对象').selectOption('Person')
  await input('关系方向').selectOption('directed')
  await input('数量关系').selectOption('N:1')
  await input('起点字段').selectOption('equipment_id')
  assert.equal(await input('终点字段').inputValue(), 'id')
  await next()
  await fillDefinition('关系', '由员工负责', 'managed_by')
  await input('正向名称').fill('负责人')
  await input('反向名称').fill('负责设备')
  await next()
  const link = { kind: 'relation', key: 'managed_by', source: equipment.key, target: person.key }
  const names = { forward_label: '负责人', reverse_label: '负责设备' }
  await save('POST', '/relations', { ...link, ...names, direction: 'directed', label: '由员工负责', cardinality: 'N:1' }, body => {
    const { key, label, source, target, cardinality, direction, description, mapping } = body
    draft.relations.push({ key, label, source, target, cardinality, direction, description, mapping, ...names, changed: true, readonly: false })
  })
  await heading('由员工负责')

  // An imported bidirectional definition may be renamed without changing its direction.
  draft.relations[0].direction = 'bidirectional'
  await page.reload()
  await heading('由员工负责')
  await button('编辑关系').click()
  assert.equal(await input('关系方向').inputValue(), 'bidirectional')
  await next()
  await input('关系名称').fill('负责设备的员工')
  await next()
  await save('PATCH', '/relations/managed_by', { ...link, ...names, direction: 'bidirectional', label: '负责设备的员工' },
    body => { draft.relations[0].label = body.label })

  // The previous wizard understands labels and mappings but rejects direction.
  delete draft.relation_contract
  await page.reload()
  await heading('负责设备的员工')
  await button('编辑关系').click()
  await disabled(input('关系方向'))
  await next()
  await input('关系名称').fill('设备负责人')
  await next()
  await save('PATCH', '/relations/managed_by', { ...link, ...names, direction: undefined, label: '设备负责人' },
    body => { draft.relations[0].label = body.label })

  // The oldest editor sends only the original relation fields.
  delete draft.relation_design
  await page.reload()
  await heading('设备负责人')
  await button('编辑关系').click()
  await disabled(input('唯一标识'))
  await input('关系名称').fill('设备责任人')
  await input('数量关系').selectOption('1:1')
  await save('PATCH', '/relations/managed_by', { ...link, label: '设备责任人', cardinality: '1:1',
    direction: undefined, forward_label: undefined, reverse_label: undefined, mapping: undefined }, body => {
    Object.assign(draft.relations[0], { label: body.label, cardinality: body.cardinality })
  })
  await heading('设备责任人')
  await details.getByText('1:1 一对一', { exact: true }).waitFor()
  await shot('07-relation')
  await open('对象类型', equipment.key)
  await button('删除', details).click()
  await disabled(button('确认删除', dialog))
  await dialog.getByText(/同时移除 3 个属性/).waitFor()
  await dialog.getByText(/设备责任人|managed_by/).first().waitFor()
  await shot('08-dependency')
  await button('取消', dialog).click()
  await open('关系类型', link.key)
  await button('删除', details).click()
  await save('DELETE', '/relations/managed_by', { kind: link.kind, key: link.key }, () => draft.relations.pop())
  await absent(item(link.key))

  await open('结构体', 'Money')
  await details.getByText('内置结构体 · 只读').waitFor()
  await details.getByText('对象 Equipment.purchase_price', { exact: true }).waitFor()
  await absent(button('编辑结构体'))
  await absent(button('删除', details))
  await shot('08-money-builtin')
  await button('← 返回结构体列表').click()
  await button('＋ 新建结构体').click()
  await fillDefinition('结构体', '安装地址', 'SiteAddress')
  const field = dialog.locator('.field')
  await field.getByLabel('字段标识').fill('city')
  await field.getByRole('checkbox').check()
  const address = { kind: 'struct', key: 'SiteAddress', label: '安装地址' }
  const city = { key: 'city', type: 'string', required: true, description: '' }
  await save('POST', '/structs', { ...address, fields: [city] }, body => {
    draft.structs.unshift({ key: body.key, label: body.label, fields: body.fields, description: '', references: [], builtin: false, changed: true })
  })
  await heading('安装地址')

  // Fields are replaced as a whole, even when the only local edit was a description.
  assert.deepEqual(draft.structs[0].references, [])
  const district = { key: 'district', type: 'string', required: false, description: '所在区县' }
  const description = '设备首次安装时登记的地址'
  const previousWrites = writes
  await button('编辑结构体').click()
  await input('业务说明（选填）').fill(description)
  await save('PATCH', '/structs/SiteAddress', { ...address, description, fields: [city] }, () => {
    draft.structs[0].fields.push(district)
  }, 409)
  await button('核对最新修订', dialog).click()
  const review = dialog.getByRole('region', { name: '核对草稿修订' })
  await review.getByText(/district.*所在区县/).waitFor()
  await review.getByText(/新增 district.*整组覆盖最新字段/).waitFor()
  assert.equal(await input('业务说明（选填）').inputValue(), description)
  await absent(dialog.getByRole('button', { name: /已核对|保存草稿/ }))
  await shot('09-struct-conflict')
  await button('取消', dialog).click()
  await dialog.waitFor({ state: 'hidden' })
  await button('刷新').click()
  await details.getByText('district', { exact: true }).waitFor()
  assert.equal(writes, previousWrites + 1, 'A stale struct must not be resubmitted')
  assert.equal(draft.structs[0].description, '')

  await open('对象类型', equipment.key)
  await button('＋ 新增属性').click()
  await fillDefinition('属性', '安装地点', 'location')
  await input('属性类型').selectOption('struct')
  await input('引用结构体').selectOption(address.key)
  const location = { kind: 'property', owner: equipment.key, key: 'location' }
  await save('POST', properties, { ...location, label: '安装地点', type: 'struct', struct_ref: address.key, required: false }, addProperty)
  await open('结构体', address.key)
  await details.getByText('对象 Equipment.location').waitFor()
  await absent(button('删除', details))
  await button('编辑结构体').click()
  await button('＋ 新增字段', dialog).click()
  await disabled(field.first().getByLabel('字段标识'))
  for (const role of ['combobox', 'checkbox', 'button']) await disabled(field.first().getByRole(role))
  await field.last().getByLabel('字段标识').fill('street')
  await disabled(field.last().getByRole('checkbox'))
  await shot('09-referenced-struct')
  const street = { key: 'street', type: 'string', required: false, description: '' }
  await save('PATCH', '/structs/SiteAddress', { ...address, fields: [city, district, street] }, body => { draft.structs[0].fields = body.fields })
  await details.getByText('street', { exact: true }).waitFor()
  await open('对象类型', equipment.key)
  await button('删除属性 location').click()
  await save('DELETE', properties + '/location', location, () => equipment.properties.pop())
  await open('结构体', address.key)
  await button('删除', details).click()
  await save('DELETE', '/structs/SiteAddress', { kind: address.kind, key: address.key }, () => draft.structs.shift())
  await absent(item(address.key))

  draft.can_write = false
  await page.reload()
  await studio.getByText('只读', { exact: true }).waitFor()
  await page.goto(entry + '?category=entity&copilotEntity=Equipment&edit=entity')
  await heading(update.label)
  await studio.getByText('只读', { exact: true }).waitFor()
  await absent(dialog)
  await absent(studio.getByRole('button', { name: /新建|新增|编辑|删除|导出|重置/ }))
  await button('Money 子字段 · purchase_price').click()
  await checkMoney(details, true)
  await shot('10-read-only')
  draft.can_write = true
  await page.reload()
  await heading(update.label)
  await button('删除', details).click()
  await dialog.getByText('查看属性', { exact: true }).click()
  await dialog.getByText(/采购价.*purchase_price/).waitFor()
  await shot('11-delete-equipment')
  await save('DELETE', entityPath, entity, () => draft.entities.shift())
  await item(person.key).waitFor()
  await absent(item(entity.key))
  assert.deepEqual(draft.entities, [person])
  assert.equal(draft.dirty, false)
  assert.deepEqual(money.references, [])
  assert.deepEqual(errors, [])
  console.log('PASS UI-02:', reads, 'mock reads,', writes, 'mock writes including 409/422, zero live API calls')
} catch (error) {
  console.error({ url: page.url(), errors, body: (await studio.innerText({ timeout: 1500 }).catch(() => '')).slice(-600) })
  if (shots) await page.screenshot({ path: join(shots, 'failure.png'), animations: 'disabled' })
  throw error
} finally {
  await browser.close()
}
