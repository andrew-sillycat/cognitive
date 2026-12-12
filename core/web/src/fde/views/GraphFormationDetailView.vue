<template>
  <section class="gf-detail-page">
    <header class="gf-header">
      <div>
        <router-link :to="backRoute" class="gf-back">← {{ route.query.backfill ? '返回逐期批次' : '返回知识入图' }}</router-link>
        <div class="gf-title-line">
          <h1>{{ taskName }}</h1>
          <span :class="['revision-pill', { dirty: graph.dirty.value }]">
            {{ graph.dirty.value ? `草稿 · 基于 rev ${baseRevision}` : `${definition?.metadata.status || '草稿'} · rev ${baseRevision}` }}
          </span>
        </div>
        <div class="gf-meta-strip">
          <span><b>目标范围</b>{{ targetTypeLabel }}</span>
          <span><b>Pipeline</b>{{ profileLabel }}</span>
		  <span><b>目标 KOS</b>{{ targetDomainRef }}</span>
          <span><b>算子</b>{{ graph.nodes.value.length }}</span>
          <span><b>连线</b>{{ graph.edges.value.length }}</span>
          <span><b>模型版本</b>{{ definition?.spec.target.model_version || '当前快照' }}</span>
        </div>
      </div>
      <div class="gf-actions">
        <NButton :disabled="!graph.dirty.value || isNewMode" :loading="saving" secondary @click="saveDraft">保存草稿</NButton>
        <NButton :disabled="!definition || graph.dirty.value" :loading="validating" secondary @click="validateDraft">验证定义</NButton>
        <NButton :disabled="!canSample" :loading="sampling" secondary @click="runSample">样本试跑</NButton>
        <NButton :disabled="!canPublish" :loading="publishing" type="primary" @click="publishVersion">发布版本</NButton>
      </div>
    </header>

    <nav class="gf-tabs">
      <button :class="{ active: activeTab === 'pipeline' }" type="button" @click="activeTab = 'pipeline'">管线设计</button>
      <button :class="{ active: activeTab === 'samples' }" type="button" @click="activeTab = 'samples'">样本试跑</button>
      <button :class="{ active: activeTab === 'production' }" type="button" @click="activeTab = 'production'">正式运行</button>
      <button :class="{ active: activeTab === 'versions' }" type="button" @click="activeTab = 'versions'">版本</button>
    </nav>

    <section v-if="pipelineProfile === 'document' && designerState === ServiceStateEnum.Ready" class="provider-readiness">
      <div class="provider-readiness-head">
        <span>DOCUMENT RUNTIME</span>
        <strong>文档处理能力</strong>
        <small>能力状态来自当前后端进程，不是设计样例。</small>
      </div>
      <div class="provider-stage-list">
        <article v-for="stage in documentCapabilityStages" :key="stage.ref" :class="['provider-stage', stage.state]">
          <span class="provider-order">{{ stage.order }}</span>
          <div>
            <b>{{ stage.label }}</b>
            <code>{{ stage.ref }}</code>
            <p>{{ stage.note }}</p>
          </div>
          <i>{{ capabilityStateLabel(stage.state) }}</i>
        </article>
      </div>
    </section>

    <template v-if="activeTab === 'pipeline'">
      <ServiceGapState
        v-if="designerState !== ServiceStateEnum.Ready"
        :state="designerState"
        :message="designerMessage"
        @retry="loadDesigner" />
      <template v-else>
        <div class="gf-canvas-toolbar">
          <NButton size="small" secondary @click="paletteOpen = !paletteOpen">{{ paletteOpen ? '收起算子库' : '展开算子库' }}</NButton>
          <span>拖动布局 · 点击端口连接 · 选中连线后删除 · 点击节点编辑</span>
          <span class="toolbar-spacer" />
          <template v-if="selectedEdge">
            <span class="connection-state">已选中 {{ selectedEdge.from.node }} → {{ selectedEdge.to.node }}</span>
            <NButton size="tiny" type="error" secondary @click="removeEdge(selectedEdge.id)">删除连线</NButton>
          </template>
          <template v-else-if="graph.selectedNode.value">
            <span class="connection-state">{{ graph.selectedNode.value.label }} · 右侧编辑器已打开</span>
            <NButton size="tiny" secondary @click="duplicateNode(graph.selectedNode.value.id)">复制</NButton>
            <NPopconfirm @positive-click="removeNode(graph.selectedNode.value.id)">
              <template #trigger><NButton size="tiny" type="error" secondary>删除</NButton></template>
              删除节点时会一并移除相连的连线，确定继续？
            </NPopconfirm>
          </template>
          <span v-if="connectionSource" class="connection-state">正在连接 {{ connectionSource.node }}.{{ connectionSource.port }}</span>
          <NButton v-if="connectionSource" size="tiny" text @click="connectionSource = null">取消连接</NButton>
        </div>
        <div class="gf-pipeline-layout">
          <OperatorPalette
            v-if="paletteOpen"
            :operators="availableOperators"
            :availability="operatorAvailability"
            @add="operatorRef => addOperator(operatorRef)"
            @close="paletteOpen = false" />
          <div class="gf-canvas-area">
            <PipelineCanvas
              ref="canvasRef"
              :nodes="graph.nodes.value"
              :edges="graph.edges.value"
              :selected-node-id="graph.selectedNodeId.value"
              :selected-edge-id="graph.selectedEdgeId.value"
              :connection-source="connectionSource"
              @select-node="graph.selectNode"
              @select-edge="graph.selectEdge"
              @clear-selection="graph.clearSelection"
              @start-drag="onStartDrag"
              @drag="onDrag"
              @end-drag="graph.endDrag"
              @drop-operator="(operatorRef, x, y) => addOperator(operatorRef, { x, y })"
              @output-port="onOutputPort"
              @input-port="onInputPort"
              @cancel-connection="connectionSource = null" />
          </div>
          <NodeConfigDrawer
            :node="graph.selectedNode.value"
            @close="graph.selectNode(null)"
            @duplicate="duplicateNode"
            @remove="removeNode"
            @save="saveNodeConfig" />
        </div>

        <section v-if="validation" :class="['validation-panel', { valid: validation.valid }]">
          <div class="validation-head">
            <strong>{{ validation.valid ? 'Definition 验证通过' : `${validation.issues.length} 个问题阻止试跑或发布` }}</strong>
            <span>校验 Registry、端口类型、必填配置、DAG 与当前 KOS 快照。</span>
          </div>
          <div v-if="validation.issues.length" class="validation-issues">
            <article v-for="issue in validation.issues" :key="`${issue.code}-${issue.path}`">
              <code>{{ issue.code }}</code><b>{{ issue.message }}</b><span>{{ issue.path }}</span>
            </article>
          </div>
        </section>
      </template>
    </template>

    <RunHistoryTable v-else-if="activeTab === 'samples'" :runs-result="runsResult" @retry="loadRuns" />

    <ProductionRunTable
      v-else-if="activeTab === 'production'"
      :runs-result="productionRunsResult"
      :reviews="runReviews"
      @retry="loadProductionRuns"
      @load-review="loadRunReview"
      @decide="decideRunCandidate"
      @decide-batch="decideRunCandidates"
      @resume="resumeProductionRun" />

    <ServiceGapState
      v-else-if="versionsResult.state !== ServiceStateEnum.Ready"
      :state="versionsResult.state"
      :message="versionsResult.message"
      @retry="loadVersions" />
    <section v-else class="versions-panel">
      <div class="versions-head">
        <div><strong>不可变 PipelineVersion</strong><span>每个版本锁定 Definition、执行计划、算子契约与 SHA-256 摘要。</span></div>
        <b>{{ versionsResult.data?.total || 0 }} 个版本</b>
      </div>
      <div v-if="versionsResult.data?.items.length" class="version-list">
        <article v-for="version in versionPage.items" :key="version.id" class="version-card">
          <div class="version-revision"><small>VERSION</small><strong>rev {{ version.revision }}</strong></div>
          <div class="version-main">
            <b>{{ version.definition.metadata.name }}</b>
            <code>{{ version.id }}</code>
            <span>{{ version.plan.stages.length }} 个执行阶段 · {{ version.definition.spec.nodes.length }} 个算子 · {{ version.definition.spec.edges.length }} 条连线</span>
          </div>
          <div class="version-proof">
            <code :title="version.digest">{{ version.digest.slice(0, 24) }}…</code>
            <span>{{ version.published_by || '系统身份' }} · {{ version.published_at }}</span>
          </div>
          <div class="version-actions">
            <NButton size="small" secondary :loading="startingRevision === version.revision" @click="startProductionRun(version.revision)">运行至写闸</NButton>
          </div>
        </article>
      </div>
      <div v-else class="versions-empty">尚无已发布版本。保存并验证当前草稿后才能发布。</div>
      <ListPagination v-bind="versionPage.controls" label="管线版本分页" />
    </section>

  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { NButton, NPopconfirm, useMessage } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  getGraphFormationConfig,
  getGraphFormationRuns,
  getGraphFormationVersions,
  getOperatorRegistry,
  getPipelineProductionRuns,
  getPipelineRunReview,
  publishGraphFormationConfig,
  decidePipelineRunCandidate,
  decidePipelineRunCandidates,
  resumePipelineProductionRun,
  runGraphFormationSample,
  saveGraphFormationConfig,
  startPipelineProductionRun,
  validateGraphFormationConfig,
  type GraphFormationRunsResponse,
  type OperatorAvailabilityContract,
  type OperatorDescriptorContract,
  type PipelineDefinitionContract,
  type PipelineProductionRunsResponse,
  type PipelineRunReviewContract,
  type PipelineValidationContract,
  type PipelineVersionsResponse
} from '../api/graphFormation.api'
import ServiceGapState from '../components/ServiceGapState.vue'
import NodeConfigDrawer from '../components/graph-formation/NodeConfigDrawer.vue'
import OperatorPalette from '../components/graph-formation/OperatorPalette.vue'
import PipelineCanvas from '../components/graph-formation/PipelineCanvas.vue'
import ProductionRunTable from '../components/graph-formation/ProductionRunTable.vue'
import RunHistoryTable from '../components/graph-formation/RunHistoryTable.vue'
import { usePipelineGraph } from '../composables/usePipelineGraph'
import { ServiceStateEnum, type ServiceResult, type ServiceState } from '../types'

