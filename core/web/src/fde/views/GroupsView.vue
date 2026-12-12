<template>
  <section class="groups-page">
    <header><div><small>本体管理 / 资产分组</small><h1>资产分组 <span v-if="!loading && !error">{{ groups.length }}</span></h1></div><n-button type="primary" @click="edit()">＋ 新建分组</n-button></header>
    <p class="intro">按业务主题归集对象、关系、逻辑和行动等定义。一个定义可以加入多个分组。</p>
    <div v-if="error" class="error" role="alert">{{ error }} <n-button size="small" @click="load">重试</n-button></div>
    <div v-else class="layout">
      <aside v-if="groups.length"><n-input v-model:value="search" placeholder="搜索分组…" aria-label="搜索分组" /><button v-for="group in groupPage.items" :key="group.id" type="button" :class="{active:selected?.id===group.id}" @click="selectedID=group.id"><span>{{ group.name }}</span><small>{{ group.members.length }}</small></button><p v-if="!loading&&!filtered.length" class="empty">没有匹配的分组。</p>
        <ListPagination v-bind="groupPage.controls" label="资产分组分页" />
      </aside>
      <main v-if="selected"><div class="detail-head"><div><h2>{{ selected.name }}</h2><p>{{ selected.description || '暂无说明' }}</p></div><n-button size="small" @click="edit(selected)">维护分组</n-button></div>
        <nav><button v-for="tab in tabs" :key="tab.kind" type="button" :class="{active:kind===tab.kind}" @click="kind=tab.kind">{{ tab.name }} <small>{{ tab.kind==='all'?selected.members.length:selected.counts[tab.kind]||0 }}</small></button></nav>
        <table><thead><tr><th>资产</th><th>类型</th><th>版本</th><th>操作</th></tr></thead><tbody><tr v-for="member in memberPage.items" :key="JSON.stringify(member)"><td><router-link :to="memberRoute(member)">{{ member.id }}</router-link></td><td>{{ kindName(member.kind) }}</td><td><code>{{ member.version || '—' }}</code></td><td><AssetGroups :asset="member" @changed="load" /></td></tr></tbody></table>
        <ListPagination v-bind="memberPage.controls" label="分组成员分页" />
        <p v-if="!members.length" class="empty">暂无资产。在对应资产目录使用“调整分组”添加成员。</p>
      </main>
      <div v-else class="empty groups-empty" role="status">{{ loading ? '正在读取分组…' : groups.length ? '请选择分组查看关联定义。' : '当前工作区暂无资产分组。' }}</div>
    </div>
    <n-modal v-model:show="editing" preset="card" :title="editingGroup?'维护分组':'新建分组'" style="width:min(480px,94vw)">
      <label>名称<n-input v-model:value="form.name" maxlength="192" /></label><label>用途说明<n-input v-model:value="form.description" type="textarea" maxlength="2000" /></label><p v-if="saveError" role="alert" class="error">{{ saveError }}</p>
      <template #footer><div class="actions"><n-button v-if="editingGroup" type="error" secondary :loading="saving" @click="remove">移除分组</n-button><span></span><n-button @click="editing=false">取消</n-button><n-button type="primary" :loading="saving" @click="save">保存</n-button></div></template>
    </n-modal>
  </section>
