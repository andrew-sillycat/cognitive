<template>
  <section class="functions-page">
    <p v-if="error" role="alert">{{ error }}</p>
    <div ref="host" class="fx-workbench"></div>
  </section>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupScope } from '../api/groups.api'
type Workbench = { isDirty(): boolean; destroy(): void }
type FunctionWindow = Window & { CognitiveFunctionWorkbench?: { mount(host: HTMLElement, config: Record<string, unknown>): Workbench } }
const route=useRoute(),router=useRouter(),host=ref<HTMLElement>(),error=ref('')
let workbench:Workbench|undefined,disposed=false
async function install(){
 if(!host.value||disposed)return
 workbench?.destroy()
 const runtime=(window as FunctionWindow).CognitiveFunctionWorkbench
 if(!runtime){error.value='Functions 编辑器未能加载，请刷新重试。';return}
 const scope=groupScope(route.query)
 workbench=runtime.mount(host.value,{scope,apiFetch:cognitiveFetch,objectType:String(route.query.object_type||''),functionId:String(route.query.function_id||''),version:String(route.query.version||''),onObject:(value:string)=>{const query={...route.query};if(value)query.object_type=value;else delete query.object_type;void router.replace({query})},group:String(route.query.group||''),readOnly:scope.scope!=='project'&&route.query.ux_mode!=='change',onGroup:(group:string)=>{const query={...route.query};if(group)query.group=group;else delete query.group;void router.replace({query})},onRequestChange:()=>router.push({query:{...route.query,ux_mode:'change'}})})
}
function mayLeave(){return !workbench?.isDirty()||window.confirm('有未保存的修改。放弃修改并离开？')}
onBeforeRouteLeave(mayLeave)
onBeforeRouteUpdate((to,from)=>to.query.scope===from.query.scope&&to.query.workspace_id===from.query.workspace_id&&to.query.ux_mode===from.query.ux_mode||mayLeave())
watch([()=>route.query.scope,()=>route.query.workspace_id,()=>route.query.ux_mode],install)
onMounted(async()=>{
 try{
  if(!document.querySelector('link[data-function-styles]')){const css=document.createElement('link');css.rel='stylesheet';css.href='/function-workbench.css?rev=20261020-consistency';css.dataset.functionStyles='';document.head.append(css)}
  if(!(window as FunctionWindow).CognitiveFunctionWorkbench)await new Promise<void>((resolve,reject)=>{const script=document.createElement('script');script.src='/function-workbench.js?rev=20261020-consistency';script.onload=()=>resolve();script.onerror=()=>reject(Error('Functions 编辑器加载失败。'));document.head.append(script)})
  await install()
 }catch(e){error.value=e instanceof Error?e.message:String(e)}
})
onBeforeUnmount(()=>{disposed=true;workbench?.destroy()})
</script>
<style scoped>.functions-page{min-height:100vh;background:#f5f7fa;padding:24px 28px;min-width:0}.functions-page>p{color:#b4544d;font-size:12px}@media(max-width:700px){.functions-page{padding:16px 12px}}</style>
