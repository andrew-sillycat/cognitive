import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),{chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const base=process.env.UX_BASE_URL||'http://127.0.0.1:55268/';
const browser=await chromium.launch({channel:'chrome',headless:true}),context=await browser.newContext({viewport:{width:1512,height:1000}}),page=await context.newPage(),errors=[];let checks=0;
page.on('pageerror',e=>errors.push(e.message));const check=(v,m)=>{assert.ok(v,m);checks++};
const query='ux_workbench=shared&ux_scope=domain&workspace_id=demo-supervision&ux_mode=change&ux_demo=1';
const visit=(file,extra='')=>page.goto(new URL(file+'?'+query+extra,base).href);
try{
 await visit('entity-workbench.html','&fixture=task-entity-workbench');await page.getByRole('tab',{name:/Action Types/}).waitFor();
 check(await page.getByRole('tab').count()===4,'Four primary capabilities');
 check(await page.locator('#objectSchemaPanel').isVisible(),'Schema is default');
 await page.getByRole('tab',{name:/Action Types/}).click();
 check(!await page.locator('#objectSchemaPanel').isVisible(),'Schema stays mounted but hidden');
 check(await page.locator('#objectCapabilitiesPanel .oc-panel tbody tr').count()===2,'Existing Task sample actions aggregate');
 check(await page.locator('.oc-transition').count()===2,'Explicit transitions shown');
 await page.locator('#objectCapabilitiesPanel .oc-panel summary').first().click();check((await page.locator('#objectCapabilitiesPanel .oc-panel pre').first().textContent()).includes('target_entity'),'Match reason visible');
 await page.getByRole('button',{name:'打开目录 ↗'}).click();await page.waitForURL('**/business-map-action.html?**');
 check(await page.locator('#actionObjectFilter').inputValue()==='Task','Action directory object preset');
 check(await page.locator('#actionRows tr:visible').count()===2,'Action directory remains filtered');
 check(new URL(page.url()).searchParams.get('ux_scope')==='domain','Scope survives navigation');
 await visit('entity-workbench.html','&fixture=task-entity-workbench&tab=queries');
 check(await page.getByRole('tab',{name:/Functions/}).getAttribute('aria-selected')==='true','Primary tab deep link');
 check((await page.locator('#objectCapabilitiesPanel').innerText()).includes('没有匹配声明'),'No fabricated query assets');
 // Saved query in the exact namespace, plus an input-only calculation and another workspace.
 await page.evaluate(()=>{const row=(id,mode,reads,object='Task')=>({spec:{id,name:id,version:'0.1.0',status:'draft',mode,ontology_version:'1.0.0',allowed_reads:reads,inputs:[{name:'task',kind:'object_snapshot',object_type_ref:object}],outputs:[]},implementation:{kind:'python',body:''},revision:1,binding_status:'implementation_pending'});localStorage.setItem('cognitive-functions-demo-v1:scope=domain&workspace_id=demo-supervision',JSON.stringify([row('task_query','ontology_query',[{object_type:'Task',properties:['status'],links:['assigned_to']}]),row('snapshot_calc','calculation',[]),row('archive_query','ontology_query',[{object_type:'TaskArchive',properties:['status'],links:[]}],'TaskArchive')]));localStorage.setItem('cognitive-functions-demo-v1:scope=domain&workspace_id=other',JSON.stringify([row('foreign_query','ontology_query',[{object_type:'Task',properties:[],links:[]}])]))});
 await page.reload();await page.locator('#objectCapabilitiesPanel .oc-panel tbody tr').waitFor();
 check(await page.locator('#objectCapabilitiesPanel .oc-panel tbody tr').count()===1,'Queries match explicit read declaration and namespace');
 check((await page.locator('#objectCapabilitiesPanel .oc-panel tbody').innerText()).includes('status')&&(await page.locator('#objectCapabilitiesPanel .oc-panel tbody').innerText()).includes('assigned_to'),'Read properties and links shown');
 await page.getByRole('button',{name:'编辑定义 ↗'}).click();await page.waitForURL('**/functions.html?**');await page.getByRole('heading',{name:/task_query/}).waitFor();
 check(new URL(page.url()).searchParams.get('function_id')==='task_query','Function exact deep link');
 await page.getByRole('button',{name:'← Functions'}).click();
 check(await page.getByLabel('关联对象').inputValue()==='Task','Function object preset');
 check(await page.locator('.fx-directory tbody tr').count()===1,'Function directory uses same query-only matching');
 await page.getByLabel('关联对象').selectOption('TaskArchive');check(await page.locator('.fx-directory tbody tr').count()===1&&(await page.locator('.fx-directory tbody').innerText()).includes('archive_query'),'No prefix false positives');
 await page.getByLabel('关联对象').selectOption('');check(await page.locator('.fx-directory tbody tr').count()===3,'Clear object filter');
 await visit('entity-workbench.html','&fixture=task-entity-workbench&tab=logics');check((await page.locator('#objectCapabilitiesPanel').innerText()).includes('没有匹配声明'),'Unknown logic coverage not fabricated');
 await page.getByRole('tab',{name:/Schema/}).click();await page.locator('[data-section=relations]').click();check(await page.locator('#pane-relations').isVisible(),'Schema retains Link Types');check(await page.locator('#objectRelations tbody tr').count()===2,'Existing relation declarations available');
 await page.locator('[data-section=features]').click();check(await page.locator('#featureTable').isVisible(),'Existing property editor preserved');
 for(const width of [1280,390]){await page.setViewportSize({width,height:900});await page.getByRole('tab',{name:/Action Types/}).click();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'No overflow '+width)}
 await page.setViewportSize({width:1512,height:1000});await page.screenshot({path:'/tmp/object360-desktop.png',fullPage:true});
 if(process.env.UX_API_CONNECTED==='1'){
  await page.goto(new URL('entity-workbench.html?entity_type_ref=object%3A%2F%2FSupervisionTask&ux_scope=domain&workspace_id=demo-supervision&ux_mode=change&tab=queries',base).href);await page.locator('body:not(.entity-context-pending)').waitFor();check((await page.locator('.object-title').innerText()).includes('SupervisionTask'),'Real original page uses active schema');check(!(await page.locator('.object-title').innerText()).startsWith('Task ·'),'No Task fallback');await page.getByRole('tab',{name:/Schema/}).click();check((await page.locator('#objectSchemaPanel').innerText()).includes('supervision_task_id'),'Original schema comes from Go snapshot');
 }
 check(errors.length===0,'No browser exceptions: '+errors.join(', '));console.log('Object 360 browser verification: OK ('+checks+' assertions)');
}finally{await browser.close()}