const route = useRoute()
const message = useMessage()
const graph = usePipelineGraph()

type DetailTab = 'pipeline' | 'samples' | 'production' | 'versions'
const detailTabs: DetailTab[] = ['pipeline', 'samples', 'production', 'versions']
const routeTab = () => detailTabs.includes(route.query.tab as DetailTab) ? route.query.tab as DetailTab : 'pipeline'
const activeTab = ref<DetailTab>(routeTab())
const paletteOpen = ref(true)
const canvasRef = ref<InstanceType<typeof PipelineCanvas> | null>(null)
const operators = ref<OperatorDescriptorContract[]>([])
const operatorAvailability = ref<Record<string, OperatorAvailabilityContract>>({})
const definition = ref<PipelineDefinitionContract | null>(null)
const validation = ref<PipelineValidationContract | null>(null)
const connectionSource = ref<{ node: string; port: string } | null>(null)
const saving = ref(false)
const validating = ref(false)
const sampling = ref(false)
const publishing = ref(false)
const startingRevision = ref<number | null>(null)
const designerState = ref<ServiceState>(ServiceStateEnum.Loading)
const designerMessage = ref('正在加载 Operator Registry 与 PipelineDefinition')

const isNewMode = computed(() => route.query.new === '1')
const taskId = computed(() => route.params.taskId as string)
const backRoute = computed(() => route.query.backfill
  ? { name: 'CognitivePipelineBackfillDetail', params: { backfillId: String(route.query.backfill) } }
  : { name: 'CognitiveKnowledgeIntoGraph' })
