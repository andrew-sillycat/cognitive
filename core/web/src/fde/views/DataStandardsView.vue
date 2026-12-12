<template>
  <section class="value-types-page">
    <header><h1>Value Types <small>{{ filtered.length }}</small></h1><n-button type="primary" @click="creating=true">＋ 新建 Value Type</n-button></header>
    <div class="toolbar"><n-input v-model:value="search" placeholder="搜索编号、名称…" class="search" /><GroupFilter kind="value_type" /></div>
    <p v-if="error" role="alert" class="error">{{ error }} <n-button size="small" @click="load">重试</n-button></p>
    <div class="table-wrap"><table><thead><tr><th>Value Type</th><th>ID / Version</th><th>Base Type</th><th>Constraints</th><th>状态</th><th>分组</th></tr></thead><tbody><tr v-for="row in valuePage.items" :key="row.id+'@'+row.version"><td>{{ row.name }}</td><td><code>{{ row.id }}</code><small>{{ row.version }}</small></td><td><code>{{ row.base_type }}</code></td><td><code>{{ JSON.stringify(row.constraints) }}</code></td><td><span class="pill">{{ row.status==='draft'?'草稿':row.status }}</span></td><td><AssetGroups :asset="{kind:'value_type',id:row.id,version:row.version}" @changed="load" /></td></tr></tbody></table></div>
    <ListPagination v-bind="valuePage.controls" label="值类型分页" />
    <p v-if="!loading&&!filtered.length&&!error" class="empty">暂无匹配的 Value Types。</p>
    <n-modal v-model:show="creating" preset="card" title="新建 Value Type" style="width:min(520px,94vw)">
      <div class="form"><label>编号<n-input v-model:value="form.id" placeholder="如 CustomerCode" /></label><label>名称<n-input v-model:value="form.name" /></label><label>版本<n-input v-model:value="form.version" /></label><label>Base Type<n-select v-model:value="form.base_type" :options="baseTypes.map(value=>({label:value,value}))" /></label><label>约束（JSON）<n-input v-model:value="constraints" type="textarea" placeholder='{"regex":"^[A-Z]+$"}' /></label><label>来源<n-input v-model:value="form.source" /></label><p v-if="saveError" role="alert" class="error">{{ saveError }}</p></div>
      <template #footer><div class="actions"><n-button @click="creating=false">取消</n-button><n-button type="primary" :loading="saving" @click="save">保存草稿</n-button></div></template>
    </n-modal>
  </section>
</template>
<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { computed,onMounted,reactive,ref,watch } from 'vue'
import { useRoute } from 'vue-router'
import { NButton,NInput,NModal,NSelect } from 'naive-ui'
import GroupFilter from '../components/GroupFilter.vue'
import AssetGroups from '../components/AssetGroups.vue'
import { createValueType,groupScope,listValueTypes,type ValueType } from '../api/groups.api'
const route=useRoute(),scope=computed(()=>groupScope(route.query)),rows=ref<ValueType[]>([]),search=ref(''),error=ref(''),loading=ref(false),creating=ref(false),saving=ref(false),saveError=ref(''),constraints=ref('{}')
const baseTypes=['string','integer','long','double','decimal','boolean','date','timestamp']
const form=reactive({id:'',name:'',version:'0.1.0',base_type:'string',source:''})
const filtered=computed(()=>rows.value.filter(row=>(row.name+' '+row.id).toLowerCase().includes(search.value.toLowerCase())))
const valuePage = useLocalList(() => filtered.value, () => [search.value, scope.value, route.query.group])
let requestID=0
async function load(){const id=++requestID;loading.value=true;error.value='';try{const result=await listValueTypes(scope.value,String(route.query.group||''));if(id===requestID)rows.value=result.items}catch(e){if(id===requestID){rows.value=[];error.value=String(e instanceof Error?e.message:e)}}finally{if(id===requestID)loading.value=false}}
async function save(){saving.value=true;saveError.value='';try{const rules:unknown=JSON.parse(constraints.value);if(!rules||Array.isArray(rules)||typeof rules!=='object')throw new Error('约束必须为 JSON 对象');await createValueType(scope.value,{...form,constraints:rules as Record<string,unknown>,status:'draft'});creating.value=false;await load()}catch(e){saveError.value=String(e instanceof Error?e.message:e)}finally{saving.value=false}}
watch(()=>[route.query.group,scope.value],load);onMounted(load)
</script>
<style scoped>
.value-types-page{padding:24px;min-height:100vh;background:#f5f7fa;color:#263248}header{display:flex;justify-content:space-between;align-items:center;margin-bottom:22px}h1{font-size:22px;margin:0}h1 small{color:#94a3b8;font-size:12px;font-weight:400}.toolbar{display:flex;gap:12px;flex-wrap:wrap;margin-bottom:14px}.search{flex:1;min-width:180px}.table-wrap{overflow:auto;background:#fff;border-radius:8px}table{width:100%;min-width:750px;border-collapse:collapse;font-size:12px}th,td{padding:14px 12px;text-align:left;border-bottom:1px solid #edf1f6;color:#6f8098}th{padding:11px 12px;background:#f8fafc;font-size:11px;font-weight:500;color:#94a3b8}code{font-family:monospace;font-size:11px;overflow-wrap:anywhere}td small{display:block;margin-top:4px;color:#94a3b8}.pill{background:#edf3ff;color:#547bb5;padding:3px 7px;border-radius:4px;font-size:10px}.empty{padding:40px;text-align:center;font-size:12px;color:#94a3b8}.error{color:#b45309;font-size:12px}.form{display:grid;gap:14px}label{font-size:12px;color:#8192aa}label :deep(.n-input),label :deep(.n-select){margin-top:5px}.actions{display:flex;gap:8px;justify-content:flex-end}
</style>
