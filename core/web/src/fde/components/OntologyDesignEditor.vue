<template>
  <dialog ref="dialog" :class="{ wide: form.action !== 'reset' && form.kind === 'struct' }" aria-labelledby="editor-title" @cancel.prevent="close">
    <form :inert="busy" :aria-busy="busy" @submit.prevent="submit">
      <header>
        <div>
          <small>本体草稿　/　修订 {{ draft.revision }}</small>
          <h2 id="editor-title">{{ title }}</h2>
        </div>
        <button type="button" aria-label="关闭" :disabled="busy" @click="close">×</button>
      </header>

      <p v-if="form.action === 'reset'">将移除本租户当前模型的全部未发布改动，恢复至 {{ draft.domain }} · {{ draft.version }}。此操作会影响共同编辑者。</p>
      <template v-else-if="form.action === 'delete'">
        <p>确定从草稿删除{{ nouns[form.kind] }}「{{ form.label }}」？</p>
        <code>{{ form.owner ? form.owner + '.' : '' }}{{ form.key }}</code>
        <p class="help">{{ form.kind === 'entity' ? '其下的属性会一起移除。' : '' }}服务端将检查引用。已发布模型和业务实例保持不变。</p>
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
              <select v-model="form.type" aria-label="属性类型" required :disabled="isKey || fixedRef">
                <option v-for="type in propertyTypes" :key="type" :value="type">{{ type }}</option>
              </select>
            </label>
            <label class="check"><input v-model="form.required" :disabled="isKey" type="checkbox" />必填</label>
          </div>
          <label v-if="isStruct(form.type)">引用结构体
            <select v-model="form.struct_ref" aria-label="引用结构体" required :disabled="isKey || fixedRef">
              <option :value="undefined" disabled>选择结构体</option>
              <option v-for="s in draft.structs" :key="s.key" :value="s.key">{{ display(s) }}</option>
            </select>
          </label>
          <p v-if="isKey" class="help">主键的类型和必填设置受保护。</p>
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
                <input v-model.trim="f.key" required :pattern="pattern" maxlength="128" :disabled="originals.has(f)" placeholder="例如，annual_rent_fen" />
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
          <label>关系基数
            <select v-model="form.cardinality" aria-label="关系基数" required>
              <option v-for="(name, key) in cardinalities" :key="key" :value="key">{{ name }}</option>
              <option v-if="form.cardinality && !(form.cardinality in cardinalities)" :value="form.cardinality">{{ form.cardinality }}</option>
            </select>
          </label>
        </template>
        <label>业务说明（选填）
          <textarea v-model.trim="form.description" rows="3" maxlength="8192" placeholder="说明定义、使用范围或业务口径" />
        </label>
      </template>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <footer>
        <button type="button" :disabled="busy" @click="close">取消</button>
        <button v-if="stale" type="button" class="primary" @click="emit('reload')">放弃本次输入并刷新</button>
        <button v-else type="submit" :class="danger ? 'danger' : 'primary'" :disabled="busy">
          {{ busy ? '正在提交…' : form.action === 'reset' ? '确认恢复' : danger ? '确认删除' : '保存草稿' }}
        </button>
      </footer>
    </form>
  </dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { DesignError, saveOntologyDraft, type Command, type Definition, type OntologyDraft } from '../api/ontologyDesign.api'

