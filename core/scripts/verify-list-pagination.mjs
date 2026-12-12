// Exercise paging with a complete simulated draft. Never access a live API.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { join } from 'node:path'
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const origin = 'http://127.0.0.1:' + (process.env.VITE_PORT || '5175')
const entities = Array.from({ length: 161 }, (_, i) => ({
  key: 'Machine' + i, label: '设备 ' + i, description: '', primary_keys: ['number'], changed: false,
  properties: Array.from({ length: i === 20 ? 43 : 1 }, (_, j) => ({
    key: j === 0 ? 'number' : 'metric_' + j, label: j === 0 ? '编号' : '指标 ' + j,
    type: 'string', required: !j, description: ''
  }))
}))
const draft = {
  domain: 'paging', version: '1', base: '01234567'.repeat(8), revision: 1, can_write: false, dirty: false,
  entities, relations: [], structs: [], removed_entities: [], removed_relations: [], removed_structs: []
}
const allProperties = entities[20].properties
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
try {
  for (const width of [1366, 800, 390]) {
    const page = await browser.newPage({ viewport: { width, height: 900 }, reducedMotion: 'reduce', serviceWorkers: 'block' })
    page.setDefaultTimeout(5000)
    const errors = []
    page.on('pageerror', e => errors.push(e.message))
    await page.route('**/api/**', route => {
      const req = route.request()
      if (req.method() !== 'GET') errors.push(req.method())
      return route.fulfill({ json: new URL(req.url()).pathname === '/api/cognitive/ontology-design' ? draft : { items: [] } })
    })
    const pager = name => page.getByRole('navigation', { name: name + '分页', exact: true })
    const next = name => pager(name).getByRole('button', { name: '下一页' })
    const size = name => pager(name).getByRole('combobox', { name: '每页条数' })
    const checkWidth = async name => {
      const fits = await pager(name).evaluate(el => el.scrollWidth <= el.clientWidth + 1 && document.documentElement.scrollWidth <= innerWidth)
      assert.ok(fits, name + ' overflow at ' + width)
    }
    const go = async name => {
      if (width < 600) await page.getByRole('button', { name: '本体功能', exact: true }).click()
      await page.getByRole('navigation', { name: '本体功能', exact: true }).getByRole('link', { name, exact: true }).click()
    }
    await page.goto(origin + '/#/cognitive/ontology/design')
    const rows = page.locator('.catalog button.item')
    const field = page.getByRole('table', { name: '对象属性' })
    await rows.first().waitFor()
    assert.equal(await rows.count(), 20)
    await checkWidth('对象目录')
    await next('对象目录').press('Enter')
    await rows.first().filter({ hasText: 'Machine20' }).waitFor()
    await rows.first().click()
    await field.getByText('metric_19', { exact: true }).waitFor()
    await next('对象属性').click()
    await field.getByText('metric_20', { exact: true }).waitFor()
    await checkWidth('对象属性')
    await page.goBack()
    await rows.first().filter({ hasText: 'Machine20' }).waitFor()
    await page.locator('button.item:focus').waitFor()
    await size('对象目录').selectOption('10')
    await rows.first().filter({ hasText: 'Machine0' }).waitFor()
    assert.equal(await rows.count(), 10)
    if (width === 1366) {
      await pager('对象目录').getByRole('button', { name: '第 17 页' }).click()
      await rows.first().filter({ hasText: 'Machine160' }).waitFor()
      assert.equal(await rows.count(), 1)
      assert.ok(await next('对象目录').isDisabled())
    } else await next('对象目录').click()
    const search = page.getByRole('searchbox', { name: '搜索名称或标识' })
    await search.fill('Machine72')
    await rows.first().filter({ hasText: 'Machine72' }).waitFor()
    assert.equal(await rows.count(), 1)
    await search.clear()
    await rows.first().filter({ hasText: 'Machine0' }).waitFor()
    await go('属性目录')
    const prop = page.locator('.properties a.item')
    await page.getByRole('searchbox', { name: '搜索属性名称、标识、对象或类型' }).fill('Machine20.')
    await next('属性目录').click()
    await prop.first().filter({ hasText: 'metric_20' }).waitFor()
    await next('属性目录').click()
    await prop.first().filter({ hasText: 'metric_40' }).waitFor()
    await checkWidth('属性目录')
    await prop.first().click()
    await field.getByText('metric_40', { exact: true }).waitFor()
    await page.goBack()
    await prop.first().filter({ hasText: 'metric_40' }).waitFor()
    assert.equal(await prop.count(), 3)
    entities[20].properties = allProperties.slice(0, 21)
    await page.getByRole('button', { name: '刷新', exact: true }).click()
    await prop.first().filter({ hasText: 'metric_20' }).waitFor()
    assert.equal(await prop.count(), 1)
    assert.ok(await next('属性目录').isDisabled())
    if (process.env.NAV_SCREENSHOTS) await page.screenshot({ path: join(process.env.NAV_SCREENSHOTS, 'paging-' + width + '.png') })
    assert.deepEqual(errors, [])
    await page.close()
    console.log('PASS list navigation', width, 'px')
    entities[20].properties = allProperties
  }
} finally {
  await browser.close()
}
