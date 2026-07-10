<template>
  <section class="delivery-room">
    <header class="topbar">
      <div class="title-wrap">
        <h1>{{ t('cognitive.deliveryRoom.title') }}</h1>
        <div class="subtitle">{{ t('cognitive.deliveryRoom.subtitle') }}</div>
      </div>
      <div class="top-actions">
        <button class="btn" @click="showToast(t('cognitive.deliveryRoom.uploadMaterial'))">{{ t('cognitive.deliveryRoom.uploadMaterial') }}</button>
        <button class="btn primary" @click="switchMode('chat')">{{ t('cognitive.deliveryRoom.cognitiveChat') }}</button>
      </div>
    </header>

    <section class="workspace">
      <aside class="panel case-list">
        <div class="panel-heading">
          <div>
            <div class="kicker">{{ t('cognitive.deliveryRoom.entryKicker') }}</div>
            <strong>{{ t('cognitive.deliveryRoom.title') }}</strong>
          </div>
        </div>
        <div :class="['case-card', { active: currentMode === 'chat' }]" style="border-left:4px solid var(--dr-green)" @click="switchMode('chat')">
          <div class="case-title">💬 {{ t('cognitive.deliveryRoom.chatCardTitle') }}</div>
          <div class="case-meta">{{ t('cognitive.deliveryRoom.chatCardDesc') }}</div>
        </div>
        <div class="list-divider">{{ t('cognitive.deliveryRoom.publishedApps') }}</div>
        <div :class="['case-card', { active: currentMode === 'app' }]" @click="switchMode('app')">
          <div class="case-title">📄 {{ t('cognitive.deliveryRoom.drafting') }}</div>
          <div class="case-meta">{{ draftNote }}</div>
          <span class="badge">{{ t('cognitive.deliveryRoom.pendingAction') }}</span>
        </div>
      </aside>

      <section v-show="currentMode === 'chat'" class="panel main-panel">
        <div class="case-head" style="padding-bottom:14px">
          <div class="case-head-row">
            <div>
              <div class="kicker">{{ t('cognitive.deliveryRoom.chatCardTitle') }}</div>
              <div class="case-name">{{ t('cognitive.deliveryRoom.chatName') }}</div>
              <div class="case-note">{{ t('cognitive.deliveryRoom.chatNote') }}</div>
            </div>
          </div>
        </div>
        <div ref="chatBodyEl" class="chat-body">
          <div class="rec-group">
            <div class="rec-group-label">⚡ {{ t('cognitive.deliveryRoom.needAttention') }}</div>
            <div class="rec-item danger" @click="sendChat('2026年度城市更新整改有哪些公文待处理？')"><span class="ri-icon">⚠</span><span class="ri-text">2026年度整改专项 — 有公文待分配处理</span><span class="ri-meta">今日</span></div>
            <div class="rec-item warn" style="margin-top:6px" @click="sendChat('本周拟办草稿生成了几份？')"><span class="ri-icon">📊</span><span class="ri-text">本周已生成拟办草稿 3 份，待确认出文</span><span class="ri-meta">今日</span></div>
          </div>
          <div class="rec-group">
            <div class="rec-group-label">💡 {{ t('cognitive.deliveryRoom.tryAskTitle') }}</div>
            <div class="rec-item" @click="sendChat('整改督查专项有哪些文件目录规则？')"><span class="ri-icon">🔍</span><span class="ri-text">整改督查专项有哪些文件目录规则？</span><span class="ri-meta">{{ t('cognitive.deliveryRoom.queryTag') }}</span></div>
            <div class="rec-item" style="margin-top:6px" @click="sendChat('公文拟办的处理流程是什么？')"><span class="ri-icon">🧠</span><span class="ri-text">公文拟办的处理流程是什么？</span><span class="ri-meta">{{ t('cognitive.deliveryRoom.analyzeTag') }}</span></div>
            <div class="rec-item" style="margin-top:6px" @click="sendChat('帮我开始一份新的公文拟办')"><span class="ri-icon">⚡</span><span class="ri-text">帮我开始一份新的公文拟办</span><span class="ri-meta">{{ t('cognitive.deliveryRoom.actionTag') }}</span></div>
          </div>
          <div class="chat-messages">
            <div v-for="msg in chatMessages" :key="msg.id" :class="['msg', msg.role]">
              <div class="msg-bubble">
                <div>{{ msg.text }}</div>
                <div v-if="msg.card" class="result-card">
                  <div v-for="(row, ri) in msg.card" :key="ri" class="result-row">
                    <span v-if="row.status" class="rr-status">{{ row.status }}</span>
                    <span class="rr-name">{{ row.name }}</span>
                    <span :class="['rr-meta', { 'rr-meta--warn': row.warn }]">{{ row.meta }}</span>
                  </div>
                </div>
                <div v-if="msg.actions" class="msg-actions">
                  <span
                    v-for="(act, ai) in msg.actions"
                    :key="ai"
                    :class="['msg-action', { primary: ai === 0 }]"
                    @click="onChatAction(act)">{{ act }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="chat-input-bar">
          <div class="input-wrap">
            <input v-model="chatInput" type="text" :placeholder="t('cognitive.deliveryRoom.chatInputPlaceholder')" @keydown.enter="sendChat()">
          </div>
          <button class="send-btn" @click="sendChat()">↑</button>
        </div>
      </section>

      <section v-show="currentMode === 'app'" class="panel main-panel">
        <div class="case-head">
          <div class="case-head-row">
            <div>
              <div class="kicker">{{ t('cognitive.deliveryRoom.drafting') }}</div>
              <div class="case-name">{{ t('cognitive.deliveryRoom.drafting') }}</div>
              <div class="case-note">{{ draftNote }}</div>
            </div>
          </div>
          <div class="progress">
            <div v-for="i in 5" :key="i" :class="['step', stepClass(i - 1)]"></div>
          </div>
          <div class="stage-labels">
            <span>收到需求</span><span>选目录</span><span>上传文件</span><span>生成草稿</span><span>确认输出</span>
          </div>
        </div>
        <div class="case-body">
          <section class="section-card">
            <div class="section-title"><h2>1. {{ t('cognitive.deliveryRoom.selectDir') }}</h2><span>{{ selectedDir ? t('cognitive.deliveryRoom.selected') + '：' + selectedDir.label : t('cognitive.deliveryRoom.notSelected') }}</span></div>
            <div class="dir-tree">
              <div v-for="cat in dirTree" :key="cat.id" class="dir-cat">
                <div class="dir-cat-label" @click="toggleDir(cat.id)">
                  {{ cat.icon }} {{ cat.label }}
                  <span class="dir-arrow">{{ expandedDirs.includes(cat.id) ? '▼' : '▶' }}</span>
                </div>
                <div v-show="expandedDirs.includes(cat.id)" class="dir-children">
                  <div
                    v-for="sub in cat.children"
                    :key="sub.id"
                    :class="['dir-item', { selected: selectedDir && selectedDir.id === sub.id }]"
                    @click="selectDir(sub.id)">
                    {{ sub.icon }} {{ sub.label }}
                    <span v-if="selectedDir && selectedDir.id === sub.id" class="dir-check">✓</span>
                  </div>
                </div>
              </div>
            </div>
          </section>

          <section class="section-card">
            <div class="section-title"><h2>2. {{ t('cognitive.deliveryRoom.docContent') }}</h2><span>{{ docContent ? docContent.from : t('cognitive.deliveryRoom.waitingUpload') }}</span></div>
            <div v-if="selectedDir" class="upload-zone">
              <div class="upload-copy"><strong>{{ t('cognitive.deliveryRoom.selectOrMockUpload') }}</strong>已选目录：{{ selectedDir.label }}，规则：{{ selectedDir.rule }}</div>
              <div class="mock-doc-btns">
                <button v-for="(d, i) in mockDocs" :key="i" class="btn doc-btn" @click="selectDoc(i)">{{ d.name.slice(0, 18) }}…</button>
              </div>
            </div>
            <div v-else class="empty-state">请先选择左侧文件目录，系统会根据目录规则处理这批公文。</div>
            <div v-if="docContent" class="file-row" style="margin-top:8px"><b>{{ docContent.name }}</b><span>来自：{{ docContent.from }}・{{ docContent.date }}</span></div>
            <div v-if="docContent" class="doc-summary"><div class="u-label">{{ t('cognitive.deliveryRoom.docSummary') }}</div><p>{{ docContent.summary }}</p></div>
          </section>

          <section ref="draftSectionEl" class="section-card">
            <div class="section-title"><h2>3. {{ t('cognitive.deliveryRoom.draftTitle') }}</h2><span>{{ draftOutput ? t('cognitive.deliveryRoom.draftGenerated') : t('cognitive.deliveryRoom.draftPending') }}</span></div>
            <div v-if="draftOutput" class="draft-output">
              <div class="draft-header">
                <div><div class="kicker">{{ t('cognitive.deliveryRoom.draftTitle') }}</div><div class="draft-doc-name">{{ docContent?.name }}</div></div>
                <div class="draft-actions">
                  <button class="mini confirm" @click="confirmDraft">{{ t('cognitive.deliveryRoom.confirmOutput') }}</button>
                  <button class="mini edit" @click="editDraft">{{ t('cognitive.deliveryRoom.editDraft') }}</button>
                </div>
              </div>
              <div v-if="!draftEditing" class="draft-body" v-html="draftOutput"></div>
              <textarea v-else v-model="draftEditText" class="draft-edit"></textarea>
              <div v-if="draftEditing" class="draft-edit-actions">
                <button class="mini confirm" @click="saveDraftEdit">{{ t('cognitive.deliveryRoom.saveEdit') }}</button>
                <button class="mini" @click="cancelDraftEdit">{{ t('cognitive.deliveryRoom.cancelEdit') }}</button>
              </div>
            </div>
            <div v-else-if="docContent" class="empty-state">公文已加载。点击“生成拟办草稿”，系统会根据文件目录规则生成处理意见。</div>
            <div v-else class="empty-state">选择文件目录并上传公文后，系统自动生成拟办意见草稿。</div>
            <button v-if="docContent && !draftOutput" class="btn primary" style="margin-top:12px" @click="generateDraft">{{ t('cognitive.deliveryRoom.generateDraft') }}</button>
          </section>

          <section class="section-card">
            <div class="section-title"><h2>4. {{ t('cognitive.deliveryRoom.outputLog') }}</h2><span>{{ outputLog.length ? outputLog.length + '条' : '暂无' }}</span></div>
            <div v-for="(log, li) in outputLog" :key="li" class="file-row"><b>{{ log.title }}</b><span>{{ log.time }}・{{ log.action }}</span></div>
            <div v-if="!outputLog.length" class="empty-state">{{ t('cognitive.deliveryRoom.outputLogEmpty') }}</div>
          </section>
        </div>
      </section>

      <aside v-show="currentMode === 'chat'" class="panel side-panel">
        <div class="next-card">
          <h3>{{ t('cognitive.deliveryRoom.chatNextTitle') }}</h3>
          <p>{{ t('cognitive.deliveryRoom.chatNextDesc') }}</p>
          <button class="btn gold" @click="switchMode('app')">{{ t('cognitive.deliveryRoom.openDrafting') }}</button>
        </div>
        <div class="plain-card">
          <h3>{{ t('cognitive.deliveryRoom.chatModeTitle') }}</h3>
          <div class="mode-list">
            <div class="mode-row"><span>🔍</span><span>{{ t('cognitive.deliveryRoom.modeQuery') }}</span></div>
            <div class="mode-row"><span>🧠</span><span>{{ t('cognitive.deliveryRoom.modeAnalyze') }}</span></div>
            <div class="mode-row"><span>⚡</span><span>{{ t('cognitive.deliveryRoom.modeAction') }}</span></div>
          </div>
        </div>
        <div class="plain-card">
          <h3>{{ t('cognitive.deliveryRoom.publishedApps') }}</h3>
          <div class="published-entry" @click="switchMode('app')">
            <div class="pe-title">📄 {{ t('cognitive.deliveryRoom.drafting') }}</div>
            <div class="pe-sub">选目录 → 上传 → 生成草稿</div>
          </div>
        </div>
      </aside>

      <aside v-show="currentMode === 'app'" class="panel side-panel">
        <div class="next-card">
          <h3>{{ t('cognitive.deliveryRoom.appNextTitle') }}</h3>
          <p>{{ nextText }}</p>
          <button class="btn gold" @click="showToast('已提醒你补充：合同到期日期、客户等级说明')">{{ t('cognitive.deliveryRoom.viewMissingMaterial') }}</button>
        </div>
        <div class="plain-card">
          <h3>{{ t('cognitive.deliveryRoom.deliveryProgress') }}</h3>
          <div class="timeline">
            <div v-for="(label, ti) in timeline" :key="ti" class="t-item">
              <span :class="['dot', timelineDotClass(ti)]"></span>
              <div><b>{{ label }}</b><span>{{ ti === 0 ? t('cognitive.deliveryRoom.drafting') : '' }}</span></div>
            </div>
          </div>
        </div>
        <div class="plain-card">
          <h3>{{ t('cognitive.deliveryRoom.backToChatTitle') }}</h3>
          <button class="btn back-btn" @click="switchMode('chat')">{{ t('cognitive.deliveryRoom.backToChat') }}</button>
        </div>
      </aside>
    </section>

    <div :class="['dr-toast', { show: toastVisible }]">{{ toastText }}</div>
  </section>
</template>
<script setup lang="ts">
import { createLogger } from '@dintal/common'
import { t } from '@dintal/i18n'
import { computed, nextTick, onMounted, ref } from 'vue'

const logger = createLogger('DeliveryRoom')

interface DirSub { id: string; label: string; icon: string; rule: string }
interface DirCat { id: string; label: string; icon: string; children: DirSub[] }
interface MockDoc { name: string; from: string; date: string; summary: string }
interface ChatCardRow { status?: string; name: string; meta: string; warn?: boolean }
interface ChatMessage { id: string; role: 'user' | 'agent'; text: string; card?: ChatCardRow[]; actions?: string[] }
interface OutputLog { title: string; time: string; action: string }

// 内置示例数据（待 /api/cognitive-delivery 接口接入后替换）
const DEFAULT_DIR_TREE: DirCat[] = [
  { id: 'd1', label: '整改督查专项', icon: '📁', children: [
    { id: 'd1a', label: '2026年度城市更新整改', icon: '📂', rule: '按督查流程处理，抄送分管副局长，7日内出文' },
    { id: 'd1b', label: '2025年度归档', icon: '📂', rule: '归档处理，无需出文' }
  ] },
  { id: 'd2', label: '行政审批来函', icon: '📁', children: [
    { id: 'd2a', label: '建设工程类', icon: '📂', rule: '转建设局处理，抄送法制处，15日内回函' },
    { id: 'd2b', label: '规划许可类', icon: '📂', rule: '转规划处审核，5日内出具意见' }
  ] },
  { id: 'd3', label: '人大政协建议', icon: '📁', children: [
    { id: 'd3a', label: '市人大建议', icon: '📂', rule: '主任签批，30日内出具办理结果' },
    { id: 'd3b', label: '市政协提案', icon: '📂', rule: '主任签批，45日内出具办理结果' }
  ] },
  { id: 'd4', label: '信访件', icon: '📁', children: [
    { id: 'd4a', label: '一般信访', icon: '📂', rule: '转信访办处理，15日内答复' },
    { id: 'd4b', label: '重点信访', icon: '📂', rule: '局长签批，7日内处置并报告' }
  ] }
]

const mockDocs: MockDoc[] = [
  { name: '关于城市更新项目整改进度的来函.pdf', from: '市住建局', date: '2026-06-17', summary: '反映北片区 3 个整改点位进展缓慢，请求延期至 2026-09-30。' },
  { name: '关于申请规划许可延期的来文.pdf', from: '高新区管委会', date: '2026-06-16', summary: '申请将光明大道改造工程规划许可延期 6 个月。' },
  { name: '关于人行道改造工程建设许可的来函.docx', from: '市政工程公司', date: '2026-06-15', summary: '申请人行道改造二期工程建设许可，附设计方案。' }
]

const CHAT_RESPONSES: Record<string, { text: string; card?: ChatCardRow[]; actions?: string[] }> = {
  '2026年度城市更新整改有哪些公文待处理？': {
    text: '2026年度城市更新整改专项当前有 3 份公文待处理：',
    card: [
      { status: '📄', name: '市住建局来函 · 整改进度说明', meta: '待分配', warn: true },
      { status: '📄', name: '高新区管委会 · 延期申请', meta: '待分配', warn: true },
      { status: '📄', name: '市发改委 · 整改情况报告', meta: '已分配' }
    ],
    actions: ['打开公文拟办', '查看全部来文']
  },
  '本周拟办草稿生成了几份？': {
    text: '本周（06-16 ~ 06-18）共生成拟办草稿 3 份：',
    card: [
      { status: '✓', name: '市住建局来函', meta: '已确认出文' },
      { status: '○', name: '高新区管委会延期申请', meta: '待确认', warn: true },
      { status: '○', name: '市发改委整改报告', meta: '待确认', warn: true }
    ],
    actions: ['查看待确认草稿']
  },
  '整改督查专项有哪些文件目录规则？': {
    text: '整改督查专项当前配置了以下文件目录规则：',
    card: [
      { name: '2026年度城市更新整改', meta: '按督查流程，7日内出文' },
      { name: '2025年度归档', meta: '归档处理，无需出文' }
    ],
    actions: ['查看完整目录树', '打开公文拟办']
  },
  '公文拟办的处理流程是什么？': {
    text: '公文拟办的标准处理流程分 4 步：',
    card: [
      { status: '1', name: '选择文件目录', meta: '确定处理规则' },
      { status: '2', name: '上传公文', meta: '自动提取来文摘要' },
      { status: '3', name: '生成拟办草稿', meta: '根据目录规则生成意见' },
      { status: '4', name: '确认并出文', meta: '写入出文记录' }
    ],
    actions: ['立即开始拟办']
  },
  '帮我开始一份新的公文拟办': {
    text: '好的，我来帮你打开公文拟办应用。',
    actions: ['打开公文拟办 →']
  }
}

const TIMELINE = ['收到业务需求', '选择文件目录', '上传公文', '生成拟办草稿', '确认输出']

// ── State ──
const currentMode = ref<'chat' | 'app'>('chat')
const dirTree = ref<DirCat[]>(JSON.parse(JSON.stringify(DEFAULT_DIR_TREE)))
const draftNote = ref('选择文件目录，上传公文，系统生成拟办意见草稿，你确认或修改后输出正式文。')
const expandedDirs = ref<string[]>([])
const selectedDir = ref<DirSub | null>(null)
const docContent = ref<MockDoc | null>(null)
const draftOutput = ref('')
const draftEditing = ref(false)
const draftEditText = ref('')
const stage = ref(0)
const outputLog = ref<OutputLog[]>([])
const nextText = ref('请先选择文件目录，告诉系统这批公文属于哪个专项和处理规则。')

const chatInput = ref('')
const chatMessages = ref<ChatMessage[]>([])
const chatBodyEl = ref<HTMLElement | null>(null)
const draftSectionEl = ref<HTMLElement | null>(null)

const toastVisible = ref(false)
const toastText = ref('')
let toastTimer: ReturnType<typeof setTimeout> | undefined
let msgSeq = 0

const timeline = computed(() => TIMELINE)

function showToast(text: string) {
  toastText.value = text
  toastVisible.value = true
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { toastVisible.value = false }, 2200)
}

