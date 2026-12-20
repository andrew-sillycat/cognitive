<template>
  <div class="run-mode">
    <div class="sub-tabs">
      <button :class="['sub-tab', { active: view === 'dash' }]" @click="view = 'dash'">仪表盘</button>
      <button :class="['sub-tab', { active: view === 'tree' }]" @click="view = 'tree'">状态树 · 可钻取</button>
    </div>

    <!-- Dashboard view -->
    <div v-if="view === 'dash'" class="dash">
      <div class="dash-top">
        <div class="dash-title">目录治理状态</div>
        <div class="dash-pct"><b>{{ dashboard.completionPercent }}%</b><span>profile 完成度</span></div>
      </div>

      <div class="lights">
        <div class="light"><div class="light-dot g"></div><div><div class="light-n">{{ dashboard.lights.green.toLocaleString() }}</div><div class="light-l">🟢 已完成 profile</div></div></div>
        <div class="light"><div class="light-dot y"></div><div><div class="light-n">{{ dashboard.lights.yellow }}</div><div class="light-l">🟡 进行中·待确认</div></div></div>
        <div class="light"><div class="light-dot r"></div><div><div class="light-n">{{ dashboard.lights.red }}</div><div class="light-l">🔴 失败</div></div></div>
        <div class="light"><div class="light-dot w"></div><div><div class="light-n">{{ dashboard.lights.white.toLocaleString() }}</div><div class="light-l">⚪ 排队·跳过</div></div></div>
      </div>

      <div class="agg">
        <div class="agg-col">
          <div class="agg-h">按领域 <span>最差灯优先</span></div>
          <div v-for="d in dashboard.byDomain" :key="d.name" class="agg-row">
            <div :class="['agg-dot', d.status]"></div>
            <div class="agg-name">{{ d.name }}</div>
            <div class="agg-cnt">{{ d.count }}</div>
          </div>
        </div>
        <div class="agg-col">
          <div class="agg-h">按类型 <span>最差灯优先</span></div>
          <div v-for="t in dashboard.byType" :key="t.name" class="agg-row">
            <div :class="['agg-dot', t.status]"></div>
            <div class="agg-name">{{ t.name }}</div>
            <div class="agg-cnt">{{ t.count }} · {{ t.percent }}</div>
          </div>
        </div>
        <div class="agg-col">
          <div class="agg-h">按部门 <span>最差灯优先</span></div>
          <div v-for="dept in dashboard.byDept" :key="dept.name" class="agg-row">
            <div :class="['agg-dot', dept.status]"></div>
            <div class="agg-name">{{ dept.name }}</div>
            <div class="agg-cnt">{{ dept.count }} · {{ dept.percent }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Status tree view -->
    <div v-else class="tree-wrap">
      <div class="tree-toolbar">
        <span class="tree-title">状态树 · 红绿灯沿树传递（父节点取最差灯）</span>
        <button class="btn-sm" @click="expandAll = true">全部展开</button>
        <button class="btn-sm" @click="expandAll = false">全部收起</button>
      </div>
      <div class="tree-grid">
        <div class="tree-panel">
          <!-- Root -->
          <div class="tnode" @click="selectNode({ kind: 'root' })">
            <span class="light-dot-sm" :class="worstDomainLight"></span>
            <span class="t-icon">📁</span>
            <span class="t-name dir">{{ directory }}</span>
            <span class="t-cnt">{{ dashboard.totalFiles.toLocaleString() }} · {{ dashboard.completionPercent }}%</span>
          </div>
          <!-- Domain nodes -->
          <div v-for="dom in domains" :key="dom.name" class="t-children" :class="{ collapsed: !expandAll && !expandedDomains.has(dom.name) }">
            <div class="tnode" @click="toggleDomain(dom.name); selectNode({ kind: 'domain', name: dom.name })">
              <span class="t-toggle">{{ expandedDomains.has(dom.name) || expandAll ? '▾' : '▸' }}</span>
              <span class="light-dot-sm" :class="dom.status"></span>
              <span class="t-icon">📂</span>
              <span class="t-name">{{ dom.name }}</span>
              <span class="t-cnt">{{ dom.count }}</span>
            </div>
            <div v-if="expandedDomains.has(dom.name) || expandAll" class="t-children">
              <div v-for="dept in dom.departments" :key="dept.name" class="tnode" @click="selectNode({ kind: 'dept', name: dept.name, domain: dom.name })">
                <span class="t-toggle"></span>
                <span class="light-dot-sm" :class="dept.status"></span>
                <span class="t-icon">📂</span>
                <span class="t-name">{{ dept.name }}</span>
                <span class="t-cnt">{{ dept.count }}</span>
              </div>
            </div>
          </div>
        </div>

        <div class="tree-detail">
          <template v-if="selectedNode">
            <div class="td-h">{{ selectedNode.kind === 'root' ? '目录' : selectedNode.kind === 'domain' ? '领域' : '部门' }}</div>
            <div class="td-title">{{ selectedNode.name || directory }}</div>
            <div v-if="selectedNode.kind === 'root'" class="td-sub">
              {{ dashboard.totalFiles.toLocaleString() }} 文件
            </div>
            <div v-if="selectedNode.kind === 'domain'" class="td-sub">
              {{ getDomainCount(selectedNode.name) }} 文件 · 下钻部门看哪个 🔴 卡住
            </div>
            <div v-if="selectedNode.kind === 'dept'" class="td-sub">
              {{ selectedNode.domain }} · 点文件叶节点看单文件详情
            </div>
          </template>
          <div v-else class="td-empty">点左侧树节点查看详情。🔴 节点优先处理。</div>
        </div>
      </div>
    </div>

    <!-- Read-only note -->
    <div class="ro-note">📋 规则在设计态配置，此处只读。改规则点 <a @click="$emit('go-design')">回设计态</a>（改规则不影响已 profile 的文件，仅对后续生效）。</div>

    <!-- File table -->
    <CollectorFileTable :files="files" />

    <!-- Footer -->
    <div class="run-foot">
      <button class="btn-sm" @click="$emit('go-design')">← 回设计态改规则</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import type { CollectorDashboardContract, CollectorDomainNode, CollectorFileItem, CollectorLight } from '../../types'
import { CollectorLightEnum } from '../../types'
import CollectorFileTable from './CollectorFileTable.vue'

function getWorstLight(statuses: CollectorLight[]): CollectorLight {
  if (!statuses.length) return CollectorLightEnum.White
  if (statuses.includes(CollectorLightEnum.Red)) return CollectorLightEnum.Red
  if (statuses.includes(CollectorLightEnum.Yellow)) return CollectorLightEnum.Yellow
  if (statuses.includes(CollectorLightEnum.White)) return CollectorLightEnum.White
  return CollectorLightEnum.Green
}

const props = defineProps<{
  directory: string
  dashboard: CollectorDashboardContract
  files: CollectorFileItem[]
  domains: CollectorDomainNode[]
}>()

defineEmits<{ 'go-design': [] }>()

const view = ref<'dash' | 'tree'>('dash')
const expandAll = ref(false)
const expandedDomains = ref(new Set<string>())

interface TreeNode {
  kind: 'root' | 'domain' | 'dept'
  name?: string
  domain?: string
}
const selectedNode = ref<TreeNode | null>(null)

const worstDomainLight = computed<CollectorLight>(() => getWorstLight(props.domains.map(d => d.status)))

function toggleDomain(name: string) {
  if (expandedDomains.value.has(name)) expandedDomains.value.delete(name)
  else expandedDomains.value.add(name)
}

function selectNode(node: TreeNode) {
  selectedNode.value = node
}

function getDomainCount(name?: string) {
  const d = props.domains.find(dom => dom.name === name)
  return d ? d.count : 0
}
</script>

<style lang="scss" scoped>
.sub-tabs {
  display: flex;
  gap: var(--spacing-6);
  margin-bottom: var(--spacing-14);
}

.sub-tab {
  padding: 6px 14px;
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  color: var(--muted);
  background: none;
  border: 1px solid var(--line);
  border-radius: 7px;
  cursor: pointer;
  font-family: inherit;

  &:hover {
    color: var(--ink);
  }

  &.active {
    color: var(--graph);
    background: rgba(181, 122, 78, 0.1);
    border-color: rgba(181, 122, 78, 0.3);
  }
}

.dash {
  background: linear-gradient(180deg, #162235, #111a2a);
  border: 1px solid var(--line);
  border-radius: 14px;
  padding: 20px 22px;
  margin-bottom: 18px;
}

.dash-top {
  display: flex;
  align-items: center;
  gap: 18px;
  margin-bottom: 18px;
  flex-wrap: wrap;
}

.dash-title {
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  color: var(--faint);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  margin-right: auto;
}

.dash-pct {
  display: flex;
  align-items: baseline;
  gap: 6px;

  b {
    font-size: 28px;
    font-weight: var(--font-weight-bold);
    color: var(--good);
    font-family: system-ui, sans-serif;
  }

  span {
    font-size: var(--font-size-12);
    color: var(--faint);
  }
}

.dash-window {
  font-size: var(--font-size-10);
  color: var(--gap);
  background: rgba(166, 106, 46, 0.08);
  border: 1px solid rgba(166, 106, 46, 0.25);
  border-radius: 999px;
  padding: 5px 12px;
  font-weight: var(--font-weight-bold);
}

.lights {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  margin-bottom: 18px;
}

.light {
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 10px;
  padding: 13px 15px;
  display: flex;
  align-items: center;
  gap: 11px;
}

.light-dot {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  flex: none;

  &.g {
    background: var(--good);
    box-shadow: 0 0 8px var(--good);
  }

  &.y {
    background: var(--gap);
    box-shadow: 0 0 8px var(--gap);
  }

  &.r {
    background: var(--danger);
    box-shadow: 0 0 8px var(--danger);
  }

  &.w {
    background: #9CA3AF;
    box-shadow: 0 0 8px #9CA3AF;
  }
}

.light-n {
  font-size: 20px;
  font-weight: var(--font-weight-bold);
  color: var(--ink);
  line-height: 1;
}

.light-l {
  font-size: var(--font-size-10);
  color: var(--muted);
  margin-top: 2px;
}

.agg {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 14px;
}

.agg-col {
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 10px;
  padding: 12px 14px;
}

.agg-h {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  color: var(--faint);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin-bottom: 10px;
  display: flex;
  align-items: center;
  justify-content: space-between;

  span {
    font-size: 9.5px;
    color: var(--faint);
    font-weight: var(--font-weight-bold);
    text-transform: none;
  }
}

.agg-row {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  padding: 7px 0;
  border-bottom: 1px solid rgba(216, 225, 220, 0.4);
  font-size: var(--font-size-12);

  &:last-child {
    border-bottom: none;
  }
}

.agg-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  flex: none;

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

.agg-name {
  flex: 1;
  color: var(--ink);
  font-weight: var(--font-weight-bold);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.agg-cnt {
  font-size: var(--font-size-10);
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
}

// Status tree
.tree-wrap {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  padding: var(--spacing-14);
  margin-bottom: 18px;
}

.tree-toolbar {
  display: flex;
  align-items: center;
  gap: var(--spacing-10);
  margin-bottom: var(--spacing-10);
  flex-wrap: wrap;
}

.tree-title {
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  color: var(--ink);
  margin-right: auto;
}

.gloss-bind {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  color: #a78bfa;
  background: rgba(167, 139, 250, 0.1);
  border: 1px solid rgba(167, 139, 250, 0.25);
  padding: 2px 7px;
  border-radius: 5px;
}

.tree-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr);
  gap: var(--spacing-14);
}

.tree-panel {
  max-height: 520px;
  overflow: auto;
  font-size: var(--font-size-12);
}

.tnode {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 5px 6px;
  border-radius: 6px;
  cursor: pointer;
  white-space: nowrap;

  &:hover {
    background: rgba(181, 122, 78, 0.06);
  }
}

.light-dot-sm {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex: none;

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

.t-toggle {
  color: var(--faint);
  width: 12px;
  flex: none;
  font-size: var(--font-size-10);
}

.t-icon {
  width: 16px;
  text-align: center;
  flex: none;
}

.t-name {
  color: var(--ink);
  font-weight: var(--font-weight-bold);
  overflow: hidden;
  text-overflow: ellipsis;

  &.dir {
    color: var(--graph);
  }
}

.t-cnt {
  font-size: var(--font-size-10);
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
  margin-left: auto;
  flex: none;
}

.t-children {
  margin-left: 18px;
  border-left: 1px dashed rgba(127, 140, 141, 0.2);
  padding-left: 4px;

  &.collapsed {
    display: none;
  }
}

.tree-detail {
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 9px;
  padding: 14px 16px;
  max-height: 540px;
  overflow: auto;
}

.td-h {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  color: var(--faint);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  margin-bottom: var(--spacing-10);
}

.td-title {
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-bold);
  color: var(--ink);
  margin-bottom: 4px;
  font-family: system-ui, sans-serif;
}

.td-sub {
  font-size: var(--font-size-10);
  color: var(--muted);
  line-height: 1.5;
}

.td-empty {
  font-size: var(--font-size-12);
  color: var(--faint);
  line-height: 1.7;
  text-align: center;
  padding: 30px 0;
}

.ro-note {
  font-size: var(--font-size-10);
  color: var(--muted);
  background: rgba(127, 140, 141, 0.06);
  border: 1px solid rgba(127, 140, 141, 0.16);
  border-radius: var(--radius-md);
  padding: 10px 13px;
  margin: 14px 0;
  line-height: 1.6;

  a {
    color: var(--graph);
    font-weight: var(--font-weight-bold);
    cursor: pointer;
  }
}

.run-foot {
  display: flex;
  align-items: center;
  gap: var(--spacing-12);
  padding: var(--spacing-16) 0 var(--spacing-4);
}

.rf-note {
  margin-right: auto;
  font-size: var(--font-size-10);
  color: var(--faint);
  line-height: 1.5;
}

.btn-sm {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  background: none;
  border: 1px dashed var(--line);
  border-radius: 7px;
  color: var(--graph);
  padding: 6px 12px;
  cursor: pointer;

  &:hover {
    border-color: var(--graph);
  }
}

.btn-primary {
  background: linear-gradient(135deg, #2563EB, #2563EB);
  border: 1px solid #2563EB;
  color: #F9FAFB;
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  padding: var(--spacing-8) var(--spacing-16);
  border-radius: var(--radius-md);
  cursor: pointer;

  &:hover {
    opacity: 0.9;
  }
}
</style>
