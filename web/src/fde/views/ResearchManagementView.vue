<template>
  <section class="research-page">
    <header class="research-toolbar">
      <h1>调研管理</h1>
      <label class="project-picker">项目 <select :value="workspaceId" :disabled="busy || loading" @change="switchWorkspace(($event.target as HTMLSelectElement).value)"><option value="">选择项目</option><option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option></select></label>
      <button class="primary" :disabled="!workspaceId || loading || busy" @click="createResearch">＋ 创建调研</button>
    </header>
    <p v-if="error && !draft" role="alert" class="error">{{ error }} <button @click="loadResearch">重试读取</button></p>
    <p v-if="notice && !draft" role="status" class="notice">{{ notice }}</p>
    <p v-if="!workspaceId" class="empty">选择所属项目，开始整理调研对象、问题和记录。<router-link :to="{ name: 'CognitiveProjects' }">查看项目 →</router-link></p>
    <template v-else>
      <nav class="filters" aria-label="调研状态">
        <button v-for="f in filters" :key="f.key" :class="{ active: filter === f.key }" :disabled="busy" @click="setFilter(f.key)">{{ f.label }} <small>{{ f.key === 'all' ? records.length : records.filter(r => r.status === f.key).length }}</small></button>
        <input v-model="search" type="search" aria-label="搜索调研" placeholder="搜索调研" />
      </nav>
      <section class="research-list" aria-label="调研列表">
        <p v-if="loading" class="empty">正在读取调研…</p>
        <button v-for="item in visible" :key="item.id" class="research-row" :class="{ selected: draft?.id === item.id }" :disabled="busy" @click="select(item)">
          <span class="row-main"><strong>{{ item.title || '未命名调研' }}</strong><small>{{ item.subject || '未填写调研对象' }}</small></span>
          <span class="status" :class="item.status">{{ statusLabels[item.status] }}</span>
          <span class="row-meta">{{ item.fields.length }} 个字段 · {{ new Date(item.updated_at).toLocaleDateString('zh-CN') }}</span>
        </button>
        <div v-if="!loading && !visible.length" class="empty"><p>{{ records.length ? '没有匹配的调研' : '还没有调研' }}</p><button :disabled="busy" @click="createResearch">创建第一份调研</button></div>
      </section>
    </template>

    <div v-if="draft" class="drawer-backdrop" @click.self="closeDrawer">
      <aside class="drawer" role="dialog" aria-modal="true" :aria-label="draft.title || '未命名调研'">
        <header class="drawer-header">
          <h2>{{ draft.title || '未命名调研' }}</h2>
          <span class="drawer-status">{{ dirty ? '未保存' : statusLabels[draft.status] }}</span>
          <button type="button" @click="preview = !preview">{{ preview ? '返回编辑' : '记录预览' }}</button>
          <button type="button" class="drawer-close" aria-label="关闭调研编辑" @click="closeDrawer">×</button>
        </header>
        <p v-if="error" role="alert" class="error drawer-msg">{{ error }}</p>
        <p v-if="notice" role="status" class="notice drawer-msg">{{ notice }}</p>
        <div class="drawer-body">
          <p v-if="draft.status === 'archived'" class="notice">这份调研已归档，仅保留记录和资源来源。</p>
          <form v-if="!preview" @submit.prevent="save()">
              <fieldset :disabled="busy || draft.status === 'archived'">
              <label>调研标题<input v-model="draft.title" required maxlength="100" placeholder="例如：客户需求访谈" /></label>
              <label>调研对象<input v-model="draft.subject" maxlength="200" placeholder="客户、部门、岗位或业务环节" /></label>
              <label>描述<textarea v-model="draft.description" rows="3" maxlength="3000" placeholder="本次调研要解决什么问题？" /></label>
              <div class="fields-heading"><h3>记录字段 <small>{{ draft.fields.length }}</small></h3><button type="button" @click="addField">＋ 添加字段</button></div>
              <div v-for="(field, index) in draft.fields" :key="field.id" class="field-row">
                <span class="field-index">{{ index + 1 }}</span><label>字段名称<input v-model="field.name" required maxlength="120" /></label>
                <label>类型<select v-model="field.type"><option v-for="(name, key) in fieldTypes" :key="key" :value="key">{{ name }}</option></select></label>
                <label class="required"><input v-model="field.required" type="checkbox" />必填</label>
                <button type="button" :aria-label="`上移字段 ${index + 1}`" :disabled="index === 0" @click="moveField(index)">↑</button><button type="button" :aria-label="`删除字段 ${index + 1}`" @click="draft.fields.splice(index, 1)">×</button>
                <label v-if="field.type === 'single' || field.type === 'multiple'" class="field-options">选项（每行一项）<textarea v-model="field.options" rows="2" required /></label>
              </div>
              <p v-if="!draft.fields.length" class="muted">先添加记录字段，或使用下方 AI 整理已发现的资源。</p>
              <label>访谈记录与备忘录<textarea v-model="draft.notes" rows="4" maxlength="12000" placeholder="记录原话、来源、待确认事实与后续问题。" /></label>
            </fieldset>
            <footer class="drawer-actions"><button class="primary" type="submit" :disabled="busy || draft.status === 'archived'">{{ busy ? '处理中…' : '保存记录' }}</button><button type="button" :disabled="busy || draft.status !== 'draft'" @click="save('active')">开始记录</button><button type="button" :disabled="busy || draft.status !== 'active'" @click="save('completed')">完成调研</button><button type="button" :disabled="busy || draft.status === 'archived'" @click="save('archived')">归档</button><button type="button" :disabled="busy" @click="exportResearch">导出 JSON</button><router-link :to="{ name: 'CognitiveFactoryWorkbench', query: { workspace: workspaceId } }">打开所属项目 →</router-link></footer>
          </form>
          <form v-else class="preview" @submit.prevent="notice = '这里只预览表单，试填内容不会提交。'">
            <p>{{ draft.description }}</p><p class="muted">预览试填，不收集或提交答卷。</p>
            <fieldset v-for="field in draft.fields" :key="field.id"><legend>{{ field.name }}{{ field.required ? ' *' : '' }}</legend>
              <textarea v-if="field.type === 'text'" rows="2" :aria-label="field.name" />
              <select v-else-if="field.type === 'rating'" :aria-label="field.name"><option value="">请选择评分</option><option v-for="n in 5" :key="n" :value="n">{{ '★'.repeat(n) }}</option></select>
              <label v-for="option in optionsOf(field)" v-else :key="option" class="choice"><input :type="field.type === 'single' ? 'radio' : 'checkbox'" :name="field.id" :value="option" />{{ option }}</label>
            </fieldset>
          </form>
          <details class="ai-panel"><summary>AI 辅助整理</summary><p class="muted">让 Copilot 从当前记录中整理资源名称、负责人、位置、权限和待核实事项。它不会自动生成语义候选或修改记录。</p><button :disabled="busy || !draft.description.trim()" @click="askAI">{{ busy ? '处理中…' : '整理资源清单' }}</button><pre v-if="aiAdvice">{{ aiAdvice }}</pre></details>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { onKeyStroke } from '@vueuse/core'
