// Run with UX_BASE_URL pointed at a host with the Functions API to verify real expression execution.
import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import fs from 'node:fs';
const require=createRequire(import.meta.url),{chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const browser=await chromium.launch({channel:'chrome',headless:true}),context=await browser.newContext({viewport:{width:1512,height:1000}}),page=await context.newPage(),errors=[];let count=0;
page.on('pageerror',e=>errors.push(e.message));const check=(v,m)=>{assert.ok(v,m);count++};
const base=process.env.UX_BASE_URL||'http://127.0.0.1:55268/';
const query='ux_workbench=shared&ux_scope=domain&workspace_id=demo-supervision&ux_mode=change&ux_demo=1';
const button=name=>page.getByRole('button',{name,exact:true});
async function visit(extra=query){await page.goto(new URL('functions.html?'+extra,base).href);await page.locator('.fx-directory').waitFor();await page.waitForTimeout(250)}
try{
 await visit();check((await page.locator('#dintal-cognitive-nav').innerText()).includes('Functions')&&!((await page.locator('#dintal-cognitive-nav').innerText()).includes('Functions · Spec')),'Functions has a real navigation entry');
 check(await page.locator('.fx-directory tbody tr').count()===1,'Explicit example has one definition');check((await page.locator('.fx-directory').innerText()).includes('客户名称, 客户名称'),'Directory shows I/O signature');
 await button('组合客户姓名').click();check(await page.getByLabel('API 标识').isDisabled(),'Saved function identity is stable');
 await button('实现与测试').click();check(await page.locator('.fx-split').evaluate(el=>getComputedStyle(el).gridTemplateColumns.split(' ').length===2),'Desktop implementation and console share one pane');
 check((await page.locator('.fx-test-output').innerText()).includes('尚未运行'),'No fabricated result before execution');
 await button('JSON').click();await page.getByLabel('测试输入').fill('{"family_name":"王","given_name":"明"}');await page.getByLabel('预期输出').fill('{"name":"王明"}');
 let actualAPI=false;page.on('response',response=>{if(response.url().includes('/api/cognitive/functions/test')&&response.status()===200)actualAPI=true});
 await button('▷ 运行测试').click();await page.waitForFunction(()=>!document.querySelector('[data-action=test]').disabled);
 if(process.env.FUNCTION_API_AVAILABLE==='1'){
  check(actualAPI&&(await page.locator('.fx-test-output').innerText()).includes('通过 · 预期一致'),'Real backend expression result passes');
  check((await page.locator('.fx-test-output pre').last().innerText()).includes('王明'),'Actual expression output shown');
  await page.getByLabel('表达式').fill('family_name + given_name + "!"');check((await page.locator('[data-test-state]').innerText()).includes('重新运行'),'Code change invalidates previous result');
  await page.getByLabel('预期输出').fill('{"name":7}');await button('▷ 运行测试').click();await page.locator('[data-form-error]:visible').waitFor();check(!await page.locator('.fx-test-output pre').count(),'Failed validation removes obsolete passing result');
 }else{check((await page.locator('[data-form-error]').innerText()).includes('连接'),'Static server reports execution unavailable');check(!await page.locator('.fx-test-output pre').count(),'No simulated output when API unavailable')}
 await page.getByLabel('表达式').fill('family_name + given_name');await button('保存草稿').click();check((await page.locator('[data-unsaved]').innerText()).includes('已保存'),'Local semantic draft saved');
 check(await page.evaluate(()=>CognitiveWorkspace.readDraft().items.some(i=>i.kind==='Function')),'Function enters existing change review');
 await button('新版本草稿').click();await page.getByLabel('版本',{exact:true}).fill('0.2.0');await button('实现与测试').click();page.once('dialog',d=>d.accept());await page.getByLabel('实现方式').selectOption('python');
 check(await button('▷ 运行测试').isDisabled()&&(await page.locator('.fx-code-pane').innerText()).includes('实现未绑定'),'Python cannot pretend to execute');
 await page.getByLabel('Python 代码').fill('return family_name + given_name');await button('保存草稿').click();await button('引用与版本').click();check(await page.locator('.fx-timeline li').count()===2,'Old version retained after creating new version');check((await page.locator('.fx-history').innerText()).includes('尚未接入'),'References coverage is explicit');
 await button('← Functions').click();await page.reload();await page.locator('.fx-directory tbody tr').first().waitFor();check(await page.locator('.fx-directory tbody tr').count()===2,'Versions survive reload');
 check(new URL(page.url()).searchParams.get('ux_scope')==='domain'&&new URL(page.url()).searchParams.get('ux_mode')==='change','Shared change context remains');
 await page.locator('[data-action=membership]').first().click();await page.locator('.otg-dialog input[value=common]').check();await page.locator('.otg-dialog button[type=submit]').click();await page.getByLabel('筛选 Groups').selectOption('common');check(await page.locator('.fx-directory tbody tr').count()===1,'Unified Group filters Function versions');
 await visit(query.replace('&ux_mode=change',''));await button('组合客户姓名').first().click();check(await page.getByLabel('名称',{exact:true}).isDisabled(),'Approved shared context is read-only');
 for(const width of [1280,390]){await page.setViewportSize({width,height:900});await visit();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'No page overflow at '+width);await button('组合客户姓名').first().click();await button('实现与测试').click();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Editor fits '+width)}
 await page.screenshot({path:'/tmp/functions-mobile.png',fullPage:true});await page.setViewportSize({width:1512,height:1000});await visit();await button('组合客户姓名').filter({hasText:'组合客户姓名'}).last().click();await button('实现与测试').click();await page.screenshot({path:'/tmp/functions-desktop.png',fullPage:true});

 // Contract modes, progressive read declarations and version protection.
 await visit();await page.setViewportSize({width:1512,height:1000});
 check(await page.locator('.fx-directory th').allTextContents().then(names=>['执行模式','实现方式','版本','发布状态'].every(name=>names.includes(name))),'Mode, implementation, version and publication have separate columns');
 await button('＋ 新建 Function').click();await page.getByLabel('API 标识').fill('summarize_project_overdue');await page.getByLabel('名称',{exact:true}).fill('项目逾期汇总');
 check(!await page.locator('.fx-scope').count(),'Pure calculation hides ontology access settings');
 await page.getByRole('radio',{name:/本体查询/}).check();check(await page.locator('.fx-scope').isVisible(),'Query mode reveals ontology reads');
 await button('＋ 添加参数').click();await page.getByLabel('参数名称 1').fill('project');await page.getByLabel('参数类型 1').selectOption('object_ref:SpecialItem');await page.getByLabel('返回类型 1').selectOption('DS-CUST-003@1.0.0');
 check(await page.getByLabel('参数类型 1').locator('optgroup').count()===3,'Grouped selector separates Value, Struct and ontology references');
 check(await page.getByLabel('参数类型 1').locator('optgroup').nth(1).locator('option').isDisabled(),'Missing Struct registry cannot be selected');
 await page.locator('input[data-read-object="SpecialItem"]:not([data-read-property]):not([data-read-link])').check();
 await page.locator('input[data-read-object="SpecialItem"][data-read-property="name"]').check();await page.locator('input[data-read-object="SpecialItem"][data-read-link="SPECIAL_ITEM_CONTAINS_TASK"]').check();
 await page.getByRole('radio',{name:/纯计算/}).click();check(await page.getByRole('radio',{name:/本体查询/}).isChecked(),'Cannot hide live references and reads by switching to calculation');
 await button('实现与测试').click();check(await page.getByLabel('实现方式').inputValue()==='python','Query defaults to an eligible implementation');
 check((await page.getByLabel('生成的 Python 签名').innerText()).includes('ObjectRef<SpecialItem>'),'Locked signature follows object contract');check(await page.getByLabel('生成的 Python 签名').evaluate(e=>e.tagName==='PRE'&&!e.isContentEditable),'Signature is separate from editable body');
 await page.getByLabel('Python 代码').fill('return "summary"');await page.getByLabel('测试参数 project').fill('special-001');check(await button('▷ 运行测试').isDisabled(),'Unbound query cannot fabricate execution');
 check((await page.locator('.fx-query-trace').innerText()).includes('未连接')&&!await page.locator('.fx-query-trace tr').count(),'Trace states unavailable without fake read events');
 await button('保存草稿').click();check((await page.locator('[data-unsaved]').innerText()).includes('已保存'),'Query contract saved');await button('← Functions').click();await page.reload();await page.getByRole('button',{name:'项目逾期汇总',exact:true}).click();
 check(await page.locator('input[data-read-object="SpecialItem"][data-read-property="name"]').isChecked(),'Read whitelist survives reload');check(await page.getByLabel('参数类型 1').inputValue()==='object_ref:SpecialItem','Object binding survives reload');
 await button('引用与版本').click();await page.locator('.fx-contract-snapshot summary').click();check(await page.locator('.fx-contract-snapshot pre').innerText().then(text=>text.includes('ontology_query')&&text.includes('SPECIAL_ITEM_CONTAINS_TASK')),'Historical snapshot includes mode and reads');
 await page.screenshot({path:'/tmp/functions-version-final.png',fullPage:true});
 await button('← Functions').click();await page.getByLabel('筛选执行模式').selectOption('ontology_query');check(await page.locator('.fx-directory tbody tr').count()===1,'Mode filter works alongside Groups');
 await page.getByRole('button',{name:'项目逾期汇总',exact:true}).click();await button('实现与测试').click();await page.screenshot({path:'/tmp/functions-query-final.png',fullPage:true});
 await page.setViewportSize({width:390,height:900});check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Query editor fits mobile');await button('定义').click();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Read tree fits mobile');
 // Imported published record is injected only into this isolated browser's local fixture storage.
 await page.evaluate(()=>{const key=Object.keys(localStorage).find(k=>k.startsWith('cognitive-functions-demo-v1:')),rows=JSON.parse(localStorage.getItem(key));const release=JSON.parse(JSON.stringify(rows.find(d=>d.spec.id==='summarize_project_overdue')));release.spec.version='1.0.0';release.spec.name='已发布契约检查';release.spec.status='published';rows.push(release);localStorage.setItem(key,JSON.stringify(rows))});
 await page.reload();await page.getByRole('button',{name:'已发布契约检查',exact:true}).click();check(await page.getByLabel('参数类型 1').isDisabled(),'Published I/O contract cannot be edited');await button('修改契约').click();check((await page.locator('[data-form-error]').innerText()).includes('创建新版本'),'Published edit explains how to proceed');await button('新版本草稿').click();check(await page.getByLabel('版本',{exact:true}).inputValue()==='1.1.0'&&!await page.getByLabel('参数类型 1').isDisabled(),'New version unlocks contract while preserving release');

 await button('实现与测试').click();await page.getByLabel('测试参数 project').fill('project-42');await button('定义').click();await page.getByLabel('参数名称 1').fill('project_ref');await button('实现与测试').click();await button('JSON').click();check(await page.getByLabel('测试输入').inputValue().then(text=>{const input=JSON.parse(text);return input.project_ref.object_id==='project-42'&&!Object.hasOwn(input,'project')}),'Renaming parameters keeps form and JSON synchronized');
 check(errors.length===0,'No JS errors '+errors.join(';'));
 const local=new URL('./function-workbench.js',import.meta.url),publicJS=new URL('../../web/public/function-workbench.js',import.meta.url);check(fs.readFileSync(local,'utf8')===fs.readFileSync(publicJS,'utf8'),'HTML and Vue share identical controller');check(fs.readFileSync(new URL('./function-workbench.css',import.meta.url),'utf8')===fs.readFileSync(new URL('../../web/public/function-workbench.css',import.meta.url),'utf8'),'HTML and Vue share identical styles');
 console.log(`Functions: OK (${count} assertions${process.env.FUNCTION_API_AVAILABLE==='1'?', real expression API':''})`);
}finally{await browser.close()}
