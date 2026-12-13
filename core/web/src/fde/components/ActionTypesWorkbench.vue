<template>
  <section class="actions-workbench" aria-label="行动类型">
    <header class="bar">
      <div class="title-group">
        <h1 class="page-title">行动类型</h1>
        <template v-if="draft">
          <span class="sub">Action Types · {{ visibleActions.length }} 项 · {{ draft.domain }} {{ draft.version }}</span>
          <span class="pill" :class="{ dirty: draft.dirty }">
            {{ draft.can_write ? (draft.dirty ? `草稿修订 ${draft.revision}` : '与生效模型一致') : '只读' }}
          </span>
        </template>
      </div>
      <div class="bar-tools">
        <router-link class="ghost-link" :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'logic' } }">规则逻辑</router-link>
        <router-link class="ghost-link" :to="{ name: 'CognitiveJourneyDefinitions', query: context }">业务旅程</router-link>
        <button v-if="draft?.can_write && draft.dirty" type="button" class="btn publish-btn" @click="publishingDraft = true">预检并发布</button>
        <button type="button" class="btn" :disabled="loading" @click="load">刷新</button>
        <button v-if="draft?.can_write" type="button" class="btn primary" :disabled="!draft.entities.length" @click="openCreate">＋ 新建行动类型</button>
      </div>
    </header>
    <p class="intro">声明对业务对象发起的受控变更意图、动作入参、执行前置条件、属性写回与状态流转契约。</p>

    <label class="search">
      <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
      <input
        v-model="keyword"
        type="search"
        aria-label="搜索行动类型"
        placeholder="搜索行动名称、API 标识、目标对象或写回属性…"
      />
      <button v-if="keyword || targetFilter" type="button" class="clear-btn" @click="keyword = ''; targetFilter = ''">清除筛选</button>
    </label>

    <div v-if="draft && orderedEntities.length" class="filters" role="group" aria-label="按目标对象筛选">
      <button type="button" :class="{ active: !targetFilter }" @click="targetFilter = ''">全部目标对象</button>
      <button
        v-for="e in orderedEntities"
        :key="e.key"
        type="button"
        :class="{ active: targetFilter === e.key }"
        @click="targetFilter = targetFilter === e.key ? '' : e.key"
      >
        <OntologyBadge :kind="e.key" :size="17" />{{ e.label }}
      </button>
    </div>

    <p v-if="error" role="alert" class="notice err">{{ error }}</p>
    <p v-else-if="loading" role="status" class="notice">正在读取本体行动契约…</p>

    <div v-else-if="draft" class="catalog">
      <div v-if="!visibleActions.length" class="empty-box" role="status">
        <OntologyBadge resource="action" :size="32" />
        <strong>{{ draft.actions.length ? '没有符合筛选条件的行动类型' : '当前本体草稿尚未定义行动类型' }}</strong>
        <span>{{ draft.actions.length ? '请调整搜索词或目标对象筛选。' : '点击右上角「＋ 新建行动类型」，配置动作入参、对象属性写回与状态流转契约。' }}</span>
      </div>

      <div v-else class="action-list">
        <article
          v-for="act in actionPage.items"
          :key="act.key"
          class="action-card"
          :class="{ focused: focusedAction === act.key }"
        >
          <div class="card-head">
            <div class="card-id">
              <OntologyBadge :kind="act.key" resource="action" :size="30" />
              <div>
                <div class="title-line">
                  <strong>{{ act.label }}</strong>
                  <code>{{ act.key }}</code>
                  <span v-if="act.changed" class="pill dirty">草稿已改动</span>
                </div>
                <div class="meta-line">
                  <span>目标对象</span>
                  <router-link
                    v-if="act.target_entity"
                    class="obj-chip"
                    :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: act.target_entity } }"
                  >
                    <OntologyBadge :kind="act.target_entity" :size="16" />
                    <span>{{ entityLabel(act.target_entity) }}</span>
                  </router-link>
                  <span class="gov-pill" :class="{ strict: act.requires_approval }">
                    {{ act.requires_approval ? '需人工审批' : '免批执行' }}
                  </span>
                  <span v-for="actor in act.allowed_actor_kinds || ['human']" :key="actor" class="actor-pill">
                    {{ actorLabel(actor) }}
                  </span>
                  <code v-if="act.skill_id" class="skill-code">Skill: {{ act.skill_id }}</code>
                </div>
              </div>
            </div>
            <div v-if="draft.can_write" class="card-actions">
              <button type="button" class="btn small" :aria-label="'编辑行动 ' + act.key" @click="openEdit(act)">编辑契约</button>
              <button
                type="button"
                class="btn small danger-text"
                :disabled="act.references.length > 0"
                :title="act.references.length ? `仍被 ${act.references[0]} 引用` : '删除此行动类型'"
                :aria-label="'删除行动 ' + act.key"
                @click="confirmDelete(act)"
              >
                删除
              </button>
            </div>
          </div>

          <p v-if="act.description" class="desc">{{ act.description }}</p>

          <div class="contract-grid">
            <div class="contract-col">
              <small>动作入参 ({{ act.parameters.length }})</small>
              <div v-if="act.parameters.length" class="chip-wrap">
                <span v-for="p in act.parameters" :key="p.name" class="c-chip">
                  <code>{{ p.name }}</code>
                  <em>{{ p.type }}{{ p.required ? '*' : '' }}</em>
                  <span v-if="p.source" class="src-hint">← {{ p.source }}</span>
                </span>
              </div>
              <span v-else class="muted">无附加业务入参</span>
            </div>

            <div class="contract-col">
              <small>前置条件 ({{ act.preconditions.length }})</small>
              <div v-if="act.preconditions.length" class="chip-wrap">
                <code v-for="(cond, idx) in act.preconditions" :key="idx" class="cond-chip">{{ cond }}</code>
              </div>
              <span v-else class="muted">无显式前置条件</span>
            </div>

            <div class="contract-col">
              <small>写回与状态流转 ({{ act.effects.length + act.state_transitions.length }})</small>
              <div v-if="act.effects.length || act.state_transitions.length" class="chip-wrap">
                <span v-for="(ef, idx) in act.effects" :key="'ef:' + idx" class="effect-chip">
                  <b>{{ effectTypeLabel(ef.effect_type) }}</b>
                  <code>{{ ef.target }}</code>
                  <span v-if="ef.expression">← {{ ef.expression }}</span>
                </span>
                <span v-for="(st, idx) in act.state_transitions" :key="'st:' + idx" class="state-chip">
                  <b>状态流转</b>
                  <code>{{ st.object_type }}.{{ st.property }}</code>
                  <span>{{ st.from }} → <strong>{{ st.to }}</strong></span>
                </span>
              </div>
              <span v-else class="muted">未声明对象写回效果</span>
            </div>
          </div>

          <div v-if="act.references.length" class="refs-line">
            <span>下游挂载：</span>
            <router-link
              v-for="ref in act.references"
              :key="ref"
              class="ref-link"
              :to="{ name: 'CognitiveJourneyDefinitions', query: context }"
            >
              {{ ref }} ↗
            </router-link>
          </div>
        </article>
      </div>
      <ListPagination v-bind="actionPage.controls" label="行动类型分页" />
    </div>

    <!-- Visual Action Contract Editor Modal -->
    <dialog v-if="editorOpen && draft" ref="modal" class="action-dialog" aria-labelledby="action-modal-title" @cancel.prevent="closeModal">
      <form :inert="saving" :aria-busy="saving" @submit.prevent="submitForm">
        <header class="modal-head">
          <div>
            <div class="kicker">共享草稿 · 修订 {{ draft.revision }}</div>
            <h2 id="action-modal-title">{{ form.action === 'update' ? `编辑行动契约 · ${form.key}` : '新建行动类型契约' }}</h2>
          </div>
          <button type="button" class="close-btn" aria-label="关闭" :disabled="saving" @click="closeModal">×</button>
        </header>

        <div class="modal-body">
          <div class="pair">
            <label>
              行动名称
              <input v-model.trim="form.label" aria-label="行动名称" required maxlength="256" placeholder="例如，批复授信额度" />
            </label>
            <label>
              唯一标识
              <input
                v-model.trim="form.key"
                aria-label="行动唯一标识"
                required
                maxlength="128"
                pattern="[A-Za-z_][A-Za-z0-9_]*"
                :disabled="form.action === 'update'"
                placeholder="approve_credit_facility"
              />
            </label>
          </div>

          <div class="pair">
            <label>
              目标对象 / 接口
              <select v-model="form.target_entity" aria-label="目标对象" required>
                <option value="" disabled>选择行动作用的目标对象</option>
                <optgroup label="对象类型">
                  <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
                </optgroup>
                <optgroup v-if="draft.interfaces.length" label="接口类型">
                  <option v-for="iface in draft.interfaces" :key="iface.key" :value="iface.key">{{ iface.label }} · {{ iface.key }}</option>
                </optgroup>
              </select>
            </label>
            <label>
              绑定技能标识（选填）
              <input v-model.trim="form.skill_id" aria-label="绑定技能标识" maxlength="128" :placeholder="form.key ? 'action.' + form.key : 'credit.approve_facility'" />
            </label>
          </div>

          <label>
            业务说明（选填）
            <textarea v-model.trim="form.description" aria-label="行动业务说明" rows="2" maxlength="4096" placeholder="描述该行动的业务意图、触发时机与审计要求" />
          </label>

          <section class="sub-card" aria-label="安全与治理门禁">
            <div class="sub-head">
              <strong>治理与授权主体</strong>
              <label class="inline-check">
                <input v-model="form.requires_approval" type="checkbox" @change="onApprovalToggle" />
                执行前需人工审批
              </label>
            </div>
            <div class="actor-checks">
              <label v-for="opt in actorOptions" :key="opt.key" class="inline-check">
                <input
                  type="checkbox"
                  :checked="form.allowed_actor_kinds.includes(opt.key)"
                  :disabled="opt.key === 'agent' && isHighRisk && !form.requires_approval"
                  @change="toggleActor(opt.key)"
                />
                {{ opt.label }}
              </label>
            </div>
            <small v-if="isHighRisk && !form.requires_approval" class="muted">
              当前模型处于 L3 高风险决策域，未开启人工审批时禁止 AI Agent 直接触发写回行动。
            </small>
          </section>

          <!-- Parameters -->
          <section class="sub-card" aria-label="动作入参配置">
            <div class="sub-head">
              <strong>动作入参 · {{ form.parameters.length }}</strong>
              <button type="button" class="btn small" @click="addParameter">＋ 新增入参</button>
            </div>
            <div v-for="(param, idx) in form.parameters" :key="idx" class="row-grid param-grid">
              <label>
                参数标识
                <input v-model.trim="param.name" :aria-label="'参数标识 ' + (idx + 1)" required pattern="[A-Za-z_][A-Za-z0-9_]*" placeholder="approved_amount" />
              </label>
              <label>
                类型
                <select v-model="param.type" :aria-label="'参数类型 ' + (idx + 1)">
                  <option v-for="t in scalarTypes" :key="t" :value="t">{{ t }}</option>
                </select>
              </label>
              <label>
                默认来源属性（选填）
                <select v-model="param.source" :aria-label="'参数来源属性 ' + (idx + 1)">
                  <option value="">用户输入</option>
                  <option v-for="opt in targetPropertyOptions" :key="opt.qualified" :value="opt.qualified">
                    {{ opt.label }}
                  </option>
                </select>
              </label>
              <label class="inline-check">
                <input v-model="param.required" type="checkbox" />必填
              </label>
              <button type="button" class="btn small danger-text" @click="form.parameters.splice(idx, 1)">移除</button>
            </div>
          </section>

          <!-- Preconditions -->
          <section class="sub-card" aria-label="前置条件配置">
            <div class="sub-head">
              <strong>执行前置条件 · {{ form.preconditions.length }}</strong>
              <button type="button" class="btn small" @click="form.preconditions.push('')">＋ 新增条件</button>
            </div>
            <div v-for="(_, idx) in form.preconditions" :key="idx" class="cond-row">
              <input
                v-model="form.preconditions[idx]"
                :aria-label="'前置条件 ' + (idx + 1)"
                placeholder="例如，credit_code != '' 或 status == 'pending'"
              />
              <button type="button" class="btn small danger-text" @click="form.preconditions.splice(idx, 1)">移除</button>
            </div>
          </section>

          <!-- Property Writeback Effects -->
          <section class="sub-card" aria-label="属性写回效果配置">
            <div class="sub-head">
              <strong>属性写回与副作用 · {{ form.effects.length }}</strong>
              <button type="button" class="btn small" @click="addEffect">＋ 新增写回效果</button>
            </div>
            <div v-for="(ef, idx) in form.effects" :key="idx" class="row-grid effect-grid">
              <label>
                变更类型
                <select v-model="ef.effect_type" :aria-label="'变更类型 ' + (idx + 1)" @change="onEffectTypeChange(ef)">
                  <option value="update_property">修改对象属性</option>
                  <option value="create_object">创建对象实例</option>
                  <option value="link_objects">建立对象关系</option>
                  <option value="delete_object">归档/删除实例</option>
                </select>
              </label>
              <label v-if="ef.effect_type === 'update_property'">
                写回对象属性
                <select v-model="ef.target" :aria-label="'写回对象属性 ' + (idx + 1)" required>
                  <option value="" disabled>选择非主键对象属性</option>
                  <option v-for="opt in writablePropertyOptions" :key="opt.qualified" :value="opt.qualified">
                    {{ opt.label }}
                  </option>
                </select>
              </label>
              <label v-else-if="ef.effect_type === 'link_objects'">
                目标关系类型
                <select v-model="ef.target" :aria-label="'目标关系类型 ' + (idx + 1)" required>
                  <option value="" disabled>选择关系类型</option>
                  <option v-for="r in draft.relations" :key="r.key" :value="r.key">{{ r.label }} · {{ r.key }}</option>
                </select>
              </label>
              <label v-else>
                目标对象
                <select v-model="ef.target" :aria-label="'变更目标对象 ' + (idx + 1)" required>
                  <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
                </select>
              </label>
              <label>
                赋值 / 表达式（选填）
                <input v-model.trim="ef.expression" :aria-label="'写回表达式 ' + (idx + 1)" placeholder="如 params.approved_amount" />
              </label>
              <button type="button" class="btn small danger-text" @click="form.effects.splice(idx, 1)">移除</button>
            </div>
          </section>

          <!-- State Transitions -->
          <section class="sub-card" aria-label="状态流转配置">
            <div class="sub-head">
              <strong>状态流转契约 · {{ form.state_transitions.length }}</strong>
              <button type="button" class="btn small" @click="addTransition">＋ 新增状态流转</button>
            </div>
            <div v-for="(st, idx) in form.state_transitions" :key="idx" class="row-grid state-grid">
              <label>
                对象类型
                <select v-model="st.object_type" :aria-label="'状态对象 ' + (idx + 1)" @change="onTransitionObjectChange(st)">
                  <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
                </select>
              </label>
              <label>
                状态属性
                <select v-model="st.property" :aria-label="'状态属性 ' + (idx + 1)" required>
                  <option value="" disabled>选择状态字段</option>
                  <option v-for="p in propertiesOf(st.object_type)" :key="p.key" :value="p.key">{{ p.label }} · {{ p.key }}</option>
                </select>
              </label>
              <label>
                原状态
                <input v-model.trim="st.from" :aria-label="'原状态 ' + (idx + 1)" placeholder="pending 或 *" />
              </label>
              <label>
                目标状态
                <input v-model.trim="st.to" :aria-label="'目标状态 ' + (idx + 1)" required placeholder="approved" />
              </label>
              <button type="button" class="btn small danger-text" @click="form.state_transitions.splice(idx, 1)">移除</button>
            </div>
          </section>
        </div>

        <p v-if="formError" role="alert" class="modal-err">{{ formError }}</p>

        <footer class="modal-foot">
          <button type="button" class="btn" :disabled="saving" @click="closeModal">取消</button>
          <button type="submit" class="btn primary" :disabled="saving || !form.key.trim() || !form.label.trim() || !form.target_entity">
            {{ saving ? '正在保存…' : '保存行动草稿' }}
          </button>
        </footer>
      </form>
    </dialog>

    <OntologyPublishModal v-if="publishingDraft && draft" :draft="draft" @close="publishingDraft = false" @published="onPublished" />
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useMessage } from 'naive-ui'
import { groupScope } from '../api/groups.api'
import {
  getOntologyDraft,
  saveOntologyDraft,
  type ActionEffect,
  type ActionParameter,
  type ActionStateTransition,
  type DesignAction,
  type OntologyDraft,
  type PublishOntologyResponse,
} from '../api/ontologyDesign.api'
import { knownObjectKinds } from '../composables/objectTone'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import ListPagination from './ListPagination.vue'
import OntologyBadge from './OntologyBadge.vue'
import OntologyPublishModal from './OntologyPublishModal.vue'

