<template>
  <section class="ai-design-page">
    <div class="sample-ribbon" role="note">
      <b>合成交互样例</b>
      <span>设计会话、证据、Proposal 与 ChangeSet 仅用于验证 UX；接受操作只保存到本地浏览器，AI 不直接写入已发布定义。</span>
      <code>sample://ontology-design-session-v1</code>
    </div>

    <!-- Brief 视图 -->
    <section v-if="!inWorkspace" class="brief-view">
      <header class="page-head">
        <div>

          <h1>AI 辅助设计</h1>
          <p>从业务问题和设计依据出发，跨对象、关系与 View 形成可审阅的设计变更。AI 负责提议，确定性编辑器负责落地与发布。</p>
        </div>
        <router-link class="ghost-link" :to="{ name: 'CognitiveOntologyDefinitionLibrary' }">定义库 →</router-link>
      </header>

      <div class="brief-layout">
        <article class="brief-card">
          <div class="step-no">01</div>
          <h2>这次想设计什么？</h2>
          <p>不需要先画图。用业务语言说明目标，AI 会先查找可复用资产、提出必要问题，再生成设计 Proposal。</p>

          <div class="model-selector">
            <div>
              <span>设计模型</span>
              <small>选择 AI 基础中已注册的模型服务；模型只生成 Proposal，不拥有发布权限。</small>
            </div>
            <n-select v-model:value="modelRef" :options="modelOptions" class="model-select" />
          </div>

          <label class="field-label" for="designBrief">业务问题 / 设计目标</label>
          <textarea
            id="designBrief"
            v-model="brief"
            class="design-brief"
            placeholder="例如：根据督办管理办法和样例数据，设计任务、责任单位、反馈记录及其关系，并给出一个默认任务 View。" />

          <div class="source-row" aria-label="设计依据">
            <button
              v-for="src in sourceCards"
              :key="src.key"
              type="button"
              :class="['source-card', { selected: src.count > 0 }]"
              @click="openContext(src.key)">
              <span class="source-top"><i aria-hidden="true">{{ src.icon }}</i><em class="source-count">{{ src.count > 0 ? `${src.count} 项` : src.emptyLabel }}</em></span>
              <b>{{ src.title }}</b>
              <small>{{ src.hint }}</small>
              <span class="source-value">{{ src.valueText }}</span>
            </button>
          </div>

          <div class="scope-row">
            <span>本次设计范围</span>
            <label v-for="scope in scopeChips" :key="scope.key" class="scope-chip" :class="{ on: scopeState[scope.key] }">
              <input v-model="scopeState[scope.key]" type="checkbox">
              <span>{{ scope.label }}</span>
            </label>
          </div>

          <footer class="brief-foot">
            <p>AI 仅生成 Design Proposal。<br>未经确认的内容不会进入对象定义，也不会修改已发布 Schema。</p>
            <n-button type="primary" @click="startDesign">开始 AI 辅助设计 →</n-button>
          </footer>
        </article>

        <aside class="recent-card">
          <div class="recent-head"><h3>最近设计</h3><span>本地样例</span></div>
          <div class="session-list">
            <button v-for="s in recentSessions" :key="s.mark" type="button" class="session" @click="openSampleSession">
              <span class="session-mark">{{ s.mark }}</span>
              <span><b>{{ s.title }}</b><small>{{ s.meta }}</small></span>
              <em>{{ s.status }}</em>
            </button>
          </div>
          <div class="principle">"设计会话"负责理解跨资产问题；"对象定义"仍然是唯一能够形成 Schema Revision 的地方。</div>
        </aside>
      </div>
    </section>

    <!-- Workspace 视图 -->
    <section v-else class="workspace">
      <header class="work-head">
        <div>
          <div class="work-crumb">
            <button type="button" class="ghost-link small" @click="backToBrief">← AI 辅助设计</button>
            <span>/</span><span>Design Session</span>
          </div>
          <div class="work-title"><h2>{{ sessionTitle }}</h2><span class="draft-pill">草稿</span></div>
        </div>
        <div class="work-actions">
          <span class="work-model">模型 {{ selectedModelLabel }}</span>
          <n-button size="small" @click="saveSession(true)">保存</n-button>
          <n-button size="small" type="primary" @click="submitReview">提交人工审阅</n-button>
        </div>
      </header>

      <div class="work-grid">
        <aside class="dialog-pane">
          <header class="pane-head"><h3>设计对话</h3><span>基于 {{ activeContextCount }} 项依据</span></header>
          <div class="dialog">
            <div class="message user"><b>业务目标</b>{{ brief }}</div>
            <div class="message"><b>AI 设计助手</b>已根据依据形成 {{ proposals.length }} 组 Proposal。对象属性收在对象 Proposal 内；关系图只是预览，你可以在右侧 Design ChangeSet 中逐项审阅。</div>
            <div v-for="(note, i) in dialogNotes" :key="i" class="message user"><b>你的补充</b>{{ note }}</div>
          </div>
          <div class="composer">
            <input v-model="answerDraft" placeholder="回答问题或补充约束…" @keydown.enter="sendAnswer">
            <button type="button" @click="sendAnswer">↑</button>
          </div>
        </aside>

        <section class="proposal-pane">
          <div class="proposal-toolbar">
            <strong>AI 设计提议</strong>
            <div class="summary-strip">
              <span>待确认 {{ pendingCount }}</span><span>已接受 {{ acceptedCount }}</span><span>已拒绝 {{ rejectedCount }}</span>
            </div>
          </div>
          <div class="proposal-list">
            <article
              v-for="item in proposals"
              :key="item.id"
              :class="['proposal-row', item.state]">
              <span class="proposal-icon">{{ kindMark(item.kind) }}</span>
              <span class="proposal-copy"><b>{{ item.summary }}</b><small>{{ item.reason }}</small></span>
              <span v-if="item.state === 'accepted'" class="proposal-state good">已接受</span>
              <span v-else-if="item.state === 'rejected'" class="proposal-state">已拒绝</span>
              <span v-else class="proposal-actions">
                <button type="button" title="拒绝" @click="rejectProposal(item.id)">×</button>
                <button type="button" title="接受" @click="acceptProposal(item.id)">✓</button>
                <router-link
                  v-if="item.kind === 'entity'"
                  class="to-editor"
                  title="进入对象定义"
                  :to="{ name: 'CognitiveEntityWorkbench', params: { entityType: item.target }, query: { source: 'ontology-ai-design', proposal_id: item.id } }">→ 定义</router-link>
              </span>
            </article>
          </div>
        </section>

        <aside class="change-pane">
          <header class="pane-head"><h3>Design ChangeSet</h3><span>可审阅变更</span></header>
          <div class="change-body">
            <div class="change-id"><code>changeset://ontology/local-draft</code><span>基于 {{ ontologyBaseline }}</span></div>
            <div class="change-metrics">
              <div class="metric"><b>{{ pendingCount }}</b><small>待确认</small></div>
              <div class="metric"><b>{{ acceptedCount }}</b><small>已接受</small></div>
              <div class="metric"><b>{{ rejectedCount }}</b><small>已拒绝</small></div>
            </div>
            <div class="guard-note">
              AI 的提议不会直接修改已发布定义。接受后只生成草稿 Proposal（status = pending_approval），仍需在对象、关系或 View 编辑器中校验，并经知识工程重装 YAML + SwitchActive 后才生效。
            </div>
          </div>
        </aside>
      </div>
    </section>

    <!-- 设计依据抽屉 -->
    <n-drawer v-model:show="contextVisible" :width="560" placement="right">
      <n-drawer-content :title="contextConfig.title" closable>
        <p class="drawer-desc">{{ contextConfig.description }}</p>
        <OntologyDesignContextPicker
          :mode="contextMode"
          :resource-options="resourceOptions"
          :ontology-options="ontologyOptions"
          v-model:selection="pendingSelection"
          v-model:uploads="pendingUploads"
          v-model:sample="pendingSample" />
        <template #footer>
          <n-button quaternary @click="clearContext">清空当前选择</n-button>
          <n-button @click="contextVisible = false">取消</n-button>
          <n-button type="primary" @click="applyContext">确认选择</n-button>
        </template>
      </n-drawer-content>
    </n-drawer>
  </section>
