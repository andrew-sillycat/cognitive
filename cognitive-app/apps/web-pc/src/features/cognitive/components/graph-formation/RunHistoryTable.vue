<template>
  <div class="run-history">
    <BackendGapState
      v-if="runsResult.state !== BackendStateEnum.Ready"
      :state="runsResult.state"
      :message="runsResult.message || 'GET /api/cognitive/graph-formation/tasks/{id}/runs 未实现'"
      @retry="$emit('retry')" />
    <template v-else>
      <div v-if="!runs.length" class="rh-empty">暂无运行记录</div>
      <table v-else class="rh-table">
        <thead>
          <tr>
            <th>时间</th>
            <th>状态</th>
            <th>说明</th>
            <th>耗时</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="run in runs" :key="run.id">
            <td class="mono">{{ run.started_at }}</td>
            <td>
              <span :class="['rh-status', run.status]">
                <span class="rh-dot" />
                {{ statusLabel(run.status) }}
              </span>
            </td>
            <td>{{ run.description || '--' }}</td>
            <td class="mono">{{ formatDuration(run.duration_ms) }}</td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { BackendResult } from '../../types'
import { BackendStateEnum } from '../../types'
import type { GraphFormationRunContract, GraphFormationRunsResponse } from '../../api/graphFormation.api'
import BackendGapState from '../BackendGapState.vue'

const props = defineProps<{ runsResult: BackendResult<GraphFormationRunsResponse> }>()
defineEmits<{ (e: 'retry'): void }>()

const runs = computed<GraphFormationRunContract[]>(() => props.runsResult.data?.items ?? [])

function statusLabel(status: string) {
  switch (status) {
    case 'success': return '成功'
    case 'failed': return '失败'
    case 'running': return '运行中'
    case 'queued': return '排队中'
    default: return status
  }
}

function formatDuration(ms: number) {
  if (!ms) return '--'
  if (ms < 1000) return `${ms}ms`
  return `${(ms / 1000).toFixed(1)}s`
}
</script>

<style lang="scss" scoped>
.run-history {
  padding: 4px 0;
}

.rh-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 11px;

  th, td {
    padding: 9px 12px;
    text-align: left;
    border-bottom: 1px solid var(--line);
  }

  th {
    font-size: 10px;
    font-weight: 700;
    color: var(--faint);
    text-transform: uppercase;
    background: var(--line-soft);
  }

  .mono {
    font-family: 'SF Mono', Menlo, monospace;
    font-size: 10px;
  }
}

.rh-status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  font-weight: 700;

  &.success { color: var(--good); }
  &.failed { color: var(--danger); }
  &.running { color: var(--gap); }
  &.queued { color: var(--faint); }
}

.rh-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}

.rh-empty {
  padding: 32px;
  text-align: center;
  color: var(--faint);
  font-size: 12px;
  border: 1px dashed var(--line);
  border-radius: 8px;
}
</style>
