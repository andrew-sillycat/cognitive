<template>
  <section class="journey-catalog-page" aria-label="业务旅程">
    <header class="bar">
      <div class="title-group">
        <h1>业务旅程</h1>
        <span class="sub">Journeys · {{ filteredItems.length }} 项生命周期契约</span>
        <span v-if="draft" class="pill" :class="{ dirty: draft.dirty }">
          {{ draft.can_write ? (draft.dirty ? `草稿修订 ${draft.revision}` : '与生效模型一致') : '只读' }}
        </span>
      </div>
      <div class="bar-tools">
        <router-link class="ghost-link" :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'actions' } }">行动类型</router-link>
        <router-link class="ghost-link" :to="{ name: 'CognitiveOntologyDefinitionLibrary', query: context }">本体总览</router-link>
        <button v-if="draft?.can_write && draft.dirty" type="button" class="btn publish-btn" @click="publishingDraft = true">预检并发布</button>
        <button class="btn" type="button" :disabled="loading" @click="load">{{ loading ? '读取中…' : '刷新' }}</button>
        <button v-if="draft?.can_write" type="button" class="btn primary" :disabled="!draft.entities.length" @click="openCreate">＋ 新建业务旅程</button>
      </div>
    </header>
    <p class="intro">围绕长期业务对象推进的生命周期契约。业务旅程串联跟踪对象、读取上下文属性、分阶段推进条件与授权行动（Action Types）。</p>

    <label class="search">
      <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
      <input v-model="search" type="search" placeholder="搜索业务旅程名称、目标、跟踪对象或挂载行动…" aria-label="搜索 Journey" />
      <button v-if="search || activeTab !== 'all' || objectFilter" type="button" class="clear-btn" @click="clearFilters">清除筛选</button>
    </label>

    <div class="filters" role="group" aria-label="旅程状态筛选">
      <button v-for="tab in tabs" :key="tab.key" type="button" :class="{ active: activeTab === tab.key }" @click="activeTab = tab.key">
        {{ tab.label }} <span class="count">{{ tabCount(tab.key) }}</span>
      </button>
      <template v-if="orderedEntities.length">
        <span class="sep" aria-hidden="true">|</span>
        <button
          v-for="e in orderedEntities"
          :key="e.key"
          type="button"
          :class="{ active: objectFilter === e.key }"
          @click="objectFilter = objectFilter === e.key ? '' : e.key"
        >
          <OntologyBadge :kind="e.key" :size="16" />{{ e.label }}
        </button>
      </template>
    </div>

    <div v-if="error" class="notice-banner" role="alert">{{ error }}</div>

    <div class="catalog">
      <div v-if="loading" class="empty-box" role="status">正在读取本体生命周期契约与项目空间定义…</div>
      <div v-else-if="!filteredItems.length" class="empty-box" role="status">
        <OntologyBadge resource="journey" :size="32" />
        <strong>{{ allItems.length ? '没有匹配的业务旅程定义' : '当前本体尚未定义业务旅程契约' }}</strong>
        <span>{{ allItems.length ? '请尝试更换关键词或清除筛选条件。' : '点击右上角「＋ 新建业务旅程」，绑定核心跟踪对象并编排各阶段的授权行动。' }}</span>
      </div>

      <div v-else class="journey-list">
        <article
          v-for="item in journeyPage.items"
          :key="item.uid"
          class="journey-card"
          :class="{ focused: focusedJourney === item.key }"
        >
          <div class="card-head">
            <div class="card-id">
              <OntologyBadge :kind="item.label" resource="journey" :size="30" />
              <div>
                <div class="title-line">
                  <strong>{{ item.label }}</strong>
                  <code v-if="item.kind === 'ontology'">{{ item.key }}</code>
                  <span v-if="item.changed" class="pill dirty">草稿已改动</span>
                  <span v-else-if="item.kind === 'ontology'" class="pill pub">本体契约</span>
                  <span v-else class="pill">{{ item.published ? '项目已发布' : '项目候选' }}</span>
                </div>
                <div class="meta-line">
                  <span>跟踪对象</span>
                  <router-link
                    v-if="item.trackedObject && item.trackedObject !== '待补充'"
                    class="obj-chip"
                    :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: item.trackedObject } }"
                  >
                    <OntologyBadge :kind="item.trackedObject" :size="16" />
                    <span>{{ entityLabel(item.trackedObject) }}</span>
                  </router-link>
                  <span v-else class="muted">未声明跟踪对象</span>

                  <template v-if="item.subjectType">
                    <span>· 主体</span>
                    <router-link
                      class="obj-chip"
                      :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: item.subjectType } }"
                    >
                      <OntologyBadge :kind="item.subjectType" :size="15" />
                      <span>{{ entityLabel(item.subjectType) }}</span>
                    </router-link>
                  </template>

                  <span v-if="item.approvalRequired" class="gov-tag">动作审批门禁</span>
                  <span v-if="item.successField" class="goal-tag">
                    完成条件: <code>{{ item.successField }}{{ item.successValue ? ` = ${item.successValue}` : ' 非空' }}</code>
                  </span>
                  <small v-if="item.projectMeta" class="muted">{{ item.projectMeta }}</small>
                </div>
              </div>
            </div>

            <div v-if="item.kind === 'ontology' && draft?.can_write && item.raw" class="card-actions">
              <button type="button" class="btn small" :aria-label="'编辑旅程 ' + item.key" @click="openEdit(item.raw)">编辑契约</button>
              <button type="button" class="btn small danger-text" :aria-label="'删除旅程 ' + item.key" @click="confirmDelete(item.raw)">删除</button>
            </div>
          </div>

          <p class="objective">{{ item.objective }}</p>

          <div v-if="item.reads.length" class="reads-row">
            <small>上下文读取属性：</small>
            <code v-for="r in item.reads" :key="r" class="read-chip">{{ r }}</code>
          </div>

          <div v-if="item.stages.length" class="stage-track" aria-label="旅程推进阶段">
            <div v-for="(st, idx) in item.stages" :key="st.id" class="stage-node">
              <div class="stage-top">
                <span class="step-num">{{ idx + 1 }}</span>
                <strong>{{ st.name }}</strong>
                <code>{{ st.id }}</code>
              </div>
              <p v-if="st.description" class="stage-desc">{{ st.description }}</p>
              <div v-if="st.action_refs.length" class="stage-actions">
                <router-link
                  v-for="actKey in st.action_refs"
                  :key="actKey"
                  class="act-chip"
                  :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'actions', action: actKey } }"
                >
                  <OntologyBadge :kind="actKey" resource="action" :size="15" />
                  <span>{{ actionLabel(actKey) }}</span>
                </router-link>
              </div>
              <span v-else class="muted">人工/事件观测阶段</span>
              <div v-if="st.next_stages?.length" class="next-line">
                → 流转至 <code>{{ st.next_stages.join(' / ') }}</code>
              </div>
            </div>
          </div>
        </article>
      </div>
      <ListPagination v-bind="journeyPage.controls" label="业务旅程分页" />
    </div>

    <!-- Visual Journey Contract Editor Modal -->
    <dialog v-if="editorOpen && draft" ref="modal" class="journey-dialog" aria-labelledby="journey-modal-title" @cancel.prevent="closeModal">
      <form :inert="saving" :aria-busy="saving" @submit.prevent="submitForm">
        <header class="modal-head">
          <div>
            <div class="kicker">共享草稿 · 修订 {{ draft.revision }}</div>
            <h2 id="journey-modal-title">{{ form.action === 'update' ? `编辑业务旅程 · ${form.key}` : '新建业务旅程契约' }}</h2>
          </div>
          <button type="button" class="close-btn" aria-label="关闭" :disabled="saving" @click="closeModal">×</button>
        </header>

        <div class="modal-body">
          <div class="pair">
            <label>
              旅程名称
              <input v-model.trim="form.label" aria-label="旅程名称" required maxlength="256" placeholder="例如，企业授信尽调与批复旅程" />
            </label>
            <label>
              唯一标识
              <input
                v-model.trim="form.key"
                aria-label="旅程唯一标识"
                required
                maxlength="128"
                pattern="[A-Za-z_][A-Za-z0-9_]*"
                :disabled="form.action === 'update'"
                placeholder="corporate_credit_journey"
              />
            </label>
          </div>

          <div class="pair">
            <label>
              跟踪核心对象
              <select v-model="form.tracked_object_type" aria-label="跟踪核心对象" required @change="onTrackedObjectChange">
                <option value="" disabled>选择围绕推进的业务对象</option>
                <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
              </select>
            </label>
            <label>
              关联主体对象（选填）
              <select v-model="form.subject_type" aria-label="关联主体对象">
                <option value="">不单独指定</option>
                <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
              </select>
            </label>
          </div>

          <label>
            业务目标（Objective）
            <input v-model.trim="form.objective" aria-label="业务目标" required maxlength="1024" placeholder="描述旅程要达成的可衡量业务结果" />
          </label>

          <label>
            补充说明（选填）
            <textarea v-model.trim="form.description" aria-label="旅程补充说明" rows="2" maxlength="4096" placeholder="说明适用范围、准入前提或风控要求" />
          </label>

          <!-- Context Reads & Completion Criteria -->
          <section v-if="trackedEntity" class="sub-card" aria-label="上下文属性与完成判据">
            <div class="sub-head">
              <strong>上下文读取属性（{{ trackedEntity.label }}）</strong>
              <label class="inline-check">
                <input v-model="form.approval_required" type="checkbox" />
                所有阶段行动要求审批门禁
              </label>
            </div>
            <div class="prop-toggles">
              <button
                v-for="p in trackedEntity.properties"
                :key="p.key"
                type="button"
                class="toggle-chip"
                :class="{ selected: form.reads.includes(`${trackedEntity.key}.${p.key}`) }"
                @click="toggleRead(`${trackedEntity.key}.${p.key}`)"
              >
                {{ p.label }} <code>{{ p.key }}</code>
              </button>
            </div>
            <div class="pair">
              <label>
                完成判据字段（选填）
                <select v-model="form.success_field" aria-label="完成判据字段">
                  <option value="">不绑定字段判据</option>
                  <option v-for="p in trackedEntity.properties" :key="p.key" :value="p.key">{{ p.label }} · {{ p.key }}</option>
                </select>
              </label>
              <label>
                期望完成状态值（选填）
                <input v-model.trim="form.success_value" aria-label="期望完成状态值" :disabled="!form.success_field" placeholder="如 approved（留空表示非空即达成）" />
              </label>
            </div>
          </section>

          <!-- Stages & Action Bindings -->
          <section class="sub-card" aria-label="阶段与行动编排">
            <div class="sub-head">
              <strong>推进阶段与行动挂载 · {{ form.stages.length }}</strong>
              <button type="button" class="btn small" @click="addStage">＋ 新增阶段</button>
            </div>

            <div v-for="(st, idx) in form.stages" :key="idx" class="stage-editor">
              <div class="stage-editor-head">
                <span class="step-num">{{ idx + 1 }}</span>
                <div class="stage-inputs">
                  <label>
                    阶段名称
                    <input v-model.trim="st.name" :aria-label="'阶段名称 ' + (idx + 1)" required placeholder="如 尽调核验" />
                  </label>
                  <label>
                    阶段标识
                    <input v-model.trim="st.id" :aria-label="'阶段标识 ' + (idx + 1)" required pattern="[A-Za-z_][A-Za-z0-9_]*" placeholder="due_diligence" />
                  </label>
                  <label>
                    阶段说明（选填）
                    <input v-model.trim="st.description" :aria-label="'阶段说明 ' + (idx + 1)" placeholder="阶段执行要点" />
                  </label>
                </div>
                <button
                  type="button"
                  class="btn small danger-text"
                  :disabled="form.stages.length < 2"
                  :aria-label="'移除阶段 ' + (st.name || idx + 1)"
                  @click="removeStage(idx)"
                >
                  移除
                </button>
              </div>

              <div class="stage-bind-row">
                <small>授权执行行动：</small>
                <div v-if="draft.actions.length" class="prop-toggles">
                  <button
                    v-for="act in sortedActionsForJourney"
                    :key="act.key"
                    type="button"
                    class="toggle-chip"
                    :class="{ selected: st.action_refs.includes(act.key) }"
                    @click="toggleStageAction(st, act.key)"
                  >
                    <OntologyBadge :kind="act.key" resource="action" :size="14" />
                    {{ act.label }} <code>{{ act.key }}</code>
                  </button>
                </div>
                <small v-else class="muted">当前草稿暂无行动类型，可先前往「行动类型」创建后挂载。</small>
              </div>

              <div v-if="otherStages(st.id).length" class="stage-bind-row">
                <small>完成后可流转至：</small>
                <div class="prop-toggles">
                  <button
                    v-for="other in otherStages(st.id)"
                    :key="other.id"
                    type="button"
                    class="toggle-chip"
                    :class="{ selected: (st.next_stages || []).includes(other.id) }"
                    @click="toggleNextStage(st, other.id)"
                  >
                    → {{ other.name || other.id }} (<code>{{ other.id }}</code>)
                  </button>
                </div>
              </div>
            </div>
          </section>
        </div>

        <p v-if="formError" role="alert" class="modal-err">{{ formError }}</p>

        <footer class="modal-foot">
          <button type="button" class="btn" :disabled="saving" @click="closeModal">取消</button>
          <button
            type="submit"
            class="btn primary"
            :disabled="saving || !form.key.trim() || !form.label.trim() || !form.tracked_object_type || !form.objective.trim()"
          >
            {{ saving ? '正在保存…' : '保存旅程草稿' }}
          </button>
        </footer>
      </form>
    </dialog>

    <OntologyPublishModal v-if="publishingDraft && draft" :draft="draft" @close="publishingDraft = false" @published="onPublished" />
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, shallowRef } from 'vue'
import { useRoute } from 'vue-router'
import { useMessage } from 'naive-ui'
import {
  getFactoryWorkspaceCognition,
  getFactoryWorkspaceDraft,
  listFactoryWorkspaceReleases,
  listFactoryWorkspaces,
  type FactoryReleaseRecord,
  type FactoryWorkspaceRecord,
} from '../api/factoryWorkspace.api'
import { groupScope } from '../api/groups.api'
import {
  getOntologyDraft,
  saveOntologyDraft,
  type DesignJourney,
  type JourneyStage,
  type OntologyDraft,
  type PublishOntologyResponse,
} from '../api/ontologyDesign.api'
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import OntologyPublishModal from '../components/OntologyPublishModal.vue'
import { knownObjectKinds } from '../composables/objectTone'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import { ServiceStateEnum } from '../types'

