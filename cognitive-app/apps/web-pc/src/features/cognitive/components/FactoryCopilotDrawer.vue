<template>
  <div v-if="open" class="copilot-layer">
    <button class="copilot-backdrop" type="button" aria-label="关闭 AI 设计助手" @click="emit('close')" />
    <aside class="copilot-drawer" aria-label="AI 设计助手">
      <header class="copilot-head">
        <div>
          <span class="copilot-kicker">BUILDER COPILOT</span>
          <h2>AI 设计助手</h2>
          <p>{{ workspaceName || '当前工程' }} · 只生成草稿提案</p>
        </div>
        <button class="copilot-close" type="button" aria-label="关闭" @click="emit('close')">×</button>
      </header>

      <div ref="bodyEl" class="copilot-body">
        <div v-if="!messages.length" class="copilot-empty">
          <span class="copilot-orb">✦</span>
          <strong>从一个问题开始</strong>
          <p>可以让我解释候选、补充约束、分析材料，或准备下一轮语义构建。</p>
        </div>
        <article v-for="message in messages" :key="message.id" :class="['copilot-message', message.role]">
          <span class="copilot-speaker">{{ message.role === 'user' ? '你' : 'AI' }}</span>
          <div class="copilot-message-content">
            <p>{{ message.text }}</p>
            <div v-if="message.nextActions?.length" class="copilot-cards">
              <span v-for="action in message.nextActions.slice(0, 3)" :key="action" class="copilot-card">
                <b>{{ action }}</b>
                <small>下一步</small>
              </span>
            </div>
            <small v-if="message.evidenceRefs?.length" class="copilot-evidence">依据 {{ message.evidenceRefs.length }} 条来源证据</small>
          </div>
        </article>
        <div v-if="busy" class="copilot-typing"><i />正在读取项目上下文…</div>
      </div>

      <div class="copilot-quick-actions">
        <button type="button" @click="sendQuick('解释当前候选变更的业务影响')">解释影响</button>
        <button type="button" @click="sendQuick('检查当前设计还缺少哪些证据')">检查证据</button>
        <button type="button" @click="sendQuick('给出下一步最小构建任务')">下一步</button>
      </div>

      <form class="copilot-composer" @submit.prevent="sendMessage">
        <textarea
          v-model="draft"
          rows="2"
          :disabled="busy"
          placeholder="描述问题、补充约束，或询问当前变更…"
          @keydown.enter.exact.prevent="sendMessage" />
        <button type="submit" :disabled="busy || !draft.trim()" aria-label="发送">
          <span v-if="busy" class="copilot-spinner" />
          <span v-else>↑</span>
        </button>
      </form>
      <footer class="copilot-foot">对话只生成提案，不会直接修改已发布定义。</footer>
    </aside>
  </div>
</template>

<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { listFactoryWorkspaceCopilotTurns, postFactoryWorkspaceCopilotMessage } from '../api/factoryWorkspace.api'
import { BackendStateEnum } from '../types'

const props = withDefaults(defineProps<{
  open: boolean
  workspaceId?: string
  workspaceName?: string
  goal?: string
  materials?: string[]
}>(), {
  workspaceId: '',
  workspaceName: '',
  goal: '',
  materials: () => []
})

const emit = defineEmits<{
  (event: 'close'): void
}>()

interface CopilotMessage {
  id: string
  role: 'user' | 'assistant'
  text: string
  nextActions?: string[]
  evidenceRefs?: string[]
}

const draft = ref('')
const busy = ref(false)
const messages = ref<CopilotMessage[]>([])
const bodyEl = ref<HTMLElement | null>(null)
let sequence = 0

watch(() => props.open, (open) => {
  if (open && !messages.value.length) {
    void restoreTurns()
  }
})

