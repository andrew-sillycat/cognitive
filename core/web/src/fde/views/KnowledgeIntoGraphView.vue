<template>
  <section class="kig-page">
    <nav class="ont-tabs">
      <router-link :to="{ name: 'CognitiveKnowledgePipeline' }" class="ont-tab">总览</router-link>
      <span class="ont-tab active">知识入图</span>
      <router-link :to="{ name: 'CognitiveInstanceGraph' }" class="ont-tab">知识图谱 ↗</router-link>
    </nav>

    <CognitivePageHeader
      :title="t('cognitive.nav.knowledgeIntoGraph')"
      subtitle="把 OBS 文件变成 L1 图事实：内容只能映射到已声明对象/属性/关系，未命中进候审区。" />

    <div class="principle">
      <span class="principle-icon" aria-hidden="true">⚖</span>
      <div>
        <b>元模型即入图之法。</b>
        <span>不自动建类型、不裸写；每条事实必须回链 source_path + line_range。</span>
      </div>
    </div>

    <div class="toolbar">
      <div class="toolbar-meta">入图任务由后端 `GET /api/ingest/tasks` 供给。</div>
      <div class="toolbar-actions">
        <NButton secondary @click="openBackfillCreate">＋ 历史逐期回填</NButton>
        <NButton secondary @click="openCreate('simple')">＋ 简单入图</NButton>
        <NButton type="primary" @click="openCreate('modeling')">＋ 基于对象建模入图</NButton>
      </div>
    </div>

    <section class="backfill-board">
      <header class="backfill-board-head">
        <div>
          <span class="section-kicker">HISTORICAL LOOP</span>
          <h2>历史逐期回填</h2>
          <p>每一期都是独立 Pipeline；按期间升序推进，遇到样例发布、候选审核或失败即停。</p>
        </div>
        <NButton quaternary size="small" @click="loadBackfills">刷新批次</NButton>
      </header>
      <ServiceGapState
        v-if="backfillsResult.state !== ServiceStateEnum.Ready"
        :state="backfillsResult.state"
        :message="backfillsResult.message || '/api/ingest/backfills 未实现'"
        @retry="loadBackfills" />
      <NEmpty v-else-if="!backfillsResult.data?.items.length" size="small" description="暂无历史回填批次；创建后会在这里按期次推进" />
      <div v-else class="backfill-list">
        <article v-for="backfill in backfillPage.items" :key="backfill.id" class="backfill-card">
          <div class="backfill-summary">
            <div>
              <div class="backfill-title-row">
                <strong>{{ backfill.name }}</strong>
                <span :class="['backfill-status', backfill.status]">{{ backfillStatusLabel(backfill.status) }}</span>
              </div>
              <small>{{ backfill.ontology_domain }}@{{ backfill.ontology_version }} · {{ backfill.policy.ordering }} · 单期门禁</small>
            </div>
            <div class="backfill-progress-copy">
              <b>{{ completedBackfillItems(backfill) }}/{{ backfill.items.length }}</b>
              <span>期次完成</span>
            </div>
          </div>
          <div class="period-track" role="list" :aria-label="`${backfill.name} 期次`">
            <button
              v-for="item in backfill.items"
              :key="item.id"
              :class="['period-node', item.state]"
              type="button"
              role="listitem"
              :title="item.failure || item.source_path"
              @click="item.task_id && openBackfillTask(item.task_id, backfill.id, item.state === 'awaiting_review' ? 'production' : 'pipeline')">
              <span>{{ item.sequence.toString().padStart(2, '0') }}</span>
              <b>{{ item.period_code }}</b>
              <small>{{ backfillItemStateLabel(item.state) }}</small>
            </button>
          </div>
          <footer class="backfill-footer">
            <div class="backfill-footer-copy">
              <span>下一动作</span>
              <b>{{ backfillActionLabel(backfill.next_action) }}</b>
            </div>
            <div class="backfill-footer-actions">
              <NButton size="small" quaternary @click="openBackfillDetail(backfill.id)">批次详情</NButton>
              <NButton
                v-if="backfill.status === 'pipeline_design' || backfill.status === 'awaiting_review'"
                size="small"
                type="primary"
                @click="openCurrentBackfillTask(backfill)">
                {{ backfill.status === 'pipeline_design' ? '打开当前管线' : '打开当前审核' }}
              </NButton>
              <NButton
                v-else-if="backfill.status === 'failed'"
                size="small"
                type="error"
                :loading="advancingBackfillId === backfill.id"
                @click="retryBackfill(backfill)">
                重试失败期次
              </NButton>
              <NButton
                v-else-if="backfill.status !== 'completed' && backfill.status !== 'cancelled'"
                size="small"
                type="primary"
                :loading="advancingBackfillId === backfill.id"
                :disabled="backfill.status === 'running'"
                @click="advanceBackfill(backfill.id)">
                推进下一期
              </NButton>
            </div>
          </footer>
        </article>
      </div>
      <ListPagination v-bind="backfillPage.controls" label="历史回填批次分页" />
    </section>

    <ServiceGapState
      v-if="tasksResult.state !== ServiceStateEnum.Ready"
      :state="tasksResult.state"
      :message="tasksResult.message || '/api/ingest/tasks 未实现'"
      @retry="loadTasks" />
    <NEmpty v-else-if="!tasksResult.data?.items.length" description="暂无入图任务" />
    <div v-else class="task-grid">
      <article v-for="task in taskPage.items" :key="task.id" class="task-card" @click="selectTask(task.id)">
        <div class="task-head">
          <div>
            <div class="task-name">{{ task.name }}</div>
            <div class="task-path">{{ task.source_path }}</div>
          </div>
          <span :class="['status-badge', task.status]">{{ task.status }}</span>
        </div>
        <div class="task-progress">
          <span v-for="i in 6" :key="i" :class="['progress-dot', { done: i <= completedStageCount(task) }]" />
          <span>{{ task.current_step }}</span>
        </div>
        <div class="task-meta">
          <span>{{ task.mode }}</span>
		  <span>{{ task.ontology_domain || '未标注领域' }}@{{ task.ontology_version || 'legacy' }}</span>
          <span>{{ task.owner }}</span>
          <span>{{ task.created_at }}</span>
        </div>
      </article>
    </div>
    <ListPagination v-bind="taskPage.controls" label="入图任务分页" />

    <section class="pipeline-panel">
      <div class="pipeline-head">
        <h2>S0–S5 入图流水线</h2>
        <span>目标范围 → 解析 → 结构抽取 → 实体/关系识别 → 映射预览 → 确认入图</span>
      </div>
      <ServiceGapState
        v-if="detailResult.state !== ServiceStateEnum.Ready"
        :state="detailResult.state"
        :message="detailResult.message || '请选择一个后端任务查看流水线详情'"
        @retry="selectedTaskId && loadTask(selectedTaskId)" />
      <div v-else-if="detailResult.data" class="step-row">
        <span>S0 目标范围</span>
        <span>S1 解析</span>
        <span>S2 结构抽取</span>
        <span>S3 识别</span>
        <span>S4 映射预览</span>
        <span>S5 确认入图</span>
      </div>
    </section>

    <NDrawer v-model:show="createVisible" width="min(980px, 92vw)" placement="right">
      <NDrawerContent :title="createMode === 'simple' ? '简单入图' : '基于对象建模入图'" closable>
        <div class="create-layout">
          <section class="create-card">
            <div class="create-head">
              <strong>① 源文件 [料]</strong>
              <span>GET /api/ingest/inbox-files</span>
            </div>
            <ServiceGapState
              v-if="inboxResult.state !== ServiceStateEnum.Ready"
              :state="inboxResult.state"
              :message="inboxResult.message || '/api/ingest/inbox-files 未实现'"
              @retry="loadInbox" />
            <NEmpty v-else-if="!inboxResult.data?.inbox_files.length" description="暂无可读源文件" />
            <div v-else class="inbox-files">
              <button
                v-for="file in inboxResult.data.inbox_files"
                :key="file.path"
                :class="['inbox-file', { selected: selectedSourcePath === file.path }]"
                :disabled="!file.readable"
                type="button"
                @click="selectSource(file.path, file.name)">
                <span class="file-type">{{ file.type || 'FILE' }}</span>
                <span class="file-main"><b>{{ file.name }}</b><small>{{ formatBytes(file.size) }} · {{ file.mtime || '时间未知' }}</small></span>
                <span>{{ selectedSourcePath === file.path ? '已选择' : file.readable ? '选择' : '不可读' }}</span>
              </button>
              <label class="task-name-field">
                <span>管线名称</span>
                <NInput v-model:value="createName" size="small" placeholder="为这次知识加工命名" />
              </label>
            </div>
          </section>

          <section class="create-card">
            <div class="create-head">
              <strong>② 入图之法 [法]</strong>
			  <span>{{ createMode === 'simple' ? (ontologySnapshot ? `${ontologySnapshot.domain}@${ontologySnapshot.version}` : 'active 本体对象/关系') : '候选对象模型' }}</span>
            </div>
            <template v-if="createMode === 'simple'">
              <ServiceGapState
                v-if="ontologyTypesResult.state !== ServiceStateEnum.Ready || ontologyRelationsResult.state !== ServiceStateEnum.Ready"
                :state="ontologyTypesResult.state !== ServiceStateEnum.Ready ? ontologyTypesResult.state : ontologyRelationsResult.state"
                :message="ontologyTypesResult.message || ontologyRelationsResult.message || 'active 本体对象/关系接口未实现'"
                @retry="loadOntology" />
              <template v-else>
				<NAlert v-if="!ontologySnapshot" type="error" :show-icon="false">对象与关系目录不是同一个 KOS 快照，请刷新后重新选择。</NAlert>
                <div class="target-controls">
                  <div class="target-kind-switch">
                    <button :class="{ active: targetKind === 'entity' }" type="button" @click="switchTargetKind('entity')">对象（{{ ontologyTypesResult.data?.items.length ?? 0 }}）</button>
                    <button :class="{ active: targetKind === 'relation' }" type="button" @click="switchTargetKind('relation')">关系（{{ ontologyRelationsResult.data?.items.length ?? 0 }}）</button>
                  </div>
                  <NInput v-model:value="targetKeyword" size="small" clearable placeholder="搜索对象名称或 Schema ID" />
                </div>
                <div class="target-scope-note">
                  <span>同类目标可多选；画布会为每个目标生成独立节点。</span>
                  <b>已选 {{ selectedTargets.length }} / {{ maxTargets }}</b>
                </div>
                <div v-if="selectedTargetItems.length" class="selected-targets" aria-label="已选 KOS 目标">
                  <button v-for="target in selectedTargetItems" :key="target.key" type="button" @click="toggleTarget(target.key)">
                    <span>{{ target.label }}</span><code>{{ target.key }}</code><i>×</i>
                  </button>
                </div>
                <div class="target-list">
                  <button
                    v-for="target in availableTargets"
                    :key="target.key"
                    :class="['target-option', { selected: selectedTargets.includes(target.key) }]"
                    type="button"
                    @click="toggleTarget(target.key)">
                    <span><b>{{ target.label }}</b><code>{{ target.key }}</code></span>
                    <small>{{ 'properties' in target ? `${target.properties.length} 个属性` : `${target.from_type} → ${target.to_type}` }}<i>{{ selectedTargets.includes(target.key) ? '已选' : '选择' }}</i></small>
                  </button>
                  <NEmpty v-if="!availableTargets.length" :description="targetKeyword ? '没有匹配的 KOS 目标' : '当前 KOS 没有可选择的目标'" size="small" />
                </div>
              </template>
            </template>
            <ServiceGapState
              v-else
              :state="ServiceStateEnum.Gap"
              message="POST /api/ingest/propose-models 未接入；建模入图路径暂不可创建。" />
          </section>
        </div>
        <template #footer>
          <span class="create-footer-scope">{{ selectedTargets.length ? `将生成 ${selectedTargets.length} 个目标节点` : '请选择至少一个 KOS 目标' }}</span>
          <NButton @click="createVisible = false">取消</NButton>
          <NButton type="primary" :disabled="!canCreate" :loading="creating" @click="createTask">创建并进入管线设计</NButton>
        </template>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="backfillCreateVisible" width="min(940px, 94vw)" placement="right">
      <NDrawerContent title="创建历史逐期回填" closable>
        <div class="backfill-create-intro">
          <span>PERIOD-BY-PERIOD</span>
          <strong>一批来源，一期一闸</strong>
          <p>这里创建的是协调批次，不会把多份文档合并抽取。每个期间都会生成独立任务，先样例验证和发布，再逐期运行、审核、写入。</p>
        </div>
        <div class="backfill-create-grid">
          <section class="backfill-create-section">
            <div class="create-head"><strong>① 批次与本体范围</strong><span>{{ ontologySnapshot ? `${ontologySnapshot.domain}@${ontologySnapshot.version}` : '等待 KOS 快照' }}</span></div>
            <div class="backfill-form-body">
              <label class="task-name-field"><span>批次名称</span><NInput v-model:value="backfillName" size="small" placeholder="例如：2021—2025 历史经济报告回填" /></label>
              <label class="task-name-field">
                <span>失败策略</span>
                <NSelect v-model:value="backfillFailurePolicy" size="small" :options="backfillFailureOptions" />
              </label>
              <div class="backfill-target-head">
                <span>业务目标（{{ backfillTargets.length }}/{{ maxTargets }}）</span>
                <button v-if="economicDefaultTargetsAvailable" type="button" @click="applyEconomicDefaultTargets">使用经济分析默认范围</button>
              </div>
              <NSelect
                v-model:value="backfillTargets"
                multiple
                filterable
                size="small"
                max-tag-count="responsive"
                placeholder="选择用户关心的业务对象；支撑对象由 Solution 自动展开"
                :options="backfillTargetOptions" />
              <small class="field-help">只选择业务目标。来源、期间、行业、指标定义、年度版本等支撑对象由 Solution 自动加入同一审核门禁。</small>
            </div>
          </section>

          <section class="backfill-create-section source-section">
            <div class="create-head"><strong>② 来源与明确期间</strong><span>{{ backfillSources.length }} 份已选择</span></div>
            <ServiceGapState
              v-if="inboxResult.state !== ServiceStateEnum.Ready"
              :state="inboxResult.state"
              :message="inboxResult.message || '/api/ingest/inbox-files 未实现'"
              @retry="loadInbox" />
            <NEmpty v-else-if="!inboxResult.data?.inbox_files.length" description="Inbox 中没有可读文件" />
            <div v-else class="backfill-source-picker">
              <div class="source-catalog">
                <button
                  v-for="file in inboxResult.data.inbox_files"
                  :key="file.path"
                  :class="{ selected: isBackfillSourceSelected(file.path) }"
                  :disabled="!file.readable"
                  type="button"
                  @click="toggleBackfillSource(file)">
                  <span>{{ file.type || 'FILE' }}</span>
                  <b>{{ file.name }}</b>
                  <small>{{ formatBytes(file.size) }}</small>
                </button>
              </div>
              <div class="selected-source-list">
                <div v-for="source in backfillSources" :key="source.path" class="selected-source-row">
                  <div><b>{{ source.name }}</b><small>{{ source.path }}</small></div>
                  <NInput v-model:value="source.period_code" size="small" placeholder="2025-M10-YTD" />
                  <button type="button" aria-label="移除来源" @click="removeBackfillSource(source.path)">×</button>
                </div>
                <NEmpty v-if="!backfillSources.length" size="small" description="从左侧选择文件，并为每份文件明确期间" />
              </div>
            </div>
          </section>
        </div>
        <template #footer>
          <span class="create-footer-scope">{{ backfillCreateHint }}</span>
          <NButton @click="backfillCreateVisible = false">取消</NButton>
          <NButton type="primary" :disabled="!canCreateBackfill" :loading="creatingBackfill" @click="submitBackfill">创建逐期批次</NButton>
        </template>
      </NDrawerContent>
    </NDrawer>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { t } from '@dintal/i18n'
