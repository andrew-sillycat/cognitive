// Exercise the existing Value Types page and the common scoped draft workflow.
import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url);
const {chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const browser=await chromium.launch({channel:process.env.BROWSER_CHANNEL||'chrome',headless:true});
const context=await browser.newContext({viewport:{width:1512,height:1000}});
const page=await context.newPage(),errors=[];
page.on('pageerror',error=>errors.push(error.message));
const base=process.env.UX_BASE_URL?new URL(process.env.UX_BASE_URL):new URL('./',import.meta.url);
const params='fixture=data-standard-registry-demo&ux_workbench=project&ux_scope=project&ux_demo=1';
let assertions=0;
function check(value,message){assert.ok(value,message);assertions++}
async function visit(query=params,file='business-map-data-standard.html'){await page.goto(new URL(file+'?'+query,base).href);await page.waitForTimeout(220)}
async function total(){return Number(await page.locator('#standardTotal').textContent())}
async function category(id){await page.locator(`[data-group="${id}"]`).click()}
async function openForm(){if(!await page.locator('#standardDialog').isVisible())await page.locator('#createStandard').click()}
async function fillDraft(code,label){
 await page.locator('#draftCode').fill(code);await page.locator('#draftLabel').fill(label);await page.locator('#draftEn').fill(code.toLowerCase().replaceAll('-','_'));
 await page.locator('#draftTopic').selectOption('customer');await page.locator('#draftSource').fill('制度与字段契约');await page.locator('#draftRule').fill('客户联系字段，复用相同校验。');
}
async function save(){await page.locator('#standardDialog button[type="submit"]').click()}
try{
 await visit();
 check(await page.locator('.standard-page-head h1').textContent()==='Value Types','Catalog uses the new type name');
 const nav=await page.locator('[data-nav-item="ontology"] .dn-sub-link').allTextContents();
 for(const label of ['Terminology','Value Types','Object Types','Link Types','Logic','Functions','Action Types'])check(nav.includes(label),'Ontology navigation names '+label);
 check(await total()===14,'All existing Value Types retained');
 check(await page.locator('#stdTableBody tr').count()===8,'Pagination limits visible rows');
 check(await page.locator('[data-group="customer"] b').textContent()==='8'&&await page.locator('[data-group="finance"] b').textContent()==='4'&&await page.locator('[data-group="common"] b').textContent()==='2','Business taxonomy has correct unfiltered counts');
 check(await page.locator('.std-tree-branch').count()===0,'Shared Groups are flat');
 await category('customer');check(await total()===8,'Domain filters Value Types');
 await category('organization');check(await total()===1,'Cross-asset organization group filters Value Types');await category('customer');
 await page.locator('#standardSearch').fill('移动电话');check(await total()===1,'Search includes terminology synonyms');
 check(new URL(page.url()).searchParams.get('group')==='customer','Filter context is addressable');
 await page.reload();check(await total()===1&&await page.locator('#standardSearch').inputValue()==='移动电话','Reload restores taxonomy and search');
 await page.locator('.std-name-link').click();
 check(await page.locator('#detailView h1').textContent().then(s=>s.includes('手机号码')),'Detail resolves exact Value Type');
 check((await page.locator('#detailView').innerText()).includes('Customer.mobile')&&(await page.locator('#detailView').innerText()).includes('^1[3-9]'),'Detail preserves bindings and regex');
 check((await page.locator('.std-term-card').innerText()).includes('移动电话'),'Terminology stays referenced with synonyms');
 await page.locator('.std-back').click();check(await total()===1&&new URL(page.url()).searchParams.get('group')==='customer','Return restores list context');
 await page.locator('#clearFilters').click();await page.locator('#standardSearch').fill('客户编号');check(await total()===1,'Chinese display names are searchable independently from terminology');
 await page.locator('#clearFilters').click();await category('finance');await page.locator('#standardDomainFilter').selectOption('range');await page.locator('#standardStatusFilter').selectOption('draft');
 check(await total()===1,'Taxonomy, constraint and lifecycle filters compose');
 await page.locator('#standardSearch').fill('absent');check(await page.locator('#standardEmpty').isVisible()&&await total()===0,'Empty result has reset path');
 await page.locator('#standardEmpty button').click();check(await total()===14,'Reset clears all filters');
 await page.getByRole('button',{name:'下一页',exact:true}).click();check(await page.locator('#stdTableBody tr').count()===6,'Next page shows remaining items');
 await page.getByRole('combobox',{name:'每页条数'}).selectOption('15');check(await page.locator('#stdTableBody tr').count()===14,'Page size resets page and shows all items');
 await page.locator('.std-name-link').filter({hasText:'币种代码'}).click();
 check(await page.locator('.codeset-table tbody tr').count()===4,'Code Set detail retains enumerated codes');
 check(await page.locator('.badge-type').textContent()==='string','Legacy enum is displayed as string with a Code Set constraint');
 await page.locator('.std-star').click();check(await page.locator('.std-star').getAttribute('aria-pressed')==='true','Value Type can be starred');
 await page.goto(new URL('ontology-definition-library.html?ux_workbench=project&ux_scope=project&ux_demo=1',base).href);
 const favorite=page.locator('.dn-library-activity article').filter({has:page.getByRole('heading',{name:'星标资产'})}).locator('.dn-activity-row a').filter({hasText:'币种代码'});
 check(await favorite.count()===1,'Homepage shows actual starred Value Type');await favorite.click();
 check(new URL(page.url()).searchParams.get('std')==='DS-CUR-001@1.0.0','Favorite returns to exact immutable version');
 check(await page.locator('.std-star').getAttribute('aria-pressed')==='true','Favorite survives navigation');
 await visit();const width=await page.locator('.std-workspace').evaluate(el=>el.getBoundingClientRect().width);
 await page.getByRole('button',{name:'收起分组目录',exact:true}).click();
 check(await page.locator('.std-workspace').evaluate(el=>el.getBoundingClientRect().width)>width+150,'Collapsing directory gives space to table');
 await page.reload();check(!await page.locator('.std-directory').isVisible(),'Collapse preference survives refresh');
 await page.locator('#expandDirectory').click();check(await page.locator('.std-directory').isVisible(),'Directory restores');
 check(await page.locator('.kos-fixture-banner').count()===0,'Value Types has no sample data banner');
 await openForm();await fillDraft('DS-UX-001','客户联系标识');await page.locator('#draftConstraint').fill('[');await save();
 check((await page.locator('#standardFormError').textContent()).includes('正则表达式'),'Invalid regex is rejected without losing input');
 await page.locator('#draftConstraint').fill('^[A-Z]{3}$');await page.locator('#draftMaxLength').fill('3');await save();
 check(!await page.locator('#standardDialog').isVisible(),'Valid Value Type saves');
 const saved=await page.evaluate(()=>CognitiveWorkspace.readDraft());check(saved.items.length===1&&saved.items[0].kind==='ValueType'&&saved.items[0].data.max_length===3,'Creation records typed scoped ChangeSet with constraints');
 await page.reload();check(await total()===15,'New draft survives refresh');await page.locator('.std-name-link').filter({hasText:'客户联系标识'}).click();
 await page.getByRole('button',{name:'编辑草稿',exact:true}).click();check(await page.locator('#draftCode').isEditable()===false,'Draft edit retains stable ID');
 await page.locator('#draftLabel').fill('客户联系代码');await save();await page.reload();check((await page.locator('#detailView h1').textContent()).includes('客户联系代码'),'Edited draft survives refresh');
 await page.locator('[data-review]').click();check((await page.locator('#dnDraftReview').innerText()).includes('Value Type · 客户联系代码'),'Review shows ValueType change');
 await page.locator('#dnDraftReview [data-submit]').click();check(await page.evaluate(()=>CognitiveWorkspace.readDraft().status)==='submitted','Draft follows shared review flow');
 await visit(params.replace('ux_workbench=project&ux_scope=project','ux_workbench=shared&ux_scope=domain')+'&new=1');
 check(await total()===14&&!await page.locator('#standardDialog').isVisible(),'Published domain hides project drafts and blocks direct creation');
 await page.locator('[data-propose]').click();await openForm();await fillDraft('DS-DOMAIN-UX','领域联系代码');await save();
 check(await page.evaluate(()=>CognitiveWorkspace.readDraft().scope)==='domain','Domain proposal saves in domain scope');
 await visit(params.replace('ux_workbench=project&ux_scope=project','ux_workbench=shared&ux_scope=enterprise')+'&ux_mode=change');
 check(await total()===14&&await page.evaluate(()=>CognitiveWorkspace.readDraft().items.length)===0,'Enterprise proposal is isolated from domain and project');
 await page.goto(new URL('ontology-definition-library.html?ux_workbench=shared&ux_scope=enterprise&ux_demo=1',base).href);
 check(await page.locator('.dn-library-activity article').filter({has:page.getByRole('heading',{name:'星标资产'})}).locator('.dn-activity-row').count()===0,'Favorites are isolated by scope');
 await visit();
 const legacyText=await page.evaluate(()=>{
  const legacy={code:'DS-LEGACY-UX',version:'0.1.0',label:'兼容旧标准草稿',en:'legacy_contact',term_ref:'term.mobile',data_type:'string',domain:'free',format:'^[A-Z]+$',business_rule:'保留原约束',source:'旧本地记录',security:'internal',status:'draft',nullable:true,binds:[],local_draft:true};
  const text=JSON.stringify([legacy,{...legacy,code:'DS-BAD-VERSION',version:"unsafe'key"}]);localStorage.setItem('cognitive-data-standard-drafts-v1',text);
  CognitiveWorkspace.recordDraft('standard:DS-OLD-KIND@0.1.0','旧类型草稿','DataStandard',{...legacy,code:'DS-OLD-KIND',label:'旧类型草稿'});return text;
 });
 await page.reload();check(await total()===17,'Existing DataStandard and legacy project records remain discoverable, unsafe version is ignored');
 await page.locator('#standardSearch').fill('兼容旧标准草稿');await page.locator('.std-name-link').click();await page.getByRole('button',{name:'编辑草稿',exact:true}).click();await page.locator('#draftLabel').fill('兼容后已更新');await save();await page.reload();
 check((await page.locator('#detailView h1').textContent()).includes('兼容后已更新'),'New scoped edit takes precedence over the imported legacy record');
 check(await page.evaluate(()=>localStorage.getItem('cognitive-data-standard-drafts-v1'))===legacyText,'Legacy storage is preserved unchanged');
 await visit(params.replace('ux_workbench=project&ux_scope=project','ux_workbench=shared&ux_scope=domain'));
 check(await total()===14,'Unscoped legacy records never leak into a shared approved package');
 await visit();check(await page.evaluate(()=>!new URL(CognitiveWorkspace.url('business-map-data-standard.html?registry_snapshot_id=real&standard_revision=real%401')).searchParams.has('fixture')),'Navigation never turns real registry refs into a demo fixture');
 await page.setViewportSize({width:1280,height:900});await visit();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Medium desktop has no page overflow');
 await page.setViewportSize({width:390,height:844});await visit();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Mobile has local table scrolling without page overflow');
 await page.locator('.std-name-link').first().click();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Detail fits mobile');
 await page.screenshot({path:'/tmp/value-type-detail-mobile.png',fullPage:true});
 await visit('fixture=unknown');check(await page.locator('#standardGate').isVisible()&&!await page.locator('main').isVisible(),'Unknown fixture keeps context gate');
 await visit('registry_snapshot_id=real&standard_revision=real%401');check((await page.locator('#standardGateTitle').textContent()).includes('Repository')&&!await page.locator('main').isVisible(),'Real refs never display synthetic standards');
 check(errors.length===0,'No browser errors: '+errors.join('; '));
 console.log(`Value Types: OK (${assertions} assertions)`);
}finally{await context.close();await browser.close()}
