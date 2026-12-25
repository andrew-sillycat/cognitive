<template>
  <div v-if="modal" class="copilot-shade" aria-hidden="true" @click="emit('close')" />
  <aside
    id="global-copilot"
    v-show="open"
    class="copilot"
    :role="modal ? 'dialog' : 'complementary'"
    :aria-modal="modal || undefined"
    aria-label="Cognitive 全局助手"
    @keydown.stop="onKeydown">
    <header>
      <strong>Cognitive Copilot</strong>
      <button type="button" class="close" aria-label="收起全局助手" title="收起全局助手" @click="emit('close')">
        <svg width="18" height="18" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true">
          <path d="M6 6l12 12M18 6L6 18" />
        </svg>
      </button>
    </header>

    <div class="sessions">
      <select :value="currentId" aria-label="我的会话" :disabled="busy || !history.length" @change="selectHistory">
        <option value="">{{ history.length ? '查看历史对话' : '暂无历史对话' }}</option>
        <option v-for="item in history" :key="item.id" :value="item.id">{{ item.title }}</option>
      </select>
      <button type="button" :disabled="busy || (!currentId && !blueprintTurns.length && !pageTurns.length)" @click="newChat">＋ 新对话</button>
    </div>

    <div ref="timeline" class="timeline" role="log" aria-label="对话记录" aria-live="polite">
      <p v-if="loading" class="note">正在读取我的会话…</p>
      <div v-else-if="ready && !conversation && !pending && !blueprintTurns.length && !pageTurns.length" class="welcome">
        <template v-if="blueprint">
          <h3>业务蓝图受控起草与对账诊断</h3>
          <p class="note">助手仅提供制度分拆预览与只读缺口诊断，不自动绑定生产物理表，也不自动发布生效本体。</p>
          <button v-for="sk in blueprint.skills" :key="sk.id" type="button" @click="triggerBlueprintSkill(sk.id)">
            <strong>{{ sk.id }} · {{ sk.label }}</strong>　<small>{{ sk.hint }}</small>
          </button>
        </template>
        <template v-else-if="skills.length">
          <h3>想查哪些对象之间的关系？</h3>
          <p class="note">可以直接提问，或选择下方技能。结果会同步到当前画布。</p>
          <button v-for="item in skills" :key="skillKey(item)" type="button" @click="selectSkill(item)">
            <strong>{{ item.label }}</strong>　<small>{{ item.hint }}</small>
          </button>
        </template>
        <template v-else>
          <h3>{{ pageProfile.welcomeTitle }}</h3>
          <p class="note">{{ pageProfile.welcomeNote }}</p>
          <button
            v-for="psk in pageProfile.skills"
            :key="psk.id"
            type="button"
            class="page-welcome-skill"
            @click="triggerPageSkill(psk)"
          >
            <strong>{{ psk.label }}</strong>
            <small>{{ psk.hint }}</small>
          </button>
        </template>
      </div>
      <article v-for="turn in conversation?.turns" :key="turn.id">
        <details v-if="turn.message.length > 2000" class="question">
          <summary>{{ turn.message.slice(0, 48) }}… 展开全文</summary>
          <p>{{ turn.message }}</p>
        </details>
        <p v-else class="question">{{ turn.message }}</p>
        <section v-if="turn.scene && turn.context" class="report">
          <small>
            {{ turn.scene.record_label }} ·
            <router-link
              v-if="turn.context.kind === 'scene_view' && turn.context.base && turn.context.revision"
              class="scene-ref-link"
              :to="{
                name: 'CognitiveSceneViewPublished',
                params: { viewId: turn.context.id },
                query: {
                  ...workspaceQuery(route.query),
                  base: turn.context.base,
                  revision: String(turn.context.revision),
                  ...(turn.context.record_id ? { record: turn.context.record_id } : {}),
                  ...(turn.context.perspective ? { perspective: turn.context.perspective } : {})
                }
              }"
            >{{ describe(turn.context) }} ↗</router-link>
            <template v-else>{{ describe(turn.context) }}</template>
            · {{ sceneSourceText(turn.scene.source_kind) }}
          </small>
          <h3>{{ turn.scene.view_name }}<small v-if="turn.scene.perspective_name"> · {{ turn.scene.perspective_name }}</small></h3>
          <ul v-if="turn.scene.findings.length">
            <li v-for="(finding, fIdx) in turn.scene.findings" :key="`${fIdx}-${finding}`">{{ finding }}</li>
          </ul>
          <p v-else class="note">本地规则未发现需特别提示的事项，仍需人工核对。</p>
          <details v-if="turn.scene.facts.length">
            <summary>核对依据 · {{ turn.scene.facts.length }} 个字段</summary>
            <dl>
              <div v-for="(fact, kIdx) in turn.scene.facts" :key="`${kIdx}-${fact.path}`">
                <dt :title="fact.path">{{ fact.label || fact.path }}</dt>
                <dd>{{ fact.display }}<small>{{ fact.evidence || '暂无证据' }}</small></dd>
              </div>
            </dl>
          </details>
          <template v-if="turn.scene.explanation">
            <h3>{{ modelLabel(turn.model_name) || '模型' }}解读 <small>供参考</small></h3>
            <p class="answer">{{ turn.scene.explanation }}</p>
          </template>
        </section>
        <section v-else-if="turn.skill" class="report graph-report">
          <small>{{ turn.skill.label || '关系探索' }} · {{ turn.skill.truncated ? '结果不完整' : turn.skill.status === 'complete' ? '已查询' : '任务提示' }} · {{ turn.version }}</small>
          <div v-if="turn.skill.conditions" class="conditions">{{ turn.skill.conditions }}</div>
          <p class="answer">{{ turn.answer }}</p>
          <p v-for="warning in turn.skill.warnings" :key="warning" class="note">{{ warning }}</p>
          <details v-if="turn.skill.run">
            <summary>查询记录</summary>
            <small>{{ turn.skill.run.id }} · v{{ turn.skill.run.version }} · {{ turn.skill.run.runId }}</small>
          </details>
          <details v-if="turn.skill.evidence?.length">
            <summary>关系记录依据</summary>
            <small>{{ turn.skill.evidence.join('、') }}</small>
          </details>
          <div v-if="live?.id === turn.id && graph && !graph.blocked" class="graph-actions">
            <button type="button" @click="locate(0)">在图上查看</button>
            <template v-if="live.preview.result.paths.length > 1">
              <button v-if="!turn.skill.truncated" type="button" @click="locate(0, true)">只看最短</button>
              <button v-for="i in Math.min(live.preview.result.paths.length, 5)" :key="i" type="button" @click="locate(i - 1)">路径 {{ i }}</button>
            </template>
          </div>
          <button v-else-if="turn.skill.status === 'clarify' && skills.some(s => skillKey(s) === skillKey(turn.skill!))"
            type="button" @click="selectSkill(turn.skill)">补充对象</button>
        </section>
        <template v-else>
          <small>
            {{ sources[turn.source] }}
            <template v-if="turn.model_name"> · {{ modelLabel(turn.model_name) }}</template>
            <template v-if="turn.context"> · {{ describe(turn.context) }}</template>
            <template v-if="turn.source === 'model' && turn.version"> · {{ turn.domain }} {{ turn.version }}</template>
          </small>
          <p class="answer">{{ turn.answer }}</p>
        </template>
      </article>
      <article v-for="bTurn in blueprintTurns" :key="bTurn.id">
        <p class="question">{{ bTurn.question }}</p>
        <section class="report graph-report">
          <small>方案设计器 · {{ bTurn.badge }} · 修订 r{{ bTurn.revision }}</small>
          <p class="answer">{{ bTurn.answer }}</p>
          <div v-if="bTurn.items?.length" class="graph-actions">
            <button
              v-for="(item, idx) in bTurn.items"
              :key="idx"
              type="button"
              @click="blueprint?.locateFinding(item)"
            >
              定位 · {{ item.title }} ↗
            </button>
          </div>
          <div v-if="bTurn.critiqueItems?.length" class="graph-actions">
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
      <article v-for="pTurn in pageTurns" :key="pTurn.id" data-copilot-page-turn>
        <p class="question">{{ pTurn.question }}</p>
        <section class="report graph-report">
          <small>{{ pTurn.pageContext }} · {{ pTurn.badge }}</small>
          <div v-if="pTurn.metrics?.length" class="page-turn-metrics">
            <div v-for="m in pTurn.metrics" :key="m.label" class="pt-metric">
              <span>{{ m.label }}</span>
              <strong>{{ m.value }}</strong>
            </div>
          </div>
          <p class="answer">{{ pTurn.answer }}</p>
          <div v-if="pTurn.jumps?.length" class="graph-actions">
            <router-link
              v-for="(jmp, jIdx) in pTurn.jumps"
              :key="jIdx"
              class="page-jump-btn"
              :to="jmp.to"
            >
              {{ jmp.label }}
            </router-link>
          </div>
        </section>
      </article>
      <article v-if="pending">
        <p class="question">{{ pending.length > 2000 ? pending.slice(0, 120) + '…' : pending }}</p>
        <div class="waiting">
          <p class="note">正在查询…</p>
          <button type="button" @click="cancelAnswer">停止生成</button>
        </div>
      </article>
    </div>

    <div v-if="error" class="error" role="alert">
      <span>{{ error }}</span>
      <button type="button" :disabled="busy" @click="refresh()">刷新会话</button>
    </div>

    <form @submit.prevent="ask(draft, attached || scene ? context : undefined)">
      <p v-if="modelChanged && !draftOnly" class="scope-note">切换模型后，之前由其他模型回答的内容不会发送给当前模型。</p>
      <div v-if="scene" class="context">
        <span>当前记录　{{ scene.record_id }} · 已发布修订 {{ scene.revision }}</span>
        <button type="button" :disabled="busy" @click="clearScene">解除引用</button>
      </div>
      <div v-else-if="context" class="context">
        <label>
          <input v-model="attached" type="checkbox" :disabled="busy" />
          引用{{ describe(context) }}
        </label>
        <button type="button" :disabled="!canAsk" @click="ask('请解释' + describe(context), context)">查看定义</button>
      </div>
      <p v-if="draftOnly" class="scope-note">助手读取服务端最新保存的共享草稿，可能比当前页面更新。问题和草稿都不会发送给模型。</p>
      <label v-if="scene && sceneModelAvailable" class="scope-note model-choice">
        <input v-model="useSceneModel" type="checkbox" :disabled="busy" />
        本轮将问题及当前已发布字段、证据和核对提示交给{{ modelLabel(modelName) || '模型' }}解读
      </label>
      <p v-if="graph?.blocked" class="scope-note">{{ graph.blocked }}</p>
      <div v-else-if="blueprint" class="skill-context">
        <span>方案设计 · {{ blueprint.blueprintName || '待新建草案' }} · {{ blueprint.dataGapCount ? `${blueprint.dataGapCount} 项供数缺口` : '供数已齐' }}</span>
        <div style="display:flex;gap:6px;flex-wrap:wrap;">
          <button type="button" :disabled="busy" @click="triggerBlueprintSkill('KB01')">AIP 起草</button>
          <button v-if="blueprint.blueprintId" type="button" :disabled="busy" @click="triggerBlueprintSkill('KB02')">KB02 供数诊断</button>
          <button v-if="blueprint.blueprintId" type="button" :disabled="busy" @click="triggerBlueprintSkill('KB03')">AIP Critic 评审</button>
        </div>
      </div>
      <div v-else-if="skills.length" class="skill-context">
        <span>关系探索 · {{ graphState?.canvasOnly ? '仅画布对象' : '全库' }}{{ graphState?.selected.length ? ' · 已选 ' + graphState.selected.length + ' 项' : '' }}</span>
        <button v-if="selectedSkill" type="button" :disabled="busy" @click="clearSkill">取消选择</button>
        <span v-else>{{ skills.length }} 项技能可用</span>
      </div>
      <div v-else class="skill-context page-skill-strip" data-copilot-page-context>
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
      <div class="compose">
        <div v-if="selectedSkill" :key="selectedKey" class="skill-params" :inert="busy">
          <template v-if="selectedSkill.mode === 'paths'">
            <GraphSkillObject @update:model-value="inputsEdited = true" v-model="first" role-label="起点" />
            <GraphSkillObject @update:model-value="inputsEdited = true" v-model="second" role-label="终点" />
            <button type="button" class="swap" title="交换起终点" aria-label="交换技能起终点" @click="swap">⇅</button>
          </template>
          <GraphSkillObject @update:model-value="inputsEdited = true" v-else-if="selectedSkill.mode === 'cycles'" v-model="first" role-label="参与主体" placeholder="留空查全部闭环" />
          <GraphSkillObject @update:model-value="inputsEdited = true" v-else-if="selectedSkill.mode === 'penetrate'" v-model="first" role-label="目标企业" />
          <GraphSkillObject @update:model-value="inputsEdited = true" v-else-if="selectedSkill.mode === 'explain_rule'" v-model="first" role-label="目标对象" placeholder="选择或输入要解释的对象" />
          <GraphSkillObject @update:model-value="inputsEdited = true" v-else-if="selectedSkill.mode === 'verify_link'" v-model="first" role-label="关系或主体" placeholder="输入关系/合同编号或关联主体" />
          <GraphSkillObject @update:model-value="inputsEdited = true" v-else v-model="first" role-label="起点" :placeholder="graphState?.objectSet ? '留空使用当前对象集' : '名称或编号，也可在画布多选'" />
        </div>
        <textarea
          ref="composer"
          v-model="draft"
          aria-label="向全局助手提问"
          :placeholder="scene ? '核对当前记录的字段和证据…' : selectedSkill?.hint || (skills.length ? '直接问关系，或在下方选择技能…' : pageProfile.placeholder)"
          :maxlength="longInput || draftTooLong ? undefined : 2000"
          rows="3"
          :readonly="busy"
          @keydown.enter="onEnter" />
        <div class="submit">
          <select v-if="skills.length" v-model="selectedKey" aria-label="助手技能" class="skill-choice" :disabled="busy">
            <option value="">技能 · 自动</option>
            <option v-for="item in skills" :key="skillKey(item)" :value="skillKey(item)">{{ item.label }}{{ skills.filter(s => s.label === item.label).length > 1 ? ' · ' + item.preset : '' }}</option>
          </select>
          <div v-if="ready" class="availability" :title="contextWindow ? `${windowLabel(contextWindow)} 上下文，输入与回复共用 ${contextWindow} 个 token` : undefined">
            <select v-if="modelAvailable && models.length > 1" id="copilot-model" v-model="modelName" aria-label="助手模型"
              :disabled="busy || draftOnly" @change="useSceneModel = false">
              <option v-for="model in models" :key="model.name" :value="model.name">
                {{ modelLabel(model.name) }}{{ model.context_window ? ' · ' + windowLabel(model.context_window) : '' }}
              </option>
            </select>
            <span v-else-if="modelAvailable">{{ modelLabel(modelName) || '模型已配置' }}</span>
            <span v-else>{{ skills.length ? '本地查询' : '模型未启用 · 可查询本体和操作帮助' }}</span>
          </div>
          <button class="send" type="submit" :disabled="!canAsk || (!draft.trim() && !selectedSkill) || draftTooLong || !!graph?.blocked">{{ scene ? useSceneModel ? '模型解读' : '本地核对' : selectedSkill ? '查询' : '发送' }}</button>
        </div>
      </div>
      <div class="compose-hints">
        <small>Enter 发送 · Shift + Enter 换行</small>
        <small v-if="ready && modelAvailable && !draftOnly && (!scene || useSceneModel)">仅供参考</small>
      </div>
      <p v-if="draftTooLong" class="scope-note">当前模式最多支持 2000 个字符。请缩短问题或切换长上下文模型。</p>
    </form>
  </aside>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { copilotApi, CopilotError, type CopilotContext, type CopilotConversation, type CopilotModel, type CopilotSummary } from '../api/copilot.api'
