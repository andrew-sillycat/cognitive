<template>
  <div class="design-context-picker">
    <!-- 资源 / 本体：可搜索多选 -->
    <template v-if="mode === 'resource' || mode === 'ontology'">
      <div class="selection-bar"><span>已选 <strong>{{ selection.length }}</strong> 项</span><span>{{ mode === 'resource' ? '权限按当前用户计算' : '引用时固定 Revision' }}</span></div>
      <input v-model="keyword" class="picker-search" placeholder="搜索名称、Ref 或类型">
      <div v-if="visibleOptions.length" class="picker-list">
        <button
          v-for="item in visibleOptions"
          :key="item.id"
          type="button"
          :class="['picker-item', { selected: selection.includes(item.id) }]"
          @click="toggle(item.id)">
          <i aria-hidden="true">{{ item.mark }}</i>
          <span><b>{{ item.label }}</b><small>{{ item.meta }}</small></span>
          <em>{{ selection.includes(item.id) ? '✓ 已选' : '选择' }}</em>
        </button>
      </div>
      <div v-else class="empty-picker">没有符合当前筛选的资产。后端目录为空或尚未接入时，这里如实留空。</div>
    </template>

    <!-- 上传：仅记录文件名/大小，不落服务器 -->
    <template v-else-if="mode === 'upload'">
      <label class="upload-zone">
        <i aria-hidden="true">⇧</i>
        <b>将文档加入当前设计会话</b>
        <small>PDF、DOCX、XLSX、CSV · 只记录文件名和大小，不上传到服务器。</small>
        <input type="file" accept=".pdf,.doc,.docx,.xls,.xlsx,.csv" multiple hidden @change="onFiles">
      </label>
      <div class="upload-files">
        <div v-for="(f, i) in uploads" :key="`${f.name}-${i}`" class="upload-file">
          <i aria-hidden="true">DOC</i>
          <span><b>{{ f.name }}</b><small>{{ formatSize(f.size) }} · 待解析</small></span>
          <button type="button" @click="removeUpload(i)">×</button>
        </div>
        <div v-if="!uploads.length" class="empty-picker">尚未选择文件。</div>
      </div>
    </template>

    <!-- 样例数据：CSV/TSV 预览 -->
    <template v-else>
      <div class="paste-options">
        <n-select v-model:value="delimiter" size="small" :options="delimiterOptions" style="width: 140px" />
        <n-button size="small" @click="loadExample">填入示例</n-button>
      </div>
      <textarea v-model="sampleModel" class="sample-input" spellcheck="false" placeholder="task_id,feedback_id,submitted_at,org_id,status" />
      <div class="preview-head"><b>数据预览</b><span>{{ previewMeta }}</span></div>
      <div class="data-preview">
        <table v-if="previewRows.length">
          <thead><tr><th v-for="(cell, i) in previewRows[0]" :key="i">{{ cell }}</th></tr></thead>
          <tbody><tr v-for="(row, r) in previewRows.slice(1)" :key="r"><td v-for="(cell, c) in row" :key="c">{{ cell }}</td></tr></tbody>
        </table>
        <div v-else class="empty-picker">粘贴后将在这里预览。</div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { NButton, NSelect } from 'naive-ui'
import { computed, ref } from 'vue'

interface PickerOption { id: string; type: string; label: string; meta: string; mark: string }
interface UploadItem { name: string; size: number }

const props = defineProps<{
  mode: 'resource' | 'upload' | 'ontology' | 'sample'
  resourceOptions: PickerOption[]
  ontologyOptions: PickerOption[]
  selection: string[]
  uploads: UploadItem[]
  sample: string
}>()
const emit = defineEmits<{
  'update:selection': [value: string[]]
  'update:uploads': [value: UploadItem[]]
  'update:sample': [value: string]
}>()

const keyword = ref('')
const delimiter = ref(',')
const delimiterOptions = [{ label: 'CSV 逗号', value: ',' }, { label: 'TSV 制表符', value: '\t' }]
const EXAMPLE = 'task_id,feedback_id,submitted_at,org_id,status\nT-001,F-101,2026-07-01,ORG-08,办理中\nT-001,F-102,2026-07-05,ORG-08,已反馈\nT-002,F-103,2026-07-06,ORG-12,办理中'

const options = computed(() => (props.mode === 'resource' ? props.resourceOptions : props.ontologyOptions))
const visibleOptions = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return options.value
  return options.value.filter(o => `${o.label} ${o.meta} ${o.type}`.toLowerCase().includes(kw))
})
function toggle(id: string) {
  const next = props.selection.includes(id) ? props.selection.filter(x => x !== id) : [...props.selection, id]
  emit('update:selection', next)
}

