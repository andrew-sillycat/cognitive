<template>
  <section class="ao-page oma-page" aria-label="AI 编排">
    <!-- =================================================================== -->
    <!-- STATE 1: CATALOG-FIRST FULL-WIDTH DIRECTORY                         -->
    <!-- =================================================================== -->
    <template v-if="!inBuilder">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>AI 编排</h1>
          <code v-if="ontologyMeta.domain" class="oma-mono">
            {{ ontologyMeta.domain }} v{{ ontologyMeta.version }}
          </code>
          <span class="oma-badge ok">{{ scopeLabel }}</span>
          <span class="oma-count-text">共 {{ allCatalogItems.length }} 项编排</span>
        </div>

        <div class="oma-tools">
          <div class="oma-pills" role="tablist" aria-label="编排来源筛选">
            <button
              v-for="f in filterTabs"
              :key="f.key"
              type="button"
              class="oma-pill"
              :class="{ active: sourceFilter === f.key }"
              @click="sourceFilter = f.key; pageOffset = 0"
            >
              {{ f.label }} <b>{{ f.count }}</b>
            </button>
          </div>

          <label class="oma-search">
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model.trim="searchQuery"
              type="search"
              aria-label="搜索 AI 编排"
              placeholder="搜索 Agent 名称、目标、Harness 或绑定工具…"
              @input="pageOffset = 0"
            />
          </label>

          <button type="button" class="oma-btn" :disabled="loading" @click="loadLiveCapabilities">刷新</button>
          <button
            v-if="readOnlyScope"
            type="button"
            class="oma-btn primary"
            @click="requestSharedChangeAndCreate"
          >
            提出变更并新建
          </button>
          <button
            v-else
            type="button"
            class="oma-btn primary"
            data-testid="create-ai-orchestration-btn"
            @click="startCreateAgent"
          >
            ＋ 新建委托契约
          </button>
        </div>
      </header>

      <div v-if="errorBanner" role="alert" class="ao-banner err">{{ errorBanner }}</div>

      <div class="oma-catalog-body">
        <div v-if="loading && !allCatalogItems.length" class="oma-empty" role="status">
          正在同步本体能力与 AI 编排目录…
        </div>

        <div v-else-if="!filteredItems.length" class="oma-empty">
          <strong>{{ allCatalogItems.length ? '没有匹配筛选条件的 AI 编排' : '当前工作区暂无 AI 编排定义' }}</strong>
          <span>
            {{
              allCatalogItems.length
                ? '可清空搜索词或切换来源筛选查看全部编排。'
                : '通过右上角「＋ 新建 Agent 编排」定义 Agent 目标、Harness 执行预算并绑定已版本化的本体函数、规则与行动。'
            }}
          </span>
          <button v-if="!readOnlyScope && !allCatalogItems.length" type="button" class="oma-btn primary" @click="startCreateAgent">
            ＋ 新建第一个 Agent 编排
          </button>
        </div>

        <template v-else>
          <table class="oma-table" aria-label="AI 编排目录">
            <thead>
              <tr>
                <th>委托契约名称 / 标识</th>
                <th>业务目标与职责边界</th>
                <th>获准模型与编译目标载体</th>
                <th>锁定本体能力契约</th>
                <th>来源与状态</th>
                <th class="num">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="item in pagedItems"
                :key="item.id"
                tabindex="0"
                @click="openBuilder(item)"
                @keydown.enter.prevent="openBuilder(item)"
              >
                <td>
                  <div class="oma-cell-title">
                    <span class="ao-mark" :class="item.origin">
                      {{ item.origin === 'ontology' ? '契' : '编' }}
                    </span>
                    <div class="oma-cell-stack">
                      <strong>{{ item.name || '未命名 Agent 编排' }}</strong>
                      <code>{{ item.id }}</code>
                    </div>
                  </div>
                </td>
                <td>
                  <div class="ao-goal-cell">
                    <span>{{ item.goal || '待补充业务目标与完成标准' }}</span>
                    <small v-if="item.journeyKey">关联旅程：<code>{{ item.journeyKey }}</code></small>
                  </div>
                </td>
                <td>
                  <div class="oma-cell-stack">
                    <code>{{ item.model || '未指定模型' }}</code>
                    <small>@deepseek-ai/dsh (Cordis) · ≤{{ item.maxSteps }}轮 / {{ item.timeout }}s</small>
                  </div>
                </td>
                <td>
                  <div class="oma-chip-list">
                    <code v-for="t in parseToolLines(item.tools).slice(0, 2)" :key="t" class="ao-tool-chip">
                      {{ shortToolRef(t) }}
                    </code>
                    <span v-if="parseToolLines(item.tools).length > 2" class="ao-more-chip">
                      +{{ parseToolLines(item.tools).length - 2 }}
                    </span>
                    <span v-if="!parseToolLines(item.tools).length" class="ao-muted">未绑定工具</span>
                  </div>
                </td>
                <td>
                  <span
                    class="oma-badge"
                    :class="item.origin === 'ontology' ? 'ok' : checkItemReady(item) ? 'ok' : 'pending'"
                  >
                    {{
                      item.origin === 'ontology'
                        ? '本体旅程基线'
                        : checkItemReady(item)
                          ? '草稿就绪'
                          : '本地草稿'
                    }}
                  </span>
                </td>
                <td class="num" @click.stop>
                  <div class="oma-row-actions">
                    <button
                      v-if="item.origin === 'ontology' && !readOnlyScope"
                      type="button"
                      class="oma-btn sm"
                      @click="forkFromBaseline(item)"
                    >
                      派生草稿
                    </button>
                    <button
                      v-if="item.origin === 'draft' && !readOnlyScope"
                      type="button"
                      class="oma-link-btn danger-txt"
                      @click="removeDraftAgent(item)"
                    >
                      删除
                    </button>
                    <button type="button" class="oma-link-btn" @click="openBuilder(item)">
                      {{ item.origin === 'ontology' ? '查看 →' : '构建 →' }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="oma-pager-bar">
            <ListPagination
              :total="filteredItems.length"
              :offset="pageOffset"
              :limit="pageLimit"
              label="AI 编排目录分页"
              @update:offset="pageOffset = $event"
              @update:limit="pageLimit = $event; pageOffset = 0"
            />
          </div>
        </template>
      </div>
    </template>

    <!-- =================================================================== -->
    <!-- STATE 2: AGENT ORCHESTRATION BUILDER WORKBENCH                      -->
    <!-- =================================================================== -->
    <template v-else>
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <button
            type="button"
            class="oma-btn"
            data-testid="back-to-ai-catalog"
            @click="backToCatalog"
          >
            ← 编排目录 ({{ allCatalogItems.length }})
          </button>
          <h1>{{ isBaselineReadOnly ? form.name : isNewUnsaved ? '新建 Agent 编排' : form.name || '编辑 Agent 编排' }}</h1>
          <code class="oma-mono">{{ form.id }}</code>
          <span class="oma-badge" :class="isBaselineReadOnly ? 'ok' : dirty ? 'pending' : 'ok'">
            {{ isBaselineReadOnly ? '本体旅程基线 · 只读' : dirty ? '有未保存修改' : '草稿已同步' }}
          </span>
        </div>

        <div class="oma-tools">
          <div class="oma-pills" role="tablist" aria-label="AI 编排构建分段">
            <button
              v-for="tb in builderTabs"
              :key="tb.id"
              type="button"
              role="tab"
              class="oma-pill"
              :class="{ active: activeTab === tb.id }"
              :aria-selected="activeTab === tb.id"
              @click="switchTab(tb.id)"
            >
              {{ tb.label }}
            </button>
          </div>

          <button
            v-if="isBaselineReadOnly && !readOnlyScope"
            type="button"
            class="oma-btn primary"
            @click="promoteCurrentBaselineToDraft"
          >
            派生为可编辑编排草稿
          </button>
          <button
            v-else-if="readOnlyScope"
            type="button"
            class="oma-btn"
            @click="enableSharedChangeMode"
          >
            提出变更
          </button>
          <template v-else>
            <button type="button" class="oma-btn" @click="runValidationAndOpenTab">检查配置</button>
            <button type="button" class="oma-btn primary" @click="saveCurrentDraft">保存编排草稿</button>
          </template>
        </div>
      </header>

      <div v-if="statusNotice" role="status" class="ao-banner ok">{{ statusNotice }}</div>

      <div class="ao-builder-shell">
        <div class="ao-builder-main">
          <!-- TAB 1: AGENTS (Knowledge & Delegation Contract) -->
          <section v-if="activeTab === 'agents'" class="oma-card" aria-label="委托契约定义">
            <header class="oma-card-head">
              <div>
                <strong>业务委托目标与本体知识契约绑定</strong>
                <span>在本体平台定义任务目标、获准模型版本及锁定的本体函数/规则/技能/行动契约，编译转换为 DeepSeek Harness 运行包。</span>
              </div>
              <span class="oma-mono">{{ scopeLabel }}</span>
            </header>
            <div class="oma-card-body">
              <fieldset class="ao-fieldset" :disabled="editorDisabled">
                <div class="ao-grid-2">
                  <label class="ao-field">
                    <span>Agent 名称 *</span>
                    <input
                      v-model="form.name"
                      name="name"
                      type="text"
                      placeholder="例如：对公授信担保穿透核查助手"
                      @input="markDirty"
                    />
                  </label>

                  <label class="ao-field">
                    <span>模型配置引用 *</span>
                    <input
                      v-model="form.model"
                      name="model"
                      type="text"
                      list="ao-registered-models"
                      placeholder="选择或输入已注册的模型标识"
                      @input="markDirty"
                    />
                    <datalist id="ao-registered-models">
                      <option v-for="m in registeredModels" :key="m.id" :value="m.id">
                        {{ m.name }} ({{ m.provider }} · {{ m.status === 'online' ? '在线' : '离线' }})
                      </option>
                    </datalist>
                  </label>
                </div>

                <label class="ao-field">
                  <span>业务目标与完成判据 *</span>
                  <textarea
                    v-model="form.goal"
                    name="goal"
                    rows="3"
                    placeholder="描述要完成的核查或协同目标、证据引用要求及人工裁决移交标准"
                    @input="markDirty"
                  />
                </label>

                <div class="ao-field">
                  <div class="ao-label-row">
                    <span>工具引用 * <small>每行一个固定版本契约（skill:// · function:// · logic:// · action://）</small></span>
                    <div class="ao-jump-links">
                      <router-link :to="{ name: 'CognitiveOntologySkills', query: context }">智能体技能 ↗</router-link>
                      <router-link :to="{ name: 'CognitiveFunctions', query: context }">函数 / AIP Logic ↗</router-link>
                      <router-link :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'logic' } }">规则逻辑 ↗</router-link>
                      <router-link :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'actions' } }">行动类型 ↗</router-link>
                    </div>
                  </div>
                  <textarea
                    v-model="form.tools"
                    name="tools"
                    class="ao-mono-area"
                    rows="4"
                    placeholder="function://guarantee_review@1.1.0&#10;logic://RULE_FACILITY_COLLATERAL_LTV@1.0.0&#10;action://confirm_collateral_ltv_margin@1.0.0"
                    @input="markDirty"
                  />

                  <!-- Real Ontology Capability Quick-Insert Picker -->
                  <div v-if="!editorDisabled && availableToolPalette.length" class="ao-palette">
                    <span class="ao-palette-label">从当前生效本体一键挂载契约：</span>
                    <div class="ao-palette-chips">
                      <button
                        v-for="cap in availableToolPalette"
                        :key="cap.uri"
                        type="button"
                        class="ao-cap-chip"
                        :class="{ selected: hasToolUri(cap.uri) }"
                        :title="cap.uri"
                        @click="toggleToolUri(cap.uri)"
                      >
                        <small>{{ cap.kindTag }}</small>
                        <span>{{ cap.label }}</span>
                        <code>@{{ cap.version }}</code>
                      </button>
                    </div>
                  </div>
                </div>

                <label class="ao-field">
                  <span>补充执业边界与移交指令（可选）</span>
                  <textarea
                    v-model="form.instructions"
                    name="instructions"
                    rows="2"
                    placeholder="例如：缺证时必须返回待补证清单，严禁推断补数或绕过异人复核门禁。"
                    @input="markDirty"
                  />
                </label>
              </fieldset>
            </div>
          </section>

          <!-- TAB 2: DSH GOAL & CORDIS CONTRACT -->
          <section v-else-if="activeTab === 'harness'" class="oma-card" aria-label="DeepSeek Harness 目标配置">
            <header class="oma-card-head">
              <div>
                <strong>DeepSeek Harness (`dsh-goal`) 目标与门禁契约</strong>
                <span>Cognitive 不自建 Agent Loop；本页契约将确定性编译为 DSH Cordis 插件树与 `dsh-goal` 运行策略。</span>
              </div>
            </header>
            <div class="oma-card-body">
              <fieldset class="ao-fieldset" :disabled="editorDisabled">
                <div class="ao-grid-2">
                  <label class="ao-field">
                    <span>目标智能体载体（Agent Core Runtime）</span>
                    <input
                      value="@deepseek-ai/dsh (Cordis Micro-Kernel)"
                      name="harnessRef"
                      type="text"
                      readonly
                    />
                  </label>

                  <label class="ao-field">
                    <span>绑定本体只读上下文基线（可选）</span>
                    <select v-model="form.journeyKey" @change="markDirty">
                      <option value="">不限定单旅程（按挂载工具作用域裁剪）</option>
                      <option v-for="j in liveJourneys" :key="j.key" :value="j.key">
                        {{ j.label }} ({{ j.key }} · {{ (j.reads || []).length }}项只读属性)
                      </option>
                    </select>
                  </label>
                </div>

                <div class="ao-grid-2">
                  <label class="ao-field">
                    <span>dsh-goal 最大规划轮次 (1 - 100) *</span>
                    <input
                      v-model.number="form.maxSteps"
                      name="maxSteps"
                      type="number"
                      min="1"
                      max="100"
                      @input="markDirty"
                    />
                  </label>
                  <label class="ao-field">
                    <span>单次委托超时上限 / 秒 (1 - 3600) *</span>
                    <input
                      v-model.number="form.timeout"
                      name="timeout"
                      type="number"
                      min="1"
                      max="3600"
                      @input="markDirty"
                    />
                  </label>
                </div>

                <div class="ao-policies">
                  <div class="ao-policy-row">
                    <span>受控 Action 写回编译策略</span>
                    <strong>仅编译为 validate_* 提案预演工具 · can_auto_submit = false</strong>
                  </div>
                  <div class="ao-policy-row">
                    <span>确定性函数缺证或工具异常</span>
                    <strong>挂起 dsh-goal 并输出缺口清单，禁止模型猜测补数</strong>
                  </div>
                  <div class="ao-policy-row">
                    <span>执行轨迹回流（Trajectory）</span>
                    <strong>DSH Trajectory 仅通过 trace_ref 关联审计，不直写业务事实库</strong>
                  </div>
                </div>
              </fieldset>
            </div>
          </section>

          <!-- TAB 3: DSH COMPILER & CONTRACT VERIFICATION -->
          <section v-else class="oma-card" aria-label="编译 DSH 运行包与校验">
            <header class="oma-card-head">
              <div>
                <strong>编译生成 DeepSeek Harness 运行包与本体血缘校验</strong>
                <span>向服务端编译器提交当前契约元数据，校验模型路由与本体工具存在性并输出 `dsh.config.json` 与 `dsh-goal.contract.json`。</span>
              </div>
              <div class="oma-row-actions">
                <button type="button" class="oma-btn sm" :disabled="compilingTask" @click="compileTaskToDSH">
                  {{ compilingTask ? '服务端编译中…' : '重新编译校验' }}
                </button>
                <button
                  v-if="compiledTaskBundle"
                  type="button"
                  class="oma-btn primary sm"
                  @click="downloadCompiledTaskConfig"
                >
                  下载 dsh.config.json
                </button>
              </div>
            </header>
            <div class="oma-card-body">
              <div class="ao-check-list" aria-live="polite">
                <div v-for="chk in validationChecks" :key="chk.title" class="ao-check-row">
                  <span class="ao-chk-icon" :class="chk.ok ? 'ok' : 'warn'">{{ chk.ok ? '✓' : '!' }}</span>
                  <div class="ao-chk-copy">
                    <strong>{{ chk.title }}</strong>
                    <small>{{ chk.detail }}</small>
                  </div>
                  <span class="oma-badge" :class="chk.ok ? 'ok' : 'pending'">
                    {{ chk.ok ? '校验通过' : '待完善' }}
                  </span>
                </div>
              </div>

              <div v-if="compileError" role="alert" class="ao-banner err">{{ compileError }}</div>

              <div v-if="compiledTaskBundle" class="ao-dsh-bundle" data-dsh-task-bundle>
                <div class="ao-dsh-head">
                  <div>
                    <strong>编译产物已就绪 · <code>{{ compiledTaskBundle.target_runtime }}</code></strong>
                    <small>摘要：<code>{{ compiledTaskBundle.bundle_digest }}</code></small>
                  </div>
                  <div class="oma-pills">
                    <button
                      type="button"
                      class="oma-pill"
                      :class="{ active: dshArtifactTab === 'cordis' }"
                      @click="dshArtifactTab = 'cordis'"
                    >
                      dsh.config.json
                    </button>
                    <button
                      type="button"
                      class="oma-pill"
                      :class="{ active: dshArtifactTab === 'goal' }"
                      @click="dshArtifactTab = 'goal'"
                    >
                      dsh-goal.contract.json
                    </button>
                  </div>
                </div>

                <div class="oma-chip-list">
                  <span class="oma-badge ok">MCP 工具 {{ compiledTaskBundle.resolved_mcp_tools.length }} 项</span>
                  <code v-for="tl in compiledTaskBundle.resolved_mcp_tools" :key="tl" class="ao-tool-chip">{{ tl }}</code>
                </div>

                <pre class="ao-code-preview"><code>{{ dshArtifactTab === 'cordis' ? compiledTaskBundle.dsh_config_json : compiledTaskBundle.dsh_goal_json }}</code></pre>
              </div>
            </div>
          </section>
        </div>

        <!-- RIGHT SUMMARY RAIL -->
        <aside class="ao-builder-aside" aria-label="编排执行关系拓扑">
          <div class="oma-card">
            <header class="oma-card-head">
              <strong>知识契约 → DSH 编译拓扑</strong>
            </header>
            <div class="oma-card-body ao-arch-steps">
              <div class="ao-step">
                <small>01 · 本体知识与委托契约 (Cognitive)</small>
                <strong>{{ form.name || '未命名委托契约' }}</strong>
                <span>获准模型：<code>{{ form.model || '待指定' }}</code></span>
              </div>
              <div class="ao-step">
                <small>02 · 目标智能体载体 (Runtime)</small>
                <strong>@deepseek-ai/dsh (Cordis)</strong>
                <span>dsh-goal：≤{{ form.maxSteps || 0 }} 轮 · {{ form.timeout || 0 }} 秒</span>
              </div>
              <div class="ao-step">
                <small>03 · 编译挂载的本体能力 ({{ parsedCurrentTools.length }})</small>
                <div v-if="parsedCurrentTools.length" class="ao-bound-list">
                  <code v-for="uri in parsedCurrentTools" :key="uri">{{ uri }}</code>
                </div>
                <span v-else>尚未挂载本体工具契约</span>
              </div>
            </div>
          </div>
        </aside>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