</template>

<script setup lang="ts">
import { NButton, NDrawer, NDrawerContent, NSelect, useMessage } from 'naive-ui'
import { computed, onMounted, reactive, ref } from 'vue'
import { getAiFoundationModels } from '../api/businessMap.api'
import { getBusinessMapEntities, getBusinessMapRelations } from '../api/businessMap.api'
import { getBusinessResources } from '../api/businessResource.api'
import { ServiceStateEnum } from '../types'
import type { DesignProposalKind } from '../types'
import OntologyDesignContextPicker from '../components/OntologyDesignContextPicker.vue'

interface UploadItem { name: string; size: number }
interface PickerOption { id: string; type: string; label: string; meta: string; mark: string }
type ContextMode = 'resource' | 'upload' | 'ontology' | 'sample'
interface WorkbenchProposal { id: string; kind: DesignProposalKind; target: string; summary: string; reason: string; state: 'pending' | 'accepted' | 'rejected' }

const message = useMessage()

// --- 设计模型（model_ref）：优先真实 AI 基础模型，缺口时退合成候选 ---
const FALLBACK_MODELS = [
  { label: 'Ontology Designer · 自动路由', value: 'model-service://ontology-designer@stable' },
  { label: 'Reasoning Large · 复杂语义', value: 'model-service://reasoning-large@2026.06' },
  { label: 'Private 70B · 数据不出域', value: 'model-service://private-70b@3' }
]
const modelOptions = ref(FALLBACK_MODELS)
const modelRef = ref(FALLBACK_MODELS[0]!.value)
const selectedModelLabel = computed(() => modelOptions.value.find(m => m.value === modelRef.value)?.label || modelRef.value)

