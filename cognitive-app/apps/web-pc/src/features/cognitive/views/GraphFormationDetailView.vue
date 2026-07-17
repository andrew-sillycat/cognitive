<template>
  <section class="gf-detail-page">
    <!-- Header -->
    <div class="gf-header">
      <router-link :to="{ name: 'CognitiveKnowledgeIntoGraph' }" class="gf-back">← 返回知识入图</router-link>
      <h1 class="gf-title">{{ taskName }}</h1>
      <div class="gf-meta-strip">
        <span class="gf-meta-item"><b>类型</b> {{ targetTypeLabel }}</span>
        <span class="gf-meta-item"><b>数据源</b> {{ sourceCount }} 个</span>
        <span class="gf-meta-item"><b>绑定对象</b> {{ targetName }}</span>
        <span class="gf-meta-item"><b>触发</b> {{ triggerMode }}</span>
        <span :class="['gf-status-badge', taskStatus]">{{ taskStatus || '草稿' }}</span>
      </div>
    </div>

    <!-- Tabs -->
    <nav class="gf-tabs">
      <button
        :class="['gf-tab', { active: activeTab === 'pipeline' }]"
        @click="activeTab = 'pipeline'">
        数据链路
      </button>
      <button
        :class="['gf-tab', { active: activeTab === 'runs' }]"
        @click="activeTab = 'runs'">
        运行记录
      </button>
    </nav>

    <!-- Pipeline tab -->
    <div v-if="activeTab === 'pipeline'" class="gf-pipeline-layout">
      <OperatorPalette
        :installed-p2="graph.installedP2.value"
        @remove-p2="graph.removeP2()" />
      <div class="gf-canvas-area">
        <PipelineCanvas
          ref="canvasRef"
          :nodes="graph.nodes.value"
          :edges="graph.edges.value"
          :selected-node-id="graph.selectedNodeId.value"
          @select-node="onSelectNode"
          @start-drag="onStartDrag"
          @drag="onDrag"
          @end-drag="graph.endDrag()"
          @drop-p2="graph.installP2" />
        <div class="gf-toolbar">
          <NButton secondary size="small" @click="sourcePickerVisible = true">＋ 数据源</NButton>
          <NButton type="primary" size="small" disabled>确认运行</NButton>
          <NButton size="small" disabled>保存草稿</NButton>
        </div>
      </div>
    </div>

    <!-- Runs tab -->
    <div v-else-if="activeTab === 'runs'">
      <RunHistoryTable :runs-result="runsResult" @retry="loadRuns" />
    </div>

    <!-- Node config drawer -->
    <NodeConfigDrawer
      :node="graph.selectedNode.value"
      @close="graph.selectNode(null)"
      @remove-p2="graph.removeP2(); graph.selectNode(null)" />

    <!-- Source picker -->
    <SourcePickerModal
      :show="sourcePickerVisible"
      :canvas-source-ids="canvasSourceIds"
      @close="sourcePickerVisible = false"
      @confirm="onSourcesConfirmed" />
  </section>
</template>

<script setup lang="ts">
import { NButton } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { getGraphFormationConfig, getGraphFormationRuns, type GraphFormationRunsResponse, type OnboardedDataset } from '../api/graphFormation.api'
import { BackendStateEnum, type BackendResult } from '../types'
import { usePipelineGraph } from '../composables/usePipelineGraph'
import NodeConfigDrawer from '../components/graph-formation/NodeConfigDrawer.vue'
import OperatorPalette from '../components/graph-formation/OperatorPalette.vue'
import PipelineCanvas from '../components/graph-formation/PipelineCanvas.vue'
import RunHistoryTable from '../components/graph-formation/RunHistoryTable.vue'
import SourcePickerModal from '../components/graph-formation/SourcePickerModal.vue'

const route = useRoute()
const graph = usePipelineGraph()

const activeTab = ref<'pipeline' | 'runs'>('pipeline')
const sourcePickerVisible = ref(false)
const canvasRef = ref<InstanceType<typeof PipelineCanvas> | null>(null)

const isNewMode = computed(() => route.query.new === '1')
const taskId = computed(() => route.params.taskId as string)
const taskName = computed(() => (isNewMode.value ? (route.query.name as string) || '新入图任务' : configData.value?.name || taskId.value))
const targetName = computed(() => (isNewMode.value ? (route.query.target as string) || '--' : configData.value?.target || '--'))
const targetTypeLabel = computed(() => {
  const tt = isNewMode.value ? (route.query.targetType as string) : configData.value?.target_type
  return tt === 'relation' ? '关系' : '实体'
})
const sourceCount = computed(() => graph.nodes.value.filter(n => n.type === 'source').length)
const triggerMode = computed(() => configData.value?.trigger_mode || '手动')
const taskStatus = computed(() => (isNewMode.value ? '草稿' : configData.value?.status || ''))