import { getAiFoundationModels } from '../api/businessMap.api'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupQuery, groupScope } from '../api/groups.api'
import { getOntologyDraft, type OntologyDraft } from '../api/ontologyDesign.api'
import ListPagination from '../components/ListPagination.vue'
import { workspaceQuery } from '../composables/workspaceQuery'
import { ServiceStateEnum, type AiModelItemContract } from '../types'

type JourneyItem = NonNullable<OntologyDraft['journeys']>[number]

type BuilderTab = 'agents' | 'harness' | 'tests'
type SourceFilter = 'all' | 'ontology' | 'draft'

interface AgentOrchestrationItem {
  id: string
  origin: 'ontology' | 'draft'
  name: string
  goal: string
  instructions: string
  model: string
  tools: string
  harnessRef: string
  journeyKey: string
  maxSteps: number
  timeout: number
  savedAt: string
}

interface ToolPaletteOption {
  uri: string
  kindTag: string
  label: string
  version: string
}

const builderTabs: Array<{ id: BuilderTab; label: string }> = [
  { id: 'agents', label: '委托目标与知识契约' },
  { id: 'harness', label: 'DSH 目标与门禁' },
  { id: 'tests', label: '编译 DSH 运行包' },
]

const route = useRoute()
const router = useRouter()
const context = computed(() => workspaceQuery(route.query))
const gScope = computed(() => groupScope(route.query))

