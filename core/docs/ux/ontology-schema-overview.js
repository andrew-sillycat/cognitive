// Original HTML overview: explicit demo definitions, never instance data.
window.addEventListener('DOMContentLoaded',()=>{
 const graph=document.getElementById('ontologySchemaGraph');if(!graph)return;
 const query=new URLSearchParams(location.search),real=['scope_ref','kos_id','release_id','schema_revision','snapshot_id','glossary_snapshot_id'].some(key=>query.has(key));
 if(query.get('ux_demo')!=='1'||real||query.has('fixture')){graph.replaceChildren();graph.textContent='请选择已连接的本体快照。Schema Graph 尚未接入此页面的 Repository。';return}
 function load(){
  const state=CognitiveGroups.read(),source=window.CognitiveSchemaFixture;
  graph.data={...source,context_key:CognitiveGroups.storageKey,groups:state.groups.map(g=>({id:g.id,name:g.name})),nodes:source.nodes.map(n=>{
   const edit=new URL('entity-workbench.html',location.href);edit.searchParams.set('entity_type_ref','object://'+n.id);edit.searchParams.set('schema_revision','futian-oa-drafting-v0.2')
   return {...n,group_ids:state.groups.filter(g=>g.members.some(m=>m.kind==='object_type'&&m.id===n.id)).map(g=>g.id),edit_url:CognitiveWorkspace.url(edit.href),instances_url:CognitiveWorkspace.url('instance-graph.html?entity_type='+encodeURIComponent(n.id))}
  }),edges:source.edges.map(e=>({...e,edit_url:CognitiveWorkspace.url('business-map-relation.html?fixture=government-kos-relation-catalog&ux_demo=1&q='+encodeURIComponent(e.id))}))};
 }
 load();window.addEventListener('cognitive-groups-changed',load);
});