const route = useRoute()
const message = useMessage()
const context = computed(() => workspaceQuery(route.query))

const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const error = ref('')
const keyword = ref('')
const targetFilter = ref(String(route.query.object_type || ''))
const focusedAction = computed(() => String(route.query.action || ''))
const publishingDraft = ref(false)

const modal = ref<HTMLDialogElement>()
const editorOpen = ref(false)
const saving = ref(false)
const formError = ref('')

const scalarTypes = ['string', 'text', 'int', 'int64', 'float', 'decimal', 'money_fen', 'rate_bps', 'bool', 'date', 'datetime', 'timestamp']
const actorOptions = [
  { key: 'human', label: '业务人员（Human）' },
  { key: 'deterministic_pipeline', label: '确定性管线（Pipeline）' },
  { key: 'agent', label: 'AI 智能体（Agent）' },
]

const form = reactive<{
  action: 'create' | 'update'
  key: string
  label: string
  description: string
  target_entity: string
  skill_id: string
  requires_approval: boolean
  allowed_actor_kinds: string[]
  parameters: ActionParameter[]
  preconditions: string[]
  effects: ActionEffect[]
  state_transitions: ActionStateTransition[]
}>({
  action: 'create',
  key: '',
  label: '',
  description: '',
  target_entity: '',
  skill_id: '',
  requires_approval: true,
  allowed_actor_kinds: ['human'],
  parameters: [],
  preconditions: [],
  effects: [],
  state_transitions: [],
})

