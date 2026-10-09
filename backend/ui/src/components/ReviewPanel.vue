<template>
  <div class="review-panel">
    <h3 style="margin:0 0 12px">审核队列</h3>
    <div v-for="item in queue" :key="item.entity_id" class="harvest-card">
      <div class="review-header">
        <span>{{ item.props?.brand }} {{ item.props?.model }}</span>
        <span class="harvest-badge harvest-badge--unverified">待审核</span>
      </div>
      <div class="review-props">
        <div v-for="(val, key) in item.props" :key="key" class="prop-row">
          <span class="prop-key">{{ key }}</span>
          <span class="prop-val">{{ val }}</span>
        </div>
      </div>
      <div class="review-actions">
        <button class="btn-verify" @click="verdict(item.entity_id, 'verified')">通过</button>
        <button class="btn-reject" @click="verdict(item.entity_id, 'rejected')">拒绝</button>
      </div>
    </div>
    <div v-if="!queue.length" class="empty-state">审核队列为空</div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const queue = ref([])

onMounted(async () => {
  try {
    const res = await fetch('/review/queue')
    queue.value = await res.json()
  } catch (e) { /* silent */ }
})

async function verdict(entityId, decision) {
  await fetch(`/review/${entityId}/verdict`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ verdict: decision, reason: '' })
  })
  queue.value = queue.value.filter(i => i.entity_id !== entityId)
}
</script>

<style scoped>
.review-header { display:flex; justify-content:space-between; margin-bottom:8px; font-weight:500 }
.review-props { margin-bottom:8px }
.prop-row { display:flex; justify-content:space-between; padding:2px 0; font-size:13px }
.prop-key { color:var(--harvest-text-secondary) }
.review-actions { display:flex; gap:8px }
.btn-verify { padding:6px 14px; background:var(--harvest-success); color:#fff; border:none; border-radius:6px; cursor:pointer; font-size:13px }
.btn-reject { padding:6px 14px; background:var(--harvest-danger); color:#fff; border:none; border-radius:6px; cursor:pointer; font-size:13px }
.empty-state { text-align:center; color:var(--harvest-text-secondary); padding:40px }
</style>
