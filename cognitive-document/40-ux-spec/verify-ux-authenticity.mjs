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
  'business-map-entity.html',
  'entity-workbench.html',
  'object-view.html',
  'domain-modeling.html',
  'instance-graph.html',
  'knowledge-lineage.html'
  ,'twin-simulation.html'
  ,'cognitive.html'
  ,'task-workspace.html'
  ,'business-scenarios.html'
  ,'knowledge-validation-space.html'
  ,'metric-card.html'
  ,'model-pack-loading.html'
  ,'scenario-publish.html'
  ,'knowledge-pack.html'
  ,'experience-center.html'
  ,'data-catalog.html'
  ,'file-directory-collector.html'
  ,'permission-governance.html'
  ,'ai-foundation.html'
  ,'ability-library.html'
  ,'knowledge-modeling-collab.html'
  ,'ontology-three-centers-onepager.html'
  ,'rule-center.html'
  ,'index.html'
  ,'harvest-schedule.html'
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
rejectText('knowledge-into-graph.html', '缺少工程工作区上下文', 'Pipeline 首页不得用技术上下文页阻断操作');

requireText('knowledge-graph-design-doc.html', "if(q.get('new')==='1')initializeNewDraft", '显式新建文档管线必须初始化空白草稿');
requireText('knowledge-graph-design-doc.html', 'const editablePlans=Object.fromEntries(Object.keys(strategyPlans).map(key=>[key,new Set()]))', '新建文档管线不得预装模板节点');
requireText('knowledge-graph-design-doc.html', "pageTitle.textContent=name||'未命名文档知识管线';clearAllPlanStates()", '新建草稿必须清空所有 Profile 的 DAG 状态');
requireText('knowledge-graph-design-doc.html', 'function applyCurrentTemplate()', '模板必须由用户显式应用');
requireText('knowledge-graph-design-doc.html', 'template_ref:planTemplateRefs[activeStrategy]', 'PipelineDefinition 只能记录实际应用过的模板引用');
requireText('knowledge-graph-design-doc.html', 'function toggleConnectionMode()', '文档管线必须允许编辑连线');
requireText('knowledge-graph-design-doc.html', 'function bindOperatorDrag()', '文档管线算子必须可调整布局');
requireText('knowledge-graph-design-doc.html', 'application/x-cognitive-operator', '文档管线必须支持从算子库拖入画布');
requireText('knowledge-graph-design-doc.html', 'function removePlanOperator(id)', '文档管线必须允许删除算子并清理关联连线');
requireText('knowledge-graph-design-doc.html', '>编辑</button>', '文档管线必须提供显式算子编辑入口');
requireText('knowledge-graph-design-doc.html', 'edges=buildEdges().map', 'PipelineDefinition 必须保存当前草稿边');
requireText('knowledge-graph-design-doc.html', 'function validateDefinition(definition)', '发布前必须校验当前 PipelineDefinition');
requireText('knowledge-graph-design-doc.html', 'function registerOperatorDraft()', '文档管线必须允许声明 Registry 扩展算子');
requireText('knowledge-graph-design-doc.html', "operatorPorts[key]={in:inputs,out:outputs}", '扩展算子必须声明可校验的输入输出端口');
requireText('knowledge-graph-design-doc.html', 'workspace-draft:unsigned', '工作区算子草稿不得伪装成已签名平台制品');
requireText('knowledge-graph-design-doc.html', 'Profile 只提供可编辑起点，不锁死拓扑', '文档 Profile 与 PipelineDefinition 必须明确分离');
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

requireText('knowledge-pipeline.html', '<body class="review-context-pending">', '候选审查必须先解析 queue snapshot');
requireText('knowledge-governance.html', '<body class="engineering-context-pending">', '工程待办必须先解析 work queue');
rejectText('knowledge-governance.html', "document.body.className='engineering-context-entry'", '知识工程不得再显示独立入口页');
requireText('cognitive-nav.js', "body.classList.add('ux-interactive-prototype')", '知识工程必须直接进入可操作原型');
requireText('knowledge-governance.html', 'data-stage-count="all"', '知识工程页必须展示与当前原型状态一致的动态分组数量');
requireText('knowledge-governance.html', "items.filter(item=>item.stage===stage).length", '知识工程待办变更后必须重新计算阶段数量');
rejectText('knowledge-governance.html', 'KNOWLEDGE ENGINEERING WORK QUEUE', '普通入口不得显示内部英文队列名');
rejectText('knowledge-governance.html', '缺少工程工作区上下文', '普通入口不得把缺少参数呈现为技术错误');
rejectText('knowledge-governance.html', '>打开 UX 样例<', '产品入口不得暴露 UX fixture 按钮');
requireText('conflict-center.html', '<body class="conflict-context-pending">', '冲突裁决必须先解析 adjudication queue');

