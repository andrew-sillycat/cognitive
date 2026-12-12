<template>
  <section class="backfill-detail-page">
    <header class="page-head">
      <div>
        <router-link :to="{ name: 'CognitiveKnowledgeIntoGraph' }" class="back-link">← 返回知识入图</router-link>
        <div class="title-line">
          <span class="sequence-mark">逐期</span>
          <h1>{{ backfill?.name || '历史回填批次' }}</h1>
          <span v-if="backfill" :class="['status-pill', backfill.status]">{{ statusLabel(backfill.status) }}</span>
        </div>
        <p>同构设计可以复用，数据证据不能复用。每一期仍独立试跑、发布、审核和写入。</p>
      </div>
      <div class="head-actions">
        <NButton secondary :loading="loading" @click="() => loadBackfill()">刷新状态</NButton>
        <NPopconfirm
          v-if="backfill && canCancel"
          positive-text="取消批次"
          negative-text="保留"
          @positive-click="cancelBatch">
          <template #trigger><NButton tertiary type="error">取消后续回填</NButton></template>
          只取消尚未启动的后续期次；已入库事实不会被删除。
        </NPopconfirm>
      </div>
    </header>

    <ServiceGapState
      v-if="result.state !== ServiceStateEnum.Ready"
      :state="result.state"
      :message="result.message || '历史回填详情暂不可用'"
      @retry="loadBackfill" />

    <template v-else-if="backfill">
      <section class="control-strip">
        <div class="control-cell progress-cell">
          <span>批次进度</span>
          <div><b>{{ completedCount }}/{{ backfill.items.length }}</b><i><em :style="{ width: `${progressPercent}%` }" /></i></div>
        </div>
        <div class="control-cell">
          <span>下一门禁</span>
          <b>{{ actionLabel(backfill.next_action) }}</b>
        </div>
        <div class="control-cell">
          <span>KOS 快照</span>
          <b>{{ backfill.ontology_domain }}@{{ backfill.ontology_version }}</b>
        </div>
        <div class="control-cell policy-cell">
          <span>执行约束</span>
          <b>升序 · 单期 · {{ backfill.policy.failure_policy === 'halt' ? '遇错停止' : '遇错继续' }}</b>
        </div>
        <NButton
          v-if="canAdvance"
          type="primary"
          :loading="mutating === 'advance'"
          @click="advanceBatch">
          推进最早可运行期次
        </NButton>
      </section>

      <section v-if="publishedSources.length && designTargets.length" class="blueprint-bar">
        <div class="blueprint-copy">
          <span>DESIGN REUSE</span>
          <strong>复用已验证设计</strong>
          <p>复制基准期的算子、连线与配置，自动重绑目标文档；不会复制样例结果、发布版本和审批结论。</p>
        </div>
        <div class="blueprint-action">
          <label>
            <span>已发布基准期</span>
            <NSelect v-model:value="blueprintSourceId" size="small" :options="blueprintOptions" />
          </label>
          <NButton
            secondary
            :disabled="!blueprintSourceId || !designTargets.length"
            :loading="mutating === 'reuse-all'"
            @click="reuseAllDesigns">
            应用到 {{ designTargets.length }} 个待准备期次
          </NButton>
        </div>
      </section>

      <section class="period-workbench">
        <header>
          <div>

            <h2>逐期工作台</h2>
          </div>
          <p>状态来自子 PipelineVersion 与 ProductionRun，不依赖前端游标。</p>
        </header>

        <div class="period-list">
          <article v-for="item in periodPage.items" :key="item.id" :class="['period-row', item.state]">
            <div class="rail">
              <span>{{ String(item.sequence).padStart(2, '0') }}</span>
              <i />
            </div>
            <div class="period-main">
              <div class="period-title">
                <div>
                  <strong>{{ item.period_code }}</strong>
                  <span :class="['item-status', item.state]">{{ itemStatusLabel(item.state) }}</span>
                </div>
                <small>{{ sourceName(item.source_path) }}</small>
              </div>
              <div class="period-proof">
                <span><b>Task</b><code>{{ item.task_id || '尚未物化' }}</code></span>
                <span><b>Version</b><code>{{ item.revision ? `rev ${item.revision}` : '未发布' }}</code></span>
                <span><b>Run</b><code>{{ item.run_id || '未运行' }}</code></span>
              </div>
              <div v-if="item.design_source_item_id" class="reuse-proof">
                设计来自 {{ periodForItem(item.design_source_item_id) }} · rev {{ item.design_source_revision }}
                <code v-if="item.design_source_digest">{{ shortDigest(item.design_source_digest) }}</code>
                <span>目标期仍需独立样例验证</span>
              </div>
              <div v-if="item.failure" class="failure-proof">{{ item.failure }}</div>
            </div>
            <div class="period-action">
              <NButton
                v-if="item.state === 'pipeline_design'"
                size="small"
                type="primary"
                @click="openTask(item, 'pipeline')">
                设计并试跑
              </NButton>
              <NButton
                v-if="item.state === 'pipeline_design' && blueprintSourceId && item.id !== blueprintSourceId"
                size="small"
                secondary
                :loading="mutating === `reuse-${item.id}`"
                @click="reuseDesign(item)">
                复用基准设计
              </NButton>
              <NButton
                v-else-if="item.state === 'ready'"
                size="small"
                type="primary"
                :disabled="!isEarliestActionable(item)"
                :loading="mutating === 'advance'"
                @click="advanceBatch">
                启动本期
              </NButton>
              <NButton
                v-else-if="item.state === 'running' || item.state === 'starting'"
                size="small"
                secondary
                @click="openTask(item, 'production')">
                查看运行
              </NButton>
              <NButton
                v-else-if="item.state === 'awaiting_review'"
                size="small"
                type="primary"
                @click="openTask(item, 'production')">
                审核候选
              </NButton>
              <NButton
                v-else-if="item.state === 'failed'"
                size="small"
                type="error"
                :loading="mutating === `retry-${item.id}`"
                @click="retryItem(item)">
                创建重试运行
              </NButton>
              <NButton
                v-else-if="item.state === 'completed'"
                size="small"
                tertiary
                @click="openTask(item, 'production')">
                查看凭证
              </NButton>
            </div>
          </article>
        </div>
        <ListPagination v-bind="periodPage.controls" label="回填期次分页" />
      </section>
    </template>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { NButton, NPopconfirm, NSelect, useMessage } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  advancePipelineBackfill,
  cancelPipelineBackfill,
  getPipelineBackfill,
  retryPipelineBackfillItem,
  reusePipelineBackfillDesign
} from '../api/knowledgeIntoGraph.api'
import ServiceGapState from '../components/ServiceGapState.vue'
import {
  ServiceStateEnum,
  type ServiceResult,
  type PipelineBackfillContract,
  type PipelineBackfillItemContract,
  type PipelineBackfillStatus
} from '../types'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const result = ref<ServiceResult<PipelineBackfillContract>>({ state: ServiceStateEnum.Loading, data: null, message: '正在读取历史回填批次' })
const loading = ref(false)
const mutating = ref('')
const blueprintSourceId = ref('')
let pollTimer: ReturnType<typeof setInterval> | undefined