import { NAlert, NButton, NDrawer, NDrawerContent, NEmpty, NInput, NSelect, useMessage } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  advancePipelineBackfill,
  createPipelineBackfill,
  createKnowledgeIntoGraphTask,
  getKnowledgeIntoGraphInboxFiles,
  getKnowledgeIntoGraphOntologyRelations,
  getKnowledgeIntoGraphOntologyTypes,
  getKnowledgeIntoGraphTask,
  getKnowledgeIntoGraphTasks,
  getPipelineBackfills,
  retryPipelineBackfillItem
} from '../api/knowledgeIntoGraph.api'
import ServiceGapState from '../components/ServiceGapState.vue'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import {
  ServiceStateEnum,
  type ServiceResult,
  type KnowledgeIntoGraphInboxFilesContract,
  type KnowledgeIntoGraphInboxFileContract,
  type KnowledgeIntoGraphOntologyRelationContract,
  type KnowledgeIntoGraphOntologyRelationsContract,
  type KnowledgeIntoGraphOntologyTypeContract,
  type KnowledgeIntoGraphOntologyTypesContract,
  type KnowledgeIntoGraphTaskContract,
  type KnowledgeIntoGraphTaskListContract,
  type PipelineBackfillContract,
  type PipelineBackfillItemContract,
  type PipelineBackfillListContract,
  type PipelineBackfillStatus
} from '../types'

