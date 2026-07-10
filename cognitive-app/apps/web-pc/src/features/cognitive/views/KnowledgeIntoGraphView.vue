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
        <NButton secondary @click="openCreate('simple')">＋ 简单入图</NButton>
        <NButton type="primary" @click="openCreate('modeling')">＋ 基于对象建模入图</NButton>
      </div>
    </div>

    <BackendGapState
      v-if="tasksResult.state !== BackendStateEnum.Ready"
      :state="tasksResult.state"
      :message="tasksResult.message || '/api/ingest/tasks 未实现'"
      @retry="loadTasks" />
    <NEmpty v-else-if="!tasksResult.data?.items.length" description="暂无入图任务" />
    <div v-else class="task-grid">
      <article v-for="task in tasksResult.data.items" :key="task.id" class="task-card" @click="selectTask(task.id)">
        <div class="task-head">
          <div>
            <div class="task-name">{{ task.name }}</div>
            <div class="task-path">{{ task.source_path }}</div>
          </div>
          <span :class="['status-badge', task.status]">{{ task.status }}</span>
        </div>
        <div class="task-progress">
          <span v-for="i in 6" :key="i" :class="['progress-dot', { done: i <= task.progress }]" />
          <span>{{ task.current_step }}</span>
        </div>
        <div class="task-meta">
          <span>{{ task.mode }}</span>
          <span>{{ task.owner }}</span>
          <span>{{ task.created_at }}</span>
        </div>
      </article>
    </div>

    <section class="pipeline-panel">
      <div class="pipeline-head">
        <h2>S0–S5 入图流水线</h2>
        <span>目标范围 → 解析 → 结构抽取 → 实体/关系识别 → 映射预览 → 确认入图</span>
      </div>
      <BackendGapState
        v-if="detailResult.state !== BackendStateEnum.Ready"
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
            <BackendGapState
              v-if="inboxResult.state !== BackendStateEnum.Ready"
              :state="inboxResult.state"
              :message="inboxResult.message || '/api/ingest/inbox-files 未实现'"
              @retry="loadInbox" />
            <NEmpty v-else-if="!inboxResult.data?.inbox_files.length" description="暂无可读源文件" />
          </section>

          <section class="create-card">
            <div class="create-head">
              <strong>② 入图之法 [法]</strong>
              <span>{{ createMode === 'simple' ? 'active 本体对象/关系' : '候选对象模型' }}</span>
            </div>
            <template v-if="createMode === 'simple'">
              <BackendGapState
                v-if="ontologyTypesResult.state !== BackendStateEnum.Ready || ontologyRelationsResult.state !== BackendStateEnum.Ready"
                :state="ontologyTypesResult.state !== BackendStateEnum.Ready ? ontologyTypesResult.state : ontologyRelationsResult.state"
                :message="ontologyTypesResult.message || ontologyRelationsResult.message || 'active 本体对象/关系接口未实现'"
                @retry="loadOntology" />
            </template>
            <BackendGapState
              v-else
              :state="BackendStateEnum.Gap"
              message="POST /api/ingest/propose-models 未接入；建模入图路径暂不可创建。" />
          </section>
        </div>
        <template #footer>
          <NButton @click="createVisible = false">取消</NButton>
          <NButton type="primary" disabled>创建任务</NButton>
        </template>
      </NDrawerContent>
    </NDrawer>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NDrawer, NDrawerContent, NEmpty } from 'naive-ui'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  getKnowledgeIntoGraphInboxFiles,
  getKnowledgeIntoGraphOntologyRelations,
  getKnowledgeIntoGraphOntologyTypes,
  getKnowledgeIntoGraphTask,
  getKnowledgeIntoGraphTasks
} from '../api/knowledgeIntoGraph.api'
import BackendGapState from '../components/BackendGapState.vue'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import { BackendStateEnum, type BackendResult, type KnowledgeIntoGraphInboxFilesContract, type KnowledgeIntoGraphTaskContract, type KnowledgeIntoGraphTaskListContract } from '../types'

const router = useRouter()

const tasksResult = ref<BackendResult<KnowledgeIntoGraphTaskListContract>>({ state: BackendStateEnum.Gap, data: null, message: '/api/ingest/tasks 未实现' })
const detailResult = ref<BackendResult<KnowledgeIntoGraphTaskContract>>({ state: BackendStateEnum.Empty, data: null, message: '请选择一个入图任务' })
const inboxResult = ref<BackendResult<KnowledgeIntoGraphInboxFilesContract>>({ state: BackendStateEnum.Gap, data: null, message: '/api/ingest/inbox-files 未实现' })
const ontologyTypesResult = ref<BackendResult<unknown>>({ state: BackendStateEnum.Gap, data: null, message: '/api/ontology/model-pack/active/types 未实现' })
const ontologyRelationsResult = ref<BackendResult<unknown>>({ state: BackendStateEnum.Gap, data: null, message: '/api/ontology/model-pack/active/relations 未实现' })
const selectedTaskId = ref('')
const createVisible = ref(false)
const createMode = ref<'simple' | 'modeling'>('simple')

async function loadTasks() {
  tasksResult.value = await getKnowledgeIntoGraphTasks()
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
  createVisible.value = true
  void loadInbox()
  if (mode === 'simple') void loadOntology()
}

onMounted(() => {
  void loadTasks()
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
}
</style>
