from pathlib import Path
import ast,json,hashlib,re
APP=Path('/Users/andredw/workspace/dintal/dintal-master/src/cust-onbd-master')
CTX=Path('/Users/andredw/workspace/dintal/dintal-tools/src/mcp-tools/dintal-addon-cust-onbd-context')
BASE=Path('/Users/andredw/workspace/cognitive/document/80-articles')
OUT=BASE/'diagrams/2026-10-20-开户完整本体图谱'
M='knowledge-base/ontology/01-本体-开户对象模型.json';P='knowledge-base/flows/05-MVP卡片策略.json';I='knowledge-base/skills/onboarding-intent-router/references/intent-contract.json'
sources={}
def load(rel,root=APP):
 raw=(root/rel).read_bytes();key=('context/' if root==CTX else 'app/')+rel
 sources[key]={'path':str(root/rel),'sha256':hashlib.sha256(raw).hexdigest()}
 return json.loads(raw)
def source(rel,pointer='',root=APP,line=None):
 path=root/rel;key=('context/' if root==CTX else 'app/')+rel
 if key not in sources:
  raw=path.read_bytes();sources[key]={'path':str(path),'sha256':hashlib.sha256(raw).hexdigest()}
 return {'path':str(path),'pointer':pointer,**({'line':line} if line else {})}
m=load(M);p=load(P);intent=load(I);legacy=load('knowledge-base/ontology/03-约束规则.json');branches=load('knowledge-base/flows/02-分支规则.json')
objects=[{'id':o['id'],'kind':'object','label':o['name'],'description':o['cardinality'],'properties':o['properties'],'fields':[f for f in m['fields'] if f['binding'].split('.')[0]==o['id']],'status':'声明模型','source':source(M,f"/objects/{i}")} for i,o in enumerate(m['objects'])]
object_ids={o['id'] for o in objects};field_map={f['id']:f for f in m['fields']}
def touches(fields):return sorted({field_map[x]['binding'].split('.')[0] for x in fields if x in field_map})
families=[];rules=[]
def family(id,label,description):families.append({'id':id,'kind':'family','label':label,'description':description})
def rule(id,label,family_id,raw,related,src,status='当前定义'):
 rules.append({'id':'rule-'+id,'kind':'rule','label':label,'family':family_id,'raw':raw,'objects':sorted(set(related)),'source':src,'status':status})
family('ontology','本体与来源约定','对象身份、来源保留、卡片范围与未知语义')
for i,r in enumerate(m['rules']):rule(f'ontology-{i+1}',r,'ontology',r,['application','field_evidence','card_instance'],source(M,f'/rules/{i}'),'源模型约定')
for k,v in m['source_routes'].items():rule('source-'+k,v['label']+'：来源与确认要求','ontology',v,['field_evidence'],source(M,'/source_routes/'+k),'源模型约定')
family('field','字段校验与角色人数','逐字段格式、枚举、人员名单和单项校验')
for i,f in enumerate(m['fields']):
 for k in ['validation','item_validation','roles']:
  if f.get(k):rule(f"field-{f['id']}-{k}",f['label']+{'validation':'校验','item_validation':'逐项校验','roles':'角色人数约束'}[k],'field',f[k],touches([f['id']]),source(M,f'/fields/{i}/{k}'))
family('required','活动基础要求','18 个卡片模板各自的必填与可确认范围')
family('conditional','条件分支要求','地址一致性、上级单位与账户类型的条件必填')
family('navigation','活动调度与展示','前置条件、优先级、暂缓与按需显示')
card_names={c['id']:c['name'] for c in m['cards']}
for key,c in p['cards'].items():
 related=touches(c['fields']) or ['application']
 rule('required-'+key,card_names[key]+'：基础要求','required',{'card_id':key,**c},related,source(P,'/cards/'+key),'兼容保留' if c.get('deprecated') else '当前演示策略')
 for n,b in enumerate(c.get('conditions',[])):
  field=field_map.get(b['field'],{}).get('label',b['field'])
  cond='/'.join('是' if x is True else '否' if x is False else str(x) for x in b['equals'])
  rule(f'condition-{key}-{n}',field+'为'+cond+'时补充信息','conditional',b,touches([b['field']]+b['required']),source(P,f'/cards/{key}/conditions/{n}'),'当前演示策略')
