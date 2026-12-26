<template>
  <div v-if="modal" class="dsh-shade" aria-hidden="true" @click="emit('close')" />
  <aside
    id="global-copilot"
    v-show="open"
    class="dsh-agent"
    data-dsh-ontology-agent
    :role="modal ? 'dialog' : 'complementary'"
    :aria-modal="modal || undefined"
    aria-label="DeepSeek Harness 本体智能体"
    @keydown.stop="onKeydown"
  >
    <header class="dsh-head">
      <div class="dsh-brand">
        <div class="dsh-title-row">
          <strong>本体智能体</strong>
          <span class="dsh-runtime-tag" :class="{ online: dshAvailable && modelAvailable }">
            <i aria-hidden="true" />
            DeepSeek Harness · Cordis
          </span>
        </div>
        <div class="dsh-contract-meta">
          <span>{{ ontologyDomain || 'cognitive' }}<template v-if="ontologyVersion">@{{ ontologyVersion }}</template></span>
          <button
            v-if="!journeyId"
            type="button"
            class="dsh-surface-btn"
            :aria-expanded="showSurface"
            @click="showSurface = !showSurface"
          >
            OAG {{ oagTools.length }} 原语 · {{ mcpTools.length }} 工具 · {{ skillPacks.length }} 技能包
          </button>
        </div>
      </div>
      <button
        type="button"
        class="dsh-close"
        aria-label="收起本体智能体"
        title="收起本体智能体"
        @click="emit('close')"
      >
        <svg width="18" height="18" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true">
          <path d="M6 6l12 12M18 6L6 18" />
        </svg>
      </button>
    </header>

    <div v-if="journeys" class="dsh-sessions">
      <select v-model="journeyId" aria-label="业务旅程" :disabled="busy || journeyBusy">
        <option value="">工作区问答</option>
        <option v-for="item in journeys" :key="item.id" :value="item.id">
          {{ item.tracked_object_ref }} · {{ item.subject_ref }} · {{ item.status === 'completed' ? '已完成' : `r${item.revision}` }}
        </option>
        <option value="resolve">按案号绑定押品</option>
      </select>
    </div>
    <JourneyInspector
      v-if="journeyId && open"
      :key="journeyId"
      :id="journeyId"
      :model-ref="modelAvailable && dshAvailable ? defaultModelRef : ''"
      @busy="journeyBusy = $event"
      @update="updateJourney"
    />
    <template v-if="!journeyId">
    <section v-if="showSurface" class="dsh-surface-drawer" aria-label="DeepSeek Harness 挂载契约面">
      <div v-if="oagTools.length" class="surface-block">
        <div class="surface-head">
          <strong>OAG 认知访问图谱底座</strong>
          <small>租户隔离 · 双线原件溯源</small>
        </div>
        <div class="surface-chips">
          <span
            v-for="tool in oagTools"
            :key="tool.name"
            class="surface-tool-chip is-oag"
            :title="tool.description"
          >
            {{ tool.name }}
          </span>
        </div>
      </div>

      <div class="surface-block">
        <div class="surface-head">
          <strong>编译挂载技能包 (SKILL.md)</strong>
          <small>由 Cognitive 契约编译器实时生成</small>
        </div>
        <div v-if="skillPacks.length" class="surface-list">
          <div v-for="pack in skillPacks" :key="pack.skill_id" class="surface-item">
            <div class="surface-item-top">
              <code>{{ pack.dsh_skill_name }}</code>
              <span>锁定 {{ pack.pinned_function }}</span>
            </div>
            <small>{{ pack.title }} · {{ pack.bundle_digest.slice(0, 19) }}</small>
          </div>
        </div>
        <small v-else class="note">当前工作区暂无已绑定函数的技能包。</small>
      </div>

      <div class="surface-block">
        <div class="surface-head">
          <strong>受控计算与规则 MCP</strong>
          <small>0 数据库直写 · 0 Shell</small>
        </div>
        <div class="surface-chips">
          <span
            v-for="tool in contractTools"
            :key="tool.name"
            class="surface-tool-chip"
            :title="tool.description"
          >
            {{ tool.name }}
          </span>
        </div>
      </div>
    </section>

    <div class="dsh-sessions">
      <select
        :value="currentId"
        aria-label="智能体会话历史"
        :disabled="busy || !history.length"
        @change="selectHistory"
      >
        <option value="">{{ history.length ? '切换历史会话' : '当前新会话' }}</option>
        <option v-for="item in history" :key="item.id" :value="item.id">
          {{ item.title }} ({{ item.turn_count }})
        </option>
      </select>
      <button
        type="button"
        class="dsh-new-session-btn"
        :disabled="busy || (!currentId && !blueprintTurns.length && !pageTurns.length)"
        @click="newChat"
      >
        <svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true">
          <path d="M8 3v10M3 8h10" />
        </svg>
        <span>新会话</span>
      </button>
    </div>

    <div ref="timeline" class="dsh-timeline" role="log" aria-label="智能体执行记录" aria-live="polite">
      <p v-if="loading" class="note">正在同步 DeepSeek Harness 本体运行时状态…</p>

      <div
        v-else-if="ready && !conversation?.turns.length && !pending && !blueprintTurns.length && !pageTurns.length"
        class="dsh-welcome"
      >
        <template v-if="blueprint">
          <h3>业务蓝图架构起草与确定性诊断</h3>
          <p class="note">智能体通过本体 MCP 读取方案契约，仅输出制度分拆预览、供数缺口诊断与架构评审，不自动绑表或自动发布。</p>
          <button
            v-for="sk in blueprint.skills"
            :key="sk.id"
            type="button"
            class="welcome-action"
            @click="triggerBlueprintSkill(sk.id)"
          >
            <strong>{{ sk.id }} · {{ sk.label }}</strong>
            <small>{{ sk.hint }}</small>
          </button>
        </template>
        <template v-else-if="skills.length">
          <h3>图谱关系穿透与路径推理</h3>
          <p class="note">由 DeepSeek Harness 调度图谱 MCP 推理工具，查询结果自动同步高亮到当前关系画布。</p>
          <button
            v-for="item in skills"
            :key="skillKey(item)"
            type="button"
            class="welcome-action"
            @click="selectSkill(item)"
          >
            <strong>{{ item.label }}</strong>
            <small>{{ item.hint }}</small>
          </button>
        </template>
        <template v-else>
          <h3>{{ pageProfile.welcomeTitle }}</h3>
          <p class="note">{{ pageProfile.welcomeNote }}</p>
          <button
            v-for="psk in pageProfile.skills"
            :key="psk.id"
            type="button"
            class="welcome-action"
            @click="triggerPageSkill(psk)"
          >
            <strong>{{ psk.label }}</strong>
            <small>{{ psk.hint }}</small>
          </button>
          <button
            v-for="sample in dshDelegatePrompts"
            :key="sample.label"
            type="button"
            class="welcome-action delegate-prompt"
            @click="ask(sample.prompt)"
          >
            <strong>{{ sample.label }}</strong>
            <small>{{ sample.hint }}</small>
          </button>
        </template>
      </div>

      <article
        v-for="turn in conversation?.turns"
        :key="turn.id"
        class="dsh-turn"
        data-dsh-turn
      >
        <p class="dsh-question">{{ turn.message }}</p>

        <section class="dsh-reply">
          <div class="dsh-turn-meta">
            <span class="meta-badge">
              {{ turnModeLabel(turn.turn_mode) }}
            </span>
            <span v-if="turn.model_ref">{{ formatModelLabel(turn.model_ref) }}</span>
            <span>{{ turn.step_count }} 步 · {{ turn.duration_ms }} ms</span>
            <span
              v-for="skName in turn.activated_skills || []"
              :key="skName"
              class="meta-skill-pill"
            >
              技能 {{ skName }}
            </span>
          </div>

          <details
            v-if="turn.trajectory?.length"
            class="dsh-trajectory"
            data-dsh-trajectory
            :open="turn.id === latestTurnId"
          >
            <summary>
              <span>Cordis 执行轨迹 · {{ turn.trajectory.length }} 次受控调用</span>
              <small v-if="turn.usage?.totalTokens">{{ turn.usage.totalTokens }} tokens</small>
            </summary>
            <ol class="traj-list">
              <li
                v-for="step in turn.trajectory"
                :key="step.callId"
                class="traj-step"
                :class="{ failed: step.isError }"
              >
                <div class="traj-step-head">
                  <span
                    class="traj-kind"
                    :class="{ 'is-oag': isOagStep(step), 'is-skill': step.kind === 'skill' }"
                  >
                    {{ trajectoryKindBadge(step) }}
                  </span>
                  <code>{{ step.rawToolName }}</code>
                  <small>{{ step.durationMs }} ms</small>
                </div>
                <details class="traj-io">
                  <summary>查看入参与本体返回值</summary>
                  <pre class="traj-code">入参: {{ formatCompactJson(step.argumentsJson) }}</pre>
                  <pre class="traj-code">返回: {{ formatCompactJson(step.outputText) }}</pre>
                </details>
              </li>
            </ol>
          </details>

          <details v-if="turn.reasoning" class="dsh-reasoning">
            <summary>模型受控推理过程</summary>
            <p>{{ turn.reasoning }}</p>
          </details>

          <section v-if="turn.scene" class="dsh-scene-box">
            <div class="scene-box-head">
              <strong>{{ turn.scene.view_name }} · {{ turn.scene.record_label }}</strong>
              <router-link
                v-if="turn.context?.kind === 'scene_view' && turn.context.base && turn.context.revision"
                class="dsh-jump-link"
                :to="{
                  name: 'CognitiveSceneViewPublished',
                  params: { viewId: turn.context.id },
                  query: {
                    ...workspaceQuery(route.query),
                    base: turn.context.base,
                    revision: String(turn.context.revision),
                    ...(turn.context.record_id ? { record: turn.context.record_id } : {}),
                    ...(turn.context.perspective ? { perspective: turn.context.perspective } : {}),
                  },
                }"
              >
                定位记录 ↗
              </router-link>
            </div>
            <ul v-if="turn.scene.findings?.length" class="scene-findings">
              <li v-for="(finding, fIdx) in turn.scene.findings" :key="`${fIdx}-${finding}`">{{ finding }}</li>
            </ul>
            <details v-if="turn.scene.facts?.length">
              <summary>已核实字段与证据锚点（{{ turn.scene.facts.length }} 项）</summary>
              <dl class="scene-facts-dl">
                <div v-for="(fact, kIdx) in turn.scene.facts" :key="`${kIdx}-${fact.path}`">
                  <dt>{{ fact.label || fact.path }}</dt>
                  <dd>
                    {{ fact.display }}
                    <small>{{ fact.evidence || '暂无原件锚点' }}</small>
                  </dd>
                </div>
              </dl>
            </details>
          </section>

          <p class="dsh-answer">{{ turn.answer }}</p>

          <div
            v-if="turn.proposed_actions?.length"
            class="dsh-proposals"
            data-dsh-action-proposals
          >
            <div
              v-for="(act, aIdx) in turn.proposed_actions"
              :key="`${aIdx}-${act.action_id}`"
              class="proposal-card"
            >
              <div class="proposal-top">
                <strong>候选行动提案 · {{ act.action_name }}</strong>
                <span class="proposal-tag">待人工审批 · 0 直写</span>
              </div>
              <small>
                目标：{{ act.target_entity || '本体实例' }}
                <template v-if="act.primary_key">({{ act.primary_key }})</template>
                · 门禁：{{ act.gate_summary }}
              </small>
              <div class="dsh-action-bar">
                <router-link
                  class="dsh-jump-link"
                  :to="{
                    name: 'CognitiveBusinessMap',
                    query: { ...workspaceQuery(route.query), page: 'actions', action: act.action_id },
                  }"
                >
                  查看行动契约 ↗
                </router-link>
                <router-link
                  class="dsh-jump-link"
                  :to="{
                    name: 'CognitiveSceneViews',
                    query: workspaceQuery(route.query),
                  }"
                >
                  前往场景工作台审批 ↗
                </router-link>
              </div>
            </div>
          </div>

          <div v-if="live?.id === turn.id && graph && !graph.blocked" class="dsh-action-bar">
            <button type="button" @click="locate(0)">在图上查看</button>
            <template v-if="live.preview.result.paths.length > 1">
              <button type="button" @click="locate(0, true)">只看最短</button>
              <button
                v-for="i in Math.min(live.preview.result.paths.length, 5)"
                :key="i"
                type="button"
                @click="locate(i - 1)"
              >
                路径 {{ i }}
              </button>
            </template>
          </div>

          <div v-if="turn.blueprint_items?.length" class="dsh-action-bar">
            <button
              v-for="(item, idx) in turn.blueprint_items"
              :key="idx"
              type="button"
              @click="blueprint?.locateFinding(item)"
            >
              定位缺口 · {{ item.title }} ↗
            </button>
          </div>

          <div v-if="turn.critique_items?.length" class="dsh-action-bar">
            <button
              v-for="(cItem, cIdx) in turn.critique_items"
              :key="cIdx"
              type="button"
              @click="blueprint?.locateCritique?.(cItem)"
            >
              评审定位 · {{ cItem.title }} ↗
            </button>
          </div>
        </section>
      </article>

      <article v-for="bTurn in blueprintTurns" :key="bTurn.id" class="dsh-turn">
        <p class="dsh-question">{{ bTurn.question }}</p>
        <section class="dsh-reply">
          <div class="dsh-turn-meta">
            <span class="meta-badge">{{ bTurn.badge }}</span>
            <span>修订 r{{ bTurn.revision }}</span>
          </div>
          <p class="dsh-answer">{{ bTurn.answer }}</p>
          <div v-if="bTurn.items?.length" class="dsh-action-bar">
            <button
              v-for="(item, idx) in bTurn.items"
              :key="idx"
              type="button"
              @click="blueprint?.locateFinding(item)"
            >
              定位 · {{ item.title }} ↗
            </button>
          </div>
          <div v-if="bTurn.critiqueItems?.length" class="dsh-action-bar">
            <button
              v-for="(cItem, cIdx) in bTurn.critiqueItems"
              :key="cIdx"
              type="button"
              @click="blueprint?.locateCritique?.(cItem)"
            >
              评审定位 · {{ cItem.title }} ↗
            </button>
          </div>
        </section>
      </article>

      <article v-for="pTurn in pageTurns" :key="pTurn.id" class="dsh-turn" data-copilot-page-turn>
        <p class="dsh-question">{{ pTurn.question }}</p>
        <section class="dsh-reply">
          <div class="dsh-turn-meta">
            <span class="meta-badge">{{ pTurn.badge }}</span>
            <span>{{ pTurn.pageContext }}</span>
          </div>
          <div v-if="pTurn.metrics?.length" class="page-turn-metrics">
            <div v-for="m in pTurn.metrics" :key="m.label" class="pt-metric">
              <span>{{ m.label }}</span>
              <strong>{{ m.value }}</strong>
            </div>
          </div>
          <p class="dsh-answer">{{ pTurn.answer }}</p>
          <div v-if="pTurn.jumps?.length" class="dsh-action-bar">
            <router-link
              v-for="(jmp, jIdx) in pTurn.jumps"
              :key="jIdx"
              class="dsh-jump-link"
              :to="jmp.to"
            >
              {{ jmp.label }}
            </router-link>
          </div>
        </section>
      </article>

      <article v-if="pending" class="dsh-turn">
        <p class="dsh-question">{{ pending.length > 2000 ? pending.slice(0, 120) + '…' : pending }}</p>
        <div class="dsh-waiting">
          <span class="pulse-dot" aria-hidden="true" />
          <p class="note">DeepSeek Harness 正在规划并调用本体 MCP 契约工具…</p>
          <button type="button" @click="cancelAnswer">停止执行</button>
        </div>
      </article>
    </div>

    <div v-if="error" class="dsh-error" role="alert">
      <span>{{ error }}</span>
      <button type="button" :disabled="busy" @click="refresh()">重新同步</button>
    </div>

    <form class="dsh-composer-form" @submit.prevent="ask(draft, attached || scene ? context : undefined)">
      <div v-if="scene" class="dsh-context-bar">
        <span>当前场景记录 {{ scene.record_id }} · r{{ scene.revision }}</span>
        <button type="button" :disabled="busy" @click="clearScene">解除绑定</button>
      </div>
      <div v-else-if="context" class="dsh-context-bar">
        <label>
          <input v-model="attached" type="checkbox" :disabled="busy" />
          注入{{ describe(context) }}契约上下文
        </label>
        <button type="button" :disabled="!canAsk" @click="ask('请通过本体契约工具详细核查并解释' + describe(context), context)">
          核查契约
        </button>
      </div>

      <p v-if="graph?.blocked" class="scope-note">{{ graph.blocked }}</p>
      <div v-else-if="blueprint" class="dsh-page-strip">
        <span class="page-ctx-name">
          方案设计 · {{ blueprint.blueprintName || '待新建草案' }} · {{ blueprint.dataGapCount ? `${blueprint.dataGapCount} 项供数缺口` : '供数已齐' }}
        </span>
        <div class="page-skill-pills">
          <button type="button" :disabled="busy" @click="triggerBlueprintSkill('KB01')">AIP 起草</button>
          <button v-if="blueprint.blueprintId" type="button" :disabled="busy" @click="triggerBlueprintSkill('KB02')">KB02 供数诊断</button>
          <button v-if="blueprint.blueprintId" type="button" :disabled="busy" @click="triggerBlueprintSkill('KB03')">AIP Critic 评审</button>
        </div>
      </div>
      <div v-else-if="skills.length" class="dsh-page-strip">
        <span class="page-ctx-name">
          关系探索 · {{ graphState?.canvasOnly ? '仅画布对象' : '全库' }}{{ graphState?.selected.length ? ' · 已选 ' + graphState.selected.length + ' 项' : '' }}
        </span>
        <button v-if="selectedSkill" type="button" :disabled="busy" @click="clearSkill">取消技能锁定</button>
      </div>
      <div v-else class="dsh-page-strip" data-copilot-page-context>
        <span class="page-ctx-name">{{ pageProfile.contextLabel }}</span>
        <div class="page-skill-pills">
          <button
            v-for="psk in pageProfile.skills"
            :key="psk.id"
            type="button"
            :title="psk.hint"
            :disabled="busy"
            @click="triggerPageSkill(psk)"
          >
            {{ psk.shortLabel }}
          </button>
        </div>
      </div>

      <div class="dsh-compose-box">
        <div v-if="selectedSkill" :key="selectedKey" class="skill-params" :inert="busy">
          <template v-if="selectedSkill.mode === 'paths'">
            <GraphSkillObject v-model="first" role-label="起点" @update:model-value="inputsEdited = true" />
            <GraphSkillObject v-model="second" role-label="终点" @update:model-value="inputsEdited = true" />
            <button type="button" class="swap" title="交换起终点" aria-label="交换起终点" @click="swap">
              <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M5 3v10M2.5 5.5 5 3l2.5 2.5M11 13V3M8.5 10.5 11 13l2.5-2.5" />
              </svg>
            </button>
          </template>
          <GraphSkillObject v-else-if="selectedSkill.mode === 'cycles'" v-model="first" role-label="参与主体" placeholder="留空查全部闭环" @update:model-value="inputsEdited = true" />
          <GraphSkillObject v-else-if="selectedSkill.mode === 'penetrate'" v-model="first" role-label="目标企业" @update:model-value="inputsEdited = true" />
          <GraphSkillObject v-else v-model="first" role-label="目标对象" placeholder="输入对象名称或唯一 ID" @update:model-value="inputsEdited = true" />
        </div>

        <textarea
          ref="composer"
          v-model="draft"
          aria-label="向 DeepSeek Harness 本体智能体发送任务"
          :placeholder="scene ? '委托智能体核对当前记录字段、证据与规则…' : selectedSkill?.hint || pageProfile.placeholder"
          rows="3"
          :readonly="busy"
          @keydown.enter="onEnter"
        />

        <div class="dsh-submit-bar">
          <select
            v-if="skills.length"
            v-model="selectedKey"
            aria-label="图谱探索模式"
            class="skill-choice"
            :disabled="busy"
          >
            <option value="">图谱 · 智能调度</option>
            <option v-for="item in skills" :key="skillKey(item)" :value="skillKey(item)">
              {{ item.label }}
            </option>
          </select>

          <div v-if="ready" class="dsh-model-slot">
            <select
              v-if="models.length > 0"
              id="dsh-agent-model"
              v-model="selectedModelRef"
              aria-label="DeepSeek Harness 授权模型"
              :disabled="busy"
            >
              <option
                v-for="m in models"
                :key="m.model_ref"
                :value="m.model_ref"
                :disabled="!m.live"
              >
                {{ formatModelLabel(m.model_ref) }}{{ m.live ? '' : ' (离线)' }}
              </option>
            </select>
            <span v-else class="offline-pill">MCP 确定性直连模式</span>
          </div>

          <button
            class="dsh-send-btn"
            type="submit"
            :disabled="!canAsk || (!draft.trim() && !selectedSkill) || !!graph?.blocked"
          >
            委托执行
          </button>
        </div>
      </div>

      <div class="dsh-foot-hints">
        <small>Enter 发送 · Shift + Enter 换行</small>
        <small>零公式副本 · 零数据库直写</small>
      </div>
    </form>
    </template>
  </aside>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  dshAgentApi,
  DshAgentError,
  type DshAgentConversation,
  type DshCompiledSkillPackSummary,
  type DshMcpToolSummary,
  type DshPublicModel,
  type DshSessionSummary,
  type DshTrajectoryStep,
  type JourneyInstance,
} from '../api/dshAgent.api'
import type { CopilotContext, GraphPreview } from '../api/copilot.api'
import type { GraphSkill } from '../api/graphReasoning.api'
import type { BlueprintDiagnosticItem, SolutionCritiqueItem } from '../api/ontologyDesign.api'
import { useGraphCopilot } from '../composables/graphCopilot'
import { useBlueprintCopilot } from '../composables/blueprintCopilot'
import { draftSelectionKey } from '../composables/draftSelection'
import {
  usePageCopilotProfile,
  type PageCopilotSkill,
  type PageSkillJump,
  type PageSkillMetric,
} from '../composables/usePageCopilotProfile'
import { workspaceQuery } from '../composables/workspaceQuery'
import GraphSkillObject from './GraphSkillObject.vue'
import JourneyInspector from './JourneyInspector.vue'