const router = useRouter()
const message = useMessage()

const tasksResult = ref<ServiceResult<KnowledgeIntoGraphTaskListContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/ingest/tasks 未实现' })
const backfillsResult = ref<ServiceResult<PipelineBackfillListContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/ingest/backfills 未实现' })
const taskPage = useLocalList(() => tasksResult.value.data?.items ?? [], () => null)
const backfillPage = useLocalList(() => backfillsResult.value.data?.items ?? [], () => null)
const detailResult = ref<ServiceResult<KnowledgeIntoGraphTaskContract>>({ state: ServiceStateEnum.Empty, data: null, message: '请选择一个入图任务' })
const inboxResult = ref<ServiceResult<KnowledgeIntoGraphInboxFilesContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/ingest/inbox-files 未实现' })
const ontologyTypesResult = ref<ServiceResult<KnowledgeIntoGraphOntologyTypesContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/ontology/model-pack/active/types 未实现' })
const ontologyRelationsResult = ref<ServiceResult<KnowledgeIntoGraphOntologyRelationsContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/ontology/model-pack/active/relations 未实现' })
const selectedTaskId = ref('')
const createVisible = ref(false)
const createMode = ref<'simple' | 'modeling'>('simple')
const selectedSourcePath = ref('')
const createName = ref('')
const targetKind = ref<'entity' | 'relation'>('entity')
const selectedTargets = ref<string[]>([])
const targetKeyword = ref('')
const creating = ref(false)
const advancingBackfillId = ref('')
const backfillCreateVisible = ref(false)
const backfillName = ref('')
const backfillFailurePolicy = ref<'halt' | 'continue'>('halt')
const backfillTargets = ref<string[]>([])
const backfillSources = ref<Array<{ path: string; name: string; period_code: string }>>([])
const creatingBackfill = ref(false)
const maxTargets = 16
const economicDefaultTargets = ['indicator-fact', 'industry-performance', 'analysis-claim', 'evidence']
const periodCodePattern = /^\d{4}-(?:M(?:0[1-9]|1[0-2])(?:-YTD)?|Q[1-4]|Y)$/
const backfillFailureOptions = [
  { label: '遇错停止（推荐）', value: 'halt' },
  { label: '记录失败并继续', value: 'continue' }
]

