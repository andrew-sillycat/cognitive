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
      <button type="button" :disabled="busy || !currentId" @click="newChat">＋ 新对话</button>
    </div>

    <div v-if="ready" class="availability">
      {{ scene ? 'AIP · 已发布视图核对 · 本地规则' : modelAvailable ? '模型已配置 · 仅提供建议' : '模型未启用 · 可查询本体和操作帮助' }}
    </div>
    <div ref="timeline" class="timeline" role="log" aria-label="对话记录" aria-live="polite">
      <p v-if="loading" class="note">正在读取我的会话…</p>
      <div v-else-if="ready && !conversation && !pending" class="welcome">
        <h3>想了解哪些本体定义？</h3>
        <p class="note">可以查询本体概况，也可以引用选中的定义。切换页面后，对话会保留。</p>
        <button type="button" @click="ask('生效本体有哪些实体和关系？')">生效本体有哪些实体和关系？</button>
        <button type="button" @click="ask('如何管理本体？')">如何管理本体？</button>
      </div>
      <article v-for="turn in conversation?.turns" :key="turn.id">
        <p class="question">{{ turn.message }}</p>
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
            <h3>模型解读 <small>供参考</small></h3>
            <p class="answer">{{ turn.scene.explanation }}</p>
          </template>
        </section>
        <template v-else>
          <small>
            {{ sources[turn.source] }}
            <template v-if="turn.context"> · {{ describe(turn.context) }}</template>
            <template v-if="turn.source === 'model' && turn.version"> · {{ turn.domain }} {{ turn.version }}</template>
          </small>
          <p class="answer">{{ turn.answer }}</p>
        </template>
      </article>
      <article v-if="pending">
        <p class="question">{{ pending }}</p>
        <p class="note">正在查询…</p>
      </article>
    </div>

    <div v-if="error" class="error" role="alert">
      <span>{{ error }}</span>
      <button type="button" :disabled="busy" @click="refresh()">刷新会话</button>
    </div>

    <form @submit.prevent="ask(draft, attached || scene ? context : undefined)">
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
      <p v-if="attached && context?.kind.startsWith('draft_')" class="scope-note">助手读取服务端最新保存的共享草稿，可能比当前页面更新。问题和草稿都不会发送给模型。</p>
      <label v-if="scene && sceneModelAvailable" class="scope-note model-choice">
        <input v-model="useSceneModel" type="checkbox" :disabled="busy" />
        本轮将问题及当前已发布字段、证据和核对提示交给模型解读
      </label>
      <div class="compose">
        <textarea
          ref="composer"
          v-model="draft"
          aria-label="向全局助手提问"
          :placeholder="scene ? '核对当前记录的字段和证据…' : '输入问题…'"
          maxlength="2000"
          rows="3"
          :readonly="busy"
          @keydown.enter="onEnter" />
        <div class="submit">
          <small>Enter 发送 · Shift + Enter 换行</small>
          <button class="send" type="submit" :disabled="!canAsk || !draft.trim()">{{ scene ? useSceneModel ? '模型解读' : '本地核对' : '发送' }}</button>
        </div>
      </div>
    </form>
  </aside>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { copilotApi, CopilotError, type CopilotContext, type CopilotConversation, type CopilotSummary } from '../api/copilot.api'
import { draftSelectionKey } from '../composables/draftSelection'
import { workspaceQuery } from '../composables/workspaceQuery'

const props = defineProps<{ open: boolean; modal: boolean }>()
const emit = defineEmits<{ close: []; open: [] }>()
const route = useRoute()
const sources = { ontology: '本体定义', help: '操作帮助', model: '模型回答', scene: 'AIP 视图核对' }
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
  clearScene()
  conversation.value = undefined
  error.value = ''
  attached.value = false
  composer.value?.focus()
}

function selectHistory(event: Event) {
  clearScene()
  const id = (event.target as HTMLSelectElement).value
  if (id) void refresh(id)
  else newChat()
}

let controller = new AbortController()

function reset() {
  clearScene()
  controller.abort()
  controller = new AbortController()
  history.value = []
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
    sceneModelAvailable.value = list.scene_model_available
    useSceneModel.value = false
    history.value = list.conversations ?? []
    const target = restore ?? history.value[0]?.id
    if (target && history.value.some(entry => entry.id === target)) {
      const detail = await copilotApi.detail(target, signal)
      if (signal.aborted) return
      conversation.value = detail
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
  if (!text.trim() || !canAsk.value) return
  const { signal } = controller
  const oldId = currentId.value
  pending.value = text.trim()
  error.value = ''
  void scrollToLatest()
  try {
    const withModel = reference?.kind === 'scene_view' && sceneModelAvailable.value && useSceneModel.value
    useSceneModel.value = false
    const reply = await copilotApi.send(pending.value, oldId, reference, signal, withModel)
    if (signal.aborted) return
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
  .sessions { padding: 12px 14px 8px; }
  select { flex: 1; text-overflow: ellipsis; }
  small, .availability, .note { color: var(--muted); font-size: 12px; }
  .availability { padding: 0 16px 10px; border-bottom: 1px solid var(--line); }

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
  .submit small { font-size: 12px; }
  .send, .send:enabled:hover {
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
