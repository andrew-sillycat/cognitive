<template>
  <section class="workbench">
    <header>
      <CognitivePageHeader title="AI 工作台" subtitle="选择材料，向模型询问对象、属性和关系。回复仅供参考，不会修改本体。" />
      <RouterLink :to="{name:'CognitiveOntologyDesign', query:workspaceQuery(route.query)}">打开本体设计器 →</RouterLink>
    </header>
    <p v-if="!session" role="status">{{ error || '正在创建会话…' }}
      <button v-if="error" @click="start">重试</button>
    </p>
    <div v-else class="layout">
      <aside>
        <h2>当前模型包</h2>
        <p>{{ session.model_pack?.name || session.model_pack?.id || '未加载' }} {{ session.model_pack?.version }}</p>
        <h2>会话材料</h2>
        <p>支持 CSV、TSV、TXT、Markdown、PDF、Office 文档及图片。每份不超过 12 MiB，最多 4 份。</p>
        <input ref="picker" type="file" hidden accept=".csv,.tsv,.txt,.md,.pdf,.docx,.pptx,.xlsx,.png,.jpg,.jpeg" @change="upload" />
        <button :disabled="busy || documents.length >= 4" @click="picker?.click()">{{ uploading ? '解析中…' : '＋ 上传材料' }}</button>
        <div v-for="doc in documents" :key="doc.document_id" class="document">
          <strong>{{ doc.filename }}</strong>
          <button class="remove" :disabled="busy" @click="documents = documents.filter(d => d !== doc)">移除</button>
          <p v-if="doc.kind === 'data_table'">{{ doc.row_count }} 行 · {{ doc.columns?.length }} 列</p>
          <p v-else-if="doc.locator">{{ doc.locator }}</p>
          <details>
            <summary>查看发送给模型的内容</summary>
            <ul v-if="doc.kind === 'data_table'"><li v-for="(column, index) in doc.columns" :key="index">{{ column.name }} · {{ column.sample || '—' }}</li></ul>
            <pre v-else>{{ doc.extracted_summary }}</pre>
          </details>
        </div>
      </aside>
      <main>
        <form @submit.prevent="ask">
          <label for="question">建模问题</label>
          <textarea id="question" v-model="question" :disabled="busy" maxlength="6000" rows="5" placeholder="例如，合同和付款记录之间应该如何建立关系？" />
          <p>每次只发送本次问题、当前模型包概况，以及左侧材料的列名与首行样本或正文节选。</p>
          <button class="primary" :disabled="busy || !question.trim()">{{ asking ? '等待模型回复…' : '发送问题' }}</button>
        </form>
        <p v-if="error" class="error" role="alert">{{ error }}</p>
        <section v-for="(item,index) in answers" :key="index" class="reply">
          <h2>{{ item.question }}</h2><p v-if="item.files">{{ item.files }}</p>
          <pre>{{ item.answer }}</pre>
        </section>
        <section v-if="!answers.length" class="starter-prompts" aria-label="常见本体建模问题示例">
          <h2>典型本体建模咨询方向</h2>
          <p>点击任一问题可快速填入输入框，结合左侧上传的业务制度或表结构样本向模型发起建模推演：</p>
          <div class="prompt-grid">
            <button
              v-for="sample in starterPrompts"
              :key="sample.title"
              type="button"
              class="prompt-card"
              @click="question = sample.prompt"
            >
              <strong>{{ sample.title }}</strong>
              <span>{{ sample.prompt }}</span>
            </button>
          </div>
        </section>
      </main>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { createAiForgeSession, postAiForgeMessage, uploadAiForgeDocument } from '../api/aiWorkbench.api'
import { ServiceStateEnum, type AiForgeDocument, type AiForgeSessionResponse } from '../types'
import { workspaceQuery } from '../composables/workspaceQuery'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'

const route = useRoute()
const session = ref<AiForgeSessionResponse>()
const documents = ref<AiForgeDocument[]>([])
const picker = ref<HTMLInputElement>()
const answers = ref<{ question: string; answer: string; files: string }[]>([])
const question = ref('')
const error = ref('')
const asking = ref(false)
const uploading = ref(false)
const busy = computed(() => asking.value || uploading.value)
const starterPrompts = [
  {
    title: '直接关联 vs 对象承载关系',
    prompt: '企业对外担保与反担保场景下，包含担保合同号、金额、起止日期和关联押品，应该建模为直接关系边还是独立承载对象（Object-backed Link）？',
  },
  {
    title: '从业务制度拆解行动与门禁',
    prompt: '对公授信尽调中“客户经理初核押品估值，审查岗异人独立终审”应该如何拆分为本体属性、受控 Action 与审批门禁？',
  },
  {
    title: '多源证据冲突与五锚点溯源',
    prompt: '当企业审计报告附注与征信报告中的对外担保余额不一致时，本体字段与证据引用应如何设计核实状态？',
  },
]