const backfillId = computed(() => String(route.params.backfillId || ''))
const backfill = computed(() => result.value.data)
const periodPage = useLocalList(() => backfill.value?.items ?? [], () => backfillId.value)
const completedCount = computed(() => backfill.value?.items.filter(item => item.state === 'completed').length ?? 0)
const progressPercent = computed(() => backfill.value?.items.length ? Math.round(completedCount.value / backfill.value.items.length * 100) : 0)
const publishedSources = computed(() => backfill.value?.items.filter(item => Boolean(item.revision && item.task_id)) ?? [])
const designTargets = computed(() => backfill.value?.items.filter(item => item.state === 'pipeline_design' && item.id !== blueprintSourceId.value) ?? [])
const blueprintOptions = computed(() => publishedSources.value.map(item => ({ label: `${item.period_code} · rev ${item.revision}`, value: item.id })))
const canAdvance = computed(() => backfill.value?.status === 'ready')
const canCancel = computed(() => !['running', 'awaiting_review', 'completed', 'cancelled'].includes(backfill.value?.status || ''))

async function loadBackfill(silent = false) {
  if (!silent) loading.value = true
  const response = await getPipelineBackfill(backfillId.value)
  if (!silent) loading.value = false
  result.value = response
  if (response.state === ServiceStateEnum.Ready && response.data) {
    const sourceStillAvailable = response.data.items.some(item => item.id === blueprintSourceId.value && item.revision)
    if (!sourceStillAvailable) blueprintSourceId.value = response.data.items.find(item => item.revision)?.id || ''
  }
}

