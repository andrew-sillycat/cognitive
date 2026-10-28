export const labels={name:'名称',goal:'目标',domain:'领域',subject_type:'业务对象',owner_role:'责任人',trigger:'触发',success:'成功标准',event:'完成事件',evidence:'证据',rule:'规则',failure:'失败',cancellation:'取消'};
const aliases={Journey:'name',journey:'name',名称:'name',目标:'goal',业务目标:'goal',领域:'domain',业务对象:'subject_type',责任人:'owner_role',触发:'trigger',启动事件:'trigger',成功标准:'success',完成事件:'event',证据:'evidence',规则:'rule',失败:'failure',取消:'cancellation'};
// Bounded source extraction, not semantic inference. Repeated labels remain visible as conflicts.
export function extract(material){
 const out=[];let current=null;
 for(const [i,raw] of material.text.split('\n').entries()){
  const line=raw.replace(/^\s*(?:#+|[-*])\s*/,''),m=line.match(/^([^:：]+)[:：]\s*(.+)$/);if(!m)continue;
  const key=aliases[m[1].trim()];if(!key)continue;
  if(!current||key==='name'&&current.fields.name){current={fields:{},refs:{},conflicts:[],materialId:material.id,revision:material.revision,status:'pending'};out.push(current);}
  const value=m[2].trim(),ref={materialId:material.id,revision:material.revision,line:i+1,quote:raw};
  if(current.fields[key]&&current.fields[key]!==value)current.conflicts.push({key,previous:current.fields[key],value,ref});
  else{current.fields[key]=value;current.refs[key]=ref;}
 }
 return out.filter(c=>c.fields.name||c.fields.goal);
}
export function applicationReport(app,w,materials,candidates,validate,testJourney){
 const errors=[];const chosen=w.journeys.filter(j=>app.journeyIds.includes(j.id));
 if(!app.name.trim())errors.push('填写应用名称');if(!app.purpose.trim())errors.push('填写应用目标');if(!app.audience.trim())errors.push('填写服务对象');if(!app.channels.trim())errors.push('填写使用渠道');
 if(!chosen.length)errors.push('至少选择一个 Journey');if(app.journeyIds.some(id=>!chosen.some(j=>j.id===id)))errors.push('存在已丢失的 Journey 引用');
 if(!chosen.some(j=>j.id===app.entryId))errors.push('选择应用的入口 Journey');
 for(const j of chosen){if(j.status==='archived')errors.push(j.name+'：已归档');errors.push(...validate(w,j).map(e=>j.name+'：'+e));const tests=testJourney(j);if(!tests.length||tests.some(t=>!t.passed))errors.push(j.name+'：需要通过自定义用例');if(j.relations.some(r=>!app.journeyIds.includes(r.target)))errors.push(j.name+'：关联的 Journey 尚未纳入应用');}
 for(const c of candidates.filter(c=>app.journeyIds.includes(c.journeyId))){if(!materials.some(m=>m.id===c.materialId&&m.revision===c.revision))errors.push('来源已变更：'+(c.fields.name||c.fields.goal)+' 需要重新核对');}
 return {scope:'local_definition_check',errors,definitionReady:errors.length===0,runtimeReady:false,runtimeGaps:['模型与语义材料分析尚未接入','业务系统适配器、Harness 与生产部署尚未接入']};
}