async function start() {
  error.value = ''
  const result = await createAiForgeSession({ scenario: 'ontology_modeling' })
  if (result.state === ServiceStateEnum.Ready && result.data?.session_id) session.value = result.data
  else error.value = result.message || '会话服务不可用'
}
onMounted(start)

async function upload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || !session.value || busy.value || documents.value.length >= 4) return
  if (!file.size || file.size > 12 * 1024 * 1024) {
    error.value = '文件为空或超过 12 MiB'
    return
  }
  uploading.value = true
  error.value = ''
  try {
    const result = await uploadAiForgeDocument(session.value.session_id, file)
    const doc = result.data
    if (result.state === ServiceStateEnum.Ready && doc?.document_id && doc.status === 'parsed'
        && (doc.columns?.length || doc.extracted_summary?.trim())) documents.value.push(doc)
    else error.value = result.message || '未解析出内容，请检查文件'
  } finally {
    uploading.value = false
  }
}

async function ask() {
  const content = question.value.trim()
  if (!content || busy.value || !session.value) return
  asking.value = true
  error.value = ''
  try {
    const result = await postAiForgeMessage(session.value.session_id, { content, attachments: documents.value.map(d => d.document_id) })
    const answer = result.data?.message?.content?.trim()
    if (result.state !== ServiceStateEnum.Ready || !answer) {
      error.value = result.message || '模型没有返回有效结果'
      return
    }
    answers.value.unshift({ question: content, answer, files: documents.value.map(d => d.filename).join('、') })
    question.value = ''
  } finally {
    asking.value = false
  }
}
</script>

<style scoped>
.workbench {
  --wb-bg: #f4f6fb;
  --wb-panel: #ffffff;
  --wb-panel-2: #f8f9fd;
  --wb-ink: #17243c;
  --wb-muted: #5a697e;
  --wb-line: #dce3ed;
  --wb-primary: #2156c2;
  box-sizing: border-box;
  width: 100%;
  min-height: var(--app-content-height, 100vh);
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: clamp(16px, 2vw, 28px);
  background: var(--wb-bg);
  color: var(--wb-ink);
  font-size: 13.5px;
}
html[data-theme="dark"] .workbench {
  --wb-bg: #111827;
  --wb-panel: #1b2433;
  --wb-panel-2: #151d2a;
  --wb-ink: #e6edf6;
  --wb-muted: #9fb0c6;
  --wb-line: #313e52;
  --wb-primary: #7daeff;
}
header { display: flex; justify-content: space-between; align-items: baseline; flex-wrap: wrap; gap: 16px; }
a, summary, button { color: var(--wb-primary); cursor: pointer; }
.layout { flex: 1; display: grid; grid-template-columns: minmax(280px, 31%) minmax(0, 1fr); gap: 18px; align-items: stretch; }
aside, main { display: flex; flex-direction: column; gap: 14px; min-width: 0; }
aside, form, .reply, .starter-prompts { border: 1px solid var(--wb-line); background: var(--wb-panel); padding: 20px 22px; border-radius: 12px; }
.starter-prompts { flex: 1; display: flex; flex-direction: column; }
h2, label { font-size: 15px; margin: 0; font-weight: 660; color: var(--wb-ink); }
p { color: var(--wb-muted); font-size: 13px; line-height: 1.6; margin: 8px 0 14px; }
button { padding: 7px 14px; border: 1px solid var(--wb-line); border-radius: 8px; background: var(--wb-panel-2); font: 600 12.5px/1.3 inherit; }
button.primary { background: var(--wb-primary); color: #ffffff; border-color: transparent; }
html[data-theme="dark"] button.primary { color: #0f172a; }
button:disabled { opacity: .55; cursor: default; }
textarea { display: block; margin-top: 10px; width: 100%; padding: 12px; font: inherit; border: 1px solid var(--wb-line); border-radius: 8px; resize: vertical; background: var(--wb-panel-2); color: var(--wb-ink); box-sizing: border-box; }
.document { border-top: 1px solid var(--wb-line); padding-top: 14px; font-size: 13px; }
.remove { border: 0; background: transparent; padding: 0 0 0 8px; }
.error { color: #dc2626; margin: 0; }
pre { font: inherit; line-height: 1.75; white-space: pre-wrap; margin: 0; }
.prompt-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 10px; }
.prompt-card {
  display: grid;
  gap: 6px;
  padding: 13px 14px;
  border-radius: 10px;
  border: 1px solid var(--wb-line);
  background: var(--wb-panel-2);
  text-align: left;
  white-space: normal;
}
.prompt-card:hover { border-color: var(--wb-primary); }
.prompt-card strong { font-size: 13px; color: var(--wb-ink); }
.prompt-card span { font-size: 12px; font-weight: 450; color: var(--wb-muted); line-height: 1.5; }
aside, main, pre { overflow-wrap: anywhere; }
@media(max-width: 760px) { .layout { grid-template-columns: 1fr; } header { display: block; } }
</style>
