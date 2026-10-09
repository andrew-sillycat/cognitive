<template>
  <div class="query-panel">
    <div class="query-input-wrap">
      <input
        class="harvest-query-input"
        v-model="question"
        placeholder="输入问题，如：比亚迪汉多少钱？"
        @keyup.enter="doQuery"
      />
      <button class="query-btn" @click="doQuery" :disabled="loading">查询</button>
    </div>
    <div v-if="result" class="harvest-card" style="margin-top:12px">
      <div v-if="result.answer" style="font-size:15px;font-weight:500;margin-bottom:8px">
        {{ result.answer }}
      </div>
      <div v-if="result.entities && result.entities.length">
        <div v-for="e in result.entities" :key="e.entity_id" class="entity-row">
          <span class="entity-name">{{ e.props?.brand }} {{ e.props?.model }}</span>
          <span v-if="e.props?.guide_price" class="entity-price">¥{{ e.props.guide_price }}</span>
        </div>
      </div>
      <div v-if="result.provenance" class="provenance-info">
        来源: {{ result.provenance.source }} | 采集: {{ result.provenance.collected_at }}
      </div>
      <div v-if="result.gap" class="gap-info">
        ⚠️ 数据缺口: {{ result.gap }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const question = ref('')
const result = ref(null)
const loading = ref(false)

async function doQuery() {
  if (!question.value.trim() || loading.value) return
  loading.value = true
  try {
    const res = await fetch('/query', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ question: question.value })
    })
    result.value = await res.json()
  } catch (e) {
    result.value = { answer: '查询失败: ' + e.message }
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.query-input-wrap { display:flex; gap:8px }
.query-btn { padding:8px 16px; background:var(--harvest-primary); color:#fff; border:none; border-radius:8px; cursor:pointer; font-size:14px }
.query-btn:disabled { opacity:0.6 }
.entity-row { display:flex; justify-content:space-between; padding:6px 0; border-bottom:1px solid var(--harvest-border) }
.entity-price { color:var(--harvest-danger); font-weight:500 }
.provenance-info { margin-top:8px; font-size:12px; color:var(--harvest-text-secondary) }
.gap-info { margin-top:8px; font-size:13px; color:var(--harvest-warning) }
</style>