const props = defineProps<{ open: boolean; modal: boolean }>()
const emit = defineEmits<{ close: []; open: [] }>()
const route = useRoute()

const timeline = ref<HTMLElement>()
const composer = ref<HTMLTextAreaElement>()
const showSurface = ref(false)
const ready = ref(false)
const loading = ref(false)
const pending = ref('')
const error = ref('')

const dshAvailable = ref(false)
const modelAvailable = ref(false)
const ontologyDomain = ref('')
const ontologyVersion = ref('')
const models = ref<DshPublicModel[]>([])
const selectedModelRef = ref('')
const defaultModelRef = ref('')
const mcpTools = ref<DshMcpToolSummary[]>([])
const oagTools = computed(() => mcpTools.value.filter(t => t.category === 'oag' || t.name.startsWith('oag_')))
const contractTools = computed(() => mcpTools.value.filter(t => t.category !== 'oag' && !t.name.startsWith('oag_')))
const skillPacks = ref<DshCompiledSkillPackSummary[]>([])
const history = ref<DshSessionSummary[]>([])
const journeys = ref<JourneyInstance[]>()
const journeyId = ref('')
const journeyBusy = ref(false)

function updateJourney(item: JourneyInstance) {
  journeys.value = [item, ...(journeys.value ?? []).filter(j => j.id !== item.id)]
  journeyId.value = item.id
}
const conversation = ref<DshAgentConversation>()
const currentId = computed(() => conversation.value?.id ?? '')
const latestTurnId = computed(() => conversation.value?.turns.at(-1)?.id ?? '')