const scopeKey = computed(() => String(route.query.scope || 'project'))
const workspaceId = computed(() => String(route.query.workspace_id || ''))
const readOnlyScope = computed(() => scopeKey.value !== 'project' && route.query.ux_mode !== 'change')
const scopeLabel = computed(
  () => ({ project: '项目空间', domain: '领域空间', enterprise: '企业空间' }[scopeKey.value] || scopeKey.value),
)

const loading = ref(false)
const errorBanner = ref('')
const statusNotice = ref('')
const searchQuery = ref('')
const sourceFilter = ref<SourceFilter>('all')
const pageOffset = ref(0)
const pageLimit = ref(20)

const ontologyMeta = reactive({
  domain: '',
  version: '',
})
const registeredModels = ref<AiModelItemContract[]>([])
const liveJourneys = ref<JourneyItem[]>([])
const availableToolPalette = ref<ToolPaletteOption[]>([])

const draftAgents = ref<AgentOrchestrationItem[]>([])
const dirty = ref(false)
const hasChecked = ref(false)
const compilingTask = ref(false)
const compileError = ref('')
const dshArtifactTab = ref<'cordis' | 'goal'>('cordis')

interface CompiledDSHTaskBundle {
  target_runtime: string
  task_id: string
  resolved_mcp_tools: string[]
  mounted_skill_packs: string[]
  dsh_config_json: string
  dsh_goal_json: string
  bundle_digest: string
}
const compiledTaskBundle = ref<CompiledDSHTaskBundle | null>(null)

