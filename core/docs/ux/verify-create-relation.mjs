import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),{chromium}=require(process.env.PLAYWRIGHT_MODULE||'/Users/andredw/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const base=process.env.UX_BASE_URL||new URL('./',import.meta.url).href;
const browser=await chromium.launch({channel:'chrome',headless:true}),page=await browser.newPage({viewport:{width:1512,height:1000}}),errors=[];let assertions=0;
page.on('pageerror',e=>errors.push(e.message));function check(value,message){assert.ok(value,message);assertions++;}
async function visit(scope='domain',change=true){await page.goto(new URL(`create-relation.html?ux_workbench=${scope==='project'?'project':'shared'}&ux_scope=${scope}${change?'&ux_mode=change':''}&fixture=relation-editor-demo&ux_demo=1`,base).href);await page.waitForTimeout(200)}
async function endpoints(source='SpecialItem',target='Task'){await page.selectOption('#leftEntity',source);await page.selectOption('#rightEntity',target)}
async function save(){await page.getByRole('button',{name:'创建并继续',exact:true}).click();await page.waitForURL('**/business-map-relation.html?**');return page.evaluate(()=>JSON.parse(localStorage.getItem('cognitive-kos-relation-drafts-v1'))[0])}
try{
 await visit();check(!await page.locator('#physicalMapping').evaluate(el=>el.open),'Physical mapping is optional and collapsed');
 check(!await page.locator('.ux-fixture-banner').isVisible()&&!await page.locator('.step,.footer-note,.contract-list').count(),'No banners, fake steps or engineering documentation');
 check(await page.locator('.connection-canvas').boundingBox().then(box=>box.y<350),'Connection selection comes first');
 check(await page.locator('#relationType').inputValue()==='','No prefilled business meaning');
 await endpoints();check(await page.locator('#relationType').inputValue()==='special_item_to_task','Endpoints suggest API name');
 await page.locator('#relationType').fill('contains_task');await page.locator('#relationLabel').fill('包含任务');await endpoints('Doctor','Patient');
 check(await page.locator('#relationType').inputValue()==='contains_task'&&await page.locator('#relationLabel').inputValue()==='包含任务','Suggestions never overwrite human edits');
 await endpoints();await page.selectOption('#cardinality','1:1');await page.check('#timeline');
 const semantic=await save();check(semantic.structural.kind==='unbound'&&semantic.cardinality==='1:1'&&semantic.timeline,'Create semantic-only relation with 1:1 and time semantics');
 check(semantic.scope==='domain'&&new URL(page.url()).searchParams.get('ux_mode')==='change','Creation preserves shared domain change context');
 check((await page.locator('#relDetail').innerText()).includes('尚未绑定数据来源')&&!((await page.locator('#relDetail').innerText()).includes('undefined')),'New semantic draft opens honest details');
 check((await page.evaluate(()=>CognitiveWorkspace.readDraft())).items.length===1,'Creation enters existing change review');
 await visit('project');await endpoints();await page.locator('#physicalMapping summary').click();await page.selectOption('#mappingSource','fk');await page.selectOption('#foreignKey','Task.UNIT_GUID');await page.locator('#relationDescription').fill('手动映射必须保留');
 check(await page.locator('#foreignKey').inputValue()==='Task.UNIT_GUID','Editing description preserves manual mapping');
 const fk=await save();check(fk.structural.kind==='fk'&&fk.structural.right_key==='Task.UNIT_GUID'&&fk.structural.left_key==='SpecialItem.GUID0','FK draft saves actual selected field');
 await visit('project');await endpoints();await page.selectOption('#cardinality','N:1');await page.locator('#physicalMapping summary').click();await page.selectOption('#mappingSource','fk');await page.selectOption('#foreignKey','SpecialItem.OWNER_UNIT');
 const reverse=await save();check(reverse.cardinality==='N:1'&&reverse.structural.fk_location==='left'&&reverse.structural.right_key==='Task.TASK_GUID','Reverse cardinality maps the correct endpoint identity');
 await visit('project');await endpoints('Doctor','Patient');await page.selectOption('#cardinality','M:N');await page.locator('#physicalMapping summary').click();await page.selectOption('#mappingSource','mn');await page.selectOption('#bridgeEntity','VisitRecord');await page.selectOption('#bridgeLeftFk','VisitRecord.doctor_id');await page.selectOption('#bridgeRightFk','VisitRecord.doctor_id');
 await page.getByRole('button',{name:'创建并继续',exact:true}).click();check((await page.locator('#formError').innerText()).includes('不能相同'),'M:N rejects identical bridge endpoints');
 await page.selectOption('#bridgeRightFk','VisitRecord.patient_id');const mn=await save();check(mn.structural.kind==='mn'&&mn.structural.right_fk==='VisitRecord.patient_id','M:N saves actual bridge fields');
 await visit('project');await endpoints('Doctor','Patient');await page.selectOption('#cardinality','M:N');await page.locator('#physicalMapping summary').click();await page.selectOption('#mappingSource','mn_dataset');await page.locator('#datasetFile').setInputFiles({name:'real-mapping.csv',mimeType:'text/csv',buffer:Buffer.from('doctor_id,patient_id\nDOC1,PAT1')});await page.fill('#datasetLeftColumn','doctor_id');await page.fill('#datasetRightColumn','patient_id');
 await page.locator('#relationProperties summary').click();await page.locator('#addProperty').click();await page.getByRole('textbox',{name:'属性名',exact:true}).fill('role');await page.getByRole('textbox',{name:'属性中文名'}).fill('角色');
 const dataset=await save();check(dataset.structural.kind==='mn_dataset'&&dataset.structural.dataset_name==='real-mapping.csv'&&dataset.structural.right_col==='patient_id','Dataset branch saves file reference and column mapping');
 check(dataset.properties[0].name==='role','Optional properties are saved');
 await visit('domain',false);check(await page.locator('#createButton').isDisabled(),'Published shared context cannot create directly');
 await page.locator('.back').click();check(new URL(page.url()).searchParams.get('ux_scope')==='domain'&&!new URL(page.url()).searchParams.has('ux_mode'),'Back link preserves approved scope');
 for(const width of [1280,390]){await page.setViewportSize({width,height:900});await visit();check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'Create form fits width '+width)}
 await page.screenshot({path:'/tmp/create-link-type-mobile.png',fullPage:true});
 await page.setViewportSize({width:1512,height:1000});await visit();await endpoints();await page.screenshot({path:'/tmp/create-link-type-verified.png',fullPage:true});
 check(errors.length===0,'No JavaScript errors: '+errors.join('; '));console.log(`Create Link Type: OK (${assertions} assertions)`);
}finally{await browser.close()}