const drafts = ref<Record<string, string>>({})
const draft = computed({
  get: () => drafts.value[currentId.value] || '',
  set: (value: string) => {
    drafts.value[currentId.value] = value
  },
})

const busy = computed(() => loading.value || !!pending.value)
const canAsk = computed(() => ready.value && !busy.value)

const attached = ref(false)
const scene = ref<CopilotContext>()
const draftSelection = inject(draftSelectionKey)
const context = computed<CopilotContext | undefined>(() => {
  if (route.name === 'CognitiveObjectExplorer') return undefined
  if (scene.value) return scene.value
  if (route.name === 'CognitiveOntologyDesign') return draftSelection?.value
  const { copilotEntity, copilotRelation } = route.query
  if (typeof copilotEntity === 'string' && copilotEntity) return { kind: 'entity', id: copilotEntity }
  if (typeof copilotRelation === 'string' && copilotRelation) return { kind: 'relation', id: copilotRelation }
  return undefined
})

const graph = useGraphCopilot()
const blueprint = useBlueprintCopilot()
const pageProfile = usePageCopilotProfile(route)

const dshDelegatePrompts = [
  {
    label: 'DSH 委托 · 经 OAG 穿透青川制造担保环并溯源原件证据缺口',
    hint: '调用 oag_object_query、oag_graph_traverse 与 oag_evidence_explain 核验原件页码与缺证边',
    prompt: '请通过 OAG 检索青川制造的主体编号，遍历其与青川集团、星桥供应链之间的对外担保环路，并用 oag_evidence_explain 溯源每条担保关系的原件编号与缺证缺口。',
  },
  {
    label: 'DSH 委托 · 核查青川制造同控关联担保复核结论',
    hint: '由 DeepSeek Harness 经 OAG 解析主体 ID 并调用锁定函数 query_guarantee_review',
    prompt: '请通过 OAG 检索青川制造的主体编号，并调用同控关联担保复核函数核查其担保敞口与缺证情况。',
  },
  {
    label: 'DSH 委托 · 测算押品抵质押率',
    hint: '调用 query_calc_collateral_ltv_bps 测算抵质押率',
    prompt: '融资项 FIN-A 风险敞口 4500000000 分，押品评估净值 6000000000 分，请调用函数计算抵质押率(bps)。',
  },
]

