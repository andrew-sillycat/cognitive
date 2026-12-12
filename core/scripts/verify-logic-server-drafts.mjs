// Browser integration for the existing editors; HTTP/SQL authorization is covered by Go tests.
import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve,extname} from 'node:path';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url);
const {chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const root=resolve('web/public'),drafts=new Map(),versions=new Map();
const server=createServer(async(req,res)=>{
 try{
  const url=new URL(req.url,'http://local'),path=url.pathname;
  res.setHeader('content-type','application/json');
  if(path==='/api/cognitive/logic'){res.end(JSON.stringify({items:[],summary:{total:0}}));return;}
  if(path==='/api/cognitive/logic-assets/drafts'){res.end(JSON.stringify({items:[...drafts.values()]}));return;}
  if(path.startsWith('/api/cognitive/logic-assets/drafts/')){
   const id=decodeURIComponent(path.split('/').at(-1));
   if(req.method==='PUT'){
    let raw='';for await(const chunk of req)raw+=chunk;const d=JSON.parse(raw);
    if(d.revision!==(drafts.get(id)?.revision||0)){res.statusCode=409;res.end('{"message":"revision conflict"}');return;}
    d.revision++;drafts.set(id,d);res.end(JSON.stringify(d));return;
   }
   res.end(JSON.stringify(drafts.get(id)));return;
  }
  if(path.startsWith('/api/cognitive/logic-assets/versions/')){
   const id=decodeURIComponent(path.split('/').at(-1));
   if(req.method==='POST'){
    let raw='';for await(const chunk of req)raw+=chunk;const request=JSON.parse(raw),d=drafts.get(id),key=id+'@'+request.version;
    if(request.revision!==d.revision||versions.has(key)){res.statusCode=409;res.end('{}');return;}
    const v={...structuredClone(d),version:request.version,created_at:new Date().toISOString(),created_by:'tester'};versions.set(key,v);res.end(JSON.stringify(v));return;
   }
   res.end(JSON.stringify({items:[...versions.values()].filter(v=>v.id===id)}));return;
  }
  if(path.startsWith('/api/cognitive/logic-assets/compare/')){
   const id=decodeURIComponent(path.split('/').at(-1)),old=versions.get(id+'@'+url.searchParams.get('before')),d=drafts.get(id);
   res.end(JSON.stringify({changes:old.name===d.name?[]:[{path:'/name',operation:'replace',before:old.name,after:d.name}]}));return;
  }
  if(path==='/'){res.setHeader('content-type','text/html; charset=utf-8');res.end('<link rel="stylesheet" href="/logic-workbench.css"><div data-logic-workbench></div><script src="/logic-workbench.js"></script>');return;}
  const file=resolve(root,'.'+path);if(!file.startsWith(root+'/'))throw Error('path');
  res.setHeader('content-type',({'.js':'text/javascript; charset=utf-8','.css':'text/css','.html':'text/html; charset=utf-8'})[extname(file)]||'application/octet-stream');res.end(await readFile(file));
 }catch(e){res.statusCode=500;res.end(String(e));}
});
await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
const base=process.env.LOGIC_BASE||`http://127.0.0.1:${server.address().port}`;
const getDraft=async id=>(await fetch(base+'/api/cognitive/logic-assets/drafts/'+id)).json();
const browser=await chromium.launch({channel:'chrome',headless:true});
const page=await browser.newPage();page.setDefaultTimeout(10000);const errors=[];page.on('pageerror',error=>errors.push(error.message));
try{
 await page.goto(base);
 await page.evaluate(()=>{
  const a=CognitiveLogicWorkbench.normalize({id:'legacy_rule',name:'旧规则',resolution:'deterministic'});a.local=true;
  localStorage.setItem('cognitive-logic-workbench-v1:'+JSON.stringify(['project','','','repository']),JSON.stringify([a]));
 });
 await page.reload();await page.locator('[data-open="legacy_rule"]').click();
 await page.getByRole('button',{name:'保存 / 导入草稿',exact:true}).click();
 await page.getByRole('button',{name:'保存草稿',exact:true}).waitFor();
 assert.equal((await getDraft('legacy_rule')).revision,1);
 assert.equal(await page.evaluate(()=>JSON.parse(localStorage.getItem('cognitive-logic-workbench-v1:'+JSON.stringify(['project','','','repository']))).length),1);
 await page.reload();await page.locator('.lg-meta').waitFor();
 assert.match(await page.locator('.lg-meta').innerText(),/服务端草稿/);
 await page.locator('summary').filter({hasText:'编辑草稿契约'}).click();
 await page.locator('[name="name"]').fill('更新规则');
 await page.route('**/api/cognitive/logic-assets/drafts/legacy_rule',route=>route.fulfill({status:409,contentType:'application/json',body:'{"message":"revision conflict"}'}));await page.getByRole('button',{name:'保存草稿',exact:true}).click();
 await page.locator('.lg-notice').filter({hasText:'409'}).waitFor();
 assert.equal(await page.locator('[name="name"]').inputValue(),'更新规则');
 assert.equal((await getDraft('legacy_rule')).name,'旧规则');
 await page.unroute('**/api/cognitive/logic-assets/drafts/legacy_rule');await page.getByRole('button',{name:'保存草稿',exact:true}).click();
 await page.locator('.lg-notice').filter({hasText:'已保存到服务端'}).waitFor();
 assert.equal((await getDraft('legacy_rule')).revision,2);
 await page.locator('[name="debugView"]').selectOption('versions');
 await page.getByRole('textbox',{name:'快照版本号'}).fill('1.0.0');
 await page.getByRole('button',{name:'保存版本快照',exact:true}).click();
 await page.locator('[data-version-status]').filter({hasText:'版本快照已保存'}).waitFor();
 await page.getByRole('button',{name:'与已保存草稿对比',exact:true}).click();
 await page.locator('[data-version-diff]').filter({hasText:'没有内容差异'}).waitFor();
 await page.locator('summary').filter({hasText:'编辑草稿契约'}).click();
 await page.locator('[name="name"]').fill('版本后修改');
 await page.getByRole('button',{name:'保存版本快照',exact:true}).click();
 await page.locator('[data-version-status]').filter({hasText:'请先保存当前草稿'}).waitFor();
 await page.getByRole('button',{name:'保存草稿',exact:true}).click();
 await page.locator('.lg-notice').filter({hasText:'已保存到服务端'}).waitFor();
 await page.getByRole('button',{name:'与已保存草稿对比',exact:true}).click();
 await page.locator('[data-version-diff]').filter({hasText:'/name'}).waitFor();

 await page.goto(base+'/?workspace_id=B');await page.locator('[data-open="legacy_rule"]').click();
 assert.equal(await page.locator('h1').innerText(),'版本后修改');
 if(process.env.LOGIC_BASE){
  await page.goto(base);await page.getByRole('button',{name:'导入旧资产',exact:true}).click();
  await page.getByRole('combobox',{name:'迁移来源版本'}).locator('option').first().waitFor({state:'attached'});
  await page.getByRole('button',{name:'导入所选版本',exact:true}).click();
  await page.locator('h1').filter({hasText:'旧文本处理'}).waitFor();
  const migratedId=new URL(page.url()).searchParams.get('logic_id');
  assert.equal((await getDraft(migratedId)).origin.id,'legacy_format');
  assert.equal((await getDraft(migratedId)).contract.value_bindings.inputs.input.definition.constraints.min_length,1);
  await page.locator('[name="debugView"]').selectOption('versions');
  await page.getByRole('button',{name:'设为生效版本',exact:true}).click();
  await page.locator('[data-version-status]').filter({hasText:'当前生效版本：1.0.0'}).waitFor();
  await page.getByRole('textbox',{name:'生效版本输入 JSON'}).fill('{"input":"ok"}');
  await page.getByRole('button',{name:'执行生效版本',exact:true}).click();
  await page.locator('[data-runtime-result]').filter({hasText:'执行完成'}).waitFor();
  assert.match(await page.locator('[data-runtime-result]').innerText(),/ok!/);
  assert.match(await page.locator('[data-runtime-result]').innerText(),/value_type/);
  await page.getByRole('textbox',{name:'生效版本输入 JSON'}).fill('{"input":""}');
  await page.getByRole('button',{name:'执行生效版本',exact:true}).click();
  await page.locator('[data-runtime-result]').filter({hasText:'执行失败'}).waitFor();

  await page.locator('summary').filter({hasText:'编辑草稿契约'}).click();
  await page.locator('[name="name"]').fill('已编辑的迁移资产');
  await page.getByRole('button',{name:'保存草稿',exact:true}).click();
  await page.locator('.lg-notice').filter({hasText:'已保存到服务端'}).waitFor();
  assert.equal((await getDraft(migratedId)).origin.id,'legacy_format');
  assert.equal((await getDraft(migratedId)).contract.value_bindings.inputs.input.definition.constraints.min_length,1);
  await page.goto(base);await page.getByRole('button',{name:'导入旧资产',exact:true}).click();
  await page.getByRole('combobox',{name:'迁移来源版本'}).locator('option').first().waitFor({state:'attached'});
  await page.getByRole('button',{name:'导入所选版本',exact:true}).click();
  await page.locator('h1').filter({hasText:'已编辑的迁移资产'}).waitFor();
  await page.goto(base);await page.getByRole('button',{name:'导入旧资产',exact:true}).click();
  await page.getByRole('combobox',{name:'迁移来源类型'}).selectOption('logic');
  await page.getByRole('combobox',{name:'迁移来源版本'}).locator('option').first().waitFor({state:'attached'});
  await page.getByRole('button',{name:'导入所选版本',exact:true}).click();
  await page.locator('h1').filter({hasText:'旧基础逻辑'}).waitFor();
  assert.equal((await getDraft(new URL(page.url()).searchParams.get('logic_id'))).origin.kind,'logic');
 }
 if(process.env.LOGIC_BASE){
  const definition={id:'eligible',name:'开户资格',purpose:'判断年龄条件',contract:{inputs:[{name:'age',type:'Integer',required:true}],output:{name:'eligible',type:'Boolean'}},implementation:{kind:'rule',config:{editor:{rules:[{fact:'age',operator:'gt',value:'17'}]}}},revision:0};
  const write=async(path,body,method='POST')=>{const response=await fetch(base+path,{method,headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});assert.equal(response.status,200);return response.json();};
  await write('/api/cognitive/logic-assets/drafts/eligible',definition,'PUT');
  await write('/api/cognitive/logic-assets/versions/eligible',{version:'1.0.0',revision:1});
  await page.goto(base);await page.locator('[data-open="eligible"]').click();
  await page.locator('[name="debugView"]').selectOption('versions');
  await page.getByRole('button',{name:'设为生效版本',exact:true}).click();
  await page.locator('[data-version-status]').filter({hasText:'当前生效版本：1.0.0'}).waitFor();
  await page.getByRole('textbox',{name:'生效版本输入 JSON'}).fill('{"age":16}');
  await page.getByRole('button',{name:'执行生效版本',exact:true}).click();
  await page.locator('[data-runtime-result]').filter({hasText:'执行完成'}).waitFor();
  assert.match(await page.locator('[data-runtime-result]').innerText(),/"output": false/);
  await page.getByRole('button',{name:'查看运行记录',exact:true}).click();
  await page.locator('[data-runtime-result]').filter({hasText:'最近运行'}).waitFor();
  assert.match(await page.locator('[data-runtime-result]').innerText(),/"version": "1.0.0"/);
  await page.getByRole('tab',{name:'运行实现',exact:true}).click();
  await page.getByRole('combobox',{name:'规则实现方式'}).selectOption('expression');
  await page.getByRole('textbox',{name:'Logic 表达式',exact:true}).fill('age >= 21');
  await page.getByRole('button',{name:'保存草稿',exact:true}).click();
  await page.locator('.lg-notice').filter({hasText:'已保存到服务端'}).waitFor();
  await page.getByRole('textbox',{name:'快照版本号'}).fill('2.0.0');
  await page.getByRole('button',{name:'保存版本快照',exact:true}).click();
  await page.locator('[data-version-status]').filter({hasText:'版本快照已保存'}).waitFor();
  await page.locator('[data-activate-version="2.0.0"]').click();
  await page.locator('[data-version-status]').filter({hasText:'当前生效版本：2.0.0'}).waitFor();
  await page.getByRole('textbox',{name:'生效版本输入 JSON'}).fill('{"age":20}');
  await page.getByRole('button',{name:'执行生效版本',exact:true}).click();
  await page.locator('[data-runtime-result]').filter({hasText:'执行完成'}).waitFor();
  assert.match(await page.locator('[data-runtime-result]').innerText(),/"stage": "expression"/);
  assert.match(await page.locator('[data-runtime-result]').innerText(),/"output": false/);

 }
 await page.goto(base);
 await page.getByRole('button',{name:'＋ 新建 Logic',exact:true}).click();
 await page.getByRole('textbox',{name:'新 Logic 名称'}).fill('代码草稿');
 await page.getByRole('combobox',{name:'Logic 构建方式'}).selectOption('code');
 await page.getByRole('button',{name:'创建',exact:true}).click();
 await page.getByRole('tab',{name:'运行实现',exact:true}).click();
 await page.getByRole('textbox',{name:'Logic Python 代码'}).fill("def main(inputs):\n    return inputs['input'].upper()\n");
 await page.getByRole('button',{name:'保存 / 导入草稿',exact:true}).click();
 await page.locator('.lg-notice').filter({hasText:'已保存到服务端'}).waitFor();
 const codeId=new URL(page.url()).searchParams.get('logic_id');
 assert.equal((await getDraft(codeId)).implementation.kind,'code');
 await page.reload();await page.locator('.lg-meta').waitFor();
 await page.getByRole('tab',{name:'运行实现',exact:true}).click();
 assert.match(await page.getByRole('textbox',{name:'Logic Python 代码'}).inputValue(),/upper/);
 if(process.env.LOGIC_SCREENSHOT)await page.screenshot({path:process.env.LOGIC_SCREENSHOT,fullPage:true});
 if(process.env.LOGIC_BASE&&process.env.LOGIC_CODE_TEST_IMAGE){
  await page.locator('[name="debugView"]').selectOption('versions');
  await page.getByRole('textbox',{name:'快照版本号'}).fill('1.0.0');
  await page.getByRole('button',{name:'保存版本快照',exact:true}).click();
  await page.locator('[data-version-status]').filter({hasText:'版本快照已保存'}).waitFor();
  await page.getByRole('button',{name:'设为生效版本',exact:true}).click();
  await page.locator('[data-version-status]').filter({hasText:'当前生效版本：1.0.0'}).waitFor();
  await page.getByRole('textbox',{name:'生效版本输入 JSON'}).fill('{"input":"hello"}');
  await page.getByRole('button',{name:'执行生效版本',exact:true}).click();
  await page.locator('[data-runtime-result]').filter({hasText:'执行完成'}).waitFor();
  assert.match(await page.locator('[data-runtime-result]').innerText(),/HELLO/);
  assert.match(await page.locator('[data-runtime-result]').innerText(),/"stage": "code"/);
 }

 const graph={mode:'aip-logic-function',blocks:[],output:{name:'result',type:'String'}};
 const ai=await page.evaluate(graph=>{
  const a=CognitiveLogicWorkbench.normalize({id:'ai_draft',name:'编排草稿',blockGraph:graph});a.local=true;return CognitiveLogicWorkbench.toAsset(a);
 },graph);await fetch(base+'/api/cognitive/logic-assets/drafts/'+ai.id,{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(ai)});
 await page.goto(base);await page.locator('[data-open="ai_draft"]').click();
 await page.locator('#logicName').waitFor();await page.locator('#logicName').fill('编排已保存');
 await page.getByRole('button',{name:'保存',exact:true}).click();
 await page.locator('#savedState').filter({hasText:'服务端草稿'}).waitFor();
 assert.equal((await getDraft(ai.id)).name,'编排已保存');assert.equal((await getDraft(ai.id)).revision,2);
 await page.reload();await page.locator('#logicName').waitFor();
 assert.equal(await page.locator('#logicName').inputValue(),'编排已保存');

 const insertExpression=page.locator('[data-insert-container="root"]').first();
 await insertExpression.locator('..').hover();await insertExpression.click();
 await page.locator('[data-flow-action="expression"]').click();
 await page.getByRole('textbox',{name:'表达式',exact:true}).fill('6 * 7');
 await page.locator('#outputType').selectOption('Number');
 await page.locator('#outputSource').selectOption('expression_result');
 if(process.env.LOGIC_BASE){
  const insertCall=page.locator('[data-insert-container="root"][data-insert-index="1"]');
  await insertCall.locator('..').hover();await insertCall.click();await page.locator('[data-flow-action="logic"]').click();
  await page.getByRole('textbox',{name:'Logic 标识',exact:true}).fill('eligible');
  await page.getByRole('textbox',{name:'调用版本',exact:true}).fill('2.0.0');
  await page.getByRole('textbox',{name:'参数映射 JSON',exact:true}).fill('{"age":"expression_result"}');
  await page.getByRole('textbox',{name:'节点输出类型',exact:true}).last().fill('Boolean');
 }

 await page.getByRole('button',{name:'保存',exact:true}).click();
 await page.locator('#savedState').filter({hasText:'服务端草稿'}).waitFor();
 await page.evaluate(()=>openWorkbenchView('versions'));
 await page.getByRole('textbox',{name:'快照版本号'}).fill('1.0.0');
 await page.getByRole('button',{name:'保存版本快照',exact:true}).click();
 await page.locator('[data-version-status]').filter({hasText:'版本快照已保存'}).waitFor();

 if(process.env.LOGIC_BASE){
  await page.getByRole('button',{name:'设为生效版本',exact:true}).click();
  await page.locator('[data-version-status]').filter({hasText:'当前生效版本：1.0.0'}).waitFor();
  await page.getByRole('button',{name:'执行生效版本',exact:true}).click();
  await page.locator('[data-runtime-result]').filter({hasText:'执行完成'}).waitFor();
  assert.match(await page.locator('[data-runtime-result]').innerText(),/"output": 42/);
  assert.match(await page.locator('[data-runtime-result]').innerText(),/"stage": "orchestration"/);
  await page.getByRole('button',{name:'查看依赖',exact:true}).click();
  await page.locator('[data-version-diff]').filter({hasText:'固定版本依赖'}).waitFor();
  assert.match(await page.locator('[data-version-diff]').innerText(),/eligible/);
  assert.match(await page.locator('[data-version-diff]').innerText(),/2.0.0/);
  await page.getByRole('button',{name:'查看影响',exact:true}).click();
  await page.locator('[data-version-diff]').filter({hasText:'反向引用影响'}).waitFor();
 }
 assert.deepEqual(errors,[]);
 console.log('PASS: import retains source; save/reload; stale-save protection; shared project visibility; native orchestration save/reload; immutable version snapshots and comparisons');
}catch(error){console.error({url:page.url(),errors,body:await page.locator('body').innerText()});throw error;}finally{await browser.close();await new Promise(resolve=>server.close(resolve));}
