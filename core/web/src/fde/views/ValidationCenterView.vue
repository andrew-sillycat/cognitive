<template>
  <section class="validation-page">
    <header class="page-head">
      <div>

        <h1>验证中心</h1>
        <p>把数据集、方案版本和验证结果放在同一个可回放的实验上下文里。验证不会修改生产版本。</p>
      </div>
      <router-link class="primary-button" :to="{ name: 'CognitiveProjects' }">选择项目开始</router-link>
    </header>

    <section class="mode-tabs" aria-label="验证模式">
      <button v-for="mode in modes" :key="mode.key" :class="{ active: activeMode === mode.key }" type="button" @click="activeMode = mode.key">
        <strong>{{ mode.label }}</strong><span>{{ mode.detail }}</span>
      </button>
    </section>

    <section class="context-panel">
      <div><h2>验证上下文</h2><p>从数据中心选择不可变批次；暂时没有数据集时，可以保留人工验证记录。</p></div>
      <div class="context-fields">
        <label><span>数据集 ID</span><input v-model="datasetId" list="factory-dataset-options" placeholder="从数据中心选择或输入" /><datalist id="factory-dataset-options"><option v-for="dataset in datasets" :key="dataset.id" :value="dataset.id">{{ dataset.name }} · {{ dataset.status }} · {{ dataset.row_count }} 行 · {{ dataset.evaluation_case_count || 0 }} 个评测样例</option></datalist></label>
        <label><span>数据集版本</span><input v-model="datasetRevision" placeholder="例如 batch-2026-09" /></label>
        <label><span>内容摘要（可选）</span><input v-model="datasetDigest" placeholder="sha256:..." /></label>
      </div>
    </section>

    <section class="summary-grid">
      <article><span>可验证项目</span><strong>{{ workspaces.length }}</strong><small>来自项目空间</small></article>
      <article><span>已锁定数据集</span><strong>{{ lockedDatasetCount }}</strong><small>当前验证上下文</small></article>
      <article><span>最近通过</span><strong>{{ passedCount }}</strong><small>结构与引用检查通过</small></article>
      <article><span>待处理问题</span><strong>{{ issueCount }}</strong><small>需要补充来源或数据</small></article>
    </section>

    <section class="workspace-panel">
      <div class="panel-head"><div><h2>从一个项目开始验证</h2></div><span class="readonly-note">结果绑定方案版本与数据版本</span></div>
      <div v-if="loading" class="empty-state"><span class="empty-mark">…</span><strong>正在读取项目</strong><p>验证中心不会凭空生成结果，先加载可验证项目。</p></div>
      <div v-else-if="!workspaces.length" class="empty-state"><span class="empty-mark">＋</span><strong>还没有项目</strong><p>先在项目空间提出业务目标，再回来执行验证。</p><router-link class="text-link" :to="{ name: 'CognitiveProjects' }">创建项目 →</router-link></div>
      <div v-else class="workspace-list">
        <article v-for="workspace in workspaces" :key="workspace.id" class="workspace-row">
          <div class="workspace-icon">◎</div>
          <div class="workspace-main"><strong>{{ workspace.name }}</strong><p>{{ workspace.description || '尚未填写项目说明' }}</p></div>
          <span class="workspace-status">{{ workspace.status || 'draft' }}</span>
          <button class="check-action" type="button" :disabled="validatingWorkspace === workspace.id" @click="runValidation(workspace.id)">{{ validatingWorkspace === workspace.id ? '检查中…' : '运行检查' }}</button>
          <router-link class="row-action" :to="{ name: 'CognitiveFactoryWorkbench', query: { workspace: workspace.id } }">打开项目</router-link>
          <div class="manual-case-bar"><span>人工案例 {{ (manualCasesByWorkspace[workspace.id] || []).length }} 条</span><button type="button" class="manual-case-toggle" @click="toggleManualCases(workspace.id)">{{ manualCaseWorkspace === workspace.id ? '收起' : '补充案例' }}</button></div>
          <div v-if="manualCaseWorkspace === workspace.id" class="manual-case-panel">
            <div class="manual-case-list"><span v-if="!(manualCasesByWorkspace[workspace.id] || []).length" class="manual-case-empty">还没有人工案例；可以先录入一条最小案例。</span><span v-for="item in (manualCasesByWorkspace[workspace.id] || [])" :key="item.id" class="manual-case-item"><b>{{ item.id }}</b><small>{{ item.input || '结构化事实案例' }} · {{ Object.keys(item.expected_status || {}).length ? '已有标准答案' : '待复核' }}</small></span></div>
            <form class="manual-case-form" @submit.prevent="saveManualCase(workspace.id)"><input v-model="manualCaseForm.id" placeholder="案例 ID（可选）" /><input v-model="manualCaseForm.input" placeholder="输入或场景描述" /><input v-model="manualCaseForm.expected" required placeholder="预期结果，例如 pass / manual" /><button type="submit" class="manual-case-save" :disabled="manualCaseSaving">{{ manualCaseSaving ? '保存中…' : '保存人工案例' }}</button></form>
          </div>
          <div v-if="validationFor(workspace.id)" class="validation-result" :class="validationFor(workspace.id)?.status">
            <div class="validation-result-head"><strong>{{ validationLabel(validationFor(workspace.id)!.status) }}</strong><span>{{ validationFor(workspace.id)!.candidate_count }} 项已接受定义 · {{ validationFor(workspace.id)!.revision || 'draft' }}<template v-if="validationFor(workspace.id)?.dataset_id"> · {{ validationFor(workspace.id)?.dataset_id }}@{{ validationFor(workspace.id)?.dataset_revision || '未锁版本' }}</template></span></div>
            <div class="validation-checks"><span v-for="check in (validationFor(workspace.id)?.checks || [])" :key="check.key" :class="check.state">{{ check.label }} · {{ check.detail }}</span></div>
            <div v-if="validationFor(workspace.id)?.steps?.length" class="validation-steps"><b>只读模拟步骤</b><span v-for="step in (validationFor(workspace.id)?.steps || [])" :key="step.id" :class="step.state">{{ step.title }} · {{ step.state }} · {{ step.detail }}</span></div>
            <div v-if="validationFor(workspace.id)?.comparisons?.length" class="validation-comparisons"><b>基线 / 假设对比</b><span v-for="comparison in (validationFor(workspace.id)?.comparisons || [])" :key="comparison.id" :class="{ changed: comparison.changed }">{{ comparison.title }} · {{ comparison.before }} → {{ comparison.after }} · {{ comparison.changed ? '结果改变' : '结果未改变' }} · {{ comparison.detail }}</span></div>
            <div v-if="validationFor(workspace.id)?.evaluation" class="validation-evaluation"><b>规则案例评测</b><span>{{ validationFor(workspace.id)?.evaluation?.passed }} 通过 · {{ validationFor(workspace.id)?.evaluation?.failed }} 失败 · {{ validationFor(workspace.id)?.evaluation?.review }} 待复核</span><small v-for="item in (validationFor(workspace.id)?.evaluation?.results || [])" :key="`${item.case_id}-${item.logic_id}`" :class="item.state">{{ item.case_id }} / {{ item.logic_id }} · {{ item.actual || '未执行' }} · {{ item.detail }}</small></div>
          </div>
        </article>
      </div>
    </section>

    <p class="boundary-note"><b>验证边界：</b>评测引用数据中心中的数据集；模拟和 What-if 使用沙箱版本；验证通过后才允许生成交付包并交给外部 Harness。</p>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { appendFactoryValidationCase, listFactoryDatasets, listFactoryValidationCases, listFactoryWorkspaces, validateFactoryWorkspace, type FactoryDatasetCatalogItem, type FactoryValidationCase, type FactoryWorkspaceRecord, type FactoryValidationResponse } from '../api/factoryWorkspace.api'