type JourneyTab = 'all' | 'ontology' | 'draft'

interface UnifiedJourneyItem {
  uid: string
  kind: 'ontology' | 'workspace'
  key: string
  label: string
  objective: string
  trackedObject: string
  subjectType?: string
  reads: string[]
  approvalRequired: boolean
  successField?: string
  successValue?: string
  stages: JourneyStage[]
  changed: boolean
  published: boolean
  projectMeta?: string
  raw?: DesignJourney
}

const route = useRoute()
const message = useMessage()
const context = computed(() => workspaceQuery(route.query))
const focusedJourney = computed(() => String(route.query.journey || ''))

const draft = shallowRef<OntologyDraft>()
const workspaceItems = ref<UnifiedJourneyItem[]>([])
const search = ref('')
const activeTab = ref<JourneyTab>('all')
const objectFilter = ref('')
const loading = ref(false)
const error = ref('')
const publishingDraft = ref(false)

const modal = ref<HTMLDialogElement>()
const editorOpen = ref(false)
const saving = ref(false)
const formError = ref('')

const tabs: Array<{ key: JourneyTab; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'ontology', label: '本体契约' },
  { key: 'draft', label: '待发布/候选' },
]

const form = reactive<{
  action: 'create' | 'update'
  key: string
  label: string
  description: string
  tracked_object_type: string
  subject_type: string
  objective: string
  reads: string[]
  approval_required: boolean
  success_field: string
  success_value: string
  stages: JourneyStage[]
}>({
  action: 'create',
  key: '',
  label: '',
  description: '',
  tracked_object_type: '',
  subject_type: '',
  objective: '',
  reads: [],
  approval_required: true,
  success_field: '',
  success_value: '',
  stages: [],
})

