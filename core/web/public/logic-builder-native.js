/* Preserve the original node editors and connect the studio to scoped Logic drafts. */
(() => {
  if(q.get('native')!=='logic')return;
  const copy=value=>JSON.parse(JSON.stringify(value)),sessionKey=q.get('logic_session');
  let context,asset,baseline='',pending=false,runVersion=0,machineAssertions=[];
  try{
    context=JSON.parse(sessionStorage.getItem(sessionKey)||'null');
    if(!context?.asset||!context.storageKey?.startsWith('cognitive-logic-workbench-v1:'))throw Error();
    asset=copy(context.asset);
    if(asset.local&&!asset.serverSaved){const saved=read(context.storageKey).find(item=>item.id===asset.id);if(saved)asset=saved;}
  }catch{
    initializeDraft();render();document.querySelector('.workspace').inert=true;
    document.getElementById('statusNote').textContent='编辑上下文已失效，请返回 Logic 目录重新打开。';
    document.querySelectorAll('.topbar button').forEach(button=>button.disabled=true);return;
  }
  const editable=()=>asset.local&&!context.readOnly;
  // The standalone editor has no Vue auth store. Reuse the auth package's
  // existing same-origin Bearer cookie; the server still verifies the token.
  function nativeRequest(path,options={}){
    const headers=new Headers(options.headers);
    const cookie=document.cookie.split(';').map(value=>value.trim()).find(value=>value.startsWith('Authorization='));
    if(cookie){try{const bearer=decodeURIComponent(cookie.slice('Authorization='.length));if(/^Bearer\s+\S+$/i.test(bearer))headers.set('Authorization',bearer);}catch{/* Invalid cookie is not an identity. */}}
    return fetch(path,{...options,headers});
  }
  const lines=value=>value.split('\n').map(line=>line.trim()).filter(Boolean);
  const fingerprint=value=>JSON.stringify(value,(key,item)=>key==='collapsed'?undefined:item);
  const snapshot=()=>({...copy(asset),name:document.getElementById('logicName').value,intent:currentIntent(),inputs:copy(inputs),output:copy(functionOutput),outputType:functionOutput.type,
    blockGraph:{...copy(asset.blockGraph||{}),mode:'aip-logic-function',blocks:copy(blocks),output:copy(functionOutput),contract_constraints:{...copy(asset.blockGraph?.contract_constraints||{}),intent:currentIntent(),prohibitions:copy(asset.prohibitions||[]),required_evidence:copy(asset.evidence||[]),review_when:copy(asset.reviewWhen||[]),boundaries:copy(asset.boundaries||[]),machine_assertions:copy(machineAssertions)}},
    testCases:copy(bulkCases),evalSuite:copy(evalSuite)});
  const changed=()=>editable()&&fingerprint(snapshot())!==baseline;
  const saveButton=document.querySelector('[onclick="saveImplementation()"]'),publishButton=document.querySelector('[onclick="publishLogic()"]'),back=document.querySelector('.topbar a');
  const returnUrl=new URL(context.returnUrl,location.href);
  back.href=returnUrl.origin===location.origin?returnUrl.href:'business-map-logic.html';
  back.addEventListener('click',event=>{if(changed()&&!window.confirm('有未保存的 Logic 修改。放弃修改并离开？'))event.preventDefault();});
  window.addEventListener('beforeunload',event=>{if(changed()){event.preventDefault();event.returnValue='';}});
  document.documentElement.classList.add('logic-studio');
  const workspace=document.querySelector('.workspace'),signature=document.querySelector('.sig-bar'),workbench=document.getElementById('workbench');
  signature.id='studioContract';
  signature.insertAdjacentHTML('afterbegin','<div class="studio-eyebrow">ONTOLOGY / LOGIC BUILDER</div>');
  document.getElementById('logicName').placeholder='未命名 Logic';
  document.querySelector('.topbar .title').textContent='Logic Builder';
  document.querySelector('.topbar .app-icon').textContent='L';
  const signatureWrap=document.createElement('div');signatureWrap.className='studio-signature';
  document.getElementById('sigLine').before(signatureWrap);signatureWrap.append(document.getElementById('sigLine'));
  signatureWrap.insertAdjacentHTML('beforeend','<button type="button" class="studio-copy" aria-label="复制 I/O 签名">复制签名</button>');
  document.querySelector('.sig-meta').after(document.querySelector('.sig-intent'),signatureWrap);
  document.querySelector('.topbar').insertAdjacentHTML('afterend',`<div class="studio-toolbar"><nav class="studio-sections" aria-label="Logic 工作区"><button type="button" data-studio-section="contract">契约与边界</button><button type="button" data-studio-section="pipeline" aria-current="true">流水线</button><button type="button" data-studio-section="evidence">测试与追溯</button></nav><div class="studio-context"><code id="studioScope"></code><button type="button" class="studio-panel-toggle" aria-controls="workbench" aria-expanded="false">打开测试台</button></div></div>`);
  signature.insertAdjacentHTML('afterend',`<details class="studio-boundaries" id="studioBoundaries"><summary><svg width="17" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M12 3 4 6v6c0 5 8 9 8 9s8-4 8-9V6Z"/><path d="m9 12 2 2 4-4"/></svg><span>判断边界</span><small id="studioBoundaryCount">尚未声明</small></summary><div class="studio-boundary-grid"><section class="studio-boundary-column"><h3>自然语言约束</h3><p>声明业务底线；写入 Prompt 后仍需验证模型是否遵守。</p>${[['prohibitions','禁止推理','不能通过哪些方式得出结论'],['evidence','必备证据','每条结论应提供哪些证据'],['reviewWhen','转人工条件','出现哪些情况需要人工复核'],['boundaries','边界与反例','哪些相似情况不适用']].map(([key,label,placeholder])=>`<label class="field">${label}<textarea rows="2" data-guardrail="${key}" aria-label="${label}" placeholder="${placeholder}，每行一条"></textarea></label>`).join('')}</section><section class="studio-boundary-column"><h3>机器可校验约束</h3><p>保存断言声明及节点 Validator。执行器接通后才能提供实际校验结果。</p><label class="field">断言声明 · 每行一条<textarea id="studioAssertions" rows="5" placeholder="例如：plan.can_auto_submit === false" aria-label="机器断言声明"></textarea></label><span class="studio-unbound">未接入断言执行器</span><div class="studio-validator-list" id="studioValidators"></div></section></div></details>`);
  // Move the existing cards together; their editors and data bindings stay intact.
  const pipeline=document.createElement('section');pipeline.className='studio-pipeline';pipeline.setAttribute('aria-label','Logic 线性流水线');
  const inputCard=workspace.querySelector('.function-card');inputCard.before(pipeline);
  pipeline.append(inputCard,document.getElementById('initialAdd'),document.getElementById('templates'),document.getElementById('blocks'),workspace.querySelector('.output-card'));
  document.querySelector('.studio-panel-toggle').insertAdjacentHTML('beforebegin','<button type="button" class="studio-template-toggle" aria-haspopup="menu" aria-controls="studioFlowMenu" aria-expanded="false">模板与工具 <span aria-hidden="true">⌄</span></button>');
  const flowMenu=document.createElement('div');flowMenu.id='studioFlowMenu';flowMenu.className='studio-flow-menu';flowMenu.setAttribute('popover','auto');flowMenu.setAttribute('role','menu');document.body.append(flowMenu);
  let insertTarget=null,menuTrigger=null;
  const nodeKinds=[['object_set_count','Σ','对象集计数','按固定版本统计成员'],['expression','ƒ','Expression','受限表达式'],['logic','L','调用 Logic','固定版本与参数映射'],['llm','LLM','Use LLM','模型推理'],['search','S','Semantic','知识检索'],['conditional','IF','Conditional','条件分支'],['loop','↻','Loop','集合循环']];
  const originalMakeBlock=makeBlock,originalRenderBlock=renderBlock,originalBlockLabel=blockLabel;
  blockLabel=function(kind){if(kind==='object_set_count')return '对象集计数';return kind==='expression'?'Expression':kind==='logic'?'调用 Logic':originalBlockLabel(kind);};
  makeBlock=function(kind){if(kind==='object_set_count')return {id:uid('b'),kind,description:'',collapsed:false,outputName:'member_count',outputType:'Number',setId:'',setRevision:1};if(kind==='expression'||kind==='logic')return {id:uid('b'),kind,description:'',collapsed:false,outputName:kind==='logic'?'logic_result':'expression_result',outputType:'Number',expression:'',logicRef:'',version:'',argumentsJSON:'{}'};return originalMakeBlock(kind);};
  renderBlock=function(b,index){
    if(!['expression','logic','object_set_count'].includes(b.kind))return originalRenderBlock(b,index);
    const field=(key,label,value,rows=1)=>`<label class="field">${label}${rows>1?`<textarea rows="${rows}" aria-label="${label}" oninput="updateBlock('${b.id}','${key}',this.value)">${esc(value)}</textarea>`:`<input aria-label="${label}" value="${esc(value)}" oninput="updateBlock('${b.id}','${key}',this.value)">`}</label>`;
    const body=b.kind==='object_set_count'?field('setId','对象集 ID',b.setId||'')+`<label class="field">对象集版本<input type="number" min="1" step="1" value="${esc(String(b.setRevision||1))}" oninput="updateBlock('${b.id}','setRevision',Number(this.value))"></label><p class="hint">从对象集工作台复制已保存的 ID 和版本。按运行者权限读取全部命中数。</p>`:b.kind==='expression'?field('expression','表达式',b.expression||'',4):field('logicRef','Logic 标识',b.logicRef||'')+field('version','调用版本',b.version||'')+field('argumentsJSON','参数映射 JSON',b.argumentsJSON??JSON.stringify(b.arguments||{},null,2),4)+'<p class="hint">键为被调用 Logic 的输入名，值为当前作用域中的表达式。固定版本不会随生效版本自动变化。</p>';
    return `<article class="block compact">${header(b,index)}${b.collapsed?'':`<div class="block-body">${body}<label class="field">输出变量<input aria-label="节点输出变量" value="${esc(b.outputName)}" oninput="updateOutputName('${b.id}',this.value)"></label>${field('outputType','节点输出类型',b.outputType)}</div>`}</article>`;
  };
  const menuItem=(action,icon,label,detail)=>`<button type="button" role="menuitem" data-flow-action="${action}"><i aria-hidden="true">${icon}</i><span><b>${label}</b><small>${detail}</small></span></button>`;
  function closeFlowMenu(){if(flowMenu.matches(':popover-open'))flowMenu.hidePopover();}
  function openFlowMenu(trigger,target){
    if(!editable())return;
    closeFlowMenu();insertTarget=target;menuTrigger=trigger;
    flowMenu.setAttribute('aria-label',target?'添加步骤':'模板与工具');
    flowMenu.innerHTML=target?'<div class="studio-menu-label">添加步骤</div>'+nodeKinds.map(([kind,icon,label,detail])=>menuItem(kind,icon,label,detail)).join(''):'<div class="studio-menu-label">流程模板 · 替换当前流程</div>'+menuItem('rag','R','RAG','检索增强生成')+menuItem('entity','E','Entity Extraction','实体提取')+'<hr>'+menuItem('clear','⌫','清空步骤','保留输入契约');
    flowMenu.showPopover();trigger.setAttribute('aria-expanded','true');
    const rect=trigger.getBoundingClientRect(),height=flowMenu.offsetHeight;
    flowMenu.style.left=Math.max(8,Math.min(rect.left,innerWidth-flowMenu.offsetWidth-8))+'px';
    flowMenu.style.top=Math.max(8,rect.bottom+height+8<=innerHeight?rect.bottom+6:rect.top-height-6)+'px';
    flowMenu.querySelector('button').focus({preventScroll:true});
  }
  flowMenu.addEventListener('toggle',()=>{if(!flowMenu.matches(':popover-open'))menuTrigger?.setAttribute('aria-expanded','false');});
  flowMenu.addEventListener('keydown',event=>{
    const items=[...flowMenu.querySelectorAll('button')],index=items.indexOf(document.activeElement);
    if(['ArrowDown','ArrowUp','Home','End'].includes(event.key)){event.preventDefault();items[event.key==='Home'?0:event.key==='End'?items.length-1:(index+(event.key==='ArrowDown'?1:-1)+items.length)%items.length].focus();}
    if(event.key==='Escape'){event.preventDefault();closeFlowMenu();menuTrigger?.focus({preventScroll:true});}
    if(event.key==='Tab')closeFlowMenu();
  });
  flowMenu.addEventListener('click',event=>{
    const action=event.target.closest('[data-flow-action]')?.dataset.flowAction;if(!action||!editable())return;
    const target=insertTarget;closeFlowMenu();
    if(target){
      const valid=target.container==='root'||(()=>{const split=target.container.lastIndexOf(':'),block=findBlock(target.container.slice(0,split)),branch=target.container.slice(split+1);return block&&(block.kind==='conditional'&&['then','else'].includes(branch)||block.kind==='loop'&&branch==='body');})();
      if(!valid||!nodeKinds.some(([kind])=>kind===action))return;
      const list=resolveContainer(target.container);if(target.index<0||target.index>list.length)return;
      list.splice(target.index,0,makeBlock(action));render();
      const next=[...pipeline.querySelectorAll('[data-insert-container]')].find(button=>button.dataset.insertContainer===target.container&&Number(button.dataset.insertIndex)===target.index+1);next?.focus({preventScroll:true});toast('已插入 '+blockLabel(action));
    }else{
      if(blocks.length&&!confirm(action==='clear'?'清空当前所有步骤？输入契约会保留。':'使用模板替换当前步骤与输出配置？'))return;
      if(action==='rag')loadRagTemplate();else if(action==='entity')loadEntityTemplate();else if(action==='clear')clearBlocks();
      menuTrigger?.focus({preventScroll:true});
    }
  });
  document.querySelector('.studio-template-toggle').addEventListener('click',event=>openFlowMenu(event.currentTarget,null));
  pipeline.addEventListener('click',event=>{const trigger=event.target.closest('[data-insert-container]');if(trigger)openFlowMenu(trigger,{container:trigger.dataset.insertContainer,index:Number(trigger.dataset.insertIndex)});});
  const insertionSlot=(container,index,variable='')=>`<div class="studio-insert-slot"><button type="button" class="studio-insert" data-insert-container="${esc(container)}" data-insert-index="${index}" aria-label="在第 ${index+1} 个位置添加步骤" aria-haspopup="menu" aria-controls="studioFlowMenu" aria-expanded="false" title="添加步骤">＋</button>${variable?`<span class="flow-var">/${esc(variable)}</span>`:''}</div>`;
  addBar=function(container='root'){return insertionSlot(container,resolveContainer(container).length);};
  renderList=function(arr,container,firstVar){return arr.map((block,index)=>insertionSlot(container,index,index?arr[index-1].outputName:firstVar)+renderBlock(block,index)).join('')+insertionSlot(container,arr.length,arr.length?arr.at(-1).outputName:firstVar);};
  document.querySelector('#workbench .panel>.panel-head').insertAdjacentHTML('beforeend','<button type="button" class="studio-close" aria-label="收起测试台" title="收起测试台">×</button>');
  workbench.insertAdjacentHTML('afterbegin','<div class="studio-resizer" role="separator" aria-label="调整测试台宽度" aria-orientation="vertical" tabindex="0" aria-valuemin="320" aria-valuemax="560" aria-valuenow="392"></div>');
  const publishDialog=document.createElement('dialog');publishDialog.className='studio-publish';publishDialog.setAttribute('aria-labelledby','studioPublishTitle');
  publishDialog.innerHTML='<header><h2 id="studioPublishTitle">发布检查</h2><button type="button" class="studio-close" data-close-publish aria-label="关闭发布检查">×</button></header><div class="studio-publish-body" id="studioPublishBody"></div><footer><button type="button" class="btn" data-close-publish>返回编辑</button><button type="button" class="btn primary" id="studioSaveDraft">保存草稿</button></footer>';
  document.body.append(publishDialog);
  publishDialog.querySelectorAll('[data-close-publish]').forEach(button=>button.addEventListener('click',()=>publishDialog.close()));
  publishDialog.querySelector('#studioSaveDraft').addEventListener('click',async()=>{await saveImplementation();if(!changed())publishDialog.close();});
  publishDialog.addEventListener('click',event=>{if(event.target===publishDialog){const rect=publishDialog.getBoundingClientRect();if(event.clientX<rect.left||event.clientX>rect.right||event.clientY<rect.top||event.clientY>rect.bottom)publishDialog.close();}});
  document.querySelector('.studio-copy').addEventListener('click',async()=>{
    try{await navigator.clipboard.writeText(document.getElementById('sigLine').textContent);toast('已复制 I/O 签名');}catch{toast('无法访问剪贴板，请选择签名文字复制。');}
  });
  document.querySelector('.studio-panel-toggle').addEventListener('click',()=>activeView?collapseWorkbench():openWorkbenchView('preview'));
  document.querySelector('.studio-close[aria-label="收起测试台"]').addEventListener('click',()=>collapseWorkbench());
  document.querySelectorAll('[data-studio-section]').forEach(button=>button.addEventListener('click',()=>{
    document.querySelectorAll('[data-studio-section]').forEach(tab=>tab.setAttribute('aria-current',String(tab===button)));
    if(button.dataset.studioSection==='evidence'){openWorkbenchView('preview');return;}
    const target=button.dataset.studioSection==='contract'?signature:document.getElementById('blocks').childElementCount?document.getElementById('blocks'):workspace.querySelector('.function-card');
    target.scrollIntoView({behavior:matchMedia('(prefers-reduced-motion: reduce)').matches?'instant':'smooth',block:'start'});
  }));
  document.querySelectorAll('[data-guardrail]').forEach(field=>field.addEventListener('input',()=>{
    if(!editable())return;asset[field.dataset.guardrail]=lines(field.value);renderStatus();
  }));
  document.getElementById('studioAssertions').addEventListener('input',event=>{if(editable()){machineAssertions=lines(event.target.value);renderStatus();}});
  const resizer=document.querySelector('.studio-resizer');
  function resizePanel(width){const limit=Math.min(560,Math.max(320,innerWidth-(document.body.classList.contains('native-app-shell')?0:parseFloat(getComputedStyle(document.body).getPropertyValue('--dintal-global-nav-width'))||176)-620));const next=Math.round(Math.max(320,Math.min(limit,width)));document.documentElement.style.setProperty('--studio-panel-width',next+'px');resizer.setAttribute('aria-valuemax',String(limit));resizer.setAttribute('aria-valuenow',String(next));}
  resizer.addEventListener('pointerdown',event=>{resizer.setPointerCapture(event.pointerId);event.preventDefault();});
  resizer.addEventListener('pointermove',event=>{if(resizer.hasPointerCapture(event.pointerId))resizePanel(innerWidth-event.clientX);});
  resizer.addEventListener('pointerup',event=>{if(resizer.hasPointerCapture(event.pointerId))resizer.releasePointerCapture(event.pointerId);});
  resizer.addEventListener('keydown',event=>{if(!['ArrowLeft','ArrowRight'].includes(event.key))return;event.preventDefault();resizePanel(Number(resizer.getAttribute('aria-valuenow'))+(event.key==='ArrowLeft'?16:-16));});
  window.addEventListener('resize',()=>resizePanel(Number(resizer.getAttribute('aria-valuenow'))));
  const alignWorkbench=()=>{workbench.style.top=Math.max(0,document.querySelector('.studio-toolbar').getBoundingClientRect().bottom)+'px';};
  new ResizeObserver(alignWorkbench).observe(document.querySelector('.page'));
  window.addEventListener('scroll',alignWorkbench,{passive:true});
  const originalHeader=header;
  header=function(block,index){
    const name=block.description||({llm:'模型推理',search:'知识检索',ontology:'本体对象查询',conditional:'条件分支',loop:'集合循环'})[block.kind]||blockLabel(block.kind);
    const issues=blockValidation(block);
    const summary=block.kind==='llm'?block.taskPrompt:block.kind==='search'?['/'+(block.querySource||'…'),block.scope||'未选择知识范围','Top K '+block.topK].join(' · '):block.kind==='conditional'?['/'+(block.when?.variable||'…'),block.when?.operator,block.when?.value].join(' '):block.kind==='loop'?'/'+(block.over||'…')+' → /'+(block.collectFrom||'…'):block.release||'';
    return originalHeader(block,index).replace('<span class="spacer">',`<span class="studio-node-name" title="${esc(name)}">${esc(name)}</span><span class="spacer">`)+(block.collapsed&&summary?`<div class="studio-node-preview">${esc(String(summary).slice(0,200))}</div>`:'')+(issues.length?`<details class="studio-node-issues"><summary>${issues.length} 项配置待补齐</summary><ul>${issues.map(issue=>`<li>${esc(issue)}</li>`).join('')}</ul></details>`:'');
  };
  const originalLlm=renderLlm;
  renderLlm=function(block,index){return originalLlm(block,index).replaceAll('<span class="validator">✓ ','<span class="validator" title="已声明，尚未执行">');};
  function preserveScopes(items){
    const preserve=scope=>{
      const type=scope.type||scope.objectType;if(!type)return;
      const meta=Object.hasOwn(KOS_OBJECTS,type)?KOS_OBJECTS[type]:{label:type,properties:[],links:[]};
      for(const key of scope.properties||[])if(!meta.properties.some(([name])=>name===key))meta.properties.push([key,key]);
      for(const key of scope.relations||[])if(!meta.links.includes(key))meta.links.push(key);
      Object.defineProperty(KOS_OBJECTS,type,{value:meta,writable:true,enumerable:true,configurable:true});
    };
    for(const block of items){if(block.kind==='ontology')(block.objects||[block]).forEach(preserve);for(const tool of block.tools||[])if(tool.kind==='oag')(tool.objects||[tool]).forEach(preserve);for(const [,children]of childArrays(block))preserveScopes(children);}
  }
  function loadAsset(){
    logicRef=asset.id;logicPath='/'+context.scope+'/'+(context.workspace||'Logic');revision=1;
    previewResult=null;debugRuns=[];previewValues={};workbench.classList.remove('debugging');
    const constraints=asset.blockGraph?.contract_constraints||{};
    machineAssertions=copy(constraints.machine_assertions||[]);
    for(const [key,stored]of [['prohibitions','prohibitions'],['evidence','required_evidence'],['reviewWhen','review_when'],['boundaries','boundaries']]){
      if(!asset[key]?.length&&constraints[stored]?.length)asset[key]=copy(constraints[stored]);
      document.querySelector(`[data-guardrail="${key}"]`).value=(asset[key]||[]).join('\n');
    }
    document.getElementById('studioAssertions').value=machineAssertions.join('\n');
    document.getElementById('logicRef').textContent=logicRef;document.getElementById('locationRef').textContent=logicPath;
    document.getElementById('logicName').value=asset.name||'';setIntent(asset.intent||'');
    inputs=(asset.inputs||[]).map(port=>({...copy(port),id:port.id||uid('in')}));
    functionOutput={name:'result',type:asset.outputType||'String',description:'',...copy(asset.output||{}),source:asset.blockGraph?.output?.source||asset.output?.source||''};
    if(asset.blockGraph?.blocks){preserveScopes(asset.blockGraph.blocks);blocks=copy(asset.blockGraph.blocks).map(normalizeBlock);}
    else if(asset.aiTemplate==='futian-routing'){loadFutianTemplate(false);}
    else blocks=(asset.pipeline||[]).map((step,i)=>step.kind==='rag'?{...newAux('search'),scope:step.ref||'',outputName:'evidence_'+i}:step.kind==='llm'?{...newLlm(),model:step.ref||'',taskPrompt:(step.prompt||'')+(asset.pipeline.slice(0,i).some(s=>s.kind==='rag')?'\n证据：/evidence_'+asset.pipeline.findLastIndex((s,index)=>index<i&&s.kind==='rag'):''),outputName:'decision_'+i,outputType:asset.outputType}:copy(step));
    if(!functionOutput.source&&blocks.length)functionOutput.source=blocks.at(-1).outputName;
    for(const port of [...inputs,functionOutput])if(port.type&&!TYPES.includes(port.type))TYPES.push(port.type);
    document.getElementById('outputType').innerHTML=typeOptions(functionOutput.type);
    bulkCases=copy(asset.testCases||[]);evalSuite=copy(asset.evalSuite||null);
    blocks.forEach(block=>block.collapsed=false);
    render();baseline=fingerprint(snapshot());applyAccess();
  }
  function applyAccess(){
    const locked=!editable();
    for(const select of document.querySelectorAll('select[onchange*="updateBlock"]')){
      const block=findBlock(select.getAttribute('onchange').match(/updateBlock\('([^']+)'/)?.[1]);
      if(!block||!select.getAttribute('onchange').includes("'model'"))continue;
      if(![...select.options].some(option=>option.value===(block.model||'')))select.add(new Option(block.model||'选择模型配置（尚未绑定）',block.model||''));
      select.value=block.model||'';
    }
    for(const el of document.querySelectorAll('.workspace input,.workspace textarea,.workspace select,.workspace button')){
      const action=el.getAttribute('onclick')||'',navigation=el.classList.contains('studio-copy')||/^(toggleBlock|closePathFocus)\(/.test(action)||action.startsWith('definePath(')&&el.classList.contains('active');
      if(!navigation)el.disabled=locked;
    }
    document.querySelectorAll('#oagModal input,#oagModal select,#oagModal button').forEach(el=>{if(!el.getAttribute('onclick')?.startsWith('closeOagDialog'))el.disabled=locked;});
    document.querySelector('.studio-template-toggle').disabled=locked;
    saveButton.disabled=locked||saving;publishButton.disabled=false;
    publishButton.textContent=context.readOnly?'进入变更模式':asset.local?'发布':'创建新版本';
    document.getElementById('savedState').textContent=locked?'● 注册版本 · 只读':changed()?'● 有未保存修改':asset.serverSaved?'● 服务端草稿':'● 未保存 / 待导入';
  }
  const originalRender=render,originalWorkbench=renderWorkbench,originalSetWorkbenchOpen=setWorkbenchOpen;
  render=function(){originalRender();applyAccess();};
  renderBlocks=function(){closeFlowMenu();document.getElementById('initialAdd').innerHTML=blocks.length?'':addBar();document.getElementById('templates').replaceChildren();document.getElementById('blocks').innerHTML=blocks.length?renderList(blocks,'root',inputs[0]?.name||'input'):'';applyAccess();};
  renderStatus=function(){
    renderSignature();
    const issues=validation(),count=['prohibitions','evidence','reviewWhen','boundaries'].reduce((sum,key)=>sum+(asset[key]||[]).length,0);
    document.getElementById('revisionLabel').textContent=(asset.local?'草稿':'注册版本')+' · '+(asset.version?'v'+asset.version:'版本未声明');
    document.getElementById('intentState').textContent=currentIntent()?'Intent 已填写':'Intent 未填写';
    document.getElementById('intentState').className='intent-pill';
    document.getElementById('studioScope').textContent=({domain:'领域',enterprise:'企业',project:'项目'})[context.scope]+' / '+(context.workspace||'当前工作空间');
    document.getElementById('studioBoundaryCount').textContent=count+' 条业务声明 · '+machineAssertions.length+' 条断言';
    const validators=[...new Set(flattenBlocks().flatMap(block=>block.validators||[]))];
    document.getElementById('studioValidators').innerHTML=validators.length?'<span>节点声明</span>'+validators.map(value=>`<span>${esc(value)}</span>`).join(''):'<span>尚未声明节点 Validator</span>';
    const status=document.getElementById('statusNote');status.className='status-note'+(issues.length?'':' good');
    status.textContent=issues.length?'配置待补齐：'+issues.join('；'):'本地配置检查完成。类型引用、权限、运行结果及发布仍需服务端验证。';
    applyAccess();
  };
  setWorkbenchOpen=function(open){originalSetWorkbenchOpen(open);const toggle=document.querySelector('.studio-panel-toggle');toggle.textContent=open?'收起测试台':'打开测试台';toggle.setAttribute('aria-expanded',String(open));};
  switchView=function(view){openWorkbenchView(view);};
  renderWorkbench=function(){
    originalWorkbench();
    const versionPanel=document.querySelector('[data-logic-version-panel]');
    if(versionPanel)window.CognitiveLogicWorkbench.mountVersions(versionPanel,{id:asset.id,revision:()=>asset.serverRevision||0,isDirty:changed,readOnly:!!context.readOnly,request:async(path,options={})=>{
      const response=await nativeRequest(path,{...options,headers:{Accept:'application/json',...(options.body?{'Content-Type':'application/json'}:{})}});
      if(!response.ok){const error=Error('请求失败 ('+response.status+') · '+(await response.text()).slice(0,260));error.status=response.status;throw error;}return response.json();
    }});
    const descriptions={config:'检查当前配置；类型注册与权限仍需服务端验证。',preview:asset.local||asset.fixture?'本地实现尚未绑定运行服务；输入可用于后续测试。':'试跑已注册版本；显示服务实际响应。',bulk:'保留用例配置，批量执行尚未接入。',evals:'保留评测配置，生成与执行尚未接入。',runs:'本次会话中的实际服务响应。',versions:'查看当前版本与本地草稿来源。',usage:'展示服务已提供的实际用量信息。'};
    if(activeView)document.getElementById('panelSubtitle').textContent=descriptions[activeView];
  };
  let saving=false;
  saveImplementation=async function(){
    if(!editable()||saving)return;
    const next=snapshot();
    if(!next.name.trim()){toast('请填写 Logic 名称，其余配置可稍后补充。');return;}
    if(context.fixture){toast('示例模式不写入服务端，请从真实资产库创建。');return;}
    const submitted=fingerprint(next);saving=true;saveButton.disabled=true;
    try{
      const response=await nativeRequest('/api/cognitive/logic-assets/drafts/'+encodeURIComponent(next.id),{method:'PUT',headers:{Accept:'application/json','Content-Type':'application/json'},body:JSON.stringify(window.CognitiveLogicWorkbench.toAsset(next,context.workspace||''))});
      if(!response.ok)throw Error('服务端保存失败 ('+response.status+')，请保留修改后重试');
      const saved=window.CognitiveLogicWorkbench.fromAsset(await response.json()),unchanged=fingerprint(snapshot())===submitted;
      asset={...snapshot(),serverSaved:true,serverRevision:saved.serverRevision,sourceProject:saved.sourceProject};context.asset=asset;
      if(unchanged)baseline=fingerprint(snapshot());
      try{sessionStorage.setItem(sessionKey,JSON.stringify(context));}catch{toast('服务端已保存；会话缓存不可用，请从目录重新打开。');}
      applyAccess();document.getElementById('savedState').textContent=unchanged?'✓ 已保存 · 服务端草稿':'● 快照已保存，仍有后续修改';toast('已保存服务端草稿，尚未生效；旧浏览器副本保留');
    }catch(error){toast(error.message||'保存失败：请保留当前页面后重试。');}
    finally{saving=false;applyAccess();}
  };
  publishLogic=function(){
    if(context.readOnly){context.readOnly=false;sessionStorage.setItem(sessionKey,JSON.stringify(context));const url=new URL(location.href);url.searchParams.set('ux_mode','change');history.replaceState(null,'',url);render();return;}
    if(!asset.local){
      const parent={id:asset.id,version:asset.version},version=/^(\d+)\.(\d+)\.(\d+)$/.exec(asset.version||'');
      asset={...snapshot(),id:asset.id.split('~')[0]+'~'+crypto.randomUUID().slice(0,8),parent,version:version?`${version[1]}.${Number(version[2])+1}.0`:'0.1.0',local:true,fixture:false,publication:'draft',serverRevision:0,serverSaved:false};
      context.asset=asset;sessionStorage.setItem(sessionKey,JSON.stringify(context));const url=new URL(location.href);url.searchParams.set('logic_ref',asset.id);history.replaceState(null,'',url);loadAsset();baseline='';applyAccess();return;
    }
    const issues=validation();
    document.getElementById('studioPublishBody').innerHTML=`<p>发布后应形成不可变版本。当前发布服务尚未接入，可先保存本地草稿。</p><ul><li>Intent：${currentIntent()?'已填写':'待填写'}</li><li>本地配置：${issues.length?issues.length+' 项待补齐':'检查完成'}</li><li>类型与依赖引用：尚未进行服务端验证</li><li>机器断言：${machineAssertions.length} 条声明，执行器未接入</li><li>流水线测试与 Evals：尚未执行</li><li>影响分析：尚未查询依赖</li></ul>${issues.length?`<details><summary>查看配置待办</summary><ul>${issues.map(issue=>`<li>${esc(issue)}</li>`).join('')}</ul></details>`:''}<p class="studio-unbound">发布服务未接入 · 尚未发布</p>`;
    publishDialog.showModal();
  };
  // Keep all native workbench views, but do not restore the prototype's fixed successes.
  runSingle=function(){openWorkbenchView('preview');toast('单节点执行尚未接入；可检查配置或试跑已注册 Logic。');};
  runBulk=function(){toast('批量执行服务尚未接入，测试用例仍可保存。');};
  configView=function(){const issues=validation();return`<div class="feedback ${issues.length?'bad':''}"><b>${issues.length?issues.length+' 项配置待补齐':'本地配置检查完成'}</b><br>${issues.length?issues.map(esc).join('<br>'):'已检查当前表单结构；类型引用、权限及运行能力尚需服务端验证。'}</div><label class="field">Logic ref<input value="${esc(logicRef)}" readonly></label><label class="field">判断意图<textarea readonly>${esc(currentIntent())}</textarea></label><div class="feedback">执行权限由服务端校验；当前页面配置不会授予访问权限。</div>`;};
  previewView=function(){
    const status=previewResult?.status,label=({matched:'命中',unmatched:'未命中',review:'转人工复核'})[status]||status||'服务返回';
    return`${inputs.map(port=>`<label class="field">${esc(port.name)}${port.required?' *':''}<span class="hint">${esc(port.type)}${port.description?' · '+esc(port.description):''}</span><input id="preview_${esc(port.id)}" value="${esc(previewValues[port.id]||'')}" aria-label="测试参数 ${esc(port.name)}" placeholder="填写参数值或对象引用" oninput="previewValues['${port.id}']=this.value"></label>`).join('')}${previewResult?`<div class="preview-result" data-status="${esc(status)}"><b>${esc(label)} · 实际服务响应</b><p>${esc(previewResult.text)}</p><div class="hint">本次请求 ${previewResult.ms} ms · 已注册版本 ${esc(asset.version||'未声明')}</div></div>`:`<div class="feedback">${asset.local||asset.fixture?'运行服务未绑定；尚未执行当前流水线。':'尚未试跑当前已注册版本。'}</div>`}<div class="preview-footer"><button class="btn primary" onclick="runPreview()" ${pending?'disabled':''}>${pending?'运行中…':'▶ Preview run'}</button></div>`;
  };
  runPreview=async function(){
    if(pending)return;
    const missing=inputs.filter(port=>port.required&&!String(previewValues[port.id]??'').trim());if(missing.length){toast('请填写：'+missing.map(port=>port.name).join('、'));return;}
    if(asset.local||asset.fixture){toast('当前实现未绑定运行服务，未调用模型。');return;}
    pending=true;previewResult=null;debugRuns=[];workbench.classList.remove('debugging');const serial=++runVersion,start=performance.now();renderWorkbench();
    try{
      const facts=Object.fromEntries(inputs.map(port=>[port.name,previewValues[port.id]||'']));
      const response=await nativeRequest('/api/cognitive/logic/'+encodeURIComponent(asset.id)+'/dry-run',{method:'POST',headers:{Accept:'application/json','Content-Type':'application/json'},body:JSON.stringify({input:asset.sample||'',context:facts})});
      if(!response.ok||!response.headers.get('content-type')?.includes('application/json'))throw Error('运行服务请求失败 ('+response.status+')');
      const result=await response.json();if(serial!==runVersion)return;
      previewResult={status:result.status,text:JSON.stringify(result,null,2),ms:Math.round(performance.now()-start)};
      debugRuns=Array.isArray(result.trace)?copy(result.trace):[];document.getElementById('workbench').classList.toggle('debugging',debugRuns.length>0);toast('已收到运行服务的实际响应');
    }catch(error){toast(error.message);}finally{pending=false;renderWorkbench();}
  };
  renderDebugPanel=function(){
    document.getElementById('debugPanel').classList.toggle('open',debugRuns.length>0);
    document.getElementById('debugBody').innerHTML=debugRuns.length?`<div class="trace-list">${debugRuns.map(stage=>`<div class="trace-row"><b>${esc(stage.stage)} · ${esc(stage.status)}</b><small>${esc(stage.detail||'')}${stage.duration_ms!=null?' · '+esc(stage.duration_ms)+' ms':''}</small>${stage.prompt||stage.raw_output?`<details><summary>Prompt / Raw Output</summary><pre>${esc(stage.prompt||'')}</pre><pre>${esc(stage.raw_output||'')}</pre></details>`:''}</div>`).join('')}</div>`:'<div class="feedback">运行后展示服务实际返回的 Trace。</div>';
  };
  evalsView=function(){return evalSuite?`<div class="feedback"><b>${esc(evalSuite.id)}</b><br>${bulkCases.length} 个用例 · ${esc((evalSuite.metrics||[]).join('、'))}<br>判据：${esc(evalSuite.oracle||'未配置')}<br>评测执行服务尚未接入。</div>`:`<div class="feedback">围绕 Logic Intent 配置测试用例与评测判据。</div><button class="btn" onclick="manualEval()">Set up tests manually →</button><button class="btn" onclick="generateEvals()">查看评测配置</button>`;};
  confirmGeneratedEvals=function(){toast('评测生成服务尚未接入，尚未生成测试用例。');};
  manualEval=function(){if(!editable())return;evalSuite={id:uid('eval'),cases:bulkCases.length,metrics:[],oracle:currentIntent(),intent:currentIntent()};renderWorkbench();};
  versionsView=function(){return '<section data-logic-version-panel></section>';};
  runsView=function(){return previewResult?`<div class="feedback"><b>本次实际服务响应</b><pre>${esc(previewResult.text)}</pre></div>`:'<div class="feedback">暂无本次会话的真实运行记录。</div>';};
  usageView=function(){return`<div class="feedback">本次实际请求耗时：${previewResult?previewResult.ms+' ms':'—'}<br>Token 用量：服务未提供</div>`;};
  document.addEventListener('input',event=>{
    if(event.target.id?.startsWith('preview_')&&previewResult){previewResult=null;debugRuns=[];workbench.classList.remove('debugging');document.querySelector('.preview-result')?.remove();renderDebugPanel();}
    queueMicrotask(applyAccess);
  });
  document.addEventListener('change',()=>queueMicrotask(applyAccess));
  document.addEventListener('click',()=>queueMicrotask(applyAccess));
  loadAsset();
  if(innerWidth>1100)openWorkbenchView('preview');
  requestAnimationFrame(alignWorkbench);
})();