import { ServiceStateEnum } from '../types'

const modes = [
  { key: 'eval', label: '评测验证', detail: '数据集 + 预期结果' },
  { key: 'simulation', label: '模拟试跑', detail: 'Journey + 工具沙箱' },
  { key: 'what-if', label: 'What-if 推演', detail: '假设变更 + 结果比较' }
] as const
const activeMode = ref<(typeof modes)[number]['key']>('eval')
const workspaces = ref<FactoryWorkspaceRecord[]>([])
const datasets = ref<FactoryDatasetCatalogItem[]>([])
const loading = ref(true)
const validatingWorkspace = ref('')
const validationByWorkspace = ref<Record<string, FactoryValidationResponse>>({})
const datasetId = ref('')
const datasetRevision = ref('')
const datasetDigest = ref('')
const manualCasesByWorkspace = ref<Record<string, FactoryValidationCase[]>>({})
const manualCaseWorkspace = ref('')
const manualCaseSaving = ref(false)
const manualCaseForm = ref({ id: '', input: '', expected: '' })
const passedCount = computed(() => Object.values(validationByWorkspace.value).filter(item => item.status === 'passed').length)
const issueCount = computed(() => Object.values(validationByWorkspace.value).reduce((total, item) => total + item.checks.filter(check => check.state !== 'passed').length, 0))
const lockedDatasetCount = computed(() => Object.values(validationByWorkspace.value).filter(item => item.dataset_id && item.dataset_revision).length)

