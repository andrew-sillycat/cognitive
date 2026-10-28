export const types={journey:'Journey',tool:'工具',rule_policy:'规则 / 政策',workflow:'固定程序',knowledge:'知识',memory:'记忆',glossary:'术语',response:'表达'};
export function condition(c,ctx){
 if(c===null||c===undefined)return true;
 if(!c||typeof c!=='object'||Array.isArray(c))return null;
 if(c.all||c.any){const xs=c.all||c.any;if(!Array.isArray(xs)||!xs.length)return null;const rs=xs.map(x=>condition(x,ctx));return c.all?(rs.includes(false)?false:rs.includes(null)?null:true):(rs.includes(true)?true:rs.includes(null)?null:false);}
 if(Object.hasOwn(c,'not')){const v=condition(c.not,ctx);return v===null?null:!v;}
 if(typeof c.path!=='string')return null;
 let v=ctx;for(const key of c.path.split('.')){if(!v||typeof v!=='object'||!Object.hasOwn(v,key))return null;v=v[key];}
 if(v===null||v===undefined)return null;
 if(Object.hasOwn(c,'equals'))return v===c.equals;
 if(Array.isArray(c.in))return c.in.includes(v);
 return null;
}
export function validCondition(c){if(c===null)return true;if(!c||typeof c!=='object'||Array.isArray(c))return false;
 if(c.all||c.any){const xs=c.all||c.any;return Object.keys(c).length===1&&Array.isArray(xs)&&xs.length>0&&xs.every(validCondition);}
 if(Object.hasOwn(c,'not'))return Object.keys(c).length===1&&c.not!==null&&validCondition(c.not);
 return typeof c.path==='string'&&/^[a-zA-Z][\w]*(\.[a-zA-Z][\w]*)*$/.test(c.path)&&Object.keys(c).length===2&&(Object.hasOwn(c,'equals')||Array.isArray(c.in));}