</template>
<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { resourceCountsKey } from '../composables/ontologyNavigation'
import { computed,inject,onBeforeUnmount,onMounted,reactive,ref,watch } from 'vue'
import { useRoute } from 'vue-router'
import { NButton,NInput,NModal,useDialog } from 'naive-ui'
import AssetGroups from '../components/AssetGroups.vue'
import { createGroup,deleteGroup,groupsChanged,groupScope,listGroups,updateGroup,type AssetGroup,type AssetKind,type AssetRef } from '../api/groups.api'
const route=useRoute(),dialog=useDialog(),scope=computed(()=>groupScope(route.query))
const groups=ref<AssetGroup[]>([]),selectedID=ref(''),search=ref(''),loading=ref(false),error=ref(''),saving=ref(false),saveError=ref(''),editing=ref(false),editingGroup=ref<AssetGroup|null>(null),kind=ref<AssetKind|'all'>('all')
const form=reactive({name:'',description:''})
const tabs:Array<{kind:AssetKind|'all';name:string}>=[{kind:'all',name:'全部'},{kind:'terminology',name:'Terminology'},{kind:'value_type',name:'Value Types'},{kind:'object_type',name:'Object Types'},{kind:'logic',name:'Logic'},{kind:'link_type',name:'Link Types'},{kind:'action_type',name:'Action Types'},{kind:'function',name:'Functions'}]
const filtered=computed(()=>groups.value.filter(g=>(g.name+' '+g.description).toLowerCase().includes(search.value.toLowerCase())))
const groupPage = useLocalList(() => filtered.value, () => [search.value, scope.value])
const selected = computed(() => groupPage.items.find(g => g.id === selectedID.value) ?? groupPage.items[0])
const members=computed(()=>selected.value?.members.filter(m=>kind.value==='all'||kind.value===m.kind)||[])
const memberPage = useLocalList(() => members.value, () => [selected.value?.id, kind.value])
function kindName(k:string){return tabs.find(t=>t.kind===k)?.name||k}
function memberRoute(m:AssetRef){const names:Record<string,string>={terminology:'CognitiveGlossary',value_type:'CognitiveDataStandards',object_type:'CognitiveBusinessMap',logic:'CognitiveBusinessMap',link_type:'CognitiveBusinessMap',action_type:'CognitiveBusinessMap',function:'CognitiveFunctions'};const pages:Record<string,string>={object_type:'entities',logic:'logic',link_type:'relations',action_type:'actions'};return {name:names[m.kind],query:{...scope.value,group:selected.value?.id,...(pages[m.kind]?{page:pages[m.kind]}:{})}}}
const counts = inject(resourceCountsKey)
watch([groups, loading, error], () => {
  if (counts) counts.groups = loading.value || error.value ? undefined : groups.value.length
})
let requestID=0
onBeforeUnmount(() => { requestID++ })
async function load(){const id=++requestID;loading.value=true;error.value='';try{const result=await listGroups(scope.value);if(id===requestID)groups.value=result.items}catch(e){if(id===requestID){groups.value=[];error.value=String(e instanceof Error?e.message:e)}}finally{if(id===requestID)loading.value=false}}
function edit(g?:AssetGroup){editingGroup.value=g||null;form.name=g?.name||'';form.description=g?.description||'';saveError.value='';editing.value=true}
async function save(){saving.value=true;saveError.value='';try{const g=editingGroup.value?await updateGroup(scope.value,editingGroup.value.id,{...form,revision:editingGroup.value.revision}):await createGroup(scope.value,form);selectedID.value=g.id;editing.value=false;groupsChanged();await load()}catch(e){saveError.value=String(e instanceof Error?e.message:e)}finally{saving.value=false}}
function remove(){const g=editingGroup.value;if(!g)return;dialog.warning({title:'移除分组',content:'仅移除分组及成员关联，保留所有资产定义。',positiveText:'移除',negativeText:'取消',onPositiveClick:async()=>{saving.value=true;try{await deleteGroup(scope.value,g);editing.value=false;groupsChanged();await load()}catch(e){saveError.value=String(e instanceof Error?e.message:e)}finally{saving.value=false}}})}
watch(scope, () => {
  selectedID.value = search.value = ''
  kind.value = 'all'
  groups.value = []
  editing.value = false
  void load()
})
onMounted(load)
</script>
<style scoped>
.groups-page{padding:24px;color:#263248;background:#f5f7fa;min-height:100vh}header,.detail-head{display:flex;justify-content:space-between;align-items:center;gap:16px}header small{font-size:11px;color:#94a3b8}h1{font-size:22px;margin:8px 0}h1 span{font-size:12px;color:#94a3b8;font-weight:400}.intro{font-size:12px;color:#8192aa;line-height:1.8;margin-bottom:24px}.layout{display:grid;grid-template-columns:200px minmax(0,1fr);gap:24px}aside button{display:flex;justify-content:space-between;width:100%;border:0;background:none;padding:10px 8px;margin-top:5px;text-align:left;color:#71849f;cursor:pointer;border-radius:5px}aside button.active{color:#2563eb;background:#eaf1fe}aside small{color:#94a3b8}main{min-width:0;background:#fff;padding:20px;border-radius:8px;overflow:auto}h2{font-size:16px;margin:0 0 6px}.detail-head p{font-size:12px;color:#8192aa}.detail-head{margin-bottom:20px}nav{display:flex;gap:16px;overflow-x:auto;border-bottom:1px solid #edf1f6}nav button{border:0;background:none;padding:8px 0 12px;color:#8192aa;white-space:nowrap;cursor:pointer}nav button.active{color:#2563eb;border-bottom:2px solid #2563eb}nav small{color:#94a3b8}table{width:100%;border-collapse:collapse;font-size:12px}th,td{padding:14px 12px;text-align:left;border-bottom:1px solid #edf1f6}th{color:#94a3b8;font-weight:500}td a{color:#547bb5}code{font-family:monospace;color:#94a3b8}.empty{padding:30px 10px;color:#94a3b8;font-size:12px}.error{color:#b45309;font-size:12px;overflow-wrap:anywhere}label{display:block;margin-bottom:16px;font-size:12px;color:#8192aa}label :deep(.n-input){margin-top:6px}.actions{display:flex;gap:8px}.actions span{flex:1}@media(max-width:760px){.groups-page{padding:16px}.layout{grid-template-columns:1fr}aside{max-height:240px;overflow:auto}}
.groups-page { container-type: inline-size; background: var(--paper); color: var(--ink); padding: clamp(14px, 2.2vw, 30px); }
main { background: var(--panel); }
header small, .intro, aside button, .detail-head p, nav button, .empty { color: var(--muted); }
header, .detail-head { flex-wrap: wrap; }
.groups-empty {
  grid-column: 1 / -1;
  padding: 40px 14px;
  color: var(--muted);
  text-align: center;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 8px;
  font-size: 14px;
}
@container (max-width: 740px) {
  .layout { grid-template-columns: minmax(0, 1fr); gap: 14px; }
  aside { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; min-width: 0; }
  aside > * { flex: none; }
  aside .n-input { width: 165px; }
  aside button { width: auto; margin: 0; gap: 6px; }
  main { padding: 14px; }
}
</style>