const pageTurns = ref<Array<{
  id: string
  pageContext: string
  question: string
  badge: string
  answer: string
  metrics?: PageSkillMetric[]
  jumps?: PageSkillJump[]
}>>([])

const blueprintTurns = ref<Array<{
  id: string
  question: string
  badge: string
  revision: number
  answer: string
  items?: BlueprintDiagnosticItem[]
  critiqueItems?: SolutionCritiqueItem[]
}>>([])

const graphState = computed(() => graph.value?.snapshot())
const skills = computed(() => graph.value?.skills ?? [])
const selectedKey = ref('')
const inputsEdited = ref(false)
const first = ref('')
const second = ref('')
const live = shallowRef<{ id: string; preview: GraphPreview }>()
const skillKey = (item: GraphSkill) => item.id + '/' + (item.preset || '')
const selectedSkill = computed(() => skills.value.find(item => skillKey(item) === selectedKey.value))

function scopeQueryParams(): Record<string, string> {
  const out: Record<string, string> = {}
  if (typeof route.query.scope === 'string' && route.query.scope) out.scope = route.query.scope
  if (typeof route.query.workspace_id === 'string' && route.query.workspace_id) out.workspace_id = route.query.workspace_id
  return out
}

function formatModelLabel(modelRef?: string): string {
  if (!modelRef) return 'MCP 直连'
  const [, rawId] = modelRef.includes('/') ? modelRef.split('/', 2) : ['', modelRef]
  const id = rawId || modelRef
  if (id === 'Pangu_505B_ultra') return '盘古 505B Ultra'
  if (id === 'qwen4-35b-a3b') return 'Qwen4 35B A3B'
  return id
    .replace(/^glm-/, 'GLM-')
    .replace(/^deepseek-v/, 'DeepSeek V')
    .replace(/^qwen/, 'Qwen ')
    .replace(/-flash$/, ' Flash')
    .replace(/-max$/, ' Max')
    .replace(/-pro$/, ' Pro')
}

