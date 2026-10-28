// Shared discovery metadata for explicitly registered HTML examples.
// Production Vue pages use /api/cognitive/groups and the SQL repository.
(() => {
  const query=new URLSearchParams(location.search),legacyKey='cognitive-object-type-groups-demo-v1';
  const scope=query.get('ux_scope')||'project',workspace=query.get('workspace_id')||'demo-supervision';
  const storageKey='cognitive-asset-groups-demo-v2:'+scope+':'+(scope==='enterprise'?'enterprise':workspace);
  const esc=value=>String(value??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  const ref=(kind,id,version='')=>({kind,id,...(version?{version}:{})});
  const same=(a,b)=>a.kind===b.kind&&a.id===b.id&&(a.version||'')===(b.version||'');
  const objectRefs=keys=>keys.map(key=>ref('object_type',key));
  function seed(){
    const group=(id,name,objects=[],terms=[],values=[])=>({id,name,description:'',owner:'demo-maintainer',members:[...objectRefs(objects),...terms.map(id=>ref('terminology',id)),...values.map(([id,version='1.0.0'])=>ref('value_type',id,version))]});
    return {revision:0,groups:[
      group('government','政务协同',['Position','Place','Action','PolicyBasis','Meeting','Resolution','SubmissionRequest','ConsultationRequest','Requirement','Task','Organization','Department','User','Review','Document'],['t4','t7']),
      group('followup','督办协同',['Task','Organization','Department','User','Document','Reminder','DeadlineRule'],['t8']),
      group('evidence','证据与审查',['EvidenceSpan','Document','PolicyBasis','Review'],['t10']),
      group('organization','组织与责任',['Organization','Department','User','Position','Task'],['t5'],[['DS-ORG-001']]),
      group('measurement','统计与口径',['MetricDefinition','Task','Department'],['t9']),
      group('customer','客户与主体',[],[],[['DS-CUST-001'],['DS-CUST-003'],['DS-CUST-002'],['DS-ID-001'],['DS-ID-002'],['DS-MOB-001'],['DS-EMAIL-001'],['DS-ORG-001']]),
      group('finance','交易与财务',[],[],[['DS-AMT-001','2.1.0'],['DS-AMT-002'],['DS-AMT-003'],['DS-CUR-001']]),
      group('common','公共基础',[],[],[['DS-DATE-001'],['DS-IND-001']]),
      group('urban','城市治理',[],['t1','t2']),group('resources','资产管理',[],['t3']),group('innovation','重点片区与创新',[],['t6'])
    ],audit:[]};
  }
  function read(){
    const raw=localStorage.getItem(storageKey);if(raw){const value=JSON.parse(raw);if(!Array.isArray(value.groups)||!Number.isInteger(value.revision)||value.groups.some(g=>!Array.isArray(g.members)))throw Error('分组记录不完整，原数据已保留。');return value}
    const value=seed();
    // Legacy data was unscoped. Import only into the project example, retain original bytes.
    if(scope==='project'){
      const rawLegacy=localStorage.getItem(legacyKey);
      if(rawLegacy){const legacy=JSON.parse(rawLegacy);if(!Array.isArray(legacy.groups))throw Error('旧分组记录无法迁移，原数据已保留。');const legacyIDs=new Set(legacy.groups.map(g=>g.id));value.groups=value.groups.filter(g=>!['government','followup','evidence','organization','measurement'].includes(g.id)||legacyIDs.has(g.id));for(const old of legacy.groups){let g=value.groups.find(g=>g.id===old.id);if(!g){g={id:old.id,members:[]};value.groups.push(g)}Object.assign(g,{name:old.name,description:old.description||'',owner:old.owner||'demo-maintainer',members:[...g.members.filter(m=>m.kind!=='object_type'),...old.member_refs.map(id=>ref('object_type',id.replace(/^object:\/\//,'')))]})}value.audit=legacy.audit||[]}
    }
    localStorage.setItem(storageKey,JSON.stringify(value));return value;
  }
  function commit(next,revision,action){const latest=read();if(latest.revision!==revision)throw Error('分组已在其他页面更新，请重新打开后保存。');next.revision=revision+1;next.audit=[...(latest.audit||[]),{action,at:new Date().toISOString()}];localStorage.setItem(storageKey,JSON.stringify(next));window.dispatchEvent(new Event('cognitive-groups-changed'));return next}
  const groupsFor=asset=>read().groups.filter(g=>g.members.some(m=>same(m,asset)));
  function selected(){return (new URL(location.href).searchParams.get('group')||'').split(',').filter(Boolean)}
  function matches(asset,ids=selected()){if(!ids.length)return true;const gs=groupsFor(asset);return ids.includes('ungrouped')&&!gs.length||gs.some(g=>ids.includes(g.id))}
  function choose(ids){const url=new URL(location.href);if(ids.length)url.searchParams.set('group',ids.join(','));else url.searchParams.delete('group');url.searchParams.delete('category');url.searchParams.delete('page');history.replaceState(null,'',url);window.dispatchEvent(new Event('cognitive-group-filter'))}
  const name=kind=>({terminology:'Terminology',value_type:'Value Types',object_type:'Object Types',logic:'Logic',link_type:'Link Types',action_type:'Action Types',function:'Functions'}[kind]||kind);
  function managerURL(){return window.CognitiveWorkspace?.url('groups.html?ux_demo=1')||'groups.html?ux_demo=1'}
  function renderDirectory(host,kind,assets,q='',multiple=false){
    const state=read(),ids=selected(),count=g=>assets.filter(asset=>g.members.some(m=>same(m,asset))).length;
    const button=(id,label,n,cls='')=>multiple&&id!=='all'?`<label class="otg-filter-option"><input type="checkbox" data-group="${esc(id)}" ${ids.includes(id)?'checked':''}><span>${esc(label)}</span><b>${n}</b></label>`:`<button type="button" class="std-tree-node ${cls}" data-group="${esc(id)}" ${ids.includes(id)||id==='all'&&!ids.length?'aria-current="true"':''}><span>${esc(label)}</span><b>${n}</b></button>`;
    const filtered=state.groups.filter(g=>(g.name+' '+g.description).toLowerCase().includes(q.trim().toLowerCase()));
    host.innerHTML=button('all','全部 '+name(kind),assets.length,'std-tree-all')+filtered.map(g=>button(g.id,g.name,count(g))).join('')+button('ungrouped','未分组',assets.filter(a=>!groupsFor(a).length).length,'std-tree-unassigned')+(!filtered.length?'<p class="std-tree-empty">没有匹配的分组</p>':'')+`<a class="ag-manage" href="${esc(managerURL())}">管理分组 ↗</a>`;
    host.onclick=event=>{const target=event.target.closest('button[data-group]');if(target)choose(target.dataset.group==='all'?[]:[target.dataset.group])};
    host.onchange=event=>{if(multiple&&event.target.matches('input[data-group]')){const next=new Set(selected());if(event.target.checked)next.add(event.target.dataset.group);else next.delete(event.target.dataset.group);choose([...next])}};
  }
  function modal(title){const dialog=document.createElement('dialog');dialog.className='otg-dialog';dialog.innerHTML='<form><header><h2></h2><button type="button" aria-label="关闭分组面板">×</button></header><div class="otg-dialog-body"></div><p class="otg-error" role="alert"></p><footer><button type="button" data-cancel>取消</button><button type="submit" class="otg-button primary">保存</button></footer></form>';dialog.querySelector('h2').textContent=title;dialog.querySelector('header button').onclick=()=>dialog.close();dialog.querySelector('[data-cancel]').onclick=()=>dialog.close();dialog.addEventListener('close',()=>dialog.remove(),{once:true});document.body.append(dialog);return dialog}
  function editMembership(asset){
    const state=read(),dialog=modal('调整分组 · '+asset.id),form=dialog.querySelector('form');
    dialog.querySelector('.otg-dialog-body').innerHTML=state.groups.map(g=>`<label class="otg-membership-option"><input type="checkbox" name="groups" value="${esc(g.id)}" ${g.members.some(m=>same(m,asset))?'checked':''}><span>${esc(g.name)}</span></label>`).join('')||'<p>暂无分组，请先到管理与设置创建。</p>';
    form.onsubmit=event=>{event.preventDefault();try{const ids=new Set(new FormData(form).getAll('groups'));for(const g of state.groups){g.members=g.members.filter(m=>!same(m,asset));if(ids.has(g.id))g.members.push(asset)}commit(state,state.revision,'membership');dialog.close()}catch(e){dialog.querySelector('.otg-error').textContent=e.message}};dialog.showModal();
  }
  function editGroup(existing){
    const state=read(),dialog=modal(existing?'维护分组':'新建分组'),form=dialog.querySelector('form');
    dialog.querySelector('.otg-dialog-body').innerHTML='<label>名称<input name="name" required maxlength="192"></label><label>用途说明<textarea name="description" maxlength="2000"></textarea></label>';
    form.elements.name.value=existing?.name||'';form.elements.description.value=existing?.description||'';
    form.onsubmit=event=>{event.preventDefault();try{const label=form.elements.name.value.trim();if(!label||state.groups.some(g=>g.id!==existing?.id&&g.name.toLocaleLowerCase()===label.toLocaleLowerCase()))throw Error('请填写不重复的分组名称。');const value=existing?state.groups.find(g=>g.id===existing.id):{id:crypto.randomUUID(),members:[],owner:'demo-maintainer'};Object.assign(value,{name:label,description:form.elements.description.value.trim()});if(!existing)state.groups.push(value);commit(state,state.revision,existing?'update':'create');dialog.close()}catch(e){dialog.querySelector('.otg-error').textContent=e.message}};
    if(existing){const button=document.createElement('button');button.type='button';button.className='otg-delete';button.textContent='移除分组';button.onclick=()=>{if(!confirm('仅移除分组与成员关联，保留所有资产定义。'))return;try{state.groups=state.groups.filter(g=>g.id!==existing.id);commit(state,state.revision,'delete');dialog.close()}catch(e){dialog.querySelector('.otg-error').textContent=e.message}};dialog.querySelector('footer').prepend(button)}dialog.showModal();
  }
  window.CognitiveGroups={commit,read,groupsFor,matches,choose,selected,renderDirectory,editMembership,editGroup,managerURL,ref,same,storageKey};
  window.addEventListener('storage',event=>{if(event.key===storageKey)window.dispatchEvent(new Event('cognitive-groups-changed'))});
})();