function stepClass(i: number) {
  return i < stage.value ? 'done' : i === stage.value ? 'now' : ''
}
function timelineDotClass(i: number) {
  return i < stage.value ? 'done' : i === stage.value ? 'now' : ''
}

// ── Mode switch ──
function switchMode(mode: 'chat' | 'app') {
  currentMode.value = mode
}

// ── Chat ──
function sendChat(question?: string) {
  const q = (question ?? chatInput.value).trim()
  if (!q) return
  chatInput.value = ''
  chatMessages.value.push({ id: `m${msgSeq++}`, role: 'user', text: q })
  scrollChat()
  setTimeout(() => {
    const r = CHAT_RESPONSES[q] ?? { text: '在当前知识图谱中查询中...暂未找到精确匹配，请换个问法或指定具体编码 / 单位名称。', actions: ['换个问法'] }
    chatMessages.value.push({ id: `m${msgSeq++}`, role: 'agent', text: r.text, card: r.card, actions: r.actions })
    scrollChat()
  }, 500)
}

function onChatAction(action: string) {
  if (action.includes('公文拟办')) switchMode('app')
  else showToast(action)
}

function scrollChat() {
  void nextTick(() => {
    if (chatBodyEl.value) chatBodyEl.value.scrollTop = chatBodyEl.value.scrollHeight
  })
}