for key,a in p['activities'].items():rule('activity-'+key,card_names[key]+'：前置与优先级','navigation',a,touches(a.get('requires',[])) or touches(p['cards'][key]['fields']) or ['application'],source(P,'/activities/'+key),'兼容保留' if p['cards'][key].get('deprecated') else '当前演示策略')
rule('navigation-global','意图优先、候选优先、再按优先级调度','navigation',{'navigation':p['navigation'],'explicit_intent_first':True,'pending_confirmation_next':True,'deferred_not_repeated':True},['application','card_instance','field_evidence'],source('server/services/onboarding_orchestrator.py',line=127),'运行逻辑摘要')
family('domain','枚举、日期与预约','值域、时间格式、工作日时段与预约前置条件')
for k,v in p['field_domains'].items():rule('domain-'+k,field_map.get(k,{}).get('label',k)+'：允许值','domain',v,touches([k]),source(P,'/field_domains/'+k),'当前演示策略')
for k,v in p['field_formats'].items():rule('format-'+k,field_map[k]['label']+'：格式','domain',v,touches([k]),source(P,'/field_formats/'+k),'当前演示策略')
rule('appointment-calendar','预约工作日与办理时段','domain',p['appointment_rules'],['service_request','branch'],source(P,'/appointment_rules'),'演示日历，银行未配置')
rule('appointment-prerequisites','预约前确认企业与开户对接人','domain',p['appointment_prerequisites'],touches(p['appointment_prerequisites']),source(P,'/appointment_prerequisites'),'当前演示策略')
family('materials','账户与人员材料清单','四类账户必备材料，证件分件与人员角色')
material_object={'营业执照':['company','company_certificate','document'],'法定代表人身份证':['person','person_certificate','role_assignment','document'],'经办人身份证':['person','person_certificate','role_assignment','document'],'公司章程':['company','document'],'开户许可证':['account_request','company','document'],'临时户资料':['account_request','document'],'专户资料':['account_request','document']}
for profile in ['basic','general','temporary','special']:
 rel=f'knowledge-base/scripts/materials/{profile}_account.json';d=load(rel)
 for j,v in enumerate(d['materials']):rule(f'material-{profile}-{j}',d['account_type']+'：'+v['name'],'materials',v,material_object[v['name']],source(rel,f'/materials/{j}'),'业务文档映射，待银行确认')
parts=load('knowledge-base/config/material-parts.json')
for k,v in parts['parts'].items():rule('parts-'+k,{'identity':'身份证人像面与国徽面','company_articles':'章程股权页与落款页'}[k],'materials',v,['document','person_certificate'] if k=='identity' else ['document','company'],source('knowledge-base/config/material-parts.json','/parts/'+k))
rule('person-material-deduplication','按人员身份与明确兼任关系生成材料清单','materials',{'person_roles':parts['person_roles'],'additional_roles':parts['additional_roles'],'same_name_is_not_same_person':True},['person','role_assignment','person_certificate','document'],source('server/services/material_requirements.py',line=8),'运行逻辑摘要')
family('document','资料内容与归属强校验','正文、主体、证件正反面、出资内容和有效期')
rel='server/services/document_validation.py';path=APP/rel;tree=ast.parse(path.read_text())
for idx,n in enumerate(n for n in ast.walk(tree) if isinstance(n,ast.Call) and isinstance(n.func,ast.Name) and n.func.id=='require' and len(n.args)>=3):
 raw={'condition':ast.unparse(n.args[0]),'code':ast.literal_eval(n.args[1]) if isinstance(n.args[1],ast.Constant) else ast.unparse(n.args[1]),'message':ast.literal_eval(n.args[2]) if isinstance(n.args[2],ast.Constant) else ast.unparse(n.args[2])}
 label=raw['message'];label=label if isinstance(label,str) else str(label)
 related=['document','company','company_certificate']
 if any(x in label for x in ['身份证','证件人员','所选人员','签发机关','人像面','国徽面']):related=['document','person','person_certificate']
 if any(x in label for x in ['账户','临时户','专户']):related+=['account_request']
 rule('document-'+str(idx+1),label,'document',raw,related,source(rel,line=n.lineno),'运行时内容校验')
