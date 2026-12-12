import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';

const root = path.dirname(fileURLToPath(import.meta.url));
const failures = [];

function read(file) {
  return fs.readFileSync(path.join(root, file), 'utf8');
}

function requireText(file, text, reason) {
  const source = read(file);
  if (!source.includes(text)) failures.push(`${file}: ${reason}`);
}

function rejectText(file, text, reason) {
  const source = read(file);
  if (source.includes(text)) failures.push(`${file}: ${reason}`);
}

function verifyHtml(file) {
  const source = read(file);
  const scripts = [...source.matchAll(/<script(?:\s[^>]*)?>([\s\S]*?)<\/script>/g)]
    .map(match => match[1])
    .filter(script => script.trim());
  scripts.forEach((script, index) => {
    try {
      new Function(script);
    } catch (error) {
      failures.push(`${file}: inline script ${index + 1} syntax error: ${error.message}`);
    }
  });

  const markup = source
    .replace(/<script[\s\S]*?<\/script>/g, '')
    .replace(/<style[\s\S]*?<\/style>/g, '');
  const ids = [...markup.matchAll(/\sid="([^"]+)"/g)].map(match => match[1]);
  const duplicates = [...new Set(ids.filter((id, index) => ids.indexOf(id) !== index))];
  if (duplicates.length) failures.push(`${file}: duplicate ids: ${duplicates.join(', ')}`);

  const localRefs = [...markup.matchAll(/\s(?:href|src)="([^"]+)"/g)].map(match => match[1]);
  localRefs.forEach(ref => {
    if (!ref || ref.startsWith('#') || /^(?:https?:|mailto:|tel:|data:|javascript:)/i.test(ref)) return;
    const clean = ref.split(/[?#]/)[0];
    if (!clean) return;
    let decoded = clean;
    try { decoded = decodeURIComponent(clean); } catch {}
    const target = path.resolve(root, decoded);
    if (!fs.existsSync(target)) failures.push(`${file}: 本地链接不存在: ${ref}`);
  });
}

const criticalPages = [
  'knowledge-into-graph.html',
  'knowledge-graph-design-doc.html',
  'knowledge-graph-detail-struct.html',
  'knowledge-graph-detail-doc.html',
  'knowledge-pipeline.html',
  'knowledge-governance.html',
  'conflict-center.html',
  'knowledge-center.html',
  'ai-exhibition-hall.html',
  'ai-workbench.html',
  'inference-center.html',
  'reasoning-trace.html',
  'capability-orchestration.html',
  'capability-orchestration-builder.html',
  'business-logic.html',
  'business-logic-builder.html',
  'capability-evaluation.html',
  'data-context.html',
  'business-resource-futian-thinktank.html',
  'business-resource-futian-oa.html',
  'business-resource-knowledge-source.html',
  'business-resource-object-viewer.html',
  'metadata-base.html',
  'metadata-catalog.html',
  'assembly-canvas.html',
  'glossary.html',
  'business-map-category.html',
  'business-map-data-standard.html',
  'business-map-relation.html',
  'business-map-logic.html',
  'business-map-action.html',
  'business-map-capability.html',
  'create-entity.html',
  'create-relation.html',
  'create-logic.html',
  'create-logic-simple.html',
  'confirm-logic.html',
  'knowledge-modeling.html',
  'ontology-ai-design.html',
  'ontology-definition-library.html',
  'business-map-entity.html',
  'entity-workbench.html',
  'entity-workbench-old.html',
  'object-view.html',
  'domain-modeling.html',
  'instance-graph.html',
  'knowledge-lineage.html'
  ,'twin-simulation.html'
  ,'cognitive.html'
  ,'rehearsal-scenarios.html'
  ,'scenario-graph.html'
  ,'application-traces.html'
  ,'task-workspace.html'
  ,'attribution-results.html'
  ,'rehearsal-calibration.html'
  ,'business-scenarios.html'
  ,'knowledge-validation-space.html'
  ,'model-pack-loading.html'
  ,'scenario-publish.html'
  ,'knowledge-pack.html'
  ,'experience-center.html'
  ,'data-catalog.html'
  ,'file-directory-collector.html'
  ,'permission-governance.html'
  ,'ai-foundation.html'
  ,'ability-library.html'
  ,'ontology-three-centers-onepager.html'
  ,'rule-center.html'
  ,'index.html'
  ,'harvest-schedule.html'
  ,'conversation-shell.html'
];

criticalPages.forEach(verifyHtml);

const allHtmlPages=fs.readdirSync(root).filter(file=>file.endsWith('.html')).sort();
const criticalSet=new Set(criticalPages);
const uncoveredPages=allHtmlPages.filter(file=>!criticalSet.has(file));
const missingPages=criticalPages.filter(file=>!allHtmlPages.includes(file));
if(uncoveredPages.length) failures.push(`未纳入真实性回归的 HTML: ${uncoveredPages.join(', ')}`);
if(missingPages.length) failures.push(`真实性回归引用了不存在的 HTML: ${missingPages.join(', ')}`);
if(criticalSet.size!==criticalPages.length) failures.push('criticalPages 存在重复页面');
for (const file of [...allHtmlPages,'ux-authenticity-guard.js','cognitive-nav.js']) {
  const source=read(file);
  if(source.includes('?fixture=')) failures.push(`${file}: 产品界面不得提供 fixture 跳转操作`);
  if(/打开[^<\n]{0,24}UX 样例/.test(source)) failures.push(`${file}: 产品界面不得提供“打开 UX 样例”操作`);
}
for (const file of allHtmlPages) {
  rejectText(file, 'alert(', '产品操作不得退化成浏览器提示框，必须产生可见状态或真实去向');
  for (const obsolete of ['AI 建模','知识入图','本体中心','RAGFlow','rag-kms']) {
    rejectText(file, obsolete, `产品页面不得继续出现旧术语“${obsolete}”`);
  }
}
for (const file of allHtmlPages.filter(file=>/class="[^"]*context-gate/.test(read(file)))) {
  if(!read(file).includes('cognitive-nav.js')) failures.push(`${file}: 历史上下文页无法转换为功能页内空状态`);
}

try {
  new Function(read('ux-authenticity-guard.js'));
} catch (error) {
  failures.push(`ux-authenticity-guard.js: syntax error: ${error.message}`);
}
requireText('ux-authenticity-guard.css', '.ux-context-pending > :not(.ux-context-gate)', '共享门禁必须在上下文解析前隐藏业务页面');
requireText('ux-authenticity-guard.js', "body.classList.add('ux-interactive-prototype')", '共享页面必须直接进入可操作原型');
rejectText('ux-authenticity-guard.js', "gate.className='ux-context-gate'", '共享真实性脚本不得再生成全屏技术门禁');
requireText('cognitive-nav.js', 'function normalizeLegacyContextGate(page)', '历史全屏上下文页必须统一转换为可操作原型');
requireText('cognitive-nav.js', "gate.remove()", '历史 Repository 技术门禁必须从运行时 DOM 移除');
if (fs.existsSync(path.join(root, 'knowledge-pipeline_副本.html'))) failures.push('knowledge-pipeline_副本.html: 历史候选审查副本必须删除');

function runSharedGuard(search){
  class FakeClassList{
    constructor(values=[]){this.values=new Set(values)}
    contains(value){return this.values.has(value)}
    add(value){this.values.add(value)}
    remove(value){this.values.delete(value)}
  }
  class FakeElement{
    constructor(tag){this.tagName=tag;this.children=[];this.dataset={};this.classList=new FakeClassList();this.className='';this.textContent='';this.firstChild=null;this.attributes={}}
    append(...nodes){this.children.push(...nodes);this.firstChild=this.children[0]||null}
    prepend(...nodes){this.children.unshift(...nodes);this.firstChild=this.children[0]||null}
    insertBefore(node,before){const index=this.children.indexOf(before);if(index<0)this.children.push(node);else this.children.splice(index,0,node);this.firstChild=this.children[0]||null}
    setAttribute(name,value){this.attributes[name]=value}
  }
  const body=new FakeElement('body');
  body.classList.add('ux-context-pending');
  Object.assign(body.dataset,{uxLabel:'Test Projection',uxRequired:'snapshot_id,revision',uxFixture:'test-demo',uxDirectCopy:'直接打开不得预装。',uxFixtureCopy:'合成样例。',uxReturnHref:'index.html',uxReturnLabel:'返回'});
  const host=new FakeElement('main');body.append(host);
  const document={body,title:'Test Page',createElement:tag=>new FakeElement(tag),querySelector:selector=>selector==='.main, main, .shell, .main-wrap, .page, .app'?host:null};
  const context={document,location:new URL(`file:///test.html${search}`),URL,URLSearchParams};
  vm.runInNewContext(read('ux-authenticity-guard.js'),context);
  return{body,host,gate:body.children.find(node=>node.className==='ux-context-gate'),title:document.title};
}
const guardMissing=runSharedGuard('');
if(guardMissing.gate||guardMissing.body.classList.contains('ux-context-pending')||!guardMissing.body.classList.contains('ux-interactive-prototype')||guardMissing.host.children.length!==0) failures.push('共享原型：缺少上下文时未直接进入功能页面');
const guardUnknown=runSharedGuard('?fixture=unknown');
if(guardUnknown.gate||guardUnknown.body.classList.contains('ux-context-pending')||!guardUnknown.body.classList.contains('ux-interactive-prototype')) failures.push('共享原型：未知 fixture 不得显示技术门禁');
const guardResolved=runSharedGuard('?snapshot_id=s1&revision=r1');
if(guardResolved.gate||guardResolved.body.classList.contains('ux-context-pending')||!guardResolved.body.classList.contains('ux-interactive-prototype')) failures.push('共享原型：未解析记录时不得显示 Repository 技术门禁');
const guardFixture=runSharedGuard('?fixture=test-demo');
if(guardFixture.body.classList.contains('ux-context-pending')||guardFixture.host.children[0]?.className!=='ux-fixture-banner'||!guardFixture.title.startsWith('[UX 样例]')) failures.push('共享门禁：显式 fixture 未正确解锁并标识样例');

requireText('knowledge-into-graph.html', '<b>可编辑样例</b>', 'Pipeline 首页可以提供样例，但必须明确标为可编辑样例');
requireText('knowledge-into-graph.html', '可以打开、拖拽算子、编辑配置、试跑和继续保存为新草稿', 'Pipeline 样例必须说明真实可操作范围');
requireText('knowledge-into-graph.html', 'function finishNewPipeline()', 'Pipeline 首页必须保留真实的新建入口');
requireText('knowledge-into-graph.html', 'id="documentProfile"', '新建文档 Pipeline 时必须选择文档处理 Profile');
requireText('knowledge-into-graph.html', "params.profile=document.getElementById('documentProfile').value", '文档处理 Profile 必须随创建参数进入设计器');
requireText('knowledge-into-graph.html', 'id="documentOutcome"', '新建文档 Pipeline 时必须选择检索知识、结构化知识或双产物');
requireText('knowledge-into-graph.html', "params.goal=document.getElementById('documentOutcome').value", '知识产物目标必须随创建参数进入设计器');
rejectText('knowledge-into-graph.html', 'data-view="review"', '候选审核不得继续伪装为 Pipeline 首页横向 Tab');
rejectText('knowledge-into-graph.html', 'data-view="views"', '知识视图不得继续伪装为 Pipeline 首页横向 Tab');
rejectText('knowledge-into-graph.html', 'id="review"', 'Pipeline 首页不得保留不可到达的候选审核页面');
rejectText('knowledge-into-graph.html', 'id="views"', 'Pipeline 首页不得保留不可到达的知识视图页面');
rejectText('knowledge-into-graph.html', '<div class="summary">', 'Pipeline 首页不得用大统计卡替代任务操作');
requireText('knowledge-into-graph.html', '解析、Chunk 与检索质量在 Run 中处理', '运行页必须承载解析与检索质量');
requireText('knowledge-into-graph.html', 'function openRuns(key)', '运行记录必须从具体 Pipeline 进入');
requireText('knowledge-into-graph.html', 'function retryRun(key,runId)', '失败 Run 必须能够从失败阶段重新排队');
requireText('knowledge-into-graph.html', 'function createBackfill(key)', '历史回填必须创建独立 Run');
requireText('knowledge-into-graph.html', '独立回填 ReleaseDraft', '历史回填不得直接覆盖正式知识');
rejectText('knowledge-into-graph.html', 'id="runs"', '运行与回填不得继续作为独立页面视图');
rejectText('knowledge-into-graph.html', '缺少工程工作区上下文', 'Pipeline 首页不得用技术上下文页阻断操作');

requireText('knowledge-graph-design-doc.html', "if(q.get('new')==='1')initializeNewDraft", '显式新建文档管线必须初始化空白草稿');
requireText('knowledge-graph-design-doc.html', 'const editablePlans=Object.fromEntries(Object.keys(strategyPlans).map(key=>[key,new Set()]))', '新建文档管线不得预装模板节点');
requireText('knowledge-graph-design-doc.html', 'function seedProfilePlan(strategy)', '创建文档 Pipeline 时必须由所选 Profile 生成初始 DAG');
requireText('knowledge-graph-design-doc.html', "initializeNewDraft((q.get('name')||'').trim(),q.get('profile'),q.get('goal'))", '设计器必须读取创建时选择的 Profile 与知识产物');
requireText('knowledge-graph-design-doc.html', 'template_ref:planTemplateRefs[activeStrategy]', 'PipelineDefinition 必须记录创建时选定的 Profile 引用');
requireText('knowledge-graph-design-doc.html', "rag:{ref:'sink.knowledge-rag@1'", '文档 Pipeline 必须使用已实现的检索知识发布算子');
requireText('knowledge-graph-design-doc.html', "goal:pipelineGoal", 'PipelineDefinition 必须声明检索、结构化或双产物目标');
requireText('knowledge-graph-design-doc.html', "pipelineGoal!=='retrieval'?{target_kos_ref", '只有结构化知识分支才允许声明目标 KOS');
requireText('knowledge-graph-design-doc.html', "retrieval_projection_is_rebuildable", '检索知识必须声明为可重建投影');
requireText('knowledge-graph-design-doc.html', "add('chunk','rag')", '检索知识必须由 Chunk 发布到检索知识 Sink');
requireText('knowledge-graph-design-doc.html', "candidate:{ref:'sink.knowledge_candidate@1'", '结构化知识分支必须以 CandidateSink 输出候选批次');
requireText('knowledge-graph-design-doc.html', "add('gate','candidate','quality route')", 'CandidateSink 必须位于质量路由之后');
requireText('knowledge-graph-design-doc.html', "write_mode:'candidate_only'", '文档 Pipeline 只允许候选写入模式');
requireText('knowledge-graph-design-doc.html', 'formal_object_write_forbidden', 'PipelineDefinition 必须声明禁止正式 Object 写入');
requireText('knowledge-graph-design-doc.html', 'publish_requires_knowledge_project_confirmation', '结构化候选必须回到知识项目确权发布');
rejectText('knowledge-graph-design-doc.html', "ref:'sink.graph_upsert", '知识 Pipeline 不得包含正式 Graph Upsert 算子');
rejectText('knowledge-graph-design-doc.html', "write_mode:'controlled_graph_changeset'", '知识 Pipeline 不得以 Graph ChangeSet 方式提交正式事实');
rejectText('knowledge-graph-design-doc.html', 'function applyCurrentTemplate()', '设计页不得再次提供套用 Profile 操作');
rejectText('knowledge-graph-design-doc.html', 'function toggleConnectionMode()', '文档管线不得要求先进入连接模式');
requireText('knowledge-graph-design-doc.html', 'const isDragConnect=isPortZone(event,card)', '文档管线必须支持从端口直接拖线');
requireText('knowledge-graph-design-doc.html', 'function bindOperatorDrag()', '文档管线算子必须可调整布局');
requireText('knowledge-graph-design-doc.html', 'application/x-cognitive-operator', '文档管线必须支持从算子库拖入画布');
requireText('knowledge-graph-design-doc.html', 'function removePlanOperator(id)', '文档管线必须允许删除算子并清理关联连线');
requireText('knowledge-graph-design-doc.html', '>编辑</button>', '文档管线必须提供显式算子编辑入口');
requireText('knowledge-graph-design-doc.html', 'edges=buildEdges().map', 'PipelineDefinition 必须保存当前草稿边');
requireText('knowledge-graph-design-doc.html', 'function validateDefinition(definition)', '发布前必须校验当前 PipelineDefinition');
requireText('knowledge-graph-design-doc.html', 'Operator Registry · 当前平台版本（只读）', '算子目录必须明确为平台版本提供的只读 Registry');
rejectText('knowledge-graph-design-doc.html', 'function registerOperatorDraft()', 'Pipeline 设计器不得开放工作区算子注册');
rejectText('knowledge-graph-design-doc.html', 'workspace-draft:unsigned', 'Pipeline 设计器不得保存未签名工作区算子');
requireText('knowledge-graph-design-doc.html', '初始 DAG 来自创建时选定的 Profile', '文档 Profile 必须前置到创建动作');
requireText('knowledge-graph-design-doc.html', 'lifecycle.dirty=true', '修改算子、配置或布局后必须产生新草稿状态');
requireText('knowledge-graph-design-doc.html', 'lifecycle.dirty=false', '发布新版本后必须清除草稿状态');
requireText('knowledge-graph-design-doc.html', '基于已发布版本', '已发布 Pipeline 被编辑后必须明确显示派生草稿');

requireText('knowledge-graph-detail-struct.html', 'const initialNodes=(presetNodes[presetKey]||[])', '无 preset 时结构化画布必须为零节点');
requireText('knowledge-graph-detail-struct.html', 'UX 样例 · 非 Repository 数据', '结构化 preset 必须标为 UX 样例');
requireText('knowledge-graph-detail-struct.html', '当前 revision 尚未完成样本试跑', '结构化发布必须绑定当前 revision 的样本结果');
requireText('knowledge-graph-detail-struct.html', 'function bindNode(el)', '结构化管线节点必须可在画布内拖动');
requireText('knowledge-graph-detail-struct.html', 'function removeActiveNode()', '结构化管线必须允许删除节点并清理连线');
requireText('knowledge-graph-detail-struct.html', 'function restoreNodeConfig()', '结构化管线必须允许恢复节点配置');

requireText('knowledge-graph-detail-doc.html', '<body class="run-context-pending">', '文档运行详情必须先解析 run context');
requireText('knowledge-graph-detail-doc.html', "fixture === 'supplier-compliance-q1'", '运行样例必须通过显式 fixture 打开');
requireText('knowledge-graph-detail-doc.html', '页面不会展示预装载业务数据', '缺少运行产物时不得回退到示例报告');
requireText('knowledge-graph-detail-doc.html', 'function requestReprocess(button)', '重新处理必须创建新的 Run 状态并要求二次确认');
requireText('knowledge-graph-detail-doc.html', 'id="reprocessState"', '重新处理状态必须在页面可见');

requireText('knowledge-pipeline.html', '<body class="review-context-pending">', '候选审查必须先解析 queue snapshot');
requireText('knowledge-governance.html', '候选确认已并入知识项目', '旧审核地址必须说明候选确认已归入知识项目');
requireText('knowledge-governance.html', "location.replace(target.href)", '旧审核地址必须兼容跳转到知识项目');
rejectText('knowledge-governance.html', '<h1>审核与发布</h1>', '审核与发布不得继续作为独立大厅');
requireText('cognitive-nav.js', "body.classList.add('ux-interactive-prototype')", '共享真实性页面必须直接进入可操作原型');
requireText('cognitive-nav.js', "children:[['知识项目','ai-workbench.html'],['知识流水线','knowledge-into-graph.html?view=pipelines'],['运行追溯','application-traces.html'],['知识实验','rehearsal-scenarios.html']]", '知识工程二级导航必须统一承载项目、流水线、运行追溯与知识实验');
rejectText('cognitive-nav.js', "name:'知识发现'", '知识发现必须降为知识项目内的对话能力');
rejectText('cognitive-nav.js', "name:'业务设计'", '暂不建设独立执行与编排底座时不得新增业务设计一级目录');
rejectText('cognitive-nav.js', "name:'业务编排'", '暂不建设 Agent Runtime 时不得开放业务编排一级目录');
rejectText('cognitive-nav.js', "['业务编排','capability-orchestration.html']", '暂不支持带人参与编排时不得开放业务编排入口');
rejectText('cognitive-nav.js', "['逻辑与编排评测','capability-evaluation.html']", '流程编排暂缓后不得保留独立编排评测入口');
rejectText('cognitive-nav.js', "name:'AI 编排'", '没有 Agent Runtime 底座时不得提供 AI 编排工作台');
rejectText('cognitive-nav.js', "['运行与回填'", '运行与回填不得继续作为独立二级导航');
rejectText('cognitive-nav.js', "['审核与发布'", '审核与发布不得继续作为独立二级导航');
rejectText('cognitive-nav.js', "['质量与冲突'", '质量与冲突不得继续作为独立二级导航');
requireText('cognitive-nav.js', "'knowledge-graph-design-doc.html'", '文档 Pipeline 设计器必须保持知识工程一级导航展开');
requireText('conflict-center.html', '<body class="conflict-context-pending">', '冲突裁决必须先解析 adjudication queue');
requireText('conflict-center.html', "!q.get('queue_id')&&!q.get('candidate_id')", '冲突裁决只能从具体候选上下文进入');
requireText('conflict-center.html', 'function syncConflictBaseline(btn)', '冲突裁决必须能够锁定并刷新比对基线');
requireText('conflict-center.html', 'function decideClaim(action)', '接受、补证和拒绝必须产生真实候选状态');
requireText('conflict-center.html', 'function registerKnowledgeGap(btn)', '孤立候选必须能够进入知识发现缺口任务');
requireText('conflict-center.html', 'function retryOutbox(btn)', '失败的发布投影必须能够产生新的重试状态');
requireText('conflict-center.html', "cognitive-okf-template-drafts-v1", '新建模板必须保存隔离的工作区草稿');

requireText('knowledge-center.html', 'const centerSample=centerFixture||(!centerQuery.get(\'fixture\')&&!unresolvedWorkspaceId)', '知识中心普通入口必须提供明确标识的可编辑样例，工作区快照入口仍不得回退到样例');
requireText('knowledge-center.html', 'const docs=(centerSample?demoDocs.map(item=>({...item})):[]).concat(readLocalWikis())', '知识中心可编辑样例与用户 Wiki 草稿必须共享真实检索交互');
requireText('knowledge-center.html', "const localWikiKey='cognitive-knowledge-center-local-wiki-v1'", '知识中心新建 Wiki 必须写入隔离的本地草稿存储');
requireText('knowledge-center.html', "if(!centerSample||!required.every", '无足够引用来源时不得生成预装答案');
rejectText('knowledge-center.html', 'value="经济运行分析的指标口径如何跨年比较？"', '搜索框不得默认注入业务问题');

requireText('ai-exhibition-hall.html', '<body class="insight-context-pending">', 'AI 洞察必须先解析 Workspace 与 Evidence Snapshot');
requireText('ai-exhibition-hall.html', "insightFixture==='ai-insight-overdue-demo'", '预置洞察与报告只能通过显式 fixture 打开');
requireText('ai-exhibition-hall.html', '直接打开页面时不会预装历史会话、数据结果、引用、洞察结论或报告', 'AI 洞察不得直接预装回答和分析结果');
requireText('ai-exhibition-hall.html', '没有证据快照时不得生成数字、结论或报告', 'AI 洞察必须声明证据门禁');

requireText('ai-workbench.html', '<title>知识项目 — Cognitive</title>', '知识发现页面必须重构为知识项目工作区');
requireText('ai-workbench.html', 'aria-label="知识工程对话"', '知识项目必须以对话作为主操作面');
requireText('ai-workbench.html', '<b>本次发布</b>', '知识项目必须展示当前 Release 变化');
requireText('ai-workbench.html', '<b>KOS 范围</b>', '知识项目必须展示绑定的 KOS Slice');
requireText('ai-workbench.html', '<b>待确认问题</b>', '知识项目必须把结构化候选确认放回当前 Release');
requireText('ai-workbench.html', '<b>知识检索服务</b>', '在线检索必须内嵌为知识项目卡片');
requireText('ai-workbench.html', '正式问答只读取已发布 Release', '知识检索服务必须隔离正式 Release 与草稿测试');
requireText('ai-workbench.html', '测试模式 · 包含未发布知识', '项目测试草稿知识时必须显式标记测试模式');
requireText('ai-workbench.html', 'function acceptCandidate(id)', '对话候选必须能够进入当前 Release');
requireText('ai-workbench.html', 'function addSelectedSource(id)', '知识项目必须能够选择业务资源并生成新证据快照');
requireText('ai-workbench.html', 'function saveKosScope()', '知识项目必须能够调整项目级 KOS Slice');
requireText('ai-workbench.html', 'function runRetrievalTest()', '内嵌检索服务必须能够运行可见的证据测试');
requireText('ai-workbench.html', 'function publishRelease()', '知识项目必须能够经过门禁发布不可变 Release');
requireText('ai-workbench.html', "const STORAGE_KEY='cognitive-knowledge-project-prototype-v1'", '知识项目的本地原型状态必须隔离保存');
requireText('ai-workbench.html', "const PROJECTS_KEY='cognitive-knowledge-project-registry-v1'", '知识项目必须保存可重新打开的项目目录');
requireText('ai-workbench.html', 'function switchProject(id)', '知识项目目录必须能够打开已有项目');
requireText('ai-workbench.html', 'function openPipelinePicker()', '知识项目必须能够选择已发布 PipelineVersion');
requireText('ai-workbench.html', 'function bindPipeline(ref)', '知识项目必须把 PipelineVersion 写入项目状态');
requireText('ai-workbench.html', 'id="kosReleaseInput"', '新建知识项目必须能够选择 Base KOS Release');
requireText('ai-workbench.html', 'state.kos.ref=release', 'Base KOS Release 选择必须写入项目状态');
requireText('ai-workbench.html', 'state.retrieval.tests+=1', '正式检索测试必须计入发布门禁');
requireText('ai-workbench.html', 'function rerunRetrievalFailures()', '失败检索用例必须有重新运行入口');
requireText('ai-workbench.html', 'function releaseBlockers()', '知识项目发布必须依据真实项目状态计算阻断项');
requireText('ai-workbench.html', '检索评测尚未全部通过', '检索评测失败必须阻断 Release 发布');
rejectText('ai-workbench.html', '该静态目录项未加载项目数据', '项目列表不得继续展示不可打开的假项目');
rejectText('ai-workbench.html', 'sendEngineering', '知识候选不得再跨页面送入独立知识工程待办');
rejectText('ai-workbench.html', 'knowledge-governance.html', '知识项目不得继续跳转到独立审核大厅');

requireText('inference-center.html', '<body class="reasoning-context-pending">', '推理中心必须先解析 Registry 与 Runtime Snapshot');
requireText('inference-center.html', "const reasoningFixture=reasoningContextQuery.get('fixture')==='reasoning-center-demo'", '推理能力与指标样例只能通过显式 fixture 打开');
requireText('inference-center.html', '直接打开页面时不会预装能力数量、运行指标或 invocation 结果', '推理中心不得直接预装运行态');
requireText('inference-center.html', 'const CAPABILITIES = reasoningFixture ? [', '默认状态不得构造合成能力运行数据');

requireText('reasoning-trace.html', '<body class="trace-context-pending">', '推理轨迹必须先解析 Trace 与 Revision');
requireText('reasoning-trace.html', "const traceFixture=traceContextQuery.get('fixture')==='document-routing-trace-demo'", '推理轨迹样例只能通过显式 fixture 打开');
requireText('reasoning-trace.html', '直接打开页面时不会预装事实、规则命中、冲突裁决或业务结论', '推理轨迹不得直接预装推理结果');
requireText('reasoning-trace.html', 'const facts=traceFixture?[', '默认状态不得构造合成推理事实');

requireText('capability-orchestration.html', "fixture=new URLSearchParams(location.search).get('fixture')==='business-service-demo'", '业务服务样例只能通过显式 fixture 装载');
requireText('capability-orchestration.html', "ORCH_KEY='cognitive-orchestration-local-drafts-v1'", '业务编排必须读取统一的本地流程草稿');
requireText('capability-orchestration.html', '业务编排当前不在产品导航', '暂缓编排原型不得冒充当前产品能力');
requireText('capability-orchestration.html', '暂不提供带人工任务、人工确认或审批节点的编排', '暂缓原型必须明确当前不做带人参与编排');
requireText('capability-orchestration.html', 'id="createDomain"', '新建业务编排必须先关联领域');
requireText('capability-orchestration.html', 'id="domainFilter"', '业务编排必须支持按领域发现，不依赖目录');
requireText('capability-orchestration.html', 'id="prdScenario"', 'PRD 生成入口必须能够描述业务场景');
requireText('capability-orchestration.html', 'function generateFromPrd()', '业务编排必须能够从可选 PRD 生成流程草案');
requireText('capability-orchestration.html', 'function createManual()', '业务编排必须保留关联领域后的空白画布入口');
requireText('capability-orchestration.html', 'function copySelected()', '业务构建必须支持复制已有业务服务继续修改');
requireText('capability-orchestration.html', '业务判断仍在“业务逻辑”中定义', '业务编排不得冒充业务逻辑定义界面');
for (const panel of ['编排概览','编排设计','调试','评测摘要','版本与发布']) requireText('capability-orchestration.html', panel, `业务编排必须提供“${panel}”任务视图`);
rejectText('capability-orchestration.html', 'createRepoPath', '业务编排不得要求维护 Repository 或目录路径');
for (const step of ['人工处理','等待业务事件','调用已有业务服务','执行受控业务动作']) requireText('capability-orchestration.html', step, `业务编排必须能够承载“${step}”`);
for (const lock of ['ServiceContractRevision','ServiceGraphVersion','LogicImplementationVersions','ResourceDependencyLock','DatasetSnapshot','EvalSetRevision','EvalReport']) requireText('capability-orchestration.html', lock, `发布提案必须锁定 ${lock}`);
requireText('capability-orchestration.html', 'KOSObjectTypes', '业务服务发布必须锁定使用的 KOS Object 类型');
requireText('capability-orchestration.html', 'rollbackRef', '业务服务发布必须生成回退锚点');
rejectText('capability-orchestration.html', 'alert(', '业务编排操作不得退化成浏览器提示框');

requireText('capability-orchestration-builder.html', '这里装配ServiceNode，不创建Pipeline Operator，也不直接展开LogicBlock', '业务编排必须明确使用 ServiceNode / BusinessStep');
requireText('capability-orchestration-builder.html', "mode=query.get('from')||'manual'", '编排设计器必须允许直接进入空白人工画布');
requireText('capability-orchestration-builder.html', "else if(mode==='copy')", '编排设计器必须支持复制已有业务服务');
requireText('capability-orchestration-builder.html', "if(mode==='prd')", '编排设计器必须支持 PRD 生成的可编辑草案');
requireText('capability-orchestration-builder.html', "location.href='capability-orchestration.html?view=list&created='+encodeURIComponent(id)", '保存编排后必须返回能够看到新草稿的目录');
requireText('capability-orchestration-builder.html', 'function startStepDrag(event,index)', '业务步骤必须支持拖动排序');
requireText('capability-orchestration-builder.html', 'function removeStep(id)', '业务步骤必须支持删除');
requireText('capability-orchestration-builder.html', 'function toggleConnection(index)', '业务步骤必须支持连接与断开');
requireText('capability-orchestration-builder.html', 'function startLibraryDrag(event,kind)', '业务步骤必须能够从固定步骤库拖入画布');
requireText('capability-orchestration-builder.html', "beginConnection(event,'${step.id}','true')", '条件路由必须提供“是”分支端口');
requireText('capability-orchestration-builder.html', "beginConnection(event,'${step.id}','false')", '条件路由必须提供“否”分支端口');
requireText('capability-orchestration-builder.html', 'function beginConnection(event,id,port=', '业务编排必须从输出端口开始连接');
requireText('capability-orchestration-builder.html', 'function finishConnection(event,to)', '业务编排必须把连线落到目标输入端口');
requireText('capability-orchestration-builder.html', 'function removeEdge(id)', '业务控制流连线必须能够单独删除');
requireText('capability-orchestration-builder.html', 'function validateServiceGraph()', '业务编排必须提供输入输出与连接校验');
requireText('capability-orchestration-builder.html', 'function debugNextStep()', '业务编排必须支持单步调试');
requireText('capability-orchestration-builder.html', 'function showVersionDiff()', '业务编排必须支持版本 Diff');
requireText('capability-orchestration-builder.html', 'function suggestSteps()', '业务编排必须允许 AI 建议与人工调整');
requireText('capability-orchestration-builder.html', "openDock('inspector')", '节点属性必须在选择后按需打开');
requireText('capability-orchestration-builder.html', "openDock('debugger')", '业务编排必须提供按需调试抽屉');
requireText('capability-orchestration-builder.html', 'sandbox proposal only', 'Action 调试必须限制为沙箱提案');
requireText('capability-orchestration-builder.html', 'api://…、mcp://…、skill://…、tool://…', '服务契约必须推导 API、MCP、Skill 与工具依赖');
requireText('capability-orchestration-builder.html', 'permissionScopes', '服务契约必须推导权限范围');
requireText('capability-orchestration-builder.html', 'id="projectDomain"', '业务编排设计器必须持续显示所属领域');
requireText('capability-orchestration-builder.html', 'domain_name:DOMAINS[domain]', '保存业务编排时必须保留领域关系');
requireText('capability-orchestration-builder.html', 'sideEffect', '服务契约必须推导业务副作用');
requireText('capability-orchestration-builder.html', 'function compilePrd(item)', 'PRD 必须生成可继续编辑的 ServiceGraph 草案');
requireText('capability-orchestration-builder.html', 'function openLogicBuilder(id)', 'Logic 业务步骤必须按需进入局部 Logic 实现');
rejectText('capability-orchestration-builder.html', '业务构建</b> / 业务项目', '流程设计器不得继续把“业务项目”放在业务逻辑之前');
requireText('capability-orchestration-builder.html', 'aria-label="业务编排输入输出与运行边界"', '编排设计器必须用用户可理解的输入输出与运行边界替代前置服务契约页面');
requireText('capability-orchestration-builder.html', 'Logic Block 在“业务逻辑”中定义', '流程设计器必须明确 Logic 的定义入口');

requireText('business-logic.html', 'Global Logic Library', '历史 Logic 原型必须以稳定逻辑地址管理全局可复用定义');
requireText('business-logic.html', 'function allLogic()', 'Logic 目录必须合并 Definition 与已有 Implementation 版本');
rejectText('business-logic.html', '存放目录 *', 'Logic 身份由稳定 logic ref 决定，不得把 Repository 路径变成业务前置条件');
requireText('business-logic.html', 'function createLogic()', '新建 Logic 必须生成稳定引用并进入设计器');
requireText('business-logic.html', '创建并进入设计', '创建流程必须与直接打开编辑器区分');
requireText('business-logic.html', 'function purgeUnnamedDraft()', '业务逻辑目录必须清理历史 unnamed 错误草稿');

requireText('business-logic-builder.html', '<b>Inputs</b>', '业务逻辑必须以 Function Inputs 开始');
requireText('business-logic-builder.html', '<b>Output</b>', '业务逻辑必须以 Function Output 结束');
requireText('business-logic-builder.html', 'id="logicName"', '业务逻辑必须先声明业务名称');
requireText('business-logic-builder.html', "logicRef==='logic://draft/unnamed'", '未建立 Logic Definition 时不得保存 unnamed 实现');
requireText('business-logic-builder.html', 'Add a block', 'Function 必须能够在当前 Block 下方继续追加固定 Block');
for (const block of ['Use LLM','Semantic search','Control flow','Ontology']) requireText('business-logic-builder.html', block, `AIP Add Block 工具栏必须提供“${block}”`);
requireText('business-logic-builder.html', "function addBar(containerId='root')", 'Add Block 工具栏必须能在根级和条件/循环分支内真实创建内容');
requireText('business-logic-builder.html', "${renderBlock(b,index)}`).join('')+addBar(containerId)", '每条 Block 链只能在末尾显示一个 Add Block 工具栏');
requireText('business-logic-builder.html', 'function collapseAllBlocks()', '编辑器必须支持全部折叠');
requireText('business-logic-builder.html', 'function expandAllBlocks()', '编辑器必须支持全部展开');
requireText('business-logic-builder.html', 'flattenBlocks().forEach(b=>b.collapsed=collapsed)', '全局折叠必须递归作用于嵌套 Block');
requireText('business-logic-builder.html', '＋ Define a path', 'Conditional Case 必须支持定义局部执行路径');
requireText('business-logic-builder.html', 'function renderPathFocus(b,branch)', 'Path 必须使用全宽聚焦编辑而不是缩小版双泳道');
requireText('business-logic-builder.html', '直接返回变量', 'Conditional Case 必须允许不建 Path 而直接返回上游变量');
requireText('business-logic-builder.html', 'Path Return', '局部 Path 必须显式选择收敛返回值');
rejectText('business-logic-builder.html', 'class="branches"', 'Conditional 不得继续内嵌并排缩小版 Block 泳道');
requireText('business-logic-builder.html', 'Retrieval augmented generation (RAG)', '空白 Logic 必须提供 RAG 起始模板');
requireText('business-logic-builder.html', 'Entity Extraction', '空白 Logic 必须提供实体抽取起始模板');
for (const field of ['System prompt','Task prompt','Tools','Model','Prompting strategy','Output type','Structured output mode','Add validator']) requireText('business-logic-builder.html', field, `Use LLM Block 必须直接展开“${field}”`);
requireText('business-logic-builder.html', 'function variableChips(id,key)', 'Prompt 必须提供可点击的函数输入或前序 Block 输出变量');
requireText('business-logic-builder.html', 'function availableVariables(beforeId=null)', 'Block 变量只能来自 Function Input 或前序 Block Output');
requireText('business-logic-builder.html', 'function insertVariable(id,key,name)', 'Prompt 变量插入必须产生真实编辑结果');
requireText('business-logic-builder.html', 'function addTool(id)', 'AI Block 必须能够增加 Tool');
for (const kind of ['Query objects · Object','RAG / Knowledge','Function','API','MCP','Skill']) requireText('business-logic-builder.html', kind, `Use LLM Tools 必须支持“${kind}”`);
requireText('business-logic-builder.html', 'Query objects · 为当前 Agent 添加业务对象', 'Query objects Tool 必须显式选择本体对象和允许读取的属性');
requireText('business-logic-builder.html', 'function confirmOagTool()', 'OAG Object 与属性选择必须形成真实工具配置');
requireText('business-logic-builder.html', '与 OAG Tool 的区别', '独立 Ontology Block 必须解释确定性预查询与 LLM 按需工具的边界');
requireText('business-logic-builder.html', 'function renderOntologyQuery(b)', 'Ontology Block 必须能够配置 Release、Object、属性、过滤和输出');
requireText('business-logic-builder.html', 'function removeBlock(id)', 'Logic Block 必须支持删除');
requireText('business-logic-builder.html', 'function duplicateBlock(id)', 'AI Block 必须支持复制');
requireText('business-logic-builder.html', 'function toggleBlock(id)', 'AI Block 必须支持展开和折叠');
requireText('business-logic-builder.html', 'function validation()', 'AI Block 必须执行接口、绑定、Prompt、上下文与输出校验');
for (const view of ['Config','Preview','Bulk test','Evals','Runs','Versions','Usage']) requireText('business-logic-builder.html', view, `右侧 Logic 工作台必须提供“${view}”`);
requireText('business-logic-builder.html', 'function runPreview()', 'Preview 必须使用 Function Inputs 运行完整 Block 链');
requireText('business-logic-builder.html', 'function renderDebugPanel()', 'Preview 后必须展示逐 Block Debugger 与 Trace');
requireText('business-logic-builder.html', 'function runBulk()', 'Logic 必须能够在同一测试集上批量运行');
requireText('business-logic-builder.html', 'function generateEvals()', 'Evals 必须根据函数契约生成测试用例与指标');
requireText('business-logic-builder.html', 'Structured generation trace', '评测生成只能展示结构化生成轨迹');
requireText('business-logic-builder.html', '不暴露原始思维链', '评测生成不得暴露原始思维链');
requireText('business-logic-builder.html', "mode:'aip-logic-function'", 'LogicImplementation 必须保存 AIP Function Block 序列');
requireText('business-logic-builder.html', 'function publishLogic()', '发布必须锁定当前 LogicImplementation 版本');
rejectText('business-logic-builder.html', 'beginConnection(', '业务逻辑不得退化为 Dify 式端口拉线');
rejectText('business-logic-builder.html', 'Create Variable', '业务逻辑不得退化为 Dify 式变量节点');

requireText('capability-evaluation.html', 'FROZEN DATASET', 'Eval 必须锁定可复现的数据集快照');
requireText('capability-evaluation.html', "role:'baseline'", 'Eval 必须包含生产基线版本');
requireText('capability-evaluation.html', "role:'candidate'", 'Eval 必须包含候选版本');
requireText('capability-evaluation.html', "role:'history'", 'Eval 必须包含指定历史版本');
requireText('capability-evaluation.html', 'function versionTable(versions,fields)', 'Eval 必须在同一数据集上比较多版本结果');
for (const levelName of ['Logic Eval','Service Eval','Release Eval']) requireText('capability-evaluation.html', levelName, `Eval 必须提供“${levelName}”层级`);
requireText('capability-evaluation.html', '业务准确率', 'Eval 报告必须包含业务准确率');
requireText('capability-evaluation.html', '拒答正确率', 'Service Eval 必须包含拒答正确率');
requireText('capability-evaluation.html', 'P50延迟', 'Eval 报告必须包含 P50 性能指标');
requireText('capability-evaluation.html', 'P95延迟', 'Eval 报告必须包含 P95 性能指标');
requireText('capability-evaluation.html', '单次成本', 'Eval 报告必须包含成本指标');
requireText('capability-evaluation.html', '权限与安全通过率', 'Eval 报告必须包含权限与安全指标');
requireText('capability-evaluation.html', 'function openReport(kind)', 'Eval 必须能够生成多版本对比报告');
requireText('capability-evaluation.html', "item.status='ready'", 'Release Eval 决策必须回写业务流程发布状态');

requireText('data-context.html', 'const resources=!unresolvedRegistryId?demoResources.map', '业务资源入口必须提供明确标识的可编辑目录样例，便于完成真实选择流程');
requireText('data-context.html', 'class="type-filter"', '资源类型必须收进目录工具栏，不得占用页面标题区');
requireText('data-context.html', 'role="group" aria-label="资源类型筛选"', '资源类型必须明确为当前目录的局部筛选');
requireText('data-context.html', 'function resourceCount(type)', '资源类型数量必须由当前数据计算');
requireText('data-context.html', 'local-draft@0.1', '静态接入操作必须明确生成本地未提交草稿');
rejectText('data-context.html', "count:12", '资源数量不得使用脱离当前 Registry 的固定统计');
requireText('data-context.html', 'function discoveryHref(resource)', '业务资源必须携带不可变资源引用返回知识项目');
requireText('data-context.html', 'resourceSelectionMode', '从知识项目进入时业务资源必须提供选择模式');

requireText('business-resource-futian-thinktank.html', 'data-ux-required="resource_ref,registry_revision"', '智库资源详情必须绑定资源版本');
requireText('business-resource-futian-thinktank.html', 'data-ux-fixture="thinktank-resource-demo"', '智库资源详情样例必须显式打开');
requireText('business-resource-futian-oa.html', "uxRequired:'resource_ref,registry_revision'", 'OA 资源详情必须绑定资源版本');
requireText('business-resource-futian-oa.html', "uxFixture:'oa-resource-demo'", 'OA 资源详情样例必须显式打开');
requireText('business-resource-knowledge-source.html', "uxRequired:'resource_ref,registry_revision'", '知识源资源详情必须绑定资源版本');
requireText('business-resource-object-viewer.html', "uxRequired:'resource_ref,object_version'", '资源对象查看器必须绑定不可变对象版本');
requireText('business-resource-object-viewer.html', '不会根据 URL 名称伪造文件大小、类型、标签或正文状态', '资源对象查看器不得根据查询参数伪造元数据');

requireText('metadata-base.html', "const dataSupplyFixture=dataSupplyFixtureKey!=='off'&&!dataSupplyRegistrySnapshot", 'UX 设计稿默认加载合成样例，fixture=off 或真实快照时回到空态');
requireText('metadata-base.html', 'const SOURCES = dataSupplyFixture?[', '数据供给样例数据必须走 fixture 分支，真实快照/关闭时为空');
requireText('metadata-base.html', 'UX 样例数据', '默认加载样例时 banner 必须明确盖章“样例”，不得冒充真实 Registry');
requireText('metadata-base.html', 'fixture=off', '必须提供关闭样例、查看真实空态的入口');
requireText('metadata-base.html', '静态 UX 页面不会伪造表数量、字段数量或连接成功状态', '未连接 Connector Runtime 时不得伪造扫描结果');
requireText('metadata-base.html', '静态 UX 页面不会声称已经识别字段、置信度或本体映射', '未连接 Schema Detector 时不得伪造识别结果');
rejectText('metadata-base.html', 'id="pane-schedule"', '数据源接入页不得再嵌入采集调度能力');
rejectText('metadata-base.html', 'function switchMainTab(', '数据源接入页不得用横向 Tab 承担跨能力导航');

requireText('harvest-schedule.html', "query.get('fixture')==='harvest-schedule-demo'", '采集调度样例只能通过显式 fixture 打开');
requireText('harvest-schedule.html', 'const schedules=isFixture?[', '采集调度默认不得装载演示任务');
requireText('harvest-schedule.html', 'GET /api/harvest/schedules', '采集调度必须声明真实列表契约');
requireText('harvest-schedule.html', 'function runNow(id)', '采集调度必须能够产生可见运行状态');

requireText('metadata-catalog.html', '<body class="catalog-context-pending">', '元数据中心必须先解析 Registry Snapshot 与 Profile Revision');
requireText('metadata-catalog.html', "metadataCatalogFixture==='metadata-catalog-demo'", '元数据实体与画像样例只能通过显式 fixture 打开');
requireText('metadata-catalog.html', '直接打开页面时不会预装实体、字段、分类推荐、同义词或覆盖率', '元数据中心不得直接预装资产画像');
requireText('metadata-catalog.html', '避免跨扫描批次混合字段画像和分类推荐', '元数据投影必须绑定同一 Profile Revision');

requireText('assembly-canvas.html', '<body class="sketch-context-pending">', '数据草图必须先解析 Workspace 与 Metadata Snapshot');
requireText('assembly-canvas.html', "sketchFixture==='data-sketch-demo'", '数据草图 Task 和素材只能通过显式 fixture 打开');
requireText('assembly-canvas.html', '直接打开页面时不会预装 Task、数据源、实体、属性或已发布状态', '数据草图不得直接预装业务草图');
requireText('assembly-canvas.html', '确保画布素材来自同一次元数据快照', '数据草图素材必须绑定同一 Metadata Snapshot');
requireText('assembly-canvas.html', 'function saveSketch()', '数据草图必须能够保存为本地工作区草稿');
requireText('assembly-canvas.html', 'function generateSketchMd()', '数据草图必须能够从当前勾选内容生成 MD 产物');

requireText('glossary.html', '<body class="glossary-context-pending">', '术语治理必须先解析 Scope 与 Glossary Snapshot');
requireText('glossary.html', "glossaryFixture==='glossary-demo'", '术语样例只能通过显式 fixture 打开');
requireText('glossary.html', '直接打开页面时不会预装词条、同义词、使用次数或治理待办', '术语页不得直接预装词表');
requireText('glossary.html', '避免把不同组织或领域的词义混成“全局术语”', '术语必须具有明确作用域');
requireText('glossary.html', 'aria-label="术语任务"', '术语管理必须使用页内任务 Tab，而非再增加一级侧栏');
requireText('glossary.html', 'data-view="catalog"', '术语目录必须合并总览与词条列表');
requireText('glossary.html', 'data-view="governance"', '治理待办必须收拢同义归一等问题类型');
requireText('glossary.html', 'data-view="settings"', '术语设置必须收拢领域与分类的低频配置');
requireText('glossary.html', 'function switchGlossaryView(', '术语任务必须支持 URL 可寻址的视图切换');
requireText('glossary.html', 'function openGlossarySettings(', '领域与分类必须通过设置抽屉维护');
requireText('glossary.html', 'business-map-data-standard.html?view=codesets', '编码字典必须移交数据标准中的码表能力');
rejectText('glossary.html', 'data-k="dict"', '编码字典不得继续作为术语管理的同级入口');
rejectText('glossary.html', 'id="pane-dict"', '术语管理不得继续内嵌编码字典工作台');

requireText('business-map-category.html', 'data-ux-required="kos_id,release_id"', '分类目录必须绑定 KOS Release');
requireText('business-map-category.html', 'data-ux-fixture="government-kos-category-catalog"', '分类目录样例必须显式打开');
requireText('business-map-data-standard.html', '<h1>数据标准</h1>', '企业本体必须保留独立的数据标准能力');
requireText('business-map-data-standard.html', 'term_ref', '数据标准必须通过术语引用复用命名而非复制同义词');
requireText('business-map-data-standard.html', 'codeset 码表', '数据标准必须承接枚举编码与码表约束');
requireText('business-map-data-standard.html', 'function saveStandardDraft(event)', '数据标准必须能够保存带术语引用和值域的本地草稿');
requireText('business-map-data-standard.html', 'cognitive-data-standard-drafts-v1', '数据标准草稿必须在原型环境中保持');
requireText('business-map-relation.html', 'data-ux-required="kos_id,release_id"', '关系目录必须绑定 KOS Release');
requireText('business-map-logic.html', 'data-ux-required="kos_id,release_id"', 'Logic 目录必须绑定 KOS Release');
requireText('business-map-action.html', 'data-ux-required="kos_id,release_id"', 'Action 目录必须绑定 KOS Release');
requireText('business-map-capability.html', 'data-ux-required="domain_release_id,registry_snapshot_id"', '领域能力目录必须绑定 Domain Release 与 Registry Snapshot');
['business-map-category.html','business-map-relation.html','business-map-logic.html','business-map-action.html','business-map-capability.html'].forEach(file=>{
  requireText(file, 'ux-authenticity-guard.js', 'KOS 资产页必须启用共享真实性门禁');
});

requireText('knowledge-modeling.html', '<body class="knowledge-overview-page kos-context-pending">', 'KOS 建模必须先解析 kos_id 与 release_id');
requireText('knowledge-modeling.html', "fixture==='government-document-kos'", '行业本体只能通过显式 fixture 打开');
requireText('knowledge-modeling.html', '直接打开页面时不会预装行业本体', '缺少 KOS 上下文时必须展示真实空态');

requireText('business-map-entity.html', 'kos-catalog-context-pending', '对象目录必须先解析 KOS Release 上下文');
requireText('business-map-entity.html', "kosCatalogFixture==='government-kos-object-catalog'", '对象目录样例只能通过显式 fixture 打开');
requireText('business-map-entity.html', '直接打开页面时不会预装政务、督办或治理对象', '对象目录不得直接预装类型');
requireText('business-map-entity.html', '因此不会用内置 20 个对象替代', '无法解析 KOS Release 时不得回退到静态对象列表');

requireText('entity-workbench.html', '<body class="entity-context-pending">', '对象工作台必须先解析对象类型与 Schema Revision');
requireText('entity-workbench.html', "entityFixture==='task-entity-workbench'", 'Task 对象定义只能通过显式 fixture 打开');
requireText('entity-workbench.html', '直接打开页面时不会预装 Task、属性、关系、实例统计或血缘运行记录', '缺少对象类型上下文时必须展示真实空态');
requireText('entity-workbench.html', '静态 UX 页面无法解析 Repository 记录，因此不会用 Task 数据替代真实对象类型', '无法解析真实对象类型时不得回退到 Task 样例');
requireText('entity-workbench.html', "browseEntityUrl.searchParams.set('source','entity-workbench')", '实体工作台回到对象浏览时必须保留来源上下文');
requireText('entity-workbench.html', "browseEntityUrl.searchParams.set('schema_revision',entitySchemaRevision)", '实体工作台回到对象浏览时必须保留 Schema Revision');
for (const stage of ['对象边界','身份契约','属性定义','联邦绑定','对象视图','消费投影','发布检查']) {
  requireText('entity-workbench.html', `>${stage}<`, `对象工作台必须保留“${stage}”纵向契约工作区`);
}
requireText('entity-workbench.html', '发布契约按 FeatureDef 表达', '对象工作台必须保留“属性”业务用语并映射 FeatureDef');
requireText('entity-workbench.html', 'StorageBindingDef', '对象工作台必须独立表达联邦 StorageBindingDef');
requireText('entity-workbench.html', '关系、Logic 与 Action 在各自定义功能中维护', '对象工作台不得重复承担关系、Logic 与 Action 编辑');
requireText('entity-workbench.html', '原始事件点、文档正文、图片音视频和高维向量直接复制进图', '对象工作台必须明确图谱准入边界');
// ONT-PRD §9.2 —— G3:承载(carrier)必须是受约束的 inline/ref/query 三值,区分“值在哪里”与“怎样读取”,不得自由文本
requireText('entity-workbench.html', "{inline:'对象内保存',ref:'外部引用',query:'按查询取得'}", '属性编辑器必须把承载方式约束为 inline/ref/query 三值并区分值在哪里与怎样读取');
requireText('entity-workbench.html', 'function saveFeature(event)', '新增属性必须形成可操作的 FeatureDef 草稿');
rejectText('entity-workbench.html', 'id="pane-rel"', '对象工作台不得内嵌关系定义编辑器');
rejectText('entity-workbench.html', 'id="pane-logic"', '对象工作台不得内嵌 Logic 定义编辑器');
rejectText('entity-workbench.html', 'id="pane-action"', '对象工作台不得内嵌 Action 定义编辑器');
requireText('create-entity.html', 'id="hasIndependentIdentity"', '对象创建必须先确认业务自治依据');
requireText('create-entity.html', "Object.values(autonomy).filter(Boolean).length<2", '业务自治依据不足时不得创建技术实体');
requireText('create-entity.html', "carrier:'inline'", '创建对象的主身份必须默认对象内保存');

requireText('object-view.html', '<title>对象浏览 - Cognitive</title>', '对象浏览必须拥有独立页面身份');
requireText('object-view.html', 'aria-label="对象浏览视图"', '对象浏览的总览、类型、实例与探索必须使用纵向工作区');
rejectText('object-view.html', 'aria-label="对象与事实视图"', '对象浏览不得复制事实图谱的功能级导航');
requireText('object-view.html', 'class="sample-ribbon cn-sample-ribbon"', '对象浏览预装内容必须明确标为可编辑样例');
requireText('object-view.html', 'sample://object-explorer-v1', '对象浏览样例必须有可识别的样例引用');
requireText('object-view.html', 'const hasRepositoryContext=Boolean(repositorySnapshot&&releaseId)', '真实对象检索必须绑定 Graph Snapshot 与 KOS Release');
requireText('object-view.html', 'if(hasRepositoryContext){sample.hidden=true', '绑定真实 Repository 后必须隐藏静态样例标识与数据');
requireText('object-view.html', "query.get('source')==='entity-workbench'", '对象浏览页必须识别来自实体工作台的来源上下文');
requireText('object-view.html', 'function openType(key)', '对象浏览首页必须能够进入单一类型的实例探索');
requireText('object-view.html', 'function openInstance(typeKey,id)', '对象实例必须能够打开属性、关系与证据详情');
requireText('object-view.html', 'GET /api/cognitive/objects/search?graph_snapshot_id&release_id&q&type_ref&group&cursor', '跨类型实例检索必须声明 Repository 查询契约');
requireText('object-view.html', 'cognitive-object-explorations-v1', '对象浏览必须能够保存可恢复的探索条件');
requireText('business-map-entity.html', 'function decorateObjectRows()', '对象定义目录必须显式拆分浏览实例与编辑定义动作');
requireText('business-map-entity.html', "row.setAttribute('aria-label',`编辑 ${key} 定义`)", '对象定义目录的对象行必须默认进入 Schema 定义工作台');
requireText('business-map-entity.html', 'row.onclick=()=>openObjectDefinition(key,row)', '对象定义目录的主点击目标必须是 entity-workbench.html');
requireText('business-map-entity.html', "new URL('entity-workbench.html',location.href)", '对象定义目录必须能打开实体工作台');
requireText('business-map-entity.html', "new URL('entity-workbench-old.html',location.href)", '缺少 schema_revision 的旧目录记录必须进入兼容工作台');
rejectText('business-map-entity.html', '已阻止进入编辑', '旧目录记录不得因缺少 schema_revision 被完全阻断');
requireText('business-map-entity.html', "edit.textContent='编辑定义'", '对象定义目录必须保留独立的 Schema 编辑动作');
requireText('business-map-entity.html', "browse.textContent='浏览实例'", '对象定义目录必须保留进入对象与事实的实例浏览动作');
rejectText('business-map-entity.html', 'row.onclick=()=>openObjectType(key);', '对象定义目录不得再把浏览实例作为对象行默认动作');

requireText('domain-modeling.html', "location.replace(target.href)", '旧领域建模地址必须兼容跳转到对象定义');
requireText('domain-modeling.html', "new URL('business-map-entity.html'", '企业本体默认入口必须进入对象定义');
rejectText('domain-modeling.html', '领域模型', '兼容页不得继续保留独立领域建模能力');

requireText('instance-graph.html', '<body class="graph-context-pending">', '实例图谱必须先解析不可变 Graph Snapshot');
requireText('instance-graph.html', '<title>事实图谱 — Cognitive</title>', '事实图谱必须拥有独立页面身份');
requireText('instance-graph.html', 'id="changelog-command"', '变更记录必须作为事实图谱工具命令进入');
requireText('instance-graph.html', 'aria-label="图谱治理能力"', '时间回放、图谱清理与变更记录必须形成可感知的一级能力区');
requireText('instance-graph.html', 'class="graph-command timeline"', '时间回放不得继续隐藏在普通筛选控件中');
requireText('instance-graph.html', 'class="graph-command cleanup"', '图谱清理不得继续隐藏在省略号菜单中');
requireText('instance-graph.html', 'background:rgba(255,255,255,.96)', '画布浮层必须使用可读的高对比浅色表面');
requireText('instance-graph.html', 'function zoomGraph(delta)', '事实图谱画布必须提供显式缩放控制');
requireText('instance-graph.html', 'function resetGraphView()', '事实图谱画布必须能够一键复位');
requireText('instance-graph.html', 'aria-label="事实图谱节点检查器" aria-hidden="true"', '节点检查器必须默认隐藏且按需出现');
requireText('instance-graph.html', '#detail-panel{position:absolute', '节点检查器不得常驻占用图谱画布宽度');
requireText('instance-graph.html', "if(['graph','changelog'].includes(initialFactView))", '事实图谱页内只允许图谱与变更记录直达');
rejectText('instance-graph.html', 'aria-label="事实图谱工作区"', '事实图谱不得保留重复的中间工作区导航');
rejectText('instance-graph.html', '对象列表', '对象列表必须统一由对象浏览承担');
rejectText('instance-graph.html', '关系列表', '关系列表必须统一由对象浏览承担');
rejectText('instance-graph.html', '对象与事实视图', '事实图谱不得继续使用已废弃的合并功能名称');
requireText('instance-graph.html', 'const initialFactView=new URLSearchParams(location.search).get', '事实图谱页必须能按页内工作区直达');
requireText('instance-graph.html', "fixture==='instance-graph-demo'", '演示实体与关系只能通过显式 fixture 打开');
requireText('instance-graph.html', '直接打开页面时不会预装实例', '缺少图谱上下文时必须展示真实空态');
requireText('instance-graph.html', 'function openLineage(id,btn)', '实例和事实必须能够展开来源到 Evidence Snapshot 的血缘链');
requireText('instance-graph.html', 'function openCleanup(mode)', '实例清理必须先选择数据源或 Pipeline Run 范围');
requireText('instance-graph.html', 'function confirmCleanup()', '范围清理必须生成 ChangeProposal 而不是直接清空发布图谱');
requireText('instance-graph.html', 'function restoreChange(t)', '变更记录必须能够生成恢复 Proposal 并预览工作副本');

requireText('knowledge-lineage.html', '<body class="lineage-context-pending">', '知识溯源必须先解析 Lineage Snapshot');
requireText('knowledge-lineage.html', "fixture==='lineage-demo'", '演示来源与推理记录只能通过显式 fixture 打开');
requireText('knowledge-lineage.html', '直接打开页面时不会预装来源记录', '缺少溯源上下文时必须展示真实空态');

const sharedContextPages = {
  'twin-simulation.html':['simulation_id,simulation_revision','twin-simulation-demo'],
  'cognitive.html':['twin_id,state_snapshot_id','cognitive-twin-demo'],
  'rehearsal-scenarios.html':['experiment_registry_revision','event-routing-knowledge-experiments'],
  'scenario-graph.html':['experiment_id,case_id','event-routing-knowledge-experiment'],
  'application-traces.html':['application_id,trace_source_revision','event-routing-trace-import'],
  'task-workspace.html':['experiment_id,vertex_snapshot_id','rehearsal-experiment-demo'],
  'attribution-results.html':['attribution_graph_id,simulation_run_id','economic-attribution-result-demo'],
  'rehearsal-calibration.html':['experiment_id,actual_result_ref','rehearsal-review-demo'],
  'business-scenarios.html':['workspace_id,scenario_registry_snapshot_id','business-scenario-registry-demo'],
  'model-pack-loading.html':['solution_registry_snapshot,loader_revision','solution-registry-demo'],
  'knowledge-pack.html':['pack_id,release_id','knowledge-pack-demo'],
  'experience-center.html':['workspace_id,experience_snapshot_id','experience-center-demo'],
  'ai-foundation.html':['model_registry_snapshot_id,runtime_snapshot_id','ai-foundation-demo'],
  'ability-library.html':['resource_registry_snapshot_id,runtime_snapshot_id','technical-resource-registry-demo'],
  'ontology-three-centers-onepager.html':['kos_id,release_id','kos-governance-onepager-demo'],
  'create-entity.html':['kos_workspace_id,entity_draft_id','entity-editor-demo'],
  'create-relation.html':['kos_workspace_id,relation_draft_id','relation-editor-demo'],
  'create-logic.html':['kos_workspace_id,logic_draft_id','logic-editor-demo'],
  'create-logic-simple.html':['kos_workspace_id,logic_draft_id','logic-simple-editor-demo'],
  'confirm-logic.html':['logic_candidate_id,evidence_snapshot_id','logic-confirmation-demo']
};
Object.entries(sharedContextPages).forEach(([file,[required,fixture]])=>{
  requireText(file, `data-ux-required="${required}"`, '页面必须声明完整的不可变上下文键');
  requireText(file, `data-ux-fixture="${fixture}"`, '静态业务数据必须由显式 fixture 打开');
  requireText(file, 'ux-authenticity-guard.js', '页面必须启用共享真实性门禁');
});

const navContextPages={
  'permission-governance.html':'authorization_snapshot_id,policy_revision',
  'scenario-publish.html':'solution_registry_snapshot_id,release_train_id',
  'knowledge-validation-space.html':'validation_suite_id,suite_revision',
  'rule-center.html':'rule_registry_snapshot_id,package_revision',
  'file-directory-collector.html':'resource_ref,registry_revision'
};
Object.entries(navContextPages).forEach(([file,required])=>{
  requireText('cognitive-nav.js', `'${file}':`, '压缩页面必须在全局真实性上下文表中登记');
  requireText('cognitive-nav.js', `required:'${required}'`, '压缩页面必须声明不可变上下文键');
});
requireText('cognitive-nav.js', "applyAuthenticityContext(page)", '全局导航启动时必须应用压缩页面真实性门禁');
for (const obsoleteGlobalLabel of ['全局术语','全局分类','全局对象与关系','全局 Logic / Policy','全局 Action']) {
  rejectText('cognitive-nav.js', obsoleteGlobalLabel, '企业本体子功能不得再使用误导性的“全局”命名');
}
requireText('cognitive-nav.js', "name.includes('context-pending')", '页面真实性上下文未解析时全局导航不得遮挡门禁');
requireText('ux-authenticity-guard.js', "style.removeProperty('display')", '显式 fixture 解锁后必须恢复全局导航');
rejectText('harvest-schedule.html', "location.replace('metadata-base.html#schedule')", '采集调度必须是独立能力页，不得重定向回数据源接入');

// 3 个资产中心 + 7 个工作台的真实操作闭环。
requireText('cognitive-nav.js', 'data-nav-toggle', '左侧导航必须提供一级中心的手风琴展开按钮');
requireText('cognitive-nav.js', 'dn-sub-items', '左侧导航必须渲染稳定的二级能力目录');
requireText('cognitive-nav.css', '.dn-nav-item.open>.dn-sub-items{display:grid!important}', '当前中心的二级能力目录必须展开');
requireText('cognitive-nav.css', ':root{--dintal-global-nav-width:176px}', '左侧导航展开宽度必须保持 176px，容纳统一四字入口');
requireText('cognitive-nav.js', "children:[['资源目录','data-context.html'],['资源运行','harvest-schedule.html']]", '业务资源必须收敛为统一资源目录与跨资源运行两个二级入口');
for (const seg of ['metadata-base.html','harvest-schedule.html','metadata-catalog.html']) {
  requireText(seg, 'data-workbench-segments', '数据源工作台的接入/调度/画像必须提供同一工作台内的段切换');
  requireText(seg, "searchParams.set('source',s)", '工作台三段切换必须透传同一 datasource_id（source）上下文，切段不丢上下文');
}
rejectText('data-context.html', 'harvest-schedule.html?fixture=', '资源目录跳转数据源工作台不得携带 fixture，只透传数据源上下文');
requireText('cognitive-nav.js', "resources:['data-context.html','business-resource-futian-thinktank.html','business-resource-futian-oa.html','business-resource-knowledge-source.html','business-resource-object-viewer.html','metadata-base.html','file-directory-collector.html','harvest-schedule.html','data-catalog.html','metadata-catalog.html','ability-library.html']", '业务资源路由不得错误吸收企业本体的权限治理入口');
requireText('cognitive-nav.js', "solutions:['model-pack-loading.html','scenario-publish.html']", '解决方案发布页面必须归属解决方案工作台');
rejectText('cognitive-nav.js', "name:'数字推演'", '场景推演必须归入业务设计，不再重复占用一级总目录');
requireText('cognitive-nav.js', "['知识实验','rehearsal-scenarios.html']", '知识工程必须提供从失败案例持续修正知识的实验入口');
requireText('cognitive-nav.js', "['运行追溯','application-traces.html']", '知识工程必须提供接收外部应用运行事实的追溯入口');
requireText('cognitive-nav.js', "'application-traces.html':['application-traces.html']", '运行追溯必须拥有独立二级导航高亮');
requireText('cognitive-nav.js', "'rehearsal-scenarios.html':['rehearsal-scenarios.html','scenario-graph.html','task-workspace.html','attribution-results.html'", '场景的设计、实验、结果与复盘必须继承同一个二级导航高亮');
rejectText('cognitive-nav.js', "['场景图','scenario-graph.html']", '场景图是场景库详情页，不得重复成为左侧入口');
rejectText('cognitive-nav.js', "['结果归因','attribution-results.html']", '实验结果属于实验详情，不得重复成为左侧入口');
rejectText('cognitive-nav.js', "['验证校准','rehearsal-calibration.html']", '复盘入口不得继续使用验证校准命名');
rejectText('cognitive-nav.js', "['场景推演','rehearsal-scenarios.html']", '知识修正闭环不得继续以场景推演命名');
rejectText('cognitive-nav.js', '<b>数字推演</b><small>LUI 对话走场景', '产品菜单不得重复全局导航已有的数字推演入口');
requireText('knowledge-center.html', 'function saveWiki(event)', '知识中心必须能够保存用户主动创建的 Wiki 草稿');
requireText('knowledge-center.html', 'function publishWiki(id)', '知识中心必须能够把本人确认的 Wiki 草稿发布成可引用版本');
requireText('knowledge-center.html', 'knowledge-graph-design-doc.html?new=1&amp;kind=document&amp;from=knowledge-center', '知识中心导入文档必须进入知识工程 Pipeline');
requireText('rule-center.html', 'RULE CENTER · PUBLISHED EXECUTABLE ASSETS', '规则中心必须定位为已发布可执行资产货架');
requireText('rule-center.html', "kind:'service',ref:'service://", '规则中心必须陈列已发布业务服务，而不是把服务继续伪装成 Capability');
requireText('rule-center.html', 'create-logic-simple.html?new=1&amp;from=rule-center', '规则草案必须返回企业本体定义入口');
rejectText('rule-center.html', 'id="orchestrationUse"', '流程编排暂缓后规则货架不得继续提供编排入口');
requireText('rule-center.html', 'asset_ref:item.ref', '规则资产进入场景推演时必须携带不可变引用');
requireText('rule-center.html', 'function requestRetire()', '规则中心必须通过下架提案管理正式资产退出，而不是直接删除');
requireText('rule-center.html', 'cn-sample-ribbon', '规则货架预装内容必须明确标为可编辑样例');
requireText('create-logic-simple.html', 'id="logicDomain"', '最简 Logic 录入必须先声明领域边界');
requireText('create-logic-simple.html', "cognitive-logic-candidate-drafts-v1", '最简 Logic 录入必须真实保存隔离的候选草稿');
requireText('create-logic-simple.html', 'ai-workbench.html?candidate=', 'Logic 候选必须进入知识项目的当前 Release');
rejectText('create-logic-simple.html', '福田两办', '通用平台的 Logic 录入不得预设政务客户');
rejectText('create-logic-simple.html', '15 项设置', '平台不得声称自动补齐未经用户确认的 Logic 设置');
requireText('experience-center.html', 'function saveExperience(event)', '经验中心必须支持用户确认并保存个人经验');
requireText('experience-center.html', 'data-share-title', '申请共享后必须生成可见的团队评审候选，而不是只改按钮文字');
rejectText('experience-center.html', 'capability-orchestration-builder.html?from=experience', '没有 Workflow 或 Agent Runtime 底座时 SOP 不得直接进入执行编排');
requireText('experience-center.html', '流程与 Agent 底座未启用', 'SOP 必须明确当前仅作为经验保留');
rejectText('experience-center.html', 'data-pane="solution"', '经验中心不得复制解决方案工作台');
rejectText('experience-center.html', 'data-pane="candidate"', '待确认候选是我的经验状态，不得复制成稳定中心能力 Tab');
requireText('experience-center.html', 'cn-sample-ribbon', '经验中心预装内容必须明确标为可编辑样例');
requireText('data-context.html', 'permissionResourceLink', '业务资源详情必须提供权限管理入口');
requireText('data-context.html', 'function openTasks()', '业务资源必须提供真实接入任务队列');
requireText('data-context.html', 'function runResourceCheck(id)', '资源接入任务必须能够推进检查状态');
requireText('data-context.html', 'function disableCurrentResource()', '业务资源必须支持受控停用并保留依赖关系');
requireText('data-context.html', 'permission-governance.html?resource=', '业务资源详情必须能跳转到资源权限页');
rejectText('data-context.html', 'id="dataTechRail"', '业务资源页不得在统一二级目录之外再复制第三条数据治理侧栏');
for (const file of ['metadata-base.html','metadata-catalog.html','data-catalog.html']) {
  rejectText(file, 'class="cn-data-side"', '数据技术治理子页面不得再复制第三条局部左栏');
  rejectText(file, 'alert(', '数据技术治理操作不得退化成浏览器提示框');
}
requireText('metadata-base.html', '<h1>数据源接入</h1>', '业务资源必须保留独立的 Connector 接入能力');
requireText('harvest-schedule.html', '<h1>资源运行</h1>', '业务资源必须提供跨资源运行观察与处置能力');
requireText('harvest-schedule.html', "contextSourceId=query.get('source')", '资源运行必须支持从具体资源详情携带上下文进入');
requireText('harvest-schedule.html', "query.get('new')==='1'&&sources.length", '资源详情必须能够直达新建运行任务');
requireText('data-context.html', 'onclick="openTasks()">接入任务', '资源目录必须提供可见的接入任务入口');
requireText('data-context.html', '确认创建草稿', '添加资源必须有明确确认动作');
requireText('data-context.html', 'openTasks();toast', '资源草稿创建后必须立即进入接入任务闭环');
requireText('data-context.html', 'id="usageResourceButton"', '资源详情必须提供使用关系入口');
rejectText('data-context.html', 'orchestrationResourceLink', '流程编排暂缓后资源详情不得保留编排关系入口');
requireText('metadata-catalog.html', '<h1>数据目录</h1>', '业务资源必须保留统一的数据目录能力');
requireText('metadata-catalog.html', '质量血缘', '数据目录必须在实体详情内保留质量与血缘 facet');
requireText('metadata-catalog.html', 'renderQualityLineage', '数据目录必须在实体详情内渲染真实质量与血缘（不用顶部静态面板）');
requireText('metadata-catalog.html', 'renderCoverageBar', '数据目录必须保留目录覆盖度');
requireText('data-catalog.html', 'LEGACY ROUTE', '旧质量与血缘页必须转为兼容跳转，不再保留第二套目录浏览器');
requireText('data-catalog.html', "new URL('metadata-catalog.html'", '旧质量与血缘页必须跳转到统一数据目录');
requireText('permission-governance.html', '<h1>权限治理</h1>', '企业本体必须保留独立的权限治理入口');
requireText('permission-governance.html', '本体授权矩阵', '权限治理必须覆盖对象、属性、事实行与行动范围');
requireText('permission-governance.html', 'authorization_snapshot_id', '权限治理必须绑定不可变 Authorization Snapshot');
requireText('permission-governance.html', "permissionParams.get('resource_name')", '统一权限治理仍需兼容从业务资源详情携带上下文进入');
requireText('ai-workbench.html', 'data-context.html?return=ai-workbench.html', '知识项目必须能够从业务资源目录选择资源');
requireText('ai-workbench.html', 'href="rehearsal-scenarios.html">知识实验</a>', '知识项目必须能够直接进入知识实验目录');
requireText('ai-workbench.html', '从失败案例修正知识', '知识项目必须明确失败案例也是知识修正入口');
requireText('ai-workbench.html', 'function createProject()', '对话入口必须能够创建真实的知识项目草稿');
requireText('cognitive-nav.js', "name:'企业本体',desc:'以领域作为治理边界", '企业本体必须把领域定位为治理边界而非独立建模能力');
requireText('cognitive-nav.js', "href:'ontology-ai-design.html',children:[['AI 辅助设计','ontology-ai-design.html'],['定义库','ontology-definition-library.html'],['对象浏览','object-view.html'],['事实图谱','instance-graph.html'],['权限治理','permission-governance.html']]", '企业本体左侧必须只保留五个稳定能力入口');
rejectText('cognitive-nav.js', "['术语管理','glossary.html']", '术语必须降为定义库的资产类型，不能继续占左侧入口');
rejectText('cognitive-nav.js', "['对象定义','business-map-entity.html']", '对象定义必须降为定义库的资产类型，不能继续占左侧入口');
requireText('ontology-definition-library.html', 'aria-label="定义能力入口"', '定义库必须直接呈现六类定义能力入口');
requireText('ontology-definition-library.html', 'href="glossary.html?view=catalog"', '术语管理必须接入定义库');
requireText('ontology-definition-library.html', 'href="business-map-data-standard.html"', '数据标准必须接入定义库');
requireText('ontology-definition-library.html', 'href="business-map-entity.html"', '对象定义必须接入定义库');
requireText('ontology-definition-library.html', 'href="business-map-relation.html"', '关系定义必须接入定义库');
requireText('ontology-definition-library.html', 'href="business-map-logic.html"', '逻辑定义必须接入定义库');
requireText('ontology-definition-library.html', 'href="business-map-action.html"', '行动定义必须接入定义库');
requireText('ontology-definition-library.html', 'id="createDefinitionDialog"', '定义库的新建定义必须打开类型选择对话框');
requireText('ontology-definition-library.html', 'entity-workbench-old.html?mode=create', '新建对象定义必须进入兼容 Entity Workbench 的创建模式');
requireText('ontology-definition-library.html', 'business-map-data-standard.html?new=1', '新建数据标准必须直达创建表单');
requireText('ontology-definition-library.html', 'business-map-action.html?new=1', '新建 Action 必须直达确定性定义表单');
rejectText('ontology-definition-library.html', '请选择下方定义类型，进入对应目录后创建', '新建定义不得继续停留在提示消息');
rejectText('ontology-definition-library.html', 'class="catalog"', '六张能力卡已经承担入口职责，不得在下方重复同一能力列表');
requireText('ontology-ai-design.html', 'id="designBrief"', 'AI 辅助设计必须从业务问题而不是空白图画布开始');
requireText('ontology-ai-design.html', 'Design ChangeSet', 'AI 设计输出必须形成可审阅的 ChangeSet');
requireText('ontology-ai-design.html', '不会直接修改已发布定义', 'AI 不得绕过人工确认修改本体定义');
requireText('ontology-ai-design.html', 'function acceptProposal', 'AI 提议必须支持逐项接受或拒绝');
requireText('ontology-ai-design.html', "entity-workbench-old.html?source=ontology-ai-design", '对象 Proposal 必须进入确定性对象定义工作台');
requireText('ontology-ai-design.html', "openContextDrawer('model')", 'AI 辅助设计必须能从模型注册表选择设计模型');
requireText('ontology-ai-design.html', 'model_ref:MODEL_OPTIONS[selectedModel].ref', '设计会话必须记录可复现的模型引用');
requireText('ontology-ai-design.html', "openContextDrawer('resource')", '业务资源入口必须打开可多选的资源目录');
requireText('ontology-ai-design.html', 'id="documentUpload" type="file"', '上传文档入口必须提供真实文件选择控件');
requireText('ontology-ai-design.html', "openContextDrawer('ontology')", '现有本体必须能按对象、术语和关系选择');
requireText('ontology-ai-design.html', 'id="sampleDataInput"', '样例数据必须支持粘贴与表格预览');
requireText('ontology-ai-design.html', 'function applyContextSelection', '模型和四类设计依据必须形成确认闭环');
requireText('cognitive-nav.js', "'ontology-ai-design.html':['ontology-ai-design.html']", 'AI 辅助设计必须拥有独立的导航激活范围');
requireText('cognitive-nav.js', "'ontology-definition-library.html':['ontology-definition-library.html','domain-modeling.html','knowledge-modeling.html','glossary.html'", '六类定义及其编辑器必须统一高亮定义库入口');
requireText('cognitive-nav.js', 'function injectDefinitionReturn(page)', '所有确定性定义页面必须由共享导航注入返回定义库路径');
requireText('cognitive-nav.js', "{label:'术语管理',pages:['glossary.html','business-map-category.html']}", '术语及分类设置必须能返回定义库');
requireText('cognitive-nav.js', "{label:'对象定义',pages:['business-map-entity.html','create-entity.html','entity-workbench.html','entity-workbench-old.html']}", '对象目录、创建页和工作台必须能返回定义库');
requireText('business-map-entity.html', 'entity-workbench-old.html?mode=create', '对象目录的新建入口必须进入兼容 Entity Workbench');
requireText('entity-workbench-old.html', 'function saveEntityWorkbenchDraft()', '兼容 Entity Workbench 必须能保存独立对象草稿');
requireText('entity-workbench-old.html', 'cognitive-entity-workbench-drafts-v1', '对象创建模式必须保持本地草稿');
requireText('entity-workbench-old.html', "template_ref:'object://Task'", '对象创建模式必须明确模板来源而不是覆盖原对象');
requireText('glossary.html', "glossaryContextQuery.get('new')==='1'", '定义库必须能够直达新建术语表单');
requireText('business-map-action.html', "get('new')==='1'", '定义库必须能够直达新建 Action 表单');
requireText('cognitive-nav.css', '.dn-definition-crumb', '定义库返回路径必须具有统一可见样式');
requireText('cognitive-nav.js', "'object-view.html':['object-view.html']", '对象浏览必须拥有独立激活范围');
requireText('cognitive-nav.js', "'instance-graph.html':['instance-graph.html']", '事实图谱必须拥有独立激活范围');
requireText('cognitive-nav.js', "'permission-governance.html':['permission-governance.html']", '权限治理必须拥有独立激活范围');
requireText('cognitive-nav.js', "'permission-governance.html']", '权限治理页面必须归属企业本体路由组');
requireText('cognitive-nav.js', 'aria-expanded="false">⌄</button></div><div class="dn-sub-items">', '左侧功能栏默认必须关闭抽屉');
requireText('cognitive-nav.js', "syncOpenNavItemState(nav,compactNavigation?'':(readOpenNavItem()||active))", '桌面首次进入时必须展开当前中心，移动端则按需弹出二级目录');
requireText('cognitive-nav.css', 'left:54px!important;top:58px!important', '移动端二级能力必须通过窄栏旁的按需菜单保持可访问');
rejectText('cognitive-nav.js', "['对象与关系','business-map-entity.html']", '企业本体二级目录不得保留合并后的对象与关系旧入口');
rejectText('cognitive-nav.js', "['对象与事实','object-view.html']", '企业本体二级目录不得保留合并后的对象与事实旧入口');
rejectText('cognitive-nav.js', "['实例与事实','instance-graph.html']", '企业本体二级目录不得再单列实例与事实');
requireText('create-entity.html', 'id="objectDomain"', '对象创建必须在表单中选择所属领域');
requireText('create-entity.html', "cognitive-kos-object-drafts-v1", '对象创建必须保存带领域的本地草稿');
requireText('create-relation.html', 'id="relationDomain"', '关系创建必须在表单中选择所属领域');
requireText('create-relation.html', "cognitive-kos-relation-drafts-v1", '关系创建必须保存带领域的本地草稿');
requireText('business-map-action.html', 'id="actionDomain"', 'Action 创建必须选择所属领域');
requireText('business-map-action.html', 'id="actionEffect"', 'Action 创建必须明确业务副作用类型');
requireText('business-map-action.html', 'id="actionGate"', 'Action 创建必须明确人工或 Policy 确认门禁');
requireText('business-map-action.html', "cognitive-kos-action-drafts-v1", 'Action 创建必须保存隔离的本地草稿');
requireText('business-map-action.html', "if(effect!=='internal_state'&&!resource)", '有业务副作用的 Action 必须绑定业务资源引用');
for (const file of ['ontology-ai-design.html','glossary.html','business-map-category.html','business-map-data-standard.html','business-map-entity.html','business-map-relation.html','business-map-logic.html','business-map-action.html','object-view.html','instance-graph.html','permission-governance.html']) {
  rejectText(file, 'aria-label="企业本体 能力"', '企业本体子页面不得复制左侧已有的中心能力 Tab');
}
rejectText('business-map-action.html', '<a class="ont-tab" href="business-map-logic.html">逻辑</a>', 'Action 页不得再复制 Logic 中心能力导航');
rejectText('instance-graph.html', '<a class="kg-tab" href="knowledge-into-graph.html">知识入图</a>', '实例页不得混入知识工程中心导航');
for (const file of ['knowledge-into-graph.html','knowledge-governance.html','conflict-center.html']) {
  rejectText(file, 'aria-label="知识工程能力"', '知识工程子页面不得复制左侧已有的中心能力 Tab');
}
rejectText('conflict-center.html', '>知识入图 ↗<', '质量与冲突页不得再使用重复的旧功能导航');
rejectText('conflict-center.html', '>知识盲区<', '知识盲区应作为质量页内部视图，不得伪装成中心能力');
requireText('model-pack-loading.html', 'function activateSelected()', '解决方案必须能够执行环境预检后的激活切换');
requireText('model-pack-loading.html', "localStorage.setItem('cognitive-solution-activation-v1'", '解决方案激活结果必须在原型环境中保持');
requireText('model-pack-loading.html', 'cn-sample-ribbon', '解决方案静态目录必须明确标为可编辑样例');
requireText('model-pack-loading.html', '样例环境 · 当前模拟启用', '解决方案原型不得把本地状态显示成生产环境');
requireText('rehearsal-scenarios.html', '<h1>知识实验</h1>', '知识工程必须提供稳定的知识实验目录');
requireText('rehearsal-scenarios.html', 'function createExperiment()', '知识实验目录必须能够从明确问题创建本地实验草稿');
requireText('rehearsal-scenarios.html', '问题从哪里来', '新建知识实验必须先选择失败案例、运行发现或人工问题');
for (const source of ['失败案例','运行发现','人工问题']) requireText('rehearsal-scenarios.html', source, `知识实验必须支持“${source}”问题来源`);
requireText('rehearsal-scenarios.html', 'EventRouting', '知识实验必须按应用组织问题和知识版本');
requireText('rehearsal-scenarios.html', 'id="experimentRows"', '知识实验主视图必须是可筛选的实例列表');
requireText('rehearsal-scenarios.html', '确认创建', '新建知识实验必须在同一抽屉明确确认');
requireText('rehearsal-scenarios.html', "location.href=`scenario-graph.html?experiment_id=", '知识实验列表必须携带实验与案例上下文进入详情');
requireText('rehearsal-scenarios.html', '从运行追溯选择案例', '知识实验必须从全量运行追溯中选择问题案例，而不是把全部日志直接变成实验');
rejectText('rehearsal-scenarios.html', '新建场景推演', '知识实验不得继续要求先创建抽象场景或 Vertex');

requireText('application-traces.html', '<h1>运行追溯</h1>', '知识工程必须提供按应用组织的全量运行追溯目录');
requireText('application-traces.html', '运行批次 <span>99</span>', '运行追溯必须保留成功、失败和异常的全量运行入口');
requireText('application-traces.html', '案例追溯 <span>100</span>', '运行追溯必须提供案例级输入、WorkItem、规则、候选与输出路径');
requireText('application-traces.html', 'ActionLog', '运行追溯必须展示规范化可观察动作日志');
requireText('application-traces.html', 'evaluation_only', '评测覆盖层必须与运行知识隔离');
requireText('application-traces.html', 'runtime_consumable=false', '主协办差异覆盖层不得被运行时消费');
requireText('application-traces.html', 'application_id + source_uri + sha256', 'EventRouting 首期接入必须按应用、来源和内容指纹幂等导入');
requireText('application-traces.html', '原始 Payload', '运行追溯必须提供明确的日志保留与清理策略');
requireText('application-traces.html', '不保存隐藏思维链', 'ActionLog 只允许保存可观察执行事实');
requireText('application-traces.html', 'createExperimentFromRun', '失败运行必须能够引用原 Trace 创建知识实验');
requireText('eventrouting-trace-contract.md', '现有 V6 日志还没有独立的标准 `ActionLog` 文件', '接入契约必须诚实说明当前 ActionLog 的生成边界');
requireText('eventrouting-trace-contract.md', 'application_id + source_uri + sha256', '接入契约必须定义幂等增量导入键');

requireText('scenario-graph.html', '复盘报告', '知识实验详情必须以可读复盘报告作为第一操作面');
requireText('scenario-graph.html', '图谱追溯', '知识实验必须保留按案例裁剪的证据与规则追溯图');
requireText('scenario-graph.html', '变更提案', '知识实验必须把业务意见整理为结构化 ChangeSet');
requireText('scenario-graph.html', '推演对比', '知识实验必须比较同一输入在修改前后的结果');
requireText('scenario-graph.html', 'function openComment(', '报告段落和图谱节点必须能够绑定业务评论');
requireText('scenario-graph.html', '评论不会直接修改正式知识', '业务评论必须先形成候选而不是绕过治理直接改知识');
requireText('scenario-graph.html', 'FACT CHANGE', '知识实验必须能够提出有证据的事实变更');
requireText('scenario-graph.html', 'RULE CHANGE', '知识实验必须能够提出带边界和反例的规则变更');
requireText('scenario-graph.html', '只作用于实验分支', '知识修改必须在实验分支验证后再发布');
requireText('scenario-graph.html', 'EventRouting Eval Harness', '重新推演必须交给外部应用评测执行端');
requireText('scenario-graph.html', '外部 Claw 执行', 'Cognitive 必须明确不托管应用执行循环');
requireText('scenario-graph.html', 'ActionLog', '知识实验必须回收可观察 ActionLog 进行前后比较');
requireText('scenario-graph.html', 'runtime_consumable', '评测覆盖层必须明确禁止运行时消费');
requireText('scenario-graph.html', '不要求预建全企业数据快照', '知识实验必须冻结最小上下文而非要求企业先建全量快照');
requireText('scenario-graph.html', '权限保持不变', '知识变更必须显式检查 OAG 权限影响');
requireText('scenario-graph.html', 'function submitForReview()', '验证后的 ChangeSet 必须进入业务审查');
rejectText('scenario-graph.html', '场景视图由你设计', '失败案例知识修正不得退化为让用户先画场景图');
for (const file of ['rehearsal-scenarios.html','scenario-graph.html']) {
  requireText(file, 'data-ux-fixture-copy=', '知识实验预装内容必须明确标为合成交互样例');
  rejectText(file, 'aria-label="数字推演能力"', '知识实验页面不得复制旧数字推演中心导航');
}
for (const file of ['knowledge-validation-space.html','twin-simulation.html']) requireText(file, 'cn-sample-ribbon', '深入页面的预装内容必须明确标为可编辑样例');
for (const file of ['capability-orchestration.html','capability-orchestration-builder.html','business-logic-builder.html','capability-evaluation.html','business-map-capability.html']) {
  rejectText(file, 'aria-label="业务编排能力"', '业务编排子页面不得复制左侧已有的中心能力 Tab');
}
rejectText('capability-orchestration-builder.html', 'sink.knowledge_candidate', '业务编排设计器不得混入知识 Pipeline 算子');
rejectText('business-logic-builder.html', 'document.ocr@', 'LogicBlock 编辑器不得混入知识 Pipeline 算子');
rejectText('cognitive-nav.js', "label:'Logic 实现'", 'Logic 实现只能从业务步骤按需进入，不得新增全局导航入口');
rejectText('business-map-capability.html', '<nav class="ont-tabs">', '能力装配页不得复制企业本体导航');

if (failures.length) {
  console.error(`UX authenticity verification failed (${failures.length})`);
  failures.forEach(failure => console.error(`- ${failure}`));
  process.exit(1);
}

console.log(`UX authenticity verification passed: ${criticalPages.length} critical pages`);