const taskName = computed(() => definition.value?.metadata.name || (route.query.name as string) || taskId.value)
const baseRevision = computed(() => definition.value?.metadata.revision ?? 0)
const definitionTargets = computed(() => definition.value?.spec.targets?.length ? definition.value.spec.targets : definition.value ? [definition.value.spec.target] : [])
const supportingTargets = computed(() => definition.value?.spec.supporting_targets ?? [])
const targetDomainRef = computed(() => {
	const target = definitionTargets.value[0]
	if (!target) return '未配置'
	const release = [target.domain, target.model_version].filter(Boolean).join('@')
	const refs = definitionTargets.value.map(item => item.ref).filter(Boolean)
	const scope = refs.length > 2 ? `${refs.slice(0, 2).join('、')} 等 ${refs.length} 项` : refs.join('、')
	const supporting = supportingTargets.value.length ? ` · 自动支撑 ${supportingTargets.value.length} 项` : ''
	return `${release || '当前快照'} · ${scope || '未选择对象/关系'}${supporting}`
})
const targetTypeLabel = computed(() => {
  const targets = definitionTargets.value
  if (!targets.length) return '未配置'
  const label = targets[0]?.kind === 'relation' ? '关系' : '对象'
  return `${label} · ${targets.length}`
})
const pipelineProfile = computed<'structured' | 'document'>(() => definition.value?.spec.profile === 'document' ? 'document' : 'structured')
const profileLabel = computed(() => pipelineProfile.value === 'document' ? '文档知识' : '结构化数据')
const availableOperators = computed(() => operators.value.filter(operator => !operator.profiles?.length || operator.profiles.includes(pipelineProfile.value)))
const documentCapabilityStages = computed(() => [
  capabilityStage('01', '文档解析', 'document.parse@1'),
  capabilityStage('02', '版面 OCR', 'document.ocr@1'),
  capabilityStage('03', '对象抽取', 'document.extract@1')
])
const selectedEdge = computed(() => graph.edges.value.find(edge => edge.id === graph.selectedEdgeId.value) ?? null)

