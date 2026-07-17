<template>
  <section class="workspace-overview">
    <header class="overview-header">
      <div>
        <span class="eyebrow">{{ t('cognitive.workspace.overview.eyebrow') }}</span>
        <h1>{{ t('cognitive.workspace.overview.title') }}</h1>
      </div>
      <p>{{ t('cognitive.workspace.overview.subtitle') }}</p>
    </header>

    <BackendGapState
      v-if="overviewResult.state !== BackendStateEnum.Ready"
      class="overview-state"
      :state="overviewResult.state"
      :message="overviewResult.message"
      @retry="loadOverview" />

    <BackendGapState
      v-else-if="!overviewData || workspaceGroups.every((group) => group.items.length === 0)"
      class="overview-state"
      :state="BackendStateEnum.Empty" />

    <template v-else>
      <div class="summary-strip" aria-label="workspace summary">
        <article v-for="metric in metrics" :key="metric.key || metric.label" class="summary-item">
          <span>{{ metric.label }}</span>
          <strong>{{ metric.value }}</strong>
          <small v-if="metric.meta">{{ metric.meta }}</small>
        </article>
      </div>

      <div class="scope-table">
        <section v-for="group in workspaceGroups" :key="group.key" class="scope-section">
          <header class="scope-head">
            <span aria-hidden="true">{{ group.icon }}</span>
            <h2>{{ group.title }}</h2>
            <small>{{ group.items.length }}</small>
          </header>

          <BackendGapState v-if="group.items.length === 0" class="scope-empty" :state="BackendStateEnum.Empty" />

          <div v-else class="workspace-rows">
            <article v-for="space in group.items" :key="space.id" class="workspace-row">
              <div class="workspace-name">
                <span class="space-icon" aria-hidden="true">{{ space.icon }}</span>
                <div>
                  <h3>{{ space.name }}</h3>
                  <p v-if="space.description">{{ space.description }}</p>
                </div>
              </div>
              <span :class="['status-pill', `status-${space.status}`]">{{ space.statusText }}</span>
              <span class="row-meta">{{ space.owner }}</span>
              <span class="row-meta">{{ space.assets }}</span>
              <span class="row-meta">{{ space.updated }}</span>
            </article>
          </div>
        </section>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed, onMounted, ref } from 'vue'
import BackendGapState from '../../cognitive/components/BackendGapState.vue'
import { BackendStateEnum, type BackendResult } from '../../cognitive/types'
import {
  getWorkspaceOverview,
  type WorkspaceItemContract,
  type WorkspaceMetricContract,
  type WorkspaceOverviewContract,
  type WorkspaceScope,
  type WorkspaceStatus
} from '../api/workspace.api'

interface WorkspaceViewItem {
  id: string
  icon: string
  name: string
  description: string
  owner: string
  assets: string
  updated: string
  status: WorkspaceStatus
  statusText: string
}

interface WorkspaceGroup {
  key: string
  icon: string
  title: string
  scope: WorkspaceScope
  items: WorkspaceViewItem[]
}

const LOADING_OVERVIEW = { state: BackendStateEnum.Loading, data: null, message: '' } as BackendResult<WorkspaceOverviewContract>

const overviewResult = ref<BackendResult<WorkspaceOverviewContract>>(LOADING_OVERVIEW)
const overviewData = computed(() => overviewResult.value.data)

const groupConfig: Array<Omit<WorkspaceGroup, 'items'>> = [
  { key: 'created', scope: 'created', icon: '💰', title: '我创建' },
  { key: 'joined', scope: 'joined', icon: '🏗️', title: '已加入' },
  { key: 'organization', scope: 'organization', icon: '🏛️', title: '组织对接' }
]

const workspaceGroups = computed<WorkspaceGroup[]>(() =>
  groupConfig.map((group) => ({
    ...group,
    items: (overviewData.value?.workspaces ?? []).filter((space) => space.scope === group.scope).map(toViewItem)
  }))
)

const metrics = computed<WorkspaceMetricContract[]>(() => {
  if (overviewData.value?.metrics?.length) return overviewData.value.metrics

  return workspaceGroups.value.map((group) => ({
    key: group.key,
    label: group.title,
    value: group.items.length
  }))
})

function toViewItem(space: WorkspaceItemContract): WorkspaceViewItem {
  return {
    id: space.id,
    icon: space.icon || iconByScope(space.scope),
    name: space.name,
    description: space.description || '',
    owner: space.owner_name || '--',
    assets: typeof space.asset_count === 'number' ? String(space.asset_count) : '--',
    updated: space.updated_at || '--',
    status: space.status || 'pending',
    statusText: space.status_text || statusText(space.status)
  }
}

function iconByScope(scope: WorkspaceScope): string {
  if (scope === 'joined') return '🏗️'
  if (scope === 'organization') return '🏛️'
  return '💰'
}

function statusText(status?: WorkspaceItemContract['status']): string {
  if (status === 'active') return '运行中'
  if (status === 'syncing') return '同步中'
  if (status === 'disabled') return '已停用'
  return '待确认'
}

