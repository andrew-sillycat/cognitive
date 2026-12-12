/* One editor shared by the original HTML and Vue. No browser code execution. */
(() => {
  const esc = value => String(value ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  const copy = value => JSON.parse(JSON.stringify(value));
  const keyOf = d => d.spec.id + '@' + d.spec.version;
  const empty = () => ({spec:{id:'',name:'',version:'0.1.0',status:'draft',deterministic:true,mode:'calculation',allowed_reads:[],ontology_version:'',inputs:[],outputs:[{name:'result',type:'',required:true,value_type_ref:'',value_type_version:''}],description:''},implementation:{kind:'expression',source:'',entry_point:'',reference:'',body:''},revision:0,updated_at:'',binding_status:'implementation_pending'});
  const demoCatalog={version:'0.2.0',objects:[{id:'SpecialItem',name:'督办专项',properties:['special_item_id','name','category','status','created_at','due_at'],links:['SPECIAL_ITEM_CONTAINS_TASK']},{id:'SupervisionTask',name:'督办任务',properties:['supervision_task_id','special_item_id','task_name','content','status','send_date','due_date'],links:['SPECIAL_ITEM_CONTAINS_TASK']}]};
  const demoTypes = [
    {id:'DS-CUST-003',version:'1.0.0',name:'客户名称',base_type:'string',constraints:{max_length:64}},
    {id:'DS-DATE-001',version:'1.0.0',name:'业务日期',base_type:'date',constraints:{}},
    {id:'DS-CUR-001',version:'1.0.0',name:'币种代码',base_type:'string',constraints:{enum:['CNY','USD','EUR','HKD']}}
  ];
  function seed(){const d=empty();Object.assign(d.spec,{id:'compose_customer_name',name:'组合客户姓名',version:'0.1.0',description:'按显式传入的姓与名组合客户姓名。',inputs:[{name:'family_name',type:'string',required:true,value_type_ref:'DS-CUST-003',value_type_version:'1.0.0'},{name:'given_name',type:'string',required:true,value_type_ref:'DS-CUST-003',value_type_version:'1.0.0'}],outputs:[{name:'name',type:'string',required:true,value_type_ref:'DS-CUST-003',value_type_version:'1.0.0'}]});d.implementation.source='family_name + given_name';d.revision=1;d.binding_status='ready';return[d]}
  function mount(host, config={}) {
    let active=true,rows=[],types=[],groups=[],current=null,saved='',dirty=false,tab='definition',search='',group=config.group||'',filter='all',loading=true,error='',formError='',result=null,resultStamp='',testing=false,saving=false;
    let testInputs='{}',expected='',changeVersion=false,testView='form',modeFilter='all',objectFilter=config.objectType||'',catalog={version:'',objects:[]},catalogError='',scopeSearch='',historyKey='';
    let catalogPage=1,catalogPageSize=20;
    const events=new AbortController(),requestEvents=new AbortController();
    const ns=new URLSearchParams(config.scope||{scope:'enterprise'}).toString(),storageKey='cognitive-functions-demo-v1:'+ns;
    const fetcher=config.apiFetch||fetch;
    const prepare=d=>{d.spec.mode ||= 'calculation';d.spec.inputs ||= [];d.spec.outputs ||= [];d.spec.allowed_reads ||= [];d.spec.ontology_version ||= '';d.implementation.body ||= '';return d};
    const isQuery=()=>current?.spec.mode==='ontology_query';
    const published=()=>current?.spec.status==='published';
    const locked=()=>readOnly||published();
    const portKind=p=>p.kind||'value';
    const stale=()=>!!result&&resultStamp!==stamp();
    const modeBadge=d=>'<span class="fx-mode '+(d.spec.mode==='ontology_query'?'query':'calculation')+'">'+(d.spec.mode==='ontology_query'?'⚲ 本体查询':'ƒ 纯计算')+'</span>';
    const publication=d=>'<span class="fx-pill '+(d.spec.status==='published'?'published':'neutral')+'">'+(d.spec.status==='published'?'Published':'Draft')+'</span>';
    const canRun=()=>!isQuery()&&current.implementation.kind==='expression'&&current.spec.inputs.concat(current.spec.outputs).every(p=>portKind(p)==='value'&&p.type!=='decimal');
    const isDemo=!!config.demo,readOnly=!!config.readOnly;
    const stamp=()=>JSON.stringify({current,testInputs,expected});
    function setDirty(value){dirty=value;config.onDirty?.(value);const badge=host.querySelector('[data-unsaved]');if(badge)badge.textContent=value||!saved||changeVersion?'未保存':'已保存';const output=host.querySelector('[data-test-state]');if(output&&result&&resultStamp!==stamp()){output.textContent='输入或定义已改变，请重新运行';output.dataset.tone='neutral';host.querySelectorAll('.fx-test-output pre,.fx-test-output small,.fx-test-output>code,.fx-test-output .fx-diff').forEach(el=>el.remove())}}
    function setError(message){formError=message;const target=host.querySelector('[data-form-error]');if(target){target.textContent=message;target.hidden=!message}}
    async function api(path,method='GET',body){
      const url='/api/cognitive/'+path+(path.includes('?')?'&':'?')+ns;
      const response=await fetcher(url,{method,signal:requestEvents.signal,headers:{Accept:'application/json',...(body?{'Content-Type':'application/json'}:{})},...(body?{body:JSON.stringify(body)}:{})});
      if(!response.ok){let message=await response.text();try{message=JSON.parse(message).message||message}catch(_){}if(response.headers.get('content-type')?.includes('text/html')||response.status===404&&method==='POST')message='Functions 服务尚未连接；输入已保留。';throw Error(message||'请求失败 ('+response.status+')')}
      if(response.status===204)return null;
      if(!response.headers.get('content-type')?.includes('application/json'))throw Error('Functions 服务尚未连接；输入已保留。');
      return response.json();
    }
    async function load(){
      loading=true;error='';render();
      try{
        if(isDemo){const raw=localStorage.getItem(storageKey);rows=raw?JSON.parse(raw):seed();if(!Array.isArray(rows))throw Error('本地草稿无法读取，原数据已保留。');types=copy(demoTypes);catalog=copy(demoCatalog);groups=window.CognitiveGroups?.read().groups||[]}
        else{const responses=await Promise.all([api('functions'),api('value-types'),api('groups')]);rows=responses[0].items;types=responses[1].items;groups=responses[2].items;try{catalog=await api('functions/catalog')}catch(e){catalogError=e.message}}
        rows=rows.map(prepare)
      }catch(e){error=e.message;rows=[]}
      finally{loading=false;if(active){render();if(config.functionId){const d=rows.find(d=>d.spec.id===config.functionId&&(!config.version||d.spec.version===config.version));if(d)select(d);else{error='当前 Scope 未找到指定 Function 版本。';render()}}}}
    }
    const membership=d=>isDemo?(window.CognitiveGroups?.groupsFor({kind:'function',id:d.spec.id,version:d.spec.version})||[]):groups.filter(g=>g.members.some(m=>m.kind==='function'&&m.id===d.spec.id&&m.version===d.spec.version));
    function typeName(p){
      if(portKind(p)!=='value'){const label={object_ref:'ObjectRef',object_set:'ObjectSet',object_snapshot:'ObjectSnapshot'}[portKind(p)]||'Struct';return label+'<'+(p.object_type_ref||'?')+'>'}
      const v=types.find(v=>v.id===p.value_type_ref&&v.version===p.value_type_version);return v?v.name:p.value_type_ref||'未绑定';
    }
    const signature=d=>'('+d.spec.inputs.map(typeName).join(', ')+') → '+d.spec.outputs.map(typeName).join(', ');
    function status(d){return (d.spec.mode||'calculation')==='calculation'&&d.implementation.kind==='expression'&&d.implementation.source.trim()&&d.spec.inputs.concat(d.spec.outputs).every(p=>portKind(p)==='value')?'Expression':'未绑定'}
    function filtered(){return rows.filter(d=>(d.spec.name+' '+d.spec.id+' '+signature(d)).toLowerCase().includes(search.toLowerCase())&&(filter==='all'||d.implementation.kind===filter)&&(modeFilter==='all'||d.spec.mode===modeFilter)&&(!objectFilter||d.spec.mode==='ontology_query'&&d.spec.allowed_reads.some(r=>r.object_type===objectFilter))&&(!group||(group==='ungrouped'?!membership(d).length:membership(d).some(g=>g.id===group))))}
    function discard(){return !dirty||window.confirm('有未保存的修改。放弃修改并离开？')}
    function select(d){if(!discard())return;current=prepare(copy(d));historyKey=keyOf(d);testView='form';saved=keyOf(d);tab='definition';formError='';result=null;changeVersion=false;testInputs=JSON.stringify(Object.fromEntries(current.spec.inputs.map(p=>[p.name,portKind(p)!=='value'?{}:p.type==='boolean'?false:['double','integer','long','decimal'].includes(p.type)?0:''])),null,2);expected='';setDirty(false);render();config.onSelect?.(keyOf(d));}
    function create(){if(readOnly||!discard())return;current=empty();saved='';tab='definition';formError='';testView='form';testInputs='{}';expected='';result=null;changeVersion=false;setDirty(false);render();host.querySelector('[data-field="id"]').focus()}
    const control=(name,label,value,disabled=false)=>`<label class="fx-field"><span>${label}</span><input data-field="${name}" aria-label="${label}" value="${esc(value)}" ${disabled?'disabled':''}></label>`;
    function ports(kind){
      const output=kind==='outputs',prefix=output?'返回':'参数';
      const options=p=>'<option value="">选择类型与固定版本</option><optgroup label="标量 · Value Types">'+types.map(v=>'<option value="'+esc(v.id+'@'+v.version)+'" '+(portKind(p)==='value'&&p.value_type_ref===v.id&&p.value_type_version===v.version?'selected':'')+'>'+esc(v.name+' · '+v.id+'@'+v.version)+'</option>').join('')+'</optgroup><optgroup label="结构化 · Struct Types"><option disabled>注册表尚未接入</option></optgroup><optgroup label="本体对象 · Ontology References">'+(catalog.objects.length?catalog.objects.map(o=>['object_ref','object_set','object_snapshot'].map(k=>'<option value="'+k+':'+esc(o.id)+'" '+(portKind(p)===k&&p.object_type_ref===o.id?'selected':'')+' '+(!isQuery()&&k!=='object_snapshot'?'disabled':'')+'>'+esc(({object_ref:'ObjectRef',object_set:'ObjectSet',object_snapshot:'ObjectSnapshot'}[k])+'<'+o.id+'> · '+o.name)+'</option>').join('')).join(''):'<option disabled>本体类型目录未连接</option>')+'</optgroup>';
      return '<section class="fx-ports"><div class="fx-section-title"><h2>'+ (output?'返回值':'输入参数')+'</h2><button type="button" class="fx-text" data-action="add-port" data-kind="'+kind+'" '+(locked()?'disabled':'')+'>＋ 添加'+(output?'返回值':'参数')+'</button></div><div class="fx-table-scroll"><table class="fx-port-table"><thead><tr><th>名称</th><th>类型 · 固定版本</th><th>必填</th><th></th></tr></thead><tbody>'+current.spec[kind].map((p,i)=>'<tr><td><input aria-label="'+(output?'返回值':'参数')+'名称 '+(i+1)+'" data-port="'+kind+'" data-index="'+i+'" data-prop="name" value="'+esc(p.name)+'" '+(locked()?'disabled':'')+'></td><td><select aria-label="'+prefix+'类型 '+(i+1)+'" data-port="'+kind+'" data-index="'+i+'" data-prop="value_type" '+(locked()?'disabled':'')+'>'+options(p)+'</select></td><td><input type="checkbox" aria-label="必填 '+kind+' '+(i+1)+'" data-port="'+kind+'" data-index="'+i+'" data-prop="required" '+(p.required?'checked':'')+' '+(locked()||output?'disabled':'')+'></td><td><button type="button" class="fx-icon" data-action="remove-port" data-kind="'+kind+'" data-index="'+i+'" aria-label="删除'+(output?'返回值':'参数')+' '+(i+1)+'" '+(locked()?'disabled':'')+'>×</button></td></tr>').join('')+'</tbody></table></div></section>';
    }
    function definition(){
      return '<div class="fx-contract"><fieldset class="fx-modes" '+(locked()?'disabled':'')+'><legend>执行模式</legend>'+[['calculation','ƒ','纯计算','Calculation','只处理显式输入，无本体读取。'],['ontology_query','⚲','本体查询','Ontology Query','声明读取范围，受控访问对象与关系。']].map(([value,icon,title,en,note])=>'<label class="fx-mode-card '+(current.spec.mode===value?'selected':'')+'"><input type="radio" name="function-mode" data-mode value="'+value+'" '+(current.spec.mode===value?'checked':'')+'><span class="fx-mode-icon">'+icon+'</span><span><b>'+title+' <small>'+en+'</small></b><em>'+note+'</em></span></label>').join('')+'</fieldset><div class="fx-form-grid">'+control('id','API 标识',current.spec.id,locked()||!!saved)+control('name','名称',current.spec.name,locked())+control('version','版本',current.spec.version,locked()||!!saved&&!changeVersion)+'<div class="fx-field"><span>执行边界</span><div class="fx-static">'+(isQuery()?'只读查询 · 不写入业务状态':'显式输入 · 确定性计算')+'</div></div><label class="fx-field fx-full"><span>用途说明</span><textarea aria-label="用途说明" data-field="description" '+(locked()?'disabled':'')+'>'+esc(current.spec.description)+'</textarea></label></div>'+ports('inputs')+ports('outputs')+(isQuery()?readScope():'')+'<p class="fx-note">类型与签名由契约管理。Struct Types 注册表尚未接入；对象参数可保存契约，执行器接通后方可测试。</p></div>';
    }
    function readScope(){
      const selected=current.spec.allowed_reads;
      return '<section class="fx-scope"><div class="fx-section-title"><div><h2>允许读取的本体范围</h2><small>Allowed Data Scope</small></div><code>'+esc(current.spec.ontology_version||catalog.version||'未绑定本体版本')+'</code></div><input data-scope-search aria-label="搜索本体读取范围" placeholder="搜索 Object Types…" value="'+esc(scopeSearch)+'"><p class="fx-note">声明读取上限，实际访问仍受调用者权限约束。此目录展示类型定义，不代表获得实例数据权限。</p>'+(!catalog.objects.length?'<p class="fx-error">'+esc(catalogError||'本体类型目录尚未连接。')+'</p>':'<div class="fx-scope-tree">'+catalog.objects.filter(o=>(o.id+' '+o.name).toLowerCase().includes(scopeSearch.toLowerCase())).map(o=>{const scope=selected.find(r=>r.object_type===o.id);return '<details '+(scope?'open':'')+'><summary><label><input type="checkbox" data-read-object="'+esc(o.id)+'" '+(scope?'checked':'')+' '+(locked()?'disabled':'')+'> <b>'+esc(o.name||o.id)+'</b> <code>'+esc(o.id)+'</code></label></summary>'+(scope?'<div class="fx-scope-fields"><span>Properties</span><div>'+o.properties.map(key=>'<label><input type="checkbox" data-read-object="'+esc(o.id)+'" data-read-property="'+esc(key)+'" '+(scope.properties.includes(key)?'checked':'')+' '+(locked()?'disabled':'')+'> <code>'+esc(key)+'</code></label>').join('')+'</div><span>Links</span><div>'+(o.links.map(key=>'<label><input type="checkbox" data-read-object="'+esc(o.id)+'" data-read-link="'+esc(key)+'" '+(scope.links.includes(key)?'checked':'')+' '+(locked()?'disabled':'')+'> <code>'+esc(key)+'</code></label>').join('')||'<small>无关联 Link Types</small>')+'</div></div>':'')+'</details>'}).join('')+'</div>')+'</section>';
    }
    function implementation(){
      const impl=current.implementation,signatureText=pythonSignature();
      const implementationSelector='<select aria-label="实现方式" data-implementation="kind" '+(locked()?'disabled':'')+'>'+[['expression','Expression'],['python','Python'],['registered','Registered Implementation']].map(([value,label])=>'<option value="'+value+'" '+(impl.kind===value?'selected':'')+' '+(isQuery()&&value==='expression'?'disabled':'')+'>'+label+'</option>').join('')+'</select>';
      let code=impl.kind==='registered'?'<label class="fx-field"><span>实现引用 · 固定版本</span><input data-implementation="reference" aria-label="实现引用" value="'+esc(impl.reference)+'" placeholder="native://calculate_score@1.0.0" '+(locked()?'disabled':'')+'></label>':impl.kind==='python'?'<div class="fx-stub"><span>⌑ 契约签名 · 在「定义」中修改</span><pre aria-label="生成的 Python 签名">'+esc(signatureText)+'</pre></div><label class="fx-field"><span>函数体</span><textarea class="fx-code" spellcheck="false" wrap="off" aria-label="Python 代码" data-implementation="body" placeholder="return ..." '+(locked()?'disabled':'')+'>'+esc(impl.body)+'</textarea></label>'+(impl.source?'<details class="fx-legacy"><summary>历史实现内容 · 已保留</summary><pre>'+esc(impl.source)+'</pre><p class="fx-note">请将所需逻辑移入函数体；历史源码不会自动执行或覆盖。</p></details>':''):'<div class="fx-stub"><span>契约签名</span><code>'+esc(signature(current))+'</code></div><label class="fx-field"><span>受限表达式</span><textarea class="fx-code" spellcheck="false" wrap="off" aria-label="表达式" data-implementation="source" placeholder="例如 family_name + given_name" '+(locked()?'disabled':'')+'>'+esc(impl.source)+'</textarea></label>';
      return '<div class="fx-split"><section class="fx-code-pane"><div class="fx-section-title"><h2>实现</h2>'+implementationSelector+'</div>'+code+'<p class="fx-note">'+(impl.kind==='expression'?'支持算术、比较、布尔运算及 min / max / abs / round / len / date_diff。当前仅标量可测试，精确 Decimal 与对象快照执行尚未接入。':'实现未绑定。契约与函数体可保存；当前不执行 Python 或注册服务。')+'</p></section><section class="fx-test-pane"><div class="fx-section-title"><h2>Test Console</h2><button type="button" class="fx-button primary" data-action="test" '+(testing||!canRun()?'disabled':'')+'>'+(testing?'运行中…':'▷ 运行测试')+'</button></div><div class="fx-test-switch" role="group" aria-label="入参编辑方式"><button data-action="test-view" data-view="form" aria-pressed="'+(testView==='form')+'">参数表单</button><button data-action="test-view" data-view="json" aria-pressed="'+(testView==='json')+'">JSON</button></div>'+(testView==='json'?'<label class="fx-field"><span>输入 · JSON 对象</span><textarea class="fx-json" aria-label="测试输入" data-test="inputs" spellcheck="false">'+esc(testInputs)+'</textarea></label>':testForm())+'<label class="fx-field"><span>预期输出 · 可选</span><textarea class="fx-json expected" aria-label="预期输出" data-test="expected" spellcheck="false" placeholder=\'{"result": 5}\'>'+esc(expected)+'</textarea></label>'+testOutput()+(isQuery()?'<section class="fx-query-trace"><h3>Query Trace <span>未连接</span></h3><p>本体查询执行器尚未接通。运行后将在这里展示实际读取对象、属性、关系及耗时。</p></section>':'')+'</section></div>';
    }
    function pythonSignature(){
      const base={string:'str',integer:'int',long:'int',double:'float',decimal:'Decimal',boolean:'bool',date:'date',timestamp:'datetime'};
      const type=p=>{const value=portKind(p)==='value',name=value?(base[p.type]||'object'):'object',ref=value?(p.value_type_ref||'Unbound')+'@'+(p.value_type_version||'?'):typeName(p)+'@'+current.spec.ontology_version;return 'Annotated['+name+', '+JSON.stringify(ref)+']'};
      const inputs=current.spec.inputs.map(p=>'    '+(p.name||'parameter')+': '+(p.required?'':'Optional[')+type(p)+(p.required?'':']')).join(',\n');
      const outputs=current.spec.outputs.map(type);return 'from typing import Annotated, Optional\nfrom datetime import date, datetime\nfrom decimal import Decimal\n\ndef '+(current.spec.id||'function_name')+'('+(inputs?'\n'+inputs+'\n':'')+') -> '+(outputs.length===1?outputs[0]:'tuple['+outputs.join(', ')+']')+':';
    }
    function testForm(){
      let inputs;try{inputs=JSON.parse(testInputs);if(!inputs||typeof inputs!=='object'||Array.isArray(inputs))throw Error()}catch(_){return '<p class="fx-error">输入 JSON 无法转换为参数表单，请切换 JSON 修正。</p>'}
      return '<div class="fx-test-fields">'+(current.spec.inputs.map((p,i)=>{const value=inputs[p.name],prefix='<label class="fx-field"><span>'+esc(p.name||'未命名参数')+(p.required?' <em>*</em>':'')+' <code>'+esc(typeName(p))+'</code></span>',attrs=' data-test-port="'+i+'" aria-label="测试参数 '+esc(p.name)+'"';if(portKind(p)!=='value'){const id=value&&typeof value==='object'?(value.snapshot_id||value.object_id||''):'';return prefix+'<input'+attrs+' value="'+esc(id)+'" placeholder="'+(portKind(p)==='object_snapshot'?'填写固定 Snapshot ID':'填写 Object ID')+'"></label><p class="fx-note fx-input-note">实例检索尚未连接；'+(portKind(p)==='object_set'?'对象集句柄请通过 JSON 填写。':'可先填写测试标识，当前不解析真实对象。')+'</p>'}const v=types.find(v=>v.id===p.value_type_ref&&v.version===p.value_type_version);if(p.type==='boolean')return prefix+'<select'+attrs+'><option value="">未设置</option><option value="true" '+(value===true?'selected':'')+'>true</option><option value="false" '+(value===false?'selected':'')+'>false</option></select></label>';if(v?.constraints?.enum)return prefix+'<select'+attrs+'><option value="">未设置</option>'+v.constraints.enum.map(e=>'<option value="'+esc(JSON.stringify(e))+'" '+(e===value?'selected':'')+'>'+esc(e)+'</option>').join('')+'</select></label>';const numeric=['double','integer','long','decimal'].includes(p.type),type=p.type==='date'?'date':numeric?'number':'text';return prefix+'<input'+attrs+' type="'+type+'" '+(numeric?'step="'+(['integer','long'].includes(p.type)?'1':'any')+'"':'')+' value="'+esc(value??'')+'" '+(p.type==='timestamp'?'placeholder="RFC3339，如 2026-10-20T09:00:00+08:00"':'')+'></label>'}).join('')||'<p class="fx-note">此函数没有输入参数。</p>')+'</div>';
    }
    function testOutput(){
      const fresh=result&&!stale();let diff='';
      if(fresh&&expected.trim()){let exp;try{exp=JSON.parse(expected)}catch(_){}if(exp)diff='<div class="fx-diff"><div><small>预期输出</small><pre>'+esc(JSON.stringify(exp,null,2))+'</pre></div><div><small>实际输出</small><pre>'+esc(JSON.stringify(result.outputs,null,2))+'</pre></div></div>'}
      return '<div class="fx-test-output" aria-live="polite"><span data-test-state data-tone="'+(fresh?(result.passed===true?'success':result.passed===false?'failure':'neutral'):'neutral')+'">'+(result?stale()?'输入或定义已改变，请重新运行':result.passed===true?'通过 · 预期一致':result.passed===false?'不通过 · 与预期不符':'执行完成 · 未设置预期':'尚未运行')+'</span>'+(fresh?(diff||'<pre>'+esc(JSON.stringify(result.outputs,null,2))+'</pre>')+'<small>'+esc(result.function_id)+'@'+esc(result.version)+' · 修订 '+result.revision+' · '+esc(result.duration_ms)+' ms</small><code title="内容与输入摘要">'+esc(result.digest)+'</code>':'<p>真实结果在运行后显示。</p>')+'</div>';
    }
    function references(){
      const versions=rows.filter(d=>d.spec.id===current.spec.id).sort((a,b)=>b.spec.version.localeCompare(a.spec.version,undefined,{numeric:true})),selected=versions.find(d=>keyOf(d)===historyKey)||versions[0];
      return '<section class="fx-history"><div class="fx-version-layout"><aside><h2>版本时间线</h2><ol class="fx-timeline">'+versions.map(d=>'<li class="'+(selected&&keyOf(selected)===keyOf(d)?'selected':'')+'"><button data-action="history" data-key="'+esc(keyOf(d))+'"><strong>'+esc(d.spec.version)+'</strong>'+publication(d)+'<small>r'+d.revision+' · '+esc(d.updated_at?new Date(d.updated_at).toLocaleString():'保存快照')+'</small></button></li>').join('')+'</ol>'+(!versions.length?'<p class="fx-note">保存草稿后显示版本记录。</p>':'')+'</aside><div class="fx-version-detail">'+(selected?'<div class="fx-section-title"><h2>'+esc(selected.spec.version)+' · 保存快照</h2><span class="fx-pill neutral">只读</span></div><code>'+esc(signature(selected))+'</code><details class="fx-contract-snapshot"><summary>查看契约快照</summary><pre>'+esc(JSON.stringify(selected.spec,null,2))+'</pre></details>':'')+'<h2 class="fx-reference-title">引用与影响</h2><div class="fx-reference-gap"><span>Logic</span><span>Action</span><span>Harness / Agent 工具</span></div><p class="fx-note">统一引用索引尚未接入，无法判断依赖数量及影响范围。当前不提供发布或停用操作。</p></div></div></section>';
    }
    function pagination(total,pages){
      return `<nav class="fx-pagination" aria-label="Functions 分页">
        <span>共 ${total} 条</span>
        <label>每页 <select name="catalogPageSize" aria-label="每页条数">${[10,20,50].map(size=>`<option ${size===catalogPageSize?'selected':''}>${size}</option>`).join('')}</select> 条</label>
        <div>
          <button type="button" class="fx-button" data-action="previous" ${catalogPage===1?'disabled':''}>上一页</button>
          <span aria-live="polite" aria-atomic="true">${catalogPage} / ${pages}</span>
          <button type="button" class="fx-button" data-action="next" ${catalogPage===pages?'disabled':''}>下一页</button>
        </div>
      </nav>`;
    }
    function render(){
      if(!active)return;
      if(current){
        host.innerHTML='<header class="fx-editor-head"><div><button type="button" class="fx-back" data-action="back">← Functions</button><h1>'+esc(current.spec.name||'新建 Function')+' '+publication(current)+'</h1><div class="fx-editor-subtitle">'+modeBadge(current)+'<code class="fx-signature" data-signature>'+esc(signature(current))+'</code></div></div><div class="fx-head-actions"><span data-unsaved>'+(dirty||!saved||changeVersion?'未保存':'已保存')+'</span>'+(saved?'<button class="fx-button" type="button" data-action="fork" '+(readOnly?'disabled':'')+'>新版本草稿</button>':'')+(readOnly?'<button class="fx-button primary" data-action="change">提出变更</button>':published()?'<button class="fx-button primary" data-action="published-guard">修改契约</button>':'<button class="fx-button primary" type="button" data-action="save" '+(saving?'disabled':'')+'>'+(saving?'保存中…':'保存草稿')+'</button>')+'</div></header><nav class="fx-tabs" aria-label="Function 编辑分段">'+[['definition','定义'],['implementation','实现与测试'],['references','引用与版本']].map(([value,label])=>'<button type="button" data-action="tab" data-tab="'+value+'" '+(tab===value?'aria-current="page"':'')+'>'+label+'</button>').join('')+'</nav><p class="fx-error" data-form-error role="alert" '+(formError?'':'hidden')+'>'+esc(formError)+'</p>'+(published()?'<p class="fx-published-note">已发布的函数契约不可修改。请先 <button class="fx-text" data-action="fork" '+(readOnly?'disabled':'')+'>创建新版本</button>。</p>':'')+'<div class="fx-editor-body">'+(tab==='definition'?definition():tab==='implementation'?implementation():references())+'</div>';
        if(saving)host.querySelectorAll('input,select,textarea,button').forEach(control=>control.disabled=true);return;
      }
      const list=filtered();
      const pages=Math.max(1,Math.ceil(list.length/catalogPageSize));
      catalogPage=Math.min(Math.max(1,catalogPage),pages);
      const shown=list.slice((catalogPage-1)*catalogPageSize,catalogPage*catalogPageSize);
      host.innerHTML='<header class="fx-heading"><div><small>本体建模</small><h1>Functions <span>'+list.length+'</span></h1></div>'+(readOnly?'<button class="fx-button primary" data-action="change">提出变更</button>':'<button class="fx-button primary" data-action="create">＋ 新建 Function</button>')+'</header><div class="fx-toolbar"><input data-search aria-label="搜索 Functions" placeholder="搜索名称、标识或 I/O 签名…" value="'+esc(search)+'"><select data-object-filter aria-label="关联对象"><option value="">关联对象：全部</option>'+[...new Set(catalog.objects.map(o=>o.id).concat(rows.flatMap(d=>(d.spec.allowed_reads||[]).map(r=>r.object_type)),objectFilter?[objectFilter]:[]))].sort().map(id=>'<option value="'+esc(id)+'" '+(objectFilter===id?'selected':'')+'>'+esc(id)+'</option>').join('')+'</select><select data-mode-filter aria-label="筛选执行模式">'+[['all','全部模式'],['calculation','ƒ 纯计算'],['ontology_query','⚲ 本体查询']].map(([v,l])=>'<option value="'+v+'" '+(modeFilter===v?'selected':'')+'>'+l+'</option>').join('')+'</select><select data-group aria-label="筛选 Groups"><option value="">全部 Groups</option>'+groups.map(g=>'<option value="'+esc(g.id)+'" '+(group===g.id?'selected':'')+'>'+esc(g.name)+'</option>').join('')+'<option value="ungrouped" '+(group==='ungrouped'?'selected':'')+'>未分组</option></select><select data-kind-filter aria-label="筛选实现方式">'+[['all','全部实现'],['expression','Expression'],['python','Python'],['registered','Registered']].map(([v,l])=>'<option value="'+v+'" '+(filter===v?'selected':'')+'>'+l+'</option>').join('')+'</select></div>'+(error?'<p class="fx-error" role="alert">'+esc(error)+' <button data-action="reload" class="fx-text">重试</button></p>':'')+'<div class="fx-table-scroll"><table class="fx-directory"><thead><tr><th>Function</th><th>I/O Signature</th><th>执行模式</th><th>实现方式</th><th>版本</th><th>发布状态</th><th>Groups</th></tr></thead><tbody>'+shown.map(d=>'<tr><td><button class="fx-open" data-action="open" data-key="'+esc(keyOf(d))+'">'+esc(d.spec.name)+'</button><code>'+esc(d.spec.id)+'</code></td><td><code>'+esc(signature(d))+'</code></td><td>'+modeBadge(d)+'</td><td><span class="fx-pill '+(status(d)==='未绑定'?'neutral':'')+'">'+esc(status(d))+'</span>'+(status(d)==='未绑定'?'<small class="fx-draft">'+esc({expression:'Expression',python:'Python',registered:'Registered'}[d.implementation.kind])+'</small>':'')+'</td><td><code>'+esc(d.spec.version)+'</code><small class="fx-draft">r'+d.revision+'</small></td><td>'+publication(d)+'</td><td><div class="fx-group-badges">'+membership(d).map(g=>'<span>'+esc(g.name)+'</span>').join('')+'</div><button class="fx-text" data-action="membership" data-key="'+esc(keyOf(d))+'">调整分组</button></td></tr>').join('')+'</tbody></table>'+(!list.length?'<p class="fx-empty">'+(loading?'正在读取 Functions…':error?'读取失败，请重试。':'暂无匹配的 Functions。')+'</p>':'')+'</div>'+pagination(list.length,pages);
    }
    function update(event){
      const t=event.target;
      if(t.name==='catalogPageSize'){
        catalogPageSize=Number(t.value);catalogPage=1;render();
        host.querySelector('[name="catalogPageSize"]')?.focus();return;
      }
      if(t.matches('[data-search]')){catalogPage=1;search=t.value;const position=t.selectionStart;render();const input=host.querySelector('[data-search]');input.focus();input.setSelectionRange(position,position);return}
      const selector=['[data-group]','[data-kind-filter]','[data-mode-filter]','[data-object-filter]'].find(attr=>t.matches(attr));
      if(selector){
        catalogPage=1;
        if(t.hasAttribute('data-group')){group=t.value;config.onGroup?.(group)}
        else if(t.hasAttribute('data-mode-filter'))modeFilter=t.value;
        else if(t.hasAttribute('data-object-filter')){objectFilter=t.value;config.onObject?.(objectFilter)}
        else filter=t.value;
        render();host.querySelector(selector)?.focus();return;
      }
      if(!current)return;
      if(t.hasAttribute('data-scope-search')){scopeSearch=t.value;const pos=t.selectionStart;render();const input=host.querySelector('[data-scope-search]');input.focus();input.setSelectionRange(pos,pos);return}
      if(t.dataset.test){if(t.dataset.test==='inputs')testInputs=t.value;else expected=t.value;setDirty(dirty);return}
      if(t.hasAttribute('data-test-port')){
        let inputs;try{inputs=JSON.parse(testInputs)}catch(_){inputs={}}
        const p=current.spec.inputs[Number(t.dataset.testPort)],v=types.find(v=>v.id===p.value_type_ref&&v.version===p.value_type_version);
        if(t.value==='')delete inputs[p.name];else if(portKind(p)!=='value')inputs[p.name]=portKind(p)==='object_snapshot'?{snapshot_id:t.value}:{object_id:t.value};else if(p.type==='boolean'||v?.constraints?.enum)inputs[p.name]=JSON.parse(t.value);else inputs[p.name]=['double','integer','long','decimal'].includes(p.type)?Number(t.value):t.value;
        testInputs=JSON.stringify(inputs,null,2);setDirty(dirty);return;
      }
      if(locked())return;
      if(t.hasAttribute('data-mode')){
        if(current.spec.mode===t.value)return;
        const incompatible=t.value==='calculation'&&(current.spec.allowed_reads.length||current.spec.inputs.concat(current.spec.outputs).some(p=>['object_ref','object_set'].includes(portKind(p))));
        if(incompatible){setError('请先移除读取范围与动态对象引用，再切换为纯计算。');render();return}
        current.spec.mode=t.value;current.spec.deterministic=t.value==='calculation';
        if(isQuery()){current.spec.ontology_version ||= catalog.version;if(current.implementation.kind==='expression')current.implementation.kind='python'}
        normalizeOntologyVersion();setDirty(true);render();return;
      }
      if(t.hasAttribute('data-read-object')){
        const id=t.dataset.readObject;let scope=current.spec.allowed_reads.find(r=>r.object_type===id);
        if(t.hasAttribute('data-read-property')||t.hasAttribute('data-read-link')){if(!scope)return;const kind=t.hasAttribute('data-read-property')?'properties':'links',key=t.dataset.readProperty||t.dataset.readLink;scope[kind]=t.checked?[...new Set(scope[kind].concat(key))]:scope[kind].filter(v=>v!==key)}
        else if(t.checked&&!scope)current.spec.allowed_reads.push({object_type:id,properties:[],links:[]});else if(!t.checked)current.spec.allowed_reads=current.spec.allowed_reads.filter(r=>r.object_type!==id);
        current.spec.ontology_version ||= catalog.version;setDirty(true);render();return;
      }
      if(t.dataset.field)current.spec[t.dataset.field]=t.value;
      if(t.dataset.port){const p=current.spec[t.dataset.port][Number(t.dataset.index)];if(t.dataset.prop==='value_type'){const v=types.find(v=>v.id+'@'+v.version===t.value);if(v){p.kind='value';p.value_type_ref=v.id;p.value_type_version=v.version;p.type=v.base_type;delete p.object_type_ref}else{const [kind,id]=t.value.split(':');p.kind=kind||'value';p.object_type_ref=id||'';p.value_type_ref='';p.value_type_version='';p.type=kind||''}normalizeOntologyVersion()}else{if(t.dataset.port==='inputs'&&t.dataset.prop==='name'){try{const inputs=JSON.parse(testInputs);if(p.name!==t.value&&Object.hasOwn(inputs,p.name)){inputs[t.value]=inputs[p.name];delete inputs[p.name];testInputs=JSON.stringify(inputs,null,2)}}catch(_){}}p[t.dataset.prop]=t.type==='checkbox'?t.checked:t.value}}
      if(t.dataset.implementation){
        if(t.dataset.implementation==='kind'&&current.implementation.kind!==t.value){const impl=current.implementation;if((impl.source||impl.body||impl.reference)&&!window.confirm('切换实现方式会清空当前实现内容。是否继续？')){render();return}current.implementation={kind:t.value,source:'',body:'',entry_point:'',reference:''};setDirty(true);render();return}
        current.implementation[t.dataset.implementation]=t.value;
      }
      setDirty(true);const sig=host.querySelector('[data-signature]');if(sig)sig.textContent=signature(current);
    }
    function normalizeOntologyVersion(){if(isQuery()||current.spec.inputs.concat(current.spec.outputs).some(p=>portKind(p)!=='value'))current.spec.ontology_version ||= catalog.version;else current.spec.ontology_version=''}
    function validate(){
      if(!/^[A-Za-z][A-Za-z0-9_]*$/.test(current.spec.id)||!current.spec.name.trim()||!/^\d+\.\d+\.\d+(?:-[\w.-]+)?$/.test(current.spec.version))throw Error('请填写名称、有效 API 标识及版本（如 0.1.0）。');
      if(['test','catalog'].includes(current.spec.id))throw Error('test 与 catalog 为保留标识。');
      
      if(!current.spec.outputs.length)throw Error('请定义返回值。');
      for(const ports of [current.spec.inputs,current.spec.outputs]){const names=new Set();for(const p of ports){if(!/^[A-Za-z][A-Za-z0-9_]*$/.test(p.name)||['true','false'].includes(p.name)||names.has(p.name))throw Error('参数或返回值名称无效、重复。');names.add(p.name);if(portKind(p)==='value'){if(!types.some(v=>v.id===p.value_type_ref&&v.version===p.value_type_version))throw Error('标量参数和返回值需要绑定已注册的 Value Type 版本。')}else{if(!catalog.objects.some(o=>o.id===p.object_type_ref))throw Error('请绑定当前目录中的 Object Type。');if(!isQuery()&&portKind(p)!=='object_snapshot')throw Error('纯计算仅允许固定对象快照。')}}}
      if((isQuery()||current.spec.inputs.concat(current.spec.outputs).some(p=>portKind(p)!=='value'))&&(!catalog.version||current.spec.ontology_version!==catalog.version))throw Error('本体版本未固定或已经改变，请重新选择类型与读取范围。');
      if(current.implementation.kind==='expression'&&(current.spec.outputs.length!==1||isQuery()))throw Error('Expression 仅支持纯计算与一个返回值。');
    }
    async function save(){if(locked()||saving||testing)return;setError('');try{validate();saving=true;render();const creating=!saved||keyOf(current)!==saved;let next;
      if(isDemo){const latest=JSON.parse(localStorage.getItem(storageKey)||JSON.stringify(seed())),old=latest.find(d=>keyOf(d)===keyOf(current));if((creating&&old)||(!creating&&(!old||old.revision!==current.revision)))throw Error('草稿已在其他页面修改或版本已存在，请重新打开。');next=copy(current);next.revision=(old?.revision||0)+1;next.updated_at=new Date().toISOString();next.binding_status=canRun()&&current.implementation.source.trim()?'ready':'implementation_pending';next.spec.status='draft';if(next.implementation.kind==='python'&&next.implementation.body)next.implementation.entry_point=next.spec.id;const nextRows=[next,...latest.filter(d=>keyOf(d)!==keyOf(next))];const previous=localStorage.getItem(storageKey);localStorage.setItem(storageKey,JSON.stringify(nextRows));if(window.CognitiveWorkspace&&!CognitiveWorkspace.recordDraft('function:'+keyOf(next),next.spec.name,'Function',next)){previous===null?localStorage.removeItem(storageKey):localStorage.setItem(storageKey,previous);throw Error('变更草稿未保存，当前表单已保留。')}rows=nextRows
      }else{next=await api(creating?'functions':'functions/'+encodeURIComponent(current.spec.id),creating?'POST':'PATCH',current);rows=[next,...rows.filter(d=>keyOf(d)!==keyOf(next))]}
      current=prepare(next);saved=keyOf(next);changeVersion=false;setDirty(false);result=null;
    }catch(e){formError=e.message}finally{saving=false;if(active)render()}}
    async function test(){if(testing||saving||!canRun())return;result=null;resultStamp='';setError('');try{validate();const inputs=JSON.parse(testInputs),expect=expected.trim()?JSON.parse(expected):undefined;if(!inputs||typeof inputs!=='object'||Array.isArray(inputs))throw Error('测试输入必须为 JSON 对象。');if(expect!==undefined&&(!expect||typeof expect!=='object'||Array.isArray(expect)))throw Error('预期输出必须为 JSON 对象。');testing=true;const snapshot=copy(current),at=stamp();snapshot.spec.status='draft';render();const response=await api('functions/test','POST',{definition:snapshot,inputs,...(expect===undefined?{}:{expected:expect})});if(active){if(at===stamp()){result=response;resultStamp=at}else{result=null;formError='运行期间定义或输入已改变，请重新运行。'}}}catch(e){formError=e instanceof SyntaxError?'JSON 格式错误，请检查输入与预期。':e.message}finally{testing=false;if(active)render()}}
    async function membershipDialog(d){const asset={kind:'function',id:d.spec.id,version:d.spec.version};if(isDemo){window.CognitiveGroups?.editMembership(asset);return}
      try{const latest=(await api('groups')).items,dialog=document.createElement('dialog');dialog.className='fx-membership-dialog';dialog.innerHTML=`<form><h2>调整 Groups</h2>${latest.map(g=>`<label><input type="checkbox" value="${esc(g.id)}" ${g.members.some(m=>m.kind===asset.kind&&m.id===asset.id&&m.version===asset.version)?'checked':''}> ${esc(g.name)}</label>`).join('')||'<p>暂无 Groups，请先在管理与设置创建。</p>'}<p role="alert"></p><footer><button type="button" class="fx-button">取消</button><button class="fx-button primary" type="submit">保存</button></footer></form>`;document.body.append(dialog);dialog.querySelector('button[type=button]').onclick=()=>dialog.close();dialog.addEventListener('close',()=>dialog.remove(),{once:true});dialog.querySelector('form').onsubmit=async e=>{e.preventDefault();try{await api('groups/membership','POST',{asset,changes:latest.map(g=>({id:g.id,revision:g.revision,selected:dialog.querySelector(`input[value="${CSS.escape(g.id)}"]`).checked}))});groups=(await api('groups')).items;dialog.close();render()}catch(error){dialog.querySelector('[role=alert]').textContent=error.message}};dialog.showModal()}catch(e){error=e.message;render()}
    }
    host.addEventListener('input',event=>{if(event.target.tagName!=='SELECT'&&!['checkbox','radio'].includes(event.target.type))update(event)},{signal:events.signal});host.addEventListener('change',event=>{if(event.target.tagName==='SELECT'||['checkbox','radio'].includes(event.target.type))update(event)},{signal:events.signal});
    // Select/checkbox input events also fire before change; process them only once.
    host.addEventListener('click',event=>{const button=event.target.closest('[data-action]');if(!button||button.disabled)return;const action=button.dataset.action;
      if(action==='previous'||action==='next'){
        catalogPage+=action==='next'?1:-1;
        render();
        const pager=host.querySelector('.fx-pagination');
        (pager.querySelector(`[data-action="${action}"]:enabled`)||pager.querySelector('button:enabled'))?.focus();
        return;
      }
      if(action==='create')create();if(action==='reload')void load();if(action==='open'){const d=rows.find(d=>keyOf(d)===button.dataset.key);if(d)select(d)}
      if(action==='back'&&discard()){current=null;setDirty(false);formError='';render();config.onSelect?.('')}
      if(action==='tab'){tab=button.dataset.tab;render()}
      if(action==='history'){historyKey=button.dataset.key;render()}
      if(action==='test-view'){testView=button.dataset.view;render()}
      if(action==='published-guard')setError('已发布的函数契约不可修改。请先创建新版本草稿。');
      if(action==='fork'&&!readOnly){current=copy(current);current.revision=0;current.spec.status='draft';current.spec.version=current.spec.version.replace(/^(\d+)\.(\d+)\.(\d+)$/,(_,a,b)=>a+'.'+(Number(b)+1)+'.0');changeVersion=true;setDirty(true);tab='definition';render();host.querySelector('[data-field=version]').focus()}
      if(action==='add-port'&&!locked()){current.spec[button.dataset.kind].push({name:'',type:'',required:true,value_type_ref:'',value_type_version:''});setDirty(true);render()}
      if(action==='remove-port'&&!locked()){const removed=current.spec[button.dataset.kind].splice(Number(button.dataset.index),1)[0];if(button.dataset.kind==='inputs'){try{const inputs=JSON.parse(testInputs);delete inputs[removed.name];testInputs=JSON.stringify(inputs,null,2)}catch(_){}}normalizeOntologyVersion();setDirty(true);render()}
      if(action==='save')void save();if(action==='test')void test();if(action==='membership'){const d=rows.find(d=>keyOf(d)===button.dataset.key);if(d)void membershipDialog(d)}if(action==='change')config.onRequestChange?.();
    },{signal:events.signal});
    window.addEventListener('cognitive-groups-changed',()=>{if(isDemo&&!current){groups=window.CognitiveGroups?.read().groups||[];render()}},{signal:events.signal});
    const beforeUnload=event=>{if(dirty){event.preventDefault();event.returnValue=''}};window.addEventListener('beforeunload',beforeUnload,{signal:events.signal});
    void load();return {isDirty:()=>dirty,destroy(){active=false;events.abort();requestEvents.abort();host.replaceChildren()}};
  }
  window.CognitiveFunctionWorkbench={mount};
  function boot(){const host=document.querySelector('[data-function-workbench]');if(!host)return;const q=new URLSearchParams(location.search),ws=window.CognitiveWorkspace;const scope=q.get('ux_scope')||'project';const workspace=q.get('workspace_id')||'demo-supervision';mount(host,{demo:q.get('ux_demo')==='1',scope:{scope,...(scope==='enterprise'?{}:{workspace_id:workspace})},group:q.get('group')||'',objectType:q.get('object_type')||'',functionId:q.get('function_id')||'',version:q.get('version')||'',onObject(value){const url=new URL(location.href);value?url.searchParams.set('object_type',value):url.searchParams.delete('object_type');history.replaceState(null,'',url)},readOnly:ws?.readOnly,onGroup(value){const url=new URL(location.href);value?url.searchParams.set('group',value):url.searchParams.delete('group');history.replaceState(null,'',url)},onRequestChange(){location.href=ws.url('functions.html',{change:true,demo:q.get('ux_demo')==='1'})}})}
  if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',boot,{once:true});else boot();
})();