function isOagStep(step: DshTrajectoryStep): boolean {
  return step.kind === 'oag' || step.rawToolName.startsWith('oag_')
}

function trajectoryKindBadge(step: DshTrajectoryStep): string {
  if (step.kind === 'skill') return 'SKILL'
  if (isOagStep(step)) return 'OAG'
  return 'MCP'
}

function turnModeLabel(mode?: string): string {
  if (mode === 'dsh_agent_loop') return 'DSH AgentLoop'
  if (mode === 'dsh_governance_guard') return '本体治理红线'
  return 'DSH MCP 直连'
}

function formatCompactJson(raw: string): string {
  if (!raw) return '{}'
  try {
    const parsed = JSON.parse(raw)
    const pretty = JSON.stringify(parsed, null, 2)
    return pretty.length > 900 ? pretty.slice(0, 900) + '\n…' : pretty
  } catch {
    return raw.length > 900 ? raw.slice(0, 900) + '…' : raw
  }
}

function describe(item: CopilotContext): string {
  if (item.kind === 'scene_view') {
    return `${item.record_id} · r${item.revision}${item.perspective ? ' · ' + item.perspective : ''}`
  }
  const labels = {
    entity: '实体',
    relation: '关系',
    draft_entity: '草稿实体',
    draft_relation: '草稿关系',
  }
  return `${labels[item.kind]} ${item.id}`
}

function clearSkill() {
  selectedKey.value = first.value = second.value = ''
}

function selectSkill(item: GraphSkill) {
  selectedKey.value = skillKey(item)
  nextTick(() => composer.value?.focus())
}

function swap() {
  inputsEdited.value = true
  const old = first.value
  first.value = second.value
  second.value = old
}

function locate(index: number, shortest = false) {
  if (!live.value || !graph.value || graph.value.blocked) return
  graph.value.show(live.value.preview, index, shortest)
  if (props.modal) emit('close')
}

watch(selectedKey, () => {
  const p = graphState.value
  const mode = selectedSkill.value?.mode
  inputsEdited.value = false
  first.value = second.value = ''
  if (!mode || !p) return
  if (mode === 'paths') {
    first.value = p.selected[0] || p.paths.sourceId || ''
    second.value = p.selected[1] || (!p.selected.length && p.paths.targetId) || ''
    if (first.value === second.value) second.value = ''
  } else if (p.selected.length === 1) {
    first.value = p.selected[0]!
  }
}, { flush: 'sync' })

async function triggerPageSkill(sk: PageCopilotSkill) {
  if (busy.value) return
  if (sk.prompt && !sk.run) {
    await ask(sk.prompt, attached.value ? context.value : undefined)
    return
  }
  if (!sk.run) return
  const q = sk.label
  const ctxLabel = pageProfile.value.contextLabel
  pending.value = q
  error.value = ''
  void scrollToLatest()
  try {
    const res = await sk.run()
    pageTurns.value.push({
      id: 'pg-' + Date.now(),
      pageContext: ctxLabel,
      question: q,
      badge: res.badge,
      answer: res.answer,
      metrics: res.metrics,
      jumps: res.jumps,
    })
  } catch (e) {
    error.value = e instanceof Error ? e.message : '当前页面契约巡检执行失败，请稍后重试。'
  } finally {
    pending.value = ''
    void scrollToLatest()
  }
}

async function triggerBlueprintSkill(skillId: 'KB01' | 'KB02' | 'KB03', customText?: string) {
  const bp = blueprint.value
  if (!bp || busy.value) return
  if (skillId === 'KB01') {
    const q = customText || '使用 AIP Architect 把业务制度拆成方案架构与人机分工预览'
    pending.value = q
    try {
      const res = await bp.runDraftFromProse(customText)
      blueprintTurns.value.push({
        id: 'bp-' + Date.now(),
        question: q,
        badge: 'AIP Architect 只读起草预览',
        revision: bp.revision,
        answer: res.summary,
      })
    } catch (e) {
      error.value = e instanceof Error ? e.message : '方案草案提取失败。'
    } finally {
      pending.value = ''
      draft.value = ''
      void scrollToLatest()
    }
    return
  }
  if (skillId === 'KB03') {
    const q = customText || '运行 AIP Critic 评审当前全栈方案架构与场景工作台就绪度'
    if (!bp.blueprintId) {
      blueprintTurns.value.push({
        id: 'bp-' + Date.now(),
        question: q,
        badge: 'AIP Critic 提示',
        revision: bp.revision,
        answer: '当前尚未选择或保存方案草稿，请先载入参考方案或新建方案。',
      })
      return
    }
    await ask(q)
    return
  }
  const q = customText || '检查当前蓝图供数缺口与门禁完整性'
  if (!bp.blueprintId) {
    blueprintTurns.value.push({
      id: 'bp-' + Date.now(),
      question: q,
      badge: 'KB02 诊断提示',
      revision: bp.revision,
      answer: '当前尚未保存业务蓝图草稿，请先确认生成蓝图草稿。',
    })
    return
  }
  await ask(q)
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && !e.isComposing) emit('close')
}