family('intent','意图提议安全边界','模型仅提议，候选来自当前查询，不越权写入')
labels={'llm_is_candidate_only':'模型只生成候选','skill_must_not_write_context':'路由 Skill 不直接写事实','card_confirmation_is_write_boundary':'卡片确认是事实写入边界','credit_code_sources':'企业身份来源限定','low_confidence_threshold':'模型提议接受阈值','unknown_tool_action':'未知能力不得伪执行','replacement_query_never_written':'换企业查询词不写主体名称','unavailable_model_action':'模型不可用时保留输入与状态','keyword_intent_fallback':'普通会话不使用关键词兜底写入','candidate_selection_requires_current_lookup_id':'选择候选必须匹配当前查询代次','restart_requires_explicit_versioned_confirmation':'重置需要明确且有版本的确认'}
for k,v in intent['safety'].items():rule('intent-'+k,labels.get(k,k),'intent',{k:v},['application','company','card_instance','field_evidence'],source(I,'/safety/'+k),'当前意图契约')
family('confirmation','确认范围、版本与回读','提交范围一致，写入值、证据与回执版本相符')
for key,label,raw in [
('scope','本次确认仅覆盖当前展示的字段',{'submission_scope':'scope_fields','same_scope_for_write_and_readback':True}),
('revision','卡片与申请版本匹配',{'card_revision':'current application revision','card_instance_id':'current card'}),
('readback','存储值、证据值与提交值一致',{'stored_matches':True,'evidence_matches':True,'application_matches':True,'snapshot_revision_at_least_receipt':True}),
('confirmed','确认标记成立且不残留候选',{'confirmed':True,'draft':False,'candidate_pending':False})]:rule('confirmation-'+key,label,'confirmation',raw,['application','card_instance','field_evidence'],source('server/services/formkit_service.py',line=279 if key in ['readback','confirmed'] else 316),'运行守卫摘要')
family('replacement','更换企业与证据失效','查询提议、明确确认、旧主体保护与依赖重算')
for key,label,raw in [
('begin','确认切换前保留原主体',{'actions':['begin','update','cancel','confirm'],'source':'enterprise_lookup'}),
('stored','仅提交服务端保存的真实企业候选',{'replacement_id':'current proposal','client_identity_fields':'not accepted'}),
('revision','替换提议与卡片版本一致',{'proposal_revision':'current revision','card_revision':'current revision'}),
('confirm','明确核对查询结果后确认切换',{'confirmed':True,'confirmation_channel':'company_replacement','status':'detail_review'}),
('dependencies','主体切换后重评人员、资料与办理记录',{'documents':'revalidate binding','appointment':'requires_confirmation','submission':'requires_resubmission'})]:rule('replacement-'+key,label,'replacement',raw,['application','company','company_relationship','person','document','field_evidence','service_request'],source('core/company_replacement.py',root=CTX,line=9),'运行守卫摘要')
family('restart','撤销重新申请','草稿边界、提议确认、幂等后继与恢复')
for key,label,raw in [
('draft','仅允许符合条件的草稿重置',{'stages':['not_started','collecting','uploading'],'submitted_or_external_work':'requires staff'}),
('version','重置确认绑定提议与当前版本',{'restart_id':'current proposal','revision':'current revision'}),
('explicit','自然语言仅发起提议，明确确认后撤销',{'confirmed':True,'request_is_not_confirmation':True}),
('successor','旧申请撤销，新申请使用稳定后继 ID',{'old_status':'withdrawn','retry':'same successor application'}),
('recovery','两次持久化之间失败可恢复同一后继',{'action':'recover','old_materials':'stay with previous application'})]:rule('restart-'+key,label,'restart',raw,['application','document','field_evidence','card_instance'],source('core/application_restart.py',root=CTX,line=8),'运行守卫摘要')
family('platform','平台提交与外部回执','完整性门禁、预约意向与银行交接边界')
for key,label,raw in [
('review','最终提交同时检查字段、人员、候选与材料',{'pending_confirmation':'empty','missing_fields':'empty','missing_materials':'empty'}),
('document-effective','只有当前有效且客户确认的资料计入齐备',{'customer_confirmed':True,'parse_status':'parsed','validation.passed':True,'binding_review_required':False,'removed':False,'superseded':False}),
('appointment','平台预约登记不等于银行正式预约',{'appointment_status':'registered','bank_calendar_configured':False}),
('handoff','银行结果须有独立回执',{'bank_handoff':'awaiting_integration','institution_verified':False,'external_items':'not_connected'})]:rule('platform-'+key,label,'platform',raw,['application','document','service_request','branch','field_evidence'],source('core/platform_operations.py',root=CTX) if key!='document-effective' else source('server/services/material_requirements.py',line=97),'当前集成边界' if key in ['appointment','handoff'] else '运行守卫摘要')
family('branches','源业务分支','保留源流程分支，运行以当前活动策略与意图契约为准')
for k,v in branches['branches'].items():
 label={'address_business_match':'经营地址一致时复用','address_business_not_match':'经营地址不同则补充','address_business_confirmation_retry':'经营地址否认后重采','address_billing_match':'对账地址一致时复用','address_billing_not_match':'对账地址不同则补充','address_billing_confirmation_retry':'对账地址否认后重采','on_site_service_request':'客户主动询问上门服务','on_site_service_confirmed':'明确上门意向后切换说明'}[k]
 rule('branch-'+k,label,'branches',v,['address','service_request'] if 'site' in k else ['address'],source('knowledge-base/flows/02-分支规则.json','/branches/'+k),'源流程映射，当前策略优先')