// --- 设计依据四类 ---
const resourceOptions = ref<PickerOption[]>([])
const ontologyOptions = ref<PickerOption[]>([])
const sourceState = reactive({ resources: [] as string[], documents: [] as UploadItem[], ontology_refs: [] as string[], sample: '' })

// --- Brief 输入 ---
const brief = ref('')
const scopeChips = [
  { key: 'object', label: '对象与属性' },
  { key: 'relation', label: '关系' },
  { key: 'view', label: '默认 View' },
  { key: 'logic', label: 'Logic 候选' }
] as const
const scopeState = reactive<Record<string, boolean>>({ object: true, relation: true, view: true, logic: false })

const recentSessions = [
  { mark: '督', title: '督办业务对象设计', meta: '4 个对象 · 3 条关系 · 1 个 View', status: '待确认' },
  { mark: '企', title: '重点企业运行画像', meta: 'ChangeSet 已提交人工审阅', status: '审阅中' },
  { mark: '项', title: '项目里程碑与风险', meta: 'Schema Revision 0.4 已发布', status: '已完成' }
]

const sourceCards = computed(() => [
  { key: 'resource' as const, icon: '◫', title: '选择业务资源', hint: '文档、数据集、API', count: sourceState.resources.length, emptyLabel: '未选择', valueText: labelJoin(resourceOptions.value, sourceState.resources) || '打开资源目录选择' },
  { key: 'upload' as const, icon: '⇧', title: '上传文档', hint: '办法、SOP、样例表', count: sourceState.documents.length, emptyLabel: '未上传', valueText: sourceState.documents.map(d => d.name).join('、') || '支持 PDF、Word、Excel' },
  { key: 'ontology' as const, icon: '◈', title: '引用现有本体', hint: '复用对象、术语与关系', count: sourceState.ontology_refs.length, emptyLabel: '未引用', valueText: labelJoin(ontologyOptions.value, sourceState.ontology_refs) || '从已发布 Revision 选择' },
  { key: 'sample' as const, icon: '≡', title: '粘贴样例数据', hint: '用少量记录理解基数', count: sampleRowCount.value, emptyLabel: '未粘贴', valueText: sampleRowCount.value ? `${sampleRowCount.value} 条样例记录` : '支持 CSV / TSV 表格数据' }
])
const sampleRowCount = computed(() => (sourceState.sample ? Math.max(0, sourceState.sample.split(/\r?\n/).filter(Boolean).length - 1) : 0))
function labelJoin(options: PickerOption[], ids: string[]): string {
  return options.filter(o => ids.includes(o.id)).map(o => o.label).join('、')
}