watch(() => route.query.tab, () => {
  activeTab.value = routeTab()
})
const canSample = computed(() => Boolean(definition.value && validation.value?.valid && !graph.dirty.value && !isNewMode.value))
const hasSuccessfulSampleForRevision = computed(() => Boolean(
  definition.value
  && runsResult.value.data?.items.some(run => run.revision === definition.value?.metadata.revision && run.result.status === 'success')
))
const canPublish = computed(() => Boolean(
  definition.value
  && validation.value?.valid
  && !graph.dirty.value
  && hasSuccessfulSampleForRevision.value
  && definition.value.metadata.status !== 'published'
  && !isNewMode.value
))

const runsResult = ref<ServiceResult<GraphFormationRunsResponse>>({ state: ServiceStateEnum.Loading, data: null, message: '' })
const versionsResult = ref<ServiceResult<PipelineVersionsResponse>>({ state: ServiceStateEnum.Loading, data: null, message: '' })
const versionPage = useLocalList(() => versionsResult.value.data?.items ?? [], () => taskId.value)
const productionRunsResult = ref<ServiceResult<PipelineProductionRunsResponse>>({ state: ServiceStateEnum.Loading, data: null, message: '' })
const runReviews = ref<Record<string, ServiceResult<PipelineRunReviewContract>>>({})
let productionPoller: ReturnType<typeof setInterval> | null = null

function findOperator(operatorRef: string) {
  return operators.value.find(operator => operator.ref === operatorRef)
}

function capabilityStage(order: string, label: string, ref: string) {
  const availability = operatorAvailability.value[ref]
  return {
    order,
    label,
    ref,
    state: availability?.state ?? 'unavailable',
    note: availability?.note || '当前运行环境没有返回该能力的装配状态。'
  }
}

function capabilityStateLabel(state: OperatorAvailabilityContract['state']) {
  return ({ ready: '已装配', conditional: '按条件', unavailable: '未装配' })[state]
}

function addOperator(operatorRef: string, position?: { x: number; y: number }) {
	if (operatorAvailability.value[operatorRef]?.state === 'unavailable') {
		message.warning(operatorAvailability.value[operatorRef]?.note || '当前环境没有装配这个算子的运行能力')
		return
	}
  const operator = findOperator(operatorRef)
  if (!operator) {
    message.error(`Registry 中不存在 ${operatorRef}`)
    return
  }
  graph.addOperator(operator, position)
  validation.value = null
}

function onStartDrag(nodeId: string, clientX: number, clientY: number) {
  const svg = canvasRef.value?.svgRef
  if (!svg) return
  graph.startDrag(nodeId, clientX, clientY, svg.getBoundingClientRect())
}

function onDrag(clientX: number, clientY: number) {
  const svg = canvasRef.value?.svgRef
  if (!svg) return
  graph.onDrag(clientX, clientY, svg.getBoundingClientRect())
}

