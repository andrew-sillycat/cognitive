// Run against the local mock-auth Vite preview. All API responses are synthetic.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { join } from 'node:path'

const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const port = process.env.VITE_PORT || '5374'
assert.equal(port, '5374', 'Use the isolated UI-04 preview on port 5374')
const origin = 'http://127.0.0.1:' + port
const design = origin + '/#/cognitive/scene-views'
const base = 'a'.repeat(64)
const fields = [
  ['model', '设备型号'], ['status', '设备状态', 'enum'], ['alerts', '未处理告警数', 'integer'],
  ['shutdown', '需要停机', 'boolean'], ['next_service', '下次保养', 'date'],
  ['installation.site', '位置', 'string', 'Location'], ['delivery.site', '位置', 'string', 'Location'],
  ['quote', '内部维修报价', 'money_fen']
].map(([path, label, type = 'string', group]) => ({ path, label, type, group, required: path === 'model' }))
const view = {
  id: 'maintenance', entity: 'Equipment', name: '设备维修预算草稿', fields: ['quote', 'model'], revision: 4,
  published_name: '设备维护台账', published_fields: fields.slice(0, -1).map(f => f.path), published_revision: 3
}
const catalog = {
  base, domain: 'equipment_service', version: '1.0', can_write: true, views: [view],
  entities: [{ key: view.entity, label: '生产设备', fields }]
}
const records = [
  ['EQ-101', '循环冷却泵', 'CP-80A', '运行正常', 0, false, null, '一车间 · 泵房', '东区收货台'],
  ['EQ-102', '螺杆空压机', 'AC-75V', '待检修', 2, true, '2026-12-16', '动力站 · 2 号机位', '北区卸货口'],
  ['EQ-103', '数控车床', 'CK-6150', '运行正常', 0, false, '2026-12-28', '二车间 · A 区', '西区收货台'],
  ['EQ-104', '冷冻干燥机', 'FD-22', '保养中', 1, true, null, '动力站 · 3 号机位', '北区卸货口'],
  ['EQ-105', '真空包装机', 'VP-600', '运行正常', 0, false, '2027-01-10', '三车间 · 包装线', '南区收货台']
].map(([id, label, model, status, alerts, shutdown, next_service, site, delivery]) => {
  const no = id.slice(-3)
  return {
    id, label, values: { model, status, alerts, shutdown, next_service, 'installation.site': site, 'delivery.site': delivery },
    evidence: {
      model: '铭牌照片 · P-' + no, status: '巡检记录 · XJ-' + no, alerts: '监控平台 · ' + id,
      shutdown: '值班日志 · 第 ' + no + ' 页', ...(next_service && { next_service: '维保计划 · BY-' + no }),
      'installation.site': '安装验收单 · AZ-' + no, 'delivery.site': '签收回执 · QS-' + no
    }
  }
})