async function advanceBatch() {
  mutating.value = 'advance'
  const response = await advancePipelineBackfill(backfillId.value)
  mutating.value = ''
  applyMutation(response, '已启动最早可运行期次')
}

async function cancelBatch() {
  mutating.value = 'cancel'
  const response = await cancelPipelineBackfill(backfillId.value)
  mutating.value = ''
  applyMutation(response, '已取消尚未启动的后续回填')
}

async function retryItem(item: PipelineBackfillItemContract) {
  mutating.value = `retry-${item.id}`
  const response = await retryPipelineBackfillItem(backfillId.value, item.id)
  mutating.value = ''
  applyMutation(response, `已为 ${item.period_code} 创建重试运行`)
}

async function reuseDesign(item: PipelineBackfillItemContract, quiet = false) {
  if (!blueprintSourceId.value) return false
  mutating.value = `reuse-${item.id}`
  const response = await reusePipelineBackfillDesign(backfillId.value, item.id, blueprintSourceId.value)
  mutating.value = ''
  if (response.state !== ServiceStateEnum.Ready || !response.data) {
    if (!quiet) message.error(response.message || `未能复用到 ${item.period_code}`)
    return false
  }
  result.value = { state: ServiceStateEnum.Ready, data: response.data.backfill, message: '' }
  if (!quiet) message.success(`${item.period_code} 已生成独立草稿，请继续样例试跑并发布`)
  return true
}

async function reuseAllDesigns() {
  const targets = [...designTargets.value]
  if (!targets.length) return
  mutating.value = 'reuse-all'
  let applied = 0
  for (const item of targets) {
    const response = await reusePipelineBackfillDesign(backfillId.value, item.id, blueprintSourceId.value)
    if (response.state !== ServiceStateEnum.Ready || !response.data) {
      mutating.value = ''
      message.error(`已准备 ${applied} 期；${item.period_code} 失败：${response.message || '未知错误'}`)
      await loadBackfill(true)
      return
    }
    applied++
    result.value = { state: ServiceStateEnum.Ready, data: response.data.backfill, message: '' }
  }
  mutating.value = ''
  message.success(`已为 ${applied} 个期次复用设计；各期仍需独立试跑与发布`)
}

function applyMutation(response: ServiceResult<PipelineBackfillContract>, success: string) {
  if (response.state !== ServiceStateEnum.Ready || !response.data) {
    message.error(response.message || '批次操作失败')
    return
  }
  result.value = response
  message.success(success)
}

function openTask(item: PipelineBackfillItemContract, tab: 'pipeline' | 'production') {
  if (!item.task_id) return
  void router.push({
    name: 'CognitiveGraphFormationDetail',
    params: { taskId: item.task_id },
    query: { backfill: backfillId.value, tab }
  })
}

function isEarliestActionable(item: PipelineBackfillItemContract) {
  const items = backfill.value?.items ?? []
  return items.find(candidate => !['completed', 'cancelled'].includes(candidate.state))?.id === item.id
}

function sourceName(path: string) {
  return path.split(/[\\/]/).filter(Boolean).pop() || path
}

function periodForItem(itemId?: string) {
  return backfill.value?.items.find(item => item.id === itemId)?.period_code || itemId || '未知期次'
}

function shortDigest(value: string) {
  return value.length > 22 ? `${value.slice(0, 22)}…` : value
}

function statusLabel(status: PipelineBackfillStatus) {
  return ({ planning: '规划中', pipeline_design: '待准备', ready: '可推进', running: '运行中', awaiting_review: '待审核', completed: '已完成', failed: '已阻断', cancelled: '已取消' } as Record<PipelineBackfillStatus, string>)[status] || status
}

function itemStatusLabel(status: PipelineBackfillItemContract['state']) {
  return status === 'starting' ? '启动中' : statusLabel(status)
}

