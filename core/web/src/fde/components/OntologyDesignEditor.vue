<template>
  <dialog ref="dialog" :class="{ wide: form.action !== 'reset' && form.kind === 'struct' }" aria-labelledby="editor-title" @cancel.prevent="close">
    <form :inert="busy" :aria-busy="busy" @submit.prevent="submit">
      <header>
        <div>
          <small>共享草稿　/　修订 {{ draft.revision }}</small>
          <h2 id="editor-title">{{ title }}</h2>
        </div>
        <button type="button" aria-label="关闭" :disabled="busy" @click="close">×</button>
      </header>

      <template v-if="form.action === 'reset'">
        <p>将清除当前租户所有协作者在此模型下保存的未发布改动。重置后无法在这里找回，建议先导出草稿。</p>
        <p>草稿将与生效本体 {{ draft.domain }} · {{ draft.version }}（{{ draft.base.slice(0, 8) }}）一致。生效本体和业务记录保持不变。</p>
      </template>
      <template v-else-if="form.action === 'delete'">
        <p>从草稿删除{{ nouns[form.kind] }}「{{ deletion?.label || form.label }}」？</p>
        <code>{{ form.owner ? form.owner + '.' : '' }}{{ form.key }}</code>
        <section v-if="deletion" class="impact" aria-label="删除影响">
          <template v-if="'properties' in deletion">
            <p>将同时移除 {{ deletion.properties.length }} 个属性{{ deletion.data_source ? '和来源映射 ' + deletion.data_source : '' }}。</p>
            <details v-if="deletion.properties.length">
              <summary>查看属性</summary>
              <p v-for="p in deletion.properties" :key="p.key">{{ display(p) }}</p>
            </details>
            <p v-if="links.length" class="blocked">有 {{ links.length }} 条关系仍在引用此对象，请先处理关系。</p>
            <p v-for="(r, i) in links" :key="i">{{ display(r) }} · {{ r.source }} {{ directionSymbol(r.direction) }} {{ r.target }}</p>
            <p v-if="!links.length">当前草稿中未发现直接关联的关系。</p>
          </template>
          <template v-else-if="'fields' in deletion">
            <p>将移除 {{ deletion.fields.length }} 个字段，当前草稿显示 {{ deletion.references.length }} 处引用。</p>
            <p v-for="f in deletion.fields" :key="f.key">{{ f.key }} · {{ f.struct_ref || f.type }}</p>
          </template>
          <p v-else-if="'cardinality' in deletion">
            将移除 {{ deletion.source }} {{ directionSymbol(deletion.direction) }} {{ deletion.target }}（{{ cardinalityLabel(deletion.cardinality) }}）这条关系，保留两端对象。
          </p>
          <p v-else-if="form.kind === 'entity_interface'">
            将解除对象 {{ owner?.label || form.owner }} 对接口「{{ form.label || form.key }}」的实现与共享属性映射，保留对象自身属性与接口契约定义。
          </p>
          <p v-else-if="'shared_properties' in deletion">
            将移除接口契约 {{ deletion.key }}（含 {{ deletion.shared_properties.length }} 项共享属性）。
          </p>
          <p v-else-if="'type' in deletion">
            将从 {{ owner?.label }} 移除{{ deletion.required ? '必填' : '可选' }}属性 {{ deletion.key }}（{{ deletion.type }}）。
            <span v-if="deletion.struct_ref">保留结构体 {{ deletion.struct_ref }}。</span>
          </p>
        </section>
        <p class="help">这里只列出当前草稿可见的影响。服务端会检查本体内部引用，视图和外部应用的依赖需另行核对。生效本体和业务记录保持不变。</p>
      </template>
      <template v-else>
        <p v-if="form.owner" class="help">所属对象　{{ form.owner }}</p>
        <label>{{ nouns[form.kind] }}名称
          <input v-model.trim="form.label" autofocus required maxlength="256" :placeholder="example[form.kind].label" />
        </label>
        <label>唯一标识
          <input v-model.trim="form.key" :disabled="form.action === 'update'" :pattern="pattern" maxlength="128" required
            :placeholder="example[form.kind].key" title="使用字母、数字和下划线，且不以数字开头" />
        </label>
        <p v-if="form.action === 'create'" class="help">使用字母、数字和下划线，不能以数字开头。保存后标识固定。</p>
        <div v-if="form.kind === 'entity' && form.action === 'create'" class="pair">
          <label>主键字段<input v-model.trim="form.primary_key" :pattern="pattern" maxlength="128" required title="请填写有效的主键字段标识" /></label>
          <label>主键类型<select v-model="form.primary_type" aria-label="主键类型"><option value="string">字符串</option><option value="int">整数</option></select></label>
        </div>
        <template v-if="form.kind === 'property'">
          <div class="pair">
            <label>属性类型
              <OntologyPropertyType v-model:type="form.type" v-model:reference="form.struct_ref"
                :types="scalarTypes" :structs="draft.structs" aria-label="属性类型" :disabled="!!typeProtection" />
            </label>
            <label class="check"><input v-model="form.required" :disabled="isKey" type="checkbox" />属性必填</label>
          </div>
          <label v-if="isStruct(form.type) && !(form.type === 'struct' && propertyStruct?.builtin && propertyStruct.key === 'Money')">引用结构体
            <select v-model="form.struct_ref" aria-label="引用结构体" required :disabled="!!typeProtection">
              <option :value="undefined" disabled>选择结构体</option>
              <option v-for="s in draft.structs" :key="s.key" :value="s.key">{{ s.label === s.key ? s.key : s.key + ' · ' + s.label }}</option>
            </select>
          </label>
          <StructFieldSummary v-if="form.type === 'struct' && form.struct_ref"
            :definition="propertyStruct" :reference="form.struct_ref" :required="!!form.required" />
          <div v-if="supportsValueTypeBinding(form.type)" class="vt-picker">
            <label>绑定值类型（选填）
              <select v-model="valueTypeChoice" aria-label="绑定值类型">
                <option value="">不绑定（仅使用基础类型 {{ form.type }}）</option>
                <option v-for="vt in compatibleValueTypes" :key="vt.id + '@' + vt.version" :value="vt.id + '@' + vt.version">
                  {{ vt.name }} · {{ vt.id }}@{{ vt.version }}
                </option>
                <option v-if="valueTypeChoice && !selectedValueType" :value="valueTypeChoice">
                  {{ valueTypeChoice }}（已绑定）
                </option>
              </select>
            </label>
            <p v-if="selectedValueType" class="vt-summary">
              <strong>{{ selectedValueType.name }}</strong> · {{ formatValueTypeConstraints(selectedValueType) }}
            </p>
            <p v-else-if="valueTypesLoaded && !compatibleValueTypes.length" class="help">
              当前工作区暂无兼容 {{ form.type }} 的自定义值类型，可在左侧「值类型」中创建正则、范围或枚举约束。
            </p>
          </div>
          <p v-if="typeProtection" class="help">{{ typeProtection }}</p>
        </template>
        <template v-if="form.kind === 'struct' && form.fields">
          <div class="field-heading">
            <strong>字段 · {{ form.fields.length }}</strong>
            <button type="button" @click="form.fields.push({ key: '', type: 'string', required: false, description: '' })">＋ 新增字段</button>
          </div>
          <p v-if="inUse" class="help">此结构体已被引用，可编辑说明或新增可选字段。</p>
          <section v-for="(f, index) in form.fields" :key="index" class="field">
            <div class="columns">
              <label>字段标识
                <input v-model.trim="f.key" required :pattern="pattern" maxlength="128" :disabled="originals.has(f)" placeholder="例如，city" />
              </label>
              <label>字段类型
                <select v-model="f.type" required :disabled="inUse && originals.has(f)">
                  <option v-if="!propertyTypes.includes(f.type)" :value="f.type">{{ f.type }}</option>
                  <option v-for="type in propertyTypes" :key="type" :value="type">{{ type }}</option>
                </select>
              </label>
              <label class="check"><input v-model="f.required" :disabled="inUse" type="checkbox" />必填</label>
              <button type="button" class="remove" :aria-label="'移除字段 ' + (f.key || (index + 1))"
                :disabled="form.fields.length < 2 || (inUse && originals.has(f))" @click="form.fields.splice(index, 1)">移除</button>
            </div>
            <label v-if="isStruct(f.type)">引用结构体
              <select v-model="f.struct_ref" required :disabled="inUse && originals.has(f)">
                <option :value="undefined" disabled>选择结构体</option>
                <option v-for="s in draft.structs" :key="s.key" :value="s.key" :disabled="s.key === form.key">{{ display(s) }}</option>
              </select>
            </label>
            <input v-model.trim="f.description" :aria-label="'字段说明 ' + (index + 1)" maxlength="8192" placeholder="字段说明（选填）" />
          </section>
        </template>
        <template v-if="form.kind === 'relation'">
          <div class="pair">
            <label>起点对象
              <select v-model="form.source" aria-label="起点对象" required>
                <option value="" disabled>选择起点</option>
                <option v-for="e in draft.entities" :key="e.key" :value="e.key">{{ display(e) }}</option>
              </select>
            </label>
            <label>终点对象
              <select v-model="form.target" aria-label="终点对象" required>
                <option value="" disabled>选择终点</option>
                <option v-for="e in draft.entities" :key="e.key" :value="e.key">{{ display(e) }}</option>
              </select>
            </label>
          </div>
          <label>数量关系
            <select v-model="form.cardinality" aria-label="数量关系" required>
              <option value="" disabled>选择数量关系</option>
              <option v-for="(_, key) in cardinalities" :key="key" :value="key">{{ cardinalityLabel(key) }}</option>
              <option v-if="form.cardinality && !(form.cardinality in cardinalities)" :value="form.cardinality">{{ cardinalityLabel(form.cardinality) }}</option>
            </select>
          </label>
        </template>
        <label>业务说明（选填）
          <textarea v-model.trim="form.description" rows="3" maxlength="8192" placeholder="说明定义、使用范围或业务口径" />
        </label>
      </template>
      <OntologyDraftConflict v-if="stale" :draft="draft" :command="form" :message="error" @reviewed="reviewed" />
      <p v-else-if="error" ref="errorNotice" class="error" role="alert">{{ error }}</p>
      <footer>
        <button type="button" :disabled="busy" @click="close">取消</button>
        <button v-if="!stale" type="submit" :class="danger ? 'danger' : 'primary'" :disabled="cannotSave">
          {{ busy ? '正在提交…' : form.action === 'reset' ? '确认重置' : danger ? '确认删除' : '保存草稿' }}
        </button>
      </footer>
    </form>
  </dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { groupScope, listValueTypes, type ValueType } from '../api/groups.api'
