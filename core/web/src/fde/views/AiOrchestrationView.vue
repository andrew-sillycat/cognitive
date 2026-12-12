<template><section class="orchestration-page"><p v-if="error" role="alert">{{ error }}</p><div ref="host"></div></section></template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
type Workbench = { isDirty(): boolean; setTab(value: string): void; destroy(): void }
type OrchestrationWindow = Window & { CognitiveAiOrchestration?: { mount(host: HTMLElement, config: Record<string, unknown>): Workbench } }
const route=useRoute(),router=useRouter(),host=ref<HTMLElement>(),error=ref('')
let app:Workbench|undefined,disposed=false
function mayLeave(){return !app?.isDirty() || window.confirm('有未保存的编排草稿。放弃修改并离开？')}
onBeforeRouteLeave(mayLeave)
onBeforeRouteUpdate((to,from)=>to.query.scope===from.query.scope&&to.query.workspace_id===from.query.workspace_id&&to.query.ux_mode===from.query.ux_mode||mayLeave())
function install(){
 if(!host.value||disposed)return
 app?.destroy()
 const scope=String(route.query.scope||'project')
 app=(window as OrchestrationWindow).CognitiveAiOrchestration?.mount(host.value,{
  scope,workspace:String(route.query.workspace_id||''),tab:String(route.query.tab||'agents'),readOnly:scope!=='project'&&route.query.ux_mode!=='change',
  links:Object.fromEntries([['logic','CognitiveBusinessMap','logic'],['functions','CognitiveFunctions',''],['actions','CognitiveBusinessMap','actions']].map(([key,name,page])=>[key,router.resolve({name,query:{...route.query,...(page?{page}:{})}}).href])),
  onTab:(tab:string)=>router.replace({query:{...route.query,tab}}),onRequestChange:()=>router.push({query:{...route.query,ux_mode:'change'}})
 })
}
function beforeUnload(event:BeforeUnloadEvent){if(app?.isDirty()){event.preventDefault();event.returnValue=''}}
watch(()=>route.query.tab, value=>app?.setTab(String(value||'agents')))
watch([()=>route.query.scope,()=>route.query.workspace_id,()=>route.query.ux_mode],install)
onMounted(async()=>{
 try{
  if(!document.querySelector('link[data-orchestration-styles]')){const style=document.createElement('link');style.rel='stylesheet';style.href='/ai-orchestration.css';style.dataset.orchestrationStyles='';document.head.append(style)}
  if(!(window as OrchestrationWindow).CognitiveAiOrchestration)await new Promise<void>((resolve,reject)=>{const script=document.createElement('script');script.src='/ai-orchestration.js';script.onload=()=>resolve();script.onerror=()=>reject(Error('AI 编排页面加载失败，请刷新重试。'));document.head.append(script)})
  install();window.addEventListener('beforeunload',beforeUnload)
 }catch(e){error.value=e instanceof Error?e.message:String(e)}
})
onBeforeUnmount(()=>{disposed=true;app?.destroy();window.removeEventListener('beforeunload',beforeUnload)})
</script>
<style scoped>.orchestration-page{min-height:100vh;min-width:0;padding:24px 28px;background:#f5f7fa}.orchestration-page>p{color:#b4544d;font-size:12px}@media(max-width:700px){.orchestration-page{padding:16px 12px}}</style>
