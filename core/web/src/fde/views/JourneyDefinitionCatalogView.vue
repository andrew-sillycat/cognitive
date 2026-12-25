<template>
  <section class="journey-catalog-page oma-page" aria-label="智能体旅程">
    <!-- ======================================================================= -->
    <!-- STATE 1: PALANTIR OMA FULL-WIDTH BORDERLESS CATALOG TABLE               -->
    <!-- ======================================================================= -->
    <template v-if="!selectedDetailJourney">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>智能体旅程</h1>
          <span class="oma-count">({{ filteredItems.length }})</span>
          <span v-if="draft" class="oma-badge" :class="draft.dirty ? 'pending' : 'ok'">
            {{ draft.can_write ? (draft.dirty ? `草稿修订 ${draft.revision}` : '与生效模型一致') : '只读' }}
          </span>
        </div>

        <div class="oma-tools">
          <select v-model="activeTab" class="oma-select" aria-label="旅程状态筛选">
            <option v-for="tab in tabs" :key="tab.key" :value="tab.key">
              {{ tab.label }} ({{ tabCount(tab.key) }})
            </option>
          </select>

          <select v-if="orderedEntities.length" v-model="objectFilter" class="oma-select" aria-label="按跟踪对象筛选">
            <option value="">全部跟踪对象</option>
            <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }}</option>
          </select>

          <label class="oma-search">
            <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input v-model="search" type="search" placeholder="搜索旅程名称、标识或行动…" aria-label="搜索 Journey" />
            <button v-if="search || activeTab !== 'all' || objectFilter" type="button" class="clear-btn" @click="clearFilters">
              ×
            </button>
          </label>

          <button v-if="draft?.can_write && draft.dirty" type="button" class="oma-btn" @click="publishingDraft = true">
            预检并发布
          </button>
          <button class="oma-btn" type="button" :disabled="loading" @click="load">{{ loading ? '读取中…' : '刷新' }}</button>
          <button v-if="draft?.can_write" type="button" class="oma-btn primary" :disabled="!draft.entities.length" @click="openCreate">
            ＋ 新建业务旅程
          </button>
        </div>
      </header>

      <div v-if="error" class="notice-banner" role="alert">{{ error }}</div>

      <div v-if="loading && !draft" class="oma-empty" role="status">正在读取本体生命周期契约与项目空间定义…</div>
      <div v-else-if="!filteredItems.length" class="oma-empty" role="status">
        <OntologyBadge resource="journey" :size="32" />
        <strong>{{ allItems.length ? '没有匹配的业务旅程定义' : '当前本体尚未定义业务旅程契约' }}</strong>
        <span>{{ allItems.length ? '请尝试更换关键词或清除筛选条件。' : '点击右上角「＋ 新建业务旅程」，绑定核心跟踪对象并编排各阶段的授权行动。' }}</span>
      </div>

      <template v-else>
        <div class="oma-table-wrap">
          <table class="oma-table" aria-label="智能体旅程目录表">
            <thead>
              <tr>
                <th>旅程名称</th>
                <th>跟踪核心对象</th>
                <th>关联主体</th>
                <th>阶段与挂载行动</th>
                <th>完成判据</th>
                <th>门禁策略</th>
                <th>状态</th>
                <th class="col-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="item in journeyPage.items"
                :key="item.uid"
                @click="openJourneyDetail(item.key)"
              >
                <td>
                  <div class="oma-name-cell">
                    <OntologyBadge :kind="item.key" resource="journey" :size="24" />
                    <div class="oma-name-stack">
                      <strong>{{ item.label }}</strong>
                      <code>{{ item.key }}</code>
                    </div>
                  </div>
                </td>
                <td>
                  <span v-if="item.trackedObject && item.trackedObject !== '待补充'" class="inline-obj">
                    <OntologyBadge :kind="item.trackedObject" :size="16" />
                    <span>{{ entityLabel(item.trackedObject) }}</span>
                  </span>
                  <span v-else class="muted">未声明</span>
                </td>
                <td>
                  <span v-if="item.subjectType" class="inline-obj">
                    <OntologyBadge :kind="item.subjectType" :size="16" />
                    <span>{{ entityLabel(item.subjectType) }}</span>
                  </span>
                  <span v-else class="muted">—</span>
                </td>
                <td>
                  <div class="stage-summary-cell">
                    <span>{{ item.stages.length }} 个阶段</span>
                    <span
                      v-for="actKey in item.stages.flatMap(s => s.action_refs).slice(0, 2)"
                      :key="actKey"
                      class="act-chip mini-act"
                    >
                      {{ actionLabel(actKey) }}
                    </span>
                  </div>
                </td>
                <td>
                  <code v-if="item.successField" class="oma-mono">
                    {{ item.successField }}{{ item.successValue ? ` = ${item.successValue}` : ' 非空' }}
                  </code>
                  <span v-else class="muted">—</span>
                </td>
                <td>
                  <span>{{ item.approvalRequired ? '全阶段人工审批' : '条件自动流转' }}</span>
                </td>
                <td>
                  <span v-if="item.changed" class="oma-badge pending">草稿已改动</span>
                  <span v-else-if="item.kind === 'ontology'" class="oma-badge ok">本体契约</span>
                  <span v-else class="oma-badge">{{ item.published ? '已发布' : '候选' }}</span>
                </td>
                <td class="col-right" @click.stop>
                  <div class="row-btns">
                    <button
                      v-if="item.kind === 'ontology' && draft?.can_write && item.raw"
                      type="button"
                      class="oma-btn"
                      :aria-label="'编辑旅程 ' + item.key"
                      @click="openEdit(item.raw)"
                    >
                      编辑
                    </button>
                    <button
                      v-if="item.kind === 'ontology' && draft?.can_write && item.raw"
                      type="button"
                      class="oma-btn danger"
                      :aria-label="'删除旅程 ' + item.key"
                      @click="confirmDelete(item.raw)"
                    >
                      删除
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <ListPagination v-bind="journeyPage.controls" label="业务旅程分页" />
      </template>
    </template>

    <!-- ======================================================================= -->
    <!-- STATE 2: PALANTIR OMA SINGLE-JOURNEY DETAIL (Sectioned via Left Rail)   -->
    <!-- ======================================================================= -->
    <template v-else>
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>{{ journeyTabTitle }}</h1>
          <code class="oma-mono">{{ selectedDetailJourney.key }}</code>
          <span class="oma-badge" :class="selectedDetailJourney.changed ? 'pending' : 'ok'">
            {{ selectedDetailJourney.changed ? '草稿已改动' : '本体契约' }}
          </span>
        </div>

        <div class="oma-tools">
          <button
            v-if="selectedDetailJourney.kind === 'ontology' && draft?.can_write && selectedDetailJourney.raw"
            type="button"
            class="oma-btn"
            :aria-label="'编辑旅程 ' + selectedDetailJourney.key"
            @click="openEdit(selectedDetailJourney.raw)"
          >
            编辑契约
          </button>
          <button
            v-if="selectedDetailJourney.kind === 'ontology' && draft?.can_write && selectedDetailJourney.raw"
            type="button"
            class="oma-btn danger"
            :aria-label="'删除旅程 ' + selectedDetailJourney.key"
            @click="confirmDelete(selectedDetailJourney.raw)"
          >
            删除
          </button>
          <button v-if="draft?.can_write && draft.dirty" type="button" class="oma-btn primary" @click="publishingDraft = true">
            预检并发布
          </button>
        </div>
      </header>

      <div v-if="error" class="notice-banner" role="alert">{{ error }}</div>

      <!-- Sub-tab 1: 概览与完成判据 -->
      <div v-if="detailTab === 'overview'" class="oma-section-body">
        <p class="detail-objective">{{ selectedDetailJourney.objective }}</p>

        <div class="oma-kv-table">
          <div class="oma-kv-cell">
            <span>旅程名称</span>
            <b>{{ selectedDetailJourney.label }}</b>
          </div>
          <div class="oma-kv-cell">
            <span>唯一标识</span>
            <code>{{ selectedDetailJourney.key }}</code>
          </div>
          <div class="oma-kv-cell">
            <span>跟踪核心对象</span>
            <router-link
              v-if="selectedDetailJourney.trackedObject && selectedDetailJourney.trackedObject !== '待补充'"
              class="inline-obj link"
              :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: selectedDetailJourney.trackedObject } }"
            >
              <OntologyBadge :kind="selectedDetailJourney.trackedObject" :size="16" />
              <span>{{ entityLabel(selectedDetailJourney.trackedObject) }} ({{ selectedDetailJourney.trackedObject }})</span>
            </router-link>
            <b v-else>未声明</b>
          </div>
          <div class="oma-kv-cell">
            <span>关联主体对象</span>
            <b v-if="selectedDetailJourney.subjectType">{{ entityLabel(selectedDetailJourney.subjectType) }} ({{ selectedDetailJourney.subjectType }})</b>
            <b v-else>—</b>
          </div>
          <div class="oma-kv-cell">
            <span>完成判据</span>
            <code>{{ selectedDetailJourney.successField ? `${selectedDetailJourney.successField}${selectedDetailJourney.successValue ? ' = ' + selectedDetailJourney.successValue : ' 非空'}` : '人工结案' }}</code>
          </div>
          <div class="oma-kv-cell">
            <span>执行门禁等级</span>
            <b>{{ selectedDetailJourney.approvalRequired ? '全阶段人工审批门禁' : '条件自动流转' }}</b>
          </div>
        </div>
      </div>

      <!-- Sub-tab 2: 生命周期阶段与挂载行动 -->
      <div v-else-if="detailTab === 'stages'" class="oma-section-body">
        <div v-if="selectedDetailJourney.stages.length" class="stage-track" aria-label="旅程推进阶段">
          <template v-for="(st, idx) in selectedDetailJourney.stages" :key="st.id">
            <div class="stage-node" :class="{ terminal: !st.next_stages?.length && idx === selectedDetailJourney.stages.length - 1 }">
              <div class="stage-top">
                <span class="stage-badge" :class="stageTone(idx, selectedDetailJourney.stages.length)">
                  阶段 {{ String(idx + 1).padStart(2, '0') }}
                </span>
                <code class="stage-id">{{ st.id }}</code>
              </div>
              <strong class="stage-title">{{ st.name }}</strong>
              <p v-if="st.description" class="stage-desc">{{ st.description }}</p>

              <div class="mounted-block">
                <small class="mounted-label">{{ st.action_refs.length ? '挂载行动' : '终态 / 观测契约' }}</small>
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
                <div v-else class="terminal-box">
                  <span>✓ 自动核验完成判据并锁定阶段状态</span>
                </div>
              </div>

              <footer class="stage-foot">
                <span>门禁：{{ selectedDetailJourney.approvalRequired ? '人工审批' : '条件流转' }}</span>
                <code v-if="st.next_stages?.length">→ {{ st.next_stages.join(' / ') }}</code>
                <code v-else>终态</code>
              </footer>
            </div>

            <div v-if="idx < selectedDetailJourney.stages.length - 1" class="stage-arrow" aria-hidden="true">→</div>
          </template>
        </div>
        <p v-else class="muted">当前旅程尚未配置推进阶段。</p>
      </div>

      <!-- Sub-tab 3: 只读上下文与状态护栏 -->
      <div v-else class="oma-section-body">
        <div class="oma-table-wrap">
          <table class="oma-table" aria-label="上下文只读属性白名单">
            <thead>
              <tr>
                <th>只读上下文属性白名单</th>
                <th>权限边界</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in selectedDetailJourney.reads" :key="r">
                <td><code class="oma-mono">{{ r }}</code></td>
                <td>仅限智能体在当前旅程上下文只读引用，禁止越权直写</td>
              </tr>
              <tr v-if="!selectedDetailJourney.reads.length">
                <td colspan="2" class="muted">未声明额外只读属性白名单</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- Visual Journey Contract Editor Modal -->
    <dialog v-if="editorOpen && draft" ref="modal" class="journey-dialog" aria-labelledby="journey-modal-title" @cancel.prevent="closeModal">
      <form :inert="saving" :aria-busy="saving" @submit.prevent="submitForm">
        <header class="modal-head">
          <div class="modal-title-row">
            <h2 id="journey-modal-title">{{ form.action === 'update' ? `编辑业务旅程 · ${form.key}` : '新建业务旅程契约' }}</h2>
            <span class="pill">共享草稿 · 修订 {{ draft.revision }}</span>
          </div>
          <button type="button" class="close-btn" aria-label="关闭" :disabled="saving" @click="closeModal">×</button>
        </header>

        <div class="modal-body">
          <div class="pair">
            <label>
              旅程名称
              <input
                v-model.trim="form.label"
                aria-label="旅程名称"
                required
                maxlength="256"
                placeholder="例如，企业授信尽调与批复旅程"
                @input="syncAutoJourneyKey"
              />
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
                @input="manualKeyEdited = true"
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
                <div v-if="(draft.actions ?? []).length" class="prop-toggles">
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
import { computed, inject, nextTick, onMounted, reactive, ref, shallowRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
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
import { useOntologyDetailNav } from '../composables/ontologyDetailNav'
import { definitionCountsKey, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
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
const router = useRouter()
const message = useMessage()
const context = computed(() => workspaceQuery(route.query))
const focusedJourney = computed(() => String(route.query.journey || ''))
const detailTab = ref<'overview' | 'stages' | 'guardrails'>('stages')
const defCounts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey, {})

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
const manualKeyEdited = ref(false)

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

function stageTone(idx: number, total: number): string {
  if (idx === total - 1 && total > 1) return 'final'
  return idx % 2 === 0 ? 'primary' : 'active'
}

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

const selectedDetailJourney = computed(() => {
  if (!focusedJourney.value) return undefined
  return allItems.value.find(i => i.key === focusedJourney.value)
})

const journeyTabTitle = computed(() => {
  if (detailTab.value === 'overview') return '概览与完成判据'
  if (detailTab.value === 'stages') return '生命周期阶段与行动'
  return '只读上下文与护栏'
})

function openJourneyDetail(key: string) {
  detailTab.value = 'stages'
  void router.replace({ query: { ...route.query, journey: key } })
}

function closeJourneyDetail() {
  const nextQuery = { ...route.query }
  delete nextQuery.journey
  void router.replace({ query: nextQuery })
}

useOntologyDetailNav(() => {
  const item = selectedDetailJourney.value
  if (!item) return null
  return {
    backLabel: '返回智能体旅程',
    title: item.label,
    subtitle: item.key,
    badgeKind: item.key,
    badgeResource: 'journey',
    statusLabel: item.changed ? '草稿' : '已生效',
    statusTone: item.changed ? 'pending' : 'ok',
    tabs: [
      { id: 'overview', label: '概览与完成判据', icon: 'M4 5h16v14H4zM8 9h8M8 13h5' },
      { id: 'stages', label: '生命周期阶段与行动', count: item.stages.length, icon: 'M4 12h16m-5-5 5 5-5 5' },
      { id: 'guardrails', label: '只读上下文与护栏', count: item.reads.length, icon: 'M12 3l7 4v5c0 4.5-3 8-7 9-4-1-7-4.5-7-9V7l7-4Z' }
    ],
    activeTab: detailTab.value,
    onBack: closeJourneyDetail,
    onSelectTab: (id) => { detailTab.value = id as 'overview' | 'stages' | 'guardrails' }
  }
})

function clearFilters() {
  search.value = ''
  activeTab.value = 'all'
  objectFilter.value = ''
}

function buildSuggestedJourneyKey(): string {
  const objSnake = (form.tracked_object_type || 'object')
    .replace(/([a-z0-9])([A-Z])/g, '$1_$2')
    .replace(/[^A-Za-z0-9]+/g, '_')
    .toLowerCase()
  const ascii = (form.label.match(/[A-Za-z][A-Za-z0-9]*/g) || []).join('_').toLowerCase().slice(0, 20)
  const existing = new Set((draft.value?.journeys ?? []).map(j => j.key.toLowerCase()))
  if (ascii.length >= 2) {
    const base = `journey_${objSnake}_${ascii}`
    if (!existing.has(base)) return base
  }
  let seq = 1
  while (existing.has(`journey_${objSnake}_${String(seq).padStart(2, '0')}`)) seq++
  return `journey_${objSnake}_${String(seq).padStart(2, '0')}`
}

function syncAutoJourneyKey() {
  if (form.action !== 'create' || manualKeyEdited.value) return
  form.key = buildSuggestedJourneyKey()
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
      syncOntologyDraftCounts(ontRes.value, defCounts, resourceCounts)
    } else {
      error.value = ontRes.reason instanceof Error ? ontRes.reason.message : '无法读取本体旅程草稿。'
    }
    if (wsRes.status === 'fulfilled' && wsRes.value.state === ServiceStateEnum.Ready && wsRes.value.data) {
      const grouped = await Promise.all(wsRes.value.data.map(loadProjectRows))
      workspaceItems.value = grouped.flat()
    } else {
      workspaceItems.value = []
    }
    resourceCounts.journeys = allItems.value.length
  } finally {
    loading.value = false
  }
}

