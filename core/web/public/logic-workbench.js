/* One Logic UI for the original HTML and the Vue application. No workflow runtime is emulated. */
(() => {
  const esc = value => String(value ?? '').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  const clone = value => JSON.parse(JSON.stringify(value));
  const lines = value => String(value || '').split('\n').map(x=>x.trim()).filter(Boolean);
  const labelStatus = status => ({matched:'命中',unmatched:'未命中',review:'转人工',unknown:'转人工'}[status] || '未运行');
  const conditionRows = c => (c?.all || c?.All || []).map(p=>({fact:p.fact||p.Fact||'',operator:p.operator||p.Operator||'eq',value:p.value??p.Value??''}));
  function normalize(l, fixture=false) {
    const primary=l.implementations?.find(x=>x.role==='primary');
    return {migrationIssues:l.migrationIssues||[],id:l.id,name:l.name,intent:l.intent||'',trigger:l.statement||l.trigger_on||'',
      version:l.version||l.semanticVersion||'',publication:l.publication_status||(fixture?(l.semantic==='reviewed'?'published':'draft'):'')||'unversioned',
      ability:l.ability_ref?.label||l.ability||'未归属能力',object:l.objectBinding||l.applies_to?.[0]?.id||'',
      inputs:l.inputs||[],output:l.output||null,reads:l.reads||[],outputType:l.output?.type||l.conclusion?.schema||'',
      evidence:l.evidence_requirements||l.evidence||[],prohibitions:l.prohibitions||[],boundaries:l.boundaries||[],
      reviewWhen:l.review_when||l.reviewWhen||[],exclusiveWith:l.exclusive_with||l.exclusiveWith||[],
      cues:l.retrieval?.surface_cues||l.retrieval?.cues||[],stage:l.stage||null,
      engine:(l.resolution||primary?.kind)==='deterministic'?'rules':'ai',resolution:l.resolution||primary?.kind||'reasoning',
      rules:conditionRows(l.condition),complexCondition:!!((l.condition?.any||l.condition?.Any||[]).length||(l.condition?.not||l.condition?.Not||[]).length),
      codeSource:l.codeSource||'',codeEntry:l.codeEntry||'main',codeLanguage:l.codeLanguage||'python',codeRuntime:l.codeRuntime||'',ruleMode:l.ruleMode||(l.expression?'expression':'conditions'),expression:l.expression||'',elseValue:l.elseValue||'',thenValue:l.thenValue||'',pipeline:l.pipeline||[],blockGraph:l.blockGraph||l.block_graph||null,builderIssues:[],aiTemplate:l.aiTemplate||'',testCases:l.testCases||l.test_cases||[],evalSuite:l.evalSuite||l.eval_suite||null,fixture,local:false,sample:l.sample||l.sample_input||'',
      versions:l.versions||[],implementations:l.implementations||[],statusLabel:l.status_label||'',
      strength:l.strength||'',source:l.supply?.kind||l.source||'',tests:Array.isArray(l.tests)?l.tests:[],implementationStatus:l.implStatus||primary?.status||''};
  }
  const signature = a => `(${a.inputs.length?a.inputs.map(p=>p.type||'?').join(', '):a.object?`ObjectRef<${a.object}>`:a.reads.length?'已声明读取项':'未声明'}) → ${a.outputType||'未声明返回类型'}`;
  // Keep the full editor representation until all three implementations share a typed schema.
  function toAsset(a, project='') {
    const editor=clone(a);delete editor.serverRevision;delete editor.serverSaved;delete editor.origin;delete editor.valueBindings;
    return {id:a.id,name:a.name,purpose:a.intent||'',source_project:a.sourceProject||project,
      contract:{inputs:a.inputs||[],output:a.output||null,outputType:a.outputType||'',...(a.valueBindings?{value_bindings:a.valueBindings}:{})},
      implementation:{kind:a.engine==='rules'?'rule':a.engine==='code'?'code':'orchestration',config:{editor}},
      tests:{cases:a.testCases||[],suite:a.evalSuite||null},revision:a.serverRevision||0};
  }
  function fromAsset(d) {
    const a={...normalize({id:d.id,name:d.name}),...clone(d.implementation.config.editor||{})};
    for(const key of ['reads','prohibitions','boundaries','reviewWhen','exclusiveWith','cues','rules','pipeline','versions','implementations','tests','migrationIssues'])if(!Array.isArray(a[key]))a[key]=[];
    return {...a,id:d.id,name:d.name,intent:d.purpose||'',inputs:d.contract.inputs||[],output:d.contract.output||null,
      outputType:d.contract.outputType||d.contract.output?.type||'',engine:({rule:'rules',code:'code',orchestration:'ai'})[d.implementation.kind],
      testCases:d.tests?.cases||[],evalSuite:d.tests?.suite||null,sourceProject:d.source_project||'',
      valueBindings:d.contract.value_bindings||null,origin:d.origin||null,serverRevision:d.revision,serverSaved:true,local:true,fixture:false,publication:'draft'};
  }
  function mountVersions(host,{id,request,revision,isDirty,readOnly=false,inputs='{}'}){
    let versions=[],busy=false,loadSerial=0;
    const endpoint='/api/cognitive/logic-assets/versions/'+encodeURIComponent(id);
    const button=(action,text,disabled=false)=>`<button type="button" class="btn" data-version-action="${action}" ${disabled?'disabled':''}>${text}</button>`;
    function render(message=''){
      if(!host.isConnected)return;
      const enteredVersion=host.querySelector('[name="snapshotVersion"]')?.value||'',enteredInputs=host.querySelector('[name="activeInputs"]')?.value||inputs;
      host.innerHTML=`<h3>版本快照</h3><p class="lg-muted">快照不可修改。保存版本不代表已生效或通过执行校验。</p><label class="lg-field"><span>版本号</span><input name="snapshotVersion" aria-label="快照版本号" placeholder="例如 1.0.0" value="${esc(enteredVersion)}"></label>${button('save','保存版本快照',readOnly||busy||!revision())}${button('reload','刷新版本',busy)}<p role="status" data-version-status>${esc(message)}</p><div>${versions.map(v=>`<section><b>${esc(v.version)}</b><small> · ${v.revision?'草稿修订 '+esc(v.revision):'导入快照'}</small><p>${esc(v.created_at)} · ${esc(v.created_by)}</p><button type="button" data-compare-version="${esc(v.version)}">与已保存草稿对比</button><button type="button" data-inspect-dependencies="${esc(v.version)}">查看依赖</button><button type="button" data-inspect-impact="${esc(v.version)}">查看影响</button><button type="button" data-activate-version="${esc(v.version)}" ${readOnly?'disabled':''}>设为生效版本</button><details><summary>查看完整快照</summary><pre>${esc(JSON.stringify(v,null,2))}</pre></details></section>`).join('')||'<p>暂无版本快照。</p>'}</div><div data-version-diff></div><hr><h4>执行生效版本</h4><label class="lg-field"><span>输入 JSON</span><textarea name="activeInputs" aria-label="生效版本输入 JSON" rows="4">${esc(enteredInputs)}</textarea></label><button type="button" data-runtime-action="run">执行生效版本</button><button type="button" data-runtime-action="history">查看运行记录</button><div data-runtime-result></div>`;
    }
    async function load(message=''){
      const serial=++loadSerial;
      try{const data=await request(endpoint);if(serial!==loadSerial)return;versions=data.items;if(!Array.isArray(versions))throw Error('版本响应格式不正确');render(message);}
      catch(e){if(serial===loadSerial)render('版本读取失败：'+e.message);}
    }
    host.addEventListener('click',async event=>{
      const target=event.target.closest('button');if(!target||busy)return;
      if(target.dataset.activateVersion||target.dataset.runtimeAction){
        busy=true;target.disabled=true;
        try{
          const root='/api/cognitive/logic-assets/',identity=encodeURIComponent(id);
          if(target.dataset.activateVersion){
            if(readOnly)return;
            let revision=0;
            try{revision=(await request(root+'active/'+identity)).revision;}catch(e){if(e.status!==404)throw e;}
            const active=await request(root+'active/'+identity,{method:'POST',body:JSON.stringify({version:target.dataset.activateVersion,revision})});
            host.querySelector('[data-version-status]').textContent='当前生效版本：'+active.version;
          }else if(target.dataset.runtimeAction==='run'){
            const inputs=JSON.parse(host.querySelector('[name="activeInputs"]').value);
            if(!inputs||typeof inputs!=='object'||Array.isArray(inputs))throw Error('输入必须为 JSON 对象');
            const run=await request(root+'run/'+identity,{method:'POST',body:JSON.stringify({inputs})});
            host.querySelector('[data-runtime-result]').innerHTML=`<h4>${run.status==='completed'?'执行完成':'执行失败'}</h4><p>版本 ${esc(run.version)} · 运行 ${esc(run.id)}</p><pre>${esc(JSON.stringify(run,null,2))}</pre>`;
          }else{
            const data=await request(root+'runs/'+identity);
            host.querySelector('[data-runtime-result]').innerHTML=`<h4>最近运行</h4><pre>${esc(JSON.stringify(data.items,null,2))}</pre>`;
          }
        }catch(e){if(host.isConnected)host.querySelector('[data-version-status]').textContent='操作失败：'+e.message;}
        finally{busy=false;target.disabled=false;}
        return;
      }
      if(target.dataset.inspectImpact){
        busy=true;
        try{const data=await request('/api/cognitive/logic-assets/impact/'+encodeURIComponent(id)+'?version='+encodeURIComponent(target.dataset.inspectImpact));if(host.isConnected)host.querySelector('[data-version-diff]').innerHTML=`<h4>Logic 调用的反向引用影响</h4><p>包含草稿和历史快照，不等于当前线上使用情况。</p><pre>${esc(JSON.stringify(data,null,2))}</pre>`;}
        catch(e){if(host.isConnected)host.querySelector('[data-version-status]').textContent='影响查询失败：'+e.message;}
        finally{busy=false;}return;
      }
      if(target.dataset.inspectDependencies){
        busy=true;
        try{const data=await request('/api/cognitive/logic-assets/dependencies/'+encodeURIComponent(id)+'?version='+encodeURIComponent(target.dataset.inspectDependencies));if(host.isConnected)host.querySelector('[data-version-diff]').innerHTML=`<h4>固定版本依赖</h4><pre>${esc(JSON.stringify(data.items,null,2))}</pre>`;}
        catch(e){if(host.isConnected)host.querySelector('[data-version-status]').textContent='依赖检查失败：'+e.message;}
        finally{busy=false;}return;
      }
      if(target.dataset.versionAction==='reload'){await load();return;}
      if(target.dataset.versionAction==='save'){
        if(readOnly||!revision())return;
        if(isDirty()){host.querySelector('[data-version-status]').textContent='请先保存当前草稿，再保存版本快照。';return;}
        const version=host.querySelector('[name="snapshotVersion"]').value.trim();busy=true;target.disabled=true;
        try{await request(endpoint,{method:'POST',body:JSON.stringify({version,revision:revision()})});await load('版本快照已保存，尚未生效。');}
        catch(e){host.querySelector('[data-version-status]').textContent='版本保存失败：'+e.message;}
        finally{busy=false;const save=host.querySelector('[data-version-action="save"]');if(save)save.disabled=readOnly||!revision();const reload=host.querySelector('[data-version-action="reload"]');if(reload)reload.disabled=false;}
      }
      if(target.dataset.compareVersion){
        busy=true;
        try{
          const data=await request('/api/cognitive/logic-assets/compare/'+encodeURIComponent(id)+'?before='+encodeURIComponent(target.dataset.compareVersion)+'&after=draft');
          if(!host.isConnected)return;
          host.querySelector('[data-version-diff]').innerHTML=`<h4>快照 → 已保存草稿</h4><p>未保存的编辑不参与对比。</p>${data.changes.map(c=>`<section><code>${esc(c.operation)} ${esc(c.path)}</code><p>之前</p><pre>${esc(JSON.stringify(c.before,null,2))}</pre><p>之后</p><pre>${esc(JSON.stringify(c.after,null,2))}</pre></section>`).join('')||'<p>没有内容差异。</p>'}`;
        }catch(e){if(host.isConnected)host.querySelector('[data-version-status]').textContent='对比失败：'+e.message;}
        finally{busy=false;}
      }
    });
    render();void load();
  }
  function governanceGap(value) {
    const a=value.reviewWhen?value:normalize(value);
    return [!a.prohibitions.length&&'缺禁止推理',!a.reviewWhen.length&&'缺转人工条件'].filter(Boolean);
  }
  function constraintList(name,title,values,editable,prefix){
    return `<section class="lg-constraints" data-constraints="${name}"><header><h3>${title}</h3><span>${values.length} 条</span></header><ol>${values.map((value,i)=>`<li><span class="lg-constraint-id">${prefix}${i+1}</span>${editable?`<textarea rows="2" data-constraint="${name}" data-index="${i}" aria-label="${title} ${i+1}">${esc(value)}</textarea><button type="button" data-delete-constraint="${name}" data-index="${i}" aria-label="删除${title} ${i+1}">×</button>`:`<p>${esc(value)}</p>`}</li>`).join('')||'<li class="lg-constraint-empty">尚未声明</li>'}</ol>${editable?`<button type="button" class="lg-text" data-add-constraint="${name}">＋ 添加${title}</button>`:''}</section>`;
  }
  function semanticTab(value, editable=false) {
    const a=value.reviewWhen&&'publication' in value?value:normalize(value);
    const field=(name,title,content,rows=3)=>`<label class="lg-field"><span>${title}</span><textarea name="${name}" rows="${rows}" ${editable?'':'readonly'}>${esc(content)}</textarea></label>`;
    return `<div class="lg-section-head"><h2>业务定义与约束</h2><span class="lg-muted">${editable?'逐条维护业务边界':'当前版本只读'}</span></div>
      ${field('intent','用途与预期结果',a.intent)}${field('trigger','触发条件',a.trigger,2)}
      <section class="lg-negative">${constraintList('prohibitions','禁止推理',a.prohibitions,editable,'P')}${!a.prohibitions.length?'<p>智能裁决没有负向下界，不能标记为就绪。</p>':''}${constraintList('evidence','必备证据',a.evidence,editable,'E')}</section>
      ${constraintList('boundaries','边界与反例',a.boundaries,editable,'B')}${constraintList('reviewWhen','转人工条件',a.reviewWhen,editable,'R')}
      <details class="lg-details"><summary>何时被召回与冲突处理</summary>${constraintList('cues','召回线索',a.cues,editable,'C')}<p class="lg-muted">线索命中只决定是否进入候选，不构成判定依据。</p><p class="lg-muted">流水线段：${esc(a.stage?`${a.stage.no} · ${a.stage.name}`:'未编排')} · 互斥事理：${esc(a.exclusiveWith.join('、')||'无')}</p></details>`;
  }
  // A deterministic local rule test is explicitly scoped to editor conditions.
  // Natural-language prohibitions are never falsely reported as evaluated.
  function evaluateRules(a,facts,evidence) {
    const checks=a.rules.map(r=>{
      const present=Object.hasOwn(facts,r.fact),v=facts[r.fact],expected=String(r.value);
      let matched=null;
      if(present){
        if(r.operator==='eq')matched=String(v)===expected;
        if(r.operator==='contains')matched=String(v).includes(expected);
        if(r.operator==='non_empty')matched=String(v).trim()!=='';
        if(r.operator==='gt'&&String(v).trim()!==''&&expected.trim()!==''&&Number.isFinite(Number(v))&&Number.isFinite(Number(expected)))matched=Number(v)>Number(expected);
      }
      return {fact:r.fact,matched};
    });
    let status=!checks.length||a.complexCondition||checks.some(c=>c.matched===null)?'review':checks.every(c=>c.matched)?'matched':'unmatched';
    const reasons=[];
    if(!checks.length)reasons.push('尚未配置可执行条件');
    if(a.complexCondition)reasons.push('含 ANY / NOT 条件，请使用已注册版本的后端试跑');
    if(checks.some(c=>c.matched===null))reasons.push('字段缺失或运算符无法求值');
    if(status==='matched'&&a.evidence.length&&!evidence.trim()){status='review';reasons.push('未提供测试证据，需人工复核');}
    return {status,checks,reasons,result:status==='matched'?a.thenValue:null};
  }
  function mount(host, config={}) {
    const scope=String(config.scope||'project'),workspace=String(config.workspace||''),release=String(config.release||''),fixture=!!config.fixture;
    const key='cognitive-logic-workbench-v1:'+JSON.stringify([scope,workspace,release,fixture?'demo':'repository']);
    const request=config.apiFetch||fetch.bind(window),controller=new AbortController();
    let items=[],current=null,tab='business',dirty=false,notice='',error='',loading=true,q='',engineFilter='',statusFilter='',catalogPage=1,catalogPageSize=20,trace=[],result=null,pending=false,destroyed=false;
    let sample='',contextText='{}',testEvidence='',runSerial=0,contractObserver,debugView='preview',nodeInspection=null,runRecords=[],saving=false,editSerial=0,codeRuntimeImage='',legacyCatalog=[];
    const editable=()=>current?.local&&!config.readOnly;
    const canLeave=()=>!dirty||window.confirm('有未保存的 Logic 修改。放弃修改并离开？');
    function readDrafts(){try{const d=JSON.parse(localStorage.getItem(key)||'[]');return Array.isArray(d)?d.filter(x=>x&&x.local&&typeof x.id==='string'&&Array.isArray(x.rules)&&Array.isArray(x.pipeline)):[];}catch{return[];}}
    async function api(url,options={}){
      const response=await request(url,{...options,signal:controller.signal,headers:{Accept:'application/json',...(options.body?{'Content-Type':'application/json'}:{})}});
      if(!response.ok){const text=await response.text();const error=Error(`Logic 服务请求失败 (${response.status})`+(!text.trim().startsWith('<')&&text.trim()?' · '+text.slice(0,260):''));error.status=response.status;throw error;}
      if(!response.headers.get('content-type')?.includes('application/json'))throw Error('Logic 运行服务尚未接入');
      return response.json();
    }
    const btn=(action,text,cls='',disabled=false)=>`<button type="button" data-action="${action}" class="${cls}" ${disabled?'disabled':''}>${text}</button>`;
    const badge=(text,cls='')=>`<span class="lg-badge ${cls}">${esc(text)}</span>`;
    const pubClass=a=>a.local||a.publication==='draft'?'draft':['published','active'].includes(a.publication)?'published':'neutral';
    const pub=a=>a.local?(a.serverSaved?'服务端草稿':'未保存 / 待导入'):a.publication==='published'||a.publication==='active'?'已发布':a.publication==='draft'?'草稿':'未声明发布状态';
    function pagination(total,pages){
      return `<nav class="lg-pagination" aria-label="Logic 分页">
        <span>共 ${total} 条</span>
        <label>每页 <select name="catalogPageSize" aria-label="每页条数">${[10,20,50].map(size=>`<option ${size===catalogPageSize?'selected':''}>${size}</option>`).join('')}</select> 条</label>
        <div>
          <button type="button" data-action="previous" ${catalogPage===1?'disabled':''}>上一页</button>
          <span aria-live="polite" aria-atomic="true">${catalogPage} / ${pages}</span>
          <button type="button" data-action="next" ${catalogPage===pages?'disabled':''}>下一页</button>
        </div>
      </nav>`;
    }
    function catalog(){
      const visible=items.filter(a=>(!q||[a.name,a.id,a.intent,a.ability,a.object].join(' ').toLowerCase().includes(q.toLowerCase()))&&(!engineFilter||a.engine===engineFilter)&&(!statusFilter||(statusFilter==='draft'?a.local||a.publication==='draft':a.publication==='published'||a.publication==='active')));
      const pages=Math.max(1,Math.ceil(visible.length/catalogPageSize));
      catalogPage=Math.min(Math.max(1,catalogPage),pages);
      const shown=visible.slice((catalogPage-1)*catalogPageSize,catalogPage*catalogPageSize);
      return `<header class="lg-heading"><div><small>本体管理 / Logic</small><h1>业务逻辑 <span>${items.length}</span></h1></div><span class="lg-help" tabindex="0" title="同一 Logic 资产支持规则、代码或可视化编排，共用契约、版本与运行记录。数据访问与执行权限由服务端校验。">?</span></header>
        <div class="lg-toolbar"><input type="search" name="search" aria-label="搜索 Logic" placeholder="搜索名称、标识、业务能力或对象" value="${esc(q)}"><select name="engineFilter" aria-label="驱动引擎"><option value="">引擎：全部</option><option value="rules" ${engineFilter==='rules'?'selected':''}>专家规则</option><option value="code" ${engineFilter==='code'?'selected':''}>代码</option><option value="ai" ${engineFilter==='ai'?'selected':''}>AI 推理</option></select><select name="statusFilter" aria-label="发布状态"><option value="">状态：全部</option><option value="published" ${statusFilter==='published'?'selected':''}>已发布</option><option value="draft" ${statusFilter==='draft'?'selected':''}>草稿</option></select>${btn('futian-template','从模板创建','',!!config.readOnly)}${btn('migrate','导入旧资产','',!!config.readOnly)}${btn('new','＋ 新建 Logic','primary',!!config.readOnly)}</div>
        ${error?`<div class="lg-error" role="alert">${esc(error)} ${btn('retry','重试')}</div>`:''}
        <div class="lg-table-wrap"><table><thead><tr><th>逻辑名称 / 标识</th><th>I/O 契约</th><th>驱动引擎</th><th>业务能力域</th><th>版本</th><th>发布状态</th></tr></thead><tbody>${shown.map(a=>`<tr><td><button class="lg-link" data-open="${esc(a.id)}">${esc(a.name)}</button><code class="lg-id">${esc(a.id)}</code></td><td><code>${esc(signature(a))}</code></td><td>${badge(a.resolution==='hybrid'?'规则 + AI 兜底':a.engine==='rules'?'规则 / 表达式':a.engine==='code'?'代码':'可视化编排',a.engine)}</td><td>${esc(a.ability)}</td><td><code>${esc(a.version||'—')}</code></td><td>${badge(pub(a),pubClass(a))}</td></tr>`).join('')||`<tr><td colspan="6" class="lg-empty">${loading?'正在读取 Logic…':'没有匹配的 Logic'}</td></tr>`}</tbody></table></div>${pagination(visible.length,pages)}`;
    }
    function migrationDialog(){
      if(config.readOnly)return;
      const dialog=document.createElement('dialog');dialog.className='lg-create';
      dialog.innerHTML=`<h2>导入旧资产</h2><p>保留原资产和来源，追加历史快照，不覆盖已编辑草稿，也不自动生效。</p><label class="lg-field"><span>来源类型</span><select name="legacyKind" aria-label="迁移来源类型"><option value="function">旧 Function</option><option value="logic">旧 Logic 定义</option></select></label><label class="lg-field"><span>来源项目（仅旧 Function，空为企业共享）</span><input name="legacyProject" aria-label="来源项目" value="${esc(workspace)}"></label><button type="button" data-migration-reload>读取来源</button><label class="lg-field"><span>来源版本</span><select name="legacySource" aria-label="迁移来源版本"></select></label><p role="status" data-migration-status></p><footer><button type="button" data-migration-cancel>取消</button><button type="button" class="primary" data-migration-import disabled>导入所选版本</button></footer>`;
      let entries=[],serial=0;
      async function readSources(){
        const token=++serial,kind=dialog.querySelector('[name="legacyKind"]').value,project=dialog.querySelector('[name="legacyProject"]').value.trim();
        dialog.querySelector('[data-migration-import]').disabled=true;dialog.querySelector('[data-migration-status]').textContent='正在读取…';
        try{
          if(kind==='function'){
            const query=new URLSearchParams({scope:project?'project':'enterprise'});if(project)query.set('workspace_id',project);
            const data=await api('/api/cognitive/functions?'+query);if(token!==serial||!dialog.isConnected)return;
            entries=data.items.map(d=>({id:d.spec.id,name:d.spec.name,version:d.spec.version,revision:d.revision}));
          }else entries=legacyCatalog.map(d=>({id:d.id,name:d.name,version:d.version||'',revision:0}));
          dialog.querySelector('[name="legacySource"]').innerHTML=entries.map((d,i)=>`<option value="${i}">${esc(d.name)} · ${esc(d.id)} @ ${esc(d.version||'未声明版本')}</option>`).join('');
          dialog.querySelector('[data-migration-status]').textContent=entries.length?'请选择来源版本。':'当前范围没有旧资产。';dialog.querySelector('[data-migration-import]').disabled=!entries.length;
        }catch(e){if(dialog.isConnected)dialog.querySelector('[data-migration-status]').textContent='读取失败：'+e.message;}
      }
      dialog.querySelector('[data-migration-cancel]').onclick=()=>dialog.close();
      dialog.querySelector('[data-migration-reload]').onclick=()=>void readSources();
      dialog.querySelector('[name="legacyKind"]').onchange=()=>{dialog.querySelector('[name="legacyProject"]').disabled=dialog.querySelector('[name="legacyKind"]').value==='logic';void readSources();};
      dialog.querySelector('[name="legacyProject"]').oninput=()=>{serial++;entries=[];dialog.querySelector('[data-migration-import]').disabled=true;dialog.querySelector('[data-migration-status]').textContent='来源范围已变更，请重新读取。';};
      dialog.querySelector('[data-migration-import]').onclick=async()=>{
        const source=entries[Number(dialog.querySelector('[name="legacySource"]').value)];if(!source)return;
        const project=dialog.querySelector('[name="legacyProject"]').value.trim(),kind=dialog.querySelector('[name="legacyKind"]').value,query=new URLSearchParams({scope:project?'project':'enterprise'});if(project)query.set('workspace_id',project);
        const button=dialog.querySelector('[data-migration-import]');button.disabled=true;
        try{const result=await api('/api/cognitive/logic-assets/migrate?'+query,{method:'POST',body:JSON.stringify({kind,id:source.id,version:source.version,revision:source.revision})});dialog.close();await load();open(result.draft.id);}
        catch(e){if(dialog.isConnected){dialog.querySelector('[data-migration-status]').textContent='导入失败：'+e.message;button.disabled=false;}else{notice='导入后打开失败，请从目录重开：'+e.message;render();}}
      };
      dialog.addEventListener('close',()=>dialog.remove(),{once:true});host.append(dialog);dialog.showModal();void readSources();
    }
    function createDialog(){
      if(config.readOnly)return;
      const dialog=document.createElement('dialog');dialog.className='lg-create';
      dialog.innerHTML=`<form method="dialog"><h2>新建 Logic</h2><label class="lg-field"><span>名称</span><input name="logicName" aria-label="新 Logic 名称" required value="新建 Logic"></label><label class="lg-field"><span>构建方式</span><select name="implementationKind" aria-label="Logic 构建方式"><option value="rules">规则 / 表达式</option><option value="code">代码</option><option value="ai">可视化编排</option></select></label><p>共用输入输出契约、版本与运行记录。</p><footer><button value="cancel" formnovalidate>取消</button><button value="create" class="primary">创建</button></footer></form>`;
      dialog.addEventListener('close',()=>{const selected=dialog.returnValue;if(selected==='create'){const engine=dialog.querySelector('[name="implementationKind"]').value,name=dialog.querySelector('[name="logicName"]').value.trim();if(name)fork(true,engine,name);}dialog.remove();},{once:true});
      host.append(dialog);dialog.showModal();
    }
    function contract(){
      const a=current;
      return `<header class="lg-contract"><div class="lg-contract-title">${btn('back','← Logic','lg-back')}<div><h1>${esc(a.name)}</h1><div class="lg-meta"><code>${esc(a.id)}</code>${badge(a.version||'未指定版本')}${badge(pub(a),pubClass(a))}</div></div><div class="lg-contract-actions">${config.readOnly?btn('change-mode','进入变更模式','primary'):a.local?btn('save',saving?'保存中…':a.serverSaved?'保存草稿':'保存 / 导入草稿','primary',saving):btn('fork','创建新版本','primary')}</div></div><div class="lg-signature"><span>⌑ I/O 契约</span><code>${esc(signature(a))}</code><small>实现遵循此契约</small></div>
      <details class="lg-contract-summary"><summary>读取范围与治理 <span>${esc(a.reads.length+' 个读取项')} · ${esc(({hard:'强制遵守',firm:'默认遵守，可审批覆盖',soft:'建议遵守',advisory:'参考建议'})[a.strength]||'强度未声明')} · ${esc(({expert:'专家经验',declared:'人工声明',learned:'案例习得',sourced:'来源依据'})[a.source]||'来源未声明')}</span></summary><div class="lg-read-chips">${a.reads.map(ref=>`<code>${esc(ref)}</code>`).join('')||'尚未声明读取范围'}</div><p>实现绑定：${esc(a.implementations.length?a.implementations.map(i=>i.name||i.binding||i.id).join('、'):'未绑定')}。声明读取项不等于已授予访问权限。</p></details>
      ${a.valueBindings?`<details class="lg-details"><summary>固定值类型与约束</summary><p>约束随版本保存，激活时核对注册表，执行时校验输入和返回值。</p><pre>${esc(JSON.stringify(a.valueBindings,null,2))}</pre></details>`:''}
      ${a.origin?`<details class="lg-details"><summary>迁移来源 · ${esc(a.origin.kind)} ${esc(a.origin.id)} @ ${esc(a.origin.version||'未声明')}</summary><p>来源摘要：${esc(a.origin.digest)}</p>${(a.migrationIssues||[]).map(issue=>`<p class="lg-runtime-note">待补齐：${esc(issue)}</p>`).join('')}<details><summary>查看原始定义</summary><pre>${esc(JSON.stringify(a.origin.payload,null,2))}</pre></details></details>`:''}
      ${a.local?`<details class="lg-contract-edit"><summary>编辑草稿契约</summary><fieldset ${editable()?'':'disabled'}><div class="lg-two">${field('name','Logic 名称',a.name)}${field('ability','业务能力域',a.ability)}</div><div class="lg-port-head"><h3>输入参数</h3>${btn('add-input','＋ 添加参数')}</div>${a.inputs.map((port,i)=>`<div class="lg-contract-port"><label class="lg-field"><span>参数名</span><input data-input-index="${i}" data-input-key="name" aria-label="输入参数 ${i+1} 名称" value="${esc(port.name)}"></label><label class="lg-field"><span>类型</span><input data-input-index="${i}" data-input-key="type" aria-label="输入参数 ${i+1} 类型" value="${esc(port.type)}"></label><label class="lg-field"><span>业务含义</span><input data-input-index="${i}" data-input-key="description" aria-label="输入参数 ${i+1} 描述" value="${esc(port.description)}"></label><label class="lg-port-required"><input type="checkbox" data-input-index="${i}" data-input-key="required" aria-label="输入参数 ${i+1} 必填" ${port.required?'checked':''}>必填</label><button type="button" data-remove-input="${i}" aria-label="删除输入参数 ${i+1}">×</button></div>`).join('')}<h3>返回契约</h3><div class="lg-two">${field('outputName','返回变量名',a.output?.name||'decision')}${field('outputType','返回类型',a.outputType)}</div>${field('outputDescription','返回含义',a.output?.description||'')}<p class="lg-muted">实现遵循上方契约。类型引用随草稿保存；存在性与兼容性需由发布服务验证。</p></fieldset></details>`:''}</header>`;
    }
    function field(name,label,value,type='text'){return `<label class="lg-field"><span>${label}</span><input name="${name}" type="${type}" value="${esc(value)}"></label>`;}
    function implementation(){
      const a=current;
      const switches=`<div class="lg-engine" role="group" aria-label="驱动引擎">${btn('code','代码',a.engine==='code'?'chosen':'',!editable())}${btn('rules','规则 / 表达式',a.engine==='rules'?'chosen':'',!editable())}${btn('ai','✧ 智能编排',a.engine==='ai'?'chosen':'',!editable())}</div>`;
      if(a.engine==='code')return `<div class="lg-section-head"><h2>代码实现</h2></div>${switches}<p class="lg-muted">Python 入口接收一个 inputs 对象，返回与输出契约匹配的 JSON 值。</p>${field('codeEntry','入口函数',a.codeEntry||'main')}${field('codeRuntime','执行环境镜像（固定摘要）',a.codeRuntime||'')}<label class="lg-field"><span>Python 代码</span><textarea name="codeSource" aria-label="Logic Python 代码" class="lg-code" rows="18" spellcheck="false">${esc(a.codeSource||'')}</textarea></label><p class="lg-runtime-note">保存和版本对比始终可用。激活和运行需要服务端配置相同摘要的隔离执行环境。</p>`;
      const ruleMode=a.ruleMode||(a.expression?'expression':'conditions');
      const ruleSwitch=`<label class="lg-field"><span>规则实现</span><select name="ruleMode" aria-label="规则实现方式"><option value="conditions" ${ruleMode==='conditions'?'selected':''}>条件规则</option><option value="expression" ${ruleMode==='expression'?'selected':''}>表达式</option></select></label>`;
      if(a.engine==='rules'&&ruleMode==='expression')return `<div class="lg-section-head"><h2>运行实现</h2>${badge('表达式','rules')}</div>${switches}${ruleSwitch}<label class="lg-field"><span>表达式</span><textarea name="expression" aria-label="Logic 表达式" class="lg-code" rows="9" placeholder="例如 max(0, amount - discount)">${esc(a.expression)}</textarea></label><p class="lg-muted">引用具名输入，使用算术、比较、布尔运算和 min / max / abs / round / len / date_diff。保存快照并激活后，在版本面板执行。</p>`;
      if(a.engine==='rules')return `<div class="lg-section-head"><h2>运行实现</h2>${badge('Rule-Driven','rules')}</div>${switches}${ruleSwitch}<section class="lg-rule-editor"><h3>条件与结论</h3><p class="lg-muted">所有条件满足时返回结论；不可求值与证据不足转人工。</p>${a.rules.map((r,i)=>`<div class="lg-rule"><strong>${i?'AND':'IF'}</strong><input data-rule="${i}" data-key="fact" value="${esc(r.fact)}" aria-label="条件 ${i+1} 字段" placeholder="例如 Task.overdue_days"><select data-rule="${i}" data-key="operator" aria-label="条件 ${i+1} 运算符">${[['eq','等于'],['contains','包含'],['gt','大于'],['non_empty','非空']].map(([v,l])=>`<option value="${v}" ${r.operator===v?'selected':''}>${l}</option>`).join('')}${!['eq','contains','gt','non_empty'].includes(r.operator)?`<option selected value="${esc(r.operator)}">${esc(r.operator)}</option>`:''}</select><input data-rule="${i}" data-key="value" value="${esc(r.value)}" aria-label="条件 ${i+1} 值" placeholder="比较值"><button type="button" data-remove-rule="${i}" aria-label="删除条件 ${i+1}">×</button></div>`).join('')||'<p class="lg-muted">当前定义未提供可编辑的条件；可在新版本草稿中补充。</p>'}${btn('add-rule','＋ 添加条件','lg-text')}<label class="lg-field"><span>THEN · 返回值（JSON）</span><textarea name="thenValue" rows="3" placeholder='{"level":"high"}'>${esc(a.thenValue)}</textarea></label><label class="lg-field"><span>ELSE · 未命中返回值（JSON）</span><textarea name="elseValue" rows="3">${esc(a.elseValue)}</textarea></label><p class="lg-muted">Boolean 输出可将 THEN / ELSE 都留空，直接返回条件是否成立。</p>${a.complexCondition?'<p class="lg-muted">原定义含 ANY / NOT 组合，仅后端运行原条件；此处不压平覆盖。</p>':''}</section>`;
      return `<div class="lg-ai-toolbar"><h2>运行实现</h2>${switches}</div><div class="lg-builder-tools"><span>编排画布 <small title="对象、模型与发布版本选项来自参考模板，尚未连接运行时注册表。保存配置不会授予数据读取权限。">ⓘ 模板目录</small></span><div class="lg-builder-actions">${btn('futian-template','从福田拟办模板创建','',!!config.readOnly)}</div></div><iframe class="lg-ai-builder" title="AI Logic Block 编辑器" src="${esc(config.builderUrl||'business-logic-builder.html')}?embed=logic&rev=20261020-logic-node-tools"></iframe>`;
    }
    function setupBuilder(){
      const frame=host.querySelector('.lg-ai-builder');if(!frame)return;
      const id=current.id;
      frame.addEventListener('load',()=>{
        if(destroyed||current?.id!==id||!host.contains(frame))return;
        const bridge=frame.contentWindow?.CognitiveLogicBuilderBridge;
        if(!bridge){notice='AI Block 编辑器加载失败，请重试。';host.querySelector('.lg-notice').textContent=notice;return;}
        let initial=true;
        bridge.mount({...clone(current),blockGraph:current.blockGraph,template:current.aiTemplate,demo:fixture,readOnly:!editable(),onChange(state){
          if(destroyed||current?.id!==id||!host.contains(frame))return;
          current.blockGraph=state.block_graph;current.builderIssues=state.validation_issues;
          if(!initial&&editable())invalidate();initial=false;
        },onHeight(height){if(host.contains(frame))frame.style.height=height+'px';},onSelection(nodeId){
          const workspace=frame.closest('.lg-workspace'),debuggerPanel=workspace?.querySelector('.lg-debugger');
          workspace?.classList.toggle('lg-node-open',!!nodeId);
          if(debuggerPanel){debuggerPanel.inert=!!nodeId;debuggerPanel.setAttribute('aria-hidden',String(!!nodeId));}
        },onRun(){void run();},onInspectNode(node){nodeInspection=node;debugView='preview';notice='节点 /'+node.name+' · 单步运行尚未接入，可查看配置问题或调试整份已注册 Logic。';host.querySelector('.lg-notice').textContent=notice;const panel=host.querySelector('.lg-debugger');panel.outerHTML=debuggerPanel();},onToolView(view){debugView=view;host.querySelector('.lg-debugger').outerHTML=debuggerPanel();},onSave:save});
      },{once:true});
    }
    function captureBuilder(){
      const frame=host.querySelector('.lg-ai-builder'),bridge=frame?.contentWindow?.CognitiveLogicBuilderBridge;
      if(bridge&&current){const value=bridge.snapshot();current.blockGraph=value.block_graph;current.builderIssues=value.validation_issues;}
    }
    function openNativeEditor(asset){
      const token='cognitive-native-logic:'+crypto.randomUUID(),returnUrl=new URL(location.href);
      returnUrl.searchParams.delete('logic_id');returnUrl.searchParams.delete('draft_id');
      if(returnUrl.hash.includes('?')){const [path,query]=returnUrl.hash.split('?'),params=new URLSearchParams(query);params.delete('logic_id');returnUrl.hash=path+'?'+params;}
      try{sessionStorage.setItem(token,JSON.stringify({asset:clone(asset),storageKey:key,returnUrl:returnUrl.href,readOnly:!!config.readOnly,fixture,scope,workspace,release}));}
      catch{notice='无法打开原生编辑器：浏览器存储不可用，请保留当前页面。';render();return;}
      const target=new URL(config.builderUrl||'business-logic-builder.html',location.href);
      for(const name of ['ux_workbench','ux_scope','workspace_id','release_id','ux_mode','ux_demo'])if(new URLSearchParams(location.search).has(name))target.searchParams.set(name,new URLSearchParams(location.search).get(name));
      target.searchParams.set('ux_scope',scope);target.searchParams.set('ux_workbench',scope==='project'?'project':'shared');if(workspace)target.searchParams.set('workspace_id',workspace);if(release)target.searchParams.set('release_id',release);if(!config.readOnly)target.searchParams.set('ux_mode','change');
      if(config.nativeApp)target.searchParams.set('native_shell','app');target.searchParams.set('native','logic');target.searchParams.set('logic_session',token);target.searchParams.set('logic_ref',asset.id);target.searchParams.set('ux_rev','20261020-logic-spine');
      dirty=false;location.assign(target.href);
    }
    function futianTemplate(){
      if(config.readOnly||!canLeave())return;
      debugView='preview';nodeInspection=null;
      const intent='把进入福田两办待分拨队列的来文拆分为可独立办理的 WorkItem，判断主协办、时限与呈阅领导，生成供人工复核的拟办计划；模型负责业务判断，知识工具只读取证，确定性验证只做机器可证检查，can_auto_submit 恒为 false。';
      current=normalize({id:'futian_document_routing~'+crypto.randomUUID().slice(0,8),name:'福田来文拟办路由',version:'0.1.0',intent,inputs:[{name:'incoming',type:'ObjectRef<IncomingDocument>',required:true,description:'来文对象，保留完整原文'}],output:{name:'document_plan',type:'DocumentPlan',description:'供人工复核的拟办计划'},resolution:'reasoning',ability:'来文拟办',aiTemplate:'futian-routing',prohibitions:['不得仅凭被提及将单位认定为承办单位','不得由取证工具或确定性验证器改写业务责任','can_auto_submit 必须恒为 false'],evidence:['source_quote 与 source_span','有效单位目录与职责原文 passage_id'],review_when:['正文、职责或责任链证据不足','存在法定责任冲突或多口径歧义']});
      current.local=true;current.publication='draft';current.engine='ai';openNativeEditor(current);
    }

    const runLabel=()=>current.local?current.engine==='code'?'在版本面板执行代码':current.engine==='rules'?(current.ruleMode==='expression'?'在版本面板执行表达式':'运行本地规则测试'):'检查 AI 配置':current.fixture?'未连接运行时':'运行试跑';
    function factValues(){try{const value=JSON.parse(contextText);return value&&typeof value==='object'&&!Array.isArray(value)?value:{};}catch{return{};}}
    function testInputs(){
      const values=factValues(),ports=current.inputs,keys=[...new Set([...ports.map(p=>p.name),...current.reads,...current.rules.map(r=>r.fact)].filter(Boolean))];
      return keys.map(name=>{const port=ports.find(p=>p.name===name),type=port?.type||'事实值',value=values[name],text=value==null?'':typeof value==='string'?value:JSON.stringify(value),boolean=/^(Boolean|Bool)$/i.test(type),numeric=/^(Integer|Int|Number|Float|Double|Decimal)$/i.test(type),date=/^Date$/i.test(type);
        return `<label class="lg-field lg-test-port"><span><code>${esc(name)}</code>${port?.required?'<em>必填</em>':''}<small>${esc(type)}</small></span>${boolean?`<select data-test-fact="${esc(name)}" data-value-type="boolean" aria-label="测试参数 ${esc(name)}"><option value="">请选择</option><option value="true" ${value===true?'selected':''}>true</option><option value="false" ${value===false?'selected':''}>false</option></select>`:`<input data-test-fact="${esc(name)}" data-value-type="${numeric?'number':'string'}" aria-label="测试参数 ${esc(name)}" type="${numeric?'number':date?'date':'text'}" ${numeric?'step="any"':''} value="${esc(text)}" placeholder="${/^ObjectRef/.test(type)?'输入对象 ID 或引用':/^ObjectSnapshot|^ObjectSet/.test(type)?'在高级 JSON 中填写快照或集合':'输入'+esc(name)}">`}${port?.description?`<small>${esc(port.description)}</small>`:''}</label>`;
      }).join('')||'<p class="lg-muted">尚未声明输入契约，可在高级 JSON 中提供事实。</p>';
    }
    function debuggerHeader(){return `<header><div><span class="lg-debug-dot"></span><h2>调试与追溯</h2></div><select name="debugView" aria-label="调试视图">${[['preview','单次试跑'],['config','配置检查'],['bulk','批量测试'],['evals','Evals'],['runs','运行记录'],['versions','版本'],['usage','用量']].map(([value,label])=>`<option value="${value}" ${debugView===value?'selected':''}>${label}</option>`).join('')}</select></header>`;}
    function toolPanel(){
      const locked=!editable(),records=runRecords.filter(record=>record.id===current.id&&record.version===current.version);let body='';
      if(debugView==='bulk')body=`<div class="lg-section-head"><h3>批量测试用例</h3>${btn('add-case','＋ 添加用例','',locked)}</div>${(current.testCases||[]).map((test,i)=>`<section class="lg-suite-case"><header><code>${i+1}</code><span>未运行</span><button type="button" data-remove-case="${i}" aria-label="删除测试用例 ${i+1}" ${locked?'disabled':''}>×</button></header><label class="lg-field"><span>用例名称</span><input data-case-index="${i}" data-case-key="name" aria-label="测试用例 ${i+1} 名称" value="${esc(test.name)}" ${locked?'disabled':''}></label><label class="lg-field"><span>输入 / Input</span><textarea data-case-index="${i}" data-case-key="input" aria-label="测试用例 ${i+1} 输入" ${locked?'disabled':''}>${esc(test.input)}</textarea></label><label class="lg-field"><span>预期 / Expected</span><textarea data-case-index="${i}" data-case-key="expected" aria-label="测试用例 ${i+1} 预期" ${locked?'disabled':''}>${esc(test.expected)}</textarea></label></section>`).join('')||'<p class="lg-muted">尚未配置测试用例，可在草稿中添加标准、边界、反例和证据不足样例。</p>'}<p class="lg-runtime-note">用例随当前草稿保存。批量执行服务尚未接入，未生成执行结果。</p>${btn('bulk-unavailable','批量运行未接入','primary',true)}`;
      if(debugView==='evals'){
        const suite=current.evalSuite;
        body=`<h3>Intent 评测套件</h3><p class="lg-muted">围绕业务 Intent 与返回契约配置判据，保留人工复核边界。</p><pre>${esc(current.intent||'尚未填写 Intent')}</pre>${suite?`<label class="lg-field"><span>评测判据 / Oracle</span><textarea name="evalOracle" rows="4" ${locked?'disabled':''}>${esc(suite.oracle)}</textarea></label><label class="lg-field"><span>评测指标（每行一项）</span><textarea name="evalMetrics" rows="3" ${locked?'disabled':''}>${esc((suite.metrics||[]).join('\n'))}</textarea></label><p class="lg-muted">已配置 ${(current.testCases||[]).length} 个测试用例。${btn('show-bulk','管理测试用例')}</p>`:btn('configure-eval','配置评测套件','',locked)}<p class="lg-runtime-note">评测生成与执行服务尚未接入。此处保存评测配置，不展示虚构通过率或延迟。</p>${btn('eval-unavailable','评测执行未接入','primary',true)}`;
      }
      if(debugView==='config')body=`<h3>契约与实现检查</h3><pre>${esc(signature(current))}</pre><p class="lg-muted">${current.blockGraph?'当前 Block 图已载入':'切换到运行实现后可检查节点配置'}；声明检查不代表运行成功。</p><ul class="lg-config-issues">${[...governanceGap(current),...(current.builderIssues||[])].map(text=>`<li>${esc(text)}</li>`).join('')||'<li>尚无已报告的配置缺项；引用存在性及访问权限仍需服务验证。</li>'}</ul>`;
      if(debugView==='runs')body=`<h3>运行记录</h3><p class="lg-muted">仅展示本次会话中服务实际返回的结果。</p>${records.map((record,i)=>`<details class="lg-details"><summary>运行 ${i+1} · ${esc(labelStatus(record.result.status))}</summary><pre>${esc(JSON.stringify(record.result,null,2))}</pre></details>`).join('')||'<p class="lg-muted">暂无真实运行记录。</p>'}`;
      if(debugView==='versions')body='<section data-logic-version-panel></section>';
      if(debugView==='usage')body=`<h3>执行用量</h3><dl class="lg-usage"><dt>真实运行次数（本次会话）</dt><dd>${records.length}</dd><dt>平均请求耗时</dt><dd>${records.length?Math.round(records.reduce((sum,record)=>sum+record.duration,0)/records.length)+' ms':'—'}</dd><dt>Token 用量</dt><dd>服务未提供</dd></dl>`;
      return `<aside class="lg-debugger" aria-label="调试台">${debuggerHeader()}<div class="lg-debug-body">${body}</div></aside>`;
    }
    function debuggerPanel(){
      if(debugView!=='preview')return toolPanel();
      const blocked=current.fixture&&!current.local;
      return `<aside class="lg-debugger" aria-label="调试台">${debuggerHeader()}<div class="lg-debug-body">${nodeInspection?`<section class="lg-node-inspection"><b>节点 /${esc(nodeInspection.name)}</b><p>单步执行尚未接入；以下仅为节点配置检查。</p>${nodeInspection.issues.length?`<ul>${nodeInspection.issues.map(text=>`<li>${esc(text)}</li>`).join('')}</ul>`:'<p>未发现配置缺项；模型与工具均未执行。</p>'}</section>`:''}${current.tests?.length?`<div class="lg-test-cases" aria-label="测试样例">${current.tests.map((test,i)=>`<button type="button" data-test-case="${i}" title="仅填入样例文本，不生成执行结果">${esc(test[0])}</button>`).join('')}</div>`:''}<div class="lg-test-inputs">${testInputs()}</div><label class="lg-field"><span>补充正文（可选）</span><textarea name="sample" rows="3" placeholder="补充供模型阅读的业务原文，不替代上方具名参数">${esc(sample)}</textarea></label><details class="lg-details lg-json-input"><summary>高级：上下文 JSON</summary><p>与上方具名参数同步；可填写对象快照、集合及额外事实。</p><textarea name="contextText" class="lg-code" aria-label="上下文事实 JSON" rows="5">${esc(contextText)}</textarea><p class="lg-json-error" role="status"></p></details>${current.local&&current.engine!=='code'?`<label class="lg-field"><span>测试证据 / Evidence</span><textarea name="testEvidence" rows="2">${esc(testEvidence)}</textarea></label>`:''}${blocked?`<p class="lg-runtime-note">当前为示例定义，尚未连接运行服务。${config.readOnly?'进入变更模式后可创建草稿。':'点击顶部「创建新版本」可配置独立草稿。'}</p>`:''}${btn('run',pending?'运行中…':runLabel(),'primary',pending||blocked)}${blocked&&current.engine==='ai'?btn('inspect-config','检查实现配置','lg-secondary'):''}<p class="lg-muted">${current.local?(current.engine==='code'?'代码通过已保存并激活的版本在隔离环境执行。':current.engine==='ai'?'仅检查配置与引用声明；未执行 RAG 或模型调用。':current.ruleMode==='expression'?'表达式按已保存并激活的版本在服务端执行；运行结果独立留痕。':'本地规则测试执行条件与证据非空校验，不验证自然语言禁令。'):current.fixture?'样例仅提供输入，不作为实际执行或红线拦截记录。':'读取当前注册定义；不写回业务对象。'}</p><div class="lg-trace-head"><h3>Execution Trace</h3>${trace.length?badge(`${trace.length} 个阶段`):''}</div><ol class="lg-trace" aria-live="polite">${trace.map((s,i)=>`<li class="${s.status==='error'||s.status==='unavailable'?'error':s.status==='review'?'review':s.status==='not_run'?'not-run':''}"><span class="lg-trace-mark">${s.status==='error'||s.status==='unavailable'?'!':s.status==='review'?'?':s.status==='not_run'?'—':'✓'}</span><div><strong>${esc({inputs:'Inputs',rules:'Rules',llm:'LLM',validation:'约束与校验',output:'Output',configuration:'配置检查'}[s.stage]||s.stage)}</strong>${s.duration_ms!=null?`<small>${esc(s.duration_ms)} ms</small>`:''}<p>${esc(s.detail)}</p>${s.prompt||s.raw_output?`<details><summary>查看 Prompt 与 Raw Output</summary>${s.prompt?`<h4>Prompt</h4><pre>${esc(s.prompt)}</pre>`:''}${s.raw_output?`<h4>Raw Output</h4><pre>${esc(s.raw_output)}</pre>`:''}</details>`:''}</div></li>`).join('')||'<li class="lg-trace-empty">尚未运行；执行后展示实际记录。</li>'}</ol>${result?`<section class="lg-result"><div><h3>结果</h3>${badge(labelStatus(result.status),result.status==='review'?'draft':'published')}</div>${result.review_reason?`<p>为什么转人工：${esc(result.review_reason)}</p>`:''}<pre>${esc(JSON.stringify(result.result??{},null,2))}</pre>${result.evidence_refs?.length?`<details><summary>证据引用</summary><pre>${esc(result.evidence_refs.join('\n'))}</pre></details>`:''}</section>`:''}</div></aside>`;
    }
    function workbench(){return `${contract()}<div class="lg-workspace"><section class="lg-editor"><div class="lg-tabs" role="tablist" aria-label="Logic 编辑视角">${[['business','业务定义与约束'],['implementation','运行实现']].map(([id,label])=>`<button type="button" id="lg-tab-${id}" role="tab" aria-controls="lg-panel" aria-selected="${tab===id}" tabindex="${tab===id?0:-1}" data-tab="${id}">${label}</button>`).join('')}</div><div class="lg-editor-scroll" id="lg-panel" role="tabpanel" aria-labelledby="lg-tab-${tab}"><fieldset ${editable()?'':'disabled'}>${tab==='business'?semanticTab(current,editable()):implementation()}</fieldset>${!current.local?`<p class="lg-lock-note">${config.readOnly?'当前为浏览模式。点击顶部「进入变更模式」，再创建版本草稿；服务端权限仍独立校验。':'当前注册定义只读。创建新版本草稿后修改契约与实现。'}</p>`:''}<details class="lg-details"><summary>引用与版本</summary><p class="lg-muted">${current.local?(current.serverSaved?'服务端草稿，尚未生效。':'浏览器旧草稿；保存可导入服务端，原始副本保留。'):'当前注册版本：'+esc(current.version||'未提供')+'。'}消费方反向索引尚未接入。</p>${current.versions.map(v=>`<p><code>${esc(v[0])}</code> · ${esc(v[1])} · ${esc(v[2])}</p>`).join('')}</details></div></section>${debuggerPanel()}</div><footer class="lg-footer"><span>${current.local?(current.serverSaved?'保存位置：服务端 · 未生效':'未保存 / 浏览器旧草稿待导入'):'当前定义只读'}${dirty?' · 有未保存修改':''}</span><span>Logic · 版本化构建与执行</span></footer>`;}
    function setupVersions(){const panel=host.querySelector('[data-logic-version-panel]');if(panel)mountVersions(panel,{id:current.id,request:api,revision:()=>current.serverRevision||0,isDirty:()=>dirty,inputs:contextText,readOnly:!!config.readOnly});}
    function render(){if(destroyed)return;contractObserver?.disconnect();host.querySelector('.lg-ai-builder')?.contentWindow?.CognitiveLogicBuilderBridge?.destroy();host.classList.add('lg-workbench');host.innerHTML=`${current?workbench():catalog()}<div class="lg-notice" role="status">${esc(notice)}</div>`;setupBuilder();setupVersions();const header=host.querySelector('.lg-contract');if(header){const position=()=>host.style.setProperty('--lg-contract-offset',Math.ceil(header.getBoundingClientRect().height+12)+'px');position();contractObserver=new ResizeObserver(position);contractObserver.observe(header);}}
    function invalidate(){dirty=true;editSerial++;runSerial++;pending=false;trace=[];result=null;notice='有未保存的修改';host.querySelector('.lg-notice').textContent=notice;host.querySelector('.lg-trace')?.replaceChildren();host.querySelector('.lg-result')?.remove();}
    function open(id){if(!canLeave())return;const a=items.find(x=>x.id===id);if(!a)return;if(a.engine==='ai'){openNativeEditor(a);return;}current=clone(a);dirty=false;tab='business';debugView='preview';nodeInspection=null;sample=a.sample||'';contextText='{}';testEvidence='';result=null;trace=[];notice='';runSerial++;pending=false;render();host.querySelector('[data-action="back"]')?.focus();config.onSelect?.(id);}
    async function save(){
      captureBuilder();if(!editable()||saving)return;
      if(!current.name.trim()){notice='请填写 Logic 名称；其他内容可保存后继续补充。';render();return;}
      if(fixture){notice='示例模式不写入服务端，请在真实资产库创建 Logic。';render();return;}
      const snapshot=clone(current),serial=editSerial;saving=true;
      try{
        const saved=fromAsset(await api('/api/cognitive/logic-assets/drafts/'+encodeURIComponent(snapshot.id),{method:'PUT',body:JSON.stringify(toAsset(snapshot,workspace))}));
        items=items.filter(a=>a.id!==saved.id);items.unshift(saved);
        if(current?.id===snapshot.id){current.serverRevision=saved.serverRevision;current.serverSaved=true;current.sourceProject=saved.sourceProject;dirty=serial!==editSerial;notice=dirty?'快照已保存；仍有后续修改未保存。':'已保存到服务端 · 草稿未生效';config.onSave?.(saved);config.onSelect?.(saved.id);render();}
      }catch(e){if(current?.id===snapshot.id){dirty=true;notice='保存失败，修改仍保留：'+e.message;render();}}
      finally{saving=false;const button=host.querySelector('[data-action="save"]');if(button){button.disabled=false;button.textContent=current?.serverSaved?'保存草稿':'保存 / 导入草稿';}}
    }
    function fork(fresh=false,engine='rules',name='新建 Logic'){if(config.readOnly||!canLeave())return;let a=fresh?normalize({id:'logic_'+crypto.randomUUID().replaceAll('-','').slice(0,12),name,intent:'',version:'0.1.0',publication_status:'draft',inputs:[{name:'input',type:'String',required:true,description:''}],output:{name:'decision',type:'String',description:''}}):clone(current);if(!fresh){a.parent={id:a.id,version:a.version};a.id=a.id.split('~')[0]+'~'+crypto.randomUUID().slice(0,8);const parts=/^(\d+)\.(\d+)\.(\d+)$/.exec(a.version);a.version=parts?`${parts[1]}.${Number(parts[2])+1}.0`:'0.1.0';}if(fresh){a.engine=engine;a.resolution=engine==='rules'?'deterministic':engine==='code'?'code':'orchestrated';a.codeSource=engine==='code'?"def main(inputs):\n    return inputs['input']\n":'';a.codeLanguage='python';a.codeEntry='main';a.codeRuntime=codeRuntimeImage;if(engine==='rules'){a.output.type='Boolean';a.outputType='Boolean';}}a.local=true;a.publication='draft';a.fixture=false;a.serverRevision=0;a.serverSaved=false;if(a.engine==='ai'){openNativeEditor(a);return;}current=a;dirty=true;sample='';contextText='{}';testEvidence='';trace=[];result=null;tab='business';debugView='preview';nodeInspection=null;runSerial++;pending=false;notice=fresh?'先定义输入、返回与业务判断，再选择运行实现。':'新版本草稿独立保存，原版本保持固定。';render();if(fresh){host.querySelector('.lg-contract-edit').open=true;host.querySelector('[name="name"]').focus();}}
    function collect(event){const el=event.target;if(!(el instanceof HTMLInputElement||el instanceof HTMLTextAreaElement||el instanceof HTMLSelectElement))return;
      if(el.name==='debugView'){captureBuilder();debugView=el.value;host.querySelector('.lg-debugger').outerHTML=debuggerPanel();setupVersions();return;}
      if(el.dataset.testFact!=null){
        let facts;try{facts=JSON.parse(contextText);if(!facts||typeof facts!=='object'||Array.isArray(facts))throw Error();}catch{host.querySelector('.lg-json-input').open=true;host.querySelector('.lg-json-error').textContent='请先修正上下文 JSON，再编辑具名参数。';return;}
        if(el.value==='')delete facts[el.dataset.testFact];else facts[el.dataset.testFact]=el.dataset.valueType==='number'?Number(el.value):el.dataset.valueType==='boolean'?el.value==='true':el.value;
        contextText=JSON.stringify(facts,null,2);host.querySelector('[name="contextText"]').value=contextText;clearTest();return;
      }
      if(['sample','contextText','testEvidence'].includes(el.name)){
        if(el.name==='sample')sample=el.value;if(el.name==='testEvidence')testEvidence=el.value;
        if(el.name==='contextText'){
          contextText=el.value;
          try{const facts=JSON.parse(contextText);if(!facts||typeof facts!=='object'||Array.isArray(facts))throw Error();host.querySelector('.lg-json-error').textContent='';host.querySelector('.lg-test-inputs').innerHTML=testInputs();}catch{host.querySelector('.lg-json-error').textContent='请输入有效的 JSON 对象；运行前需修正。';}
        }
        clearTest();return;
      }
      if(el.name==='catalogPageSize'){
        if(event.type!=='change')return;
        catalogPageSize=Number(el.value);catalogPage=1;render();
        host.querySelector('[name="catalogPageSize"]')?.focus();return;
      }
      if(el.name==='search'||el.name==='engineFilter'||el.name==='statusFilter'){catalogPage=1;if(el.name==='search')q=el.value;if(el.name==='engineFilter')engineFilter=el.value;if(el.name==='statusFilter')statusFilter=el.value;const pos=el.selectionStart;render();const next=host.querySelector(`[name="${el.name}"]`);next?.focus();if(pos!=null&&next?.type==='search')next.setSelectionRange(pos,pos);return;}
      if(!editable())return;
      if(el.name==='ruleMode'){current.ruleMode=el.value;invalidate();render();return;}
      if(el.dataset.caseIndex!=null){const test=current.testCases[Number(el.dataset.caseIndex)];test[el.dataset.caseKey]=el.value;test.status='ready';invalidate();return;}
      if(el.name==='evalOracle'||el.name==='evalMetrics'){current.evalSuite[el.name==='evalOracle'?'oracle':'metrics']=el.name==='evalOracle'?el.value:lines(el.value);invalidate();return;}
      if(el.dataset.constraint){current[el.dataset.constraint][Number(el.dataset.index)]=el.value;invalidate();return;}
      const arrays=['prohibitions','evidence','boundaries','reviewWhen','cues'];
      if(arrays.includes(el.name))current[el.name]=lines(el.value);
      else if(['name','intent','trigger','ability','outputType','thenValue','elseValue','expression','codeSource','codeEntry','codeRuntime'].includes(el.name))current[el.name]=el.value;
      else if(el.name==='inputType'){if(current.inputs.length)current.inputs[0]={...current.inputs[0],type:el.value};else current.inputs=[{name:'input',type:el.value,required:true}];}
      else if(el.dataset.inputIndex!=null)current.inputs[Number(el.dataset.inputIndex)][el.dataset.inputKey]=el.dataset.inputKey==='required'?el.checked:el.value;
      else if(el.name==='outputName'||el.name==='outputDescription')current.output={...current.output,[el.name==='outputName'?'name':'description']:el.value};
      else if(el.dataset.rule!=null)current.rules[Number(el.dataset.rule)][el.dataset.key]=el.value;
      else if(el.dataset.step!=null)current.pipeline[Number(el.dataset.step)][el.dataset.key]=el.value;
      else return;
      if(el.name==='inputType'||el.dataset.inputIndex!=null){const testNode=host.querySelector('.lg-test-inputs');if(testNode)testNode.innerHTML=testInputs();}
      if(el.name==='outputType')current.output={...current.output,name:current.output?.name||'decision',type:current.outputType};
      invalidate();
      const signatureNode=host.querySelector('.lg-signature>code');if(signatureNode)signatureNode.textContent=signature(current);
      const title=host.querySelector('.lg-contract h1');if(title)title.textContent=current.name;
      host.querySelector('.lg-ai-builder')?.contentWindow?.CognitiveLogicBuilderBridge?.updateContract(clone(current));
    }
    function clearTest(){
      notice='';host.querySelector('.lg-notice').textContent='';
      runSerial++;pending=false;trace=[];result=null;host.querySelector('.lg-result')?.remove();
      const node=host.querySelector('.lg-trace');if(node)node.innerHTML='<li class="lg-trace-empty">输入已修改，请重新运行。</li>';
      const button=host.querySelector('[data-action="run"]');if(button){button.disabled=current.fixture&&!current.local;button.textContent=runLabel();}
    }
    async function run(configurationOnly=false){
      if(pending||current.fixture&&!current.local&&!configurationOnly)return;
      if(current.local&&(current.engine==='code'||current.engine==='rules'&&current.ruleMode==='expression')){debugView='versions';notice='通过已保存并激活的版本执行；未保存编辑不会参与运行。';render();return;}
      let facts;
      try{
        facts=JSON.parse(contextText);if(!facts||typeof facts!=='object'||Array.isArray(facts))throw Error('上下文必须是 JSON 对象');
        if(!configurationOnly&&!(current.local&&current.engine==='ai')){
          const missing=current.inputs.filter(port=>port.required&&(!Object.hasOwn(facts,port.name)||facts[port.name]==null||typeof facts[port.name]==='string'&&!facts[port.name].trim()));
          if(missing.length){notice='请填写必填参数：'+missing.map(port=>port.name).join('、');host.querySelector('.lg-notice').textContent=notice;host.querySelector(`[data-test-fact="${CSS.escape(missing[0].name)}"]`)?.focus();return;}
        }
      }catch{notice='请先修正上下文 JSON。';host.querySelector('.lg-notice').textContent=notice;host.querySelector('.lg-json-input').open=true;host.querySelector('[name="contextText"]').focus();return;}
      captureBuilder();debugView='preview';nodeInspection=null;const serial=++runSerial;trace=[];result=null;pending=true;notice='';render();
      try{
        if(current.local||configurationOnly){
          if(current.engine==='ai'){
            const missing=current.blockGraph?current.builderIssues:['AI Block 编辑器尚未准备好'];
            trace=[{stage:'configuration',status:missing.length?'review':'completed',detail:missing.length?'待补充：'+missing.join('、'):'配置格式检查完成；引用存在性与访问权限尚未验证'},{stage:'llm',status:'not_run',detail:'当前实现尚未绑定运行服务，未调用 RAG / LLM'}];
          }else{
            if(!current.thenValue.trim())throw Error('请填写 THEN 返回值（JSON），再运行规则测试');
            JSON.parse(current.thenValue);
            const start=performance.now(),out=evaluateRules(current,facts,testEvidence);
            result={status:out.status,result:out.result?JSON.parse(out.result):{},review_reason:out.reasons.join('；'),evidence_refs:testEvidence.trim()?[testEvidence.trim()]:[]};
            trace=[{stage:'inputs',status:'completed',detail:'读取本次输入的上下文事实'},{stage:'rules',status:out.status,duration_ms:Number((performance.now()-start).toFixed(2)),detail:out.checks.map(c=>`${c.fact}: ${c.matched===null?'无法求值':c.matched?'满足':'不满足'}`).join('；')||'没有可执行条件'},{stage:'validation',status:out.status,detail:out.reasons.join('；')||'仅检查声明证据是否提供；自然语言禁止推理未自动验证'},{stage:'output',status:out.status,detail:labelStatus(out.status)+' · 本地规则测试'}];
          }
        }else{
          if(current.fixture)throw Error('此示例定义未连接运行服务。请创建草稿进行本地规则测试，或在正式环境试跑已注册版本。');
          const body={input:sample,context:Object.fromEntries(Object.entries(facts).map(([k,v])=>[k,typeof v==='string'?v:JSON.stringify(v)]))};
          const start=performance.now(),response=await api(`/api/cognitive/logic/${encodeURIComponent(current.id)}/dry-run`,{method:'POST',body:JSON.stringify(body)});
          if(serial!==runSerial||destroyed)return;result=response;runRecords.push({id:current.id,version:current.version,duration:performance.now()-start,result:clone(response)});trace=Array.isArray(response.trace)?response.trace:[{stage:'output',status:response.status,detail:response.explanation||'后端已返回结果；此服务版本未提供逐阶段轨迹'}];
        }
      }catch(e){if(serial===runSerial&&!destroyed)trace=[{stage:'inputs',status:'error',detail:e.message||String(e)}];}
      finally{if(serial===runSerial&&!destroyed){pending=false;render();}}
    }
    function click(event){
      const openButton=event.target.closest('[data-open]');if(openButton){open(openButton.dataset.open);return;}
      const b=event.target.closest('button');if(!b||b.disabled||!host.contains(b))return;
      if(b.dataset.tab){captureBuilder();tab=b.dataset.tab;render();host.querySelector(`[data-tab="${tab}"]`)?.focus();return;}
      const action=b.dataset.action;
      if(action==='change-mode'){if(canLeave()){if(config.onChangeMode)config.onChangeMode();else{const url=new URL(location.href);url.searchParams.set('ux_mode','change');location.assign(url.href);}}return;}
      if(action==='inspect-config'){void run(true);return;}
      if(b.dataset.testCase!=null){const test=current.tests[Number(b.dataset.testCase)];sample=test[1]||'';trace=[];result=null;notice='已填入样例正文；预期结果不作为实际执行记录。';render();return;}
      if(action==='previous'||action==='next'){
        catalogPage+=action==='next'?1:-1;
        render();
        const pager=host.querySelector('.lg-pagination');
        (pager.querySelector(`[data-action="${action}"]:enabled`)||pager.querySelector('button:enabled'))?.focus();
        return;
      }
      if(action==='futian-template'){captureBuilder();futianTemplate();return;}
      if(action==='new'){createDialog();return;}if(action==='migrate'){migrationDialog();return;}if(action==='fork'){fork();return;}if(action==='save'){save();return;}if(action==='run'){void run();return;}
      if(action==='back'&&canLeave()){const id=current.id;current=null;dirty=false;runSerial++;pending=false;render();config.onSelect?.('');host.querySelector(`[data-open="${CSS.escape(id)}"]`)?.focus();return;}
      if(action==='retry'){void load();return;}
      if(action==='show-bulk'){captureBuilder();debugView='bulk';host.querySelector('.lg-debugger').outerHTML=debuggerPanel();return;}
      if(!editable())return;
      if(action==='add-case'){current.testCases??=[];current.testCases.push({id:'case_'+crypto.randomUUID().slice(0,8),name:'新用例',input:'',expected:'',status:'ready'});if(current.evalSuite)current.evalSuite.cases=current.testCases.length;invalidate();host.querySelector('.lg-debugger').outerHTML=debuggerPanel();return;}
      if(b.dataset.removeCase!=null){current.testCases.splice(Number(b.dataset.removeCase),1);if(current.evalSuite)current.evalSuite.cases=current.testCases.length;invalidate();host.querySelector('.lg-debugger').outerHTML=debuggerPanel();return;}
      if(action==='configure-eval'){current.evalSuite={id:'eval_'+crypto.randomUUID().slice(0,8),cases:(current.testCases||[]).length,metrics:[],oracle:'',intent:current.intent};invalidate();host.querySelector('.lg-debugger').outerHTML=debuggerPanel();return;}
      if(action==='add-input'||b.dataset.removeInput!=null){captureBuilder();if(action==='add-input')current.inputs.push({name:'input_'+(current.inputs.length+1),type:'String',required:false,description:''});else current.inputs.splice(Number(b.dataset.removeInput),1);invalidate();render();host.querySelector('.lg-contract-edit').open=true;return;}
      if(b.dataset.addConstraint){const name=b.dataset.addConstraint;current[name].push('');invalidate();render();host.querySelector(`[data-constraint="${name}"][data-index="${current[name].length-1}"]`)?.focus();return;}
      if(b.dataset.deleteConstraint){current[b.dataset.deleteConstraint].splice(Number(b.dataset.index),1);invalidate();render();return;}
      if(action==='rules'||action==='ai'||action==='code'){captureBuilder();current.engine=action;current.resolution=action==='rules'?'deterministic':action==='code'?'code':'orchestrated';if(action==='code'){current.codeLanguage='python';current.codeEntry||='main';current.codeRuntime||=codeRuntimeImage;}if(action==='ai'){openNativeEditor(current);return;}}
      else if(action==='add-rule')current.rules.push({fact:'',operator:'eq',value:''});
      else if(b.dataset.removeRule!=null)current.rules.splice(Number(b.dataset.removeRule),1);
      else return;invalidate();render();
    }
    function keydown(event){if(event.target.getAttribute('role')!=='tab'||!['ArrowLeft','ArrowRight','Home','End'].includes(event.key))return;event.preventDefault();tab=event.key==='Home'?'business':event.key==='End'?'implementation':tab==='business'?'implementation':'business';render();host.querySelector(`[data-tab="${tab}"]`)?.focus();}
    async function load(){
      loading=true;error='';render();
      try{
        let data=[],stored=[];
        if(fixture)data=config.fixtures||[];
        else{
          const legacy=async()=>{
            const entries=[];let total=Infinity;
            do{const response=await api('/api/cognitive/logic?limit=200&offset='+entries.length);
              if(!Array.isArray(response.items))throw Error('Logic 目录响应格式不正确');
              if(!response.items.length)break;entries.push(...response.items);
              total=response.summary?.total??(response.items.length<200?entries.length:Infinity);
            }while(entries.length<total);
            return entries;
          };
          const sources=await Promise.allSettled([legacy(),api('/api/cognitive/logic-assets/drafts'),api('/api/cognitive/logic-assets/capabilities')]);
          if(sources[2].status==='fulfilled')codeRuntimeImage=sources[2].value.code_runtime||'';
          if(sources[0].status==='fulfilled')data=sources[0].value;
          if(sources[1].status==='fulfilled'){
            stored=sources[1].value.items;if(!Array.isArray(stored))throw Error('服务端草稿目录格式不正确');
          }
          error=sources.slice(0,2).filter(s=>s.status==='rejected').map(s=>s.reason.message||String(s.reason)).join('；');
        }
        if(!Array.isArray(data))throw Error('Logic 目录响应格式不正确');
        if(destroyed)return;
        legacyCatalog=data;const drafts=stored.map(fromAsset),ids=new Set(drafts.map(a=>a.id)),migrated=new Set(drafts.filter(a=>a.origin?.kind==='logic').map(a=>a.origin.id));
        items=[...drafts,...(!config.readOnly?readDrafts().filter(a=>!ids.has(a.id)):[]),...data.filter(l=>!l.deprecated&&!ids.has(l.id)&&!migrated.has(l.id)).map(l=>normalize(l,fixture))];
      }catch(e){if(!destroyed)error=e.message||String(e);}
      finally{if(!destroyed){loading=false;render();if(config.logicId&&items.some(a=>a.id===config.logicId)){open(config.logicId);config.logicId='';}}}
    }
    const beforeunload=e=>{if(dirty){e.preventDefault();e.returnValue='';}};
    host.addEventListener('input',collect);host.addEventListener('change',collect);host.addEventListener('click',click);host.addEventListener('keydown',keydown);window.addEventListener('beforeunload',beforeunload);
    void load();
    return {isDirty:()=>dirty,destroy(){destroyed=true;contractObserver?.disconnect();runSerial++;controller.abort();window.removeEventListener('beforeunload',beforeunload);host.removeEventListener('input',collect);host.removeEventListener('change',collect);host.removeEventListener('click',click);host.removeEventListener('keydown',keydown);host.querySelector('.lg-ai-builder')?.contentWindow?.CognitiveLogicBuilderBridge?.destroy();host.replaceChildren();}};
  }
  window.CognitiveLogicWorkbench={mount,mountVersions,normalize,toAsset,fromAsset,signature,governanceGap,semanticTab,evaluateRules,dryStatusLabel:labelStatus};
  function boot(){const host=document.querySelector('[data-logic-workbench]');if(!host)return;const q=new URLSearchParams(location.search),ctx=window.CognitiveWorkspace;mount(host,{scope:ctx?.scope||q.get('ux_scope')||'project',workspace:q.get('workspace_id')||'',release:q.get('release_id')||'',readOnly:ctx?.readOnly??(q.get('ux_workbench')==='shared'&&q.get('ux_mode')!=='change'),fixture:q.get('fixture')==='government-kos-logic-catalog'&&q.get('ux_demo')==='1',fixtures:window.CognitiveLogicFixtures,logicId:q.get('logic_id')||q.get('draft_id')||'',onSelect(id){const url=new URL(location.href);if(id)url.searchParams.set('logic_id',id);else url.searchParams.delete('logic_id');history.replaceState(null,'',url);}});}
  if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',boot);else boot();
})();