const rank = (kind = '') => Object.keys(knownObjectKinds).indexOf(kind) + 1 || 99
const orderedEntities = computed(() => [...(draft.value?.entities ?? [])].sort((a, b) => rank(a.key) - rank(b.key)))
const entityLabelMap = computed(() => new Map((draft.value?.entities ?? []).map(e => [e.key, e.label])))
const actionLabelMap = computed(() => new Map((draft.value?.actions ?? []).map(a => [a.key, a.label])))
const entityLabel = (key: string) => entityLabelMap.value.get(key) || key
const actionLabel = (key: string) => actionLabelMap.value.get(key) || key

const trackedEntity = computed(() => draft.value?.entities.find(e => e.key === form.tracked_object_type))
const sortedActionsForJourney = computed(() =>
  [...(draft.value?.actions ?? [])].sort((a, b) =>
    (a.target_entity === form.tracked_object_type ? -1 : b.target_entity === form.tracked_object_type ? 1 : 0),
  ),
)

const ontologyItems = computed<UnifiedJourneyItem[]>(() =>
  (draft.value?.journeys ?? []).map(j => ({
    uid: `ontology:${j.key}`,
    kind: 'ontology',
    key: j.key,
    label: j.label,
    objective: j.objective || j.description || '围绕核心业务对象分阶段推进业务目标。',
    trackedObject: j.tracked_object_type,
    subjectType: j.subject_type,
    reads: j.reads || [],
    approvalRequired: j.approval_required,
    successField: j.success_field,
    successValue: j.success_value,
    stages: j.stages || [],
    changed: j.changed,
    published: !j.changed,
    raw: j,
  })),
)

