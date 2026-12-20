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
.workbench { max-width: 1180px; margin: auto; padding: 30px; color: var(--ink, #17243c); font-size: 14px; }
header { display: flex; justify-content: space-between; align-items: baseline; gap: 20px; }
a, summary, button { color: var(--primary, #2156c2); cursor: pointer; white-space: nowrap; }
.layout { display: grid; grid-template-columns: minmax(260px, 30%) minmax(0, 1fr); gap: 20px; align-items: start; }
aside, form, .reply { border: 1px solid var(--line, #dce3ed); background: var(--panel, #fff); padding: 22px; border-radius: 10px; }
h2, label { font-size: 15px; margin: 0; font-weight: 650; }
p { color: var(--muted, #64748b); font-size: 13px; line-height: 1.65; margin: 8px 0 18px; }
button { padding: 7px 14px; border: 1px solid var(--line, #ccd7e5); border-radius: 6px; background: transparent; }
button.primary { background: #2156c2; color: white; border-color: transparent; }
button:disabled { opacity: .55; cursor: default; }
textarea { display: block; margin-top: 12px; width: 100%; padding: 12px; font: inherit; border: 1px solid var(--line, #ccd7e5); border-radius: 6px; resize: vertical; background: transparent; color: inherit; box-sizing: border-box; }
.document, .reply { margin-top: 16px; }
.document { border-top: 1px solid var(--line, #dce3ed); padding-top: 16px; font-size: 13px; }
.remove { border: 0; padding: 0 0 0 8px; }
.error { color: #b42318; }
pre { font: inherit; line-height: 1.8; white-space: pre-wrap; }
aside, main, pre { overflow-wrap: anywhere; }
@media(max-width: 760px) { .layout { grid-template-columns: 1fr; } header { display: block; margin-bottom: 20px; } }
</style>