function onOutputPort(node: string, port: string) {
  connectionSource.value = { node, port }
}

function onInputPort(node: string, port: string) {
  if (!connectionSource.value) {
    message.info('请先点击上游算子的输出端口')
    return
  }
  const result = graph.connect(connectionSource.value.node, connectionSource.value.port, node, port)
  result.ok ? message.success(result.message) : message.warning(result.message)
  if (result.ok) {
    connectionSource.value = null
    validation.value = null
  }
}

function removeEdge(edgeId: string) {
  graph.removeEdge(edgeId)
  validation.value = null
  message.info('连线已删除，保存前可继续调整')
}

function duplicateNode(nodeId: string) {
  const duplicate = graph.duplicateNode(nodeId)
  if (!duplicate) return
  validation.value = null
  message.success(`已复制“${duplicate.label}”，请按当前节点用途调整配置和连线`)
}

function onDesignerKeydown(event: KeyboardEvent) {
  const target = event.target as HTMLElement | null
  if (target?.closest('input, textarea, select, [contenteditable="true"], .node-inspector')) return
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'd' && graph.selectedNodeId.value) {
    event.preventDefault()
    duplicateNode(graph.selectedNodeId.value)
    return
  }
  if (event.key !== 'Delete' && event.key !== 'Backspace') return
  if (graph.selectedEdgeId.value) {
    event.preventDefault()
    removeEdge(graph.selectedEdgeId.value)
    return
  }
  if (graph.selectedNodeId.value) {
    event.preventDefault()
    removeNode(graph.selectedNodeId.value)
  }
}

function removeNode(nodeId: string) {
  graph.removeNode(nodeId)
  connectionSource.value = null
  validation.value = null
  message.info('节点及其连线已从当前草稿删除')
}

function saveNodeConfig(nodeId: string, config: Record<string, unknown>) {
  graph.updateNodeConfig(nodeId, config)
  validation.value = null
  message.success('节点配置已写入当前草稿')
}

async function saveDraft() {
  if (!definition.value || isNewMode.value) return
  saving.value = true
  const current = graph.toDefinition(definition.value)
  const result = await saveGraphFormationConfig(taskId.value, current, definition.value.metadata.revision)
  saving.value = false
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '保存失败')
    return
  }
  definition.value = result.data.definition
  validation.value = result.data.validation
  graph.markSaved(result.data.definition, operators.value)
  message.success(`草稿已保存为 revision ${result.data.definition.metadata.revision}`)
}

async function validateDraft() {
  if (!definition.value) return
  validating.value = true
  const current = graph.toDefinition(definition.value)
  const result = await validateGraphFormationConfig(taskId.value, current)
  validating.value = false
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '验证失败')
    return
  }
  validation.value = result.data
  result.data.valid ? message.success('当前 Definition 验证通过') : message.warning(`仍有 ${result.data.issues.length} 个问题`)
}

async function publishVersion() {
  if (!definition.value || !canPublish.value) return
  publishing.value = true
  const result = await publishGraphFormationConfig(taskId.value, definition.value.metadata.revision)
  publishing.value = false
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '发布失败')
    return
  }
  validation.value = result.data.validation
  if (!result.data.version) {
    message.warning(`发布门禁未通过：${result.data.validation.issues.length} 个问题`)
    return
  }
  definition.value = result.data.definition
  graph.markSaved(result.data.definition, operators.value)
  message.success(`PipelineVersion rev ${result.data.version.revision} 已发布`)
  await loadVersions()
}

async function runSample() {
  if (!definition.value || !canSample.value) return
  sampling.value = true
  const result = await runGraphFormationSample(taskId.value, definition.value.metadata.revision, 50)
  sampling.value = false
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '样本试跑失败')
    return
  }
  validation.value = result.data.validation
  if (!result.data.run) {
    message.warning(`样本试跑门禁未通过：${result.data.validation.issues.length} 个问题`)
    return
  }
  await loadRuns()
  activeTab.value = 'samples'
  result.data.run.result.status === 'success'
    ? message.success(`rev ${result.data.run.revision} 样本试跑成功`)
    : message.warning(`试跑已保留 ${result.data.run.result.nodes.filter(node => node.status === 'success').length} 个前序节点结果；${result.data.run.result.issues[0] || '后续节点未完成'}`)
}