const allItems = computed(() => [...ontologyItems.value, ...workspaceItems.value])

function tabCount(key: JourneyTab): number {
  if (key === 'all') return allItems.value.length
  if (key === 'ontology') return ontologyItems.value.length
  return allItems.value.filter(i => i.changed || !i.published).length
}

const filteredItems = computed(() => {
  const kw = search.value.trim().toLowerCase()
  return allItems.value.filter(item => {
    if (activeTab.value === 'ontology' && item.kind !== 'ontology') return false
    if (activeTab.value === 'draft' && !item.changed && item.published) return false
    if (objectFilter.value && item.trackedObject !== objectFilter.value && item.subjectType !== objectFilter.value) return false
    if (!kw) return true
    const hay = [
      item.label, item.key, item.objective, item.trackedObject, entityLabel(item.trackedObject),
      item.subjectType || '', item.projectMeta || '',
      ...item.reads,
      ...item.stages.flatMap(s => [s.id, s.name, ...s.action_refs, ...s.action_refs.map(actionLabel)]),
    ].join(' ').toLowerCase()
    return hay.includes(kw)
  })
})

const journeyPage = useLocalList(() => filteredItems.value, () => [search.value, activeTab.value, objectFilter.value])

function clearFilters() {
  search.value = ''
  activeTab.value = 'all'
  objectFilter.value = ''
}