async function openCreate() {
  if (!draft.value) return
  formError.value = ''
  manualKeyEdited.value = false
  form.action = 'create'
  form.label = ''
  form.description = ''
  form.tracked_object_type = objectFilter.value || orderedEntities.value[0]?.key || ''
  form.key = buildSuggestedJourneyKey()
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
  manualKeyEdited.value = true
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
  syncAutoJourneyKey()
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
    resourceCounts.journeys = allItems.value.length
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
    resourceCounts.journeys = allItems.value.length
    message.success(`已移除业务旅程「${j.label}」 · 修订 ${saved.revision}`)
  } catch (reason) {
    message.error(reason instanceof Error ? reason.message : '移除业务旅程失败。')
  }
}

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  draft.value = next
  resourceCounts.journeys = allItems.value.length
  message.success(`生效本体已更新至 ${next.version} · 基线 ${next.base.slice(0, 8)}`)
}

onMounted(load)
</script>

<style scoped>
.journey-catalog-page {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --ink-main: #182234;
  --ink-sub: #5a697e;
  --border: #dfe5ef;
  --accent: #225bda;
  --danger: #dc2626;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  color: var(--ink-main);
  background: var(--soft);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .journey-catalog-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151d2a;
  --ink-main: #e6edf6;
  --ink-sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
  --danger: #f87171;
}
* { box-sizing: border-box; }
h1, h2, p { margin: 0; }
code { font: 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--ink-sub); }

