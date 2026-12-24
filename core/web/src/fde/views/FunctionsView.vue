<template>
  <section v-if="inAipLogicStudio" class="functions-page studio-host" aria-label="函数与 AIP Logic 编辑器">
    <LogicStudio
      embedded
      :function-id="activeStudioFn.id"
      :function-version="activeStudioFn.version"
      :function-name="activeStudioFn.name"
      @back-to-catalog="exitStudioAndReload"
      @open-skills-route="openSkillsBoundary"
    />
  </section>
  <section v-else class="functions-page" aria-label="函数">
    <!-- Top Hero Governance & Filter Card -->
    <div class="hero-card">
      <header class="bar">
        <div class="title-group">
          <h1>函数</h1>
          <span class="subtitle-chip">Functions · 业务计算能力与 Function API</span>
          <span class="status-pill" :class="{ ok: readyCount > 0 }">
            <i class="status-dot" aria-hidden="true" />
            {{ allCatalogCount }} 项函数 · {{ readyCount }} 项可在线调用
          </span>
        </div>
        <div class="bar-tools">
          <GroupFilter kind="function" />
          <router-link class="ghost-link" :to="{ name: 'CognitiveOntologySkills', query: context }">智能体技能 ↗</router-link>
          <router-link class="ghost-link" :to="{ name: 'CognitiveGlossary', query: { ...context, tab: 'compliance' } }">术语贯标 ↗</router-link>
          <router-link class="ghost-link" :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'logic' } }">规则逻辑 ↗</router-link>
          <button type="button" class="btn" :disabled="loading" @click="loadAll">刷新</button>
          <button type="button" class="btn primary" @click="openCreateModal">＋ 新建函数</button>
        </div>
      </header>

      <div class="filter-bar">
        <div class="mode-pills" role="group" aria-label="按实现方式筛选">
          <button type="button" :class="{ active: modeFilter === 'all' }" @click="modeFilter = 'all'">
            全部 <small>{{ allCatalogCount }}</small>
          </button>
          <button type="button" :class="{ active: modeFilter === 'aip_logic' }" @click="modeFilter = 'aip_logic'">
            AIP Logic 复合逻辑 <small>{{ logicItems.length }}</small>
          </button>
          <button type="button" :class="{ active: modeFilter === 'calculation' }" @click="modeFilter = 'calculation'">
            确定性纯计算 Calculation <small>{{ countByMode('calculation') }}</small>
          </button>
          <button type="button" :class="{ active: modeFilter === 'ontology_query' }" @click="modeFilter = 'ontology_query'">
            本体受限查询 Ontology Query <small>{{ countByMode('ontology_query') }}</small>
          </button>
        </div>

        <label class="search">
          <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
          <input
            v-model="keyword"
            type="search"
            aria-label="搜索函数"
            placeholder="搜索函数名称、API 标识、标量类型或对象引用…"
          />
        </label>
      </div>
    </div>

    <p v-if="errorMsg" role="alert" class="banner err">{{ errorMsg }}</p>
    <p v-if="noticeMsg" role="status" class="banner info">{{ noticeMsg }}</p>

    <div class="workspace-grid">
      <!-- Left Catalog Rail -->
      <aside class="catalog-rail" aria-label="函数契约目录">
        <div v-if="loading && !items.length" class="empty-card">正在读取函数定义目录…</div>
        <div v-else-if="!filteredItems.length && !filteredLogicItems.length" class="empty-card">
          <OntologyBadge resource="function" :size="32" />
          <strong>{{ allCatalogCount ? '没有匹配筛选条件的函数' : '当前工作区尚未定义函数契约' }}</strong>
          <p>支持通过 AIP Logic 可视化构建复合业务逻辑并发布为 API，或编写无副作用确定性标量表达式。</p>
          <button type="button" class="btn primary" @click="openCreateModal">＋ 新建第一个函数</button>
        </div>

        <article
          v-for="lf in filteredLogicItems"
          :key="fnKey(lf)"
          class="fn-card logic-card"
          :data-fn-id="lf.spec.id"
        >
          <div class="fc-top">
            <span class="mode-tag aip_logic">AIP Logic</span>
            <span class="status-tag" :class="lf.spec.status === 'published' ? 'ready' : 'pending'">
              {{ lf.spec.status === 'published' ? '已发布 API' : '草稿' }} · v{{ lf.spec.version }}
            </span>
          </div>
          <button
            type="button"
            class="fn-card-open"
            @click="openLogicFunction(lf.spec.id, lf.spec.version)"
          >
            <strong class="fc-name">{{ lf.spec.name }}</strong>
            <code class="fc-id">{{ lf.spec.id }}</code>
          </button>
          <div class="fc-foot">
            <code class="sig-preview">{{ formatSignatureShort(lf) }}</code>
            <div class="fc-foot-actions">
              <button
                v-if="lf.spec.status !== 'published' && !isSeededBaseline(lf)"
                type="button"
                class="card-del-btn"
                :disabled="saving"
                :aria-label="`删除草稿 ${lf.spec.id}@${lf.spec.version}`"
                @click.stop="deleteDraftFunction(lf)"
              >
                删除
              </button>
              <button
                type="button"
                class="open-hint-btn"
                @click="openLogicFunction(lf.spec.id, lf.spec.version)"
              >
                进入编辑器 →
              </button>
            </div>
          </div>
        </article>

        <button
          v-for="fn in filteredItems"
          :key="fnKey(fn)"
          type="button"
          class="fn-card"
          :class="{ active: current && fnKey(current) === fnKey(fn) }"
          :data-fn-id="fn.spec.id"
          @click="selectFunction(fn)"
        >
          <div class="fc-top">
            <span class="mode-tag" :class="fn.spec.mode || 'calculation'">
              {{ fn.spec.mode === 'ontology_query' ? '本体查询 Query' : '纯计算 Calc' }}
            </span>
            <span class="status-tag" :class="fn.binding_status === 'ready' ? 'ready' : 'pending'">
              {{ fn.spec.status === 'published' ? '已发布' : fn.binding_status === 'ready' ? '可执行草稿' : '待绑定执行器' }} · v{{ fn.spec.version }}
            </span>
          </div>
          <strong class="fc-name">{{ fn.spec.name }}</strong>
          <code class="fc-id">{{ fn.spec.id }}</code>
          <div class="fc-foot">
            <code class="sig-preview">{{ formatSignatureShort(fn) }}</code>
          </div>
        </button>
      </aside>

      <!-- Right 3-Stage Function Contract & Live Test Console -->
      <article v-if="current" class="detail-panel" aria-label="函数契约编辑器">
        <header class="detail-head">
          <div class="dh-top">
            <div class="dh-identity">
              <h2>{{ current.spec.name }}</h2>
              <code class="id-chip">{{ current.spec.id }}@{{ current.spec.version }}</code>
              <span class="mode-tag" :class="current.spec.mode || 'calculation'">
                {{ current.spec.mode === 'ontology_query' ? 'Ontology Query · 本体受限查询' : 'Calculation · 确定性纯计算' }}
              </span>
              <span class="status-tag" :class="current.binding_status === 'ready' && !dirty ? 'ready' : 'pending'">
                {{ dirty ? '未保存改动' : current.binding_status === 'ready' ? `可执行 · r${current.revision}` : `待绑定 · r${current.revision}` }}
              </span>
            </div>

            <div class="dh-actions">
              <span v-if="isSeededBaseline(current)" class="status-tag pending">
                预置基线 · {{ current.spec.owner }}
              </span>
              <AssetGroups
                v-if="current.revision > 0"
                :asset="{ kind: 'function', id: current.spec.id, version: current.spec.version }"
                @changed="loadAll"
              />
              <button
                v-if="!isSeededBaseline(current) && current.revision > 0 && current.spec.status !== 'published'"
                type="button"
                class="btn danger"
                :disabled="saving"
                @click="deleteDraftFunction(current)"
              >
                删除草稿
              </button>
              <button
                v-if="isSeededBaseline(current)"
                type="button"
                class="btn primary"
                :disabled="saving"
                @click="forkAsEditableDraft"
              >
                {{ saving ? '派生中…' : '派生为我的草稿' }}
              </button>
              <button v-else type="button" class="btn primary" :disabled="saving" @click="saveCurrent">
                {{ saving ? '保存中…' : '保存草稿' }}
              </button>
            </div>
          </div>

          <div class="meta-edit">
            <label class="inline-field">
              <span>函数名称</span>
              <input v-model="current.spec.name" type="text" aria-label="函数名称" @input="markDirty" />
            </label>
            <label class="inline-field">
              <span>业务说明</span>
              <input v-model="current.spec.description" type="text" aria-label="函数业务说明" placeholder="说明计算口径、量纲约束与消费场景…" @input="markDirty" />
            </label>
          </div>
        </header>

        <!-- Stage 1: I/O Signature & Ontology Read Ceiling -->
        <section class="stage-section" aria-label="Signature 入参返回值契约">
          <div class="stage-head">
            <span class="stage-num">1</span>
            <strong>Signature &amp; Read Scope · 入参返回值契约与读取上限</strong>
            <span class="stage-meta">
              {{ current.spec.deterministic ? 'Deterministic · 无副作用纯函数' : `固定本体版本 v${current.spec.ontology_version || catalogVersion}` }}
            </span>
          </div>

          <div class="ports-grid">
            <div class="port-col">
              <div class="port-head">
                <strong>输入参数 Inputs ({{ current.spec.inputs.length }})</strong>
              </div>
              <div v-for="(inp, idx) in current.spec.inputs" :key="'in:' + idx" class="port-card">
                <code>{{ inp.name }}</code>
                <span v-if="inp.kind === 'object_ref'" class="obj-port" :style="{ '--hue': objectTone(inp.object_type_ref || 'Organization') }">
                  ObjectRef&lt;{{ inp.object_type_ref }}&gt;
                </span>
                <span v-else class="vt-port">
                  {{ inp.type || 'scalar' }}
                  <small v-if="inp.term_ref">· {{ inp.term_ref }}</small>
                </span>
              </div>
            </div>

            <div class="port-col">
              <div class="port-head">
                <strong>返回值 Output ({{ current.spec.outputs.length }})</strong>
              </div>
              <div v-for="(out, idx) in current.spec.outputs" :key="'out:' + idx" class="port-card output">
                <code>{{ out.name }}</code>
                <span class="vt-port">
                  {{ out.type || 'scalar' }}
                  <small v-if="out.term_ref">· {{ out.term_ref }}</small>
                </span>
              </div>
            </div>
          </div>

          <div v-if="current.spec.mode === 'ontology_query' && current.spec.allowed_reads?.length" class="reads-ceiling">
            <small>显式本体读取白名单 (Allowed Reads Ceiling)：</small>
            <div v-for="scope in current.spec.allowed_reads" :key="scope.object_type" class="ceiling-row">
              <span class="host-pill" :style="{ '--hue': objectTone(scope.object_type) }">
                {{ entityName(scope.object_type) }} <code>{{ scope.object_type }}</code>
              </span>
              <code v-for="p in scope.properties || []" :key="p" class="read-prop">.{{ p }}</code>
              <code v-for="lk in scope.links || []" :key="lk" class="read-link">↔ {{ lk }}</code>
            </div>
          </div>
        </section>

        <!-- Stage 2: Implementation -->
        <section class="stage-section" aria-label="Implementation 函数实现">
          <div class="stage-head">
            <span class="stage-num">2</span>
            <strong>Implementation · {{ current.implementation.kind === 'expression' ? '受限确定性表达式 (Expression)' : 'Python 类型化签名契约' }}</strong>
            <code class="stage-meta">{{ current.spec.implementation_ref || current.implementation.kind }}</code>
          </div>

          <label v-if="current.implementation.kind === 'expression'" class="code-field">
            <span>求值表达式（支持 + - * / % 比较逻辑及 min / max / abs / round / len / date_diff 白名单函数）</span>
            <textarea
              v-model="current.implementation.source"
              rows="2"
              class="code-editor"
              aria-label="函数求值表达式"
              placeholder="如 round(exposure_amount_fen * 10000 / max(1, appraised_value_fen), 0)"
              @input="markDirty"
            />
          </label>

          <div v-else class="python-stub">
            <pre aria-label="生成的 Python 签名">{{ pythonSignatureStub(current) }}</pre>
            <textarea
              v-model="current.implementation.body"
              rows="4"
              class="code-editor attached"
              aria-label="Python 函数体"
              placeholder="    # 仅允许访问 Allowed Reads 白名单声明的对象属性与关联边"
              @input="markDirty"
            />
          </div>
        </section>

        <!-- Stage 3: Live Server Execution Test Console -->
        <section class="stage-section" aria-label="Live Test Console 服务端求值测试">
          <div class="stage-head">
            <span class="stage-num">3</span>
            <strong>Live Test Console · 服务端确定性求值与标量契约校验</strong>
            <button
              type="button"
              class="btn small primary push-right"
              :disabled="testing || current.implementation.kind !== 'expression'"
              @click="runServerTest"
            >
              {{ testing ? '求值中…' : '▷ 运行服务端测试' }}
            </button>
          </div>

          <p v-if="current.implementation.kind !== 'expression'" class="muted">
            当前函数为 `ontology_query / python` 受限查询契约，查询执行器（Query Runner）尚未绑定运行时容器，平台拒绝伪造模拟输出。
          </p>

          <template v-else>
            <div class="test-inputs-grid">
              <label v-for="inp in current.spec.inputs" :key="inp.name" class="sim-field">
                <span>输入 <code>{{ inp.name }}</code> ({{ inp.type }})</span>
                <input v-model="testInputs[inp.name]" type="text" :aria-label="'测试输入 ' + inp.name" />
              </label>
            </div>

            <div v-if="testOutput" class="test-result-card" :class="testOutput.ok ? 'ok' : 'err'" data-fn-test-result>
              <div class="tr-head">
                <span class="status-tag" :class="testOutput.ok ? 'ready' : 'err'">{{ testOutput.badge }}</span>
                <code v-if="testOutput.meta">{{ testOutput.meta }}</code>
              </div>
              <pre>{{ testOutput.detail }}</pre>
            </div>
          </template>
        </section>
      </article>
    </div>

    <!-- Create Function Modal -->
    <dialog v-if="showCreateModal" open class="modal-backdrop" aria-label="新建函数" @click.self="showCreateModal = false">
      <form class="modal-card" @submit.prevent="confirmCreateFunction">
        <h3>新建函数 (Function)</h3>
        <p class="muted">先定义业务计算能力，再选择实现方式；发布后统一暴露为可版本化调用的 Function API。</p>

        <label class="modal-field">
          <span>函数名称</span>
          <input v-model="createForm.name" type="text" required aria-label="新函数名称" placeholder="如：关联担保复核 / 计算净敞口覆盖倍数" />
        </label>

        <div class="modal-field">
          <span>实现方式</span>
          <div class="impl-choice-grid" role="radiogroup" aria-label="选择函数实现方式">
            <label class="impl-choice" :class="{ active: createForm.implKind === 'aip_logic' }">
              <input v-model="createForm.implKind" type="radio" value="aip_logic" />
              <div>
                <strong>AIP Logic（推荐）</strong>
                <small>三段式块编排（本体查询 + 受控推理 + 规则公式），试跑后一键 Publish 为 API</small>
              </div>
            </label>
            <label class="impl-choice" :class="{ active: createForm.implKind === 'expression' }">
              <input v-model="createForm.implKind" type="radio" value="expression" />
              <div>
                <strong>Expression 标量公式</strong>
                <small>单行无副作用确定性算术表达式（如抵质押率、折算额度计算）</small>
              </div>
            </label>
          </div>
        </div>

        <template v-if="createForm.implKind === 'expression'">
          <div class="modal-two">
            <label class="modal-field">
              <span>入参 1 名称与标量类型</span>
              <div class="inline-pair">
                <input v-model="createForm.in1Name" type="text" required aria-label="新函数入参1" placeholder="amount_a" />
                <select v-model="createForm.in1Type" aria-label="新函数入参1标量类型">
                  <option v-for="st in scalarTypeOptions" :key="st.value" :value="st.value">
                    {{ st.label }}
                  </option>
                </select>
              </div>
            </label>
            <label class="modal-field">
              <span>返回值名称与标量类型</span>
              <div class="inline-pair">
                <input v-model="createForm.outName" type="text" required aria-label="新函数返回值" placeholder="result_val" />
                <select v-model="createForm.outType" aria-label="新函数返回值类型">
                  <option v-for="st in scalarTypeOptions" :key="st.value" :value="st.value">
                    {{ st.label }}
                  </option>
                </select>
              </div>
            </label>
          </div>

          <label class="modal-field">
            <span>初始求值表达式</span>
            <input v-model="createForm.expr" type="text" required aria-label="新函数表达式" placeholder="如 round(amount_a / 100, 0)" />
          </label>
        </template>

        <div class="auto-id-bar">
          <span>API 函数标识</span>
          <code data-generated-fn-id>{{ previewGeneratedFnId }}@1.0.0</code>
        </div>

        <footer class="modal-foot">
          <button type="button" class="btn" @click="showCreateModal = false">取消</button>
          <button type="submit" class="btn primary">
            {{ createForm.implKind === 'aip_logic' ? '创建并进入 AIP Logic 编辑器' : '创建并打开测试台' }}
          </button>
        </footer>
      </form>
    </dialog>
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import AssetGroups from '../components/AssetGroups.vue'
import GroupFilter from '../components/GroupFilter.vue'
import LogicStudio from '../components/logic-review/LogicStudio.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupScope } from '../api/groups.api'
import { objectTone } from '../composables/objectTone'
import { resourceCountsKey } from '../composables/ontologyNavigation'
import { builtinFunctionScalarTypes } from '../composables/typeCompatibility'
import { workspaceQuery } from '../composables/workspaceQuery'

