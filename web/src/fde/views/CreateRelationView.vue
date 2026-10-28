<template>
  <main class="create-main">
    <div class="create-content">
      <header class="create-heading">
        <a href="#" class="back" @click.prevent="goBackToRelations">← 返回 Link Types</a>
        <h1>新建 Link Type</h1><p>选择两个对象，定义它们之间的业务联系。</p>
      </header>
      <p v-if="entityError" class="form-error" role="alert">{{ entityError }} <button type="button" class="text-button" @click="loadEntities">重试</button></p>
      <form class="relation-form" @submit.prevent="handleCreate">
        <section class="connection-canvas" aria-label="建立对象联系">
          <div class="endpoint"><span>源对象 *</span><n-select :value="form.sourceEntity || null" @update:value="form.sourceEntity = $event" :disabled="sourceLocked" :options="entityOptions" :loading="loadingEntities" filterable placeholder="选择源对象" aria-label="源对象" /></div>
          <div class="connection-cardinality"><n-select v-model:value="form.cardinality" :options="cardinalityOptions" aria-label="关系基数" /><span class="connection-line"></span></div>
          <div class="endpoint target"><span>目标对象 *</span><n-select :value="form.targetEntity || null" @update:value="form.targetEntity = $event" :options="entityOptions" :loading="loadingEntities" filterable placeholder="选择目标对象" aria-label="目标对象" /></div>
          <div class="connection-preview">{{ preview }}</div>
        </section>
        <div class="form-grid">
          <div class="field"><span>关系名称 *</span><n-input v-model:value="form.relationType" :input-props="{ 'aria-label': '关系名称' }" placeholder="例如 contains_task" @update:value="typeEdited = true" /><small>API 标识 · 小写字母、数字与下划线</small></div>
          <div class="field"><span>中文名 *</span><n-input v-model:value="form.label" :input-props="{ 'aria-label': '中文名' }" placeholder="例如 包含任务" @update:value="labelEdited = true" /></div>
          <div class="field full"><span>业务描述 <small>可选</small></span><n-input v-model:value="form.description" type="textarea" :input-props="{ 'aria-label': '业务描述' }" placeholder="用一句话说明这两个对象如何关联" :autosize="{ minRows: 2 }" /></div>
        </div>
        <div class="toggle"><n-switch v-model:value="form.timeline" aria-label="保留关系历史" />保留关系历史 <span class="help" title="开启后，允许同一对对象在不同时段有多条有效关系；此处只声明时间语义。">?</span></div>
        <details ref="advanced" class="optional-section">
          <summary>高级物理映射 <small>可选 · 稍后绑定</small></summary>
          <div class="optional-body">
            <div class="field"><span>数据连接方式</span><n-select v-model:value="mapping" :options="mappingOptions" aria-label="数据连接方式" /></div>
            <div v-if="mapping === 'fk'" class="form-grid mapping-fields">
              <div class="field"><span>源对象连接字段 *</span><n-input v-model:value="form.sourceField" :placeholder="form.sourceEntity + '.字段'" :input-props="{ 'aria-label': '源对象连接字段' }" /></div>
              <div class="field"><span>目标对象连接字段 *</span><n-input v-model:value="form.targetField" :placeholder="form.targetEntity + '.字段'" :input-props="{ 'aria-label': '目标对象连接字段' }" /></div>
            </div>
            <div v-if="mapping === 'mn'" class="mapping-fields">
              <div class="field"><span>中间实体 *</span><n-select :value="form.bridgeEntity || null" @update:value="form.bridgeEntity = $event" :options="entityOptions" filterable placeholder="选择中间实体" aria-label="中间实体" /></div>
              <div class="form-grid mapping-fields"><div class="field"><span>连接源对象的字段 *</span><n-input v-model:value="form.bridgeLeftFk" :placeholder="form.bridgeEntity + '.source_id'" :input-props="{ 'aria-label': '中间实体源字段' }" /></div><div class="field"><span>连接目标对象的字段 *</span><n-input v-model:value="form.bridgeRightFk" :placeholder="form.bridgeEntity + '.target_id'" :input-props="{ 'aria-label': '中间实体目标字段' }" /></div></div>
            </div>
            <div v-if="mapping === 'dataset'" class="mapping-fields">
              <div class="field"><span>映射数据集 *</span><n-upload :max="1" accept=".csv,.json,.jsonl" :default-upload="false" @change="handleDatasetFileChange"><n-button>选择映射数据集</n-button></n-upload></div>
              <div class="form-grid mapping-fields"><div class="field"><span>源对象 ID 列 *</span><n-input v-model:value="form.datasetLeftColumn" placeholder="source_id" :input-props="{ 'aria-label': '源对象 ID 列' }" /></div><div class="field"><span>目标对象 ID 列 *</span><n-input v-model:value="form.datasetRightColumn" placeholder="target_id" :input-props="{ 'aria-label': '目标对象 ID 列' }" /></div></div>
              <p class="mapping-note">此处保存文件名与列映射；文件内容尚未上传，数据导入另行完成。</p>
            </div>
            <p class="mapping-note">{{ mapping === 'unbound' ? '先保存语义定义，绑定数据时再补充物理映射。' : '映射只声明连接契约，不新增字段或写入关系实例。' }}</p>
          </div>
        </details>
        <details ref="propertiesSection" class="optional-section">
          <summary>关系属性 <small>{{ form.properties.length }} 个属性</small></summary>
          <div class="optional-body"><div v-for="(property,index) in form.properties" :key="property.id" class="prop-row">
            <n-input v-model:value="property.key" placeholder="属性名" :input-props="{ 'aria-label': '属性名' }" /><n-input v-model:value="property.label" placeholder="中文名" :input-props="{ 'aria-label': '属性中文名' }" /><n-select v-model:value="property.type" :options="propertyTypes" aria-label="属性类型" /><n-input v-model:value="property.enumDraft" placeholder="枚举值，可选" :input-props="{ 'aria-label': '枚举值' }" /><n-button quaternary aria-label="删除属性" @click="form.properties.splice(index,1)">×</n-button>
          </div><n-button text type="primary" @click="addProperty">+ 添加属性</n-button></div>
        </details>
        <p v-if="error" class="form-error" role="alert">{{ error }}</p>
        <footer class="actions"><n-button @click="goBackToRelations">取消</n-button><n-button type="primary" attr-type="submit" :loading="creating" :disabled="loadingEntities">创建并继续</n-button></footer>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { NButton, NInput, NSelect, NSwitch, NUpload } from 'naive-ui'
