<template>
  <section class="collector-page">
    <button class="back-link" @click="router.push({ name: 'CognitiveDataSourceAccess' })">← 数据源接入</button>
    <div class="page-header">
      <h1>文件目录采集器</h1>
      <select aria-label="选择采集器" :disabled="busy || !collectors.length" :value="current?.id || ''" @change="selectCollector">
        <option value="" disabled>选择采集器</option>
        <option v-for="item in collectors" :key="item.id" :value="item.id">{{ item.bucket }}/{{ item.prefix }} · {{ item.id }}</option>
      </select>
    </div>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-else-if="busy" role="status">正在处理…</p>
    <p v-else-if="!collectors.length">尚未登记文件目录采集器。</p>
    <template v-if="current">
      <div class="hdr-meta">
        <span>数据源 <b>{{ current.source_id }}</b></span>
        <span>配置版本 <b>{{ current.config_rev }}</b></span>
        <span>配置与最近结果保存在当前服务进程内，重启后清空。</span>
      </div>
      <div class="mode-tabs">
        <button class="mode-tab" :class="{ active: !showReport }" @click="showReport = false">采集规则</button>
        <button class="mode-tab" :class="{ active: showReport }" :disabled="busy" @click="loadReport">最近结果</button>
        <button :disabled="busy || !dirty || locked" @click="save">保存配置</button>
        <button :disabled="busy || dirty" @click="run">运行已保存的配置</button>
      </div>
      <p v-if="notice" role="status">{{ notice }}</p>
      <template v-if="!showReport">
        <p v-if="locked">采集器已启用，暂停后可修改配置。</p>
        <p v-else-if="dirty">配置已修改，请保存后再运行。</p>
        <label>文件处理规则（JSON）
          <textarea v-model="draft" rows="22" :readonly="locked || busy" spellcheck="false" />
        </label>
      </template>
      <CollectorRunMode v-else-if="report" :directory="current.prefix || current.bucket" :dashboard="report.dashboard"
        :files="report.files" :domains="report.dashboard.byDomain" @go-design="showReport = false" />
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { cognitiveFetch } from '../api/cognitiveFetch'
import type { CollectorDashboardContract, CollectorFileItem } from '../types'
import CollectorRunMode from '../components/collector/CollectorRunMode.vue'

interface Collector {
  id: string
  source_id: string
  bucket: string
  prefix: string
  status: string
  config_rev: number
  config: Record<string, unknown>
}
type Report = { dashboard: CollectorDashboardContract; files: CollectorFileItem[] }
const route = useRoute()
const router = useRouter()
const collectors = ref<Collector[]>([])
const current = ref<Collector>()
const draft = ref('')
const report = ref<Report>()
const showReport = ref(false)
const busy = ref(false)
const notice = ref('')
const error = ref('')
const locked = computed(() => current.value?.status === 'active')
const dirty = computed(() => draft.value !== JSON.stringify(current.value?.config, null, 2))
let version = 0

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await cognitiveFetch(url, options)
  if (!res.ok) throw new Error((await res.text()).trim() || '请求失败 ' + res.status)
  return res.json()
}
async function perform(action: (revision: number) => Promise<void>) {
  const revision = ++version
  busy.value = true
  notice.value = ''
  error.value = ''
  try {
    await action(revision)
  } catch (cause) {
    if (version === revision) error.value = cause instanceof Error ? cause.message : '采集服务不可用'
  } finally {
    if (version === revision) busy.value = false
  }
}
function selectCollector(event: Event) {
  void router.replace({ name: 'CognitiveFileCollector', params: { collectorId: (event.target as HTMLSelectElement).value } })
}
async function readReport(id: string, revision: number) {
  showReport.value = true
  report.value = undefined
  const result = await request<Report>('/api/harvest/collector/' + encodeURIComponent(id) + '/report')
  if (version === revision) report.value = result
}
watch(() => route.params.collectorId, id => perform(async revision => {
  current.value = undefined
  collectors.value = []
  report.value = undefined
  showReport.value = false
  const data = await request<{ collectors: Collector[] }>('/api/collectors')
  if (revision !== version) return
  collectors.value = data.collectors
  current.value = id ? data.collectors.find(c => c.id === id) : data.collectors[0]
  if (!current.value) {
    if (id) throw new Error('未找到该采集器')
    return
  }
  draft.value = JSON.stringify(current.value.config, null, 2)
  if (route.query.mode === 'run') await readReport(current.value.id, revision)
}), { immediate: true })
function loadReport() {
  if (current.value) void perform(revision => readReport(current.value!.id, revision))
}
function save() {
  const item = current.value
  if (!item || locked.value) return
  void perform(async revision => {
    const config = JSON.parse(draft.value)
    if (!config || Array.isArray(config) || typeof config !== 'object' ||
        Object.keys(item.config).some(key => !(key in config))) throw new Error('请保留所有配置分组')
    const result = await request<Collector>('/api/collectors/' + encodeURIComponent(item.id) + '/config', {
      method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(config)
    })
    if (revision !== version) return
    Object.assign(item, result)
    draft.value = JSON.stringify(item.config, null, 2)
    report.value = undefined
    showReport.value = false
    notice.value = '配置已保存，尚未运行'
  })
}
function run() {
  const item = current.value
  if (!item || dirty.value) return
  void perform(async revision => {
    report.value = undefined
    await request('/api/collectors/' + encodeURIComponent(item.id) + '/trigger', { method: 'POST' })
    if (revision === version) await readReport(item.id, revision)
  })
}
</script>

<style lang="scss" scoped>
textarea { display: block; box-sizing: border-box; width: 100%; margin-top: 8px; padding: 12px; font: 13px/1.6 monospace; resize: vertical; }
button, select, textarea { color: var(--ink); background: var(--surface); border: 1px solid var(--line); border-radius: 6px; padding: 7px 12px; }
button:disabled { opacity: .5; cursor: not-allowed; }
[role=alert] { color: var(--danger, #b3261e); }

.collector-page {
  padding: var(--spacing-24) var(--spacing-32) var(--spacing-48);
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--graph);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  margin-bottom: var(--spacing-20);
  cursor: pointer;

  &:hover {
    text-decoration: underline;
  }
}

.page-header {
  margin-bottom: var(--spacing-20);

  h1 {
    font-family: system-ui, sans-serif;
    font-size: 22px;
    color: var(--ink);
    margin: 0 0 var(--spacing-8);
  }
}

.hdr-meta {
  display: flex;
  gap: 22px;
  flex-wrap: wrap;
  font-size: var(--font-size-12);
  color: var(--muted);

  b {
    color: var(--ink);
    font-weight: var(--font-weight-bold);
  }
}

.mode-tabs {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  margin-bottom: var(--spacing-16);
  border-bottom: 1px solid var(--line);
  padding-bottom: var(--spacing-12);
}

.mode-tab {
  padding: var(--spacing-8) var(--spacing-16);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  color: var(--muted);
  background: none;
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  cursor: pointer;
  font-family: inherit;

  &:hover {
    color: var(--ink);
  }

  &.active {
    color: var(--graph);
    background: rgba(181, 122, 78, 0.1);
    border-color: rgba(181, 122, 78, 0.3);
  }
}

.mode-hint {
  margin-left: var(--spacing-12);
  font-size: var(--font-size-10);
  color: var(--faint);
}
</style>
