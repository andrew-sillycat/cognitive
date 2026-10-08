<template>
  <section class="orchestration-page">
    <CognitivePageHeader :title="t('cognitive.nav.capabilityOrchestration')" subtitle="声明式能力管道：从能力池串 block，校验相邻 schema，运行调试后产变更提案。" />

    <div class="toolbar">
      <span>本体建模工具：编辑对象、行为、规则、事件、场景和主体；模型尚未接入运行时。</span>
      <a href="http://127.0.0.1:9903/" target="_blank" rel="noopener noreferrer">打开 Onto-Model ↗</a>
    </div>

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
      <div class="sum-stat"><strong>{{ statsResult.data.orchestration_count }}</strong> Journey</div>
      <div class="sum-stat"><strong>{{ statsResult.data.capability_count }}</strong> 能力</div>
      <div class="sum-stat"><strong>{{ statsResult.data.run_count }}</strong> 运行</div>
      <div class="sum-stat good"><strong>{{ successRate }}</strong> 成功率</div>
    </div>

    <div class="toolbar">
      <div class="toolbar-copy">构建是 YAML 声明式线性管道，不做画布拖拽 / DAG 分支。</div>
      <NButton type="primary" @click="builderVisible = true">＋ 新建 Journey</NButton>
    </div>

    <BackendGapState
      v-if="listResult.state !== BackendStateEnum.Ready"
      :state="listResult.state"
      :message="listResult.message"
      @retry="loadList" />
    <NEmpty v-else-if="!listResult.data?.items.length" description="暂无 Journey" />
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
              <span :class="['release-gate', publishReady ? 'good' : 'warn']">
                {{ publishReady ? '✓ 满足发布门禁' : '发布门禁待补齐' }}
              </span>
              <NButton size="small" secondary :loading="running" @click="runSelected">▶ 跑整条</NButton>
            </div>
          </div>

          <div class="pipeline">
            <div class="io-chip input">INPUT · {{ detailResult.data.blocks[0]?.in_schema || '—' }}</div>
            <template v-for="(block, index) in detailResult.data.blocks" :key="block.block">
              <div :class="['connector', connectorClass(index)]">
                <span>{{ connectorText(index) }}</span>
              </div>
              <article :class="['block-card', block.kind ? `kind-${block.kind}` : '']">
                <div class="block-top">
                  <span class="step">S{{ block.step }}</span>
                  <span class="kind-tag" :class="block.kind || block.eval_kind">{{ blockKindLabel(block) }}</span>
                  <span :class="['eval-tag', block.eval_kind]">{{ evalLabel(block.eval_kind) }}</span>
                </div>
                <h3>{{ block.label }}</h3>
                <div class="block-id">{{ block.capability_ref || block.block }}</div>
                <div v-if="block.in_schema || block.out_schema" class="ports">
                  <span>in: {{ block.in_schema || '—' }}</span>
                  <span>out: {{ block.out_schema || '—' }}</span>
                </div>
                <div v-if="blockIssues(block).length" class="block-issues">
                  <span v-for="issue in blockIssues(block)" :key="issue" class="issue">⚠ {{ issue }}</span>
                </div>
                <div v-if="block.eval_kind === CapabilityEvalKindEnum.Llm" class="isolation">
                  切上下文 · 仅见本步 input + 数据范围投影 · 隔离原始文件 / 别能力中间态 / 对话历史
                </div>
              </article>
            </template>
            <div class="io-chip output">OUTPUT · {{ lastOutputSchema }}</div>
          </div>
          <div v-if="runResult" class="run-result">{{ runResult }}</div>
        </template>
      </section>
    </div>

    <NDrawer v-model:show="builderVisible" width="min(1120px, 92vw)" placement="right">
      <NDrawerContent title="新建 Journey" closable>
        <div class="builder-layout">
          <section class="build-pane">
            <div class="pane-head">
              <strong>能力池</strong>
              <span>GET /api/cognitive/capabilities</span>
            </div>
            <BackendGapState
              v-if="poolResult.state !== BackendStateEnum.Ready"
              :state="poolResult.state"
              :message="poolMessage"
              @retry="loadPool" />
            <NEmpty v-else-if="!poolResult.data?.items.length" description="能力池为空" />
            <div v-else class="pool-list">
              <article v-for="cap in poolResult.data.items" :key="cap.capability_ref" class="pool-item">
                <div class="pool-top">
                  <span class="kind-tag" :class="cap.kind">{{ cap.kind }}</span>
                  <b>{{ cap.name }}</b>
                </div>
                <div class="pool-ref">{{ cap.capability_ref }}</div>
                <div v-if="cap.in_schema || cap.out_schema" class="pool-io">
                  {{ cap.in_schema || '—' }} → {{ cap.out_schema || '—' }}
                </div>
                <div class="pool-src">来源：{{ cap.source }}</div>
              </article>
            </div>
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
  getCapabilityPool,
  runOrchestration
} from '../api/capabilityOrchestration.api'
import BackendGapState from '../components/BackendGapState.vue'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import {
  BackendStateEnum,
  CapabilityEvalKindEnum,
  OrchestrationBlockKindEnum,
  OrchestrationWriteGateEnum,
  type BackendResult,
  type CapabilityEvalKind,
  type CapabilityOrchestrationBlockContract,
  type CapabilityOrchestrationDetailContract,
  type CapabilityOrchestrationListContract,
  type CapabilityOrchestrationStatsContract,
  type CapabilityPoolContract,
  type OrchestrationBlockKind
} from '../types'

