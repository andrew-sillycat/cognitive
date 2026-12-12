/* Explicit demonstration definitions; never loaded by the Vue repository view. */
(() => {
const LOGICS=[
  {
    id:'source_channel',name:'上级通知来源判定',ability:'文档理解',scenario:'主题路由',type:'推理',strength:'firm',source:'expert',semantic:'reviewed',implStatus:'active',
    statement:'发文单位相对当前办理单位属于上级，且来文文种为通知时，该来文按上级来文处理。',
    intent:'判断来文是否应归入上级来文渠道。',scope:'政务 OA / 主题路由 / 福田租户',objectBinding:'IncomingDocument',semanticVersion:'1.0.0',validity:'2026-01-01 起有效',
    reads:['DocTypeDecision.primary','OrganizationIdentityDecision.identity'],conclusion:{schema:'SourceChannelDecision',copy:'source_channel = superior_document，并保留候选、置信度和证据。'},exceptions:['租户特殊组织关系','上级单位发“请示”等异常组合'],
    evidence:['文种命中原文 span','有效组织关系记录','知识发布版本'],conflict:'prefer_more_specific_scope',priority:90,stage:{no:1,name:'预处理'},
    prohibitions:['不得仅凭标题含“通知”二字判定为上级来文','不得把转发单位当作发文单位','不得在组织关系缺失时按行政级别猜测上下级'],
    boundaries:['平级单位发来的通知','转发上级文件但发文主体为平级单位','上级单位发来的请示等异常文种组合'],
    reviewWhen:['发文单位与当前办理单位的有效组织关系记录缺失','同一来文出现多个发文主体且无法确定主体'],
    retrieval:{alwaysRecall:false,cues:['通知','转发','关于'],semantic:['判断来文渠道归属']},exclusiveWith:[],
    implementations:[
      {role:'primary',id:'source_channel_table_v3',name:'来源渠道决策表',kind:'deterministic',version:'3.1.0',status:'active',executor:'builtin.decision_table',binding:'source_channel_mapping_v3',tools:[],latency:'18 ms'},
      {role:'fallback',id:'source_channel_reasoning_v2',name:'模糊来源判断 Skill',kind:'reasoning',version:'2.4.1',status:'active',executor:'framework.reasoning_skill',binding:'skill://ambiguous_source_channel',tools:['document.read_spans','ontology.query_relationship'],latency:'1.8 s'},
      {role:'shadow',id:'source_channel_classifier_v4',name:'来源分类模型',kind:'model',version:'4.0.0-rc2',status:'shadow',executor:'model.classifier',binding:'model://gov-source-v4',tools:[],latency:'220 ms'}
    ],
    assurance:{contract:'24 / 24',regression:'98 / 100',benchmark:'95.4%',unknown:'1.2%',override:'2.6%',release:'允许发布'},
    tests:[['正例','市住建局 + 通知','matched'],['反例','街道办 + 通知','unmatched'],['禁止推理','仅标题含“通知”','unmatched'],['转人工','上级身份缺失','review']],
    sample:'深圳市住房建设局关于开展有关工作的通知',dry:{status:'matched',confidence:'.93',conclusion:'source_channel = superior_document',facts:'doc_type=notice · sender_identity=superior',evidence:'标题 span-title-01 · org-relation-203',trace:'LT-20260715-001'},
    versions:[['语义 v1.0.0','2026-07-01','专家组确认“通知 × 上级”业务语义'],['实现 v3.1.0','2026-07-12','决策表成为 primary'],['影子 v4.0.0-rc2','2026-07-15','分类模型进入 shadow 对比']]
  },
  {
    id:'responsibility',name:'主责单位判断',ability:'责任归属',scenario:'职责匹配',type:'推理',strength:'firm',source:'expert',semantic:'reviewed',implStatus:'review',
    statement:'根据事项对象、动作、职责环节和属地，判断主责与会同单位；关键词只能召回候选，不能直接决定最终归口。',intent:'判断事项应由谁主责、谁会同。',scope:'政务 OA / 责任归属 / 福田租户',objectBinding:'Matter × ResponsibilityItem',semanticVersion:'1.2.0',validity:'2026-06-01 起有效',
    reads:['Matter.objects','Matter.actions','ScenarioDecision','ResponsibilityItem','OrganizationRelationship'],conclusion:{schema:'RoutingDecision',copy:'lead_units / co_units / leader / confidence / review_flags'},exceptions:['跨部门综合事项','职责条目过期','多个主责得分接近'],evidence:['原文任务 span','职责条目版本','组织关系版本'],conflict:'require_human_review',priority:85,stage:{no:2,name:'职责绑定'},
    prohibitions:['不得因单位被提及、收件、行政对口、主题相关或机制成员身份直接定责','不得仅凭宽泛业务领域名称判定主办或协办','不得跨事项拼接职责范围和原文事实','关键词只能召回候选，不得直接决定最终归口'],
    boundaries:['地点、抄送、参会或列席信息','背景叙述里出现的历史参与单位','只有主题相关但无当前办理动作'],
    reviewWhen:['多个候选主责得分接近且无法区分核心动作','匹配到的职责条目已过期或未 approved','原文动作对象不完整'],
    retrieval:{alwaysRecall:true,cues:['牵头','负责','配合','承办'],semantic:['判断主责与会同单位']},exclusiveWith:['parking'],
    implementations:[
      {role:'primary',id:'routing_hybrid_v5',name:'职责召回与联合裁决',kind:'hybrid',version:'5.2.0',status:'review',executor:'workflow.readonly',binding:'activity://routing-judge-v5',tools:['responsibility.search','ontology.query_relationship','document.read_spans'],latency:'2.3 s'},
      {role:'shadow',id:'routing_reasoner_v6',name:'归口 Reasoner',kind:'reasoning',version:'6.0.0-alpha',status:'shadow',executor:'framework.reasoning_skill',binding:'skill://routing-reasoner-v6',tools:['responsibility.search','ontology.query_relationship'],latency:'2.7 s'}
    ],
    assurance:{contract:'31 / 31',regression:'91 / 100',benchmark:'89.8%',unknown:'6.8%',override:'11.2%',release:'需复核'},tests:[['正例','点名牵头单位','matched'],['反例','只有背景词','unmatched'],['禁止推理','仅出现在收件名单','unmatched'],['转人工','两单位职责重叠','review']],
    sample:'请区发展改革局牵头，数据管理局配合推进产业规划有关工作。',dry:{status:'matched',confidence:'.86',conclusion:'lead=区发展改革局 · co=数据管理局',facts:'action=牵头推进 · object=产业规划',evidence:'原文 span-12 · responsibility-R103',trace:'LT-20260715-014'},versions:[['语义 v1.2.0','2026-07-03','增加“对象+动作+环节”边界'],['实现 v5.2.0','2026-07-10','进入人工复核阶段']]
  },
  {
    id:'deadline',name:'明确反馈日期生成时限',ability:'方案生成与质量保障',scenario:'时限计算',type:'计算',strength:'hard',source:'sourced',semantic:'reviewed',implStatus:'active',
    statement:'只有原文同时包含反馈类动作和明确日历日期时才生成办理时限，内部时限不得晚于对外要求。',intent:'判断是否生成 deadline 并计算内部办理时间。',scope:'政务 OA / 拟办 / 全区单位',objectBinding:'IncomingDocument',semanticVersion:'2.0.0',validity:'2026-01-01 起有效',
    reads:['Matter.actions','Matter.deadline_evidence','IncomingDocument.document_date'],conclusion:{schema:'DeadlineDecision',copy:'due_at / deadline_text / evidence_span'},exceptions:['仅有“收到后 X 日”而无日历日期'],evidence:['反馈动词 span','日期 span','工作日历版本'],conflict:'block_output',priority:96,stage:{no:5,name:'时限与产出'},
    prohibitions:['不得由“尽快”“及时”等模糊表述推算日期','不得在缺少反馈类动作时仅凭日期生成时限','内部时限不得晚于对外要求时间'],
    boundaries:['只有“收到后 3 日内”等相对表述','日期出现在背景叙述而非办理要求中'],
    reviewWhen:['日期早于来文日期','同一事项出现多个互相冲突的日期要求'],
    retrieval:{alwaysRecall:false,cues:['前反馈','报送','于','截止'],semantic:['判断是否生成办理时限']},exclusiveWith:[],
    implementations:[{role:'primary',id:'deadline_calc_v4',name:'时限计算器',kind:'deterministic',version:'4.0.2',status:'active',executor:'builtin.expression',binding:'expression://deadline-v4',tools:['calendar.query_workday'],latency:'9 ms'}],
    assurance:{contract:'18 / 18',regression:'100 / 100',benchmark:'100%',unknown:'0.0%',override:'0.4%',release:'允许发布'},tests:[['正例','6月20日前反馈','matched'],['反例','收到后3日内','unmatched'],['边界','日期早于来文','matched+issue']],
    sample:'请于 2026 年 6 月 20 日前反馈办理情况。',dry:{status:'matched',confidence:'1.00',conclusion:'due_at = 2026-06-19 12:00',facts:'action=反馈 · calendar_date=2026-06-20',evidence:'span-date-08 · calendar-2026-cn',trace:'LT-20260715-021'},versions:[['语义 v2.0.0','2026-06-20','明确日历日期成为硬前提'],['实现 v4.0.2','2026-07-08','修复节假日边界']]
  },
  {
    id:'no_split',name:'普发阅知不拆任务',ability:'方案生成与质量保障',scenario:'拟办生成',type:'约束',strength:'hard',source:'expert',semantic:'reviewed',implStatus:'active',
    statement:'普发阅知且无具体办理动作的通知类来文，不拆解任务，只生成阅知意见。',intent:'判断是否需要创建办理任务。',scope:'政务 OA / 拟办 / 全区单位',objectBinding:'IncomingDocument',semanticVersion:'1.0.0',validity:'长期有效',
    reads:['ScenarioDecision','Matter.actions'],conclusion:{schema:'LogicDecision',copy:'should_create_task=false · opinion_type=阅知'},exceptions:['存在报送、落实、反馈等明确动作'],evidence:['场景判定','动作抽取证据'],conflict:'block_output',priority:92,stage:{no:1,name:'预处理'},
    prohibitions:['不得因来文篇幅长或涉及多部门就推定需要办理','不得从背景段落里的动作词推定当前办理要求'],
    boundaries:['原文出现报送、落实、反馈等明确动作','阅知句之后另有明确当前命令'],
    reviewWhen:['同一分句同时混有阅知和明确办理动作且无法拆分'],
    retrieval:{alwaysRecall:true,cues:['请阅知','供参阅','印发给你们'],semantic:['判断是否需要创建办理任务']},exclusiveWith:[],
    implementations:[{role:'primary',id:'no_split_table_v2',name:'阅知约束表',kind:'deterministic',version:'2.1.0',status:'active',executor:'builtin.decision_table',binding:'decision_table://no-split-v2',tools:[],latency:'5 ms'}],
    assurance:{contract:'12 / 12',regression:'80 / 80',benchmark:'99.8%',unknown:'0.0%',override:'0.2%',release:'允许发布'},tests:[['正例','请阅知','matched'],['反例','请落实并反馈','unmatched']],sample:'现将会议纪要印发给你们，请阅知。',dry:{status:'matched',confidence:'1.00',conclusion:'should_create_task = false',facts:'scene=阅知 · action_count=0',evidence:'span-read-03',trace:'LT-20260715-028'},versions:[['语义 v1.0.0','2026-06-18','专家确认'],['实现 v2.1.0','2026-07-05','决策表固化']]
  },
  {
    id:'must_quote',name:'关键结论必须引用原文证据',ability:'方案生成与质量保障',scenario:'结果校验',type:'证据约束',strength:'hard',source:'declared',semantic:'reviewed',implStatus:'active',
    statement:'职责匹配、时限判断和任务拆解结论必须引用原文 span；没有证据时不得自动通过。',intent:'检查关键结论是否具备可追溯证据。',scope:'平台保护规则 / 所有拟办场景',objectBinding:'ValidatedResult',semanticVersion:'1.0.0',validity:'长期有效',
    reads:['DecisionBundle.conclusions','Evidence.source_spans'],conclusion:{schema:'ValidationIssue',copy:'missing_evidence · blocking=true · requires_human=true'},exceptions:[],evidence:['结论字段','source span 索引'],conflict:'block_output',priority:1000,stage:{no:7,name:'全局治理兜底'},
    prohibitions:['不得以模型置信度高为由免除证据要求','不得用改写后的摘要顶替原文 span','不得因证据缺失而自动降级为“建议”后放行'],
    boundaries:['纯格式类结论（如姓名显示格式）不要求原文 span'],
    reviewWhen:['结论引用的 span 已随知识版本失效'],
    retrieval:{alwaysRecall:true,cues:[],semantic:['校验关键结论的证据完整性']},exclusiveWith:[],
    implementations:[{role:'primary',id:'evidence_guard_v1',name:'证据完整性校验器',kind:'deterministic',version:'1.3.0',status:'active',executor:'builtin.validator',binding:'schema://decision-evidence-v1',tools:[],latency:'4 ms'}],
    assurance:{contract:'20 / 20',regression:'120 / 120',benchmark:'100%',unknown:'0.0%',override:'0.0%',release:'平台保护'},tests:[['正例','有原文 span','unmatched'],['反例','无证据结论','matched']],sample:'建议由卫健局办理。',dry:{status:'matched',confidence:'1.00',conclusion:'ValidationIssue.missing_evidence = true',facts:'conclusion_count=1 · span_count=0',evidence:'decision-001',trace:'LT-20260715-033'},versions:[['语义 v1.0.0','2026-06-15','平台红线声明'],['实现 v1.3.0','2026-07-09','增加 PatchProposal 检查']]
  },
  {
    id:'parking',name:'配套停车场跟随场馆主体',ability:'责任归属',scenario:'归口纠偏',type:'推理',strength:'firm',source:'learned',semantic:'candidate',implStatus:'missing',
    statement:'停车场作为场馆配套建设内容时跟随场馆主体归口；道路停车秩序或停车场审批仍按相应职责判断。',intent:'判断配套停车场事项是否应跟随场馆主体归口。',scope:'政务 OA / 责任归属 / 福田租户',objectBinding:'Matter',semanticVersion:'0.1.0',validity:'待确认',
    reads:['Matter.objects','Matter.actions','Matter.qualifiers'],conclusion:{schema:'RoutingDecision',copy:'建议主责单位及纠偏理由'},exceptions:['道路停车秩序','停车场审批'],evidence:['原文对象关系','场馆职责条目'],conflict:'require_human_review',priority:60,stage:{no:6,name:'专项场景'},
    prohibitions:['不得把“停车”字样一律归给交通管理部门','候选态事理不得直接写回归口结论'],
    boundaries:['道路停车秩序管理','独立报建的停车场审批'],
    reviewWhen:['无法确认停车场属于场馆配套建设内容','该判断尚未经专家确认'],
    retrieval:{alwaysRecall:false,cues:['配套停车场','停车场建设'],semantic:['判断配套设施是否跟随主体归口']},exclusiveWith:['responsibility'],
    implementations:[],assurance:{contract:'0 / 0',regression:'未建立',benchmark:'—',unknown:'—',override:'—',release:'不可运行'},tests:[],sample:'体育中心配套停车场建设有关事项。',dry:{status:'review',confidence:'—',conclusion:'尚未绑定实现',facts:'—',evidence:'—',trace:'—',reviewReason:'该判断尚未经专家确认，且未绑定实现'},versions:[['候选 v0.1.0','2026-07-14','由案例分析形成，待专家确认和实现']]
  }
];

for (const asset of LOGICS) {
  asset.inputs = asset.objectBinding.split('×').map((type,i)=>({name:i?'related':'input',type:'ObjectRef<'+type.trim()+'>',required:true}));
  asset.output = {name:'decision',type:asset.conclusion.schema};
}
const source = LOGICS.find(a=>a.id==='source_channel');
source.condition = {all:[{fact:'DocTypeDecision.primary',operator:'eq',value:'通知'},{fact:'OrganizationIdentityDecision.identity',operator:'eq',value:'superior'}]};
source.thenValue = '{"source_channel":"superior_document"}';
const parking = LOGICS.find(a=>a.id==='parking');
parking.pipeline = [{kind:'rag',ref:'',prompt:''},{kind:'llm',ref:'',prompt:'根据输入与证据判断配套停车场是否跟随场馆主体归口；输出 RoutingDecision。'}];
window.CognitiveLogicFixtures = LOGICS;
})();