requireText('knowledge-center.html', 'const docs=centerFixture?demoDocs.map(item=>({...item})):[]', '知识中心默认不得装载演示文档');
requireText('knowledge-center.html', "if(!centerFixture||!required.every", '无足够引用来源时不得生成预装答案');
rejectText('knowledge-center.html', 'value="经济运行分析的指标口径如何跨年比较？"', '搜索框不得默认注入业务问题');

requireText('ai-exhibition-hall.html', '<body class="insight-context-pending">', 'AI 洞察必须先解析 Workspace 与 Evidence Snapshot');
requireText('ai-exhibition-hall.html', "insightFixture==='ai-insight-overdue-demo'", '预置洞察与报告只能通过显式 fixture 打开');
requireText('ai-exhibition-hall.html', '直接打开页面时不会预装历史会话、数据结果、引用、洞察结论或报告', 'AI 洞察不得直接预装回答和分析结果');
requireText('ai-exhibition-hall.html', '没有证据快照时不得生成数字、结论或报告', 'AI 洞察必须声明证据门禁');

requireText('ai-workbench.html', 'const sources=discoveryFixture?demoSources.map(item=>({...item})):[]', '知识发现默认不得装载演示证据');
requireText('ai-workbench.html', 'candidates=discoveryFixture?demoCandidates.map(item=>({...item})):[]', '知识发现默认不得装载演示候选');
requireText('ai-workbench.html', '当前没有 Evidence Snapshot，也没有候选', '空任务必须解释候选生成门禁');
requireText('ai-workbench.html', '在此之前不会生成候选', '无证据对话不得声称已经执行发现');

requireText('inference-center.html', '<body class="reasoning-context-pending">', '推理中心必须先解析 Registry 与 Runtime Snapshot');
requireText('inference-center.html', "const reasoningFixture=reasoningContextQuery.get('fixture')==='reasoning-center-demo'", '推理能力与指标样例只能通过显式 fixture 打开');
requireText('inference-center.html', '直接打开页面时不会预装能力数量、运行指标或 invocation 结果', '推理中心不得直接预装运行态');
requireText('inference-center.html', 'const CAPABILITIES = reasoningFixture ? [', '默认状态不得构造合成能力运行数据');

requireText('reasoning-trace.html', '<body class="trace-context-pending">', '推理轨迹必须先解析 Trace 与 Revision');
requireText('reasoning-trace.html', "const traceFixture=traceContextQuery.get('fixture')==='document-routing-trace-demo'", '推理轨迹样例只能通过显式 fixture 打开');
requireText('reasoning-trace.html', '直接打开页面时不会预装事实、规则命中、冲突裁决或业务结论', '推理轨迹不得直接预装推理结果');
requireText('reasoning-trace.html', 'const facts=traceFixture?[', '默认状态不得构造合成推理事实');

requireText('capability-orchestration.html', "const orchestrationFixture=orchestrationQuery.get('fixture')==='orchestration-registry-demo'", '行业编排只能通过显式 fixture 装载');
requireText('capability-orchestration.html', "const ORCH_STORAGE_KEY=orchestrationFixture?'cognitive-orchestration-fixture-v1':'cognitive-orchestration-local-drafts-v1'", '样例编排与用户本地草稿必须隔离存储');
requireText('capability-orchestration.html', 'if(orchestrationFixture)seedDucha()', '默认打开不得执行行业编排种子');
requireText('capability-orchestration.html', '页面不会预填业务文档 ID', '调试输入不得默认注入业务文档');

requireText('capability-orchestration-builder.html', '<body class="builder-context-pending">', '编排设计器必须先解析 Domain Release 与 Capability Registry');
requireText('capability-orchestration-builder.html', "builderFixture=builderContextQuery.get('fixture')==='orchestration-builder-demo'", '编排构建样例只能通过显式 fixture 打开');
requireText('capability-orchestration-builder.html', '直接打开页面时不会预装本体对象、工具、模型或业务步骤', '编排设计器不得直接预装业务资产');
rejectText('capability-orchestration-builder.html', 'id="buildInput" value="raw_document"', '编排入口 Schema 不得默认注入业务类型');