const statsResult = ref<BackendResult<CapabilityOrchestrationStatsContract>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const listResult = ref<BackendResult<CapabilityOrchestrationListContract>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const detailResult = ref<BackendResult<CapabilityOrchestrationDetailContract>>({ state: BackendStateEnum.Empty, data: null, message: '' })
const poolResult = ref<BackendResult<CapabilityPoolContract>>({ state: BackendStateEnum.Gap, data: null, message: '/api/cognitive/capabilities list contract missing' })
const selectedId = ref('')
const builderVisible = ref(false)
const running = ref(false)
const runResult = ref('')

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

const BLOCK_KIND_LABEL: Record<OrchestrationBlockKind, string> = {
  [OrchestrationBlockKindEnum.Input]: '输入',
  [OrchestrationBlockKindEnum.Logic]: '判断',
  [OrchestrationBlockKindEnum.Action]: '写入',
  [OrchestrationBlockKindEnum.Validate]: '校验',
  [OrchestrationBlockKindEnum.Output]: '输出'
}
// 后端 OrchestrationBlockView 暂不发 kind；用 eval_kind 兜底推导展示标签
function blockKindLabel(block: CapabilityOrchestrationBlockContract) {
  if (block.kind) return BLOCK_KIND_LABEL[block.kind]
  if (block.eval_kind === CapabilityEvalKindEnum.Validate) return '校验'
  if (block.eval_kind === CapabilityEvalKindEnum.Llm) return '判断'
  return '步骤'
}

// BO-PRD §6.3 —— 逐 block 校验（字段缺失即降级不误报）
function blockIssues(block: CapabilityOrchestrationBlockContract): string[] {
  const issues: string[] = []
  if (block.eval_kind === CapabilityEvalKindEnum.Llm && !block.isolation) issues.push('隔离未声明')
  if (block.kind === OrchestrationBlockKindEnum.Action) {
    if (!block.permission_scopes?.length) issues.push('写入未闭合')
    if (block.side_effect === 'external_api' || block.side_effect === 'financial') issues.push('高危副作用（Phase2 才可放行）')
  }
  return issues
}

// 相邻 schema 契约：仅当两侧都声明 schema 才判定，避免后端未发时误红
function schemaBreakAt(index: number): boolean {
  const blocks = detailResult.value.data?.blocks ?? []
  if (index === 0) return false
  const prev = blocks[index - 1]
  const cur = blocks[index]
  if (!prev?.out_schema || !cur?.in_schema) return false
  return prev.out_schema !== cur.in_schema
}

// 发布就绪：写闸合法 + 无逐 block issue + 无相邻 schema 断裂
const publishReady = computed(() => {
  const data = detailResult.value.data
  const blocks = data?.blocks ?? []
  if (!blocks.length) return false
  const gateOk = data?.write_gate === OrchestrationWriteGateEnum.ChangeProposal
    || data?.write_gate === OrchestrationWriteGateEnum.None
  const blockOk = blocks.every(b => blockIssues(b).length === 0)
  const schemaOk = blocks.every((_, i) => !schemaBreakAt(i))
  return gateOk && blockOk && schemaOk
})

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

async function runSelected() {
  if (!selectedId.value || running.value) return
  running.value = true
  try {
    const res = await runOrchestration(selectedId.value)
    runResult.value = res.state === BackendStateEnum.Ready && res.data
      ? `运行 ${res.data.id} · ${res.data.status}`
      : res.message || '运行接口未就绪'
  } finally {
    running.value = false
  }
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

.kind-tag {
  border-radius: var(--radius-xs);
  padding: var(--spacing-2) var(--spacing-8);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  background: var(--line-soft);
  color: var(--muted);

  &.logic,
  &.llm { background: rgba(118, 83, 130, 0.16); color: var(--graph); }
  &.action { background: rgba(161, 74, 67, 0.16); color: var(--gap); }
  &.validate { background: rgba(50, 107, 85, 0.16); color: var(--good); }
  &.input,
  &.output,
  &.deterministic { background: rgba(181, 122, 78, 0.14); color: var(--ink); }
}

.block-issues {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-6);
  margin-top: var(--spacing-10);

  .issue {
    border-radius: var(--radius-sm);
    padding: var(--spacing-4) var(--spacing-8);
    background: rgba(161, 74, 67, 0.1);
    color: var(--gap);
    font-size: var(--font-size-10);
  }
}

.release-gate {
  align-self: center;
  border-radius: var(--radius-xs);
  padding: var(--spacing-4) var(--spacing-10);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);

  &.good { background: rgba(50, 107, 85, 0.14); color: var(--good); }
  &.warn { background: rgba(181, 122, 78, 0.14); color: var(--gap); }
}

.run-result {
  margin-top: var(--spacing-14);
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  padding: var(--spacing-10) var(--spacing-12);
  background: var(--panel);
  color: var(--muted);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-11);
}

.pool-list {
  display: grid;
  gap: var(--spacing-8);
  padding: var(--spacing-12) var(--spacing-14);
  overflow: auto;
}

.pool-item {
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  padding: var(--spacing-10) var(--spacing-12);
  background: var(--panel);
}

.pool-top {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-8);

  b { color: var(--ink); font-size: var(--font-size-13); }
}

.pool-ref,
.pool-io {
  margin-top: var(--spacing-4);
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-10);
  word-break: break-all;
}

.pool-src {
  margin-top: var(--spacing-4);
  color: var(--faint);
  font-size: var(--font-size-10);
}

@media (max-width: 1100px) {
  .layout,
  .builder-layout {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