interface FunctionPort {
  kind?: string
  object_type_ref?: string
  term_ref?: string
  name: string
  type: string
  required?: boolean
}

interface FunctionReadScope {
  object_type: string
  properties?: string[]
  links?: string[]
}

interface FunctionDefinition {
  spec: {
    id: string
    name: string
    version: string
    owner?: string
    status?: string
    description?: string
    mode?: string
    ontology_version?: string
    allowed_reads?: FunctionReadScope[]
    inputs: FunctionPort[]
    outputs: FunctionPort[]
    implementation_ref?: string
    deterministic?: boolean
  }
  implementation: {
    kind: string
    source: string
    body?: string
    entry_point: string
    reference: string
    logic_graph?: Record<string, unknown>
  }
  unit_tests?: Array<Record<string, unknown>>
  revision: number
  updated_at?: string
  binding_status: string
}

const route = useRoute()
const router = useRouter()
const context = computed(() => workspaceQuery(route.query))
const inAipLogicStudio = computed(() => route.query.studio === 'aip-logic')

const activeStudioFn = computed(() => {
  const qid = String(route.query.function_id || 'guarantee_review')
  const qver = String(route.query.version || '')
  const candidates = items.value.filter(f => f.spec.id === qid && f.implementation.kind === 'aip_logic')
  const exact = qver ? candidates.find(f => f.spec.version === qver) : null
  const picked =
    exact ||
    candidates.find(f => f.spec.status !== 'published') ||
    candidates[candidates.length - 1] ||
    null
  return {
    id: picked?.spec.id || qid,
    name: picked?.spec.name || qid,
    version: picked?.spec.version || qver || ''
  }
})