import { DesignError, saveOntologyDraft, type Command, type Definition, type Kind, type OntologyDraft } from '../api/ontologyDesign.api'
import { cardinalities, cardinalityLabel, directionSymbol } from '../composables/relationDesign'
import { compatibleValueBaseType, formatValueTypeConstraints, supportsValueTypeBinding } from '../composables/typeCompatibility'
import StructFieldSummary from './StructFieldSummary.vue'
import OntologyPropertyType from './OntologyPropertyType.vue'
import OntologyDraftConflict from './OntologyDraftConflict.vue'

const props = defineProps<{ draft: OntologyDraft; command: Command }>()
const emit = defineEmits<{
  close: []
  saved: [draft: OntologyDraft, change: Command]
  reviewed: [draft: OntologyDraft]
}>()
const route = useRoute()
const dialog = ref<HTMLDialogElement>()
const form = ref<Command>({ ...props.command })
const busy = ref(false)
const error = ref('')
const errorNotice = ref<HTMLElement>()
const stale = ref(false)
const valueTypes = ref<ValueType[]>([])
const valueTypesLoaded = ref(false)
const nouns: Record<Kind, string> = {
  entity: '对象',
  property: '属性',
  relation: '关系',
  struct: '结构体',
  interface: '接口',
  entity_interface: '接口实现',
  action: '行动类型',
  journey: '业务旅程',
}
const example: Record<Kind, { label: string; key: string }> = {
  entity: { label: '例如，企业', key: 'Company' },
  property: { label: '例如，企业名称', key: 'company_name' },
  struct: { label: '例如，地址', key: 'PostalAddress' },
  relation: { label: '例如，属于', key: 'belongs_to' },
  interface: { label: '例如，商事主体', key: 'LegalSubject' },
  entity_interface: { label: '例如，商事主体', key: 'LegalSubject' },
  action: { label: '例如，批复额度', key: 'approve_limit' },
  journey: { label: '例如，授信审批旅程', key: 'credit_journey' },
}
const pattern = '[a-zA-Z_][a-zA-Z0-9_]*'
const scalarTypes = ['string', 'text', 'int', 'int64', 'float', 'decimal', 'money_fen', 'rate_bps', 'bool', 'date', 'datetime', 'timestamp', 'json', 'string[]']
const propertyTypes = computed(() => props.draft.structs.length ? [...scalarTypes, 'struct', 'struct[]'] : scalarTypes)
const isStruct = (type?: string) => type === 'struct' || type === 'struct[]'
const owner = computed(() => {
  const c = props.command
  if (c.action !== 'reset' && (c.kind === 'property' || c.kind === 'entity_interface')) {
    return props.draft.entities.find(e => e.key === c.owner)
  }
})
const originalProperty = computed(() => {
  const c = props.command
  if (c.action !== 'update' || c.kind !== 'property') return undefined
  return owner.value?.properties.find(p => p.key === c.key)
})
const compatibleValueTypes = computed(() => {
  const c = form.value
  if (c.action === 'reset' || c.kind !== 'property' || !supportsValueTypeBinding(c.type)) return []
  return valueTypes.value.filter(vt => compatibleValueBaseType(vt.base_type, c.type))
})
const valueTypeChoice = computed({
  get() {
    const c = form.value
    if (c.action === 'reset' || c.kind !== 'property' || !c.value_type_ref) return ''
    return `${c.value_type_ref}@${c.value_type_version || '1.0.0'}`
  },
  set(raw: string) {
    const c = form.value
    if (c.action === 'reset' || c.kind !== 'property') return
    if (!raw) {
      c.value_type_ref = ''
      c.value_type_version = ''
      return
    }
    const at = raw.lastIndexOf('@')
    c.value_type_ref = at > 0 ? raw.slice(0, at) : raw
    c.value_type_version = at > 0 ? raw.slice(at + 1) : '1.0.0'
  },
})
const selectedValueType = computed(() => {
  const c = form.value
  if (c.action === 'reset' || c.kind !== 'property' || !c.value_type_ref) return undefined
  return valueTypes.value.find(vt => vt.id === c.value_type_ref && vt.version === c.value_type_version)
})
watch(() => form.value.action !== 'reset' ? form.value.type : '', nextType => {
  const c = form.value
  if (c.action === 'reset' || c.kind !== 'property' || !c.value_type_ref) return
  if (!supportsValueTypeBinding(nextType) || (selectedValueType.value && !compatibleValueBaseType(selectedValueType.value.base_type, nextType))) {
    c.value_type_ref = ''
    c.value_type_version = ''
  }
})
const isKey = computed(() => {
  const c = props.command
  return c.action === 'update' && !!owner.value?.primary_keys.includes(c.key)
})
const typeProtection = computed(() => {
  const c = props.command
  if (c.action !== 'update' || !owner.value) return ''
  const property = owner.value.properties.find(p => p.key === c.key)
  if (isKey.value) return '主键的类型和必填设置受保护。'
  if (owner.value.primary_display === c.key) return '标题属性不能删除或更改类型。'
  if (property?.source_column) return '已映射来源列「' + property.source_column + '」，不能删除或更改类型。'
  if (property?.struct_ref) return '已保存的结构体引用和属性类型不能更改。'
  return ''
})
const propertyStruct = computed(() => {
  const c = form.value
  if (c.action === 'reset' || c.kind !== 'property' || !isStruct(c.type)) return
  return props.draft.structs.find(s => s.key === c.struct_ref)
})
const missingStruct = computed(() => {
  const c = form.value
  return (c.action === 'create' || c.action === 'update') && c.kind === 'property' && isStruct(c.type) && !propertyStruct.value
})
const originals = new Set(form.value.action === 'update' ? form.value.fields : [])
const inUse = computed(() => {
  const c = props.command
  return c.action === 'update' && c.kind === 'struct' && !!props.draft.structs.find(s => s.key === c.key)?.references.length
})
const deletion = computed(() => {
  const c = props.command
  if (c.action !== 'delete') return
  switch (c.kind) {
    case 'entity': return props.draft.entities.find(e => e.key === c.key)
    case 'property': return owner.value?.properties.find(p => p.key === c.key)
    case 'relation': return props.draft.relations.find(r => r.key === c.key)
    case 'struct': return props.draft.structs.find(s => s.key === c.key)
    case 'interface': return props.draft.interfaces.find(i => i.key === c.key)
    case 'entity_interface': return owner.value?.implements?.find(i => i.key === c.key)
    case 'action': return props.draft.actions.find(a => a.key === c.key)
    case 'journey': return props.draft.journeys.find(j => j.key === c.key)
  }
})
const links = computed(() => {
  const c = props.command
  if (c.action !== 'delete' || c.kind !== 'entity') return []
  return props.draft.relations.filter(r => [r.source, r.target].some(side => side.split(' / ').includes(c.key)))
})
const cannotSave = computed(() => {
  if (!props.draft.can_write || busy.value || stale.value || missingStruct.value) return true
  if (form.value.action !== 'delete') return false
  const item = deletion.value
  if (!item) return true
  if (form.value.kind === 'entity_interface') return false
  if ('shared_properties' in item) return !!item.references.length
  if ('fields' in item) return item.builtin || !!item.references.length
  if ('cardinality' in item) return item.readonly || !!item.structure_lock
  if ('properties' in item) return !!links.value.length
  if ('type' in item) return !!item.source_column || owner.value?.primary_display === item.key || !!owner.value?.primary_keys.includes(item.key)
  return false
})
const danger = computed(() => ['delete', 'reset'].includes(form.value.action))
const title = computed(() => {
  const item = form.value
  if (item.action === 'reset') return '重置共享草稿'
  return { create: '新建', update: '编辑', delete: '删除' }[item.action] + nouns[item.kind]
})