const isHighRisk = computed(() => !!draft.value?.relation_policy_enabled)
const rank = (kind = '') => Object.keys(knownObjectKinds).indexOf(kind) + 1 || 99
const orderedEntities = computed(() => [...(draft.value?.entities ?? [])].sort((a, b) => rank(a.key) - rank(b.key)))
const entityLabelMap = computed(() => {
  const m = new Map<string, string>()
  for (const e of draft.value?.entities ?? []) m.set(e.key, e.label)
  for (const i of draft.value?.interfaces ?? []) m.set(i.key, i.label)
  return m
})
const entityLabel = (key: string) => entityLabelMap.value.get(key) || key

function actorLabel(k: string) {
  return k === 'human' ? '人工触发' : k === 'agent' ? 'AI Agent' : k === 'deterministic_pipeline' ? '确定性管线' : k
}

function effectTypeLabel(t: string) {
  switch (t) {
    case 'update_property': return '写回属性'
    case 'create_object': return '创建对象'
    case 'link_objects': return '建立关系'
    case 'delete_object': return '归档对象'
    default: return t
  }
}

const visibleActions = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return (draft.value?.actions ?? []).filter(a => {
    if (targetFilter.value && a.target_entity !== targetFilter.value) return false
    if (!q) return true
    const hay = [
      a.label, a.key, a.description, a.target_entity, entityLabel(a.target_entity), a.skill_id,
      ...a.parameters.map(p => `${p.name} ${p.source || ''}`),
      ...a.effects.map(ef => `${ef.target} ${ef.expression || ''}`),
      ...a.state_transitions.map(st => `${st.object_type}.${st.property} ${st.from} ${st.to}`),
    ].join(' ').toLowerCase()
    return hay.includes(q)
  })
})

