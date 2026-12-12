<template>
  <section ref="panel" class="conflict" aria-label="核对草稿修订">
    <p role="alert" :title="message">共享草稿或模型已变化。本次输入已保留，请核对最新修订。</p>
    <button v-if="!latest" type="button" :disabled="reading" @click="read">
      {{ reading ? '正在读取…' : '核对最新修订' }}
    </button>
    <p v-if="error">{{ error }}</p>
    <template v-if="latest">
      <strong>服务端 · 修订 {{ latest.revision }}</strong>
      <div v-if="current" class="definition">
        <strong>{{ current.label }} · {{ current.key }}</strong>
        <p v-if="!('type' in current)">{{ current.description || '未填写说明' }}</p>
        <template v-if="'properties' in current">
          <p>主键 {{ current.primary_keys.join(' + ') }} · 标题 {{ current.primary_display || '未指定' }}</p>
          <p v-if="current.data_source">来源 {{ current.data_source }}</p>
          <p v-for="p in current.properties" :key="p.key">{{ p.label }} · {{ describe(p) }}</p>
        </template>
        <template v-else-if="'cardinality' in current">
          <p>{{ current.source }} {{ directionSymbol(current.direction) }} {{ current.target }} · {{ directionLabel(current.direction) }} · {{ cardinalityLabel(current.cardinality) }}</p>
          <p>双向名称　{{ current.forward_label }} {{ current.forward_api }} / {{ current.reverse_label }} {{ current.reverse_api }}</p>
          <p>{{ models[relationModel(current)] }} · 数据来源　{{ sources[relationSource(current)] }} · 确认机制　{{ confirmations[confirmationMode(current)] }}</p>
          <p v-if="current.mapping && Object.keys(current.mapping).length > 1">映射　{{ Object.values(current.mapping).slice(1).join(' · ') }}</p>
          <p>身份属性　{{ current.identity_props?.join(' + ') || '无' }}</p>
          <p v-for="p in current.relation_properties" :key="p.name">{{ p.name }} · {{ p.struct_ref || p.type }} · {{ p.required ? '必填' : '可选' }} {{ p.description }}</p>
        </template>
        <template v-else-if="'fields' in current">
          <p v-for="f in current.fields" :key="f.key">{{ describe(f) }}</p>
          <p>引用 {{ current.references.join('、') || '无' }}</p>
        </template>
        <p v-else>{{ describe(current) }}</p>
      </div>
      <p v-else-if="command.action === 'create'">最新修订中尚无「{{ command.key }}」。</p>
      <p v-if="blocked" class="warning">{{ blocked }}</p>
      <template v-else>
        <p>{{ command.action === 'delete' ? '核对后仍需确认删除。' : '核对后请检查表单。再次保存将提交表单中的全部可编辑字段。' }}</p>
        <button type="button" @click="emit('reviewed', latest)">已核对，使用修订 {{ latest.revision }}</button>
      </template>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, shallowRef } from 'vue'
import { cardinalityLabel, directionLabel, directionSymbol, models, relationModel, sources, relationSource, confirmations, confirmationMode } from '../composables/relationDesign'
import { getOntologyDraft, type Command, type OntologyDraft, type StructField } from '../api/ontologyDesign.api'

const props = defineProps<{ draft: OntologyDraft; command: Command; message: string }>()
const emit = defineEmits<{ reviewed: [draft: OntologyDraft] }>()
const panel = ref<HTMLElement>()
const reading = ref(false)
const latest = shallowRef<OntologyDraft>()
const error = ref('')
const owner = computed(() => {
  const c = props.command
  if (c.action !== 'reset' && c.kind === 'property') return latest.value?.entities.find(e => e.key === c.owner)
})
const current = computed(() => {
  const d = latest.value
  const c = props.command
  if (!d || c.action === 'reset') return
  switch (c.kind) {
    case 'entity': return d.entities.find(e => e.key === c.key)
    case 'property': return owner.value?.properties.find(p => p.key === c.key)
    case 'relation': return d.relations.find(r => r.key === c.key)
    case 'struct': return d.structs.find(s => s.key === c.key)
  }
})
// Struct PATCH replaces the entire field list. Compare the two server snapshots,
// independently of any unsaved additions, edits or removals in the open form.
function changedFields(before: StructField[], after: StructField[]) {
  const original = new Map(before.map(f => [f.key, f]))
  const changes: string[] = []
  for (const field of after) {
    const previous = original.get(field.key)
    if (!previous) changes.push('新增 ' + field.key)
    else if (previous.type !== field.type || previous.struct_ref !== field.struct_ref ||
      previous.required !== field.required || previous.description !== field.description) {
      changes.push('修改 ' + field.key)
    }
    original.delete(field.key)
  }
  for (const key of original.keys()) changes.push('删除 ' + key)
  return changes.join('、')
}