function setStudioMode(open: boolean, fnId?: string, fnVersion?: string) {
  const nextQuery: Record<string, any> = { ...route.query }
  if (open) {
    nextQuery.studio = 'aip-logic'
    nextQuery.function_id = fnId || activeStudioFn.value.id
    if (fnVersion) nextQuery.version = fnVersion
    else delete nextQuery.version
  } else {
    delete nextQuery.studio
    delete nextQuery.version
  }
  void router.replace({ query: nextQuery })
}

function exitStudioAndReload() {
  setStudioMode(false)
  void loadAll()
}

function openLogicFunction(id: string, version?: string) {
  if (dirty.value && !window.confirm('当前函数有未保存修改，确定放弃修改并进入 AIP Logic 编辑器？')) return
  dirty.value = false
  setStudioMode(true, id, version)
}

function openSkillsBoundary() {
  void router.push({ name: 'CognitiveOntologySkills', query: context.value })
}
const scope = computed(() => groupScope(route.query))
const resourceCounts = inject(resourceCountsKey, {})

const items = ref<FunctionDefinition[]>([])
const current = ref<FunctionDefinition | null>(null)
const scalarTypeOptions = builtinFunctionScalarTypes
const catalogObjects = ref<Array<{ id: string; name: string }>>([])
const catalogVersion = ref('2.1.0')

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const dirty = ref(false)
const errorMsg = ref('')
const noticeMsg = ref('')