function onEnter(e: KeyboardEvent) {
  if (e.shiftKey || e.isComposing || e.keyCode === 229) return
  e.preventDefault()
  if (!e.repeat) void ask(draft.value, attached.value || scene.value ? context.value : undefined)
}

async function scrollToLatest() {
  await nextTick()
  if (props.open && timeline.value) {
    timeline.value.scrollTop = timeline.value.scrollHeight
  }
}

function clearScene() {
  scene.value = undefined
}

function newChat() {
  clearSkill()
  live.value = undefined
  blueprintTurns.value = []
  pageTurns.value = []
  clearScene()
  selectedModelRef.value = defaultModelRef.value
  conversation.value = undefined
  error.value = ''
  attached.value = false
  composer.value?.focus()
}

function selectHistory(event: Event) {
  clearSkill()
  live.value = undefined
  clearScene()
  const id = (event.target as HTMLSelectElement).value
  if (id) void refresh(id)
  else newChat()
}

let controller = new AbortController()

function cancelAnswer() {
  controller.abort()
  controller = new AbortController()
  pending.value = ''
  composer.value?.focus()
}

async function refresh(targetSessionId?: string) {
  if (busy.value) return
  const { signal } = controller
  const restore = targetSessionId ?? (ready.value ? currentId.value : undefined)
  loading.value = true
  error.value = ''
  try {
    const [status, instances] = await Promise.all([
      dshAgentApi.status(signal, scopeQueryParams()),
      dshAgentApi.journeys(signal).catch(() => undefined),
    ])
    if (signal.aborted) return
    journeys.value = instances
    if (!instances?.some(i => i.id === journeyId.value)) journeyId.value = ''
    dshAvailable.value = status.dsh_available
    modelAvailable.value = status.model_available
    ontologyDomain.value = status.ontology_domain
    ontologyVersion.value = status.ontology_version
    models.value = status.models ?? []
    defaultModelRef.value = status.default_model || models.value.find(m => m.live)?.model_ref || models.value[0]?.model_ref || ''
    if (!models.value.some(m => m.model_ref === selectedModelRef.value)) {
      selectedModelRef.value = defaultModelRef.value
    }
    mcpTools.value = status.mcp_tools ?? []
    skillPacks.value = status.skill_packs ?? []
    history.value = status.sessions ?? []

    const pickId = restore ?? history.value[0]?.id
    if (pickId && history.value.some(s => s.id === pickId)) {
      const detail = await dshAgentApi.sessionDetail(pickId, signal, scopeQueryParams())
      if (signal.aborted) return
      conversation.value = detail
      if (detail.model_ref && models.value.some(m => m.model_ref === detail.model_ref)) {
        selectedModelRef.value = detail.model_ref
      }
    } else if (!restore) {
      conversation.value = undefined
    }
    ready.value = true
  } catch (err) {
    if (!signal.aborted) {
      error.value = err instanceof DshAgentError ? err.message : 'DeepSeek Harness 本体智能体服务暂不可达，请重试。'
    }
  } finally {
    if (!signal.aborted) {
      loading.value = false
      void scrollToLatest()
    }
  }
}

async function ask(text: string, reference?: CopilotContext) {
  const page = reference ? undefined : graph.value
  const task = page ? selectedSkill.value : undefined
  if (page?.blocked || (!text.trim() && !task) || !canAsk.value) return

  const cleanText = text.trim()
  if (blueprint.value && !reference && cleanText && /(拆成阶段|起草|生成蓝图|管理办法|作业指导书|人机分工)/.test(cleanText)) {
    await triggerBlueprintSkill('KB01', cleanText)
    return
  }

  let effectiveMessage = cleanText
  const graphSnapshot = page?.snapshot()
  const graphSignature = JSON.stringify(graphSnapshot)

  if (task && graphSnapshot) {
    const objs = task.mode === 'paths'
      ? [first.value, second.value].filter(Boolean)
      : first.value
        ? [first.value]
        : []
    graphSnapshot.objects = objs
    if (!effectiveMessage) {
      effectiveMessage = `请调用 query_graph_reasoning 执行「${task.label}」（mode=${task.mode}${objs.length ? '，目标主体：' + objs.join('、') : ''}）。`
    }
  }

  const { signal } = controller
  const oldId = currentId.value
  pending.value = effectiveMessage
  error.value = ''
  void scrollToLatest()

  try {
    const reply = await dshAgentApi.sendTurn(
      {
        session_id: oldId || undefined,
        model_ref: selectedModelRef.value || undefined,
        message: effectiveMessage,
        page_context: pageProfile.value.contextLabel,
        route_name: String(route.name || ''),
        context: reference,
        graph: graphSnapshot,
        blueprint_id: blueprint.value?.blueprintId || undefined,
      },
      signal,
      scopeQueryParams(),
    )
    if (signal.aborted) return

    const lastTurn = reply.turns.at(-1)
    const sameCanvas = page && page === graph.value && !page.blocked && JSON.stringify(page.snapshot()) === graphSignature
    if (sameCanvas && reply.preview && lastTurn) {
      page.show(reply.preview)
      live.value = { id: lastTurn.id, preview: reply.preview }
      clearSkill()
    }
    delete reply.preview

    if (draft.value.trim() === cleanText) {
      delete drafts.value[oldId]
    }
    conversation.value = reply
    history.value = [
      {
        id: reply.id,
        title: reply.title,
        model_ref: reply.model_ref,
        turn_count: reply.turns.length,
        updated_at: reply.updated_at,
      },
      ...history.value.filter(entry => entry.id !== reply.id),
    ]
    attached.value = false
  } catch (err) {
    if (!signal.aborted) {
      error.value = err instanceof DshAgentError ? err.message : 'DeepSeek Harness 轮次执行失败，请稍后重试。'
    }
  } finally {
    if (!signal.aborted) {
      pending.value = ''
      void scrollToLatest()
    }
  }
}

const sceneRoutes = new Set(['CognitiveSceneViews', 'CognitiveSceneViewPublished'])