const availableTargets = computed<Array<KnowledgeIntoGraphOntologyTypeContract | KnowledgeIntoGraphOntologyRelationContract>>(() => {
  const items = targetKind.value === 'entity' ? ontologyTypesResult.value.data?.items ?? [] : ontologyRelationsResult.value.data?.items ?? []
  const keyword = targetKeyword.value.trim().toLocaleLowerCase()
  if (!keyword) return items
  return items.filter(item => [item.key, item.label, 'from_type' in item ? item.from_type : '', 'to_type' in item ? item.to_type : ''].some(value => value.toLocaleLowerCase().includes(keyword)))
})
const selectedTargetItems = computed(() => {
  const items = targetKind.value === 'entity' ? ontologyTypesResult.value.data?.items ?? [] : ontologyRelationsResult.value.data?.items ?? []
  const byKey = new Map(items.map(item => [item.key, item]))
  return selectedTargets.value.map(key => byKey.get(key)).filter((item): item is KnowledgeIntoGraphOntologyTypeContract | KnowledgeIntoGraphOntologyRelationContract => Boolean(item))
})
const ontologySnapshot = computed(() => {
	const typesSnapshot = ontologyTypesResult.value.data?.snapshot
	const relationsSnapshot = ontologyRelationsResult.value.data?.snapshot
	if (!typesSnapshot || !relationsSnapshot) return null
	return typesSnapshot.domain === relationsSnapshot.domain && typesSnapshot.version === relationsSnapshot.version ? typesSnapshot : null
})
const canCreate = computed(() => createMode.value === 'simple' && Boolean(ontologySnapshot.value && selectedSourcePath.value && createName.value.trim() && selectedTargets.value.length))
const backfillTargetOptions = computed(() => (ontologyTypesResult.value.data?.items ?? []).map(item => ({ label: `${item.label} · ${item.key}`, value: item.key })))
const economicDefaultTargetsAvailable = computed(() => economicDefaultTargets.every(target => backfillTargetOptions.value.some(option => option.value === target)))
const canCreateBackfill = computed(() => Boolean(
  ontologySnapshot.value
  && backfillName.value.trim()
  && backfillTargets.value.length
  && backfillTargets.value.length <= maxTargets
  && backfillSources.value.length
  && backfillSources.value.every(source => periodCodePattern.test(source.period_code.trim().toUpperCase()))
  && new Set(backfillSources.value.map(source => source.period_code.trim().toUpperCase())).size === backfillSources.value.length
))
const backfillCreateHint = computed(() => {
  if (!backfillSources.value.length) return '请选择来源并填写明确期间'
  const invalid = backfillSources.value.filter(source => !periodCodePattern.test(source.period_code.trim().toUpperCase())).length
  if (invalid) return `${invalid} 个期间格式不正确；例如 2025-M10-YTD、2025-Q3、2025-Y`
  const periods = backfillSources.value.map(source => source.period_code.trim().toUpperCase())
  if (new Set(periods).size !== periods.length) return '同一批次不能有重复期间'
  return `将按期间升序物化 ${backfillSources.value.length} 个独立 Pipeline Task`
})

async function loadTasks() {
  tasksResult.value = await getKnowledgeIntoGraphTasks()
}

async function loadBackfills() {
  backfillsResult.value = await getPipelineBackfills()
}

async function loadTask(taskId: string) {
  detailResult.value = await getKnowledgeIntoGraphTask(taskId)
}

async function selectTask(taskId: string) {
  router.push({ name: 'CognitiveGraphFormationDetail', params: { taskId } })
}

async function loadInbox() {
  inboxResult.value = await getKnowledgeIntoGraphInboxFiles()
}

async function loadOntology() {
  const [types, relations] = await Promise.all([getKnowledgeIntoGraphOntologyTypes(), getKnowledgeIntoGraphOntologyRelations()])
  ontologyTypesResult.value = types
  ontologyRelationsResult.value = relations
}

function openCreate(mode: 'simple' | 'modeling') {
  createMode.value = mode
  selectedSourcePath.value = ''
  createName.value = ''
  targetKind.value = 'entity'
  selectedTargets.value = []
  targetKeyword.value = ''
  createVisible.value = true
  void loadInbox()
  if (mode === 'simple') void loadOntology()
}