function parseCandidates(raw: string | undefined): Array<Record<string, unknown>> {
  if (!raw) return []
  try {
    const parsed = JSON.parse(raw) as { candidates?: Array<Record<string, unknown>>; changes?: Array<Record<string, unknown>> }
    return Array.isArray(parsed.candidates) ? parsed.candidates : Array.isArray(parsed.changes) ? parsed.changes : []
  } catch {
    return []
  }
}

function rowFromCandidate(candidate: Record<string, unknown>, project: FactoryWorkspaceRecord, revision: string, published: boolean): UnifiedJourneyItem | null {
  if (String(candidate.kind || candidate.primitive_kind || '').toLowerCase() !== 'journey') return null
  const payload = (candidate.payload && typeof candidate.payload === 'object' ? candidate.payload : {}) as Record<string, unknown>
  const title = String(candidate.title || candidate.name || payload.name || candidate.id || '未命名 Journey')
  const key = String(candidate.id || title)
  return {
    uid: `ws:${project.id}:${key}:${revision || 'draft'}:${published ? 'pub' : 'draft'}`,
    kind: 'workspace',
    key,
    label: title,
    objective: String(candidate.reason || candidate.description || payload.goal || '围绕业务对象推进长期目标'),
    trackedObject: String(payload.tracked_object_type || payload.tracked_object_ref || payload.object_type || '待补充'),
    reads: [],
    approvalRequired: false,
    stages: [],
    changed: false,
    published,
    projectMeta: `${project.name} · ${revision || 'draft'}`,
  }
}

async function loadProjectRows(project: FactoryWorkspaceRecord): Promise<UnifiedJourneyItem[]> {
  const result = await getFactoryWorkspaceDraft(project.id)
  const draftRaw = result.state === ServiceStateEnum.Ready ? result.data?.cognitions?.find(item => item.key === 'primitive_draft')?.value : undefined
  const draftRevision = draftRaw ? (() => { try { return String((JSON.parse(draftRaw) as { revision?: string }).revision || 'draft') } catch { return 'draft' } })() : 'draft'
  const draftRows = parseCandidates(draftRaw).map(c => rowFromCandidate(c, project, draftRevision, false)).filter((r): r is UnifiedJourneyItem => !!r)
  const releaseResult = await listFactoryWorkspaceReleases(project.id)
  if (releaseResult.state !== ServiceStateEnum.Ready || !releaseResult.data) return draftRows
  const releaseRows: UnifiedJourneyItem[] = []
  for (const release of releaseResult.data as FactoryReleaseRecord[]) {
    const manifest = await getFactoryWorkspaceCognition(project.id, release.release_id)
    if (manifest.state !== ServiceStateEnum.Ready) continue
    const raw = manifest.data?.cognitions?.find(item => item.key === 'release_manifest')?.value
    let candidates: Array<Record<string, unknown>> = []
    if (raw) {
      try { candidates = (JSON.parse(raw) as { candidates?: Array<Record<string, unknown>> }).candidates || [] } catch { candidates = [] }
    }
    releaseRows.push(...candidates.map(c => rowFromCandidate(c, project, release.revision, true)).filter((r): r is UnifiedJourneyItem => !!r))
  }
  return [...draftRows, ...releaseRows]
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [ontRes, wsRes] = await Promise.allSettled([getOntologyDraft(), listFactoryWorkspaces()])
    if (ontRes.status === 'fulfilled') {
      draft.value = ontRes.value
    } else {
      error.value = ontRes.reason instanceof Error ? ontRes.reason.message : '无法读取本体旅程草稿。'
    }
    if (wsRes.status === 'fulfilled' && wsRes.value.state === ServiceStateEnum.Ready && wsRes.value.data) {
      const grouped = await Promise.all(wsRes.value.data.map(loadProjectRows))
      workspaceItems.value = grouped.flat()
    } else {
      workspaceItems.value = []
    }
  } finally {
    loading.value = false
  }
}