family('legacy','历史定义与待对齐项','完整保留旧约束，不自动视作当前生效或已接通能力')
for group in ['entities','cross_entity_rules','error_handling']:
 for k,v in legacy[group].items():rule('legacy-'+group+'-'+k,{'entities':'旧字段','cross_entity_rules':'旧跨对象规则','error_handling':'旧异常策略'}[group]+'：'+k,'legacy',v,['application'],source('knowledge-base/ontology/03-约束规则.json','/'+group+'/'+k),'历史待对齐')
rule('legacy-validation-priority','旧约束校验优先级','legacy',legacy['validation_priority'],['application'],source('knowledge-base/ontology/03-约束规则.json','/validation_priority'),'历史待对齐')

A=[]
def action(id,label,objects,families,entry,rel,root=APP,description=''):
 A.append({'id':'action-'+id,'kind':'action','label':label,'objects':objects,'families':families,'entry':entry,'description':description,'status':'按实现边界整理的业务动作','source':source(rel,root=root)})
action('create','创建开户申请',['application'],['ontology'],'create_journey','core/journey_service.py',CTX)
action('draft','暂存未确认字段候选',['application','company','person','address','account_request','field_evidence'],['field','intent','ontology'],'remember_batch · draft','core/journey_service.py',CTX)
action('confirm-fields','确认并保存当前卡片字段',['application','company','address','person','role_assignment','company_certificate','person_certificate','account_request','field_evidence','card_instance'],['required','conditional','field','confirmation','intent'],'/card/submit','server/services/formkit_service.py',description='按本次 scope 写入，物理聚合存储与声明对象模型仍有差距。')
action('attach','关联上传材料',['application','document'],['materials','ontology'],'/documents/attach','server/routes/documents.py')
action('parse-start','开始材料识别',['document'],['materials','document'],'document_operation: parse_start','core/document_state.py',CTX)
action('parse-finish','写入识别结果与候选',['document','field_evidence'],['document','confirmation'],'document_operation: parse_finish','core/document_state.py',CTX)
action('confirm-document','客户确认当前材料',['document','field_evidence'],['document','materials','confirmation'],'/documents/confirm','server/routes/documents.py',description='材料确认与字段事实确认分别保留边界。')
action('remove','移除错误材料',['document'],['confirmation','platform'],'/documents/remove','server/routes/documents.py',description='从申请有效资料中移除，不等于自动删除远端文件。')
for key,label in [('begin','发起更换企业提议'),('update','更新企业查询候选'),('cancel','取消更换企业'),('confirm','确认切换开户企业')]:
 action('company-'+key,label,['application','company','person','document','field_evidence','service_request'] if key=='confirm' else ['application','company'],['replacement','intent','confirmation'],'company_replacement_action: '+key,'core/company_replacement.py',CTX)
