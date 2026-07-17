<template>
  <section class="workspace-switcher" aria-label="workspace switcher">
    <div class="switcher-head">
      <span>{{ t('cognitive.workspace.switcher.title') }}</span>
      <small v-if="activeWorkspace">{{ activeWorkspace.scope }}</small>
    </div>

    <div v-if="result.state === BackendStateEnum.Loading" class="switcher-state">
      {{ t('cognitive.workspace.switcher.loading') }}
    </div>
    <button
      v-else-if="activeWorkspace"
      class="current-workspace"
      type="button"
      :aria-expanded="open"
      @click="open = !open">
      <span class="workspace-mark" aria-hidden="true">{{ activeWorkspace.icon || iconByScope(activeWorkspace.scope) }}</span>
      <span class="workspace-name">{{ activeWorkspace.name }}</span>
      <span class="workspace-caret" aria-hidden="true">⌄</span>
    </button>
    <div v-else class="switcher-state">
      {{ result.state === BackendStateEnum.Ready ? t('cognitive.workspace.switcher.empty') : t('cognitive.workspace.switcher.gap') }}
    </div>

    <div v-if="open && workspaces.length > 1" class="workspace-menu">
      <button
        v-for="space in workspaces"
        :key="space.id"
        type="button"
        :class="['workspace-option', { active: space.id === activeWorkspace?.id }]"
        @click="selectWorkspace(space.id)">
        <span aria-hidden="true">{{ space.icon || iconByScope(space.scope) }}</span>
        <span>{{ space.name }}</span>
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { BackendStateEnum, type BackendResult } from '../../cognitive/types'
import { getWorkspaceOverview, type WorkspaceItemContract, type WorkspaceOverviewContract, type WorkspaceScope } from '../api/workspace.api'

const LOADING = { state: BackendStateEnum.Loading, data: null, message: '' } as BackendResult<WorkspaceOverviewContract>

const route = useRoute()
const router = useRouter()
const open = ref(false)
const result = ref<BackendResult<WorkspaceOverviewContract>>(LOADING)

const workspaces = computed(() => result.value.data?.workspaces ?? [])
const activeWorkspace = computed(() => {
  const routeWorkspaceId = typeof route.query.workspace_id === 'string' ? route.query.workspace_id : ''
  return workspaces.value.find((space) => space.id === routeWorkspaceId) ?? workspaces.value[0] ?? null
})

function iconByScope(scope: WorkspaceScope): string {
  if (scope === 'joined') return '🏗️'
  if (scope === 'organization') return '🏛️'
  return '💰'
}

function selectWorkspace(workspaceId: WorkspaceItemContract['id']) {
  open.value = false
  void router.replace({
    query: {
      ...route.query,
      workspace_id: workspaceId
    }
  })
}

onMounted(async () => {
  result.value = await getWorkspaceOverview()
})
</script>

<style lang="scss" scoped>
.workspace-switcher {
  position: relative;
  margin: var(--spacing-10) var(--spacing-8) var(--spacing-8);
  padding: var(--spacing-8);
  border: 1px solid rgba(148, 163, 184, 0.14);
  border-radius: var(--radius-md);
  background: rgba(15, 23, 42, 0.56);
}

.switcher-head {
  @apply f-row-between;
  gap: var(--spacing-6);
  margin-bottom: var(--spacing-6);
  color: var(--faint);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.08em;
  text-transform: uppercase;

  small {
    min-width: 0;
    letter-spacing: 0;
    text-transform: none;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}

.current-workspace {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-7);
  width: 100%;
  min-height: 32px;
  padding: 0 var(--spacing-6);
  border: 1px solid rgba(96, 165, 250, 0.22);
  border-radius: var(--radius-sm);
  color: var(--ink);
  background: rgba(96, 165, 250, 0.09);
  cursor: pointer;
}

.workspace-mark {
  @apply f-center;
  flex: 0 0 var(--spacing-20);
  width: var(--spacing-20);
  height: var(--spacing-20);
  font-size: var(--font-size-13);
}

.workspace-name {
  flex: 1;
  min-width: 0;
  color: var(--ink);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: left;
}

.workspace-caret {
  color: var(--muted);
  font-size: var(--font-size-12);
}

.switcher-state {
  min-height: 32px;
  padding: var(--spacing-8) var(--spacing-6);
  color: var(--faint);
  font-size: var(--font-size-11);
  line-height: 1.4;
}

.workspace-menu {
  @apply f-column;
  gap: var(--spacing-4);
  margin-top: var(--spacing-6);
}

.workspace-option {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-6);
  width: 100%;
  min-height: 28px;
  padding: 0 var(--spacing-6);
  border: 0;
  border-radius: var(--radius-sm);
  color: var(--muted);
  background: transparent;
  font-size: var(--font-size-12);
  cursor: pointer;

  span:last-child {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &:hover,
  &.active {
    color: var(--ink);
    background: rgba(148, 163, 184, 0.1);
  }
}
</style>
