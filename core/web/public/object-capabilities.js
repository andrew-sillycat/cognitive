/* Shared Object 360 view. Read model only; declarations never grant access. */
(() => {
  const esc=v=>String(v??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  const tabs=[['schema','Schema','属性与关系'],['actions','Action Types','行动与状态流转'],['queries','Functions','本体查询'],['logics','Logic','业务规则']];
  const source=s=>({ontology_snapshot:'本体快照',function_registry:'Function 注册库',ux_fixture:'交互样例',local_draft:'本地草稿'}[s]||s);
  function mount(host,config){
    let active=true,tab=tabs.some(t=>t[0]===config.initialTab)?config.initialTab:'schema',data=null,error='',loading=true;
    const events=new AbortController(),object=config.objectType,scope=config.scope||{scope:'enterprise'};
    const ns=new URLSearchParams(scope).toString(),endpointQuery=new URLSearchParams({...scope,...(config.ontologyVersion?{ontology_version:config.ontologyVersion}:{})}).toString(),fetcher=config.apiFetch||fetch;
    const read=key=>{const raw=localStorage.getItem(key);if(!raw)return [];const rows=JSON.parse(raw);if(!Array.isArray(rows))throw Error('本地草稿格式错误，原数据已保留。');return rows};
    function demo(){
      const queries=read('cognitive-functions-demo-v1:'+ns).filter(d=>d.spec.mode==='ontology_query'&&d.spec.allowed_reads?.some(r=>r.object_type===object)).map(d=>{const r=d.spec.allowed_reads.find(r=>r.object_type===object);return{id:d.spec.id,name:d.spec.name,version:d.spec.version,status:d.spec.status,source:'local_draft',reasons:['allowed_reads.object_type'],properties:r.properties,links:r.links,ontology_version:d.spec.ontology_version}});
      // These two transitions are the same explicit UX declarations displayed
      // by the existing Task Action directory, never inferred from SQL or prose.
      const actions=object==='Task'?[{id:'send-reminder',name:'发送催办通知',version:'',status:'可建议',source:'ux_fixture',reasons:['target_entity'],transitions:[{object_type:'Task',property:'status',from:'执行中',to:'已催办'}]},{id:'mark-overdue',name:'标记任务逾期',version:'',status:'可建议',source:'ux_fixture',reasons:['target_entity'],transitions:[{object_type:'Task',property:'status',from:'执行中',to:'已逾期'}]}]:[];
      for(const d of read('cognitive-kos-action-drafts-v1')){
        if(d.scope!==scope.scope||d.workspace_id!==(scope.workspace_id||'')||d.object_ref!==object)continue;
        actions.push({id:d.key,name:d.name,version:'',status:'draft',source:'local_draft',reasons:['object_ref'],transitions:d.state_from&&d.state_to?[{object_type:object,property:'status',from:d.state_from,to:d.state_to}]:[]});
      }
      return{object_type:object,ontology_version:object==='Task'?'task@8-draft':'',actions,queries,logics:[],relations:object==='Task'?[{id:'contains',name:'包含',source:'SpecialItem',target:'Task',cardinality:'1:N'},{id:'assigned_to',name:'分配给',source:'Task',target:'UnitHolder',cardinality:'1:N'}]:[],coverage:{function_registry_available:true,note:'交互样例与当前 Scope 的本地草稿。未接入完整引用索引，清单不代表实际访问记录。'}};
    }
    async function load(){
      loading=true;error='';data=null;render();
      try{
        if(config.demo)data=demo();
        else{const response=await fetcher('/api/cognitive/entity-types/'+encodeURIComponent(object)+'/capabilities?'+endpointQuery,{signal:events.signal,headers:{Accept:'application/json'}});if(!response.ok)throw Error('能力索引读取失败 ('+response.status+')');if(!response.headers.get('content-type')?.includes('application/json'))throw Error('能力索引服务未连接');data=await response.json()}
      }catch(e){if(!active)return;error=e.message}finally{loading=false;if(active){render();if(data)config.onData?.(data)}}
    }
    function lifecycle(rows){
      const edges=rows.flatMap(a=>(a.transitions||[]).filter(t=>t.object_type===object&&t.property&&t.from&&t.to).map(t=>({...t,action:a})));
      if(!edges.length)return '<div class="oc-empty compact">尚无显式状态转换声明。Action 的效果与前置条件可在下方查看。</div>';
      return '<div class="oc-state-graph" aria-label="已声明状态流转">'+edges.map(t=>'<div class="oc-transition"><span class="oc-state">'+esc(t.from)+'</span><div class="oc-transition-edge"><small>'+esc(t.property)+'</small><b>'+esc(t.action.name)+'</b><span aria-hidden="true">⟶</span></div><span class="oc-state target">'+esc(t.to)+'</span></div>').join('')+'</div>';
    }
    function list(){
      const rows=data[tab]||[],title=tabs.find(t=>t[0]===tab)[2];
      const intro=tab==='queries'?'只列出显式声明允许读取此对象的 Ontology Query；输入或返回对象引用本身不代表读取。':tab==='actions'?'依据目标对象、写入目标与状态转换声明反查；此处查看定义，不执行行动。':'依据适用对象、读写声明及 Action 的规则绑定反查。';
      return '<section class="oc-panel"><header><div><small>'+esc(object)+' / CAPABILITIES</small><h2>'+title+' <span>'+rows.length+'</span></h2><p>'+intro+'</p></div><button class="oc-button" data-oc-action="directory">打开目录 ↗</button></header>'+(tab==='actions'?lifecycle(rows):'')+'<div class="oc-table-scroll"><table><thead><tr><th>能力资产</th><th>'+(tab==='queries'?'声明读取范围':'关联依据')+'</th><th>版本 / 状态</th><th>定义来源</th><th></th></tr></thead><tbody>'+rows.map((r,i)=>'<tr><td><b>'+esc(r.name||r.id)+'</b><code>'+esc(r.id)+'</code></td><td>'+(tab==='queries'?'<div class="oc-tags">'+(r.properties||[]).map(p=>'<code>'+esc(p)+'</code>').join('')+'</div><small>Links · '+esc((r.links||[]).join(', ')||'未声明')+'</small>':'<div class="oc-tags">'+r.reasons.map(p=>'<code>'+esc(p)+'</code>').join('')+'</div>')+'</td><td><code>'+esc(r.version||'未声明版本')+'</code><span class="oc-status">'+esc(r.status||'未声明状态')+'</span>'+(r.ontology_version?'<small>Ontology '+esc(r.ontology_version)+(r.ontology_version!==data.ontology_version?' · 需核对版本':'')+'</small>':'')+'</td><td>'+source(r.source)+'</td><td><details><summary>契约</summary><pre>'+esc(JSON.stringify(r,null,2))+'</pre></details>'+(tab==='queries'&&['function_registry','local_draft'].includes(r.source)?'<button class="oc-text" data-oc-action="open" data-index="'+i+'">编辑定义 ↗</button>':'')+'</td></tr>').join('')+'</tbody></table></div>'+(!rows.length?'<div class="oc-empty">当前覆盖范围内没有匹配声明</div>':'')+'</section>';
    }
    function render(){
      if(!active)return;
      host.innerHTML='<nav class="oc-tabs" aria-label="对象能力视图" role="tablist">'+tabs.map(([id,en,zh])=>'<button role="tab" id="oc-tab-'+id+'" aria-controls="'+(id==='schema'?'objectSchemaPanel':'objectCapabilitiesPanel')+'" aria-selected="'+(tab===id)+'" data-oc-tab="'+id+'"><b>'+en+'</b><span>'+zh+'</span>'+(id!=='schema'&&data?'<em>'+data[id].length+'</em>':'')+'</button>').join('')+'</nav><div id="objectCapabilitiesPanel" role="tabpanel" aria-labelledby="oc-tab-'+tab+'" '+(tab==='schema'?'hidden':'')+'>'+(loading?'<div class="oc-empty">正在读取能力声明…</div>':error?'<div class="oc-empty" role="alert">'+esc(error)+' <button class="oc-text" data-oc-action="reload">重试</button></div>':tab==='schema'?'':list())+'</div><p class="oc-coverage">'+(data?esc(data.coverage.note)+(data.coverage.function_registry_available?'':' Function 注册库尚未连接。'):error?esc(error):'正在读取声明索引…')+'</p>';
      config.onTab?.(tab);
    }
    function navigate(item){config.onNavigate?.(tab,item)}
    host.addEventListener('click',e=>{const t=e.target.closest('[data-oc-tab],[data-oc-action]');if(!t)return;if(t.dataset.ocTab){tab=t.dataset.ocTab;render();config.onTabChange?.(tab)}else if(t.dataset.ocAction==='reload')void load();else navigate(t.dataset.ocAction==='open'?data[tab][Number(t.dataset.index)]:null)},{signal:events.signal});
    host.addEventListener('keydown',e=>{const t=e.target.closest('[data-oc-tab]');if(!t||!['ArrowLeft','ArrowRight','Home','End'].includes(e.key))return;e.preventDefault();const i=tabs.findIndex(row=>row[0]===tab),next=e.key==='Home'?0:e.key==='End'?3:(i+(e.key==='ArrowRight'?1:3))%4;tab=tabs[next][0];render();host.querySelector('[data-oc-tab="'+tab+'"]').focus();config.onTabChange?.(tab)},{signal:events.signal});
    window.addEventListener('storage',()=>void load(),{signal:events.signal});
    void load();return{setTab(value,notify=true){if(tabs.some(t=>t[0]===value)){tab=value;render();if(notify)config.onTabChange?.(tab)}},destroy(){active=false;events.abort();host.replaceChildren()}};
  }
  function relations(rows){return '<div class="oc-panel oc-table-scroll"><table><thead><tr><th>Link Type</th><th>源对象</th><th></th><th>目标对象</th><th>数量关系</th></tr></thead><tbody>'+rows.map(r=>'<tr><td><b>'+esc(r.name||r.id)+'</b><code>'+esc(r.id)+'</code></td><td><code>'+esc(r.source)+'</code></td><td>→</td><td><code>'+esc(r.target)+'</code></td><td><code>'+esc(r.cardinality)+'</code></td></tr>').join('')+'</tbody></table>'+(!rows.length?'<div class="oc-empty">当前快照没有匹配关系声明</div>':'')+'</div>'}
  window.CognitiveObjectCapabilities={mount,relations};
})();