// --- 上下文抽屉 ---
const contextVisible = ref(false)
const contextMode = ref<ContextMode>('resource')
const pendingSelection = ref<string[]>([])
const pendingUploads = ref<UploadItem[]>([])
const pendingSample = ref('')
const CONTEXT_META: Record<ContextMode, { title: string; description: string }> = {
  resource: { title: '选择业务资源', description: '选择已注册的文档、数据集和 API；设计会话只获得当前用户已授权的读取范围。' },
  upload: { title: '上传文档', description: '上传办法、SOP 或样例表；文件只作为当前设计会话的临时依据，不上传到服务器。' },
  ontology: { title: '引用现有本体', description: '从已发布的对象、术语和关系中选择；AI 应先复用，再提议新建。' },
  sample: { title: '粘贴样例数据', description: '用 5–20 条少量记录理解字段、身份键和关系基数；样例不会成为业务事实。' }
}
const contextConfig = computed(() => CONTEXT_META[contextMode.value])
function openContext(mode: ContextMode) {
  contextMode.value = mode
  if (mode === 'upload') pendingUploads.value = sourceState.documents.map(d => ({ ...d }))
  else if (mode === 'sample') pendingSample.value = sourceState.sample
  else pendingSelection.value = mode === 'resource' ? [...sourceState.resources] : [...sourceState.ontology_refs]
  contextVisible.value = true
}
function applyContext() {
  if (contextMode.value === 'upload') sourceState.documents = pendingUploads.value.map(d => ({ ...d }))
  else if (contextMode.value === 'sample') sourceState.sample = pendingSample.value.trim()
  else if (contextMode.value === 'resource') sourceState.resources = [...pendingSelection.value]
  else sourceState.ontology_refs = [...pendingSelection.value]
  contextVisible.value = false
  message.success('设计依据已绑定')
}
function clearContext() {
  if (contextMode.value === 'upload') pendingUploads.value = []
  else if (contextMode.value === 'sample') pendingSample.value = ''
  else pendingSelection.value = []
}

// --- 工作区与 Proposal / ChangeSet ---
const inWorkspace = ref(false)
const sessionTitle = ref('')
const ontologyBaseline = ref('ontology@active-snapshot')
const dialogNotes = ref<string[]>([])
const answerDraft = ref('')
const proposals = ref<WorkbenchProposal[]>([])
const activeContextCount = computed(() => sourceState.resources.length + sourceState.documents.length + sourceState.ontology_refs.length + (sourceState.sample ? 1 : 0))
const pendingCount = computed(() => proposals.value.filter(p => p.state === 'pending').length)
const acceptedCount = computed(() => proposals.value.filter(p => p.state === 'accepted').length)
const rejectedCount = computed(() => proposals.value.filter(p => p.state === 'rejected').length)
const KIND_MARK: Record<DesignProposalKind, string> = { entity: 'O', relation: 'R', feature: 'F', logic: 'L' }
function kindMark(kind: DesignProposalKind) { return KIND_MARK[kind] }

