<template>
  <dialog ref="modal" aria-labelledby="set-title" @close="emit('close')">
    <form @submit.prevent="save">
      <h2 id="set-title">{{ original ? '编辑对象集' : '保存为对象集' }}</h2>
      <p>{{ persistent ? '保存在此浏览器' : '仅当前页面有效' }} · 保存所选成员，筛选变化不会自动增减成员。</p>
      <label
        >对象集名称<input v-model="name" autofocus required maxlength="48" placeholder="例如：重点关注企业"
      /></label>
      <p v-if="duplicate" role="alert">已有同名对象集，请换一个名称。</p>
      <div class="actions">
        <strong>已选 {{ selected.size }} 个可见对象</strong
        ><button type="button" @click="selectMatches">{{ term.trim() ? '选中匹配项' : '全选' }}</button
        ><button type="button" @click="selected.clear()">清空</button>
      </div>
      <input v-model="term" type="search" aria-label="查找成员" placeholder="查找名称、类型或编号" />
      <div class="members">
        <label v-for="item in matches" :key="item.id"
          ><input v-model="selected" type="checkbox" :value="item.id" />{{ item.label }}
          <small>{{ item.type }} · {{ item.code }}</small></label
        >
        <p v-if="!matches.length">没有匹配的成员</p>
      </div>
      <p v-if="missing.length">部分成员当前不可见，保存时将保留这些成员。</p>
      <div class="actions">
        <button type="button" @click="modal?.close()">取消</button
        ><button class="save" :disabled="!name.trim() || duplicate || !selected.size">保存</button>
      </div>
    </form>
  </dialog>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { PersonalSet } from '../composables/useExplorerLibrary'
const props = defineProps<{
  original?: PersonalSet
  initial: string[]
  sets: PersonalSet[]
  persistent: boolean
  items: { id: string; label: string; type?: string; code?: string }[]
}>()
const emit = defineEmits<{ close: []; save: [item: PersonalSet] }>()
const modal = ref<HTMLDialogElement>()
const name = ref(props.original?.name || '')
const term = ref('')
const selected = ref(new Set(props.initial))
const matches = computed(() =>
  props.items.filter((n) =>
    [n.label, n.type, n.code].some((v) => v?.toLowerCase().includes(term.value.trim().toLowerCase())),
  ),
)
const missing = computed(
  () => props.original?.members.filter((id) => !props.items.some((item) => item.id === id)) || [],
)
const duplicate = computed(() =>
  props.sets.some((s) => s.id !== props.original?.id && s.name.toLowerCase() === name.value.trim().toLowerCase()),
)
function selectMatches() {
  for (const item of matches.value) selected.value.add(item.id)
}
function save() {
  if (!name.value.trim() || duplicate.value || !selected.value.size) return
  emit('save', {
    id: props.original?.id || crypto.randomUUID?.() || `${Date.now()}-${Math.random().toString(36).slice(2)}`,
    name: name.value.trim(),
    members: [...selected.value, ...missing.value],
  })
}
onMounted(() => modal.value?.showModal())
</script>
<style scoped>
dialog {
  width: min(460px, 92vw);
  max-height: 90dvh;
  margin: auto;
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 22px;
  color: var(--ink);
  background: var(--paper);
  box-shadow: 0 18px 64px #18263b30;
}
dialog::backdrop {
  background: #18263b55;
}
h2 {
  font-size: 18px;
  margin: 0;
}
p,
small {
  color: var(--sub);
  font-size: 12px;
}
p {
  margin: 8px 0 15px;
}
p[role='alert'] {
  color: #b42318;
}
input:not([type='checkbox']) {
  box-sizing: border-box;
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: 6px;
  margin-top: 5px;
  font: inherit;
}
.members {
  overflow: auto;
  max-height: 32dvh;
  margin: 8px 0;
  border-block: 1px solid var(--line);
}
.members label,
.actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 8px 0;
}
.members label:hover {
  background: var(--soft);
}
small {
  margin-left: auto;
}
.actions {
  justify-content: flex-end;
  padding: 12px 0 0;
}
.actions strong {
  margin-right: auto;
}
button {
  cursor: pointer;
  border: 0;
  color: var(--blue);
  background: none;
  padding: 6px 10px;
}
.save {
  color: white;
  background: var(--blue);
  border-radius: 5px;
}
button:disabled {
  opacity: 0.45;
  cursor: default;
}
</style>