function display(e: Definition) {
  return e.label === e.key ? e.key : e.label + ' · ' + e.key
}

function close() {
  if (!busy.value) emit('close')
}

function reviewed(next: OntologyDraft) {
  emit('reviewed', next)
  stale.value = false
  error.value = ''
}

async function submit() {
  if (cannotSave.value) return
  busy.value = true
  error.value = ''
  try {
    const submitted = { ...form.value }
    if (submitted.action !== 'reset') {
      if (!isStruct(submitted.type)) delete submitted.struct_ref
      if (submitted.kind === 'property' && submitted.action !== 'delete') {
        if (!supportsValueTypeBinding(submitted.type) || !submitted.value_type_ref) {
          if (submitted.action === 'update' && originalProperty.value?.value_type_ref) {
            submitted.value_type_ref = ''
            submitted.value_type_version = ''
          } else {
            delete submitted.value_type_ref
            delete submitted.value_type_version
          }
        }
      }
      submitted.fields = submitted.fields?.map(f => ({ ...f, struct_ref: isStruct(f.type) ? f.struct_ref : undefined }))
    }
    const saved = await saveOntologyDraft(props.draft, submitted, groupScope(route.query))
    emit('saved', saved, submitted)
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '未能确认保存结果，请刷新后核对。'
    stale.value = reason instanceof DesignError && [404, 409].includes(reason.status)
    await nextTick()
    errorNotice.value?.scrollIntoView({ block: 'nearest' })
  } finally {
    busy.value = false
  }
}