import { listFactoryWorkspaces, postFactoryWorkspaceCopilotMessage, type FactoryWorkspaceRecord } from '../api/factoryWorkspace.api'
import { listResearch, saveResearch, type ResearchRecord, type ResearchStatus, type ResearchField } from '../api/research.api'
import { ServiceStateEnum } from '../types'
const route = useRoute(), router = useRouter()
const projects = ref<FactoryWorkspaceRecord[]>([]), records = ref<ResearchRecord[]>([])
const workspaceId = ref(''), draft = ref<ResearchRecord | null>(null), baseline = ref('')
const loading = ref(false), busy = ref(false), error = ref(''), notice = ref(''), aiAdvice = ref(''), search = ref(''), preview = ref(false)
const filter = ref<'all' | ResearchStatus>('all')
const statusLabels = { draft: '草稿', active: '记录中', completed: '已完成', archived: '已归档' }
const fieldTypes = { text: '文本', single: '单选', multiple: '多选', rating: '5 星评分' }
const filters = [{ key: 'all', label: '全部' }, { key: 'active', label: '记录中' }, { key: 'completed', label: '已完成' }, { key: 'draft', label: '草稿' }, { key: 'archived', label: '已归档' }] as const
const dirty = computed(() => draft.value !== null && JSON.stringify(draft.value) !== baseline.value)
const visible = computed(() => records.value.filter(r => (filter.value === 'all' || r.status === filter.value) && r.title.toLowerCase().includes(search.value.toLowerCase())))
const clone = <T,>(item: T): T => JSON.parse(JSON.stringify(item))
function leaveOK() { return !busy.value && (!dirty.value || window.confirm('尚有未保存内容，放弃编辑并切换？')) }
onBeforeRouteLeave(leaveOK)
onKeyStroke('Escape', () => { if (draft.value) closeDrawer() })
function closeDrawer() { if (!leaveOK()) return; draft.value = null; baseline.value = ''; preview.value = false }
function select(item: ResearchRecord) { if (!leaveOK()) return; draft.value = clone(item); baseline.value = JSON.stringify(item); notice.value = ''; aiAdvice.value = ''; error.value = ''; preview.value = false }
function setFilter(value: typeof filter.value) { if (!leaveOK()) return; filter.value = value; draft.value = null; baseline.value = ''; }
async function switchWorkspace(id: string) {
  if (!leaveOK()) return
  draft.value = null
  baseline.value = ''
  workspaceId.value = id
  await router.replace({ name: 'CognitiveResearch', query: id ? { workspace: id } : {} })
  await loadResearch()
}
async function loadResearch() {
  if (dirty.value && !leaveOK()) return
  records.value = []; draft.value = null; baseline.value = ''; error.value = ''; notice.value = ''; aiAdvice.value = ''
  if (!workspaceId.value) return
  loading.value = true
  try { records.value = await listResearch(workspaceId.value) } catch (e) { error.value = String(e) } finally { loading.value = false }
}
function createResearch() {
  if (!leaveOK()) return
  const now = new Date().toISOString()
  draft.value = { id: crypto.randomUUID(), title: '', description: '', subject: '', notes: '', fields: [], status: 'draft', created_at: now, updated_at: now }
  baseline.value = ''; aiAdvice.value = ''; notice.value = ''; error.value = ''; preview.value = false; filter.value = 'all'
}
function addField() { draft.value?.fields.push({ id: crypto.randomUUID(), name: '', type: 'text', options: '', required: false }) }
function moveField(i: number) { if (!draft.value || i < 1) return; const field = draft.value.fields.splice(i, 1)[0]; if (field) draft.value.fields.splice(i - 1, 0, field) }
function optionsOf(field: ResearchField) { return field.options.split('\n').map(s => s.trim()).filter(Boolean) }
async function save(status?: ResearchStatus) {
  if (!draft.value || busy.value) return
  const item = clone(draft.value); item.title = item.title.trim(); if (status) item.status = status
  if (!item.title || item.fields.some(f => !f.name.trim() || (['single', 'multiple'].includes(f.type) && new Set(optionsOf(f)).size < 2))) { error.value = '请填写标题、字段名称；单选与多选至少提供两个不同选项。'; return }
  if ((item.status === 'active' || item.status === 'completed') && !item.fields.length) { error.value = '开始记录或完成调研前，请至少添加一个字段。'; return }
  busy.value = true; error.value = ''; item.updated_at = new Date().toISOString()
  try { await saveResearch(workspaceId.value, item); records.value = [item, ...records.value.filter(r => r.id !== item.id)]; draft.value = clone(item); baseline.value = JSON.stringify(item); filter.value = 'all'; notice.value = item.status === 'completed' ? '调研记录已完成，可在项目构建中选择多份调研一起使用。' : item.status === 'archived' ? '调研记录已归档。' : '已保存到所属项目。' } catch (e) { error.value = String(e) } finally { busy.value = false }
}
async function askAI() {
  if (!draft.value || busy.value) return
  busy.value = true; error.value = ''; aiAdvice.value = ''
  try {
    const res = await postFactoryWorkspaceCopilotMessage(workspaceId.value, { goal: draft.value.description, message: `请从这次调研记录中整理资源清单，按数据源、工具、知识材料、Skill、数据模型分类，列出名称、负责人、位置、权限、更新频率和待核实项。只做信息整理，不要推荐对象、关系、规则、Action 或 Journey，不要虚构答案或声称已保存。标题：${draft.value.title}；对象：${draft.value.subject}；已有记录字段：${draft.value.fields.map(f => f.name).join('、')}` })
    if (res.state !== ServiceStateEnum.Ready || !res.data) throw new Error(res.message || 'AI 服务暂不可用')
    aiAdvice.value = [res.data.message, ...(res.data.warnings || [])].join('\n\n')
  } catch (e) { error.value = String(e) } finally { busy.value = false }
}
function exportResearch() {
  if (!draft.value) return
  const url = URL.createObjectURL(new Blob([JSON.stringify(draft.value, null, 2)], { type: 'application/json' }))
  const a = document.createElement('a'); a.href = url; a.download = `research-${draft.value.id}.json`; a.click(); URL.revokeObjectURL(url)
}
onMounted(async () => {
  loading.value = true
  try {
    const res = await listFactoryWorkspaces(); if (res.state !== ServiceStateEnum.Ready || !res.data) throw new Error(res.message || '读取项目失败')
    projects.value = res.data
    const requested = String(route.query.workspace || ''); workspaceId.value = projects.value.some(p => p.id === requested) ? requested : projects.value[0]?.id || ''
    await loadResearch()
  } catch (e) { error.value = String(e) } finally { loading.value = false }
})
</script>

