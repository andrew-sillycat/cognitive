<template>
  <div class="fmap-table-wrap">
    <table class="fmap-table">
      <thead>
        <tr>
          <th>来源字段</th>
          <th class="arrow-col">→</th>
          <th>本体属性</th>
          <th class="t-col">类型</th>
          <th class="t-col">枚举</th>
          <th class="t-col">必填</th>
          <th>状态</th>
        </tr>
      </thead>
      <tbody>
        <template v-for="(row, idx) in fieldMap" :key="idx">
          <tr :class="{ expandable: true, expanded: expandedIdx === idx }" @click="toggleExpand(idx)">
            <td class="mono">{{ row.source_field }}</td>
            <td class="arrow-col">→</td>
            <td class="mono">{{ row.target_property }}</td>
            <td class="t-col">{{ row.type }}</td>
            <td class="t-col">{{ row.enum_values ? '✓' : '—' }}</td>
            <td class="t-col">{{ row.required ? '✓' : '—' }}</td>
            <td>
              <span :class="['status-dot', row.status]">{{ statusLabel(row.status) }}</span>
            </td>
          </tr>
          <tr v-if="expandedIdx === idx" class="expand-row">
            <td colspan="7">
              <div class="expand-content">
                <div class="preview-pair">
                  <div class="preview-box">
                    <div class="preview-label">清洗前</div>
                    <code>{{ row.preview_before || '--' }}</code>
                  </div>
                  <div class="preview-box">
                    <div class="preview-label">清洗后</div>
                    <code>{{ row.preview_after || '--' }}</code>
                  </div>
                </div>
                <div v-if="row.enum_normalization?.length" class="enum-norm">
                  <div class="enum-norm-title">枚举归一</div>
                  <div v-for="(en, ei) in row.enum_normalization" :key="ei" class="enum-pair">
                    <span class="enum-from">{{ en.from }}</span>
                    <span class="enum-arrow">→</span>
                    <span class="enum-to">{{ en.to }}</span>
                  </div>
                </div>
                <div v-if="row.status === 'blind_spot'" class="blind-spot-hint">
                  此字段为盲区：源无法供给，需后端补充或标记忽略。
                </div>
              </div>
            </td>
          </tr>
        </template>
      </tbody>
    </table>
    <div v-if="!fieldMap.length" class="fmap-empty">字段映射表为空（后端配置未供给）</div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { FieldMapEntry } from '../../api/graphFormation.api'

defineProps<{ fieldMap: FieldMapEntry[] }>()

const expandedIdx = ref<number | null>(null)

function toggleExpand(idx: number) {
  expandedIdx.value = expandedIdx.value === idx ? null : idx
}

function statusLabel(status: string) {
  switch (status) {
    case 'ok': return '✓ 正常'
    case 'ai_pending': return 'AI 待确认'
    case 'blind_spot': return '✗ 盲区'
    default: return status
  }
}
</script>

<style lang="scss" scoped>
.fmap-table-wrap {
  overflow-x: auto;
}

.fmap-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 11px;

  th, td {
    padding: 8px 10px;
    text-align: left;
    border-bottom: 1px solid var(--line);
  }

  th {
    font-size: 10px;
    font-weight: 700;
    color: var(--faint);
    text-transform: uppercase;
    letter-spacing: 0.03em;
    background: var(--line-soft);
  }

  .arrow-col {
    width: 30px;
    text-align: center;
    color: var(--faint);
  }

  .t-col {
    width: 50px;
    text-align: center;
  }

  .mono {
    font-family: 'SF Mono', Menlo, monospace;
    font-size: 11px;
  }
}

.expandable {
  cursor: pointer;

  &:hover { background: rgba(181, 122, 78, 0.03); }
}

.expanded {
  background: rgba(181, 122, 78, 0.04);
}

.expand-row td {
  padding: 0;
  border-bottom: 1px solid var(--line);
}

.expand-content {
  padding: 10px 14px;
  background: var(--paper-2);
}

.preview-pair {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin-bottom: 10px;
}

.preview-box {
  border: 1px solid var(--line);
  border-radius: 6px;
  padding: 8px 10px;
  background: var(--panel);

  code {
    font-size: 11px;
    color: var(--ink);
    word-break: break-all;
  }
}

.preview-label {
  font-size: 9px;
  font-weight: 700;
  color: var(--faint);
  text-transform: uppercase;
  margin-bottom: 4px;
}

.enum-norm {
  margin-bottom: 8px;
}

.enum-norm-title {
  font-size: 10px;
  font-weight: 700;
  color: var(--muted);
  margin-bottom: 4px;
}

.enum-pair {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 10px;
  margin-right: 10px;
  margin-bottom: 3px;
}

.enum-from {
  color: var(--muted);
  font-family: 'SF Mono', Menlo, monospace;
}

.enum-arrow {
  color: var(--faint);
}

.enum-to {
  color: var(--good);
  font-family: 'SF Mono', Menlo, monospace;
  font-weight: 700;
}

.blind-spot-hint {
  font-size: 11px;
  color: var(--danger);
  padding: 6px 10px;
  border-radius: 6px;
  background: rgba(199, 107, 91, 0.06);
  border: 1px solid rgba(199, 107, 91, 0.2);
}

.status-dot {
  font-size: 10px;
  font-weight: 700;
  white-space: nowrap;

  &.ok { color: var(--good); }
  &.ai_pending { color: var(--gap); }
  &.blind_spot { color: var(--danger); }
}

.fmap-empty {
  padding: 24px;
  text-align: center;
  color: var(--faint);
  font-size: 12px;
}
</style>
