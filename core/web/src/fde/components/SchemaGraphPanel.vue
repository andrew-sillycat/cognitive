<template>
  <div class="schema-panel">
    <div v-if="error" class="error" role="alert">{{ error }} <button type="button" @click="load">重试</button></div>
    <p v-if="loading" class="loading">正在读取本体类型快照…</p>
    <div ref="host"></div>
  </div>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupQuery, groupScope } from '../api/groups.api'
import { workspaceQuery } from '../composables/workspaceQuery'
interface SchemaNode { id:string;label:string;description:string;property_count:number;property_types:string[];term_refs?:string[];group_ids:string[];edit_url?:string;instances_url?:string }
interface SchemaEdge { id:string;source:string;target:string;label:string;cardinality:string;edit_url?:string }
interface GraphData { version:string;nodes:SchemaNode[];edges:SchemaEdge[];groups:Array<{id:string;name:string}>;unresolved_links:number;context_key?:string }
const route=useRoute(),router=useRouter(),scope=computed(()=>groupScope(route.query)),host=ref<HTMLElement>(),loading=ref(false),error=ref('')
let requestID=0,element:(HTMLElement&{data:GraphData})|null=null
async function load(){
 const id=++requestID;loading.value=true;error.value='';element?.remove();element=null
 try{
  const response=await cognitiveFetch('/api/cognitive/ontology/schema-graph?'+groupQuery(scope.value))
  if(!response.ok)throw new Error(await response.text()||'Schema Graph Repository 不可用')
  if(!response.headers.get('content-type')?.includes('application/json'))throw new Error('Schema Graph Repository 尚未接入')
  const data=await response.json() as GraphData
  if(!Array.isArray(data.nodes)||!Array.isArray(data.edges))throw new Error('本体快照数据不完整')
  const moduleURL=new URL('/ontology-schema-graph.js',window.location.origin).href
  await import(/* @vite-ignore */ moduleURL)
  if(id!==requestID||!host.value)return
  const context=workspaceQuery(route.query)
  data.context_key=groupQuery(scope.value)
  data.nodes=data.nodes.map(n=>({
   ...n,
   edit_url:router.resolve({name:'CognitiveOntologyDesign',query:{...context,category:'entity',copilotEntity:n.id}}).href,
   instances_url:router.resolve({name:'CognitiveObjectExplorer',query:{...context,type:n.id}}).href
  }))
  data.edges=data.edges.map(e=>({
   ...e,
   edit_url:router.resolve({name:'CognitiveOntologyDesign',query:{...context,category:'relation',copilotRelation:e.id}}).href
  }))
  element=document.createElement('ontology-schema-graph') as HTMLElement&{data:GraphData};element.data=data;host.value.append(element)
 }catch(e){if(id===requestID)error.value=String(e instanceof Error?e.message:e)}finally{if(id===requestID)loading.value=false}
}
watch(scope,load)
onMounted(()=>{void load();window.addEventListener('cognitive-groups-changed',load)})
onBeforeUnmount(()=>{requestID++;window.removeEventListener('cognitive-groups-changed',load)})
</script>
<style scoped>
.schema-panel { min-width: 0; }
.loading { font-size: 12.5px; color: var(--muted, #54667a); padding: 22px 16px; margin: 0; }
.error { font-size: 12.5px; color: var(--amber, #b45309); padding: 20px 16px; background: transparent; }
.error button { border: 0; background: none; color: var(--blue, #225bda); cursor: pointer; font: inherit; padding: 0 4px; }
.error button:hover { text-decoration: underline; }
</style>
