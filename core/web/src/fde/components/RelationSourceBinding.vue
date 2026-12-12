<template>
  <div ref="panel" class="binding">
    <div class="check">
      <div>
        <strong :class="{ issue: blocked }">{{ blocked ? '来源检查未通过，不能发布' : '来源检查通过' }}</strong>
        <span>{{ relation.source_check?.detail }}</span>
      </div>
      <button v-if="draft.can_write && relation.can_bind_source" type="button" :aria-expanded="open" :disabled="busy"
        @click="open = !open">{{ open ? '收起配置' : relation.mapping?.mode === 'join_table' ? '调整关联表' : '配置关联表' }}</button>
    </div>
    <form v-if="open" aria-label="配置多对多数据" @submit.prevent="save">
      <fieldset :disabled="busy">
        <legend>1　准备关联明细</legend>
        <p>每行记录一对对象。先用下列业务标识匹配已有对象，再填写两端的对象 ID。</p>
        <div v-for="side in sides" :key="side" class="key">
          <code>{{ side === 'source' ? 'from_entity_id' : 'to_entity_id' }}</code>
          <span>{{ side === 'source' ? '起点' : '终点' }} · {{ identifiers(side) }}</span>
        </div>
        <p v-if="required.length">另需同名列　{{ required.join('、') }}</p>
        <p v-if="optional.length">可选属性　{{ optional.join('、') }}</p>
        <p v-if="confirmationMode(relation) === 'human_only'">此关系须逐条人工认定。上传记录不会代替人工确认。</p>
        <div class="tools">
          <button type="button" @click="download">下载 CSV 模板</button>
          <button type="button" :aria-expanded="uploading" @click="uploading = !uploading; file = undefined">从 CSV 新建数据集</button>
        </div>
        <div v-if="uploading" class="upload">
          <p>上传会在数据目录保存文件信息、列和样本。请仅使用获准共享的 CSV，最大 10 MB。取消草稿不会删除数据集。</p>
          <div class="tools">
            <input type="file" aria-label="选择关联表 CSV" accept=".csv,text/csv" @change="selectFile">
            <button type="button" :disabled="!file" @click="upload">上传到目录</button>
          </div>
        </div>
      </fieldset>
      <fieldset :disabled="busy">
        <legend>2　选择数据集并核对两端</legend>
        <RelationJoinMapping :key="imported" v-model="mapping" ref="join" :identity-props="relation.identity_props || []"
          :source="entity(relation.source)" :target="entity(relation.target)" />
      </fieldset>
      <p v-if="error" role="alert" class="issue">{{ error }}</p>
      <div class="tools">
        <button class="primary" :disabled="busy || conflict || !join || !!join.validate()">{{ busy ? '处理中…' : '校验并保存来源' }}</button>
        <span>仅修改共享草稿，不导入关系。切换模型前会重新检查数据集。</span>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { importFactoryDataset } from '../api/factoryWorkspace.api'
import { bindRelationDataset, DesignError, type DesignRelation, type OntologyDraft, type RelationMapping } from '../api/ontologyDesign.api'
import { confirmationMode, endpointKeys } from '../composables/relationDesign'
import RelationJoinMapping from './RelationJoinMapping.vue'

const props = defineProps<{ relation: DesignRelation; draft: OntologyDraft }>()
const emit = defineEmits<{ saved: [doc: OntologyDraft] }>()
const sides = ['source', 'target'] as const
const open = ref(false)
const panel = ref<HTMLElement>()
defineExpose({ async configure() {
  if (!props.draft.can_write || !props.relation.can_bind_source) return
  open.value = true
  await nextTick()
  panel.value?.scrollIntoView({ block: 'start' })
} })
const busy = ref(false)
const conflict = ref(false)
const file = ref<File>()
const uploading = ref(false)
const imported = ref('')
const error = ref('')
const blocked = computed(() => props.relation.source_check?.status === 'blocked')
const join = ref<InstanceType<typeof RelationJoinMapping>>()
const mapping = ref<RelationMapping>(props.relation.mapping?.mode === 'join_table'
  ? { ...props.relation.mapping } : { mode: 'join_table' })
