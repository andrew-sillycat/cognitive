// Browser UX verification. PLAYWRIGHT_MODULE may point to the installed Playwright package.
const {chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const {pathToFileURL}=require('node:url');
const path=require('node:path');
const assert=require('node:assert/strict');
(async()=>{
const browser=await chromium.launch({channel:'chrome',headless:true});
try{
 const page=await browser.newPage({viewport:{width:1480,height:1040},reducedMotion:'reduce'}),errors=[];
 page.on('pageerror',e=>errors.push(e.message));
 const url=pathToFileURL(path.join(__dirname,'cognitive-factory.html')).href;
 const route=async p=>{await page.goto(url+'#'+p);await page.locator('.device').waitFor();};
 const click=action=>page.locator('[data-action="'+action+'"]').first().click();
 const store=()=>page.evaluate(()=>JSON.parse(localStorage.getItem('cognitive.factory.ux.v1')).state);
 await route('overview');await page.screenshot({path:'/tmp/cognitive-factory-overview.png',animations:'disabled'});
 await route('materials');await click('upload');await page.fill('#material-name','审核 <草稿>');await page.fill('#material-text','<script>window.untrusted=true</script>\n客户要求周一联系');await click('add-material');
 assert.equal((await store()).materials.length,1);await click('user-source');assert.match(await page.locator('#dialogBody').innerText(),/<script>/);assert.equal(await page.evaluate(()=>window.untrusted),undefined);await click('close');
 await click('accept');await page.fill('#j-name','客户约定跟进 · UX 验证');await click('save');await page.reload();assert.equal(await page.inputValue('#j-name'),'客户约定跟进 · UX 验证');
 await page.screenshot({path:'/tmp/cognitive-factory-builder.png',animations:'disabled'});
 await route('runtime');
 for(const [scenario,status] of [['missing','waiting_evidence'],['future','waiting'],['revoked','cancelled']]){
  await page.locator('[data-action="scenario"][data-id="'+scenario+'"]').click();await click('run-case');assert.equal((await store()).run.state,status);
  await route('guard');assert.equal(await page.locator('[data-action="execute"]').count(),0);assert.equal(await page.locator('[data-action="approve"]').count(),0);await route('runtime');
 }
 await route('adp');await click('toggle-schedule');assert.equal(await page.locator('[data-action="scan"]').isDisabled(),true);await click('toggle-schedule');await click('scan');assert.equal((await store()).run.state,'ready');assert.equal((await store()).scan,true);const count=(await store()).events.length;await click('scan');assert.equal((await store()).events.length,count);
 await page.screenshot({path:'/tmp/cognitive-factory-adp.png',animations:'disabled'});
 await route('guard');assert.equal(await page.locator('[data-action="execute"]').count(),0);
 for(const c of ['deny','evidence','stale']){await page.locator('[data-action="guard-case"][data-id="'+c+'"]').click();assert.equal(await page.locator('[data-action="execute"]').count(),0);}
 await page.locator('[data-action="guard-case"][data-id="approval"]').click();await page.screenshot({path:'/tmp/cognitive-factory-guard.png',animations:'disabled'});await click('approve');await click('execute');assert.equal((await store()).run.state,'succeeded');assert.equal(await page.locator('[data-action="execute"]').isDisabled(),true);const receipt=(await store()).receipt.id;
 await page.locator('[data-action="guard-case"][data-id="deny"]').click();await page.locator('[data-action="guard-case"][data-id="approval"]').click();assert.equal((await store()).receipt.id,receipt);
 await route('release');await click('validate');assert.equal(await page.locator('[data-action="snapshot"]').isDisabled(),false);await click('snapshot');assert.equal((await store()).releases.length,1);const frozen=(await store()).releases[0].definition.name;
 await route('builder');await page.fill('#j-name','修改后的草稿');await route('release');assert.equal(await page.locator('[data-action="snapshot"]').isDisabled(),true);assert.equal((await store()).releases[0].definition.name,frozen);
 for(const width of [1480,1024,390]){await page.setViewportSize({width,height:900});for(const p of ['overview','materials','builder','runtime','adp','guard','release']){await route(p);assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth),false,'horizontal overflow '+width+' '+p);}}
 await route('overview');await page.screenshot({path:'/tmp/cognitive-factory-mobile.png',animations:'disabled'});
 await page.goto(url);assert.equal(await page.locator('.device').count(),7);
 assert.deepEqual(errors,[]);console.log('PASS: source registration and escaping; draft persistence; missing/future/revoked guard blocking; ADP pause/dedup; approval/receipt idempotency; immutable snapshots; 7 pages x 3 widths; no JS errors.');
}finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