async function restoreTurns() {
  if (!props.workspaceId) return
  const result = await listFactoryWorkspaceCopilotTurns(props.workspaceId)
  if (result.state === BackendStateEnum.Ready && result.data?.length) {
    messages.value = result.data.flatMap((turn) => [
      { id: `${turn.id}-user`, role: 'user' as const, text: turn.message },
      { id: `${turn.id}-assistant`, role: 'assistant' as const, text: turn.response, evidenceRefs: turn.evidence_refs, nextActions: turn.next_actions }
    ])
    scrollToBottom()
    return
  }
  messages.value.push({
    id: `copilot-${sequence++}`,
    role: 'assistant',
    text: props.goal?.trim()
      ? `我已进入“${props.goal.trim().slice(0, 48)}”的设计上下文。你可以让我解释候选、检查证据或继续拆解任务。`
      : '我会围绕当前项目的材料、语义定义和评测结果协助构建。先告诉我这次要解决什么业务问题。'
  })
}

function scrollToBottom() {
  void nextTick(() => {
    if (bodyEl.value) bodyEl.value.scrollTop = bodyEl.value.scrollHeight
  })
}

async function sendQuick(text: string) {
  draft.value = text
  await sendMessage()
}

async function sendMessage() {
  const text = draft.value.trim()
  if (!text || busy.value) return
  if (!props.workspaceId) {
    messages.value.push({ id: `copilot-${sequence++}`, role: 'assistant', text: '请先选择或创建一个项目工作区，再开始设计对话。' })
    draft.value = ''
    scrollToBottom()
    return
  }

  messages.value.push({ id: `copilot-${sequence++}`, role: 'user', text })
  draft.value = ''
  busy.value = true
  scrollToBottom()

  try {
    const result = await postFactoryWorkspaceCopilotMessage(props.workspaceId, {
      message: text,
      goal: props.goal,
      materials: props.materials
    })
    if (result.state !== BackendStateEnum.Ready || !result.data) {
      messages.value.push({ id: `copilot-${sequence++}`, role: 'assistant', text: result.message || '本次对话没有得到可用响应。' })
      return
    }
    messages.value.push({
      id: `copilot-${sequence++}`,
      role: 'assistant',
      text: result.data.message || '我已经记录这条约束，可以继续补充目标或材料。',
      nextActions: result.data.next_actions,
      evidenceRefs: result.data.evidence_refs
    })
  } catch (error) {
    messages.value.push({ id: `copilot-${sequence++}`, role: 'assistant', text: error instanceof Error ? error.message : '网络暂时不可用。' })
  } finally {
    busy.value = false
    scrollToBottom()
  }
}
</script>