async function openCreate() {
  if (!draft.value) return
  formError.value = ''
  form.action = 'create'
  form.key = ''
  form.label = ''
  form.description = ''
  form.tracked_object_type = objectFilter.value || orderedEntities.value[0]?.key || ''
  form.subject_type = ''
  form.objective = ''
  form.reads = []
  form.approval_required = true
  form.success_field = ''
  form.success_value = ''
  form.stages = [
    { id: 'intake', name: '受理与核验', description: '', action_refs: [], next_stages: ['decision'] },
    { id: 'decision', name: '审批与落库', description: '', action_refs: [], next_stages: [] },
  ]
  editorOpen.value = true
  await nextTick()
  modal.value?.showModal()
}

async function openEdit(j: DesignJourney) {
  formError.value = ''
  form.action = 'update'
  form.key = j.key
  form.label = j.label
  form.description = j.description
  form.tracked_object_type = j.tracked_object_type
  form.subject_type = j.subject_type || ''
  form.objective = j.objective
  form.reads = [...(j.reads || [])]
  form.approval_required = j.approval_required
  form.success_field = j.success_field || ''
  form.success_value = j.success_value || ''
  form.stages = j.stages.map(st => ({
    id: st.id,
    name: st.name,
    description: st.description || '',
    action_refs: [...(st.action_refs || [])],
    next_stages: [...(st.next_stages || [])],
  }))
  editorOpen.value = true
  await nextTick()
  modal.value?.showModal()
}

function closeModal() {
  if (!saving.value) editorOpen.value = false
}

function onTrackedObjectChange() {
  const prefix = form.tracked_object_type + '.'
  form.reads = form.reads.filter(r => r.startsWith(prefix))
  form.success_field = ''
  form.success_value = ''
}

function toggleRead(qualified: string) {
  const idx = form.reads.indexOf(qualified)
  if (idx >= 0) form.reads.splice(idx, 1)
  else form.reads.push(qualified)
}

function addStage() {
  const nextNum = form.stages.length + 1
  const newId = `stage_${nextNum}`
  const prev = form.stages[form.stages.length - 1]
  if (prev && (!prev.next_stages || !prev.next_stages.length)) {
    prev.next_stages = [newId]
  }
  form.stages.push({ id: newId, name: '', description: '', action_refs: [], next_stages: [] })
}

function removeStage(idx: number) {
  const removedId = form.stages[idx]?.id
  form.stages.splice(idx, 1)
  if (removedId) {
    for (const st of form.stages) {
      if (st.next_stages) st.next_stages = st.next_stages.filter(n => n !== removedId)
    }
  }
}

function otherStages(currentId: string) {
  return form.stages.filter(st => st.id && st.id !== currentId)
}

function toggleStageAction(st: JourneyStage, actionKey: string) {
  const idx = st.action_refs.indexOf(actionKey)
  if (idx >= 0) st.action_refs.splice(idx, 1)
  else st.action_refs.push(actionKey)
}

function toggleNextStage(st: JourneyStage, nextId: string) {
  if (!st.next_stages) st.next_stages = []
  const idx = st.next_stages.indexOf(nextId)
  if (idx >= 0) st.next_stages.splice(idx, 1)
  else st.next_stages.push(nextId)
}

