// Start journey_studio_server against a temporary DB on port 8791 before running.
const {chromium}=require(process.env.PLAYWRIGHT_MODULE||'playwright');
const assert=require('node:assert/strict');
const {execFileSync}=require('node:child_process');

(async()=>{
 const fixture=JSON.parse(execFileSync(process.env.PYTHON_BIN||'python3',['-c','import json; from tests.test_journey_studio import workspace; print(json.dumps(workspace()))'],{encoding:'utf8'}));
 const browser=await chromium.launch({channel:'chrome',headless:true});
 try{
  const page=await browser.newPage({viewport:{width:1440,height:1100}}),errors=[];
  page.on('pageerror',error=>errors.push(error.message));
  await page.goto('http://127.0.0.1:8791/docs/product-design/journey-workbench/people/');
  await page.evaluate(w=>localStorage.setItem('cf.journey.studio.v03',JSON.stringify(w)),fixture);
  await page.reload();await page.click('#engineOpen');await page.click('#engineBuild');
  await page.waitForFunction(()=>!document.getElementById('engineStart').disabled);
  await page.fill('#engineSubject','request_1');await page.fill('#engineRunKey','browser_'+Date.now());
  await page.click('#engineStart');await page.waitForFunction(()=>!document.getElementById('engineSend').disabled);
  async function send(expected){await page.click('#engineSend');await page.waitForFunction(value=>document.querySelector('#engineState b').textContent===value,expected);}
  await send('等待补证');
  await page.fill('#engineFacts','{"approval":{"granted":false}}');await page.fill('#engineEventType','engine.context_updated');
  await send('规则阻断');
  await page.fill('#engineFacts','{"approval":{"granted":true},"restricted":false}');await send('条件就绪');
  assert.match(await page.locator('#engineContext').innerText(),/已授权说明/);
  await page.fill('#engineEventType','request.completed');await page.click('#engineSend');
  await page.waitForFunction(()=>document.querySelectorAll('.engine-event').length===4);
  assert.match(await page.locator('#engineState').innerText(),/完成证据尚缺/);
  await page.fill('#engineEvidence','receipt');await send('测试目标完成');
  await page.screenshot({path:'/tmp/journey-engine-desktop.png'});
  const [download]=await Promise.all([page.waitForEvent('download'),page.click('#engineExportTrace')]);
  await download.saveAs('/tmp/journey-engine-trace.json');assert.equal(download.suggestedFilename(),'journey-instance-trace.json');
  await page.keyboard.press('Escape');await page.reload();await page.click('#engineOpen');
  await page.waitForFunction(()=>document.querySelector('#engineState b')?.textContent==='测试目标完成');
  assert.equal(await page.locator('.engine-event').count(),5);
  await page.setViewportSize({width:390,height:844});await page.locator('#engineDialog').evaluate(e=>e.scrollTop=0);
  await page.screenshot({path:'/tmp/journey-engine-mobile.png'});
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth),false);
  assert.equal(await page.locator('#engineDialog').evaluate(e=>e.scrollWidth>e.clientWidth),false);
  assert.deepEqual(errors,[]);
  console.log('PASS: build, API events, context selection, evidence gate, trace download, reload recovery, desktop/mobile');
 }finally{await browser.close();}
})().catch(error=>{console.error(error);process.exit(1);});