const props = defineProps<{ draft: OntologyDraft; command: Command }>()
const emit = defineEmits<{
  close: []
  saved: [draft: OntologyDraft, change: Command]
  reload: []
}>()
const dialog = ref<HTMLDialogElement>()
const form = ref<Command>({ ...props.command })
const busy = ref(false)
const error = ref('')
const stale = ref(false)
const nouns = { entity: '对象', property: '属性', relation: '关系', struct: '结构体' }
const example = {
  entity: { label: '例如，企业', key: 'Company' },
  property: { label: '例如，企业名称', key: 'company_name' },
  struct: { label: '例如，租约信息', key: 'LeaseInfo' },
  relation: { label: '例如，持有股权', key: 'holds_equity' }
}
const pattern = '[a-zA-Z_][a-zA-Z0-9_]*'
const cardinalities: Record<string, string> = {
  '1:1': '一对一　1:1', '1:N': '一对多　1:N', 'N:1': '多对一　N:1', 'M:N': '多对多　M:N'
}
const propertyTypes = ['string', 'text', 'int', 'int64', 'float', 'decimal', 'money_fen', 'rate_bps', 'bool', 'date', 'datetime', 'timestamp', 'json', 'string[]']
if (props.draft.structs.length) propertyTypes.push('struct', 'struct[]')
const isStruct = (type?: string) => type === 'struct' || type === 'struct[]'
const fixedRef = props.command.action === 'update' && !!props.command.struct_ref
const originals = new Set(form.value.action === 'update' ? form.value.fields : [])
const inUse = computed(() => {
  const c = props.command
  return c.action === 'update' && c.kind === 'struct' && !!props.draft.structs.find(s => s.key === c.key)?.references.length
})
if (props.command.action !== 'reset' && props.command.type && !propertyTypes.includes(props.command.type)) {
  propertyTypes.push(props.command.type)
}
const isKey = computed(() => {
  const c = props.command
  return c.action === 'update' && c.kind === 'property' && props.draft.entities.find(e => e.key === c.owner)?.primary_keys.includes(c.key)
})
const danger = computed(() => ['delete', 'reset'].includes(form.value.action))
const title = computed(() => {
  const item = form.value
  if (item.action === 'reset') return '恢复到已发布版本'
  return { create: '新建', update: '编辑', delete: '删除' }[item.action] + nouns[item.kind]
})

function display(e: Definition) {
  return e.label === e.key ? e.key : e.label + ' · ' + e.key
}

function close() {
  if (!busy.value) emit('close')
}

async function submit() {
  if (busy.value || stale.value) return
  busy.value = true
  error.value = ''
  try {
    const submitted = { ...form.value }
    if (submitted.action !== 'reset') {
      if (!isStruct(submitted.type)) delete submitted.struct_ref
      submitted.fields = submitted.fields?.map(f => ({ ...f, struct_ref: isStruct(f.type) ? f.struct_ref : undefined }))
    }
    const saved = await saveOntologyDraft(props.draft, submitted)
    emit('saved', saved, submitted)
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '未能确认保存结果，请刷新后核对。'
    stale.value = reason instanceof DesignError && [404, 409].includes(reason.status)
  } finally {
    busy.value = false
  }
}

onMounted(() => dialog.value?.showModal())
</script>

<style scoped>
dialog { position: fixed; inset: 0; margin: auto; padding: 0; width: min(490px, 94vw); max-height: 92dvh; background: var(--panel); color: var(--ink); border-radius: 14px; border: 1px solid var(--line); box-shadow: 0 24px 90px #0003; }
dialog::backdrop { background: #0f172a65; }
form { display: grid; gap: 15px; padding: 24px; font-size: 14px; }
header, footer { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
h2 { font-size: 19px; font-weight: 650; margin: 3px 0 0; }
small, .help { color: var(--muted); font-size: 12px; }
p { margin: 0; overflow-wrap: anywhere; }
label { font-size: 13px; font-weight: 550; display: grid; gap: 5px; min-width: 0; }
.pair { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.check { display: flex; align-items: center; margin-top: 20px; }
.wide { width: min(660px, 94vw); }
.field-heading { display: flex; justify-content: space-between; align-items: center; }
.field { display: grid; gap: 10px; border-bottom: 1px solid var(--line); padding-bottom: 15px; min-width: 0; }
.columns { display: grid; grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr) auto auto; gap: 12px; align-items: end; }
.columns .check { align-self: center; white-space: nowrap; }
.remove { font-size: 13px; }
@media (max-width: 590px) {
  .columns { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .columns .check { margin-top: 0; }
  form { padding: 16px; }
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
.primary, .danger { color: #fff; background: #1d56c4; border-color: transparent; }
.danger { background: #be3030; }
.error { color: var(--danger); background: color-mix(in srgb, var(--danger) 8%, transparent); padding: 9px 12px; border-radius: 6px; }
</style>