import { useGraphCopilot } from '../composables/graphCopilot'
import { useBlueprintCopilot } from '../composables/blueprintCopilot'
import type { BlueprintDiagnosticItem, SolutionCritiqueItem } from '../api/ontologyDesign.api'
import GraphSkillObject from './GraphSkillObject.vue'
import type { GraphSkill } from '../api/graphReasoning.api'
import type { GraphPreview } from '../api/copilot.api'
import { draftSelectionKey } from '../composables/draftSelection'
import { usePageCopilotProfile, type PageCopilotSkill, type PageSkillJump, type PageSkillMetric } from '../composables/usePageCopilotProfile'
import { workspaceQuery } from '../composables/workspaceQuery'

const props = defineProps<{ open: boolean; modal: boolean }>()
const emit = defineEmits<{ close: []; open: [] }>()
const route = useRoute()
const sources = { ontology: '本体定义', help: '操作帮助', model: '模型回答', scene: 'AIP 视图核对', skill: '关系探索' }
function modelLabel(name?: string) {
  if (name === 'qwen4-35b-a3b') return 'Qwen4 35B A3B'
  if (name === 'Pangu_505B_ultra') return '盘古 505B Ultra'
  if (name === 'auto') return '自动选择（本机代理）'
  return name?.replace(/^glm-/, 'GLM-').replace(/^deepseek-v/, 'DeepSeek V').replace(/^qwen/, 'Qwen')
    .replace(/-flash$/, ' Flash').replace(/-max$/, ' Max').replace(/-pro$/, ' Pro')
}
function windowLabel(size: number) {
  return size % 1024 ? String(size) : size / 1024 + 'K'
}
const timeline = ref<HTMLElement>()
const composer = ref<HTMLTextAreaElement>()
const history = ref<CopilotSummary[]>([])
const conversation = ref<CopilotConversation>()
const currentId = computed(() => conversation.value?.id ?? '')
const drafts = ref<Record<string, string>>({})
const draft = computed({
  get: () => drafts.value[currentId.value] || '',
  set: (value: string) => { drafts.value[currentId.value] = value }
})
const ready = ref(false)
const modelAvailable = ref(false)
const modelName = ref('')
const defaultModel = ref('')
const models = ref<CopilotModel[]>([])
const contextWindow = computed(() => models.value.find(model => model.name === modelName.value)?.context_window)
function lastModel(chat?: CopilotConversation) {
  return chat?.turns.slice().reverse().find(turn => turn.model_name)?.model_name
}
const modelChanged = computed(() => {
  const last = lastModel(conversation.value)
  return !scene.value && !!last && !!modelName.value && last !== modelName.value
})
const sceneModelAvailable = ref(false)
const useSceneModel = ref(false)
const loading = ref(false)
const pending = ref('')
const error = ref('')
const busy = computed(() => loading.value || !!pending.value)
const canAsk = computed(() => ready.value && !busy.value)
const attached = ref(false)
const scene = ref<CopilotContext>()
const draftSelection = inject(draftSelectionKey)
const context = computed<CopilotContext | undefined>(() => {
  // Explorer links identify records. Never attach a definition from a stale or mixed link.
  if (route.name === 'CognitiveObjectExplorer') return
  if (scene.value) return scene.value
  if (route.name === 'CognitiveOntologyDesign') return draftSelection?.value
  const { copilotEntity, copilotRelation } = route.query
  if (typeof copilotEntity === 'string' && copilotEntity) return { kind: 'entity', id: copilotEntity }
  if (typeof copilotRelation === 'string' && copilotRelation) return { kind: 'relation', id: copilotRelation }
})
const draftOnly = computed(() => attached.value && !!context.value?.kind.startsWith('draft_'))
const graph = useGraphCopilot()
const blueprint = useBlueprintCopilot()
const pageProfile = usePageCopilotProfile(route)
const pageTurns = ref<Array<{
  id: string
  pageContext: string
  question: string
  badge: string
  answer: string
  metrics?: PageSkillMetric[]
  jumps?: PageSkillJump[]
}>>([])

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
    error.value = e instanceof Error ? e.message : '当前页面技能执行失败，请稍后重试。'
  } finally {
    pending.value = ''
    void scrollToLatest()
  }
}