async function startProductionRun(revision: number) {
  startingRevision.value = revision
  const result = await startPipelineProductionRun(taskId.value, revision)
  startingRevision.value = null
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '启动正式运行失败')
    return
  }
  message.success(`正式运行已创建：rev ${revision}`)
  activeTab.value = 'production'
  await loadProductionRuns()
}

async function resumeProductionRun(runId: string, approveWrite: boolean) {
  const result = await resumePipelineProductionRun(taskId.value, runId, approveWrite)
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '恢复正式运行失败')
    return
  }
  approveWrite ? message.success('写入授权已绑定当前版本，正从写闸继续') : message.success('正从最后 Checkpoint 重试')
  if (approveWrite) delete runReviews.value[runId]
  await loadProductionRuns()
}

async function loadRunReview(runId: string) {
  runReviews.value[runId] = { state: ServiceStateEnum.Loading, data: null, message: '' }
  runReviews.value[runId] = await getPipelineRunReview(taskId.value, runId)
}

async function decideRunCandidate(runId: string, candidateId: string, verdict: 'confirmed' | 'rejected') {
  const result = await decidePipelineRunCandidate(taskId.value, runId, candidateId, verdict)
  runReviews.value[runId] = result
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '候选裁决失败')
    return
  }
  message.success(verdict === 'confirmed' ? '候选已确认，将进入本次写入选择' : '候选已驳回，不会写入本体事实层')
}

async function decideRunCandidates(runId: string, candidateIds: string[], verdict: 'confirmed' | 'rejected') {
  const reason = verdict === 'confirmed' ? '批量核对通过' : '批量排除，不进入本次写入选择'
  const result = await decidePipelineRunCandidates(taskId.value, runId, candidateIds.map(candidateId => ({ candidate_id: candidateId, verdict, reason })))
  runReviews.value[runId] = result
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '批量裁决失败')
    return
  }
  message.success(`已${verdict === 'confirmed' ? '确认' : '驳回'} ${candidateIds.length} 条候选`)
}

async function loadDesigner() {
  designerState.value = ServiceStateEnum.Loading
  const registryResult = await getOperatorRegistry()
  if (registryResult.state !== ServiceStateEnum.Ready || !registryResult.data) {
    designerState.value = registryResult.state
    designerMessage.value = registryResult.message || 'Operator Registry 不可用'
    return
  }
  operators.value = registryResult.data.items
  operatorAvailability.value = registryResult.data.availability ?? {}

  if (isNewMode.value) {
    const targetKind = route.query.targetType === 'relation' ? 'relation' : 'entity'
    const profile = route.query.profile === 'document' ? 'document' : 'structured'
    definition.value = graph.createBlankDefinition(targetKind, (route.query.target as string) || '', profile)
    graph.buildFromDefinition(definition.value, operators.value)
    designerState.value = ServiceStateEnum.Ready
    designerMessage.value = ''
    return
  }

  const definitionResult = await getGraphFormationConfig(taskId.value)
  if (definitionResult.state !== ServiceStateEnum.Ready || !definitionResult.data) {
    designerState.value = definitionResult.state
    designerMessage.value = definitionResult.message || 'PipelineDefinition 不可用'
    return
  }
  definition.value = definitionResult.data
  graph.buildFromDefinition(definitionResult.data, operators.value)
  designerState.value = ServiceStateEnum.Ready
  designerMessage.value = ''
}

async function loadRuns() {
  if (isNewMode.value) {
    runsResult.value = { state: ServiceStateEnum.Ready, data: { items: [], total: 0 }, message: '' }
    return
  }
  runsResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  runsResult.value = await getGraphFormationRuns(taskId.value)
}

async function loadVersions() {
  if (isNewMode.value) {
    versionsResult.value = { state: ServiceStateEnum.Ready, data: { items: [], total: 0 }, message: '' }
    return
  }
  versionsResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  versionsResult.value = await getGraphFormationVersions(taskId.value)
}