// ── Draft app ──
function toggleDir(catId: string) {
  if (expandedDirs.value.includes(catId)) expandedDirs.value = expandedDirs.value.filter((id) => id !== catId)
  else expandedDirs.value = [...expandedDirs.value, catId]
}

function selectDir(subId: string) {
  let found: DirSub | null = null
  for (const cat of dirTree.value) {
    const sub = cat.children.find((s) => s.id === subId)
    if (sub) { found = sub; break }
  }
  if (!found) return
  selectedDir.value = found
  stage.value = Math.max(stage.value, 1)
  nextText.value = `已选目录：${found.label}。请选择一份公文上传，或点击模拟公文按钮。`
  showToast(`已选择目录：${found.label}`)
}

function selectDoc(idx: number) {
  if (!selectedDir.value) { showToast('请先选择文件目录'); return }
  docContent.value = mockDocs[idx] ?? null
  stage.value = Math.max(stage.value, 2)
  draftOutput.value = ''
  draftEditing.value = false
  nextText.value = '公文已加载。点击“生成拟办草稿”，系统会根据目录规则生成处理意见。'
  showToast(`公文已加载：${mockDocs[idx]?.name.slice(0, 20)}…`)
}

function generateDraft() {
  if (!selectedDir.value || !docContent.value) { showToast('请先选择目录并加载公文'); return }
  showToast('正在生成拟办草稿…')
  const rule = selectedDir.value.rule
  const doc = docContent.value
  setTimeout(() => {
    draftOutput.value = `<b>拟办意见</b><br><br>经研究，来自<b>${doc.from}</b>的来文（${doc.date}），主要内容：${doc.summary}<br><br><b>处理建议：</b>${rule}。<br><br>请领导审阅，如无异议，按规定程序出文。`
    stage.value = Math.max(stage.value, 3)
    nextText.value = '草稿已生成。请确认意见是否符合你的判断，或点击“修改意见”补充内容后出文。'
    showToast('拟办草稿已生成')
    void nextTick(() => flashDraft())
  }, 1000)
}

