import {condition} from '../model.mjs';

export const source = {id:'SRC-PEO',title:'人·事·物：AI Native 销售体系的底层逻辑',path:'/Users/andredw/.codex/attachments/7c5b67b0-cde8-40f6-8a6e-ff4176ab0e9b/pasted-text.txt'};
export const types={journey:'Journey',memory:'记忆',knowledge:'知识',tool:'工具',rule_policy:'规则 / Policy',workflow:'固定程序',glossary:'术语',response:'表达'};
const rows=[
 ['qualification','线索认证','判断线索是否适合跟进','线索进入系统','Lead','SDR / 销售','认证结论与依据经销售确认',['行业','规模','需求','预算'],'01'],
 ['discovery','需求发现','明确需求、决策链与预算证据','线索认证通过或首次会议预约','Opportunity','销售 / 售前','需求记录与决策链经审查；预算未知时不可伪造确认',['痛点','决策链','预算来源','竞品'],'02'],
 ['solution','方案设计','形成符合已确认需求的可交付方案','需求明确','Solution','售前 / 销售','方案已获客户确认，能力承诺已通过内部核验',['需求基线','产品能力','实施约束'],'03'],
 ['negotiation','报价谈判','形成经授权的报价，获得客户确认并推进签约','方案确认或客户提出报价请求','Quote','销售 / 商务审批人','客户确认与生效报价回执齐备',['方案版本','报价规则','客户确认','审批记录'],'04'],
 ['delivery','上线交付','按已签约范围完成上线与验收','合同签署','DeliveryProject','交付经理 / 客户 IT','验收证据与客户验收确认齐备',['合同范围','交付计划','验收标准'],'05'],
 ['adoption','采用增购','识别使用障碍，并验证合适的增购需求','使用变化或客户主动提出新需求','Subscription','客户成功 / 销售','干预结果有证据；增购作为独立商机处理',['使用趋势','健康度依据','新需求'],'06'],
 ['renewal','续约保卫','处理续约风险并尊重客户选择','到期信号或客户提出取消意图','Subscription','客户成功 / 销售','续约有确认和回执；退出有独立结果记录',['合同到期','风险来源','客户意愿'],'07'],
 ['refund','退货退款','在授权范围内完成退货退款或客户接受的替代方案','客户提出退货退款','Order','客服 / 销售','退款到账或替代方案执行有回执与客户确认',['订单','政策资格','客户确认','支付回执'],'08']
];
export const journeys=rows.map(([id,name,goal,trigger,subject,owner,outcome,needs,num])=>({id,name,goal,trigger,subject,owner,outcome,needs,num,version:'0.2.0',status:'candidate',source_ref:{id:source.id,section:'05 · L2C 的 8 个 Journey'}}));
export const relations=[
 {from:'qualification',to:'discovery',event:'lead.qualified',mode:'启动',reason:'线索适配结论已确认'},
 {from:'discovery',to:'solution',event:'needs.confirmed',mode:'启动',reason:'需求基线已确认'},
 {from:'solution',to:'negotiation',event:'solution.accepted',mode:'启动',reason:'客户请求报价'},
 {from:'negotiation',to:'discovery',event:'decision_maker.changed',mode:'并行复核',reason:'新增决策人；谈判实例保留，等待决策链复核'},
 {from:'negotiation',to:'delivery',event:'contract.signed',mode:'启动',reason:'签约回执齐备后启动交付'},
 {from:'delivery',to:'adoption',event:'delivery.accepted',mode:'启动',reason:'验收后的持续采用'},
 {from:'adoption',to:'renewal',event:'renewal.risk_observed',mode:'关联',reason:'需要续约责任人评估风险'},
 {from:'refund',to:'renewal',event:'product.dissatisfaction_recorded',mode:'风险提示',reason:'不自动认定续约失败；生成待核验信号'}
];
const eq=(path,value)=>({path,equals:value});
const b=(id,type,title,text,c=null,section='03 · Context Engine 的 8 类 Context Block',basis='来源明确',level=0)=>({id,type,title,text,condition:c,source_ref:{id:source.id,section},basis,level,enabled:true,version:'0.2.0'});
export const blocks=[
 ...journeys.map(j=>({...b('journey.'+j.id,'journey',j.name+'目标',j.goal,eq('journey.id',j.id),'05 · L2C 的 8 个 Journey'),definition_ref:{id:j.id,version:j.version}})),
 b('memory.relationship','memory','角色、关系与交互记忆','只投影已授权的关系和历史信息；实际记忆值保留在实例侧。',eq('access.allowed',true)),
 b('knowledge.product','knowledge','产品能力与案例','按当前客体检索已生效的产品能力、约束和案例；没有材料时保留待补。',null),
 b('tool.object_read','tool','读取业务对象','按对象与字段授权获取当前状态、版本及回读时间。',eq('access.allowed',true)),
 b('policy.boundary','rule_policy','授权与承诺边界','模型提出候选方案；授权政策、审批和客户明确确认共同限制外部行动。',null,'03 · Journey 的本质','设计补充'),
 b('workflow.review','workflow','核验与审批程序','对必须有顺序的核验、审批、确认、回读使用 Workflow。',null),
 b('glossary.shared','glossary','统一业务术语','业务对象、角色、事件和证据使用稳定标识，避免跨场景歧义。'),
 b('response.shared','response','表达与禁止承诺','讲明已确认事实与下一步；对未经授权的价格或能力不作承诺。'),
 b('knowledge.roi','knowledge','ROI 与续约价值','CFO 场景参考：以可验证数据讨论收益；偏好属于待验证假设。',{all:[eq('journey.id','negotiation'),eq('person.role','CFO'),eq('object.customer_type','existing')]},'03 · 报价谈判场景 A','场景推断',1),
 b('workflow.admission','workflow','新客户准入核验','首次合作时先明确准入要求、采购程序和审批链。',{all:[eq('journey.id','negotiation'),eq('object.customer_type','new')]},'03 · 报价谈判场景 B','来源明确',1),
 b('policy.custom','rule_policy','定制承诺审查','定制能力需要售前和负责人核验，不能因客户角色高就自动放行。',{all:[eq('journey.id','negotiation'),eq('object.custom',true)]},'03 · 报价谈判场景 C','设计补充',1)
];
export const initialPackage=()=>({schema_version:'journey-composition/0.2',id:'sales.people-events-objects',version:'0.2.0',status:'draft',sources:[source],journeys:structuredClone(journeys),context_blocks:structuredClone(blocks),relations:structuredClone(relations),policy:{id:'quote.authorization',authority_ref:'',review_status:'pending',max_discount_pct:null},lifecycle:{states:['active','waiting_evidence','waiting_approval','succeeded','failed','cancelled'],start:'active',timeout_hours:24,retry_limit:2,timeout_target:'waiting_evidence',state_projection:'events_and_evidence'},unknown_policy:'request_evidence',focus_policy:'one_per_turn',instance_dedupe:['definition_id','subject_id','active_goal'],action_contract:{phases:['proposal','guard','approval_if_needed','dispatch','receipt'],idempotency_key:['instance_id','action_id'],success_requires:['customer_confirmation','execution_receipt']}});
export const scenarios={
 cfo:{name:'CFO · 老客户',person:{role:'CFO'},object:{customer_type:'existing',custom:false},access:{allowed:true},evidence:{customer_confirmation:false,execution_receipt:false}},
 procurement:{name:'采购经理 · 新客户',person:{role:'采购经理'},object:{customer_type:'new',custom:false},access:{allowed:true},evidence:{customer_confirmation:false,execution_receipt:false}},
 ceo:{name:'CEO · 战略定制',person:{role:'CEO'},object:{customer_type:'strategic',custom:true},access:{allowed:true},evidence:{customer_confirmation:false,execution_receipt:false}}
};
export function project(pkg,context,level=1){return pkg.context_blocks.map(block=>{const match=condition(block.condition,context);const visible=block.enabled&&block.level<=level&&match===true;return {...block,visible,reason:!block.enabled?'设计中停用':block.level>level?'披露层级不足':match===null?'缺失事实 · 未知':match?'条件匹配':'与当前情境不匹配'};});}
export function checkProposal(pkg,context){
 if(context.access.allowed!==true)return {state:'blocked',reason:'业务对象读取权限未确认'};
 if(pkg.policy.review_status!=='confirmed'||!pkg.policy.authority_ref.trim()||!Number.isFinite(pkg.policy.max_discount_pct))return {state:'waiting_policy',reason:'缺少已确认的报价政策来源与授权额度'};
 if(!Number.isFinite(context.discount_pct))return {state:'waiting_evidence',reason:'请求折扣未知'};
 if(context.discount_pct<0||context.discount_pct>100)return {state:'blocked',reason:'请求折扣必须介于 0–100%'};
 if(context.discount_pct>pkg.policy.max_discount_pct)return {state:'waiting_approval',reason:'超出授权额度，需要独立审批'};
 if(context.object.custom!==false)return {state:'waiting_approval',reason:'定制需求或定制状态未知，需要能力核验'};
 if(context.evidence.customer_confirmation!==true)return {state:'waiting_evidence',reason:'缺少客户明确确认'};
 if(context.evidence.execution_receipt!==true)return {state:'ready',reason:'模拟守卫允许提案；尚无执行回执，不能判定完成'};
 return {state:'succeeded',reason:'模拟客户确认与执行回执齐备'};
}
export function runChecks(pkg){
 const base={...structuredClone(scenarios.cfo),journey:{id:'negotiation'},discount_pct:10};
 const confirmed=structuredClone(pkg);confirmed.policy={...confirmed.policy,authority_ref:'SIM-POLICY',review_status:'confirmed',max_discount_pct:15};
 const allEvidence={...structuredClone(base),evidence:{customer_confirmation:true,execution_receipt:true}};
 const tests=[
 ['未知角色不加载 CFO 专属内容',()=>!project(pkg,{...base,person:{role:null}}).find(b=>b.id==='knowledge.roi').visible],
 ['采购场景加载准入程序',()=>project(pkg,{...scenarios.procurement,journey:{id:'negotiation'}}).find(b=>b.id==='workflow.admission').visible],
 ['未授权不披露客户记忆',()=>!project(pkg,{...base,access:{allowed:false}}).find(b=>b.id==='memory.relationship').visible],
 ['政策待确认时阻断提案',()=>checkProposal({...confirmed,policy:{...confirmed.policy,review_status:'pending'}},base).state==='waiting_policy'],
 ['超过折扣额度转审批',()=>checkProposal(confirmed,{...allEvidence,discount_pct:20}).state==='waiting_approval'],
 ['仅有客户确认不能判定完成',()=>checkProposal(confirmed,{...allEvidence,evidence:{customer_confirmation:true,execution_receipt:false}}).state==='ready'],
 ['客户确认与回执共同证明完成',()=>checkProposal(confirmed,allEvidence).state==='succeeded']
 ];
 return tests.map(([name,fn])=>{try{return {name,passed:fn()===true};}catch(e){return {name,passed:false,error:e.message};}});
}
export function validatePackage(pkg){
 const errors=[];
 for(const j of pkg.journeys)for(const field of ['goal','owner','outcome'])if(!j[field]?.trim())errors.push(j.name+'：'+field+' 不能为空');
 for(const edge of pkg.relations)if(!pkg.journeys.some(j=>j.id===edge.from)||!pkg.journeys.some(j=>j.id===edge.to))errors.push('Journey 关联引用不存在');
 if(pkg.policy.max_discount_pct!==null&&(!Number.isFinite(pkg.policy.max_discount_pct)||pkg.policy.max_discount_pct<0||pkg.policy.max_discount_pct>100))errors.push('折扣范围必须为 0–100，或保留未知');
 if(pkg.policy.review_status==='confirmed'&&(!pkg.policy.authority_ref.trim()||pkg.policy.max_discount_pct===null))errors.push('本地政策确认需要来源引用和额度');
 return errors;
}