async function loadProductionRuns() {
  if (isNewMode.value) {
    productionRunsResult.value = { state: ServiceStateEnum.Ready, data: { items: [], total: 0 }, message: '' }
    stopProductionPolling()
    return
  }
  productionRunsResult.value = await getPipelineProductionRuns(taskId.value)
  const active = productionRunsResult.value.data?.items.some(run => run.status === 'pending' || run.status === 'running')
  if (active && !productionPoller) productionPoller = setInterval(() => void loadProductionRuns(), 1000)
  if (!active) stopProductionPolling()
}

function stopProductionPolling() {
  if (!productionPoller) return
  clearInterval(productionPoller)
  productionPoller = null
}

onMounted(() => {
  window.addEventListener('keydown', onDesignerKeydown)
  void loadDesigner()
  void loadRuns()
  void loadVersions()
  void loadProductionRuns()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onDesignerKeydown)
  stopProductionPolling()
})
</script>

<style lang="scss" scoped>
.gf-detail-page { padding: 22px 26px 56px; color: var(--ink); }
.gf-header { display: flex; align-items: flex-end; justify-content: space-between; gap: 20px; margin-bottom: 16px; }
.gf-back { color: var(--graph); font-size: 10px; font-weight: 700; text-decoration: none; }
.gf-title-line { display: flex; align-items: center; gap: 10px; margin-top: 5px; }
.gf-title-line h1 { margin: 0; color: var(--ink); font-family: system-ui, sans-serif; font-size: 22px; }
.revision-pill { border-radius: 5px; padding: 3px 7px; background: rgba(75, 122, 92, 0.12); color: var(--good); font-size: 9px; font-weight: 800; }
.revision-pill.dirty { background: rgba(181, 122, 78, 0.13); color: var(--graph); }
.gf-meta-strip { display: flex; flex-wrap: wrap; gap: 14px; margin-top: 8px; color: var(--muted); font-size: 10px; }
.gf-meta-strip b { margin-right: 5px; color: var(--faint); }
.gf-actions { display: flex; gap: 7px; }

.gf-tabs { display: flex; border-bottom: 1px solid var(--line); margin-bottom: 10px; }
.gf-tabs button { border: 0; border-bottom: 2px solid transparent; padding: 9px 15px; background: none; color: var(--muted); font: inherit; font-size: 11px; font-weight: 750; cursor: pointer; }
.gf-tabs button.active { border-bottom-color: var(--graph); color: var(--graph); }