async function loadOverview() {
  overviewResult.value = LOADING_OVERVIEW
  const result = await getWorkspaceOverview()
  if (result.state === BackendStateEnum.Ready && (!result.data || !Array.isArray(result.data.workspaces))) {
    overviewResult.value = { state: BackendStateEnum.Empty, data: null, message: 'workspace overview is empty', status: result.status }
    return
  }
  overviewResult.value = result
}

onMounted(() => {
  void loadOverview()
})
</script>

<style lang="scss" scoped>
.workspace-overview {
  min-height: 100vh;
  padding: var(--spacing-20);
}

.overview-header {
  display: grid;
  grid-template-columns: minmax(220px, 320px) minmax(0, 1fr);
  gap: var(--spacing-18);
  align-items: end;
  margin-bottom: var(--spacing-14);

  h1 {
    margin: var(--spacing-4) 0 0;
    color: var(--ink);
    font-size: var(--font-size-24);
    font-weight: var(--font-weight-bold);
    line-height: 1.2;
  }

  p {
    max-width: 760px;
    margin: 0;
    color: var(--muted);
    font-size: var(--font-size-13);
    line-height: 1.6;
  }
}

.eyebrow {
  color: var(--graph);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.overview-state {
  margin-top: var(--spacing-20);
  border: 1px solid var(--line-soft);
  border-radius: var(--radius-md);
  background: rgba(15, 23, 42, 0.56);
}

.summary-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--spacing-8);
  margin-bottom: var(--spacing-12);
}

.summary-item {
  min-height: 64px;
  padding: var(--spacing-10) var(--spacing-12);
  border: 1px solid var(--line-soft);
  border-radius: var(--radius-sm);
  background: rgba(15, 23, 42, 0.58);

  span,
  small {
    display: block;
    color: var(--muted);
    font-size: var(--font-size-11);
    font-weight: var(--font-weight-semibold);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  strong {
    display: block;
    margin: var(--spacing-4) 0;
    color: var(--ink);
    font-size: var(--font-size-22);
    line-height: 1;
  }
}

.scope-table {
  @apply f-column;
  gap: var(--spacing-10);
}

.scope-section {
  border: 1px solid var(--line-soft);
  border-radius: var(--radius-md);
  background: rgba(10, 15, 24, 0.58);
  overflow: hidden;
}

.scope-head {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-8);
  min-height: 40px;
  padding: 0 var(--spacing-12);
  border-bottom: 1px solid var(--line-soft);
  background: rgba(30, 41, 59, 0.42);

  h2 {
    flex: 1;
    margin: 0;
    color: var(--ink);
    font-size: var(--font-size-14);
    font-weight: var(--font-weight-bold);
  }

  small {
    color: var(--faint);
    font-size: var(--font-size-11);
    font-weight: var(--font-weight-bold);
  }
}

.scope-empty {
  padding: var(--spacing-8);
}

.workspace-rows {
  @apply f-column;
}

.workspace-row {
  display: grid;
  grid-template-columns: minmax(260px, 1.7fr) 88px minmax(90px, 0.6fr) 72px 120px;
  gap: var(--spacing-10);
  align-items: center;
  min-height: 54px;
  padding: var(--spacing-8) var(--spacing-12);
  border-bottom: 1px solid rgba(30, 41, 59, 0.86);

  &:last-child {
    border-bottom: 0;
  }
}

.workspace-name {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-8);
  min-width: 0;

  h3 {
    margin: 0;
    color: var(--ink);
    font-size: var(--font-size-13);
    font-weight: var(--font-weight-bold);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  p {
    margin: 2px 0 0;
    color: var(--faint);
    font-size: var(--font-size-11);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.space-icon {
  @apply f-center;
  flex: 0 0 var(--spacing-26);
  width: var(--spacing-26);
  height: var(--spacing-26);
  border-radius: var(--radius-sm);
  background: rgba(148, 163, 184, 0.08);
  font-size: var(--font-size-15);
}

.status-pill {
  width: fit-content;
  max-width: 100%;
  padding: 2px var(--spacing-6);
  border-radius: var(--radius-sm);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.status-active {
  color: var(--good);
  background: rgba(74, 222, 128, 0.1);
}

.status-syncing {
  color: var(--graph);
  background: rgba(96, 165, 250, 0.12);
}

.status-pending {
  color: var(--gap);
  background: rgba(251, 191, 36, 0.1);
}

.status-disabled {
  color: var(--faint);
  background: rgba(148, 163, 184, 0.1);
}

.row-meta {
  min-width: 0;
  color: var(--muted);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-semibold);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 1120px) {
  .summary-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .workspace-row {
    grid-template-columns: minmax(220px, 1fr) 88px 80px;
  }

  .row-meta:nth-last-child(-n + 2) {
    display: none;
  }
}

@media (max-width: 760px) {
  .workspace-overview {
    padding: var(--spacing-14);
  }

  .overview-header,
  .summary-strip {
    grid-template-columns: 1fr;
  }

  .workspace-row {
    grid-template-columns: 1fr;
  }
}
</style>
