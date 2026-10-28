import test from 'node:test';
import assert from 'node:assert/strict';
import {newWorkspace,create,attachBlock,syncJourneyBlock,shapeErrors,validate,evaluate,duplicate,snapshot,testJourney} from './builder.mjs';
import {extract,applicationReport} from './intake-model.mjs';
function fixture(name='申请受理',domain='金融'){
 const w=newWorkspace(),j=create(w,name,domain);
 Object.assign(j,{goal:'完成核验并回执',subject_type:'Request',owner_role:'业务负责人',failure:'交人工',cancellation:'申请人撤回',sources:['制度 v1']});
 j.trigger.event='request.submitted';j.success={event:'request.accepted',description:'已受理并确认',evidence:['receipt']};j.guard={condition:{path:'approval.granted',equals:true},source:'制度 v1 §2',confirmed:true};syncJourneyBlock(w,j);return {w,j};
}
test('不同领域的空白 Journey 共用条件与证据语义',()=>{
 for(const [name,domain]of [['申请受理','金融'],['设备维修','运维']]){const {w,j}=fixture(name,domain);assert.deepEqual(validate(w,j),[]);assert.deepEqual(shapeErrors(w),[]);
 assert.equal(evaluate(j,{context:{},event:'request.accepted',evidence:['receipt']}).state,'waiting_evidence');
 assert.equal(evaluate(j,{context:{approval:{granted:false}},event:'request.accepted',evidence:['receipt']}).state,'blocked');
 assert.equal(evaluate(j,{context:{approval:{granted:true}},event:'request.accepted',evidence:[]}).state,'ready');
 assert.equal(evaluate(j,{context:{approval:{granted:true}},event:'request.accepted',evidence:['receipt']}).state,'succeeded');
 j.guard.confirmed=false;assert.equal(evaluate(j,{context:{approval:{granted:true}},event:'request.accepted',evidence:['receipt']}).state,'waiting_policy');}
});
test('草稿复制与版本快照保持独立；失败用例阻止快照',()=>{const {w,j}=fixture();attachBlock(w,j,'knowledge','定义','原内容');const copy=duplicate(w,j.id);w.blocks.find(b=>copy.block_ids.includes(b.id)&&b.type==='knowledge').content='副本变化';assert.equal(w.blocks.find(b=>j.block_ids.includes(b.id)&&b.type==='knowledge').content,'原内容');assert.throws(()=>snapshot(w,j));j.cases=[{id:'c',name:'正常完成',context:{approval:{granted:true}},event:'request.accepted',evidence:['receipt'],expected:'succeeded'}];assert.ok(testJourney(j)[0].passed);const s=snapshot(w,j);j.goal='新目标';assert.notEqual(j.goal,s.journey.goal);assert.throws(()=>snapshot(w,j));j.cases[0].expected='blocked';j.version='0.2.0';syncJourneyBlock(w,j);assert.throws(()=>snapshot(w,j));});
test('无效导入与悬空引用被拒绝',()=>{assert.ok(shapeErrors(null).length);const {w,j}=fixture();j.block_ids.push('absent');assert.ok(shapeErrors(w).some(e=>e.includes('引用不存在')));j.cases=[{}];assert.ok(shapeErrors(w).some(e=>e.includes('用例')));});
test('结构化材料保留逐字段行号与冲突，不推断普通文本',()=>{assert.deepEqual(extract({id:'s',revision:1,text:'他们讨论了很多退款的问题，但是没有形成任何明确的决定。'}),[]);const out=extract({id:'s',revision:2,text:'名称：退款\n目标：核验退款资格\n规则：必须确认\n规则：无需确认\nJourney: 维修\n目标: 恢复设备'});assert.equal(out.length,2);assert.equal(out[0].refs.goal.line,2);assert.equal(out[0].revision,2);assert.equal(out[0].conflicts.length,1);assert.equal(out[0].fields.rule,'必须确认');assert.equal(out[1].fields.name,'维修');});
test('应用检查识别来源变化、缺少关联、失败用例和未接入运行时',()=>{const {w,j}=fixture();const app={name:'业务应用',purpose:'受理申请',audience:'客户',channels:'Web',entryId:j.id,journeyIds:[j.id]};j.cases=[{id:'c',name:'完成',context:{approval:{granted:true}},event:'request.accepted',evidence:['receipt'],expected:'succeeded'}];let r=applicationReport(app,w,[],[],validate,testJourney);assert.equal(r.definitionReady,true);assert.equal(r.runtimeReady,false);r=applicationReport(app,w,[{id:'s',revision:2}],[{journeyId:j.id,materialId:'s',revision:1,fields:{name:j.name}}],validate,testJourney);assert.ok(r.errors.some(e=>e.includes('来源已变更')));j.relations=[{target:'missing',event:'next',mode:'启动'}];r=applicationReport(app,w,[],[],validate,testJourney);assert.ok(r.errors.some(e=>e.includes('关联')));});