function seedProposals(): WorkbenchProposal[] {
  const seeds: WorkbenchProposal[] = []
  if (scopeState.object) {
    seeds.push({ id: 'feedback', kind: 'entity', target: 'Feedback', summary: '新增 Feedback 反馈记录', reason: '多次反馈具有独立身份、时间和附件，建议建模为对象。', state: 'pending' })
    seeds.push({ id: 'task', kind: 'entity', target: 'Task', summary: '复用 Task 督办任务', reason: '命中已发布对象 object://Task，无需新建同义对象。', state: 'pending' })
  }
  if (scopeState.relation) seeds.push({ id: 'belongs_to', kind: 'relation', target: 'belongs_to', summary: '新增 belongs_to 关系', reason: 'Feedback N:1 Task；基数尚需业务人员确认。', state: 'pending' })
  if (scopeState.view) seeds.push({ id: 'task-view', kind: 'feature', target: 'task-follow-up', summary: '新增任务跟进 View', reason: '展示任务、责任单位、最新反馈和截止时间；不改 Schema。', state: 'pending' })
  if (scopeState.logic) seeds.push({ id: 'overdue-logic', kind: 'logic', target: 'overdue', summary: '新增逾期判定 Logic 候选', reason: '按截止时间与当前进度推断逾期；需证据要求确认。', state: 'pending' })
  return seeds
}

function startDesign() {
  if (!brief.value.trim()) { message.warning('请先输入业务问题或设计目标'); return }
  sessionTitle.value = brief.value.length > 24 ? `${brief.value.slice(0, 24)}…` : brief.value
  proposals.value = seedProposals()
  inWorkspace.value = true
  saveSession(false)
}
function openSampleSession() {
  brief.value = '根据督办管理办法，设计任务、责任单位、反馈记录及其关系，并给出默认任务 View。'
  sessionTitle.value = '督办业务对象设计'
  proposals.value = seedProposals()
  inWorkspace.value = true
}
function backToBrief() { inWorkspace.value = false }
function acceptProposal(id: string) { const p = proposals.value.find(x => x.id === id); if (p) { p.state = 'accepted'; message.success(`已将"${p.summary}"加入 ChangeSet（草稿 Proposal）`) } }
function rejectProposal(id: string) { const p = proposals.value.find(x => x.id === id); if (p) p.state = 'rejected' }
function sendAnswer() { const v = answerDraft.value.trim(); if (!v) return; dialogNotes.value.push(v); answerDraft.value = ''; message.info('已记入当前设计上下文') }
function submitReview() {
  if (pendingCount.value > 0) { message.warning(`还有 ${pendingCount.value} 项 Proposal 未确认，请先逐项处理`); return }
  saveSession(false)
  message.success('ChangeSet 已标记为待人工审阅（pending_approval），装包生效前不改已发布定义')
}
function saveSession(notify: boolean) {
  try {
    localStorage.setItem('cognitive-ontology-ai-design-session-v1', JSON.stringify({ model_ref: modelRef.value, brief: brief.value, context: { resources: sourceState.resources, documents: sourceState.documents.map(d => d.name), ontology_refs: sourceState.ontology_refs, sample_data: sourceState.sample }, updated_at: new Date().toISOString() }))
    if (notify) message.success('设计会话已保存到本地')
  } catch { if (notify) message.warning('当前浏览器不允许保存本地草稿') }
}

onMounted(async () => {
  const [modelsRes, resourcesRes, entitiesRes, relationsRes] = await Promise.all([
    getAiFoundationModels(), getBusinessResources(), getBusinessMapEntities({ limit: 40 }), getBusinessMapRelations({ limit: 40 })
  ])
  if (modelsRes.state === ServiceStateEnum.Ready && modelsRes.data?.models?.length) {
    modelOptions.value = modelsRes.data.models.map(m => ({ label: `${m.name} · ${m.provider}`, value: `model-service://${m.id}` }))
    modelRef.value = modelOptions.value[0]!.value
  }
  if (resourcesRes.state === ServiceStateEnum.Ready && resourcesRes.data?.items?.length) {
    resourceOptions.value = resourcesRes.data.items.map(r => ({ id: r.id, type: r.type, label: r.name, meta: `${r.type} · ${r.status}`, mark: r.type.slice(0, 3).toUpperCase() }))
  }
  const onto: PickerOption[] = []
  if (entitiesRes.state === ServiceStateEnum.Ready && entitiesRes.data?.items) {
    entitiesRes.data.items.forEach(e => onto.push({ id: `object://${e.name}`, type: 'object', label: `${e.alias || e.name}`, meta: `object://${e.name} · ${e.lifecycle_label || e.lifecycle_state || 'Active'}`, mark: 'O' }))
  }
  if (relationsRes.state === ServiceStateEnum.Ready && relationsRes.data?.items) {
    relationsRes.data.items.forEach(r => onto.push({ id: `relation://${r.name}`, type: 'relation', label: r.name, meta: `${r.source} → ${r.target}`, mark: 'R' }))
  }
  ontologyOptions.value = onto
})
</script>