async function submitForm() {
  if (!draft.value || saving.value) return
  saving.value = true
  formError.value = ''
  try {
    const validStageIds = new Set(form.stages.map(s => s.id.trim()).filter(Boolean))
    const saved = await saveOntologyDraft(
      draft.value,
      {
        action: form.action,
        kind: 'journey',
        key: form.key.trim(),
        label: form.label.trim(),
        description: form.description.trim(),
        tracked_object_type: form.tracked_object_type,
        subject_type: form.subject_type,
        objective: form.objective.trim(),
        reads: form.reads,
        requires_approval: form.approval_required,
        success_field: form.success_field,
        success_value: form.success_field ? form.success_value.trim() : '',
        stages: form.stages.map(st => ({
          id: st.id.trim(),
          name: st.name.trim(),
          description: st.description?.trim() || '',
          action_refs: st.action_refs,
          next_stages: (st.next_stages || []).filter(n => n !== st.id.trim() && validStageIds.has(n)),
        })),
      },
      groupScope(route.query),
    )
    draft.value = saved
    editorOpen.value = false
    message.success(`业务旅程契约已保存 · 修订 ${saved.revision}`)
  } catch (reason) {
    formError.value = reason instanceof Error ? reason.message : '保存业务旅程失败，请核对后重试。'
  } finally {
    saving.value = false
  }
}

async function confirmDelete(j: DesignJourney) {
  if (!draft.value) return
  try {
    const saved = await saveOntologyDraft(
      draft.value,
      { action: 'delete', kind: 'journey', key: j.key, label: j.label },
      groupScope(route.query),
    )
    draft.value = saved
    message.success(`已移除业务旅程「${j.label}」 · 修订 ${saved.revision}`)
  } catch (reason) {
    message.error(reason instanceof Error ? reason.message : '移除业务旅程失败。')
  }
}

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  draft.value = next
  message.success(`生效本体已更新至 ${next.version} · 基线 ${next.base.slice(0, 8)}`)
}

onMounted(load)
</script>

<style scoped>
.journey-catalog-page {
  --soft: #f3f5f8;
  --surface: #ffffff;
  --surface-2: #f7f9fc;
  --ink-main: #18263b;
  --ink-sub: #54667a;
  --border: #dee4eb;
  --accent: #225bda;
  --danger: #c62828;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(12px, 1.8vw, 24px);
  color: var(--ink-main);
  background: var(--soft);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .journey-catalog-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151e2c;
  --ink-main: #e6edf6;
  --ink-sub: #a3b2c7;
  --border: #313e52;
  --accent: #8cb4ff;
  --danger: #f87171;
}
* { box-sizing: border-box; }
h1, h2, p { margin: 0; }
h1 { font-size: 18px; font-weight: 680; }
.bar, .title-group, .bar-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.sub, .intro, .muted, small { color: var(--ink-sub); font-size: 12px; }
.intro { margin: 6px 0 11px; }
.pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
  font-size: 11.5px;
}
.pill.dirty {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 30%, var(--border));
  font-weight: 600;
}
.pill.pub {
  color: #059669;
  border-color: rgba(5, 150, 105, 0.3);
}
.btn, .ghost-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  border-radius: 6px;
  padding: 6px 12px;
  font: 550 12.5px/1.4 inherit;
  text-decoration: none;
  cursor: pointer;
}
.btn:hover:enabled, .ghost-link:hover { border-color: var(--accent); color: var(--accent); }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #ffffff; }
html[data-theme='dark'] .btn.primary { color: #0f172a; }
.btn.publish-btn { border-color: color-mix(in srgb, var(--accent) 40%, var(--border)); color: var(--accent); background: var(--wash); }
.btn.small { padding: 4px 9px; font-size: 12px; }
.btn:disabled { opacity: 0.52; cursor: not-allowed; }
.danger-text { color: var(--danger); }
.clear-btn { border: 0; background: none; color: var(--accent); cursor: pointer; font: 550 12px/1.4 inherit; }
.search {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 40px;
  padding: 0 12px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: var(--ink-sub);
}
.search:focus-within { border-color: var(--accent); }
.search svg { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 1.85; flex: none; }
.search input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink-main);
  font: inherit;
}
.filters {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 10px;
}
.filters button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 9px;
  border: 1px solid transparent;
  border-radius: 5px;
  background: transparent;
  color: var(--ink-main);
  font: 12px/1.3 inherit;
  cursor: pointer;
}
.filters button:hover { background: var(--surface); }
.filters button.active {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 22%, transparent);
  font-weight: 650;
}
.count { font-size: 11px; color: var(--ink-sub); }
.sep { color: var(--border); padding: 0 3px; }
.notice-banner, .empty-box {
  margin-top: 12px;
  padding: 24px 16px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  text-align: center;
  color: var(--ink-sub);
}
.notice-banner { color: var(--danger); }
.empty-box { display: grid; justify-items: center; gap: 6px; }
.empty-box strong { color: var(--ink-main); font-size: 14px; }
.catalog { margin-top: 12px; display: grid; gap: 10px; }
.journey-list { display: grid; gap: 10px; }
.journey-card {
  padding: 15px 16px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  display: grid;
  gap: 10px;
}
.journey-card.focused { border-color: var(--accent); box-shadow: 0 0 0 2px var(--wash); }
.card-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.card-id { display: flex; align-items: flex-start; gap: 10px; min-width: 0; }
.title-line, .meta-line { display: flex; align-items: center; flex-wrap: wrap; gap: 6px 8px; }
.title-line strong { font-size: 14.5px; font-weight: 660; }
.meta-line { margin-top: 4px; font-size: 12px; color: var(--ink-sub); }
code { font: 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--ink-sub); }
.obj-chip, .act-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  text-decoration: none;
  font-size: 12px;
  font-weight: 560;
}
.obj-chip:hover, .act-chip:hover { border-color: var(--accent); color: var(--accent); }
.gov-tag, .goal-tag, .read-chip {
  padding: 1px 7px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11.5px;
}
.card-actions { display: flex; gap: 6px; flex-wrap: wrap; }
.objective { font-size: 13px; color: var(--ink-main); }
.reads-row { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.stage-track {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
}
.stage-node {
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--surface-2);
  display: grid;
  align-content: start;
  gap: 6px;
}
.stage-top { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.step-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--wash);
  color: var(--accent);
  font-size: 11.5px;
  font-weight: 700;
  flex: none;
}
.stage-desc { font-size: 12px; color: var(--ink-sub); }
.stage-actions { display: flex; flex-wrap: wrap; gap: 5px; }
.next-line { font-size: 11.5px; color: var(--ink-sub); }