const blocked = computed(() => {
  const d = latest.value
  const c = props.command
  const item = current.value
  if (!d) return ''
  if (d.base !== props.draft.base) return '生效本体已切换。请保留所需内容，关闭并刷新页面后重新编辑。'
  if (!d.can_write) return '当前草稿已变为只读。'
  if (c.action === 'reset') return '重置会清除其他人的改动，请关闭并刷新后重新检查改动。'
  if (c.kind === 'property' && !owner.value) return '所属对象已删除，请关闭并刷新。'
  if (c.kind === 'relation' && (!!props.draft.relation_design !== !!d.relation_design ||
    !!props.draft.relation_axes !== !!d.relation_axes || !!props.draft.relation_contract !== !!d.relation_contract)) return '服务能力已变化，请关闭并刷新后重新编辑。'
  if (c.action === 'create') {
    if (c.kind === 'entity' && !!props.draft.object_wizard !== !!d.object_wizard) return '创建方式已变化，请关闭并刷新后重新编辑。'
    return item ? '这个标识已被使用，请修改标识后再核对。' : ''
  }
  if (!item) return '定义已删除，请关闭并刷新。'
  if (('readonly' in item && item.readonly) || ('builtin' in item && item.builtin)) return '定义已变为只读。'
  if ('cardinality' in item && d.relation_design) {
    if (c.action === 'delete' && item.structure_lock) return '此关系已锁定，不能删除。'
    const before = props.draft.relations.find(r => r.key === item.key)
    if (JSON.stringify(before) !== JSON.stringify(item)) {
      return '此关系已被其他人修改。为免覆盖最新名称、映射或属性，请保留所需输入，关闭并刷新后重新编辑。'
    }
  }
  if ('fields' in item) {
    const previous = props.draft.structs.find(s => s.key === item.key)
    if (!previous) return '无法核对原结构体，请关闭并刷新后重新编辑。'
    const changes = changedFields(previous.fields, item.fields)
    if (changes) {
      const risk = c.action === 'delete' ? '删除会同时移除最新改动' : '保存会整组覆盖最新字段'
      return '服务端已' + changes + '。' + risk + '，请保留所需输入，关闭并刷新后重新编辑。'
    }
  }
  if ('fields' in item && item.references.length) {
    if (c.action === 'delete') return '此结构体已被引用，不能删除。'
    const fields = c.fields ?? []
    if (item.fields.some(f => !fields.some(v => v.key === f.key && v.type === f.type &&
      v.struct_ref === f.struct_ref && v.required === f.required)) ||
      fields.some(f => f.required && !item.fields.some(v => v.key === f.key))) {
      return '引用中的字段或约束有变化，请关闭并刷新后重新编辑。'
    }
  }
  if ('type' in item) {
    const key = owner.value?.primary_keys.includes(item.key)
    const fixed = key || owner.value?.primary_display === item.key || !!item.source_column
    const changingType = c.type !== item.type || c.struct_ref !== item.struct_ref
    if (c.action === 'delete' ? fixed : ((fixed || item.struct_ref) && changingType) || (key && c.required !== item.required)) {
      return '最新修订中的属性受保护，请关闭并刷新后重新编辑。'
    }
  }
  return ''
})
function describe(field: StructField) {
  return [field.key, field.type, field.struct_ref, field.required ? '必填' : '可选', field.description].filter(Boolean).join(' · ')
}

function reveal() {
  panel.value?.scrollIntoView({ block: 'nearest' })
}
async function read() {
  if (reading.value) return
  reading.value = true
  error.value = ''
  try {
    const doc = await getOntologyDraft()
    if (doc.base === props.draft.base && doc.revision <= props.draft.revision) {
      error.value = '尚未读到新修订，请稍后再试。'
    } else {
      latest.value = doc
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : '读取失败，请重试。'
  } finally {
    reading.value = false
    await nextTick()
    reveal()
  }
}
onMounted(reveal)
</script>

<style scoped>
.conflict { display: grid; gap: 8px; min-width: 0; padding: 12px 14px; border: 1px solid var(--line); border-radius: 8px; background: var(--paper-2); font-size: 13px; line-height: 1.5; overflow-wrap: anywhere; scroll-margin-bottom: 68px; }
.definition { max-height: 22dvh; overflow: auto; border-block: 1px solid var(--line); padding: 8px 0; white-space: pre-line; }
p { margin: 0; }
[role=alert], .warning { color: var(--danger); }
button { justify-self: start; font: inherit; color: var(--blue); background: var(--panel); border: 1px solid var(--blue); padding: 7px 11px; border-radius: 6px; cursor: pointer; }
</style>
