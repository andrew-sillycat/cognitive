(() => {
  const scaleOptions=['0.7','0.8','0.9','1','1.1','1.2','1.3','1.4','1.5','1.6','1.7','1.8','1.9','2'];
  const scaleStorageKey='dintal-ui-scale-v1';
  const authenticityContexts={
    'permission-governance.html':{label:'Authorization Policy Revision',required:'authorization_snapshot_id,policy_revision',fixture:'authorization-policy-demo',directCopy:'权限与授权必须绑定 Authorization Snapshot 与 Policy Revision。直接打开页面时不会预装角色矩阵、生效策略、拒绝次数或例外。',fixtureCopy:'角色矩阵、策略、拒绝次数和例外均为合成交互样例；页面动作不修改授权系统。',returnHref:'index.html',returnLabel:'返回工作台'},
    'scenario-publish.html':{label:'Solution Release Train',required:'solution_registry_snapshot_id,release_train_id',fixture:'solution-publishing-demo',directCopy:'解决方案发布必须绑定 Solution Registry Snapshot 与 Release Train。直接打开页面时不会预装方案、状态、使用次数或成功率。',fixtureCopy:'方案、状态、依赖、使用次数和成功率均为合成交互样例；发布不写入方案仓库。',returnHref:'model-pack-loading.html',returnLabel:'返回解决方案'},
    'knowledge-validation-space.html':{label:'Validation Suite Revision',required:'validation_suite_id,suite_revision',fixture:'validation-workspace-demo',directCopy:'验证工作区必须绑定 Validation Suite 与不可变 Revision。直接打开页面时不会预装案例、阈值、Ready 分数、运行结果或发布状态。',fixtureCopy:'案例、阈值、Ready 分数、验证结果和发布状态均为合成交互样例；运行不调用验证引擎。',returnHref:'knowledge-governance.html',returnLabel:'返回知识工程'},
    'rule-center.html':{label:'Rule Registry Package',required:'rule_registry_snapshot_id,package_revision',fixture:'rule-center-demo',directCopy:'规则中心必须绑定 Rule Registry Snapshot 与执行包 Revision。直接打开页面时不会预装 Logic、Policy、Action、回归率或执行包。',fixtureCopy:'Logic、Policy、Action、回归率和执行包均为合成交互样例；页面动作不发布规则。',returnHref:'business-map-logic.html',returnLabel:'返回 Logic / Policy'},
    'file-directory-collector.html':{label:'Resource Collection Revision',required:'resource_ref,registry_revision',fixture:'resource-collector-demo',directCopy:'采集与加工必须绑定业务资源与 Registry Revision。直接打开页面时不会预装对象数量、门禁状态、取回计划或处理指标。',fixtureCopy:'对象数量、门禁状态、取回计划和处理指标均为合成交互样例；创建计划不访问 OBS。',returnHref:'data-context.html',returnLabel:'返回业务资源'}
  };

  function applyAuthenticityContext(page){
    const config=authenticityContexts[page];
    if(!config||document.body.classList.contains('ux-context-pending')) return;
    Object.assign(document.body.dataset,{uxLabel:config.label,uxRequired:config.required,uxFixture:config.fixture,uxDirectCopy:config.directCopy,uxFixtureCopy:config.fixtureCopy,uxReturnHref:config.returnHref,uxReturnLabel:config.returnLabel});
    document.body.classList.add('ux-context-pending');
    if(!document.querySelector('link[href="ux-authenticity-guard.css"]')){
      const style=document.createElement('link');style.rel='stylesheet';style.href='ux-authenticity-guard.css';document.head.append(style);
    }
    if(!document.querySelector('script[src="ux-authenticity-guard.js"]')){
      const script=document.createElement('script');script.src='ux-authenticity-guard.js';document.body.append(script);
    }
  }

  function normalizeScale(value){
    const n=Number(value);
    const hit=scaleOptions.find(x=>Math.abs(Number(x)-n)<0.001);
    return hit||'1';
  }

  function readScale(){
    const fromUrl=new URL(location.href).searchParams.get('uiScale');
    if(fromUrl) return normalizeScale(fromUrl);
    try{return normalizeScale(localStorage.getItem(scaleStorageKey)||sessionStorage.getItem(scaleStorageKey)||'1')}catch(_){return '1'}
  }

  let currentScale=readScale();

  function rewriteLink(link){
    if(!link) return;
    let raw=link.getAttribute('href');
    if(!raw||raw.startsWith('#')||raw.startsWith('javascript:')||raw.startsWith('mailto:')) return;
    if(raw.includes('../agent_workspace/')||raw.includes('../nexus_workspace/')){
      raw='task-workspace.html';
      link.setAttribute('href',raw);
    }
    try{
      const url=new URL(raw,location.href);
      if(url.protocol!=='file:'||!(/\.(?:html?|md)$/i.test(url.pathname))) return;
      url.searchParams.set('uiScale',currentScale);
      link.setAttribute('href',url.href);
    }catch(_){}
  }

  function rewriteLinks(root=document){
    if(root.matches?.('a[href]')) rewriteLink(root);
    root.querySelectorAll?.('a[href]').forEach(rewriteLink);
  }

  function applyScale(value,{updateUrl=true}={}){
    currentScale=normalizeScale(value);
    const numericScale=Number(currentScale)||1;
    document.documentElement.style.setProperty('--dintal-ui-scale',String(numericScale));
    document.documentElement.style.setProperty('--dintal-viewport-height',`${100/numericScale}vh`);
    document.documentElement.style.setProperty('--dintal-viewport-width',`${100/numericScale}vw`);
    document.documentElement.style.zoom=currentScale;
    document.documentElement.dataset.uiScale=currentScale;
    try{localStorage.setItem(scaleStorageKey,currentScale);sessionStorage.setItem(scaleStorageKey,currentScale)}catch(_){}
    if(updateUrl){
      try{const url=new URL(location.href);url.searchParams.set('uiScale',currentScale);history.replaceState(history.state,'',url.href)}catch(_){}
    }
    const select=document.getElementById('dnZoomSelect');
    if(select) select.value=currentScale;
    rewriteLinks();
  }

  applyScale(currentScale,{updateUrl:false});

  const navigationGroups = [
    {name:'资产中心',items:[
      {key:'knowledge',icon:'▥',name:'知识中心',desc:'搜索、问答和引用 Wiki、知识文档及来源证据',href:'knowledge-center.html',children:[['搜索与问答','knowledge-center.html'],['Wiki 知识','knowledge-center.html?view=wiki'],['知识文库','knowledge-center.html?view=library'],['来源血缘','knowledge-lineage.html']]},
      {key:'rules',icon:'⌁',name:'规则中心',desc:'陈列已发布的 Logic、Policy、Action 与 Capability',href:'rule-center.html',children:[['规则货架','rule-center.html'],['版本与依赖','rule-center.html?view=versions'],['发布记录','rule-center.html?view=releases']]},
      {key:'experience',icon:'↺',name:'经验中心',desc:'沉淀个人经验、团队实践和可复用解决方案',href:'experience-center.html',children:[['我的经验','experience-center.html'],['团队实践','business-scenarios.html'],['解决方案','scenario-publish.html']]}
    ]},
    {name:'智能工作台',items:[
      {key:'resources',icon:'⛁',name:'业务资源',desc:'管理数据、API、MCP、工具和 Skill 等技术资源',href:'data-context.html',children:[['数据','data-context.html?type=data'],['API','data-context.html?type=api'],['MCP','data-context.html?type=mcp'],['工具','data-context.html?type=tool'],['Skill','data-context.html?type=skill']]},
      {key:'discovery',icon:'✦',name:'知识发现',desc:'在同一个动态工作台中完成对话、证据组织、候选审查与缺口发现',href:'ai-workbench.html',children:[['发现任务','ai-workbench.html'],['缺口发现','ai-workbench.html?view=gaps']]},
      {key:'ontology',icon:'◈',name:'企业 KOS',desc:'按领域内聚对象、关系、Logic、Policy、Action，并通过语义契约跨领域链接',href:'domain-modeling.html',children:[['领域','domain-modeling.html'],['语义链接','domain-modeling.html?view=links'],['术语','glossary.html'],['分类','business-map-category.html'],['对象与关系','business-map-entity.html'],['Logic / Policy','business-map-logic.html'],['Action','business-map-action.html'],['实例与事实','instance-graph.html']]},
      {key:'governance',icon:'◇',name:'知识工程',desc:'把候选知识加工为可追溯、可验证、可发布的组织资产',href:'knowledge-governance.html?view=overview',children:[['工程总览','knowledge-governance.html?view=overview'],['知识加工','knowledge-into-graph.html?view=pipelines'],['工程待办','knowledge-governance.html?view=todo'],['质量与冲突','conflict-center.html']]},
      {key:'orchestration',icon:'⋈',name:'业务编排',desc:'装配规则、行动与技术资源，形成可验证的业务能力',href:'capability-orchestration.html?view=list',children:[['编排总览','capability-orchestration.html?view=list'],['流程设计','capability-orchestration-builder.html'],['能力装配','business-map-capability.html']]},
      {key:'solutions',icon:'▦',name:'解决方案',desc:'从声明目录启用累计形成的行业解决方案，并管理依赖、版本与回退',href:'model-pack-loading.html',children:[['方案目录','model-pack-loading.html'],['当前环境','model-pack-loading.html?view=active'],['版本与回退','model-pack-loading.html?view=versions']]},
      {key:'runtime',icon:'▷',name:'数字推演',desc:'今天用 LUI 和卡片走场景，明天用数字孪生自动化仿真',href:'task-workspace.html',children:[['对话推演','task-workspace.html'],['验证工作区','knowledge-validation-space.html'],['孪生仿真','twin-simulation.html']]}
    ]}
  ];

  const routeGroups = {
    knowledge:['knowledge-center.html','knowledge-lineage.html'],
    rules:['rule-center.html'],
    resources:['data-context.html','business-resource-futian-thinktank.html','business-resource-futian-oa.html','business-resource-knowledge-source.html','business-resource-object-viewer.html','metadata-base.html','file-directory-collector.html','harvest-schedule.html','data-catalog.html','metadata-catalog.html','ability-library.html'],
    discovery:['ai-workbench.html'],
    ontology:['domain-modeling.html','knowledge-modeling.html','glossary.html','business-map-category.html','create-entity.html','create-relation.html','entity-workbench.html','business-map-entity.html','business-map-relation.html','object-view.html','cognitive.html','ontology-three-centers-onepager.html','instance-graph.html','business-map-logic.html','create-logic.html','create-logic-simple.html','business-map-action.html'],
    governance:['knowledge-governance.html','conflict-center.html','knowledge-into-graph.html','knowledge-pipeline.html','knowledge-graph-detail-doc.html','knowledge-graph-detail-struct.html','assembly-canvas.html','permission-governance.html'],
    orchestration:['capability-orchestration.html','capability-orchestration-builder.html','business-map-capability.html'],
    solutions:['model-pack-loading.html'],
    runtime:['task-workspace.html','ai-exhibition-hall.html','knowledge-validation-space.html','confirm-logic.html','reasoning-trace.html','inference-center.html','twin-simulation.html'],
    experience:['experience-center.html','business-scenarios.html','scenario-publish.html']
  };

  const utilities = [
    ['权限与治理','permission-governance.html','管理访问、审批与审计策略'],
    ['模型与 AI 基础','ai-foundation.html','管理模型、工具与运行基础'],
    ['平台总览','index.html','查看平台资产与健康状态']
  ];

  function activeKey(page,view){
    if(page==='knowledge-governance.html'&&view==='experience') return 'experience';
    if(page==='knowledge-governance.html'&&view==='source') return 'knowledge';
    if(page==='knowledge-pack.html') return view==='personal'?'experience':'rules';
    return Object.keys(routeGroups).find(key => routeGroups[key].includes(page)) || '';
  }

  function subActive(href,page,view){
    try{
      const target=new URL(href,location.href);
      const targetPage=decodeURIComponent(target.pathname.split('/').pop()||'');
      const targetView=target.searchParams.get('view')||'';
      if(targetPage===page) return targetView?targetView===view:!view;
      const families={
        'data-context.html':['data-context.html','business-resource-futian-thinktank.html','business-resource-futian-oa.html','business-resource-knowledge-source.html','business-resource-object-viewer.html'],
        'metadata-base.html':['metadata-base.html','file-directory-collector.html','harvest-schedule.html','data-catalog.html','metadata-catalog.html'],
        'business-map-logic.html':['business-map-logic.html','create-logic.html','create-logic-simple.html'],
        'business-map-capability.html':['business-map-capability.html'],
        'capability-orchestration.html':['capability-orchestration.html'],
        'domain-modeling.html':['domain-modeling.html','knowledge-modeling.html','cognitive.html','ontology-three-centers-onepager.html'],
        'glossary.html':['glossary.html'],
        'business-map-entity.html':['business-map-entity.html','business-map-relation.html','create-entity.html','create-relation.html','entity-workbench.html','object-view.html'],
        'knowledge-into-graph.html':['knowledge-into-graph.html','knowledge-pipeline.html','knowledge-graph-detail-doc.html','knowledge-graph-detail-struct.html','assembly-canvas.html'],
        'knowledge-validation-space.html':['knowledge-validation-space.html','confirm-logic.html','reasoning-trace.html'],
        'twin-simulation.html':['twin-simulation.html','inference-center.html']
      };
      if(families[targetPage]?.includes(page)) return true;
      return false;
    }catch(_){return false}
  }

  function utilityMenu(){
    return `<div class="dn-product-menu" id="dnProductMenu" hidden>
      <div class="dn-product-menu-title">专业治理与平台</div>
      ${utilities.map(item=>`<a class="dn-product-option" href="${item[1]}"><span class="dn-product-icon">${item[0].slice(0,1)}</span><span><b>${item[0]}</b><small>${item[2]}</small></span><i>›</i></a>`).join('')}
      <div class="dn-product-sep"></div>
      <a class="dn-product-option workspace" href="task-workspace.html"><span class="dn-product-icon">演</span><span><b>数字推演</b><small>LUI 对话走场景，逐步演进到数字孪生仿真</small></span><i>↗</i></a>
    </div>`;
  }

  function normalizeLegacyContextGate(page){
    const body=document.body;
    if(!body||[...body.classList].some(name=>name.includes('context-fixture')))return;
    const unresolved=[...body.classList].some(name=>name.includes('context-pending')||name.includes('context-missing'));
    const gate=body.querySelector('section[class*="context-gate"]');
    const fixture=new URL(location.href).searchParams.get('fixture');
    if(!gate||(!unresolved&&fixture))return;
    gate.remove();
    [...body.classList].filter(name=>name.includes('context-pending')||name.includes('context-missing')).forEach(name=>body.classList.remove(name));
    body.classList.add('ux-interactive-prototype');
  }

  function boot(){
    if(document.getElementById('dintal-cognitive-nav')) return;
    const page=decodeURIComponent(location.pathname.split('/').pop()||'index.html');
    normalizeLegacyContextGate(page);
    applyAuthenticityContext(page);
    const view=new URL(location.href).searchParams.get('view')||'';
    const active=activeKey(page,view);
    document.querySelectorAll('body > .g-sidebar, body > .sidebar, body > .global-nav').forEach(el=>el.remove());
    const nav=document.createElement('aside');
    nav.id='dintal-cognitive-nav';
    nav.setAttribute('aria-label','Cognitive 知识工程主导航');
    nav.innerHTML=`
      <div class="dn-brand"><button class="dn-product-trigger" id="dnProductTrigger" aria-expanded="false"><span class="dn-brand-mark">C</span><span class="dn-brand-name">Cognitive<span class="dn-brand-sub">知识工作台</span></span><span class="dn-product-caret">⌃</span></button>${utilityMenu()}</div>
      <nav class="dn-scroll">${navigationGroups.map(group=>`<section class="dn-domain-group" aria-label="${group.name}"><span class="dn-group-label">${group.name}</span><div class="dn-group-items">${group.items.map(item=>`<div class="dn-nav-item ${item.key===active?'active open':''}" data-nav-item="${item.key}"><div class="dn-major-row"><a class="dn-domain-link ${item.key===active?'active':''}" href="${item.href}" ${item.key===active?'aria-current="page"':''} title="${item.desc}"><span class="dn-domain-icon">${item.icon}</span><span class="dn-domain-text"><span class="dn-domain-label">${item.name}</span></span></a><button class="dn-sub-toggle" type="button" data-nav-toggle="${item.key}" aria-label="展开或收起${item.name}" aria-expanded="${item.key===active?'true':'false'}">⌄</button></div><div class="dn-sub-items">${item.children.map(child=>`<a class="dn-sub-link ${subActive(child[1],page,view)?'active':''}" href="${child[1]}"><i></i><span>${child[0]}</span></a>`).join('')}</div></div>`).join('')}</div></section>`).join('<span class="dn-group-sep" aria-hidden="true"></span>')}</nav>
      <footer class="dn-footer"><label class="dn-zoom" title="固定界面缩放，切换页面后继续保留"><span>界面缩放</span><select id="dnZoomSelect" aria-label="界面缩放"><option value="0.7">70%</option><option value="0.8">80%</option><option value="0.9">90%</option><option value="1">100%</option><option value="1.1">110%</option><option value="1.2">120%</option><option value="1.3">130%</option><option value="1.4">140%</option><option value="1.5">150%</option><option value="1.6">160%</option><option value="1.7">170%</option><option value="1.8">180%</option><option value="1.9">190%</option><option value="2">200%</option></select></label><button class="dn-global-collapse" id="dnGlobalCollapse" type="button" title="收起或展开主导航"><span>‹</span><b>收起导航</b></button></footer>`;
    document.body.prepend(nav);
    if([...document.body.classList].some(name=>name.includes('context-pending'))) nav.style.setProperty('display','none','important');
    document.body.classList.add('dintal-nav-ready');
    let globalCollapsed=false;
    try{globalCollapsed=localStorage.getItem('dintal-global-nav-collapsed')==='1'}catch(_){}
    document.body.classList.toggle('dintal-nav-collapsed',globalCollapsed);
    const globalCollapse=document.getElementById('dnGlobalCollapse');
    globalCollapse.addEventListener('click',()=>{
      globalCollapsed=!globalCollapsed;
      document.body.classList.toggle('dintal-nav-collapsed',globalCollapsed);
      globalCollapse.querySelector('b').textContent=globalCollapsed?'展开导航':'收起导航';
      try{localStorage.setItem('dintal-global-nav-collapsed',globalCollapsed?'1':'0')}catch(_){}
    });
    globalCollapse.querySelector('b').textContent=globalCollapsed?'展开导航':'收起导航';
    document.querySelectorAll('[data-nav-toggle]').forEach(button=>button.addEventListener('click',()=>{
      const item=button.closest('.dn-nav-item');
      const willOpen=!item.classList.contains('open');
      document.querySelectorAll('.dn-nav-item.open').forEach(openItem=>{
        openItem.classList.remove('open');
        openItem.querySelector('[data-nav-toggle]')?.setAttribute('aria-expanded','false');
      });
      if(willOpen){item.classList.add('open');button.setAttribute('aria-expanded','true')}
    }));
    if(active==='governance'||active==='ontology'){
      const embedded=document.querySelector('.kc-side');
      if(embedded) embedded.remove();
      document.querySelector('.kc-layout')?.classList.add('shared-side');
    }
    const trigger=document.getElementById('dnProductTrigger');
    const menu=document.getElementById('dnProductMenu');
    const zoomSelect=document.getElementById('dnZoomSelect');
    zoomSelect.value=currentScale;
    zoomSelect.addEventListener('change',()=>applyScale(zoomSelect.value));
    trigger.addEventListener('click',event=>{event.stopPropagation();menu.hidden=!menu.hidden;trigger.setAttribute('aria-expanded',String(!menu.hidden))});
    document.addEventListener('click',event=>{if(!menu.hidden&&!menu.contains(event.target)){menu.hidden=true;trigger.setAttribute('aria-expanded','false')}});
    document.addEventListener('keydown',event=>{if(event.key==='Escape'){menu.hidden=true;trigger.setAttribute('aria-expanded','false')}});
    rewriteLinks();
    const observer=new MutationObserver(records=>records.forEach(record=>record.addedNodes.forEach(node=>{if(node.nodeType===1) rewriteLinks(node)})));
    observer.observe(document.body,{childList:true,subtree:true});
    document.addEventListener('click',event=>rewriteLink(event.target.closest?.('a[href]')),true);
    document.addEventListener('auxclick',event=>rewriteLink(event.target.closest?.('a[href]')),true);
    document.addEventListener('contextmenu',event=>rewriteLink(event.target.closest?.('a[href]')),true);
  }
  if(document.readyState==='loading') document.addEventListener('DOMContentLoaded',boot,{once:true}); else boot();
})();
