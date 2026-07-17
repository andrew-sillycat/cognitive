<template>
  <section class="orchestration-page">
    <CognitivePageHeader :title="t('cognitive.nav.capabilityOrchestration')" subtitle="声明式能力管道：从能力池串 block，校验相邻 schema，运行调试后产变更提案。" />

    <div class="banner">
      <b>结构隔离即防幻觉。</b>
      <span>LLM 能力只看本步 input + 数据范围最小投影；看不到原始文件、别能力中间态或对话历史。</span>
    </div>

    <BackendGapState
      v-if="statsResult.state !== BackendStateEnum.Ready"
      :state="statsResult.state"
      :message="statsResult.message"
      @retry="loadStats" />
    <div v-else-if="statsResult.data" class="summary-bar">
      <div class="sum-stat"><strong>{{ statsResult.data.orchestration_count }}</strong> 编排</div>
      <div class="sum-stat"><strong>{{ statsResult.data.capability_count }}</strong> 能力</div>
      <div class="sum-stat"><strong>{{ statsResult.data.run_count }}</strong> 运行</div>
      <div class="sum-stat good"><strong>{{ successRate }}</strong> 成功率</div>
    </div>

    <div class="toolbar">
      <div class="toolbar-copy">构建是 YAML 声明式线性管道，不做画布拖拽 / DAG 分支。</div>
      <NButton type="primary" @click="builderVisible = true">＋ 新建编排</NButton>
    </div>

    <BackendGapState
      v-if="listResult.state !== BackendStateEnum.Ready"
      :state="listResult.state"
      :message="listResult.message"
      @retry="loadList" />
    <NEmpty v-else-if="!listResult.data?.items.length" description="暂无编排" />
    <div v-else class="layout">
      <section class="orch-list">
        <article
          v-for="item in listResult.data.items"
          :key="item.id"
          :class="['orch-card', { active: selectedId === item.id }]"
          @click="selectOrchestration(item.id)">
          <div class="orch-head">
            <div>
              <div class="orch-name">{{ item.name }}</div>
              <div class="orch-id">{{ item.id }}</div>
            </div>
            <span class="gate">{{ item.write_gate }}</span>
          </div>
          <div class="orch-stats">
            <span>{{ item.block_count }} 能力</span>
            <span>跑过 {{ item.run_count }} 次</span>
            <span>{{ item.trigger }}</span>
          </div>
        </article>
      </section>

      <section class="detail-panel">
        <BackendGapState
          v-if="detailResult.state !== BackendStateEnum.Ready"
          :state="detailResult.state"
          :message="detailResult.message"
          @retry="selectedId && loadDetail(selectedId)" />
        <template v-else-if="detailResult.data">
          <div class="detail-head">
            <div>
              <h2>{{ detailResult.data.name }}</h2>
              <p>{{ detailResult.data.trigger }} · {{ detailResult.data.write_gate }}</p>
            </div>
            <div class="detail-actions">
              <NButton size="small" secondary disabled>▶ 跑整条</NButton>
              <NButton size="small" secondary disabled>重跑单步</NButton>
            </div>
          </div>

          <div class="pipeline">
            <div class="io-chip input">INPUT · {{ detailResult.data.blocks[0]?.in_schema || '—' }}</div>
            <template v-for="(block, index) in detailResult.data.blocks" :key="block.block">
              <div :class="['connector', connectorClass(index)]">
                <span>{{ connectorText(index) }}</span>
              </div>
              <article class="block-card">
                <div class="block-top">
                  <span class="step">S{{ block.step }}</span>
                  <span :class="['eval-tag', block.eval_kind]">{{ evalLabel(block.eval_kind) }}</span>
                </div>
                <h3>{{ block.label }}</h3>
                <div class="block-id">{{ block.block }}</div>
                <div class="ports">
                  <span>in: {{ block.in_schema }}</span>
                  <span>out: {{ block.out_schema }}</span>
                </div>
                <div v-if="block.eval_kind === CapabilityEvalKindEnum.Llm" class="isolation">
                  切上下文 · 仅见本步 input + 数据范围投影 · 隔离原始文件 / 别能力中间态 / 对话历史
                </div>
              </article>
            </template>
            <div class="io-chip output">OUTPUT · {{ lastOutputSchema }}</div>
          </div>
        </template>
      </section>
    </div>

    <NDrawer v-model:show="builderVisible" width="min(1120px, 92vw)" placement="right">
      <NDrawerContent title="新建编排" closable>
        <div class="builder-layout">
          <section class="build-pane">
            <div class="pane-head">
              <strong>能力池</strong>
              <span>GET /api/cognitive/capabilities</span>
            </div>
            <BackendGapState :state="poolResult.state" :message="poolMessage" @retry="loadPool" />
          </section>
          <section class="build-pane">
            <div class="pane-head">
              <strong>垂直 block 管道</strong>
              <span>等待能力池列表契约</span>
            </div>
            <div class="builder-empty">
              后端当前 `/api/cognitive/capabilities` 要求 `capability_id`，未提供能力池列表。前端不伪造能力 block；接口补齐后这里按 spec 渲染 INPUT → S1…Sn → OUTPUT。
            </div>
          </section>
        </div>
        <template #footer>
          <NButton @click="builderVisible = false">取消</NButton>
          <NButton type="primary" disabled>保存产变更提案</NButton>
        </template>
      </NDrawerContent>
    </NDrawer>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NDrawer, NDrawerContent, NEmpty } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import {
  getCapabilityOrchestrationDetail,
  getCapabilityOrchestrationStats,
  getCapabilityOrchestrations,
  getCapabilityPool
} from '../api/capabilityOrchestration.api'
import BackendGapState from '../components/BackendGapState.vue'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import {
  BackendStateEnum,
  CapabilityEvalKindEnum,
  type BackendResult,
  type CapabilityEvalKind,
  type CapabilityOrchestrationDetailContract,
  type CapabilityOrchestrationListContract,
  type CapabilityOrchestrationStatsContract
} from '../types'