const actionPage = useLocalList(() => visibleActions.value, () => [keyword.value, targetFilter.value])

function propertiesOf(entityKey: string) {
  return draft.value?.entities.find(e => e.key === entityKey)?.properties ?? []
}

const targetPropertyOptions = computed(() => {
  const target = draft.value?.entities.find(e => e.key === form.target_entity)
  if (!target) return []
  return target.properties
    .filter(p => p.type !== 'struct' && p.type !== 'struct[]')
    .map(p => ({ qualified: `${target.key}.${p.key}`, label: `${target.label}.${p.label} (${p.key})` }))
})

const writablePropertyOptions = computed(() => {
  const entities = [...orderedEntities.value].sort((a, b) =>
    (a.key === form.target_entity ? -1 : b.key === form.target_entity ? 1 : 0),
  )
  return entities.flatMap(e =>
    e.properties
      .filter(p => !e.primary_keys.includes(p.key))
      .map(p => ({ qualified: `${e.key}.${p.key}`, label: `${e.label}.${p.label} (${e.key}.${p.key})` })),
  )
})

async function openCreate() {
  if (!draft.value) return
  formError.value = ''
  form.action = 'create'
  form.key = ''
  form.label = ''
  form.description = ''
  form.target_entity = targetFilter.value || orderedEntities.value[0]?.key || ''
  form.skill_id = ''
  form.requires_approval = true
  form.allowed_actor_kinds = ['human']
  form.parameters = []
  form.preconditions = []
  form.effects = []
  form.state_transitions = []
  editorOpen.value = true
  await nextTick()
  modal.value?.showModal()
}

