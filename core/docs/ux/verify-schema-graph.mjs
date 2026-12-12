import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import fs from 'node:fs';
const require=createRequire(import.meta.url),{chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const base=process.env.UX_BASE_URL?new URL(process.env.UX_BASE_URL):new URL('./',import.meta.url);
const browser=await chromium.launch({channel:'chrome',headless:true}),context=await browser.newContext({viewport:{width:1512,height:1000}}),page=await context.newPage(),errors=[];
page.on('pageerror',e=>errors.push(e.message));let assertions=0;function check(v,m){assert.ok(v,m);assertions++}
async function visit(query='ux_workbench=shared&ux_scope=domain&ux_demo=1'){await page.goto(new URL('ontology-definition-library.html?'+query,base).href);await page.waitForTimeout(200)}
const graph=page.locator('ontology-schema-graph');
try{
 check(fs.readFileSync(new URL('./ontology-schema-graph.js',import.meta.url),'utf8')===fs.readFileSync(new URL('../../web/public/ontology-schema-graph.js',import.meta.url),'utf8'),'Reference and Vue use identical graph renderer');
 await visit();check(await graph.locator('.node').count()===25&&await graph.locator('.edge').count()===24,'Real repository model-pack schema fixture, no instances');
 check(await graph.locator('.right slot').count()===1,'Original recent visits and stars live in right panel');
 check(!await page.locator('.library-intro').isVisible()&&!await page.locator('.library-tabs').isVisible(),'Shared overview keeps central graph clear');
 check(await graph.evaluate(el=>!('instances' in el.model)&&el.model.nodes.every(n=>!('instances' in n))),'Graph contract contains no instance records');
 check(await graph.locator('.node rect').count()===0&&await graph.locator('.node circle.core').count()===25,'Graph uses circular origins rather than cards');
 const dragNode=graph.locator('[data-node="Department"] .core'),dragBox=await dragNode.boundingBox(),origin=await graph.evaluate(el=>({node:{...el.positions.get('Department')},other:{...el.positions.get('Person')}}));
 await page.mouse.move(dragBox.x+dragBox.width/2,dragBox.y+dragBox.height/2);await page.mouse.down();await page.mouse.move(dragBox.x+105,dragBox.y-55,{steps:12});await page.waitForTimeout(130);
 const during=await graph.evaluate(el=>({pinned:el.pinned,node:{...el.positions.get('Department')},other:{...el.positions.get('Person')}}));
 check(during.pinned==='Department'&&Math.hypot(during.node.x-origin.node.x,during.node.y-origin.node.y)>60,'Pointer drag pins and moves selected circular origin');
 check(Math.hypot(during.other.x-origin.other.x,during.other.y-origin.other.y)>1,'Gravity and repulsion move neighboring nodes while dragging');
 await page.mouse.up();await page.waitForTimeout(1850);check(await graph.evaluate(el=>el.pinned===null&&[...el.positions.values()].every(p=>Number.isFinite(p.x)&&Number.isFinite(p.y))),'Release settles simulation without invalid coordinates');
 await graph.locator('[data-node="Department"]').hover();check(await graph.locator('.node.dim').count()>0&&await graph.locator('.edge.active').count()>0,'Hover focuses connected schema neighborhood');
 await graph.locator('[data-node="Department"]').click();
 check((await graph.locator('.right').innerText()).includes('Properties')&&(await graph.locator('.right').innerText()).includes('Department'),'Click changes side panel to selected definition');
 check((await graph.locator('.right').innerText()).includes('尚未声明绑定'),'Base property types never masquerade as bound Value Types');
 check((await graph.locator('.open').getAttribute('href')).includes('entity_type_ref=object%3A%2F%2FDepartment'),'Edit link targets selected stable identity');
 await graph.locator('[data-star]').click();check(await graph.locator('[data-star]').getAttribute('aria-pressed')==='true','Selected definition can be starred');
 await graph.locator('[data-close]').click();await graph.locator('[data-mode="groups"]').click();check(await graph.locator('.group-card').count()>1,'Groups can collapse schema into discovery summary');
 await graph.locator('[data-node="organization"]').click();check(await graph.locator('.node').count()===2,'Expanding group selects existing shared memberships');
 check(await graph.evaluate(el=>new Set(el.visibleNodes.map(n=>n.id)).size===el.visibleNodes.length),'Multi-membership never duplicates a definition');
 await graph.locator('select').selectOption('');await graph.locator('.search').fill('department');check(await graph.locator('.node').count()===1,'Search focuses exact type');
 await graph.locator('.search').fill('missing-type');check((await graph.locator('.blank').innerText()).includes('没有符合'),'Empty search is explicit');await graph.locator('.search').fill('');
 const before=await graph.locator('.viewport').getAttribute('transform');await graph.getByRole('button',{name:'放大',exact:true}).click();check(await graph.locator('.viewport').getAttribute('transform')!==before,'Zoom controls change camera');
 await graph.getByRole('button',{name:'适应画布',exact:true}).click();check(await graph.locator('.viewport').getAttribute('transform')===before,'Fit restores camera');
 await graph.locator('[data-node="Department"]').focus();await page.keyboard.press('Enter');check((await graph.locator('.right h2').innerText())==='Department','Keyboard selects type');
 await graph.locator('[data-close]').click();const edgePoint=await graph.locator('.edge path.hit').first().evaluate(el=>{const p=el.getPointAtLength(el.getTotalLength()*.5).matrixTransform(el.getScreenCTM());return{x:p.x,y:p.y}});await page.mouse.click(edgePoint.x,edgePoint.y);check((await graph.locator('.right').innerText()).includes('Cardinality'),'Link Types expose their own endpoints and cardinality');
 await graph.locator('[data-close]').click();await page.screenshot({path:'/tmp/schema-graph-desktop.png',fullPage:true});
 for(const width of [1280,390]){await page.setViewportSize({width,height:844});await visit();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Schema graph fits viewport '+width)}
 await page.screenshot({path:'/tmp/schema-graph-mobile.png',fullPage:true});
 await visit('scope_ref=real&ux_demo=1');check(await graph.locator('.node').count()===0,'Real references do not load synthetic type definitions');
 check(errors.length===0,'No JavaScript errors '+errors.join('; '));
 console.log(`Schema Graph: OK (${assertions} assertions)`);
}finally{await browser.close()}