const configData = ref<Awaited<ReturnType<typeof getGraphFormationConfig>>['data']>(null)
const runsResult = ref<BackendResult<GraphFormationRunsResponse>>({
  state: BackendStateEnum.Gap, data: null, message: 'GET /api/cognitive/graph-formation/tasks/{id}/runs 未实现'
})

const canvasSourceIds = computed(() => {
  const ids = new Set<string>()
  graph.nodes.value.filter(n => n.type === 'source').forEach(n => {
    const srcId = n.id.replace('source-', '')
    ids.add(srcId)
  })
  return ids
})

function onSelectNode(nodeId: string) {
  graph.selectNode(nodeId)
}

function onStartDrag(nodeId: string, clientX: number, clientY: number) {
  const svgEl = canvasRef.value?.svgRef
  if (!svgEl) return
  const rect = svgEl.getBoundingClientRect()
  graph.startDrag(nodeId, clientX, clientY, rect)
}

function onDrag(clientX: number, clientY: number) {
  const svgEl = canvasRef.value?.svgRef
  if (!svgEl) return
  const rect = svgEl.getBoundingClientRect()
  graph.onDrag(clientX, clientY, rect)
}

function onSourcesConfirmed(datasets: OnboardedDataset[]) {
  datasets.forEach(ds => {
    graph.addSource({ id: ds.id, name: ds.name, type: ds.type, row_count: ds.row_count })
  })
  sourcePickerVisible.value = false
}

async function loadConfig() {
  if (isNewMode.value) {
    const targetType = (route.query.targetType as string) === 'relation' ? 'relation' : 'entity'
    const target = (route.query.target as string) || '对象'
    graph.buildNewTaskGraph(targetType as 'entity' | 'relation', target)
    return
  }

  const result = await getGraphFormationConfig(taskId.value)
  if (result.state === BackendStateEnum.Ready && result.data) {
    configData.value = result.data
    graph.buildFromConfig(result.data)
  }
}

async function loadRuns() {
  if (isNewMode.value) {
    runsResult.value = { state: BackendStateEnum.Empty, data: null, message: '新任务暂无运行记录' }
    return
  }
  runsResult.value = { state: BackendStateEnum.Loading, data: null, message: '' }
  runsResult.value = await getGraphFormationRuns(taskId.value)
}

onMounted(() => {
  void loadConfig()
  void loadRuns()
})
</script>

<style lang="scss" scoped>
.gf-detail-page {
  padding: var(--spacing-24) var(--spacing-32) var(--spacing-64);
  color: var(--ink);
}

.gf-header {
  margin-bottom: 18px;
}

.gf-back {
  font-size: 11px;
  color: var(--graph);
  text-decoration: none;
  font-weight: 600;

  &:hover { text-decoration: underline; }
}

.gf-title {
  font-family: Georgia, serif;
  font-size: 24px;
  color: var(--ink);
  margin: 6px 0 8px;
}

.gf-meta-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  align-items: center;
  font-size: 11px;
  color: var(--muted);

  b {
    color: var(--faint);
    font-weight: 700;
    margin-right: 4px;
  }
}

.gf-status-badge {
  font-size: 10px;
  font-weight: 800;
  padding: 2px 8px;
  border-radius: 5px;
  background: rgba(181, 122, 78, 0.12);
  color: var(--graph);
}

.gf-tabs {
  display: flex;
  gap: 0;
  border-bottom: 2px solid var(--line);
  margin-bottom: 18px;
}

.gf-tab {
  padding: 9px 18px;
  font-size: 13px;
  font-weight: 700;
  color: var(--muted);
  border: none;
  background: none;
  border-bottom: 2px solid transparent;
  margin-bottom: -2px;
  cursor: pointer;
  transition: 0.12s;
  font-family: inherit;

  &:hover { color: var(--graph); }
  &.active { color: var(--graph); border-bottom-color: var(--graph); }
}

.gf-pipeline-layout {
  display: flex;
  gap: 14px;
  align-items: flex-start;
}

.gf-canvas-area {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.gf-toolbar {
  display: flex;
  gap: 8px;
  padding: 8px 0;
}

@media (max-width: 860px) {
  .gf-detail-page { padding: var(--spacing-16); }
  .gf-pipeline-layout { flex-direction: column; }
}
</style>