onMounted(async () => {
  dialog.value?.showModal()
  if (props.command.action !== 'reset' && props.command.kind === 'property' && props.command.action !== 'delete') {
    try {
      const res = await listValueTypes(groupScope(route.query))
      valueTypes.value = Array.isArray(res?.items) ? res.items : []
    } catch {
      valueTypes.value = []
    } finally {
      valueTypesLoaded.value = true
    }
  }
})
</script>

<style scoped>
dialog { position: fixed; inset: 0; margin: auto; padding: 0; width: min(490px, 94vw); max-height: 92dvh; background: var(--panel); color: var(--ink); border-radius: 14px; border: 1px solid var(--line); box-shadow: 0 24px 90px #0003; }
dialog::backdrop { background: #0f172a65; }
form { display: grid; grid-template-columns: minmax(0, 1fr); gap: 15px; padding: 24px; font-size: 14px; }
header, footer { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
h2 { font-size: 19px; font-weight: 650; margin: 3px 0 0; }
small, .help { color: var(--muted); font-size: 12px; }
p, code { margin: 0; overflow-wrap: anywhere; }
.impact { min-width: 0; display: grid; gap: 6px; background: var(--paper-2); padding: 12px; border-radius: 8px; font-size: 13px; }
.impact details { max-height: 22dvh; overflow: auto; }
.impact summary { cursor: pointer; color: var(--blue); }
.blocked { color: var(--danger); }
label { font-size: 13px; font-weight: 550; display: grid; gap: 5px; min-width: 0; }
.pair { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.check { display: flex; align-items: center; margin-top: 20px; }
.wide { width: min(660px, 94vw); }
.field-heading { display: flex; justify-content: space-between; align-items: center; }
.field { display: grid; gap: 10px; border-bottom: 1px solid var(--line); padding-bottom: 15px; min-width: 0; }
.columns { display: grid; grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr) auto auto; gap: 12px; align-items: end; }
.columns .check { align-self: center; white-space: nowrap; }
.remove { font-size: 13px; }
.vt-picker { display: grid; gap: 6px; }
.vt-summary { padding: 7px 10px; border-radius: 6px; background: var(--paper-2); border: 1px solid var(--line); color: var(--muted); font-size: 12px; }
.vt-summary strong { color: var(--ink); }
@media (max-width: 590px) {
  .columns { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .columns .check { margin-top: 0; }
  form { padding: 16px; }
  .pair { grid-template-columns: minmax(0, 1fr); }
  .pair .check { margin-top: 0; }
  button, input:not([type="checkbox"]), select { min-height: 40px; }
}
input, select, textarea, button { border-radius: 7px; border: 1px solid var(--line); padding: 8px 11px; font: inherit; color: inherit; background: var(--panel); }
input:not([type="checkbox"]), select, textarea { box-sizing: border-box; width: 100%; min-width: 0; font-size: 14px; font-weight: 400; }
input[type="checkbox"] { width: 16px; height: 16px; accent-color: #2563eb; }
textarea { resize: vertical; }
:disabled { background: var(--paper); color: var(--muted); cursor: not-allowed; }
:focus-visible { outline: 2px solid var(--blue); outline-offset: 1px; }
button { cursor: pointer; }
header button { font-size: 20px; line-height: 1; border: 0; }
footer { justify-content: flex-end; margin-top: 3px; }
form:has(.struct-fields) { gap: 12px; padding-bottom: 0; }
form:has(.struct-fields) footer {
  position: sticky; bottom: 0; background: var(--panel); border-top: 1px solid var(--line);
  padding-block: 12px; margin-top: 0;
}
.primary:not(:disabled), .danger:not(:disabled) { color: #fff; background: #1d56c4; border-color: transparent; }
.danger:not(:disabled) { background: #be3030; }
.error { scroll-margin-bottom: 68px; color: var(--danger); background: color-mix(in srgb, var(--danger) 8%, transparent); padding: 9px 12px; border-radius: 6px; }
</style>