const blueprintTurns = ref<Array<{
  id: string
  question: string
  badge: string
  revision: number
  answer: string
  items?: BlueprintDiagnosticItem[]
  critiqueItems?: SolutionCritiqueItem[]
}>>([])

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
      error.value = e instanceof Error ? e.message : '方案草案提取失败，请检查输入说明。'
    } finally {
      pending.value = ''
      draft.value = ''
      void scrollToLatest()
    }
    return
  }
  if (skillId === 'KB03') {
    const q = customText || '运行 AIP Critic 评审当前全栈方案架构、连线合法性与场景工作台就绪度'
    if (!bp.blueprintId) {
      blueprintTurns.value.push({
        id: 'bp-' + Date.now(),
        question: q,
        badge: 'AIP Critic 提示',
        revision: bp.revision,
        answer: '当前尚未选择或保存方案草稿，请先载入参考方案或新建方案后再运行 AIP Critic 评审。',
      })
      draft.value = ''
      void scrollToLatest()
      return
    }
    pending.value = q
    try {
      const crit = await bp.runCritique()
      const actionable = crit.items.filter(i => i.severity !== 'pass')
      const summary = `方案「${crit.blueprint_name}」（r${crit.revision}）架构就绪度 ${crit.readiness_score}/100：阻断项 ${crit.blocking_count} 项、架构提示 ${crit.warning_count} 项、通过 ${crit.passed_count} 项（已部署活资源 ${crit.live_resource_count} 个，场景工作台状态：${crit.scene_view_status}）。${actionable.length ? actionable.map(i => `【${i.severity === 'blocking' ? '阻断' : '建议'}】${i.title}（${i.detail}）`).join('；') : '全栈契约已完备，可直接发布并打开可执行场景工作台。'}`
      blueprintTurns.value.push({
        id: 'bp-' + Date.now(),
        question: q,
        badge: 'AIP Critic 全栈架构评审',
        revision: crit.revision,
        answer: summary,
        critiqueItems: actionable,
      })
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'AIP Critic 架构评审失败，请刷新草稿后重试。'
    } finally {
      pending.value = ''
      draft.value = ''
      void scrollToLatest()
    }
    return
  }
  const q = customText || '检查当前蓝图还有哪些字段没接数据源、哪步缺复核门禁'
  if (!bp.blueprintId) {
    blueprintTurns.value.push({
      id: 'bp-' + Date.now(),
      question: q,
      badge: 'KB02 诊断提示',
      revision: bp.revision,
      answer: '当前尚未保存业务蓝图草稿，请先在冷启动页确认生成蓝图草稿后再运行 KB02 供数缺口诊断。',
    })
    draft.value = ''
    void scrollToLatest()
    return
  }
  pending.value = q
  try {
    const diag = await bp.runDiagnose()
    const summary = diag.data_gap_count === 0 && diag.governance_warnings === 0
      ? `蓝图「${diag.blueprint_name}」（r${diag.revision}）四源供数已全部对齐（0 缺口），已过滤 ${diag.filtered_tables_count} 张未消费物理表，可直接点击右上角「预检并发布」。`
      : `蓝图「${diag.blueprint_name}」（r${diag.revision}）检出 ${diag.data_gap_count} 项供数缺口（DataGap）${diag.governance_warnings ? `、${diag.governance_warnings} 项门禁提示` : ''}：${diag.items.map(i => `${i.stage_name || i.stage_id || ''}「${i.title}」（${i.detail}）`).join('；')}。点击下方按钮可直接高亮定位。`
    blueprintTurns.value.push({
      id: 'bp-' + Date.now(),
      question: q,
      badge: 'KB02 只读确定性诊断',
      revision: diag.revision,
      answer: summary,
      items: diag.items,
    })
  } catch (e) {
    error.value = e instanceof Error ? e.message : '蓝图供数诊断失败，请刷新草稿后重试。'
  } finally {
    pending.value = ''
    draft.value = ''
    void scrollToLatest()
  }
}
const graphState = computed(() => graph.value?.snapshot())
const skills = computed(() => graph.value?.skills ?? [])
const selectedKey = ref('')
const inputsEdited = ref(false)
const first = ref('')
const second = ref('')
const live = shallowRef<{ id: string; preview: GraphPreview }>()
const skillKey = (item: GraphSkill) => item.id + '/' + (item.preset || '')
const selectedSkill = computed(() => skills.value.find(item => skillKey(item) === selectedKey.value))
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
  } else if (p.selected.length === 1 && !(mode === 'expand' && p.objectSet)) {
    first.value = p.selected[0]!
  }
}, { flush: 'sync' })
let askingGraph = false
watch([graph, () => graph.value?.documentKey], () => {
  if (askingGraph) cancelAnswer()
  clearSkill()
  live.value = undefined
}, { flush: 'sync' })
watch([() => graphState.value?.canvasOnly, () => JSON.stringify(graphState.value?.canvas), () => graph.value?.blocked], () => {
  live.value = undefined
  if (askingGraph) cancelAnswer()
})
const longInput = computed(() => !selectedSkill.value && !!contextWindow.value && (!scene.value || useSceneModel.value) && !draftOnly.value)
const draftTooLong = computed(() => !longInput.value && draft.value.length > 2000)

