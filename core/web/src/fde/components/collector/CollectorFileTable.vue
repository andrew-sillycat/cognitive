<template>
  <div class="file-table-section">
    <div class="ftoolbar">
      <select v-model="filterStatus" class="inp inp-sm">
        <option value="">全部状态</option>
        <option value="g">🟢 已完成</option>
        <option value="y">🟡 进行中</option>
        <option value="r">🔴 失败</option>
        <option value="w">⚪ 排队</option>
      </select>
      <select v-model="filterType" class="inp inp-sm">
        <option value="">全部类型</option>
        <option value="pdf">pdf</option>
        <option value="docx">docx</option>
        <option value="xlsx">xlsx</option>
        <option value="ofd">ofd</option>
      </select>
      <input v-model="searchQuery" class="inp inp-sm inp-search" placeholder="搜文件名/标签…">
      <span class="fcnt">匹配 {{ filteredFiles.length }} / {{ files.length }}</span>
    </div>
    <div class="tbl-wrap">
      <table class="ftbl">
        <thead>
          <tr>
            <th>状态</th>
            <th>文件名</th>
            <th>类型</th>
            <th>提取标签</th>
            <th>重要性</th>
            <th>profile 时间</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="f in filePage.items" :key="f.name">
            <td><span :class="['light-dot', f.status]"></span><span :class="['fstat', f.status]">{{ statusLabel(f.status) }}</span></td>
            <td><div class="fname" :title="f.name">{{ f.name }}</div></td>
            <td><span class="f-ext">.{{ f.ext }}</span></td>
            <td>
              <span v-for="tag in f.tags" :key="tag.kind + tag.value" :class="['ttag', tag.kind]">
                {{ tagIcon(tag.kind) }} {{ tag.value }}
              </span>
            </td>
            <td><span :class="['imp-lvl', f.importance]">{{ impLabel(f.importance) }}</span></td>
            <td class="f-time">{{ f.profileTime }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <ListPagination v-bind="filePage.controls" label="采集文件分页" />
  </div>
</template>

<script setup lang="ts">
import ListPagination from '../ListPagination.vue'
import { useLocalList } from '../../composables/useLocalList'
import { computed, ref } from 'vue'
import type { CollectorFileItem, CollectorLight, FileImportance, FileTagKind } from '../../types'
import { CollectorLightEnum, FileImportanceEnum, FileTagKindEnum } from '../../types'

const props = defineProps<{ files: CollectorFileItem[] }>()

const filterStatus = ref('')
const filterType = ref('')
const searchQuery = ref('')

const filteredFiles = computed(() => {
  return props.files.filter(f => {
    if (filterStatus.value && f.status !== filterStatus.value) return false
    if (filterType.value && f.ext !== filterType.value) return false
    if (searchQuery.value && !f.name.toLowerCase().includes(searchQuery.value.toLowerCase())) return false
    return true
  })
})

const filePage = useLocalList(() => filteredFiles.value, () => [filterStatus.value, filterType.value, searchQuery.value])

function statusLabel(status: CollectorLight) {
  return { [CollectorLightEnum.Green]: '已完成', [CollectorLightEnum.Yellow]: '进行中', [CollectorLightEnum.Red]: '失败', [CollectorLightEnum.White]: '排队' }[status]
}

function tagIcon(kind: FileTagKind) {
  return { [FileTagKindEnum.Date]: '📅', [FileTagKindEnum.Department]: '🏢', [FileTagKindEnum.Domain]: '🏷', [FileTagKindEnum.DocNumber]: '📄' }[kind]
}

function impLabel(level: FileImportance) {
  return { [FileImportanceEnum.High]: '高', [FileImportanceEnum.Medium]: '中', [FileImportanceEnum.Low]: '低' }[level]
}
</script>

<style lang="scss" scoped>
.file-table-section {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  padding: var(--spacing-16) 18px;
  margin-bottom: var(--spacing-14);
}

.ftoolbar {
  display: flex;
  gap: var(--spacing-8);
  align-items: center;
  margin-bottom: var(--spacing-12);
  flex-wrap: wrap;
}

.inp {
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  color: var(--ink);
  font-size: var(--font-size-12);
  padding: 7px 10px;
  font-family: inherit;

  &:focus {
    outline: none;
    border-color: var(--graph);
  }
}

.inp-sm {
  width: auto;
  min-width: 120px;
}

.inp-search {
  flex: 1;
  min-width: 160px;
}

.fcnt {
  margin-left: auto;
  font-size: var(--font-size-10);
  color: var(--faint);
}

.tbl-wrap {
  max-height: 420px;
  overflow: auto;
  border: 1px solid var(--line);
  border-radius: 9px;
}

.ftbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-12);

  th {
    text-align: left;
    padding: 9px 10px;
    color: var(--faint);
    font-weight: var(--font-weight-bold);
    font-size: var(--font-size-10);
    text-transform: uppercase;
    letter-spacing: 0.04em;
    border-bottom: 1px solid var(--line);
    position: sticky;
    top: 0;
    background: var(--panel);
  }

  td {
    padding: 9px 10px;
    border-bottom: 1px solid rgba(216, 225, 220, 0.4);
    color: var(--ink);
    vertical-align: middle;
  }

  tr:hover td {
    background: rgba(255, 255, 255, 0.02);
  }
}

.light-dot {
  width: 11px;
  height: 11px;
  border-radius: 50%;
  display: inline-block;
  vertical-align: middle;
  margin-right: 4px;

  &.g {
    background: var(--good);
  }

  &.y {
    background: var(--gap);
  }

  &.r {
    background: var(--danger);
  }

  &.w {
    background: #9CA3AF;
  }
}

.fstat {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);

  &.g {
    color: var(--good);
  }

  &.y {
    color: var(--gap);
  }

  &.r {
    color: var(--danger);
  }

  &.w {
    color: var(--faint);
  }
}

.fname {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-10);
  color: var(--graph);
  max-width: 340px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.f-ext {
  font-family: 'SF Mono', Menlo, monospace;
  font-weight: var(--font-weight-bold);
  color: var(--graph);
}

.ttag {
  font-size: 9.5px;
  font-weight: var(--font-weight-bold);
  padding: 1.5px 6px;
  border-radius: 4px;
  margin-right: 3px;
  display: inline-block;

  &.date {
    color: var(--graph);
    background: rgba(181, 122, 78, 0.1);
  }

  &.dept {
    color: #a78bfa;
    background: rgba(167, 139, 250, 0.1);
  }

  &.dom {
    color: var(--good);
    background: rgba(181, 122, 78, 0.1);
  }

  &.docno {
    color: var(--gap);
    background: rgba(166, 106, 46, 0.1);
  }
}

.imp-lvl {
  font-weight: var(--font-weight-bold);
  font-size: var(--font-size-10);
  padding: 2px 8px;
  border-radius: 5px;

  &.h {
    color: var(--danger);
    background: rgba(199, 107, 91, 0.1);
  }

  &.m {
    color: var(--gap);
    background: rgba(166, 106, 46, 0.1);
  }

  &.l {
    color: var(--faint);
    background: rgba(127, 140, 141, 0.1);
  }
}

.f-time {
  font-size: var(--font-size-10);
  color: var(--faint);
}
</style>
