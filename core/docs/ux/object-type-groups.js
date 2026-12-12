// Object Types presents the shared Groups; it owns no separate group repository.
(() => {
 function boot(){
  const query=new URLSearchParams(location.search),table=document.getElementById('entityTableBody');
  if(query.get('fixture')!=='government-kos-object-catalog'||!table||document.body.classList.contains('kos-catalog-context-pending'))return;
  const groups=window.CognitiveGroups,objects=[...table.rows].map(row=>({row,ref:{kind:'object_type',id:row.dataset.localDraft?'draft://'+row.dataset.localDraft:row.querySelector('.t-name').childNodes[0].textContent.trim()}}));
  const picker=document.createElement('details');picker.className='otg-filter';picker.innerHTML='<summary aria-label="筛选 Groups"><span>分组</span><b data-filter-count>全部</b></summary><div class="otg-filter-panel"><input class="otg-group-search" aria-label="搜索分组" placeholder="搜索分组…"><div class="otg-group-list"></div></div>';
  document.getElementById('entityDomainFilter').before(picker);
  const manage=document.createElement('a');manage.className='otg-button';manage.textContent='管理分组';manage.href=groups.managerURL();document.querySelector('.object-catalog-head').append(manage);
  function render(){
   groups.renderDirectory(picker.querySelector('.otg-group-list'),'object_type',objects.map(item=>item.ref),picker.querySelector('input').value,true);
   const selected=groups.selected();picker.querySelector('[data-filter-count]').textContent=selected.length?selected.map(id=>id==='ungrouped'?'未分组':groups.read().groups.find(g=>g.id===id)?.name||'已移除').join(' / '):'全部';
   for(const object of objects){let badges=object.row.querySelector('.otg-badges');if(!badges){badges=document.createElement('div');badges.className='otg-badges';object.row.cells[0].append(badges)}badges.replaceChildren();for(const group of groups.groupsFor(object.ref)){const badge=document.createElement('button');badge.type='button';badge.className='otg-chip';badge.textContent=group.name;badge.onclick=event=>{event.stopPropagation();groups.choose([group.id])};badges.append(badge)}const button=document.createElement('button');button.type='button';button.className='otg-membership';button.textContent='调整分组';button.onclick=event=>{event.stopPropagation();groups.editMembership(object.ref)};badges.append(button)}
   renderEntityPage();
  }
  window.CognitiveObjectGroups={matchesRow(row){const object=objects.find(item=>item.row===row);return object?groups.matches(object.ref):true}};
  picker.querySelector('input').oninput=render;window.addEventListener('cognitive-group-filter',()=>{changeEntityPage(-Number.MAX_SAFE_INTEGER);render()});window.addEventListener('cognitive-groups-changed',render);render();
  document.addEventListener('click',event=>{if(!picker.contains(event.target))picker.open=false});
  if(query.get('view')==='groups')picker.open=true;
 }
 if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',boot,{once:true});else boot();
})();