const modeFilter = ref<'all' | 'aip_logic' | 'calculation' | 'ontology_query'>('all')
const keyword = ref('')

const testInputs = reactive<Record<string, string>>({})
const testOutput = ref<{ ok: boolean; badge: string; meta: string; detail: string } | null>(null)

const showCreateModal = ref(false)
const createForm = reactive({
  name: '',
  implKind: 'aip_logic' as 'aip_logic' | 'expression',
  in1Name: 'exposure_fen',
  in1Type: 'money_fen',
  outName: 'ratio_bps',
  outType: 'rate_bps',
  expr: 'round(exposure_fen / 1000000, 0)',
})

function fnKey(d: FunctionDefinition) {
  return `${d.spec.id}@${d.spec.version}`
}

function isSeededBaseline(fn: FunctionDefinition | null): boolean {
  if (!fn || fn.revision === 0) return false
  const owner = (fn.spec.owner || '').trim()
  return owner !== '' && owner !== 'local-developer'
}

function entityName(key: string): string {
  return catalogObjects.value.find(o => o.id === key)?.name || key
}

const logicItems = computed(() =>
  items.value.filter(i => i.implementation.kind === 'aip_logic')
)

const nonLogicItems = computed(() =>
  items.value.filter(i => i.implementation.kind !== 'aip_logic')
)

const allCatalogCount = computed(() => items.value.length)
const readyCount = computed(() => items.value.filter(i => i.binding_status === 'ready').length)

function countByMode(m: 'calculation' | 'ontology_query'): number {
  return nonLogicItems.value.filter(i => (i.spec.mode || 'calculation') === m).length
}

const filteredLogicItems = computed(() => {
  if (modeFilter.value !== 'all' && modeFilter.value !== 'aip_logic') return []
  const q = keyword.value.trim().toLowerCase()
  const objQuery = String(route.query.object_type || '')
  return logicItems.value.filter(lf => {
    if (objQuery) {
      const touchesObj =
        lf.spec.inputs.some(p => p.object_type_ref === objQuery) ||
        lf.spec.allowed_reads?.some(r => r.object_type === objQuery)
      if (!touchesObj) return false
    }
    if (!q) return true
    return `${lf.spec.name} ${lf.spec.id} ${lf.spec.description || ''} ${formatSignatureShort(lf)}`
      .toLowerCase()
      .includes(q)
  })
})

const filteredItems = computed(() => {
  if (modeFilter.value === 'aip_logic') return []
  const q = keyword.value.trim().toLowerCase()
  const objQuery = String(route.query.object_type || '')
  return nonLogicItems.value.filter(fn => {
    const m = fn.spec.mode || 'calculation'
    if (modeFilter.value !== 'all' && m !== modeFilter.value) return false
    if (objQuery) {
      const touchesObj =
        fn.spec.inputs.some(p => p.object_type_ref === objQuery) ||
        fn.spec.allowed_reads?.some(r => r.object_type === objQuery)
      if (!touchesObj) return false
    }
    if (!q) return true
    const hay = [
      fn.spec.name,
      fn.spec.id,
      fn.spec.description || '',
      ...fn.spec.inputs.map(p => `${p.name} ${p.type || ''} ${p.term_ref || ''} ${p.object_type_ref || ''}`),
      ...fn.spec.outputs.map(p => `${p.name} ${p.type || ''} ${p.term_ref || ''}`),
    ].join(' ').toLowerCase()
    return hay.includes(q)
  })
})

