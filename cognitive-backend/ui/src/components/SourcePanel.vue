<template>
  <div class="source-panel">
    <div class="panel-header">
      <h3>数据来源</h3>
      <button class="add-btn" @click="showAdd=!showAdd">+ 添加来源</button>
    </div>
    <div v-if="showAdd" class="harvest-card">
      <input v-model="newSource.name" placeholder="来源名称" class="harvest-query-input" style="margin-bottom:8px" />
      <select v-model="newSource.source_type" class="filter-select" style="margin-bottom:8px;width:100%;padding:8px">
        <option value="api">API</option>
        <option value="playwright">网页(Playwright)</option>
        <option value="doc_parse">文档解析</option>
      </select>
      <button class="query-btn" @click="addSource">保存</button>
    </div>
    <div v-for="src in sources" :key="src.id" class="harvest-card">
      <div class="source-header">
        <span class="source-name">{{ src.name }}</span>
        <span class="source-type">{{ src.source_type }}</span>
      </div>
      <div class="source-health">
        <span :class="'health-dot health-' + src.health_state"></span>
        {{ healthLabel[src.health_state] || src.health_state }}
      </div>
    </div>
    <div v-if="!sources.length && !showAdd" class="empty-state">暂无来源配置</div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const sources = ref([])
const showAdd = ref(false)
const newSource = ref({ name: '', source_type: 'api' })
const healthLabel = { healthy: '健康', degraded: '降级', unknown: '未知' }

onMounted(async () => {
  try {
    const res = await fetch('/sources')
    sources.value = await res.json()
  } catch (e) { /* silent */ }
})

async function addSource() {
  if (!newSource.value.name) return
  await fetch('/sources', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(newSource.value)
  })
  showAdd.value = false
  const res = await fetch('/sources')
  sources.value = await res.json()
}
</script>

<style scoped>
.panel-header { display:flex; justify-content:space-between; align-items:center; margin-bottom:12px }
.panel-header h3 { margin:0; font-size:15px }
.add-btn { padding:6px 12px; background:var(--harvest-primary); color:#fff; border:none; border-radius:6px; cursor:pointer; font-size:13px }
.query-btn { padding:8px 16px; background:var(--harvest-primary); color:#fff; border:none; border-radius:8px; cursor:pointer; font-size:14px }
.source-header { display:flex; justify-content:space-between; margin-bottom:4px }
.source-name { font-weight:500 }
.source-type { font-size:12px; color:var(--harvest-text-secondary); background:var(--harvest-bg); padding:2px 6px; border-radius:4px }
.source-health { font-size:13px; color:var(--harvest-text-secondary) }
.health-dot { display:inline-block; width:8px; height:8px; border-radius:50%; margin-right:4px }
.health-healthy { background:var(--harvest-success) }
.health-degraded { background:var(--harvest-warning) }
.health-unknown { background:var(--harvest-border) }
.empty-state { text-align:center; color:var(--harvest-text-secondary); padding:40px }
</style>
