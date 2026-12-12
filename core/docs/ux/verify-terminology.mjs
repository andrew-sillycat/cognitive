// Exercise the original term catalog after adopting the Value Types layout.
import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url);
const {chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const browser=await chromium.launch({channel:'chrome',headless:true});
const context=await browser.newContext({viewport:{width:1512,height:1000}});
const page=await context.newPage(),errors=[];
page.on('pageerror',error=>errors.push(error.message));
const base=process.env.UX_BASE_URL?new URL(process.env.UX_BASE_URL):new URL('./',import.meta.url);
const params='view=catalog&ux_workbench=project&ux_scope=project&ux_demo=1';
let assertions=0;
function check(value,message){assert.ok(value,message);assertions++}
async function visit(query=params){await page.goto(new URL('glossary.html?'+query,base).href);await page.waitForSelector('.dn-workspace-context',{state:'attached'})}
async function count(){return page.locator('#termCount').textContent()}
async function category(key){await page.locator('#termDirectory [data-group]').filter({has:page.locator('span')}).evaluateAll((nodes,key)=>nodes.find(node=>node.dataset.group===key).click(),key)}
try{
 await visit();
 check(!await page.locator('.glossary-context-gate').isVisible(),'Existing demo URL without fixture opens the term catalog');
 check(await page.locator('.standard-page-head h1').textContent()==='Terminology','Compact title retained');
 check(await count()==='10 / 10 条'&&await page.locator('#termBody .term-row').count()===8,'Original ten terms retained with eight per page');
 check(await page.locator('.ov-grid,.ov-todo,.glossary-fixture-banner,.footer-note,#pane-overview').count()===0,'Dashboard cards and banners physically removed');
 check(await page.locator('link[href="data-standards.css"]').count()===1,'Directory reuses Value Types stylesheet');
 check(await page.locator('#termDirectory [data-group]').count()===13,'All shared flat groups are visible');
 check(await page.locator('#termDirectory .std-tree-all b').textContent()==='10'&&await page.locator('#termDirectory .std-tree-unassigned b').textContent()==='0','All and unassigned counts use actual term rows');
 const top=await page.locator('.term-table').boundingBox();check(top.y<280,'Core table starts in first 280px');
 check(await page.locator('.term-actions .state.active').first().evaluate(node=>getComputedStyle(node).backgroundColor)==='rgb(234, 247, 241)','Status has a light pill background');
 await page.locator('.dn-help summary').click();check((await page.locator('.dn-help p').innerText()).includes('Glossary Snapshot'),'Help preserves scope and knowledge-chain explanation');await page.locator('.dn-help summary').click();
 const domain='government',topic='government';
 await category(domain);check(await count()==='2 / 10 条','Group selection filters actual terms');
 await page.selectOption('#termTypeFilter','grammar');await page.selectOption('#termStatusFilter','active');check(await count()==='2 / 10 条','Taxonomy, type and status compose');
 await category(topic);check(await count()==='2 / 10 条'&&(await page.locator('#termBody').innerText()).includes('会同'),'Shared group retains both terms');
 await page.locator('#termSearchInput').fill('有关部门');check(await count()==='1 / 10 条','Alias search composes with topic filters');
 check(new URL(page.url()).searchParams.get('group')===topic,'Classification is addressable');
 await page.reload();check(await count()==='1 / 10 条'&&await page.locator('#termSearchInput').inputValue()==='有关部门','Reload restores full list context');
 await page.locator('.term-name').click();check((await page.locator('.term-inline-detail').innerText()).includes('知识工程组'),'Term expansion preserves owner and evidence');
 await page.getByRole('button',{name:'编辑',exact:true}).click();check(await page.locator('#tf-alias').inputValue()==='会同办理，会同有关部门','Existing editor retains aliases');
 await page.locator('#tf-alias').fill('会同办理，会同有关部门,"协同"');await page.getByRole('button',{name:'保存',exact:true}).click();
 check(!await page.locator('#termDetail').isVisible()&&(await page.locator('.term-inline-detail').innerText()).includes('"协同"'),'Original in-page save remains functional');
 await page.locator('#clearTermFilters').click();
 await page.locator('.term-toolbar .term-new').click();await page.locator('#tf-term').fill('测试 "术语"');await page.locator('#tf-def').fill('交互检查');await page.getByRole('button',{name:'保存',exact:true}).click();
 check(await count()==='11 / 11 条','New term appears in catalog');
 await category('ungrouped');check(await count()==='1 / 11 条'&&(await page.locator('#termBody').innerText()).includes('测试 "术语"'),'New unclassified term updates taxonomy count');
 if(await page.locator('.term-name').getAttribute('aria-expanded')!=='true')await page.locator('.term-name').click();await page.getByRole('button',{name:'编辑',exact:true}).click();check(await page.locator('#tf-term').inputValue()==='测试 "术语"','Quoted names survive editor round trip');await page.getByRole('button',{name:'关闭词条编辑'}).click();
 await page.locator('#clearTermFilters').click();
 await page.locator('#categorySearch').fill('证据');check(await page.locator('#termDirectory [data-group]:not([data-group="all"]):not([data-group="ungrouped"])').count()===1,'Search narrows available groups');
 check(await count()==='11 / 11 条','Tree search does not silently filter term rows');await page.locator('#categorySearch').fill('');
 check(await page.locator('.std-tree-branch').count()===0,'Shared groups have no hierarchy');
 await page.locator('#termSearchInput').fill('missing-word');check(await count()==='0 / 11 条'&&await page.locator('.term-empty').isVisible(),'Empty search has recovery');await page.locator('.term-empty button').click();
 await page.locator('#termPager .pg').filter({hasText:'2'}).click();check(await page.locator('#termBody .term-row').count()===3,'Pagination works after creating terms');
 await page.reload();check(await page.locator('#termBody .term-row').count()===2,'Page restored and existing in-memory limitation preserved');
 await page.locator('#termPager select').selectOption('30');check(await page.locator('#termBody .term-row').count()===10,'Page-size selector resets pagination');
 await page.getByRole('button',{name:'收起分组目录',exact:true}).click();check(!await page.locator('.std-directory').isVisible()&&await page.locator('#expandDirectory').isVisible(),'Directory collapses to full-width catalog');
 await page.reload();check(!await page.locator('.std-directory').isVisible(),'Directory collapsed preference persists');
 await page.getByRole('button',{name:'展开分组目录',exact:true}).click();
 await page.locator('.glossary-task-tabs [data-view="governance"]').click();check(await page.locator('#synTable').isVisible()&&await page.locator('#synBody tr.data-row').count()===10,'Original synonym governance retained');
 await page.locator('.glossary-task-tabs [data-view="settings"]').click();await page.getByRole('button',{name:'管理领域',exact:true}).click();check(await page.locator('#glossarySettingsDrawer').isVisible(),'Governance settings drawer retained');
 await visit('fixture=unknown&ux_demo=1');check(await page.locator('.glossary-context-gate').isVisible(),'Unknown fixture never falls back to demo');
 for(const query of ['scope_ref=real&ux_demo=1','scope_ref=real&glossary_snapshot_id=release&ux_demo=1','fixture=glossary-demo&scope_ref=real&glossary_snapshot_id=release&ux_demo=1']){
   await visit(query);check(await page.locator('.glossary-context-gate').isVisible(),'Real scope does not display demo rows: '+query);
 }
 await page.setViewportSize({width:1280,height:900});await visit();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),'Medium viewport has no page overflow');
 await context.clearCookies();await page.evaluate(()=>localStorage.removeItem('cognitive-terminology-directory-collapsed-v1'));
 await page.setViewportSize({width:390,height:844});await visit();
 check(!await page.locator('.std-directory').isVisible(),'Narrow viewport starts with directory collapsed');
 check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),'Mobile page has no horizontal overflow');
 check(await page.locator('.std-table-wrap').evaluate(node=>node.scrollWidth>node.clientWidth),'Wide table scroll stays within work surface');
 await page.getByRole('button',{name:'展开分组目录',exact:true}).click();check(await page.locator('#categorySearch').isVisible(),'Mobile directory can expand on demand');
 check(errors.length===0,'No browser JavaScript errors: '+errors.join('; '));
 console.log(`Terminology: OK (${assertions} assertions, ${base.protocol})`);
}finally{await browser.close()}