const previewGeneratedFnId = computed(() => {
  const prefix = createForm.implKind === 'aip_logic' ? 'logic' : 'calc'
  const ascii = (createForm.name.match(/[A-Za-z][A-Za-z0-9]*/g) || []).join('_').toLowerCase().slice(0, 22)
  const existing = new Set(items.value.map(i => i.spec.id.toLowerCase()))
  if (ascii.length >= 2) {
    const base = `${prefix}_${ascii}`
    if (!existing.has(base)) return base
  }
  let seq = 1
  while (existing.has(`${prefix}_credit_fn_${String(seq).padStart(2, '0')}`)) seq++
  return `${prefix}_credit_fn_${String(seq).padStart(2, '0')}`
})

function formatSignatureShort(fn: FunctionDefinition): string {
  const ins = fn.spec.inputs.map(p => p.name).join(', ')
  const outs = fn.spec.outputs.map(p => p.name).join(', ')
  return `(${ins}) → ${outs}`
}

function pythonSignatureStub(fn: FunctionDefinition): string {
  const args = fn.spec.inputs
    .map(p => (p.kind === 'object_ref' ? `${p.name}: ObjectRef[${p.object_type_ref}]` : `${p.name}: ${p.type || 'int'}`))
    .join(', ')
  const out = fn.spec.outputs[0]?.type || 'int'
  return `def ${fn.spec.id}(${args}) -> ${out}:`
}

function markDirty() {
  dirty.value = true
  noticeMsg.value = ''
  testOutput.value = null
}

function hydrateTestDefaults(fn: FunctionDefinition) {
  for (const k of Object.keys(testInputs)) delete testInputs[k]
  for (const inp of fn.spec.inputs) {
    if (inp.name.includes('exposure')) testInputs[inp.name] = '4500000000'
    else if (inp.name.includes('appraised')) testInputs[inp.name] = '6000000000'
    else if (inp.name.includes('bps') || inp.name.includes('cap')) testInputs[inp.name] = '7000'
    else testInputs[inp.name] = inp.type === 'string' ? 'ORG-A' : '1000'
  }
  testOutput.value = null
}

function selectFunction(fn: FunctionDefinition) {
  if (current.value && fnKey(current.value) === fnKey(fn)) return
  if (dirty.value && !window.confirm('当前函数有未保存修改，确定放弃修改并切换？')) return
  current.value = JSON.parse(JSON.stringify(fn))
  dirty.value = false
  errorMsg.value = ''
  noticeMsg.value = ''
  hydrateTestDefaults(current.value!)
}

function scopeQueryString(): string {
  const params = new URLSearchParams()
  if (scope.value.scope) params.set('scope', scope.value.scope)
  if (scope.value.workspace_id) params.set('workspace_id', scope.value.workspace_id)
  if (route.query.group) params.set('group', String(route.query.group))
  const s = params.toString()
  return s ? `?${s}` : ''
}

async function fetchJson(url: string, init?: RequestInit) {
  const res = await cognitiveFetch(url, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init?.headers || {}),
    },
  })
  if (!res.ok) {
    let msg = ''
    try {
      const b = await res.json()
      msg = b.message || ''
    } catch {
      msg = await res.text()
    }
    throw new Error(msg || `请求失败 (${res.status})`)
  }
  return res.json()
}

async function loadAll() {
  loading.value = true
  errorMsg.value = ''
  try {
    const qs = scopeQueryString()
    const [fnRes, catRes] = await Promise.allSettled([
      fetchJson(`/api/cognitive/functions${qs}`),
      fetchJson(`/api/cognitive/functions/catalog${qs}`),
    ])

    if (catRes.status === 'fulfilled') {
      catalogVersion.value = String(catRes.value?.version || '2.1.0')
      catalogObjects.value = Array.isArray(catRes.value?.objects) ? catRes.value.objects : []
    }
    if (fnRes.status === 'fulfilled') {
      const list: FunctionDefinition[] = Array.isArray(fnRes.value?.items) ? fnRes.value.items : []
      items.value = list
      const scalarList = list.filter(i => i.implementation.kind !== 'aip_logic')
      resourceCounts.functions = list.length

      const requestedId = String(route.query.function_id || current.value?.spec.id || '')
      const target = scalarList.find(f => f.spec.id === requestedId) || scalarList[0] || null
      current.value = target ? JSON.parse(JSON.stringify(target)) : null
      dirty.value = false
      if (current.value) hydrateTestDefaults(current.value)
    } else {
      errorMsg.value = fnRes.reason instanceof Error ? fnRes.reason.message : '读取函数目录失败'
    }
  } finally {
    loading.value = false
  }
}

async function saveCurrent() {
  if (!current.value || saving.value) return
  saving.value = true
  errorMsg.value = ''
  noticeMsg.value = ''
  try {
    const isNew = current.value.revision === 0
    const qs = scopeQueryString()
    const url = isNew
      ? `/api/cognitive/functions${qs}`
      : `/api/cognitive/functions/${encodeURIComponent(current.value.spec.id)}${qs}`
    const saved: FunctionDefinition = await fetchJson(url, {
      method: isNew ? 'POST' : 'PATCH',
      body: JSON.stringify(current.value),
    })
    const idx = items.value.findIndex(i => fnKey(i) === fnKey(saved))
    if (idx >= 0) items.value[idx] = saved
    else items.value.unshift(saved)
    resourceCounts.functions = items.value.length
    current.value = JSON.parse(JSON.stringify(saved))
    dirty.value = false
    noticeMsg.value = `函数契约已保存 · 修订 r${saved.revision}`
  } catch (e) {
    const rawMsg = e instanceof Error ? e.message : ''
    if (rawMsg.includes('group maintenance permission required')) {
      errorMsg.value = '保存失败：当前函数为预置基线或其他责任人资产，请点击右上角「派生为我的草稿」后再修改保存。'
    } else {
      errorMsg.value = rawMsg ? `保存失败：${rawMsg}` : '保存失败'
    }
  } finally {
    saving.value = false
  }
}