.provider-readiness {
  display: grid;
  grid-template-columns: 178px minmax(0, 1fr);
  gap: 12px;
  margin: 0 0 12px;
  border: 1px solid var(--line);
  border-radius: 11px;
  padding: 11px;
  background:
    linear-gradient(90deg, rgba(181, 122, 78, 0.055), transparent 28%),
    var(--panel);
}
.provider-readiness-head { display: flex; flex-direction: column; justify-content: center; gap: 3px; padding: 2px 7px; }
.provider-readiness-head > span { color: var(--graph); font-size: 7px; font-weight: 900; letter-spacing: .14em; }
.provider-readiness-head strong { font-family: system-ui, sans-serif; font-size: 14px; }
.provider-readiness-head small { color: var(--faint); font-size: 8px; line-height: 1.45; }
.provider-stage-list { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 7px; }
.provider-stage {
  display: grid;
  grid-template-columns: 25px minmax(0, 1fr) auto;
  gap: 8px;
  align-items: start;
  min-width: 0;
  border: 1px solid var(--line-soft);
  border-radius: 8px;
  padding: 8px;
  background: #fbfaf7;
}
.provider-stage.ready { border-color: rgba(75, 122, 92, .27); }
.provider-stage.unavailable { border-color: rgba(199, 107, 91, .3); background: rgba(199, 107, 91, .035); }
.provider-order { display: grid; width: 25px; height: 25px; place-items: center; border-radius: 6px; background: var(--line-soft); color: var(--faint); font: 800 8px/1 'SF Mono', Menlo, monospace; }
.provider-stage > div { min-width: 0; }
.provider-stage b { display: block; font-size: 10px; }
.provider-stage code { display: block; overflow: hidden; margin-top: 2px; color: var(--faint); font-size: 7px; text-overflow: ellipsis; white-space: nowrap; }
.provider-stage p { display: -webkit-box; overflow: hidden; margin: 4px 0 0; color: var(--muted); font-size: 8px; line-height: 1.4; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.provider-stage i { border-radius: 4px; padding: 2px 5px; background: rgba(75, 122, 92, .11); color: var(--good); font-size: 7px; font-style: normal; font-weight: 800; white-space: nowrap; }
.provider-stage.conditional i { background: rgba(174, 116, 50, .11); color: #9a672e; }
.provider-stage.unavailable i { background: rgba(199, 107, 91, .11); color: var(--danger); }

.gf-canvas-toolbar { display: flex; min-height: 38px; align-items: center; gap: 9px; margin-bottom: 8px; color: var(--faint); font-size: 9px; }
.toolbar-spacer { flex: 1; }
.connection-state { color: var(--graph); font-weight: 700; }
.gf-pipeline-layout { display: flex; align-items: stretch; gap: 10px; }
.gf-canvas-area { min-width: 0; flex: 1; overflow: auto; }

.validation-panel { margin-top: 12px; border: 1px solid rgba(199, 107, 91, 0.34); border-radius: 10px; background: rgba(199, 107, 91, 0.04); overflow: hidden; }
.validation-panel.valid { border-color: rgba(75, 122, 92, 0.32); background: rgba(75, 122, 92, 0.04); }
.validation-head { display: flex; align-items: baseline; gap: 10px; padding: 11px 13px; }
.validation-head strong { color: var(--ink); font-size: 11px; }
.validation-head span { color: var(--faint); font-size: 9px; }
.validation-issues { border-top: 1px solid var(--line); }
.validation-issues article { display: grid; grid-template-columns: 190px minmax(0, 1fr) 260px; gap: 10px; padding: 8px 12px; border-top: 1px solid var(--line-soft); font-size: 9px; }
.validation-issues article:first-child { border-top: 0; }
.validation-issues code { color: var(--danger); }
.validation-issues b { color: var(--ink); }
.validation-issues span { color: var(--faint); font-family: 'SF Mono', Menlo, monospace; }

.versions-panel { border: 1px solid var(--line); border-radius: 11px; background: var(--panel); overflow: hidden; }
.versions-head { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 15px 17px; border-bottom: 1px solid var(--line); background: #FFFFFF; }
.versions-head > div { display: flex; flex-direction: column; gap: 3px; }
.versions-head strong { color: var(--ink); font-family: system-ui, sans-serif; font-size: 15px; }
.versions-head span { color: var(--faint); font-size: 9px; }
.versions-head > b { color: var(--graph); font-size: 10px; }
.version-list { display: flex; flex-direction: column; }
.version-card { display: grid; grid-template-columns: 92px minmax(0, 1fr) 280px 110px; gap: 14px; align-items: center; padding: 14px 17px; border-top: 1px solid var(--line-soft); }
.version-card:first-child { border-top: 0; }
.version-revision { display: flex; flex-direction: column; gap: 2px; }
.version-revision small { color: var(--faint); font-size: 7px; font-weight: 800; letter-spacing: 0.12em; }
.version-revision strong { color: var(--graph); font-family: system-ui, sans-serif; font-size: 18px; }
.version-main, .version-proof { display: flex; min-width: 0; flex-direction: column; gap: 4px; }
.version-main b { color: var(--ink); font-size: 11px; }
.version-main code, .version-proof code { overflow: hidden; color: var(--faint); font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
.version-main span, .version-proof span { color: var(--muted); font-size: 9px; }
.version-proof { text-align: right; }
.version-proof code { color: var(--good); }
.version-actions { display: flex; justify-content: flex-end; }
.versions-empty { padding: 54px 18px; color: var(--faint); font-size: 10px; text-align: center; }

@media (max-width: 900px) {
  .gf-detail-page { padding: 16px; }
  .gf-header { align-items: flex-start; flex-direction: column; }
  .gf-pipeline-layout { flex-direction: column; }
  .provider-readiness { grid-template-columns: 1fr; }
  .provider-stage-list { grid-template-columns: 1fr; }
  :deep(.node-inspector) { width: 100%; max-height: 620px; flex-basis: auto; }
  .validation-issues article { grid-template-columns: 1fr; }
  .version-card { grid-template-columns: 70px minmax(0, 1fr); }
  .version-proof { grid-column: 2; text-align: left; }
  .version-actions { grid-column: 2; justify-content: flex-start; }
}
</style>