import type { UploadFileInfo } from 'naive-ui'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { LocationQueryRaw } from 'vue-router'
import { createRelation, getBusinessMapEntities, getEntityWorkbenchProjection } from '../api/businessMap.api'
import { groupScope } from '../api/groups.api'
import { ServiceStateEnum, RelationCardinalityEnum, RelationStructuralModeEnum, RelationManyToManySourceEnum } from '../types'
import type { RelationCardinality, RelationCreateRequest, RelationPropertySchemaRequest } from '../types'
const route=useRoute(),router=useRouter(),advanced=ref<HTMLDetailsElement>(),propertiesSection=ref<HTMLDetailsElement>()
const entities=ref<Array<{value:string;label:string}>>([]),entityError=ref(''),loadingEntities=ref(false),error=ref(''),creating=ref(false)
const typeEdited=ref(false),labelEdited=ref(false),mapping=ref<'unbound'|'fk'|'mn'|'dataset'>('unbound')
const sourceLocked=computed(()=>route.query.sourceLocked==='true'&&entities.value.some(e=>e.value===route.query.sourceEntity))
const entityOptions=computed(()=>entities.value.map(e=>({value:e.value,label:e.label+' · '+e.value})))
const form=reactive({sourceEntity:'',targetEntity:'',cardinality:RelationCardinalityEnum.OneToMany as RelationCardinality,relationType:'',label:'',description:'',timeline:false,sourceField:'',targetField:'',bridgeEntity:'',bridgeLeftFk:'',bridgeRightFk:'',datasetName:'',datasetLeftColumn:'',datasetRightColumn:'',properties:[] as Array<{id:string;key:string;label:string;type:'string'|'number'|'boolean';enumDraft:string}>})
const cardinalityOptions=[{label:'1:N',value:RelationCardinalityEnum.OneToMany},{label:'N:1',value:RelationCardinalityEnum.ManyToOne},{label:'M:N',value:RelationCardinalityEnum.ManyToMany},{label:'1:1',value:RelationCardinalityEnum.OneToOne}]
const propertyTypes=['string','number','boolean'].map(value=>({label:value,value}))
const mappingOptions=computed(()=>[{label:'稍后绑定数据来源',value:'unbound'},...(form.cardinality===RelationCardinalityEnum.ManyToMany?[{label:'通过中间实体连接',value:'mn'},{label:'通过映射数据集连接',value:'dataset'}]:[{label:'通过外键连接',value:'fk'}])])
const labelFor=(id:string)=>entities.value.find(e=>e.value===id)?.label||id
const preview=computed(()=>form.sourceEntity&&form.targetEntity?labelFor(form.sourceEntity)+' → '+(form.label||'关联')+' → '+labelFor(form.targetEntity):'从业务对象之间的联系开始')
const snake=(text:string)=>text.replace(/([a-z0-9])([A-Z])/g,'$1_$2').replace(/[^a-zA-Z0-9_]/g,'').toLowerCase()
watch([()=>form.sourceEntity,()=>form.targetEntity],()=>{
 const ready=form.sourceEntity&&form.targetEntity
 if(!typeEdited.value)form.relationType=ready?snake(form.sourceEntity)+'_to_'+snake(form.targetEntity):''
 if(!labelEdited.value)form.label=ready?labelFor(form.sourceEntity)+'关联'+labelFor(form.targetEntity):''
 // Endpoints changed: old physical mappings must not point at the previous pair.
 form.sourceField='';form.targetField='';form.bridgeLeftFk='';form.bridgeRightFk=''
})
watch(()=>form.cardinality,(next,previous)=>{if(!mappingOptions.value.some(option=>option.value===mapping.value))mapping.value='unbound';if((next===RelationCardinalityEnum.ManyToOne)!==(previous===RelationCardinalityEnum.ManyToOne)){form.sourceField='';form.targetField=''}})
let mappingRequest=0
watch([mapping,()=>form.sourceEntity,()=>form.targetEntity,()=>form.cardinality],async()=>{
 const request=++mappingRequest
 if(mapping.value!=='fk'||!form.sourceEntity||!form.targetEntity)return
 const reverse=form.cardinality===RelationCardinalityEnum.ManyToOne,entity=reverse?form.targetEntity:form.sourceEntity
 const result=await getEntityWorkbenchProjection(entity)
 if(request!==mappingRequest||result.state!==ServiceStateEnum.Ready||result.data?.entity_type!==entity)return
 const keys=result.data.profile?.identity_fields || []
 // Only an actual single identity field can supply a default; never guess `.id`.
 if(keys.length===1){if(reverse&&!form.targetField)form.targetField=entity+'.'+keys[0];else if(!reverse&&!form.sourceField)form.sourceField=entity+'.'+keys[0]}
})
watch(()=>form.bridgeEntity,()=>{form.bridgeLeftFk='';form.bridgeRightFk=''})
function addProperty(){form.properties.push({id:crypto.randomUUID(),key:'',label:'',type:'string',enumDraft:''})}
function handleDatasetFileChange(data:{fileList:UploadFileInfo[]}){form.datasetName=data.fileList[0]?.name||''}
function fail(message:string,physical=false){error.value=message;if(physical&&advanced.value)advanced.value.open=true;return null}
function buildRequest():RelationCreateRequest|null{
 if(!entities.value.some(e=>e.value===form.sourceEntity)||!entities.value.some(e=>e.value===form.targetEntity))return fail('请选择有效的源对象和目标对象。')
 if(!/^[a-z][a-z0-9_]*$/.test(form.relationType.trim()))return fail('关系名称使用小写字母、数字与下划线。')
 if(!form.label.trim())return fail('请填写中文名。')
 const properties:RelationPropertySchemaRequest[]=[]
 for(const p of form.properties){
  if(!/^[a-zA-Z][a-zA-Z0-9_]*$/.test(p.key.trim())||!p.label.trim()){if(propertiesSection.value)propertiesSection.value.open=true;return fail('请补全关系属性名和中文名。')}
  if(properties.some(item=>item.key===p.key.trim()))return fail('关系属性名不能重复。')
  properties.push({key:p.key.trim(),label:p.label.trim(),type:p.type,enum_values:p.enumDraft.split(',').map(s=>s.trim()).filter(Boolean)})
 }
 const body:RelationCreateRequest={relation_type:form.relationType.trim(),label:form.label.trim(),source_entity:form.sourceEntity,target_entity:form.targetEntity,cardinality:form.cardinality,timeline:form.timeline,description:form.description.trim(),ai_usage:'',properties_schema:properties}
 const fieldValid=(field:string,entity:string)=>field.trim().startsWith(entity+'.')&&field.trim().length>entity.length+1
 if(mapping.value==='fk'){
  if(!fieldValid(form.sourceField,form.sourceEntity)||!fieldValid(form.targetField,form.targetEntity))return fail('请补全两端连接字段，格式为 对象.字段。',true)
  body.connection_key=form.sourceField.trim()+' -> '+form.targetField.trim()
  body.structural_source={mode:RelationStructuralModeEnum.Fk,fk_location:form.cardinality===RelationCardinalityEnum.ManyToOne?'left':'right',source_field:form.sourceField.trim(),target_field:form.targetField.trim()}
 }else if(mapping.value==='mn'){
  if(!entities.value.some(e=>e.value===form.bridgeEntity)||!fieldValid(form.bridgeLeftFk,form.bridgeEntity)||!fieldValid(form.bridgeRightFk,form.bridgeEntity))return fail('请选择中间实体并补全两端连接字段。',true)
  if(form.bridgeLeftFk.trim()===form.bridgeRightFk.trim())return fail('两端连接字段不能相同。',true)
  body.structural_source={mode:RelationStructuralModeEnum.ManyToMany,source:RelationManyToManySourceEnum.BridgeEntity,bridge_entity:form.bridgeEntity,source_field:form.bridgeLeftFk.trim(),target_field:form.bridgeRightFk.trim()}
 }else if(mapping.value==='dataset'){
  if(!form.datasetName||!form.datasetLeftColumn.trim()||!form.datasetRightColumn.trim())return fail('请选择映射数据集并补全两端 ID 列。',true)
  if(form.datasetLeftColumn.trim()===form.datasetRightColumn.trim())return fail('两端 ID 列不能相同。',true)
  body.structural_source={mode:RelationStructuralModeEnum.ManyToMany,source:RelationManyToManySourceEnum.Dataset,dataset_name:form.datasetName,source_field:form.datasetLeftColumn.trim(),target_field:form.datasetRightColumn.trim()}
 }
 return body
}
async function handleCreate(){
 if(creating.value)return
 error.value='';const body=buildRequest();if(!body)return
 creating.value=true
 try{
  const result=await createRelation(body,groupScope(route.query))
  if(result.state!==ServiceStateEnum.Ready){error.value=result.state===ServiceStateEnum.Gap?'关系定义创建服务尚未接入，当前表单已保留。':result.message||'创建未完成，当前表单已保留。';return}
  goBackToRelations()
 }finally{creating.value=false}
}
function goBackToRelations(){const query:LocationQueryRaw={...route.query,page:'relations'};delete query.sourceEntity;delete query.sourceLocked;void router.push({name:'CognitiveBusinessMap',query})}
async function loadEntities(){
 loadingEntities.value=true;entityError.value=''
 try{
  const result=await getBusinessMapEntities({...groupScope(route.query),offset:0,limit:200})
  if(result.state!==ServiceStateEnum.Ready||!result.data){entityError.value='暂无法读取对象定义，请重试。';return}
  entities.value=result.data.items.map(entity=>({value:entity.name,label:entity.alias||entity.name}))
  if(!entities.value.length)entityError.value='当前范围尚无可关联的对象类型。'
  const source=String(route.query.sourceEntity||'');if(entities.value.some(e=>e.value===source))form.sourceEntity=source
 }finally{loadingEntities.value=false}
}
onMounted(loadEntities)
</script>

