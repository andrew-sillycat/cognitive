// Use a local Vite demo with the Organization and Money definitions. No business writes.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { join } from 'node:path'

const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright')
const origin = 'http://127.0.0.1:' + (process.env.VITE_PORT || '5175')
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
try {
  const desktop = { width: 1366, height: 820 }
  const tablet = { width: 800, height: 1204 }
  const mobile = { width: 390, height: 844 }
  const page = await browser.newPage({ reducedMotion: 'reduce', colorScheme: 'light', locale: 'zh-CN', viewport: desktop })
  page.setDefaultTimeout(8000)
  const errors = []
  let reads = 0
  page.on('pageerror', e => errors.push(e.message))
  await page.route(url => url.pathname.startsWith('/api/'), route => {
    if (route.request().method() === 'GET') {
      reads++
      return route.continue()
    }
    errors.push('Unexpected mutation ' + route.request().url())
    return route.abort()
  })
  const nav = page.locator('nav.cognitive-nav')
  const button = name => page.getByRole('button', { name, exact: true })
  const link = name => nav.getByRole('link', { name, exact: true })
  const switcher = button('切换应用')
  const features = page.getByRole('navigation', { name: '本体功能', exact: true })
  const feature = name => features.getByRole('link', { name, exact: true })
  const featureToggle = button('本体功能')
  const featureNames = ['本体总览', '对象类型', '属性目录', '共享属性', '关系类型', '接口类型', '结构体', '规则逻辑', '行动类型', '函数', '业务旅程', '术语词典', '资产分组']
  const rail = page.locator('aside#ontology-features')
  const expectExpandedRail = async name => {
    await expectFeature(name)
    await featureToggle.waitFor({ state: 'hidden' })
    await button('收起本体功能栏').waitFor()
    assert.equal(await features.getByRole('link').count(), featureNames.length)
    for (const label of featureNames) {
      const text = feature(label).getByText(label, { exact: true })
      await text.waitFor()
      assert.ok(await text.evaluate(el => el.scrollWidth <= el.clientWidth), label + ' is clipped')
    }
    const box = await rail.boundingBox()
    const main = await page.locator('main.cognitive-main').boundingBox()
    assert.ok(box.x >= 0 && box.x + box.width <= main.x, 'The ontology rail must sit to the left of the main content')
    return box.width
  }
  const expectFeature = async name => {
    const selected = features.locator('a[aria-current="page"]')
    await selected.and(feature(name)).waitFor()
    assert.equal(await selected.count(), 1)
  }
  const copilot = page.locator('#global-copilot')
  const context = 'scope=project&workspace_id=nav-check&group=example&ux_mode=change'
  const apps = ['本体管理', '业务探索', '场景视图', '资源目录', 'AI 编排', '开发者控制台', '系统设置']
  const shot = async name => {
    if (name.endsWith('-copilot')) await copilot.locator('.availability').waitFor()
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), name + ' overflow')
    if (process.env.NAV_SCREENSHOTS) {
      await page.screenshot({ path: join(process.env.NAV_SCREENSHOTS, name + '.png'), animations: 'disabled' })
    }
  }
  const checkContext = href => {
    const q = new URLSearchParams(href.split('?')[1])
    for (const [key, value] of new URLSearchParams(context)) assert.equal(q.get(key), value, key + ' in ' + href)
    for (const key of ['copilotEntity', 'copilotRelation', 'struct', 'add', 'edit', 'property', 'review', 'interface']) {
      assert.equal(q.has(key), false, key + ' leaked to ' + href)
    }
  }
  const expectFocus = async locator => {
    await locator.and(page.locator(':focus')).waitFor()
  }
  const openSwitcher = async name => {
    await switcher.press('Enter')
    await nav.waitFor()
    assert.equal(await switcher.getAttribute('aria-expanded'), 'true')
    assert.equal(await nav.locator('a[aria-current="page"]').count(), 1)
    assert.equal(await link(name).getAttribute('aria-current'), 'page')
    await expectFocus(link(name))
  }
  const cancelSwitcher = async () => {
    await page.keyboard.press('Escape')
    await nav.waitFor({ state: 'hidden' })
    assert.equal(await switcher.getAttribute('aria-expanded'), 'false')
    await expectFocus(switcher)
  }
  const switchApp = async (current, target, keyboard = false) => {
    await openSwitcher(current)
    const href = await link(target).getAttribute('href')
    checkContext(href)
    if (keyboard) {
      await page.keyboard.press('ArrowDown')
      await expectFocus(link(target))
      await page.keyboard.press('Enter')
    } else {
      await link(target).click()
    }
    await nav.waitFor({ state: 'hidden' })
    if (current !== target) {
      await page.waitForURL(url => url.hash.split('?')[0] === new URL(href, origin).hash.split('?')[0])
      await page.locator('main.cognitive-main:focus-within').waitFor()
    }
  }
  await page.goto(origin + '/#/cognitive/ontology/design?' + context)
  const search = page.getByRole('searchbox', { name: '搜索名称或标识' })
  const selectCategory = async (name, category) => {
    await feature(name).click()
    await page.waitForURL(url => new URLSearchParams(url.hash.split('?')[1]).get('category') === category)
    await search.waitFor()
    checkContext(page.url())
    if (await featureToggle.isVisible()) await features.waitFor({ state: 'hidden' })
    else await expectFeature(name)
  }
  await search.waitFor()
  await expectFeature('对象类型')
  for (const name of featureNames) {
    await feature(name).waitFor()
    checkContext(await feature(name).getAttribute('href'))
  }
  assert.equal(await page.locator('.studio .catalog .tabs').count(), 0)
  await nav.waitFor({ state: 'hidden' })
  await openSwitcher('本体管理')
  assert.equal(await nav.getByRole('link').count(), apps.length)
  assert.equal(await nav.locator('.nav-subnav,.nav-group-label,a[aria-expanded]').count(), 0)
  await shot('flat-switcher')
  for (const app of apps.slice(1)) {
    await page.keyboard.press('ArrowDown')
    await expectFocus(link(app))
  }
  await page.keyboard.press('ArrowDown')
  await expectFocus(link(apps[0]))
  await page.keyboard.press('ArrowUp')
  await expectFocus(link(apps.at(-1)))
  await cancelSwitcher()
  await openSwitcher('本体管理')
  await page.locator('.catalog-bar [role="status"]').click()
  await nav.waitFor({ state: 'hidden' })
  await shot('flat-catalog')
  const company = page.locator('.catalog .item', { hasText: 'Organization' })
  await search.fill('Organi')
  await feature('术语词典').click()
  await expectFeature('术语词典')
  await search.waitFor({ state: 'hidden' })
  await page.goBack()
  await expectFeature('对象类型')
  await search.waitFor()
  assert.equal(await search.inputValue(), 'Organi')
  assert.ok(!page.url().includes('Organi'), 'Search text must stay local to the ontology workspace')
  await search.fill('Organization')
  await company.press('Enter')
  const details = page.locator('.details')
  await details.waitFor()
  await page.waitForURL(/copilotEntity=Organization/)
  assert.equal(await page.locator('.studio .catalog').count(), 0)
  await expectFeature('对象类型')
  const expandedWidth = (await features.boundingBox()).width
  await shot('flat-detail')
  await button('全局助手').click()
  await nav.waitFor({ state: 'hidden' })
  await page.locator('#global-copilot .context', { hasText: 'Organization' }).waitFor()
  await expectFeature('对象类型')
  await feature('关系类型').click({ trial: true })
  assert.ok((await features.boundingBox()).width < expandedWidth, 'Docking Copilot should compact the ontology navigation')
  assert.ok(await details.evaluate(el => el.getBoundingClientRect().right <= document.querySelector('#global-copilot').getBoundingClientRect().left))
  await shot('flat-copilot')
  await button('收起全局助手').click()
  await copilot.waitFor({ state: 'hidden' })
  await expectFocus(button('全局助手'))
  await page.goBack()
  await search.waitFor()
  assert.equal(await search.inputValue(), 'Organization')
  await expectFocus(company)
  await company.click()
  await button('← 返回对象列表').click()
  assert.equal(await search.inputValue(), 'Organization')
  assert.equal(await page.locator('#global-copilot .context').count(), 0)
  await selectCategory('关系类型', 'relation')
  assert.equal(await search.inputValue(), '')
  await page.goBack()
  await expectFeature('对象类型')
  assert.equal(await search.inputValue(), 'Organization')
  await page.goForward()
  await expectFeature('关系类型')
  assert.equal(await search.inputValue(), '')
  await page.reload()
  await search.waitFor()
  await expectFeature('关系类型')
  checkContext(page.url())
  await page.locator('.catalog .item').first().click()
  await page.locator('.relation-details .diagram .endpoint').nth(1).waitFor()
  await expectFeature('关系类型')
  await button('← 返回关系列表').click()
  await selectCategory('结构体', 'struct')
  await page.locator('.catalog .item', { hasText: 'Money' }).first().click()
  await details.getByText('内置结构体 · 只读').waitFor()
  await expectFeature('结构体')
  await openSwitcher('本体管理')
  await cancelSwitcher()
  await button('全局助手').click()
  await copilot.waitFor()
  await openSwitcher('本体管理')
  await copilot.waitFor({ state: 'hidden' })
  await cancelSwitcher()
  await switchApp('本体管理', '本体管理')
  await search.waitFor()
  await search.clear()

  for (const viewport of [desktop, tablet, mobile]) {
    await page.setViewportSize(viewport)
    const drawer = viewport === mobile
    const modalCopilot = viewport !== desktop
    for (const theme of ['light', 'dark']) {
      if (await page.locator('html').getAttribute('data-theme') !== theme) await page.locator('.theme-control').click()
      await page.locator('html[data-theme=' + theme + ']').waitFor()
      const prefix = 'flat-' + viewport.width + '-' + theme
      if (drawer) {
        await featureToggle.waitFor()
        await features.waitFor({ state: 'hidden' })
      } else {
        await expectExpandedRail('对象类型')
      }
      await shot(prefix + '-catalog')
      if (drawer) {
        await featureToggle.click()
        await expectFeature('对象类型')
        await shot(prefix + '-ontology-nav')
        await page.keyboard.press('Escape')
        await features.waitFor({ state: 'hidden' })
        await featureToggle.click()
        await selectCategory('关系类型', 'relation')
        await featureToggle.click()
        await expectFeature('关系类型')
        await selectCategory('对象类型', 'entity')
      } else if (viewport === tablet) {
        await selectCategory('关系类型', 'relation')
        const width = await expectExpandedRail('关系类型')
        await button('收起本体功能栏').click()
        await button('展开本体功能栏').waitFor()
        assert.ok((await rail.boundingBox()).width < width, 'Collapsing the rail should make room for the catalog')
        await selectCategory('对象类型', 'entity')
        await button('展开本体功能栏').click()
        assert.equal(await expectExpandedRail('对象类型'), width)
      }
      await openSwitcher('本体管理')
      await shot(prefix + '-switcher')
      await cancelSwitcher()
      await button('全局助手').click()
      await copilot.waitFor()
      assert.equal(await copilot.getAttribute('aria-modal'), modalCopilot ? 'true' : null)
      await nav.waitFor({ state: 'hidden' })
      await shot(prefix + '-copilot')
      if (modalCopilot) {
        await page.locator('#global-copilot:focus-within').waitFor()
        await page.keyboard.press('Escape')
      } else {
        await button('收起全局助手').click()
      }
      await copilot.waitFor({ state: 'hidden' })
      await expectFocus(button('全局助手'))
      if (viewport === tablet) {
        await expectExpandedRail('对象类型')
        await company.click()
        await page.waitForURL(/copilotEntity=Organization/)
        await details.waitFor()
        await expectExpandedRail('对象类型')
        await button('← 返回对象列表').click()
        await search.waitFor()
      }
    }
  }
  await page.setViewportSize(desktop)
  await page.locator('.theme-control').click()
  await page.locator('html[data-theme=light]').waitFor()

  // Navigate directly from a definition. Old selection and action query
  // parameters must be absent both in the URL and in the assistant.
  await company.click()
  await page.waitForURL(/copilotEntity=Organization/)
  await switchApp('本体管理', '业务探索', true)
  await page.locator('.ox-shell').waitFor()
  await features.waitFor({ state: 'hidden' })
  await featureToggle.waitFor({ state: 'hidden' })
  checkContext(page.url())
  await button('全局助手').click()
  await copilot.waitFor()
  assert.equal(await copilot.locator('.context').count(), 0)
  await button('收起全局助手').click()
  await page.reload()
  await page.locator('.ox-shell').waitFor()
  checkContext(page.url())
  await page.goBack()
  await page.waitForURL(/copilotEntity=Organization/)
  await details.waitFor()
  await expectFeature('对象类型')
  await button('全局助手').click()
  await copilot.locator('.context', { hasText: 'Organization' }).waitFor()
  await button('收起全局助手').click()
  await button('← 返回对象列表').click()
  await search.waitFor()

  const checkTarget = async (name, pattern, scope = page) => {
    const target = scope.getByRole('link', { name, exact: true })
    await target.waitFor()
    const href = await target.getAttribute('href')
    assert.match(href, pattern)
    checkContext(href)
  }
  await feature('本体总览').click()
  await expectFeature('本体总览')
  await checkTarget('术语词典', /glossary/, features)
  await checkTarget('已发布对象', /page=entities/)
  await checkTarget('已发布关系', /page=relations/)
  await checkTarget('管理分组', /settings\/groups/)
  await checkTarget('属性目录', /ontology\/properties/, features)
  await checkTarget('共享属性', /ontology\/shared-properties/, features)
  await checkTarget('接口类型', /ontology\/interfaces/, features)
  await checkTarget('资产分组', /settings\/groups/, features)
  await checkTarget('规则逻辑', /page=logic/, features)
  await checkTarget('行动类型', /page=actions/, features)
  await checkTarget('函数', /ontology\/functions/, features)
  await checkTarget('业务旅程', /ontology\/journeys/, features)
  await shot('ontology-overview')
  await switchApp('本体管理', '业务探索')
  const tabs = page.getByRole('navigation', { name: '业务探索', exact: true })
  const relations = tabs.getByRole('link', { name: '关系探索' })
  assert.equal(await tabs.getByRole('link').count(), 2)
  for (const label of ['流程探索', '空间探索']) {
    const planned = tabs.getByRole('button', { name: new RegExp(label + '\\s*待规划') })
    assert.ok(await planned.isDisabled())
    await planned.getByText('待规划').waitFor()
  }
  for (const width of [320, mobile.width, 641, tablet.width, 1081, desktop.width]) {
    await page.setViewportSize({ ...desktop, width })
    assert.ok(await tabs.evaluate(nav => {
      const bounds = nav.getBoundingClientRect()
      const utilities = nav.nextElementSibling.getBoundingClientRect()
      return bounds.right <= innerWidth && utilities.right <= innerWidth &&
        Array.from(nav.children).every(item => item.scrollWidth <= item.clientWidth && item.scrollHeight <= item.clientHeight)
    }), 'Exploration tabs must fit at ' + width)
  }
  checkContext(await relations.getAttribute('href'))
  await relations.click()
  await page.getByRole('heading', { name: '关系探索', exact: true }).waitFor()
  assert.equal(await relations.getAttribute('aria-current'), 'page')
  await switchApp('业务探索', '场景视图')
  await tabs.waitFor({ state: 'hidden' })
  await page.getByRole('heading', { name: '场景视图', exact: true }).waitFor()
  await switchApp('场景视图', 'AI 编排')
  await page.getByRole('heading', { name: 'AI 编排', exact: true }).waitFor()
  await switchApp('AI 编排', '资源目录')
  await checkTarget('数据接入', /data-source-workbench/)
  await checkTarget('资产市场', /market/)
  await page.getByRole('link', { name: '资产市场', exact: true }).click()
  await checkTarget('模型包', /model-pack-loading/)
  await switchApp('资源目录', '开发者控制台')
  await page.getByRole('heading', { name: '开发者控制台', exact: true }).waitFor()
  await switchApp('开发者控制台', '系统设置')
  await page.getByRole('heading', { name: '模型与 AI 基础' }).waitFor()
  await openSwitcher('系统设置')
  await cancelSwitcher()
  await openSwitcher('系统设置')
  await page.goBack()
  await page.getByRole('heading', { name: '开发者控制台', exact: true }).waitFor()
  await nav.waitFor({ state: 'hidden' })
  await expectFocus(switcher)
  await openSwitcher('开发者控制台')
  await page.goForward()
  await page.getByRole('heading', { name: '模型与 AI 基础' }).waitFor()
  await nav.waitFor({ state: 'hidden' })
  await expectFocus(switcher)
  await switchApp('系统设置', '本体管理')
  await search.waitFor()
  await search.fill('Organi')
  await page.setViewportSize(tablet)
  await feature('属性目录').click()
  await expectExpandedRail('属性目录')
  const propSearch = page.getByRole('searchbox', { name: '搜索属性名称、标识、对象或类型' })
  await propSearch.fill('Organization.')
  const property = page.locator('.properties a.item').first()
  await property.waitFor()
  await shot('attributes')
  const owner = new URLSearchParams((await property.getAttribute('href')).split('?')[1]).get('copilotEntity')
  assert.ok(owner)
  await property.click()
  await page.waitForURL(url => new URLSearchParams(url.hash.split('?')[1]).get('copilotEntity') === owner)
  await details.waitFor()
  await page.goBack()
  await property.waitFor()
  assert.equal(await propSearch.inputValue(), 'Organization.')
  for (const [label, selector, shotName] of [
    ['规则逻辑', '.lg-heading h1', 'logic'],
    ['行动类型', '.page-title', 'actions'],
    ['资产分组', '.groups-page h1 span', 'groups'],
    ['接口类型', '.contracts .catalog', 'interfaces-live'],
    ['共享属性', '.contracts .catalog', 'shared-live']
  ]) {
    await feature(label).click()
    await expectExpandedRail(label)
    await page.locator(selector).waitFor()
    checkContext(page.url())
    await shot(shotName)
  }
  await feature('对象类型').click()
  await page.setViewportSize(desktop)
  await search.waitFor()
  for (const name of ['函数', '业务旅程', '对象类型']) {
    await feature(name).click()
    await expectFeature(name)
    checkContext(page.url())
  }
  await search.waitFor()
  assert.equal(await search.inputValue(), 'Organi')
  await switchApp('本体管理', '业务探索')
  await page.locator('.ox-shell').waitFor()
  await switchApp('业务探索', '本体管理')
  await search.waitFor()
  assert.equal(await search.inputValue(), '', 'Leaving ontology should discard local searches')
  await switchApp('本体管理', '业务探索')
  await page.locator('.ox-shell').waitFor()
  await page.goto(page.url() + '&type=Organization&instance=missing&copilotEntity=Other&copilotRelation=OtherLink')
  await page.waitForURL(/instance=missing/)
  await button('全局助手').click()
  await copilot.locator('.availability').waitFor()
  assert.equal(await copilot.locator('.context').count(), 0, 'An object link cannot attach unrelated definition parameters')
  assert.deepEqual(errors, [])
  assert.ok(reads > 0, 'Expected the live sample to issue read requests')
  console.log('Application switching, ontology navigation, keyboard focus, live catalog, browser history, Copilot, themes and workspace links passed.')
  console.log('API requests observed:', reads, 'GET, 0 mutations.')
} finally {
  await browser.close()
}