/* Hero Card */
.hero-card {
  display: grid;
  gap: 14px;
  padding: 18px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.025);
}
.bar, .title-group, .bar-tools, .filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
h1 { font-size: 20px; font-weight: 720; letter-spacing: -0.2px; }
.subtitle-chip {
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 12px;
}
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 11.5px;
  font-weight: 620;
}
.status-pill.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.11);
  border-color: rgba(16, 185, 129, 0.28);
}
html[data-theme='dark'] .status-pill.ok { color: #34d399; }
.status-pill.dirty {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 30%, var(--border));
}
.status-dot { width: 6.5px; height: 6.5px; border-radius: 999px; background: currentColor; }

.btn, .ghost-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  border-radius: 8px;
  padding: 6px 12px;
  font: 600 12.5px/1.3 inherit;
  text-decoration: none;
  cursor: pointer;
}
.btn:hover:enabled, .ghost-link:hover { border-color: var(--accent); color: var(--accent); background: var(--wash); }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #ffffff; }
.btn.primary:hover:enabled { filter: brightness(0.94); color: #ffffff; background: var(--accent); }
html[data-theme='dark'] .btn.primary { color: #0f172a; }
.btn.publish-btn { border-color: color-mix(in srgb, var(--accent) 40%, var(--border)); color: var(--accent); background: var(--wash); }
.btn.small { padding: 5px 10px; font-size: 12px; border-radius: 7px; }
.btn:disabled { opacity: 0.52; cursor: not-allowed; }
.danger-text { color: var(--danger); }
.clear-btn { border: 0; background: none; color: var(--accent); cursor: pointer; font: 600 12px/1 inherit; }

.filters { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.filters button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 11px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
  font: 560 12px/1.25 inherit;
  cursor: pointer;
}
.filters button.active {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 26%, transparent);
  font-weight: 650;
}
.obj-dot { width: 7.5px; height: 7.5px; border-radius: 999px; flex: none; }
.count { font-size: 11px; opacity: 0.85; }
.sep { color: var(--border); padding: 0 3px; }

.search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: min(330px, 100%);
  height: 35px;
  padding: 0 11px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
}
.search:focus-within { border-color: var(--accent); background: var(--surface); }
.search svg { width: 15px; height: 15px; fill: none; stroke: currentColor; stroke-width: 1.85; flex: none; }
.search input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink-main);
  font: 12.5px inherit;
}

