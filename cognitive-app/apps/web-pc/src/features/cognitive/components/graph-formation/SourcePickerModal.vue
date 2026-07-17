<template>
  <NModal v-model:show="visible" preset="card" title="选择数据源" style="width: 600px; max-width: 96vw" @after-leave="$emit('close')">
    <BackendGapState
      v-if="datasetsResult.state !== BackendStateEnum.Ready"
      :state="datasetsResult.state"
      :message="datasetsResult.message || 'GET /api/cognitive/datasets?onboarded=true 未实现'"
      @retry="loadDatasets" />
    <template v-else>
      <div v-if="!datasets.length" class="sp-empty">暂无已接入数据集</div>
      <div v-else class="sp-list">
        <label
          v-for="ds in datasets"
          :key="ds.id"
          :class="['sp-item', { selected: selectedIds.has(ds.id), inCanvas: canvasSourceIds.has(ds.id) }]">
          <input
            type="checkbox"
            :checked="selectedIds.has(ds.id)"
            :disabled="canvasSourceIds.has(ds.id)"
            @change="toggleSelect(ds.id)" />
          <div class="sp-info">
            <span class="sp-name">{{ ds.name }}</span>
            <span class="sp-meta">{{ ds.type }} · {{ ds.row_count }} 行</span>
          </div>
          <span v-if="canvasSourceIds.has(ds.id)" class="sp-badge canvas">已在画布</span>
          <span v-else class="sp-badge onboard">已接入</span>
        </label>
      </div>
    </template>
    <template #footer>
      <div class="sp-footer">
        <NButton @click="visible = false">取消</NButton>
        <NButton type="primary" :disabled="!selectedIds.size" @click="confirm">
          确认添加 ({{ selectedIds.size }})
        </NButton>
      </div>
    </template>
  </NModal>
</template>

<script setup lang="ts">
import { NButton, NModal } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import { getOnboardedDatasets, type OnboardedDataset } from '../../api/graphFormation.api'
import BackendGapState from '../BackendGapState.vue'
import { BackendStateEnum, type BackendResult } from '../../types'

const props = defineProps<{
  show: boolean
  canvasSourceIds: Set<string>
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'confirm', datasets: OnboardedDataset[]): void
}>()

const visible = ref(props.show)
watch(() => props.show, v => { visible.value = v })

const datasetsResult = ref<BackendResult<{ items: OnboardedDataset[] }>>({
  state: BackendStateEnum.Gap, data: null, message: 'GET /api/cognitive/datasets?onboarded=true 未实现'
})

const datasets = computed(() => datasetsResult.value.data?.items ?? [])
const selectedIds = ref(new Set<string>())

async function loadDatasets() {
  datasetsResult.value = { state: BackendStateEnum.Loading, data: null, message: '' }
  datasetsResult.value = await getOnboardedDatasets()
}

function toggleSelect(id: string) {
  if (selectedIds.value.has(id)) {
    selectedIds.value.delete(id)
  } else {
    selectedIds.value.add(id)
  }
}

function confirm() {
  const selected = datasets.value.filter(ds => selectedIds.value.has(ds.id))
  emit('confirm', selected)
  visible.value = false
}

onMounted(loadDatasets)
</script>

<style lang="scss" scoped>
.sp-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 400px;
  overflow-y: auto;
}

.sp-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 8px;
  cursor: pointer;

  &:hover { background: rgba(181, 122, 78, 0.03); }
  &.selected { border-color: var(--graph); background: rgba(181, 122, 78, 0.05); }
  &.inCanvas { opacity: 0.55; cursor: default; }
}

.sp-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.sp-name {
  font-size: 12px;
  font-weight: 700;
  color: var(--ink);
}

.sp-meta {
  font-size: 10px;
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
}

.sp-badge {
  font-size: 9px;
  font-weight: 700;
  padding: 2px 6px;
  border-radius: 4px;

  &.canvas { background: rgba(181, 122, 78, 0.12); color: var(--graph); }
  &.onboard { background: var(--line-soft); color: var(--muted); }
}

.sp-empty {
  padding: 32px;
  text-align: center;
  color: var(--faint);
  font-size: 12px;
}

.sp-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