const statsResult = ref<BackendResult<CapabilityOrchestrationStatsContract>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const listResult = ref<BackendResult<CapabilityOrchestrationListContract>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const detailResult = ref<BackendResult<CapabilityOrchestrationDetailContract>>({ state: BackendStateEnum.Empty, data: null, message: '' })
const poolResult = ref<BackendResult<never>>({ state: BackendStateEnum.Gap, data: null, message: '/api/cognitive/capabilities list contract missing' })
const selectedId = ref('')
const builderVisible = ref(false)

const successRate = computed(() => {
  const data = statsResult.value.data
  if (!data || data.run_count === 0) return '—'
  return `${Math.round((data.success_count / data.run_count) * 100)}%`
})

const lastOutputSchema = computed(() => {
  const blocks = detailResult.value.data?.blocks ?? []
  return blocks[blocks.length - 1]?.out_schema ?? '—'
})

const poolMessage = computed(() => poolResult.value.message || '能力池列表接口未就绪')

function evalLabel(kind: CapabilityEvalKind) {
  if (kind === CapabilityEvalKindEnum.Deterministic) return 'det'
  if (kind === CapabilityEvalKindEnum.Llm) return 'llm'
  return 'val'
}

function connectorClass(index: number) {
  if (index === 0) return 'ok'
  const blocks = detailResult.value.data?.blocks ?? []
  return blocks[index - 1]?.out_schema === blocks[index]?.in_schema ? 'ok' : 'warn'
}

function connectorText(index: number) {
  const blocks = detailResult.value.data?.blocks ?? []
  if (index === 0) return `入口 ⊇ ${blocks[0]?.in_schema ?? 'input'} ✓`
  const prev = blocks[index - 1]
  const cur = blocks[index]
  if (!prev || !cur) return '—'
  return prev.out_schema === cur.in_schema ? `${prev.out_schema} ⊇ ${cur.in_schema} ✓` : `${prev.out_schema} ⊉ ${cur.in_schema}`
}

async function loadStats() {
  statsResult.value = await getCapabilityOrchestrationStats()
}

async function loadList() {
  listResult.value = await getCapabilityOrchestrations()
  const first = listResult.value.data?.items[0]
  if (first && !selectedId.value) await selectOrchestration(first.id)
}

async function loadDetail(id: string) {
  detailResult.value = await getCapabilityOrchestrationDetail(id)
}

async function selectOrchestration(id: string) {
  selectedId.value = id
  await loadDetail(id)
}

async function loadPool() {
  poolResult.value = await getCapabilityPool()
}

onMounted(() => {
  void loadStats()
  void loadList()
  void loadPool()
})
</script>

<style lang="scss" scoped>
.orchestration-page {
  padding: var(--spacing-24) var(--spacing-32) var(--spacing-64);
  color: var(--ink);
}

.banner,
.summary-bar,
.orch-card,
.detail-panel,
.block-card,
.build-pane {
  border: 1px solid var(--line);
  background: var(--panel);
}

.banner {
  display: flex;
  gap: var(--spacing-10);
  margin-bottom: var(--spacing-18);
  border-radius: var(--radius-lg);
  padding: var(--spacing-12) var(--spacing-16);
  color: var(--muted);
  font-size: var(--font-size-12);
  line-height: 1.65;

  b {
    color: var(--ink);
  }
}

.summary-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-18);
  margin-bottom: var(--spacing-18);
  border-radius: var(--radius-lg);
  padding: var(--spacing-14) var(--spacing-18);
}

.sum-stat {
  color: var(--muted);
  font-size: var(--font-size-12);

  strong {
    margin-right: var(--spacing-4);
    color: var(--ink);
    font-size: var(--font-size-18);
    font-weight: var(--font-weight-bold);
  }

  &.good strong {
    color: var(--good);
  }
}

.toolbar {
  @apply f-row;
  justify-content: space-between;
  align-items: center;
  gap: var(--spacing-12);
  margin-bottom: var(--spacing-14);
}

.toolbar-copy {
  color: var(--muted);
  font-size: var(--font-size-12);
}