const required = computed(() => [...new Set([...(props.relation.identity_props ?? []),
  ...(props.relation.relation_properties ?? []).filter(p => p.required).map(p => p.name)])])
const optional = computed(() => (props.relation.relation_properties ?? []).map(p => p.name).filter(name => !required.value.includes(name)))
const entity = (key: string) => props.draft.entities.find(e => e.key === key)
function identifiers(side: typeof sides[number]) {
  return endpointKeys(props.relation, side).map(key => {
    const item = entity(key)
    const keys = item?.primary_keys.join(' + ')
    return (item?.label ?? key) + (keys ? '（' + keys + '）' : '')
  }).join(' 或 ')
}

function download() {
  const columns = [...new Set(['from_entity_id', 'to_entity_id', ...required.value, ...optional.value])]
  if (columns.some(k => !/^[A-Za-z_][A-Za-z0-9_]*$/.test(k))) {
    error.value = '存在非标准属性标识，请从数据目录选择已有数据集。'
    return
  }
  const url = URL.createObjectURL(new Blob([columns.join(',') + '\r\n'], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = props.relation.key + '.csv'
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

function selectFile(event: Event) {
  file.value = (event.target as HTMLInputElement).files?.[0]
  error.value = ''
}
async function upload() {
  if (!file.value || busy.value) return
  if (!/\.csv$/i.test(file.value.name) || !file.value.size || file.value.size > 10 * 1024 * 1024) {
    error.value = '请选择有表头且不超过 10 MB 的 CSV 文件。'
    return
  }
  busy.value = true
  error.value = ''
  try {
    const { data, status } = await importFactoryDataset(file.value)
    if (!data?.id) {
      error.value = status === 403 ? '没有上传数据集的权限。' : '未能上传，请检查 CSV 格式及数据目录权限。'
      return
    }
    const fields = data.schema?.fields?.map(f => f.name) ?? []
    mapping.value = { mode: 'join_table', dataset: data.id,
      source_field: fields.includes('from_entity_id') ? 'from_entity_id' : '',
      target_field: fields.includes('to_entity_id') ? 'to_entity_id' : '' }
    imported.value = data.id
    file.value = undefined
    uploading.value = false
  } finally {
    busy.value = false
  }
}
async function save() {
  if (busy.value || conflict.value || !join.value || join.value.validate()) return
  busy.value = true
  error.value = ''
  try {
    const next = await bindRelationDataset(props.draft, props.relation.key, mapping.value)
    emit('saved', next)
  } catch (e) {
    conflict.value = e instanceof DesignError && e.status === 409
    error.value = e instanceof Error ? e.message : '保存失败，请核对数据集。'
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.binding { scroll-margin-top: 76px; margin-top: 14px; border: 1px solid var(--line); border-radius: 7px; font-size: 13px; }
.check, .tools, .key { display: flex; flex-wrap: wrap; gap: 8px 16px; align-items: center; }
.check { justify-content: space-between; background: var(--paper-2); padding: 12px 14px; border-radius: 7px; }
.check div { display: grid; gap: 3px; flex: 1 1 240px; }
form { display: grid; grid-template-columns: minmax(0,1fr); gap: 16px; padding: 16px; }
fieldset { border: 0; padding: 0; min-width: 0; margin: 0; }
legend { font-weight: 600; padding: 0; margin-bottom: 10px; }
.key { margin: 6px 0; }
.key code { min-width: 128px; }
p, .tools span, .check span { margin: 6px 0; color: var(--muted); }
.check span { margin: 0; }
.tools { margin-top: 10px; }
input { max-width: 100%; }
.issue { color: var(--danger); }
button { color: var(--blue); font: inherit; background: var(--panel); border: 1px solid var(--line); border-radius: 6px; padding: 7px 12px; cursor: pointer; }
.primary, .check button { background: #2459c5; color: #fff; border-color: transparent; }
button:disabled { opacity: .55; cursor: default; }
button:focus-visible { outline: 2px solid var(--blue); outline-offset: 2px; }
</style>
