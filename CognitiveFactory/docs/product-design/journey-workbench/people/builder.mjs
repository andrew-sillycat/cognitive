import {condition,validCondition} from '../model.mjs';
export const schema='journey-studio/0.3';
export const types={journey:'Journey',memory:'记忆',knowledge:'知识',tool:'工具',rule_policy:'规则 / Policy',workflow:'固定程序',glossary:'术语',response:'表达'};
export const uid=p=>p+'_'+crypto.randomUUID().replaceAll('-','').slice(0,12);
const object=v=>v!==null&&typeof v==='object'&&!Array.isArray(v),text=v=>typeof v==='string',strings=v=>Array.isArray(v)&&v.every(text);
const safeId=v=>text(v)&&/^[A-Za-z][A-Za-z0-9_.-]{0,127}$/.test(v);
export const newWorkspace=()=>({schema,journeys:[],blocks:[],snapshots:[]});
export function create(w,name,domain){const j={id:uid('journey'),version:'0.1.0',status:'draft',name,domain,goal:'',subject_type:'',owner_role:'',participant_roles:[],trigger:{event:'',condition:null},success:{description:'',event:'',evidence:[]},failure:'',cancellation:'',unknown_policy:'等待补证，必要时转人工',timeout_hours:24,retry_limit:2,sources:[],block_ids:[],guard:{condition:null,source:'',confirmed:false},relations:[],cases:[]};w.journeys.push(j);attachBlock(w,j,'journey',name+' · 目标');return j;}
export function attachBlock(w,j,type,title,content='',predicate=null){const b={id:uid('block'),type,title,content,condition:predicate,source:'',basis:'design',enabled:true};if(type==='journey')b.definition_ref={id:j.id,version:j.version};w.blocks.push(b);j.block_ids.push(b.id);return b;}
export function syncJourneyBlock(w,j){for(const b of w.blocks.filter(b=>b.type==='journey'&&b.definition_ref?.id===j.id)){b.title=j.name+' · 目标';b.content=j.goal;b.definition_ref.version=j.version;}}
export function duplicate(w,id){const original=w.journeys.find(j=>j.id===id),copy=structuredClone(original);copy.id=uid('journey');copy.name+=' · 副本';copy.version='0.1.0';copy.status='draft';copy.block_ids=[];copy.cases=copy.cases.map(c=>({...c,id:uid('case')}));for(const bid of original.block_ids){const b=structuredClone(w.blocks.find(x=>x.id===bid));b.id=uid('block');if(b.type==='journey')b.definition_ref={id:copy.id,version:copy.version};w.blocks.push(b);copy.block_ids.push(b.id);}w.journeys.push(copy);syncJourneyBlock(w,copy);return copy;}
export function shapeErrors(w){
 const errors=[];
 if(!object(w)||w.schema!==schema||!Array.isArray(w.journeys)||!Array.isArray(w.blocks)||!Array.isArray(w.snapshots))return ['不是受支持的 Journey Studio 设计包'];
 const ids=new Set(),bids=new Set();
 for(const item of [...w.journeys,...w.blocks,...w.snapshots])if(!safeId(item?.id))errors.push('资产 ID 无效');
 for(const j of w.journeys)if(Array.isArray(j?.cases)&&j.cases.some(c=>!safeId(c?.id)))errors.push('用例 ID 无效');
 for(const b of w.blocks){if(!object(b)||!text(b.id)||!types[b.type]||!text(b.title)||!text(b.content)||!validCondition(b.condition)||!text(b.source)||!['source','inference','design'].includes(b.basis)||typeof b.enabled!=='boolean'){errors.push('Block 结构或条件无效');continue;}if(bids.has(b.id))errors.push('Block ID 重复');bids.add(b.id);if(b.type==='journey'&&(!text(b.definition_ref?.id)||!text(b.definition_ref?.version)))errors.push('Journey Block 缺少定义引用');}
 for(const j of w.journeys){
  if(!object(j)||!['id','version','name','domain','goal','subject_type','owner_role','failure','cancellation','unknown_policy'].every(k=>text(j[k]))||!['draft','archived'].includes(j.status)||!strings(j.participant_roles)||!strings(j.sources)||!strings(j.block_ids)||!text(j.trigger?.event)||!validCondition(j.trigger?.condition)||!text(j.success?.description)||!text(j.success?.event)||!strings(j.success?.evidence)||!Number.isFinite(j.timeout_hours)||!Number.isInteger(j.retry_limit)||!validCondition(j.guard?.condition)||!text(j.guard?.source)||typeof j.guard?.confirmed!=='boolean'||!Array.isArray(j.relations)||!Array.isArray(j.cases)){errors.push('Journey 字段结构错误');continue;}
  if(ids.has(j.id))errors.push('Journey ID 重复');ids.add(j.id);
  if(new Set(j.block_ids).size!==j.block_ids.length)errors.push(j.name+'：Block 引用重复');
  if(j.block_ids.some(id=>!bids.has(id)))errors.push(j.name+'：Block 引用不存在');
  if(j.relations.some(r=>!object(r)||!text(r.target)||!text(r.event)||!['启动','并行','复核','提示'].includes(r.mode)))errors.push(j.name+'：协同关系结构错误');
  if(j.cases.some(c=>!object(c)||!text(c.id)||!text(c.name)||!object(c.context)||!strings(c.evidence)||!text(c.event)||!['waiting_evidence','blocked','waiting_policy','ready','succeeded'].includes(c.expected)))errors.push(j.name+'：用例结构错误');
 }
 for(const j of w.journeys)if(Array.isArray(j?.relations)&&j.relations.some(r=>!ids.has(r?.target)))errors.push('协同 Journey 引用不存在');
 for(const b of w.blocks)if(b?.type==='journey'&&!ids.has(b.definition_ref?.id))errors.push('Journey Block 绑定不存在的定义');
 for(const s of w.snapshots)if(!object(s)||!text(s.id)||!text(s.created_at)||!object(s.journey)||!Array.isArray(s.blocks)||!Array.isArray(s.results))errors.push('版本快照结构错误');
 return errors;
}
export function validate(w,j){
 const errors=[];
 for(const [k,label] of [['name','名称'],['goal','业务目标'],['subject_type','业务对象类型'],['owner_role','责任角色']])if(!j[k].trim())errors.push(label+'尚未定义');
 if(!/^\d+\.\d+\.\d+$/.test(j.version))errors.push('版本使用 x.y.z 格式');
 if(!j.trigger.event.trim())errors.push('启动事件尚未定义');
 if(!j.success.event.trim()||!j.success.description.trim()||!j.success.evidence.length)errors.push('完成事件、结果描述和结果证据必须齐备');
 if(!j.unknown_policy.trim()||j.timeout_hours<=0||j.retry_limit<0)errors.push('补证、等待时限或重试策略无效');
 if(!j.failure.trim()||!j.cancellation.trim())errors.push('失败与取消出口尚未定义');
 if(!j.sources.length)errors.push('定义来源尚未补充');
 if(j.guard.condition===null||!j.guard.source.trim()||!j.guard.confirmed)errors.push('行动条件、政策来源及审核标记尚未齐备');
 if(!j.block_ids.some(id=>{const b=w.blocks.find(b=>b.id===id);return b?.type==='journey'&&b.definition_ref?.id===j.id&&b.definition_ref.version===j.version;}))errors.push('缺少绑定本定义版本的 Journey Block');
 for(const id of j.block_ids){const b=w.blocks.find(b=>b.id===id);if(!b?.title.trim()||!b.content.trim())errors.push('存在尚未填写内容的 Block');}
 for(const r of j.relations)if(r.target===j.id||!r.event.trim()||w.journeys.find(x=>x.id===r.target)?.status==='archived')errors.push('协同对象或触发事件无效');
 return errors;
}
export function evaluate(j,input){
 // All domains use the same predicate and evidence evaluator.
 if(j.guard.condition===null||!j.guard.source.trim()||!j.guard.confirmed)return {state:'waiting_policy',reason:'行动规则尚未定义或确认'};
 const allowed=condition(j.guard.condition,input.context);
 if(allowed===null)return {state:'waiting_evidence',reason:'规则需要的事实未知'};
 if(allowed===false)return {state:'blocked',reason:'不满足行动条件；按定义补证或交由负责人处理'};
 if(input.event===j.success.event&&j.success.event&&j.success.evidence.length&&j.success.evidence.every(e=>input.evidence.includes(e)))return {state:'succeeded',reason:'完成事件与定义要求的证据齐备'};
 return {state:'ready',reason:'满足模拟行动条件；尚未满足完成事件与证据要求'};
}
export function disclosure(w,j,context){return j.block_ids.map(id=>w.blocks.find(b=>b.id===id)).filter(Boolean).map(b=>{const match=condition(b.condition,context);return {...b,visible:b.enabled&&match===true,reason:!b.enabled?'已停用':match===null?'缺少事实 · 未知':match?'条件匹配':'条件不匹配'};});}
export const testJourney=j=>j.cases.map(c=>{const actual=evaluate(j,c);return {id:c.id,name:c.name,expected:c.expected,actual:actual.state,passed:actual.state===c.expected,reason:actual.reason};});
export function snapshot(w,j){const errors=validate(w,j),results=testJourney(j);if(j.status==='archived'||errors.length||!results.length||results.some(r=>!r.passed))throw Error('需要完整定义和全部通过的自定义用例');if(w.snapshots.some(s=>s.journey.id===j.id&&s.journey.version===j.version))throw Error('该版本已冻结，请修改版本号后再创建快照');const s={id:uid('snapshot'),created_at:new Date().toISOString(),status:'local_validated',journey:structuredClone(j),blocks:structuredClone(w.blocks.filter(b=>j.block_ids.includes(b.id))),results};w.snapshots.push(s);return s;}