.muted, small { color: var(--ink-sub); font-size: 12px; }
.notice-banner, .empty-box {
  margin-top: 14px;
  padding: 28px 18px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
  text-align: center;
  color: var(--ink-sub);
}
.notice-banner { color: var(--danger); }
.empty-box { display: grid; justify-items: center; gap: 8px; }
.empty-box strong { color: var(--ink-main); font-size: 14.5px; }

/* Journey Lifecycle Cards & Guardrail Rail */
.catalog { margin-top: 14px; flex: 1; display: flex; flex-direction: column; gap: 12px; min-height: 0; }
.empty-box { flex: 1; align-content: center; }
.journey-split {
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  min-height: 0;
}
@container (min-width: 1080px) {
  .journey-split { grid-template-columns: minmax(0, 1fr) 336px; }
}
.journey-main-col { display: flex; flex-direction: column; gap: 12px; min-width: 0; }
.journey-list { display: grid; gap: 12px; }
.journey-coverage-dock {
  margin-top: auto;
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface);
  display: grid;
  gap: 10px;
}
.j-dock-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px 12px;
}
.j-dock-head strong { font-size: 12.5px; font-weight: 660; color: var(--ink-main); }
.j-dock-head span { font-size: 11.5px; color: var(--ink-sub); }
.j-cov-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}
@media (max-width: 900px) {
  .j-cov-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
.j-cov-tile {
  display: grid;
  gap: 4px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  text-align: left;
  font: inherit;
  cursor: pointer;
}
.j-cov-tile:hover { border-color: var(--accent); }
.j-cov-tile.active { border-color: var(--accent); background: var(--wash); }
.j-cov-top { display: flex; align-items: center; justify-content: space-between; gap: 6px; }
.j-cov-obj { display: inline-flex; align-items: center; gap: 6px; min-width: 0; }
.j-cov-obj strong { font-size: 12px; font-weight: 650; color: var(--ink-main); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.j-cov-cnt { font-size: 11px; font-weight: 620; color: var(--accent); background: var(--wash); padding: 1px 7px; border-radius: 999px; flex: none; }
.j-cov-tile small { font-size: 11px; color: var(--ink-sub); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pager-pin { padding: 4px 12px; background: var(--surface); border: 1px solid var(--border); border-radius: 10px; }
.journey-guard-rail { display: flex; flex-direction: column; gap: 12px; min-width: 0; }
.guard-panel {
  display: flex;
  flex-direction: column;
  gap: 11px;
  padding: 16px 18px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
}
.guard-panel.grow { flex: 1; }
.guard-head { display: grid; gap: 3px; }
.guard-head h2, .guard-panel h3 { margin: 0; font-size: 14.5px; font-weight: 680; }
.guard-note { font-size: 12px; color: var(--ink-sub); line-height: 1.5; }
.guard-kv-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
.g-kv {
  display: grid;
  gap: 2px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.g-kv span { font-size: 11px; color: var(--ink-sub); }
.g-kv b { font-size: 12.5px; color: var(--ink-main); }
.guard-sub { display: grid; gap: 8px; }
.guard-sub strong { font-size: 12.5px; }
.transition-rows { display: grid; gap: 6px; }
.tr-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 7px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 12px;
}
.tr-left { display: inline-flex; align-items: center; gap: 6px; min-width: 0; }
.tr-right { color: var(--ink-sub); font-size: 11.5px; flex: none; }
.modal-title-row { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.journey-card {
  padding: 13px 16px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
  display: grid;
  gap: 9px;
}
.journey-card.focused { border-color: var(--accent); box-shadow: 0 0 0 2px var(--wash); }

.card-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.card-id { display: grid; gap: 7px; min-width: 0; }
.title-line, .meta-line { display: flex; align-items: center; flex-wrap: wrap; gap: 7px 9px; }
.title-line strong { font-size: 16.5px; font-weight: 710; }
.key-chip {
  padding: 2px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 11px;
  font-weight: 620;
}
.pill.dirty { color: var(--accent); background: var(--wash); border-color: color-mix(in srgb, var(--accent) 30%, var(--border)); }
.pill.pub { color: #059669; background: rgba(16, 185, 129, 0.11); border-color: rgba(16, 185, 129, 0.28); }
html[data-theme='dark'] .pill.pub { color: #34d399; }

.inline-obj {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
}
.inline-obj.link {
  color: var(--accent);
  text-decoration: none;
}
.inline-obj.link:hover {
  text-decoration: underline;
}
.stage-summary-cell {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.mini-act {
  padding: 1px 7px !important;
  font-size: 11.5px !important;
}
.col-right {
  text-align: right;
  white-space: nowrap;
}
.row-btns {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  justify-content: flex-end;
}
.detail-objective {
  margin: 0;
  font-size: 13.5px;
  color: var(--ink-main);
  line-height: 1.55;
}
.obj-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--hue, var(--accent)) 28%, var(--border));
  background: color-mix(in srgb, var(--hue, var(--accent)) 10%, var(--surface));
  color: var(--ink-main);
  text-decoration: none;
  font-size: 12px;
  font-weight: 580;
}
.obj-chip code { font-size: 10.5px; opacity: 0.88; }
.obj-chip:hover { border-color: var(--hue, var(--accent)); }

.goal-tag {
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11.5px;
}
.gov-tag {
  padding: 3px 10px;
  border-radius: 999px;
  background: rgba(16, 185, 129, 0.12);
  color: #059669;
  font-size: 11.5px;
  font-weight: 630;
}
html[data-theme='dark'] .gov-tag { color: #34d399; }

.card-actions { display: flex; gap: 7px; flex-wrap: wrap; }
.objective { font-size: 13px; color: var(--ink-sub); }

.reads-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  padding: 9px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.read-chip {
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
}

/* Connected Horizontal Stage Pipeline */
.stage-track {
  display: flex;
  align-items: stretch;
  flex-wrap: wrap;
  gap: 10px;
  padding-top: 4px;
}
.stage-node {
  flex: 1 1 240px;
  min-width: 0;
  padding: 14px 16px;
  border: 1.5px solid var(--border);
  border-radius: 12px;
  background: var(--surface-2);
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.stage-node.terminal {
  border-color: rgba(16, 185, 129, 0.32);
  background: color-mix(in srgb, #10b981 4%, var(--surface));
}
.stage-arrow {
  display: grid;
  place-items: center;
  color: var(--ink-sub);
  font-size: 18px;
  font-weight: 650;
  padding: 0 2px;
}
.stage-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.stage-badge {
  padding: 2px 8px;
  border-radius: 5px;
  font: 700 10.5px ui-monospace, monospace;
}
.stage-badge.primary { background: var(--wash); color: var(--accent); }
.stage-badge.active { background: var(--accent); color: #ffffff; }
html[data-theme='dark'] .stage-badge.active { color: #0f172a; }
.stage-badge.final { background: rgba(16, 185, 129, 0.16); color: #059669; }
html[data-theme='dark'] .stage-badge.final { color: #34d399; }

.stage-title { font-size: 14px; font-weight: 690; color: var(--ink-main); }
.stage-desc { font-size: 12px; color: var(--ink-sub); }

.mounted-block { display: grid; gap: 6px; margin-top: 2px; }
.mounted-label { font-size: 11px; color: var(--ink-sub); }
.stage-actions { display: grid; gap: 6px; }
.act-chip {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 6px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  text-decoration: none;
  font-size: 12.5px;
  font-weight: 590;
}
.act-chip:hover { border-color: var(--accent); color: var(--accent); }
.terminal-box {
  padding: 6px 10px;
  border-radius: 8px;
  border: 1px dashed rgba(16, 185, 129, 0.35);
  background: var(--surface);
  color: #059669;
  font-size: 12px;
  font-weight: 560;
}
html[data-theme='dark'] .terminal-box { color: #34d399; }

.stage-foot {
  margin-top: auto;
  padding-top: 8px;
  border-top: 1px dashed var(--border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 11px;
  color: var(--ink-sub);
}

/* Modal */
.journey-dialog {
  position: fixed;
  inset: 0;
  margin: auto;
  padding: 0;
  width: min(780px, 95vw);
  max-height: 90dvh;
  border: 1px solid var(--border);
  border-radius: 14px;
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
.modal-body label { display: grid; gap: 4px; font-size: 12.5px; font-weight: 560; min-width: 0; }
.modal-body input:not([type='checkbox']), .modal-body select, .modal-body textarea {
  width: 100%;
  min-width: 0;
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--surface);
  color: var(--ink-main);
  font: 13px/1.4 inherit;
}
.sub-card {
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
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
.step-num {
  display: inline-grid;
  place-items: center;
  width: 22px;
  height: 22px;
  border-radius: 999px;
  background: var(--wash);
  color: var(--accent);
  font-size: 11.5px;
  font-weight: 700;
}
.stage-editor {
  padding: 11px 12px;
  border: 1px solid var(--border);
  border-radius: 9px;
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
@media (max-width: 820px) {
  .stage-arrow { display: none; }
}
@media (max-width: 680px) {
  .hero-card, .journey-card { padding: 14px; }
  .search { width: 100%; }
  .pair, .stage-inputs { grid-template-columns: minmax(0, 1fr); }
  .stage-editor-head { grid-template-columns: minmax(0, 1fr); }
}
</style>