function onFiles(event: Event) {
  const files = Array.from((event.target as HTMLInputElement).files || []).map(f => ({ name: f.name, size: f.size }))
  const merged = [...props.uploads, ...files].filter((item, i, all) => all.findIndex(c => c.name === item.name) === i)
  emit('update:uploads', merged)
}
function removeUpload(index: number) { emit('update:uploads', props.uploads.filter((_, i) => i !== index)) }
function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1048576).toFixed(1)} MB`
}

const sampleModel = computed({
  get: () => props.sample,
  set: (value: string) => emit('update:sample', value)
})
function loadExample() { emit('update:sample', EXAMPLE) }
const previewRows = computed(() =>
  props.sample.trim().split(/\r?\n/).filter(Boolean).slice(0, 6).map(row => row.split(delimiter.value))
)
const previewMeta = computed(() => {
  const total = props.sample.trim() ? Math.max(0, props.sample.trim().split(/\r?\n/).filter(Boolean).length - 1) : 0
  const width = previewRows.value.length ? Math.max(...previewRows.value.map(r => r.length)) : 0
  return `${total} 条样例 · ${width} 字段`
})
</script>

<style scoped lang="scss">
.selection-bar { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-bottom: 12px; padding: 8px 10px; border-radius: 8px; background: #f5f0ea; color: #6c625a; font-size: 9px; strong { color: #a85f38; } }
.picker-search { width: 100%; margin-bottom: 11px; padding: 10px 11px; border: 1px solid #dcd3c9; border-radius: 9px; background: #fff; outline: none; font-size: 10px; &:focus { border-color: #a85f38; } }
.picker-list { display: grid; gap: 7px; }
.picker-item { display: grid; grid-template-columns: 28px minmax(0, 1fr) auto; gap: 9px; align-items: center; padding: 10px; border: 1px solid #F3F4F6; border-radius: 9px; background: #fff; text-align: left; cursor: pointer; &:hover, &.selected { border-color: #bb9476; background: #fff9f3; } i { width: 28px; height: 28px; display: grid; place-items: center; border-radius: 7px; background: #F3F4F6; color: #a85f38; font-style: normal; font-size: 9px; font-weight: 900; } b { display: block; font-size: 10px; } small { display: block; margin-top: 3px; color: #6B7280; font-size: 8px; } em { color: #a39487; font-size: 8px; font-style: normal; font-weight: 900; } &.selected em { color: #526f5d; } }
.empty-picker { padding: 30px 18px; border: 1px dashed #dcd3c9; border-radius: 10px; color: #6B7280; font-family: system-ui, sans-serif; font-size: 11px; text-align: center; }
.upload-zone { display: grid; place-items: center; min-height: 168px; padding: 24px; border: 1px dashed #bda997; border-radius: 12px; background: #faf6f1; text-align: center; cursor: pointer; i { width: 42px; height: 42px; display: grid; place-items: center; margin-bottom: 10px; border-radius: 50%; background: #efe4da; color: #a85f38; font-style: normal; font-weight: 900; } b { font-family: system-ui, sans-serif; font-size: 15px; } small { margin-top: 6px; color: #6B7280; font-size: 9px; line-height: 1.5; } }
.upload-files { display: grid; gap: 7px; margin-top: 12px; }
.upload-file { display: grid; grid-template-columns: 28px 1fr auto; gap: 8px; align-items: center; padding: 9px; border: 1px solid #F3F4F6; border-radius: 8px; background: #fff; i { width: 28px; height: 28px; display: grid; place-items: center; border-radius: 7px; background: #F3F4F6; color: #a85f38; font-size: 8px; font-style: normal; } b { display: block; font-size: 9px; } small { display: block; margin-top: 3px; color: #6B7280; font-size: 7px; } button { border: 0; background: transparent; color: #a06c4c; cursor: pointer; } }
.paste-options { display: flex; gap: 8px; margin-bottom: 9px; }
.sample-input { width: 100%; min-height: 150px; padding: 12px; border: 1px solid #dcd3c9; border-radius: 9px; resize: vertical; outline: none; background: #242321; color: #f1e9df; font-family: 'SFMono-Regular', Consolas, monospace; font-size: 9px; line-height: 1.7; &:focus { border-color: #a85f38; } }
.preview-head { display: flex; align-items: center; justify-content: space-between; margin: 13px 0 7px; b { font-size: 10px; } span { color: #6B7280; font-size: 8px; } }
.data-preview { overflow: auto; border: 1px solid #dcd3c9; border-radius: 9px; table { width: 100%; border-collapse: collapse; background: #fff; font-size: 8px; } th, td { padding: 7px 8px; border-right: 1px solid #F3F4F6; border-bottom: 1px solid #F3F4F6; text-align: left; white-space: nowrap; } th { background: #f4f0ea; color: #6a6159; } }
</style>
