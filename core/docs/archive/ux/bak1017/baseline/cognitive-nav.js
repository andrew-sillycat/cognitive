(() => {
  const scaleOptions=['0.7','0.8','0.9','1','1.1','1.2','1.3','1.4','1.5','1.6','1.7','1.8','1.9','2'];
  const scaleStorageKey='dintal-ui-scale-v1';
  const navOpenStorageKey='dintal-nav-open-item-v1';
  const authenticityContexts={
    'permission-governance.html':{label:'Ontology Permission Revision',required:'authorization_snapshot_id,policy_revision',fixture:'authorization-policy-demo',directCopy:'权限与授权必须绑定本体授权快照与 Policy Revision。直接打开页面时不会预装角色矩阵、生效策略、拒绝次数或例外。',fixtureCopy:'角色矩阵、策略、拒绝次数和例外均为合成交互样例；页面动作不修改本体授权系统。',returnHref:'business-map-entity.html',returnLabel:'返回企业本体'},
    'scenario-publish.html':{label:'Solution Release Train',required:'solution_registry_snapshot_id,release_train_id',fixture:'solution-publishing-demo',directCopy:'解决方案发布必须绑定 Solution Registry Snapshot 与 Release Train。直接打开页面时不会预装方案、状态、使用次数或成功率。',fixtureCopy:'方案、状态、依赖、使用次数和成功率均为合成交互样例；发布不写入方案仓库。',returnHref:'model-pack-loading.html',returnLabel:'返回解决方案'},
    'knowledge-validation-space.html':{label:'Validation Suite Revision',required:'validation_suite_id,suite_revision',fixture:'validation-workspace-demo',directCopy:'验证工作区必须绑定 Validation Suite 与不可变 Revision。直接打开页面时不会预装案例、阈值、Ready 分数、运行结果或发布状态。',fixtureCopy:'案例、阈值、Ready 分数、验证结果和发布状态均为合成交互样例；运行不调用验证引擎。',returnHref:'ai-workbench.html',returnLabel:'返回知识项目'},
    'rule-center.html':{label:'Rule Registry Package',required:'rule_registry_snapshot_id,package_revision',fixture:'rule-center-demo',directCopy:'规则中心必须绑定 Rule Registry Snapshot 与执行包 Revision。直接打开页面时不会预装 Logic、Action、回归率或执行包。',fixtureCopy:'Logic、Action、回归率和执行包均为合成交互样例；页面动作不发布规则。',returnHref:'business-map-logic.html',returnLabel:'返回 Logic'},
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
      let url=new URL(raw,location.href);
      const targetPage=decodeURIComponent(url.pathname.split('/').pop()||'');
      if(targetPage==='knowledge-governance.html'){
        const replacement=new URL('ai-workbench.html',location.href);
        url.searchParams.forEach((value,key)=>replacement.searchParams.set(key,value));
        replacement.searchParams.set('from','legacy-review-link');
        url=replacement;
        link.setAttribute('href',url.href);
      }else if(targetPage==='conflict-center.html'&&!url.searchParams.get('queue_id')&&!url.searchParams.get('candidate_id')&&!url.searchParams.get('fixture')){
        url=new URL('ai-workbench.html?from=legacy-conflict-link',location.href);
        link.setAttribute('href',url.href);
      }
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
      {key:'rules',icon:'⌁',name:'规则中心',desc:'陈列已发布的 Logic、Action 与业务服务',href:'rule-center.html',children:[['规则货架','rule-center.html'],['版本与依赖','rule-center.html?view=versions'],['发布记录','rule-center.html?view=releases']]},
      {key:'experience',icon:'↺',name:'经验中心',desc:'沉淀个人经验、团队实践、SOP 和复盘案例',href:'experience-center.html',children:[['我的经验','experience-center.html'],['团队实践','experience-center.html?view=team'],['SOP 与案例','experience-center.html?view=sop']]}
    ]},
    {name:'智能工作台',items:[
      {key:'resources',icon:'⛁',name:'业务资源',desc:'统一登记数据、API、MCP、工具与 Skill，并管理连接、同步、画像、权限和下游使用',href:'data-context.html',children:[['资源目录','data-context.html'],['资源运行','harvest-schedule.html']]},
      {key:'ontology',icon:'◈',name:'企业本体',desc:'以领域作为治理边界，统一管理定义、对象实例、事实网络与授权',href:'ontology-ai-design.html',children:[['AI 辅助设计','ontology-ai-design.html'],['定义库','ontology-definition-library.html'],['对象浏览','object-view.html'],['事实图谱','instance-graph.html'],['权限治理','permission-governance.html']]},
      {key:'governance',icon:'◇',name:'知识工程',desc:'以知识项目组织来源与发布，以流水线批量生产，以运行追溯观察应用事实，以知识实验持续修正知识',href:'ai-workbench.html',children:[['知识项目','ai-workbench.html'],['知识流水线','knowledge-into-graph.html?view=pipelines'],['运行追溯','application-traces.html'],['知识实验','rehearsal-scenarios.html']]},
      {key:'solutions',icon:'▦',name:'解决方案',desc:'从声明目录启用累计形成的行业解决方案，并管理依赖、版本与回退',href:'model-pack-loading.html',children:[['方案目录','model-pack-loading.html'],['当前环境','model-pack-loading.html?view=active'],['版本与回退','model-pack-loading.html?view=versions']]},
    ]}
  ];

  const routeGroups = {
    knowledge:['knowledge-center.html','knowledge-lineage.html'],
    rules:['rule-center.html'],
    resources:['data-context.html','business-resource-futian-thinktank.html','business-resource-futian-oa.html','business-resource-knowledge-source.html','business-resource-object-viewer.html','metadata-base.html','file-directory-collector.html','harvest-schedule.html','data-catalog.html','metadata-catalog.html','ability-library.html'],
    ontology:['ontology-ai-design.html','ontology-definition-library.html','domain-modeling.html','knowledge-modeling.html','glossary.html','business-map-data-standard.html','business-map-category.html','create-entity.html','create-relation.html','entity-workbench.html','entity-workbench-old.html','business-map-entity.html','business-map-relation.html','object-view.html','cognitive.html','ontology-three-centers-onepager.html','instance-graph.html','business-map-logic.html','create-logic.html','create-logic-simple.html','business-map-action.html','permission-governance.html'],
    governance:['ai-workbench.html','knowledge-governance.html','conflict-center.html','knowledge-into-graph.html','knowledge-pipeline.html','knowledge-graph-design-doc.html','knowledge-graph-detail-doc.html','knowledge-graph-detail-struct.html','assembly-canvas.html','knowledge-validation-space.html','confirm-logic.html','application-traces.html','rehearsal-scenarios.html','scenario-graph.html','task-workspace.html','attribution-results.html','rehearsal-calibration.html','reasoning-trace.html','inference-center.html','twin-simulation.html'],
    orchestration:['capability-orchestration.html','capability-orchestration-builder.html','business-logic.html','business-logic-builder.html','capability-evaluation.html','business-map-capability.html','ai-exhibition-hall.html'],
    solutions:['model-pack-loading.html','scenario-publish.html'],
    experience:['experience-center.html','business-scenarios.html','scenario-publish.html']
  };

  const utilities = [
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
      if(targetPage===page){
        if(targetView) return targetView===view;
        if(target.hash) return target.hash===location.hash;
        return !view&&!location.hash;
      }
      const families={
        'ontology-ai-design.html':['ontology-ai-design.html'],
        'ontology-definition-library.html':['ontology-definition-library.html','domain-modeling.html','knowledge-modeling.html','glossary.html','business-map-data-standard.html','business-map-category.html','create-entity.html','create-relation.html','entity-workbench.html','entity-workbench-old.html','business-map-entity.html','business-map-relation.html','business-map-logic.html','create-logic.html','create-logic-simple.html','business-map-action.html'],
        'data-context.html':['data-context.html','business-resource-futian-thinktank.html','business-resource-futian-oa.html','business-resource-knowledge-source.html','business-resource-object-viewer.html'],
        'metadata-base.html':['metadata-base.html','file-directory-collector.html','harvest-schedule.html','metadata-catalog.html','data-catalog.html'],
        'harvest-schedule.html':['metadata-base.html','file-directory-collector.html','harvest-schedule.html','metadata-catalog.html','data-catalog.html'],
        'metadata-catalog.html':['metadata-base.html','file-directory-collector.html','harvest-schedule.html','metadata-catalog.html','data-catalog.html'],
        'data-catalog.html':['metadata-base.html','file-directory-collector.html','harvest-schedule.html','metadata-catalog.html','data-catalog.html'],
        'permission-governance.html':['permission-governance.html'],
        'business-map-logic.html':['business-map-logic.html','create-logic.html','create-logic-simple.html'],
        'business-logic.html':['business-logic.html','business-logic-builder.html'],
        'capability-orchestration.html':['capability-orchestration.html','capability-orchestration-builder.html','business-map-capability.html'],
        'capability-evaluation.html':['capability-evaluation.html'],
        'glossary.html':['glossary.html','business-map-category.html'],
        'business-map-data-standard.html':['business-map-data-standard.html'],
        'business-map-entity.html':['domain-modeling.html','knowledge-modeling.html','cognitive.html','ontology-three-centers-onepager.html','business-map-entity.html','create-entity.html','entity-workbench.html'],
        'business-map-relation.html':['business-map-relation.html','create-relation.html'],
        'object-view.html':['object-view.html'],
        'instance-graph.html':['instance-graph.html'],
        'business-map-action.html':['business-map-action.html'],
        'ai-workbench.html':['ai-workbench.html','knowledge-governance.html','knowledge-pipeline.html','conflict-center.html','knowledge-validation-space.html','confirm-logic.html'],
        'knowledge-into-graph.html':['knowledge-into-graph.html','knowledge-graph-design-doc.html','knowledge-graph-detail-doc.html','knowledge-graph-detail-struct.html','assembly-canvas.html'],
        'application-traces.html':['application-traces.html'],
        'rehearsal-scenarios.html':['rehearsal-scenarios.html','scenario-graph.html','task-workspace.html','attribution-results.html','reasoning-trace.html','twin-simulation.html','inference-center.html','rehearsal-calibration.html']
      };
      if(families[targetPage]?.includes(page)) return true;
      return false;
    }catch(_){return false}
  }

  const definitionPageFamilies = [
    {label:'术语管理',pages:['glossary.html','business-map-category.html']},
    {label:'数据标准',pages:['business-map-data-standard.html']},
    {label:'对象定义',pages:['business-map-entity.html','create-entity.html','entity-workbench.html','entity-workbench-old.html']},
    {label:'关系定义',pages:['business-map-relation.html','create-relation.html']},
    {label:'逻辑定义',pages:['business-map-logic.html','create-logic.html','create-logic-simple.html']},
    {label:'行动定义',pages:['business-map-action.html']}
  ];

  function injectDefinitionReturn(page){
    const family=definitionPageFamilies.find(item=>item.pages.includes(page));
    if(!family||document.querySelector('.dn-definition-crumb'))return;
    const host=document.querySelector('body > main, body > .main, body > #main, body > .shell, body > .main-wrap, body > .wrap');
    if(!host)return;
    const crumb=document.createElement('nav');
    crumb.className='dn-definition-crumb';
    crumb.setAttribute('aria-label','定义库路径');
    crumb.innerHTML=`<a href="ontology-definition-library.html"><span>←</span> 定义库</a><i>/</i><b>${family.label}</b>`;
    host.prepend(crumb);
  }

  function utilityMenu(){
    return `<div class="dn-product-menu" id="dnProductMenu" hidden>
      <div class="dn-product-menu-title">专业治理与平台</div>
      ${utilities.map(item=>`<a class="dn-product-option" href="${item[1]}"><span class="dn-product-icon">${item[0].slice(0,1)}</span><span><b>${item[0]}</b><small>${item[2]}</small></span><i>›</i></a>`).join('')}
    </div>`;
  }

  function readOpenNavItem(){
    try{return localStorage.getItem(navOpenStorageKey)||sessionStorage.getItem(navOpenStorageKey)||''}catch(_){return ''}
  }

  function writeOpenNavItem(value){
    try{
      if(value){
        localStorage.setItem(navOpenStorageKey,value);
        sessionStorage.setItem(navOpenStorageKey,value);
      }else{
        localStorage.removeItem(navOpenStorageKey);
        sessionStorage.removeItem(navOpenStorageKey);
      }
    }catch(_){}
  }

  function syncOpenNavItemState(nav,openKey){
    nav.querySelectorAll('.dn-nav-item').forEach(item=>{
      const isOpen=item.dataset.navItem===openKey;
      item.classList.toggle('open',isOpen);
      const toggle=item.querySelector('[data-nav-toggle]');
      if(toggle) toggle.setAttribute('aria-expanded',String(isOpen));
    });
  }

  function toggleNavItem(nav,item){
    if(!item) return;
    const key=item.dataset.navItem||'';
    if(!key) return;
    const next=readOpenNavItem()===key?'':key;
    writeOpenNavItem(next);
    syncOpenNavItemState(nav,next);
  }

  function runtimeNotice(message,{tone='info',timeout=3600}={}){
    let region=document.getElementById('cognitiveRuntimeNotices');
    if(!region){
      region=document.createElement('div');
      region.id='cognitiveRuntimeNotices';
      region.className='cn-runtime-notices';
      region.setAttribute('aria-live','polite');
      document.body.append(region);
    }
    const notice=document.createElement('div');
    notice.className=`cn-runtime-notice ${tone}`;
    const copy=document.createElement('span');
    copy.textContent=String(message||'操作已记录');
    const close=document.createElement('button');
    close.type='button';close.setAttribute('aria-label','关闭通知');close.textContent='×';close.onclick=()=>notice.remove();
    notice.append(copy,close);region.append(notice);
    requestAnimationFrame(()=>notice.classList.add('show'));
    if(timeout>0)setTimeout(()=>{notice.classList.remove('show');setTimeout(()=>notice.remove(),180)},timeout);
    return notice;
  }
  window.cognitiveNotice=runtimeNotice;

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
    document.body.dataset.cognitiveCenter=active;
    document.querySelectorAll('body > .g-sidebar, body > .sidebar, body > .global-nav').forEach(el=>el.remove());
    const nav=document.createElement('aside');
    nav.id='dintal-cognitive-nav';
    nav.setAttribute('aria-label','Cognitive 知识工程主导航');
    nav.innerHTML=`
      <div class="dn-brand"><button class="dn-product-trigger" id="dnProductTrigger" aria-expanded="false"><span class="dn-brand-mark">C</span><span class="dn-brand-name">Cognitive<span class="dn-brand-sub">知识工作台</span></span><span class="dn-product-caret">⌃</span></button>${utilityMenu()}</div>
      <nav class="dn-scroll">${navigationGroups.map(group=>`<section class="dn-domain-group" aria-label="${group.name}"><span class="dn-group-label">${group.name}</span><div class="dn-group-items">${group.items.map(item=>`<div class="dn-nav-item ${item.key===active?'active':''}" data-nav-item="${item.key}"><div class="dn-major-row"><a class="dn-domain-link ${item.key===active?'active':''}" href="${item.href}" ${item.key===active?'aria-current="page"':''} data-nav-link="${item.key}" title="${item.desc}"><span class="dn-domain-icon">${item.icon}</span><span class="dn-domain-text"><span class="dn-domain-label">${item.name}</span></span></a><button class="dn-sub-toggle" type="button" data-nav-toggle="${item.key}" aria-label="展开或收起${item.name}" aria-expanded="false">⌄</button></div><div class="dn-sub-items">${item.children.map(child=>`<a class="dn-sub-link ${subActive(child[1],page,view)?'active':''}" href="${child[1]}"><i></i><span>${child[0]}</span></a>`).join('')}</div></div>`).join('')}</div></section>`).join('<span class="dn-group-sep" aria-hidden="true"></span>')}</nav>
      <footer class="dn-footer"><label class="dn-zoom" title="固定界面缩放，切换页面后继续保留"><span>界面缩放</span><select id="dnZoomSelect" aria-label="界面缩放"><option value="0.7">70%</option><option value="0.8">80%</option><option value="0.9">90%</option><option value="1">100%</option><option value="1.1">110%</option><option value="1.2">120%</option><option value="1.3">130%</option><option value="1.4">140%</option><option value="1.5">150%</option><option value="1.6">160%</option><option value="1.7">170%</option><option value="1.8">180%</option><option value="1.9">190%</option><option value="2">200%</option></select></label><button class="dn-global-collapse" id="dnGlobalCollapse" type="button" title="收起或展开主导航"><span>‹</span><b>收起导航</b></button></footer>`;
    document.body.prepend(nav);
    if([...document.body.classList].some(name=>name.includes('context-pending'))) nav.style.setProperty('display','none','important');
    document.body.classList.add('dintal-nav-ready');
    injectDefinitionReturn(page);
    let globalCollapsed=false;
    try{globalCollapsed=localStorage.getItem('dintal-global-nav-collapsed')==='1'}catch(_){}
    globalCollapsed=false;
    document.body.classList.toggle('dintal-nav-collapsed',globalCollapsed);
    const globalCollapse=document.getElementById('dnGlobalCollapse');
    globalCollapse.addEventListener('click',()=>{
      globalCollapsed=!globalCollapsed;
      document.body.classList.toggle('dintal-nav-collapsed',globalCollapsed);
      globalCollapse.querySelector('b').textContent=globalCollapsed?'展开导航':'收起导航';
      try{localStorage.setItem('dintal-global-nav-collapsed',globalCollapsed?'1':'0')}catch(_){}
    });
    globalCollapse.querySelector('b').textContent=globalCollapsed?'展开导航':'收起导航';
    const compactNavigation=window.matchMedia?.('(max-width:760px)').matches;
    syncOpenNavItemState(nav,compactNavigation?'':(readOpenNavItem()||active));
    nav.addEventListener('click',event=>{
      const toggle=event.target.closest('[data-nav-toggle]');
      if(toggle){
        const item=toggle.closest('.dn-nav-item');
        toggleNavItem(nav,item);
        return;
      }
      const link=event.target.closest('.dn-domain-link[data-nav-link]');
      if(!link) return;
      if(event.metaKey||event.ctrlKey||event.shiftKey||event.altKey||event.button&&event.button!==0) return;
      // 主链接负责跳转到对应页面；展开/收起由 .dn-sub-toggle（⌄）按钮处理。
      // 记住点击的分区，使目标页面加载时自动展开它的子菜单。
      const item=link.closest('.dn-nav-item');
      if(item&&item.dataset.navItem) writeOpenNavItem(item.dataset.navItem);
    });
    window.addEventListener('hashchange',()=>{
      document.querySelectorAll('.dn-sub-link').forEach(link=>link.classList.toggle('active',subActive(link.getAttribute('href'),page,view)));
    });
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