async function inspectView(event: Event) {
  if (!sceneRoutes.has(String(route.name || '')) || busy.value || journeyBusy.value) return
  journeyId.value = ''
  const detail = (event as CustomEvent).detail
  if (!detail?.viewId || !detail.base || !detail.recordId || !detail.revision) return
  const reference: CopilotContext = {
    kind: 'scene_view',
    id: detail.viewId,
    base: detail.base,
    revision: detail.revision,
    record_id: detail.recordId,
    ...(detail.perspective ? { perspective: String(detail.perspective) } : {}),
  }
  scene.value = reference
  const signal = controller.signal
  emit('open')
  await refresh('')
  if (!signal.aborted && ready.value && scene.value?.id === reference.id && scene.value.record_id === reference.record_id) {
    await ask(detail.question || `请核对记录 ${reference.record_id} 的已发布字段、证据与规则提示`, reference)
  }
}

function discardScene() {
  if (!scene.value) return
  clearScene()
}

onMounted(() => {
  window.addEventListener('cognitive:ask-view', inspectView)
  window.addEventListener('cognitive:clear-view', discardScene)
})

watch(context, () => {
  attached.value = false
})

watch(
  () => props.open,
  async open => {
    if (!open) return
    await refresh()
    await nextTick()
    composer.value?.focus()
    void scrollToLatest()
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  controller.abort()
  window.removeEventListener('cognitive:ask-view', inspectView)
  window.removeEventListener('cognitive:clear-view', discardScene)
})
</script>

<style lang="scss" scoped>
.dsh-shade {
  position: fixed;
  inset: 0;
  z-index: calc(var(--z-sticky, 1000) + 1);
  background: rgb(15 23 42 / 34%);
}

.dsh-agent {
  position: fixed;
  inset: var(--app-header-height, 0px) 0 0 auto;
  z-index: calc(var(--z-sticky, 1000) + 2);
  width: min(var(--copilot-width), 100vw);
  height: var(--app-content-height, 100dvh);
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  border-left: 1px solid var(--line);
  background: var(--panel);
  color: var(--ink);
  font-size: 13px;
  line-height: 1.55;
  overflow: hidden;
  font-variant-numeric: tabular-nums;

  &[aria-modal='true'] {
    top: 0;
    width: min(420px, 100vw);
    height: 100dvh;
  }

  button,
  select {
    min-width: 0;
    border-radius: 7px;
    border: 1px solid var(--line);
    background: var(--panel);
    color: var(--ink);
    padding: 6px 10px;
    font: inherit;
    cursor: pointer;
  }

  button:disabled,
  select:disabled {
    cursor: default;
    opacity: 0.58;
  }

  button:enabled:hover {
    border-color: var(--source);
    color: var(--source);
  }

  button:focus-visible,
  select:focus-visible,
  .dsh-compose-box:focus-within {
    outline: 2px solid var(--source);
    outline-offset: 1px;
  }
}

.dsh-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px 10px 14px;
  border-bottom: 1px solid var(--line);
}

.dsh-brand {
  display: grid;
  gap: 4px;
  min-width: 0;
}

.dsh-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;

  strong {
    font-size: 14.5px;
    font-weight: 700;
    letter-spacing: -0.01em;
  }
}

.dsh-runtime-tag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--line-soft);
  color: var(--muted);
  font-size: 11px;
  font-weight: 600;

  i {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--amber);
  }

  &.online {
    color: var(--source);
    background: var(--accent-soft);
    border-color: rgb(37 99 235 / 26%);

    i {
      background: var(--good);
    }
  }
}

.dsh-contract-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 11.5px;
  color: var(--muted);
}

.dsh-surface-btn {
  padding: 1px 7px !important;
  border-radius: 6px !important;
  font-size: 11px !important;
  color: var(--source) !important;
  background: transparent !important;
}

.dsh-close {
  border-color: transparent !important;
  display: grid;
  padding: 6px !important;
  flex-shrink: 0;
}

.dsh-surface-drawer {
  max-height: 240px;
  overflow-y: auto;
  padding: 10px 14px;
  border-bottom: 1px solid var(--line);
  background: var(--paper-2);
  display: grid;
  gap: 10px;
}

.surface-block {
  display: grid;
  gap: 6px;
}

.surface-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;

  strong {
    font-size: 12px;
  }

  small {
    font-size: 11px;
    color: var(--muted);
  }
}

.surface-list {
  display: grid;
  gap: 5px;
}

.surface-item {
  padding: 6px 8px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--panel);
  display: grid;
  gap: 2px;

  small {
    font-size: 11px;
    color: var(--muted);
  }
}

.surface-item-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: 11.5px;

  code {
    font-size: 11.5px;
    color: var(--source);
    font-weight: 600;
  }

  span {
    color: var(--muted);
    font-size: 11px;
  }
}

.surface-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.surface-tool-chip {
  padding: 2px 6px;
  border-radius: 5px;
  border: 1px solid var(--line);
  background: var(--panel);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 10.5px;
  color: var(--ink);

  &.is-oag {
    border-color: rgb(13 148 136 / 34%);
    background: rgb(13 148 136 / 8%);
    color: #0f766e;
    font-weight: 600;
  }
}

.dsh-sessions {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 14px;
  border-bottom: 1px solid var(--line);

  select {
    flex: 1;
    text-overflow: ellipsis;
    font-size: 12.5px;
  }

  .dsh-new-session-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    white-space: nowrap;
  }
}

.dsh-timeline {
  flex: 1;
  min-height: 120px;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.note {
  margin: 0;
  color: var(--muted);
  font-size: 12px;
}

.dsh-welcome {
  display: grid;
  gap: 8px;

  h3 {
    margin: 0;
    font-size: 14.5px;
    font-weight: 680;
  }
}

.welcome-action {
  display: grid;
  gap: 3px;
  padding: 9px 11px !important;
  text-align: left;
  border-radius: 9px !important;

  strong {
    font-size: 12.5px;
    font-weight: 630;
    color: var(--source);
  }

  small {
    font-size: 11.5px;
    color: var(--muted);
    line-height: 1.45;
  }

  &.delegate-prompt {
    background: var(--paper-2);
  }
}

.dsh-turn {
  display: grid;
  gap: 8px;
}

.dsh-question {
  margin: 0 0 0 auto;
  padding: 8px 12px;
  max-width: 90%;
  width: fit-content;
  border-radius: 12px 12px 3px 12px;
  background: var(--accent-soft);
  color: var(--ink);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font-size: 12.5px;
}

.dsh-reply {
  display: grid;
  gap: 8px;
}

.dsh-turn-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 11px;
  color: var(--muted);
}

.meta-badge {
  padding: 1px 6px;
  border-radius: 5px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  color: var(--ink);
  font-weight: 600;
}