function describe(item: CopilotContext) {
  if (item.kind === 'scene_view') {
    return item.record_id + ' · r' + item.revision + (item.perspective ? ' · ' + item.perspective : '')
  }
  const labels = { entity: '实体', relation: '关系', draft_entity: '草稿实体', draft_relation: '草稿关系' }
  return labels[item.kind] + ' ' + item.id
}

function sceneSourceText(kind?: string) {
  if (kind === 'tenant_instances') return '租户实例'
  if (kind === 'synthetic_seed') return '合成种子实例'
  return '合成示例'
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
  if (props.open && timeline.value) timeline.value.scrollTop = timeline.value.scrollHeight
}

function newChat() {
  clearSkill()
  live.value = undefined
  blueprintTurns.value = []
  pageTurns.value = []
  clearScene()
  modelName.value = defaultModel.value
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
  askingGraph = false
  controller.abort()
  controller = new AbortController()
  pending.value = ''
  useSceneModel.value = false
  composer.value?.focus()
}

function reset() {
  clearSkill()
  live.value = undefined
  blueprintTurns.value = []
  pageTurns.value = []
  clearScene()
  controller.abort()
  controller = new AbortController()
  history.value = []
  models.value = []
  modelName.value = ''
  conversation.value = undefined
  drafts.value = {}
  attached.value = false
  error.value = pending.value = ''
  ready.value = loading.value = false
}