const form = reactive<AgentOrchestrationItem>({
  id: '',
  origin: 'draft',
  name: '',
  goal: '',
  instructions: '',
  model: '',
  tools: '',
  harnessRef: '@deepseek-ai/dsh@0.2.3',
  journeyKey: '',
  maxSteps: 12,
  timeout: 120,
  savedAt: '',
})

const activeTab = computed<BuilderTab>(() => {
  const raw = String(route.query.tab || 'agents')
  return builderTabs.some(t => t.id === raw) ? (raw as BuilderTab) : 'agents'
})

// Enter State 2 Builder ONLY when ?mode=create or ?agent=<id> is explicitly set!
const inBuilder = computed(() => Boolean(route.query.mode === 'create' || route.query.agent))
const isBaselineReadOnly = computed(() => form.origin === 'ontology')
const isNewUnsaved = computed(
  () => form.origin === 'draft' && !draftAgents.value.some(a => a.id === form.id),
)
const editorDisabled = computed(() => readOnlyScope.value || isBaselineReadOnly.value)

function catalogStorageKey(): string {
  return `cognitive-orchestration-catalog-v2:${JSON.stringify([scopeKey.value, workspaceId.value])}`
}

function legacyDraftStorageKey(): string {
  return `cognitive-orchestration-draft-v1:${JSON.stringify([scopeKey.value, workspaceId.value])}`
}

function loadStoredDraftAgents(): void {
  const list: AgentOrchestrationItem[] = []
  try {
    const raw = JSON.parse(localStorage.getItem(catalogStorageKey()) || 'null')
    if (Array.isArray(raw)) {
      for (const it of raw) {
        if (it && typeof it === 'object' && typeof it.id === 'string') {
          list.push({
            id: String(it.id),
            origin: 'draft',
            name: String(it.name || ''),
            goal: String(it.goal || ''),
            instructions: String(it.instructions || ''),
            model: String(it.model || ''),
            tools: String(it.tools || ''),
            harnessRef: String(it.harnessRef || 'cognitive-governed-harness@1.0.0'),
            journeyKey: String(it.journeyKey || ''),
            maxSteps: Number(it.maxSteps) || 12,
            timeout: Number(it.timeout) || 120,
            savedAt: String(it.savedAt || ''),
          })
        }
      }
    }
  } catch {
    /* Ignore malformed storage */
  }

  // Non-destructively migrate any existing v1 single draft so zero prior user work is lost
  try {
    const legacy = JSON.parse(localStorage.getItem(legacyDraftStorageKey()) || 'null')
    if (legacy?.schema === 1 && legacy.data && typeof legacy.data === 'object') {
      const d = legacy.data
      const hasContent = Boolean(
        String(d.name || '').trim() || String(d.goal || '').trim() || String(d.tools || '').trim(),
      )
      if (hasContent && !list.some(x => x.id === 'agent_workspace_draft')) {
        list.unshift({
          id: 'agent_workspace_draft',
          origin: 'draft',
          name: String(d.name || '工作区编排草稿'),
          goal: String(d.goal || ''),
          instructions: String(d.instructions || ''),
          model: String(d.model || ''),
          tools: String(d.tools || ''),
          harnessRef: String(d.harnessRef || 'cognitive-governed-harness@1.0.0'),
          journeyKey: '',
          maxSteps: Number(d.maxSteps) || 12,
          timeout: Number(d.timeout) || 120,
          savedAt: String(legacy.saved || ''),
        })
      }
    }
  } catch {
    /* Ignore unreadable legacy entry */
  }

  draftAgents.value = list
}

