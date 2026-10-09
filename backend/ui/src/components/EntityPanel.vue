<template>
  <div class="entity-panel">
    <div class="panel-header">
      <h3>实体库</h3>
      <select v-model="filter" class="filter-select">
        <option value="all">全部</option>
        <option value="verified">已验证</option>
        <option value="unverified">待验证</option>
      </select>
    </div>
    <div v-for="entity in entities" :key="entity.entity_id" class="harvest-card">
      <div class="entity-header">
        <span class="entity-type">{{ entity.entity_type }}</span>
        <span class="harvest-badge" :class="'harvest-badge--' + entity.quality_state">
          {{ stateLabel[entity.quality_state] }}
        </span>
      </div>
      <div class="entity-props">
        <div v-for="(val, key) in entity.props" :key="key" class="prop-row">
          <span class="prop-key">{{ key }}</span>
          <span class="prop-val">{{ val }}</span>
        </div>
      </div>
    </div>
    <div v-if="!entities.length" class="empty-state">暂无数据</div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const filter = ref('all')
const entities = ref([])
const stateLabel = { verified: '已验证', unverified: '待验证', rejected: '已拒绝' }

onMounted(async () => {
  try {
    const res = await fetch('/entities')
    entities.value = await res.json()
  } catch (e) { /* silent */ }
})
</script>

<style scoped>
.panel-header { display:flex; justify-content:space-between; align-items:center; margin-bottom:12px }
.panel-header h3 { margin:0; font-size:15px }
.filter-select { padding:4px 8px; border:1px solid var(--harvest-border); border-radius:4px; font-size:13px }
.entity-header { display:flex; justify-content:space-between; margin-bottom:8px }
.entity-type { font-size:12px; color:var(--harvest-text-secondary) }
.prop-row { display:flex; justify-content:space-between; padding:3px 0; font-size:13px }
.prop-key { color:var(--harvest-text-secondary) }
.empty-state { text-align:center; color:var(--harvest-text-secondary); padding:40px }
</style>