function openBackfillCreate() {
  backfillName.value = ''
  backfillFailurePolicy.value = 'halt'
  backfillTargets.value = []
  backfillSources.value = []
  backfillCreateVisible.value = true
  void Promise.all([loadInbox(), loadOntology()])
}

function applyEconomicDefaultTargets() {
  backfillTargets.value = [...economicDefaultTargets]
}

function isBackfillSourceSelected(path: string) {
  return backfillSources.value.some(source => source.path === path)
}

function toggleBackfillSource(file: KnowledgeIntoGraphInboxFileContract) {
  if (isBackfillSourceSelected(file.path)) {
    removeBackfillSource(file.path)
    return
  }
  backfillSources.value.push({ path: file.path, name: file.name, period_code: '' })
}

function removeBackfillSource(path: string) {
  backfillSources.value = backfillSources.value.filter(source => source.path !== path)
}

async function submitBackfill() {
  if (!canCreateBackfill.value || !ontologySnapshot.value) return
  creatingBackfill.value = true
  const result = await createPipelineBackfill({
    name: backfillName.value.trim(),
    sources: backfillSources.value.map(source => ({ period_code: source.period_code.trim().toUpperCase(), source_path: source.path })),
    target_types: [...backfillTargets.value],
    ontology_domain: ontologySnapshot.value.domain,
    ontology_version: ontologySnapshot.value.version,
    failure_policy: backfillFailurePolicy.value
  })
  creatingBackfill.value = false
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '创建历史回填失败')
    return
  }
  backfillCreateVisible.value = false
  message.success(`已按期间生成 ${result.data.items.length} 个独立管线任务`)
  await Promise.all([loadBackfills(), loadTasks()])
}

async function advanceBackfill(backfillId: string) {
  advancingBackfillId.value = backfillId
  const result = await advancePipelineBackfill(backfillId)
  advancingBackfillId.value = ''
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '推进回填失败')
    return
  }
  await loadBackfills()
  if (result.data.status === 'pipeline_design') {
    const current = result.data.items.find(item => item.state === 'pipeline_design')
    if (current?.task_id) {
      message.info(`请先完成 ${current.period_code} 的样例验证与发布`)
      await openBackfillTask(current.task_id)
    }
  } else {
    message.success('已推进当前最早可运行期次')
  }
}

async function retryBackfill(backfill: PipelineBackfillContract) {
  const failed = backfill.items.find(item => item.state === 'failed')
  if (!failed) return
  advancingBackfillId.value = backfill.id
  const result = await retryPipelineBackfillItem(backfill.id, failed.id)
  advancingBackfillId.value = ''
  if (result.state !== ServiceStateEnum.Ready) {
    message.error(result.message || '重试失败期次未能启动')
    return
  }
  message.success(`已为 ${failed.period_code} 创建新的运行`)
  await loadBackfills()
}

async function openCurrentBackfillTask(backfill: PipelineBackfillContract) {
  const actionable = backfill.items.find(item => item.state === backfill.status)
  if (!actionable?.task_id) {
    message.warning('当前期次任务尚未物化')
    return
  }
  await openBackfillTask(actionable.task_id, backfill.id, backfill.status === 'awaiting_review' ? 'production' : 'pipeline')
}

async function openBackfillTask(taskId: string, backfillId?: string, tab: 'pipeline' | 'production' = 'pipeline') {
  await router.push({
    name: 'CognitiveGraphFormationDetail',
    params: { taskId },
    query: backfillId ? { backfill: backfillId, tab } : undefined
  })
}

async function openBackfillDetail(backfillId: string) {
  await router.push({ name: 'CognitivePipelineBackfillDetail', params: { backfillId } })
}

function completedBackfillItems(backfill: PipelineBackfillContract) {
  return backfill.items.filter(item => item.state === 'completed').length
}

function backfillStatusLabel(status: PipelineBackfillStatus) {
  return ({ planning: '规划中', pipeline_design: '待发布', ready: '可推进', running: '运行中', awaiting_review: '待审核', completed: '已完成', failed: '已阻断', cancelled: '已取消' } as Record<PipelineBackfillStatus, string>)[status] || status
}

function backfillItemStateLabel(status: PipelineBackfillItemContract['state']) {
  if (status === 'starting') return '启动中'
  return backfillStatusLabel(status)
}

function backfillActionLabel(action?: string) {
  const labels: Record<string, string> = {
    sample_and_publish: '完成当前期次样例验证并发布',
    start_next_period: '启动最早未完成期次',
    wait_for_period_run: '等待当前期次抽取完成',
    review_and_approve_period: '审核当前期次候选并批准写入',
    retry_failed_period: '检查失败原因并创建重试运行',
    inspect_periods: '检查各期次状态',
    none: '全部期次已完成'
  }
  return labels[action || ''] || action || '等待状态刷新'
}

function switchTargetKind(kind: 'entity' | 'relation') {
  if (targetKind.value === kind) return
  targetKind.value = kind
  selectedTargets.value = []
  targetKeyword.value = ''
}

function toggleTarget(target: string) {
  const index = selectedTargets.value.indexOf(target)
  if (index >= 0) {
    selectedTargets.value.splice(index, 1)
    return
  }
  if (selectedTargets.value.length >= maxTargets) {
    message.warning(`一条管线最多选择 ${maxTargets} 个目标`)
    return
  }
  selectedTargets.value.push(target)
}

function selectSource(path: string, name: string) {
  selectedSourcePath.value = path
  if (!createName.value.trim()) createName.value = name.replace(/\.[^.]+$/, '')
}

