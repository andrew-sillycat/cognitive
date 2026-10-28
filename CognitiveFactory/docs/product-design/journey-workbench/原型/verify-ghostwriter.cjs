const {chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const assert=require('node:assert/strict');
const path=require('node:path');
const {pathToFileURL}=require('node:url');

(async()=>{
  const browser=await chromium.launch({channel:'chrome',headless:true});
  try{
    const page=await browser.newPage({viewport:{width:1480,height:980},reducedMotion:'reduce'});
    const errors=[];
    page.on('pageerror',e=>errors.push(e.message));
    const url=pathToFileURL(path.join(__dirname,'cognitive-ghostwriter.html')).href;
    await page.goto(url);
    await page.evaluate(()=>localStorage.clear());
    await page.reload();

    assert.match(await page.locator('h1').innerText(),/描述业务/);
    assert.match(await page.locator('.banner').innerText(),/对话优先/);

    // Build: materials and plain-language goal become a candidate Agent package.
    await page.locator('[data-action="load-example"]').click();
    await page.waitForTimeout(80);
    assert.equal(await page.locator('.source').count(),3);
    assert.match(await page.locator('#chat').innerText(),/预置构建草案/);
    assert.match(await page.locator('body').innerText(),/Context Blocks/);

    // Resolve explicit business choices before review.
    await page.locator('#reviewer').selectOption('sales');
    await page.locator('[data-action="resolve"]').click();
    await page.locator('[data-tab="artifacts"]').click();
    await page.waitForTimeout(80);
    assert.match(await page.locator('h1').innerText(),/审查 AI 准备的业务能力/);
    assert.equal(await page.locator('.artifact').count(),13);
    assert.match(await page.locator('body').innerText(),/生成规则不等于授予权限/);

    // Sandbox: the intentionally incomplete withdrawal guard must fail first.
    await page.locator('[data-tab="sandbox"]').click();
    await page.waitForTimeout(80);
    await page.locator('[data-action="run-sandbox"]').click();
    assert.match(await page.locator('.stats').innerText(),/5/);
    assert.match(await page.locator('body').innerText(),/客户撤回联系/);

    // Optimize: the building agent proposes a narrow, reviewable patch.
    await page.locator('[data-action="suggest-opt"]').click();
    await page.waitForTimeout(80);
    assert.match(await page.locator('h1').innerText(),/把问题交给构建助手/);
    await page.locator('[data-action="diff"]').click();
    assert.match(await page.locator('#modal-body').innerText(),/permission = withdrawn/);
    await page.locator('[data-action="accept-opt"]').click();
    await page.waitForTimeout(80);

    // Re-run after applying the proposed change; all six deterministic checks pass.
    await page.locator('[data-action="run-sandbox"]').click();
    assert.match(await page.locator('.stats').innerText(),/6/);
    assert.match(await page.locator('body').innerText(),/本地样例检查通过/);

    // Business review gates the local snapshot; production publishing stays disabled.
    await page.locator('[data-action="review"]').click();
    await page.waitForTimeout(80);
    await page.locator('#review-name').fill('汽车零售业务专家');
    await page.locator('#review-note').fill('确认客户撤回、时间澄清和销售确认规则；生产接入仍需服务端验证。');
    await page.locator('[data-action="confirm-review"]').click();
    await page.waitForTimeout(80);
    assert.match(await page.locator('h1').innerText(),/把每次改动/);
    assert.equal(await page.locator('[data-action="snapshot"]').isDisabled(),false);
    assert.equal(await page.locator('button:has-text("生产发布")').isDisabled(),true);
    await page.locator('[data-action="snapshot"]').click();
    assert.match(await page.locator('body').innerText(),/本地快照，未部署/);

    // Mobile layout remains usable on every main surface.
    await page.setViewportSize({width:390,height:844});
    for(const tab of ['build','artifacts','sandbox','optimize','workspace']){
      await page.locator('[data-tab="'+tab+'"]').click();
      await page.waitForTimeout(80);
      assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth),false,tab);
    }
    await page.screenshot({path:'/tmp/cognitive-ghostwriter-mobile.png'});
    assert.deepEqual(errors,[]);
    console.log('PASS: Ghostwriter build → artifacts → sandbox failure → optimize diff → recheck → review → local snapshot; mobile layout; no JS errors');
  }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