watch(datasetId, (value) => {
  const selected = datasets.value.find(dataset => dataset.id === value.trim())
  if (!selected) return
  datasetRevision.value = selected.revision || ''
  datasetDigest.value = selected.digest || ''
})

function validationFor(workspaceId: string): FactoryValidationResponse | undefined {
  return validationByWorkspace.value[workspaceId]
}

function validationLabel(status: FactoryValidationResponse['status']): string {
  if (status === 'passed') return '检查通过'
  if (status === 'failed') return '存在阻塞问题'
  return '可以继续，但仍有提醒'
}

async function runValidation(workspaceId: string) {
  if (validatingWorkspace.value) return
  validatingWorkspace.value = workspaceId
  const result = await validateFactoryWorkspace(workspaceId, activeMode.value, {
    datasetId: datasetId.value.trim(),
    datasetRevision: datasetRevision.value.trim(),
    datasetDigest: datasetDigest.value.trim()
  })
  if (result.state === ServiceStateEnum.Ready && result.data) validationByWorkspace.value[workspaceId] = result.data
  validatingWorkspace.value = ''
}

async function toggleManualCases(workspaceId: string): Promise<void> {
  if (manualCaseWorkspace.value === workspaceId) {
    manualCaseWorkspace.value = ''
    return
  }
  manualCaseWorkspace.value = workspaceId
  manualCaseForm.value = { id: '', input: '', expected: '' }
  if (manualCasesByWorkspace.value[workspaceId]) return
  const result = await listFactoryValidationCases(workspaceId)
  if (result.state === ServiceStateEnum.Ready && result.data) manualCasesByWorkspace.value = { ...manualCasesByWorkspace.value, [workspaceId]: result.data }
}

async function saveManualCase(workspaceId: string): Promise<void> {
  if (manualCaseSaving.value || !manualCaseForm.value.expected.trim()) return
  manualCaseSaving.value = true
  const result = await appendFactoryValidationCase(workspaceId, {
    id: manualCaseForm.value.id.trim(),
    input: manualCaseForm.value.input.trim(),
    facts: {},
    expected_status: { '*': manualCaseForm.value.expected.trim() }
  })
  if (result.state === ServiceStateEnum.Ready && result.data) {
    manualCasesByWorkspace.value = { ...manualCasesByWorkspace.value, [workspaceId]: result.data }
    manualCaseForm.value = { id: '', input: '', expected: '' }
  }
  manualCaseSaving.value = false
}