.meta-skill-pill {
  padding: 1px 6px;
  border-radius: 5px;
  background: var(--accent-soft);
  color: var(--source);
  font-weight: 600;
}

.dsh-trajectory,
.dsh-reasoning,
.dsh-scene-box {
  border-radius: 9px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  padding: 7px 10px;
  font-size: 12px;

  > summary {
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    color: var(--source);
    font-weight: 600;
    list-style: none;
  }

  > summary::-webkit-details-marker {
    display: none;
  }
}

.traj-list {
  margin: 8px 0 2px;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 6px;
}

.traj-step {
  padding: 6px 8px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--panel);

  &.failed {
    border-color: var(--danger);
  }
}

.traj-step-head {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;

  code {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 11.5px;
    font-weight: 600;
  }

  small {
    color: var(--muted);
    font-size: 11px;
  }
}

.traj-kind {
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--accent-soft);
  color: var(--source);
  font-size: 10px;
  font-weight: 700;

  &.is-oag {
    background: rgb(13 148 136 / 12%);
    color: #0f766e;
  }

  &.is-skill {
    background: rgb(124 58 237 / 11%);
    color: #6d28d9;
  }
}

.traj-io {
  margin-top: 4px;

  summary {
    cursor: pointer;
    font-size: 11px;
    color: var(--muted);
  }
}

.traj-code {
  margin: 5px 0 0;
  padding: 6px 8px;
  border-radius: 6px;
  background: var(--paper-2);
  border: 1px solid var(--line);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 10.5px;
  line-height: 1.45;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  max-height: 160px;
  overflow-y: auto;
}

.dsh-reasoning p {
  margin: 6px 0 0;
  color: var(--muted);
  white-space: pre-wrap;
  font-size: 12px;
}

.scene-box-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.scene-findings {
  margin: 0 0 6px;
  padding-left: 18px;
  display: grid;
  gap: 4px;
}

.scene-facts-dl {
  margin: 6px 0 0;
  display: grid;
  gap: 5px;

  div {
    display: grid;
    grid-template-columns: 38% 1fr;
    gap: 8px;
    padding-top: 5px;
    border-top: 1px solid var(--line);
  }

  dt {
    color: var(--muted);
  }

  dd {
    margin: 0;

    small {
      display: block;
      color: var(--muted);
      font-size: 11px;
    }
  }
}

.dsh-answer {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.68;
  font-size: 13px;
}

.dsh-proposals {
  display: grid;
  gap: 7px;
}

.proposal-card {
  padding: 9px 10px;
  border-radius: 9px;
  border: 1px solid rgb(217 119 6 / 38%);
  background: rgb(217 119 6 / 6%);
  display: grid;
  gap: 5px;

  small {
    color: var(--muted);
    font-size: 11.5px;
  }
}

.proposal-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;

  strong {
    font-size: 12.5px;
  }
}

.proposal-tag {
  padding: 1px 6px;
  border-radius: 5px;
  border: 1px solid rgb(217 119 6 / 45%);
  color: var(--amber);
  font-size: 10.5px;
  font-weight: 650;
}

.dsh-action-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;

  button {
    padding: 4px 8px;
    font-size: 11.5px;
    color: var(--source);
  }
}

.dsh-jump-link {
  display: inline-flex;
  align-items: center;
  padding: 4px 8px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--panel);
  color: var(--source);
  font-size: 11.5px;
  text-decoration: none;

  &:hover {
    border-color: var(--source);
  }
}

.page-turn-metrics {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(105px, 1fr));
  gap: 6px;
}

.pt-metric {
  padding: 6px 8px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  display: grid;
  gap: 2px;

  span {
    font-size: 11px;
    color: var(--muted);
  }

  strong {
    font-size: 12px;
    font-weight: 650;
  }
}

.dsh-waiting {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--paper-2);

  button {
    margin-left: auto;
    padding: 3px 8px;
    font-size: 11.5px;
  }
}

.pulse-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--source);
}

.dsh-error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 14px;
  border-top: 1px solid var(--line);
  color: var(--danger);
  font-size: 12px;

  button {
    padding: 4px 8px;
    font-size: 11.5px;
    flex-shrink: 0;
  }
}

.dsh-composer-form {
  padding: 10px 14px max(12px, env(safe-area-inset-bottom));
  border-top: 1px solid var(--line);
  background: var(--panel);
  display: grid;
  gap: 8px;
}

.dsh-context-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;

  button {
    padding: 3px 8px;
    font-size: 11.5px;
  }
}

.dsh-page-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px;
  padding: 6px 9px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--paper-2);
}

.page-ctx-name {
  font-size: 11.5px;
  font-weight: 620;
  color: var(--ink);
}

.page-skill-pills {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;

  button {
    padding: 3px 7px;
    font-size: 11.5px;
    color: var(--source);
  }
}

.dsh-compose-box {
  padding: 9px 10px;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: var(--panel);
  display: grid;
  gap: 8px;

  textarea {
    width: 100%;
    box-sizing: border-box;
    padding: 0;
    border: 0;
    outline: 0;
    resize: none;
    background: transparent;
    color: inherit;
    font: inherit;
    font-size: 13px;
  }

  textarea::placeholder {
    color: var(--muted);
  }
}

.skill-params {
  position: relative;
  display: grid;
  gap: 5px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--line);

  &:has(.swap) {
    padding-right: 30px;
  }
}

.swap {
  position: absolute;
  top: 14px;
  right: 0;
  padding: 4px !important;
}

.dsh-submit-bar {
  display: flex;
  align-items: center;
  gap: 6px;
}

.skill-choice {
  flex: 0 1 118px;
  padding: 5px 6px !important;
  font-size: 12px !important;
  background: var(--accent-soft) !important;
  color: var(--source) !important;
  border-color: transparent !important;
}

.dsh-model-slot {
  flex: 1;
  min-width: 0;

  select {
    width: 100%;
    padding: 5px 7px;
    font-size: 12px;
    background: var(--paper-2);
    border-color: var(--line);
  }
}

.offline-pill {
  font-size: 11.5px;
  color: var(--muted);
}

.dsh-send-btn,
.dsh-send-btn:enabled:hover {
  flex-shrink: 0;
  margin-left: auto;
  padding: 6px 13px !important;
  background: #1d4ed8 !important;
  border-color: #1d4ed8 !important;
  color: #fff !important;
  font-weight: 600;
  font-size: 12.5px !important;
}

.dsh-send-btn:enabled:hover {
  background: #1e40af !important;
}

.dsh-foot-hints {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  color: var(--muted);
  font-size: 11px;
}
</style>
