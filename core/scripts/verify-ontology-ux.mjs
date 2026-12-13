// Run against a local Vite server. All API calls use in-memory fixtures.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'

const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const baseUrl = 'http://127.0.0.1:' + (process.env.VITE_PORT || '5175') + '/#/cognitive/'
const model = { domain: 'maintenance', version: '1.0', base: 'a'.repeat(64), can_write: true }
const paths = ['asset_id', 'installation.city', 'shipping.city']
const fields = paths.map((path, i) => ({
  path, label: i ? '城市' : '编号', group: i ? 'Address' : undefined, type: 'string', required: !i
}))
const views = ['安装记录', '设备配送'].map((name, i) => ({
  id: 'view' + i, name, entity: 'Equipment', fields: paths, revision: 3,
  published_revision: 3, published_name: name, published_fields: paths
}))
const catalog = { ...model, entities: [{ key: 'Equipment', label: '设备', fields }], views }
const design = {
  ...model, revision: 7, dirty: true, object_wizard: true,
  entities: [{ key: 'Equipment', label: '设备', primary_keys: ['asset_id'], properties: [], changed: true }],
  structs: [{ key: 'Address', label: '地址', fields: [], references: ['Equipment.installation'] }],
  relations: [], removed_entities: [], removed_relations: [], removed_structs: []
}
let records = ['E1', 'E2']
let recordReads = 0
let forbidden = false
let missingModel = false
let conflict = true
const resets = []
const changes = []
const questions = []
const errors = []
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
try {
  const page = await browser.newPage({ locale: 'zh-CN', reducedMotion: 'reduce', viewport: { width: 1440, height: 920 } })
  page.setDefaultTimeout(8000)
  page.on('pageerror', err => errors.push(err.message))
  await page.route(url => url.pathname.startsWith('/api/'), route => {
    const req = route.request()
    const path = new URL(req.url()).pathname
    const reply = (json, status = 200) => route.fulfill({ json, status })
    if (path.endsWith('/scene-views')) {
      if (req.method() === 'GET') return reply(catalog)
      const command = req.postDataJSON()
      changes.push(command)
      const view = catalog.views.find(item => item.id === command.id)
      if (!view || command.revision !== view.revision || command.base !== catalog.base) return reply({}, 409)
      if (command.action === 'delete') catalog.views = catalog.views.filter(item => item.id !== view.id)
      else {
        view.fields = command.fields
        view.revision++
        if (command.action === 'publish') {
          view.published_fields = view.fields
          view.published_revision = view.revision
        }
      }
      return reply({ ...catalog, changed_id: command.id })
    }
    if (path.endsWith('/records')) {
      recordReads++
      if (forbidden) return reply({ message: '无权读取记录' }, 403)
      return reply({ sample: false, records: records.map(id => ({ id, label: '设备', values: { asset_id: id } })) })
    }
    if (path.endsWith('/ontology-design')) return missingModel ? reply({}, 404) : reply(design)
    if (path.endsWith('/ontology-design/reset')) {
      resets.push(req.postDataJSON())
      if (conflict) return reply({ message: '共享草稿已更新' }, 409)
      return reply({ ...design, dirty: false, revision: 8 })
    }
    if (path.endsWith('/copilot/conversations') && req.method() === 'POST') {
      questions.push(req.postDataJSON().context)
      return reply({ code: 'view_changed', message: '请刷新场景后重新核对' }, 409)
    }
    if (req.method() !== 'GET') errors.push('Unexpected write ' + path)
    return reply({})
  })
  const button = name => page.getByRole('button', { name, exact: true })
  const refresh = () => button('刷新').click()
  const record = page.locator('#scene-record')
  const entries = page.locator('.scenes .entry')
  const heading = text => page.getByRole('heading', { name: text, exact: true }).waitFor()
  await page.goto(baseUrl + 'scene-views')
  await record.selectOption('E2')
  await entries.nth(1).click()
  assert.equal(await record.inputValue(), 'E2')
  const groups = () => page.locator('.divider').evaluateAll(rows => rows.map(row => row.firstChild.textContent.trim()))
  assert.deepEqual(await groups(), ['基础属性', 'installation · Address', 'shipping · Address'])
  await button('编辑视图').click()
  await page.locator('.choice input').last().uncheck()
  await page.getByText(/移除 1 个字段/).click()
  await page.locator('.impact code', { hasText: 'shipping.city' }).waitFor()
  // A refused switch must leave the user on the edited view, with the draft intact.
  await button('切换应用').click()
  page.once('dialog', dialog => dialog.dismiss())
  await page.getByRole('navigation', { name: '应用' }).getByRole('link', { name: '本体管理' }).click()
  await page.keyboard.press('Escape')
  await page.locator('#current-app', { hasText: '场景视图' }).waitFor()
  assert.equal(await page.locator('.choice input').last().isChecked(), false)
  assert.equal(changes.length, 0)
  page.once('dialog', dialog => dialog.accept())
  await button('取消').click()
  assert.equal(await record.inputValue(), 'E2')

  await button('编辑视图').click()
  await page.locator('.choice input').last().uncheck()
  await button('保存草稿').click()
  await button('发布草稿').waitFor()
  assert.equal(await record.inputValue(), 'E2')
  assert.deepEqual(await groups(), ['基础属性', 'installation · Address', 'shipping · Address'])
  await button('发布草稿').click()
  await page.getByText('已发布 · v5').waitFor()
  assert.equal(await record.inputValue(), 'E2')
  assert.deepEqual(await groups(), ['基础属性', 'installation · Address'])

  records = ['E1']
  await refresh()
  await page.locator('#scene-record option[disabled]').waitFor({ state: 'attached' })
  assert.equal(await record.inputValue(), '')
  assert.equal(await button('请 AIP 核对').count(), 0)
  await record.selectOption('E1')
  await button('请 AIP 核对').click()
  await page.getByText(/当前视图或记录引用已失效/).waitFor()
  assert.deepEqual(questions, [{ kind: 'scene_view', id: 'view1', revision: 5, record_id: 'E1', base: model.base }])
  assert.equal(await page.locator('#global-copilot .context').count(), 0)
  await button('收起全局助手').click()

  const reads = recordReads
  catalog.views = [views[0]]
  await refresh()
  await heading('原视图已不可用')
  await refresh()
  await entries.first().click()
  await record.waitFor()
  assert.equal(recordReads, reads + 1)
  catalog.base = model.base.slice(0, -1) + 'b'
  await refresh()
  await heading('生效本体已切换，原视图引用已解除')
  assert.equal(await entries.evaluateAll(items => items.some(i => i.ariaPressed === 'true')), false)
  assert.equal(recordReads, reads + 1)
  await entries.first().click()
  await record.waitFor()
  await page.getByText('查看结构体草稿').first().click()
  await page.getByText(/生效本体已切换，请在当前目录/).waitFor()
  assert.equal(await page.locator('.details').count(), 0)
  await page.locator('.catalog .item').first().click()
  await heading('地址')
  await button('← 返回结构体列表').click()
  await page.getByRole('navigation', { name: '本体功能', exact: true }).getByRole('link', { name: '对象类型', exact: true }).click()
  await page.waitForURL(/category=entity/)
  await page.locator('.catalog .item').first().click()
  await heading('设备')
  await page.locator('#global-copilot .context', { hasText: '草稿实体 Equipment' }).waitFor({ state: 'attached' })
  await page.getByText(/查看改动/).click()
  await button('重置共享草稿').click()
  await page.getByText(/当前租户所有协作者/).waitFor()
  await button('取消').click()
  assert.equal(resets.length, 0)
  await button('重置共享草稿').click()
  await button('确认重置').click()
  await page.getByText('共享草稿已更新').waitFor()
  assert.equal(await button('确认重置').count(), 0)
  await button('取消').click()
  conflict = false
  await button('重置共享草稿').click()
  await button('确认重置').click()
  await page.locator('.studio .status b', { hasText: '8' }).waitFor()
  assert.deepEqual(resets, Array(2).fill({ action: 'reset', base: model.base, revision: 7 }))
  design.base = catalog.base
  await refresh()
  await page.getByText(/生效本体已切换，请在当前目录/).waitFor()
  assert.equal(await page.locator('.details').count(), 0)
  assert.equal(await page.locator('#global-copilot .context').count(), 0)
  await page.locator('.catalog .item').first().click()
  missingModel = true
  await refresh()
  await page.getByText(/未找到生效本体/).waitFor()
  assert.equal(await button('＋ 新建对象').count(), 0)
  assert.equal(await page.locator('#global-copilot .context').count(), 0)
  missingModel = false
  design.entities = []
  await page.goto(baseUrl + 'ontology/design')
  await refresh()
  await page.getByText(/暂无对象类型/).waitFor()
  await button('＋ 新建对象').click()
  await button('下一步').click()
  assert.equal(await page.getByLabel('类型标识', { exact: true }).getAttribute('placeholder'), 'Equipment')
  await button('取消').click()
  await page.setViewportSize({ width: 390, height: 844 })
  records = []
  await page.goto(baseUrl + 'scene-views')
  await page.getByText(/暂无可用记录/).waitFor()
  assert.equal(await page.locator('.scenes .model').isVisible(), true)
  assert.equal(await button('请 AIP 核对').count(), 0)
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true)
  forbidden = true
  await refresh()
  await page.getByText('无权读取记录').waitFor()
  assert.equal(await entries.count(), 0)
  assert.equal(await button('编辑视图').count(), 0)
  forbidden = false
  catalog.views = views
  await refresh()
  await entries.first().click()
  await button('删除').waitFor()
  page.once('dialog', dialog => dialog.accept())
  await button('删除').click()
  await heading('视图已删除')
  assert.equal(await entries.count(), 1)
  assert.equal(await button('编辑视图').count(), 0)
  assert.deepEqual(changes.map(({ action, id, revision }) => [action, id, revision]),
    [['save', 'view1', 3], ['publish', 'view1', 4], ['delete', 'view0', 3]])
  assert.deepEqual(errors, [])
  console.log('Ontology UX checks passed with simulated API responses.')
} finally {
  await browser.close()
}