<style scoped>
.copilot-layer { position: fixed; inset: 0; z-index: 45; pointer-events: none; }
.copilot-backdrop { position: absolute; inset: 0; width: 100%; height: 100%; border: 0; background: rgba(42, 32, 25, .16); pointer-events: auto; }
.copilot-drawer { position: absolute; top: 0; right: 0; display: flex; flex-direction: column; width: min(410px, 94vw); height: 100%; border-left: 1px solid #dfd3c8; background: #FFFFFF; box-shadow: -18px 0 42px rgba(55, 39, 27, .14); pointer-events: auto; }
.copilot-head { display: flex; justify-content: space-between; gap: 14px; padding: 23px 22px 17px; border-bottom: 1px solid #F3F4F6; background: linear-gradient(140deg, #FFFFFF, #f8f1e9); }
.copilot-kicker { color: #9b6847; font-size: 9px; font-weight: 850; letter-spacing: .14em; }
.copilot-head h2 { margin: 7px 0 3px; color: #111827; font-family: system-ui, sans-serif; font-size: 22px; }
.copilot-head p { margin: 0; overflow: hidden; color: #94877d; font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
.copilot-close { width: 28px; height: 28px; border: 1px solid #e4d8ce; border-radius: 6px; background: #fff; color: #877b72; font-size: 19px; cursor: pointer; }
.copilot-body { flex: 1; overflow: auto; padding: 18px 18px 10px; }
.copilot-empty { padding: 46px 20px 28px; color: #988d84; text-align: center; }
.copilot-orb { display: grid; place-items: center; width: 40px; height: 40px; margin: 0 auto 12px; border: 1px solid #d9c3ad; border-radius: 50%; background: #f7ece0; color: #986444; font-size: 19px; }
.copilot-empty strong { display: block; color: #403831; font-family: system-ui, sans-serif; font-size: 16px; }
.copilot-empty p { margin: 8px auto 0; max-width: 240px; font-size: 11px; line-height: 1.6; }
.copilot-message { display: flex; align-items: flex-start; gap: 8px; margin-bottom: 13px; }
.copilot-message.user { flex-direction: row-reverse; }
.copilot-speaker { display: grid; place-items: center; flex: 0 0 23px; width: 23px; height: 23px; border-radius: 50%; background: #eee7e0; color: #8d7a6c; font-size: 9px; font-weight: 850; }
.copilot-message.assistant .copilot-speaker { background: #e4eee7; color: #16A34A; }
.copilot-message-content { max-width: 82%; padding: 10px 11px; border: 1px solid #e9dfd6; border-radius: 8px; background: #fff; }
.copilot-message.user .copilot-message-content { border-color: #ead8c7; background: #fbf1e7; }
.copilot-message-content p { margin: 0; color: #554b44; font-size: 11px; line-height: 1.6; white-space: pre-wrap; }
.copilot-cards { display: flex; flex-direction: column; gap: 5px; margin-top: 9px; padding-top: 8px; border-top: 1px solid #F3F4F6; }
.copilot-card { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding: 6px 7px; border-radius: 4px; background: #f7f2ed; }
.copilot-card b { overflow: hidden; color: #5d4939; font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.copilot-card small { color: #a28b7a; font-size: 8px; }
.copilot-more { color: #9d8c80; font-size: 9px; }
.copilot-typing { display: flex; align-items: center; gap: 6px; color: #9b8e84; font-size: 10px; }
.copilot-typing i { width: 6px; height: 6px; border-radius: 50%; background: #9b6847; animation: pulse 1s ease-in-out infinite; }
.copilot-quick-actions { display: flex; gap: 6px; padding: 9px 18px; border-top: 1px solid #F3F4F6; overflow-x: auto; }
.copilot-quick-actions button { flex: 0 0 auto; padding: 6px 8px; border: 1px solid #e2d5c9; border-radius: 5px; background: #fff; color: #796657; font-size: 9px; cursor: pointer; }
.copilot-quick-actions button:hover { border-color: #b88a69; color: #8d593a; }
.copilot-composer { display: flex; gap: 8px; padding: 10px 18px 6px; border-top: 1px solid #F3F4F6; }
.copilot-composer textarea { min-height: 42px; flex: 1; resize: none; padding: 9px; border: 1px solid #dfd3c8; border-radius: 6px; outline: 0; background: #fff; color: #403831; font: 11px/1.5 inherit; }
.copilot-composer textarea:focus { border-color: #b88a69; box-shadow: 0 0 0 2px rgba(184, 138, 105, .12); }
.copilot-composer button { align-self: flex-end; width: 32px; height: 32px; border: 0; border-radius: 6px; background: #6a4b38; color: #fff; font-size: 17px; cursor: pointer; }
.copilot-composer button:disabled { opacity: .4; cursor: default; }
.copilot-spinner { display: inline-block; width: 10px; height: 10px; border: 1px solid rgba(255,255,255,.45); border-top-color: #fff; border-radius: 50%; animation: spin .7s linear infinite; }
.copilot-foot { padding: 8px 18px 13px; color: #aa9c91; font-size: 9px; text-align: center; }
@keyframes spin { to { transform: rotate(360deg); } }
@keyframes pulse { 50% { opacity: .35; transform: scale(.75); } }
</style>