function report(err: unknown) {
  if (scene.value && err instanceof CopilotError && ['view_changed', 'invalid_view', 'view_missing'].includes(err.code ?? '')) {
    discardScene()
    window.dispatchEvent(new CustomEvent('cognitive:view-invalidated'))
  }
  if (err instanceof CopilotError && (err.status === 401 || err.status === 403 || err.code === 'not_found')) reset()
  error.value = err instanceof CopilotError ? err.message : '助手服务暂时无法连接，请检查会话记录后重试。'
}

async function refresh(id?: string) {
  if (busy.value) return
  const { signal } = controller
  const restore = id ?? (ready.value ? currentId.value : undefined)
  loading.value = true
  history.value = []
  error.value = ''
  ready.value = false
  conversation.value = undefined
  attached.value = false
  try {
    const list = await copilotApi.list(signal)
    if (signal.aborted) return
    modelAvailable.value = list.model_available
    models.value = list.models ?? []
    defaultModel.value = list.model_name ?? ''
    if (!models.value.some(model => model.name === modelName.value)) modelName.value = defaultModel.value
    sceneModelAvailable.value = list.scene_model_available
    useSceneModel.value = false
    history.value = list.conversations ?? []
    const target = restore ?? history.value[0]?.id
    if (target && history.value.some(entry => entry.id === target)) {
      const detail = await copilotApi.detail(target, signal)
      if (signal.aborted) return
      conversation.value = detail
      const previous = lastModel(detail)
      if (previous && models.value.some(model => model.name === previous)) modelName.value = previous
    }
    ready.value = true
  } catch (err) {
    if (!signal.aborted) report(err)
  } finally {
    if (!signal.aborted) {
      loading.value = false
      void scrollToLatest()
    }
  }
}