<style scoped lang="scss">
.ai-design-page { min-height: 100vh; padding: 22px clamp(18px, 3.4vw, 42px) 52px; color: var(--ink); }
.sample-ribbon { display: flex; align-items: baseline; gap: 10px; flex-wrap: wrap; margin-bottom: 16px; padding: 9px 12px; border: 1px dashed #ccb9a8; border-radius: 8px; background: rgba(255, 253, 249, 0.7); font-size: 10px; color: var(--muted); b { color: #805033; } code { margin-left: auto; color: #9a8e84; font-size: 9px; } }
.eyebrow { color: var(--graph); font-size: 9px; font-weight: 900; text-transform: uppercase; }
.page-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 24px; margin-bottom: 20px; h1 { margin: 4px 0 7px; font-family: system-ui, sans-serif; font-size: 29px; } p { max-width: 720px; margin: 0; color: var(--muted); font-size: 12px; line-height: 1.7; } }
.ghost-link { flex: 0 0 auto; padding: 8px 12px; border: 1px solid #ccb9a8; border-radius: 7px; background: rgba(255, 255, 255, 0.74); color: #805033; font-size: 11px; font-weight: 850; text-decoration: none; cursor: pointer; &.small { padding: 4px 8px; font-size: 10px; } &:hover { border-color: var(--graph); background: #fff; } }
.brief-layout { display: grid; grid-template-columns: minmax(0, 1.45fr) minmax(280px, 0.55fr); gap: 18px; }
.brief-card { padding: clamp(20px, 3vw, 36px); border: 1px solid var(--line); border-radius: 14px; background: rgba(255, 253, 249, 0.93); }
.step-no { width: 32px; height: 32px; display: grid; place-items: center; margin-bottom: 18px; border: 1px solid #d2b69f; border-radius: 50%; color: var(--graph); font-family: system-ui, sans-serif; font-weight: 700; }
.brief-card h2 { margin: 0; font-family: system-ui, sans-serif; font-size: 26px; }
.brief-card > p { max-width: 690px; margin: 8px 0 22px; color: var(--muted); font-size: 12px; line-height: 1.7; }
.model-selector { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 16px; align-items: center; margin-bottom: 18px; padding: 12px 14px; border: 1px solid var(--line); border-radius: 10px; background: rgba(248, 244, 238, 0.7); span { display: block; margin-bottom: 3px; font-size: 9px; font-weight: 900; text-transform: uppercase; color: var(--muted); } small { display: block; color: var(--muted); font-size: 9px; line-height: 1.5; } }
.model-select { min-width: 240px; }
.field-label { display: block; margin: 0 0 8px; color: #514b45; font-size: 11px; font-weight: 900; }
.design-brief { width: 100%; min-height: 116px; resize: vertical; padding: 15px 16px; border: 1px solid #cec2b7; border-radius: 11px; outline: none; background: #FFFFFF; color: var(--ink); font-family: system-ui, sans-serif; font-size: 15px; line-height: 1.7; &:focus { border-color: var(--graph); } }
.source-row { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 8px; margin: 18px 0; }
.source-card { min-height: 92px; padding: 11px; border: 1px solid var(--line); border-radius: 10px; background: #faf7f2; text-align: left; cursor: pointer; &:hover, &.selected { border-color: #b98865; background: #fff7ef; } .source-top { display: flex; align-items: flex-start; justify-content: space-between; } i { width: 23px; height: 23px; display: grid; place-items: center; border-radius: 6px; background: var(--paper-deep, #eee7de); color: var(--graph); font-style: normal; font-weight: 900; } .source-count { padding: 3px 5px; border-radius: 99px; background: #F3F4F6; color: #8a7e72; font-size: 7px; font-style: normal; font-weight: 900; } b { display: block; margin-top: 7px; font-size: 11px; } small { display: block; margin-top: 3px; color: var(--muted); font-size: 9px; } .source-value { display: block; overflow: hidden; margin-top: 6px; color: #9a8e84; font-size: 8px; text-overflow: ellipsis; white-space: nowrap; } &.selected .source-value { color: var(--graph); font-weight: 800; } }
.scope-row { display: flex; align-items: center; gap: 7px; flex-wrap: wrap; margin-top: 4px; > span { margin-right: 5px; color: var(--muted); font-size: 10px; font-weight: 900; } }
.scope-chip { position: relative; input { position: absolute; opacity: 0; } span { display: block; padding: 7px 10px; border: 1px solid var(--line); border-radius: 999px; background: #fff; color: #716960; font-size: 10px; font-weight: 800; cursor: pointer; } &.on span { border-color: #96aa9c; background: #e5eee7; color: #526f5d; } }
.brief-foot { display: flex; align-items: center; justify-content: space-between; gap: 15px; margin-top: 22px; padding-top: 18px; border-top: 1px solid var(--line-soft); p { margin: 0; color: var(--muted); font-size: 10px; line-height: 1.6; } }
.recent-card { padding: 20px; border: 1px solid var(--line); border-radius: 14px; background: rgba(255, 253, 249, 0.93); }
.recent-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; h3 { margin: 0; font-family: system-ui, sans-serif; font-size: 17px; } span { color: var(--muted); font-size: 9px; } }
.session-list { display: grid; gap: 8px; }
.session { width: 100%; display: grid; grid-template-columns: 28px 1fr auto; gap: 10px; align-items: start; padding: 11px; border: 1px solid var(--line-soft); border-radius: 10px; background: #FFFFFF; text-align: left; cursor: pointer; &:hover { border-color: #c8b8aa; } b { display: block; font-size: 11px; } small { display: block; margin-top: 4px; color: var(--muted); font-size: 9px; } em { padding: 3px 6px; border-radius: 99px; background: #f4eee7; color: #8b6d54; font-size: 8px; font-style: normal; font-weight: 900; } }
.session-mark { width: 28px; height: 28px; display: grid; place-items: center; border-radius: 8px; background: #e7eef0; color: #4f6d79; font-family: system-ui, sans-serif; font-weight: 800; }
.principle { margin-top: 16px; padding: 13px; border-left: 2px solid var(--graph); background: #f9f2eb; color: #6e6258; font-family: system-ui, sans-serif; font-size: 11px; line-height: 1.7; }

.workspace { border: 1px solid var(--line); border-radius: 14px; background: #fffdf9; overflow: hidden; }
.work-head { display: flex; align-items: center; justify-content: space-between; gap: 20px; padding: 14px 18px; border-bottom: 1px solid var(--line); background: #fbf8f3; }
.work-crumb { display: flex; align-items: center; gap: 7px; color: var(--muted); font-size: 9px; }
.work-title { display: flex; align-items: center; gap: 10px; margin-top: 6px; h2 { margin: 0; font-family: system-ui, sans-serif; font-size: 20px; } }
.draft-pill { padding: 4px 7px; border-radius: 99px; background: #f4eadf; color: var(--graph); font-size: 8px; font-weight: 900; }
.work-actions { display: flex; align-items: center; gap: 8px; }
.work-model { color: var(--muted); font-size: 10px; }
.work-grid { display: grid; grid-template-columns: minmax(220px, 0.7fr) minmax(420px, 1.5fr) minmax(240px, 0.75fr); min-height: 560px; }
.dialog-pane { display: grid; grid-template-rows: auto minmax(0, 1fr) auto; border-right: 1px solid var(--line); background: #f8f4ee; }
.pane-head { display: flex; align-items: center; justify-content: space-between; padding: 12px 14px; border-bottom: 1px solid var(--line-soft); h3 { margin: 0; font-family: system-ui, sans-serif; font-size: 14px; } span { color: var(--muted); font-size: 8px; } }
.dialog { display: grid; align-content: start; gap: 12px; overflow: auto; padding: 16px 14px; }
.message { max-width: 92%; padding: 11px 12px; border-radius: 5px 12px 12px 12px; border: 1px solid var(--line-soft); background: #fff; color: #514b45; font-size: 10px; line-height: 1.65; b { display: block; margin-bottom: 5px; color: var(--ink); font-size: 9px; } &.user { justify-self: end; border-radius: 12px 5px 12px 12px; border-color: #cfbba9; background: #f3e7dc; color: #633d27; } }
.composer { display: grid; grid-template-columns: 1fr 31px; gap: 7px; padding: 11px; border-top: 1px solid var(--line); background: #fff; input { min-width: 0; padding: 8px 9px; border: 1px solid var(--line); border-radius: 8px; outline: none; font-size: 10px; } button { border: 0; border-radius: 8px; background: var(--ink); color: #fff; cursor: pointer; } }
.proposal-pane { background: #fff; }
.proposal-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 12px 14px; border-bottom: 1px solid var(--line-soft); strong { font-family: system-ui, sans-serif; font-size: 14px; } }
.summary-strip { display: flex; gap: 7px; span { padding: 5px 7px; border-radius: 6px; background: #f4f0ea; color: #655e57; font-size: 8px; font-weight: 800; } }
.proposal-list { display: grid; gap: 7px; padding: 14px; }
.proposal-row { display: grid; grid-template-columns: 31px minmax(0, 1fr) auto; gap: 9px; align-items: center; padding: 10px; border: 1px solid var(--line-soft); border-radius: 9px; background: #fff; &.accepted { border-color: #b8c9bd; background: #f5faf6; } &.rejected { opacity: 0.48; } }
.proposal-icon { width: 31px; height: 31px; display: grid; place-items: center; border-radius: 8px; background: #f2ebe4; color: var(--graph); font-family: system-ui, sans-serif; font-weight: 800; }
.proposal-copy { b { display: block; font-size: 10px; } small { display: block; margin-top: 3px; color: var(--muted); font-size: 8px; line-height: 1.4; } }
.proposal-actions { display: flex; align-items: center; gap: 5px; button { width: 27px; height: 27px; border: 1px solid var(--line); border-radius: 7px; background: #fff; color: var(--muted); cursor: pointer; &:hover { border-color: #caa98e; color: var(--graph); } } }
.to-editor { padding: 5px 7px; border: 1px solid var(--line); border-radius: 7px; color: var(--graph); font-size: 8px; font-weight: 900; text-decoration: none; &:hover { border-color: #caa98e; } }
.proposal-state { font-size: 8px; font-weight: 900; color: var(--muted); &.good { color: #526f5d; } }
.change-pane { border-left: 1px solid var(--line); background: #f8f4ee; }
.change-body { padding: 14px; }
.change-id { padding: 10px; border: 1px solid #d4c7bb; border-radius: 9px; background: #fff; code { display: block; color: var(--graph); font-size: 9px; font-weight: 800; } span { display: block; margin-top: 5px; color: var(--muted); font-size: 8px; } }
.change-metrics { display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; margin: 12px 0; }
.metric { padding: 9px 5px; border: 1px solid var(--line-soft); border-radius: 8px; background: #fff; text-align: center; b { display: block; font-family: system-ui, sans-serif; font-size: 20px; } small { display: block; margin-top: 2px; color: var(--muted); font-size: 7px; } }
.guard-note { padding: 10px; border-left: 2px solid #526f5d; background: #e5eee7; color: #536158; font-family: system-ui, sans-serif; font-size: 9px; line-height: 1.65; }
.drawer-desc { margin: 0 0 14px; color: var(--muted); font-size: 11px; line-height: 1.6; }

@media (max-width: 1100px) { .brief-layout { grid-template-columns: 1fr; } .work-grid { grid-template-columns: 1fr; } .change-pane, .dialog-pane { border: 0; border-top: 1px solid var(--line); } }
@media (max-width: 640px) { .source-row { grid-template-columns: 1fr 1fr; } .brief-foot { align-items: flex-start; flex-direction: column; } }
</style>
