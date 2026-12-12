// Local Vite regression. Only the operational overview is replaced with fixtures.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { join } from 'node:path'

const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const origin = 'http://127.0.0.1:' + (process.env.VITE_PORT || '5175')
const ontology = '#/cognitive/ontology/'
const declarations = [
  { name: 'Borrower', alias: '借款人', shared_properties: ['display_name'], implementations: ['Organization'] },
  { name: 'Guarantor', alias: '担保人', shared_properties: ['display_name'], implementations: ['Person'] }
]
const model = {
  domain: 'resources', version: '1.0',
  entity_types: ['Organization', 'Person'].map((name, i) => ({
    name, alias: ['企业', '自然人'][i], property_names: ['display_name', 'local_code']
  }))
}
const ready = { json: { ...model, interfaces: declarations } }
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
try {
  for (const width of [800, 390]) {
    const page = await browser.newPage({ viewport: { width, height: width === 800 ? 1204 : 844 }, reducedMotion: 'reduce' })
    page.setDefaultTimeout(8000)
    const errors = []
    page.on('pageerror', e => errors.push(e.message))
    let reply = ready
    await page.route(url => url.pathname === '/api/operational/overview', route => route.fulfill(reply))
    const nav = page.getByRole('navigation', { name: '本体功能', exact: true })
    const section = page.locator('section.contracts')
    const rows = section.locator('article')
    const alert = section.getByRole('alert')
    const search = section.getByRole('searchbox', { name: '搜索接口、共享属性或实现对象' })
    const open = async (name, path) => {
      if (width === 390) await page.getByRole('button', { name: '本体功能', exact: true }).click()
      const link = nav.getByRole('link', { name, exact: true })
      await link.click()
      await page.waitForURL(url => url.hash.split('?')[0] === ontology + path)
      await section.getByRole('heading', { level: 1, name, exact: true }).waitFor()
      if (width === 390) await nav.waitFor({ state: 'hidden' })
      else assert.equal(await link.getAttribute('aria-current'), 'page')
      await rows.nth(1).waitFor()
      assert.equal(await rows.count(), 2)
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), path + ' overflow')
      if (process.env.NAV_SCREENSHOTS) {
        await page.screenshot({ path: join(process.env.NAV_SCREENSHOTS, path + '-' + width + '.png'), animations: 'disabled' })
      }
    }
    await page.goto(origin + '/' + ontology + 'interfaces')
    await open('共享属性', 'shared-properties')
    for (const { name, alias } of declarations) {
      const row = rows.filter({ hasText: alias })
      assert.match(await row.innerText(), /display_name/)
      assert.doesNotMatch(await row.innerText(), /local_code/)
      await row.locator('a[href*="interface=' + name + '"]').click()
      await page.waitForURL(url => url.hash.split('?')[0] === ontology + 'interfaces' &&
        new URLSearchParams(url.hash.split('?')[1]).get('interface') === name)
      await section.locator('h1', { hasText: '接口类型' }).waitFor()
      await rows.filter({ hasText: alias }).waitFor()
      assert.equal(await rows.count(), 1)
      await page.goBack()
      await section.locator('h1', { hasText: '共享属性' }).waitFor()
      await rows.nth(1).waitFor()
    }
    await search.fill('Organization')
    await rows.nth(1).waitFor({ state: 'hidden' })
    assert.match(await rows.innerText(), /借款人/)
    await search.clear()
    await open('接口类型', 'interfaces')
    for (const { alias, implementations: [entity] } of declarations) {
      const href = await rows.filter({ hasText: alias }).locator('a[href*="copilotEntity"]').getAttribute('href')
      assert.equal(new URL(href, origin).hash.split('?')[0], ontology + 'design')
      assert.equal(new URLSearchParams(href.split('?')[1]).get('copilotEntity'), entity)
    }
    const refresh = async response => {
      reply = response
      await section.getByRole('button', { name: '刷新', exact: true }).click()
    }
    await refresh({ json: { ...model, interfaces: [] } })
    await section.getByText('当前生效模型未定义接口。').waitFor()
    assert.equal(await rows.count(), 0)
    assert.equal(await alert.count(), 0)
    for (const [failure, reason] of [[{ json: model }, /未返回完整/],
      [{ status: 403, json: {} }, /无权/], [{ status: 503, json: {} }, /暂时不可用/]]) {
      await refresh(failure)
      await alert.filter({ hasText: reason }).waitFor()
      assert.equal(await rows.count(), 0)
      await refresh(ready)
      await rows.nth(1).waitFor()
      assert.equal(await alert.count(), 0)
    }
    assert.deepEqual(errors, [])
    await page.close()
    console.log('Ontology resource checks passed at ' + width + 'px')
  }
} finally {
  await browser.close()
}