async function ask(text: string, reference?: CopilotContext) {
  if (blueprint.value && !reference && text.trim()) {
    const clean = text.trim()
    if (/(所有表|全部表|全库).*导入|直接发布|自动发布|一键发布|自动绑表/.test(clean)) {
      blueprintTurns.value.push({
        id: 'bp-guard-' + Date.now(),
        question: clean,
        badge: '治理红线拦截',
        revision: blueprint.value.revision,
        answer: '拒绝自动全库导入与自动发布：平台采用「按业务蓝图实际消费字段按需认领」机制防止物理表膨胀，且金额/比率单位换算与生效本体切换须由数据工程师和发布负责人在「本体与供数投影」人工核对确认后执行。',
      })
      draft.value = ''
      void scrollToLatest()
      return
    }
    if (/(critic|评审|挑刺|连线合法|架构检查|偏离|drift|承载对象|工作台就绪)/i.test(clean)) {
      await triggerBlueprintSkill('KB03', clean)
      return
    }
    if (/(缺口|DataGap|没接|未接|数据源|供数|为什么不能发布|不能发布|门禁)/i.test(clean)) {
      await triggerBlueprintSkill('KB02', clean)
      return
    }
    if (/(拆成阶段|起草|生成蓝图|管理办法|作业指导书|人机分工)/.test(clean)) {
      await triggerBlueprintSkill('KB01', clean)
      return
    }
  }
  const page = reference ? undefined : graph.value
  const task = page ? selectedSkill.value : undefined
  if (page?.blocked || (!text.trim() && !task) || !canAsk.value) return
  if (!task && live.value?.preview.request.mode === 'paths' && /^(?:只看|仅看|显示)(?:最短|最短的)(?:路径)?[。？]?$/.test(text.trim())) {
    locate(0, true)
    draft.value = error.value = ''
    return
  }
  const match = !task && text.trim().match(/^(?:查看|高亮|展开|看)?(?:路径)?第?\s*(\d+)\s*条(?:路径)?(?:展开看看|看看)?[。？]?$/)
  if (match && live.value?.preview.request.mode === 'paths') {
    const index = Number(match[1]) - 1
    if (index >= 0 && live.value.preview.result.paths[index]) {
      locate(index)
      draft.value = error.value = ''
    } else error.value = '这次结果中没有这条路径。'
    return
  }
  if (text === draft.value && draftTooLong.value) return
  const { signal } = controller
  const oldId = currentId.value
  const graphRequest = page?.snapshot()
  const signature = JSON.stringify(graphRequest)
  if (task && graphRequest) {
    graphRequest.skill = task.id
    graphRequest.preset = task.preset
    if (inputsEdited.value || !text.trim()) {
      graphRequest.objects = task.mode === 'paths' ? [first.value, second.value] : first.value ? [first.value] : []
    }
  }
  askingGraph = !!page
  pending.value = text.trim() || (task?.mode === 'cycles' && !first.value ? '全部' : '') + task!.label
  error.value = ''
  void scrollToLatest()
  try {
    const withModel = reference?.kind === 'scene_view' && sceneModelAvailable.value && useSceneModel.value
    const localOnly = reference?.kind.startsWith('draft_') || (reference?.kind === 'scene_view' && !withModel)
    const reply = await copilotApi.send(pending.value, oldId, reference, signal, withModel, localOnly || task ? undefined : modelName.value, graphRequest)
    if (signal.aborted) return
    askingGraph = false
    const last = reply.turns.at(-1)
    const current = page && page === graph.value && !page.blocked && JSON.stringify(page.snapshot()) === signature
    if (current && reply.preview && last) {
      page.show(reply.preview)
      live.value = { id: last.id, preview: reply.preview }
      clearSkill()
    } else if (reply.preview) {
      error.value = '查询期间画布条件已变化，保留本次回答，未更新画布。'
    } else if (current && last?.skill?.status === 'complete') {
      clearSkill()
    } else if (current && last?.skill?.status === 'clarify' && last.skill.id) {
      if (!task) selectSkill(last.skill)
      if (last.skill.endpoints) {
        first.value = last.skill.endpoints[0] ?? ''
        second.value = last.skill.endpoints[1] ?? ''
        inputsEdited.value = true
      }
    }
    delete reply.preview
    if (draft.value.trim() === pending.value) delete drafts.value[oldId]
    else if (!oldId && draft.value) {
      drafts.value[reply.id] = draft.value
      delete drafts.value[oldId]
    }
    conversation.value = reply
    const { id, title, updated_at } = reply
    history.value = [{ id, title, updated_at }, ...history.value.filter(entry => entry.id !== id)]
    attached.value = false
  } catch (err) {
    if (!signal.aborted) report(err)
  } finally {
    if (!signal.aborted) {
      pending.value = ''
      askingGraph = false
      useSceneModel.value = false
      void scrollToLatest()
    }
  }
}

