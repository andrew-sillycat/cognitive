/* Reuse the original block editor inside the unified Logic workbench. */
(() => {
  if(new URLSearchParams(location.search).get('embed')!=='logic')return;
  document.documentElement.classList.add('logic-embedded');
  let config=null,initializing=false,last='',lastIssues=[],disposed=false,lastHeight=0,resizeFrame,selectedId=null;
  const copy=value=>JSON.parse(JSON.stringify(value));
  const original={renderBlocks,renderInputs,renderOutput,renderStatus,renderLlm,addBar,loadRagTemplate,loadEntityTemplate};
  const constraints=()=>({intent:config?.intent||'',prohibitions:config?.prohibitions||[],required_evidence:config?.evidence||[],review_when:config?.reviewWhen||[]});
  const labels={'Function input':'契约输入','Inputs':'输入','Input':'输入','Output':'返回结果','Outputs':'输出','Required':'必填','Optional':'可选','Prompt':'指令','Instructions (System prompt)':'系统指令','Task prompt':'任务输入','Tools':'只读工具','Provide input data':'任务输入','Model':'模型','Prompting strategy':'推理方式','Output type':'返回类型','Structured output mode':'结构化输出','single completion':'单次生成','tool calling':'工具调用','structured output':'结构化输出','prompt only':'提示词约束','schema enforced':'结构校验','Output variable':'输出变量','Function return':'返回契约','Agent':'LLM','fulltext':'全文检索','Query variable':'查询变量','Knowledge scope':'知识版本引用','Retrieval mode':'检索方式','Top K':'返回条数','hybrid':'混合检索','semantic':'语义检索','keyword':'关键词检索','Add tool':'添加工具','＋ Add tool':'＋ 添加工具','＋ Add validator':'＋ 添加校验声明','Add a block':'添加步骤','Use LLM':'模型推理','Semantic':'知识检索','Semantic search':'知识检索','Conditional':'条件分支','Loop':'循环','Ontology':'本体查询','Ontology Release':'本体版本','Limit':'读取上限','Edit objects':'配置对象','Select variable':'选择变量','Select output':'选择返回变量','Insert:':'插入变量：','PROPERTIES':'属性','RELATIONSHIPS':'关系','No tools. The LLM can only use prompt variables.':'尚未配置工具，模型仅使用传入变量。'};
  function localize(){
    for(const root of document.querySelectorAll('.workspace,#embeddedNodeDrawer')){
    const walker=document.createTreeWalker(root,NodeFilter.SHOW_TEXT);
    for(let node;node=walker.nextNode();){if(node.parentElement.closest('textarea,pre,code,.description,.embedded-node-palette'))continue;const text=node.textContent.trim();const translated=labels[text]||(text.startsWith('Input · ')?text.replace(/^Input · /,'输入 · '):'');if(translated){if(node.parentElement.tagName==='OPTION')node.parentElement.setAttribute('value',node.parentElement.value);node.textContent=node.textContent.replace(text,translated);}}
    }
  }
  function measure(){
    cancelAnimationFrame(resizeFrame);resizeFrame=requestAnimationFrame(()=>{
      if(disposed||!config)return;
      const height=Math.ceil(Math.max(document.querySelector('.workspace').getBoundingClientRect().bottom+scrollY,selectedId?panelHeight():0)+12);
      if(height!==lastHeight){lastHeight=height;config.onHeight?.(height);}
      positionPanel();
    });
  }
  const observer=new ResizeObserver(measure);observer.observe(document.querySelector('.workspace'));
  function positionModal(){
    const frame=window.frameElement;if(!frame)return;
    const viewportTop=Math.max(16,(window.parent.document.querySelector('.lg-contract')?.getBoundingClientRect().bottom||0)+12);
    const top=Math.max(0,viewportTop-frame.getBoundingClientRect().top),height=Math.max(160,window.parent.innerHeight-Math.max(viewportTop,frame.getBoundingClientRect().top)-16);
    document.documentElement.style.setProperty('--embedded-modal-top',top+'px');
    document.documentElement.style.setProperty('--embedded-modal-height',height+'px');
  }
  const panelHeight=()=>Math.max(180,window.parent.innerHeight-Math.max(12,window.frameElement?.getBoundingClientRect().top||0,(window.parent.document.querySelector('.lg-contract')?.getBoundingClientRect().bottom||0)+12)-24);
  function positionPanel(){
    const frame=window.frameElement;if(!frame)return;
    const parentWorkspace=frame.closest('.lg-workspace'),debuggerBounds=parentWorkspace?.querySelector('.lg-debugger')?.getBoundingClientRect();
    const mobile=window.parent.innerWidth<=850;
    // Keep the inspector aligned with the debugger while the graph starts below
    // the outer tabs and engine selector. Both share one document and node state.
    const inset=mobile?0:Math.max(0,frame.getBoundingClientRect().top+Number(frame.dataset.graphInset||0)-parentWorkspace.getBoundingClientRect().top);
    frame.dataset.graphInset=String(inset);frame.style.marginTop=-inset+'px';
    document.querySelector('.workspace').style.setProperty('padding-top',inset+'px','important');
    const bounds=frame.getBoundingClientRect();
    document.body.classList.toggle('embedded-mobile',mobile);
    document.querySelector('.workspace').inert=!!selectedId&&mobile;
    if(debuggerBounds&&!mobile){
      document.documentElement.style.setProperty('--embedded-graph-width',Math.max(180,debuggerBounds.left-bounds.left-38)+'px');
      document.documentElement.style.setProperty('--embedded-panel-left',debuggerBounds.left-bounds.left+'px');
    }
    const top=Math.max(12,(window.parent.document.querySelector('.lg-contract')?.getBoundingClientRect().bottom||0)+12);
    document.documentElement.style.setProperty('--embedded-panel-top',Math.min(Math.max(0,top-bounds.top),Math.max(0,frame.clientHeight-panelHeight()-12))+'px');
    document.documentElement.style.setProperty('--embedded-panel-height',panelHeight()+'px');
    positionModal();
  }
  window.parent.addEventListener('scroll',measure,{passive:true,capture:true});
  window.addEventListener('resize',measure);
  const frameObserver=new ResizeObserver(measure);if(window.frameElement)frameObserver.observe(window.frameElement);
  function lockContract(){
    document.getElementById('logicName').value=config.name||'';setIntent(config.intent||'');
    inputs=(config.inputs||[]).map((p,i)=>({id:'contract_'+i,name:p.name||'input',type:p.type||'',required:!!p.required,description:p.description||'由 Logic 契约提供'}));
    const output=config.output||{};
    functionOutput={name:output.name||'decision',type:config.outputType||output.type||'',description:output.description||'遵循 Logic 返回契约',source:functionOutput.source||''};
  }
  function graph(){return{mode:'aip-logic-function',blocks:copy(blocks),contract_constraints:copy(constraints()),output:copy(functionOutput)};}
  function issues(){
    const list=validation();
    if(!config.prohibitions?.length)list.push('缺少禁止推理');
    if(!config.evidence?.length)list.push('缺少必备证据');
    if(!config.reviewWhen?.length)list.push('缺少转人工条件');
    const flat=flattenBlocks();
    if(flat.some(b=>(b.tools||[]).some(t=>!['oag','rag','function'].includes(t.kind))))list.push('Logic 工具限于只读 Query objects、RAG 与 Function');
    const source=[...inputs,...blocks.map(b=>({name:b.outputName,type:b.outputType}))].find(p=>p.name===functionOutput.source);
    if(source&&source.type!==functionOutput.type)list.push('返回变量类型与顶部 I/O 契约不一致');
    return [...new Set(list)];
  }
  function state(){return{block_graph:graph(),validation_issues:issues()};}
  function sync(){
    if(!config||initializing||disposed)return;
    const snapshot=state(),serialized=JSON.stringify(snapshot.block_graph);
    lastIssues=snapshot.validation_issues;
    const status=document.getElementById('statusNote');status.className='status-note';status.textContent=lastIssues.length?'配置待补充：'+lastIssues.map(issueText).join('；'):'结构检查完成 · 尚未运行模型；实际判定由右侧调试台验证';
    if(serialized!==last){last=serialized;config.onChange?.(snapshot);}
  }
  function applyReadOnly(){
    if(!config)return;
    document.querySelectorAll('.workspace input,.workspace textarea,.workspace select,.workspace button,#embeddedNodeDrawer input,#embeddedNodeDrawer textarea,#embeddedNodeDrawer select,#embeddedNodeDrawer button').forEach(el=>{
      const navigation=el.matches('[data-node],[data-close-node],[data-node-action="debug"],.path-focus-head button,[data-prompt-size],.path-button.active,.path-summary button');
      if(config.readOnly&&!navigation)el.disabled=true;
    });
    document.querySelectorAll('[id^="toolKind_"] option').forEach(option=>{if(!['oag','rag','function'].includes(option.value)){option.disabled=true;option.title='需注册为受控只读工具后使用';}});
    document.querySelectorAll('.block-actions button[title="试跑此 Block"]').forEach(button=>{button.title='在右侧调试台检查当前实现';});
    document.querySelectorAll('select').forEach(select=>{const block=findBlock(select.getAttribute('onchange')?.match(/updateBlock\('([^']+)'/)?.[1]);if(select.getAttribute('onchange')?.includes("'model'")&&block&&!block.model){if(!select.querySelector('option[value=""]'))select.insertAdjacentHTML('afterbegin','<option value="">选择模型配置（尚未绑定）</option>');select.value='';}});
    localize();measure();positionModal();
  }
  renderInputs=function(){document.getElementById('inputs').innerHTML=inputs.map(p=>`<div class="embedded-port"><code>/${esc(p.name)}</code><span>${esc(p.type||'未指定类型')}</span><small>${p.required?'Required':'Optional'}</small></div>`).join('');};
  renderOutput=function(){original.renderOutput();for(const id of ['outputName','outputType','outputDescription'])document.getElementById(id).disabled=true;document.getElementById('outputSource').disabled=!!config?.readOnly;};
  const shield='<svg width="14" height="15" viewBox="0 0 16 18" fill="none" aria-hidden="true"><path d="M8 1 14 3v5c0 4-3 6-6 8-3-2-6-4-6-8V3l6-2Z" stroke="currentColor" stroke-width="1.4"/><path d="m5 8 2 2 4-4" stroke="currentColor" stroke-width="1.4"/></svg>';
  const nodeTypes=[['llm','模型推理','LLM'],['search','知识检索','RAG'],['ontology','本体查询','O'],['conditional','条件分支','IF'],['loop','循环','↻']];
  const paletteLabels={llm:['LLM','Use LLM'],search:['S','Semantic'],ontology:['O','Ontology'],conditional:['IF','Conditional'],loop:['↻','Loop']};
  const nodeLabel=b=>nodeTypes.find(([kind])=>kind===b.kind)?.[1]||blockLabel(b.kind);
  const guardrailTitle=()=>constraints().prohibitions.map((text,i)=>`${i+1}. ${text}`).join('\n')||'尚未声明禁止推理';
  const issueText=text=>String(text).replaceAll('Use LLM','模型推理').replaceAll('Semantic search','知识检索').replaceAll('Conditional','条件分支').replaceAll('Loop','循环').replaceAll('Ontology Block','本体查询').replaceAll('Function Input','输入契约').replaceAll('Function Output','返回契约');
  renderLlm=function(b,index){const html=original.renderLlm(b,index),c=constraints();return html.replace('<div class="block-body">',`<div class="block-body"><details class="embedded-guardrails"><summary title="${esc(guardrailTitle())}">${shield} 已连接业务契约 · ${c.prohibitions.length} 条禁止推理</summary><p>以下约束作为运行输入独立保存，不覆盖可编辑 Prompt。约束声明不等于独立语义校验。</p><pre>${esc(JSON.stringify(c,null,2))}</pre><button type="button" class="btn" onclick="alignLlmToIntent('${b.id}')">从 Intent 对齐 Prompt</button></details>`);};
  function insertion(container,index){
    if(config?.readOnly)return '<div class="embedded-connector"></div>';
    return `<div class="embedded-connector"><details class="embedded-insert"><summary aria-label="插入步骤 ${esc(container)} ${index}" title="插入步骤">+</summary><div class="embedded-node-menu" aria-label="选择节点类型">${nodeTypes.map(([kind,label,icon])=>`<button type="button" class="${kind}" data-insert-kind="${kind}" data-container="${esc(container)}" data-index="${index}"><span>${icon}</span>${label}</button>`).join('')}</div></details></div>`;
  }
  addBar=function(container='root'){return insertion(container,resolveContainer(container).length);};
  function overview(b,index){
    const icon=nodeTypes.find(([kind])=>kind===b.kind)?.[2]||'ƒ';
    const problems=blockValidation(b),alignment=b.kind==='llm'?promptAlignmentState(b):null,alignmentLabel={aligned:'文本已锚定 Intent（未执行语义验证）',drift:'文本未发现 Intent 锚点，建议复核',empty:'尚未填写 Prompt',missing:'尚未填写业务 Intent'}[alignment];
    return `<article class="embedded-node-shell ${problems.length?'has-issues':''}"><button type="button" class="embedded-node ${selectedId===b.id?'selected':''}" data-node="${esc(b.id)}" aria-pressed="${selectedId===b.id}" aria-label="配置${esc(nodeLabel(b))} /${esc(b.outputName)}"><span class="embedded-node-number">${index+1}</span><span class="embedded-node-icon ${b.kind}">${icon}</span><span class="embedded-node-main"><span class="embedded-node-title">${esc(nodeLabel(b))}<code>/${esc(b.outputName)}</code></span><span class="embedded-node-io">${ioPinsHtml(b)}</span></span>${b.kind==='llm'?`<span class="embedded-shield ${alignment}" title="${esc(guardrailTitle()+'\n'+alignmentLabel)}">${shield}<small>${constraints().prohibitions.length}</small></span>`:''}</button><details class="embedded-node-actions"><summary aria-label="节点操作 /${esc(b.outputName)}">···</summary><div>${[['debug','调试此节点'],...(config.readOnly?[]:[['duplicate','复制节点'],['delete','删除节点']])].map(([action,label])=>`<button type="button" data-node-action="${action}" data-block="${esc(b.id)}">${label}</button>`).join('')}</div></details>${problems.length?`<button type="button" class="embedded-node-issues" data-node="${esc(b.id)}" title="${esc(problems.map(issueText).join('\n'))}">${esc(issueText(problems[0]))}${problems.length>1?' · 另 '+(problems.length-1)+' 项':''}</button>`:''}</article>`;
  }
  renderList=function(arr,container='root'){
    return arr.map((b,index)=>insertion(container,index)+overview(b,index)).join('')+insertion(container,arr.length);
  };
  function refreshOverview(){
    let palette=document.querySelector('.embedded-node-palette');
    if(!palette){palette=document.createElement('div');palette.className='embedded-node-palette';palette.setAttribute('role','toolbar');palette.setAttribute('aria-label','添加编排节点');document.querySelector('.workspace').prepend(palette);}
    palette.innerHTML=`<span>添加节点</span>${nodeTypes.map(([kind,label])=>`<button type="button" data-insert-kind="${kind}" data-container="root" data-index="${blocks.length}" aria-label="添加 ${paletteLabels[kind][1]}" title="${config.readOnly?'创建新版本后可添加节点':label+' · 追加到主流程末尾'}" ${config.readOnly?'disabled':''}><i class="${kind}" aria-hidden="true">${paletteLabels[kind][0]}</i>${paletteLabels[kind][1]}</button>`).join('')}<button type="button" class="embedded-palette-clear" data-clear-graph aria-label="清空步骤" title="${config.readOnly?'创建新版本后可清空步骤':'清空当前草稿的所有步骤'}" ${config.readOnly||!blocks.length?'disabled':''}><i aria-hidden="true">⌫</i><span>清空</span></button>`;
    document.getElementById('initialAdd').innerHTML=blocks.length||config.readOnly?'':`<div class="embedded-empty"><b>添加第一个步骤</b><p>选择模型推理，或先检索证据；连线处可添加分支和循环。</p><button type="button" data-empty-kind="llm">＋ 模型推理</button><button type="button" data-empty-kind="search">＋ 知识检索</button><div><button type="button" onclick="loadRagTemplate()">从 RAG 模板开始</button><button type="button" onclick="loadEntityTemplate()">从实体提取模板开始</button></div></div>`;document.getElementById('templates').innerHTML='';
    document.getElementById('blocks').innerHTML=renderList(blocks);
    const graphRoot=document.querySelector('.workspace');graphRoot.inert=!!selectedId&&window.parent.innerWidth<=850;
  }
  function renderNodeDrawer(){
    let drawer=document.getElementById('embeddedNodeDrawer');
    if(!drawer){drawer=document.createElement('aside');drawer.id='embeddedNodeDrawer';drawer.className='embedded-node-drawer';drawer.setAttribute('aria-label','节点配置');document.body.append(drawer);}
    const block=findBlock(selectedId);
    if(!block)selectedId=null;
    drawer.hidden=!block;document.body.classList.toggle('embedded-node-open',!!block);config?.onSelection?.(selectedId);
    if(!block){drawer.innerHTML='';return;}
    const scroll=drawer.dataset.nodeId===block.id?drawer.querySelector('.embedded-node-fields')?.scrollTop||0:0;
    drawer.dataset.nodeId=block.id;
    const problems=blockValidation(block);
    drawer.innerHTML=`<header class="embedded-drawer-head"><div><span>节点配置${config.readOnly?' · 只读':''}</span><b>${esc(nodeLabel(block))}<code>/${esc(block.outputName)}</code></b></div><button type="button" data-close-node aria-label="关闭节点配置" title="返回调试与追溯">×</button></header><div class="embedded-node-fields"><div class="embedded-node-validation" ${problems.length?'':'hidden'}>${problems.map(text=>`<p>${esc(issueText(text))}</p>`).join('')}</div>${renderBlock({...block,collapsed:false},flattenBlocks().indexOf(block))}</div><footer><button type="button" data-node-action="debug" data-block="${esc(block.id)}">调试此节点</button><button type="button" data-close-node>返回调试台</button></footer>`;
    drawer.querySelector('.embedded-node-fields').scrollTop=scroll;
    drawer.querySelectorAll('textarea[id^="system_"],textarea[id^="task_"]').forEach(textarea=>{
      textarea.rows=3;
      const button=document.createElement('button');button.type='button';button.dataset.promptSize=textarea.id;button.className='embedded-prompt-size';button.textContent='展开编辑';button.setAttribute('aria-expanded','false');textarea.after(button);
    });
  }
  renderBlocks=function(){
    const active=document.activeElement,focus=active?.id,fieldIndex=[...document.querySelectorAll('#embeddedNodeDrawer input,#embeddedNodeDrawer textarea,#embeddedNodeDrawer select')].indexOf(active),selection=active?.tagName==='INPUT'||active?.tagName==='TEXTAREA'?[active.selectionStart,active.selectionEnd]:null;
    refreshOverview();renderNodeDrawer();applyReadOnly();sync();
    const target=focus?document.getElementById(focus):fieldIndex>=0?document.querySelectorAll('#embeddedNodeDrawer input,#embeddedNodeDrawer textarea,#embeddedNodeDrawer select')[fieldIndex]:null;
    target?.focus({preventScroll:true});if(selection&&target?.setSelectionRange&&selection[0]!=null)target.setSelectionRange(...selection);
  };
  renderStatus=function(){original.renderStatus();refreshOverview();const panel=document.querySelector('.embedded-node-validation'),block=findBlock(selectedId);if(panel&&block){const problems=blockValidation(block);panel.hidden=!problems.length;panel.innerHTML=problems.map(text=>`<p>${esc(issueText(text))}</p>`).join('');}applyReadOnly();sync();};
  function selectNode(id){selectedId=id;focusedPath=null;renderBlocks();document.querySelector(id?'[data-close-node]':`[data-node="${lastSelected}"]`)?.focus({preventScroll:true});}
  let lastSelected='';
  document.addEventListener('click',event=>{
    if(event.target.closest('[data-clear-graph]')){if(!config.readOnly&&blocks.length&&window.confirm('清空当前草稿的所有步骤？')){selectedId=null;clearBlocks();}return;}
    const action=event.target.closest('[data-node-action]');if(action){const id=action.dataset.block;if(action.dataset.nodeAction==='debug')runSingle(id);else if(!config.readOnly&&action.dataset.nodeAction==='duplicate'){const arr=findParentArray(id),index=arr.findIndex(b=>b.id===id);duplicateBlock(id);lastSelected=arr[index+1].id;selectNode(lastSelected);}else if(!config.readOnly&&action.dataset.nodeAction==='delete')removeBlock(id);return;}
    const empty=event.target.closest('[data-empty-kind]');if(empty&&!config.readOnly){const block=makeBlock(empty.dataset.emptyKind);if(block.kind==='llm')block.model='';blocks.push(block);selectedId=lastSelected=block.id;render();return;}
    const node=event.target.closest('[data-node]');if(node){lastSelected=node.dataset.node;selectNode(lastSelected);return;}
    if(event.target.closest('[data-close-node]')){selectNode(null);return;}
    const insert=event.target.closest('[data-insert-kind]');
    if(insert&&!config.readOnly){const arr=resolveContainer(insert.dataset.container),block=makeBlock(insert.dataset.insertKind);if(block.kind==='llm')block.model='';arr.splice(Number(insert.dataset.index),0,block);selectedId=lastSelected=block.id;focusedPath=null;render();return;}
    const size=event.target.closest('[data-prompt-size]');if(size){const textarea=document.getElementById(size.dataset.promptSize),expanded=textarea.classList.toggle('expanded');size.textContent=expanded?'收起编辑':'展开编辑';size.setAttribute('aria-expanded',String(expanded));return;}
    if(!event.target.closest('.embedded-insert'))document.querySelectorAll('.embedded-insert[open]').forEach(details=>details.open=false);
    if(!event.target.closest('.embedded-node-actions'))document.querySelectorAll('.embedded-node-actions[open]').forEach(details=>details.open=false);
  });
  document.addEventListener('toggle',event=>{if(event.target.matches('.embedded-insert[open]')){document.querySelectorAll('.embedded-insert[open]').forEach(details=>{if(details!==event.target)details.open=false;});const menu=event.target.querySelector('.embedded-node-menu');menu.style.top='23px';menu.style.bottom='auto';if(menu.getBoundingClientRect().bottom>innerHeight){menu.style.top='auto';menu.style.bottom='23px';}}},true);
  document.addEventListener('keydown',event=>{if(event.key!=='Escape')return;if(document.querySelector('.modal.open')){closeOagDialog();return;}const menu=document.querySelector('.embedded-insert[open],.embedded-node-actions[open]');if(menu){menu.open=false;menu.querySelector('summary').focus();return;}if(selectedId)selectNode(null);});
  function loadTemplate(fn){if(config.readOnly)return;initializing=true;fn(false);lockContract();initializing=false;render();}
  loadRagTemplate=function(){loadTemplate(original.loadRagTemplate);};
  loadEntityTemplate=function(){loadTemplate(original.loadEntityTemplate);};
  // All execution/saving is owned by the outer workbench. Never use legacy
  // synthetic preview, bulk-test, publication or unscoped draft storage here.
  runSingle=function(id){const b=findBlock(id);if(!b)return;selectNode(null);config?.onInspectNode?.({id,name:b.outputName,issues:blockValidation(b).map(issueText)});};
  runPreview=function(){selectNode(null);config?.onRun?.();};
  runBulk=function(){selectNode(null);config?.onToolView?.('bulk');};
  generateEvals=confirmGeneratedEvals=function(){selectNode(null);config?.onToolView?.('evals');};
  publishLogic=function(){config?.onSave?.();};
  saveImplementation=function(){config?.onSave?.();};
  const nativeUpdateOutput=updateFunctionOutput;
  updateFunctionOutput=function(){nativeUpdateOutput();lockContract();sync();};
  function init(value){
    config=value;initializing=true;
    document.body.classList.toggle('embedded-readonly',!!config.readOnly);
    logicRef=config.id||'logic://draft/unnamed';
    document.getElementById('outputType').innerHTML=typeOptions(config.outputType);
    functionOutput={source:''};lockContract();
    if(config.blockGraph?.blocks){
      // The reference catalog is incomplete. Preserve saved object/property names
      // before normalization rather than silently replacing them with ServiceTicket.
      const preserveScope=scope=>{
        const type=scope.type||scope.objectType;if(!type)return;
        const meta=Object.hasOwn(KOS_OBJECTS,type)?KOS_OBJECTS[type]:{label:type,properties:[],links:[]};
        for(const key of scope.properties||[])if(!meta.properties.some(([name])=>name===key))meta.properties.push([key,key]);
        for(const key of scope.relations||[])if(!meta.links.includes(key))meta.links.push(key);
        Object.defineProperty(KOS_OBJECTS,type,{value:meta,writable:true,enumerable:true,configurable:true});
      };
      const preserve=items=>items.forEach(block=>{if(block.kind==='ontology')(block.objects||[block]).forEach(preserveScope);for(const tool of block.tools||[])if(tool.kind==='oag')(tool.objects||[tool]).forEach(preserveScope);for(const key of ['thenBlocks','elseBlocks','bodyBlocks'])if(block[key])preserve(block[key]);});
      preserve(config.blockGraph.blocks);blocks=copy(config.blockGraph.blocks).map(normalizeBlock);functionOutput.source=config.blockGraph.output?.source||'';
    }
    else if(config.template==='futian-routing'){loadFutianTemplate(false);lockContract();}
    else blocks=(config.pipeline||[]).map((s,i)=>s.kind==='rag'?{...newAux('search'),scope:s.ref||'',outputName:'evidence_'+i}:s.kind==='llm'?{...newLlm(),model:s.ref||'',taskPrompt:(s.prompt||'')+(config.pipeline.slice(0,i).some(step=>step.kind==='rag')?'\n证据：/evidence_'+config.pipeline.findLastIndex((step,index)=>index<i&&step.kind==='rag'):''),outputName:'decision_'+i,outputType:config.outputType}:s);
    if(!functionOutput.source&&blocks.length)functionOutput.source=blocks.at(-1).outputName;
    lockContract();last='';initializing=false;render();sync();
  }
  document.addEventListener('input',()=>queueMicrotask(sync));
  document.addEventListener('change',()=>queueMicrotask(sync));
  document.addEventListener('click',()=>queueMicrotask(()=>{applyReadOnly();sync();}));
  window.CognitiveLogicBuilderBridge={mount:init,snapshot:state,clear(){if(!config.readOnly){selectedId=null;clearBlocks();}},updateContract(value){config={...config,...value};initializing=true;lockContract();render();initializing=false;sync();},destroy(){disposed=true;observer.disconnect();frameObserver.disconnect();cancelAnimationFrame(resizeFrame);window.parent.removeEventListener('scroll',measure,true);window.removeEventListener('resize',measure);}};
})();
