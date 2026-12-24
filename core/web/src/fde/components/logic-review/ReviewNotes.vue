<script setup lang="ts">
import { computed, ref } from 'vue'
import reqText from '../../../../../docs/architecture/06-业务逻辑/aip-logic-studio/requirements.json?raw'
import noteText from '../../../../../docs/architecture/06-业务逻辑/aip-logic-studio/review-annotations.json?raw'

type Spec = { id: string; title: string; businessPurpose: string; [key: string]: string | string[] }
const doc = JSON.parse(reqText) as {
  feature: { version: string }
  requirements: Spec[]
  actors: { id: string; name: string }[]
  sources: { id: string; title: string }[]
}
const notes = JSON.parse(noteText).annotations as { id: string; requirementIds: string[] }[]
const fields = {
  actorIds: '角色',
  preconditions: '前提',
  flow: '操作',
  rules: '规则',
  exceptions: '异常',
  data: '数据',
  permissions: '权限',
  acceptance: '验收',
  sourceRefs: '来源'
}
const labels = new Map([
  ...doc.actors.map(a => [a.id, a.name] as const),
  ...doc.sources.map(s => [s.id, s.title] as const)
])
const dialog = ref<HTMLDialogElement>()
const index = ref(0)
const selected = ref('')
const text = ref('')
const message = ref('')
const list = computed(() =>
  doc.requirements.filter(item => notes[index.value]?.requirementIds.includes(item.id))
)
const current = computed(() => list.value.find(item => item.id === selected.value))
const storageKey = 'cognitive.logic.reviewChanges.1'
const changes = ref<Record<string, unknown>[]>([])
try {
  const saved = JSON.parse(localStorage.getItem(storageKey) || '[]')
  if (Array.isArray(saved)) changes.value = saved
} catch {
  message.value = '本地存储不可用，建议将只保留在本次会话。'
}
function open(i: number) {
  index.value = i
  selected.value = list.value[0]!.id
  text.value = ''
  dialog.value?.showModal()
}
function propose() {
  const spec = current.value
  if (!spec || !text.value.trim()) return
  changes.value.push({
    id: `CHANGE-${Date.now()}`,
    annotationId: notes[index.value]!.id,
    requirementId: spec.id,
    baseFeatureVersion: doc.feature.version,
    field: 'rules',
    before: spec.rules,
    after: [...spec.rules!, text.value.trim()],
    comment: text.value.trim(),
    status: 'proposed',
    createdAt: new Date().toISOString()
  })
  text.value = ''
  try {
    localStorage.setItem(storageKey, JSON.stringify(changes.value))
    message.value = '已保存为本地提案，未改变原需求。'
  } catch {
    message.value = '未写入本地存储，请导出本次建议。'
  }
}
function exportChanges() {
  const a = document.createElement('a')
  a.href = URL.createObjectURL(
    new Blob([JSON.stringify({ schemaVersion: '1.0', changes: changes.value }, null, 2)], {
      type: 'application/json'
    })
  )
  a.download = 'review-changes.json'
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 1000)
}
defineExpose({ open })
</script>
<template>
  <dialog ref="dialog" aria-label="需求评审">
    <header>
      <b>需求评审 · {{ doc.feature.version }}</b
      ><button @click="dialog?.close()">关闭</button>
    </header>
    <select v-model="selected" aria-label="选择需求" @change="text = ''">
      <option v-for="item in list" :key="item.id" :value="item.id">{{ item.id }} · {{ item.title }}</option>
    </select>
    <template v-if="current">
      <p>{{ current.businessPurpose }}</p>
      <dl>
        <template v-for="(label, key) in fields" :key="key">
          <dt>{{ label }}</dt>
          <dd>{{ (current[key] as string[]).map(v => labels.get(v) || v).join('；') }}</dd>
        </template>
      </dl>
      <textarea v-model="text" rows="2" placeholder="建议补充的规则" aria-label="建议补充的规则"></textarea>
      <p role="status">{{ message }}</p>
      <footer>
        <button :disabled="!changes.length" @click="exportChanges">导出建议 ({{ changes.length }})</button>
        <button class="primary" :disabled="!text.trim()" @click="propose">保存提案</button>
      </footer>
    </template>
  </dialog>
</template>