function clearScene() {
  useSceneModel.value = false
  scene.value = undefined
}

function discardScene() {
  if (!scene.value) return
  controller.abort()
  controller = new AbortController()
  pending.value = error.value = ''
  loading.value = false
  conversation.value = undefined
  clearScene()
  if (!ready.value && props.open) void refresh('')
}

const sceneRoutes = new Set(['CognitiveSceneViews', 'CognitiveSceneViewPublished'])

// Only identifiers cross the page boundary. The server resolves and checks
// the published revision and reconstructs the visible fields and evidence.
async function inspectView(event: Event) {
  if (!sceneRoutes.has(String(route.name || '')) || busy.value) return
  const detail = (event as CustomEvent).detail
  if (!detail?.viewId || !detail.base || !detail.recordId || !detail.revision) return
  const reference: CopilotContext = {
    kind: 'scene_view',
    id: detail.viewId,
    base: detail.base,
    revision: detail.revision,
    record_id: detail.recordId,
    ...(detail.perspective ? { perspective: String(detail.perspective) } : {})
  }
  scene.value = reference
  const signal = controller.signal
  emit('open')
  await refresh('')
  if (!signal.aborted && ready.value && scene.value?.id === reference.id && scene.value.record_id === reference.record_id) {
    await ask(detail.question, reference)
  }
}

onMounted(() => {
  window.addEventListener('cognitive:ask-view', inspectView)
  window.addEventListener('cognitive:clear-view', discardScene)
})
watch(context, () => { attached.value = false })
watch(() => props.open, async open => {
  if (!open) return
  void refresh()
  await nextTick()
  composer.value?.focus()
  void scrollToLatest()
}, { immediate: true })
onBeforeUnmount(() => {
  controller.abort()
  window.removeEventListener('cognitive:ask-view', inspectView)
  window.removeEventListener('cognitive:clear-view', discardScene)
})
</script>

<style lang="scss" scoped>
.copilot-shade {
  position: fixed;
  inset: 0;
  z-index: calc(var(--z-sticky, 1000) + 1);
  background: rgb(15 23 42 / 34%);
}