<style scoped>
.research-page { min-height:100vh; padding:16px var(--content-x,24px) 52px; color:var(--ink); }
h1,h2,h3,p { margin:0; } h1 { font-size:var(--fs-page-title,16px); font-weight:var(--fw-bold,700); } h2 { font-size:14px; font-weight:650; } h3 { font-size:var(--fs-section,13px); font-weight:650; }
.research-toolbar,.fields-heading { display:flex; align-items:center; gap:14px; }
.research-toolbar { margin-bottom:16px; padding-bottom:12px; border-bottom:1px solid var(--line); }.research-toolbar > .primary { margin-left:auto; }.project-picker { display:flex; align-items:center; gap:8px; margin:0; font-size:var(--fs-meta,11px); color:var(--muted); }
button,select,input,textarea { font:inherit; font-size:var(--fs-body,12.5px); } button { border:1px solid var(--line); border-radius:5px; background:var(--panel); color:var(--ink); padding:6px 10px; cursor:pointer; } button:hover { border-color:var(--graph); } button:disabled { opacity:.5; cursor:not-allowed; }
a { color:var(--graph); font-size:var(--fs-body,12.5px); }.primary { background:var(--graph); border-color:var(--graph); color:white; }
label { display:grid; gap:6px; margin:12px 0; font-size:var(--fs-body,12.5px); color:var(--muted); }
input,textarea,select { box-sizing:border-box; width:100%; min-width:0; padding:7px 9px; border:1px solid var(--line); border-radius:5px; color:var(--ink); background:var(--panel); } textarea { resize:vertical; } input:focus-visible,textarea:focus-visible,select:focus-visible,button:focus-visible { outline:2px solid var(--graph); outline-offset:2px; }
.project-picker select { max-width:260px; }
.filters { display:flex; gap:20px; align-items:center; border-bottom:1px solid var(--line); margin-bottom:8px; }.filters button { border:0; border-radius:0; border-bottom:2px solid transparent; background:transparent; padding:8px 0; color:var(--muted); font-size:var(--fs-body,12.5px); font-weight:500; }.filters .active { border-color:var(--graph); color:var(--graph); }.filters small { margin-left:5px; color:var(--faint); font-size:var(--fs-meta,11px); }.filters input { width:200px; margin-left:auto; }