async function deleteDraftFunction(fn: FunctionDefinition) {
  if (saving.value || fn.revision === 0) return
  saving.value = true
  errorMsg.value = ''
  noticeMsg.value = ''
  try {
    const params = new URLSearchParams()
    if (scope.value.scope) params.set('scope', scope.value.scope)
    if (scope.value.workspace_id) params.set('workspace_id', scope.value.workspace_id)
    params.set('version', fn.spec.version)
    const res = await cognitiveFetch(
      `/api/cognitive/functions/${encodeURIComponent(fn.spec.id)}?${params.toString()}`,
      { method: 'DELETE' }
    )
    if (!res.ok) {
      let msg = ''
      try {
        const b = await res.json()
        msg = b.message || ''
      } catch {
        msg = await res.text()
      }
      throw new Error(msg || `删除失败 (${res.status})`)
    }
    const targetKey = fnKey(fn)
    items.value = items.value.filter(i => fnKey(i) !== targetKey)
    resourceCounts.functions = items.value.length
    if (current.value && fnKey(current.value) === targetKey) {
      const nextScalar = nonLogicItems.value[0] || null
      current.value = nextScalar ? JSON.parse(JSON.stringify(nextScalar)) : null
      dirty.value = false
      if (current.value) hydrateTestDefaults(current.value)
    }
    noticeMsg.value = `已从数据库删除函数草稿 ${fn.spec.id}@${fn.spec.version}`
  } catch (e) {
    errorMsg.value = e instanceof Error ? `删除失败：${e.message}` : '删除失败'
  } finally {
    saving.value = false
  }
}

function forkAsEditableDraft() {
  if (!current.value || saving.value) return
  const baseId = current.value.spec.id.replace(/_draft(_\d+)?$/, '')
  const existing = new Set(items.value.map(i => i.spec.id.toLowerCase()))
  let candidate = `${baseId}_draft`
  let n = 2
  while (existing.has(candidate.toLowerCase())) {
    candidate = `${baseId}_draft_${n++}`
  }
  const copy: FunctionDefinition = JSON.parse(JSON.stringify(current.value))
  copy.spec.id = candidate
  copy.spec.name = `${copy.spec.name.replace(/（草稿.*）$/, '')}（草稿）`
  copy.spec.status = 'draft'
  delete copy.spec.owner
  copy.revision = 0
  current.value = copy
  dirty.value = true
  void saveCurrent()
}

async function runServerTest() {
  if (!current.value || testing.value) return
  testing.value = true
  testOutput.value = null
  try {
    const parsedInputs: Record<string, unknown> = {}
    for (const inp of current.value.spec.inputs) {
      const raw = String(testInputs[inp.name] ?? '').trim()
      const num = Number(raw)
      parsedInputs[inp.name] = raw !== '' && !Number.isNaN(num) && inp.type !== 'string' ? num : raw
    }
    const qs = scopeQueryString()
    const res = await fetchJson(`/api/cognitive/functions/test${qs}`, {
      method: 'POST',
      body: JSON.stringify({
        definition: current.value,
        inputs: parsedInputs,
      }),
    })
    testOutput.value = {
      ok: true,
      badge: '服务端求值通过 · 标量契约校验一致',
      meta: `${res.duration_ms ?? 0} ms · digest ${String(res.digest || '').slice(0, 12)}`,
      detail: JSON.stringify(res.outputs, null, 2),
    }
  } catch (e) {
    testOutput.value = {
      ok: false,
      badge: '求值或标量约束未通过',
      meta: '',
      detail: e instanceof Error ? e.message : '未知错误',
    }
  } finally {
    testing.value = false
  }
}

function openCreateModal() {
  createForm.name = ''
  createForm.implKind = 'aip_logic'
  showCreateModal.value = true
}

async function confirmCreateFunction() {
  if (!createForm.name.trim() || saving.value) return
  const id = previewGeneratedFnId.value
  if (createForm.implKind === 'aip_logic') {
    saving.value = true
    errorMsg.value = ''
    try {
      const qs = scopeQueryString()
      const payload: FunctionDefinition = {
        spec: {
          id,
          name: createForm.name.trim(),
          version: '1.0.0',
          status: 'draft',
          description: '',
          mode: 'calculation',
          deterministic: true,
          inputs: [{ kind: 'value', name: 'input_value', type: 'integer', required: true }],
          outputs: [{ kind: 'value', name: 'result_value', type: 'integer', required: true }]
        },
        implementation: {
          kind: 'aip_logic',
          source: '',
          entry_point: '',
          reference: '',
          logic_graph: {
            output_mode: 'value',
            output_bindings: { result_value: 'step_1_out' },
            blocks: [
              {
                id: 'step_1',
                kind: 'expression',
                title: '初始公式块',
                output_var: 'step_1_out',
                expression: 'input_value'
              }
            ]
          }
        },
        unit_tests: [],
        revision: 0,
        binding_status: 'ready'
      }
      const saved: FunctionDefinition = await fetchJson(`/api/cognitive/functions${qs}`, {
        method: 'POST',
        body: JSON.stringify(payload)
      })
      items.value.unshift(saved)
      resourceCounts.functions = items.value.length
      showCreateModal.value = false
      dirty.value = false
      setStudioMode(true, saved.spec.id, saved.spec.version)
    } catch (e) {
      errorMsg.value = e instanceof Error ? `创建函数失败：${e.message}` : '创建函数失败'
    } finally {
      saving.value = false
    }
    return
  }

  if (!createForm.in1Type || !createForm.outType) return
  const created: FunctionDefinition = {
    spec: {
      id,
      name: createForm.name.trim(),
      version: '1.0.0',
      status: 'draft',
      description: '围绕内置领域标量执行的无副作用确定性计算契约。',
      mode: 'calculation',
      deterministic: true,
      inputs: [
        {
          kind: 'value',
          name: createForm.in1Name.trim(),
          type: createForm.in1Type,
          required: true,
        },
      ],
      outputs: [
        {
          kind: 'value',
          name: createForm.outName.trim(),
          type: createForm.outType,
          required: true,
        },
      ],
    },
    implementation: {
      kind: 'expression',
      source: createForm.expr.trim(),
      entry_point: '',
      reference: '',
    },
    revision: 0,
    binding_status: 'ready',
  }
  showCreateModal.value = false
  current.value = created
  dirty.value = true
  hydrateTestDefaults(created)
  void saveCurrent()
}