onMounted(async () => {
  const [workspaceResult, datasetResult] = await Promise.all([listFactoryWorkspaces(), listFactoryDatasets()])
  if (workspaceResult.state === ServiceStateEnum.Ready && workspaceResult.data) workspaces.value = workspaceResult.data
  if (datasetResult.state === ServiceStateEnum.Ready && datasetResult.data) datasets.value = datasetResult.data.items
  loading.value = false
})
</script>

<style lang="scss" scoped>
.validation-page { min-height: 100vh; padding: 30px 36px 56px; background: #f5f1eb; color: #111827; }
.page-head { display:flex; justify-content:space-between; align-items:flex-end; gap:24px; max-width:1120px; margin:0 auto 24px; }
.eyebrow { color:#2563EB; font-size:10px; font-weight:700; letter-spacing:.16em; }
h1 { margin:7px 0 8px; font-family:system-ui,sans-serif; font-size:16px; font-weight:700; }
.page-head p { max-width:620px; margin:0; color:#6B7280; font-size:12px; line-height:1.7; }
.primary-button,.row-action,.text-link { color:#2563EB; font-size:11px; font-weight:700; text-decoration:none; }
.primary-button { padding:10px 14px; border-radius:7px; background:#2563EB; color:white; box-shadow:0 5px 14px rgba(47,76,67,.16); }
.mode-tabs,.summary-grid,.workspace-panel,.boundary-note { max-width:1120px; margin-right:auto; margin-left:auto; }
.mode-tabs { display:grid; grid-template-columns:repeat(3,1fr); gap:8px; margin-bottom:13px; }
.mode-tabs button { display:flex; flex-direction:column; gap:4px; padding:14px 16px; border:1px solid #E5E7EB; border-radius:8px; background:#FFFFFF; color:#6B7280; text-align:left; cursor:pointer; }
.mode-tabs button.active { border-color:#bc8b65; background:#fff; box-shadow:0 5px 18px rgba(80,54,36,.06); color:#2563EB; }
.mode-tabs strong { font-size:12px; }.mode-tabs span { font-size:10px; color:#9CA3AF; }
.context-panel { display:flex; justify-content:space-between; align-items:flex-end; gap:24px; max-width:1120px; margin:0 auto 13px; padding:15px 17px; border:1px solid #E5E7EB; border-radius:8px; background:#FFFFFF; }.context-panel h2 { margin:5px 0 4px; font-family:system-ui, sans-serif; font-size:17px; }.context-panel p { margin:0; color:#9CA3AF; font-size:10px; line-height:1.5; }.context-fields { display:grid; grid-template-columns:repeat(3,minmax(140px,1fr)); gap:8px; min-width:52%; }.context-fields label { display:flex; flex-direction:column; gap:5px; color:#6B7280; font-size:10.5px; font-weight:700; }.context-fields input { width:100%; box-sizing:border-box; padding:8px 9px; border:1px solid #ded6ce; border-radius:5px; background:#fff; color:#111827; font:inherit; font-size:10px; outline:none; }.context-fields input:focus { border-color:#bc8b65; box-shadow:0 0 0 2px rgba(188,139,101,.14); }
.summary-grid { display:grid; grid-template-columns:repeat(4,1fr); gap:8px; margin-bottom:14px; }
.summary-grid article { padding:15px; border:1px solid #E5E7EB; border-radius:8px; background:rgba(255,255,255,.72); }
.summary-grid span,.summary-grid small { display:block; color:#9CA3AF; font-size:10px; }.summary-grid strong { display:block; margin:6px 0 3px; font-family:system-ui, sans-serif; font-size:24px; color:#111827; }
.workspace-panel { border:1px solid #E5E7EB; border-radius:9px; background:#fff; overflow:hidden; }.panel-head { display:flex; justify-content:space-between; align-items:flex-end; gap:16px; padding:20px 22px 15px; border-bottom:1px solid #E5E7EB; }.panel-head h2 { margin:6px 0 0; font-family:system-ui, sans-serif; font-size:20px; }.readonly-note { color:#9CA3AF; font-size:10px; }
.manual-case-bar { display:flex; align-items:center; gap:8px; width:100%; margin:2px 0 0 44px; color:#81776e; font-size:10.5px; }.manual-case-toggle { padding:5px 7px; border:1px solid #E5E7EB; border-radius:4px; background:#FFFFFF; color:#2563EB; font:inherit; font-weight:700; cursor:pointer; }.manual-case-panel { flex-basis:100%; margin:2px 0 0 44px; padding:10px 11px; border:1px solid #e6ddd4; border-radius:6px; background:#fbf8f4; }.manual-case-list { display:flex; flex-direction:column; gap:4px; }.manual-case-item { display:flex; gap:8px; color:#4d453f; font-size:10.5px; }.manual-case-item small { color:#81776e; }.manual-case-empty { color:#9CA3AF; font-size:10.5px; }.manual-case-form { display:flex; flex-wrap:wrap; gap:6px; margin-top:9px; }.manual-case-form input { flex:1; min-width:130px; padding:6px 7px; border:1px solid #ded6ce; border-radius:4px; background:#fff; font:inherit; font-size:10.5px; }.manual-case-save { padding:6px 8px; border:0; border-radius:4px; background:#2563EB; color:#fff; font:inherit; font-size:10.5px; font-weight:700; cursor:pointer; }.manual-case-save:disabled { opacity:.55; cursor:wait; }
.validation-steps { display:flex; flex-direction:column; gap:4px; margin-top:8px; padding-top:7px; border-top:1px solid rgba(120,110,100,.14); color:#81776e; font-size:10.5px; line-height:1.45; }.validation-steps b { color:#4d453f; font-size:10.5px; }.validation-steps .matched,.validation-steps .passed { color:#477357; }.validation-steps .review,.validation-steps .warning { color:#9a6a32; }.validation-steps .unmatched { color:#a44f43; }
.validation-comparisons { display:flex; flex-direction:column; gap:4px; margin-top:8px; padding-top:7px; border-top:1px solid rgba(120,110,100,.14); color:#81776e; font-size:10.5px; line-height:1.45; }.validation-comparisons b { color:#4d453f; font-size:10.5px; }.validation-comparisons .changed { color:#a44f43; }
.validation-evaluation { display:flex; flex-direction:column; gap:4px; margin-top:8px; padding-top:7px; border-top:1px solid rgba(120,110,100,.14); color:#81776e; font-size:10.5px; line-height:1.45; }.validation-evaluation b { color:#4d453f; font-size:10.5px; }.validation-evaluation span { color:#477357; }.validation-evaluation small.failed { color:#a44f43; }.validation-evaluation small.review { color:#9a6a32; }
.empty-state { display:flex; flex-direction:column; align-items:center; justify-content:center; min-height:260px; padding:30px; text-align:center; }.empty-mark { display:grid; place-items:center; width:46px; height:46px; margin-bottom:10px; border:1px solid #dcc9b5; border-radius:50%; color:#2563EB; font-size:20px; }.empty-state strong { font-family:system-ui, sans-serif; font-size:17px; }.empty-state p { max-width:340px; margin:8px 0 12px; color:#6B7280; font-size:11px; line-height:1.6; }.boundary-note { margin-top:14px; color:#6B7280; font-size:10px; line-height:1.6; }
@media (max-width:720px) { .validation-page { padding:22px 16px 40px; }.page-head { align-items:flex-start; flex-direction:column; }.mode-tabs,.summary-grid,.context-fields { grid-template-columns:1fr; }.context-panel { align-items:stretch; flex-direction:column; gap:14px; }.workspace-row { align-items:flex-start; flex-wrap:wrap; }.workspace-main { flex-basis:calc(100% - 48px); }.workspace-status { margin-left:44px; }.row-action { margin-left:auto; } }
</style>