/* Full-width record rows: the list is the page; editing happens in the drawer. */
.research-list { border-top:0; }
.research-row { display:grid; grid-template-columns:minmax(0,1fr) auto auto; gap:16px; align-items:center; width:100%; text-align:left; padding:10px 8px; border:0; border-bottom:1px solid var(--line-soft); border-radius:4px; background:transparent; }
.research-row:hover { background:var(--paper-2); }
.row-main { min-width:0; display:flex; align-items:baseline; gap:10px; }
.row-main strong { overflow:hidden; color:var(--ink); font-size:var(--fs-body,12.5px); font-weight:650; text-overflow:ellipsis; white-space:nowrap; }
.row-main small { overflow:hidden; color:var(--faint); font-size:var(--fs-meta,11px); text-overflow:ellipsis; white-space:nowrap; }
.status { font-size:var(--fs-meta,11px); color:var(--muted); padding:2px 7px; border-radius:4px; background:var(--line-soft); }
.status.active { color:var(--diff-modify); background:rgba(37,99,235,.1); }
.status.completed { color:var(--diff-add); background:rgba(22,163,74,.1); }
.status.draft { color:var(--diff-pending); background:rgba(217,119,6,.12); }
.row-meta { color:var(--faint); font-size:var(--fs-meta,11px); white-space:nowrap; }
.research-row.selected { background:var(--accent-soft); }

