// Shared Groups workflow on the original HTML engineering project.
// Real authorization and SQL persistence are covered by handlers_groups_test.go.
import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url);
const {chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const browser=await chromium.launch({channel:process.env.BROWSER_CHANNEL||'chrome',headless:true});
const context=await browser.newContext({viewport:{width:1512,height:1000}});
const base=process.env.UX_BASE_URL?new URL(process.env.UX_BASE_URL):new URL('./',import.meta.url);
const errors=[],page=await context.newPage();
context.on('page',p=>p.on('pageerror',e=>errors.push(e.message)));
page.on('pageerror',e=>errors.push(e.message));
let assertions=0;
const check=(v,m)=>{assert.ok(v,m);assertions++};
const params='ux_workbench=project&ux_scope=project&ux_demo=1';
const fixtures={'business-map-entity.html':'government-kos-object-catalog','business-map-data-standard.html':'data-standard-registry-demo'};
async function visit(file,extra='',target=page){await target.goto(new URL(file+'?'+params+(fixtures[file]?'&fixture='+fixtures[file]:'')+extra,base).href);await target.waitForTimeout(150)}
const stored=()=>page.evaluate(()=>CognitiveGroups.read());
const objectRow=()=>page.locator('#entityTableBody tr').filter({has:page.locator('.t-name').filter({hasText:/^Task /})});
async function save(){await page.locator('.otg-dialog button[type=submit]').click()}
try{
 await visit('business-map-entity.html','&view=groups');
 check(await page.locator('[data-group]').count()===13,'Same eleven flat groups plus all and ungrouped');
 check(await page.locator('#entityTotal').textContent()==='20','All original object definitions retained');
 await page.locator('[data-group="followup"]').check();
 check(await page.locator('#entityTotal').textContent()==='7','Group filters objects');
 check(await objectRow().locator('.otg-chip').count()===4,'Object has multiple memberships');
 const identity=await objectRow().locator('.t-name').textContent();
 await page.locator('#entityDomainFilter').selectOption('组织');check(await page.locator('#entityTotal').textContent()==='3','Domain and group filters compose');
 await page.locator('#entitySearch').fill('Organization');check(await page.locator('#entityTotal').textContent()==='1','Search composes with Groups');
 await visit('business-map-entity.html','&group=ungrouped');check((await page.locator('#entityTableBody tr:visible').innerText()).includes('LegacyCase'),'Ungrouped derived from absent memberships');
 await visit('business-map-entity.html','&group=followup,evidence');check(await page.locator('#entityTotal').textContent()==='10','OR filter deduplicates shared Document');
 await page.reload();check(new URL(page.url()).searchParams.get('group')==='followup,evidence','URL restores multiple selected groups');
 await visit('groups.html');
 await page.locator('#newGroup').click();await page.locator('[name=name]').fill('统一客户协作');await save();
 const g=(await stored()).groups.find(g=>g.name==='统一客户协作');
 check(!!g&&!Object.hasOwn(g,'parent_id'),'One stable flat group created');
 for(const file of ['glossary.html','business-map-data-standard.html','business-map-entity.html']){
  await visit(file);check(await page.locator(`[data-group="${g.id}"]`).count()===1,'Shared group visible in '+file);
 }
 await visit('glossary.html');await page.locator('#termBody .ag-membership').first().click();
 await page.locator(`.otg-dialog input[value="${g.id}"]`).check();await save();
 await page.locator(`[data-group="${g.id}"]`).click();check(await page.locator('#termCount').textContent()==='1 / 10 条','Term joins shared group');
 await visit('business-map-data-standard.html');await page.locator('#stdTableBody [data-groups-for]').first().click();
 await page.locator(`.otg-dialog input[value="${g.id}"]`).check();await save();await page.locator(`[data-group="${g.id}"]`).click();
 check(await page.locator('#standardTotal').textContent()==='1','Versioned Value Type joins same group');
 await visit('business-map-entity.html','&group=followup');await objectRow().locator('.otg-membership').click();
 await page.locator(`.otg-dialog input[value="${g.id}"]`).check();await save();
 check(await objectRow().locator('.otg-chip').count()===5&&await objectRow().locator('.t-name').textContent()===identity,'Adding membership preserves object identity and old groups');
 check(await page.evaluate(()=>CognitiveWorkspace.readDraft().items.length)===0,'Grouping creates no semantic definition ChangeSet');
 await visit('groups.html','&group='+g.id);
 check(await page.locator('.ag-table tbody tr').count()===3,'Manager has three typed members');
 for(const kind of ['terminology','value_type','object_type']){
  await page.locator(`[data-kind="${kind}"]`).click();check(await page.locator('.ag-table tbody tr').count()===1,'Per-type member projection '+kind);
 }
 await page.locator('#editGroup').click();await page.locator('[name=name]').fill('统一客户全景');await save();
 check((await stored()).groups.find(x=>x.id===g.id).name==='统一客户全景','Rename preserves stable ID');
 await page.locator('#newGroup').click();await page.locator('[name=name]').fill('统一客户全景');await save();check((await page.locator('.otg-error').textContent()).includes('不重复'),'Duplicate names rejected');await page.getByRole('button',{name:'关闭分组面板'}).click();
 // A stale dialog cannot overwrite a newer edit in another tab.
 await page.locator('#editGroup').click();await page.locator('[name=name]').fill('过期更新');
 const other=await context.newPage();await visit('groups.html','&group='+g.id,other);await other.locator('#editGroup').click();await other.locator('[name=name]').fill('并发新名称');await other.locator('.otg-dialog button[type=submit]').click();
 await save();check((await page.locator('.otg-error').textContent()).includes('其他页面'),'Stale editor gets a visible conflict');
 check((await stored()).groups.find(x=>x.id===g.id).name==='并发新名称','Latest edit preserved');await page.getByRole('button',{name:'关闭分组面板'}).click();await other.close();
 for(const file of ['glossary.html','business-map-data-standard.html','business-map-entity.html']){await visit(file);check((await page.locator(`[data-group="${g.id}"]`).evaluate(el=>(el.closest('label')||el).textContent)).includes('并发新名称'),'Rename shared across '+file)}
 await visit('groups.html','&group='+g.id);await page.locator('#editGroup').click();page.once('dialog',dialog=>dialog.accept());await page.locator('.otg-delete').click();
 check(!(await stored()).groups.some(x=>x.id===g.id),'Remove group and member associations');
 for(const [file,selector,total] of [['glossary.html','#termCount','10 / 10 条'],['business-map-data-standard.html','#standardTotal','14'],['business-map-entity.html','#entityTotal','20']]){await visit(file);check(await page.locator(selector).textContent()===total,'Group deletion preserves definitions '+file)}
 await visit('groups.html','&workspace_id=other-project');check(!(await stored()).audit.length,'Other project has an independent registry');
 const legacy=JSON.stringify({groups:[{id:'legacy-custom',name:'旧分组',owner:'old-owner',member_refs:['object://Task']}],audit:[]});
 await page.evaluate(raw=>{localStorage.setItem('cognitive-object-type-groups-demo-v1',raw);localStorage.removeItem('cognitive-asset-groups-demo-v2:project:migrate-project')},legacy);
 await visit('business-map-entity.html','&workspace_id=migrate-project&group=legacy-custom');check(await page.locator('#entityTotal').textContent()==='1','Legacy object group migrates to typed shared ref');
 check(await page.evaluate(()=>localStorage.getItem('cognitive-object-type-groups-demo-v1'))===legacy,'Legacy original bytes preserved');
 await page.goto(new URL('groups.html?ux_demo=1&ux_scope=enterprise',base).href);check(!(await stored()).groups.some(x=>x.id==='legacy-custom'),'Unscoped legacy groups never leak into enterprise');
 await visit('business-map-entity.html');check(await page.locator('.otg-rail,.otg-layout').count()===0,'Object list preserves two-part layout');
 check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Desktop has no page overflow');
 await page.screenshot({path:'/tmp/unified-groups-objects.png',fullPage:true});
 await page.setViewportSize({width:390,height:844});
 for(const file of ['groups.html','business-map-entity.html','glossary.html','business-map-data-standard.html']){await visit(file);check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Mobile local scrolling '+file)}
 await page.goto(new URL('business-map-entity.html?fixture=unknown&view=groups',base).href);check(await page.locator('.otg-filter').count()===0,'Unknown fixture keeps gate');
 await page.goto(new URL('business-map-entity.html?kos_id=real&release_id=real%401&view=groups',base).href);check(await page.locator('.otg-filter').count()===0,'Real repository refs never get sample groups');
 check(errors.length===0,'No JavaScript errors '+errors.join('; '));
 console.log(`Unified Groups: OK (${assertions} assertions)`);
}finally{await browser.close()}