function flashDraft() {
  const el = draftSectionEl.value
  if (!el) return
  el.classList.remove('flash')
  void el.offsetWidth
  el.classList.add('flash')
}

function editDraft() {
  draftEditText.value = draftOutput.value.replace(/<br\s*\/?>/g, '\n').replace(/<\/?b>/g, '')
  draftEditing.value = true
}

function saveDraftEdit() {
  draftOutput.value = draftEditText.value.replace(/\n/g, '<br>')
  draftEditing.value = false
  showToast('修改已保存')
}

function cancelDraftEdit() {
  draftEditing.value = false
}

function confirmDraft() {
  if (!draftOutput.value) { showToast('还没有草稿'); return }
  const now = new Date()
  const ts = `${now.getMonth() + 1}-${now.getDate()} ${now.getHours()}:${String(now.getMinutes()).padStart(2, '0')}`
  outputLog.value.unshift({ title: `${docContent.value?.name.slice(0, 22)}…`, time: ts, action: '已确认出文' })
  stage.value = 4
  nextText.value = '已确认出文，记录已写入出文日志。可继续上传下一份公文。'
  docContent.value = null
  draftOutput.value = ''
  draftEditing.value = false
  showToast('已确认出文，记录已写入日志')
}

// ── Init: load published app dir tree from AI Workbench ──
function loadPublishedDirTree() {
  try {
    const apps = JSON.parse(localStorage.getItem('dintal_published_apps') || '[]') as Array<{ id: string; dirTree?: DirCat[]; version?: number; publishedAt?: string }>
    const app = apps.find((a) => a.id === 'draft_app')
    if (app?.dirTree?.length) {
      dirTree.value = JSON.parse(JSON.stringify(app.dirTree))
      draftNote.value = `使用 AI 熔炉坊发布的配置（v${app.version}，${app.publishedAt}）。选择文件目录，上传公文，系统生成拟办意见草稿。`
    }
  } catch (error) {
    logger.warn('读取已发布应用目录失败', error)
  }
}