/* Modal */
.journey-dialog {
  position: fixed;
  inset: 0;
  margin: auto;
  padding: 0;
  width: min(780px, 95vw);
  max-height: 90dvh;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
  color: var(--ink-main);
  box-shadow: 0 24px 80px rgba(15, 23, 42, 0.25);
}
.journey-dialog::backdrop { background: rgba(15, 23, 42, 0.45); }
.journey-dialog form { display: flex; flex-direction: column; max-height: 90dvh; }
.modal-head, .modal-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 15px 20px;
  border-bottom: 1px solid var(--border);
}
.modal-foot { border-bottom: 0; border-top: 1px solid var(--border); justify-content: flex-end; }
.kicker { font-size: 12px; color: var(--ink-sub); }
.modal-head h2 { font-size: 17px; font-weight: 680; margin-top: 2px; }
.close-btn {
  width: 30px;
  height: 30px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: var(--ink-sub);
  font-size: 18px;
  cursor: pointer;
}
.modal-body {
  padding: 16px 20px;
  overflow-y: auto;
  display: grid;
  gap: 12px;
}
.pair { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
label { display: grid; gap: 4px; font-size: 12.5px; font-weight: 560; min-width: 0; }
.modal-body input:not([type='checkbox']), .modal-body select, .modal-body textarea {
  width: 100%;
  min-width: 0;
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: var(--ink-main);
  font: 13px/1.4 inherit;
}
.sub-card {
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  display: grid;
  gap: 10px;
}
.sub-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.inline-check { display: inline-flex; align-items: center; gap: 6px; font-weight: 500; }
.prop-toggles { display: flex; flex-wrap: wrap; gap: 6px; }
.toggle-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 9px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: var(--ink-main);
  font: 12px/1.3 inherit;
  cursor: pointer;
}
.toggle-chip.selected {
  border-color: var(--accent);
  background: var(--wash);
  color: var(--accent);
  font-weight: 600;
}
.stage-editor {
  padding: 11px 12px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--surface);
  display: grid;
  gap: 9px;
}
.stage-editor-head { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; gap: 10px; align-items: start; }
.stage-inputs { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 0.9fr) minmax(0, 1.2fr); gap: 8px; }
.stage-bind-row { display: grid; gap: 5px; }
.modal-err {
  margin: 0 20px 8px;
  padding: 8px 12px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--danger) 10%, var(--surface));
  border: 1px solid color-mix(in srgb, var(--danger) 35%, var(--border));
  color: var(--danger);
  font-size: 12.5px;
}
@media (max-width: 680px) {
  .pair, .stage-inputs { grid-template-columns: minmax(0, 1fr); }
  .stage-editor-head { grid-template-columns: minmax(0, 1fr); }
}
</style>
