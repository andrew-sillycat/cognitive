<template>
  <section class="logic-workbench-host"><p v-if="error" role="alert">{{ error }}</p><div ref="host"></div></section>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
import { cognitiveFetch } from '../api/cognitiveFetch'
type Workbench = { isDirty(): boolean; destroy(): void }
type LogicWindow = Window & { CognitiveLogicWorkbench?: { mount(host: HTMLElement, config: Record<string, unknown>): Workbench } }
const route=useRoute(),router=useRouter(),host=ref<HTMLElement>(),error=ref('')
let editor:Workbench|undefined,disposed=false
const contextKey=()=>JSON.stringify([route.query.scope,route.query.ux_scope,route.query.workspace_id,route.query.release_id,route.query.ux_mode])
function install(){
  if(!host.value||disposed)return
  editor?.destroy()
  const runtime=(window as LogicWindow).CognitiveLogicWorkbench
  if(!runtime){error.value='Logic 编辑器未能加载，请刷新重试。';return}
  const scope=String(route.query.scope||route.query.ux_scope||(route.query.workspace_id?'project':'enterprise'))
  editor=runtime.mount(host.value,{scope,workspace:String(route.query.workspace_id||''),release:String(route.query.release_id||''),apiFetch:cognitiveFetch,builderUrl:'/business-logic-builder.html',nativeApp:true,readOnly:false,logicId:String(route.query.logic_id||''),onChangeMode(){void router.replace({query:{...route.query,ux_mode:'change'}})},onSelect(id:string){const query={...route.query};if(id)query.logic_id=id;else delete query.logic_id;void router.replace({query})}})
}
const mayLeave=()=>!editor?.isDirty()||window.confirm('有未保存的 Logic 修改。放弃修改并离开？')
onBeforeRouteLeave(mayLeave)
onBeforeRouteUpdate((to,from)=>to.query.page===from.query.page&&to.query.scope===from.query.scope&&to.query.ux_scope===from.query.ux_scope&&to.query.workspace_id===from.query.workspace_id&&to.query.release_id===from.query.release_id&&to.query.ux_mode===from.query.ux_mode||mayLeave())
watch(contextKey,install)
onMounted(async()=>{
  try{
    if(!document.querySelector('link[data-logic-styles]')){const css=document.createElement('link');css.rel='stylesheet';css.href='/logic-workbench.css?rev=20261020-native-logic';css.dataset.logicStyles='';document.head.append(css)}
    if(!(window as LogicWindow).CognitiveLogicWorkbench)await new Promise<void>((resolve,reject)=>{const script=document.createElement('script');script.src='/logic-workbench.js?rev=20261020-native-logic';script.onload=()=>resolve();script.onerror=()=>reject(Error('Logic 编辑器加载失败。'));document.head.append(script)})
    install()
  }catch(e){error.value=e instanceof Error?e.message:String(e)}
})
onBeforeUnmount(()=>{disposed=true;editor?.destroy()})
</script>
<style scoped>.logic-workbench-host{min-width:0}.logic-workbench-host>p{color:#b4544d;font-size:12px}</style>