onMounted(() => {
  loadPublishedDirTree()
})
</script>
<style lang="scss" scoped>
.delivery-room {
  --dr-bg: #FAF9F6;
  --dr-paper: #FFFFFF;
  --dr-ink: #2E2E2E;
  --dr-muted: #6E6862;
  --dr-faint: #8A847C;
  --dr-line: #E5DFD7;
  --dr-green: #B57A4E;
  --dr-green-2: rgba(181, 122, 78, 0.14);
  --dr-gold: #A66A2E;
  --dr-gold-2: rgba(166, 106, 46, 0.14);
  --dr-red: #C76B5B;
  --dr-blue: #B57A4E;
  --dr-good: #B57A4E;
  --dr-shadow: 0 22px 60px rgba(0, 0, 0, 0.45);
  --dr-soft: 0 8px 24px rgba(0, 0, 0, 0.32);

  display: grid;
  grid-template-rows: 74px 1fr;
  height: calc(100vh - var(--spacing-36));
  min-height: 0;
  color: var(--dr-ink);
  background:
    radial-gradient(circle at 18% 8%, rgba(166, 106, 46, 0.10), transparent 30%),
    radial-gradient(circle at 86% 20%, rgba(181, 122, 78, 0.10), transparent 34%),
    #FAF9F6;
  font-family: 'Avenir Next', 'PingFang SC', 'Hiragino Sans GB', sans-serif;

  * { box-sizing: border-box; }
  button { font: inherit; border: 0; cursor: pointer; }
}