.layout {
  display: grid;
  grid-template-columns: minmax(280px, 360px) minmax(0, 1fr);
  gap: var(--spacing-16);
  align-items: start;
}

.orch-list {
  display: grid;
  gap: var(--spacing-10);
}

.orch-card {
  display: grid;
  gap: var(--spacing-10);
  border-radius: var(--radius-lg);
  padding: var(--spacing-14) var(--spacing-16);
  cursor: pointer;
  transition: border-color var(--duration-fast) var(--ease-out), background var(--duration-fast) var(--ease-out);

  &:hover,
  &.active {
    border-color: rgba(181, 122, 78, 0.48);
    background: rgba(181, 122, 78, 0.08);
  }
}

.orch-head {
  @apply f-row;
  justify-content: space-between;
  align-items: flex-start;
  gap: var(--spacing-10);
}

.orch-name {
  color: var(--ink);
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-bold);
}

.orch-id,
.orch-stats,
.detail-head p,
.block-id,
.pane-head span,
.builder-empty {
  color: var(--faint);
  font-size: var(--font-size-11);
}

.gate,
.eval-tag,
.step {
  border-radius: var(--radius-xs);
  padding: var(--spacing-2) var(--spacing-8);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
}

.gate {
  background: rgba(181, 122, 78, 0.1);
  color: var(--good);
}

.orch-stats {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-6);
}

.detail-panel {
  min-height: 520px;
  border-radius: var(--radius-xl);
  padding: var(--spacing-18);
}

.detail-head {
  @apply f-row;
  justify-content: space-between;
  gap: var(--spacing-12);
  align-items: flex-start;
  margin-bottom: var(--spacing-18);

  h2 {
    margin: 0 0 var(--spacing-4);
    color: var(--ink);
    font-size: var(--font-size-18);
  }
}

.detail-actions {
  @apply f-row;
  gap: var(--spacing-8);
}

.pipeline {
  display: grid;
  justify-items: stretch;
  gap: var(--spacing-4);
  max-width: 780px;
}

.io-chip {
  border: 1px dashed var(--line);
  border-radius: var(--radius-lg);
  padding: var(--spacing-10) var(--spacing-14);
  color: var(--ink);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);

  &.input {
    background: rgba(181, 122, 78, 0.06);
  }

  &.output {
    background: rgba(181, 122, 78, 0.08);
    color: var(--good);
  }
}

.connector {
  @apply f-center;
  min-height: var(--spacing-30);
  color: var(--muted);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);

  &::before,
  &::after {
    display: block;
    width: var(--spacing-4);
    height: var(--spacing-10);
    border-radius: var(--radius-full);
    content: '';
  }

  &.ok::before,
  &.ok::after {
    background: var(--good);
  }

  &.warn::before,
  &.warn::after {
    background: var(--gap);
  }

  &.warn span {
    color: var(--gap);
  }
}

.block-card {
  border-radius: var(--radius-lg);
  padding: var(--spacing-14) var(--spacing-16);
}

.block-top,
.ports {
  @apply f-row;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--spacing-8);
}

.step {
  background: var(--line-soft);
  color: var(--muted);
}

.eval-tag {
  &.deterministic {
    background: rgba(100, 116, 139, 0.18);
    color: var(--missing);
  }

  &.llm {
    background: rgba(181, 122, 78, 0.14);
    color: var(--graph);
  }

  &.validate {
    background: rgba(181, 122, 78, 0.14);
    color: var(--good);
  }
}

.block-card h3 {
  margin: var(--spacing-8) 0 var(--spacing-4);
  color: var(--ink);
  font-size: var(--font-size-15);
}

.ports {
  margin-top: var(--spacing-10);

  span {
    border: 1px solid var(--line);
    border-radius: var(--radius-sm);
    padding: var(--spacing-4) var(--spacing-8);
    color: var(--muted);
    font-family: 'SF Mono', Menlo, monospace;
    font-size: var(--font-size-10);
  }
}

.isolation {
  margin-top: var(--spacing-10);
  border: 1px dashed rgba(181, 122, 78, 0.38);
  border-radius: var(--radius-sm);
  padding: var(--spacing-8) var(--spacing-10);
  background: rgba(181, 122, 78, 0.06);
  color: var(--muted);
  font-size: var(--font-size-10);
  line-height: 1.55;
}

.builder-layout {
  display: grid;
  grid-template-columns: minmax(260px, 340px) minmax(0, 1fr);
  gap: var(--spacing-14);
}

.build-pane {
  min-height: 420px;
  border-radius: var(--radius-lg);
  overflow: hidden;
}

.pane-head {
  @apply f-row;
  justify-content: space-between;
  gap: var(--spacing-12);
  align-items: center;
  border-bottom: 1px solid var(--line);
  padding: var(--spacing-12) var(--spacing-14);
}

.builder-empty {
  padding: var(--spacing-32);
  line-height: 1.7;
}

@media (max-width: 1100px) {
  .layout,
  .builder-layout {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
