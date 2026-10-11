<template>
  <aside class="l-panel" aria-label="业务版图局部导航">
    <div class="l-title">业务版图</div>
    <button
      type="button"
      :class="['l-item', { active: activeSection === 'entities' }]"
      @click="$emit('navigate', 'entities')">
      ◻ 对象
    </button>

    <!-- Entity sub-list (expanded when entities is active or we're in workbench) -->
    <div v-if="showEntityList" class="l-sub">
      <input
        v-model="entitySearch"
        class="l-sub-search"
        placeholder="搜索..."
        @click.stop>
      <button
        v-for="entity in filteredEntities"
        :key="entity"
        type="button"
        :class="['l-sub-item', { active: entity === currentEntity }]"
        @click.stop="$emit('selectEntity', entity)">
        {{ entity }}
      </button>
    </div>

    <button
      type="button"
      :class="['l-item', { active: activeSection === 'relations' }]"
      @click="$emit('navigate', 'relations')">
      ◻ 关系
    </button>
    <button
      type="button"
      :class="['l-item', { active: activeSection === 'logic' }]"
      @click="$emit('navigate', 'logic')">
      ◻ 逻辑
    </button>
    <button
      type="button"
      :class="['l-item', { active: activeSection === 'actions' }]"
      @click="$emit('navigate', 'actions')">
      ◻ 行动
    </button>
    <button
      type="button"
      :class="['l-item', { active: activeSection === 'terms' }]"
      @click="$emit('navigate', 'terms')">
      ◻ 术语
    </button>
    <button
      type="button"
      :class="['l-item', { active: activeSection === 'capabilities' }]"
      @click="$emit('navigate', 'capabilities')">
      ◻ 业务能力
    </button>
  </aside>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { getBusinessMapEntities } from '../api/businessMap.api'
import { ServiceStateEnum } from '../types'

defineProps<{
  activeSection: string
  currentEntity?: string
  showEntityList?: boolean
}>()

defineEmits<{
  navigate: [section: string]
  selectEntity: [entity: string]
}>()

const entitySearch = ref('')
const entityList = ref<string[]>([])

const filteredEntities = computed(() => {
  const query = entitySearch.value.trim().toLowerCase()
  if (!query) return entityList.value
  return entityList.value.filter((e) => e.toLowerCase().includes(query))
})

async function loadEntities() {
  const result = await getBusinessMapEntities({})
  if (result.state === ServiceStateEnum.Ready && result.data) {
    entityList.value = result.data.items.map((item) => item.name)
  }
}

onMounted(() => { void loadEntities() })
</script>

<style lang="scss" scoped>
.l-panel {
  position: sticky;
  top: 0;
  align-self: start;
  width: 140px;
  min-height: calc(100vh - 36px);
  padding: 20px 0;
  border-right: 1px solid var(--line-soft);
  background: rgba(243, 239, 234, 0.95);
  overflow-y: auto;
}

.l-title {
  padding: 0 16px;
  margin-bottom: 12px;
  color: var(--faint);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.8px;
  text-transform: uppercase;
}

.l-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 9px 16px;
  border: 0;
  border-left: 3px solid transparent;
  background: transparent;
  color: var(--muted);
  font-size: 13px;
  font-weight: 500;
  text-align: left;
  cursor: pointer;
  transition: all 0.1s;

  &:hover {
    background: rgba(181, 122, 78, 0.08);
    color: var(--graph);
  }

  &.active {
    color: var(--graph);
    font-weight: 700;
    border-left-color: var(--graph);
    background: rgba(181, 122, 78, 0.08);
  }
}

.l-sub {
  display: flex;
  flex-direction: column;
  gap: 1px;
  max-height: 320px;
  padding: 4px 0 6px 16px;
  overflow-y: auto;
}

.l-sub-search {
  width: calc(100% - 12px);
  padding: 4px 8px;
  margin-bottom: 4px;
  border: 1px solid var(--line);
  border-radius: 5px;
  background: var(--panel);
  color: var(--ink);
  font-size: 10px;
}

.l-sub-item {
  width: 100%;
  padding: 4px 10px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--muted);
  font-size: 11px;
  text-align: left;
  cursor: pointer;
  transition: all 0.1s;

  &:hover {
    background: rgba(181, 122, 78, 0.08);
    color: var(--graph);
  }

  &.active {
    color: var(--graph);
    font-weight: 700;
    background: rgba(181, 122, 78, 0.1);
  }
}
</style>