for key,label in [('request','发起撤销重申提议'),('cancel','取消撤销重申'),('confirm','确认撤销并重新申请'),('recover','恢复同一个后继申请')]:
 action('restart-'+key,label,['application','document','card_instance'] if key in ['confirm','recover'] else ['application'],['restart','confirmation'],'restart_journey: '+key,'core/application_restart.py',CTX)
action('defer','暂缓当前活动',['application','card_instance'],['navigation','intent'],'conversation · llm_intent.action=defer','server/routes/conversation.py')
action('resume','恢复暂缓活动',['application','card_instance'],['navigation','intent'],'conversation · llm_intent.action=resume','server/routes/conversation.py')
action('appointment','登记平台预约意向',['application','service_request','branch'],['domain','platform','confirmation'],'record_card_operation · card_id=service_appointment','core/platform_operations.py',CTX)
action('submit','提交申请至平台',['application','account_request','document','field_evidence','service_request'],['platform','required','conditional','field','materials','document','confirmation'],'submit_for_review → record_card_operation','core/journey_service.py',CTX)
action('record-evidence','登记业务证据',['application','field_evidence'],['ontology'],'record_evidence','core/journey_service.py',CTX)
action('confirm-evidence','确认业务证据',['application','field_evidence'],['ontology','confirmation'],'confirm_evidence','core/journey_service.py',CTX)
action('advance','推进旅程阶段',['application'],['platform'],'advance_stage','core/journey_service.py',CTX)

relationships=[]
def rel(a,b,label,property,status='属性引用推导'):
 relationships.append({'id':'object-rel-'+str(len(relationships)+1),'from':a,'to':b,'label':label,'property':property,'status':status,'source':source(M,'/objects')})
for a,b,label,prop in [
('application','company','开户主体','company_id'),('application','account_request','提出账户需求','account_request_id'),('application','service_request','提出办理请求','service_request_id'),('application','branch','引用网点','branch_id'),('application','person','邮件收件人','email_recipient_person_id'),
('company','address','注册地址','registered_address_id'),('company','company_certificate','主要企业证件','primary_certificate_id'),('company_certificate','company','证件所属企业','company_id'),('person_certificate','person','证件所属人员','person_id'),('person','person_certificate','身份证件','identity_certificate_ids'),
('role_assignment','application','所属申请','application_id'),('role_assignment','company','角色所在企业','company_id'),('role_assignment','person','角色承担人','person_id'),('role_assignment','person_certificate','适用证件','certificate_id'),('role_assignment','document','授权依据','authorization_document_ids'),
('company_relationship','company','下级与上级企业','child_company_id / parent_company_id'),('account_request','application','所属申请','application_id'),('service_request','application','所属申请','application_id'),('service_request','person','办理联系人','liaison_person_id'),('service_request','address','办理地址','service_address_id'),('branch','address','网点地址','address_id'),
('document','application','归属本次申请','application_id'),('document','company','企业材料归属','owner_object_type / owner_object_id'),('document','person','人员材料归属','owner_object_type / owner_object_id'),('company_certificate','document','证件原始资料','document_ids'),('person_certificate','document','证件原始资料','document_ids'),('field_evidence','application','所属申请','application_id'),('field_evidence','company','绑定对象属性','object_type / object_id / property'),('field_evidence','person','绑定对象属性','object_type / object_id / property'),('field_evidence','field_evidence','替代旧证据','supersedes_id'),('card_instance','application','当前活动所属申请','application_id'),('card_instance','role_assignment','绑定活动角色','bound_roles'),('card_instance','field_evidence','展示字段依据','field_refs')]:rel(a,b,label,prop)
for f in families:
 rr=[r for r in rules if r['family']==f['id']];f['count']=len(rr);f['objects']=sorted({o for r in rr for o in r['objects']})