async function openEdit(act: DesignAction) {
  formError.value = ''
  form.action = 'update'
  form.key = act.key
  form.label = act.label
  form.description = act.description
  form.target_entity = act.target_entity
  form.skill_id = act.skill_id || ''
  form.requires_approval = act.requires_approval
  form.allowed_actor_kinds = act.allowed_actor_kinds?.length ? [...act.allowed_actor_kinds] : ['human']
  form.parameters = act.parameters.map(p => ({ ...p, source: p.source || '' }))
  form.preconditions = [...act.preconditions]
  form.effects = act.effects.map(ef => ({ ...ef, expression: ef.expression || '' }))
  form.state_transitions = act.state_transitions.map(st => ({ ...st }))
  editorOpen.value = true
  await nextTick()
  modal.value?.showModal()
}

function closeModal() {
  if (!saving.value) editorOpen.value = false
}

function onApprovalToggle() {
  if (isHighRisk.value && !form.requires_approval) {
    form.allowed_actor_kinds = form.allowed_actor_kinds.filter(k => k !== 'agent')
    if (!form.allowed_actor_kinds.length) form.allowed_actor_kinds = ['human']
  }
}

function toggleActor(actorKey: string) {
  const idx = form.allowed_actor_kinds.indexOf(actorKey)
  if (idx >= 0) {
    if (form.allowed_actor_kinds.length > 1) form.allowed_actor_kinds.splice(idx, 1)
  } else {
    form.allowed_actor_kinds.push(actorKey)
  }
}