async function createTask() {
  if (!canCreate.value) return
  creating.value = true
  const result = await createKnowledgeIntoGraphTask({
    name: createName.value.trim(),
    source_path: selectedSourcePath.value,
    mode: 'simple',
    design_only: true,
	ontology_domain: ontologySnapshot.value?.domain,
	ontology_version: ontologySnapshot.value?.version,
    target_types: targetKind.value === 'entity' ? [...selectedTargets.value] : undefined,
    target_relations: targetKind.value === 'relation' ? [...selectedTargets.value] : undefined
  })
  creating.value = false
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '创建入图任务失败')
    return
  }
  createVisible.value = false
  message.success('任务已创建，正在进入可编辑管线')
  await router.push({ name: 'CognitiveGraphFormationDetail', params: { taskId: result.data.id } })
}

function formatBytes(value: number) {
  if (value < 1024) return `${value} B`
  if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`
  return `${(value / 1024 / 1024).toFixed(1)} MB`
}

function completedStageCount(task: KnowledgeIntoGraphTaskContract) {
  if (task.progress >= 100) return 6
  const match = /^S([0-5])$/.exec(task.current_step)
  return match ? Number(match[1]) : 0
}

onMounted(() => {
  void Promise.all([loadTasks(), loadBackfills()])
})
</script>

<style lang="scss" scoped>
.kig-page {
  padding: var(--spacing-24) var(--spacing-32) var(--spacing-64);
  color: var(--ink);
}

.ont-tabs {
  display: flex;
  gap: 0;
  border-bottom: 2px solid var(--line);
  margin-bottom: 24px;
}

.ont-tab {
  padding: 9px 18px;
  font-size: 13px;
  font-weight: 700;
  color: var(--muted);
  text-decoration: none;
  border-bottom: 2px solid transparent;
  margin-bottom: -2px;
  cursor: pointer;
  transition: 0.12s;
  white-space: nowrap;
  font-family: inherit;

  &:hover { color: var(--graph); }
  &.active { color: var(--graph); border-bottom-color: var(--graph); }
}

.principle,
.task-card,
.pipeline-panel,
.create-card {
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--panel);
}

.principle {
  @apply f-row;
  align-items: flex-start;
  gap: var(--spacing-12);
  margin-bottom: var(--spacing-18);
  padding: var(--spacing-14) var(--spacing-18);
  color: var(--muted);
  font-size: var(--font-size-12);
  line-height: 1.65;

  b {
    color: var(--ink);
  }
}

.principle-icon {
  font-size: var(--font-size-18);
}

.toolbar {
  @apply f-row;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-12);
  margin-bottom: var(--spacing-14);
}

.toolbar-meta {
  color: var(--muted);
  font-size: var(--font-size-12);
}

.toolbar-actions {
  @apply f-row;
  gap: var(--spacing-8);
}

.backfill-board {
  position: relative;
  overflow: hidden;
  margin-bottom: var(--spacing-18);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  padding: var(--spacing-16);
  background:
    linear-gradient(110deg, rgba(181, 122, 78, 0.075), transparent 38%),
    repeating-linear-gradient(90deg, transparent 0 39px, rgba(181, 122, 78, 0.035) 39px 40px),
    var(--panel);
}

.backfill-board-head {
  display: flex;
  justify-content: space-between;
  gap: var(--spacing-16);
  align-items: flex-start;
  margin-bottom: var(--spacing-14);

  h2 {
    margin: var(--spacing-2) 0 0;
    color: var(--ink);
    font-family: 'STSong', 'Songti SC', serif;
    font-size: var(--font-size-18);
    letter-spacing: 0.04em;
  }

  p {
    margin: var(--spacing-4) 0 0;
    color: var(--muted);
    font-size: var(--font-size-10);
  }
}

.section-kicker {
  color: var(--graph);
  font-size: var(--font-size-8);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.18em;
}

.backfill-list {
  display: grid;
  gap: var(--spacing-10);
}

.backfill-card {
  border: 1px solid rgba(181, 122, 78, 0.22);
  border-radius: var(--radius-md);
  padding: var(--spacing-12) var(--spacing-14);
  background: color-mix(in srgb, var(--panel) 94%, #f2e6d6);
  box-shadow: inset 3px 0 0 rgba(181, 122, 78, 0.42);
}

.backfill-summary,
.backfill-title-row,
.backfill-footer {
  display: flex;
  align-items: center;
}

.backfill-summary {
  justify-content: space-between;
  gap: var(--spacing-12);

  small {
    display: block;
    margin-top: var(--spacing-3);
    color: var(--faint);
    font-size: var(--font-size-9);
  }
}

.backfill-title-row {
  gap: var(--spacing-8);

  strong {
    color: var(--ink);
    font-size: var(--font-size-12);
  }
}

.backfill-status {
  border: 1px solid currentColor;
  border-radius: 999px;
  padding: 1px var(--spacing-6);
  color: var(--muted);
  font-size: var(--font-size-8);
  font-weight: var(--font-weight-bold);

  &.running,
  &.ready { color: var(--graph); }
  &.awaiting_review { color: #9a6700; background: rgba(241, 196, 15, 0.08); }
  &.completed { color: var(--good); }
  &.failed { color: var(--bad); }
}

.backfill-progress-copy {
  display: grid;
  justify-items: end;

  b { color: var(--ink); font-size: var(--font-size-16); line-height: 1; }
  span { margin-top: var(--spacing-3); color: var(--faint); font-size: var(--font-size-8); }
}

.period-track {
  display: flex;
  gap: var(--spacing-6);
  overflow-x: auto;
  margin: var(--spacing-12) 0;
  padding: var(--spacing-2) 0 var(--spacing-5);
}

.period-node {
  position: relative;
  display: grid;
  min-width: 112px;
  grid-template-columns: auto 1fr;
  gap: 0 var(--spacing-6);
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  padding: var(--spacing-7) var(--spacing-9);
  background: var(--panel);
  color: var(--muted);
  cursor: pointer;
  text-align: left;

  &::after {
    position: absolute;
    top: 50%;
    right: calc(var(--spacing-6) * -1);
    width: var(--spacing-6);
    height: 1px;
    background: var(--line);
    content: '';
  }

  &:last-child::after { display: none; }
  &:hover { border-color: var(--graph); transform: translateY(-1px); }
  > span { grid-row: 1 / span 2; color: var(--faint); font-family: ui-monospace, monospace; font-size: var(--font-size-8); }
  b { color: var(--ink); font-size: var(--font-size-9); white-space: nowrap; }
  small { font-size: var(--font-size-8); }
  &.completed { border-color: color-mix(in srgb, var(--good) 45%, var(--line)); box-shadow: inset 0 -2px 0 var(--good); }
  &.running, &.starting { border-color: var(--graph); box-shadow: inset 0 -2px 0 var(--graph); }
  &.awaiting_review { border-color: #c99100; box-shadow: inset 0 -2px 0 #c99100; }
  &.failed { border-color: color-mix(in srgb, var(--bad) 55%, var(--line)); }
}

.backfill-footer {
  justify-content: space-between;
  gap: var(--spacing-12);
  border-top: 1px dashed var(--line);
  padding-top: var(--spacing-9);

  .backfill-footer-copy,
  .backfill-footer-actions { display: flex; gap: var(--spacing-7); align-items: center; }
  span { color: var(--faint); font-size: var(--font-size-8); letter-spacing: 0.08em; }
  b { color: var(--muted); font-size: var(--font-size-9); }
}

.task-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(310px, 1fr));
  gap: var(--spacing-12);
  margin-bottom: var(--spacing-18);
}

.task-card {
  display: grid;
  gap: var(--spacing-10);
  padding: var(--spacing-14) var(--spacing-16);
  cursor: pointer;
}

.task-head {
  @apply f-row;
  justify-content: space-between;
  gap: var(--spacing-10);
  align-items: flex-start;
}

.task-name {
  color: var(--ink);
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-bold);
}

.task-path,
.task-meta,
.pipeline-head span,
.create-head span {
  color: var(--faint);
  font-size: var(--font-size-11);
}

.status-badge {
  border-radius: var(--radius-sm);
  padding: var(--spacing-2) var(--spacing-8);
  background: rgba(181, 122, 78, 0.12);
  color: var(--graph);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
}

.task-progress {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-4);
  color: var(--muted);
  font-size: var(--font-size-11);
}

.progress-dot {
  width: var(--spacing-16);
  height: var(--spacing-6);
  border-radius: var(--radius-xs);
  background: rgba(181, 122, 78, 0.12);

  &.done {
    background: var(--good);
  }
}

.task-meta {
  @apply f-row;
  flex-wrap: wrap;
  gap: var(--spacing-10);
}

.pipeline-panel {
  margin-top: var(--spacing-18);
  padding: var(--spacing-18);
}

.pipeline-head {
  @apply f-row;
  justify-content: space-between;
  gap: var(--spacing-12);
  align-items: baseline;
  margin-bottom: var(--spacing-14);

  h2 {
    margin: 0;
    color: var(--ink);
    font-size: var(--font-size-18);
  }
}

.step-row {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: var(--spacing-8);

  span {
    border: 1px solid var(--line);
    border-radius: var(--radius-sm);
    padding: var(--spacing-10);
    background: var(--line-soft);
    color: var(--muted);
    font-size: var(--font-size-11);
    font-weight: var(--font-weight-bold);
    text-align: center;
  }
}

.create-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: var(--spacing-14);
}

.create-card {
  min-height: 380px;
  overflow: hidden;
}

.create-head {
  @apply f-row;
  justify-content: space-between;
  gap: var(--spacing-12);
  align-items: center;
  border-bottom: 1px solid var(--line);
  padding: var(--spacing-12) var(--spacing-14);
}

.inbox-files,
.target-list {
  display: flex;
  max-height: 430px;
  flex-direction: column;
  gap: var(--spacing-8);
  overflow: auto;
  padding: var(--spacing-12);
}

.inbox-file,
.target-option {
  display: grid;
  align-items: center;
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  background: var(--panel);
  color: var(--muted);
  cursor: pointer;
  text-align: left;

  &:hover,
  &.selected {
    border-color: var(--graph);
    background: rgba(181, 122, 78, 0.07);
  }

  &:disabled {
    cursor: not-allowed;
    opacity: 0.48;
  }
}

.inbox-file {
  grid-template-columns: 42px minmax(0, 1fr) auto;
  gap: var(--spacing-10);
  padding: var(--spacing-10);
  font-size: var(--font-size-10);
}

.file-type {
  display: grid;
  min-height: 34px;
  place-items: center;
  border-radius: var(--radius-sm);
  background: var(--line-soft);
  color: var(--graph);
  font-size: var(--font-size-9);
  font-weight: var(--font-weight-bold);
  text-transform: uppercase;
}

.file-main {
  min-width: 0;

  b,
  small {
    display: block;
  }

  b {
    overflow: hidden;
    color: var(--ink);
    font-size: var(--font-size-11);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  small {
    margin-top: var(--spacing-2);
    color: var(--faint);
    font-size: var(--font-size-9);
  }
}

.task-name-field {
  display: grid;
  gap: var(--spacing-6);
  margin-top: var(--spacing-4);

  > span {
    color: var(--muted);
    font-size: var(--font-size-10);
    font-weight: var(--font-weight-bold);
  }
}

.target-controls {
  display: grid;
  grid-template-columns: minmax(220px, 1fr) minmax(190px, .9fr);
  gap: var(--spacing-8);
  align-items: center;
  margin: var(--spacing-12) var(--spacing-12) 0;
}

.target-kind-switch {
  display: grid;
  grid-template-columns: 1fr 1fr;
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  padding: var(--spacing-2);
  background: var(--line-soft);

  button {
    border: 0;
    border-radius: var(--radius-xs);
    padding: var(--spacing-6);
    background: transparent;
    color: var(--muted);
    font: inherit;
    font-size: var(--font-size-10);
    font-weight: var(--font-weight-bold);
    cursor: pointer;
  }

  button.active {
    background: var(--panel);
    color: var(--graph);
    box-shadow: var(--shadow-sm);
  }
}

.target-scope-note {
  display: flex;
  justify-content: space-between;
  gap: var(--spacing-8);
  margin: var(--spacing-8) var(--spacing-12) 0;
  color: var(--faint);
  font-size: var(--font-size-9);

  b { color: var(--graph); }
}

.selected-targets {
  display: flex;
  gap: var(--spacing-6);
  overflow-x: auto;
  margin: var(--spacing-8) var(--spacing-12) 0;
  padding-bottom: var(--spacing-2);

  button {
    display: grid;
    min-width: 132px;
    grid-template-columns: minmax(0, 1fr) auto;
    border: 1px solid rgba(181, 122, 78, .34);
    border-radius: var(--radius-sm);
    padding: var(--spacing-6) var(--spacing-8);
    background: rgba(181, 122, 78, .06);
    color: var(--ink);
    cursor: pointer;
    text-align: left;
  }

  span, code { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  span { grid-column: 1; font-size: var(--font-size-9); font-weight: var(--font-weight-bold); }
  code { grid-column: 1; color: var(--faint); font-size: var(--font-size-8); }
  i { grid-column: 2; grid-row: 1 / span 2; align-self: center; color: var(--graph); font-size: var(--font-size-14); font-style: normal; }
}

.target-option {
  grid-template-columns: minmax(0, 1fr) auto;
  gap: var(--spacing-10);
  padding: var(--spacing-10) var(--spacing-12);

  span,
  b,
  code {
    display: block;
  }

  b {
    color: var(--ink);
    font-size: var(--font-size-11);
  }

  code,
  small {
    color: var(--faint);
    font-size: var(--font-size-9);
  }

  code {
    margin-top: var(--spacing-2);
  }

  small i {
    display: block;
    margin-top: var(--spacing-4);
    color: var(--graph);
    font-style: normal;
    font-weight: var(--font-weight-bold);
    text-align: right;
  }
}

.create-footer-scope {
  margin-right: auto;
  color: var(--muted);
  font-size: var(--font-size-10);
}

.backfill-create-intro {
  position: relative;
  overflow: hidden;
  margin-bottom: var(--spacing-14);
  border: 1px solid rgba(181, 122, 78, 0.28);
  border-radius: var(--radius-md);
  padding: var(--spacing-14) var(--spacing-16);
  background: linear-gradient(120deg, rgba(181, 122, 78, 0.12), transparent 52%), var(--line-soft);

  span { color: var(--graph); font-size: var(--font-size-8); font-weight: var(--font-weight-bold); letter-spacing: .16em; }
  strong { display: block; margin-top: var(--spacing-3); color: var(--ink); font-family: 'STSong', 'Songti SC', serif; font-size: var(--font-size-18); }
  p { max-width: 720px; margin: var(--spacing-5) 0 0; color: var(--muted); font-size: var(--font-size-10); line-height: 1.65; }
}

.backfill-create-grid {
  display: grid;
  grid-template-columns: minmax(260px, .72fr) minmax(0, 1.28fr);
  gap: var(--spacing-12);
}

.backfill-create-section {
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  background: var(--panel);
}

.backfill-form-body {
  display: grid;
  gap: var(--spacing-12);
  padding: var(--spacing-14);
}

.backfill-target-head {
  display: flex;
  justify-content: space-between;
  gap: var(--spacing-8);
  align-items: center;
  color: var(--muted);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);

  button {
    border: 0;
    padding: 0;
    background: transparent;
    color: var(--graph);
    cursor: pointer;
    font: inherit;
    font-size: var(--font-size-9);
  }
}

.field-help {
  color: var(--faint);
  font-size: var(--font-size-9);
  line-height: 1.55;
}

.source-section { min-height: 440px; }

.backfill-source-picker {
  display: grid;
  min-height: 380px;
  grid-template-columns: minmax(170px, .72fr) minmax(0, 1.28fr);
}

.source-catalog {
  display: flex;
  max-height: 460px;
  flex-direction: column;
  gap: var(--spacing-6);
  overflow: auto;
  border-right: 1px solid var(--line);
  padding: var(--spacing-10);
  background: var(--line-soft);

  button {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    gap: var(--spacing-6);
    align-items: center;
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    padding: var(--spacing-8);
    background: var(--panel);
    color: var(--muted);
    cursor: pointer;
    text-align: left;
  }

  button.selected { border-color: var(--graph); background: rgba(181, 122, 78, .08); }
  button:disabled { cursor: not-allowed; opacity: .45; }
  span { color: var(--graph); font-size: var(--font-size-8); font-weight: var(--font-weight-bold); }
  b { overflow: hidden; color: var(--ink); font-size: var(--font-size-9); text-overflow: ellipsis; white-space: nowrap; }
  small { color: var(--faint); font-size: var(--font-size-8); white-space: nowrap; }
}

.selected-source-list {
  display: flex;
  max-height: 460px;
  flex-direction: column;
  gap: var(--spacing-7);
  overflow: auto;
  padding: var(--spacing-10);
}

.selected-source-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 142px 24px;
  gap: var(--spacing-8);
  align-items: center;
  border-bottom: 1px solid var(--line);
  padding: var(--spacing-7) 0;

  b, small { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  b { color: var(--ink); font-size: var(--font-size-9); }
  small { margin-top: var(--spacing-2); color: var(--faint); font-size: var(--font-size-8); }
  > button { border: 0; background: transparent; color: var(--faint); cursor: pointer; font-size: var(--font-size-16); }
  > button:hover { color: var(--bad); }
}

@media (max-width: 1040px) {
  .create-layout,
  .step-row {
    grid-template-columns: minmax(0, 1fr);
  }

  .toolbar,
  .pipeline-head {
    align-items: flex-start;
    flex-direction: column;
  }

  .target-controls {
    grid-template-columns: minmax(0, 1fr);
  }

  .backfill-create-grid,
  .backfill-source-picker {
    grid-template-columns: minmax(0, 1fr);
  }

  .source-catalog {
    max-height: 210px;
    border-right: 0;
    border-bottom: 1px solid var(--line);
  }
}
</style>