/* Editor drawer: overlay from the right, list keeps full width behind it. */
.drawer-backdrop { position:fixed; inset:0; z-index:1200; background:rgba(17,24,39,.28); }
.drawer { position:fixed; top:0; right:0; bottom:0; display:flex; flex-direction:column; width:min(560px,94vw); background:var(--panel); border-left:1px solid var(--line); box-shadow:-18px 0 45px rgba(17,24,39,.12); }
.drawer-header { display:flex; align-items:center; gap:10px; padding:12px 16px; border-bottom:1px solid var(--line); }
.drawer-header h2 { min-width:0; flex:1; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.drawer-status { flex:0 0 auto; color:var(--muted); font-size:var(--fs-meta,11px); }
.drawer-close { padding:2px 8px; font-size:15px; line-height:1; }
.drawer-msg { margin:10px 16px 0; }
.drawer-body { flex:1; overflow-y:auto; padding:2px 16px 20px; }
.drawer-body form { display:flex; flex-direction:column; min-height:100%; }
.drawer-actions { position:sticky; bottom:0; display:flex; align-items:center; gap:9px; flex-wrap:wrap; margin:auto -16px -20px; padding:10px 16px; border-top:1px solid var(--line); background:var(--panel); }
.drawer-actions a { margin-left:auto; font-size:var(--fs-meta,11px); }

fieldset { border:0; padding:0; margin:0; min-width:0; }
.fields-heading { justify-content:space-between; margin-top:20px; }
.fields-heading small { color:var(--faint); font-weight:400; }
.field-row { display:grid; grid-template-columns:16px minmax(90px,1fr) 96px auto 26px 26px; gap:8px; align-items:center; padding:8px 0; border-bottom:1px solid var(--line-soft); }
.field-row label { font-size:var(--fs-meta,11px); margin:0; }
.field-row button { padding:4px 6px; }
.field-index { color:var(--faint); font-size:var(--fs-meta,11px); }
.required { display:flex; align-items:center; gap:5px; padding-top:16px; }
.required input,.choice input { width:auto; }
.field-options { grid-column:2/-1; }
.empty { padding:32px 12px; color:var(--muted); font-size:var(--fs-body,12.5px); line-height:2; }.empty a { display:block; }
.notice,.error { margin:10px 0; font-size:var(--fs-body,12.5px); line-height:1.7; }.notice { color:var(--graph); }.error { color:var(--danger); }
.muted { color:var(--muted); font-size:var(--fs-meta,11px); margin:10px 0; line-height:1.7; }
.preview { margin:14px 0; }.preview fieldset { border-bottom:1px solid var(--line); padding:14px 0; }.preview legend { font-size:var(--fs-body,12.5px); font-weight:650; }.choice { display:flex; align-items:center; }
.ai-panel { border-top:1px solid var(--line); margin-top:18px; padding-top:12px; } summary { cursor:pointer; color:var(--graph); font-size:var(--fs-body,12.5px); font-weight:650; } pre { white-space:pre-wrap; overflow-wrap:anywhere; line-height:1.7; font:inherit; font-size:var(--fs-body,12.5px); padding:14px; background:var(--paper-2); border-radius:6px; }
@media(max-width:650px) { .research-row { grid-template-columns:minmax(0,1fr) auto; } .row-meta { display:none; } .filters { gap:12px; flex-wrap:wrap; } .filters input { width:100%; margin:0 0 10px; } }
</style>