.copilot {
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
  line-height: 1.6;
  overflow-y: auto;
  overscroll-behavior: contain;

  &[aria-modal='true'] {
    top: 0;
    width: min(400px, 100vw);
    height: 100dvh;
  }

  header, .sessions, .submit, .error, .context {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  header {
    min-height: 52px;
    padding: 0 12px 0 16px;
    border-bottom: 1px solid var(--line);
    font-size: 15px;
  }

  button, select, .compose {
    border-radius: 8px;
    border: 1px solid var(--line);
    background: var(--panel);
    color: var(--ink);
  }
  button, select {
    min-width: 0;
    padding: 7px 10px;
    cursor: pointer;
    font: inherit;
  }
  button:disabled, select:disabled { cursor: default; opacity: .6; }
  button:enabled:hover { color: var(--source); border-color: var(--source); }
  button:focus-visible, select:focus-visible, .compose:focus-within {
    outline: 2px solid var(--source);
    outline-offset: 1px;
  }
  .close { border-color: transparent; display: grid; padding: 7px; }
  .sessions { padding: 12px 14px; border-bottom: 1px solid var(--line); }
  select { flex: 1; text-overflow: ellipsis; }
  small, .availability, .note { color: var(--muted); font-size: 12px; }
  .waiting { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .waiting button { font-size: 12px; padding: 3px 8px; }
  .question summary { cursor: pointer; }

  .timeline {
    min-height: 100px;
    flex: 1;
    overflow-y: auto;
    overflow-wrap: anywhere;
    padding: 18px 16px;
    overscroll-behavior: contain;
  }
  .welcome { display: grid; gap: 10px; }
  .welcome h3 { margin: 0; font-size: 15px; }
  .welcome button { text-align: left; color: var(--source); }
  .welcome .page-welcome-skill {
    display: grid;
    gap: 3px;
    padding: 9px 11px;
  }
  .welcome .page-welcome-skill strong {
    font-size: 12.5px;
    font-weight: 620;
    color: var(--source);
  }
  .welcome .page-welcome-skill small {
    font-size: 11.5px;
    line-height: 1.45;
  }
  .page-skill-strip {
    padding: 6px 9px;
    border-radius: 8px;
    border: 1px solid var(--line);
    background: var(--line-soft);
    margin-bottom: 8px;
  }
  .page-ctx-name {
    font-size: 11.5px;
    font-weight: 600;
    color: var(--ink);
  }
  .page-skill-pills {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 5px;
  }
  .page-turn-metrics {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(110px, 1fr));
    gap: 6px;
    margin: 7px 0 8px;
  }
  .pt-metric {
    padding: 6px 8px;
    border-radius: 7px;
    border: 1px solid var(--line);
    background: var(--line-soft);
    display: grid;
    gap: 2px;
  }
  .pt-metric span {
    font-size: 11px;
    color: var(--muted);
  }
  .pt-metric strong {
    font-size: 12px;
    font-weight: 640;
    color: var(--ink);
    font-variant-numeric: tabular-nums;
  }
  .page-jump-btn {
    display: inline-flex;
    align-items: center;
    padding: 4px 8px;
    border-radius: 7px;
    border: 1px solid var(--line);
    background: var(--panel);
    color: var(--source);
    font-size: 12px;
    text-decoration: none;
  }
  .page-jump-btn:hover {
    border-color: var(--source);
  }
  article + article { margin-top: 22px; }
  p { margin: 0; white-space: pre-wrap; }
  .question {
    margin: 0 0 10px auto;
    padding: 9px 12px;
    background: var(--accent-soft);
    max-width: 90%;
    width: fit-content;
    border-radius: 12px 12px 2px 12px;
  }
  .answer { margin-top: 4px; line-height: 1.75; }
  .report {
    padding-top: 6px;
    font-size: 14px;
    h3 { margin: 6px 0 8px; font-size: 16px; font-weight: 600; }
    ul { margin: 0; padding-left: 18px; }
    li + li { margin-top: 6px; }
    li::marker { color: var(--source); }
    details { margin: 14px 0; border-block: 1px solid var(--line); font-size: 13px; }
    summary { cursor: pointer; padding-block: 10px; color: var(--source); font-weight: 500; }
    dl, dd { margin: 0; }
    dl div { display: grid; grid-template-columns: 38% 1fr; gap: 8px; padding-block: 8px; border-top: 1px solid var(--line); }
    dt { color: var(--muted); }
    dd { font-variant-numeric: tabular-nums; }
    dd small { display: block; }
  }
  .error { padding: 12px 14px 0; color: var(--danger); font-size: 12px; overflow-wrap: anywhere; }
  .error button, .context button { flex-shrink: 0; padding: 5px 8px; }

  form { padding: 12px 14px max(14px, env(safe-area-inset-bottom)); }
  .context { margin-bottom: 10px; font-size: 12px; }
  .scope-note { color: var(--muted); font-size: 12px; margin-bottom: 8px; }
  .model-choice { display: flex; align-items: flex-start; gap: 6px; cursor: pointer; }
  .context label { overflow-wrap: anywhere; cursor: pointer; }
  input { vertical-align: middle; accent-color: var(--graph); }
  .compose { padding: 10px; }
  .skill-context, .graph-actions { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
  .skill-context { justify-content: space-between; color: var(--muted); margin-bottom: 6px; font-size: 12px; }
  .skill-context button, .graph-actions button { font-size: 12px; color: var(--source); padding: 3px 6px; }
  .skill-params { position: relative; display: grid; gap: 5px; padding-bottom: 9px; margin-bottom: 8px; border-bottom: 1px solid var(--line); }
  .skill-params:has(.swap) { padding-right: 30px; }
  .swap { position: absolute; top: 15px; right: 0; padding: 4px; }
  .skill-choice { flex: 0 1 110px; padding: 6px 3px; color: var(--source); background: var(--accent-soft); border-color: transparent; font-size: 13px; }
  .graph-report .conditions { font-size: 12px; margin: 5px 0 7px; color: var(--source); }
  .graph-actions { margin-top: 8px; }
  .skill-choice + .availability { flex: 1; }
  textarea {
    width: 100%;
    display: block;
    box-sizing: border-box;
    padding: 0;
    margin-bottom: 8px;
    resize: none;
    border: 0;
    outline: 0;
    background: transparent;
    color: inherit;
    font: inherit;
  }
  textarea::placeholder { color: var(--muted); }
  .availability { min-width: 0; overflow-wrap: anywhere; }
  .availability select {
    max-width: 100%;
    box-sizing: border-box;
    padding: 6px;
    border-color: transparent;
    background: var(--line-soft);
    color: var(--ink);
    font-size: 13px;
  }
  .availability select:enabled:hover { border-color: var(--source); }
  .compose-hints { display: flex; justify-content: space-between; flex-wrap: wrap; gap: 2px 8px; margin-top: 6px; }
  .send, .send:enabled:hover {
    flex: none;
    margin-left: auto;
    padding: 6px 13px;
    background: #1d4ed8;
    border-color: #1d4ed8;
    color: #fff;
  }
  .send:enabled:hover { background: #1e40af; }
}

@media (max-width: 600px) {
  .copilot textarea { font-size: 16px; }
}
</style>