onBeforeRouteLeave(() => !dirty.value || window.confirm('当前函数契约有未保存的修改，确定放弃修改并离开？'))

watch(() => [route.query.scope, route.query.workspace_id, route.query.group], () => {
  void loadAll()
})

onMounted(() => {
  void loadAll()
})
</script>

<style scoped>
.functions-page {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --ink-main: #182234;
  --ink-sub: #5a697e;
  --border: #dfe5ef;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
.functions-page.studio-host {
  padding: 0;
}
html[data-theme='dark'] .functions-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151d2a;
  --ink-main: #e6edf6;
  --ink-sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
}
* { box-sizing: border-box; }
h1, h2, h3, p, pre { margin: 0; }
code, pre { font: 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace; }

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
.status-dot { width: 6.5px; height: 6.5px; border-radius: 999px; background: currentColor; }

.btn, .ghost-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  color: var(--ink-main);
  font: 600 12.5px/1.3 inherit;
  text-decoration: none;
  cursor: pointer;
}
.btn:hover:enabled, .ghost-link:hover { border-color: var(--accent); color: var(--accent); background: var(--wash); }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn.primary:hover:enabled { filter: brightness(0.94); color: #fff; background: var(--accent); }
.btn.danger { color: #b91c1c; border-color: rgba(239, 68, 68, 0.35); background: rgba(239, 68, 68, 0.08); }
.btn.danger:hover:enabled { border-color: #ef4444; background: rgba(239, 68, 68, 0.14); color: #991b1b; }
.btn.small { padding: 5px 10px; font-size: 12px; border-radius: 7px; }
.btn:disabled { opacity: 0.52; cursor: not-allowed; }
.push-right { margin-left: auto; }

.mode-pills { display: flex; flex-wrap: wrap; gap: 6px; }
.mode-pills button {
  padding: 5px 11px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
  font: 560 12px/1.25 inherit;
  cursor: pointer;
}
.mode-pills button.active {
  background: var(--wash);
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 26%, transparent);
  font-weight: 650;
}

.search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: min(320px, 100%);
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

.banner {
  margin-top: 12px;
  padding: 10px 14px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 12.5px;
}
.banner.err { color: #b91c1c; border-color: rgba(239, 68, 68, 0.35); }
.banner.info { color: var(--accent); border-color: color-mix(in srgb, var(--accent) 30%, var(--border)); }

/* Master-Detail Workspace */
.workspace-grid {
  margin-top: 14px;
  flex: 1;
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  align-items: stretch;
  gap: 16px;
}
.catalog-rail { display: flex; flex-direction: column; gap: 10px; min-width: 0; }
.detail-panel { display: flex; flex-direction: column; }
.stage-section:last-child { flex: 1; align-content: start; }
.empty-card {
  display: grid;
  justify-items: start;
  gap: 10px;
  padding: 20px;
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
}
.empty-card strong { color: var(--ink-main); }

.fn-card {
  display: grid;
  gap: 5px;
  width: 100%;
  padding: 13px 15px;
  text-align: left;
  border: 1.5px solid var(--border);
  border-radius: 13px;
  background: var(--surface);
  color: var(--ink-main);
  font: inherit;
  cursor: pointer;
}
.fn-card:hover { border-color: color-mix(in srgb, var(--accent) 55%, var(--border)); }
.fn-card.active {
  border-color: var(--accent);
  box-shadow: 0 6px 18px rgba(34, 91, 218, 0.09);
}
.fc-top, .fc-foot { display: flex; align-items: center; justify-content: space-between; gap: 6px; flex-wrap: wrap; }
.mode-tag {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 630;
  background: var(--wash);
  color: var(--accent);
}
.mode-tag.ontology_query {
  color: #6d28d9;
  background: rgba(124, 58, 237, 0.11);
}
.mode-tag.aip_logic {
  color: #1d4ed8;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
}
html[data-theme='dark'] .mode-tag.ontology_query { color: #c4b5fd; }
html[data-theme='dark'] .mode-tag.aip_logic {
  color: #93c5fd;
  background: rgba(37, 99, 235, 0.2);
  border-color: rgba(96, 165, 250, 0.4);
}
.open-hint, .open-hint-btn {
  border: 0;
  padding: 0;
  background: transparent;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--accent);
  cursor: pointer;
}
.fn-card-open {
  display: grid;
  gap: 3px;
  padding: 0;
  border: 0;
  background: transparent;
  text-align: left;
  color: inherit;
  font: inherit;
  cursor: pointer;
}
.fc-foot-actions {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}
.card-del-btn {
  border: 0;
  padding: 1px 6px;
  border-radius: 5px;
  background: transparent;
  color: #b91c1c;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
}
.card-del-btn:hover:enabled {
  background: rgba(239, 68, 68, 0.12);
}
.impl-choice-grid {
  display: grid;
  gap: 8px;
}
.impl-choice {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  cursor: pointer;
}
.impl-choice.active {
  border-color: var(--accent);
  background: var(--wash);
}
.impl-choice input {
  width: auto !important;
  height: auto !important;
  margin-top: 3px;
}
.impl-choice div {
  display: grid;
  gap: 2px;
}
.impl-choice strong {
  color: var(--ink-main);
  font-size: 13px;
}
.impl-choice small {
  color: var(--ink-sub);
  font-size: 11.5px;
}

.status-tag {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 620;
}
.status-tag.ready { color: #059669; background: rgba(16, 185, 129, 0.12); }
.status-tag.pending { color: #b45309; background: rgba(245, 158, 11, 0.14); }
.status-tag.err { color: #b91c1c; background: rgba(239, 68, 68, 0.14); }
html[data-theme='dark'] .status-tag.ready { color: #34d399; }
html[data-theme='dark'] .status-tag.pending { color: #fcd34d; }

.fc-name { font-size: 14px; font-weight: 680; margin-top: 2px; }
.fc-id, .sig-preview { color: var(--ink-sub); font-size: 11px; }
.fc-foot { margin-top: 4px; padding-top: 6px; border-top: 1px solid var(--border); }

/* Right Panel */
.detail-panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 12px rgba(15, 23, 42, 0.03);
  min-width: 0;
  overflow: hidden;
}
.detail-head {
  padding: 18px 22px;
  border-bottom: 1px solid var(--border);
  display: grid;
  gap: 12px;
}
.dh-top { display: flex; align-items: flex-start; justify-content: space-between; flex-wrap: wrap; gap: 10px 14px; }
.dh-identity, .dh-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 10px; }
.dh-identity h2 { font-size: 19px; font-weight: 720; }
.id-chip {
  padding: 2px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
}
.meta-edit { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr); gap: 10px; }
.inline-field { display: flex; align-items: center; gap: 8px; min-width: 0; }
.inline-field span { font-size: 12px; color: var(--ink-sub); white-space: nowrap; }
.inline-field input {
  flex: 1;
  min-width: 0;
  height: 32px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--surface-2);
  color: var(--ink-main);
  font: 12.5px inherit;
}

.stage-section {
  padding: 16px 22px;
  border-bottom: 1px solid var(--border);
  display: grid;
  gap: 12px;
}
.stage-section:last-child { border-bottom: 0; }
.stage-head { display: flex; align-items: center; flex-wrap: wrap; gap: 9px; }
.stage-num {
  display: inline-grid;
  place-items: center;
  width: 22px;
  height: 22px;
  border-radius: 999px;
  background: var(--wash);
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
}
.stage-head strong { font-size: 14px; font-weight: 680; }
.stage-meta {
  margin-left: auto;
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 11.5px;
}

.ports-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.port-col { display: grid; align-content: start; gap: 8px; }
.port-head { font-size: 12px; color: var(--ink-sub); }
.port-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  padding: 9px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.port-card.output { border-color: color-mix(in srgb, var(--accent) 32%, var(--border)); }
.port-card > code { color: var(--ink-main); font-weight: 650; }
.vt-port {
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--wash);
  color: var(--accent);
  font: 600 11.5px ui-monospace, monospace;
}
.obj-port {
  padding: 2px 8px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--hue, var(--accent)) 12%, var(--surface));
  color: var(--hue, var(--accent));
  font: 620 11.5px ui-monospace, monospace;
}

.reads-ceiling {
  display: grid;
  gap: 7px;
  padding: 10px 13px;
  border-radius: 10px;
  border: 1px solid rgba(124, 58, 237, 0.28);
  background: color-mix(in srgb, #7c3aed 5%, var(--surface));
}
.ceiling-row { display: flex; align-items: center; flex-wrap: wrap; gap: 7px; }
.host-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--hue, var(--accent)) 12%, var(--surface));
  color: var(--hue, var(--accent));
  font-size: 11.5px;
  font-weight: 630;
}
.read-prop, .read-link {
  padding: 2px 7px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
}