requireText('data-context.html', 'const resources=resourceFixture?demoResources.map', '业务资源默认不得装载演示 Registry');
requireText('data-context.html', 'function resourceCount(type)', '资源 Tab 数量必须由当前数据计算');
requireText('data-context.html', 'local-draft@0.1', '静态接入操作必须明确生成本地未提交草稿');
rejectText('data-context.html', "count:12", '资源数量不得使用脱离当前 Registry 的固定统计');

requireText('business-resource-futian-thinktank.html', 'data-ux-required="resource_ref,registry_revision"', '智库资源详情必须绑定资源版本');
requireText('business-resource-futian-thinktank.html', 'data-ux-fixture="thinktank-resource-demo"', '智库资源详情样例必须显式打开');
requireText('business-resource-futian-oa.html', "uxRequired:'resource_ref,registry_revision'", 'OA 资源详情必须绑定资源版本');
requireText('business-resource-futian-oa.html', "uxFixture:'oa-resource-demo'", 'OA 资源详情样例必须显式打开');
requireText('business-resource-knowledge-source.html', "uxRequired:'resource_ref,registry_revision'", '知识源资源详情必须绑定资源版本');
requireText('business-resource-object-viewer.html', "uxRequired:'resource_ref,object_version'", '资源对象查看器必须绑定不可变对象版本');
requireText('business-resource-object-viewer.html', '不会根据 URL 名称伪造文件大小、类型、标签或正文状态', '资源对象查看器不得根据查询参数伪造元数据');

requireText('metadata-base.html', "const dataSupplyFixture=supplyContextQuery.get('fixture')==='data-supply-demo'", '数据供给样例只能通过显式 fixture 打开');
requireText('metadata-base.html', 'const SOURCES = dataSupplyFixture?[', '数据供给默认 Registry 必须为空');
requireText('metadata-base.html', 'const SCHEDULES = dataSupplyFixture?[', '采集调度默认不得装载演示任务');
requireText('metadata-base.html', '静态 UX 页面不会伪造表数量、字段数量或连接成功状态', '未连接 Connector Runtime 时不得伪造扫描结果');
requireText('metadata-base.html', '静态 UX 页面不会声称已经识别字段、置信度或本体映射', '未连接 Schema Detector 时不得伪造识别结果');

requireText('metadata-catalog.html', '<body class="catalog-context-pending">', '元数据中心必须先解析 Registry Snapshot 与 Profile Revision');
requireText('metadata-catalog.html', "metadataCatalogFixture==='metadata-catalog-demo'", '元数据实体与画像样例只能通过显式 fixture 打开');
requireText('metadata-catalog.html', '直接打开页面时不会预装实体、字段、分类推荐、同义词或覆盖率', '元数据中心不得直接预装资产画像');
requireText('metadata-catalog.html', '避免跨扫描批次混合字段画像和分类推荐', '元数据投影必须绑定同一 Profile Revision');

requireText('assembly-canvas.html', '<body class="sketch-context-pending">', '数据草图必须先解析 Workspace 与 Metadata Snapshot');
requireText('assembly-canvas.html', "sketchFixture==='data-sketch-demo'", '数据草图 Task 和素材只能通过显式 fixture 打开');
requireText('assembly-canvas.html', '直接打开页面时不会预装 Task、数据源、实体、属性或已发布状态', '数据草图不得直接预装业务草图');
requireText('assembly-canvas.html', '确保画布素材来自同一次元数据快照', '数据草图素材必须绑定同一 Metadata Snapshot');

requireText('glossary.html', '<body class="glossary-context-pending">', '术语治理必须先解析 Scope 与 Glossary Snapshot');
requireText('glossary.html', "glossaryFixture==='glossary-demo'", '术语与字典样例只能通过显式 fixture 打开');
requireText('glossary.html', '直接打开页面时不会预装词条、同义词、字典、使用次数或治理待办', '术语页不得直接预装词表');
requireText('glossary.html', '避免把不同组织或领域的词义混成“全局术语”', '术语必须具有明确作用域');

requireText('business-map-category.html', 'data-ux-required="kos_id,release_id"', '分类目录必须绑定 KOS Release');
requireText('business-map-category.html', 'data-ux-fixture="government-kos-category-catalog"', '分类目录样例必须显式打开');
requireText('business-map-relation.html', 'data-ux-required="kos_id,release_id"', '关系目录必须绑定 KOS Release');
requireText('business-map-logic.html', 'data-ux-required="kos_id,release_id"', 'Logic / Policy 目录必须绑定 KOS Release');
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