function validateInner(d){
 const errors=[];if(!d||typeof d!=='object')return ['制品必须是 JSON 对象'];
 for(const k of ['id','version','name','owner','subject_type','goal'])if(typeof d[k]!=='string'||!d[k].trim())errors.push(`${k} 不能为空`);
 if(d.schema_version!=='journey-design/0.1')errors.push('不支持此 schema_version');
 if(d.status!=='draft')errors.push('工作台仅编辑和导出 draft 制品');
 if(!d.trigger?.event_types?.length||!validCondition(d.trigger?.condition))errors.push('触发事件与条件无效');
 if(!Array.isArray(d.states)||!d.states.length||!Array.isArray(d.blocks))return [...errors,'阶段与 Block 列表缺失'];
 if(d.states.some(s=>!s||typeof s!=='object'||!Array.isArray(s.transitions)||s.transitions.some(t=>!t||typeof t!=='object'))||d.blocks.some(b=>!b||typeof b!=='object'))return [...errors,'阶段、迁移或 Block 结构错误'];
 const ids=d.states.map(s=>s.id), bids=d.blocks.map(b=>b.id);
 if(new Set(ids).size!==ids.length)errors.push('阶段 ID 重复');if(new Set(bids).size!==bids.length)errors.push('Block ID 重复');
 const start=ids[0];const seen=new Set();function visit(id){if(seen.has(id))return;seen.add(id);const s=d.states.find(s=>s.id===id);for(const t of s?.transitions||[])visit(t.target);if(s?.unknown_target)visit(s.unknown_target);}visit(start);
 if(!d.states.some(s=>s.terminal&&seen.has(s.id)))errors.push('缺少可达终态');
 for(const s of d.states){if(!s.id||!s.name?.trim()||!s.objective?.trim())errors.push(`${s.id||'新阶段'}：标识、名称与目标必填`);
 if(!Array.isArray(s.required_evidence)||!Array.isArray(s.transitions))errors.push(`${s.id}：证据或迁移格式错误`);
 for(const t of s.transitions||[]){if(!t.event?.trim()||!ids.includes(t.target))errors.push(`${s.name}：退出事件或目标无效`);if(!Array.isArray(t.evidence_refs))errors.push(`${s.name}：迁移证据必须为列表`);}
 if(!s.terminal&&(!ids.includes(s.unknown_target)||!Number.isFinite(s.timeout_hours)||s.timeout_hours<=0))errors.push(`${s.name}：需要有效未知出口和等待时限`);
 if(s.terminal&&s.transitions?.length)errors.push(`${s.name}：终态不能有退出迁移`);
 }
 if(!d.outcome?.success_event||!Array.isArray(d.outcome?.required_evidence)||!d.outcome.required_evidence.length)errors.push('完成标准需要成功事件与结果证据');
 for(const s of d.states)if(!seen.has(s.id))errors.push(`${s.name}：无法从首阶段到达`);
 if(!d.suppression?.dedupe_key?.length||!d.scope?.channel?.length||!d.relationships||!ids.includes(d.unknown_policy?.state))errors.push('去重、范围、层级或未知策略缺失');
 for(const b of d.blocks){if(!b.id||!types[b.type]||!b.content?.title||typeof b.content.text!=='string'||!b.version)errors.push(`${b.id||'Block'}：内容或类型不完整`);
 if(!validCondition(b.condition))errors.push(`${b.id}：条件不在工作台支持的 DSL 子集中`);
 if(!Number.isInteger(b.disclosure?.level)||b.disclosure.level<0||b.disclosure.mode!=='on_match'||!Number.isInteger(b.disclosure.max_chars)||b.disclosure.max_chars<=0)errors.push(`${b.id}：披露策略无效`);
 if(!b.provenance?.length||!b.scope||typeof b.metadata?.enabled!=='boolean'||b.status!=='draft')errors.push(`${b.id}：缺少来源、范围、启用状态或草稿状态`);
 }
 const jb=d.blocks.find(b=>b.type==='journey');if(!jb||jb.content.definition_ref?.id!==d.id||jb.content.definition_ref?.version!==d.version)errors.push('Journey Block 必须绑定当前定义版本');
 return errors;
}
export function disclose(b,ctx,level){
 if(!b.metadata.enabled)return {visible:false,reason:'设计中已停用'};
 for(const [key,values] of Object.entries(b.scope)){if(ctx[key]==null)return {visible:false,reason:`适用范围 ${key} 未知`};if(!(Array.isArray(values)?values.includes(ctx[key]):values===ctx[key]))return {visible:false,reason:'不在适用范围'};}
 if(level<b.disclosure.level)return {visible:false,reason:`需要披露级别 L${b.disclosure.level}`};
 const v=condition(b.condition,ctx);return {visible:v===true,reason:v===true?'条件匹配':v===false?'条件不匹配':'缺少事实 · 条件未知'};
}
export function advance(d,run,event,ctx){
 if(run.event_ids.includes(event.id))return {ok:false,reason:'重复事件已忽略',run};
 const s=d.states.find(s=>s.id===run.stage);const t=s?.transitions.find(t=>t.event===event.type);
 if(!t)return {ok:false,reason:'当前阶段不接受此事件',run};
 const target=d.states.find(s=>s.id===t.target);const needed=[...new Set([...(s.required_evidence||[]),...(t.evidence_refs||[]),...(target?.terminal?d.outcome.required_evidence:[])])];
 if(target?.terminal&&event.type!==d.outcome.success_event)return {ok:false,reason:'事件不满足全局成功标准',run};
 const missing=needed.filter(k=>ctx.evidence[k]!==true);
 if(missing.length)return {ok:false,reason:'证据未确认：'+missing.join('、'),run};
 return {ok:true,reason:`${s.name} → ${target.name}`,run:{stage:t.target,event_ids:[...run.event_ids,event.id]}};
}
export function exportArtifact(d){const errors=validate(d);if(errors.length)throw new Error(errors.join('\n'));return structuredClone(d);}

export function validate(d){try{const allowed=['schema_version','id','version','name','owner','subject_type','goal','status','trigger','suppression','scope','outcome','unknown_policy','timeout_policy','relationships','source_refs','states','blocks'];const errors=validateInner(d);if(d&&typeof d==='object')for(const k of Object.keys(d))if(!allowed.includes(k))errors.push('未知定义字段：'+k);return errors;}catch{return ['制品字段类型错误，请按 example.json 的结构导入'];}}