.code-field { display: grid; gap: 6px; font-size: 12px; color: var(--ink-sub); }
.code-editor {
  width: 100%;
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font: 13px/1.55 ui-monospace, SFMono-Regular, Consolas, monospace;
  resize: vertical;
}
.python-stub pre {
  padding: 9px 12px;
  border: 1px solid var(--border);
  border-bottom: 0;
  border-radius: 9px 9px 0 0;
  background: var(--surface-2);
  color: #6d28d9;
  overflow-x: auto;
}
html[data-theme='dark'] .python-stub pre { color: #c4b5fd; }
.code-editor.attached { border-radius: 0 0 9px 9px; background: var(--surface); }

.test-inputs-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(210px, 1fr)); gap: 10px; }
.sim-field { display: grid; gap: 5px; font-size: 12px; color: var(--ink-sub); }
.sim-field input {
  height: 33px;
  padding: 0 10px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font: 12.5px ui-monospace, monospace;
}
.test-result-card {
  display: grid;
  gap: 8px;
  padding: 11px 14px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.test-result-card.ok { border-color: rgba(16, 185, 129, 0.35); }
.test-result-card.err { border-color: rgba(239, 68, 68, 0.35); }
.tr-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px; }
.test-result-card pre { color: var(--ink-main); white-space: pre-wrap; overflow-wrap: anywhere; }
.muted { color: var(--ink-sub); font-size: 12px; }

/* Create Modal */
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  width: 100%;
  height: 100%;
  margin: 0;
  padding: 16px;
  border: 0;
  background: rgba(15, 23, 42, 0.45);
  display: grid;
  place-items: center;
}
.modal-card {
  width: min(560px, 100%);
  padding: 20px 22px;
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  display: grid;
  gap: 12px;
  box-shadow: 0 20px 50px rgba(15, 23, 42, 0.24);
}
.modal-field { display: grid; gap: 5px; font-size: 12.5px; }
.modal-field span { color: var(--ink-sub); font-weight: 560; }
.modal-field input, .modal-field select {
  width: 100%;
  min-width: 0;
  height: 34px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font: 12.5px inherit;
}
.modal-two { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.inline-pair { display: grid; grid-template-columns: 0.9fr 1.1fr; gap: 6px; }
.auto-id-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px dashed var(--border);
  background: var(--surface-2);
  font-size: 12px;
  color: var(--ink-sub);
}
.auto-id-bar code { color: var(--accent); font-weight: 650; }
.modal-foot { display: flex; justify-content: flex-end; gap: 8px; margin-top: 4px; }

@media (max-width: 1120px) {
  .workspace-grid, .ports-grid, .meta-edit, .modal-two { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 680px) {
  .hero-card, .detail-head, .stage-section { padding: 14px; }
  .search { width: 100%; }
}
</style>