requireText('object-view.html', '<body class="object-view-context-pending">', '对象实例视图必须先解析 Graph Snapshot 与对象类型');
requireText('object-view.html', "const objectViewFixture=objectViewQuery.get('fixture')==='task-object-view-demo'", '实例样例只能通过显式 fixture 打开');
requireText('object-view.html', '直接打开时不会预装实例、地图点位、时间轴或统计数量', '对象实例视图不得直接预装业务实例');
requireText('object-view.html', 'const OBJECTS = objectViewFixture ? {', '默认状态不得构造合成实例对象');

requireText('domain-modeling.html', '<b>可编辑样例</b>', '领域建模可以提供样例，但必须明确标为可编辑样例');
rejectText('domain-modeling.html', '缺少领域目录上下文', '领域建模不得用技术上下文页阻断操作');
requireText('domain-modeling.html', 'DOMAINS[id]={mark:name.slice(0,1)', '新建领域必须真正加入当前原型状态');
requireText('domain-modeling.html', 'domainDialog.close();domainForm.reset();render()', '创建领域后必须关闭表单并刷新领域工作区');

requireText('instance-graph.html', '<body class="graph-context-pending">', '实例图谱必须先解析不可变 Graph Snapshot');
requireText('instance-graph.html', "fixture==='instance-graph-demo'", '演示实体与关系只能通过显式 fixture 打开');
requireText('instance-graph.html', '直接打开页面时不会预装实例', '缺少图谱上下文时必须展示真实空态');

requireText('knowledge-lineage.html', '<body class="lineage-context-pending">', '知识溯源必须先解析 Lineage Snapshot');
requireText('knowledge-lineage.html', "fixture==='lineage-demo'", '演示来源与推理记录只能通过显式 fixture 打开');
requireText('knowledge-lineage.html', '直接打开页面时不会预装来源记录', '缺少溯源上下文时必须展示真实空态');

const sharedContextPages = {
  'twin-simulation.html':['simulation_id,simulation_revision','twin-simulation-demo'],
  'cognitive.html':['twin_id,state_snapshot_id','cognitive-twin-demo'],
  'task-workspace.html':['workspace_id,scenario_registry_snapshot','digital-rehearsal-demo'],
  'business-scenarios.html':['workspace_id,scenario_registry_snapshot_id','business-scenario-registry-demo'],
  'metric-card.html':['metric_ref,metric_revision','metric-card-demo'],
  'model-pack-loading.html':['solution_registry_snapshot,loader_revision','solution-registry-demo'],
  'knowledge-pack.html':['pack_id,release_id','knowledge-pack-demo'],
  'experience-center.html':['workspace_id,experience_snapshot_id','experience-center-demo'],
  'data-catalog.html':['registry_snapshot_id,catalog_revision','data-catalog-demo'],
  'ai-foundation.html':['model_registry_snapshot_id,runtime_snapshot_id','ai-foundation-demo'],
  'ability-library.html':['resource_registry_snapshot_id,runtime_snapshot_id','technical-resource-registry-demo'],
  'knowledge-modeling-collab.html':['kos_id,release_id','kos-collaboration-demo'],
  'ontology-three-centers-onepager.html':['kos_id,release_id','kos-governance-onepager-demo'],
  'create-entity.html':['domain_release_id,entity_draft_id','entity-editor-demo'],
  'create-relation.html':['domain_release_id,relation_draft_id','relation-editor-demo'],
  'create-logic.html':['domain_release_id,logic_draft_id','logic-editor-demo'],
  'create-logic-simple.html':['domain_release_id,logic_draft_id','logic-simple-editor-demo'],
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
  rejectText('cognitive-nav.js', obsoleteGlobalLabel, '企业 KOS 子功能不得再使用误导性的“全局”命名');
}
requireText('cognitive-nav.js', "name.includes('context-pending')", '页面真实性上下文未解析时全局导航不得遮挡门禁');
requireText('ux-authenticity-guard.js', "style.removeProperty('display')", '显式 fixture 解锁后必须恢复全局导航');
requireText('harvest-schedule.html', "location.replace('metadata-base.html#schedule')", '旧采集调度入口必须只重定向到统一数据供给页面');

if (failures.length) {
  console.error(`UX authenticity verification failed (${failures.length})`);
  failures.forEach(failure => console.error(`- ${failure}`));
  process.exit(1);
}

console.log(`UX authenticity verification passed: ${criticalPages.length} critical pages`);