function persistDraftAgents(): void {
  localStorage.setItem(catalogStorageKey(), JSON.stringify(draftAgents.value))
}

async function fetchJsonSafe(url: string): Promise<any> {
  const res = await cognitiveFetch(url, { headers: { Accept: 'application/json' } })
  if (!res.ok) return null
  return res.json()
}

// Build live Ontology-derived Agent Orchestration baselines from real Journeys + Skills + Functions + Actions
const ontologyDerivedAgents = computed<AgentOrchestrationItem[]>(() => {
  const defaultModel =
    registeredModels.value.find(m => m.status === 'online')?.id ||
    registeredModels.value[0]?.id ||
    'enterprise-default-llm'

  return liveJourneys.value.map(j => {
    const actionUris = Array.from(new Set(j.stages.flatMap(s => s.action_refs))).map(
      act => `action://${act}@${ontologyMeta.version || '1.0.0'}`,
    )
    const matchingTools = availableToolPalette.value
      .filter(tp => tp.uri.startsWith('skill://') || tp.uri.startsWith('function://'))
      .slice(0, 2)
      .map(tp => tp.uri)
    const combinedUris = Array.from(new Set([...matchingTools, ...actionUris]))

    return {
      id: `journey_agent:${j.key}`,
      origin: 'ontology',
      name: `${j.label.replace(/旅程$/, '')}协同智能体`,
      goal: j.objective || `围绕 ${j.tracked_object_type} 执行分阶段核查与受控行动提案。`,
      instructions: `仅允许读取白名单属性（${(j.reads || []).slice(0, 4).join(', ') || j.tracked_object_type}），阶段流转遵循人工审批门禁。`,
      model: defaultModel,
      tools: combinedUris.join('\n'),
      harnessRef: '@deepseek-ai/dsh@0.2.3',
      journeyKey: j.key,
      maxSteps: Math.max(8, j.stages.length * 4),
      timeout: 180,
      savedAt: '',
    }
  })
})

const allCatalogItems = computed<AgentOrchestrationItem[]>(() => [
  ...draftAgents.value,
  ...ontologyDerivedAgents.value,
])

const filterTabs = computed(() => [
  { key: 'all' as const, label: '全部', count: allCatalogItems.value.length },
  { key: 'draft' as const, label: '工作区草稿', count: draftAgents.value.length },
  { key: 'ontology' as const, label: '本体旅程基线', count: ontologyDerivedAgents.value.length },
])

const filteredItems = computed(() => {
  const q = searchQuery.value.toLowerCase()
  return allCatalogItems.value.filter(it => {
    if (sourceFilter.value !== 'all' && it.origin !== sourceFilter.value) return false
    if (!q) return true
    return `${it.name} ${it.id} ${it.goal} ${it.model} ${it.harnessRef} ${it.tools} ${it.journeyKey}`
      .toLowerCase()
      .includes(q)
  })
})

const pagedItems = computed(() =>
  filteredItems.value.slice(pageOffset.value, pageOffset.value + pageLimit.value),
)

async function loadLiveCapabilities(): Promise<void> {
  loading.value = true
  errorBanner.value = ''
  loadStoredDraftAgents()

  try {
    const qs = groupQuery(gScope.value)
    const suffix = qs ? `?${qs}` : ''
    const [draftRes, modelsRes, skillsRes, fnsRes, rulesRes] = await Promise.allSettled([
      getOntologyDraft(),
      getAiFoundationModels(),
      fetchJsonSafe(`/api/cognitive/skills${suffix}`),
      fetchJsonSafe(`/api/cognitive/functions${suffix}`),
      fetchJsonSafe('/api/cognitive/logic-assets/drafts'),
    ])

    const palette: ToolPaletteOption[] = []
    const seenUris = new Set<string>()
    const pushOpt = (opt: ToolPaletteOption) => {
      if (!seenUris.has(opt.uri)) {
        seenUris.add(opt.uri)
        palette.push(opt)
      }
    }

    if (modelsRes.status === 'fulfilled' && modelsRes.value.state === ServiceStateEnum.Ready) {
      registeredModels.value = modelsRes.value.data?.models ?? []
    }

    if (skillsRes.status === 'fulfilled' && Array.isArray(skillsRes.value?.items)) {
      for (const sk of skillsRes.value.items) {
        const ver = String(sk.version || '1.0.0')
        pushOpt({
          uri: `skill://${sk.id}@${ver}`,
          kindTag: 'Skill',
          label: String(sk.name || sk.id),
          version: ver,
        })
      }
    }

    if (fnsRes.status === 'fulfilled' && Array.isArray(fnsRes.value?.items)) {
      for (const fn of fnsRes.value.items) {
        const spec = fn.spec || {}
        if (!spec.id) continue
        const ver = String(spec.version || '1.0.0')
        pushOpt({
          uri: `function://${spec.id}@${ver}`,
          kindTag: fn.implementation?.kind === 'aip_logic' ? 'AIP Logic' : 'Function',
          label: String(spec.name || spec.id),
          version: ver,
        })
      }
    }

    if (rulesRes.status === 'fulfilled' && Array.isArray(rulesRes.value?.items)) {
      for (const rl of rulesRes.value.items) {
        if (!rl.id) continue
        pushOpt({
          uri: `logic://${rl.id}@1.0.0`,
          kindTag: 'Logic',
          label: String(rl.name || rl.id),
          version: '1.0.0',
        })
      }
    }

    if (draftRes.status === 'fulfilled') {
      const doc = draftRes.value
      ontologyMeta.domain = doc.domain
      ontologyMeta.version = doc.version
      liveJourneys.value = doc.journeys ?? []
      for (const act of doc.actions ?? []) {
        pushOpt({
          uri: `action://${act.key}@${doc.version || '1.0.0'}`,
          kindTag: 'Action',
          label: act.label || act.key,
          version: doc.version || '1.0.0',
        })
      }
    }

    availableToolPalette.value = palette
    syncBuilderFromRoute()
  } catch (e) {
    errorBanner.value = e instanceof Error ? e.message : '读取本体能力目录失败，请刷新重试。'
  } finally {
    loading.value = false
  }
}