function addParameter() {
  form.parameters.push({ name: '', type: 'string', required: true, source: '' })
}

function addEffect() {
  const firstProp = writablePropertyOptions.value[0]?.qualified || ''
  form.effects.push({ effect_type: 'update_property', target: firstProp, expression: '' })
}

function onEffectTypeChange(ef: ActionEffect) {
  if (ef.effect_type === 'update_property') ef.target = writablePropertyOptions.value[0]?.qualified || ''
  else if (ef.effect_type === 'link_objects') ef.target = draft.value?.relations[0]?.key || ''
  else ef.target = form.target_entity || orderedEntities.value[0]?.key || ''
}

function addTransition() {
  const obj = orderedEntities.value.find(e => e.key === form.target_entity)?.key || orderedEntities.value[0]?.key || ''
  const prop = propertiesOf(obj)[0]?.key || ''
  form.state_transitions.push({ object_type: obj, property: prop, from: '*', to: '' })
}

function onTransitionObjectChange(st: ActionStateTransition) {
  st.property = propertiesOf(st.object_type)[0]?.key || ''
}

async function submitForm() {
  if (!draft.value || saving.value) return
  saving.value = true
  formError.value = ''
  try {
    const saved = await saveOntologyDraft(
      draft.value,
      {
        action: form.action,
        kind: 'action',
        key: form.key.trim(),
        label: form.label.trim(),
        description: form.description.trim(),
        target_entity: form.target_entity,
        skill_id: form.skill_id.trim(),
        requires_approval: form.requires_approval,
        allowed_actor_kinds: form.allowed_actor_kinds,
        parameters: form.parameters.map(p => ({
          name: p.name.trim(),
          type: p.type,
          required: p.required,
          ...(p.source ? { source: p.source } : {}),
        })),
        preconditions: form.preconditions.map(c => c.trim()).filter(Boolean),
        effects: form.effects.map(ef => ({
          effect_type: ef.effect_type,
          target: ef.target,
          ...(ef.expression?.trim() ? { expression: ef.expression.trim() } : {}),
        })),
        state_transitions: form.state_transitions.map(st => ({
          object_type: st.object_type,
          property: st.property,
          from: st.from.trim() || '*',
          to: st.to.trim(),
        })),
      },
      groupScope(route.query),
    )
    draft.value = saved
    editorOpen.value = false
    message.success(`行动契约已保存 · 修订 ${saved.revision}`)
  } catch (reason) {
    formError.value = reason instanceof Error ? reason.message : '保存行动契约失败，请检查后重试。'
  } finally {
    saving.value = false
  }
}