.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 34px;
  border-bottom: 1px solid rgba(23, 40, 32, 0.1);
  backdrop-filter: blur(12px);
  background: rgba(239, 231, 214, 0.64);
}

.title-wrap { display: flex; align-items: baseline; gap: 18px; }
h1 { margin: 0; font-family: Georgia, 'Songti SC', serif; font-size: 28px; letter-spacing: 0.02em; }
.subtitle { font-size: 13px; color: var(--dr-muted); }
.top-actions { display: flex; gap: 10px; }

.btn {
  height: 38px;
  padding: 0 16px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 800;
  transition: 0.18s ease;
  border: 1px solid var(--dr-line);
  background: rgba(255, 255, 255, 0.62);
  color: var(--dr-ink);

  &:hover { transform: translateY(-1px); box-shadow: var(--dr-soft); }
  &.primary { background: var(--dr-green); color: #FAF9F6; border-color: var(--dr-green); }
  &.gold { background: var(--dr-gold); color: #FAF9F6; border-color: var(--dr-gold); }
}

.workspace {
  padding: 26px 34px 34px;
  display: grid;
  grid-template-columns: 306px minmax(520px, 1fr) 340px;
  gap: 22px;
  min-height: 0;
  overflow: hidden;
}

.panel {
  position: relative;
  background: rgba(255, 255, 255, 0.78);
  border: 1px solid var(--dr-line);
  border-radius: 28px;
  box-shadow: var(--dr-shadow);
  min-height: 0;
  overflow: hidden;
}

.case-list { padding: 18px; overflow: auto; }
.panel-heading { display: flex; justify-content: space-between; align-items: center; margin: 0 0 14px; }
.kicker { font-size: 11px; color: var(--dr-gold); font-weight: 900; letter-spacing: 0.12em; text-transform: uppercase; }
.panel-heading strong { display: block; margin-top: 4px; font-size: 16px; }
.list-divider { font-size: 10px; font-weight: 900; letter-spacing: 0.1em; color: var(--dr-faint); text-transform: uppercase; padding: 12px 4px 6px; }

.case-card {
  position: relative;
  padding: 15px;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.46);
  border: 1px solid rgba(23, 40, 32, 0.1);
  margin-bottom: 10px;
  cursor: pointer;
  transition: 0.18s ease;
  overflow: hidden;

  &:hover { transform: translateY(-1px); box-shadow: var(--dr-soft); }
  &.active { background: var(--dr-paper); border-color: var(--dr-line); }
}

.case-title { font-weight: 900; font-size: 14px; margin-bottom: 8px; }
.case-meta { font-size: 12px; color: var(--dr-muted); line-height: 1.55; }
.badge { display: inline-flex; align-items: center; gap: 6px; border-radius: 999px; padding: 4px 9px; font-size: 11px; font-weight: 900; background: var(--dr-green-2); color: var(--dr-green); margin-top: 10px; }

.main-panel { display: grid; grid-template-rows: auto 1fr; min-height: 0; }
.case-head { padding: 24px 26px 18px; border-bottom: 1px solid rgba(23, 40, 32, 0.09); background: linear-gradient(135deg, rgba(255, 255, 255, 0.82), rgba(243, 239, 234, 0.64)); }
.case-head-row { display: flex; justify-content: space-between; gap: 18px; align-items: flex-start; }
.case-name { font-family: Georgia, 'Songti SC', serif; font-size: 30px; line-height: 1.12; margin: 4px 0 10px; }
.case-note { font-size: 13px; color: var(--dr-muted); line-height: 1.7; max-width: 680px; }
.progress { display: flex; gap: 6px; margin-top: 17px; }
.step { height: 8px; flex: 1; border-radius: 999px; background: rgba(23, 40, 32, 0.1); overflow: hidden; }
.step.done { background: var(--dr-green); }
.step.now { background: linear-gradient(90deg, var(--dr-green), var(--dr-gold)); }
.stage-labels { display: flex; justify-content: space-between; font-size: 10px; color: var(--dr-muted); font-weight: 800; margin-top: 8px; }
.case-body { overflow: auto; padding: 22px 26px 26px; display: grid; gap: 16px; }
.section-card { background: rgba(255, 255, 255, 0.5); border: 1px solid rgba(23, 40, 32, 0.1); border-radius: 24px; padding: 18px; box-shadow: 0 8px 20px rgba(0, 0, 0, 0.2); }
.section-title { display: flex; align-items: center; justify-content: space-between; margin-bottom: 13px; }
.section-title h2 { font-size: 15px; margin: 0; font-weight: 950; letter-spacing: 0.01em; }
.section-title span { font-size: 11px; color: var(--dr-muted); font-weight: 800; }
.section-card.flash { animation: flashCard 0.7s ease; }
@keyframes flashCard {
  0% { box-shadow: 0 0 0 0 rgba(166, 106, 46, 0.38); }
  65% { box-shadow: 0 0 0 10px rgba(166, 106, 46, 0); }
  100% { box-shadow: 0 8px 20px rgba(0, 0, 0, 0.2); }
}
/* Chat */
.chat-body { flex: 1; overflow: auto; padding: 20px 26px 24px; display: grid; gap: 14px; align-content: start; }
.rec-group { padding: 18px; border-radius: 18px; background: rgba(181, 122, 78, 0.04); border: 1px solid rgba(181, 122, 78, 0.1); }
.rec-group-label { font-size: 11px; font-weight: 900; letter-spacing: 0.1em; color: var(--dr-gold); text-transform: uppercase; margin-bottom: 12px; }
.rec-item { padding: 10px 14px; border-radius: 10px; background: var(--dr-paper); border: 1px solid var(--dr-line); cursor: pointer; display: flex; align-items: center; gap: 10px; transition: 0.12s ease; }
.rec-item:hover { border-color: rgba(181, 122, 78, 0.25); box-shadow: var(--dr-soft); }
.rec-item.danger { border-left: 3px solid var(--dr-red); }
.rec-item.warn { border-left: 3px solid var(--dr-gold); }
.ri-icon { font-size: 16px; flex: none; }
.ri-text { font-size: 13px; flex: 1; }
.ri-meta { font-size: 11px; color: var(--dr-muted); }
.chat-messages { display: grid; gap: 12px; }
.msg { max-width: 680px; }
.msg.user { margin-left: auto; }
.msg.agent { margin-right: auto; }
.msg-bubble { padding: 11px 15px; border-radius: 14px; font-size: 13px; line-height: 1.65; }
.msg.user .msg-bubble { background: rgba(45, 91, 160, 0.06); border: 1px solid rgba(45, 91, 160, 0.1); border-bottom-right-radius: 4px; }
.msg.agent .msg-bubble { background: var(--dr-paper); border: 1px solid var(--dr-line); border-bottom-left-radius: 4px; }
.result-card { margin: 8px 0; padding: 10px 12px; border-radius: 10px; background: rgba(181, 122, 78, 0.02); border: 1px solid rgba(181, 122, 78, 0.1); }
.result-row { display: flex; align-items: center; gap: 8px; padding: 5px 0; font-size: 12px; border-bottom: 1px solid rgba(0, 0, 0, 0.03); }
.result-row:last-child { border-bottom: none; }
.rr-name { font-weight: 700; flex: 1; }
.rr-meta { font-size: 11px; color: var(--dr-muted); }
.rr-meta--warn { color: var(--dr-gold); }
.msg-actions { display: flex; gap: 6px; margin-top: 8px; flex-wrap: wrap; }
.msg-action { font-size: 11px; padding: 5px 11px; border-radius: 6px; border: 1px solid var(--dr-line); background: var(--dr-paper); color: var(--dr-muted); cursor: pointer; font-weight: 700; }
.msg-action.primary { background: var(--dr-green); color: #FAF9F6; border-color: var(--dr-green); }
.chat-input-bar { padding: 14px 26px 18px; background: linear-gradient(transparent, var(--dr-bg) 30%); display: flex; gap: 10px; }
.input-wrap { flex: 1; }
.input-wrap input { width: 100%; height: 44px; border: 1px solid var(--dr-line); border-radius: 999px; background: var(--dr-paper); padding: 0 18px; font: 500 14px 'Avenir Next', 'PingFang SC', sans-serif; color: var(--dr-ink); outline: none; }
.input-wrap input:focus { border-color: rgba(181, 122, 78, 0.42); box-shadow: 0 0 0 4px rgba(181, 122, 78, 0.08); }
.send-btn { width: 44px; height: 44px; border-radius: 50%; background: var(--dr-green); color: #FAF9F6; font-size: 18px; font-weight: 900; flex: none; }
.send-btn:hover { transform: translateY(-1px); box-shadow: var(--dr-soft); }

/* Dir tree + upload + draft */
textarea { width: 100%; resize: vertical; border: 1px solid rgba(23, 40, 32, 0.13); border-radius: 18px; background: var(--dr-paper); padding: 15px 16px; color: var(--dr-ink); font: 500 14px/1.65 'Avenir Next', 'PingFang SC', sans-serif; outline: none; }
textarea:focus { border-color: rgba(181, 122, 78, 0.42); box-shadow: 0 0 0 4px rgba(181, 122, 78, 0.08); }
.upload-zone { border: 1.5px dashed rgba(181, 122, 78, 0.32); background: rgba(255, 255, 255, 0.38); border-radius: 22px; padding: 18px; display: flex; align-items: center; justify-content: space-between; gap: 18px; }
.upload-copy { font-size: 13px; color: var(--dr-muted); line-height: 1.65; }
.upload-copy strong { display: block; color: var(--dr-ink); font-size: 15px; margin-bottom: 3px; }
.mock-doc-btns { display: flex; flex-direction: column; gap: 8px; }
.doc-btn { font-size: 12px; height: 32px; padding: 0 12px; }
.file-list, .file-row { font-size: 12px; }
.file-row { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 11px 13px; border-radius: 16px; background: var(--dr-paper); border: 1px solid rgba(23, 40, 32, 0.08); }
.file-row b { font-size: 13px; }
.file-row span { color: var(--dr-muted); }
.empty-state { padding: 18px; border-radius: 18px; background: rgba(255, 255, 255, 0.55); border: 1px dashed rgba(127, 140, 141, 0.3); font-size: 13px; color: var(--dr-muted); line-height: 1.65; }
.dir-tree { display: grid; gap: 6px; }
.dir-cat-label { font-size: 13px; font-weight: 900; padding: 10px 12px; border-radius: 14px; cursor: pointer; background: rgba(255, 255, 255, 0.46); border: 1px solid rgba(127, 140, 141, 0.14); display: flex; justify-content: space-between; align-items: center; transition: 0.15s ease; }
.dir-cat-label:hover { background: var(--dr-paper); border-color: var(--dr-line); }
.dir-arrow { font-size: 11px; color: var(--dr-muted); }
.dir-children { padding: 4px 0 4px 12px; display: grid; gap: 4px; }
.dir-item { font-size: 13px; padding: 9px 12px; border-radius: 12px; cursor: pointer; background: rgba(255, 255, 255, 0.3); border: 1px solid rgba(127, 140, 141, 0.12); display: flex; justify-content: space-between; align-items: center; transition: 0.15s ease; }
.dir-item:hover { background: var(--dr-paper); border-color: var(--dr-line); transform: translateX(2px); }
.dir-item.selected { background: var(--dr-green-2); border-color: rgba(181, 122, 78, 0.28); font-weight: 900; color: var(--dr-green); }
.dir-check { color: var(--dr-green); font-size: 13px; font-weight: 900; }
.doc-summary { margin-top: 12px; padding: 12px 14px; border-radius: 16px; background: rgba(255, 255, 255, 0.7); border: 1px solid rgba(127, 140, 141, 0.14); font-size: 13px; line-height: 1.7; }
.u-label { font-size: 10px; color: var(--dr-gold); font-weight: 950; letter-spacing: 0.1em; text-transform: uppercase; margin-bottom: 8px; }
.draft-output { border-radius: 18px; background: var(--dr-paper); border: 1px solid rgba(181, 122, 78, 0.18); padding: 16px; }
.draft-header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 12px; padding-bottom: 10px; border-bottom: 1px solid rgba(23, 40, 32, 0.08); }
.draft-doc-name { font-size: 13px; font-weight: 900; margin-top: 4px; }
.draft-actions { display: flex; gap: 8px; }
.draft-body { font-size: 13px; line-height: 1.9; color: var(--dr-ink); min-height: 80px; padding: 4px 2px; }
.draft-edit { min-height: 120px; margin-top: 4px; }
.draft-edit-actions { margin-top: 10px; display: flex; gap: 8px; }
.mini { height: 30px; padding: 0 11px; border-radius: 999px; font-size: 12px; font-weight: 850; background: var(--dr-paper); border: 1px solid rgba(23, 40, 32, 0.12); color: var(--dr-ink); }
.mini.confirm { background: var(--dr-green); border-color: var(--dr-green); color: #FAF9F6; }
.mini.edit { background: transparent; color: var(--dr-gold); border-color: rgba(185, 121, 36, 0.28); }

/* Side panel */
.side-panel { padding: 20px; overflow: auto; }
.next-card { border-radius: 24px; background: var(--dr-paper); color: var(--dr-ink); padding: 20px; margin-bottom: 14px; box-shadow: var(--dr-soft); border: 1px solid var(--dr-line); }
.next-card h3 { font-family: Georgia, 'Songti SC', serif; font-size: 23px; margin: 0 0 10px; }
.next-card p { font-size: 13px; line-height: 1.75; color: var(--dr-muted); margin: 0 0 15px; }
.plain-card { border-radius: 22px; background: rgba(255, 255, 255, 0.46); border: 1px solid rgba(127, 140, 141, 0.14); padding: 16px; margin-bottom: 12px; }
.plain-card h3 { font-size: 14px; margin: 0 0 10px; }
.mode-list { display: grid; gap: 6px; margin-top: 2px; }
.mode-row { display: flex; align-items: center; gap: 8px; font-size: 12px; padding: 8px 10px; border-radius: 10px; background: var(--dr-paper); border: 1px solid rgba(23, 40, 32, 0.08); }
.published-entry { padding: 8px 10px; border-radius: 10px; background: var(--dr-paper); border: 1px solid rgba(23, 40, 32, 0.08); cursor: pointer; }
.pe-title { font-weight: 900; color: var(--dr-ink); font-size: 12px; }
.pe-sub { font-size: 11px; margin-top: 2px; color: var(--dr-muted); }
.back-btn { width: 100%; margin-top: 4px; }
.timeline { display: grid; gap: 12px; margin-top: 15px; }
.t-item { display: grid; grid-template-columns: 22px 1fr; gap: 10px; font-size: 12px; }
.dot { width: 14px; height: 14px; border-radius: 50%; margin-top: 2px; background: rgba(23, 40, 32, 0.16); border: 2px solid rgba(23, 40, 32, 0.08); }
.dot.done { background: var(--dr-green); border-color: var(--dr-green); }
.dot.now { background: var(--dr-gold); border-color: var(--dr-gold); }
.t-item b { display: block; font-size: 13px; }
.t-item span { color: var(--dr-muted); line-height: 1.5; }

.dr-toast { position: fixed; right: 28px; bottom: 24px; background: var(--dr-paper); color: var(--dr-ink); border: 1px solid var(--dr-line); border-radius: 18px; padding: 14px 18px; font-size: 13px; font-weight: 800; box-shadow: var(--dr-shadow); opacity: 0; transform: translateY(12px); pointer-events: none; transition: 0.24s ease; z-index: 20; }
.dr-toast.show { opacity: 1; transform: translateY(0); }

@media (max-width: 1180px) {
  .delivery-room { height: auto; overflow: auto; }
  .workspace { grid-template-columns: 1fr; overflow: visible; }
  .panel { min-height: auto; }
}
</style>