let stamp
const url = (id, revision = 3) => design + '/run/' + view.id + '?base=' + base + '&revision=' + revision + '&stamp=' + stamp + (id ? '&record=' + id : '')
const root = '/api/cognitive/scene-views'
const assistant = '/api/copilot/conversations'
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
try {
  const page = await browser.newPage({
    viewport: { width: 1366, height: 900 }, reducedMotion: 'reduce', colorScheme: 'light', locale: 'zh-CN', serviceWorkers: 'block'
  })
  page.setDefaultTimeout(10000)
  const errors = [], questions = [], references = []
  let status = 200, rows = records, denyAssistant = false
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => {
    Object.defineProperty(navigator, 'clipboard', { value: { async writeText(text) { window.copied = text } } })
    window.addEventListener('cognitive:ask-view', e => { window.reference = e.detail })
  })
  await page.route('**/*', route => {
    const req = route.request()
    const { origin: host, pathname, search } = new URL(req.url())
    if (host !== origin) return route.abort()
    if (req.method() === 'GET') {
      if (!pathname.startsWith('/api/')) return route.continue()
      if (pathname === root) return route.fulfill({ json: catalog })
      if (pathname === root + '/' + view.id + '/records') {
        references.push(search)
        return route.fulfill({ status, json: status === 200 ? { sample: true, records: rows } : { message: '无法读取' } })
      }
      if (pathname === assistant) return route.fulfill({ json: { model_available: false, scene_model_available: false, conversations: [] } })
    }
    if (req.method() === 'POST' && pathname === assistant) {
      if (denyAssistant) return route.fulfill({ status: 403, json: { message: '当前权限已失效' } })
      const payload = req.postDataJSON()
      questions.push(payload)
      const { message, context } = payload
      const created_at = '2026-12-12T08:00:00Z'
      const scene = { view_name: view.published_name, record_label: records[1].label, findings: [], facts: [] }
      return route.fulfill({ json: { id: 'demo', title: message, updated_at: created_at,
        turns: [{ id: '1', message, context, source: 'scene', answer: '', scene, created_at }] } })
    }
    errors.push(req.method() + ' ' + pathname)
    return route.abort()
  })

  const run = page.getByRole('region', { name: '已发布业务视图' })
  const detail = run.getByRole('article')
  const list = run.getByRole('navigation', { name: '选择记录' })
  const button = name => page.getByRole('button', { name, exact: true })
  const select = record => list.getByRole('link').filter({ hasText: record.id }).click()
  const checkRecord = async record => {
    await detail.getByRole('heading', { name: record.label }).waitFor()
    assert.equal(page.url(), url(record.id))
    const lines = detail.locator('tbody tr:has(td)')
    assert.deepEqual(await lines.locator('th code').allTextContents(), view.published_fields)
    assert.deepEqual(await lines.locator('td:first-of-type').allTextContents(), record === records[0]
      ? ['CP-80A', '运行正常', '0', '否', '未提供', '一车间 · 泵房', '东区收货台']
      : ['AC-75V', '待检修', '2', '是', '2026-12-16', '动力站 · 2 号机位', '北区卸货口'])
    assert.deepEqual(await lines.locator('td:last-child').allTextContents(), view.published_fields.map(p => record.evidence[p] || '暂无证据'))
    assert.doesNotMatch(await run.innerText(), /设备维修预算草稿|内部维修报价|quote|编辑视图|保存草稿|新建视图|发布草稿|删除/)
    assert.equal(await run.locator('input:not([type=search]), select:not(.pager select), textarea, [contenteditable=true]').count(), 0)
  }
  const shot = async name => {
    await page.mouse.move(0, 0)
    await page.evaluate(() => document.fonts.ready)
    assert.ok(await run.evaluate(el => el.scrollWidth <= el.clientWidth && document.documentElement.scrollWidth <= innerWidth), name + ' overflow')
    if (process.env.UI04_SHOTS) await page.screenshot({
      path: join(process.env.UI04_SHOTS, name + '.png'), animations: 'disabled', fullPage: true
    })
  }

  await page.goto(design)
  await page.getByRole('button', { name: /设备维修预算草稿/ }).waitFor()
  await page.getByRole('link', { name: '打开发布版' }).click()
  await run.getByRole('heading', { name: view.published_name }).waitFor()
  stamp = new URLSearchParams(new URL(page.url()).hash.split('?')[1]).get('stamp')
  assert.match(stamp, /^[a-f0-9]{32}[.][a-f0-9]{32}$/)
  await run.getByText('已发布 · v3', { exact: true }).waitFor()
  await run.getByText('合成示例').waitFor()
  assert.equal(await list.getByRole('link').count(), 5)
  await select(records[0])
  await checkRecord(records[0])
  await shot('published-desktop')
  const search = run.getByRole('searchbox')
  for (const term of ['空压机', 'eq-102']) {
    await search.fill(term)
    assert.deepEqual(await list.locator('code').allTextContents(), ['EQ-102'])
  }
  await search.fill('不存在')
  await button('清除搜索').click()
  assert.equal(await list.getByRole('link').count(), 5)
  await select(records[1])
  await checkRecord(records[1])
  await button('切换到夜间模式').click()
  await page.locator('html[data-theme=dark]').waitFor()
  await shot('published-dark')
  await button('切换到日间模式').click()
  await button('复制记录链接').click()
  await page.waitForFunction(expected => window.copied === expected, url('EQ-102'))
  await page.reload()
  await checkRecord(records[1])
  await button('请 AIP 核对').click()
  const copilot = page.locator('#global-copilot')
  await copilot.getByRole('heading', { name: view.published_name }).waitFor()
  const message = '列出当前视图中需要核对的事项和证据。'
  assert.deepEqual(await page.evaluate(() => window.reference), { base, viewId: view.id, revision: 3, recordId: 'EQ-102', question: message })
  assert.deepEqual(questions, [{ message, context: { kind: 'scene_view', id: view.id, base, revision: 3, record_id: 'EQ-102' } }])
  await select(records[0])
  await copilot.getByText('解除引用').waitFor({ state: 'hidden' })
  await button('收起全局助手').click()
  denyAssistant = true
  await button('请 AIP 核对').click()
  await run.getByText('当前引用已失效，请刷新后重新选择。').waitFor()
  assert.equal(await run.locator('nav, table').count(), 0)
  assert.doesNotMatch(await run.innerText(), /循环冷却泵|EQ-101|复制记录链接/)
  await button('收起全局助手').click()
  denyAssistant = false
  await button('刷新').click()
  await checkRecord(records[0])

  await page.goto(url('EQ-999'))
  await detail.getByText('这条记录不可用').waitFor()
  assert.equal(await run.locator('table, nav [aria-current=page]').count(), 0)
  await page.goto(url('EQ-101').replace(base, 'b'.repeat(64)))
  await run.getByText('生效本体已切换，请获取新模型的发布链接。').waitFor()
  await page.goto(url('EQ-101') + '&record=EQ-102')
  await run.getByText('业务链接不完整，请获取完整的发布链接。').waitFor()
  const before = references.length
  await page.goto(url('EQ-101').replace(stamp, '0'.repeat(32) + stamp.slice(32)))
  await run.getByText('此链接不属于当前组织，请核对登录身份。').waitFor()
  await page.goto(url('EQ-101').replace(stamp, stamp.slice(0, 33) + '0'.repeat(32)))
  await run.getByText('发布字段与链接不一致，请获取新的发布链接。').waitFor()
  assert.equal(references.length, before)
  await page.goto(url('EQ-102', 2))
  await run.getByText('此链接中的发布版本已失效。').waitFor()
  assert.equal(references.length, before)
  assert.equal(page.url(), url('EQ-102', 2))
  await shot('published-expired')
  await button('查看当前发布版 v3').click()
  await detail.getByText('选择一条记录').waitFor()
  assert.equal(page.url(), url())
  await select(records[1])
  status = 403
  await button('刷新').click()
  await run.getByText('当前账号无权查看此视图。').waitFor()
  assert.doesNotMatch(await run.innerText(), /空压机|AC-75V|EQ-102/)
  status = 409
  await button('刷新').click()
  await run.getByText('发布版本已变更，请刷新后核对版本。').waitFor()
  assert.equal(page.url(), url('EQ-102'))
  status = 200
  rows = []
  await button('刷新').click()
  await run.getByText('暂无可查看的记录').waitFor()
  assert.equal(await run.locator('table').count(), 0)

  rows = records
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(url())
  await page.reload()
  await list.waitFor()
  await shot('published-mobile-list')
  await select(records[1])
  await checkRecord(records[1])
  await list.waitFor({ state: 'hidden' })
  await shot('published-mobile')
  await run.getByRole('link', { name: /返回记录列表/ }).click()
  await list.waitFor()
  await button('复制视图链接').click()
  await page.waitForFunction(expected => window.copied === expected, url())
  const nextPage = async (scope, steps = 1) => {
    for (let step = 0; step < steps; step++) await scope.locator('.pager-nav button').last().click()
  }
  const extra = Array.from({ length: 16 }, (_, i) => ({
    path: 'audit.field' + i, label: '核验项 ' + i, type: 'string', required: false
  }))
  fields.push(...extra)
  view.published_fields.push(...extra.map(f => f.path))
  catalog.views.push(...Array.from({ length: 20 }, (_, i) => ({
    ...view, name: '草稿 ' + i, id: 'draft-' + i, published_revision: 0
  })))
  rows = [...records, ...Array.from({ length: 38 }, (_, i) => ({
    ...records[0], id: 'EX-' + i, label: '备用泵 ' + i
  }))]
  await page.goto(design)
  const directory = page.locator('.scenes aside')
  const preview = page.locator('.scenes article')
  await directory.locator('.entry').first().waitFor()
  assert.equal(await directory.locator('.entry').count(), 20)
  await nextPage(directory)
  assert.equal(await directory.locator('.entry').count(), 1)
  await directory.locator('.entry').click()
  await page.locator('.scenes .bar').getByText('刷新').click()
  await directory.locator('.entry[aria-pressed=true]').filter({ hasText: '草稿 19' }).waitFor()
  await directory.locator('.pager-nav button').first().click()
  await directory.locator('.entry').first().click()
  await preview.locator('tr.data').first().waitFor()
  assert.equal(await preview.locator('tr.data').count(), 20)
  await nextPage(preview)
  assert.equal(await preview.locator('tr.data').count(), 3)
  assert.equal(await preview.locator('.divider').innerText(), 'audit')
  await page.getByRole('link', { name: '打开发布版' }).click()
  await list.waitFor()
  const sidebar = run.locator('aside')
  assert.equal(await list.getByRole('link').count(), 20)
  await nextPage(sidebar, 2)
  assert.equal(await list.getByRole('link').count(), 3)
  await shot('published-mobile-pagination')
  await select(rows.at(-1))
  await detail.getByRole('heading', { name: '备用泵 37' }).waitFor()
  await nextPage(detail)
  assert.equal(await detail.locator('tr.field').count(), 3)
  assert.equal(await detail.locator('tr.group').innerText(), 'audit')
  await page.reload()
  await detail.getByRole('heading', { name: '备用泵 37' }).waitFor()
  await run.getByRole('link', { name: /返回记录列表/ }).click()
  await list.waitFor()
  assert.deepEqual(await list.locator('code').allTextContents(), ['EX-35', 'EX-36', 'EX-37'])
  await search.fill('备用泵')
  assert.equal(await list.locator('code').first().innerText(), 'EX-0')
  assert.equal(await list.getByRole('link').count(), 20)
  await search.fill('EQ-102')
  assert.deepEqual(await list.locator('code').allTextContents(), ['EQ-102'])
  await search.fill('')
  const size = sidebar.locator('.pager select')
  if (await size.count()) await size.selectOption('10')
  else await sidebar.locator('.pager-seg').getByText('10', { exact: true }).click()
  assert.equal(await list.getByRole('link').count(), 10)
  await nextPage(sidebar, 4)
  assert.equal(await list.getByRole('link').count(), 3)
  assert.ok(references.length > 0 && references.every(query => query === '?base=' + base + '&revision=3'))
  assert.deepEqual(errors, [])
  console.log('UI-04 passed · published projection, evidence, links, search, Copilot, stale record/version, 403/409, empty, desktop, dark, mobile and pagination')
} finally {
  await browser.close()
}