async function confirmDelete(act: DesignAction) {
  if (!draft.value || act.references.length > 0) return
  try {
    const saved = await saveOntologyDraft(
      draft.value,
      { action: 'delete', kind: 'action', key: act.key, label: act.label },
      groupScope(route.query),
    )
    draft.value = saved
    message.success(`已从草稿移除行动「${act.label}」 · 修订 ${saved.revision}`)
  } catch (reason) {
    message.error(reason instanceof Error ? reason.message : '移除行动失败。')
  }
}

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  draft.value = next
  message.success(`生效本体已更新至 ${next.version} · 基线 ${next.base.slice(0, 8)}`)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    draft.value = await getOntologyDraft()
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '无法读取本体草稿。'
  } finally {
    loading.value = false
  }
}

watch(() => route.query.object_type, val => {
  if (typeof val === 'string') targetFilter.value = val
})

onMounted(load)
</script>

<style scoped>
.actions-workbench {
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
  min-height: 100%;
  padding: clamp(12px, 1.8vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .actions-workbench {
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
.page-title { font-size: 18px; font-weight: 680; }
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
  border-color: color-mix(in srgb, var(--accent) 28%, var(--border));
  font-weight: 600;
}
.btn, .ghost-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 12px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: var(--ink-main);
  font: 550 12.5px/1.4 inherit;
  text-decoration: none;
  cursor: pointer;
}
.btn:hover:enabled, .ghost-link:hover { border-color: var(--accent); color: var(--accent); }
.btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #ffffff;
}
html[data-theme='dark'] .btn.primary { color: #0f172a; }
.btn.publish-btn {
  border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
  color: var(--accent);
  background: var(--wash);
}
.btn.small { padding: 4px 9px; font-size: 12px; }
.btn:disabled { opacity: 0.52; cursor: not-allowed; }
.danger-text { color: var(--danger); }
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
.clear-btn { border: 0; background: none; color: var(--accent); cursor: pointer; font: 550 12px/1.4 inherit; }
.filters { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 10px; }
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
.notice, .empty-box {
  margin-top: 12px;
  padding: 24px 16px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  text-align: center;
  color: var(--ink-sub);
}
.empty-box { display: grid; justify-items: center; gap: 6px; }
.empty-box strong { color: var(--ink-main); font-size: 14px; }
.notice.err { color: var(--danger); }
.catalog { margin-top: 12px; display: grid; gap: 10px; }
.action-list { display: grid; gap: 10px; }
.action-card {
  padding: 14px 16px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  display: grid;
  gap: 10px;
}
.action-card.focused { border-color: var(--accent); box-shadow: 0 0 0 2px var(--wash); }
.card-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.card-id { display: flex; align-items: flex-start; gap: 10px; min-width: 0; }
.title-line, .meta-line { display: flex; align-items: center; flex-wrap: wrap; gap: 6px 8px; }
.title-line strong { font-size: 14.5px; font-weight: 660; }
.meta-line { margin-top: 4px; font-size: 12px; color: var(--ink-sub); }
code { font: 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--ink-sub); }
.obj-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  text-decoration: none;
  font-weight: 560;
}
.obj-chip:hover { border-color: var(--accent); color: var(--accent); }
.gov-pill, .actor-pill, .skill-code {
  padding: 1px 7px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11px;
}
.gov-pill.strict { color: #b45309; border-color: rgba(217, 119, 6, 0.35); }
.card-actions { display: flex; gap: 6px; flex-wrap: wrap; }
.desc { color: var(--ink-sub); font-size: 12.5px; }
.contract-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  padding-top: 8px;
  border-top: 1px solid var(--border);
}
.contract-col { display: grid; align-content: start; gap: 6px; min-width: 0; }
.chip-wrap { display: flex; flex-wrap: wrap; gap: 5px; }
.c-chip, .cond-chip, .effect-chip, .state-chip {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
  padding: 3px 7px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11.5px;
}
.c-chip em { font-style: normal; color: var(--accent); }
.effect-chip b, .state-chip b { color: var(--ink-main); font-weight: 620; }
.refs-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12px;
  color: var(--ink-sub);
}
.ref-link { color: var(--accent); text-decoration: none; font-weight: 550; }
.ref-link:hover { text-decoration: underline; }

