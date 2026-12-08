(() => {
  const navOpenStorageKey='dintal-nav-open-item-v1';
  const authenticityContexts={
    'permission-governance.html':{label:'Ontology Permission Revision',required:'authorization_snapshot_id,policy_revision',fixture:'authorization-policy-demo',directCopy:'权限与授权必须绑定本体授权快照与 Policy Revision。直接打开页面时不会预装角色矩阵、生效策略、拒绝次数或例外。',fixtureCopy:'角色矩阵、策略、拒绝次数和例外均为合成交互样例；页面动作不修改本体授权系统。',returnHref:'business-map-entity.html',returnLabel:'返回企业本体'},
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

  // One native SVG family: identical viewbox, stroke and corner treatment.
  function navIcon(name){
    const paths={
      home:'<path d="m3 10 9-7 9 7v10a1 1 0 0 1-1 1h-5v-7H9v7H4a1 1 0 0 1-1-1Z"/>',
      governance:'<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M8 4v16m4-11h5m-5 5h3"/>',
      ontology:'<rect x="9" y="3" width="6" height="5" rx="1.5"/><rect x="2" y="16" width="6" height="5" rx="1.5"/><rect x="16" y="16" width="6" height="5" rx="1.5"/><path d="M12 8v4M5 16v-4h14v4"/>',
      orchestration:'<rect x="3" y="3" width="6" height="6" rx="1.5"/><rect x="15" y="15" width="6" height="6" rx="1.5"/><path d="M9 6h6a3 3 0 0 1 3 3v6M6 9v6a3 3 0 0 0 3 3h6"/>',
      knowledge:'<rect x="3" y="3" width="18" height="18" rx="3"/><path d="M8 3v18m5-12h4m-4 6h4"/>',
      resources:'<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v7c0 4 16 4 16 0V5M4 12v7c0 4 16 4 16 0v-7"/>',
      validation:'<path d="m12 3 8 3v6c0 5-8 9-8 9s-8-4-8-9V6Z"/><path d="m8 12 3 3 5-6"/>',
      delivery:'<path d="M13 4h7v7m0-7-10 10M8 4H5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h13a2 2 0 0 0 2-2v-3"/>',
      workspace:'<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
      settings:'<path d="m9 3-.5 3-2.6 1.5-2.9-1-2 3 2.4 2v3l-2.4 2 2 3 2.9-1 2.6 1.5.5 3h4l.5-3 2.6-1.5 2.9 1 2-3-2.4-2v-3l2.4-2-2-3-2.9 1L14.5 6 14 3Z" transform="translate(1 -1) scale(.92)"/><circle cx="12" cy="12" r="3"/>',
      chevron:'<path d="m9 5 7 7-7 7"/>'
    };
    return `<svg class="dn-line-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">${paths[name]||paths.workspace}</svg>`;
  }

  const navigationGroups = [
    {name:'构建资产',items:[
      {key:'governance',name:'项目与 AI 构建',desc:'项目上下文、材料、AI 候选；用户也可直接进入编辑器',href:'ai-workbench.html',children:[['目标与材料','ai-workbench.html'],['对话式资产构建','ontology-ai-design.html'],['批量知识构建','knowledge-into-graph.html?view=pipelines'],['候选审查','knowledge-pipeline.html']]},
      {key:'ontology',name:'本体建模',desc:'定义目录与确定性编辑器，保存只更新草稿',href:'business-map-entity.html',children:[['建模总览','ontology-definition-library.html'],['Terminology','glossary.html?view=catalog','结构与语义'],['Value Types','business-map-data-standard.html'],['Object Types','business-map-entity.html'],['Link Types','business-map-relation.html'],['Logic','business-map-logic.html','规则与行为'],['Action Types','business-map-action.html']]},
      {key:'orchestration',name:'AI 编排',desc:'以 Harness 组织 Agent 目标、本体工具与人工介入',href:'ai-orchestration.html',children:[]}
    ]},
    {name:'资源与事实',items:[
      {key:'knowledge',name:'资产浏览与来源',desc:'正式资产、对象实例、事实网络与证据',href:'object-view.html',children:[['对象浏览','object-view.html'],['事实图谱','instance-graph.html'],['知识内容','knowledge-center.html'],['来源与溯源','knowledge-lineage.html'],['规则版本','rule-center.html']]},
      {key:'resources',name:'资源接入',desc:'统一资源目录，按具体资源管理连接、运行与质量',href:'data-context.html',children:[['资源目录','data-context.html'],['数据源接入','metadata-base.html'],['资源运行','harvest-schedule.html']]}
    ]},
    {name:'验证与治理',items:[
      {key:'validation',name:'验证与推演',desc:'真实测试、差异、隔离推演与反馈',href:'capability-evaluation.html',children:[['Logic 与函数测试设计','business-logic-builder.html'],['评测案例','capability-evaluation.html'],['知识实验样例','rehearsal-scenarios.html'],['变更审查与晋升规格','spec/changeset-review-and-promotion-spec.md']]},
      {key:'delivery',name:'交付与治理',desc:'交付设计与权限参考；不执行生产业务',href:'spec/shared-mechanisms/07-delivery-and-runtime.md',children:[['交付规格（待实现）','spec/shared-mechanisms/07-delivery-and-runtime.md'],['运行回流样例','application-traces.html'],['交付追溯','application-traces.html']]}
    ]}
  ];

  const routeGroups = {
    orchestration:['ai-orchestration.html'],
    governance:['ontology-ai-design.html','ai-workbench.html','knowledge-into-graph.html','knowledge-pipeline.html','conflict-center.html','knowledge-graph-design-doc.html','knowledge-graph-detail-doc.html','knowledge-graph-detail-struct.html','assembly-canvas.html','confirm-logic.html'],
    ontology:['functions.html','groups.html','ontology-definition-library.html','business-map-entity.html','create-entity.html','entity-workbench.html','business-map-relation.html','create-relation.html','business-map-logic.html','create-logic.html','create-logic-simple.html','business-logic-builder.html','business-map-action.html','glossary.html','business-map-data-standard.html','business-map-category.html'],
    knowledge:['object-view.html','instance-graph.html','knowledge-lineage.html','knowledge-center.html','rule-center.html','experience-center.html','model-pack-loading.html'],
    resources:['data-context.html','metadata-base.html','metadata-catalog.html','harvest-schedule.html','business-resource-futian-thinktank.html','business-resource-futian-oa.html','business-resource-knowledge-source.html','business-resource-object-viewer.html','file-directory-collector.html'],
    validation:['business-logic.html','capability-evaluation.html','knowledge-validation-space.html','task-workspace.html','scenario-graph.html','rehearsal-scenarios.html','attribution-results.html','twin-simulation.html','rehearsal-calibration.html','reasoning-trace.html','inference-center.html'],
    delivery:['application-traces.html','permission-governance.html','ai-foundation.html']
  };

  const utilities = [
    ['参考目录','index.html','保留的交互原型与新增设计规格'],
    ['当前体验基线','PRODUCT-UX-MAP-V3.md','结构化编辑、对话构建与统一审查'],
    ['整理与归档记录','RECONCILIATION-2026-10-17.md','逐文件取舍、未实现项与校验结果']
  ];

  function activeKey(page){
    return Object.keys(routeGroups).find(key => routeGroups[key].includes(page)) || '';
  }

  function subActive(href,page,view){
    try{
      const target=new URL(href,location.href);
    if(['glossary.html','business-map-data-standard.html','business-map-entity.html','groups.html','functions.html','ai-orchestration.html'].some(file=>target.pathname.endsWith('/'+file))){for(const key of ['group','workspace_id'])if(workspaceQuery.has(key)&&!target.searchParams.has(key))target.searchParams.set(key,workspaceQuery.get(key))}
      const targetPage=decodeURIComponent(target.pathname.split('/').pop()||'');
      const targetView=target.searchParams.get('view')||'';
      if(targetPage===page){
        if(targetView) return targetView===view;
        if(target.hash) return target.hash===location.hash;
        return !view&&!location.hash;
      }
      const families={
        'business-map-entity.html':['create-entity.html','entity-workbench.html'],
        'business-map-relation.html':['create-relation.html'],
        'business-map-logic.html':['create-logic.html','create-logic-simple.html','business-logic-builder.html'],
        'glossary.html':['business-map-category.html'],'groups.html':[],
        'data-context.html':['business-resource-futian-thinktank.html','business-resource-futian-oa.html','business-resource-knowledge-source.html','business-resource-object-viewer.html'],
        'harvest-schedule.html':['file-directory-collector.html'],
        'knowledge-into-graph.html':['knowledge-graph-design-doc.html','knowledge-graph-detail-doc.html','knowledge-graph-detail-struct.html','assembly-canvas.html'],
        'knowledge-pipeline.html':['conflict-center.html','confirm-logic.html'],
        'business-logic-builder.html':['business-logic.html'],
        'capability-evaluation.html':['knowledge-validation-space.html'],
        'rehearsal-scenarios.html':['scenario-graph.html','task-workspace.html','attribution-results.html','rehearsal-calibration.html','reasoning-trace.html','inference-center.html','twin-simulation.html']
      };
      if(families[targetPage]?.includes(page)) return true;
      return false;
    }catch(_){return false}
  }

  const definitionPageFamilies = [
    {label:'Terminology',pages:['glossary.html','business-map-category.html']},
    {label:'Value Types',pages:['business-map-data-standard.html']},
    {label:'Object Types',pages:['business-map-entity.html','create-entity.html','entity-workbench.html']},
    {label:'Link Types',pages:['business-map-relation.html','create-relation.html']},
    {label:'Functions',pages:['functions.html']},
    {label:'Logic',pages:['business-map-logic.html','create-logic.html','create-logic-simple.html','business-logic-builder.html']},
    {label:'Action Types',pages:['business-map-action.html']}
  ];

  function injectDefinitionReturn(page){
    const family=definitionPageFamilies.find(item=>item.pages.includes(page));
    if(!family||page==='functions.html'||document.querySelector('.dn-definition-crumb'))return;
    const host=document.querySelector('body > main, body > .main, body > #main, body > .shell, body > .main-wrap, body > .wrap');
    if(!host)return;
    const crumb=document.createElement('nav');
    crumb.className='dn-definition-crumb';
    crumb.setAttribute('aria-label','本体建模路径');
    crumb.innerHTML='<a href="ontology-definition-library.html">本体建模</a><i>/</i>';
    const heading=host.querySelector('.object-catalog-head,.page-head,.page-header,.object-header,.workspace-intro,.hero,.create-heading,.relation-catalog-heading,.standard-page-head');
    const title=heading?.querySelector('h1');
    if(title){title.before(crumb);heading.classList.add('dn-compact-heading')}else{crumb.insertAdjacentHTML('beforeend',`<b>${family.label}</b>`);host.prepend(crumb)}
  }

  function utilityMenu(){
    return `<div class="dn-product-menu" id="dnProductMenu" hidden>
      <div class="dn-product-menu-title">UX 参考目录</div>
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
    const next=item.classList.contains('open')?'':key;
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



  const workspaceQuery=new URLSearchParams(location.search);
  const workspaceKey='cognitive-html-workbench-v1';
  let savedWorkspace={};try{savedWorkspace=JSON.parse(localStorage.getItem(workspaceKey)||'{}')}catch(_){}
  const workbench=workspaceQuery.get('ux_workbench')||savedWorkspace.workbench||'project';
  const assetScope=workbench==='shared'?(['domain','enterprise'].includes(workspaceQuery.get('ux_scope')||savedWorkspace.scope)?(workspaceQuery.get('ux_scope')||savedWorkspace.scope):'domain'):'project';
  const isChange=workspaceQuery.get('ux_mode')==='change';
  const readOnly=workbench==='shared'&&!isChange;
  const scopeLabel={project:'项目私有',domain:'督办领域',enterprise:'企业公共'}[assetScope]||'督办领域';
  const draftKey=`cognitive-html-draft-v1:${assetScope}`;
  const demoFixtures={
    'glossary.html':'glossary-demo',
    'business-map-entity.html':'government-kos-object-catalog',
    'create-entity.html':'entity-editor-demo','create-relation.html':'relation-editor-demo','create-logic.html':'logic-editor-demo','create-logic-simple.html':'logic-simple-editor-demo','business-map-data-standard.html':'data-standard-registry-demo','business-map-relation.html':'government-kos-relation-catalog',
    'business-map-logic.html':'government-kos-logic-catalog','business-map-action.html':'government-kos-action-catalog',
    'permission-governance.html':'authorization-policy-demo','knowledge-lineage.html':'lineage-demo'
  };
  function workspaceUrl(href,options={}){
    const target=new URL(href,location.href);
    if(['glossary.html','business-map-data-standard.html','business-map-entity.html','groups.html','functions.html','ai-orchestration.html'].some(file=>target.pathname.endsWith('/'+file))){for(const key of ['group','workspace_id'])if(workspaceQuery.has(key)&&!target.searchParams.has(key))target.searchParams.set(key,workspaceQuery.get(key))}
    if(target.protocol!==location.protocol||target.origin!==location.origin)return href;
    if(!target.pathname.endsWith('.html'))return target.href;
    target.searchParams.set('ux_workbench',options.workbench||workbench);
    target.searchParams.set('ux_scope',options.scope||assetScope);
    if(options.change||isChange)target.searchParams.set('ux_mode','change');
    if(options.change===false)target.searchParams.delete('ux_mode');
    const page=decodeURIComponent(target.pathname.split('/').pop());
    // Only the explicitly labelled demo path supplies fixtures. Real refs keep their gates.
    if((options.demo||workspaceQuery.get('ux_demo')==='1')&&!target.searchParams.has('fixture')&&!['entity_type_ref','schema_revision','kos_id','release_id','draft_id','registry_snapshot_id','standard_revision','value_type_ref','scope_ref','glossary_snapshot_id'].some(key=>target.searchParams.has(key))){
      if(demoFixtures[page])target.searchParams.set('fixture',demoFixtures[page]);
      target.searchParams.set('ux_demo','1');
    }
    return target.href;
  }
  function readDraft(){try{return JSON.parse(localStorage.getItem(draftKey)||'{"items":[],"revision":0}')}catch(_){return {items:[],revision:0}}}
  function recordDraft(key,title,kind,data,baseline=null){
    if(readOnly){runtimeNotice('已发布版本只读，请先提出变更。',{tone:'warn'});return false}
    const draft=readDraft(),previous=draft.items.find(item=>item.key===key);
    const item={key,title,kind,data,previous:previous?.previous??baseline,updated_at:new Date().toISOString()};
    draft.items=draft.items.filter(item=>item.key!==key);draft.items.push(item);draft.revision++;
    draft.status='draft';draft.scope=assetScope;
    try{localStorage.setItem(draftKey,JSON.stringify(draft))}catch(_){runtimeNotice('浏览器未能保存草稿，请保留当前页面。',{tone:'warn'});return false}
    document.dispatchEvent(new CustomEvent('cognitive:draft-saved'));
    return true;
  }
  window.CognitiveWorkspace={workbench,scope:assetScope,readOnly,isChange,url:workspaceUrl,readDraft,recordDraft};

  function showDraftReview(){
    let dialog=document.getElementById('dnDraftReview');if(dialog)dialog.remove();
    const draft=readDraft();dialog=document.createElement('dialog');dialog.id='dnDraftReview';dialog.className='dn-review-dialog';
    dialog.innerHTML='<header><div><small>CHANGESET · 本地交互演示</small><h2>审查本次定义变更</h2></div><button type="button" aria-label="关闭">×</button></header><div class="dn-review-body"></div><footer><span></span><button type="button" data-submit>提交审查</button></footer>';
    const body=dialog.querySelector('.dn-review-body');
    const intro=document.createElement('p');intro.textContent=`目标：${scopeLabel} · Draft ${draft.revision}。保存与接纳候选只更新此草稿；已发布定义和其他项目依赖保持固定。`;body.append(intro);
    for(const item of draft.items){
      const row=document.createElement('details'),summary=document.createElement('summary'),data=document.createElement('pre');
      summary.textContent=`${['ValueType','DataStandard'].includes(item.kind)?'Value Type':item.kind} · ${item.title}`;data.textContent=JSON.stringify({上次草稿:item.previous,当前候选:item.data},null,2);row.append(summary,data);body.append(row);
    }
    if(!draft.items.length){const empty=document.createElement('p');empty.textContent='尚无变更。先在原有编辑页保存定义，或在 AI 构建页接纳候选。';body.append(empty)}
    dialog.querySelector('footer span').textContent=draft.status==='submitted'?'此修订已记录提交；等待独立维护者评审。':'此处仅记录本地提交；评测、独立审批及发布尚需接入服务。';
    const submit=dialog.querySelector('[data-submit]');submit.disabled=!draft.items.length||draft.status==='submitted'||readOnly;
    submit.onclick=()=>{const current=readDraft();if(current.revision!==draft.revision){dialog.close();showDraftReview();runtimeNotice('草稿已变化，请重新审查。',{tone:'warn'});return}current.status='submitted';current.submitted_revision=current.revision;try{localStorage.setItem(draftKey,JSON.stringify(current))}catch(_){runtimeNotice('提交未保存。',{tone:'warn'});return}dialog.close();runtimeNotice('本地提交已记录，等待独立评审；尚未发布。');document.dispatchEvent(new CustomEvent('cognitive:draft-saved'))};
    dialog.querySelector('header button').onclick=()=>dialog.close();document.body.append(dialog);dialog.showModal();
  }
  function installWorkspace(page){
    const host=document.querySelector('body > main, body > .main, body > #main, body > .shell, body > .main-wrap, body > .wrap');if(!host)return;
    if(page==='ai-workbench.html'||page==='ai-orchestration.html')return; // The existing knowledge project owns its own identity, dependencies and evidence context.
    document.body.dataset.uxWorkbench=workbench;document.body.dataset.uxScope=assetScope;
    const toolbar=document.createElement('section');toolbar.className='dn-workspace-context';toolbar.setAttribute('aria-label','当前工作台与修改范围');
    toolbar.innerHTML=`<div class="dn-context-main"><span class="dn-demo-label">UX 示例</span><strong>${workbench==='project'?'督办知识工程':scopeLabel+'资产包'}</strong><span class="dn-context-state">${readOnly?'已发布 · 只读':isChange?'共享变更申请 · 草稿':'项目私有 · 草稿'}</span></div><div class="dn-context-actions"><button type="button" data-dependencies>来源与依赖</button>${readOnly?'<button type="button" data-propose>提出变更</button>':'<button type="button" data-review>变更审查 <b data-draft-count>0</b></button>'}</div><div class="dn-dependency-detail" hidden><div><b>${workbench==='project'?'固定引用':'当前批准版本'}</b><code>${assetScope==='domain'?'supervision-domain@1.4.2':'enterprise-core@3.2.0'}</code>${assetScope==='project'?'<code>supervision-domain@1.4.2</code>':''}</div><p>以上为合成依赖示例。引用公共定义只读；项目扩展写入项目草稿。共享新版本发布后，各项目需要主动评估和升级。部门负责维护与授权，不形成新的语义层。</p><p>本页维护类型定义。具体客户、组织或任务记录在「对象浏览 / 事实图谱」中查看，数据更正另走数据审查。</p></div>`;
    host.prepend(toolbar);
    toolbar.querySelector('[data-dependencies]').onclick=()=>{const panel=toolbar.querySelector('.dn-dependency-detail');panel.hidden=!panel.hidden};
    toolbar.querySelector('[data-review]')?.addEventListener('click',showDraftReview);
    toolbar.querySelector('[data-propose]')?.addEventListener('click',()=>{location.href=workspaceUrl(location.href,{change:true})});
    const update=()=>{const count=toolbar.querySelector('[data-draft-count]');if(count)count.textContent=readDraft().items.length};update();document.addEventListener('cognitive:draft-saved',update);
    const modelPages=['entity-workbench.html','create-entity.html','create-relation.html','create-logic.html','create-logic-simple.html'];
    if(readOnly&&modelPages.includes(page)){
      host.querySelectorAll('input,textarea,select,button').forEach(control=>{
        if(toolbar.contains(control)||control.matches('.section-link,.mobile-stage')||control.getAttribute('onclick')?.includes('switchSection'))return;
        control.disabled=true;
      });
    }
    document.addEventListener('click',event=>{
      const control=event.target.closest('button,a');
      if(readOnly&&control&&!toolbar.contains(control)&&!control.closest('#dintal-cognitive-nav,.otg-dialog')&&!control.textContent.includes('检查')&&/(?:新建|创建|保存|接受|接纳|加入 ChangeSet|删除|发布)/.test(control.textContent)){
        event.preventDefault();event.stopImmediatePropagation();runtimeNotice('当前为共享批准版本。请点击顶部「提出变更」，在申请草稿中编辑。');return;
      }
      const link=event.target.closest('a[href]');if(!link||link.getAttribute('href').startsWith('#')||link.hasAttribute('download'))return;
      const href=link.getAttribute('href');if(/^(?:https?:|mailto:|javascript:)/i.test(href))return;
      link.href=workspaceUrl(href);
    },true);
  }

  function installCompactHelp(){
    const modeling=document.body.dataset.cognitiveCenter==='ontology';
    const heading=document.querySelector(modeling?'.object-catalog-head,.object-header,.page-head,.workspace-intro,.hero,.create-heading':'.object-catalog-head,.object-header');
    const copy=heading?.querySelector('.object-catalog-copy,.object-desc,.subtitle,.lead,.workspace-copy>p,.create-heading>p');
    if(copy){
      const help=document.createElement('details');help.className='dn-help';
      const summary=document.createElement('summary');summary.textContent='?';summary.setAttribute('aria-label','建模说明');summary.title=copy.textContent;
      const text=document.createElement('p');text.textContent=copy.textContent;help.append(summary,text);const titleRow=heading.querySelector('.object-title');if(titleRow)titleRow.append(help);else heading.querySelector('h1').after(help);copy.remove();
      document.addEventListener('click',event=>{if(!help.contains(event.target))help.open=false});
      help.addEventListener('keydown',event=>{if(event.key==='Escape'){help.open=false;summary.focus()}});
    }
    if(document.body.dataset.cognitiveCenter==='ontology'){
      const help=heading?.querySelector('.dn-help');
      document.querySelectorAll('main>.redline,.main>.redline,main>.side-note,.main>.side-note').forEach(note=>{
        if(help){help.querySelector('p').append(document.createElement('br'),document.createElement('br'),document.createTextNode(note.textContent));note.remove()}
      });
    }
    document.querySelectorAll('.kos-fixture-banner,.fixture-banner,.ux-fixture-banner').forEach(banner=>{
      const dismiss=document.createElement('button');dismiss.type='button';dismiss.textContent='×';dismiss.setAttribute('aria-label','关闭示例数据提示');dismiss.onclick=()=>{banner.hidden=true};banner.append(dismiss);
    });
    document.querySelectorAll('.index-table .desc').forEach(copy=>{copy.title=copy.textContent});
  }

  function installProductivity(page){
    const storageKey=`cognitive-html-activity-v1:${workbench}:${assetScope}`;
    const titles={'business-map-entity.html':['Object Types','目录'],'business-map-relation.html':['Link Types','目录'],'business-map-logic.html':['Logic 目录','目录'],'business-map-action.html':['Action Types','目录'],'glossary.html':['Terminology','目录'],'business-map-data-standard.html':['Value Types','目录']};
    // Only a resolved fixture can identify an asset in this static prototype.
    if(page==='entity-workbench.html'&&workspaceQuery.get('fixture')==='task-entity-workbench')titles[page]=['Task · 督办任务','对象'];
    const allowed=new Set([...Object.keys(titles),'entity-workbench.html']);
    const valid=item=>{try{const url=new URL(item.href,location.href);return url.origin===location.origin&&url.protocol===location.protocol&&url.pathname.startsWith(new URL('.',location.href).pathname)&&allowed.has(url.pathname.split('/').pop())&&url.searchParams.get('ux_workbench')===workbench&&url.searchParams.get('ux_scope')===assetScope&&typeof item.title==='string'}catch(_){return false}};
    function read(){try{const data=JSON.parse(localStorage.getItem(storageKey)||'[]');return Array.isArray(data)?data.filter(valid):[]}catch(_){return []}}
    function save(data){try{localStorage.setItem(storageKey,JSON.stringify(data));return true}catch(_){runtimeNotice('浏览器未能保存访问记录。',{tone:'warn'});return false}}
    const escape=value=>String(value).replace(/[&<>"']/g,char=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[char]));
    const standard=page==='business-map-data-standard.html'?window.CognitiveStandardPage?.current:null;
    if(standard)titles[page]=[standard.title,standard.kind];
    window.CognitiveActivity={isStarred(id){return !!read().find(item=>item.id===id)?.starred},toggle(item){const previous=read().find(entry=>entry.id===item.id);const next={...item,href:workspaceUrl(item.href),visited_at:previous?.visited_at||new Date().toISOString(),starred:!previous?.starred};if(!valid(next))return false;return save([next,...read().filter(entry=>entry.id!==item.id)])}};
    const title=titles[page];
    if(title&&![...document.body.classList].some(name=>name.includes('context-pending'))){
      const href=workspaceUrl(location.href),id=standard?.id||page+':'+(workspaceQuery.get('entity_type_ref')||workspaceQuery.get('fixture')||workspaceQuery.get('view')||'catalog');
      const history=read(),previous=history.find(item=>item.id===id);
      const item={id,title:title[0],kind:title[1],href,starred:previous?.starred||false,visited_at:new Date().toISOString()};
      save([item,...history.filter(entry=>entry.id!==id)].filter((entry,i)=>entry.starred||i<12));
      const star=document.createElement('button');star.type='button';star.className='dn-star';
      const update=()=>{const active=read().find(entry=>entry.id===id)?.starred;star.textContent=active?'★':'☆';star.setAttribute('aria-pressed',String(!!active));star.setAttribute('aria-label',(active?'取消星标 ':'星标 ')+item.title)};
      star.onclick=()=>{save(read().map(entry=>entry.id===id?{...entry,starred:!entry.starred}:entry));update()};update();
      const heading=document.querySelector('.object-title,.object-catalog-head h1,.page-head h1,.page-header h1');if(heading&&page!=='business-map-data-standard.html'){if(heading.matches('.object-title'))heading.append(star);else heading.after(star)}
    }
    const host=document.getElementById('libraryActivity');if(!host)return;
    function render(){
      const data=read();host.replaceChildren();
      for(const [label,items,empty] of [['最近访问',data.slice(0,6),'打开对象、关系或 Logic 后，在这里继续工作。'],['星标资产',data.filter(item=>item.starred),'在目录或对象标题旁点 ☆，固定常用入口。']]){
        const section=document.createElement('article'),h=document.createElement('h2');h.textContent=label;section.append(h);
        if(!items.length){const p=document.createElement('p');p.className='dn-activity-empty';p.textContent=empty;section.append(p)}
        for(const item of items){
          const row=document.createElement('div');row.className='dn-activity-row';
          const link=document.createElement('a');link.href=item.href;link.innerHTML=`<i>${item.kind==='对象'?'O':'▤'}</i><span><b>${escape(item.title)}</b><small>${escape(item.kind)} · ${scopeLabel}</small></span><em>↗</em>`;
          const star=document.createElement('button');star.type='button';star.className='dn-star';star.textContent=item.starred?'★':'☆';star.setAttribute('aria-pressed',String(!!item.starred));star.setAttribute('aria-label',(item.starred?'取消星标 ':'星标 ')+item.title);star.onclick=()=>{if(save(read().map(entry=>entry.id===item.id?{...entry,starred:!entry.starred}:entry)))render()};row.append(link,star);section.append(row);
        }
        host.append(section);
      }
    }
    render();window.addEventListener('storage',event=>{if(event.key===storageKey)render()});
  }

  function boot(){
    if(document.getElementById('dintal-cognitive-nav')) return;
    const page=decodeURIComponent(location.pathname.split('/').pop()||'index.html');
    applyAuthenticityContext(page);
    const view=new URL(location.href).searchParams.get('view')||'';
    const active=activeKey(page,view);
    document.body.dataset.cognitiveCenter=active;
    if(active==='ontology'&&page!=='business-logic-builder.html'){
      document.body.classList.add('ontology-modeling');
      document.body.dataset.modelingPage=page.replace('.html','');
      const style=document.createElement('link');style.rel='stylesheet';style.href='ontology-modeling.css?rev=20261020-consistency';document.head.append(style);
    }
    document.querySelectorAll('body > .g-sidebar, body > .sidebar, body > .global-nav').forEach(el=>el.remove());
    const nav=document.createElement('aside');
    nav.id='dintal-cognitive-nav';
    nav.setAttribute('aria-label','知识工程工作台导航');
    nav.innerHTML=`
      <div class="dn-brand"><button class="dn-product-trigger" id="dnProductTrigger" aria-expanded="false"><span class="dn-brand-mark">C</span><span class="dn-brand-name">Cognitive<span class="dn-brand-sub">知识工程 · HTML 工程</span></span><span class="dn-product-caret">⌃</span></button>${utilityMenu()}</div>
      <nav class="dn-scroll"><a class="dn-home-link" href="${workspaceUrl('ontology-definition-library.html',{demo:true})}"><span>${navIcon('home')}</span><b>我的工作</b></a>${navigationGroups.map(group=>`<section class="dn-domain-group" aria-label="${group.name}"><span class="dn-group-label">${group.name}</span><div class="dn-group-items">${group.items.filter(item=>workbench!=='shared'||item.key!=='governance').map(item=>`<div class="dn-nav-item ${item.key===active?'active':''}" data-nav-item="${item.key}"><div class="dn-major-row"><a class="dn-domain-link ${item.key===active?'active':''}" href="${workspaceUrl(item.href,{demo:true})}" ${item.key===active?'aria-current="page"':''} data-nav-link="${item.key}" title="${item.desc}"><span class="dn-domain-icon">${navIcon(item.key)}</span><span class="dn-domain-text"><span class="dn-domain-label">${item.name}</span></span></a>${item.children.length?`<button class="dn-sub-toggle" type="button" data-nav-toggle="${item.key}" aria-label="展开或收起${item.name}" aria-expanded="false">${navIcon('chevron')}</button>`:''}</div><div class="dn-sub-items">${item.children.map(child=>`${child[2]?`<span class="dn-sub-label">${child[2]}</span>`:''}<a class="dn-sub-link ${subActive(child[1],page,view)?'active':''}" href="${workspaceUrl(child[1],{demo:true})}" ${subActive(child[1],page,view)?'aria-current="page"':''}><span>${child[0]}</span></a>`).join('')}</div></div>`).join('')}</div></section>`).join('<span class="dn-group-sep" aria-hidden="true"></span>')}</nav>
      <footer class="dn-footer"><details class="dn-workspace-menu"><summary aria-label="切换工作空间与管理设置"><span class="dn-workspace-icon">${navIcon('workspace')}</span><span class="dn-workspace-copy"><b>${workbench==='project'?'督办知识工程':'企业本体'}</b><small>${scopeLabel}</small></span><i>${navIcon('chevron')}</i></summary>
        <div class="dn-workspace-panel">
          <div class="dn-workspace-heading">工作空间</div>
          <div class="dn-workbench-switch" role="group" aria-label="切换工作台"><a href="${workspaceUrl('ontology-definition-library.html',{workbench:'project',scope:'project',change:false,demo:true})}" ${workbench==='project'?'aria-current="true"':''}>项目构建</a><a href="${workspaceUrl('ontology-definition-library.html',{workbench:'shared',scope:'domain',change:false,demo:true})}" ${workbench==='shared'?'aria-current="true"':''}>企业本体</a></div>
          ${workbench==='shared'?`<div class="dn-scope-switch"><a href="${workspaceUrl('ontology-definition-library.html',{workbench:'shared',scope:'domain',change:false,demo:true})}" ${assetScope==='domain'?'aria-current="true"':''}>领域包</a><a href="${workspaceUrl('ontology-definition-library.html',{workbench:'shared',scope:'enterprise',change:false,demo:true})}" ${assetScope==='enterprise'?'aria-current="true"':''}>企业公共</a></div>`:''}
          <div class="dn-workspace-settings"><div class="dn-workspace-heading">${navIcon('settings')}管理与设置</div><a href="${workspaceUrl('groups.html',{demo:true})}">分组管理</a><a href="${workspaceUrl('permission-governance.html',{demo:true})}">权限与维护范围</a><a href="${workspaceUrl('ai-foundation.html')}">模型与连接配置</a><a href="index.html">设计与页面目录</a></div>
          <small class="dn-workspace-demo">HTML 交互示例 · 本地数据</small>
        </div>
      </details></footer>
      <button class="dn-global-collapse" id="dnGlobalCollapse" type="button" aria-label="收起导航" aria-expanded="true" title="收起导航">${navIcon('chevron')}</button>`;
    document.body.prepend(nav);
    if([...document.body.classList].some(name=>name.includes('context-pending'))) nav.style.setProperty('display','none','important');
    document.body.classList.add('dintal-nav-ready');
    injectDefinitionReturn(page);
    installWorkspace(page);
    installProductivity(page);
    installCompactHelp();
    try{localStorage.setItem(workspaceKey,JSON.stringify({workbench,scope:assetScope}))}catch(_){}
    let globalCollapsed=false;
    try{globalCollapsed=localStorage.getItem('dintal-global-nav-collapsed')==='1'}catch(_){}
    document.body.classList.toggle('dintal-nav-collapsed',globalCollapsed);
    const globalCollapse=document.getElementById('dnGlobalCollapse');
    const updateCollapse=()=>{const label=globalCollapsed?'展开导航':'收起导航';globalCollapse.setAttribute('aria-label',label);globalCollapse.title=label;globalCollapse.setAttribute('aria-expanded',String(!globalCollapsed))};
    globalCollapse.addEventListener('click',()=>{
      globalCollapsed=!globalCollapsed;
      document.body.classList.toggle('dintal-nav-collapsed',globalCollapsed);
      updateCollapse();
      try{localStorage.setItem('dintal-global-nav-collapsed',globalCollapsed?'1':'0')}catch(_){}
    });
    updateCollapse();
    const workspaceMenu=nav.querySelector('.dn-workspace-menu');
    document.addEventListener('click',event=>{if(workspaceMenu.open&&!workspaceMenu.contains(event.target))workspaceMenu.open=false});
    workspaceMenu.addEventListener('keydown',event=>{if(event.key==='Escape'){workspaceMenu.open=false;workspaceMenu.querySelector('summary').focus()}});
    const compactNavigation=window.matchMedia?.('(max-width:760px)');
    syncOpenNavItemState(nav,compactNavigation?.matches?'':(active||readOpenNavItem()));
    compactNavigation?.addEventListener('change',event=>syncOpenNavItemState(nav,event.matches?'':(active||readOpenNavItem())));
    document.addEventListener('click',event=>{if(compactNavigation?.matches&&!nav.contains(event.target))syncOpenNavItemState(nav,'')});
    document.addEventListener('keydown',event=>{if(event.key==='Escape'&&compactNavigation?.matches){const toggle=nav.querySelector('.dn-nav-item.open [data-nav-toggle]');syncOpenNavItemState(nav,'');toggle?.focus()}});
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
    const refreshSubNavigation=()=>{
      const currentView=new URL(location.href).searchParams.get('view')||'';
      document.querySelectorAll('.dn-sub-link').forEach(link=>{const selected=subActive(link.getAttribute('href'),page,currentView);link.classList.toggle('active',selected);if(selected)link.setAttribute('aria-current','page');else link.removeAttribute('aria-current')});
    };
    window.addEventListener('hashchange',refreshSubNavigation);
    window.addEventListener('cognitive:routechange',refreshSubNavigation);
    if(active==='governance'||active==='ontology'){
      const embedded=document.querySelector('.kc-side');
      if(embedded) embedded.remove();
      document.querySelector('.kc-layout')?.classList.add('shared-side');
    }
    const trigger=document.getElementById('dnProductTrigger');
    const menu=document.getElementById('dnProductMenu');
    trigger.addEventListener('click',event=>{event.stopPropagation();menu.hidden=!menu.hidden;trigger.setAttribute('aria-expanded',String(!menu.hidden))});
    document.addEventListener('click',event=>{if(!menu.hidden&&!menu.contains(event.target)){menu.hidden=true;trigger.setAttribute('aria-expanded','false')}});
    document.addEventListener('keydown',event=>{if(event.key==='Escape'){menu.hidden=true;trigger.setAttribute('aria-expanded','false')}});

  }
  if(document.readyState==='loading') document.addEventListener('DOMContentLoaded',boot,{once:true}); else boot();
})();