function actionLabel(action?: string) {
  return ({
    sample_and_publish: '当前期次：样例验证并发布',
    start_next_period: '启动最早未完成期次',
    wait_for_period_run: '等待当前期次抽取完成',
    review_and_approve_period: '审核当前期次候选并确认写入',
    retry_failed_period: '修复并重试失败期次',
    inspect_periods: '检查期次状态',
    none: '批次已闭环'
  } as Record<string, string>)[action || ''] || action || '等待状态更新'
}

onMounted(() => {
  void loadBackfill()
  pollTimer = setInterval(() => {
    if (backfill.value && ['running', 'awaiting_review'].includes(backfill.value.status)) void loadBackfill(true)
  }, 3000)
})

onBeforeUnmount(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style lang="scss" scoped>
.backfill-detail-page {
  min-height: 100%;
  padding: var(--spacing-24) var(--spacing-32) var(--spacing-64);
  color: var(--ink);
  font-family: 'PingFang SC', 'Hiragino Sans GB', sans-serif;
  background:
    radial-gradient(circle at 92% 3%, rgba(181, 122, 78, 0.09), transparent 25%),
    linear-gradient(180deg, color-mix(in srgb, var(--panel) 80%, #f5efe6), transparent 260px);
}

.page-head,
.title-line,
.head-actions,
.control-strip,
.period-title,
.period-proof,
.blueprint-bar,
.blueprint-action {
  display: flex;
  align-items: center;
}

.page-head {
  justify-content: space-between;
  gap: var(--spacing-20);
  margin-bottom: var(--spacing-18);

  p {
    margin: var(--spacing-5) 0 0 40px;
    color: var(--muted);
    font-size: var(--font-size-11);
  }
}

.back-link {
  display: inline-block;
  margin-bottom: var(--spacing-7);
  color: var(--graph);
  font-size: var(--font-size-10);
  text-decoration: none;
}

.title-line {
  gap: var(--spacing-9);

  h1 {
    margin: 0;
    font-family: 'Songti SC', 'STSong', serif;
    font-size: var(--font-size-24);
    font-weight: 700;
    letter-spacing: 0.03em;
  }
}

.sequence-mark {
  display: grid;
  place-items: center;
  width: 31px;
  height: 31px;
  border: 1px solid var(--graph);
  color: var(--graph);
  font-family: 'Songti SC', serif;
  font-size: var(--font-size-10);
}

.head-actions { gap: var(--spacing-8); }

.status-pill,
.item-status {
  border: 1px solid currentColor;
  border-radius: 999px;
  padding: 2px var(--spacing-7);
  color: var(--muted);
  font-size: var(--font-size-8);
  font-weight: 700;

  &.ready, &.completed { color: #45715d; }
  &.running, &.starting { color: #9b671e; }
  &.awaiting_review { color: #a04d2e; }
  &.failed { color: var(--error-color, #b33a32); }
  &.cancelled { color: var(--faint); }
}

.control-strip {
  flex-wrap: wrap;
  gap: 0;
  margin-bottom: var(--spacing-12);
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  background: color-mix(in srgb, var(--panel) 96%, #f5e8d8);
}

.control-cell {
  min-width: 165px;
  padding: var(--spacing-10) var(--spacing-14);
  border-right: 1px solid var(--line);

  > span {
    display: block;
    margin-bottom: var(--spacing-3);
    color: var(--faint);
    font-size: var(--font-size-8);
    letter-spacing: 0.08em;
  }

  > b, div b {
    color: var(--ink);
    font-size: var(--font-size-11);
  }
}

.progress-cell {
  min-width: 200px;

  div { display: flex; align-items: center; gap: var(--spacing-9); }
  i { display: block; width: 92px; height: 3px; overflow: hidden; background: var(--line); }
  em { display: block; height: 100%; background: var(--graph); transition: width .25s ease; }
}

.control-strip > .n-button { margin: auto var(--spacing-12) auto auto; }

.blueprint-bar {
  justify-content: space-between;
  gap: var(--spacing-24);
  margin-bottom: var(--spacing-12);
  padding: var(--spacing-13) var(--spacing-16);
  border: 1px solid rgba(181, 122, 78, .35);
  border-left: 4px solid var(--graph);
  background: linear-gradient(100deg, rgba(181, 122, 78, .1), rgba(181, 122, 78, .02));
}

.blueprint-copy {
  span { color: var(--graph); font-size: var(--font-size-8); font-weight: 800; letter-spacing: .18em; }
  strong { display: inline-block; margin-left: var(--spacing-8); font-size: var(--font-size-12); }
  p { margin: var(--spacing-4) 0 0; color: var(--muted); font-size: var(--font-size-10); }
}

.blueprint-action {
  flex: 0 0 auto;
  gap: var(--spacing-8);

  label { width: 180px; }
  label > span { display: block; margin-bottom: var(--spacing-3); color: var(--faint); font-size: var(--font-size-8); }
}

.period-workbench {
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--panel);
  overflow: hidden;

  > header {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    padding: var(--spacing-14) var(--spacing-18);
    border-bottom: 1px solid var(--line);
    background: repeating-linear-gradient(90deg, transparent 0 47px, rgba(181, 122, 78, .035) 47px 48px);

    h2 { margin: var(--spacing-2) 0 0; font-family: 'Songti SC', serif; font-size: var(--font-size-17); }
    p { margin: 0; color: var(--muted); font-size: var(--font-size-9); }
  }
}

.eyebrow { color: var(--graph); font-size: var(--font-size-8); font-weight: 800; letter-spacing: .16em; }

.period-list { padding: 0 var(--spacing-18); }

.period-row {
  display: grid;
  grid-template-columns: 52px minmax(0, 1fr) auto;
  gap: var(--spacing-14);
  min-height: 108px;
  border-bottom: 1px solid var(--line);
  transition: background .15s ease;

  &:last-child { border-bottom: 0; }
  &:hover { background: rgba(181, 122, 78, .035); }
  &.awaiting_review { background: rgba(181, 122, 78, .055); }
}

.rail {
  display: flex;
  flex-direction: column;
  align-items: center;

  span {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    margin-top: var(--spacing-16);
    border: 1px solid var(--line);
    border-radius: 50%;
    background: var(--panel);
    color: var(--graph);
    font-family: ui-monospace, SFMono-Regular, monospace;
    font-size: var(--font-size-9);
  }

  i { flex: 1; width: 1px; margin-top: var(--spacing-5); background: var(--line); }
}

.period-row:last-child .rail i { display: none; }

.period-main { min-width: 0; padding: var(--spacing-14) 0; }

.period-title {
  justify-content: space-between;
  gap: var(--spacing-12);

  > div { display: flex; align-items: center; gap: var(--spacing-8); }
  strong { font-size: var(--font-size-13); letter-spacing: .03em; }
  small { max-width: 52%; overflow: hidden; color: var(--muted); font-size: var(--font-size-9); text-overflow: ellipsis; white-space: nowrap; }
}

.period-proof {
  flex-wrap: wrap;
  gap: var(--spacing-12);
  margin-top: var(--spacing-9);

  span { display: flex; align-items: center; gap: var(--spacing-4); color: var(--faint); font-size: var(--font-size-8); }
  b { font-weight: 600; }
  code { max-width: 210px; overflow: hidden; color: var(--muted); font-size: var(--font-size-8); text-overflow: ellipsis; white-space: nowrap; }
}

.reuse-proof,
.failure-proof {
  margin-top: var(--spacing-7);
  font-size: var(--font-size-9);
}

.reuse-proof {
  color: #7f654c;
  code { margin-left: var(--spacing-5); }
  span { margin-left: var(--spacing-8); color: var(--graph); font-weight: 700; }
}

.failure-proof { color: var(--error-color, #b33a32); }

.period-action {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: stretch;
  gap: var(--spacing-6);
  min-width: 118px;
  padding: var(--spacing-14) 0;
}

@media (max-width: 900px) {
  .page-head, .blueprint-bar { align-items: flex-start; flex-direction: column; }
  .control-strip > .n-button { margin: var(--spacing-8) var(--spacing-12) var(--spacing-12); }
  .period-row { grid-template-columns: 38px minmax(0, 1fr); }
  .period-action { grid-column: 2; flex-direction: row; justify-content: flex-start; padding-top: 0; }
  .period-title { align-items: flex-start; flex-direction: column; }
  .period-title small { max-width: 100%; }
}
</style>