/* Modal */
.action-dialog {
  position: fixed;
  inset: 0;
  margin: auto;
  padding: 0;
  width: min(760px, 95vw);
  max-height: 90dvh;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
  color: var(--ink-main);
  box-shadow: 0 24px 80px rgba(15, 23, 42, 0.25);
}
.action-dialog::backdrop { background: rgba(15, 23, 42, 0.45); }
.action-dialog form { display: flex; flex-direction: column; max-height: 90dvh; }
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
  padding: 11px 13px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  display: grid;
  gap: 9px;
}
.sub-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.actor-checks { display: flex; flex-wrap: wrap; gap: 14px; }
.inline-check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
  white-space: nowrap;
}
.row-grid { display: grid; gap: 8px; align-items: end; padding-top: 6px; border-top: 1px dashed var(--border); }
.param-grid { grid-template-columns: minmax(0, 1fr) minmax(0, 0.8fr) minmax(0, 1.3fr) auto auto; }
.effect-grid { grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.4fr) minmax(0, 1.1fr) auto; }
.state-grid { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 0.8fr) minmax(0, 0.8fr) auto; }
.cond-row { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 8px; }
.modal-err {
  margin: 0 20px 8px;
  padding: 8px 12px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--danger) 10%, var(--surface));
  border: 1px solid color-mix(in srgb, var(--danger) 35%, var(--border));
  color: var(--danger);
  font-size: 12.5px;
}
@container (max-width: 780px) {
  .contract-grid { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 680px) {
  .pair, .param-grid, .effect-grid, .state-grid { grid-template-columns: minmax(0, 1fr); }
}
</style>