function parseToolLines(raw: string): string[] {
  return raw
    .split('\n')
    .map(s => s.trim())
    .filter(Boolean)
}

function shortToolRef(uri: string): string {
  return uri.replace(/^([a-z]+):\/\//, '$1:')
}

const parsedCurrentTools = computed(() => parseToolLines(form.tools))

function hasToolUri(uri: string): boolean {
  return parsedCurrentTools.value.includes(uri)
}

function toggleToolUri(uri: string): void {
  const list = parsedCurrentTools.value
  const idx = list.indexOf(uri)
  if (idx >= 0) list.splice(idx, 1)
  else list.push(uri)
  form.tools = list.join('\n')
  markDirty()
}

const toolUriPattern = /^(skill|function|logic|action):\/\/[^\s@]+@[^\s@]+$/

function checkItemReady(it: AgentOrchestrationItem): boolean {
  const tools = parseToolLines(it.tools)
  return Boolean(
    it.name.trim() &&
      it.goal.trim() &&
      it.model.trim() &&
      /^.+@[^@\s]+$/.test(it.harnessRef.trim()) &&
      tools.length > 0 &&
      tools.every(t => toolUriPattern.test(t)) &&
      Number.isInteger(it.maxSteps) &&
      it.maxSteps >= 1 &&
      it.maxSteps <= 100 &&
      Number.isInteger(it.timeout) &&
      it.timeout >= 1 &&
      it.timeout <= 3600,
  )
}

const knownLiveResourceIds = computed(() => {
  const set = new Set<string>()
  for (const tp of availableToolPalette.value) {
    const base = tp.uri.split('@')[0]
    if (base) set.add(base)
  }
  return set
})

const validationChecks = computed(() => {
  const tools = parsedCurrentTools.value
  const formatOk = tools.length > 0 && tools.every(t => toolUriPattern.test(t))
  const unmatched = tools.filter(t => {
    const base = t.split('@')[0] || ''
    return knownLiveResourceIds.value.size > 0 && !knownLiveResourceIds.value.has(base)
  })

  return [
    {
      ok: Boolean(form.name.trim() && form.goal.trim()),
      title: 'Agent 名称与业务目标已定义',
      detail: form.name.trim() && form.goal.trim() ? `${form.name.trim()} · 目标已填写` : '请补充 Agent 名称与明确完成标准',
    },
    {
      ok: Boolean(form.model.trim()),
      title: '推理模型引用已绑定',
      detail: form.model.trim() ? `当前引用模型：${form.model.trim()}` : '请从模型注册表选择或填写模型标识',
    },
    {
      ok: true,
      title: '目标智能体载体已锁定 DeepSeek Harness',
      detail: '通过服务端契约转换器编译输出 @deepseek-ai/dsh Cordis 配置与 dsh-goal 策略（平台不自建 Agent Loop）',
    },
    {
      ok: formatOk && unmatched.length === 0,
      title: '本体工具契约包含类型前缀、固定版本且存在于当前本体',
      detail: !formatOk
        ? '请至少绑定一条形如 skill://、function://、logic:// 或 action://id@version 的契约'
        : unmatched.length
          ? `发现 ${unmatched.length} 条未在当前本体目录中找到的引用：${unmatched.join(', ')}`
          : `已核验 ${tools.length} 条固定版本本体契约`,
    },
    {
      ok:
        Number.isInteger(form.maxSteps) &&
        form.maxSteps >= 1 &&
        form.maxSteps <= 100 &&
        Number.isInteger(form.timeout) &&
        form.timeout >= 1 &&
        form.timeout <= 3600,
      title: '推理步骤与时间预算处于受控安全阈值内',
      detail: `最大 ${form.maxSteps} 步 · 超时上限 ${form.timeout} 秒`,
    },
  ]
})

function populateForm(item: AgentOrchestrationItem): void {
  Object.assign(form, JSON.parse(JSON.stringify(item)))
  form.harnessRef = '@deepseek-ai/dsh@0.2.3'
  dirty.value = false
  statusNotice.value = ''
  compileError.value = ''
  compiledTaskBundle.value = null
}

function nextAgentDraftId(): string {
  const existing = new Set(allCatalogItems.value.map(x => x.id))
  let seq = draftAgents.value.length + 1
  while (existing.has(`agent_orchestration_${String(seq).padStart(2, '0')}`)) seq++
  return `agent_orchestration_${String(seq).padStart(2, '0')}`
}

function initBlankDraft(): void {
  const defaultModel =
    registeredModels.value.find(m => m.status === 'online')?.id ||
    registeredModels.value[0]?.id ||
    ''
  Object.assign(form, {
    id: nextAgentDraftId(),
    origin: 'draft' as const,
    name: '',
    goal: '',
    instructions: '',
    model: defaultModel,
    tools: '',
    harnessRef: '@deepseek-ai/dsh@0.2.3',
    journeyKey: '',
    maxSteps: 12,
    timeout: 120,
    savedAt: '',
  })
  dirty.value = false
  statusNotice.value = ''
}

function syncBuilderFromRoute(): void {
  if (route.query.mode === 'create') {
    if (!form.id || form.origin !== 'draft' || draftAgents.value.some(a => a.id === form.id)) {
      initBlankDraft()
    }
    return
  }
  const targetId = typeof route.query.agent === 'string' ? route.query.agent : ''
  if (!targetId) return
  const found = allCatalogItems.value.find(it => it.id === targetId)
  if (found) {
    populateForm(found)
  } else {
    // Unknown agent ID -> return cleanly to catalog
    const q = { ...route.query }
    delete q.agent
    delete q.tab
    void router.replace({ query: q })
  }
}

function mayDiscard(): boolean {
  return !dirty.value || window.confirm('当前 Agent 编排草稿有未保存的修改，确认放弃并离开？')
}

function startCreateAgent(): void {
  if (!mayDiscard()) return
  initBlankDraft()
  const q: Record<string, any> = { ...route.query, mode: 'create', tab: 'agents' }
  delete q.agent
  void router.push({ query: q })
}

function requestSharedChangeAndCreate(): void {
  initBlankDraft()
  const q: Record<string, any> = { ...route.query, ux_mode: 'change', mode: 'create', tab: 'agents' }
  delete q.agent
  void router.push({ query: q })
}

function enableSharedChangeMode(): void {
  void router.push({ query: { ...route.query, ux_mode: 'change' } })
}

function openBuilder(item: AgentOrchestrationItem): void {
  if (!mayDiscard()) return
  populateForm(item)
  const q: Record<string, any> = { ...route.query, agent: item.id, tab: 'agents' }
  delete q.mode
  void router.push({ query: q })
}

function forkFromBaseline(base: AgentOrchestrationItem): void {
  if (!mayDiscard()) return
  const cloned: AgentOrchestrationItem = {
    ...JSON.parse(JSON.stringify(base)),
    id: nextAgentDraftId(),
    origin: 'draft',
    name: `${base.name}（修订草稿）`,
    savedAt: new Date().toISOString(),
  }
  draftAgents.value = [cloned, ...draftAgents.value]
  persistDraftAgents()
  openBuilder(cloned)
  statusNotice.value = `已基于「${base.name}」派生工作区可编辑草稿。`
}

function promoteCurrentBaselineToDraft(): void {
  forkFromBaseline(form)
}

function removeDraftAgent(item: AgentOrchestrationItem): void {
  if (item.origin !== 'draft') return
  if (!window.confirm(`确认从当前工作区删除 Agent 编排草稿「${item.name || item.id}」？`)) return
  draftAgents.value = draftAgents.value.filter(a => a.id !== item.id)
  persistDraftAgents()
}

function backToCatalog(): void {
  if (!mayDiscard()) return
  dirty.value = false
  statusNotice.value = ''
  const q = { ...route.query }
  delete q.agent
  delete q.mode
  delete q.tab
  void router.push({ query: q })
}

function switchTab(tab: BuilderTab): void {
  void router.replace({ query: { ...route.query, tab } })
}

function markDirty(): void {
  if (editorDisabled.value) return
  dirty.value = true
  statusNotice.value = ''
}

function saveCurrentDraft(): void {
  if (editorDisabled.value) return
  const entry: AgentOrchestrationItem = {
    ...JSON.parse(JSON.stringify(form)),
    origin: 'draft',
    name: form.name.trim() || '未命名 Agent 编排',
    savedAt: new Date().toISOString(),
  }
  const idx = draftAgents.value.findIndex(a => a.id === entry.id)
  if (idx >= 0) draftAgents.value[idx] = entry
  else draftAgents.value.unshift(entry)
  persistDraftAgents()
  Object.assign(form, entry)
  dirty.value = false
  statusNotice.value = `已保存 Agent 编排草稿「${entry.name}」。`
  if (route.query.mode === 'create') {
    const q: Record<string, any> = { ...route.query, agent: entry.id }
    delete q.mode
    void router.replace({ query: q })
  }
}

async function compileTaskToDSH(): Promise<void> {
  compilingTask.value = true
  compileError.value = ''
  try {
    const qs = groupQuery(gScope.value)
    const suffix = qs ? `?${qs}` : ''
    const origin = typeof window !== 'undefined' ? window.location.origin : 'http://127.0.0.1:5492'
    const matchedJourney = liveJourneys.value.find(j => j.key === form.journeyKey)
    const res = await cognitiveFetch(`/api/cognitive/dsh/compile-task${suffix}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({
        id: form.id || 'dsh_task_contract',
        name: form.name,
        goal: form.goal,
        model_ref: form.model,
        ontology_domain: ontologyMeta.domain,
        ontology_version: ontologyMeta.version,
        mcp_endpoint_url: `${origin}/api/osdk/v2/apps/default-osdk-app/mcp`,
        journey_key: form.journeyKey,
        scoped_reads: matchedJourney?.reads || [],
        tool_uris: parsedCurrentTools.value,
        instructions: form.instructions,
        max_rounds: form.maxSteps,
        timeout_sec: form.timeout,
      }),
    })
    const body = await res.json().catch(() => ({}))
    if (!res.ok) {
      throw new Error(body?.message || `编译失败 (${res.status})`)
    }
    compiledTaskBundle.value = body as CompiledDSHTaskBundle
  } catch (e) {
    compiledTaskBundle.value = null
    compileError.value = e instanceof Error ? e.message : '编译 DSH 运行包失败'
  } finally {
    compilingTask.value = false
  }
}

function downloadCompiledTaskConfig(): void {
  if (!compiledTaskBundle.value) return
  const blob = new Blob([compiledTaskBundle.value.dsh_config_json], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${compiledTaskBundle.value.task_id}-dsh.config.json`
  a.click()
  URL.revokeObjectURL(url)
}

function runValidationAndOpenTab(): void {
  hasChecked.value = true
  switchTab('tests')
  void compileTaskToDSH()
}

onBeforeRouteLeave(() => mayDiscard())
onBeforeRouteUpdate((to, from) => {
  if (to.query.scope !== from.query.scope || to.query.workspace_id !== from.query.workspace_id) {
    return mayDiscard()
  }
  return true
})

watch(
  () => [route.query.scope, route.query.workspace_id],
  () => {
    dirty.value = false
    void loadLiveCapabilities()
  },
)

watch(
  () => [route.query.agent, route.query.mode],
  () => {
    syncBuilderFromRoute()
  },
)

watch(
  () => activeTab.value,
  (tab) => {
    if (tab === 'tests' && form.name.trim() && form.goal.trim() && parsedCurrentTools.value.length) {
      void compileTaskToDSH()
    }
  },
  { immediate: true }
)

onMounted(() => {
  void loadLiveCapabilities()
})
</script>

<style scoped>
.ao-page {
  min-height: var(--app-content-height, calc(100dvh - 54px));
}

.ao-banner {
  padding: 9px 20px;
  font-size: 12.5px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
}

.ao-banner.err {
  background: #fef2f2;
  color: #b91c1c;
}

.ao-banner.ok {
  background: #ecfdf5;
  color: #047857;
}

.ao-mark {
  width: 26px;
  height: 26px;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
  flex: none;
}

.ao-mark.ontology {
  background: rgba(37, 99, 235, 0.12);
  color: #1d4ed8;
}

.ao-mark.draft {
  background: rgba(217, 119, 6, 0.13);
  color: #b45309;
}

.ao-goal-cell {
  display: grid;
  gap: 3px;
  max-width: 390px;
}

.ao-goal-cell span {
  font-size: 12.5px;
  color: var(--om-ink, #0f172a);
  line-height: 1.45;
}

.ao-goal-cell small {
  font-size: 11.5px;
  color: var(--om-sub, #64748b);
}

.ao-tool-chip {
  padding: 2px 7px;
  border-radius: 4px;
  border: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface-2, #f8fafc);
  font: 11px/1.35 var(--om-mono, ui-monospace, monospace);
  color: var(--om-ink-2, #334155);
}

.ao-dsh-bundle {
  margin-top: 14px;
  padding: 14px 16px;
  border-radius: 8px;
  border: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface-2, #f8fafc);
  display: grid;
  gap: 10px;
}

.ao-dsh-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}

.ao-dsh-head strong {
  display: block;
  font-size: 13px;
  color: var(--om-ink, #0f172a);
}

.ao-dsh-head small {
  color: var(--om-sub, #64748b);
  font-size: 11.5px;
}

.ao-code-preview {
  margin: 0;
  padding: 12px 14px;
  border-radius: 7px;
  border: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface, #ffffff);
  color: var(--om-ink, #0f172a);
  font: 11.5px/1.5 var(--om-mono, ui-monospace, monospace);
  max-height: 320px;
  overflow: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.ao-more-chip {
  font-size: 11.5px;
  color: var(--om-sub, #64748b);
  font-weight: 600;
}

.ao-muted {
  color: var(--om-faint, #94a3b8);
  font-size: 12px;
}

.danger-txt {
  color: #dc2626 !important;
}

/* Builder Layout */
.ao-builder-shell {
  padding: 16px 20px 24px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 304px;
  gap: 16px;
  align-items: start;
}

@media (max-width: 1080px) {
  .ao-builder-shell {
    grid-template-columns: minmax(0, 1fr);
  }
}

.ao-fieldset {
  border: 0;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 14px;
  min-width: 0;
}

.ao-grid-2 {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

@media (max-width: 720px) {
  .ao-grid-2 {
    grid-template-columns: minmax(0, 1fr);
  }
}

.ao-field {
  display: grid;
  gap: 6px;
  min-width: 0;
}

.ao-field > span,
.ao-label-row > span {
  font-size: 12.5px;
  font-weight: 620;
  color: var(--om-ink, #0f172a);
}

.ao-field small,
.ao-label-row small {
  font-weight: 450;
  color: var(--om-sub, #64748b);
  margin-left: 4px;
}

.ao-field input,
.ao-field select,
.ao-field textarea {
  width: 100%;
  box-sizing: border-box;
  border: 1px solid var(--om-border-strong, #d0d7e2);
  border-radius: 6px;
  background: var(--om-surface, #ffffff);
  color: var(--om-ink, #0f172a);
  font: 13px/1.5 var(--om-font, inherit);
  padding: 7px 10px;
}

.ao-field input,
.ao-field select {
  height: 34px;
  padding: 0 10px;
}

.ao-mono-area {
  font-family: var(--om-mono, ui-monospace, SFMono-Regular, Consolas, monospace) !important;
  font-size: 12px !important;
}

.ao-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.ao-jump-links {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  font-size: 12px;
}

.ao-jump-links a {
  color: var(--om-accent, #2563eb);
  text-decoration: none;
  font-weight: 560;
}

.ao-jump-links a:hover {
  text-decoration: underline;
}

.ao-palette {
  padding: 10px 12px;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 6px;
  background: var(--om-surface-2, #f8fafc);
  display: grid;
  gap: 7px;
}

.ao-palette-label {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--om-sub, #64748b);
}

.ao-palette-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.ao-cap-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 26px;
  padding: 0 8px;
  border: 1px solid var(--om-border-strong, #d0d7e2);
  border-radius: 5px;
  background: var(--om-surface, #ffffff);
  color: var(--om-ink-2, #334155);
  font-size: 11.5px;
  cursor: pointer;
}

.ao-cap-chip small {
  margin: 0;
  font-weight: 680;
  color: var(--om-accent, #2563eb);
}

.ao-cap-chip code {
  font: 10.5px var(--om-mono, ui-monospace, monospace);
  color: var(--om-sub, #64748b);
}

.ao-cap-chip.selected {
  border-color: var(--om-accent, #2563eb);
  background: var(--om-accent-soft, rgba(37, 99, 235, 0.08));
  color: var(--om-accent, #2563eb);
}

.ao-policies {
  display: grid;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 6px;
  overflow: hidden;
}

.ao-policy-row {
  padding: 10px 12px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: 12.5px;
}

.ao-policy-row:last-child {
  border-bottom: 0;
}

.ao-policy-row span {
  color: var(--om-sub, #64748b);
}

.ao-check-list {
  display: grid;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 6px;
  overflow: hidden;
}

.ao-check-row {
  padding: 10px 12px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  display: flex;
  align-items: center;
  gap: 10px;
}

.ao-check-row:last-child {
  border-bottom: 0;
}

.ao-chk-icon {
  width: 22px;
  height: 22px;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
  flex: none;
}

.ao-chk-icon.ok {
  background: rgba(5, 150, 105, 0.12);
  color: #059669;
}

.ao-chk-icon.warn {
  background: rgba(217, 119, 6, 0.13);
  color: #d97706;
}

.ao-chk-copy {
  flex: 1;
  display: grid;
  gap: 2px;
  min-width: 0;
}

.ao-chk-copy strong {
  font-size: 12.5px;
}

.ao-chk-copy small {
  font-size: 11.5px;
  color: var(--om-sub, #64748b);
}

.ao-runtime-box {
  margin-top: 14px;
  padding: 12px 14px;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 6px;
  background: var(--om-surface-2, #f8fafc);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.ao-runtime-box strong {
  font-size: 12.5px;
}

.ao-runtime-box p {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--om-sub, #64748b);
}

.ao-arch-steps {
  display: grid;
  gap: 12px;
}

.ao-step {
  padding-bottom: 12px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  display: grid;
  gap: 4px;
}

.ao-step:last-child {
  padding-bottom: 0;
  border-bottom: 0;
}

.ao-step small {
  font-size: 11px;
  font-weight: 640;
  color: var(--om-sub, #64748b);
}

.ao-step strong {
  font-size: 13px;
}

.ao-step span {
  font-size: 12px;
  color: var(--om-sub, #64748b);
}

.ao-bound-list {
  display: grid;
  gap: 4px;
  margin-top: 2px;
}

.ao-bound-list code {
  padding: 3px 7px;
  border-radius: 4px;
  background: var(--om-surface-2, #f8fafc);
  border: 1px solid var(--om-border, #e5e9f0);
  font: 11px/1.35 var(--om-mono, ui-monospace, monospace);
  overflow-wrap: anywhere;
}
</style>