# Namespace identifiers: the document object and its rule family are different nodes.
for f in families: f['id']='family-'+f['id']
for r in rules: r['family']='family-'+r['family']
for a in A: a['families']=['family-'+f for f in a['families']]
for a in A:
 path=Path(a['source']['path']);code=path.read_text()
 lookup={'action-create':'create_journey','action-draft':'remember_batch','action-confirm-fields':'submit_card',
 'action-attach':'attach','action-parse-start':'apply_document_operation','action-parse-finish':'apply_document_operation',
 'action-confirm-document':'confirm','action-remove':'remove_document','action-appointment':'record_card_operation',
 'action-submit':'submit_for_review','action-record-evidence':'record_evidence','action-confirm-evidence':'confirm_evidence',
 'action-advance':'advance_stage'}
 symbol=lookup.get(a['id'])
 if a['id'].startswith('action-company-'):symbol='replace_company'
 if a['id'].startswith('action-restart-'):symbol='restart_application'
 if symbol:
  defs=[n for n in ast.walk(ast.parse(code)) if isinstance(n,(ast.FunctionDef,ast.AsyncFunctionDef)) and n.name==symbol]
  if defs:a['source']['line']=defs[0].lineno
 if a['id'] in ['action-defer','action-resume']:a['source']['line']=1024
intents=[{'id':'intent-'+k,'kind':'intent','label':k,'description':v,'raw':v,'source':source(I,'/actions/'+k),'status':'模型路由动词，不代表已执行'} for k,v in intent['actions'].items()]
# Referential checks validate extracted coverage, not bank approval.
assert len(objects)==14 and sum(len(o['fields']) for o in objects)==97
assert len({r['id'] for r in rules})==len(rules)
assert all(set(r['objects'])<=object_ids for r in rules)
assert all(set(a['objects'])<=object_ids for a in A)
assert all(set(a['families'])<={f['id'] for f in families} for a in A)
assert all(e['from'] in object_ids and e['to'] in object_ids for e in relationships)
data={'schema_version':1,'title':'企业开户｜对象、规则与 Action 全量模型图谱','date':'2026-10-20','model_version':m['version'],'status':'demo_runtime_bank_semantics_pending','scope':'覆盖本体全部14类对象、97字段；知识包声明规则；资料校验 require 条件；关键运行守卫摘要；业务写动作及模型路由动词。未将任意代码分支宣称为业务规则，也不将声明对象等同于物理规范化存储。','objects':objects,'families':families,'rules':rules,'actions':A,'intents':intents,'relationships':relationships,'sources':sources,'counts':{'objects':len(objects),'properties':sum(len(o['properties']) for o in objects),'fields':len(m['fields']),'rule_families':len(families),'rules':len(rules),'actions':len(A),'intents':len(intents),'object_relationships':len(relationships)},'known_gaps':[{'label':'两项目标属性未在对象属性中声明','items':['customer_persons → application.persons','billing_contacts_count → account_request.billing_contacts_count']},{'label':'复合字段需要适配展开','items':['appointment_time → appointment_start / appointment_end','location_info → 坐标 / 精度 / 来源 / 采集信息']},{'label':'声明与实现分开理解','items':['业务关系按属性引用与调用边界整理','Action 名称是业务语义归纳，entry 才是实际入口','历史 AML / 人行等描述不代表当前接通银行系统','本图为模型定义图，不含客户实例与生产凭据']}], 'raw_model':m,'raw_card_policy':p,'raw_intent_contract':intent,'raw_legacy_constraints':legacy}
OUT.with_suffix('.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n')
print(json.dumps({'file':str(OUT.with_suffix('.json')),'counts':data['counts']},ensure_ascii=False))