<style scoped>
.create-main{padding:22px 28px 48px;background:#f5f7fa;color:#334155;min-height:100vh;overflow:auto}.create-content{max-width:900px;margin:0 auto}.create-heading{margin-bottom:22px}.back{font-size:12px;color:#73839a;text-decoration:none}.create-heading h1{font-size:23px;font-weight:650;letter-spacing:-.03em;margin:12px 0 4px;color:#26364d}.create-heading p{font-size:12px;color:#91a0b3;margin:0}.relation-form{background:#fff;border:1px solid #e8edf4;border-radius:9px;padding:26px 28px}.connection-canvas{display:grid;grid-template-columns:minmax(0,1fr) 130px minmax(0,1fr);gap:18px;align-items:center;background:#f9fbfe;border:1px solid #e7eef8;border-radius:8px;padding:24px;margin-bottom:26px}.endpoint{min-width:0;display:grid;gap:9px}.endpoint>span,.field>span{font-size:12px;color:#78899f}.endpoint>span:before{content:'';display:inline-block;width:6px;height:6px;border-radius:50%;background:#5a8edc;margin-right:7px}.endpoint.target>span:before{background:#c99b46}.connection-cardinality{display:grid;gap:8px;padding-top:27px}.connection-line{height:1px;background:#a9bfdc;position:relative}.connection-line:after{content:'';position:absolute;right:0;top:-3px;border-left:6px solid #a9bfdc;border-top:3px solid transparent;border-bottom:3px solid transparent}.connection-preview{grid-column:1/-1;text-align:center;color:#8395ae;font-size:12px;min-height:18px}.form-grid{display:grid;grid-template-columns:1fr 1fr;gap:20px 24px}.field{display:grid;gap:7px;min-width:0;align-content:start}.full{grid-column:1/-1}.field small{color:#96a3b5;font-size:11px}.toggle{display:flex;align-items:center;gap:8px;margin:22px 0;font-size:12px;color:#6c7e96}.help{display:inline-grid;place-items:center;width:16px;height:16px;border:1px solid #dce3ed;border-radius:50%;font-size:10px;color:#94a3b8;cursor:help}.optional-section{border-top:1px solid #edf1f6;padding:15px 0}.optional-section>summary{list-style:none;display:flex;align-items:center;gap:9px;font-size:12px;color:#6e819a;cursor:pointer;min-height:24px}.optional-section>summary::-webkit-details-marker{display:none}.optional-section>summary:before{content:'+';font-size:16px;color:#8ea4c0;width:12px}.optional-section[open]>summary:before{content:'−'}.optional-section>summary small{margin-left:auto;font-size:10px;color:#a0adbf}.optional-body{padding:18px 0 4px}.mapping-fields{margin-top:18px}.mapping-note{font-size:11px;color:#96a3b5;margin:12px 0 0}.prop-row{display:grid;grid-template-columns:1fr 1fr 100px 1fr 30px;gap:8px;margin-bottom:10px}.actions{display:flex;justify-content:flex-end;align-items:center;gap:10px;border-top:1px solid #edf1f6;margin-top:6px;padding-top:20px}.form-error{margin:0 0 16px;color:#b34e49;font-size:12px}.text-button{border:0;background:none;color:#5681be;padding:5px;font-size:12px;cursor:pointer}.optional-section>summary:focus-visible{outline:2px solid #6a99ed;outline-offset:3px}@media(max-width:700px){.create-main{padding:12px}.relation-form{padding:20px 16px}.connection-canvas{padding:16px 12px;gap:10px;grid-template-columns:minmax(0,1fr) 65px minmax(0,1fr)}.form-grid{grid-template-columns:1fr}.prop-row{grid-template-columns:1fr}.create-heading h1{font-size:21px}}
</style>
